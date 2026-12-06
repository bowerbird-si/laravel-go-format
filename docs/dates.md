# Dates

Use carbon to format Go times with PHP date tokens, parse Carbon date strings and describe relative time.

```go
date := carbon.FromTime(time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC))
label := carbon.Format(date, "Y-m-d H:i T") // "2026-12-06 14:30 UTC"
```

`carbon.DateTime` retains PHP time zone distinctions and uses microsecond
precision. Call `date.Time()` to return to Go's `time.Time`.
Use `carbon.Parse(text, zone, now)` with an explicit reference date for
relative input. `carbon.DiffForHumans(date, now, false)` uses wording
such as `"1 hour ago"`. Set the third argument to `true` for an explicit
comparison such as `"1 hour before"`.

Use `ISOFormat` or `TranslatedFormat` for locale-aware date names. Build
with `-tags carbon_locale_all` to include all 824 bundled locale codes.

In views, `carbon_format` and `carbon_diff_for_humans` accept a `time.Time`,
`carbon.DateTime` or date string. `carbon_parse` turns a string into a date.
`carbon_now` uses the app clock unless you supply `WithClock`. All four
helpers use the adapter's display zone, UTC unless configured otherwise.
