# Troubleshooting

Common pitfalls with PHP vs ICU rounding, pre-scaled percentages, option struct zero values, PhpArray vs stdClass, Carbon locales, and template helpers.

## Error reference (`format.Error` and sentinels)

Match errors from any subpackage with `errors.Is(err, format.Err...)` or inspect `(*format.Error).Kind()`:

| Sentinel | `ErrorKind` | When it happens | Fix |
| --- | --- | --- | --- |
| `format.ErrInvalidArgument` | `KindInvalidArgument` | Invalid format specifier, locale ID, timezone, regex delimiter, zero step in `number.Pairs`, or invalid date string | Validate format/locale inputs before calling or inspect `err.Error()` |
| `format.ErrTypeError` | `KindTypeError` | Incompatible `php.PhpValue` kind passed to a PHP helper | Pass a typed `format.PhpNumber` or `php.PhpValue` |
| `format.ErrArgumentCount` | `KindArgumentCount` | Too few arguments for a `php.Sprintf` / `php.Vprintf` format string | Supply an argument for every placeholder |
| `format.ErrJSONException` | `KindJSONException` | Non-finite float, invalid UTF-8 without substitution flag, or depth overflow in `php.JSONEncode` | Pass JSON flags (such as `php.JSONPartialOutputOnError`) or sanitize inputs |
| `format.ErrArrayIndexOverflow` | `KindArrayIndexOverflow` | Appending to a `*php.PhpArray` whose highest integer key is `math.MaxInt64` | Use string keys or bounded indexes |
| `format.ErrUnsupported` | `KindUnsupported` | Unsupported regex modifier, encoding, or ICU locale rule set | Check supported flags/locales or use Go-native alternatives |
| `format.ErrLimitExceeded` | `KindLimitExceeded` | Output exceeded `Limits.MaxOutputBytes`, collection exceeded item limit, depth reached `ArrayDepthLimit`, or regex exceeded budget | Raise `Limits` deliberately or paginate input |
| `format.ErrWriteFailed` | `KindWriteFailed` | Underlying `io.Writer` returned an error during `php.Fprintf` / write | Inspect the underlying writer error |

## `number.Format` and `php.NumberFormat` round halves differently

**Symptom:** `number.Format(format.Float(2.5), number.WithPrecision(0))` returns `"2"` and `number.Abbreviate(format.Int(1250000), number.WithPrecision(1))` returns `"1.2M"`, whereas `php.NumberFormat(format.Float(2.5), 0)` returns `"3"` and `php.NumberFormat(format.Float(1.005), 2)` returns `"1.01"`.

**Cause:** Laravel's `Number` helpers delegate to ICU `NumberFormatter` (half-to-even / banker's rounding), while PHP's built-in `number_format()` uses half-away-from-zero. Go's own `fmt.Sprintf("%.2f", 1.005)` prints `"1.00"` because `1.005` in IEEE 754 is slightly below `1.005`.

**Fix:** Pick the package that matches the PHP call you are porting — `php.NumberFormat` (or `{{number_format ...}}`) for PHP `number_format()`, and `number.Format` (or `{{number_decimal ...}}`) for `Illuminate\Support\Number`.

## `number.Percentage` outputs `0.1%` instead of `12.5%`

**Symptom:** Passing `0.125` to `number.Percentage` produces `"0%"` or `"0.1%"` instead of `"12.5%"`.

**Cause:** Matching Laravel's `Number::percentage()`, `number.Percentage` takes the already-scaled percentage (`12.5`), then divides by `100` internally before passing it to the ICU percent pattern.

**Fix:** Pass `format.Float(12.5)` for `12.5%` (or multiply a ratio by `100` first).

## `number.Pairs` returns `[0,4] [5,9] [10,10]` instead of `[0,5] [5,10]`

**Symptom:** `number.Pairs(format.Int(10), format.Int(5))` emits three pairs ending at `4`, `9`, and `10`.

**Cause:** Matching Laravel's `Number::pairs(10, 5)`, the default offset is `1` so adjacent inclusive buckets do not overlap.

**Fix:** Pass `number.WithOffset(format.Int(0))` when you want contiguous half-open boundaries (`[0,5] [5,10]`).

