# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0), `github.com/bowerbird-si/goblade` v0.10.0 (was v0.9.0), and `github.com/bowerbird-si/goblade-icons` v0.3.0 (was v0.2.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).
- Updated `github.com/bowerbird-si/goblade` to v0.10.0 and `github.com/bowerbird-si/goblade-icons` to v0.3.0.

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/goblade-directives v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/goblade-directives@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/goblade-directives v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

### Changed

- **Breaking:** Upgraded minimum dependencies to `go.laravel.com v0.4.0`, `github.com/bowerbird-si/goblade v0.9.0`, and `github.com/bowerbird-si/goblade-icons v0.2.0`.
- Updated the package kit pin to `kit-v0.3.29`.

### Migration

- **Upgrading from `v0.1.x`:** Upgrade your application to `go.laravel.com v0.4.0`, `github.com/bowerbird-si/goblade v0.9.0`, and `github.com/bowerbird-si/goblade-icons v0.2.0` before bumping to `goblade-directives v0.2.0`. Public Go APIs are unchanged. Applications staying on `go.laravel.com v0.3.0` can continue on `v0.1.x`, which receives security fixes until 17 Mar 2027.

## [0.1.0] - 2026-12-14

### Added

- Register Blade conditions, asset directives, validation checks, repeat blocks, stack groups, icon
  directives, text formatters and debug directives on goblade 0.8.
- Install the directives with the Laravel for Go 0.3 Blade adapter.
- Render optional decorative SVGs with a goblade-icons registry.
- Replay 225 shared PHP fixtures with explicit Go and security differences.
