package carbon

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
)

// Unit is a Carbon calendar or elapsed unit, such as "month" or "second".
type Unit string

var errUnit = errors.New("unsupported Carbon unit")

func unknownUnit(u Unit) error {
	return compatibilityError("Unknown unit '" + string(u) + "'.")
}

func canonicalUnit(u Unit) Unit {
	switch u {
	case "weekendDay", "weekend_days", "weekendDays":
		return "weekendDay"
	case "centuries":
		return "century"
	case "millennia":
		return "millennium"
	default:
		return Unit(strings.TrimSuffix(string(u), "s"))
	}
}

func shiftMicros(d DateTime, n int64) DateTime {
	return in(time.UnixMicro(d.t.UnixMicro()+n), d.zone())
}
func shiftDays(d DateTime, n int) DateTime {
	if n == 0 {
		return d
	}
	return resolveWall(wall(d.t).AddDate(0, 0, n), d.zone(), d.t, true)
}
func shiftMonths(d DateTime, n int, overflow bool) DateTime {
	if n == 0 {
		return d
	}
	t := wall(d.t)
	target := t.AddDate(0, n, 0)
	r := resolveWall(target, d.zone(), d.t, true)
	if !overflow && r.t.Day() != t.Day() {
		r = resolveWall(wall(r.t).AddDate(0, 0, -r.t.Day()), r.zone(), r.t, true)
	}
	return r
}
func splitFraction(v float64) (int64, float64) {
	n := int64(v)
	f := v - float64(n)
	switch math.Round(f * 1e6) {
	case 0:
		return n, 0
	case 1e6:
		return n + 1, 0
	}
	return n, f
}
func elapsedMicroseconds(u Unit, n int64, f float64) int64 {
	convert := func(unit Unit, ratio float64) int64 {
		a, b := splitFraction(f * ratio)
		return elapsedMicroseconds(unit, a, b)
	}
	switch u {
	case "hour":
		return n*3600000000 + convert("minute", 60)
	case "minute":
		return n*60000000 + convert("second", 60)
	case "second":
		return n*1000000 + convert("millisecond", 1000)
	case "millisecond":
		return n*1000 + int64(math.Round(f*1000))
	default:
		return int64(math.Round(float64(n) / 1e6 * 1e6))
	}
}
func shiftWeekdays(d DateTime, amount float64) (DateTime, error) {
	n := int(amount)
	rest := amount - float64(n)
	sign := 1
	if amount < 0 {
		sign = -1
	}
	if n != 0 {
		w := mondayIndex(d.t)
		adjustment := 0
		if w >= 5 {
			if sign > 0 {
				adjustment = 4 - w
			} else {
				adjustment = 7 - w
			}
		}
		w = mod(w+adjustment, 7)
		weeks := floorDiv(w+n, 5)
		days := weeks*7 + mod(w+n, 5) - w + adjustment
		target := wall(d.t).Truncate(time.Second).AddDate(0, 0, days)
		hours := dayClock(target)
		d = resolveWall(target, d.zone(), d.t, true)
		if !civilDay(d.t).Equal(civilDay(target)) {
			d = resolveWall(civilDay(d.t).Add(time.Duration(hours)*time.Microsecond), d.zone(), d.t, true)
		}
	}
	if rest != 0 {
		var err error
		d, err = d.AddUnit("day", rest)
		if err != nil {
			return DateTime{}, err
		}
		for weekend(d.t.Weekday()) {
			d = shiftDays(d, sign)
		}
	}
	return d, nil
}

