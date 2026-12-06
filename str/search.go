package str

import (
	_ "embed"
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/dlclark/regexp2"
)

// After implements Str::after. For example, After("a:b:c", ":") returns "b:c".
func After(s, needle string) string {
	if i := strings.Index(s, needle); needle != "" && i >= 0 {
		return s[i+len(needle):]
	}
	return s
}

// AfterLast implements Str::afterLast. For example, AfterLast("a:b:c", ":") returns "c".
func AfterLast(s, needle string) string {
	if i := strings.LastIndex(s, needle); needle != "" && i >= 0 {
		return s[i+len(needle):]
	}
	return s
}

// Before implements Str::before. For example, Before("a:b:c", ":") returns "a".
func Before(s, needle string) string {
	if i := strings.Index(s, needle); needle != "" && i >= 0 {
		return s[:i]
	}
	return s
}

// BeforeLast implements Str::beforeLast. For example, BeforeLast("a:b:c", ":") returns "a:b".
func BeforeLast(s, needle string) string {
	if i := strings.LastIndex(s, needle); i >= 0 {
		return s[:i]
	}
	return s
}

// Between implements Str::between. For example, Between("a[b][c]d", "[", "]") returns "b][c".
func Between(s, from, to string) string {
	if from == "" || to == "" {
		return s
	}
	return BeforeLast(After(s, from), to)
}

// BetweenFirst implements Str::betweenFirst. For example, BetweenFirst("a[b][c]d", "[", "]") returns "b".
func BetweenFirst(s, from, to string) string {
	if from == "" || to == "" {
		return s
	}
	return Before(After(s, from), to)
}

// ChopStart implements Str::chopStart. For example, ChopStart("//path", "/") returns "/path".
func ChopStart(s string, needles ...string) string {
	for _, n := range needles {
		if n != "" && strings.HasPrefix(s, n) {
			return s[len(n):]
		}
	}
	return s
}

// ChopEnd implements Str::chopEnd. For example, ChopEnd("file.txt", ".txt") returns "file".
func ChopEnd(s string, needles ...string) string {
	for _, n := range needles {
		if n != "" && strings.HasSuffix(s, n) {
			return s[:len(s)-len(n)]
		}
	}
	return s
}

// Contains implements Str::contains. For example, Contains("blue-green", "green") is true.
func Contains(s, needle string, ignoreCase ...bool) bool {
	if arg(ignoreCase, false) {
		s, needle = Lower(s), Lower(needle)
	}
	return needle != "" && strings.Contains(s, needle)
}

// ContainsAny implements Str::contains with multiple needles. For example, ContainsAny("abc", []string{"x", "b"}) is true.
func ContainsAny(s string, needles []string, ignoreCase ...bool) bool {
	if arg(ignoreCase, false) {
		s = Lower(s)
		for _, n := range needles {
			if Contains(s, Lower(n)) {
				return true
			}
		}
		return false
	}
	for _, n := range needles {
		if Contains(s, n) {
			return true
		}
	}
	return false
}

// ContainsAll implements Str::containsAll. For example, ContainsAll("abc", []string{"a", "c"}) is true.
func ContainsAll(s string, needles []string, ignoreCase ...bool) bool {
	if len(needles) == 0 {
		return false
	}
	fold := arg(ignoreCase, false)
	if fold {
		s = Lower(s)
	}
	for _, n := range needles {
		if fold {
			n = Lower(n)
		}
		if !Contains(s, n) {
			return false
		}
	}
	return true
}

// StartsWith implements Str::startsWith. For example, StartsWith("file.txt", "file") is true.
func StartsWith(s string, needles ...string) bool {
	for _, n := range needles {
		if n != "" && strings.HasPrefix(s, n) {
			return true
		}
	}
	return false
}

// EndsWith implements Str::endsWith. For example, EndsWith("file.txt", ".txt") is true.
func EndsWith(s string, needles ...string) bool {
	for _, n := range needles {
		if n != "" && strings.HasSuffix(s, n) {
			return true
		}
	}
	return false
}

// DoesntContain implements Str::doesntContain. For example, DoesntContain("abc", "x") is true.
func DoesntContain(s, needle string, ignoreCase ...bool) bool {
	return !Contains(s, needle, ignoreCase...)
}

// DoesntStartWith implements Str::doesntStartWith. For example, DoesntStartWith("abc", "x") is true.
func DoesntStartWith(s string, needles ...string) bool { return !StartsWith(s, needles...) }

// DoesntEndWith implements Str::doesntEndWith. For example, DoesntEndWith("abc", "x") is true.
func DoesntEndWith(s string, needles ...string) bool { return !EndsWith(s, needles...) }