## Large integers lose their last digit

**Symptom:** Formatting `9007199254740993` prints `"9,007,199,254,740,992"`.

**Cause:** Converting a 64-bit integer to `float64` loses precision above `2^53` (`9007199254740992`).

**Fix:** Pass `format.Int(9007199254740993)` instead of `format.Float(...)`.

## `str.Slug` stops transliterating accents when `SlugOptions` is passed

**Symptom:** `str.Slug("Café & tea", str.SlugOptions{Separator: "_"})` drops `"é"` and returns `"caf_tea"` instead of `"cafe_tea"`.

**Cause:** In Go, omitted struct fields take their zero value, so `SlugOptions.Language` becomes `""`, which disables transliteration (matching PHP's `Str::slug($s, '_', null)`).

**Fix:** Set `Language: "en"` (or another supported language code) whenever you construct `str.SlugOptions`:

```go
str.Slug("Café & tea", str.SlugOptions{
	Separator: "_",
	Language:  "en",
})
```

## `str.Markdown` collapses soft line breaks when `MarkdownOptions` is passed

**Symptom:** `str.Markdown("line 1\nline 2", str.MarkdownOptions{HTMLInput: "strip"})` renders `"<p>line 1line 2</p>\n"` with no newline between lines.

**Cause:** The Go zero value of `MarkdownOptions.SoftBreak` is `""`.

**Fix:** Set `SoftBreak: "\n"` (or `"<br />\n"`) whenever you construct `str.MarkdownOptions` explicitly.

## `str.Limit` cuts CJK or emoji strings earlier than expected

**Symptom:** `str.Limit("東京タワー", 4, str.LimitOptions{End: "…"})` returns `"東京…"` (2 runes) instead of 4 runes.

**Cause:** `str.Limit` follows PHP's `mb_strimwidth` East Asian display-width rules where full-width characters count as width 2, not rune or byte count.

**Fix:** Choose the width limit in display columns, or use `str.Substr` / `str.Take` when you want character counts instead of display width.

## `php.Sprintf` re-reads argument 1 after positional placeholders

**Symptom:** `php.Sprintf("%2$s: %1$04d (%.1f%%)", 42, "Invoice", 21.0)` prints `"Invoice: 0042 (42.0%)"` instead of `"(21.0%)"`.

**Cause:** Matching PHP's `sprintf()`, numbered placeholders (`%2$s`, `%1$04d`) do not advance the unnumbered sequential argument index, so the subsequent `%.1f` reads argument 1 (`42`).

**Fix:** Number every placeholder explicitly when using positional arguments: `php.Sprintf("%2$s: %1$04d (%3$.1f%%)", 42, "Invoice", 21.0)`.

## `arr.Get` returns the fallback on `php.NewObject(...)`

**Symptom:** `arr.Get(php.NewObject(...), "meta.region", "US")` always returns `"US"`.

**Cause:** `php.NewObject` constructs a PHP `stdClass` (`php.KindObject`). Matching Laravel's `Arr::accessible(new stdClass())`, `arr.Get` only traverses `php.KindArray` values.

**Fix:** Build ordered associative arrays with `php.NewArray()` and `.Insert(php.StringKey(...), ...)`, pass `associative = true` to `php.JSONDecodeWith`, or pass a Go `map[string]any` when lexical key order is acceptable.

## Go map keys come out in alphabetical order instead of insertion order

**Symptom:** `php.HTTPBuildQuery(map[string]any{"sort": "created_at", "page": 2})` outputs `"page=2&sort=created_at"`.

**Cause:** Go maps do not retain insertion order, so `php.Value` sorts string-keyed Go maps lexically for deterministic results.

**Fix:** Construct a `*php.PhpArray` with `php.NewArray()` and call `.Insert(php.StringKey("sort"), "created_at")` followed by `.Insert(php.StringKey("page"), 2)`.

## Carbon locale falls back to English

**Symptom:** `carbon.TranslatedFormat` or `carbon.DiffForHumans` with a regional locale such as `"nl_BE"` or `"fr_CA"` renders in English instead of the requested locale.

**Cause:** Default builds bundle the 28 most common Carbon locales (`ar`, `cs`, `da`, `de`, `el`, `en`, `en_GB`, `es`, `fi`, `fr`, `he`, `hi`, `id`, `it`, `ja`, `ko`, `nb`, `nl`, `pl`, `pt`, `pt_BR`, `ru`, `sv`, `th`, `tr`, `uk`, `vi`, `zh_CN`).

**Fix:** Build and test with `-tags carbon_locale_all` to embed all 824 Carbon locales:

```sh
go build -tags carbon_locale_all ./...
```

## `carbon.DiffForHumans` prints `"before"` instead of `"ago"`

**Symptom:** `carbon.DiffForHumans(a, b, true)` returns `"1 hour before"` instead of `"1 hour ago"`.

**Cause:** Setting the third argument `explicitOther` to `true` matches `$a->diffForHumans($b)` (comparison between two dates, using `"before"`/`"after"`). Setting it to `false` matches `$a->diffForHumans()` (relative to now, using `"ago"`/`"from now"`).

**Fix:** Pass `false` as the third argument when comparing against the current clock, or override `carbon.HumanOptions{Syntax: carbon.DiffRelativeToNow}`.

## `SetTimezone` changed the wall clock time unexpectedly

**Symptom:** Calling `utcDate.SetTimezone("Europe/Brussels")` turns `09:00 UTC` into `10:00 CET`, when you wanted `09:00 CET`.

**Cause:** `SetTimezone` preserves the instant in time and converts its civil representation to the new zone.

**Fix:** Call `utcDate.ShiftTimezone("Europe/Brussels")` to keep the `09:00` wall clock and reinterpret it in Brussels time.

## Regex or repeat helpers fail with `format.ErrLimitExceeded` or `format.ErrUnsupported`

**Symptom:** `php.PregSplit`, `str.Match`, or `php.StrRepeat` returns an error matching `format.ErrLimitExceeded` or `format.ErrUnsupported`.

**Cause:** Fallible helpers enforce `format.DefaultLimits()` (8 MiB output, 100,000 collection items, 512 nested array levels) and a time-bounded PCRE subset; PCRE recursive subroutines or unbounded backtracking are rejected by design.

**Fix:** Check `errors.Is(err, format.ErrLimitExceeded)` or `errors.Is(err, format.ErrUnsupported)`. For trusted large inputs, pass a larger `format.Limits` (or `format.UnlimitedLimits()`) via the `*WithLimits` variant, and keep patterns within the supported PCRE subset.

## `{{js .State}}` produces broken JavaScript or a template error

**Symptom:** Writing `const state = "{{js .State}}";` breaks JS syntax, or passing an arbitrary Go struct returns an error.

**Cause:** `{{js .State}}` returns a complete JavaScript expression (`'...'` for strings, `JSON.parse('...')` for objects/arrays) with `template.JS` typing, and accepts PHP-compatible values (scalars, slices, string-keyed maps, `*php.PhpArray`, or `php.AsPhpValue`).

**Fix:** Omit outer quotes — write `const state = {{js .State}};` — and pass a supported type or implement `php.AsPhpValue`.

## `laravel.New` fails when registering `formatting.Package(...)`

**Symptom:** `laravel.New` returns an error immediately on startup.

**Cause:** Passing a `nil` option, `WithClock(nil)`, `WithTimezone("")`, or an unrecognized IANA timezone name (or running in a minimal container without tzdata) makes `Package(...)` return a registration error during `Register`.

**Fix:** Pass a valid IANA timezone such as `"Europe/Brussels"` or `"UTC"`, and import `_ "time/tzdata"` in distroless containers that lack `/usr/share/zoneinfo`.

## Next steps

- [Getting started](getting-started.md) — install the module and register `formatting.Package(...)`.
- [API reference](api-reference.md) — index of all exported functions, types, and options.
- [Migrating from PHP](migrating-from-php.md) — call mapping and key PHP-to-Go semantic differences.
- [Cookbook](cookbook.md) — compiled recipes covering locales, Carbon periods, and templates.
- [Parity](parity.md) — tested `illuminate/support` 13.39.0 coverage and intentional divergences.
