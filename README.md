# goblade-directives

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-directives/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-directives/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-directives) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-directives/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20225%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`appstract/laravel-blade-directives`](https://github.com/appstract/laravel-blade-directives): handy extra Blade directives for goblade and Laravel for Go.

Community package, not affiliated with Laravel.

## Quick start

```sh
go get github.com/bowerbird-si/goblade-directives@v0.3.0
```

```go
package directives_test

import (
	"fmt"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-directives"
)

func ExampleExtensions() {
	blade := goblade.NewEnvironment(directives.Extensions()...)
	html, err := blade.RenderString(`@istrue(active, 'Ready') @fa('check')`, map[string]any{"active": true})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
	// Output: Ready <i class="fa fa-check "></i>
}
```

## PHP parity

<!-- kit:parity -->
Follows [appstract/laravel-blade-directives](https://github.com/appstract/laravel-blade-directives) 1.14.0 (commit `22a9986e13d7`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 34 | 6 | 28 | 0 | 225 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-directives/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- Templates use goblade expressions. A missing binding becomes nil under goblade's default policy.
  Enable strict missing keys to diagnose missing data. Text after a word character and directive
  spellings inside echoes, arguments or component tags keep their meaning as text.
- Inline conditions escape plain values and preserve `goblade.HTML`. The route conditions also
  support inline echo. Route matching follows PHP's C locale and limits pattern size and work.
- `@instanceof` accepts a Go type name or `reflect.Type`. The PHP parser helpers have no public
  template equivalents. `@haserror` reads Go validation errors and works with an ordered field list.
- `@style` and `@script` evaluate and escape their path arguments. In ordinary HTML tags,
  goblade's existing `@style` still renders a style attribute.
- `@mix` confines manifest and hot-file reads to public. When the argument spelling selects a
  tag, the entry's extension determines the tag type.
- `@inline` reads regular UTF-8 HTML, CSS and JavaScript files within public. The path can be
  an expression. Filenames are percent-encoded in the comment and stylesheet and script markers
  are escaped inside inlined assets.
- `@window` serializes every value as JSON. It escapes script-sensitive characters, supports
  multi-entry maps, and uses a computed property for nested `__proto__` keys.
- `@repeat` keeps `iteration` local to the loop. `@pushonce('stack')` uses goblade's native
  site key. Use `@pushonce('stack:group')` to share a key across locations.
- `@dataAttributes` validates names, escapes values and sorts Go map keys. Icon directives
  evaluate their arguments and escape their classes. An icon registry opts in to decorative SVG.
- `@count` evaluates its argument and counts lists and maps. `@snake`, `@kebab` and `@camel`
  convert the evaluated string. `@nl2br` escapes plain text before adding break tags.
- `@dump` prints escaped JSON in the view in debug mode. `@dd` returns a debug-abort error to
  the renderer. Both skip their arguments when debug mode is disabled.

## Installation and configuration

Pass `directives.Extensions(directives.WithPublicDir("public"))` to goblade. In Laravel for Go,
install `github.com/bowerbird-si/goblade-directives/laravel` as a package to use the app's public
directory, debug setting and route names. The guide covers the full set of options.

[User guide](docs/index.md)

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-directives` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
21 tests · 225 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`oxblade-directives`](https://github.com/bowerbird-si/oxblade-directives): the Rust version of this package.
- [`goblade`](https://github.com/bowerbird-si/goblade) ([docs](https://oss.bowerbird.si/goblade/)): the Blade engine that runs the directives.
- [`goblade-icons`](https://github.com/bowerbird-si/goblade-icons): inline SVG rendering for icon directives.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [appstract/laravel-blade-directives](https://github.com/appstract/laravel-blade-directives). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Alpha with active maintenance.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->
