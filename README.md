# goblade-directives

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-directives/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-directives/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://github.com/bowerbird-si/goblade-directives/blob/main/docs/index.md) [![PHP parity: partial](https://img.shields.io/badge/parity-partial%20%C2%B7%20225%20fixtures-yellow?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`appstract/laravel-blade-directives`](https://github.com/appstract/laravel-blade-directives): handy extra Blade directives for goblade and Laravel for Go.

It aims to produce the same output as the PHP package on Go, and is tested against fixtures
that PHP itself generates.

**Status:** in development, not released yet.

## Quick start

```sh
go get github.com/bowerbird-si/goblade-directives
```

```go
package gobladedirectives_test

import (
	"fmt"

	"github.com/bowerbird-si/goblade-directives"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	fmt.Println(gobladedirectives.Version != "")
	// Output: true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [appstract/laravel-blade-directives](https://github.com/appstract/laravel-blade-directives) 1.14.0 (commit `22a9986e13d7`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| partial | 34 | 0 | 0 | 34 | 225 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-directives/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

None yet. Every deliberate difference is listed here, with its reason.

## Installation and configuration

See the [guide](https://github.com/bowerbird-si/goblade-directives/blob/main/docs/index.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-directives` | none | — | — | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
2 tests · 225 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [appstract/laravel-blade-directives](https://github.com/appstract/laravel-blade-directives). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->
