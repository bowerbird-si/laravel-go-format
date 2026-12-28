# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.4.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.3

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-format v0.3.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-format@v0.4.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-format v0.4.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.3.0] - 2026-12-17

### Changed

- **Breaking:** Upgraded the minimum `go.laravel.com` requirement from `v0.3.0` to `v0.4.0` for the optional `laravel` view adapter.
- Updated the package kit pin to `kit-v0.3.27`.

### Migration

- **Upgrading from `v0.2.x`:** Upgrade your application's `go.laravel.com` dependency to `v0.4.0` (`go get go.laravel.com@v0.4.0 && go mod tidy`) before bumping to `laravel-go-format v0.3.0`. No API signatures changed in `arr`, `carbon`, `js`, `laravel`, `number`, `php`, or `str`. Applications staying on `go.laravel.com v0.3.0` can continue on `v0.2.x`, which receives security fixes until 17 Mar 2027.

## [0.2.0] - 2026-12-11

### Changed

- **Breaking:** Upgraded the minimum `go.laravel.com` requirement from `v0.2.0` to `v0.3.0` for the optional `laravel` view adapter.

### Migration

- **Upgrading from `v0.1.x`:** Upgrade your application's `go.laravel.com` dependency to `v0.3.0` (`go get go.laravel.com@v0.3.0 && go mod tidy`) before bumping to `laravel-go-format v0.2.0`. No API signatures changed in `arr`, `carbon`, `js`, `laravel`, `number`, `php`, or `str`. Applications staying on `go.laravel.com v0.2.0` can continue on `v0.1.x`, which receives security fixes until 11 Mar 2027.

## [0.1.1] - 2026-12-07

### Added

- `str.MarkdownWithLimits` and `str.InlineMarkdownWithLimits` enforcing `format.Limits` on Markdown input size, table cell count, and rendered output bytes.
- Runnable `Example*` tests across all eight packages, `docs/api-reference.md`, `docs/security.md`, expanded package guides, and `FuzzMarkdown`.

### Fixed

- Restored `illuminate/support` 13.39.0 Markdown parity across all 750 block and 748 inline fixtures (and 171,399 synced conformance fixtures across PHP 8.4/ICU 72, PHP 8.4/ICU 76, and PHP 8.5/ICU 76): GFM table escaped-pipe cells (`\|`), trailing empty cells, raw HTML `escape` mode preserving quotes, tabs before soft/hard breaks, and GFM bare URL/email autolinks.

### Security

- Retracted `v0.1.0` (see advisory `GHSA-936v-h45v-95gj`): restricted `data:image/*` URL allowlisting to require a `;` or `,` delimiter (blocking `data:image/*+xml` subtypes), made empty or unrecognized `MarkdownOptions.HTMLInput` values fail closed by escaping raw HTML, and fixed quadratic `renderText` sibling scanning.
- Eliminated quadratic allocation and CPU paths in `str.Markdown` bare autolinks and bounded GFM tables to 100,000 cells by default.

## [0.1.0] - 2026-12-06

### Added

- Initial release with `php`, `arr`, `js`, `str`, `number`, and `carbon` formatting packages.
- Optional `laravel` view adapter for `go.laravel.com`.
- Formatting fixtures replayed on PHP 8.4 with ICU 72 and 76 and PHP 8.5 with ICU 76.
- Two documented differences from PHP: UUIDv7 increments entropy by one and
  Go has no runtime `Str::macro` registry. Custom Carbon translators are planned.
