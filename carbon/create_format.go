package carbon

import (
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type formatFields struct {
	y, m, d, ordinal, weekday, h, min, s, u, pm *int
	zone                                        zone
	reset, trailing                             bool
}

// CreateFromFormat implements Carbon's createFromFormat. For example, "!Y-m" resets
// missing fields to the epoch before reading the specified year and month.
func CreateFromFormat(pattern, value, zoneName string, clock ...DateTime) (DateTime, error) {
	z, err := loadZone(zoneName)
	if err != nil {
		return DateTime{}, err
	}
	if strings.ContainsRune(value, 0) {
		return DateTime{}, compatibilityError("DateTimeImmutable::createFromFormat(): Argument #2 ($datetime) must not contain any null bytes")
	}
	var f formatFields
	if err = f.read([]rune(pattern), &value); err != nil {
		return DateTime{}, err
	}
	if value != "" && !f.trailing {
		return DateTime{}, compatibilityError("Trailing data")
	}
	base := time.Now().In(z.loc)
	if len(clock) > 0 {
		base = clock[0].t.In(z.loc)
	}
	if f.reset {
		base = time.Unix(0, 0).UTC()
	}
	y, m, d := selected(f.y, base.Year()), selected(f.m, int(base.Month())), selected(f.d, base.Day())
	if y < -9999 || y > 9999 {
		return DateTime{}, errDate
	}
	if f.ordinal != nil {
		m, d = 1, *f.ordinal+1
	}
	date := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	if f.weekday != nil {
		date = date.AddDate(0, 0, mod(*f.weekday-int(date.Weekday()), 7))
	}
	h, minu, s, u := base.Hour(), base.Minute(), base.Second(), base.Nanosecond()/1000
	if f.h != nil || f.min != nil || f.s != nil || f.u != nil {
		h, minu, s, u = 0, 0, 0, 0
	}
	h = selected(f.h, h)
	if f.pm != nil {
		h = h%12 + 12*(*f.pm)
	}
	date = time.Date(date.Year(), date.Month(), date.Day(), h, selected(f.min, minu), selected(f.s, s), selected(f.u, u)*1000, time.UTC)
	if f.zone.loc != nil {
		z = f.zone
	}
	return resolveWall(date, z, base, false), nil
}
func (f *formatFields) read(pattern []rune, input *string) error {
	literal := func(c rune) error {
		prefix := string(c)
		if !strings.HasPrefix(*input, prefix) {
			return compatibilityError("The format separator does not match")
		}
		*input = (*input)[len(prefix):]
		return nil
	}
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch c {
		case '!':
			*f = formatFields{reset: true, trailing: f.trailing}
			continue
		case '|':
			f.reset = true
			continue
		case '+':
			f.trailing = true
			continue
		case ' ', '\t':
			*input = strings.TrimLeft(*input, " \t\u00a0\u202f")
			continue
		}
		if *input == "" {
			return compatibilityError("Not enough data available to satisfy format")
		}
		number := func(lo, hi int, sign bool, msg string) (int, int, error) {
			in := *input
			j := 0
			if sign && (in[0] == '+' || in[0] == '-') {
				j++
			}
			begin := j
			for j < len(in) && j-begin < hi && in[j] >= '0' && in[j] <= '9' {
				j++
			}
			if j-begin < lo {
				return 0, 0, compatibilityError(msg)
			}
			n, err := strconv.Atoi(in[:j])
			if err != nil {
				return 0, 0, compatibilityError(msg)
			}
			*input = in[j:]
			return n, j - begin, nil
		}
		var field **int
		lo, hi := 1, 2
		msg := ""
		sign := false
		switch c {
		case 'Y':
			field = &f.y
			hi = 4
			msg = "A four digit year could not be found"
		case 'X', 'x':
			field = &f.y
			hi = 19
			sign = true
			msg = "An expanded digit year could not be found"
		case 'y':
			field = &f.y
			msg = "A two digit year could not be found"
		case 'm', 'n':
			field = &f.m
			f.ordinal = nil
			msg = "A two digit month could not be found"
		case 'd', 'j':
			field = &f.d
			f.ordinal = nil
			msg = "A two digit day could not be found"
		case 'z':
			field = &f.ordinal
			hi = 3
			msg = "A three digit day of year could not be found"
		case 'g', 'G', 'h', 'H':
			field = &f.h
			msg = "A two digit hour could not be found"
		case 'i':
			field = &f.min
			lo = 2
			msg = "A two digit minute could not be found"
		case 's':
			field = &f.s
			lo = 2
			msg = "A two digit second could not be found"
		case 'u', 'v':
			field = &f.u
			hi = 6
			if c == 'v' {
				hi = 3
			}
			msg = "A fractional second could not be found"
		}
		if field != nil {
			n, k, err := number(lo, hi, sign, msg)
			if err != nil {
				return err
			}
			switch c {
			case 'y':
				if n < 70 {
					n += 2000
				} else {
					n += 1900
				}
			case 'h', 'g':
				if n > 12 {
					return compatibilityError("Hour cannot be higher than 12")
				}
			case 'u', 'v':
				for k < 6 {
					n *= 10
					k++
				}
			}
			*field = pointer(n)
			continue
		}
		switch c {
		case 'F', 'M', 'l', 'D':
			names, target, message := months[:], &f.m, "A textual month could not be found"
			if c == 'l' || c == 'D' {
				names, target, message = weekdays[:], &f.weekday, "A textual day could not be found"
			} else {
				f.ordinal = nil
			}
			found := false
			for i, name := range names {
				for _, p := range []string{name, name[:3]} {
					if len(*input) >= len(p) && strings.EqualFold((*input)[:len(p)], p) {
						if c == 'F' || c == 'M' {
							i++
						}
						*target = pointer(i)
						*input = (*input)[len(p):]
						found = true
						break
					}
				}
				if found {
					break
				}
			}
			if !found {
				return compatibilityError(message)
			}
		case 'S':
			for _, p := range []string{"st", "nd", "rd", "th"} {
				if strings.HasPrefix(*input, p) {
					*input = (*input)[2:]
					break
				}
			}
		case 'a', 'A':
			if len(*input) < 2 {
				return compatibilityError("A meridian could not be found")
			}
			switch strings.ToLower((*input)[:2]) {
			case "am":
				f.pm = pointer(0)
			case "pm":
				f.pm = pointer(1)
			default:
				return compatibilityError("A meridian could not be found")
			}
			*input = (*input)[2:]
		case 'e', 'O', 'P', 'p', 'T':
			s := *input
			n := 0
			if strings.HasPrefix(s, "GMT+") || strings.HasPrefix(s, "GMT-") {
				s = s[3:]
			}
			numeric := s[0] == '+' || s[0] == '-'
			if numeric {
				n++
			}
			for n < len(s) {
				b := s[n]
				digit := b >= '0' && b <= '9'
				if numeric {
					if !digit && b != ':' {
						break
					}
				} else if !digit && !(b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || strings.ContainsRune("/_+-", rune(b))) {
					break
				}
				n++
			}
			name := s[:n]
			*input = s[n:]
			if z, ok := grammarZone(name); ok {
				f.zone = z
			} else if z, err := loadZone(name); name != "" && err == nil {
				f.zone = z
			} else {
				return compatibilityError("The timezone could not be found in the database")
			}
		case 'U':
			n, _, err := number(1, 19, true, "Epoch seconds could not be found")
			if err != nil {
				return err
			}
			t := time.Unix(int64(n), 0).UTC()
			f.y, f.m, f.d = pointer(t.Year()), pointer(int(t.Month())), pointer(t.Day())
			f.h, f.min, f.s = pointer(t.Hour()), pointer(t.Minute()), pointer(t.Second())
			f.zone = numericZone(0)
		case 'c':
			if err := f.read([]rune(atom), input); err != nil {
				return err
			}
		case '#':
			if !strings.ContainsRune(";:/.,-()", rune((*input)[0])) {
				return compatibilityError("The separation symbol could not be found")
			}
			*input = (*input)[1:]
		case '?':
			_, n := utf8.DecodeRuneInString(*input)
			*input = (*input)[n:]
		case '*':
			var next rune
			if i+1 < len(pattern) {
				next = pattern[i+1]
			}
			*input = strings.TrimLeftFunc(*input, func(c rune) bool { return !(c >= '0' && c <= '9') && c != next && !strings.ContainsRune(";:/.,-()", c) })
		case '\\':
			if i+1 < len(pattern) {
				i++
				c = pattern[i]
			}
			if err := literal(c); err != nil {
				return err
			}
		default:
			if err := literal(c); err != nil {
				return err
			}
		}
	}
	return nil
}
