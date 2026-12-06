package carbon

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

type tokenKind uint8

const (
	tokNothing tokenKind = iota
	tokDate
	tokDateTime
	tokISOWeek
	tokYear
	tokTime
	tokZone
	tokEpoch
	tokReset
	tokBoundary
	tokWeekday
	tokWeek
	tokRelative
	tokAgo
)

type token struct {
	kind     tokenKind
	cal      calendarFields
	clock    parseClock
	syntax   int
	zone     zone
	n, m     int
	unit     string
	reset    bool
	boundary monthBoundary
	weekday  relativeWeekday
}
type calendarFields struct {
	year, month, day *int
	monthFirst       bool
}

func pointer(n int) *int { return &n }
func fullCalendar(y, m, d int) calendarFields {
	return calendarFields{pointer(y), pointer(m), pointer(d), false}
}
func (c calendarFields) full() bool { return c.year != nil && c.month != nil && c.day != nil }
func selected(p *int, n int) int {
	if p != nil {
		return *p
	}
	return n
}

type parseClock struct{ seconds, micros int }

const (
	standard = iota
	compactMinute
	compactMinuteT
	partialDateSeconds
	incompatiblePartialDate
)

type tokenPattern struct {
	re       *regexp.Regexp
	group    map[string]int
	boundary int
}
type tokenMatch struct {
	pattern tokenPattern
	input   string
	indexes []int
}

