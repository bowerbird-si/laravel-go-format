# Numbers

Use number for value-scoped ICU decimal, currency, percentage, file size and human formatting, and php.NumberFormat when you need PHP's rounding and separators.

## `format.PhpNumber`: preserving int vs float

PHP formats 64-bit integers and IEEE 754 floats differently (`9007199254740993` loses its last digit in `float64` but stays exact as `int64`). Wrap Go numbers explicitly before calling `number` or `php`:

```go
format.Int(9007199254740993)        // exact int64
format.Float(1234.5)                // float64
format.Uint64(42)                   // int64 up to MaxInt64, float64 above
n, ok := format.FromNumericString(" 12.50 ")
```

## Value-scoped locales (`number.Locale`)

Package-level functions (`number.Format`, `number.Currency`, `number.Percentage`, etc.) use the default context: English (`"en"`), `"USD"`, and `number.ICU72` (ICU 72.1).

Unlike PHP's global `Number::useLocale`, `number.Locale` is an immutable value. Construct one per locale and reuse it safely across concurrent requests without mutating other callers:

```go
de, err := number.NewLocale("de", number.ICU76)
if err != nil {
	return err
}
de = de.WithCurrency("EUR")

amount, ok := de.Currency(format.Float(1234.5), "")          // "1.234,50\u00a0€", true
tax := de.Percentage(format.Float(21), number.WithPrecision(1)) // "21,0\u00a0%"
```

- `number.NewLocale(id, icu)` accepts ICU locale IDs with either underscores or hyphens (`"fr-ch"`, `"en_IN"`) and returns `format.ErrUnsupported` if the locale or snapshot is not bundled.
- Choose `number.ICU72` (ICU 72.1) or `number.ICU76` (ICU 76.1) to match the ICU version your PHP reference runtime uses (for example, ICU 76 uses narrow no-break spaces `\u202f` in French grouping).
- `locale.WithCurrency("EUR")` returns a new `Locale` with `"EUR"` as the default when callers pass `""` or `"0"` as the currency code.

## Formatting helpers and options

| Function / method | Purpose | Example (`en` / `USD`) |
| --- | --- | --- |
| `Format(n, opts...)` | Locale decimal formatting (up to 3 fraction digits by default). | `Format(format.Float(1234.5))` -> `"1,234.5"` |
| `Currency(n, code, opts...)` | Currency formatting (`(string, bool)`). | `Currency(format.Float(1234.5), "JPY")` -> `"¥1,234", true` |
| `Percentage(n, opts...)` | Pre-scaled percentage (`12.5` means `12.5%`). | `Percentage(format.Float(12.5), WithPrecision(1))` -> `"12.5%"` |
| `FileSize(n, opts...)` | Byte magnitudes (`B`, `KB`, `MB`, ...). | `FileSize(format.Int(2048), WithPrecision(1))` -> `"2.0 KB"` |
| `Abbreviate(n, opts...)` | Compact suffixes (`K`, `M`, `B`, `T`). | `Abbreviate(format.Int(1250000), WithPrecision(1))` -> `"1.2M"` |
| `ForHumans(n, opts...)` | Spelled or abbreviated large magnitudes. | `ForHumans(format.Int(1000))` -> `"1 thousand"` |
| `Summarize(n, opts...)` | Custom exponent-to-suffix map via `WithUnits`. | `Summarize(format.Int(1000), WithUnits(map[int]string{3: " k"}))` -> `"1 k"` |
| `Ordinal(n)` | Numeric ordinal (`(string, error)`). | `Ordinal(format.Int(3))` -> `"3rd"` |
| `Spell(n, opts...)` | Spelled-out words (`WithAfter`, `WithUntil`). | `Spell(format.Int(42))` -> `"forty-two"` |
| `SpellOrdinal(n)` | Spelled-out ordinal (`(string, error)`). | `SpellOrdinal(format.Int(3))` -> `"third"` |
| `Clamp(n, min, max)` | Clamps `n` to `[min, max]`. | `Clamp(format.Int(15), format.Int(0), format.Int(10))` -> `10` |
| `Trim(n)` | Removes trailing zero decimals from floats. | `Trim(format.Float(12.0))` -> `12` |
| `Pairs(to, by, opts...)` | Generates range pairs (`WithStart`, `WithOffset`, `WithLimits`). | `Pairs(format.Int(10), format.Int(5))` |

Available `number.Option` constructors:

- `WithPrecision(digits)` — fixed fractional digits.
- `WithMaxPrecision(digits)` — maximum fractional digits (takes precedence over `WithPrecision` where Laravel accepts both).
- `WithAbbreviation(enabled)` — toggles short suffixes (`"1K"`) on `ForHumans`.
- `WithUnits(units)` — custom exponent map for `Summarize`.
- `WithAfter(after)` / `WithUntil(until)` — inclusive thresholds outside which `Spell` returns digits instead of words.
- `WithStart(n)` / `WithOffset(n)` / `WithLimits(limits)` — range bounds and item limits for `Pairs`.

## Parsing localized input

Parse formatted numbers back with `Parse`, `ParseInt` or `ParseFloat` on the package or on a specific `number.Locale`, and always check the returned `ok` boolean:

```go
parsed, ok := de.ParseFloat("1.234,50") // 1234.5, true
whole, ok := number.Parse("12.9", number.ParseInt64) // format.Int(12), true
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
