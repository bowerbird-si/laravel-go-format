package carbon

import (
	_ "embed"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
)

//go:embed zones.txt
var abbreviationData string
var zoneAbbreviations = func() map[string]int {
	m := map[string]int{}
	for _, line := range strings.Split(abbreviationData, "\n") {
		if name, offset, ok := strings.Cut(line, " "); ok {
			m[name], _ = strconv.Atoi(offset)
		}
	}
	return m
}()

func grammarZone(s string) (zone, bool) {
	v := strings.TrimPrefix(s, "GMT")
	if n, ok := parseOffset(v); ok {
		return numericZone(n), true
	}
	if n, ok := zoneAbbreviations[strings.ToLower(s)]; ok {
		return abbrZone(strings.ToUpper(s), n), true
	}
	if !strings.Contains(s, "/") {
		return zone{}, false
	}
	z, err := loadZone(s)
	return z, err == nil
}

type parseMode uint8

const (
	createMode parseMode = iota
	modifyMode
	timestampMode
)

type relativeWeekday struct {
	day, occurrence int
	strict          bool
}
type monthBoundary struct {
	kind    int
	weekday relativeWeekday
}
type relativeFields struct {
	years, months, days, hours, minutes, seconds, micros int64
	weekday, weekdays                                    *int
	strict, weekBoundary                                 bool
	monthBoundary                                        monthBoundary
}
type expression struct {
	cal                                                        calendarFields
	clock                                                      *parseClock
	hasCal, hasClock, inheritMicros, partialDateSeconds, epoch bool
	zoneCount                                                  int
	zone                                                       zone
	rel                                                        relativeFields
}

var errDate = errors.New("invalid date or time expression")

func phpSpace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == 0 || c == '\u00a0' || c == '\u202f'
}