func (m *tokenMatch) String() string {
	end := m.indexes[1]
	if b := m.pattern.boundary; b >= 0 && m.indexes[2*b] >= 0 {
		end = m.indexes[2*b]
	}
	return m.input[:end]
}
func compilePatterns(ps ...string) []tokenPattern {
	out := make([]tokenPattern, len(ps))
	for i, p := range ps {
		r := regexp.MustCompile(p)
		g := map[string]int{}
		for j, name := range r.SubexpNames() {
			if name != "" {
				g[name] = j
			}
		}
		out[i] = tokenPattern{r, g, r.SubexpIndex("boundary")}
	}
	return out
}
func capture(m *tokenMatch, name string) string {
	if j, ok := m.pattern.group[name]; ok && m.indexes[2*j] >= 0 {
		return m.input[m.indexes[2*j]:m.indexes[2*j+1]]
	}
	return ""
}
func bounded(s string, max int) (int, bool) {
	n, e := strconv.Atoi(s)
	return n, e == nil && n >= 0 && n <= max
}
func yearNumber(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	if len(s) <= 2 {
		if n < 70 {
			n += 2000
		} else {
			n += 1900
		}
	}
	return n, true
}
func fraction(s string) int {
	if len(s) > 6 {
		s = s[:6]
	}
	n, _ := strconv.Atoi(s)
	for i := len(s); i < 6; i++ {
		n *= 10
	}
	return n
}
func monthNamed(s string) (int, bool) {
	roman := [...]string{"i", "ii", "iii", "iv", "v", "vi", "vii", "viii", "ix", "x", "xi", "xii"}
	s = strings.ToLower(s)
	if s == "sept" {
		return 9, true
	}
	for i, m := range months {
		l := strings.ToLower(m)
		if s == l || s == l[:3] || s == roman[i] {
			return i + 1, true
		}
	}
	return 0, false
}
func parseCalendar(m *tokenMatch) (calendarFields, bool) {
	var c calendarFields
	if s := capture(m, "year"); s != "" {
		n, ok := yearNumber(s)
		if !ok {
			return c, false
		}
		c.year = pointer(n)
	}
	s := capture(m, "month")
	n, ok := bounded(s, 12)
	if !ok {
		n, ok = monthNamed(s)
	}
	if !ok {
		return c, false
	}
	c.month = pointer(n)
	if s := capture(m, "day"); s != "" {
		n, ok := bounded(s, 31)
		if !ok {
			return c, false
		}
		c.day = pointer(n)
	} else if c.year != nil {
		c.day = pointer(1)
	}
	return c, true
}
func calendarToken(m *tokenMatch, monthFirst bool) (token, bool) {
	y, _ := strconv.Atoi(capture(m, "year"))
	if s := capture(m, "week"); s != "" {
		w, _ := strconv.Atoi(s)
		d := 1
		if v := capture(m, "isoday"); v != "" {
			d, _ = strconv.Atoi(v)
		}
		jump := (w-1)*7 + d - 1 - mondayIndex(time.Date(y, 1, 4, 0, 0, 0, 0, time.UTC)) + 3
		return token{kind: tokISOWeek, cal: fullCalendar(y, 1, 1), n: jump}, true
	}
	if s := capture(m, "ordinal"); s != "" {
		d, ok := bounded(s, 366)
		return token{kind: tokDate, cal: fullCalendar(y, 1, d)}, ok && d != 0
	}
	c, ok := parseCalendar(m)
	if !ok {
		return token{}, false
	}
	if c.year == nil && c.day == nil && strings.Trim(strings.ToLower(capture(m, "month")), "ivx") == "" {
		return token{}, false
	}
	c.monthFirst = monthFirst
	return token{kind: tokDate, cal: c}, true
}
func clockToken(m *tokenMatch) (parseClock, bool) {
	h, ok := bounded(capture(m, "hour"), 24)
	if !ok {
		return parseClock{}, false
	}
	n, s := 0, 0
	if v := capture(m, "minute"); v != "" {
		n, ok = bounded(v, 59)
		if !ok {
			return parseClock{}, false
		}
	}
	if v := capture(m, "second"); v != "" {
		s, ok = bounded(v, 60)
		if !ok {
			return parseClock{}, false
		}
	}
	if v := strings.ToLower(capture(m, "meridiem")); v != "" {
		if h < 1 || h > 12 {
			return parseClock{}, false
		}
		h %= 12
		if v[0] == 'p' {
			h += 12
		}
	}
	return parseClock{h*3600 + n*60 + s, fraction(capture(m, "fraction"))}, true
}
func weekdayWord(s string) (int, bool) {
	switch s {
	case "tues":
		return 1, true
	case "thur", "thurs":
		return 3, true
	}
	for i, v := range weekdays {
		l := strings.ToLower(v)
		if s == l || s == l[:3] || s == l+"s" {
			return (i + 6) % 7, true
		}
	}
	return 0, false
}
func ordinalWord(s string) (int, bool) {
	switch s {
	case "last", "previous":
		return -1, true
	case "next":
		return 1, true
	case "this":
		return 0, true
	}
	for i, v := range [...]string{"first", "second", "third", "fourth", "fifth", "sixth", "seventh", "eighth", "ninth", "tenth", "eleventh", "twelfth"} {
		if s == v {
			return i + 1, true
		}
	}
	return 0, false
}
func relativeUnit(s string) (string, bool) {
	switch strings.TrimSuffix(s, "s") {
	case "year", "month", "week", "day", "hour", "second", "minute", "weekday", "millisecond", "microsecond", "fortnight":
		return strings.TrimSuffix(s, "s"), true
	case "forthnight":
		return "fortnight", true
	case "m", "msec":
		return "millisecond", true
	case "µ", "µsec", "usec":
		return "microsecond", true
	case "min":
		return "minute", true
	case "sec":
		return "second", true
	}
	return "", false
}
func relativeToken(m *tokenMatch) (token, bool) {
	if pos := capture(m, "pos"); pos != "" {
		c, ok := clockToken(m)
		if strings.EqualFold(pos, "back") {
			c.seconds += 900
		} else {
			c.seconds -= 900
		}
		return token{kind: tokTime, clock: c}, ok
	}
	target := strings.ToLower(capture(m, "target"))
	day, hasDay := weekdayWord(target)
	if amount := strings.ToLower(capture(m, "amount")); amount != "" {
		v, ordinal := ordinalWord(amount)
		if !ordinal {
			var err error
			v, err = strconv.Atoi(strings.NewReplacer(" ", "", "\t", "").Replace(amount))
			if err != nil {
				return token{}, false
			}
		}
		w := relativeWeekday{day, v, ordinal && v > 0}
		if capture(m, "of") != "" {
			b := monthBoundary{weekday: w}
			switch {
			case amount == "first" && target == "day":
				b.kind = 1
			case amount == "last" && target == "day":
				b.kind = 2
			case ordinal && hasDay:
				b.kind = 3
			default:
				return token{}, false
			}
			return token{kind: tokBoundary, boundary: b}, true
		}
		if hasDay {
			return token{kind: tokWeekday, weekday: w, reset: ordinal}, true
		}
		if target == "week" && (amount == "this" || amount == "next" || amount == "last" || amount == "previous") {
			return token{kind: tokWeek, n: v}, true
		}
		u, ok := relativeUnit(target)
		return token{kind: tokRelative, unit: u, n: v, reset: u == "weekday" && ordinal}, ok
	}
	switch target {
	case "now":
		return token{}, true
	case "midnight", "today":
		return token{kind: tokReset}, true
	case "tomorrow":
		return token{kind: tokReset, n: 1}, true
	case "yesterday":
		return token{kind: tokReset, n: -1}, true
	case "noon":
		return token{kind: tokReset, m: 12}, true
	case "ago":
		return token{kind: tokAgo}, true
	}
	return token{kind: tokWeekday, weekday: relativeWeekday{day, 0, false}, reset: true}, hasDay
}