// AddUnit implements Carbon's addUnit. For example, AddUnit("month", 1, false)
// clamps at the last day of the target month.
func (d DateTime) AddUnit(unit Unit, amount float64, overflow ...bool) (DateTime, error) {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || math.Abs(amount) > 1.2e18 {
		return DateTime{}, errDate
	}
	if amount == 0 {
		return d, nil
	}
	unit = canonicalUnit(unit)
	if unit != "microsecond" && math.Abs(amount) > 1e15 {
		return DateTime{}, errDate
	}
	allowOverflow := len(overflow) == 0 || overflow[0]
	if unit == "weekday" {
		if math.Abs(amount) > 1e7 {
			return DateTime{}, errDate
		}
		return shiftWeekdays(d, amount)
	}
	v := math.Abs(amount)
	sign := int64(1)
	if amount < 0 {
		sign = -1
	}
	switch unit {
	case "millennium":
		unit = "year"
		v *= 1000
	case "century":
		unit = "year"
		v *= 100
	case "decade":
		unit = "year"
		v *= 10
	case "quarter":
		unit = "month"
		v *= 3
	case "millisecond":
		unit = "microsecond"
		v *= 1000
	}
	decimal := phpDecimal(v)
	if strings.ContainsAny(decimal, "eE") {
		if v > 1 {
			v = math.Round(v)
		} else {
			v = math.Round(v*1e14) / 1e14
		}
	} else {
		v, _ = strconv.ParseFloat(decimal, 64)
	}
	whole, fraction := splitFraction(v)
	switch unit {
	case "year", "month":
		if unit == "year" {
			whole *= 12
		}
		if whole > 360000 {
			return DateTime{}, errDate
		}
		d = shiftMonths(d, int(sign*whole), allowOverflow)
	case "week", "day":
		if unit == "week" {
			extra, rest := splitFraction(fraction * 7)
			whole = whole*7 + extra
			fraction = rest
		}
		if whole > 12000000 {
			return DateTime{}, errDate
		}
		h, f := splitFraction(fraction * 24)
		d = shiftMicros(shiftDays(d, int(sign*whole)), sign*elapsedMicroseconds("hour", h, f))
	case "hour", "minute", "second", "microsecond":
		limit := map[Unit]float64{"hour": 3e8, "minute": 18e9, "second": 1.2e12, "microsecond": 1.2e18}[unit]
		if v > limit {
			return DateTime{}, errDate
		}
		d = shiftMicros(d, sign*elapsedMicroseconds(unit, whole, fraction))
	default:
		return DateTime{}, errUnit
	}
	if d.t.Year() < -9999 || d.t.Year() > 9999 {
		return DateTime{}, errDate
	}
	return d, nil
}

// SubUnit implements Carbon's subUnit, the inverse of AddUnit with the same overflow option.
func (d DateTime) SubUnit(u Unit, n float64, overflow ...bool) (DateTime, error) {
	return d.AddUnit(u, -n, overflow...)
}

// SetDate implements Carbon's setDate, normalizing civil overflow such as February 30.
func (d DateTime) SetDate(y, m, day int) DateTime {
	t := d.t
	return resolveWall(time.Date(y, time.Month(m), day, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC), d.zone(), t, true)
}

// SetTime implements Carbon's setTime with microseconds in its last argument.
func (d DateTime) SetTime(h, m, s, micros int) DateTime {
	t := d.t
	return resolveWall(time.Date(t.Year(), t.Month(), t.Day(), h, m, s, micros*1000, time.UTC), d.zone(), t, true)
}

// SetISODate implements Carbon's setISODate using an ISO week and weekday.
func (d DateTime) SetISODate(y, w, day int) DateTime {
	jan := time.Date(y, 1, 4, 0, 0, 0, 0, time.UTC)
	target := jan.AddDate(0, 0, (w-1)*7+day-1-mondayIndex(jan))
	return d.SetDate(target.Year(), int(target.Month()), target.Day())
}

