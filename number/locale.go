package number

import (
	"embed"
	"fmt"
	"iter"
	"math"
	"strconv"
	"strings"
	"sync"

	php "github.com/bowerbird-si/laravel-go-format"
)

// Currency, decimal, percent, parse and rule data from laravel-rust-format
// (MIT), captured through PHP's public intl API. See data/UNICODE-LICENSE.txt.
//
//go:embed data/icu*.tsv data/icu*.rbnf data/icu*.txt
var dataFiles embed.FS

type localeData struct {
	id               string
	decimal, percent *style
	currencies       map[string]*style
	fallback         [4]*style
}

type catalog struct {
	locales    map[string]*localeData
	english    parseProfile
	parsers    map[string]parseProfile
	spellbooks map[string]*bookRecord
}

var catalogs = [...]func() *catalog{
	sync.OnceValue(func() *catalog { return loadCatalog("icu72") }),
	sync.OnceValue(func() *catalog { return loadCatalog("icu76") }),
}

// Locale is the value-scoped equivalent of Number::useLocale and Number::useCurrency.
// The zero value uses English, USD and ICU72. For example, NewLocale("de", ICU76)
// creates a German context without altering the package defaults.
type Locale struct {
	icu      ICUData
	entry    *localeData
	currency *string
}

// NewLocale selects a locale as Number::useLocale or Number::withLocale would.
// It accepts ICU locale IDs and case or hyphen variants. For example,
// NewLocale("en-in", ICU76) selects "en_IN".
func NewLocale(id string, icu ICUData) (Locale, error) {
	if icu.Version() == "" {
		return Locale{}, php.Unsupported(fmt.Sprintf("unsupported ICU snapshot %d", icu))
	}
	entry := catalogs[icu]().locales[localeKey(id)]
	if entry == nil {
		return Locale{}, php.Unsupported(fmt.Sprintf("unsupported ICU locale %q", id))
	}
	return Locale{icu: icu, entry: entry}, nil
}

// WithCurrency returns a copy with a different default, like Number::withCurrency.
// For example, (Locale{}).WithCurrency("EUR").DefaultCurrency() returns "EUR".
func (l Locale) WithCurrency(code string) Locale {
	l.currency = &code
	return l
}

// DefaultLocale reports the canonical locale as Number::defaultLocale.
// For example, a context created with NewLocale("fr-ch", ICU76) reports "fr_CH".
func (l Locale) DefaultLocale() string { return l.patterns().id }

// DefaultCurrency reports the currency selected for Number::defaultCurrency.
// For example, (Locale{}).DefaultCurrency() returns "USD".
func (l Locale) DefaultCurrency() string {
	if l.currency != nil {
		return *l.currency
	}
	return DefaultCurrency()
}

func localeKey(id string) string { return strings.ToLower(strings.ReplaceAll(id, "-", "_")) }

func (l Locale) patterns() *localeData {
	if l.entry != nil {
		return l.entry
	}
	return catalogs[l.icu]().locales[DefaultLocale()]
}

// Format renders a decimal as Number::format in this locale. For example, a German
// locale renders Format(format.Float(1234.5)) as "1.234,5".
func (l Locale) Format(n php.PhpNumber, opts ...Option) string {
	s := l.patterns().decimal
	return s.render(n, collect(opts), 0, "")
}

// Percentage renders an already-scaled percentage as Number::percentage.
// For example, a French locale renders Percentage(format.Float(12.5), WithPrecision(1))
// as "12,5\u00a0%".
func (l Locale) Percentage(n php.PhpNumber, opts ...Option) string {
	return l.patterns().percent.render(divide(n, 100), fixedDefault(collect(opts)), 2, "")
}

// Currency renders an amount as Number::currency. An empty code or "0" uses
// the context default. For example, a German locale renders Currency(format.Int(5),
// "EUR") as "5,00\u00a0€", true.
func (l Locale) Currency(n php.PhpNumber, code string, opts ...Option) (string, bool) {
	if code == "" || code == "0" {
		code = l.DefaultCurrency()
	}
	if len(code) < 3 {
		return "", false
	}
	code = code[:3]
	const valid = "\x01\x02\x03\x04\x05\x06\x07\x08\x09\x0b\x0c\x0d\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f \"%&'()*+,-./0123456789:;<=>?ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz\x7f"
	for i := range len(code) {
		if !strings.ContainsRune(valid, rune(code[i])) {
			return "", false
		}
	}
	const unspaced = " +<=>"
	spacing := 0
	if strings.ContainsRune(unspaced, rune(code[0])) {
		spacing++
	}
	if strings.ContainsRune(unspaced, rune(code[2])) {
		spacing += 2
	}
	code = strings.ToUpper(code)
	p := l.patterns()
	s := p.currencies[code]
	if s == nil {
		s = p.fallback[spacing]
	}
	return s.render(php.Float(n.Float64()), collect(opts), 0, code), true
}

func fixedDefault(o options) options {
	// File size, percentage and summaries have a fixed zero default, unlike Format.
	if o.exact == nil {
		zero := int64(0)
		o.exact = &zero
	}
	return o
}

type sign uint8

const (
	positive sign = iota
	negative
	infinite
	negativeInfinite
	notANumber
)

type affix struct{ prefix, suffix string }

