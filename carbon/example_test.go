package carbon_test

import (
	"fmt"
	"time"

	"github.com/bowerbird-si/laravel-go-format/carbon"
)

func ExampleCreateFromFormat() {
	d, err := carbon.CreateFromFormat("Y-m-d H:i", "2026-12-07 09:30", "Europe/Brussels")
	if err != nil {
		panic(err)
	}
	fmt.Println(carbon.Format(d, "Y-m-d H:i T"))
	// Output: 2026-12-07 09:30 CET
}

func ExampleCreateFromTimestamp() {
	d, err := carbon.CreateFromTimestamp(1796634000, "UTC")
	if err != nil {
		panic(err)
	}
	fmt.Println(carbon.ToDateString(d), carbon.ToTimeString(d))
	// Output: 2026-12-07 09:00:00
}

func ExampleFormat() {
	d := carbon.FromTime(time.Date(2026, 12, 3, 14, 30, 7, 0, time.UTC))
	fmt.Println(carbon.Format(d, "l jS F Y H:i:s"))
	fmt.Println(carbon.TranslatedFormat(d, "l j F Y", "nl"))
	// Output:
	// Thursday 3rd December 2026 14:30:07
	// donderdag 3 december 2026
}

func ExampleDiffForHumans() {
	now := carbon.FromTime(time.Date(2026, 12, 3, 14, 30, 0, 0, time.UTC))
	seen := carbon.FromTime(time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC))
	earlier := carbon.FromTime(time.Date(2026, 11, 3, 14, 30, 0, 0, time.UTC))

	ago, err := carbon.DiffForHumans(seen, now, false)
	if err != nil {
		panic(err)
	}
	before, err := carbon.DiffForHumans(earlier, now, true)
	if err != nil {
		panic(err)
	}
	short, err := carbon.DiffForHumans(seen, now, false, carbon.HumanOptions{Short: true})
	if err != nil {
		panic(err)
	}
	joined, err := carbon.DiffForHumans(seen, now, false, carbon.HumanOptions{Parts: 2, Join: true})
	if err != nil {
		panic(err)
	}
	fr, err := carbon.DiffForHumans(seen, now, false, carbon.HumanOptions{Locale: "fr"})
	if err != nil {
		panic(err)
	}
	fmt.Println(ago)
	fmt.Println(before)
	fmt.Println(short)
	fmt.Println(joined)
	fmt.Println(fr)
	// Output:
	// 2 hours ago
	// 1 month before
	// 2h ago
	// 2 hours and 30 minutes ago
	// il y a 2 heures
}

func ExampleDateTime_AddUnit() {
	start := carbon.FromTime(time.Date(2026, 1, 31, 9, 0, 0, 0, time.UTC))
	// Overflow false clamps Jan 31 + 1 month to Feb 28 (Carbon addMonthNoOverflow).
	clamped, err := start.AddUnit("month", 1, false)
	if err != nil {
		panic(err)
	}
	endOfMonth, err := clamped.EndOf("month")
	if err != nil {
		panic(err)
	}
	fmt.Println(carbon.ToDateString(clamped))
	fmt.Println(carbon.Format(endOfMonth, "Y-m-d H:i:s"))
	// Output:
	// 2026-02-28
	// 2026-02-28 23:59:59
}

func ExampleDateTime_ShiftTimezone() {
	utc := carbon.FromTime(time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC))
	// SetTimezone converts the same instant to Brussels civil time (+01:00).
	converted, err := utc.SetTimezone("Europe/Brussels")
	if err != nil {
		panic(err)
	}
	// ShiftTimezone keeps the wall clock (09:00) and changes the zone to Brussels.
	shifted, err := utc.ShiftTimezone("Europe/Brussels")
	if err != nil {
		panic(err)
	}
	fmt.Println(carbon.Format(converted, "Y-m-d H:i T"))
	fmt.Println(carbon.Format(shifted, "Y-m-d H:i T"))
	// Output:
	// 2026-12-07 10:00 CET
	// 2026-12-07 09:00 CET
}

func ExampleIntervalOf() {
	step, err := carbon.IntervalOf("hour", 2)
	if err != nil {
		panic(err)
	}
	label, err := step.ForHumans()
	if err != nil {
		panic(err)
	}
	minutes, err := step.Total("minute")
	if err != nil {
		panic(err)
	}
	fmt.Println(step.Spec(), label, minutes)
	// Output: PT2H 2 hours 120
}

func ExampleNewPeriod() {
	start := carbon.FromTime(time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC))
	step, err := carbon.IntervalOf("week", 1)
	if err != nil {
		panic(err)
	}
	period, err := carbon.NewPeriod(start).WithInterval(step)
	if err != nil {
		panic(err)
	}
	dates, err := period.WithRecurrences(3).ToArray()
	if err != nil {
		panic(err)
	}
	for _, d := range dates {
		fmt.Println(carbon.ToDateString(d))
	}
	// Output:
	// 2026-12-07
	// 2026-12-14
	// 2026-12-21
}

func ExampleCalendar() {
	ref := carbon.FromTime(time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC))
	sameDay := carbon.FromTime(time.Date(2026, 12, 7, 15, 30, 0, 0, time.UTC))
	tomorrow := carbon.FromTime(time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC))
	fmt.Println(carbon.Calendar(sameDay, ref))
	fmt.Println(carbon.Calendar(tomorrow, ref))
	// Output:
	// Today at 3:30 PM
	// Tomorrow at 9:00 AM
}

func ExampleDiffAsCarbonInterval() {
	a := carbon.FromTime(time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC))
	b := carbon.FromTime(time.Date(2026, 12, 10, 12, 30, 0, 0, time.UTC))
	iv := carbon.DiffAsCarbonInterval(a, b, true)
	label, err := iv.ForHumans(carbon.HumanOptions{Parts: 3, Join: true})
	if err != nil {
		panic(err)
	}
	fmt.Println(iv.Spec())
	fmt.Println(label)
	// Output:
	// P3DT3H30M
	// 3 days, 3 hours and 30 minutes
}
