package directives

import (
	"context"
	"fmt"
	"io/fs"
	"math"
	"reflect"
	"strings"

	"github.com/bowerbird-si/goblade"
	icons "github.com/bowerbird-si/goblade-icons"
)

// Version identifies the Go port of appstract/laravel-blade-directives.
const Version = "0.1.0"

// Config holds the settings for the PHP package's directive equivalents.
// Configure it with options such as WithPublicDir("public").
type Config struct {
	publicDir   string
	publicFS    fs.FS
	icons       *icons.Icons
	routeName   func(context.Context) string
	typeName    func(reflect.Type) string
	errorFields func(context.Context) []ErrorField
	debug       bool
	mixURL      string
	hotProxy    string
}

// Option configures Extensions, for example WithDebug(true).
type Option func(*Config)

// WithPublicDir sets Laravel's public_path() for @inline and @mix.
// For example, WithPublicDir("public") enables @inline("/css/app.css").
func WithPublicDir(dir string) Option {
	return func(c *Config) { c.publicDir, c.publicFS = dir, nil }
}

// WithPublicFS sets an application-owned filesystem for @inline and @mix,
// for example WithPublicFS(embeddedPublic). The filesystem must confine Open to its root.
func WithPublicFS(files fs.FS) Option {
	return func(c *Config) { c.publicFS, c.publicDir = files, "" }
}

// WithIcons replaces PHP's icon-font tags with decorative inline SVG, for
// example WithIcons(registry) makes @fa("check") resolve the exact fas icon.
func WithIcons(reg *icons.Icons) Option { return func(c *Config) { c.icons = reg } }

// WithRouteName sets Route::currentRouteName() for @routeis, for example
// WithRouteName(func(context.Context) string { return "admin.index" }).
func WithRouteName(fn func(context.Context) string) Option {
	return func(c *Config) { c.routeName = fn }
}

// WithTypeName supplies a name for Go values checked by @instanceof, for
// example WithTypeName(func(t reflect.Type) string { return t.Name() }).
func WithTypeName(fn func(reflect.Type) string) Option {
	return func(c *Config) { c.typeName = fn }
}

// WithDebug sets Laravel's app.debug flag for missing Mix entries and
// enables debug directives, for example WithDebug(true) in development.
func WithDebug(enabled bool) Option { return func(c *Config) { c.debug = enabled } }

// WithMixURL sets Laravel's app.mix_url, for example WithMixURL("https://cdn.example.org").
func WithMixURL(url string) Option { return func(c *Config) { c.mixURL = url } }

// WithMixHotProxyURL sets Laravel's app.mix_hot_proxy_url, for example
// WithMixHotProxyURL("https://assets.example.org").
func WithMixHotProxyURL(url string) Option { return func(c *Config) { c.hotProxy = url } }

type routeKey struct{}

// WithRoute binds a request's Route::currentRouteName() to a render context.
// For example, pass goblade.WithContext(WithRoute(ctx, "admin.index")) to Render.
func WithRoute(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, routeKey{}, name)
}

// CompileSource rewrites the PHP package's directive forms for adapters that
// manage their own precompiler pipeline. For example, use it with
// goblade/laravel's WithPrecompiler to lower @repeat before Blade compilation.
func CompileSource(src goblade.Source) (string, error) {
	return precompile(src.Text, nil), nil
}

// Extensions registers the PHP package's directives. Use
// goblade.NewEnvironment(Extensions(WithPublicDir("public"))...).
func Extensions(opts ...Option) []goblade.Option {
	var cfg Config
	for _, opt := range opts {
		opt(&cfg)
	}
	out := []goblade.Option{
		goblade.WithPrecompilerContext(func(src goblade.Source, ctx goblade.PrecompilerContext) (string, error) {
			return precompile(src.Text, ctx.TagNamespaces()), nil
		}),
		goblade.WithShare("istrue", phpBool),
		goblade.WithShare("isfalse", phpFalse),
		goblade.WithShare("isnull", isNil),
		goblade.WithShare("isnotnull", func(value any) bool { return !isNil(value) }),
		goblade.WithShare("typeof", hasPHPType),
		goblade.WithComposer("*", cfg.routeHelpers),
		goblade.WithShare("blade_directives_int", func(value any) int {
			return int(max(math.MinInt, min(math.MaxInt, phpInt(value))))
		}),
	}
	for name, condition := range map[string]goblade.Condition{
		"istrue":                    unary("istrue", phpBool),
		"isfalse":                   unary("isfalse", phpFalse),
		"isnull":                    unary("isnull", isNil),
		"isnotnull":                 unary("isnotnull", func(v any) bool { return !isNil(v) }),
		"typeof":                    typeOf,
		"instanceof":                cfg.instanceOf,
		"routeis":                   cfg.routeIs(true),
		"routeisnot":                cfg.routeIs(false),
		"blade_directives_haserror": cfg.hasError,
		"blade_directives_debug":    func(*goblade.DirectiveContext) (bool, error) { return cfg.debug, nil },
	} {
		out = append(out, goblade.WithCondition(name, condition))
	}
	for name, directive := range map[string]goblade.DirectiveFunc{
		"blade_directives_echo":     echo,
		"blade_directives_style":    assetTag("style"),
		"blade_directives_endstyle": static("</style>"),
		"script":                    assetTag("script"),
		"endscript":                 static("</script>"),
		"inline":                    cfg.inline,
		"mix":                       cfg.mix(false),
		"blade_directives_mixtag":   cfg.mix(true),
		"window":                    window,
		"dataattributes":            dataAttributes,
		"count":                     count,
		"nl2br":                     nl2br,
		"dump":                      cfg.debugDirective(false),
		"dd":                        cfg.debugDirective(true),
	} {
		out = append(out, goblade.WithDirectiveFunc(name, directive))
	}
	for _, name := range []string{"snake", "kebab", "camel"} {
		out = append(out, goblade.WithDirectiveFunc(name, caseDirective(name)))
	}
	for name, class := range iconClasses {
		out = append(out, goblade.WithDirectiveFunc(name, cfg.icon(class)))
	}
	return out
}

func static(text string) goblade.DirectiveFunc {
	return func(*goblade.DirectiveContext) (goblade.HTML, error) {
		return goblade.TrustedHTML(text), nil
	}
}

func arity(ctx *goblade.DirectiveContext, name string, min, max int) error {
	if len(ctx.Args) < min || len(ctx.Args) > max {
		return fmt.Errorf("@%s expects %d to %d arguments, got %d", name, min, max, len(ctx.Args))
	}
	return nil
}

func pushStack(value string) string {
	stack, _, _ := strings.Cut(value, ":")
	return stack
}

func pushKey(value string) string {
	stack, rest, _ := strings.Cut(value, ":")
	group, _, _ := strings.Cut(rest, ":")
	stack = strings.ReplaceAll(stack, "-", "_")
	group = strings.ReplaceAll(group, "-", "_")
	// Laravel concatenates the two with no separator.
	return "goblade-directives:" + stack + group
}

func (cfg Config) routeHelpers(view goblade.ViewContext) (map[string]any, error) {
	match := func(pattern string) (bool, error) {
		return routeMatch(pattern, cfg.currentRoute(view.Context), func(int) error { return view.Context.Err() })
	}
	return map[string]any{
		"routeis": match,
		"routeisnot": func(pattern string) (bool, error) {
			matched, err := match(pattern)
			return !matched, err
		},
	}, nil
}