func readExpression(s string, mode parseMode) (expression, bool) {
	var e expression
	if s == "" && mode == createMode {
		return e, true
	}
	s = strings.TrimFunc(s, phpSpace)
	if s == "" {
		return e, false
	}
	for s != "" {
		n, t := nextToken(s, e.hasClock, e.zoneCount > 0)
		if n == 0 || e.partialDateSeconds && (s[0] == '+' || s[0] == '-') && t.kind == tokRelative {
			return e, false
		}
		e.partialDateSeconds = false
		if !e.accept(t) {
			return e, false
		}
		s = strings.TrimLeftFunc(s[n:], phpSpace)
	}
	return e, true
}
func (e *expression) zeroTime(h int) {
	e.clock = &parseClock{seconds: h * 3600}
	e.hasClock = false
	e.inheritMicros = false
}
func (e *expression) accept(t token) bool {
	switch t.kind {
	case tokDate:
		if e.hasCal {
			return false
		}
		e.cal = t.cal
		e.hasCal = true
	case tokDateTime:
		return e.accept(token{kind: tokDate, cal: t.cal}) && e.accept(token{kind: tokTime, clock: t.clock})
	case tokISOWeek:
		return e.accept(token{kind: tokDate, cal: t.cal}) && e.rel.add("day", t.n)
	case tokYear:
		e.cal.year = pointer(t.n)
	case tokTime:
		if e.hasClock || e.cal.monthFirst && (t.syntax == incompatiblePartialDate || t.syntax == compactMinuteT) {
			return false
		}
		e.partialDateSeconds = e.cal.monthFirst && t.syntax == partialDateSeconds
		e.inheritMicros = t.syntax == compactMinute || t.syntax == compactMinuteT
		e.clock = &t.clock
		e.hasClock = true
	case tokZone:
		if e.zoneCount >= 2 {
			return false
		}
		e.zoneCount++
		if e.zone.loc == nil {
			e.zone = t.zone
		}
	case tokEpoch:
		if e.epoch || e.zoneCount >= 2 {
			return false
		}
		e.cal = fullCalendar(1970, 1, 1)
		e.hasCal = true
		e.zeroTime(0)
		e.zone = abbrZone("GMT", 0)
		e.zoneCount++
		e.epoch = true
		return e.rel.add("second", t.n) && e.rel.add("microsecond", t.m)
	case tokReset:
		e.zeroTime(t.m)
		e.hasClock = t.m != 0
		return e.rel.add("day", t.n)
	case tokBoundary:
		if t.boundary.kind == 3 {
			e.zeroTime(0)
		}
		e.rel.monthBoundary = t.boundary
	case tokWeekday:
		w := t.weekday
		weeks := w.occurrence
		if weeks > 0 {
			weeks--
		}
		e.rel.weekday = pointer((w.day + 1) % 7)
		e.rel.strict = w.strict
		if t.reset {
			e.zeroTime(0)
		}
		return e.rel.add("week", weeks)
	case tokWeek:
		e.rel.weekBoundary = true
		return e.rel.add("week", t.n)
	case tokRelative:
		if t.reset {
			e.zeroTime(0)
		}
		return e.rel.add(t.unit, t.n)
	case tokAgo:
		e.rel.negate()
	}
	return true
}
func (r *relativeFields) add(u string, n int) bool {
	// Bound the expression to supported civil years and prevent integer overflow.
	const limit int64 = 1_000_000_000_000_000
	n64 := int64(n)
	if n64 > limit || n64 < -limit {
		return false
	}
	var p *int64
	var scale int64 = 1
	switch u {
	case "year":
		p = &r.years
	case "month":
		p = &r.months
	case "day":
		p = &r.days
	case "week":
		p = &r.days
		scale = 7
	case "fortnight":
		p = &r.days
		scale = 14
	case "hour":
		p = &r.hours
	case "minute":
		p = &r.minutes
	case "second":
		p = &r.seconds
	case "millisecond":
		p = &r.micros
		scale = 1000
	case "microsecond":
		p = &r.micros
	case "weekday":
		r.weekdays = pointer(n)
		return true
	default:
		return false
	}
	v := n64*scale + *p
	if v > limit || v < -limit {
		return false
	}
	*p = v
	return true
}
func (r *relativeFields) negate() {
	for _, p := range []*int64{&r.years, &r.months, &r.days, &r.hours, &r.minutes, &r.seconds, &r.micros} {
		*p = -*p
	}
	for _, p := range []*int{r.weekday, r.weekdays} {
		if p != nil {
			*p = -*p
		}
	}
}
func mondayIndex(t time.Time) int { return (int(t.Weekday()) + 6) % 7 }
func businessDays(d time.Time, n int) time.Time {
	w := mondayIndex(d)
	weeks, tail := n/5, n%5
	delta := tail
	switch {
	case w >= 5 && n == 0:
		delta = 7 - w
	case w >= 5 && n > 0 && tail == 0:
		delta = 4 - w
	case w >= 5 && n > 0:
		delta = 6 - w + tail
	case w >= 5 && n < 0 && tail == 0:
		delta = 7 - w
	case w >= 5 && n < 0:
		delta = 5 - w + tail
	case w+tail >= 5:
		delta = tail + 2
	case w+tail < 0:
		delta = tail - 2
	}
	return d.AddDate(0, 0, weeks*7+delta)
}
func (e expression) apply(now DateTime, mode parseMode) (DateTime, bool) {
	z := e.zone
	if z.loc == nil || mode == modifyMode && !e.epoch {
		z = now.zone()
	}
	base := now.t
	if mode == createMode {
		base = base.In(z.loc)
	}
	c := parseClock{base.Hour()*3600 + base.Minute()*60 + base.Second(), base.Nanosecond() / 1000}
	if e.clock != nil {
		c = *e.clock
		if mode == modifyMode && e.inheritMicros {
			c.micros = base.Nanosecond() / 1000
		}
	} else if mode != modifyMode && e.hasCal {
		c = parseClock{}
	} else if mode != modifyMode && e.cal.year != nil {
		c.micros = 0
	}
	y, m, d := selected(e.cal.year, base.Year()), selected(e.cal.month, int(base.Month())), selected(e.cal.day, base.Day())
	r := e.rel
	if y < -9999 || y > 9999 || r.years > 30000 || r.years < -30000 || r.months > 360000 || r.months < -360000 || r.days > 12000000 || r.days < -12000000 || r.hours > 300000000 || r.hours < -300000000 || r.minutes > 18000000000 || r.minutes < -18000000000 || r.seconds > 1200000000000 || r.seconds < -1200000000000 {
		return DateTime{}, false
	}
	start := time.Date(y, time.Month(m), 1, 0, 0, 0, 0, time.UTC)
	b := r.monthBoundary
	switch b.kind {
	case 1, 3:
		d = 1
	case 2:
		d = daysInMonth(start.Year(), start.Month())
	}
	date := start.AddDate(0, 0, d-1+floorDiv(c.seconds, 86400))
	if r.weekBoundary {
		target := 0
		if r.weekday != nil {
			v := *r.weekday
			if v < 0 {
				v = -v
			}
			target = (v + 6) % 7
		}
		date = date.AddDate(0, 0, target-mondayIndex(date))
	} else if r.weekday != nil {
		today := int(date.Weekday())
		v := *r.weekday
		ahead := mod(v-today, 7)
		if v < 0 {
			ahead = -v - today - 7
		} else if ahead == 0 && r.strict {
			ahead = 7
		}
		date = date.AddDate(0, 0, ahead)
	}
	target := time.Date(date.Year()+int(r.years), date.Month()+time.Month(int(r.months)), 1, 0, 0, 0, 0, time.UTC)
	day := date.Day() - 1 + int(r.days)
	switch b.kind {
	case 1:
		day = 0
	case 2:
		day = daysInMonth(target.Year(), target.Month()) - 1
	case 3:
		w := b.weekday
		if w.occurrence < 0 {
			last := daysInMonth(target.Year(), target.Month()) - 1
			day = last - mod(mondayIndex(target.AddDate(0, 0, last))-w.day, 7)
		} else {
			day = mod(w.day-mondayIndex(target), 7) + 7*(max(1, w.occurrence)-1)
		}
		day += int(r.days)
	}
	secs := r.hours*3600 + r.minutes*60 + r.seconds + int64(mod(c.seconds, 86400))
	micros := int64(c.micros) + r.micros
	date = time.Unix(target.Unix()+int64(day)*86400+secs+micros/1000000, (micros%1000000)*1000).UTC()
	if r.weekdays != nil {
		if *r.weekdays > 10000000 || *r.weekdays < -10000000 {
			return DateTime{}, false
		}
		date = businessDays(date, *r.weekdays)
	}
	if date.Year() < -9999 || date.Year() > 9999 {
		return DateTime{}, false
	}
	if mode != modifyMode && e.zone.loc != nil {
		// Explicit IANA zones choose the earlier occurrence of a folded wall time.
		return resolveWall(date, z, date.Add(-36*time.Hour).In(z.loc), true), true
	}
	return resolveWall(date, z, now.t, mode == modifyMode), true
}

