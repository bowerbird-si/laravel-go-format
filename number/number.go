// Package number ports Illuminate Support 13.39.0's Number helpers (MIT).
//
// Locale and currency defaults are value-scoped, so different requests may
// format numbers concurrently without changing each other's settings.
package number

import (
	"maps"
	"math"
	"strings"

	php "github.com/bowerbird-si/laravel-go-format"
)

// ICUData selects the ICU snapshot used by Number::format and other locale-aware helpers.
// For example, use NewLocale("fr", ICU76) for the ICU 76.1 behavior.
type ICUData uint8

const (
	// ICU72 is the default ICU 72.1 snapshot for Number::format and the other locale-aware helpers.
	// Use NewLocale("en", ICU72) to select it explicitly.
	ICU72 ICUData = iota
	// ICU76 selects the ICU 76.1 behavior of Number::format and the other locale-aware helpers.
	// Use NewLocale("en", ICU76) to select it explicitly.
	ICU76
)

// Version reports the ICU version used by Number::format and the other locale-aware helpers.
// For example, ICU76.Version() is "76.1".
func (icu ICUData) Version() string {
	switch icu {
	case ICU72:
		return "72.1"
	case ICU76:
		return "76.1"
	default:
		return ""
	}
}

// Option configures optional arguments to Number methods such as Number::format.
// For example, Format(format.Int(5), WithPrecision(2)) returns "5.00".
type Option func(*options)

type options struct {
	exact, max, after, until *int64
	abbreviate               bool
	units                    map[int]string
	start, offset            *php.PhpNumber
	limits                   *php.Limits
}

func collect(opts []Option) (o options) {
	for _, opt := range opts {
		opt(&o)
	}
	return o
}

// WithPrecision sets the fixed fractional digits for Number::format and related helpers.
// For example, Format(format.Int(5), WithPrecision(2)) returns "5.00".
func WithPrecision(digits int64) Option {
	return func(o *options) { o.exact = &digits }
}

// WithMaxPrecision sets the maximum fractional digits for Number::format and related helpers.
// It takes precedence over WithPrecision where Laravel accepts both. For example,
// Format(format.Float(1.25), WithMaxPrecision(1)) returns "1.2".
func WithMaxPrecision(digits int64) Option {
	return func(o *options) { o.max = &digits }
}

// WithAbbreviation sets the abbreviate argument of Number::forHumans.
// For example, ForHumans(format.Int(1000), WithAbbreviation(true)) returns "1K".
func WithAbbreviation(enabled bool) Option {
	return func(o *options) { o.abbreviate = enabled }
}

// WithUnits sets the exponent-to-suffix mapping of Number::summarize.
// For magnitudes of 10¹⁵ and above, the suffix for the largest supplied exponent
// is appended for each factor of 10¹⁵. For example, Summarize(format.Int(1000), WithUnits(map[int]string{3: " k"})) returns "1 k".
func WithUnits(units map[int]string) Option {
	snapshot := maps.Clone(units)
	return func(o *options) { o.units = snapshot }
}

// WithAfter sets the inclusive lower cutoff for spelling in Number::spell.
// For example, Spell(format.Int(5), WithAfter(5)) returns "5".
func WithAfter(after int64) Option {
	return func(o *options) { o.after = &after }
}

// WithUntil sets the inclusive upper cutoff for spelling in Number::spell.
// For example, Spell(format.Int(5), WithUntil(5)) returns "5".
func WithUntil(until int64) Option {
	return func(o *options) { o.until = &until }
}

// Format renders a decimal as Number::format. The English default uses up to three
// fractional digits. For example, Format(format.Float(1234.5)) returns "1,234.5".
func Format(n php.PhpNumber, opts ...Option) string {
	return (Locale{}).Format(n, opts...)
}

// Percentage renders an already-scaled percentage as Number::percentage.
// For example, Percentage(format.Int(50), WithPrecision(1)) returns "50.0%".
func Percentage(n php.PhpNumber, opts ...Option) string {
	return (Locale{}).Percentage(n, opts...)
}

// Currency renders an amount as Number::currency. The boolean is false if ICU
// rejects the code. For example, Currency(format.Int(5), "") returns "$5.00", true.
func Currency(n php.PhpNumber, code string, opts ...Option) (string, bool) {
	return (Locale{}).Currency(n, code, opts...)
}

// FileSize renders bytes as Number::fileSize.
// For example, FileSize(format.Int(2560), WithMaxPrecision(2)) returns "2.5 KB".
func FileSize(n php.PhpNumber, opts ...Option) string {
	return (Locale{}).FileSize(n, opts...)
}

// Abbreviate renders a magnitude as Number::abbreviate.
// For example, Abbreviate(format.Int(1200), WithPrecision(1)) returns "1.2K".
func Abbreviate(n php.PhpNumber, opts ...Option) string {
	return (Locale{}).Abbreviate(n, opts...)
}

