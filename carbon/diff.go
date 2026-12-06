package carbon

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// DiffSyntax names Carbon's DIFF_* syntax constants.
type DiffSyntax uint8

const (
	// DiffAuto is Carbon's DIFF_RELATIVE_AUTO.
	DiffAuto DiffSyntax = iota
	// DiffAbsolute is Carbon's DIFF_ABSOLUTE.
	DiffAbsolute
	// DiffRelativeToNow is Carbon's DIFF_RELATIVE_TO_NOW.
	DiffRelativeToNow
	// DiffRelativeToOther is Carbon's DIFF_RELATIVE_TO_OTHER.
	DiffRelativeToOther
)
const (
	// NoZeroDiff is Carbon's NO_ZERO_DIFF option.
	NoZeroDiff uint32 = 1 << iota
	// JustNow is Carbon's JUST_NOW option.
	JustNow
	// OneDayWords is Carbon's ONE_DAY_WORDS option.
	OneDayWords
	// TwoDayWords is Carbon's TWO_DAY_WORDS option.
	TwoDayWords
	// SequentialPartsOnly is Carbon's SEQUENTIAL_PARTS_ONLY option.
	SequentialPartsOnly
	// RoundDiff is Carbon's ROUND option.
	RoundDiff
	// FloorDiff is Carbon's FLOOR option.
	FloorDiff
	// CeilDiff is Carbon's CEIL option.
	CeilDiff
)

// HumanOptions supplies Carbon's diffForHumans and forHumans parameters.
type HumanOptions struct {
	// Locale is Carbon's locale name. It defaults to English.
	Locale string
	// Syntax sets Carbon's diff syntax.
	Syntax DiffSyntax
	// Short selects Carbon's short unit labels.
	Short bool
	// Article selects Carbon's aUnit grammar.
	Article bool
	// Parts limits Carbon's output units. Zero uses the operation default.
	Parts int
	// Flags combines Carbon's diff options such as JustNow.
	Flags uint32
	// MinimumUnit is Carbon's minimumUnit option. Empty defaults to seconds.
	MinimumUnit string
	// Skip contains Carbon's skip unit names.
	Skip []string
	// Join selects Carbon's locale-aware join.
	Join bool
	// Glue sets Carbon's explicit pair of join separators.
	Glue *[2]string
	// JoinFunc implements Carbon's custom join callback.
	JoinFunc func([]string) string
}

var humanShort = [...]string{"y", "m", "w", "d", "h", "min", "s", "ms", "µs"}

func humanUnitMatches(i int, s string, sensitive bool) bool {
	if !sensitive {
		s = strings.ToLower(s)
	}
	n := string(intervalUnits[i])
	return s == n || s == n+"s" || s == humanShort[i]
}
func (o HumanOptions) skips(i int, sensitive bool) bool {
	for _, v := range o.Skip {
		if humanUnitMatches(i, v, sensitive) {
			return true
		}
	}
	return false
}