// Start implements Str::start. For example, Start("//path", "/") returns "/path".
func Start(s, prefix string) string {
	if prefix == "" {
		return s
	}
	for strings.HasPrefix(s, prefix) {
		s = s[len(prefix):]
	}
	return prefix + s
}
func removeSuffixRun(s, cap string) string {
	for strings.HasSuffix(s, cap) {
		s = s[:len(s)-len(cap)]
	}
	return s
}

// Finish implements Str::finish. For example, Finish("path//", "/") returns "path/".
func Finish(s, cap string) string {
	if cap == "" {
		return s
	}
	body := removeSuffixRun(s, cap)
	if (len(s)-len(body))/len(cap) < 2 {
		return body + cap
	}
	if line, ok := strings.CutSuffix(s, "\n"); ok {
		lb := removeSuffixRun(line, cap)
		if len(lb) < len(body) && len(lb) < len(line) {
			return lb + "\n" + cap
		}
	}
	return body + cap
}

// Wrap implements Str::wrap. For example, Wrap("x", "[", "]") returns "[x]".
func Wrap(s, before string, after ...string) string { return before + s + arg(after, before) }

// Unwrap implements Str::unwrap. For example, Unwrap("[x]", "[", "]") returns "x".
func Unwrap(s, before string, after ...string) string {
	return ChopEnd(ChopStart(s, before), arg(after, before))
}

// Length implements Str::length in UTF-8. For example, Length("🙂a") returns 2.
func Length(s string) int { return utf8.RuneCountInString(s) }
func signedOffset(offset, size int) (int, bool) {
	if offset < 0 {
		offset += size
	}
	return offset, offset >= 0 && offset <= size
}
func clampedOffset(offset, size int) int {
	if offset < 0 {
		offset += size
	}
	return min(max(0, offset), size)
}
func sliceEnd(start, size int, length []int) int {
	if len(length) == 0 {
		return size
	}
	n := length[0]
	if n < 0 {
		return max(start, clampedOffset(n, size))
	}
	return start + min(n, size-start)
}
func byteIndex(s string, n int) int {
	for i := range s {
		if n == 0 {
			return i
		}
		n--
	}
	return len(s)
}

// Substr implements Str::substr in UTF-8. For example, Substr("a🙂z", 1, -1) returns "🙂".
func Substr(s string, start int, length ...int) string {
	size := Length(s)
	start = clampedOffset(start, size)
	end := sliceEnd(start, size, length)
	return s[byteIndex(s, start):byteIndex(s, end)]
}

// CharAt implements Str::charAt. For example, CharAt("éx", -2) returns "é", true.
func CharAt(s string, i int) (string, bool) {
	j, ok := signedOffset(i, Length(s))
	if !ok {
		return "", false
	}
	part := Substr(s, j, 1)
	return part, part != ""
}

// Take implements Str::take. For example, Take("a🙂z", -2) returns "🙂z".
func Take(s string, n int) string {
	if n < 0 {
		return Substr(s, n)
	}
	return Substr(s, 0, n)
}

// Position implements Str::position in UTF-8. For example, Position("éa", "a") returns 1, true, nil.
func Position(s, needle string, offset ...int) (int, bool, error) {
	start, ok := signedOffset(arg(offset, 0), Length(s))
	if !ok {
		return 0, false, format.InvalidArgument("mb_strpos(): Argument #3 ($offset) must be contained in argument #1 ($haystack)")
	}
	tail := s[byteIndex(s, start):]
	i := strings.Index(tail, needle)
	if i < 0 {
		return 0, false, nil
	}
	return start + Length(tail[:i]), true, nil
}

// SubstrCount implements Str::substrCount with optional byte offset and length.
// For example, SubstrCount("aaaaa", "aa") returns 2, nil.
func SubstrCount(s, needle string, rangeArgs ...int) (int, error) {
	if needle == "" {
		return 0, format.InvalidArgument("substr_count(): Argument #2 ($needle) must not be empty")
	}
	start, ok := signedOffset(arg(rangeArgs, 0), len(s))
	if !ok {
		return 0, format.InvalidArgument("substr_count(): Argument #3 ($offset) must be contained in argument #1 ($haystack)")
	}
	var length []int
	if len(rangeArgs) > 1 {
		length = rangeArgs[1:]
		n := length[0]
		if n > len(s)-start || n < start-len(s) {
			return 0, format.InvalidArgument("substr_count(): Argument #4 ($length) must be contained in argument #1 ($haystack)")
		}
	}
	return strings.Count(s[start:sliceEnd(start, len(s), length)], needle), nil
}

// SubstrReplace implements Str::substrReplace. For example, SubstrReplace("a🙂z", "_", 1, 1) returns "a_z".
func SubstrReplace(s, replacement string, offset int, length ...int) string {
	prefix := Substr(s, 0, offset)
	if len(length) == 0 {
		return prefix + replacement
	}
	return prefix + replacement + Substr(Substr(s, offset), length[0])
}

