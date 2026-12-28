# Laravel for Go

The adapter targets Laravel for Go 0.7.0 and goblade 0.10.0. Register
`goblade-directives/laravel.Package` in the application's packages. This also installs
the goblade Laravel package, using the supplied Blade options. Set `APP_KEY` in the
environment (for example via `.env` or `laravel.Options.Env`) before handling requests,
because Laravel's default web middleware encrypts cookies. To compose an application
source precompiler pass alongside this package's directive pass, supply
`directives.WithPrecompiler(fn)` to `Package` or `BladeOption`.

```go
package main

import (
    "log"
    "net/http"

    "github.com/bowerbird-si/goblade-directives"
    directiveblade "github.com/bowerbird-si/goblade-directives/laravel"
    blade "github.com/bowerbird-si/goblade/laravel"
    "go.laravel.com"
    "go.laravel.com/config"
    "go.laravel.com/routing"
    "go.laravel.com/web"
)

func main() {
    app, err := laravel.New(laravel.Options{
        Packages: []laravel.Package{
            directiveblade.Package(nil, directives.WithMixURL("https://cdn.example.org")),
        },
        Routes: laravel.Routes{Web: func(rt *routing.Router, _ *config.Config) {
            rt.Get("/orders", func(r *web.Request) *web.Response {
                return blade.View(r.Context(), "orders", nil).ToResponse()
            }).Name("orders.index")
        }},
    })
    if err != nil {
        log.Fatal(err)
    }
    defer app.Close()
    log.Print(http.ListenAndServe(":8080", app))
}
```

Create `resources/blade/orders.blade.html` in the app root.

```blade
<h1>Orders</h1>
@routeis('orders.*')
<p>Order history</p>
@endrouteis
```

The package supplies the application public directory and debug flag. Its Web and API
middleware binds the matched route and supplies ordered flashed validation errors for
wildcard checks. Use `blade.View` or `blade.Render` with the request context. On a
bare route, attach the request with `blade.WithRequest` and the route name with
`directives.WithRoute`. Exact field checks also work with inline errors supplied through
`View(...).WithErrors(...)`. For wildcard matching over a custom inline bag, provide an
ordered field resolver via `WithErrorFields`.

For an existing installation, add `directiveblade.BladeOption(opts...)` to
`blade.Package`. Supply the public path and route resolver explicitly. `BladeOption`
sets the adapter's source precompiler. If the application has an existing source
precompiler, combine it with `directives.CompileSource` in a final
`blade.WithPrecompiler` option.

The adapter builds on 64-bit Go. Laravel for Go 0.7.0's pagination dependency
cannot compile on 386. The standalone directives are tested on 386.
