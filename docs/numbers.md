# Numbers

Use number for value-scoped ICU decimal, currency, percentage, file size, spelling, and human formatting, and php.NumberFormat for PHP rounding.

Runnable examples for every helper live in [number/example_test.go](../number/example_test.go).

## `format.PhpNumber`: preserving int vs float

PHP formats 64-bit integers and IEEE 754 floats differently (`9007199254740993` loses its last digit in `float64` but stays exact as `int64`). Wrap Go numbers explicitly before calling `number` or `php`:

```go
format.Int(9007199254740993)        // exact int64
format.Float(1234.5)                // float64
format.Uint64(42)                   // int64 up to math.MaxInt64, float64 above
n, ok := format.FromNumericString(" 12.50 ")
```

## Value-scoped locales (`number.Locale`)

Package-level functions (`number.Format`, `number.Currency`, `number.Percentage`, etc.) use the default context: English (`"en"`), `"USD"`, and `number.ICU72` (ICU 72.1). Inspect those defaults with `number.DefaultLocale()` and `number.DefaultCurrency()`.

Unlike PHP's global `Number::useLocale` and `Number::useCurrency`, `number.Locale` is an immutable value. Construct one per locale and reuse it safely across concurrent requests without mutating other callers:

```go
de, err := number.NewLocale("de", number.ICU76)
if err != nil {
	return err
}
de = de.WithCurrency("EUR")

amount, ok := de.Currency(format.Float(1234.5), "")              // "1.234,50\u00a0€", true
tax := de.Percentage(format.Float(21), number.WithPrecision(1))  // "21,0\u00a0%"
```

- `number.NewLocale(id, icu)` accepts ICU locale IDs with either underscores or hyphens (`"fr-ch"`, `"en_IN"`) and returns `format.ErrUnsupported` if the locale or snapshot is not bundled.
- Choose `number.ICU72` (ICU 72.1) or `number.ICU76` (ICU 76.1) to match the ICU version your PHP reference runtime uses (check the version string with `icu.Version()`).
- `locale.WithCurrency("EUR")` returns a new `Locale` with `"EUR"` as the default currency when callers pass `""` or `"0"` as the currency code.
- Regional grouping rules follow ICU data directly: for example, `en_IN` formats `format.Int(1234567)` as `"12,34,567"`.

## Formatting helpers and options

Every formatting and parsing helper exists both at the package level (using `en` / `USD` / `ICU72`) and as a method on `number.Locale`:

| Function / method | Purpose | Example (`en` / `USD`) |
| --- | --- | --- |
| `Format(n, opts...)` | Locale decimal formatting (up to 3 fraction digits by default). | `Format(format.Float(1234.5))` -> `"1,234.5"` |
| `Currency(n, code, opts...)` | Currency formatting (`(string, bool)`). | `Currency(format.Float(1234.5), "JPY")` -> `"¥1,234", true` |
| `Percentage(n, opts...)` | Pre-scaled percentage (`12.5` means `12.5%`). | `Percentage(format.Float(12.5), WithPrecision(1))` -> `"12.5%"` |
| `FileSize(n, opts...)` | Byte magnitudes (`B`, `KB`, `MB`, ...). | `FileSize(format.Int(2048), WithPrecision(1))` -> `"2.0 KB"` |
| `Abbreviate(n, opts...)` | Compact suffixes (`K`, `M`, `B`, `T`). | `Abbreviate(format.Int(1250000), WithPrecision(1))` -> `"1.2M"` |
| `ForHumans(n, opts...)` | Spelled or abbreviated large magnitudes. | `ForHumans(format.Int(1000))` -> `"1 thousand"` |
| `Summarize(n, opts...)` | Custom exponent-to-suffix map via `WithUnits`. | `Summarize(format.Int(1500), WithUnits(map[int]string{3: " k"}), WithMaxPrecision(2))` -> `"1.5 k"` |
| `Ordinal(n)` | Numeric ordinal (`(string, error)`). | `Ordinal(format.Int(3))` -> `"3rd"` |
| `Spell(n, opts...)` | Spelled-out words (`WithAfter`, `WithUntil`). | `Spell(format.Int(42))` -> `"forty-two"` |
| `SpellOrdinal(n)` | Spelled-out ordinal (`(string, error)`). | `SpellOrdinal(format.Int(3))` -> `"third"` |
| `Clamp(n, min, max)` | Clamps `n` to `[min, max]`. | `Clamp(format.Int(15), format.Int(0), format.Int(10))` -> `10` |
| `Trim(n)` | Removes trailing zero decimals from floats (`12.0` becomes `format.Int(12)`). | `Trim(format.Float(12.0))` -> `12` |
| `Pairs(to, by, opts...)` | Generates range pairs (`WithStart`, `WithOffset`, `WithLimits`). | `Pairs(format.Int(10), format.Int(5))` -> `[0,4] [5,9] [10,10]` |

