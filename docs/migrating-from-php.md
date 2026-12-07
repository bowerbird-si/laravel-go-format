# Migrating from PHP

Side-by-side PHP and Go examples, a lookup table for Str, Arr, Number, Carbon, Js, and PHP helpers, and every deliberate difference from PHP.

## Side-by-side examples

### Strings and arrays (`Str` and `Arr`)

PHP:

```php
$heading = Str::of('  december_invoice  ')->trim()->headline()->toString();
$slug = Str::slug('Café & tea', '_', 'en', ['&' => 'and']);
$summary = Str::limit('Shipping updates for winter orders', 20, '…', preserveWords: true);
$region = Arr::get($payload, 'meta.region', 'US');
$list = Arr::join(['Go', 'SQL', 'HTML'], ', ', ' and ');
```

Go:

```go
heading := str.Of("  december_invoice  ").Trim().Headline().String()
slug := str.Slug("Café & tea", str.SlugOptions{
	Separator:  "_",
	Language:   "en",
	Dictionary: [][2]string{{"&", "and"}},
})
summary := str.Limit("Shipping updates for winter orders", 20, str.LimitOptions{
	End:           "…",
	PreserveWords: true,
})
region := arr.Get(payload, "meta.region", "US")
list, err := arr.JoinWith([]string{"Go", "SQL", "HTML"}, ", ", " and ")
```

### Numbers (`Number` and `number_format`)

PHP:

```php
Number::useLocale('de');
Number::useCurrency('EUR');
$amount = Number::currency(1234.5);
$tax = Number::percentage(21, precision: 1);
$parsed = Number::parseFloat('1.234,50');
$phpAmount = number_format(1.005, 2); // "1.01"
```

Go:

```go
de, err := number.NewLocale("de", number.ICU76)
de = de.WithCurrency("EUR")
amount, ok := de.Currency(format.Float(1234.5), "")
tax := de.Percentage(format.Float(21), number.WithPrecision(1))
parsed, ok := de.ParseFloat("1.234,50")
phpAmount, err := php.NumberFormat(format.Float(1.005), 2) // "1.01"
```

### Dates (`Carbon`, `CarbonInterval`, and `CarbonPeriod`)

PHP:

```php
$due = CarbonImmutable::parse('next monday 09:00', 'Europe/Brussels');
$label = $due->translatedFormat('l j F Y');
$ago = $seen->diffForHumans();
$before = $earlier->diffForHumans($now);
$dates = CarbonPeriod::create($due, '1 week', 3)->toArray();
```

Go:

```go
due, err := carbon.Parse("next monday 09:00", "Europe/Brussels", now)
label := carbon.TranslatedFormat(due, "l j F Y", "nl")
ago, err := carbon.DiffForHumans(seen, now, false)
before, err := carbon.DiffForHumans(earlier, now, true)
step, err := carbon.IntervalOf("week", 1)
period, err := carbon.NewPeriod(due).WithInterval(step)
dates, err := period.WithRecurrences(3).ToArray()
```

### PHP helpers and `Js::from`

PHP:

```php
$parts = preg_split('/[,;]+/', 'alpha,,beta;gamma', -1, PREG_SPLIT_NO_EMPTY | PREG_SPLIT_OFFSET_CAPTURE);
$line = sprintf('%2$s: %1$04d (%3$.1f%%)', 42, 'Invoice', 21.0);
$params = ['sort' => 'created_at', 'page' => 2];
$query = http_build_query($params);
$jsExpr = Js::from($params)->toHtml();
```

Go:

