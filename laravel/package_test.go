package laravel_test

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-directives"
	directiveblade "github.com/bowerbird-si/goblade-directives/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/session"
	"go.laravel.com/validation"
	"go.laravel.com/web"
)

func TestLaravelPackage(t *testing.T) {
	root := t.TempDir()
	public := filepath.Join(root, "public")
	if err := os.Mkdir(public, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(public, "mix-manifest.json"), []byte(`{"/orders.js":"/orders.123.js"}`), 0600); err != nil {
		t.Fatal(err)
	}
	template := `@routeis('orders.*', 'matched')|@haserror('email')exact @endhaserror|@haserror('user.*')wild @endhaserror|@mix('/orders.js')`
	views := fstest.MapFS{"page.blade.html": {Data: []byte(template)}}
	pkg := directiveblade.Package([]blade.Option{blade.WithFS(views)}, directives.WithMixURL("https://cdn.example.org"))
	app, err := framework.New(framework.Options{
		Env: config.NewEnv(map[string]string{
			"APP_BASE_PATH": root, "APP_URL": "https://example.test", "SESSION_DRIVER": "memory",
		}),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Packages: []framework.Package{pkg},
		Middleware: func(m *framework.Middleware, _ *config.Config) {
			m.Remove(middleware.EncryptCookies{})
		},
		Routes: framework.Routes{Web: func(rt *routing.Router, _ *config.Config) {
			rt.Get("/orders", func(r *web.Request) *web.Response {
				s := session.New("", nil)
				s.FlashErrors(session.DefaultBag, validation.Errors{
					{Field: "user.name", Messages: []string{"Bad name"}},
					{Field: "email", Messages: []string{"Bad email"}},
				})
				r.SetSession(s)
				return blade.View(r.Context(), "page", nil).ToResponse()
			}).Name("orders.show")
			rt.Get("/unnamed", func(r *web.Request) *web.Response {
				return blade.View(r.Context(), "page", nil).ToResponse()
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	const script = `<script src="https://cdn.example.org/orders.123.js"></script>`
	for _, tc := range []struct{ route, want string }{
		{"/orders", "matched|exact |wild |" + script},
		{"/unnamed", "|||" + script},
	} {
		var captured web.Captured
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, web.Capture(httptest.NewRequest("GET", "https://example.test"+tc.route, nil), &captured))
		if rec.Code != 200 || rec.Body.String() != tc.want {
			t.Fatalf("%s returned %d %q, want %q (cause: %v)", tc.route, rec.Code, rec.Body.String()[:min(300, rec.Body.Len())], tc.want, captured.Cause)
		}
	}
}

func TestBladeOption(t *testing.T) {
	app, err := framework.New(framework.Options{
		Env:      config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir()}),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Packages: []framework.Package{blade.Package(directiveblade.BladeOption())},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	e, err := blade.Environment(app.Context(t.Context()))
	if err != nil {
		t.Fatal(err)
	}
	result, err := e.RenderString("@routeis('orders.*', 'yes')", nil, goblade.WithContext(directives.WithRoute(t.Context(), "orders.index")))
	if err != nil || result != "yes" {
		t.Fatalf("got %q, %v", result, err)
	}
}

func TestPackageComposesApplicationPrecompiler(t *testing.T) {
	views := fstest.MapFS{"page.blade.html": {Data: []byte(`[[greeting]]|@istrue(true, 'ok')`)}}
	appPass := func(src goblade.Source) (string, error) {
		return strings.ReplaceAll(src.Text, "[[greeting]]", "Hello"), nil
	}
	pkg := directiveblade.Package(
		[]blade.Option{blade.WithFS(views)},
		directives.WithPrecompiler(appPass),
	)
	app, err := framework.New(framework.Options{
		Env:      config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir()}),
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		Packages: []framework.Package{pkg},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	got, err := blade.Render(app.Context(t.Context()), "page", nil)
	if err != nil || got != "Hello|ok" {
		t.Fatalf("got %q, %v (want Hello|ok)", got, err)
	}
}

func TestLaravelPreservesNamespacedComponentAttributes(t *testing.T) {
	views := fstest.MapFS{"page.blade.html": {Data: []byte(`<ui:widget-card title="@istrue(true, 'yes')" />|<ui title="@istrue(true, 'yes')">OK</ui>`)}}
	ext := blade.WithExtensions(
		goblade.WithTagNamespace("ui", "ui"),
		goblade.WithComponentPrefix("ui", func(cx *goblade.ComponentContext) (goblade.HTML, error) {
			title, _ := cx.Attributes.Get("title")
			return goblade.TrustedHTML("[" + title.(string) + "]"), nil
		}),
	)
	const want = `[@istrue(true, 'yes')]|<ui title="yes">OK</ui>`
	for _, tc := range []struct {
		name string
		pkg  framework.Package
	}{
		{"Package", directiveblade.Package([]blade.Option{blade.WithFS(views), ext})},
		{"BladeOption", blade.Package(blade.WithFS(views), ext, directiveblade.BladeOption())},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, err := framework.New(framework.Options{
				Env:      config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir()}),
				Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
				Packages: []framework.Package{tc.pkg},
			})
			if err != nil {
				t.Fatal(err)
			}
			defer app.Close()
			got, err := blade.Render(app.Context(t.Context()), "page", nil)
			if err != nil || got != want {
				t.Fatalf("%s got %q, %v (want %q)", tc.name, got, err, want)
			}
		})
	}
}
