package carbon

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var intervalUnits = [...]Unit{"year", "month", "week", "day", "hour", "minute", "second", "millisecond", "microsecond"}
var standardRatios = [8]int64{12, 4, 7, 24, 60, 60, 1000, 1000}

// CascadeFactors overrides adjacent conversions for CarbonInterval::cascade and total.
type CascadeFactors struct{ ratios [8]int64 }

func (c CascadeFactors) values() [8]int64 {
	r := c.ratios
	for i, v := range r {
		if v == 0 {
			r[i] = standardRatios[i]
		}
	}
	return r
}
func unitIndex(u Unit) int {
	u = canonicalUnit(u)
	for i, v := range intervalUnits {
		if v == u {
			return i
		}
	}
	return -1
}

// WithRatio returns a local equivalent of CarbonInterval::setCascadeFactors for one unit.
func (c CascadeFactors) WithRatio(smaller Unit, ratio int64) (CascadeFactors, error) {
	i := unitIndex(smaller)
	if i < 1 || ratio < 1 || ratio > math.MaxUint32 {
		return CascadeFactors{}, errUnit
	}
	c.ratios[i-1] = ratio
	return c, nil
}

// IntervalParts stores PHP DateInterval's individual fields.
type IntervalParts struct {
	// Years is PHP DateInterval.y.
	Years int64
	// Months is PHP DateInterval.m.
	Months int64
	// Days is PHP DateInterval.d, including weeks.
	Days int64
	// Hours is PHP DateInterval.h.
	Hours int64
	// Minutes is PHP DateInterval.i.
	Minutes int64
	// Seconds is PHP DateInterval.s.
	Seconds int64
	// Microseconds is PHP DateInterval.f in whole microseconds.
	Microseconds int64
	// Invert is the PHP DateInterval.invert flag.
	Invert bool
}

type intervalEndpoints struct {
	a, b     DateTime
	absolute bool
}

// Interval represents CarbonInterval and optionally remembers the date-difference endpoints.
type Interval struct {
	parts     IntervalParts
	days      int64
	endpoints *intervalEndpoints
	hasDays   bool
}

// NewInterval constructs a CarbonInterval from explicit PHP DateInterval fields.
func NewInterval(parts IntervalParts) Interval { return Interval{parts: parts} }

// IntervalOf implements CarbonInterval's unit constructors, such as CarbonInterval::weeks(2).
func IntervalOf(u Unit, n int64) (Interval, error) {
	var p IntervalParts
	switch unitIndex(u) {
	case 0:
		p.Years = n
	case 1:
		p.Months = n
	case 2:
		if n > math.MaxInt64/7 || n < math.MinInt64/7 {
			return Interval{}, errDate
		}
		p.Days = n * 7
	case 3:
		p.Days = n
	case 4:
		p.Hours = n
	case 5:
		p.Minutes = n
	case 6:
		p.Seconds = n
	case 7:
		if n > math.MaxInt64/1000 || n < math.MinInt64/1000 {
			return Interval{}, errDate
		}
		p.Microseconds = storedMicros(n * 1000)
	case 8:
		p.Microseconds = storedMicros(n)
	default:
		return Interval{}, errUnit
	}
	return NewInterval(p), nil
}
func storedMicros(n int64) int64 { return int64(float64(n) / 1e6 * 1e6) }

// Parts returns the PHP DateInterval fields.
func (i Interval) Parts() IntervalParts { return i.parts }

// TotalDays returns PHP DateInterval.days when the interval came from a date difference.
func (i Interval) TotalDays() (int64, bool) { return i.days, i.hasDays }

// Invert implements CarbonInterval::invert, preserving the signs of individual fields.
func (i Interval) Invert(inverted bool) Interval {
	if i.parts.Invert != inverted {
		i.parts.Invert = inverted
		i.endpoints = nil
	}
	return i
}
func (p IntervalParts) values(perWeek int64) [9]int64 {
	return [9]int64{p.Years, p.Months, p.Days / perWeek, p.Days % perWeek, p.Hours, p.Minutes, p.Seconds, p.Microseconds / 1000, p.Microseconds % 1000}
}
func (p IntervalParts) hasTime() bool {
	return p.Hours != 0 || p.Minutes != 0 || p.Seconds != 0 || p.Microseconds != 0
}

