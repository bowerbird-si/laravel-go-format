package carbon

import (
	"math"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type localeData struct {
	formats    [10]string
	names      [5]localeNames
	calendar   [6]calendarFormat
	week       [2]int
	meridiem   [2][]meridiemChange
	ordinals   [6]*localeTable
	relative   *relativeData
	altNumbers []string
	altPowers  [3]string
	eras       []era
}
type calendarFormat struct {
	week     calendarWeek
	patterns []string
}
type calendarWeek int

const (
	calendarWeekNone calendarWeek = iota
	calendarWeekLocale
	calendarWeekIso
)

type meridiemChange struct {
	minute int
	text   string
}
type localeTable struct {
	patterns []string
	indices  []uint16
	cycle    int
}

func (t *localeTable) at(n int64) string {
	if n < 0 {
		return ":number"
	}
	size := int64(len(t.indices))
	if n >= size {
		if t.cycle == 0 {
			return ":number"
		}
		cycle := int64(t.cycle)
		n = size - cycle + (n-size+cycle)%cycle
	}
	return t.patterns[t.indices[n]]
}

type era struct {
	sinceYear, since, until, offset int
	label                           [3]string
}

var defaultEras = []era{{1, 10101, 2147483647, 1, [3]string{"AD", "Anno Domini", "AD"}}, {0, 1231, -2147483648, 1, [3]string{"BC", "Before Christ", "BC"}}}

func (l *localeData) era(d DateTime) *era {
	n := d.Year()*10000 + d.Month()*100 + d.Day()
	eras := l.eras
	if len(eras) == 0 {
		eras = defaultEras
	}
	for i, e := range eras {
		if n >= min(e.since, e.until) && n <= max(e.since, e.until) {
			return &eras[i]
		}
	}
	return nil
}

type localeNames struct {
	rule                             contextRule
	standalone, contextual, genitive []string
}
type contextRule int

const (
	contextAlways contextRule = iota
	contextDayDot
	contextDay
	contextDayComma
	contextDayCommaLong
	contextLithuanian
	contextRussian
	contextBelarusian
	contextGeorgian
	contextUkrainian
)

func (n localeNames) get(i int, s string) string {
	match := n.rule.matches(s)
	if n.rule == contextUkrainian && !match && len(n.genitive) > i {
		for _, tail := range strings.Split(s, "]")[1:] {
			q := strings.TrimLeftFunc(tail, unicode.IsSpace)
			if q != tail && strings.HasPrefix(q, "dddd") {
				return n.genitive[i]
			}
		}
	}
	if match && s != "" && len(n.contextual) > i {
		return n.contextual[i]
	}
	if i < len(n.standalone) {
		return n.standalone[i]
	}
	return ""
}
func weekdayContext(text string, prepositions, modifiers []string, single bool) bool {
	trim := func(s string) string {
		if single {
			return strings.TrimPrefix(s, " ")
		}
		return strings.TrimLeft(s, " \t\r\n\v\f")
	}
	for _, tail := range strings.Split(text, "[")[1:] {
		tail = trim(tail)
		found := false
		for _, p := range prepositions {
			if rest, ok := strings.CutPrefix(tail, p); ok {
				tail = trim(rest)
				found = true
				break
			}
		}
		if !found {
			continue
		}
		for _, p := range modifiers {
			if rest, ok := strings.CutPrefix(tail, p); ok {
				tail = trim(rest)
				break
			}
		}
		if after, ok := strings.CutPrefix(trim(tail), "]"); ok && strings.HasPrefix(trim(after), "dddd") {
			return true
		}
	}
	return false
}
func (r contextRule) matches(s string) bool {
	switch r {
	case contextAlways:
		return true
	case contextRussian:
		return weekdayContext(s, []string{"В", "в"}, []string{"прошлую", "следующую", "эту"}, false)
	case contextBelarusian:
		return weekdayContext(s, []string{"У", "у", "ў"}, []string{"мінулую", "наступную"}, true)
	case contextUkrainian:
		for _, p := range []string{"[В]", "[в]", "[У]", "[у]"} {
			for _, tail := range strings.Split(s, p)[1:] {
				q := strings.TrimLeftFunc(tail, unicode.IsSpace)
				if q != tail && strings.HasPrefix(q, "dddd") {
					return true
				}
			}
		}
		return false
	case contextGeorgian:
		test := func(s string) bool {
			if s == "" {
				return false
			}
			first, a := utf8.DecodeRuneInString(s)
			last, b := utf8.DecodeLastRuneInString(s)
			return first != 'd' && !strings.ContainsRune(s[a:], '\n') || last != 'd' && !strings.ContainsRune(s[:len(s)-b], '\n')
		}
		return test(s) || test(strings.TrimSuffix(s, "\n"))
	}
	if strings.Contains(s, "LL") || r != contextLithuanian && strings.Contains(s, "ll") {
		return true
	}
	comma := r == contextDayComma || r == contextDayCommaLong
	month := "MMM"
	if r == contextDayCommaLong {
		month = "MMMM"
	}
	for i, c := range s {
		if c == 'D' {
			tail := s[i+1:]
			if r == contextDayDot {
				tail = strings.TrimPrefix(tail, "D")
				tail = strings.TrimPrefix(tail, "o")
				tail = strings.TrimPrefix(tail, ".")
			} else if strings.HasPrefix(tail, "D") || strings.HasPrefix(tail, "o") {
				tail = tail[1:]
			}
			next := skipLocaleSeparators(tail, comma)
			if next != tail && strings.HasPrefix(next, month) {
				return true
			}
		}
		if r == contextLithuanian && c == 'M' {
			tail, ok := strings.CutPrefix(s[i:], "MMMM")
			if !ok {
				tail, ok = strings.CutPrefix(s[i:], "MMM")
			}
			if ok {
				next := skipLocaleSeparators(tail, false)
				if next != tail && strings.HasPrefix(next, "D") {
					return true
				}
			}
		}
	}
	return false
}
func skipLocaleSeparators(s string, comma bool) string {
	chars := " \t\r\n\v\f"
	if comma {
		return strings.TrimLeft(s, chars+",")
	}
	for {
		s = strings.TrimLeft(s, chars)
		if !strings.HasPrefix(s, "[") {
			break
		}
		text, rest, found := strings.Cut(s[1:], "]")
		if !found || strings.ContainsRune(text, '[') {
			break
		}
		s = rest
	}
	return s
}

var extendedLocales map[string]*localeData

func getLocale(s string) *localeData {
	s = strings.ToLower(s)
	s, modifier, _ := strings.Cut(s, "@")
	tags := strings.Split(strings.ReplaceAll(s, "-", "_"), "_")
	for i, t := range tags {
		if i == 0 {
			continue
		}
		if len(t) <= 2 || t == "iso" || t == "yue" {
			tags[i] = strings.ToUpper(t)
		} else {
			tags[i] = strings.ToUpper(t[:1]) + t[1:]
		}
	}
	key := strings.Join(tags, "_")
	if modifier != "" {
		key += "@" + modifier
	}
	if key == "me" {
		key = "sr_Latn_ME"
	} else if key == "scr" {
		key = "sh"
	}
	for {
		if d := extendedLocales[key]; d != nil {
			return d
		}
		if d := coreLocales[key]; d != nil {
			return d
		}
		i := strings.LastIndexByte(key, '@')
		if i < 0 {
			i = strings.LastIndexByte(key, '_')
		}
		if i < 0 {
			break
		}
		key = key[:i]
	}
	return coreLocales["en"]
}
func (l *localeData) ordinal(i, n int) string {
	p := l.ordinals[i].at(int64(n))
	if strings.Contains(p, ":alt") {
		return strings.ReplaceAll(p, ":alt", l.alternateNumber(n))
	}
	return strings.ReplaceAll(p, ":number", intString(n))
}
func (l *localeData) alternateNumber(n int) string {
	symbol := func(i int) string {
		if i >= 0 && i < len(l.altNumbers) {
			return l.altNumbers[i]
		}
		return ""
	}
	if s := symbol(n); s != "" {
		return s
	}
	base := 0
	prefix := ""
	if n > 99 && symbol(99) != "" {
		base = 100
		for i, p := range [...]int{10000, 1000, 100} {
			if n >= p && n < p*10 && l.altPowers[i] != "" {
				units := n / p
				n %= p
				if units > 1 {
					prefix += symbol(units)
				}
				prefix += l.altPowers[i]
			}
		}
	} else if n > 9 && symbol(9) != "" {
		base = 10
	} else {
		return intString(n)
	}
	out := ""
	for n != 0 {
		chunk := n % base
		n /= base
		s := symbol(chunk)
		if s == "" {
			s = "alt_numbers." + intString(chunk)
		}
		out = s + out
	}
	return prefix + out
}

var localeMacros = [...]string{"LT", "LTS", "L", "LL", "LLL", "LLLL", "l", "ll", "lll", "llll"}
var localeTOK = map[byte][]string{
	'O': {"OY", "OM", "OD", "OH", "Oh", "Om", "Os"}, 'M': {"Mo", "MMMM", "MMM", "MM", "M"}, 'D': {"Do", "DDDo", "DDDD", "DDD", "DD", "D"},
	'd': {"dddd", "ddd", "dd", "do", "d"}, 'w': {"wo", "w|", "ww", "w"}, 'W': {"Wo", "W|", "WW", "W"}, 'Q': {"Qo", "Q"},
	'Y': {"YYYYYY", "YYYYY", "YYYY", "YY", "Y"}, 'y': {"yo", "yyyy", "yyy", "yy", "y"}, 'h': {"hmmss", "hmm", "hh", "h"},
	'H': {"Hmmss", "Hmm", "HH", "H"}, 'k': {"kk", "k"}, 'm': {"mm", "m"}, 's': {"ss", "s"}, 'z': {"zz", "z"}, 'Z': {"ZZ", "Z"},
}

func isoToken(s string) string {
	c := s[0]
	if strings.ContainsRune("SNgG", rune(c)) {
		n := 1
		limit := 5
		if c == 'S' {
			limit = 9
		}
		for n < limit && n < len(s) && s[n] == c {
			n++
		}
		return s[:n]
	}
	if strings.ContainsRune("eEaAxX", rune(c)) {
		return s[:1]
	}
	for _, tok := range localeTOK[c] {
		if strings.HasPrefix(s, tok) {
			return tok
		}
	}
	return ""
}
func renderISO(l *localeData, d DateTime, pattern, context string) string {
	var b strings.Builder
	literal := false
	expansions := 0
	for s := pattern; s != ""; {
		c, n := utf8.DecodeRuneInString(s)
		switch {
		case c == '\\':
			s = s[n:]
			if s != "" {
				next, n := utf8.DecodeRuneInString(s)
				b.WriteRune(next)
				s = s[n:]
			}
		case c == '[' && !literal || c == ']' && literal:
			literal = !literal
			s = s[n:]
		case !literal:
			if expansions < 5 {
				best := -1
				for i, k := range localeMacros {
					if strings.HasPrefix(s, k) && (best < 0 || len(k) > len(localeMacros[best])) {
						best = i
					}
				}
				if best >= 0 {
					s = l.formats[best] + s[len(localeMacros[best]):]
					expansions++
					continue
				}
			}
			if tok := isoToken(s); tok != "" {
				b.WriteString(renderToken(l, d, tok, context))
				s = s[len(tok):]
			} else {
				b.WriteRune(c)
				s = s[n:]
			}
		default:
			b.WriteRune(c)
			s = s[n:]
		}
		expansions = 0
	}
	return b.String()
}
func renderToken(l *localeData, d DateTime, tok, context string) string {
	y, m, dom, h, w := d.Year(), d.Month(), d.Day(), d.Hour(), d.DayOfWeek()
	if tok[0] == 'O' {
		n := map[byte]int{'Y': y, 'M': m, 'D': dom, 'H': h, 'h': (h+11)%12 + 1, 'm': d.Minute(), 's': d.Second()}[tok[1]]
		return l.alternateNumber(n)
	}
	switch tok {
	case "Y":
		return intString(y)
	case "YY":
		return Format(d, "y")
	case "YYYY", "YYYYY":
		return padYear(y, len(tok))
	case "YYYYYY":
		p := padYear(y, 6)
		if y >= 0 {
			return "+" + p
		}
		return p
	case "Q":
		return intString(d.Quarter())
	case "Qo":
		return l.ordinal(2, d.Quarter())
	case "M":
		return intString(m)
	case "MM":
		return pad(m, 2)
	case "MMM":
		return l.names[1].get(m-1, context)
	case "MMMM":
		return l.names[0].get(m-1, context)
	case "Mo":
		return l.ordinal(2, m)
	case "D":
		return intString(dom)
	case "DD":
		return pad(dom, 2)
	case "Do":
		return l.ordinal(0, dom)
	case "DDD":
		return intString(d.DayOfYear())
	case "DDDD":
		return pad(d.DayOfYear(), 3)
	case "DDDo":
		return l.ordinal(1, d.DayOfYear())
	case "d", "e":
		return intString(w)
	case "dd":
		return l.names[4].get(w, context)
	case "ddd":
		return l.names[3].get(w, context)
	case "dddd":
		return l.names[2].get(w, context)
	case "E":
		return intString(d.DayOfWeekISO())
	case "W", "WW", "Wo", "w", "ww", "wo":
		config := l.week
		if tok[0] == 'W' {
			config = [2]int{1, 4}
		}
		n, _ := weekDate(d, config)
		if tok == "Wo" {
			return l.ordinal(3, n)
		}
		if tok == "wo" {
			return l.ordinal(4, n)
		}
		return pad(n, len(tok))
	case "a", "A":
		i := 0
		if tok == "a" {
			i = 1
		}
		text := ""
		for _, change := range l.meridiem[i] {
			if change.minute > h*60+d.Minute() {
				break
			}
			text = change.text
		}
		return text
	case "H":
		return Format(d, "G")
	case "HH":
		return Format(d, "H")
	case "h", "hh":
		if tok == "h" {
			return Format(d, "g")
		}
		return Format(d, "h")
	case "hmm":
		return Format(d, "gi")
	case "hmmss":
		return Format(d, "gis")
	case "Hmm":
		return Format(d, "Gi")
	case "Hmmss":
		return Format(d, "Gis")
	case "k", "kk":
		if h == 0 {
			h = 24
		}
		return pad(h, len(tok))
	case "m":
		return intString(d.Minute())
	case "mm":
		return Format(d, "i")
	case "s":
		return intString(d.Second())
	case "ss":
		return Format(d, "s")
	case "Z":
		return Format(d, "P")
	case "ZZ":
		return Format(d, "O")
	case "z":
		return Format(d, "T")
	case "zz":
		return Format(d, "e")
	case "x":
		return phpDecimal(math.Round(d.timestampMicrosFloat() / 1e3))
	case "X":
		return Format(d, "U")
	}
	switch tok[0] {
	case 'S':
		return (Format(d, "u") + "000")[:len(tok)]
	case 'g', 'G':
		config := l.week
		if tok[0] == 'G' {
			config = [2]int{1, 4}
		}
		_, n := weekDate(d, config)
		return padYear(n, len(tok))
	case 'N':
		e := l.era(d)
		if e == nil {
			return ""
		}
		i := 0
		if len(tok) >= 4 {
			i = len(tok) - 3
		}
		return e.label[i]
	case 'y':
		if e := l.era(d); e != nil {
			dir := 1
			if e.since > e.until {
				dir = -1
			}
			y = (y-e.sinceYear)*dir + e.offset
		}
		if tok == "yo" {
			return l.ordinal(5, y)
		}
		return padYear(y, len(tok))
	}
	return tok
}

func weekDate(d DateTime, config [2]int) (int, int) {
	day, y := d.DayOfYear()-1, d.Year()
	jan := mod(d.DayOfWeek()-day, 7)
	start := func(jan int) int { return config[1] - 1 - mod(jan+config[1]-1-config[0], 7) }
	days := d.DaysInYear()
	this := start(jan)
	next := days + start(mod(jan+days, 7))
	if day >= next {
		return 1, y + 1
	}
	if day < this {
		prevDays := 365
		if leap(y - 1) {
			prevDays++
		}
		previous := start(mod(jan-prevDays, 7)) - prevDays
		return (day-previous)/7 + 1, y - 1
	}
	return (day-this)/7 + 1, y
}

// ISOFormat implements Carbon's isoFormat, for example "dddd, MMMM Do [at] LT".
func ISOFormat(d DateTime, pattern string, locale ...string) string {
	name := "en"
	if len(locale) > 0 {
		name = locale[0]
	}
	return renderISO(getLocale(name), d, pattern, pattern)
}

// TranslatedFormat implements Carbon's translatedFormat with PHP date letters.
func TranslatedFormat(d DateTime, pattern string, locale ...string) string {
	name := "en"
	if len(locale) > 0 {
		name = locale[0]
	}
	l := getLocale(name)
	var iso, context strings.Builder
	chars := []rune(pattern)
	for i := 0; i < len(chars); i++ {
		c := chars[i]
		trans := map[rune]string{'D': "ddd", 'l': "dddd", 'F': "MMMM", 'M': "MMM", 'a': "a", 'A': "A"}[c]
		if trans != "" {
			iso.WriteString(trans)
			context.WriteString(trans)
			continue
		}
		if c == '\\' {
			iso.WriteRune(c)
			if i+1 < len(chars) {
				i++
				iso.WriteRune(chars[i])
			}
			continue
		}
		if c == 'S' {
			s := "[" + strings.ReplaceAll(l.ordinal(0, d.Day()), intString(d.Day()), "") + "]"
			iso.WriteString(s)
			context.WriteString(s)
			continue
		}
		replacement := map[rune]string{'m': "MM", 'd': "DD", 't': "D", 'j': "D", 'N': "e", 'w': "e", 'n': "M", 'o': "YYYY", 'Y': "YYYY", 'y': "YY", 'g': "h", 'G': "H", 'h': "hh", 'H': "HH", 'i': "mm", 's': "ss"}[c]
		if replacement == "" && strings.ContainsRune("zWLXxBuvEeIOPpZcrUT", c) {
			replacement = " "
		}
		if replacement != "" {
			iso.WriteString("[" + formatLetter(d, c) + "]")
			context.WriteString(replacement)
			continue
		}
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			iso.WriteByte('\\')
			context.WriteByte('\\')
		}
		iso.WriteRune(c)
		context.WriteRune(c)
	}
	return renderISO(l, d, iso.String(), context.String())
}

