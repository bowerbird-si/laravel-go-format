package number

import (
	"errors"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	php "github.com/bowerbird-si/laravel-go-format"
)

// ParseType selects the result type of Number::parse. For example,
// Parse("12.9", ParseInt64) returns format.Int(12), true.
type ParseType uint8

const (
	// ParseDouble selects Number::parse's default double result.
	// For example, Parse("12.9", ParseDouble) returns format.Float(12.9), true.
	ParseDouble ParseType = iota
	// ParseInt32 selects Number::parse's signed 32-bit result.
	// For example, Parse("2147483648", ParseInt32) reports false.
	ParseInt32
	// ParseInt64 selects Number::parse's signed 64-bit result.
	// For example, Parse("2147483648", ParseInt64) returns format.Int(2147483648), true.
	ParseInt64
)

// Parse parses a numeric prefix as Number::parse, defaulting to a double.
// For example, Parse("1,234.50 kg") returns format.Float(1234.5), true.
func Parse(input string, output ...ParseType) (php.PhpNumber, bool) {
	return (Locale{}).Parse(input, output...)
}

// ParseInt parses an integer as Number::parseInt, truncating fractional input.
// For example, ParseInt("−1,234.5") returns -1234, true.
func ParseInt(input string) (int64, bool) { return (Locale{}).ParseInt(input) }

// ParseFloat parses a double as Number::parseFloat, preserving negative zero.
// For example, ParseFloat("١٢٣.٤٥") returns 123.45, true.
func ParseFloat(input string) (float64, bool) { return (Locale{}).ParseFloat(input) }

// Parse parses a numeric prefix as Number::parse in this locale.
// For example, in French, Parse("1 234,50 kg") returns format.Float(1234.5), true.
func (l Locale) Parse(input string, output ...ParseType) (php.PhpNumber, bool) {
	kind := ParseDouble
	if len(output) != 0 {
		kind = output[0]
	}
	id := l.DefaultLocale()
	c := catalogs[l.icu]()
	p, ok := c.parsers[id]
	if id == "en" {
		p, ok = c.english, true
	}
	if !ok {
		return php.PhpNumber{}, false
	}
	s := l.patterns().decimal
	number, ok := p.read(input, s.infinity, s.nan)
	if !ok {
		return php.PhpNumber{}, false
	}
	switch kind {
	case ParseDouble:
		return php.Float(number.float()), true
	case ParseInt32, ParseInt64:
		n, ok := number.integer(kind)
		return php.Int(n), ok
	default:
		return php.PhpNumber{}, false
	}
}

// ParseInt parses a signed 64-bit integer as Number::parseInt.
// For example, in German, ParseInt("−1.234,9") returns -1234, true.
func (l Locale) ParseInt(input string) (int64, bool) {
	n, ok := l.Parse(input, ParseInt64)
	return n.Int64(), ok
}

// ParseFloat parses a double as Number::parseFloat.
// For example, in French, ParseFloat("1\u202f234,50") returns 1234.5, true.
func (l Locale) ParseFloat(input string) (float64, bool) {
	n, ok := l.Parse(input)
	return n.Float64(), ok
}

type parseProfile struct {
	primary, secondary                              int
	exponent                                        string
	digits, ignored, decimal, grouping, minus, plus []rune
}

func readProfiles(english, localized string) (parseProfile, map[string]parseProfile) {
	var classes [][]rune
	for row := range rows(english) {
		classes = append(classes, tableRunes(row))
	}
	base := parseProfile{3, 3, "E", classes[0], classes[1], classes[2], classes[3], classes[4], classes[5]}
	table, definitions, _ := strings.Cut(localized, "\x1e")
	var profiles []parseProfile
	for row := range rows(table) {
		f := strings.Split(row, "\t")
		profiles = append(profiles, parseProfile{
			tableInt(f[0]), tableInt(f[1]), f[2], base.digits, tableRunes(f[3]), tableRunes(f[4]),
			tableRunes(f[5]), tableRunes(f[6]), tableRunes(f[7]),
		})
	}
	locales := map[string]parseProfile{}
	for row := range rows(definitions) {
		id, index, _ := strings.Cut(row, "\t")
		locales[id] = profiles[tableInt(index)]
	}
	return base, locales
}

func tableRunes(s string) []rune {
	f := strings.Fields(s)
	out := make([]rune, len(f))
	for i, value := range f {
		out[i] = rune(tableInt(value))
	}
	return out
}

func has(codes []rune, r rune) bool {
	_, ok := slices.BinarySearch(codes, r)
	return ok
}

func (p parseProfile) digit(r rune) (byte, bool) {
	i := sort.Search(len(p.digits), func(i int) bool { return p.digits[i] > r })
	if i == 0 || r-p.digits[i-1] >= 10 {
		return 0, false
	}
	return byte(r-p.digits[i-1]) + '0', true
}

func (p parseProfile) skipMarks(s string) string {
	for s != "" {
		r, size := utf8.DecodeRuneInString(s)
		if !has(p.ignored, r) {
			break
		}
		s = s[size:]
	}
	return s
}