// Is implements Str::is. For example, Is("docs/*", "docs/setup") is true.
func Is(pattern, s string, ignoreCase ...bool) bool { return PHP84.Is(pattern, s, ignoreCase...) }

// Is implements Str::is for v. For example, PHP84PCRE16.Is("Ᲊ*", "ᲊ", true) returns true.
func (v Runtime) Is(pattern, s string, ignoreCase ...bool) bool {
	if pattern == "*" || pattern == s {
		return true
	}
	if arg(ignoreCase, false) {
		if v.Lower(pattern) == v.Lower(s) {
			return true
		}
		pattern, s = v.foldPCRE(pattern), v.foldPCRE(s)
	}
	if !utf8.ValidString(pattern) || !utf8.ValidString(s) {
		return false
	}
	re, err := regexp.Compile("(?s)^" + strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*") + `\z`)
	return err == nil && re.MatchString(s)
}

// IsAny implements Str::is with multiple patterns. For example, IsAny([]string{"api/*","docs/*"}, "docs/start") is true.
func IsAny(patterns []string, s string, ignoreCase ...bool) bool {
	for _, p := range patterns {
		if Is(p, s, ignoreCase...) {
			return true
		}
	}
	return false
}

// IsASCII implements Str::isAscii. For example, IsASCII("hi\n") is true.
func IsASCII(s string) bool {
	return onlyBytes(s, func(b byte) bool {
		return printable(rune(b)) || b == '\n' || b == '\r' || b == '\t' || b == 0x10 || b == 0x13
	})
}

// IsJSON implements Str::isJson. For example, IsJSON(`{"x":1}`) is true.
func IsJSON(s string) bool {
	if !utf8.ValidString(s) || !json.Valid([]byte(s)) {
		return false
	}
	depth := 0
	quoted := false
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			quoted = !quoted
		case '\\':
			if quoted {
				i++
				if s[i] == 'u' {
					n, _ := strconv.ParseUint(s[i+1:i+5], 16, 16)
					i += 4
					if n >= 0xd800 && n <= 0xdbff {
						if len(s) < i+7 || s[i+1:i+3] != `\u` {
							return false
						}
						v, _ := strconv.ParseUint(s[i+3:i+7], 16, 16)
						if v < 0xdc00 || v > 0xdfff {
							return false
						}
						i += 6
					} else if n >= 0xdc00 && n <= 0xdfff {
						return false
					}
				}
			}
		case '{', '[':
			if !quoted {
				depth++
				if depth > 511 {
					return false
				}
			}
		case '}', ']':
			if !quoted {
				depth--
			}
		}
	}
	return true
}

//go:embed url_pattern.txt
var urlPattern string

//go:embed url_protocols.txt
var urlProtocols string

func urlRegex(protocols string) *regexp2.Regexp {
	escaped := false
	for i := 0; i < len(protocols); i++ {
		c := protocols[i]
		if escaped {
			escaped = false
			continue
		}
		if c == '~' {
			return nil
		}
		escaped = c == '\\'
	}
	if escaped {
		return nil
	}
	pattern := strings.ReplaceAll(After(urlPattern, "\n"), "LARAVEL_PROTOCOLS", protocols)
	pattern = strings.ReplaceAll(pattern, `\pL`, `\p{L}`)
	pattern = strings.ReplaceAll(pattern, `\pN`, `\p{N}`)
	pattern = strings.ReplaceAll(pattern, `\pS`, `\p{S}`)
	pattern = strings.ReplaceAll(pattern, `\pM`, `\p{M}`)
	pattern = strings.NewReplacer(`\_`, "_", `\~`, "~", "++", "+").Replace(pattern)
	re, _ := newRegex(pattern, regexp2.IgnoreCase|regexp2.IgnorePatternWhitespace)
	return re
}

var defaultURL = urlRegex(strings.TrimSpace(After(urlProtocols, "\n")))

// IsURL implements Str::isUrl. For example, IsURL("https://例子.中国/パス") is true.
func IsURL(s string, protocols ...string) bool { return PHP84.IsURL(s, protocols...) }

// IsURL implements Str::isUrl for v. For example, PHP84PCRE16.IsURL("https://Ᲊ.example") is true.
func (v Runtime) IsURL(s string, protocols ...string) bool {
	for _, r := range After(s, "://") {
		if !v.pcreAssigned(r) {
			return false
		}
	}
	re := defaultURL
	if len(protocols) > 0 {
		re = urlRegex(strings.Join(protocols, "|"))
	}
	if re == nil {
		return false
	}
	ok, _ := re.MatchString(s)
	return ok
}