func quarter(m time.Month) int             { return (int(m)-1)/3 + 1 }
func quarterStart(m time.Month) time.Month { return time.Month((quarter(m)-1)*3 + 1) }
func ordinalYear(y, size int, symmetric bool) int {
	if !symmetric {
		return -floorDiv(-y, size)
	}
	if y < 0 {
		return -((-y + size - 1) / size)
	}
	return (y + size - 1) / size
}
func boundaryDay(d DateTime, u Unit, end bool) time.Time {
	y, m, _ := d.t.Date()
	switch u {
	case "month":
	case "quarter":
		m = quarterStart(m)
		if end {
			m += 2
		}
	case "year":
		m = 1
		if end {
			m = 12
		}
	case "decade", "century", "millennium":
		width := 10
		switch u {
		case "century":
			width = 100
		case "millennium":
			width = 1000
		}
		if u == "decade" {
			y -= y % width
		} else {
			y -= (y - 1) % width
		}
		m = 1
		if end {
			y += width - 1
			m = 12
		}
	default:
		return civilDay(d.t)
	}
	day := 1
	if end {
		day = daysInMonth(y, m)
	}
	return time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
}
func boundary(d DateTime, unit Unit, end bool) (DateTime, error) {
	u := canonicalUnit(unit)
	t := d.t
	h, m, s, ns := 0, 0, 0, 0
	if end {
		h, m, s, ns = 23, 59, 59, 999999000
	}
	switch u {
	case "week":
		day := time.Monday
		if end {
			day = time.Sunday
		}
		return weekBoundary(d, day, end), nil
	case "millisecond":
		h, m, s, ns = t.Hour(), t.Minute(), t.Second(), t.Nanosecond()/1e6*1e6
		if end {
			ns += 999000
		}
	case "second":
		h, m, s = t.Hour(), t.Minute(), t.Second()
	case "minute":
		h, m = t.Hour(), t.Minute()
	case "hour":
		h = t.Hour()
	case "day", "month", "quarter", "year", "decade", "century", "millennium":
	default:
		return DateTime{}, unknownUnit(unit)
	}
	target := boundaryDay(d, u, end)
	if !target.Equal(civilDay(t)) {
		d = d.SetDate(target.Year(), int(target.Month()), target.Day())
	}
	return d.SetTime(h, m, s, ns/1000), nil
}

// StartOf implements Carbon's startOf. The default first day of a week is Monday.
func (d DateTime) StartOf(u Unit) (DateTime, error) { return boundary(d, u, false) }

// EndOf implements Carbon's endOf with a microsecond-inclusive endpoint.
func (d DateTime) EndOf(u Unit) (DateTime, error) { return boundary(d, u, true) }
func weekBoundary(d DateTime, w time.Weekday, end bool) DateTime {
	delta := int(w - d.t.Weekday())
	if end {
		delta = mod(delta, 7)
	} else {
		delta = -mod(-delta, 7)
	}
	x, _ := boundary(shiftDays(d, delta), "day", end)
	return x
}

// StartOfWeekOn implements Carbon's startOfWeek with an explicit first weekday.
func (d DateTime) StartOfWeekOn(w time.Weekday) DateTime { return weekBoundary(d, w, false) }

// EndOfWeekOn implements Carbon's endOfWeek with an explicit last weekday.
func (d DateTime) EndOfWeekOn(w time.Weekday) DateTime { return weekBoundary(d, w, true) }

func weekdayDelta(t time.Time, w time.Weekday, back bool) int {
	n := int(w - t.Weekday())
	if back {
		return -mod(-n, 7)
	}
	return mod(n, 7)
}
func nextWeekday(d DateTime, w time.Weekday, back bool) DateTime {
	n := weekdayDelta(d.t, w, back)
	if n == 0 {
		n = 7
		if back {
			n = -7
		}
	}
	return resolveWall(civilDay(d.t).AddDate(0, 0, n), d.zone(), d.t, true)
}

// Next implements Carbon's next weekday, strictly after the receiver, at local midnight.
func (d DateTime) Next(w time.Weekday) DateTime { return nextWeekday(d, w, false) }

// Previous implements Carbon's previous weekday, strictly before the receiver, at local midnight.
func (d DateTime) Previous(w time.Weekday) DateTime { return nextWeekday(d, w, true) }
func occurrence(d DateTime, u Unit, w *time.Weekday, end bool) (DateTime, error) {
	u = canonicalUnit(u)
	if u != "month" && u != "quarter" && u != "year" {
		return DateTime{}, errUnit
	}
	target := boundaryDay(d, u, end)
	if w != nil {
		target = target.AddDate(0, 0, weekdayDelta(target, *w, end))
	}
	return resolveWall(target, d.zone(), d.t, true), nil
}

// FirstOf implements Carbon's firstOfMonth, firstOfQuarter and firstOfYear.
func (d DateTime) FirstOf(u Unit, w *time.Weekday) (DateTime, error) {
	return occurrence(d, u, w, false)
}

