# Dates

Use carbon to parse Carbon and PHP date strings, format Go times with PHP and ISO tokens, compute calendar differences, and iterate recurring periods.

Runnable examples live in [carbon/example_test.go](../carbon/example_test.go) and [carbon/doc_test.go](../carbon/doc_test.go).

## Constructing and parsing `carbon.DateTime`

`carbon.DateTime` is an immutable value modeled on `CarbonImmutable`. It preserves PHP's timezone kind (IANA zone, fixed offset, or abbreviation) and microsecond precision. Convert back to Go's standard library at any point with `d.Time()`.

```go
now := carbon.FromTime(time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC))

// Parse relative or absolute Carbon/PHP date strings with an explicit clock:
due, err := carbon.Parse("next monday 09:00", "Europe/Brussels", now)

// Parse with an explicit PHP format string:
parsed, err := carbon.CreateFromFormat("Y-m-d H:i", "2026-12-07 09:30", "Europe/Brussels")

// Construct from a Unix timestamp (int, int64, or float64):
ts, err := carbon.CreateFromTimestamp(1796634000, "UTC")

// Apply a relative modification to an existing DateTime:
nextWeek, err := carbon.Modify(due, "+1 week")
```

For PHP's `strtotime` / `date_create` entry points, call `carbon.Strtotime(s, zone, now)` (or `carbon.StrToTime`) and `carbon.DateCreate(s, zone, now)`.

## Formatting with PHP and ISO tokens

| Function | Purpose | Example output |
| --- | --- | --- |
| `carbon.Format(d, pattern)` | PHP `DateTimeInterface::format()` tokens (`Y`, `m`, `d`, `H`, `i`, `l`, `jS`, `F`, `T`, `e`, ...). | `carbon.Format(d, "l jS F Y H:i:s")` -> `"Thursday 3rd December 2026 14:30:07"` |
| `carbon.TranslatedFormat(d, pattern, locale...)` | PHP tokens with localized month/weekday/meridiem names. | `carbon.TranslatedFormat(d, "l j F Y", "nl")` -> `"donderdag 3 december 2026"` |
| `carbon.ISOFormat(d, pattern, locale...)` | Carbon/Moment ISO tokens (`LLLL`, `D MMMM YYYY`, ...). | `carbon.ISOFormat(d, "D MMMM YYYY", "pl")` -> `"29 lutego 2024"` |
| `carbon.Calendar(d, reference, locale...)` | Carbon `calendar()` wording (`Today at ...`, `Tomorrow at ...`). | `"Today at 3:30 PM"`, `"Tomorrow at 9:00 AM"` |
| `carbon.ToDateString(d)` / `ToTimeString` / `ToDateTimeString` | Common `Y-m-d`, `H:i:s`, and `Y-m-d H:i:s` shorthands. | `"2026-12-07"` |
| `ToISO8601String` / `ToISOString` / `ToAtomString` / `ToRFC2822String` / `ToCookieString` / `ToRSSString` / `ToW3CString` | Standard wire formats. | Standard timestamp string |

## Relative wording (`DiffForHumans`)

`carbon.DiffForHumans(date, reference, explicitOther, options...)` keeps Carbon's two comparison modes distinct via the boolean third argument:

- `explicitOther = false` (`$date->diffForHumans()`): words relative to the clock — `"2 hours ago"`, `"4 weeks from now"`.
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
- `Join` / `Glue` / `JoinFunc` — locale-aware conjunction joining, explicit `*[2]string` separators, or custom callback.

## Calendar arithmetic and timezone conversions

`DateTime` methods return new immutable values without mutating the receiver:

- **Units and overflow:** `d.AddUnit("month", 1, false)` clamps month-end overflow (`2026-01-31` -> `2026-02-28`, matching Carbon's `addMonthNoOverflow`); omit the boolean or pass `true` to allow calendar overflow. `SubUnit`, `AddInterval`, and `SubInterval` follow the same rules.
- **Boundaries and weekday navigation:** `StartOf`, `EndOf`, `StartOfWeekIn`, `EndOfWeekIn`, `FirstOf`, `LastOf`, `NthOf`, `Next`, and `Previous`.
- **Comparisons and properties:** `DiffInUnit(other, "hour", carbon.DifferenceOptions{Absolute: true})`, `Between`, `Compare`, `Equal`, `Min`, `Max`, `Closest`, `Farthest`, `Average`, `Age`, `IsWeekday`, `IsWeekend`, `IsDST`, `IsLeapYear`, `IsSameUnit`.
- **`SetTimezone` vs `ShiftTimezone`:** `SetTimezone` converts the same instant into another zone; `ShiftTimezone` keeps the local wall clock and reinterprets it in the new zone:

```go
utc := carbon.FromTime(time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC))
converted, err := utc.SetTimezone("Europe/Brussels")  // "2026-12-07 10:00 CET"
shifted, err := utc.ShiftTimezone("Europe/Brussels")  // "2026-12-07 09:00 CET"
```

## Intervals and recurring periods

Construct intervals with `carbon.IntervalOf`, `carbon.NewInterval`, `carbon.ParseInterval`, or `carbon.DiffAsCarbonInterval`:

```go
step, err := carbon.IntervalOf("hour", 2)      // Spec: "PT2H"
label, err := step.ForHumans()                 // "2 hours"
minutes, err := step.Total("minute")           // 120

a := carbon.FromTime(time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC))
b := carbon.FromTime(time.Date(2026, 12, 10, 12, 30, 0, 0, time.UTC))
iv := carbon.DiffAsCarbonInterval(a, b, true)  // Spec: "P3DT3H30M"
```

Build and iterate recurring schedules with `carbon.Period` or ISO 8601 period strings via `carbon.ParsePeriod`:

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

Use `period.WithEnd(endDate)` to bound by an end timestamp, `period.Excluding(excludeStart, excludeEnd)` for open bounds, `carbon.ParsePeriod("R2/2024-01-01/P3D")` for ISO specs, and `period.All()` to obtain a Go `iter.Seq[carbon.DateTime]` iterator.

## Bundled locales and `-tags carbon_locale_all`

Default builds embed 28 common Carbon locales to keep binaries small:
`ar`, `cs`, `da`, `de`, `el`, `en`, `en_GB`, `es`, `fi`, `fr`, `he`, `hi`, `id`, `it`, `ja`, `ko`, `nb`, `nl`, `pl`, `pt`, `pt_BR`, `ru`, `sv`, `th`, `tr`, `uk`, `vi`, and `zh_CN`.

To bundle all 824 Carbon locales (including regional variants such as `nl_BE` or `fr_CA`), build or test with the `carbon_locale_all` build tag:

```sh
go build -tags carbon_locale_all ./...
```

## Laravel view helpers

In Laravel for Go templates, `carbon_format` and `carbon_diff_for_humans` accept a `carbon.DateTime`, a Go `time.Time`, or a date string. `carbon_parse` parses a string into a `carbon.DateTime`, and `carbon_now` returns the current date from the configured clock (`WithClock`) and timezone (`WithTimezone`, defaulting to UTC).