// Cascade implements CarbonInterval::cascade, defaulting to Carbon's standard factors.
func (i Interval) Cascade(factors ...CascadeFactors) (Interval, error) {
	var c CascadeFactors
	if len(factors) > 0 {
		c = factors[0]
	}
	r := c.values()
	p := i.parts
	v := p.values(r[2])
	v[7], v[8] = p.Microseconds/r[7], p.Microseconds%r[7]
	carry := func(a [9]int64) ([9]int64, error) {
		for j := 7; j >= 0; j-- {
			q, rem := a[j+1]/r[j], a[j+1]%r[j]
			if rem < 0 {
				q--
				rem += r[j]
			}
			n, ok := checkedSum(a[j], q)
			if !ok {
				return a, errDate
			}
			a[j], a[j+1] = n, rem
		}
		return a, nil
	}
	a, err := carry(v)
	if err != nil {
		return Interval{}, err
	}
	neg, pos := false, false
	for _, n := range a {
		neg = neg || n < 0
		pos = pos || n > 0
	}
	if neg {
		if pos {
			for j := range v {
				if v[j] == math.MinInt64 {
					return Interval{}, errDate
				}
				v[j] = -v[j]
			}
			a, err = carry(v)
			if err != nil {
				return Interval{}, err
			}
		} else {
			for j := range a {
				if a[j] == math.MinInt64 {
					return Interval{}, errDate
				}
				a[j] = -a[j]
			}
		}
	}
	np := IntervalParts{a[0], a[1], a[2]*r[2] + a[3], a[4], a[5], a[6], storedMicros(a[7]*r[7] + a[8]), p.Invert != neg}
	if p != np {
		i.parts = np
		i.endpoints = nil
	}
	return i, nil
}

// Total implements CarbonInterval::total with optional custom cascade factors.
func (i Interval) Total(u Unit, factors ...CascadeFactors) (float64, error) {
	j := unitIndex(u)
	if j < 0 {
		return 0, errUnit
	}
	if e := i.endpoints; e != nil {
		return e.a.DiffInUnit(e.b, u, DifferenceOptions{Absolute: e.absolute})
	}
	var c CascadeFactors
	if len(factors) > 0 {
		c = factors[0]
	}
	r := c.values()
	v := i.parts.values(r[2])
	week := j == 2
	if week {
		j++
	}
	n := 0.0
	for k := 8; k > j; k-- {
		n = (n + float64(v[k])) / float64(r[k-1])
	}
	n += float64(v[j])
	factor := 1.0
	for k := j - 1; k >= 0; k-- {
		factor *= float64(r[k])
		n += float64(v[k]) * factor
	}
	if i.parts.Invert {
		n = -n
	}
	if week {
		n /= float64(r[2])
	}
	return n, nil
}

// Spec implements CarbonInterval::spec. It uses unsigned fields and omits fractions.
func (i Interval) Spec() string { return i.SpecWith(false, false) }

// SpecWith implements CarbonInterval::spec with the microseconds and withNegatives options.
func (i Interval) SpecWith(micros, negatives bool) string {
	p := i.parts
	var b strings.Builder
	if negatives && p.Invert {
		b.WriteByte('-')
	}
	b.WriteByte('P')
	component := func(n int64) uint64 {
		if n < 0 {
			return uint64(-(n + 1)) + 1
		}
		return uint64(n)
	}
	write := func(n int64, c byte) {
		if n == 0 {
			return
		}
		if negatives {
			b.WriteString(strconv.FormatInt(n, 10))
		} else {
			b.WriteString(strconv.FormatUint(component(n), 10))
		}
		b.WriteByte(c)
	}
	write(p.Years, 'Y')
	write(p.Months, 'M')
	write(p.Days, 'D')
	if p.Hours != 0 || p.Minutes != 0 || p.Seconds != 0 || micros && p.Microseconds != 0 {
		b.WriteByte('T')
		write(p.Hours, 'H')
		write(p.Minutes, 'M')
		if micros && p.Microseconds != 0 {
			if !negatives {
				u := component(p.Microseconds)
				fmt.Fprintf(&b, "%d.%06dS", component(p.Seconds)+u/1e6, u%1e6)
			} else {
				whole, sub := p.Seconds+p.Microseconds/1e6, p.Microseconds%1e6
				if whole > 0 && sub < 0 {
					whole--
					sub += 1e6
				} else if whole < 0 && sub > 0 {
					whole++
					sub -= 1e6
				}
				if whole < 0 || sub < 0 {
					b.WriteByte('-')
				}
				fmt.Fprintf(&b, "%d.%06dS", component(whole), component(sub))
			}
		} else {
			write(p.Seconds, 'S')
		}
	}
	if b.Len() == 1 {
		return "PT0S"
	}
	return b.String()
}

