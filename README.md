# laravel-go-format

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-format/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-format/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-format) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-format/) [![PHP parity: core](https://img.shields.io/badge/parity-core%20%C2%B7%20171%2C399%20fixtures-green?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`illuminate/support`](https://github.com/illuminate/support): format strings, numbers, dates and JavaScript values in Go and Laravel for Go.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-format
```

```go
package main

import (
	"fmt"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/php"
	"github.com/bowerbird-si/laravel-go-format/str"
)

func main() {
	slug := str.Slug("Café & tea")
	amount, err := php.NumberFormat(format.Float(1234.5), 2)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(slug, amount)
	// cafe-tea 1,234.50
}
```

CI runs the same calls in [the quick start example](example_test.go).

## PHP parity

<!-- kit:parity -->
Follows [illuminate/support](https://github.com/illuminate/support) 13.39.0 (commit `3802ddec536f`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| core | 483 | 469 | 13 | 1 | 171,399 | 2026-12-07 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-format/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

The matrix covers the formatting inventory pinned from `laravel-rust-format`,
including the 11 global `Str` generator factory and freeze hooks recorded as
deliberate differences.

The Go tests replay all 171,399 fixture results from 26 groups across the three
PHP and ICU runtimes, including all 750 block and 748 inline Markdown fixtures
with zero differences.

## Differences from PHP

- UUIDv7 increments entropy by one within a millisecond. The PHP library can use random increments.
- Global `Str` UUID, ULID, and random-string factory/sequence/freeze hooks are not exposed; Go takes explicit timestamps (`str.UUID7(at)`, `str.ULID(at)`) and keeps state caller-scoped.
- Go's Stringable methods are static. There is no runtime `Str::macro` registry.
- Custom Carbon translation catalogs are not available. The [parity guide](docs/parity.md) also explains regex and Markdown scope.

## Installation and configuration

The core packages do not import Laravel. The optional [view adapter](docs/getting-started.md#laravel-views)
registers helpers with Laravel for Go 0.7. It uses the app clock and UTC by default.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-format` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
144 tests · 171,399 PHP fixtures · 6 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-format`](https://github.com/bowerbird-si/laravel-rust-format) ([docs](https://oss.bowerbird.si/format/)): the Rust version of this package.
- [`goblade`](https://github.com/bowerbird-si/goblade) ([docs](https://oss.bowerbird.si/goblade/)): blade template engine for Go with built-in formatting helpers.
- [`laravel-go-credit-card`](https://github.com/bowerbird-si/laravel-go-credit-card) ([docs](https://oss.bowerbird.si/go-credit-card/)): credit card validation paired with currency formatting at checkout.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [illuminate/support](https://github.com/illuminate/support). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active. MIT licensed, see [LICENSE](LICENSE).

Community package, not affiliated with Laravel.
