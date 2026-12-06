package str

import (
	"encoding/base64"
	"math"
	"strings"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
)

const phpTrimSet = " \t\r\n\v\x00"

func trimRune(r rune) bool {
	if regexSpace(r) {
		return true
	}
	switch r {
	case 0, 0xad, 0x34f, 0x61c, 0x115f, 0x1160, 0x17b4, 0x17b5, 0x2800, 0x3164, 0xfeff, 0xffa0, 0x1d159, 0xe0020:
		return true
	}
	return r >= 0x200b && r <= 0x200f || r >= 0x2060 && r <= 0x2065 || r >= 0x206a && r <= 0x206f || r >= 0x1d173 && r <= 0x1d17a
}
func byteMask(set string) [256]bool {
	var mask [256]bool
	for i := 0; i < len(set); i++ {
		if i+3 < len(set) && set[i+1:i+3] == ".." && set[i] <= set[i+3] {
			for a, z := int(set[i]), int(set[i+3]); a <= z; a++ {
				mask[a] = true
			}
			i += 3
		} else {
			mask[set[i]] = true
		}
	}
	return mask
}
func trimBytes(s string, m [256]bool, left, right bool) string {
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

// Trim implements Str::trim. For example, Trim(" \u200bhi ") returns "hi".
func Trim(s string, charlist ...string) string {
	if len(charlist) > 0 {
		return trimBytes(s, byteMask(charlist[0]), true, true)
	}
	return strings.TrimFunc(s, trimRune)
}

// Ltrim implements Str::ltrim. For example, Ltrim(" hi ") returns "hi ".
func Ltrim(s string, charlist ...string) string {
	if len(charlist) > 0 {
		return trimBytes(s, byteMask(charlist[0]), true, false)
	}
	return strings.TrimLeftFunc(s, trimRune)
}

// Rtrim implements Str::rtrim. For example, Rtrim(" hi ") returns " hi".
func Rtrim(s string, charlist ...string) string {
	if len(charlist) > 0 {
		return trimBytes(s, byteMask(charlist[0]), false, true)
	}
	return strings.TrimRightFunc(s, trimRune)
}

// Squish implements Str::squish. For example, Squish(" a \n b ") returns "a b".
func Squish(s string) string {
	return strings.Join(strings.FieldsFunc(Trim(s), func(r rune) bool { return regexSpace(r) || r == 0x3164 || r == 0x1160 }), " ")
}

// Numbers implements Str::numbers. For example, Numbers("a1b2") returns "12".
func Numbers(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}

// Reverse implements Str::reverse. For example, Reverse("a🙂") returns "🙂a".
func Reverse(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for len(s) > 0 {
		_, w := utf8.DecodeLastRuneInString(s)
		i := len(s) - w
		b.WriteString(s[i:])
		s = s[:i]
	}
	return b.String()
}

// Repeat implements Str::repeat. For example, Repeat("ab", 2) returns "abab", nil.
func Repeat(s string, times int) (string, error) {
	if times < 0 {
		return "", format.InvalidArgument("str_repeat(): Argument #2 ($times) must be greater than or equal to 0")
	}
	if len(s) > 0 && times > format.DefaultLimits().MaxOutputBytes/len(s) {
		return "", format.NewError(format.KindLimitExceeded, "repeated string is too large")
	}
	return strings.Repeat(s, times), nil
}

// Mask implements Str::mask. For example, Mask("abcde", "*", 1, 2) returns "a**de", nil.
func Mask(s, character string, index int, length ...int) (string, error) {
	if character == "" {
		return s, nil
	}
	const rangeMessage = " must be between -9223372036854775807 and 9223372036854775807"
	if int64(index) == math.MinInt64 {
		return "", format.InvalidArgument("mb_substr(): Argument #2 ($start)" + rangeMessage)
	}
	if len(length) > 0 && int64(length[0]) == math.MinInt64 {
		return "", format.InvalidArgument("mb_substr(): Argument #3 ($length)" + rangeMessage)
	}
	size := Length(s)
	start := clampedOffset(index, size)
	end := sliceEnd(start, size, length)
	if end <= start {
		return s, nil
	}
	_, n := utf8.DecodeRuneInString(character)
	masked, err := Repeat(character[:n], end-start)
	if err != nil {
		return "", err
	}
	return s[:byteIndex(s, start)] + masked + s[byteIndex(s, end):], nil
}
func pad(s string, n, l int, p string) (string, error) {
	if n <= 0 {
		return s, nil
	}
	if p == "" {
		return "", format.InvalidArgument("mb_str_pad(): Argument #3 ($pad_string) must not be empty")
	}
	size := Length(p)
	chunk := func(count int) (string, error) {
		a, e := Repeat(p, count/size)
		if e != nil {
			return "", e
		}
		return a + Substr(p, 0, count%size), nil
	}
	a, e := chunk(l)
	if e != nil {
		return "", e
	}
	z, e := chunk(n - l)
	if e != nil {
		return "", e
	}
	if e = format.DefaultLimits().CheckGrowth(len(s)+len(a), len(z)); e != nil {
		return "", e
	}
	return a + s + z, nil
}

// PadBoth implements Str::padBoth. For example, PadBoth("x", 4, ".") returns ".x..", nil.
func PadBoth(s string, width int, padding ...string) (string, error) {
	n := max(width, 0) - Length(s)
	return pad(s, n, n/2, arg(padding, " "))
}

// PadLeft implements Str::padLeft. For example, PadLeft("x", 3, ".") returns "..x", nil.
func PadLeft(s string, width int, padding ...string) (string, error) {
	n := max(width, 0) - Length(s)
	return pad(s, n, n, arg(padding, " "))
}

// PadRight implements Str::padRight. For example, PadRight("x", 3, ".") returns "x..", nil.
func PadRight(s string, width int, padding ...string) (string, error) {
	return pad(s, max(width, 0)-Length(s), 0, arg(padding, " "))
}
func expandReplacement(rep string, group func(int) string) string {
	var b strings.Builder
	streamReplacement(rep, group, func(fragment string) bool {
		b.WriteString(fragment)
		return true
	})
	return b.String()
}

// streamReplacement gives the caller a chance to check its remaining output
// budget before writing each literal span or capture.
func streamReplacement(rep string, group func(int) string, emit func(string) bool) bool {
	start := 0
	for i := 0; i+1 < len(rep); i++ {
		c := rep[i]
		if c != '$' && c != '\\' {
			continue
		}
		if c == '\\' && (rep[i+1] == '\\' || rep[i+1] == '$') {
			if !emit(rep[start:i]) || !emit(rep[i+1:i+2]) {
				return false
			}
			i++
			start = i + 1
			continue
		}
		j := i + 1
		braces := c == '$' && rep[j] == '{'
		if braces {
			j++
		}
		k, n := j, 0
		for k < len(rep) && k-j < 2 && digitByte(rep[k]) {
			n = n*10 + int(rep[k]-'0')
			k++
		}
		if k > j && (!braces || k < len(rep) && rep[k] == '}') {
			if !emit(rep[start:i]) || !emit(group(n)) {
				return false
			}
			if braces {
				k++
			}
			i, start = k-1, k
		}
	}
	return emit(rep[start:])
}

// Deduplicate implements Str::deduplicate. For example, Deduplicate("a    b") returns "a b", true.
func Deduplicate(s string, patterns ...string) (string, bool) {
	if patterns == nil {
		patterns = []string{" "}
	}
	ok := true
	for _, p := range patterns {
		if p == "" {
			s = ""
			ok = false
			continue
		}
		ok = true
		var b strings.Builder
		last, _ := utf8.DecodeLastRuneInString(p)
		suffix := string(last)
		for {
			i := strings.Index(s, p)
			if i < 0 {
				break
			}
			e := i + len(p)
			for strings.HasPrefix(s[e:], suffix) {
				e += len(suffix)
			}
			b.WriteString(s[:i])
			g := s[i:e]
			b.WriteString(expandReplacement(p, func(n int) string {
				if n == 0 {
					return g
				}
				return ""
			}))
			s = s[e:]
		}
		b.WriteString(s)
		s = b.String()
	}
	return s, ok
}

// Replace implements Str::replace. For example, Replace("a", "Z", "aba") returns "ZbZ".
func Replace(search, replacement, s string, caseSensitive ...bool) string {
	return PHP84.Replace(search, replacement, s, caseSensitive...)
}

// Replace implements Str::replace for v. For example, PHP84PCRE16.Replace("Ᲊ", "x", "ᲊ", false) returns "x".
func (v Runtime) Replace(search, replacement, s string, caseSensitive ...bool) string {
	if search == "" {
		return s
	}
	if arg(caseSensitive, true) {
		return strings.ReplaceAll(s, search, replacement)
	}
	folded, term := lowerBytes(s), lowerBytes(search)
	var offsets map[int]int
	if !IsASCII(search) {
		var b strings.Builder
		offsets = make(map[int]int)
		for i, r := range s {
			offsets[b.Len()] = i
			b.WriteString(v.pcreFold(r))
		}
		offsets[b.Len()] = len(s)
		folded, term = b.String(), v.foldPCRE(search)
	}
	var b strings.Builder
	prev, from := 0, 0
	for {
		i := strings.Index(folded[from:], term)
		if i < 0 {
			break
		}
		a, z := from+i, from+i+len(term)
		from = z
		if offsets != nil {
			a, z = offsets[a], offsets[z]
		}
		b.WriteString(s[prev:a])
		b.WriteString(replacement)
		prev = z
	}
	b.WriteString(s[prev:])
	return b.String()
}

// ReplaceMany implements Str::replace with search and replacement lists. For example,
// ReplaceMany([]string{"a", "b"}, []string{"b", "c"}, "aba") returns "ccc".
func ReplaceMany(search, replacement []string, s string, caseSensitive ...bool) string {
	for i, k := range search {
		v := ""
		if i < len(replacement) {
			v = replacement[i]
		}
		s = Replace(k, v, s, caseSensitive...)
	}
	return s
}

// ReplaceFirst implements Str::replaceFirst. For example, ReplaceFirst("a", "x", "aba") returns "xba".
func ReplaceFirst(search, replacement, s string) string {
	if search == "" {
		return s
	}
	return strings.Replace(s, search, replacement, 1)
}

// ReplaceLast implements Str::replaceLast. For example, ReplaceLast("aa", "Z", "aaa") returns "aZ".
func ReplaceLast(search, replacement, s string) string {
	if i := strings.LastIndex(s, search); search != "" && i >= 0 {
		return s[:i] + replacement + s[i+len(search):]
	}
	return s
}

// ReplaceStart implements Str::replaceStart. For example, ReplaceStart("/", ">", "//a") returns ">/a".
func ReplaceStart(search, replacement, s string) string {
	if search != "" && strings.HasPrefix(s, search) {
		return replacement + s[len(search):]
	}
	return s
}

// ReplaceEnd implements Str::replaceEnd. For example, ReplaceEnd(".txt", ".md", "a.txt") returns "a.md".
func ReplaceEnd(search, replacement, s string) string {
	if search != "" && strings.HasSuffix(s, search) {
		return s[:len(s)-len(search)] + replacement
	}
	return s
}

// ReplaceArray implements Str::replaceArray. For example, ReplaceArray("?", nil, "?") returns "?", nil.
func ReplaceArray(search string, replacement []*string, s string) (string, error) {
	if search == "" {
		return "", format.InvalidArgument("explode(): Argument #1 ($separator) must not be empty")
	}
	var b strings.Builder
	for i := 0; ; i++ {
		a, z, found := strings.Cut(s, search)
		b.WriteString(a)
		if !found {
			break
		}
		v := search
		if i < len(replacement) && replacement[i] != nil {
			v = *replacement[i]
		}
		b.WriteString(v)
		s = z
	}
	return b.String(), nil
}

// Remove implements Str::remove. For example, Remove("!", "hi!") returns "hi".
func Remove(search, s string, caseSensitive ...bool) string {
	return Replace(search, "", s, caseSensitive...)
}

// Swap implements Str::swap. For example, Swap(map[string]string{"a":"b","b":"c"}, "ab") returns "bc".
func Swap(pairs map[string]string, s string) string {
	var b strings.Builder
	for len(s) > 0 {
		best := 0
		value := ""
		for k, v := range pairs {
			if len(k) > best && strings.HasPrefix(s, k) {
				best, value = len(k), v
			}
		}
		if best == 0 {
			_, best = utf8.DecodeRuneInString(s)
			value = s[:best]
		}
		b.WriteString(value)
		s = s[best:]
	}
	return b.String()
}

// ToBase64 implements Str::toBase64. For example, ToBase64("é") returns "w6k=".
func ToBase64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

const base64Digits = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// FromBase64 implements Str::fromBase64. For example, FromBase64("w6k=") returns "é", true.
func FromBase64(s string, strict ...bool) (string, bool) {
	var b strings.Builder
	n, p := 0, 0
	pending := byte(0)
	check := arg(strict, false)
	for i := 0; i < len(s); i++ {
		c := s[i]
		d := strings.IndexByte(base64Digits, c)
		if d < 0 {
			switch c {
			case '=':
				p++
			case ' ', '\t', '\n', '\r':
			default:
				if check {
					return "", false
				}
			}
			continue
		}
		if check && p > 0 {
			return "", false
		}
		v := byte(d)
		switch n % 4 {
		case 0:
			pending = v << 2
		case 1:
			b.WriteByte(pending | v>>4)
			pending = v << 4
		case 2:
			b.WriteByte(pending | v>>2)
			pending = v << 6
		case 3:
			b.WriteByte(pending | v)
		}
		n++
	}
	if check && (n%4 == 1 || p > 0 && (p > 2 || (n+p)%4 != 0)) {
		return "", false
	}
	return b.String(), true
}

// WordCount implements Str::wordCount. For example, WordCount("don't stop") returns 2.
func WordCount(s string, characters ...string) int {
	m := byteMask(arg(characters, ""))
	if len(s) > 0 && (s[0] == '-' || s[0] == '\'') && !m[s[0]] {
		s = s[1:]
	}
	if !m['-'] {
		s = strings.TrimSuffix(s, "-")
	}
	count := 0
	inside := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		next := alphaByte(c) || c == '-' || c == '\'' || m[c]
		if next && !inside {
			count++
		}
		inside = next
	}
	return count
}