// LastOf implements Carbon's lastOfMonth, lastOfQuarter and lastOfYear.
func (d DateTime) LastOf(u Unit, w *time.Weekday) (DateTime, error) { return occurrence(d, u, w, true) }

// NthOf implements Carbon's nthOfMonth, nthOfQuarter and nthOfYear.
func (d DateTime) NthOf(u Unit, n int, w time.Weekday) (DateTime, bool) {
	u = canonicalUnit(u)
	if n < -53 || n > 53 || (u != "month" && u != "quarter" && u != "year") {
		return DateTime{}, false
	}
	first, last := boundaryDay(d, u, false), boundaryDay(d, u, true)
	offset := weekdayDelta(first, w, false) + (max(n, 1)-1)*7
	if n < 0 {
		offset = weekdayDelta(first, w, true)
		if offset == 0 {
			offset = -7
		}
		offset += (n + 1) * 7
	}
	target := first.AddDate(0, 0, offset)
	if target.After(last) || target.Year() != first.Year() || u == "month" && target.Month() != first.Month() {
		return DateTime{}, false
	}
	return resolveWall(target, d.zone(), d.t, true), true
}

func weekend(w time.Weekday) bool { return w == time.Saturday || w == time.Sunday }
func dayClock(t time.Time) int64 {
	return int64(t.Hour()*3600+t.Minute()*60+t.Second())*1e6 + int64(t.Nanosecond()/1000)
}

// IsSameUnit implements Carbon's isSameUnit, comparing each operand's local calendar fields.
func (d DateTime) IsSameUnit(b DateTime, unit Unit) (bool, error) {
	a, t := d.t, b.t
	y, m, day := a.Date()
	yy, mm, dd := t.Date()
	sameDay := y == yy && m == mm && day == dd
	switch u := canonicalUnit(unit); u {
	case "microsecond":
		return wall(a).Equal(wall(t)), nil
	case "millisecond", "second", "minute", "hour":
		div := map[Unit]int64{"millisecond": 1e3, "second": 1e6, "minute": 60e6, "hour": 3600e6}[u]
		return sameDay && dayClock(a)/div == dayClock(t)/div, nil
	case "day":
		return sameDay, nil
	case "week":
		y, w := a.ISOWeek()
		yy, ww := t.ISOWeek()
		return y == yy && w == ww, nil
	case "month":
		return y == yy && m == mm, nil
	case "quarter":
		return y == yy && quarter(m) == quarter(mm), nil
	case "year":
		return y == yy, nil
	case "decade":
		return ordinalYear(y, 10, false) == ordinalYear(yy, 10, false), nil
	case "century":
		return ordinalYear(y, 100, true) == ordinalYear(yy, 100, true), nil
	case "millennium":
		return ordinalYear(y, 1000, true) == ordinalYear(yy, 1000, true), nil
	}
	return false, compatibilityError("Bad comparison unit: '" + string(unit) + "'")
}

// IsRelativeUnit implements Carbon's isLastUnit, isCurrentUnit and isNextUnit
// using offsets -1, 0 and +1 respectively.
func (d DateTime) IsRelativeUnit(now DateTime, u Unit, offset int) (bool, error) {
	a, e := d.SubUnit(u, float64(offset), false)
	if e != nil {
		return false, e
	}
	return a.IsSameUnit(in(now.t, d.zone()), u)
}

// Between implements Carbon's between, optionally including either endpoint.
func (d DateTime) Between(a, b DateTime, inclusive bool) bool {
	if a.t.After(b.t) {
		a, b = b, a
	}
	if inclusive {
		return !d.t.Before(a.t) && !d.t.After(b.t)
	}
	return d.t.After(a.t) && d.t.Before(b.t)
}

// Equal implements Carbon's eq, comparing instants.
func (d DateTime) Equal(other DateTime) bool { return d.t.Equal(other.t) }

// Compare implements Carbon's lt and gt comparisons, returning -1, 0 or 1.
func (d DateTime) Compare(other DateTime) int { return d.t.Compare(other.t) }

