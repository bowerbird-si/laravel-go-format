package php

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
)

// Nl2br implements PHP nl2br(), e.g. Nl2br("a\nb") inserts an XHTML line break.
func Nl2br(s string) string { return Nl2brWith(s, true) }

// Nl2brWith implements PHP nl2br() with an explicit XHTML flag.
func Nl2brWith(s string, xhtml bool) string {
	tag := "<br>"
	if xhtml {
		tag = "<br />"
	}
	var out strings.Builder
	for {
		i := strings.IndexAny(s, "\n\r")
		if i < 0 {
			break
		}
		end := i + 1
		if end < len(s) && (s[end] == '\n' || s[end] == '\r') && s[i] != s[end] {
			end++
		}
		out.WriteString(s[:i])
		out.WriteString(tag)
		out.WriteString(s[i:end])
		s = s[end:]
	}
	out.WriteString(s)
	return out.String()
}

// Pad is a PHP STR_PAD_* mode, e.g. PadBoth.
type Pad int64

const (
	// PadLeft is PHP STR_PAD_LEFT, which prepends the pattern.
	PadLeft Pad = iota
	// PadRight is PHP STR_PAD_RIGHT, which appends the pattern.
	PadRight
	// PadBoth is PHP STR_PAD_BOTH, with odd extra units on the right.
	PadBoth
)

// PadFromPHP checks PHP STR_PAD_* constants, e.g. 1 maps to PadRight.
func PadFromPHP(n int64) (Pad, bool) { return Pad(n), n >= 0 && n <= 2 }

// StrPad implements PHP str_pad() with space padding on the right.
func StrPad(s string, length int64) ([]byte, error) { return StrPadWith(s, length, " ", PadRight) }

// StrPadWith implements PHP str_pad() with a pattern and byte-based padding.
func StrPadWith(s string, length int64, pattern string, mode Pad) ([]byte, error) {
	return StrPadWithLimits(s, length, pattern, mode, format.DefaultLimits())
}

// StrPadWithLimits implements PHP str_pad() with a ceiling on output bytes.
func StrPadWithLimits(s string, length int64, pattern string, mode Pad, limits Limits) ([]byte, error) {
	out, e := padString(s, length, pattern, mode, false, limits)
	if e != nil {
		return nil, e
	}
	return []byte(out), nil
}

// MbStrPad implements PHP mb_str_pad() with spaces on the right and UTF-8 character counts.
func MbStrPad(s string, length int64) (string, error) { return MbStrPadWith(s, length, " ", PadRight) }

// MbStrPadWith implements PHP mb_str_pad() with a pattern, e.g. MbStrPadWith("x", 3, "猫", PadBoth).
func MbStrPadWith(s string, length int64, pattern string, mode Pad) (string, error) {
	return MbStrPadWithLimits(s, length, pattern, mode, format.DefaultLimits())
}

// MbStrPadWithLimits implements PHP mb_str_pad() with a byte ceiling on its UTF-8 output.
func MbStrPadWithLimits(s string, length int64, pattern string, mode Pad, limits Limits) (string, error) {
	return padString(s, length, pattern, mode, true, limits)
}

func padString(s string, length int64, pattern string, mode Pad, mb bool, l Limits) (string, error) {
	n, p, name := len(s), len(pattern), "str_pad"
	if mb {
		n, p, name = MbStrlen(s), MbStrlen(pattern), "mb_str_pad"
	}
	if length <= int64(n) {
		if e := l.CheckOutput(len(s)); e != nil {
			return "", e
		}
		return s, nil
	}
	if p == 0 {
		return "", format.InvalidArgument(name + "(): Argument #3 ($pad_string) must not be empty")
	}
	if _, ok := PadFromPHP(int64(mode)); !ok {
		return "", format.InvalidArgument(name + "(): Argument #4 ($pad_type) must be STR_PAD_LEFT, STR_PAD_RIGHT, or STR_PAD_BOTH")
	}
	extra := length - int64(n)
	if extra > int64(l.MaxOutputBytes) {
		return "", format.NewError(format.KindLimitExceeded, "formatting output byte limit exceeded")
	}
	left := 0
	count := int(extra)
	if mode == PadLeft {
		left = count
	} else if mode == PadBoth {
		left = count / 2
	}
	right := count - left
	budget := l.MaxOutputBytes
	if e := l.CheckOutput(len(s)); e != nil {
		return "", e
	}
	budget -= len(s)
	piece := func(n int) (int, string, error) {
		cycles, r := n/p, n%p
		if cycles > budget/len(pattern) {
			return 0, "", format.NewError(format.KindLimitExceeded, "formatting output byte limit exceeded")
		}
		budget -= cycles * len(pattern)
		var prefix string
		if mb {
			prefix = mbSlice(pattern, 0, []int64{int64(r)})
		} else {
			prefix = pattern[:r]
		}
		if len(prefix) > budget {
			return 0, "", format.NewError(format.KindLimitExceeded, "formatting output byte limit exceeded")
		}
		budget -= len(prefix)
		return cycles, prefix, nil
	}
	a, aa, e := piece(left)
	if e != nil {
		return "", e
	}
	b, bb, e := piece(right)
	if e != nil {
		return "", e
	}
	return strings.Repeat(pattern, a) + aa + s + strings.Repeat(pattern, b) + bb, nil
}

