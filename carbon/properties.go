package carbon

import (
	"math"
	"time"
)

// TimezoneName implements Carbon's timezoneName property.
func (d DateTime) TimezoneName() string { return formatLetter(d, 'e') }

// TZAbbreviation returns Carbon's format("T") timezone abbreviation.
func (d DateTime) TZAbbreviation() string { return formatLetter(d, 'T') }

// IsDST implements Carbon's dst property.
func (d DateTime) IsDST() bool { return dst(d) }

// IsUTC implements Carbon's utc property, which checks for a zero offset.
func (d DateTime) IsUTC() bool { return d.offset() == 0 }

// IsLocal implements Carbon's local property relative to the given default zone.
func (d DateTime) IsLocal(zoneName string) (bool, error) {
	z, err := loadZone(zoneName)
	if err != nil {
		return false, err
	}
	return d.offset() == in(d.t, z).offset(), nil
}

// PreciseTimestamp implements Carbon's getPreciseTimestamp in fractional Unix seconds.
func (d DateTime) PreciseTimestamp() float64 { return d.timestampMicrosFloat() / 1e6 }
func (d DateTime) timestampMicrosFloat() float64 {
	return float64(d.t.Unix())*1e6 + float64(d.t.Nanosecond()/1000)
}

// TimestampMS implements Carbon's getTimestampMs, rounded to the closest millisecond.
func (d DateTime) TimestampMS() int64 { return int64(math.Round(d.timestampMicrosFloat() / 1e3)) }

// Age implements Carbon's age property for an explicit clock.
func (d DateTime) Age(now DateTime) int64 {
	n, _ := d.DiffInUnit(in(now.t, d.zone()), "year", DifferenceOptions{})
	return int64(n)
}

// Year implements Carbon's year.
func (d DateTime) Year() int { return d.t.Year() }

// Month implements Carbon's month.
func (d DateTime) Month() int { return int(d.t.Month()) }

// Day implements Carbon's day.
func (d DateTime) Day() int { return d.t.Day() }

// Hour implements Carbon's hour.
func (d DateTime) Hour() int { return d.t.Hour() }

// Minute implements Carbon's minute.
func (d DateTime) Minute() int { return d.t.Minute() }

// Second implements Carbon's second.
func (d DateTime) Second() int { return d.t.Second() }

// Micro implements Carbon's micro.
func (d DateTime) Micro() int { return d.t.Nanosecond() / 1000 }

// Milli implements Carbon's milli.
func (d DateTime) Milli() int { return d.t.Nanosecond() / 1e6 }

// DayOfWeek implements Carbon's dayOfWeek.
func (d DateTime) DayOfWeek() int { return int(d.t.Weekday()) }

// DayOfWeekISO implements Carbon's dayOfWeekIso.
func (d DateTime) DayOfWeekISO() int { return mondayIndex(d.t) + 1 }

// DayOfYear implements Carbon's dayOfYear.
func (d DateTime) DayOfYear() int { return d.t.YearDay() }

// ISOWeek implements Carbon's isoWeek.
func (d DateTime) ISOWeek() int { _, w := d.t.ISOWeek(); return w }

// ISOWeekYear implements Carbon's isoWeekYear.
func (d DateTime) ISOWeekYear() int { y, _ := d.t.ISOWeek(); return y }

// WeekOfYear implements Carbon's weekOfYear.
func (d DateTime) WeekOfYear() int { return d.ISOWeek() }

// WeekOfMonth implements Carbon's weekOfMonth.
func (d DateTime) WeekOfMonth() int { return (d.Day() + 6) / 7 }

// WeekNumberInMonth implements Carbon's weekNumberInMonth.
func (d DateTime) WeekNumberInMonth() int {
	return (d.Day() + mondayIndex(time.Date(d.Year(), d.t.Month(), 1, 0, 0, 0, 0, time.UTC)) + 6) / 7
}

// Quarter implements Carbon's quarter.
func (d DateTime) Quarter() int { return quarter(d.t.Month()) }

// DaysInMonth implements Carbon's daysInMonth.
func (d DateTime) DaysInMonth() int { return daysInMonth(d.Year(), d.t.Month()) }

// DaysInYear implements Carbon's daysInYear.
func (d DateTime) DaysInYear() int {
	if leap(d.Year()) {
		return 366
	}
	return 365
}

// DaysInQuarter implements Carbon's daysInQuarter.
func (d DateTime) DaysInQuarter() int {
	m := quarterStart(d.t.Month())
	return daysInMonth(d.Year(), m) + daysInMonth(d.Year(), m+1) + daysInMonth(d.Year(), m+2)
}

// Timestamp implements Carbon's timestamp.
func (d DateTime) Timestamp() int64 { return d.t.Unix() }

// Offset implements Carbon's offset.
func (d DateTime) Offset() int { return d.offset() }

// OffsetHours implements Carbon's offsetHours.
func (d DateTime) OffsetHours() float64 { return float64(d.offset()) / 3600 }

// Decade implements Carbon's decade.
func (d DateTime) Decade() int { return ordinalYear(d.Year(), 10, false) }

// Century implements Carbon's century.
func (d DateTime) Century() int { return ordinalYear(d.Year(), 100, true) }

// Millennium implements Carbon's millennium.
func (d DateTime) Millennium() int { return ordinalYear(d.Year(), 1000, true) }

// IsWeekend implements Carbon's isWeekend.
func (d DateTime) IsWeekend() bool { return weekend(d.t.Weekday()) }

// IsWeekday implements Carbon's isWeekday.
func (d DateTime) IsWeekday() bool { return !weekend(d.t.Weekday()) }

// IsLeapYear implements Carbon's isLeapYear.
func (d DateTime) IsLeapYear() bool { return leap(d.Year()) }

// IsLastOfMonth implements Carbon's isLastOfMonth.
func (d DateTime) IsLastOfMonth() bool { return d.Day() == d.DaysInMonth() }

// IsLongYear implements Carbon's isLongYear.
func (d DateTime) IsLongYear() bool {
	_, w := time.Date(d.Year(), 12, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
	return w == 53
}

// IsLongISOYear implements Carbon's isLongIsoYear.
func (d DateTime) IsLongISOYear() bool {
	_, w := time.Date(d.ISOWeekYear(), 12, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
	return w == 53
}
