// Package str implements Illuminate Support's Str and Stringable helpers.
package str

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
)

func arg[T any](args []T, fallback T) T {
	if len(args) > 0 {
		return args[0]
	}
	return fallback
}
func inRanges(r rune, ranges [][2]rune) bool {
	i, _ := slices.BinarySearchFunc(ranges, r, func(p [2]rune, r rune) int {
		if p[1] < r {
			return -1
		}
		if p[0] > r {
			return 1
		}
		return 0
	})
	return i < len(ranges) && ranges[i][0] <= r
}
func mapped(r rune, table map[rune]string) string {
	if s, ok := table[r]; ok {
		return s
	}
	return string(r)
}
func caseMap(s string, table map[rune]string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		b.WriteString(mapped(r, table))
	}
	return b.String()
}
func cased(r rune) bool     { return inRanges(r, caseCased) }
func ignorable(r rune) bool { return inRanges(r, caseCaseIgnorable) }
func (v Runtime) finalSigma(rs []rune, i int) bool {
	found := false
	for j := i - 1; j >= 0 && i-j <= 64; j-- {
		if i-j == 64 || !v.isIgnorable(rs[j]) {
			found = v.isCased(rs[j])
			break
		}
	}
	if !found {
		return false
	}
	for j := i + 1; j < len(rs); j++ {
		if !v.isIgnorable(rs[j]) || (j-i-1 >= 63-i%64 && v.isCased(rs[j])) {
			return !v.isCased(rs[j])
		}
	}
	return true
}
func (v Runtime) lowerTitle(s string, title bool) string {
	var b strings.Builder
	b.Grow(len(s))
	prev := false
	rs := []rune(s)
	for i, r := range rs {
		switch {
		case title && !prev:
			b.WriteString(v.caseTitle(r))
		case r == 'Σ' && v.finalSigma(rs, i):
			b.WriteRune('ς')
		default:
			b.WriteString(v.caseLower(r))
		}
		if title && !v.isIgnorable(r) {
			prev = v.isCased(r)
		}
	}
	return b.String()
}

// Lower implements Str::lower. For example, Lower("ΟΣ") returns "ος".
func Lower(s string) string { return PHP84.Lower(s) }

// Upper implements Str::upper. For example, Upper("Straße") returns "STRASSE".
func Upper(s string) string { return PHP84.Upper(s) }

// Title implements Str::title. For example, Title("ONE TWO") returns "One Two".
func Title(s string) string { return PHP84.Title(s) }

// Ucfirst implements Str::ucfirst. For example, Ucfirst("élan") returns "Élan".
func Ucfirst(s string) string { return PHP84.Ucfirst(s) }

// Lcfirst implements Str::lcfirst. For example, Lcfirst("Hello") returns "hello".
func Lcfirst(s string) string { return PHP84.Lcfirst(s) }

// Ucsplit implements Str::ucsplit. For example, Ucsplit("aBCd") returns ["a", "B", "Cd"].
func Ucsplit(s string) []string { return PHP84.Ucsplit(s) }

// Ucsplit implements Str::ucsplit for v. For example, PHP84PCRE16.Ucsplit("abᲉ") returns ["ab", "Ᲊ"].
func (v Runtime) Ucsplit(s string) []string {
	out := []string{}
	start := 0
	for i, r := range s {
		if i > 0 && v.upperLetter(r) {
			out = append(out, s[start:i])
			start = i
		}
	}
	if s != "" {
		out = append(out, s[start:])
	}
	return out
}
func regexSpace(r rune) bool  { return unicode.IsSpace(r) || r == '\u180e' }
func nativeSpace(r rune) bool { return r == ' ' || r >= '\t' && r <= '\r' }

// Headline implements Str::headline. For example, Headline("blueGreen") returns "Blue Green".
func Headline(s string) string { return PHP84.Headline(s) }