// Wordwrap implements PHP wordwrap() with a width of 75 and LF line breaks.
func Wordwrap(s string) ([]byte, error) { return WordwrapWith(s, 75, "\n", false) }

// WordwrapWith implements PHP wordwrap() with explicit byte width, break string and hard-cut flag.
func WordwrapWith(s string, width int64, lineBreak string, cut bool) ([]byte, error) {
	if s == "" {
		return []byte{}, nil
	}
	if lineBreak == "" {
		return nil, format.InvalidArgument("wordwrap(): Argument #3 ($break) must not be empty")
	}
	if cut && width == 0 {
		return nil, format.InvalidArgument("wordwrap(): Argument #4 ($cut_long_words) cannot be true when argument #2 ($width) is 0")
	}
	l := format.DefaultLimits()
	var out []byte
	emit := func(t string) error {
		if e := l.CheckGrowth(len(out), len(t)); e != nil {
			return e
		}
		out = append(out, t...)
		return nil
	}
	start, lastSpace := 0, 0
	for i := 0; i < len(s); {
		if strings.HasPrefix(s[i:], lineBreak) {
			i += len(lineBreak)
			if e := emit(s[start:i]); e != nil {
				return nil, e
			}
			start, lastSpace = i, i
			continue
		}
		at := int64(i-start) >= width
		if s[i] == ' ' {
			if at {
				if e := emit(s[start:i]); e != nil {
					return nil, e
				}
				if e := emit(lineBreak); e != nil {
					return nil, e
				}
				start = i + 1
			}
			lastSpace = i
		} else if at && (lastSpace > start || cut) {
			end, next := i, i
			if lastSpace > start {
				end, next = lastSpace, lastSpace+1
			}
			if e := emit(s[start:end]); e != nil {
				return nil, e
			}
			if e := emit(lineBreak); e != nil {
				return nil, e
			}
			start = next
		}
		i++
	}
	if e := emit(s[start:]); e != nil {
		return nil, e
	}
	return out, nil
}

const trimMask = " \t\n\r\v\x00"

func charMask(mask string) [256]bool {
	var m [256]bool
	for i := 0; i < len(mask); {
		if len(mask)-i >= 4 && mask[i+1:i+3] == ".." && mask[i] <= mask[i+3] {
			for b := int(mask[i]); b <= int(mask[i+3]); b++ {
				m[b] = true
			}
			i += 4
		} else {
			m[mask[i]] = true
			i++
		}
	}
	return m
}
func trimBytes(s, mask string, left, right bool) string {
	m := charMask(mask)
	if left {
		for len(s) > 0 && m[s[0]] {
			s = s[1:]
		}
	}
	if right {
		for len(s) > 0 && m[s[len(s)-1]] {
			s = s[:len(s)-1]
		}
	}
	return s
}

// Trim implements PHP trim(), whose default includes NUL but not form feed.
func Trim(s string) string { return trimBytes(s, trimMask, true, true) }

// Ltrim implements PHP ltrim(), removing leading bytes from the default PHP mask.
func Ltrim(s string) string { return trimBytes(s, trimMask, true, false) }

// Rtrim implements PHP rtrim(), removing trailing bytes from the default PHP mask.
func Rtrim(s string) string { return trimBytes(s, trimMask, false, true) }

// TrimWith implements PHP trim() with a byte mask, e.g. TrimWith("ab!c", "a..c").
func TrimWith(s, mask string) []byte { return []byte(trimBytes(s, mask, true, true)) }

// LtrimWith implements PHP ltrim() with a byte mask, e.g. "a..c".
func LtrimWith(s, mask string) []byte { return []byte(trimBytes(s, mask, true, false)) }

// RtrimWith implements PHP rtrim() with a byte mask, e.g. "a..c".
func RtrimWith(s, mask string) []byte { return []byte(trimBytes(s, mask, false, true)) }

// StrRepeat implements PHP str_repeat(), e.g. StrRepeat("a", 3) gives "aaa".
func StrRepeat(s string, times int64) (string, error) {
	return StrRepeatWithLimits(s, times, format.DefaultLimits())
}