// Parse implements CarbonImmutable::parse using an explicit zone and clock.
// For example, "next friday noon" finds the following Friday at noon.
func Parse(s, zoneName string, now DateTime) (DateTime, error) {
	if strings.HasSuffix(strings.TrimSpace(s), "]") {
		return parseAnnotated(strings.TrimSpace(s))
	}
	if epoch, ok := strings.CutPrefix(s, "@"); ok {
		return carbonEpoch(epoch)
	}
	if s != "" && (len(s) > 14 || strings.Trim(s, "0123456789") != "") {
		if n, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
			return carbonEpoch(s)
		}
	}
	z, err := loadZone(zoneName)
	if err != nil {
		return DateTime{}, err
	}
	e, ok := readExpression(s, createMode)
	if !ok {
		return DateTime{}, errDate
	}
	now = in(now.t, z)
	if e.cal.full() {
		now = in(time.Unix(0, 0), z)
	}
	if !e.cal.full() {
		a, okA := e.apply(in(time.Unix(946684800, 0), utc), modifyMode)
		b, okB := e.apply(in(time.Unix(1009238400, 0), utc), modifyMode)
		if okA != okB || okA && !a.t.Equal(b.t) {
			d, ok := e.apply(now, modifyMode)
			if !ok {
				return DateTime{}, errDate
			}
			return resolveWall(wall(d.t), z, d.t, false), nil
		}
	}
	d, ok := e.apply(now, createMode)
	if !ok {
		return DateTime{}, errDate
	}
	return d, nil
}