// Format implements PHP DateInterval::format, for example "%R%d %H:%I:%S".
func (i Interval) Format(pattern string) string {
	p := i.parts
	var b strings.Builder
	esc := false
	for _, c := range pattern {
		if !esc {
			if c == '%' {
				esc = true
			} else {
				b.WriteRune(c)
			}
			continue
		}
		esc = false
		width := 0
		n := int64(0)
		switch c {
		case 'y', 'Y':
			n = p.Years
		case 'm', 'M':
			n = p.Months
		case 'd', 'D':
			n = p.Days
		case 'h', 'H':
			n = p.Hours
		case 'i', 'I':
			n = p.Minutes
		case 's', 'S':
			n = p.Seconds
		case 'f', 'F':
			n = p.Microseconds
		case '%':
			b.WriteRune(c)
			continue
		case 'R', 'r':
			if p.Invert {
				b.WriteByte('-')
			} else if c == 'R' {
				b.WriteByte('+')
			}
			continue
		case 'a':
			if i.hasDays {
				fmt.Fprint(&b, i.days)
			} else {
				b.WriteString("(unknown)")
			}
			continue
		default:
			b.WriteByte('%')
			b.WriteRune(c)
			continue
		}
		if c == 'F' {
			width = 6
		} else if c >= 'A' && c <= 'Z' {
			width = 2
		}
		fmt.Fprintf(&b, "%0*d", width, n)
	}
	return b.String()
}
func checkedSum(a, b int64) (int64, bool) {
	r := a + b
	return r, !(a >= 0 && b > 0 && r < 0 || a < 0 && b < 0 && r >= 0)
}
func checkedMultiply(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	if a == math.MinInt64 && b == -1 || b == math.MinInt64 && a == -1 {
		return 0, false
	}
	r := a * b
	return r, r/a == b
}