type style struct {
	zero               rune
	primary, secondary int
	point, separator   string
	minimum, maximum   int
	infinity, nan      string
	affixes            [5]affix
}

func (s *style) render(n php.PhpNumber, o options, power int, code string) string {
	f := n.Float64()
	var body string
	var sign sign
	switch {
	case math.IsNaN(f):
		body, sign = s.nan, notANumber
	case math.IsInf(f, 1):
		body, sign = s.infinity, infinite
	case math.IsInf(f, -1):
		body, sign = s.infinity, negativeInfinite
	default:
		minimum, maximum := bounds(o, s.minimum, s.maximum, code != "")
		d := decimalOf(n)
		d.exponent += power
		d.round(maximum)
		if f < 0 && d.coefficient != 0 {
			sign = negative
		}
		w, frac := d.parts(minimum)
		body = s.localize(w, frac, s.primary, s.secondary)
	}
	a := s.affixes[sign]
	if code != "" {
		return strings.ReplaceAll(a.prefix, "{code}", code) + body + strings.ReplaceAll(a.suffix, "{code}", code)
	}
	return a.prefix + body + a.suffix
}

func (s *style) localize(whole, fraction string, primary, secondary int) string {
	var out strings.Builder
	out.Grow(len(whole) + len(fraction))
	for i := range len(whole) {
		remaining := len(whole) - i
		if i != 0 && primary > 0 && remaining >= primary && (remaining-primary)%secondary == 0 {
			out.WriteString(s.separator)
		}
		out.WriteRune(s.zero + rune(whole[i]-'0'))
	}
	if fraction != "" {
		out.WriteString(s.point)
		for i := range len(fraction) {
			out.WriteRune(s.zero + rune(fraction[i]-'0'))
		}
	}
	return out.String()
}

func (s *style) formatRule(n php.PhpNumber, pattern string) string {
	f := n.Float64()
	switch {
	case math.IsNaN(f):
		return s.nan
	case math.IsInf(f, -1):
		a := s.affixes[negativeInfinite]
		return a.prefix + s.infinity + a.suffix
	case math.IsInf(f, 1):
		return s.infinity
	}
	whole, fraction, _ := strings.Cut(pattern, ".")
	minimum := strings.Count(fraction, "0")
	maximum := minimum + strings.Count(fraction, "#")
	d := decimalOf(n)
	d.round(maximum)
	integer, frac := d.parts(minimum)
	if minimumInteger := strings.Count(whole, "0"); len(integer) < minimumInteger {
		integer = strings.Repeat("0", minimumInteger-len(integer)) + integer
	}
	var primary, secondary int
	if groups := strings.Split(whole, ","); len(groups) > 1 {
		primary = len(groups[len(groups)-1])
		secondary = primary
		if len(groups) > 2 {
			secondary = len(groups[len(groups)-2])
		}
	}
	body := s.localize(integer, frac, primary, secondary)
	if math.Signbit(f) {
		a := s.affixes[negative]
		return a.prefix + body + a.suffix
	}
	return body
}

func loadCatalog(prefix string) *catalog {
	read := func(suffix string) string {
		file, err := dataFiles.ReadFile("data/" + prefix + "-" + suffix)
		if err != nil {
			panic(err) // compile-time assets are required
		}
		return string(file)
	}
	var styles []*style
	for row := range rows(read("styles.tsv")) {
		f := strings.Split(row, "\t")
		s := &style{
			zero: rune(tableInt(f[0])), primary: tableInt(f[1]), secondary: tableInt(f[2]),
			point: f[3], separator: f[4], minimum: tableInt(f[5]), maximum: tableInt(f[6]),
			infinity: f[9], nan: f[10],
		}
		for i := range s.affixes {
			s.affixes[i] = affix{f[11+2*i], f[12+2*i]}
		}
		styles = append(styles, s)
	}
	type currencyPatterns struct {
		codes    map[string]*style
		fallback [4]*style
	}
	var currencies []currencyPatterns
	for row := range rows(read("currencies.tsv")) {
		f := strings.Split(row, "\t")
		p := currencyPatterns{codes: make(map[string]*style, len(f)-4)}
		for i := range p.fallback {
			p.fallback[i] = styles[tableInt(f[i])]
		}
		for _, field := range f[4:] {
			code, index, _ := strings.Cut(field, "=")
			p.codes[code] = styles[tableInt(index)]
		}
		currencies = append(currencies, p)
	}
	c := &catalog{locales: make(map[string]*localeData)}
	for row := range rows(read("locales.tsv")) {
		f := strings.Split(row, "\t")
		p := currencies[tableInt(f[3])]
		c.locales[localeKey(f[0])] = &localeData{id: f[0], decimal: styles[tableInt(f[1])], percent: styles[tableInt(f[2])], currencies: p.codes, fallback: p.fallback}
	}
	c.english, c.parsers = readProfiles(read("parse.tsv"), read("localized-parse.tsv"))
	c.spellbooks = readBooks(read("localized-rbnf.txt"), read("localized-rbnf-all.txt"))
	return c
}

func rows(data string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for line := range strings.SplitSeq(data, "\n") {
			line = strings.TrimSuffix(line, "\r")
			if line != "" && !strings.HasPrefix(line, "# ") && !yield(line) {
				return
			}
		}
	}
}

func tableInt(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic(fmt.Sprintf("invalid embedded ICU table index %q", s))
	}
	return v
}
