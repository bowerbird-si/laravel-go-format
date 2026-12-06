package carbon

import (
	"errors"
	"iter"
	"math"
	"strconv"
	"strings"
)

// Period implements CarbonPeriod with inclusive bounds and an implicit one-day step.
type Period struct {
	start                    DateTime
	end                      *DateTime
	step                     *Interval
	count                    *int
	excludeStart, excludeEnd bool
}

// NewPeriod implements CarbonPeriod::create with a one-day step.
func NewPeriod(start DateTime) Period { return Period{start: start} }

// WithInterval implements CarbonPeriod::setDateInterval. A zero step is invalid.
func (p Period) WithInterval(i Interval) (Period, error) {
	q := i.parts
	q.Invert = false
	if q == (IntervalParts{}) {
		return Period{}, compatibilityError("Empty interval is not accepted.")
	}
	p.step = &i
	return p, nil
}

// WithEnd implements CarbonPeriod::setEndDate.
func (p Period) WithEnd(d DateTime) Period { p.end = &d; return p }

// WithRecurrences implements CarbonPeriod::setRecurrences.
func (p Period) WithRecurrences(n int) Period { n = max(0, n); p.count = &n; return p }

// Excluding implements CarbonPeriod's EXCLUDE_START_DATE and EXCLUDE_END_DATE flags.
func (p Period) Excluding(start, end bool) Period {
	p.excludeStart, p.excludeEnd = start, end
	return p
}

// ParsePeriod implements CarbonPeriod::createFromIso, for example "R5/2024-01-01/P1D".
func ParsePeriod(spec string) (Period, error) {
	invalid := errors.New("invalid ISO period")
	segments := splitPeriodSpec(spec)
	if len(segments) == 0 {
		return Period{}, invalid
	}
	var count *int
	if repeat, ok := strings.CutPrefix(segments[0], "R"); ok {
		segments = segments[1:]
		if repeat != "" {
			n, e := strconv.Atoi(repeat)
			if e != nil || n < 0 {
				return Period{}, invalid
			}
			count = &n
		}
	}
	if len(segments) < 1 || len(segments) > 3 {
		return Period{}, invalid
	}
	parse := func(s string) (DateTime, error) {
		if s == "" || !(s[0] == '-' || s[0] >= '0' && s[0] <= '9') {
			return DateTime{}, errors.New("ISO period requires an explicit date")
		}
		return Parse(s, "UTC", DateTime{})
	}
	start, e := parse(segments[0])
	if e != nil {
		return Period{}, e
	}
	p := NewPeriod(start)
	p.count = count
	segments = segments[1:]
	if len(segments) > 0 && (strings.HasPrefix(segments[0], "P") || strings.HasPrefix(segments[0], "-P")) {
		step, e := ParseInterval(segments[0])
		if e != nil {
			return Period{}, e
		}
		p, e = p.WithInterval(step)
		if e != nil {
			return Period{}, e
		}
		segments = segments[1:]
	}
	if len(segments) > 1 {
		return Period{}, invalid
	}
	if len(segments) == 1 {
		end, e := parse(segments[0])
		if e != nil {
			return Period{}, e
		}
		p = p.WithEnd(end)
	}
	return p, nil
}
func splitPeriodSpec(s string) []string {
	var parts []string
	brackets := 0
	n := 0
	for i, c := range s {
		if c == '[' {
			brackets++
		} else if c == ']' {
			brackets--
		} else if c == '/' && brackets == 0 {
			parts = append(parts, s[n:i])
			n = i + 1
		}
	}
	return append(parts, s[n:])
}
func (p Period) interval() Interval {
	if p.step != nil {
		return *p.step
	}
	return NewInterval(IntervalParts{Days: 1})
}

// Spec implements CarbonPeriod::spec, omitting the implicit one-day step.
func (p Period) Spec() string {
	s := ""
	if p.count != nil {
		s = "R" + strconv.Itoa(*p.count) + "/"
	}
	s += Format(p.start, "c")
	if p.step != nil {
		s += "/" + p.step.Spec()
	}
	if p.end != nil {
		s += "/" + Format(*p.end, "c")
	}
	return s
}

// String implements CarbonPeriod::toString in English.
func (p Period) String() string {
	s := "Every "
	if p.count != nil {
		if *p.count == 1 {
			s = "Once every "
		} else {
			s = strconv.Itoa(*p.count) + " times every "
		}
	}
	label, _ := p.interval().ForHumans(HumanOptions{Join: true})
	pattern := "Y-m-d"
	if !p.start.IsStartOfDay(false) || p.end != nil && !p.end.IsStartOfDay(false) {
		pattern = "Y-m-d H:i:s"
	}
	s += label + " from " + Format(p.start, pattern)
	if p.end != nil {
		s += " to " + Format(*p.end, pattern)
	}
	return s
}

// All implements bounded CarbonPeriod iteration. A cap also allows iteration over open periods.
func (p Period) All(cap ...int) (iter.Seq[DateTime], error) {
	limit := math.MaxInt
	if len(cap) > 0 {
		limit = max(0, cap[0])
	} else if p.count == nil && p.end == nil {
		return nil, errors.New("period iteration requires an end, recurrence count, or cap")
	}
	if p.count != nil {
		limit = min(limit, *p.count)
	}
	step := p.interval()
	pos, neg := false, false
	q := step.parts
	for _, n := range [...]int64{q.Years, q.Months, q.Days, q.Hours, q.Minutes, q.Seconds, q.Microseconds} {
		pos = pos || n > 0
		neg = neg || n < 0
	}
	if pos && neg {
		return nil, errors.New("period interval requires a common sign on all fields")
	}
	descending := step.parts.Invert != neg
	return func(yield func(DateTime) bool) {
		d := p.start
		z := d.zone()
		useUTC := step.parts.hasTime()
		if useUTC {
			d = in(d.t, utc)
		}
		if p.excludeStart {
			var err error
			d, err = d.AddInterval(step)
			if err != nil {
				return
			}
		}
		for n := 0; n < limit; n++ {
			if p.end != nil {
				cmp := d.Compare(*p.end)
				if cmp == 0 && p.excludeEnd || cmp > 0 && !descending || cmp < 0 && descending {
					return
				}
			}
			out := d
			if useUTC {
				out = in(d.t, z)
			}
			if !yield(out) {
				return
			}
			next, err := d.AddInterval(step)
			if err != nil || next.Equal(d) || p.end != nil && (next.Compare(d) < 0) != descending {
				return
			}
			d = next
		}
	}, nil
}

// ToArray implements CarbonPeriod::toArray with a 100,000 date collection limit.
func (p Period) ToArray() ([]DateTime, error) {
	if p.count == nil && p.end == nil {
		return nil, errors.New("period iteration requires an end or recurrence count")
	}
	dates, err := p.All(100001)
	if err != nil {
		return nil, err
	}
	var a []DateTime
	for d := range dates {
		if len(a) == 100000 {
			return nil, errors.New("period collection item limit exceeded")
		}
		a = append(a, d)
	}
	return a, nil
}