func nextToken(s string, hasTime, ignoreZone bool) (int, token) {
	if s[0] == ',' || s[0] == '.' {
		return 1, token{}
	}
	var best token
	length := 0
	consider := func(m *tokenMatch, t token, ok bool) {
		if ok {
			if n := len(m.String()); n > length {
				length = n
				best = t
			}
		}
	}
	match := func(r tokenPattern) *tokenMatch {
		idx := r.re.FindStringSubmatchIndex(s)
		if idx == nil {
			return nil
		}
		return &tokenMatch{r, s, idx}
	}
	for _, r := range relativePatterns {
		if m := match(r); m != nil {
			t, ok := relativeToken(m)
			consider(m, t, ok)
		}
	}
	if m := match(dashDatePatterns[0]); m != nil {
		c, ok := parseCalendar(m)
		if !ok {
			return 0, token{}
		}
		consider(m, token{kind: tokDate, cal: c}, true)
	}
	if m := match(exifPatterns[0]); m != nil {
		c, ok := parseCalendar(m)
		if !ok {
			return 0, token{}
		}
		q, ok := clockToken(m)
		if !ok {
			return 0, token{}
		}
		consider(m, token{kind: tokDateTime, cal: c, clock: q}, true)
	}
	ym := match(yearPatterns[0])
	considerYear := func() {
		if ym != nil {
			y, ok := yearNumber(capture(ym, "year"))
			consider(ym, token{kind: tokYear, n: y}, ok)
		}
	}
	if hasTime {
		considerYear()
	}
	for i, r := range clockPatterns {
		if m := match(r); m != nil {
			q, ok := clockToken(m)
			syntax := standard
			t := s[0] == 'T' || s[0] == 't'
			second := capture(m, "second") != ""
			switch {
			case i == 5 && !t:
				syntax = compactMinute
			case i == 5:
				syntax = compactMinuteT
			case i == 2 && second && !t && strings.Count(m.String(), ":") == 2 && capture(m, "fraction") == "":
				syntax = partialDateSeconds
			case (i == 2 || i == 3) && (t || second), i == 4 && t, i == 6:
				syntax = incompatiblePartialDate
			}
			consider(m, token{kind: tokTime, clock: q, syntax: syntax}, ok)
		}
	}
	for _, r := range calendarPatterns {
		if m := match(r); m != nil {
			t, ok := calendarToken(m, false)
			consider(m, t, ok)
		}
	}
	if m := match(monthDayPatterns[0]); m != nil {
		t, ok := calendarToken(m, true)
		consider(m, t, ok)
	}
	considerYear()
	if m := match(epochPatterns[0]); m != nil {
		s := capture(m, "epoch")
		sec, err := strconv.Atoi(s)
		if err != nil {
			return 0, token{}
		}
		u := fraction(capture(m, "fraction"))
		if s[0] == '-' {
			u = -u
		}
		consider(m, token{kind: tokEpoch, n: sec, m: u}, true)
	}
	for _, r := range zonePatterns {
		if m := match(r); m != nil {
			z, ok := grammarZone(capture(m, "zone"))
			consider(m, token{kind: tokZone, zone: z}, ok)
		}
	}
	if ignoreZone {
		if m := match(unknownZonePatterns[0]); m != nil {
			consider(m, token{kind: tokZone}, true)
		}
	}
	return length, best
}