func (p parseProfile) takeDigits(s string, digits *strings.Builder) string {
	for s != "" {
		r, size := utf8.DecodeRuneInString(s)
		d, ok := p.digit(r)
		if !ok {
			break
		}
		digits.WriteByte(d)
		s = s[size:]
	}
	return s
}

func (p parseProfile) read(input, infinity, nan string) (parsed, bool) {
	if !utf8.ValidString(input) {
		return parsed{}, false
	}
	s := p.skipMarks(input)
	r, size := utf8.DecodeRuneInString(s)
	negative := has(p.minus, r)
	if negative {
		s = p.skipMarks(s[size:])
	}
	if matchPrefix(s, infinity) {
		sign := 1
		if negative {
			sign = -1
		}
		return parsed{special: math.Inf(sign)}, true
	}
	if matchPrefix(s, nan) {
		return parsed{special: math.NaN()}, true
	}

	var digits strings.Builder
	s = p.takeDigits(s, &digits)
	groupSize := digits.Len()
	grouped := false
	separator, _ := utf8.DecodeRuneInString(s)
	for has(p.grouping, separator) {
		r, size := utf8.DecodeRuneInString(s)
		if r != separator {
			break
		}
		next := s[size:]
		after, _ := utf8.DecodeRuneInString(next)
		if _, ok := p.digit(after); !ok {
			if has(p.decimal, after) {
				return parsed{}, false
			}
			break
		}
		if !grouped && (groupSize < 1 || groupSize > p.secondary) || grouped && groupSize != p.secondary {
			return parsed{}, false
		}
		previous := digits.Len()
		s = p.takeDigits(next, &digits)
		groupSize = digits.Len() - previous
		grouped = true
	}
	if grouped && groupSize != p.primary {
		return parsed{}, false
	}
	whole := digits.Len()
	if r, size := utf8.DecodeRuneInString(s); has(p.decimal, r) {
		s = p.takeDigits(s[size:], &digits)
	}
	if digits.Len() == 0 {
		return parsed{}, false
	}
	return parsed{negative: negative, digits: digits.String(), whole: whole, exponent: p.readExponent(s)}, true
}

func matchPrefix(input, token string) bool {
	if token == "" || len(input) < len(token) {
		return false
	}
	for i := range len(token) {
		a, b := input[i], token[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

func (p parseProfile) readExponent(s string) int64 {
	s = p.skipMarks(s)
	if !matchPrefix(s, p.exponent) {
		return 0
	}
	s = p.skipMarks(s[len(p.exponent):])
	r, size := utf8.DecodeRuneInString(s)
	negative := has(p.minus, r)
	if negative || has(p.plus, r) {
		s = p.skipMarks(s[size:])
	}
	// Once the magnitude exceeds ICU's exponent limit, larger digits can't
	// change the result. Capping also keeps decimal-point arithmetic safe.
	var exp int64
	for _, r := range s {
		d, ok := p.digit(r)
		if !ok {
			break
		}
		exp = min(math.MaxInt32, exp*10+int64(d-'0'))
	}
	if negative {
		return -exp
	}
	return exp
}

type parsed struct {
	special  float64
	negative bool
	digits   string
	whole    int
	exponent int64
}

func (p parsed) float() float64 {
	if p.digits == "" {
		return p.special
	}
	sign := ""
	if p.negative {
		sign = "-"
	}
	if p.exponent >= math.MaxInt32 {
		return math.Inf(1 - 2*len(sign))
	}
	exp := p.exponent - int64(len(p.digits)-p.whole)
	n, err := strconv.ParseFloat(sign+p.digits+"e"+strconv.FormatInt(exp, 10), 64)
	if errors.Is(err, strconv.ErrRange) || err == nil {
		return n
	}
	panic("number: parser constructed an invalid decimal")
}

func (p parsed) integer(kind ParseType) (int64, bool) {
	if kind == ParseInt32 {
		f := p.float()
		switch {
		case math.IsNaN(f):
			return math.MinInt32, true
		case f >= math.MinInt32 && f <= math.MaxInt32:
			return int64(f), true
		default:
			return 0, false
		}
	}
	if p.digits == "" {
		return math.MinInt64, math.IsNaN(p.special)
	}
	start := len(p.digits) - len(strings.TrimLeft(p.digits, "0"))
	end := int64(p.whole) + p.exponent
	length := end - int64(start)
	if p.exponent >= math.MaxInt32 || length > 19 && start != len(p.digits) {
		return 0, false
	}
	if length <= 0 || start == len(p.digits) {
		return int64(p.float()), true
	}
	integerEnd := min(int(end), len(p.digits))
	t := p.digits[start:integerEnd] + strings.Repeat("0", int(end)-integerEnd)
	if p.negative {
		t = "-" + t
	}
	n, err := strconv.ParseInt(t, 10, 64)
	if err != nil {
		return 0, false
	}
	hasFraction := strings.Trim(p.digits[integerEnd:], "0") != ""
	if n == math.MinInt64 && hasFraction {
		return 0, false
	}
	// For inexact fractions in the exact-integer range ICU truncates a double,
	// allowing a fraction just below the next integer to round up before truncation.
	if hasFraction && unsignedAbs(n) < 1<<53 {
		return int64(p.float()), true
	}
	return n, true
}