```go
parts, err := php.PregSplitWith("/[,;]+/", "alpha,,beta;gamma", php.SplitOptions{
	Flags: php.PREG_SPLIT_NO_EMPTY | php.PREG_SPLIT_OFFSET_CAPTURE,
})
line, err := php.Sprintf("%2$s: %1$04d (%3$.1f%%)", 42, "Invoice", 21.0)
ordered := php.NewArray()
ordered.Insert(php.StringKey("sort"), "created_at")
ordered.Insert(php.StringKey("page"), 2)
query, err := php.HTTPBuildQuery(ordered)
jsExpr, err := js.From(ordered, php.JSONNone, 512)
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
| `Str::markdown($md, ['html_input' => 'strip'])` | `str.Markdown(md, str.MarkdownOptions{HTMLInput: "strip", SoftBreak: "\n"})` | Format in Go |
| `Str::of($title)->trim()->headline()` | `str.Of(title).Trim().Headline().String()` | Format in Go |
| `Str::of($s)->scan('%[a-z]-%d')` | `str.Of(s).Scan("%[a-z]-%d")` | Format in Go |
| `Str::uuid7($time)` / `Str::ulid($time)` | `str.UUID7(ts)` / `str.ULID(ts)` | Format in Go |
| `Arr::accessible($value)` | `arr.Accessible(value)` | Format in Go |
| `Arr::get($data, 'meta.region', 'US')` | `arr.Get(data, "meta.region", "US")` | Format in Go |
| `Arr::join($items, ', ', ' and ')` | `arr.JoinWith(items, ", ", " and ")` | Format in Go |
| `number_format($x, 2)` | `php.NumberFormat(format.Float(x), 2)` | `{{number_format .Amount 2}}` |
| `round($x, 2, RoundingMode::HalfEven)` | `php.RoundWith(format.Float(x), 2, php.HalfEven)` | Format in Go |
| `sprintf('%2$s: %1$04d', 42, 'Invoice')` | `php.Sprintf("%2$s: %1$04d", 42, "Invoice")` | Format in Go |
| `preg_split('/[,;]+/', $s, -1, PREG_SPLIT_NO_EMPTY)` | `php.PregSplitWith("/[,;]+/", s, php.SplitOptions{Flags: php.PREG_SPLIT_NO_EMPTY})` | Format in Go |
| `http_build_query($params)` | `php.HTTPBuildQuery(params)` | Format in Go |
| `json_encode($data, JSON_UNESCAPED_UNICODE)` | `php.JSONEncode(data, php.JSONUnescapedUnicode)` | Format in Go |
| `Number::format($x, 2)` | `number.Format(format.Float(x), number.WithPrecision(2))` | `{{number_decimal .Amount 2}}` |
| `Number::currency($x, 'EUR', 'de')` | `de.Currency(format.Float(x), "EUR")` | `{{number_currency .Amount "EUR"}}` |
| `Number::percentage($x, 1)` | `number.Percentage(format.Float(x), number.WithPrecision(1))` | `{{number_percentage .Rate 1}}` |
| `Number::fileSize($bytes, 1)` | `number.FileSize(format.Int(bytes), number.WithPrecision(1))` | `{{number_file_size .Bytes 1}}` |
| `Number::abbreviate($n, 1)` | `number.Abbreviate(format.Int(n), number.WithPrecision(1))` | `{{number_abbreviate .Count 1}}` |
| `Number::parseFloat('1.234,50', 'de')` | `de.ParseFloat("1.234,50")` | Format in Go |
| `Carbon::parse('next monday', 'Europe/Brussels')` | `carbon.Parse("next monday", "Europe/Brussels", now)` | `{{carbon_parse "next monday"}}` |
| `$date->format('Y-m-d H:i')` | `carbon.Format(date, "Y-m-d H:i")` | `{{carbon_format .Date "Y-m-d H:i"}}` |
| `$date->translatedFormat('l j F Y')` | `carbon.TranslatedFormat(date, "l j F Y", "nl")` | Format in Go |
| `$date->shiftTimezone('Europe/Brussels')` | `date.ShiftTimezone("Europe/Brussels")` | Format in Go |
| `$date->diffForHumans()` | `carbon.DiffForHumans(date, now, false)` | `{{carbon_diff_for_humans .Date}}` |
| `$date->diffForHumans($other)` | `carbon.DiffForHumans(date, other, true)` | `{{carbon_diff_for_humans .Date .Other}}` |
| `CarbonPeriod::create($start, '1 week', 3)` | `carbon.NewPeriod(start).WithInterval(step)` + `.WithRecurrences(3)` | Format in Go |
| `Js::from($data)->toHtml()` / `@js($data)` | `js.From(data, php.JSONNone, 512)` | `{{js .Data}}` |

## Key semantic shifts from PHP to Go

1. **No implicit type coercion.** Choose `format.Int(n)` or `format.Float(f)` explicitly so PHP's integer vs float formatting rules stay exact, and inspect every returned `error` or `ok` boolean.
2. **Value-scoped locales instead of global state.** Replace `Number::useLocale('de')` and `Number::useCurrency('EUR')` with `de, err := number.NewLocale("de", number.ICU76); de = de.WithCurrency("EUR")`. Passing `Locale` values is safe under concurrent Go HTTP handlers.
3. **Explicit clock and comparison mode in Carbon.** `carbon.Parse` and `carbon.DiffForHumans` take an explicit reference `carbon.DateTime` rather than reading global mutable test clocks; the `explicitOther` boolean selects `"ago"`/`"from now"` (`false`) vs `"before"`/`"after"` (`true`).
4. **Go option struct zero values.** Passing `str.SlugOptions{Separator: "_"}` leaves `Language == ""` (disabling transliteration), and passing `str.MarkdownOptions{HTMLInput: "strip"}` leaves `SoftBreak == ""` (dropping soft line break newlines). Set `Language: "en"` or `SoftBreak: "\n"` explicitly when constructing custom options.
5. **Ordered arrays vs maps.** Go maps have no insertion order and `php.Value(map[string]any{...})` sorts keys lexically. Use `php.NewArray()` with `.Insert(...)` whenever PHP array key order matters, and keep `php.NewObject(...)` for PHP `stdClass` objects.

## Deliberate differences (`diverged` and `planned` abilities)

`parity.toml` records 13 deliberate differences and 1 planned ability against `illuminate/support` 13.39.0:

### Global `Str` generator factory, sequence, and freeze hooks (11 diverged abilities)

PHP Laravel exposes 11 process-global hooks to override random strings, UUIDs, and ULIDs during tests. Go keeps state caller-scoped so parallel tests and concurrent handlers never interfere:

| PHP ability | Status | What to do in Go |
| --- | --- | --- |
| `Str::createUuidsUsing` | Diverged | Pass an explicit timestamp to `str.UUID7(fixedTime)` or inject a generator function `func() (string, error)` into your service. |
| `Str::createUuidsUsingSequence` | Diverged | Inject a slice-backed stub function in tests instead of mutating process-wide state. |
| `Str::freezeUuids` | Diverged | Inject a fixed ID stub or pass a fixed `time.Time` to `str.UUID7(ts)`. |
| `Str::createUuidsNormally` | Diverged | No global override exists to reset. |
| `Str::createUlidsUsing` | Diverged | Pass an explicit timestamp to `str.ULID(fixedTime)` or inject a generator function. |
| `Str::createUlidsUsingSequence` | Diverged | Inject a slice-backed stub function in tests. |
| `Str::freezeUlids` | Diverged | Inject a fixed ID stub or pass a fixed `time.Time` to `str.ULID(ts)`. |
| `Str::createUlidsNormally` | Diverged | No global override exists to reset. |
| `Str::createRandomStringsUsing` | Diverged | Inject a token generator function into callers that need deterministic tokens. |
| `Str::createRandomStringsUsingSequence` | Diverged | Inject a sequence-backed stub function in tests. |
| `Str::createRandomStringsNormally` | Diverged | No global override exists to reset. |

### Other diverged and planned abilities

| PHP ability | Status | Reason and Go alternative |
| --- | --- | --- |
| `Str::uuid7` intra-millisecond entropy | Diverged | Go increments the monotonic entropy counter by 1 within the same millisecond; PHP's library may use random increments. |
| `Str::macro` | Diverged | Go types have statically declared methods; write regular Go functions or use `str.Of(s).Pipe(fn)`. |
| `Carbon::setTranslator` | Planned | Custom runtime translation catalogs are not yet available; use the 28 built-in locales or build with `-tags carbon_locale_all` for all 824 Carbon locales. |

## Next steps

- [Getting started](getting-started.md) — install the module and register Laravel for Go view helpers.
- [API reference](api-reference.md) — index of exported functions, types, and options.
- [Cookbook](cookbook.md) — compiled recipes for Markdown policies, localized invoices, periods, and templates.
- [Troubleshooting](troubleshooting.md) — `format.Error` sentinels, rounding, locale, and timezone fixes.
