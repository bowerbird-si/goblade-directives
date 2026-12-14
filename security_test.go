package directives

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
	icons "github.com/bowerbird-si/goblade-icons"
)

func expectRender(t *testing.T, engine *goblade.Environment, source string, data map[string]any, want string) {
	t.Helper()
	got, err := engine.RenderString(source, data)
	if err != nil || got != want {
		t.Fatalf("%s produced (%q, %v), want %q", source, got, err, want)
	}
}

func TestInlineEchoTrustAndLaziness(t *testing.T) {
	e := goblade.New(Extensions()...)
	data := map[string]any{
		"plain":   `<b title="'">&</b>`,
		"trusted": goblade.TrustedHTML("<b>yes</b>"),
		"fail":    func() string { t.Fatal("false branch evaluated"); return "" },
	}
	for _, source := range []string{
		"@istrue(true, plain)", "@isfalse(false, plain)", "@isnull(nil, plain)", "@isnotnull(0, plain)",
		"@routeis('', plain)", "@routeisnot('other', plain)",
	} {
		expectRender(t, e, source, data, "&lt;b title=&quot;&#039;&quot;&gt;&amp;&lt;/b&gt;")
	}
	expectRender(t, e, "@istrue(1, trusted)@istrue(false, fail())", data, "<b>yes</b>")
}

func TestInstanceOfGoTypes(t *testing.T) {
	type profile struct{ Label string }
	e := goblade.New(Extensions(WithTypeName(func(t reflect.Type) string {
		if t.Name() == "profile" {
			return "Member"
		}
		return ""
	}))...)
	data := map[string]any{"profile": &profile{}, "exact": reflect.TypeFor[*profile](), "general": reflect.TypeFor[any]()}
	for _, typ := range []string{"'profile'", "'Member'", "exact", "general"} {
		expectRender(t, e, "@instanceof(profile, "+typ+")yes @endinstanceof", data, "yes ")
	}
	expectRender(t, e, "@instanceof(profile, 'other')oops @else no @endinstanceof", data, "no ")
}

func TestRepeatLimitsAndScope(t *testing.T) {
	source := "@repeat(3)@repeat(3){{ iteration }} @endrepeat @endrepeat"
	e := goblade.New(append(Extensions(), goblade.MaxIterations(5))...)
	if _, err := e.RenderString(source, nil); !errors.Is(err, goblade.ErrLimit) {
		t.Fatalf("nested repeat escaped the iteration limit: %v", err)
	}
	e = goblade.New(append(Extensions(), goblade.MaxIterations(50000), goblade.MaxWork(2048))...)
	if _, err := e.RenderString("@repeat(999999999) @endrepeat", nil); !errors.Is(err, goblade.ErrLimit) {
		t.Fatalf("repeat escaped the work limit: %v", err)
	}
	e = goblade.New(Extensions()...)
	data := map[string]any{"iterations": func() int { return 2 }}
	expectRender(t, e, "@repeat(iterations()){{ iteration }} @repeat(1){{ iteration }} @endrepeat{{ iteration }} @endrepeat", data, "0 0 0 1 0 1 ")
}

func TestRouteMatchWorkLimit(t *testing.T) {
	pattern := "*" + strings.Repeat("a", 1000) + "b"
	if _, err := routeMatch(pattern, strings.Repeat("a", 2500), func(int) error { return nil }); !errors.Is(err, goblade.ErrLimit) {
		t.Fatalf("expected work limit on overlapping wildcard retries, got %v", err)
	}
	e := goblade.New(Extensions(WithRouteName(func(context.Context) string { return "orders.show" }))...)
	expectRender(t, e, "@routeis('orders.*', 'yes')", nil, "yes")
	out, err := e.RenderString("@routeisnot('orders.*', 'no')", nil, goblade.WithContext(WithRoute(t.Context(), "home")))
	if err != nil || out != "no" {
		t.Fatalf("route override = %q, %v", out, err)
	}
}