func carbonEpoch(s string) (DateTime, error) {
	var sec int64
	var frac float64
	for _, chunk := range strings.FieldsFunc(s, func(r rune) bool { return r != '.' && (r < '0' || r > '9') }) {
		p := strings.Split(chunk, ".")
		if p[0] != "" {
			n, err := strconv.ParseInt(p[0], 10, 64)
			if err != nil || n > 400000000000 || sec+n > 400000000000 {
				return DateTime{}, errDate
			}
			sec += n
		}
		if len(p) > 1 && p[1] != "" {
			v, err := strconv.ParseFloat("0."+p[1], 64)
			if err != nil {
				return DateTime{}, errDate
			}
			frac += v
		}
	}
	return timestampParts(sec, int64(math.Round(frac*1e6)), strings.HasPrefix(s, "-"), utc)
}
func timestampParts(sec, micros int64, negative bool, z zone) (DateTime, error) {
	if negative {
		sec = -sec
		micros = -micros
	}
	t := time.Unix(sec, micros*1000)
	if t.UTC().Year() < -9999 || t.UTC().Year() > 9999 {
		return DateTime{}, errDate
	}
	return in(t, z), nil
}

// CreateFromTimestamp implements Carbon's createFromTimestamp, rounding floating seconds to microseconds.
func CreateFromTimestamp[T ~int | ~int64 | ~float64](seconds T, zoneName string) (DateTime, error) {
	z, err := loadZone(zoneName)
	if err != nil {
		return DateTime{}, err
	}
	n := float64(seconds)
	if math.IsNaN(n) || math.IsInf(n, 0) {
		n = 0
	}
	if math.Abs(n) > 400000000000 {
		return DateTime{}, errDate
	}
	whole, frac := math.Modf(math.Abs(n))
	return timestampParts(int64(whole), int64(math.Round(frac*1e6)), n < 0, z)
}

// Modify implements CarbonImmutable::modify. Date-only input preserves the receiver's time.
func Modify(d DateTime, s string) (DateTime, error) {
	e, ok := readExpression(s, modifyMode)
	if !ok {
		return DateTime{}, errDate
	}
	d, ok = e.apply(d, modifyMode)
	if !ok {
		return DateTime{}, errDate
	}
	return d, nil
}

// DateCreate implements PHP's date_create with an explicit zone and clock.
func DateCreate(s, zoneName string, now DateTime) (DateTime, error) {
	z, err := loadZone(zoneName)
	if err != nil {
		return DateTime{}, err
	}
	now = in(now.t, z)
	e, ok := readExpression(s, createMode)
	if !ok {
		return DateTime{}, errDate
	}
	if s == "" {
		return now, nil
	}
	d, ok := e.apply(now, createMode)
	if !ok {
		return DateTime{}, errDate
	}
	return d, nil
}

// StrToTime implements PHP's strtotime. It returns false for invalid input.
// For example, "tomorrow" returns the Unix timestamp of the next local midnight.
func StrToTime(s, zoneName string, now DateTime) (int64, bool) {
	z, err := loadZone(zoneName)
	if err != nil {
		return 0, false
	}
	e, ok := readExpression(s, timestampMode)
	if !ok {
		return 0, false
	}
	d, ok := e.apply(in(time.Unix(now.t.Unix(), 0), z), timestampMode)
	if !ok {
		return 0, false
	}
	return d.t.Unix(), true
}

func parseAnnotated(s string) (DateTime, error) {
	body, annotation, ok := strings.Cut(s, "[")
	if !ok {
		return DateTime{}, errDate
	}
	name := strings.TrimSuffix(annotation, "]")
	z, err := loadZone(name)
	if err != nil {
		return DateTime{}, err
	}
	e, ok := readExpression(body, createMode)
	if !ok || !e.cal.full() {
		return DateTime{}, errDate
	}
	if e.zone.loc == nil {
		e.zone = z
	}
	d, ok := e.apply(in(time.Unix(0, 0), z), createMode)
	if !ok {
		return DateTime{}, errDate
	}
	return in(d.t, z), nil
}

// Strtotime is the PHP-spelled alias of StrToTime.
func Strtotime(s, zoneName string, now DateTime) (int64, bool) { return StrToTime(s, zoneName, now) }
