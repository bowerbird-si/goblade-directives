# Getting started

Use Go 1.27 with toolchain 1.27.5 and goblade 0.10.0. Install the module in your application.

```sh
go get github.com/bowerbird-si/goblade-directives@v0.3.0
```

## Standalone goblade

```go
package main

import (
    "fmt"
    "log"

    "github.com/bowerbird-si/goblade"
    "github.com/bowerbird-si/goblade-directives"
)

func main() {
    blade := goblade.NewEnvironment(directives.Extensions()...)
    html, err := blade.RenderString(
        `@istrue(active, 'Ready') @fa('check')`,
        map[string]any{"active": true},
    )
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(html)
}
```

The example prints `Ready <i class="fa fa-check "></i>`. The font example assumes the page
loads the corresponding icon-font CSS.

To read local assets, use `Extensions(directives.WithPublicDir("public"))`. For embedded
files, pass a filesystem already rooted at its public subtree to `WithPublicFS`.
After enabling asset reads, `@mix('/css/app.css')` reads `hot` or `mix-manifest.json`,
and `@inline('/js/app.js')` reads the named file directly.

## Laravel for Go

Register the directives adapter's `Package(nil)` in `laravel.Options.Packages`. Render
the view through goblade's Laravel adapter using the request context. This setup supplies
the route name, public directory and app debug flag. See [Laravel for Go](laravel.md)
for a runnable application.

## Next

- [Directive reference and options](directives.md)
- [Cookbook](cookbook.md)
- [Migrating existing Blade templates](migrating-from-php.md)