// WordWrapOptions configures Str::wordWrap. For example, WordWrapOptions{Width: 10, Break: "\n"} wraps at ten columns.
type WordWrapOptions struct {
	// Width is the Str::wordWrap width, for example 75.
	Width int
	// Break is the Str::wordWrap separator, for example "\n".
	Break string
	// CutLongWords is the Str::wordWrap flag for breaking long words, for example true.
	CutLongWords bool
}

func wrapASCII(s string, width int, existing string, cut bool, emit func(string, bool) error) error {
	start, space := 0, -1
	for i := 0; i < len(s); {
		if existing != "" && len(s)-i >= len(existing) && wordBreakAt(s[i:], existing) {
			i += len(existing)
			if err := emit(s[start:i], false); err != nil {
				return err
			}
			start = i
			space = -1
			continue
		}
		col := i - start
		if s[i] == ' ' {
			if col >= width {
				if err := emit(s[start:i], true); err != nil {
					return err
				}
				start = i + 1
				space = -1
			} else {
				space = i
			}
		} else if col >= width {
			if space > start {
				if err := emit(s[start:space], true); err != nil {
					return err
				}
				start = space + 1
				space = -1
			} else if cut {
				if err := emit(s[start:i], true); err != nil {
					return err
				}
				start = i
			}
		}
		i++
	}
	return emit(s[start:], false)
}
func wordBreakAt(s, br string) bool {
	for i := 0; i < len(br); i++ {
		if s[i] != br[i] {
			return false
		}
		if s[i] == 0 {
			return true
		}
	}
	return true
}