// Closest implements Carbon's closest by elapsed microseconds, choosing b on ties.
func (d DateTime) Closest(a, b DateTime) DateTime {
	if math.Abs(float64(a.t.UnixMicro()-d.t.UnixMicro())) < math.Abs(float64(b.t.UnixMicro()-d.t.UnixMicro())) {
		return a
	}
	return b
}

// Farthest implements Carbon's farthest by elapsed microseconds, choosing b on ties.
func (d DateTime) Farthest(a, b DateTime) DateTime {
	if math.Abs(float64(a.t.UnixMicro()-d.t.UnixMicro())) > math.Abs(float64(b.t.UnixMicro()-d.t.UnixMicro())) {
		return a
	}
	return b
}

// Average implements Carbon's average, rounding the elapsed midpoint toward the receiver.
func (d DateTime) Average(b DateTime) DateTime {
	delta := int64(float64(b.t.UnixMicro()-d.t.UnixMicro()) / 2)
	if half := d.t.UnixMicro() + delta; half < 0 {
		delta -= 2 * int64(mod(int(half), 1000000))
	}
	return shiftMicros(d, delta)
}

// IsStartOfDay implements Carbon's isStartOfDay with optional microsecond checking.
func (d DateTime) IsStartOfDay(microseconds bool) bool {
	n := dayClock(d.t)
	return n < 1e6 && (!microseconds || n == 0)
}

// IsEndOfDay implements Carbon's isEndOfDay with optional microsecond checking.
func (d DateTime) IsEndOfDay(microseconds bool) bool {
	n := dayClock(d.t)
	return n >= 86399e6 && (!microseconds || n == 86400e6-1)
}

// DifferenceOptions supplies Carbon's diffIn* absolute and UTC arguments.
type DifferenceOptions struct {
	// Absolute requests Carbon's nonnegative diffIn* result.
	Absolute bool
	// UTC requests Carbon's UTC calendar difference.
	UTC bool
}

func diffDays(a, b DateTime) float64 {
	if a.t.Equal(b.t) {
		return 0
	}
	lower := dayDistance(a.t, b.t)
	if lower > 0 && dayClock(a.t) > dayClock(b.t) {
		lower--
	}
	x := shiftDays(a, lower)
	upper := lower + 1
	if x.t.After(b.t) {
		upper = lower - 1
	}
	y := shiftDays(a, upper)
	width := float64(y.t.UnixMicro() - x.t.UnixMicro())
	fraction := float64(b.t.UnixMicro() - x.t.UnixMicro())
	return (float64(lower)*(width-fraction) + float64(upper)*fraction) / width
}
func monthFields(t time.Time) (int, int, int64) {
	y, m, d := t.Date()
	if y < 0 {
		return 0, -y, int64(m)
	}
	hms := t.Hour()*10000 + t.Minute()*100 + t.Second()
	return y, int(m), int64(d*1000000+hms)*1e6 + int64(t.Nanosecond()/1000)
}
func diffMonthsYears(a, b DateTime, u Unit) float64 {
	whole := 0
	factor := 1
	if u == "year" {
		bt := b.t.In(a.t.Location())
		whole = bt.Year() - a.t.Year()
		factor = 12
		_, m, d := a.t.Date()
		_, mm, dd := bt.Date()
		if whole > 0 && (m > mm || m == mm && (d > dd || d == dd && dayClock(a.t) > dayClock(bt))) {
			whole--
		}
	} else {
		y, m, t := monthFields(a.t)
		yy, mm, tt := monthFields(b.t)
		whole = (yy-y)*12 + mm - m
		if whole > 0 && t > tt {
			whole--
		} else if whole < 0 && t < tt {
			whole++
		}
		if whole < 0 {
			whole = -whole
		}
	}
	x := shiftMonths(a, whole*factor, true)
	if !x.t.Before(b.t) {
		return float64(whole)
	}
	y := shiftMonths(a, (whole+1)*factor, true)
	lo, _ := x.DiffInUnit(b, "day", DifferenceOptions{})
	hi, _ := b.DiffInUnit(y, "day", DifferenceOptions{})
	return float64(whole) + lo/(lo+hi)
}
func filteredDays(a, b DateTime, countWeekend bool, absolute bool) float64 {
	b = b.SetTime(a.t.Hour(), a.t.Minute(), a.t.Second(), a.t.Nanosecond()/1000)
	n := 0
	sign := 1
	if b.t.Before(a.t) {
		a, b = b, a
		if !absolute {
			sign = -1
		}
	}
	if a.kind != named || a.t.Location() == time.UTC {
		end := b.t.In(a.t.Location())
		days := dayDistance(a.t, end)
		if dayClock(a.t) < dayClock(end) {
			days++
		}
		w := mondayIndex(a.t)
		n = days / 7 * 2
		for i := 0; i < days%7; i++ {
			if (w+i)%7 >= 5 {
				n++
			}
		}
		if !countWeekend {
			n = days - n
		}
	} else {
		for a.t.Before(b.t) {
			if weekend(a.t.Weekday()) == countWeekend {
				n++
			}
			a = shiftDays(a, 1)
		}
	}
	return float64(n * sign)
}

