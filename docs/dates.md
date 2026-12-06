# Dates

Use carbon to parse Carbon and PHP date strings, format Go times with PHP and ISO tokens, compute calendar differences and iterate recurring periods.

## Constructing and parsing `carbon.DateTime`

`carbon.DateTime` is an immutable value modeled on `CarbonImmutable`. It preserves PHP's timezone kind (IANA zone, fixed offset, or abbreviation) and microsecond precision. Convert back to Go's standard library at any point with `d.Time()`.

```go
now := carbon.FromTime(time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC))

// Parse relative or absolute Carbon/PHP date strings with an explicit clock:
due, err := carbon.Parse("next monday 09:00", "Europe/Brussels", now)

// Parse with an explicit PHP format string:
parsed, err := carbon.CreateFromFormat("Y-m-d H:i", "2026-12-07 09:00", "UTC")

// Construct from a Unix timestamp (int, int64 or float64):
ts, err := carbon.CreateFromTimestamp(1796634000, "UTC")

// Apply a relative modification to an existing DateTime:
nextWeek, err := carbon.Modify(due, "+1 week")
```

For PHP's `strtotime` / `date_create` entry points, call `carbon.Strtotime(s, zone, now)` (or `carbon.StrToTime`) and `carbon.DateCreate(s, zone, now)`.

## Formatting with PHP and ISO tokens

| Function | Purpose | Example output |
| --- | --- | --- |
| `carbon.Format(d, pattern)` | PHP `DateTimeInterface::format()` tokens (`Y`, `m`, `d`, `H`, `i`, `l`, `jS`, `F`, `T`, ...). | `carbon.Format(due, "Y-m-d H:i T")` -> `"2026-12-07 09:00 CET"` |
| `carbon.TranslatedFormat(d, pattern, locale...)` | PHP tokens with localized month/weekday/meridiem names. | `carbon.TranslatedFormat(due, "l j F Y", "nl")` -> `"maandag 7 december 2026"` |
| `carbon.ISOFormat(d, pattern, locale...)` | Carbon/Moment ISO tokens (`LLLL`, `dddd D MMMM YYYY`, ...). | Locale-aware ISO string |
| `carbon.Calendar(d, reference, locale...)` | Carbon `calendar()` wording (`Today at ...`, `Tomorrow at ...`). | Locale-aware calendar label |
| `carbon.ToDateString(d)` / `ToTimeString` / `ToDateTimeString` | Common `Y-m-d`, `H:i:s` and `Y-m-d H:i:s` shorthands. | `"2026-12-07"` |
| `ToISO8601String` / `ToISOString` / `ToAtomString` / `ToRFC2822String` / `ToCookieString` / `ToRSSString` / `ToW3CString` | Standard wire formats. | Standard timestamp string |

## Relative wording (`DiffForHumans`)

`carbon.DiffForHumans(date, reference, explicitOther, options...)` keeps Carbon's two comparison modes distinct via the boolean third argument:

- `explicitOther = false` (`$date->diffForHumans()`): words relative to the clock — `"1 month ago"`, `"4 weeks from now"`.
- `explicitOther = true` (`$date->diffForHumans($other)`): words relative to another date — `"1 month before"`, `"1 month after"`.

```go
now := carbon.FromTime(time.Date(2026, 12, 3, 14, 30, 0, 0, time.UTC))
seen := carbon.FromTime(time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC))

// Short unit labels:
short, err := carbon.DiffForHumans(seen, now, false, carbon.HumanOptions{Short: true})
// "2h ago"

// Multiple joined parts:
full, err := carbon.DiffForHumans(seen, now, false, carbon.HumanOptions{Parts: 2, Join: true})
// "2 hours and 30 minutes ago"

// Another bundled locale:
fr, err := carbon.DiffForHumans(seen, now, false, carbon.HumanOptions{Locale: "fr"})
// "il y a 2 heures"
```

`carbon.HumanOptions` fields:

- `Locale` — Carbon locale code (defaults to `"en"`).
- `Syntax` — `carbon.DiffAuto`, `DiffAbsolute`, `DiffRelativeToNow`, or `DiffRelativeToOther`.
- `Short` / `Article` — short unit abbreviations (`"2h"`) or article phrasing (`"a day"`).
- `Parts` — maximum unit parts to emit (`0` uses Carbon's default of 1).
- `Flags` — bitmask combining `NoZeroDiff`, `JustNow`, `OneDayWords`, `TwoDayWords`, `SequentialPartsOnly`, `RoundDiff`, `FloorDiff`, and `CeilDiff`.
- `MinimumUnit` / `Skip` — minimum unit threshold or skipped unit names.
- `Join` / `Glue` / `JoinFunc` — locale-aware conjunction joining, explicit `[2]string` separators, or custom callback.

## Calendar arithmetic, `Interval` and `Period`

`DateTime` methods support immutable calendar math and comparisons (`AddUnit`, `AddInterval`, `EndOf`, `FirstOf`, `Between`, `DiffInUnit`, `Age`, `IsWeekday`, `IsWeekend`, `IsDST`, `IsLeapYear`, `In`).

Build and iterate recurring schedules with `carbon.Interval` and `carbon.Period`:

```go
step, err := carbon.IntervalOf("week", 1)
if err != nil {
	return err
}
period, err := carbon.NewPeriod(due).WithInterval(step)
if err != nil {
	return err
}
dates, err := period.WithRecurrences(3).ToArray()
// 2026-12-07, 2026-12-14, 2026-12-21
```

Use `period.WithEnd(endDate)` to bound by an end timestamp, `period.Excluding(excludeStart, excludeEnd)` for open bounds, and `period.All()` to obtain a Go `iter.Seq[carbon.DateTime]` iterator.

## Bundled locales and `-tags carbon_locale_all`

Default builds embed 28 common Carbon locales to keep binaries small:
`ar`, `cs`, `da`, `de`, `el`, `en`, `en_GB`, `es`, `fi`, `fr`, `he`, `hi`, `id`, `it`, `ja`, `ko`, `nb`, `nl`, `pl`, `pt`, `pt_BR`, `ru`, `sv`, `th`, `tr`, `uk`, `vi`, and `zh_CN`.

To bundle all 824 Carbon locales (including regional variants such as `nl_BE` or `fr_CA`), build or test with the `carbon_locale_all` build tag:

```sh
go build -tags carbon_locale_all ./...
```

## Laravel view helpers

In Laravel for Go templates, `carbon_format` and `carbon_diff_for_humans` accept a `carbon.DateTime`, a Go `time.Time`, or a date string. `carbon_parse` parses a string into a `carbon.DateTime`, and `carbon_now` returns the current date from the configured clock (`WithClock`) and timezone (`WithTimezone`, defaulting to UTC).
