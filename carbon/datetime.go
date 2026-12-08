// Package carbon implements Carbon's immutable date, time and interval operations.
//
// Formatting uses 28 built-in Carbon locales. The carbon_locale_all build tag
// installs the remaining locales for a total of 824.
package carbon

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

type zoneKind uint8

const (
	named zoneKind = iota
	fixed
	abbreviated
)

type zone struct {
	loc  *time.Location
	kind zoneKind
	abbr string
}

var utc = zone{loc: time.UTC}
var zonesCache sync.Map

// DateTime represents a CarbonImmutable with its PHP timezone kind preserved.
type DateTime struct {
	t    time.Time
	kind zoneKind
	abbr string
}

// FromTime wraps a time.Time as a CarbonImmutable, truncating to microseconds.
// For an explicit numeric zone, use Parse with an offset such as "+00:00".
func FromTime(t time.Time) DateTime {
	name, offset := t.Zone()
	if name == "" || strings.HasPrefix(t.Location().String(), "+") || strings.HasPrefix(t.Location().String(), "-") {
		return in(t, numericZone(offset))
	}
	return in(t, zone{loc: t.Location()})
}

// Time returns the time.Time represented by this CarbonImmutable.
func (d DateTime) Time() time.Time { return d.t }

// In returns the same instant in another zone, like Carbon's setTimezone.
func (d DateTime) In(location *time.Location) DateTime {
	if location == nil {
		location = time.UTC
	}
	return FromTime(d.t.In(location))
}

// SetTimezone changes the displayed time zone without changing the instant, like Carbon's setTimezone.
func (d DateTime) SetTimezone(name string) (DateTime, error) {
	z, err := loadZone(name)
	if err != nil {
		return DateTime{}, err
	}
	return in(d.t, z), nil
}

// ShiftTimezone changes the time zone without changing the wall clock, like Carbon's shiftTimezone.
func (d DateTime) ShiftTimezone(name string) (DateTime, error) {
	z, err := loadZone(name)
	if err != nil {
		return DateTime{}, err
	}
	return resolveWall(wall(d.t), z, d.t.In(z.loc), true), nil
}

func in(t time.Time, z zone) DateTime {
	return DateTime{t.Truncate(time.Microsecond).In(z.loc), z.kind, z.abbr}
}
func (d DateTime) zone() zone  { return zone{d.t.Location(), d.kind, d.abbr} }
func (d DateTime) offset() int { _, n := d.t.Zone(); return n }
func numericZone(n int) zone {
	return zone{loc: time.FixedZone(offsetText(n, true, true), n), kind: fixed}
}
func abbrZone(name string, n int) zone {
	return zone{loc: time.FixedZone(name, n), kind: abbreviated, abbr: name}
}
func offsetText(n int, colon, seconds bool) string {
	sign := "+"
	if n < 0 {
		sign = "-"
		n = -n
	}
	sep := ""
	if colon {
		sep = ":"
	}
	s := fmt.Sprintf("%s%02d%s%02d", sign, n/3600, sep, n/60%60)
	if seconds && n%60 != 0 {
		s += fmt.Sprintf(":%02d", n%60)
	}
	return s
}
func parseOffset(s string) (int, bool) {
	if len(s) < 2 || (s[0] != '+' && s[0] != '-') {
		return 0, false
	}
	sign := 1
	if s[0] == '-' {
		sign = -1
	}
	digits := s[1:]
	parts := strings.Split(digits, ":")
	if len(parts) == 1 {
		switch len(digits) {
		case 1, 2:
		case 3, 4:
			parts = []string{digits[:len(digits)-2], digits[len(digits)-2:]}
		case 6:
			parts = []string{digits[:2], digits[2:4], digits[4:]}
		default:
			return 0, false
		}
	}
	if len(parts) > 3 {
		return 0, false
	}
	vals := [3]int{}
	for i, p := range parts {
		if len(p) < 1 || len(p) > 2 {
			return 0, false
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return 0, false
			}
		}
		vals[i], _ = strconv.Atoi(p)
	}
	if vals[0] > 25 || vals[1] > 59 || vals[2] > 60 {
		return 0, false
	}
	return sign * (vals[0]*3600 + vals[1]*60 + vals[2]), true
}
func loadZone(name string) (zone, error) {
	if name == "" || name == "UTC" {
		return utc, nil
	}
	if res, ok := zonesCache.Load(name); ok {
		return res.(zone), nil
	}
	if n, ok := parseOffset(name); ok {
		z := numericZone(n)
		zonesCache.Store(name, z)
		return z, nil
	}
	if l, err := time.LoadLocation(name); err == nil {
		z := zone{loc: l}
		zonesCache.Store(name, z)
		return z, nil
	}
	if n, ok := zoneAbbreviations[strings.ToLower(name)]; ok {
		return abbrZone(strings.ToUpper(name), n), nil
	}
	return zone{}, fmt.Errorf("unknown time zone %q", name)
}
func wall(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), time.UTC)
}

// PHP advances through a gap. In an overlap, modification prefers the source's
// offset while construction prefers the offset at the naive UTC instant.
func resolveWall(w time.Time, z zone, source time.Time, preserve bool) DateTime {
	naive := w.In(z.loc)
	_, offset := naive.Zone()
	candidate := w.Add(-time.Duration(offset) * time.Second).In(z.loc)
	if z.kind != named || z.loc == time.UTC {
		return in(candidate, z)
	}
	early := w.Add(-36 * time.Hour).In(z.loc)
	late := w.Add(36 * time.Hour).In(z.loc)
	_, a := early.Zone()
	_, b := late.Zone()
	if a == b {
		return in(candidate, z)
	}
	x := w.Add(-time.Duration(a) * time.Second).In(z.loc)
	y := w.Add(-time.Duration(b) * time.Second).In(z.loc)
	if wall(x).Equal(w) && wall(y).Equal(w) {
		if preserve {
			_, o := source.Zone()
			if o == a {
				return in(x, z)
			}
			if o == b {
				return in(y, z)
			}
		}
		return in(candidate, z)
	}
	if wall(x).Equal(w) {
		return in(x, z)
	}
	if wall(y).Equal(w) {
		return in(y, z)
	}
	return in(x, z)
}

func dst(d DateTime) bool {
	flag := d.t.IsDST()
	var start, end, reference int64
	want := true
	switch d.t.Location().String() {
	case "Europe/Dublin", "Eire":
		start, reference = 57722400, 947937600
	case "Africa/Casablanca", "Africa/El_Aaiun":
		start, reference, want = 1540692000, 1547553600, false
	case "Africa/Windhoek":
		start, end, reference = 764200800, 1508796000, 963662400
	case "Europe/Prague", "Europe/Bratislava":
		start, end, reference = -728517600, -721260000, -724593600
	default:
		return flag
	}
	if n := d.t.Unix(); n >= start && (end == 0 || n < end) {
		return flag == (time.Unix(reference, 0).In(d.t.Location()).IsDST() == want)
	}
	return flag
}
func mod(n, d int) int {
	n %= d
	if n < 0 {
		n += d
	}
	return n
}
func mod64(n, d int64) int64 {
	n %= d
	if n < 0 {
		n += d
	}
	return n
}
func floorDiv(n, d int) int               { return (n - mod(n, d)) / d }
func daysInMonth(y int, m time.Month) int { return time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day() }
func leap(y int) bool                     { return y%4 == 0 && (y%100 != 0 || y%400 == 0) }
func civilDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
func dayDistance(a, b time.Time) int { return int((civilDay(b).Unix() - civilDay(a).Unix()) / 86400) }