// Headline implements Str::headline for v. For example, PHP84PCRE16.Headline("abᲉ") returns "Ab Ᲊ".
func (v Runtime) Headline(s string) string {
	parts := strings.FieldsFunc(s, regexSpace)
	if len(parts) == 1 {
		parts = v.Ucsplit(parts[0])
	}
	out := []string{}
	for _, p := range parts {
		for _, w := range strings.FieldsFunc(v.Title(p), func(r rune) bool { return r == '-' || r == '_' || r == ' ' }) {
			if w != "0" {
				out = append(out, w)
			}
		}
	}
	return strings.Join(out, " ")
}
func asciiLower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + 32
	}
	return b
}
func asciiUpper(b byte) byte {
	if b >= 'a' && b <= 'z' {
		return b - 32
	}
	return b
}
func lowerBytes(s string) string {
	b := []byte(s)
	for i, c := range b {
		b[i] = asciiLower(c)
	}
	return string(b)
}
func upperBytes(s string) string {
	b := []byte(s)
	for i, c := range b {
		b[i] = asciiUpper(c)
	}
	return string(b)
}
func onlyBytes(s string, keep func(byte) bool) bool {
	for i := 0; i < len(s); i++ {
		if !keep(s[i]) {
			return false
		}
	}
	return true
}
func upperByte(b byte) bool { return b >= 'A' && b <= 'Z' }
func lowerByte(b byte) bool { return b >= 'a' && b <= 'z' }
func alphaByte(b byte) bool { return lowerByte(b) || upperByte(b) }
func digitByte(b byte) bool { return b >= '0' && b <= '9' }
func alnumByte(b byte) bool { return alphaByte(b) || digitByte(b) }
func hexByte(b byte) bool   { return digitByte(b) || asciiLower(b) >= 'a' && asciiLower(b) <= 'f' }

// Snake implements Str::snake. For example, Snake("blueGreen") returns "blue_green".
func Snake(s string, delimiters ...string) string {
	if onlyBytes(s, lowerByte) {
		return s
	}
	var b strings.Builder
	boundary := true
	for _, r := range s {
		if !regexSpace(r) {
			if boundary && r < 128 {
				r = rune(asciiUpper(byte(r)))
			}
			b.WriteRune(r)
		}
		boundary = nativeSpace(r)
	}
	words := b.String()
	b.Reset()
	delim := "$1" + arg(delimiters, "_")
	for i := 0; i < len(words); {
		_, width := utf8.DecodeRuneInString(words[i:])
		next := i + width
		if next < len(words) && upperByte(words[next]) && words[i] != '\n' {
			g := words[i:next]
			b.WriteString(expandReplacement(delim, func(n int) string {
				if n <= 1 {
					return g
				}
				return ""
			}))
		} else {
			b.WriteString(words[i:next])
		}
		i = next
	}
	return Lower(b.String())
}

// Kebab implements Str::kebab. For example, Kebab("blueGreen") returns "blue-green".
func Kebab(s string) string { return Snake(s, "-") }

// Studly implements Str::studly. For example, Studly("blue_green") returns "BlueGreen".
func Studly(s string, normalize ...bool) string {
	var b strings.Builder
	for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == '-' || r == '_' || regexSpace(r) }) {
		if arg(normalize, false) && onlyBytes(p, upperByte) {
			p = Lower(p)
		}
		b.WriteString(Ucfirst(p))
	}
	return b.String()
}

// Pascal implements Str::pascal. For example, Pascal("blue_green") returns "BlueGreen".
func Pascal(s string, normalize ...bool) string { return Studly(s, normalize...) }

// Camel implements Str::camel. For example, Camel("blue_green") returns "blueGreen".
func Camel(s string) string { return Lcfirst(Studly(s)) }

// ConvertCase implements Str::convertCase with PHP's numeric MB_CASE modes.
// For example, ConvertCase("Straße") returns "strasse".
func ConvertCase(s string, mode ...int) (string, error) { return PHP84.ConvertCase(s, mode...) }

