# Migrating from PHP

Use this lookup to choose the Go package for a PHP call, then check the corresponding guide for argument and return types.

| PHP call | Go equivalent | Laravel view |
| --- | --- | --- |
| `Str::slug($title)` | `str.Slug(title)` | `{{str_slug .Title}}` |
| `Str::limit($title, 24)` | `str.Limit(title, 24)` | `{{str_limit .Title 24}}` |
| `Str::of($title)->trim()->slug()` | `str.Of(title).Trim().Slug()` | Format in Go |
| `Arr::get($data, 'a.b')` | `arr.Get(data, "a.b")` | Format in Go |
| `number_format($x, 2)` | `php.NumberFormat(x, 2)` | `{{number_format .Amount 2}}` |
| `Number::format($x, 2)` | `number.Format(x, number.WithPrecision(2))` | `{{number_decimal .Amount 2}}` |
| `Number::currency($x, 'EUR')` | `number.Currency(x, "EUR")` | `{{number_currency .Amount "EUR"}}` |
| `Number::fileSize($bytes)` | `number.FileSize(format.Int(bytes))` | `{{number_file_size .Bytes}}` |
| `$date->format('Y-m-d')` | `carbon.Format(date, "Y-m-d")` | `{{carbon_format .Date "Y-m-d"}}` |
| `$date->diffForHumans()` | `carbon.DiffForHumans(date, now, false)` | `{{carbon_diff_for_humans .Date}}` |
| `Js::from($data)->toHtml()` | `js.From(data, php.JSONNone, 512)` | `{{js .Data}}` |

PHP's implicit coercions are not Go conversions. Pick `format.Int` or
`format.Float` explicitly when calling number functions. Where a Go API
returns `error` or `ok`, check it before using the result.
