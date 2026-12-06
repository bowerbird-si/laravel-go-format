package str

import (
	"math"
	"strconv"
	"strings"

	format "github.com/bowerbird-si/laravel-go-format"
)

// Stringable is the immutable fluent string returned by Str::of, for example Of("x").
type Stringable string

// Of implements Str::of. For example, Of(" hello ").Trim().Upper().String() returns "HELLO".
func Of(s string) Stringable { return Stringable(s) }

// String implements Stringable::toString on a Str::of result, for example Of("a").String().
func (s Stringable) String() string { return string(s) }

// ToString implements Stringable::toString on a Str::of result, for example Of("a").ToString().
func (s Stringable) ToString() string { return string(s) }
func phpText(x any) string {
	switch v := x.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "1"
		}
		return ""
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		if math.IsInf(v, 1) {
			return "INF"
		}
		if math.IsInf(v, -1) {
			return "-INF"
		}
		if math.IsNaN(v) {
			return "NAN"
		}
		return strings.ToUpper(strconv.FormatFloat(v, 'g', 14, 64))
	case Stringable:
		return v.String()
	case format.PhpNumber:
		if v.IsInt() {
			return phpText(v.Int64())
		}
		return phpText(v.Float64())
	default:
		return "Array"
	}
}

// Append implements Stringable::append on a Str::of result, for example Of("a").Append("b").
func (s Stringable) Append(parts ...any) Stringable {
	var b strings.Builder
	b.WriteString(s.String())
	for _, part := range parts {
		b.WriteString(phpText(part))
	}
	return Of(b.String())
}

// Prepend implements Stringable::prepend on a Str::of result, for example Of("b").Prepend("a").
func (s Stringable) Prepend(parts ...any) Stringable { return Of("").Append(parts...).Append(s) }

// NewLine implements Stringable::newLine on a Str::of result, for example Of("a").NewLine(2).
func (s Stringable) NewLine(count ...int) (Stringable, error) {
	lines, e := Repeat("\n", arg(count, 1))
	return Of(s.String() + lines), e
}

// When implements Stringable::when on a Str::of result, for example Of("a").When(true, Stringable.Upper).
func (s Stringable) When(condition bool, callback func(Stringable) Stringable, otherwise ...func(Stringable) Stringable) Stringable {
	if condition {
		return callback(s)
	}
	if len(otherwise) > 0 {
		return otherwise[0](s)
	}
	return s
}

// Unless implements Stringable::unless on a Str::of result, for example Of("a").Unless(false, Stringable.Upper).
func (s Stringable) Unless(condition bool, callback func(Stringable) Stringable, otherwise ...func(Stringable) Stringable) Stringable {
	return s.When(!condition, callback, otherwise...)
}

// Pipe implements Stringable::pipe on a Str::of result, for example Of("a").Pipe(Stringable.ToString).
func (s Stringable) Pipe(callback func(Stringable) string) string { return callback(s) }

// IsEmpty implements Stringable::isEmpty on a Str::of result, for example Of("").IsEmpty().
func (s Stringable) IsEmpty() bool { return s == "" }

// IsNotEmpty implements Stringable::isNotEmpty on a Str::of result, for example Of("a").IsNotEmpty().
func (s Stringable) IsNotEmpty() bool { return s != "" }

// Exactly implements Stringable::exactly on a Str::of result, for example Of("a").Exactly("a").
func (s Stringable) Exactly(other string) bool { return s.String() == other }