// ForHumans renders a magnitude as Number::forHumans.
// For example, ForHumans(format.Int(1200), WithPrecision(1)) returns "1.2 thousand".
func ForHumans(n php.PhpNumber, opts ...Option) string {
	return (Locale{}).ForHumans(n, opts...)
}

// Summarize renders a magnitude as Number::summarize, with abbreviated units by default.
// For example, Summarize(format.Int(1200), WithPrecision(1)) returns "1.2K".
func Summarize(n php.PhpNumber, opts ...Option) string {
	return (Locale{}).Summarize(n, opts...)
}

// DefaultLocale returns the built-in locale of Number::defaultLocale, "en".
func DefaultLocale() string { return "en" }

// DefaultCurrency returns the built-in currency of Number::defaultCurrency, "USD".
func DefaultCurrency() string { return "USD" }

var shortUnits = map[int]string{3: "K", 6: "M", 9: "B", 12: "T", 15: "Q"}
var longUnits = map[int]string{3: " thousand", 6: " million", 9: " billion", 12: " trillion", 15: " quadrillion"}

// FileSize is the locale-scoped Number::fileSize. For example, a French locale
// renders FileSize(format.Int(2560), WithPrecision(1)) as "2,5 KB".
func (l Locale) FileSize(n php.PhpNumber, opts ...Option) string {
	units := [...]string{" B", " KB", " MB", " GB", " TB", " PB", " EB", " ZB", " YB"}
	i := 0
	if finite(n.Float64()) {
		for i < len(units)-1 && math.Abs(n.Float64())/1024 > 0.9 {
			n = divide(n, 1024)
			i++
		}
	}
	return l.patterns().decimal.render(n, fixedDefault(collect(opts)), 0, "") + units[i]
}

// Abbreviate is the locale-scoped Number::abbreviate. For example, a French
// locale renders Abbreviate(format.Int(1250), WithMaxPrecision(2)) as "1,25K".
func (l Locale) Abbreviate(n php.PhpNumber, opts ...Option) string {
	return l.summarize(n, collect(opts), shortUnits)
}

// ForHumans is the locale-scoped Number::forHumans. For example, a French locale
// renders ForHumans(format.Int(1250), WithPrecision(2)) as "1,25 thousand".
func (l Locale) ForHumans(n php.PhpNumber, opts ...Option) string {
	o := collect(opts)
	if o.abbreviate {
		return l.summarize(n, o, shortUnits)
	}
	return l.summarize(n, o, longUnits)
}

// Summarize is the locale-scoped Number::summarize. For example, a French locale
// renders Summarize(format.Int(1250), WithMaxPrecision(2)) as "1,25K".
func (l Locale) Summarize(n php.PhpNumber, opts ...Option) string {
	o := collect(opts)
	units := o.units
	if len(units) == 0 {
		units = shortUnits
	}
	return l.summarize(n, o, units)
}

func (l Locale) summarize(n php.PhpNumber, o options, units map[int]string) string {
	style, precision := l.patterns().decimal, fixedDefault(o)
	render := func(n php.PhpNumber) string { return style.render(n, precision, 0, "") }
	f := n.Float64()
	if !finite(f) {
		return render(n)
	}
	zero := "0"
	if o.exact != nil && *o.exact > 0 {
		zero = render(php.Int(0))
	}
	if f == 0 {
		return zero
	}
	magnitude := absolute(n)
	quadrillions := 0
	for magnitude.Float64() >= 1e15 {
		magnitude = divide(magnitude, 1e15)
		quadrillions++
	}
	exponent := max(0, int(math.Floor(math.Log10(magnitude.Float64())))/3*3)
	// Rounding in log10 can place a number immediately below 1e15 in the 15 bucket.
	scaled := divide(magnitude, int64(math.Pow10(exponent)))
	body := render(scaled)
	if _, exists := units[exponent+3]; exists {
		if parsed, ok := l.ParseFloat(body); ok && parsed >= 1000 {
			exponent += 3
			body = render(divide(scaled, 1000))
		}
	}
	out := strings.Trim(body+units[exponent], " \t\r\n\x00\x0b")
	if quadrillions > 0 {
		last := math.MinInt
		for e := range units {
			last = max(last, e)
		}
		out += strings.Repeat(units[last], quadrillions)
	}
	if f < 0 && out != zero {
		out = "-" + out
	}
	return out
}

func finite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }

func divide(n php.PhpNumber, d int64) php.PhpNumber {
	if n.IsInt() && n.Int64()%d == 0 {
		return php.Int(n.Int64() / d)
	}
	return php.Float(n.Float64() / float64(d))
}

func unsignedAbs(n int64) uint64 {
	if n < 0 {
		return uint64(-n)
	}
	return uint64(n)
}

func absolute(n php.PhpNumber) php.PhpNumber {
	if n.IsInt() {
		return php.Uint64(unsignedAbs(n.Int64()))
	}
	return php.Float(math.Abs(n.Float64()))
}
