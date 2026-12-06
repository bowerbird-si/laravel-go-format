# Numbers

Use number for Laravel's locale-aware decimal, currency, percentage and file size formatting, and php for number_format.

```go
number.Percentage(format.Float(12.5), number.WithPrecision(1)) // "12.5%"
number.FileSize(format.Int(2048))                              // "2 KB"
```

`Percentage` takes the already scaled number, so pass `12.5` for
`12.5%`. The default Number context is English, USD and ICU 72.
`number.NewLocale("fr", number.ICU76)` returns a separate context and
reports an error for an unsupported locale. Use `locale.WithCurrency("EUR")`
to change its default without changing other callers.

Use `php.NumberFormat` for PHP's half-away-from-zero formatting, or
`number.Format` for locale decimal formatting with ICU's half-even
rounding. `format.PhpNumber` preserves the input's integer or floating
type. For localized input, use the context's `Parse`, `ParseInt` or
`ParseFloat` and check the returned boolean.

Views offer `number_format`, `number_decimal`, `number_currency`,
`number_percentage`, `number_file_size` and `number_abbreviate`.
Only `number_format` always uses PHP's default separators.