// ToBoolean implements Stringable::toBoolean on a Str::of result, for example Of(" YES ").ToBoolean().
func (s Stringable) ToBoolean() bool {
	switch lowerBytes(strings.Trim(s.String(), " \t\r\n\v")) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

// ToFloat implements Stringable::toFloat on a Str::of result, for example Of("12.5kg").ToFloat().
func (s Stringable) ToFloat() float64 {
	p, ok := format.NumericPrefix(s.String())
	if !ok {
		return 0
	}
	n, _ := strconv.ParseFloat(p, 64)
	return n
}

// ToInteger implements Stringable::toInteger on a Str::of result, for example Of("0xff").ToInteger(0).
func (s Stringable) ToInteger(base ...int) int64 {
	radix := arg(base, 10)
	text := s.String()
	if radix == 10 {
		p, ok := format.NumericPrefix(text)
		if !ok {
			return 0
		}
		if i, e := strconv.ParseInt(p, 10, 64); e == nil {
			return i
		}
		f, _ := strconv.ParseFloat(p, 64)
		if math.IsInf(f, 0) {
			return 0
		}
		if f >= -float64(math.MinInt64) {
			return math.MaxInt64
		}
		if f <= float64(math.MinInt64) {
			return math.MinInt64
		}
		return int64(f)
	}
	radix = int(int32(radix))
	text = strings.TrimLeftFunc(text, nativeSpace)
	negative := strings.HasPrefix(text, "-")
	if len(text) > 0 && (text[0] == '-' || text[0] == '+') {
		text = text[1:]
	}
	switch {
	case (radix == 0 || radix == 16) && len(text) >= 2 && text[0] == '0' && asciiLower(text[1]) == 'x':
		radix = 16
		text = text[2:]
	case (radix == 0 || radix == 2) && len(text) >= 2 && text[0] == '0' && asciiLower(text[1]) == 'b':
		radix = 2
		text = text[2:]
	case radix == 0 && strings.HasPrefix(text, "0"):
		radix = 8
	case radix == 0:
		radix = 10
	case radix < 2 || radix > 36:
		return 0
	}
	_, v, ok := format.RadixPrefix(text, uint64(radix))
	return format.SignedMagnitude(v, ok, negative)
}

// Explode implements Stringable::explode on a Str::of result, for example Of("a,b").Explode(",", 2).
func (s Stringable) Explode(separator string, limit ...int) ([]string, error) {
	if separator == "" {
		return nil, format.InvalidArgument("explode(): Argument #1 ($separator) must not be empty")
	}
	n := arg(limit, math.MaxInt)
	if n >= 0 {
		return strings.SplitN(s.String(), separator, max(1, n)), nil
	}
	parts := strings.Split(s.String(), separator)
	return parts[:max(0, len(parts)+n)], nil
}

// Split implements Stringable::split with a character count, for example Of("abc").Split(2).
func (s Stringable) Split(length int) ([]string, error) {
	if length <= 0 {
		return nil, format.InvalidArgument("split length must be positive")
	}
	out := []string{}
	start, n := 0, 0
	for i := range s {
		if n == length {
			out = append(out, string(s[start:i]))
			start = i
			n = 0
		}
		n++
	}
	if start < len(s) {
		out = append(out, string(s[start:]))
	}
	return out, nil
}

// FromBase64 implements Stringable::fromBase64 on a Str::of result, for example Of("aGk=").FromBase64().
func (s Stringable) FromBase64(strict ...bool) Stringable {
	v, _ := FromBase64(s.String(), strict...)
	return Of(v)
}

// Deduplicate implements Stringable::deduplicate on a Str::of result, for example Of("a  b").Deduplicate().
func (s Stringable) Deduplicate(p ...string) Stringable {
	v, _ := Deduplicate(s.String(), p...)
	return Of(v)
}

// Ucwords implements Stringable::ucwords on a Str::of result, for example Of("a b").Ucwords().
func (s Stringable) Ucwords(p ...string) Stringable { v, _ := Ucwords(s.String(), p...); return Of(v) }

// Plural implements Stringable::plural on a Str::of result, for example Of("city").Plural(format.Int(2), true).
func (s Stringable) Plural(n format.PhpNumber, prepend ...bool) Stringable {
	if arg(prepend, false) {
		return Of(Counted(s.String(), n))
	}
	return Of(Plural(s.String(), n))
}

// Scan implements Stringable::scan on a Str::of result, for example Of("42").Scan("%d").
func (s Stringable) Scan(pattern string) ([]any, error) { return scan(s.String(), pattern) }

// After implements Stringable::after on a Str::of result, for example Of("a").After("x").
func (s Stringable) After(needle string) Stringable { return Of(After(s.String(), needle)) }

// AfterLast implements Stringable::afterLast on a Str::of result, for example Of("a").AfterLast("x").
func (s Stringable) AfterLast(needle string) Stringable { return Of(AfterLast(s.String(), needle)) }

// Before implements Stringable::before on a Str::of result, for example Of("a").Before("x").
func (s Stringable) Before(needle string) Stringable { return Of(Before(s.String(), needle)) }

// BeforeLast implements Stringable::beforeLast on a Str::of result, for example Of("a").BeforeLast("x").
func (s Stringable) BeforeLast(needle string) Stringable { return Of(BeforeLast(s.String(), needle)) }

// Between implements Stringable::between on a Str::of result, for example Of("a").Between("x", "x").
func (s Stringable) Between(from, to string) Stringable { return Of(Between(s.String(), from, to)) }

// BetweenFirst implements Stringable::betweenFirst on a Str::of result, for example Of("a").BetweenFirst("x", "x").
func (s Stringable) BetweenFirst(from, to string) Stringable {
	return Of(BetweenFirst(s.String(), from, to))
}

// ASCII implements Stringable::ascii on a Str::of result, for example Of("a").ASCII().
func (s Stringable) ASCII(language ...string) Stringable { return Of(ASCII(s.String(), language...)) }

// Apa implements Stringable::apa on a Str::of result, for example Of("a").Apa().
func (s Stringable) Apa() Stringable { return Of(Apa(s.String())) }

// Camel implements Stringable::camel on a Str::of result, for example Of("a").Camel().
func (s Stringable) Camel() Stringable { return Of(Camel(s.String())) }

// ChopEnd implements Stringable::chopEnd on a Str::of result, for example Of("a").ChopEnd().
func (s Stringable) ChopEnd(needles ...string) Stringable { return Of(ChopEnd(s.String(), needles...)) }

// ChopStart implements Stringable::chopStart on a Str::of result, for example Of("a").ChopStart().
func (s Stringable) ChopStart(needles ...string) Stringable {
	return Of(ChopStart(s.String(), needles...))
}

// Counted implements Stringable::counted on a Str::of result, for example Of("a").Counted(format.Int(2)).
func (s Stringable) Counted(n format.PhpNumber) Stringable { return Of(Counted(s.String(), n)) }

// Finish implements Stringable::finish on a Str::of result, for example Of("a").Finish("x").
func (s Stringable) Finish(cap string) Stringable { return Of(Finish(s.String(), cap)) }

// Headline implements Stringable::headline on a Str::of result, for example Of("a").Headline().
func (s Stringable) Headline() Stringable { return Of(Headline(s.String())) }

// Initials implements Stringable::initials on a Str::of result, for example Of("a").Initials().
func (s Stringable) Initials(capitalize ...bool) Stringable {
	return Of(Initials(s.String(), capitalize...))
}

// Kebab implements Stringable::kebab on a Str::of result, for example Of("a").Kebab().
func (s Stringable) Kebab() Stringable { return Of(Kebab(s.String())) }

// Lcfirst implements Stringable::lcfirst on a Str::of result, for example Of("a").Lcfirst().
func (s Stringable) Lcfirst() Stringable { return Of(Lcfirst(s.String())) }

// Limit implements Stringable::limit on a Str::of result, for example Of("a").Limit(2).
func (s Stringable) Limit(width int, options ...LimitOptions) Stringable {
	return Of(Limit(s.String(), width, options...))
}

// Lower implements Stringable::lower on a Str::of result, for example Of("a").Lower().
func (s Stringable) Lower() Stringable { return Of(Lower(s.String())) }

// Ltrim implements Stringable::ltrim on a Str::of result, for example Of("a").Ltrim().
func (s Stringable) Ltrim(chars ...string) Stringable { return Of(Ltrim(s.String(), chars...)) }

// Numbers implements Stringable::numbers on a Str::of result, for example Of("a").Numbers().
func (s Stringable) Numbers() Stringable { return Of(Numbers(s.String())) }

// Pascal implements Stringable::pascal on a Str::of result, for example Of("a").Pascal().
func (s Stringable) Pascal(normalize ...bool) Stringable { return Of(Pascal(s.String(), normalize...)) }

// PluralPascal implements Stringable::pluralPascal on a Str::of result, for example Of("a").PluralPascal().
func (s Stringable) PluralPascal(n ...format.PhpNumber) Stringable {
	return Of(PluralPascal(s.String(), n...))
}

// PluralStudly implements Stringable::pluralStudly on a Str::of result, for example Of("a").PluralStudly().
func (s Stringable) PluralStudly(n ...format.PhpNumber) Stringable {
	return Of(PluralStudly(s.String(), n...))
}

// Remove implements Stringable::remove on a Str::of result, for example Of("a").Remove("x").
func (s Stringable) Remove(needle string, sensitive ...bool) Stringable {
	return Of(Remove(needle, s.String(), sensitive...))
}

// Replace implements Stringable::replace on a Str::of result, for example Of("a").Replace("x", "x").
func (s Stringable) Replace(needle, replacement string, sensitive ...bool) Stringable {
	return Of(Replace(needle, replacement, s.String(), sensitive...))
}

// ReplaceMany implements the list form of Stringable::replace on a Str::of result, for example Of("a").ReplaceMany([]string{"x"}, []string{"x"}).
func (s Stringable) ReplaceMany(needle, replacement []string, sensitive ...bool) Stringable {
	return Of(ReplaceMany(needle, replacement, s.String(), sensitive...))
}

// ReplaceEnd implements Stringable::replaceEnd on a Str::of result, for example Of("a").ReplaceEnd("x", "x").
func (s Stringable) ReplaceEnd(needle, replacement string) Stringable {
	return Of(ReplaceEnd(needle, replacement, s.String()))
}

// ReplaceFirst implements Stringable::replaceFirst on a Str::of result, for example Of("a").ReplaceFirst("x", "x").
func (s Stringable) ReplaceFirst(needle, replacement string) Stringable {
	return Of(ReplaceFirst(needle, replacement, s.String()))
}

// ReplaceLast implements Stringable::replaceLast on a Str::of result, for example Of("a").ReplaceLast("x", "x").
func (s Stringable) ReplaceLast(needle, replacement string) Stringable {
	return Of(ReplaceLast(needle, replacement, s.String()))
}

// ReplaceStart implements Stringable::replaceStart on a Str::of result, for example Of("a").ReplaceStart("x", "x").
func (s Stringable) ReplaceStart(needle, replacement string) Stringable {
	return Of(ReplaceStart(needle, replacement, s.String()))
}

// Reverse implements Stringable::reverse on a Str::of result, for example Of("a").Reverse().
func (s Stringable) Reverse() Stringable { return Of(Reverse(s.String())) }

// Rtrim implements Stringable::rtrim on a Str::of result, for example Of("a").Rtrim().
func (s Stringable) Rtrim(chars ...string) Stringable { return Of(Rtrim(s.String(), chars...)) }

// Singular implements Stringable::singular on a Str::of result, for example Of("a").Singular().
func (s Stringable) Singular() Stringable { return Of(Singular(s.String())) }

// Slug implements Stringable::slug on a Str::of result, for example Of("a").Slug().
func (s Stringable) Slug(options ...SlugOptions) Stringable { return Of(Slug(s.String(), options...)) }

// Snake implements Stringable::snake on a Str::of result, for example Of("a").Snake().
func (s Stringable) Snake(delimiter ...string) Stringable { return Of(Snake(s.String(), delimiter...)) }

// Squish implements Stringable::squish on a Str::of result, for example Of("a").Squish().
func (s Stringable) Squish() Stringable { return Of(Squish(s.String())) }

// Start implements Stringable::start on a Str::of result, for example Of("a").Start("x").
func (s Stringable) Start(prefix string) Stringable { return Of(Start(s.String(), prefix)) }

// StripTags implements Stringable::stripTags on a Str::of result, for example Of("a").StripTags().
func (s Stringable) StripTags(allowed ...string) Stringable {
	return Of(StripTags(s.String(), allowed...))
}

// Studly implements Stringable::studly on a Str::of result, for example Of("a").Studly().
func (s Stringable) Studly(normalize ...bool) Stringable { return Of(Studly(s.String(), normalize...)) }

// Substr implements Stringable::substr on a Str::of result, for example Of("a").Substr(2).
func (s Stringable) Substr(offset int, length ...int) Stringable {
	return Of(Substr(s.String(), offset, length...))
}

// SubstrReplace implements Stringable::substrReplace on a Str::of result, for example Of("a").SubstrReplace("x", 2).
func (s Stringable) SubstrReplace(replacement string, offset int, length ...int) Stringable {
	return Of(SubstrReplace(s.String(), replacement, offset, length...))
}

// Swap implements Stringable::swap on a Str::of result, for example Of("a").Swap(map[string]string{"a": "x"}).
func (s Stringable) Swap(pairs map[string]string) Stringable { return Of(Swap(pairs, s.String())) }

// Take implements Stringable::take on a Str::of result, for example Of("a").Take(2).
func (s Stringable) Take(n int) Stringable { return Of(Take(s.String(), n)) }

// Title implements Stringable::title on a Str::of result, for example Of("a").Title().
func (s Stringable) Title() Stringable { return Of(Title(s.String())) }

// ToBase64 implements Stringable::toBase64 on a Str::of result, for example Of("a").ToBase64().
func (s Stringable) ToBase64() Stringable { return Of(ToBase64(s.String())) }

// Transliterate implements Stringable::transliterate on a Str::of result, for example Of("a").Transliterate().
func (s Stringable) Transliterate(unknown ...*string) Stringable {
	return Of(Transliterate(s.String(), unknown...))
}

// Trim implements Stringable::trim on a Str::of result, for example Of("a").Trim().
func (s Stringable) Trim(chars ...string) Stringable { return Of(Trim(s.String(), chars...)) }

// Ucfirst implements Stringable::ucfirst on a Str::of result, for example Of("a").Ucfirst().
func (s Stringable) Ucfirst() Stringable { return Of(Ucfirst(s.String())) }

// Unwrap implements Stringable::unwrap on a Str::of result, for example Of("a").Unwrap("x").
func (s Stringable) Unwrap(before string, after ...string) Stringable {
	return Of(Unwrap(s.String(), before, after...))
}

// Upper implements Stringable::upper on a Str::of result, for example Of("a").Upper().
func (s Stringable) Upper() Stringable { return Of(Upper(s.String())) }

// Words implements Stringable::words on a Str::of result, for example Of("a").Words(2).
func (s Stringable) Words(n int, end ...string) Stringable { return Of(Words(s.String(), n, end...)) }

// Wrap implements Stringable::wrap on a Str::of result, for example Of("a").Wrap("x").
func (s Stringable) Wrap(before string, after ...string) Stringable {
	return Of(Wrap(s.String(), before, after...))
}

// Markdown implements Stringable::markdown on a Str::of result, for example Of("a").Markdown().
func (s Stringable) Markdown(options ...MarkdownOptions) Stringable {
	return Of(Markdown(s.String(), options...))
}

// InlineMarkdown implements Stringable::inlineMarkdown on a Str::of result, for example Of("a").InlineMarkdown().
func (s Stringable) InlineMarkdown(options ...MarkdownOptions) Stringable {
	return Of(InlineMarkdown(s.String(), options...))
}

// ConvertCase implements Stringable::convertCase on a Str::of result, for example Of("a").ConvertCase().
func (s Stringable) ConvertCase(mode ...int) (Stringable, error) {
	v, err := ConvertCase(s.String(), mode...)
	return Of(v), err
}

// Mask implements Stringable::mask on a Str::of result, for example Of("a").Mask("x", 2).
func (s Stringable) Mask(character string, index int, length ...int) (Stringable, error) {
	v, err := Mask(s.String(), character, index, length...)
	return Of(v), err
}

// PadBoth implements Stringable::padBoth on a Str::of result, for example Of("a").PadBoth(2).
func (s Stringable) PadBoth(length int, padding ...string) (Stringable, error) {
	v, err := PadBoth(s.String(), length, padding...)
	return Of(v), err
}

// PadLeft implements Stringable::padLeft on a Str::of result, for example Of("a").PadLeft(2).
func (s Stringable) PadLeft(length int, padding ...string) (Stringable, error) {
	v, err := PadLeft(s.String(), length, padding...)
	return Of(v), err
}

// PadRight implements Stringable::padRight on a Str::of result, for example Of("a").PadRight(2).
func (s Stringable) PadRight(length int, padding ...string) (Stringable, error) {
	v, err := PadRight(s.String(), length, padding...)
	return Of(v), err
}

// Repeat implements Stringable::repeat on a Str::of result, for example Of("a").Repeat(2).
func (s Stringable) Repeat(times int) (Stringable, error) {
	v, err := Repeat(s.String(), times)
	return Of(v), err
}

// ReplaceArray implements Stringable::replaceArray on a Str::of result, for example Of("a").ReplaceArray("x", nil).
func (s Stringable) ReplaceArray(search string, replacements []*string) (Stringable, error) {
	v, err := ReplaceArray(search, replacements, s.String())
	return Of(v), err
}

// ReplaceMatches implements Stringable::replaceMatches on a Str::of result, for example Of("a").ReplaceMatches("/a/", "x").
func (s Stringable) ReplaceMatches(pattern, replacement string, limit ...int) (Stringable, error) {
	v, err := ReplaceMatches(pattern, replacement, s.String(), limit...)
	return Of(v), err
}

// WordWrap implements Stringable::wordWrap on a Str::of result, for example Of("a").WordWrap().
func (s Stringable) WordWrap(options ...WordWrapOptions) (Stringable, error) {
	v, err := WordWrap(s.String(), options...)
	return Of(v), err
}

// Contains implements Stringable::contains on a Str::of result, for example Of("a").Contains("x").
func (s Stringable) Contains(needle string, ignoreCase ...bool) bool {
	return Contains(s.String(), needle, ignoreCase...)
}

// ContainsAny implements the list form of Stringable::contains on a Str::of result, for example Of("a").ContainsAny([]string{"x"}).
func (s Stringable) ContainsAny(needles []string, ignoreCase ...bool) bool {
	return ContainsAny(s.String(), needles, ignoreCase...)
}

// ContainsAll implements Stringable::containsAll on a Str::of result, for example Of("a").ContainsAll([]string{"x"}).
func (s Stringable) ContainsAll(needles []string, ignoreCase ...bool) bool {
	return ContainsAll(s.String(), needles, ignoreCase...)
}

// DoesntContain implements Stringable::doesntContain on a Str::of result, for example Of("a").DoesntContain("x").
func (s Stringable) DoesntContain(needle string, ignoreCase ...bool) bool {
	return DoesntContain(s.String(), needle, ignoreCase...)
}

// StartsWith implements Stringable::startsWith on a Str::of result, for example Of("a").StartsWith().
func (s Stringable) StartsWith(needles ...string) bool { return StartsWith(s.String(), needles...) }

// EndsWith implements Stringable::endsWith on a Str::of result, for example Of("a").EndsWith().
func (s Stringable) EndsWith(needles ...string) bool { return EndsWith(s.String(), needles...) }

// DoesntStartWith implements Stringable::doesntStartWith on a Str::of result, for example Of("a").DoesntStartWith().
func (s Stringable) DoesntStartWith(needles ...string) bool {
	return DoesntStartWith(s.String(), needles...)
}

// DoesntEndWith implements Stringable::doesntEndWith on a Str::of result, for example Of("a").DoesntEndWith().
func (s Stringable) DoesntEndWith(needles ...string) bool {
	return DoesntEndWith(s.String(), needles...)
}

// Is implements Stringable::is on a Str::of result, for example Of("a").Is("x").
func (s Stringable) Is(pattern string, ignoreCase ...bool) bool {
	return Is(pattern, s.String(), ignoreCase...)
}

// IsASCII implements Stringable::isAscii on a Str::of result, for example Of("a").IsASCII().
func (s Stringable) IsASCII() bool { return IsASCII(s.String()) }

// IsJSON implements Stringable::isJson on a Str::of result, for example Of("a").IsJSON().
func (s Stringable) IsJSON() bool { return IsJSON(s.String()) }

// IsURL implements Stringable::isUrl on a Str::of result, for example Of("a").IsURL().
func (s Stringable) IsURL(protocols ...string) bool { return IsURL(s.String(), protocols...) }

// IsUUID implements Stringable::isUuid on a Str::of result, for example Of("a").IsUUID().
func (s Stringable) IsUUID(version ...any) bool { return IsUUID(s.String(), version...) }

// IsULID implements Stringable::isUlid on a Str::of result, for example Of("a").IsULID().
func (s Stringable) IsULID() bool { return IsULID(s.String()) }

// Length implements Stringable::length on a Str::of result, for example Of("a").Length().
func (s Stringable) Length() int { return Length(s.String()) }

// Ucsplit implements Stringable::ucsplit on a Str::of result, for example Of("a").Ucsplit().
func (s Stringable) Ucsplit() []string { return Ucsplit(s.String()) }

// WordCount implements Stringable::wordCount on a Str::of result, for example Of("a").WordCount().
func (s Stringable) WordCount(characters ...string) int { return WordCount(s.String(), characters...) }

// CharAt implements Stringable::charAt on a Str::of result, for example Of("a").CharAt(2).
func (s Stringable) CharAt(i int) (string, bool) { return CharAt(s.String(), i) }

// Excerpt implements Stringable::excerpt on a Str::of result, for example Of("a").Excerpt("x").
func (s Stringable) Excerpt(phrase string, opts ...ExcerptOptions) (string, bool) {
	return Excerpt(s.String(), phrase, opts...)
}

// ParseCallback implements Stringable::parseCallback on a Str::of result, for example Of("a").ParseCallback().
func (s Stringable) ParseCallback(defaults ...*string) (string, *string) {
	return ParseCallback(s.String(), defaults...)
}

// Match implements Stringable::match on a Str::of result, for example Of("a").Match("/a/").
func (s Stringable) Match(pattern string) (Stringable, error) {
	v, e := Match(pattern, s.String())
	return Of(v), e
}

// MatchAll implements Stringable::matchAll on a Str::of result, for example Of("a").MatchAll("/a/").
func (s Stringable) MatchAll(pattern string) ([]string, error) { return MatchAll(pattern, s.String()) }

// IsMatch implements Stringable::isMatch. For example, Of("abc").IsMatch("/b/") returns true, nil.
func (s Stringable) IsMatch(pattern string) (bool, error) { return IsMatch(pattern, s.String()) }

// Test implements Stringable::test on a Str::of result, for example Of("a").Test("/a/").
func (s Stringable) Test(pattern string) (bool, error) { return Test(pattern, s.String()) }

// Position implements Stringable::position on a Str::of result, for example Of("a").Position("x").
func (s Stringable) Position(needle string, offset ...int) (int, bool, error) {
	return Position(s.String(), needle, offset...)
}

// SubstrCount implements Stringable::substrCount on a Str::of result, for example Of("a").SubstrCount("x").
func (s Stringable) SubstrCount(needle string, rangeArgs ...int) (int, error) {
	return SubstrCount(s.String(), needle, rangeArgs...)
}

// SplitRegex implements the regex form of Stringable::split on a Str::of result, for example Of("a,b").SplitRegex("/,/", 2, 0).
func (s Stringable) SplitRegex(pattern string, limit, flags int) ([]SplitPart, error) {
	return SplitRegex(pattern, s.String(), limit, flags)
}
