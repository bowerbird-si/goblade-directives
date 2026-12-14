// Package laravel installs the PHP directive provider's equivalents in Laravel for Go.
package laravel

import (
	"context"
	"slices"

	"github.com/bowerbird-si/goblade-directives"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/session"
	"go.laravel.com/web"
)

// BladeOption attaches the PHP package's directives to an existing Blade
// installation, for example blade.Package(BladeOption(directives.WithPublicDir("public"))).
// To compose an application precompiler pass with this package's directive pass,
// pass directives.WithPrecompiler(fn) here or to Package rather than blade.WithPrecompiler.
// Package additionally supplies Laravel's public path, debug setting and route binding.
func BladeOption(opts ...directives.Option) blade.Option {
	return funcOption(
		blade.WithExtensions(directives.Extensions(opts...)...),
		blade.WithPrecompiler(directives.PrecompileWith(opts...)),
	)
}

// Package installs goblade with the directive provider, for example
// Package([]blade.Option{blade.WithFS(views)}, directives.WithMixURL("https://cdn.example.org")).
func Package(bladeOpts []blade.Option, opts ...directives.Option) framework.Package {
	return registration{slices.Clone(bladeOpts), slices.Clone(opts)}
}

type registration struct {
	blade []blade.Option
	opts  []directives.Option
}

func (p registration) Register(app *framework.Registrar) error {
	cfg := app.Config().App
	opts := []directives.Option{
		directives.WithPublicDir(cfg.PublicPath()),
		directives.WithDebug(cfg.Debug),
		directives.WithErrorFields(requestErrors),
	}
	opts = append(opts, p.opts...)
	app.Middleware(func(m *framework.Middleware) {
		m.Web.Prepend(bindRequest{})
		m.API.Prepend(bindRequest{})
	})
	return blade.Package(append(slices.Clone(p.blade), BladeOption(opts...))...).Register(app)
}

type requestKey struct{}
type bindRequest struct{}

func (bindRequest) Handle(r *web.Request, next web.Next) *web.Response {
	ctx := directives.WithRoute(r.Context(), r.Route().Name)
	return next(r.WithContext(context.WithValue(ctx, requestKey{}, r)))
}

func requestErrors(ctx context.Context) []directives.ErrorField {
	r, _ := ctx.Value(requestKey{}).(*web.Request)
	if r == nil || !r.HasSession() {
		return nil
	}
	fields := r.Session().Errors(session.DefaultBag)
	out := make([]directives.ErrorField, len(fields))
	for i, field := range fields {
		out[i] = directives.ErrorField{Key: field.Field, Messages: field.Messages}
	}
	return out
}

func funcOption[S any, O ~func(*S)](opts ...O) O {
	return func(settings *S) {
		for _, opt := range opts {
			opt(settings)
		}
	}
}
