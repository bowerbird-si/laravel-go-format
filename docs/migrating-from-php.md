# Migrating from PHP

Use this lookup table to map PHP and Laravel formatting calls to their Go package and Laravel for Go view helper equivalents.

## Before and after

PHP (Laravel `Str` / `Number` and PHP `number_format`):

```php
$heading = Str::of('  december_invoice  ')->trim()->headline()->toString();
$amount = number_format(1234.5, 2);
$size = Number::fileSize(2560, 1);
```

Go (`laravel-go-format`):

```go
heading := str.Of("  december_invoice  ").Trim().Headline().String()
amount, err := php.NumberFormat(format.Float(1234.5), 2)
size := number.FileSize(format.Int(2560), number.WithPrecision(1))
```

## Call mapping

| PHP / Laravel call | Go equivalent | Laravel for Go view |
| --- | --- | --- |
| `Str::slug($title)` | `str.Slug(title)` | `{{str_slug .Title}}` |
| `Str::slug($title, '_', 'en', ['&' => 'and'])` | `str.Slug(title, str.SlugOptions{Separator: "_", Language: "en", Dictionary: [][2]string{{"&", "and"}}})` | Format in Go |
| `Str::headline($value)` | `str.Headline(value)` | `{{str_headline .Title}}` |
| `Str::title($value)` | `str.Title(value)` | `{{str_title .Title}}` |
| `Str::limit($title, 24, '…')` | `str.Limit(title, 24, str.LimitOptions{End: "…"})` | `{{str_limit .Title 24 "…"}}` |
| `Str::plural('child', $n)` | `str.Plural("child", format.Int(n))` | `{{str_plural "child" .Count}}` |
| `Str::of($title)->trim()->headline()` | `str.Of(title).Trim().Headline().String()` | Format in Go |
| `Arr::get($data, 'meta.region', 'US')` | `arr.Get(data, "meta.region", "US")` | Format in Go |
| `Arr::join($items, ', ', ' and ')` | `arr.JoinWith(items, ", ", " and ")` | Format in Go |
| `number_format($x, 2)` | `php.NumberFormat(format.Float(x), 2)` | `{{number_format .Amount 2}}` |
| `round($x, 2, RoundingMode::HalfEven)` | `php.RoundWith(format.Float(x), 2, php.HalfEven)` | Format in Go |
| `sprintf('%2$s: %1$04d', 42, 'Invoice')` | `php.Sprintf("%2$s: %1$04d", 42, "Invoice")` | Format in Go |
| `preg_split('/[,;]+/', $s, -1, PREG_SPLIT_NO_EMPTY)` | `php.PregSplitWith("/[,;]+/", s, php.SplitOptions{Flags: php.PREG_SPLIT_NO_EMPTY})` | Format in Go |
| `http_build_query($params)` | `php.HTTPBuildQuery(params)` | Format in Go |
| `Number::format($x, 2)` | `number.Format(format.Float(x), number.WithPrecision(2))` | `{{number_decimal .Amount 2}}` |
| `Number::currency($x, 'EUR', 'de')` | `de.Currency(format.Float(x), "EUR")` | `{{number_currency .Amount "EUR"}}` |
| `Number::percentage($x, 1)` | `number.Percentage(format.Float(x), number.WithPrecision(1))` | `{{number_percentage .Rate 1}}` |
| `Number::fileSize($bytes, 1)` | `number.FileSize(format.Int(bytes), number.WithPrecision(1))` | `{{number_file_size .Bytes 1}}` |
| `Number::abbreviate($n, 1)` | `number.Abbreviate(format.Int(n), number.WithPrecision(1))` | `{{number_abbreviate .Count 1}}` |
| `Number::parseFloat('1.234,50', 'de')` | `de.ParseFloat("1.234,50")` | Format in Go |
| `Carbon::parse('next monday', 'Europe/Brussels')` | `carbon.Parse("next monday", "Europe/Brussels", now)` | `{{carbon_parse "next monday"}}` |
| `$date->format('Y-m-d H:i')` | `carbon.Format(date, "Y-m-d H:i")` | `{{carbon_format .Date "Y-m-d H:i"}}` |
| `$date->translatedFormat('l j F Y')` | `carbon.TranslatedFormat(date, "l j F Y", "nl")` | Format in Go |
| `$date->diffForHumans()` | `carbon.DiffForHumans(date, now, false)` | `{{carbon_diff_for_humans .Date}}` |
| `$date->diffForHumans($other)` | `carbon.DiffForHumans(date, other, true)` | `{{carbon_diff_for_humans .Date .Other}}` |
| `CarbonPeriod::create($start, '1 week', 3)` | `carbon.NewPeriod(start).WithInterval(step)` + `.WithRecurrences(3)` | Format in Go |
| `Js::from($data)->toHtml()` / `@js($data)` | `js.From(data, php.JSONNone, 512)` | `{{js .Data}}` |

## Key semantic shifts from PHP to Go

1. **No implicit type coercion.** Choose `format.Int(n)` or `format.Float(f)` explicitly so PHP's integer vs float formatting rules stay exact, and inspect every returned `error` or `ok` boolean.
2. **Value-scoped locales instead of global state.** Replace `Number::useLocale('de')` and `Number::useCurrency('EUR')` with `de, err := number.NewLocale("de", number.ICU76); de = de.WithCurrency("EUR")`. Passing `Locale` values is safe under concurrent Go HTTP handlers.
3. **Explicit clock and comparison mode in Carbon.** `carbon.Parse` and `carbon.DiffForHumans` take an explicit reference `carbon.DateTime` rather than reading global mutable test clocks; the `explicitOther` boolean selects `"ago"`/`"from now"` (`false`) vs `"before"`/`"after"` (`true`).
4. **Go `SlugOptions` zero values.** Passing `str.SlugOptions{Separator: "_"}` leaves `Language == ""`, which disables transliteration. Set `Language: "en"` whenever you want transliteration with custom options.
5. **Ordered arrays vs maps.** Go maps have no insertion order and `php.Value(map[string]any{...})` sorts keys lexically. Use `php.NewArray()` with `.Insert(...)` whenever PHP array key order matters, and keep `php.NewObject(...)` for PHP `stdClass` objects.

## Next steps

- [Getting started](getting-started.md) — install the module and register Laravel for Go view helpers.
- [PHP functions](php-functions.md), [Strings](strings.md), [Numbers](numbers.md), and [Dates](dates.md) — package-by-package details.
- [Cookbook](cookbook.md) — compiled recipes for localized invoices, periods, and template helpers.
- [Troubleshooting](troubleshooting.md) — `format.Error` sentinels, rounding, locale, and timezone fixes.