// IsUUID implements Str::isUuid. A supplied version may be an integer or "nil" or "max".
// For example, IsUUID("00000000-0000-0000-0000-000000000000", "nil") is true.
func IsUUID(s string, version ...any) bool {
	v := arg(version, nil)
	if v == nil {
		if len(s) != 36 {
			return false
		}
		for i := 0; i < len(s); i++ {
			switch i {
			case 8, 13, 18, 23:
				if s[i] != '-' {
					return false
				}
			default:
				if !hexByte(s[i]) {
					return false
				}
			}
		}
		return true
	}
	s = strings.NewReplacer("urn:", "", "uuid:", "", "{", "", "}", "", "-", "").Replace(lowerBytes(s))
	if len(s) != 32 || !onlyBytes(s, hexByte) {
		return false
	}
	switch n := v.(type) {
	case string:
		if n == "nil" {
			return s == strings.Repeat("0", 32)
		}
		if n == "max" {
			return s == strings.Repeat("f", 32)
		}
		return false
	case int:
		if n == 0 {
			return s == strings.Repeat("0", 32)
		}
		return n >= 1 && n <= 8 && s[12] == byte('0'+n) && strings.ContainsRune("89ab", rune(s[16]))
	default:
		return false
	}
}

const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// IsULID implements Str::isUlid. For example, IsULID("01ARZ3NDEKTSV4RRFFQ69G5FAV") is true.
func IsULID(s string) bool {
	return len(s) == 26 && s[0] >= '0' && s[0] <= '7' && onlyBytes(s, func(b byte) bool { return strings.IndexByte(crockford, asciiUpper(b)) >= 0 })
}

// ParseCallback implements Str::parseCallback. For example, ParseCallback("Controller@show") splits the class and method.
func ParseCallback(s string, defaults ...*string) (string, *string) {
	i := strings.IndexByte(s, '@')
	if strings.Contains(s, "@anonymous\x00") {
		i = strings.LastIndexByte(s, '@')
		if i >= 0 && !strings.Contains(s[:i], "@") {
			i = -1
		}
	}
	if i < 0 {
		return s, arg(defaults, nil)
	}
	v := s[i+1:]
	return s[:i], &v
}

// ExcerptOptions configures Str::excerpt. For example, ExcerptOptions{Radius: format.Int(8), Omission: "…"} limits each side to eight scalars.
type ExcerptOptions struct {
	// Radius is the Str::excerpt radius, for example format.Int(8).
	Radius format.PhpNumber
	// Omission is the Str::excerpt omission marker, for example "…".
	Omission string
}

// Excerpt implements Str::excerpt. For example, Excerpt("A CAFÉ in town", "café") finds "A CAFÉ in town".
func Excerpt(s, phrase string, opts ...ExcerptOptions) (string, bool) {
	return PHP84.Excerpt(s, phrase, opts...)
}

// Excerpt implements Str::excerpt for v. For example, PHP84PCRE16.Excerpt("before ᲊ after", "Ᲊ") succeeds.
func (v Runtime) Excerpt(s, phrase string, opts ...ExcerptOptions) (string, bool) {
	if !utf8.ValidString(s) || !utf8.ValidString(phrase) {
		return "", false
	}
	opt := arg(opts, ExcerptOptions{format.Int(100), "..."})
	folded, p := v.foldPCRE(s), v.foldPCRE(phrase)
	// The fold table maps one scalar to one scalar, so positions map directly.
	// PCRE dollar also permits one trailing LF, which is not part of the match.
	base := strings.TrimSuffix(s, "\n")
	folded = strings.TrimSuffix(folded, "\n")
	pattern, err := regexp.Compile(`^(.*?)(` + regexp.QuoteMeta(p) + `)(.*)\z`)
	if err != nil {
		return "", false
	}
	m := pattern.FindStringSubmatchIndex(folded)
	if m == nil {
		return "", false
	}
	bounds := func(i int) int { return byteIndex(base, Length(folded[:i])) }
	left := strings.TrimLeft(base[:bounds(m[3])], phpTrimSet)
	middle := base[bounds(m[4]):bounds(m[5])]
	right := strings.TrimRight(base[bounds(m[6]):], phpTrimSet)
	leftN := Length(left)
	var radius, start int
	if opt.Radius.IsInt() {
		radius = int(opt.Radius.Int64())
		start = leftN
		if radius >= 0 {
			start = max(0, leftN-radius)
		}
	} else {
		n := opt.Radius.Float64()
		if math.IsNaN(n) || n < float64(math.MinInt) || n >= -float64(math.MinInt) {
			return "", false
		}
		radius = int(n)
		start = leftN
		if n > 0 {
			start = int(max(0, float64(leftN)-n))
		}
	}
	l, r := Ltrim(Substr(left, start, radius)), Rtrim(Substr(right, 0, radius))
	if l != left {
		l = opt.Omission + l
	}
	if r != right {
		r += opt.Omission
	}
	return l + middle + r, true
}