// StrRepeatWithLimits implements PHP str_repeat() subject to an output byte ceiling.
func StrRepeatWithLimits(s string, times int64, l Limits) (string, error) {
	if times < 0 {
		return "", format.InvalidArgument("str_repeat(): Argument #2 ($times) must be greater than or equal to 0")
	}
	if s == "" || times == 0 {
		return "", nil
	}
	if times > int64(l.MaxOutputBytes/len(s)) {
		return "", format.NewError(format.KindLimitExceeded, "formatting output byte limit exceeded")
	}
	return strings.Repeat(s, int(times)), nil
}

// Strrev implements PHP strrev() by reversing bytes, e.g. Strrev("abc") yields "cba".
func Strrev(s string) []byte {
	out := make([]byte, len(s))
	for i := range out {
		out[i] = s[len(s)-1-i]
	}
	return out
}

func sliceRange(size int, offset int64, length []int64) (int, int) {
	n := int64(size)
	if offset < 0 {
		offset = max(0, n+offset)
	} else {
		offset = min(n, offset)
	}
	end := n
	if len(length) > 0 {
		v := length[0]
		if v < 0 {
			end = max(offset, n+v)
		} else {
			end = offset + min(n-offset, v)
		}
	}
	return int(offset), int(end)
}

// Substr implements PHP substr(), including negative offsets and lengths and raw byte output.
func Substr(s string, start int64, length ...int64) []byte {
	a, b := sliceRange(len(s), start, length)
	return []byte(s[a:b])
}

// Strlen implements PHP strlen() including scalar string conversion, e.g. Strlen("é") gives 2.
func Strlen(x any) (int, error) {
	v := Value(x)
	if v.Array() != nil {
		return 0, format.NewError(format.KindTypeError, "strlen(): Argument #1 ($string) must be of type string, "+phpType(v)+" given")
	}
	return len(Strval(v)), nil
}

func mbSlice(s string, start int64, length []int64) string {
	a, b := sliceRange(MbStrlen(s), start, length)
	if a == b {
		return ""
	}
	begin, end, c := 0, len(s), 0
	for i := range s {
		if c == a {
			begin = i
		}
		if c == b {
			end = i
			break
		}
		c++
	}
	return s[begin:end]
}

// MbSubstr implements PHP mb_substr() in UTF-8, measuring offsets and lengths in code points.
func MbSubstr(s string, start int64, length ...int64) (string, error) {
	const detail = " must be between -9223372036854775807 and 9223372036854775807"
	if start == math.MinInt64 {
		return "", format.InvalidArgument("mb_substr(): Argument #2 ($start)" + detail)
	}
	if len(length) > 0 && length[0] == math.MinInt64 {
		return "", format.InvalidArgument("mb_substr(): Argument #3 ($length)" + detail)
	}
	return mbSlice(s, start, length), nil
}

// MbStrlen implements PHP mb_strlen() in UTF-8, e.g. MbStrlen("猫") gives 1.
func MbStrlen(s string) int { return utf8.RuneCountInString(s) }

func runeWidth(r rune, php85 bool) int {
	i := sort.Search(len(wideRanges), func(i int) bool { return wideRanges[i][1] >= r })
	if i < len(wideRanges) && wideRanges[i][0] <= r {
		return 2
	}
	if php85 {
		switch r {
		case 0x1f6d8, 0x1fa8a, 0x1fa8e, 0x1fac8, 0x1facd, 0x1faea, 0x1faef:
			return 2
		}
		if r >= 0x16ff2 && r <= 0x16ff6 || r >= 0x187f8 && r <= 0x187ff || r >= 0x18d09 && r <= 0x18d1e || r >= 0x18d80 && r <= 0x18df2 {
			return 2
		}
	}
	return 1
}
func mbWidth(s string, php85 bool) int {
	n := 0
	for _, r := range s {
		n += runeWidth(r, php85)
	}
	return n
}

// MbStrwidth implements PHP 8.4 mb_strwidth() in UTF-8, e.g. MbStrwidth("猫") gives 2.
func MbStrwidth(s string) int { return mbWidth(s, false) }

// MbStrwidthPHP85 implements PHP 8.5 mb_strwidth() using its additional wide characters.
func MbStrwidthPHP85(s string) int { return mbWidth(s, true) }

// WidthPrefix returns the longest prefix fitting the PHP mb_strwidth() column budget.
func WidthPrefix(s string, width int) string { return widthPrefix(s, width, false) }
func widthPrefix(s string, width int, php85 bool) string {
	for i, r := range s {
		width -= runeWidth(r, php85)
		if width < 0 {
			return s[:i]
		}
	}
	return s
}

// MbStrimwidth implements PHP 8.4 mb_strimwidth(), e.g. MbStrimwidth("猫犬x", 0, 3, "!").
func MbStrimwidth(s string, start, width int64, marker string) (string, error) {
	return trimWidth(s, start, width, marker, false)
}