### Functional options (`number.Option`)

- `WithPrecision(digits)` — fixed fractional digits (`Format`, `Currency`, `Percentage`, `FileSize`, `Abbreviate`, `ForHumans`, `Summarize`).
- `WithMaxPrecision(digits)` — maximum fractional digits (takes precedence over `WithPrecision` where Laravel accepts both).
- `WithAbbreviation(enabled)` — switches `ForHumans` to compact suffixes (`"1.23M"` instead of `"1.23 million"`).
- `WithUnits(units)` — custom `map[int]string` exponent-to-suffix map for `Summarize`.
- `WithAfter(after)` / `WithUntil(until)` — thresholds for `Spell`: values at or below `after` or at or above `until` return formatted digits instead of words.
- `WithStart(n)` / `WithOffset(n)` / `WithLimits(limits)` — range bounds and item cap for `Pairs`. Matching Laravel's `Number::pairs`, `WithOffset` defaults to `1` (`[0,4] [5,9] [10,10]`); pass `WithOffset(format.Int(0))` for contiguous half-open ranges (`[0,5] [5,10]`).

### Units, spelling and range examples

```go
fmt.Println(number.FileSize(format.Int(2048), number.WithPrecision(1)))            // 2.0 KB
fmt.Println(number.Abbreviate(format.Int(1250000), number.WithPrecision(1)))       // 1.2M
fmt.Println(number.ForHumans(format.Int(1250000), number.WithMaxPrecision(2)))     // 1.25 million
fmt.Println(number.Summarize(format.Int(1500), number.WithUnits(map[int]string{3: " k"}), number.WithMaxPrecision(2))) // 1.5 k

ord, _ := number.Ordinal(format.Int(3))       // "3rd"
spelled, _ := number.Spell(format.Int(42))    // "forty-two"
spelledOrd, _ := number.SpellOrdinal(format.Int(3)) // "third"
fmt.Println(ord, spelled, spelledOrd)
```

Clamp values, strip trailing decimal zeroes, and split pagination or histogram ranges with `Clamp`, `Trim` and `Pairs`:

```go
clamped := number.Clamp(format.Int(15), format.Int(0), format.Int(10)) // 10
trimmed := number.Trim(format.Float(12.0))                             // 12 (exact int64)

disjoint, _ := number.Pairs(format.Int(10), format.Int(5))
// [0,4] [5,9] [10,10]

contiguous, _ := number.Pairs(format.Int(10), format.Int(5), number.WithOffset(format.Int(0)))
// [0,5] [5,10]
```

## Parsing localized input

Parse formatted numbers back with `Parse`, `ParseInt`, or `ParseFloat` on the package or on a specific `number.Locale`, and always check the returned `ok` boolean:

```go
parsed, ok := de.ParseFloat("1.234,50")              // 1234.5, true
whole, ok := de.ParseInt("1.234")                    // 1234, true
truncated, ok := number.Parse("12.9", number.ParseInt64) // format.Int(12), true
```

`number.Parse` accepts `number.ParseDouble` (default) or `number.ParseInt64` (`number.ParseType`).

## Rounding: `number` (ICU) vs `php.NumberFormat`

Choose the package based on which PHP function you are porting:

| Behavior | `number.Format` / `Currency` / `Abbreviate` | `php.NumberFormat` |
| --- | --- | --- |
| PHP source | `Illuminate\Support\Number` (ICU `NumberFormatter`) | Built-in `number_format()` |
| Tie rounding | **Half-to-even** (`2.5` -> `"2"`, `1.25M` -> `"1.2M"`) | **Half-away-from-zero** (`2.5` -> `"3"`, `1.005` -> `"1.01"`) |
| Separators | Locale-driven (`,` / `.` / `\u00a0` / `\u202f`) | Fixed `.` and `,` (or custom via `NumberFormatWith`) |
| View helpers | `number_decimal`, `number_currency`, `number_percentage`, `number_file_size`, `number_abbreviate` | `number_format` |

```go
icuHalfEven := number.Format(format.Float(2.5), number.WithPrecision(0)) // "2"
phpHalfUp, _ := php.NumberFormat(format.Float(2.5), 0)                   // "3"
```

## Laravel view helpers

Register `formatting.WithNumberLocale(locale)` in `formatting.Package(...)` to configure `number_decimal`, `number_currency`, `number_percentage`, `number_file_size`, and `number_abbreviate` across templates without affecting PHP's `number_format`.