// ParseInterval implements CarbonInterval::make for ISO specifications and English definitions.
func ParseInterval(s string) (Interval, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "P") || strings.HasPrefix(s, "-P") {
		return parseIntervalSpec(s)
	}
	return parseIntervalWords(s)
}
func parseIntervalSpec(spec string) (Interval, error) {
	invalid := func() (Interval, error) { return Interval{}, compatibilityError("Invalid duration: " + spec) }
	inverted := strings.HasPrefix(spec, "-")
	s, ok := strings.CutPrefix(strings.TrimPrefix(spec, "-"), "P")
	if !ok {
		return invalid()
	}
	var f [7]string
	next := 0
	clock := false
	count := 0
	for s != "" {
		if s[0] == 'T' && !clock {
			clock = true
			s = s[1:]
			continue
		}
		j := strings.IndexFunc(s, func(c rune) bool { return !(c >= '0' && c <= '9' || c == '-' || c == '+' || c == '.') })
		if j <= 0 {
			return invalid()
		}
		k := -1
		if clock {
			ix := strings.IndexByte("HMS", s[j])
			if ix >= 0 {
				k = 4 + ix
			}
		} else {
			k = strings.IndexByte("YMWD", s[j])
		}
		if k < next {
			return invalid()
		}
		next = k + 1
		f[k] = s[:j]
		s = s[j+1:]
		count++
	}
	if count == 0 {
		return invalid()
	}
	native := true
	var whole [7]int64
	var fractions [7]float64
	var micros int64
	for j, text := range f {
		if text == "" {
			continue
		}
		integer, decimal, hasDot := strings.Cut(text, ".")
		if strings.Trim(text, "0123456789") != "" {
			native = false
		}
		n, e := strconv.ParseInt(integer, 10, 64)
		if e != nil && !(hasDot && (integer == "" || integer == "-" || integer == "+")) {
			return invalid()
		}
		whole[j] = n
		if hasDot {
			if decimal == "" || strings.Trim(decimal, "0123456789") != "" {
				return invalid()
			}
			x, e := strconv.ParseFloat(text, 64)
			if e != nil {
				return invalid()
			}
			fractions[j] = x - float64(n)
			if j == 6 {
				micros = int64(fraction(decimal))
			}
		}
	}
	days, ok := checkedMultiply(whole[2], 7)
	if !ok {
		return invalid()
	}
	days, ok = checkedSum(days, whole[3])
	if !ok {
		return invalid()
	}
	fd := fractions[2]*7 + fractions[3]
	step := int64(fd)
	if fd < 0 && days > 0 {
		step = int64(math.Floor(fd))
	} else if fd > 0 && days < 0 {
		step = int64(math.Ceil(fd))
	}
	combined, ok := checkedSum(days, step)
	if !ok {
		return invalid()
	}
	u := storedMicros(micros)
	components := [6]int64{whole[0], whole[1], combined, whole[4], whole[5], whole[6]}
	adjusted := components
	inv := native && inverted
	if fractions != ([7]float64{}) {
		delta, e := parseIntervalWords(fmt.Sprintf("%.14fd %.14fh %.14fm %.6fs %d microseconds", fd-float64(step), fractions[4], fractions[5], fractions[6]-float64(micros)/1e6, micros-u))
		if e != nil {
			return Interval{}, e
		}
		p := delta.parts
		pos, neg := u+p.Microseconds > 0, u+p.Microseconds < 0
		for j, n := range [6]int64{p.Years, p.Months, p.Days, p.Hours, p.Minutes, p.Seconds} {
			adjusted[j], ok = checkedSum(adjusted[j], n)
			if !ok {
				return invalid()
			}
			pos = pos || adjusted[j] > 0
			neg = neg || adjusted[j] < 0
		}
		if !pos && neg {
			for j := range adjusted {
				adjusted[j] = -adjusted[j]
			}
			inv = true
		}
	}
	for j, n := range components {
		if n < 0 {
			adjusted[j] = n
		}
	}
	if whole[2] < 0 {
		adjusted[2] = whole[2] * 7
	}
	if whole[3] < 0 {
		adjusted[2] = whole[3]
	}
	return NewInterval(IntervalParts{adjusted[0], adjusted[1], adjusted[2], adjusted[3], adjusted[4], adjusted[5], u, inv}), nil
}

var wordUnits = map[string]struct {
	i int
	m int64
}{
	"millennia": {0, 1000}, "millennium": {0, 1000}, "century": {0, 100}, "centuries": {0, 100}, "decade": {0, 10}, "decades": {0, 10},
	"year": {0, 1}, "years": {0, 1}, "y": {0, 1}, "yr": {0, 1}, "yrs": {0, 1}, "quarter": {1, 3}, "quarters": {1, 3},
	"month": {1, 1}, "months": {1, 1}, "mo": {1, 1}, "mos": {1, 1}, "week": {2, 1}, "weeks": {2, 1}, "w": {2, 1},
	"day": {3, 1}, "days": {3, 1}, "d": {3, 1}, "hour": {4, 1}, "hours": {4, 1}, "h": {4, 1}, "minute": {5, 1}, "minutes": {5, 1}, "m": {5, 1},
	"second": {6, 1}, "seconds": {6, 1}, "s": {6, 1}, "millisecond": {7, 1}, "milliseconds": {7, 1}, "milli": {7, 1}, "ms": {7, 1},
	"microsecond": {8, 1}, "microseconds": {8, 1}, "micro": {8, 1}, "µs": {8, 1},
}