// MbStrimwidthPHP85 implements PHP 8.5 mb_strimwidth() with its newer width table.
func MbStrimwidthPHP85(s string, start, width int64, marker string) (string, error) {
	return trimWidth(s, start, width, marker, true)
}
func trimWidth(s string, start, width int64, marker string, php85 bool) (string, error) {
	n := int64(MbStrlen(s))
	if start < 0 {
		start += n
	}
	if start < 0 || start > n {
		return "", format.InvalidArgument("mb_strimwidth(): Argument #2 ($start) is out of range")
	}
	tail := mbSlice(s, start, nil)
	m := int64(mbWidth(tail, php85))
	if width < 0 {
		width += m
	}
	if width < 0 {
		return "", format.InvalidArgument("mb_strimwidth(): Argument #3 ($width) is out of range")
	}
	if m <= width {
		return tail, nil
	}
	return widthPrefix(tail, max(0, int(width)-mbWidth(marker, php85)), php85) + marker, nil
}

// MbStrSplit implements PHP mb_str_split() in UTF-8, with a default chunk length of one code point.
func MbStrSplit(s string, length ...int64) ([]string, error) {
	chunk := int64(1)
	if len(length) > 0 {
		chunk = length[0]
	}
	if chunk <= 0 {
		return nil, format.InvalidArgument("mb_str_split(): Argument #2 ($length) must be greater than 0")
	}
	if chunk > math.MaxInt32/2 {
		return nil, format.InvalidArgument("mb_str_split(): Argument #2 ($length) is too large")
	}
	out := []string{}
	start, n := 0, int64(0)
	for i := range s {
		if n != 0 && n%chunk == 0 {
			out = append(out, s[start:i])
			start = i
		}
		n++
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out, nil
}

// StrWordCount implements PHP str_word_count() in the C locale, optionally adding a byte mask.
func StrWordCount(s string, characters ...string) int {
	var m [256]bool
	if len(characters) > 0 {
		m = charMask(characters[0])
	}
	if len(s) > 0 && (s[0] == '\'' || s[0] == '-') && !m[s[0]] {
		s = s[1:]
	}
	if len(s) > 0 && s[len(s)-1] == '-' && !m['-'] {
		s = s[:len(s)-1]
	}
	count := 0
	in := false
	for i := 0; i < len(s); i++ {
		b := s[i]
		word := isAlpha(b) || b == '\'' || b == '-' || m[b]
		if word && !in {
			count++
		}
		in = word
	}
	return count
}
func isAlpha(b byte) bool { b = asciiLower(b); return b >= 'a' && b <= 'z' }
func isAlnum(b byte) bool { return isAlpha(b) || b >= '0' && b <= '9' }

func phpType(v PhpValue) string {
	switch v.Kind() {
	case KindBool:
		if Boolval(v) {
			return "true"
		}
		return "false"
	case KindInt:
		return "int"
	case KindFloat:
		return "float"
	case KindString:
		return "string"
	case KindArray:
		return "array"
	case KindObject:
		return "stdClass"
	default:
		return "null"
	}
}

// Implode implements PHP implode(), e.g. Implode(",", []int{1,2}) gives "1,2".
func Implode(separator string, parts any) (string, error) {
	v := Value(parts)
	if v.Kind() == KindNull {
		return "", format.NewError(format.KindTypeError, "implode(): If argument #1 ($separator) is of type string, argument #2 ($array) must be of type array, null given")
	}
	if v.Kind() != KindArray {
		return "", format.NewError(format.KindTypeError, fmt.Sprintf("implode(): Argument #2 ($array) must be of type ?array, %s given", phpType(v)))
	}
	var out strings.Builder
	l := format.DefaultLimits()
	for i, e := range v.Array().entries {
		if i != 0 {
			if err := l.CheckGrowth(out.Len(), len(separator)); err != nil {
				return "", err
			}
			out.WriteString(separator)
		}
		s := Strval(e.Value)
		if err := l.CheckGrowth(out.Len(), len(s)); err != nil {
			return "", err
		}
		out.WriteString(s)
	}
	return out.String(), nil
}

// Explode implements PHP explode(), e.g. Explode(",", "a,b,c", -1) yields ["a","b"].
func Explode(separator, s string, limit ...int64) ([]string, error) {
	if separator == "" {
		return nil, format.InvalidArgument("explode(): Argument #1 ($separator) must not be empty")
	}
	n := int64(math.MaxInt)
	if len(limit) > 0 {
		n = limit[0]
	}
	if n < 0 {
		p := strings.Split(s, separator)
		return p[:max(0, int64(len(p))+n)], nil
	}
	return strings.SplitN(s, separator, int(max(1, min(n, int64(math.MaxInt))))), nil
}