// WordWrap implements Str::wordWrap. For example, WordWrap("a b", WordWrapOptions{Width: 1, Break: "|"}) returns "a|b", nil.
func WordWrap(s string, options ...WordWrapOptions) (string, error) {
	if s == "" {
		return "", nil
	}
	o := arg(options, WordWrapOptions{75, "\n", false})
	if o.Break == "" {
		return "", format.InvalidArgument("wordwrap(): Argument #3 ($break) must not be empty")
	}
	if o.Width == 0 && o.CutLongWords {
		return "", format.InvalidArgument("wordwrap(): Argument #4 ($cut_long_words) cannot be true when argument #2 ($width) is 0")
	}
	var b strings.Builder
	lim := format.DefaultLimits()
	existing := o.Break
	text := s
	var originals []string
	restored := 0
	ascii := IsASCII(s)
	if !ascii {
		longest, run := 0, 0
		for i := 0; i < len(s); i++ {
			if s[i] == 0 {
				run++
				longest = max(longest, run)
			} else {
				run = 0
			}
		}
		existing = strings.Repeat("\x00", longest+1)
		var skeleton strings.Builder
		for i := 0; i < len(s); {
			r, w := utf8.DecodeRuneInString(s[i:])
			if r >= 128 || r == 0x1a {
				skeleton.WriteByte(0x1a)
				originals = append(originals, s[i:i+w])
			} else {
				skeleton.WriteByte(s[i])
			}
			i += w
		}
		text = skeleton.String()
	}
	var wrapped strings.Builder
	emit := func(chunk string, br bool) error {
		if err := lim.CheckGrowth(wrapped.Len(), len(chunk)); err != nil {
			return err
		}
		wrapped.WriteString(chunk)
		if br {
			token := o.Break
			if !ascii {
				token = existing
			}
			if err := lim.CheckGrowth(wrapped.Len(), len(token)); err != nil {
				return err
			}
			wrapped.WriteString(token)
		}
		return nil
	}
	err := wrapASCII(text, o.Width, existing, o.CutLongWords, emit)
	if err != nil {
		return "", err
	}
	if ascii {
		return wrapped.String(), nil
	}
	first := true
	for chunk := range strings.SplitSeq(wrapped.String(), existing) {
		if !first {
			if err := lim.CheckGrowth(b.Len(), len(o.Break)); err != nil {
				return "", err
			}
			b.WriteString(o.Break)
		}
		first = false
		for j := 0; j < len(chunk); j++ {
			val := chunk[j : j+1]
			if chunk[j] == 0x1a && restored < len(originals) {
				val = originals[restored]
				restored++
			}
			if err := lim.CheckGrowth(b.Len(), len(val)); err != nil {
				return "", err
			}
			b.WriteString(val)
		}
	}
	return b.String(), nil
}