func parseIntervalWords(text string) (Interval, error) {
	invalid := func() (Interval, error) {
		return Interval{}, compatibilityError("Invalid interval definition: " + text)
	}
	var v [9]int64
	for s := strings.TrimSpace(text); s != ""; {
		k := strings.IndexFunc(s, func(c rune) bool { return !(c == '-' || c == '.' || c >= '0' && c <= '9') })
		if k < 0 {
			return invalid()
		}
		number, rest := s[:k], strings.TrimSpace(s[k:])
		j := strings.IndexFunc(rest, func(c rune) bool { return unicode.IsSpace(c) || c == '-' || c >= '0' && c <= '9' })
		if j < 0 {
			j = len(rest)
		}
		u, ok := wordUnits[strings.ToLower(rest[:j])]
		if !ok {
			return invalid()
		}
		s = strings.TrimSpace(rest[j:])
		integer, decimal, _ := strings.Cut(number, ".")
		n, err := strconv.ParseInt(integer, 10, 64)
		if err != nil {
			return invalid()
		}
		vn, ok := checkedMultiply(n, u.m)
		if !ok {
			return invalid()
		}
		v[u.i], ok = checkedSum(v[u.i], vn)
		if !ok {
			return invalid()
		}
		if decimal != "" && u.i >= 2 {
			x, err := strconv.ParseFloat(number, 64)
			if err != nil {
				return invalid()
			}
			f := x - float64(n)
			for k := u.i; k < 8 && math.Round(f*1e6) != 0; k++ {
				f *= float64(standardRatios[k])
				n := math.Trunc(f)
				if k == 7 {
					n = math.Round(f)
				}
				v[k+1], ok = checkedSum(v[k+1], int64(n))
				if !ok {
					return invalid()
				}
				f -= n
			}
		}
	}
	days := v[3]
	if days >= 0 {
		n, ok := checkedMultiply(v[2], 7)
		if !ok {
			return invalid()
		}
		if v[2] < 0 {
			days = n
		} else {
			days, ok = checkedSum(days, n)
			if !ok {
				return invalid()
			}
		}
	}
	u, ok := checkedMultiply(v[7], 1000)
	if !ok {
		return invalid()
	}
	u, ok = checkedSum(u, v[8])
	if !ok {
		return invalid()
	}
	return NewInterval(IntervalParts{v[0], v[1], days, v[4], v[5], v[6], storedMicros(u), false}), nil
}

// AddInterval implements Carbon's add(DateInterval), applying calendar fields before elapsed time.
func (d DateTime) AddInterval(i Interval) (DateTime, error) { return d.shiftInterval(i, false) }

// SubInterval implements Carbon's sub(DateInterval).
func (d DateTime) SubInterval(i Interval) (DateTime, error) { return d.shiftInterval(i, true) }
func (d DateTime) shiftInterval(i Interval, subtract bool) (DateTime, error) {
	p := i.parts
	sign := int64(1)
	if p.Invert != subtract {
		sign = -1
	}
	for _, check := range [][2]int64{{p.Years, 30000}, {p.Months, 360000}, {p.Days, 12000000}, {p.Hours, 3e8}, {p.Minutes, 18e9}, {p.Seconds, 1.2e12}, {p.Microseconds, 1.2e18}} {
		if check[0] > check[1] || check[0] < -check[1] {
			return DateTime{}, errDate
		}
	}
	months, days := sign*(p.Years*12+p.Months), sign*p.Days
	if months != 0 || days != 0 {
		t := wall(d.t)
		d = resolveWall(time.Date(t.Year(), t.Month()+time.Month(months), t.Day()+int(days), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC), d.zone(), d.t, true)
	}
	n := ((p.Hours*60+p.Minutes)*60+p.Seconds)*1e6 + p.Microseconds
	d = shiftMicros(d, sign*n)
	if d.Year() < -9999 || d.Year() > 9999 {
		return DateTime{}, errDate
	}
	return d, nil
}

// IsStartOfDayWithin implements Carbon's isStartOfDay(interval: ...), excluding the far edge.
func (d DateTime) IsStartOfDayWithin(i Interval) (bool, error) {
	a, _ := d.StartOf("day")
	b, err := a.AddInterval(i)
	return wall(d.t).Before(wall(b.t)), err
}

// IsEndOfDayWithin implements Carbon's isEndOfDay(interval: ...), excluding the far edge.
func (d DateTime) IsEndOfDayWithin(i Interval) (bool, error) {
	a, _ := d.EndOf("day")
	b, err := a.SubInterval(i)
	return wall(d.t).After(wall(b.t)), err
}