// DiffInUnit implements Carbon's diffInUnit. Calendar days interpolate across DST transitions.
func (d DateTime) DiffInUnit(b DateTime, unit Unit, opt DifferenceOptions) (float64, error) {
	a := d
	u := canonicalUnit(unit)
	n := float64(b.t.UnixMicro() - a.t.UnixMicro())
	if opt.Absolute {
		n = math.Abs(n)
	}
	switch u {
	case "microsecond":
		return n, nil
	case "millisecond":
		return n / 1000, nil
	case "second":
		return n / 1000 / 1000, nil
	case "minute":
		return n / 1000 / 1000 / 60, nil
	case "hour":
		return n / 1000 / 1000 / 60 / 60, nil
	case "weekday", "weekendDay":
		return filteredDays(a, b, u == "weekendDay", opt.Absolute), nil
	case "day", "week", "month", "quarter", "year":
	default:
		switch u {
		case "century":
			unit = "centuries"
		case "millennium":
			unit = "millennia"
		default:
			unit = u + "s"
		}
		return 0, unknownUnit(unit)
	}
	if opt.UTC || u != "year" && a.TimezoneName() != b.TimezoneName() {
		a, b = in(a.t, utc), in(b.t, utc)
	}
	sign := 1.0
	if b.t.Before(a.t) {
		a, b = b, a
		if !opt.Absolute {
			sign = -1
		}
	}
	switch u {
	case "day":
		return sign * diffDays(a, b), nil
	case "week":
		return sign * diffDays(a, b) / 7, nil
	case "quarter":
		return sign * diffMonthsYears(a, b, "month") / 3, nil
	default:
		return sign * diffMonthsYears(a, b, u), nil
	}
}

// Min implements Carbon's min, choosing the other operand on a tie.
func (d DateTime) Min(other DateTime) DateTime {
	if d.Compare(other) < 0 {
		return d
	}
	return other
}

// Max implements Carbon's max, choosing the other operand on a tie.
func (d DateTime) Max(other DateTime) DateTime {
	if d.Compare(other) > 0 {
		return d
	}
	return other
}

// IsBirthday implements Carbon's isBirthday, matching month and day across years.
func (d DateTime) IsBirthday(other DateTime) bool {
	return d.Month() == other.Month() && d.Day() == other.Day()
}

// IsSameMonth implements Carbon's isSameMonth with the ofSameYear argument.
func (d DateTime) IsSameMonth(other DateTime, ofSameYear bool) bool {
	return d.Month() == other.Month() && (!ofSameYear || d.Year() == other.Year())
}

// IsSameQuarter implements Carbon's isSameQuarter with the ofSameYear argument.
func (d DateTime) IsSameQuarter(other DateTime, ofSameYear bool) bool {
	return d.Quarter() == other.Quarter() && (!ofSameYear || d.Year() == other.Year())
}

// IsRelativeDay implements Carbon's isYesterday, isToday and isTomorrow with
// offsets -1, 0 and +1 respectively, using the receiver's zone.
func (d DateTime) IsRelativeDay(now DateTime, offset int) bool {
	return dayDistance(d.t, shiftDays(in(now.t, d.zone()), offset).t) == 0
}
