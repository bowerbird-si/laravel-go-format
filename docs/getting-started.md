# Getting started

Install laravel-go-format in Go 1.27 or later, call the standalone formatting packages directly, or register the Laravel for Go view adapter.

```sh
go get github.com/bowerbird-si/laravel-go-format@v0.1.0
```

## Quick example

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

CI executes this snippet in [example_test.go](../example_test.go).

## Package layout

Every package below except `laravel` has zero dependency on `go.laravel.com`:

| Import path | Purpose | Guide |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-format` | Shared `PhpNumber`, typed `*Error` + sentinel errors, and `Limits` budgets. | [API reference](api-reference.md#root-package-format) |
| `.../str` | Laravel `Str` and immutable `Stringable` (`str.Of(...)`) helpers. | [Strings](strings.md) |
| `.../arr` | Laravel `Arr::accessible`, `Arr::get`, `Arr::join`, and `Collection::join`. | [Strings](strings.md#array-lookups-and-joins-arr) |
| `.../number` | Value-scoped ICU 72 / ICU 76 `Number` formatting and localized parsing. | [Numbers](numbers.md) |
| `.../carbon` | Immutable `carbon.DateTime`, `Interval`, `Period`, PHP tokens, and `DiffForHumans`. | [Dates](dates.md) |
| `.../php` | PHP `number_format`, `round`, `sprintf`, `preg_split`, byte strings, ordered `PhpArray`, and JSON. | [PHP functions](php-functions.md) |
| `.../js` | Laravel `Js::from` expression encoder (`js.From`). | [PHP functions](php-functions.md#json-and-jsfrom-laravel-jsfrom--blade-js) |
| `.../laravel` | Optional `laravel.Package(...)` registering 16 helpers in Laravel for Go views. | [Laravel views](#laravel-views) |

## Core types: `PhpNumber`, limits and errors

### `format.PhpNumber`

PHP distinguishes 64-bit signed integers from IEEE 754 floats when formatting large numbers (`9007199254740993` keeps every digit as an integer, whereas `float64` rounds it to `9007199254740992`). Construct `format.PhpNumber` values explicitly before passing them to `number` or `php` numeric helpers:

```go
exact := format.Int(9007199254740993)             // exact 64-bit signed int
price := format.Float(1234.5)                     // IEEE 754 float64
unsigned := format.Uint64(42)                     // int64 up to math.MaxInt64, float64 above
parsed, ok := format.FromNumericString(" 12.50 ") // follows PHP is_numeric() rules
```

Inspect values with `n.IsInt()`, `n.IsFloat()`, `n.Int64()`, `n.Float64()`, and `n.String()`.

### Resource budgets (`format.Limits`)

Fallible helpers enforce `format.DefaultLimits()` (`MaxOutputBytes: 8 MiB`, `MaxCollectionItems: 100,000`) and cap nested PHP arrays at `format.ArrayDepthLimit` (`512`, checked via `format.CheckArrayDepth(depth)`). Variants ending in `WithLimits` accept a tighter `format.Limits` budget for untrusted input or `format.UnlimitedLimits()` for trusted batch jobs:

```go
tight := format.Limits{
	MaxOutputBytes:     32,
	MaxCollectionItems: 5,
}
if _, err := php.StrRepeatWithLimits("abcd", 16, tight); errors.Is(err, format.ErrLimitExceeded) {
	// Blocked before allocating beyond the budget.
}
```

### Typed errors and sentinels

All typed formatting failures wrap `*format.Error` and match sentinel errors via `errors.Is`. Use `errors.As` to read `fmtErr.Kind()` and `fmtErr.Message()`:

| Sentinel error | `ErrorKind` | Meaning |
| --- | --- | --- |
| `format.ErrInvalidArgument` | `KindInvalidArgument` | Invalid argument or PHP `ValueError`. |
| `format.ErrTypeError` | `KindTypeError` | Unsupported type for a PHP operation. |
| `format.ErrArgumentCount` | `KindArgumentCount` | Missing arguments for a format string. |
| `format.ErrJSONException` | `KindJSONException` | JSON encoding or decoding failure. |
| `format.ErrArrayIndexOverflow` | `KindArrayIndexOverflow` | PHP array append past `math.MaxInt64`. |
| `format.ErrUnsupported` | `KindUnsupported` | Valid PHP feature outside this port's scope (for example, an unsupported ICU locale). |
| `format.ErrLimitExceeded` | `KindLimitExceeded` | Output byte, collection item, array depth, or regex budget exceeded. |
| `format.ErrWriteFailed` | `KindWriteFailed` | An `io.Writer` returned an error. |

## Laravel views

Register the adapter in `laravel.Options.Packages` passed to `laravel.New`:

```go
import (
	formatting "github.com/bowerbird-si/laravel-go-format/laravel"
	"github.com/bowerbird-si/laravel-go-format/number"
	"go.laravel.com"
)