// StartOfWeekIn implements Carbon's startOfWeek using the selected locale.
func (d DateTime) StartOfWeekIn(locale string) DateTime {
	return d.StartOfWeekOn(time.Weekday(getLocale(locale).week[0]))
}

// EndOfWeekIn implements Carbon's endOfWeek using the selected locale.
func (d DateTime) EndOfWeekIn(locale string) DateTime {
	return d.EndOfWeekOn(time.Weekday((getLocale(locale).week[0] + 6) % 7))
}

// WeekIn implements Carbon's locale-sensitive week() property.
func (d DateTime) WeekIn(locale string) int { n, _ := weekDate(d, getLocale(locale).week); return n }

func calendarIndex(d, ref DateTime) int {
	days := dayDistance(ref.t, d.t)
	if days == 0 {
		return 0
	}
	if days > 7 || days < -7 {
		return 5
	}
	a, b := ref, d
	if days < 0 {
		a, b = b, a
	}
	start := resolveWall(civilDay(a.t), d.zone(), a.t, false)
	end := resolveWall(civilDay(b.t), d.zone(), b.t, false)
	anniversary := resolveWall(civilDay(b.t).Add(time.Duration(dayClock(start.t))*time.Microsecond), d.zone(), start.t, false)
	whole := int(abs64(int64(days)))
	cmp := end.Compare(anniversary)
	if cmp < 0 {
		whole--
	}
	if whole >= 7 {
		return 5
	}
	if days > 0 {
		return min(whole, 2)
	}
	if whole < 1 || whole == 1 && cmp == 0 {
		return 3
	}
	return 4
}

// Calendar implements Carbon's calendar($reference), using localized relative date labels.
func Calendar(d, reference DateTime, locale ...string) string {
	name := "en"
	if len(locale) > 0 {
		name = locale[0]
	}
	l := getLocale(name)
	reference = in(reference.t, d.zone())
	c := l.calendar[calendarIndex(d, reference)]
	i := 0
	if len(c.patterns) > 1 {
		i = d.DayOfWeek()
		switch c.week {
		case calendarWeekLocale:
			a, _ := weekDate(d, l.week)
			b, _ := weekDate(reference, coreLocales["en"].week)
			i *= 2
			if a != b {
				i++
			}
		case calendarWeekIso:
			i *= 2
			if d.ISOWeek() != reference.ISOWeek() || d.ISOWeekYear() != reference.ISOWeekYear() {
				i++
			}
		}
	}
	p := c.patterns[i]
	return renderISO(l, d, p, p)
}