func TestWindowHostileJSON(t *testing.T) {
	e := goblade.New(Extensions()...)
	data := map[string]any{"data": map[string]any{
		"__proto__": []any{map[string]any{"__proto__": "</ScRiPt><!--<script>\u2028\u2029"}},
		"text":      `"__proto__":`,
	}}
	got, err := e.RenderString("@window('settings', data)", data)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`["__proto__"]:[{["__proto__"]:`, `\u003C\/ScRiPt\u003E\u003C!--\u003Cscript\u003E\u2028\u2029`, `"text":"\"__proto__\":"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %q", want, got)
		}
	}
	for _, name := range []string{"x.y", "x;bad", "0x", "__proto__"} {
		if _, err := e.RenderString("@window(name, 1)", map[string]any{"name": name}); err == nil {
			t.Errorf("accepted name %q", name)
		}
	}
}

func TestAssetConfinementAndRawText(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	write := func(dir, file, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(root, "safe.js", "const s = '</ScRiPt><!--<script>';")
	write(root, "safe.css", `x::before{content:"</STYLE>"}`)
	write(root, "private.txt", "hidden")
	write(outside, "x.js", "outside")
	write(outside, "mix-manifest.json", `{"/x.js":"/external.js"}`)
	e := goblade.New(Extensions(WithPublicDir(root))...)
	expectRender(t, e, "@inline('safe.js')", nil, "<script>\n/* /safe.js */\nconst s = '<\\/ScRiPt>\\x3C!--\\x3Cscript>';</script>")
	expectRender(t, e, "@inline('safe.css')", nil, "<style>\n/* /safe.css */\nx::before{content:\"<\\/STYLE>\"}</style>")
	reject := func(source string) {
		t.Helper()
		if got, err := e.RenderString(source, nil); err == nil {
			t.Fatalf("accepted %s: %q", source, got)
		}
	}
	reject("@inline('../x.js')")
	reject("@mix('/x.js', '../outside')")
	reject("@inline('private.txt')")
	for link, target := range map[string]string{
		"escape.js":   filepath.Join(outside, "x.js"),
		"mismatch.js": "private.txt",
		"build":       outside,
		"hot":         filepath.Join(outside, "x.js"),
	} {
		if err := os.Symlink(target, filepath.Join(root, link)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	reject("@inline('escape.js')")
	reject("@inline('mismatch.js')")
	reject("@mix('/x.js', 'build')")
	reject("@mix('/x.js')")
}

func TestAttributeEscaping(t *testing.T) {
	e := goblade.New(Extensions()...)
	text := goblade.TrustedHTML(`" onmouseover="x<&`)
	data := map[string]any{"text": text}
	expectRender(t, e, `<button @dataAttributes({label: text})>`, data, `<button data-label="&quot; onmouseover=&quot;x&lt;&amp;">`)
	expectRender(t, e, `@style(text)`, data, `<link rel="stylesheet" href="&quot; onmouseover=&quot;x&lt;&amp;">`)
	expectRender(t, e, `<div @style({color: true})></div>`, nil, `<div style="color;"></div>`)
	if _, err := e.RenderString("@dataAttributes(fields)", map[string]any{"fields": map[string]string{"a onmouseover": "x"}}); err == nil {
		t.Fatal("data attribute accepted whitespace in the name")
	}
}

func TestIconExactSets(t *testing.T) {
	builder := icons.NewBuilder()
	for _, prefix := range []string{"fas", "far", "fab", "fal", "fad", "bi", "mdi", "glyphicons"} {
		builder.Set(icons.FromStatic(prefix, prefix, []icons.Entry{{Name: "check", SVG: `<svg><path d="M1 0"/></svg>`}}))
	}
	builder.Fallback("fas-check")
	reg, err := builder.Build()
	if err != nil {
		t.Fatal(err)
	}
	e := goblade.New(Extensions(WithIcons(reg))...)
	for name := range iconClasses {
		out, err := e.RenderString("@"+name+"('check', className)", map[string]any{"className": `x" onclick="y`})
		if err != nil || !strings.Contains(out, `aria-hidden="true" focusable="false"`) ||
			!strings.Contains(out, `onclick=`) || strings.Contains(out, `" onclick="`) {
			t.Errorf("@%s = %q, %v", name, out, err)
		}
	}
	if _, err := e.RenderString("@fa('absent')", nil); err == nil {
		t.Fatal("missing icon was replaced by the fallback")
	}
}

func TestPrecompilerBoundaries(t *testing.T) {
	protected := []string{
		"{{-- @istrue(true, 'x') --}}",
		"@code\ns := \"@endcode\"\n// @istrue(true, 'x')\n@endcode",
		"@php @repeat(2) @endphp",
		"@verbatim @script('x') @endverbatim",
		`{{ "@istrue(true, 'x')" }}`,
		`@if(test("a", "@istrue(true, 'x')"))`,
		`@@istrue(true, 'x')`,
		`user@istrue(true, 'x')`,
		`@istrue_extra(true, 'x')`,
		`<x-widget caption="{{ "a>b" }}" note="@istrue(true, 'x')" />`,
		`<ui:widget caption="{{ "a>b" }}" note="@istrue(true, 'x')" />`,
	}
	for _, source := range protected {
		spelling := source + "\n@istrue(true, 'changed')"
		got := precompile(spelling, map[string]string{"ui": "components"})
		if !strings.HasPrefix(got, source+"\n") || !strings.Contains(got, "@blade_directives_echo( 'changed')") {
			t.Errorf("precompile changed protected source %q into %q", source, got)
		}
	}
	multiline := "@istrue(true,\n 'x',\n 'ignored')\n@repeat(\n2)@endrepeat"
	if got := precompile(multiline, nil); strings.Count(got, "\n") != strings.Count(multiline, "\n") {
		t.Fatalf("changed line numbers: %q", got)
	}
}

func TestDebugDisabledSkipsEvaluation(t *testing.T) {
	e := goblade.New(append(Extensions(), goblade.WithStrictMissingKeys(true))...)
	expectRender(t, e, "A\n@dump(missing)\n@dd(missing)\nB", nil, "A\nB")
}

func FuzzPrecompiler(f *testing.F) {
	for _, seed := range []string{"@istrue(true, '<x>')", "@php @repeat(2) @endphp", "<x-wide note=\"@endstyle\" />", "@repeat(\n 2)"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 65536 {
			t.Skip()
		}
		got := precompile(source, nil)
		if strings.Count(source, "\n") != strings.Count(got, "\n") {
			t.Fatalf("source line count changed from %q to %q", source, got)
		}
		if len(got) > len(source)*50+16 {
			t.Fatalf("rewrite expands by more than its per-directive bound")
		}
	})
}

func FuzzDirectives(f *testing.F) {
	f.Add("</script><!--<script>\u2028", "__proto__", "*x")
	f.Add("a\r\nb", "safe_name", "[[:alpha:]]*")
	f.Add("x", "a onclick", "../x")
	opts := Extensions(WithPublicFS(fstest.MapFS{"safe.js": {Data: []byte("// safe\n")}}))
	opts = append(opts, goblade.MaxWork(1<<16), goblade.MaxOutputBytes(1<<16))
	e := goblade.New(opts...)
	f.Fuzz(func(t *testing.T, text, key, pattern string) {
		if len(text)+len(key)+len(pattern) > 8192 {
			t.Skip()
		}
		values := map[string]any{
			"text": strings.ToValidUTF8(text, "\uFFFD"), "name": key, "pattern": pattern,
			"payload": map[string]any{key: text, "__proto__": text},
		}
		for _, source := range []string{
			"@window('settings', payload)", "@window(name, text)", "@istrue(true, text)@nl2br(text)",
			"@dataAttributes(payload)", "@inline(text)@mix('/x.js', text)",
		} {
			_, _ = e.RenderString(source, values)
		}
		_, _ = e.RenderString("@routeis(pattern, text)", values, goblade.WithContext(WithRoute(t.Context(), text)))
	})
}

func TestPushOnceQuotesSynthesizedLiterals(t *testing.T) {
	e := goblade.New(Extensions()...)
	source := `@pushonce('\x40verbatim:group')safe @endpushonce @stack("\x40verbatim")`
	if got := precompile(source, nil); strings.Contains(got, "@verbatim") {
		t.Fatalf("rewrite produced a raw block marker in %q", got)
	}
	expectRender(t, e, source, nil, "safe ")
}

func TestConditionExpressionHelpers(t *testing.T) {
	e := goblade.New(Extensions(WithRouteName(func(context.Context) string { return "orders.index" }))...)
	expectRender(t, e, `@if(istrue(1) && isfalse('0') && isnull(nil) && isnotnull(false) && typeof(3, 'integer') && routeis('orders.*') && routeisnot('admin.*'))yes @endif`, nil, "yes ")
}