fr, err := number.NewLocale("fr", number.ICU76)
if err != nil {
	return err
}

packages := []laravel.Package{
	formatting.Package(
		formatting.WithTimezone("Europe/Brussels"),
		formatting.WithNumberLocale(fr.WithCurrency("EUR")),
	),
}
```

### Adapter options

- `formatting.WithTimezone(name)` — sets the display and default parsing IANA timezone for Carbon view helpers (default: `"UTC"`). Invalid or empty names fail `laravel.New`.
- `formatting.WithNumberLocale(locale)` — sets the ICU locale, snapshot and default currency for `number_*` view helpers (default: English, USD, `number.ICU72`). Does not change `number_format`.
- `formatting.WithClock(fn)` — overrides the reference clock `func(context.Context) time.Time` used by `carbon_now`, relative `carbon_parse`, and `carbon_diff_for_humans` (default: Laravel's `date.Now`).

### Template helpers

The adapter registers 16 helpers in `html/template`. Your own `laravel.Options.ViewFuncs` can override any helper name without modifying the package:

| Helper | Arguments | Notes |
| --- | --- | --- |
| `number_format` | `(value [, decimals])` | Always uses PHP's `.` / `,` separators and half-away-from-zero rounding. |
| `number_decimal` | `(value [, precision])` | Uses the configured `number.Locale` and ICU half-even rounding. |
| `number_currency` | `(value [, code])` | Uses the configured locale and default currency when `code` is omitted. |
| `number_percentage` | `(value [, precision])` | Expects a pre-scaled percentage (`12.5` for `12.5%`). |
| `number_file_size` | `(bytes [, precision])` | Formats byte counts (`KB`, `MB`, `GB`, ...). |
| `number_abbreviate` | `(value [, precision])` | Formats compact magnitudes (`1.2K`, `1.2M`). |
| `str_slug` | `(text)` | Default English slug with `-` separator. |
| `str_headline` | `(text)` | Splits snake, kebab and camel case into words. |
| `str_title` | `(text)` | Title-cases each word. |
| `str_limit` | `(text, width [, end])` | Truncates by East Asian display width (default suffix `"..."`). |
| `str_plural` | `(word [, count])` | English pluralization with optional numeric count. |
| `carbon_now` | `()` | Current `carbon.DateTime` from the configured clock and timezone. |
| `carbon_parse` | `(text)` | Parses a date string relative to `carbon_now` in the configured timezone. |
| `carbon_format` | `(date, pattern)` | Accepts `carbon.DateTime`, `time.Time` or date string with PHP date tokens. |
| `carbon_diff_for_humans` | `(date [, other])` | Uses `"ago"`/`"from now"` with one arg, `"before"`/`"after"` with two. |
| `js` | `(value)` | Returns a safe `template.JS` expression (`Js::from`) for inline scripts. |

```html
<h1>{{str_headline .Title}}</h1>
<p>{{number_currency .Total}} ({{number_format .Total 2}})</p>
<time>{{carbon_format .IssuedAt "Y-m-d H:i"}} — {{carbon_diff_for_humans .IssuedAt}}</time>
<script>const state = {{js .State}};</script>
```

Pass a PHP-compatible value (scalar, slice, string-keyed map, `*php.PhpArray`, or `php.AsPhpValue`) to `js`, and place `{{js .State}}` directly in JavaScript expression position without surrounding quotes. All string, number and date helpers return plain `string` values for `html/template` to auto-escape. See [laravel/example_test.go](../laravel/example_test.go) for runnable template examples.

## Next steps

- [Strings](strings.md), [Numbers](numbers.md), [Dates](dates.md), and [PHP functions](php-functions.md) — detailed package guides.
- [API reference](api-reference.md) — index of all exported functions, types, and options.
- [Migrating from PHP](migrating-from-php.md) — PHP-to-Go lookup table and semantic shifts.
- [Cookbook](cookbook.md) — compiled recipes for standalone Go and Laravel for Go templates.
- [Troubleshooting](troubleshooting.md) — `format.Error` sentinels, rounding, locales, and `{{js}}` pitfalls.