type humanPart struct {
	unit  int
	count int64
}
type humanDifference struct {
	parts         []humanPart
	empty, future bool
	syntax        DiffSyntax
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
func clockValues(us int64) [4]int64 {
	s := us / 1e6
	return [4]int64{s / 3600, s / 60 % 60, s % 60, us % 1e6}
}
func clockOffset(us int64, offset int) [4]int64 {
	c := clockValues(us)
	c[0] -= int64(offset / 3600)
	c[1] -= int64(offset / 60 % 60)
	c[2] -= int64(offset % 60)
	return c
}
func firstFold(d DateTime) bool {
	w := wall(d.t)
	_, before := w.Add(-36 * time.Hour).In(d.t.Location()).Zone()
	_, after := w.Add(36 * time.Hour).In(d.t.Location()).Zone()
	if before <= after || d.offset() != before {
		return false
	}
	return wall(w.Add(-time.Duration(after) * time.Second).In(d.t.Location())).Equal(w)
}
func calendarInterval(earlier, later DateTime, inverted bool) (IntervalParts, int64) {
	a, b := civilDay(earlier.t), civilDay(later.t)
	elapsed := later.t.UnixMicro() - earlier.t.UnixMicro()
	delta := later.offset() - earlier.offset()
	total := int64(dayDistance(a, b))
	if total < 0 {
		c := clockValues(elapsed - int64(delta)*1e6)
		return IntervalParts{Days: -total, Hours: c[0], Minutes: c[1], Seconds: c[2], Microseconds: c[3]}, -total
	}
	months := int64((b.Year()-a.Year())*12 + int(b.Month()-a.Month()))
	days := int64(b.Day() - a.Day())
	clock := dayClock(later.t) - dayClock(earlier.t)
	aDST, bDST := dst(earlier), dst(later)
	firstBorrow := false
	var c [4]int64
	if total == 0 {
		switch {
		case delta < 0 && clock < 0:
			f := int64(earlier.Micro() - later.Micro())
			s := later.t.Unix() - earlier.t.Unix()
			if f < 0 {
				s--
			}
			c = clockValues(s * 1e6)
			if aDST && !bDST {
				c[0] += int64(earlier.Hour() - later.Hour())
			} else if !aDST && bDST {
				c[0]--
			}
			c[3] = int64(mod(int(f), 1e6))
		case delta < 0 && (aDST == bDST || bDST && clock == 0):
			c = clockValues(clock)
		case clock < 0:
			c = clockValues(elapsed)
		case delta > 0 && !bDST:
			c = clockValues(clock)
		default:
			c = clockOffset(clock, delta)
		}
	} else {
		borrowed := clock < 0
		if borrowed {
			days--
			total--
		}
		remainder := int64(mod(int(clock), 86400e6))
		switch {
		case later.offset() < 0 && delta == 0 && later.t.Unix()-earlier.t.Unix() >= 86400 && firstFold(later):
			c = clockValues(remainder)
			c[0] = 24
			firstBorrow = true
		case borrowed && total == 0 && delta < 0 && aDST != bDST:
			c = clockOffset(remainder, delta)
		case delta > 0 && bDST && !aDST:
			anchorDate := b
			if borrowed {
				anchorDate = b.AddDate(0, 0, -1)
			}
			anchor := anchorDate.Add(time.Duration(dayClock(earlier.t)) * time.Microsecond)
			z := later.zone()
			early := anchor.Add(-36 * time.Hour).In(z.loc)
			_, before := early.Zone()
			projected := anchor.Add(-time.Duration(before) * time.Second)
			v := resolveWall(anchor, z, early, true).offset()
			if !wall(projected.In(z.loc)).Equal(anchor) && wall(resolveWall(anchor, z, early, true).t).After(anchor) {
				_, after := projected.In(z.loc).Zone()
				v = before
				if dayDistance(a, anchorDate) == 1 {
					_, prev := projected.Add(-time.Second).In(z.loc).Zone()
					if prev == after {
						v = after
					}
				}
			}
			c = clockOffset(remainder, max(0, later.offset()-v))
		default:
			c = clockValues(remainder)
		}
	}
	c[3] = storedMicros(c[3])
	borrow := time.Date(b.Year(), b.Month(), 1, 0, 0, 0, 0, time.UTC)
	if inverted {
		borrow = time.Date(a.Year(), a.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	for days < 0 && months > 0 {
		if !inverted {
			borrow = borrow.AddDate(0, -1, 0)
		}
		days += int64(daysInMonth(borrow.Year(), borrow.Month()))
		months--
		if inverted {
			borrow = borrow.AddDate(0, 1, 0)
		}
	}
	if firstBorrow {
		days--
	}
	return IntervalParts{months / 12, months % 12, days, c[0], c[1], c[2], c[3], inverted}, total
}

// DiffAsCarbonInterval implements Carbon's diffAsCarbonInterval with optional absolute output.
func DiffAsCarbonInterval(a, b DateTime, absolute bool) Interval {
	x, y := a, in(b.t, a.zone())
	neg := x.t.After(y.t)
	if neg {
		x, y = y, x
	}
	p, days := calendarInterval(x, y, neg)
	p.Days, p.Hours, p.Minutes, p.Seconds = abs64(p.Days), abs64(p.Hours), abs64(p.Minutes), abs64(p.Seconds)
	p.Invert = neg && !absolute
	return Interval{parts: p, days: days, hasDays: true, endpoints: &intervalEndpoints{a, b, absolute}}
}
func roundedAt(p IntervalParts, index int, flags uint32) IntervalParts {
	const day int64 = 86400e6
	const cycle int64 = 146097 * day
	months := p.Years*12 + p.Months
	us := p.Days*day + ((p.Hours*60+p.Minutes)*60+p.Seconds)*1e6 + p.Microseconds
	omitted := months/4800 + us/cycle
	origin := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	base := origin.AddDate(0, int(months%4800), 0)
	d := time.UnixMicro(base.UnixMicro() + us%cycle).UTC()
	if omitted == 0 && d.Before(origin) {
		d = time.UnixMicro(2*origin.UnixMicro() - d.UnixMicro()).UTC()
	}
	t := dayClock(d)
	dom := int64(d.Day() - 1)
	md := int64(daysInMonth(d.Year(), d.Month()))
	incr := func(rem, width int64) int64 {
		if flags&RoundDiff != 0 && 2*rem >= width || flags&RoundDiff == 0 && flags&CeilDiff != 0 && rem > 0 {
			return 1
		}
		return 0
	}
	start := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
	out := int64(0)
	switch index {
	case 0:
		width := md * day
		year := d.Year() + int(incr(int64(d.Month()-1)*width+dom*day+t, width*12))
		d = time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	case 1:
		d = start.AddDate(0, int(incr(dom*day+t, md*day)), 0)
	case 2, 3:
		n := int64(1)
		if index == 2 {
			n = 7
		}
		d = start.AddDate(0, 0, int((dom/n+incr(dom%n*day+t, n*day))*n))
	default:
		width := [8]int64{0, 0, 0, 0, 3600e6, 60e6, 1e6, 1}[index]
		rounded := (t/width + incr(t%width, width)) * width
		d = civilDay(d).AddDate(0, 0, int(rounded/day))
		out = rounded % day
	}
	c := clockValues(out)
	return IntervalParts{omitted*400 + int64(d.Year()-2000), int64(d.Month() - 1), int64(d.Day() - 1), c[0], c[1], c[2], c[3], false}
}
func selectHuman(p IntervalParts, o HumanOptions, future bool) humanDifference {
	if o.Flags&(RoundDiff|CeilDiff|FloorDiff) != 0 {
		original := p
		prev := math.MaxInt
		for {
			v := p.values(7)
			v[7] = v[7]*1000 + v[8]
			first, last, count := -1, 0, 0
			for i, n := range v[:8] {
				if n != 0 {
					if first < 0 {
						first = i
					}
					last = i
					count++
				}
			}
			if count <= o.Parts {
				break
			}
			width := last + 1 - first
			ix := min(width, prev-1) - 2
			if ix < 0 {
				break
			}
			p = roundedAt(original, first+ix, o.Flags)
			prev = width
		}
	}
	v := p.values(7)
	for i, r := range standardRatios {
		if v[i] != 0 && o.skips(i, false) {
			v[i+1] += v[i] * r
			v[i] = 0
		}
	}
	minimum := 6
	if o.MinimumUnit != "" {
		minimum = -1
		for i := range v {
			if string(intervalUnits[i]) == o.MinimumUnit || humanShort[i] == o.MinimumUnit {
				minimum = i
				break
			}
		}
	}
	fallback := 6
	out := humanDifference{syntax: o.Syntax, future: future}
	for i, n := range v {
		if n > 0 {
			out.parts = append(out.parts, humanPart{i, n})
		} else if o.Flags&SequentialPartsOnly != 0 && len(out.parts) > 0 {
			break
		}
		if len(out.parts) >= o.Parts {
			break
		}
		if i == minimum {
			fallback = i
			break
		}
	}
	if len(out.parts) == 0 {
		out.empty = true
		n := int64(0)
		if o.Flags&NoZeroDiff != 0 {
			n = 1
		}
		out.parts = append(out.parts, humanPart{fallback, n})
	}
	return out
}
func normalizedHuman(o HumanOptions, interval bool) HumanOptions {
	if o.Parts == 0 {
		if interval {
			o.Parts = math.MaxInt
		} else {
			o.Parts = 1
		}
	} else if o.Parts == -1 {
		o.Parts = math.MaxInt
	} else if o.Parts < 0 {
		o.Parts = 1
	}
	return o
}

// DiffForHumans implements Carbon's diffForHumans. Pass explicitOther=false for
// clock-relative wording such as "1 hour ago", or true for "1 hour before".
func DiffForHumans(date, reference DateTime, explicitOther bool, options ...HumanOptions) (string, error) {
	var o HumanOptions
	if len(options) > 0 {
		o = options[0]
	}
	o = normalizedHuman(o, false)
	if o.Syntax == DiffAuto {
		o.Syntax = DiffRelativeToNow
		if explicitOther {
			o.Syntax = DiffRelativeToOther
		}
	}
	reference = in(reference.t, date.zone())
	future := date.t.After(reference.t)
	a, b := date, reference
	if future {
		a, b = b, a
	}
	p, days := calendarInterval(a, b, future)
	if len(o.Skip) == 0 {
		p.Days, p.Hours, p.Minutes, p.Seconds, p.Microseconds = abs64(p.Days), abs64(p.Hours), abs64(p.Minutes), abs64(p.Seconds), abs64(p.Microseconds)
	} else if days >= 28 && (p.Years == 0 || o.skips(0, true)) && (p.Months == 0 || o.skips(1, true)) {
		p.Years, p.Months, p.Days = 0, 0, days
	}
	return renderHuman(selectHuman(p, o, future), o)
}

// ForHumans implements CarbonInterval::forHumans, defaulting to absolute wording and all parts.
func (i Interval) ForHumans(options ...HumanOptions) (string, error) {
	var o HumanOptions
	if len(options) > 0 {
		o = options[0]
	}
	o = normalizedHuman(o, true)
	if o.Syntax == DiffAuto {
		o.Syntax = DiffAbsolute
	}
	return renderHuman(selectHuman(i.parts, o, i.parts.Invert), o)
}

// String implements CarbonInterval::__toString in English.
func (i Interval) String() string { s, _ := i.ForHumans(); return s }

type translationError string

func (e translationError) Error() string { return string(e) }

func missingTranslation(locale, key string, n int64) error {
	// The generated locale samples preserve the exception sentinel, but not
	// the untranslated Symfony plural rule needed for its diagnostic.
	if locale == "vi" && key == "a_second" {
		const pattern = "{1}vài giây|]1, Inf[:count giây"
		return translationError(fmt.Sprintf(`Unable to choose a translation for "%s" with locale "%s" for value "%d". Double check that this translation has the correct plural options (e.g. "There is one apple|There are %%count%% apples").`, pattern, locale, n))
	}
	return translationError(fmt.Sprintf("Carbon locale %s has no translation for %s with count %d", locale, key, n))
}
