package carbon

import (
	"fmt"
	"strconv"
	"strings"
)

const atom = `Y-m-d\TH:i:sP`
const rfc2822 = "D, d M Y H:i:s O"

var months = [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
var weekdays = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

func ordinalSuffix(day int) string {
	if day%100 >= 11 && day%100 <= 13 {
		return "th"
	}
	switch day % 10 {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	}
	return "th"
}
func pad(n, w int) string { return fmt.Sprintf("%0*d", w, n) }
func padYear(n, w int) string {
	if n < 0 {
		return "-" + pad(-n, w)
	}
	return pad(n, w)
}
func intString(n int) string { return strconv.Itoa(n) }

// Format implements Carbon's format and PHP's date format letters. For example, "Y-m-d" gives an ISO calendar date.
func Format(d DateTime, pattern string) string {
	var b strings.Builder
	escape := false
	for _, c := range pattern {
		if escape {
			b.WriteRune(c)
			escape = false
			continue
		}
		if c == '\\' {
			escape = true
			continue
		}
		b.WriteString(formatLetter(d, c))
	}
	if escape {
		b.WriteByte(0)
	}
	return b.String()
}

// Format implements CarbonImmutable::format, for example d.Format("Y-m-d").
func (d DateTime) Format(pattern string) string { return Format(d, pattern) }
func formatLetter(d DateTime, c rune) string {
	t := d.t
	y, m, day := t.Date()
	h := t.Hour()
	h12 := (h+11)%12 + 1
	w := int(t.Weekday())
	switch c {
	case 'd':
		return pad(day, 2)
	case 'D':
		return weekdays[w][:3]
	case 'j':
		return intString(day)
	case 'l':
		return weekdays[w]
	case 'N':
		return intString((w+6)%7 + 1)
	case 'S':
		return ordinalSuffix(day)
	case 'w':
		return intString(w)
	case 'z':
		return intString(t.YearDay() - 1)
	case 'W':
		_, n := t.ISOWeek()
		return pad(n, 2)
	case 'F':
		return months[m-1]
	case 'm':
		return pad(int(m), 2)
	case 'M':
		return months[m-1][:3]
	case 'n':
		return intString(int(m))
	case 't':
		return intString(daysInMonth(y, m))
	case 'L':
		if leap(y) {
			return "1"
		}
		return "0"
	case 'o':
		n, _ := t.ISOWeek()
		return intString(n)
	case 'X':
		return fmt.Sprintf("%+05d", y)
	case 'x':
		if y > 9999 {
			return "+" + intString(y)
		}
		return padYear(y, 4)
	case 'Y':
		return padYear(y, 4)
	case 'y':
		return pad(y%100, 2)
	case 'a', 'A':
		s := "am"
		if h >= 12 {
			s = "pm"
		}
		if c == 'A' {
			s = strings.ToUpper(s)
		}
		return s
	case 'B':
		return pad(mod(int(t.Unix()%86400)+3600, 86400)*1000/86400, 3)
	case 'g':
		return intString(h12)
	case 'G':
		return intString(h)
	case 'h':
		return pad(h12, 2)
	case 'H':
		return pad(h, 2)
	case 'i':
		return pad(t.Minute(), 2)
	case 's':
		return pad(t.Second(), 2)
	case 'u':
		return pad(t.Nanosecond()/1000, 6)
	case 'v':
		return pad(t.Nanosecond()/1000000, 3)
	case 'e':
		if d.kind == abbreviated {
			return d.abbr
		}
		return t.Location().String()
	case 'I':
		if dst(d) {
			return "1"
		}
		return "0"
	case 'O':
		return offsetText(d.offset(), false, false)
	case 'P':
		return offsetText(d.offset(), true, false)
	case 'p':
		n := d.offset()
		name, _ := t.Zone()
		if name == "UTC" || name == "Z" || d.kind == fixed && n >= 0 && n < 60 {
			return "Z"
		}
		return offsetText(n, true, false)
	case 'T':
		if d.kind == fixed {
			return "GMT" + offsetText(d.offset(), false, false)
		}
		name, _ := t.Zone()
		return name
	case 'Z':
		return intString(d.offset())
	case 'c':
		return pad(y, 4) + Format(d, `-m-d\TH:i:sP`)
	case 'r':
		return Format(d, "D, d M ") + pad(y, 4) + Format(d, " H:i:s O")
	case 'U':
		return strconv.FormatInt(t.Unix(), 10)
	}
	return string(c)
}

// ToISOString implements Carbon's toISOString, returning false for local year zero.
// For example, an epoch instant becomes "1970-01-01T00:00:00.000000Z".
func ToISOString(d DateTime, keepOffset bool) (string, bool) {
	y := d.t.Year()
	if y == 0 {
		return "", false
	}
	tail := `-m-d\TH:i:s.uP`
	if !keepOffset {
		d = in(d.t, utc)
		tail = `-m-d\TH:i:s.u\Z`
	}
	year := pad(d.t.Year(), 4)
	if y < 0 {
		year = fmt.Sprintf("%+07d", d.t.Year())
	}
	return year + Format(d, tail), true
}

// ToDateTimeString implements Carbon's toDateTimeString with optional precision, such as "millisecond".
func ToDateTimeString(d DateTime, precision ...string) (string, error) {
	p := "Y-m-d H:i:s"
	if len(precision) > 0 {
		switch strings.TrimSuffix(strings.ToLower(precision[0]), "s") {
		case "minute":
			p = "Y-m-d H:i"
		case "second":
		case "m", "millisecond":
			p += ".v"
		case "µ", "microsecond":
			p += ".u"
		default:
			return "", compatibilityError("Precision unit expected among: minute, second, millisecond and microsecond.")
		}
	}
	return Format(d, p), nil
}

// ToISO8601String implements Carbon's toIso8601String conversion.
func ToISO8601String(d DateTime) string { return Format(d, atom) }

// ToDateString implements Carbon's toDateString conversion.
func ToDateString(d DateTime) string { return Format(d, "Y-m-d") }

// ToTimeString implements Carbon's toTimeString conversion.
func ToTimeString(d DateTime) string { return Format(d, "H:i:s") }

// ToAtomString implements Carbon's toAtomString conversion.
func ToAtomString(d DateTime) string { return Format(d, atom) }

// ToRFC2822String implements Carbon's toRfc2822String conversion.
func ToRFC2822String(d DateTime) string { return Format(d, rfc2822) }

// ToFormattedDateString implements Carbon's toFormattedDateString conversion.
func ToFormattedDateString(d DateTime) string { return Format(d, "M j, Y") }

// ToDayDateTimeString implements Carbon's toDayDateTimeString conversion.
func ToDayDateTimeString(d DateTime) string { return Format(d, "D, M j, Y g:i A") }

// ToCookieString implements Carbon's toCookieString conversion.
func ToCookieString(d DateTime) string { return Format(d, "l, d-M-Y H:i:s T") }

// ToRSSString implements Carbon's toRssString conversion.
func ToRSSString(d DateTime) string { return Format(d, rfc2822) }

// ToW3CString implements Carbon's toW3cString conversion.
func ToW3CString(d DateTime) string { return Format(d, atom) }