// ConvertCase implements Str::convertCase for v. For example, PHP85.ConvertCase("ꟓ", 0) returns "꟒", nil.
func (v Runtime) ConvertCase(s string, mode ...int) (string, error) {
	m := arg(mode, 3)
	switch m {
	case 0:
		return v.Upper(s), nil
	case 1:
		return v.Lower(s), nil
	case 2:
		return v.Title(s), nil
	case 3, 4, 5, 6, 7:
	default:
		return "", format.InvalidArgument(fmt.Sprintf("invalid MB_CASE mode %d", m))
	}
	var b strings.Builder
	prev := false
	for _, r := range s {
		var out string
		switch m {
		case 3:
			out = v.mbFoldRune(r, false)
		case 4:
			out = v.simpleCase(r, mbUpperSimple, unicode.ToUpper)
		case 5:
			out = v.simpleCase(r, mbLowerSimple, unicode.ToLower)
		case 6:
			keep, set := inRanges(r, mbTitleKeep), inRanges(r, mbTitleSet)
			if v.mb17() {
				keep, set = v.isIgnorable(r), v.isCased(r)
			}
			if prev {
				out = v.simpleCase(r, mbLowerSimple, unicode.ToLower)
			} else {
				out = v.simpleCase(r, mbTitleSimple, unicode.ToTitle)
			}
			if !keep {
				prev = set
			}
		case 7:
			out = v.mbFoldRune(r, true)
		}
		b.WriteString(out)
	}
	return b.String(), nil
}
func (v Runtime) simpleCase(r rune, table map[rune]string, f func(rune) rune) string {
	if c, ok := table[r]; ok {
		return c
	}
	if v.mb17() {
		return string(f(r))
	}
	return string(r)
}
func (v Runtime) mbFoldRune(r rune, simple bool) string {
	delta, table := unicode17FullFoldDelta, mbFold
	if simple {
		delta, table = unicode17SimpleFoldDelta, mbFoldSimple
	}
	if v.mb17() {
		if s, ok := delta[r]; ok {
			return s
		}
	}
	return mapped(r, table)
}

// Ucwords implements Str::ucwords. For example, Ucwords("one two") returns "One Two".
func Ucwords(s string, separators ...string) (string, bool) { return PHP84.Ucwords(s, separators...) }

// Ucwords implements Str::ucwords for v. For example, PHP84.Ucwords("ab cd") returns "Ab Cd", true.
func (v Runtime) Ucwords(s string, separators ...string) (string, bool) {
	sep := arg(separators, " \t\r\n\f\v")
	if sep == "" {
		return "", false
	}
	var b strings.Builder
	boundary := true
	for _, r := range s {
		if boundary && v.lowerLetter(r) {
			b.WriteString(v.caseUpper(r))
			boundary = false
		} else {
			b.WriteRune(r)
			boundary = strings.ContainsRune(sep, r)
		}
	}
	return b.String(), true
}

// Initials implements Str::initials. For example, Initials("blue green", true) returns "BG".
func Initials(s string, capitalize ...bool) string {
	var b strings.Builder
	for _, w := range strings.FieldsFunc(s, regexSpace) {
		r, _ := utf8.DecodeRuneInString(w)
		b.WriteRune(r)
	}
	if arg(capitalize, false) {
		return Upper(b.String())
	}
	return b.String()
}
func minorWord(s string) bool {
	switch s {
	case "and", "as", "but", "for", "if", "nor", "or", "so", "yet", "a", "an", "the", "at", "by", "in", "of", "off", "on", "per", "to", "up", "via", "et", "ou", "un", "une", "la", "le", "les", "de", "du", "des", "par", "à":
		return true
	}
	return false
}
func apaWord(s string, force bool) string {
	if s == "" || !force && minorWord(s) {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return mapped(r, caseUpper) + s[n:]
}

// Apa implements Str::apa. For example, Apa("the rise of AI") returns "The Rise of Ai".
func Apa(s string) string {
	if strings.Trim(s, phpTrimSet) == "" {
		return s
	}
	parts := strings.FieldsFunc(s, regexSpace)
	force := true
	for i, p := range parts {
		w := Lower(p)
		if strings.Contains(w, "-") {
			q := strings.Split(w, "-")
			for j, v := range q {
				q[j] = apaWord(v, false)
			}
			parts[i] = strings.Join(q, "-")
		} else {
			parts[i] = apaWord(w, force)
		}
		last, _ := utf8.DecodeLastRuneInString(parts[i])
		force = strings.ContainsRune(".!?:—,", last)
	}
	return strings.Join(parts, " ")
}

// FlushCache implements Str::flushCache. The Go helpers use immutable lookup
// tables and no transformation cache, so FlushCache() has no work to do.
func FlushCache() {}
