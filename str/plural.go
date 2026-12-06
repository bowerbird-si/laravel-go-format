package str

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
)

type uninflected struct {
	kind int
	word string
}

const exact = 0
const wordPrefix = 1
const lineSuffix = 2

type leadingByte struct {
	kind  int
	bytes string
}

const none = 0
const oneOf = 1
const except = 2

type inflectionPosition struct {
	kind   int
	suffix string
}

const anywhere = 0
const end = 1
const lineEnd = 2
const endUnless = 3
const endWithRepeated = 4

type inflectionPiece struct {
	start, end int
	text       string
}
type inflectionPath struct {
	at_start    bool
	leading     leadingByte
	literal     string
	replacement []inflectionPiece
}
type inflectionRule struct {
	position inflectionPosition
	paths    []inflectionPath
}

func (p inflectionPath) width() int {
	w := len(p.literal)
	if p.leading.kind != none {
		w++
	}
	return w
}
func (p inflectionPath) matches(s string, start int) bool {
	if start < 0 || start > len(s) || p.width() > len(s)-start || p.at_start && start != 0 {
		return false
	}
	m := s[start : start+p.width()]
	if p.leading.kind == none {
		return m == p.literal
	}
	found := strings.IndexByte(p.leading.bytes, m[0]) >= 0
	return m[1:] == p.literal && (p.leading.kind == oneOf) == found
}
func (r inflectionRule) find(s string, from int) (int, int, *inflectionPath) {
	if r.position.kind == anywhere {
		for i := from; i <= len(s); i++ {
			for j := range r.paths {
				p := &r.paths[j]
				if p.matches(s, i) {
					return i, i + p.width(), p
				}
			}
		}
		return 0, 0, nil
	}
	for stop := len(strings.TrimSuffix(s, "\n")); stop <= len(s); stop++ {
		candidate := s[:stop]
		switch r.position.kind {
		case lineEnd:
			if strings.Contains(candidate, "\n") {
				continue
			}
		case endUnless:
			if strings.HasSuffix(candidate, r.position.suffix) {
				continue
			}
		case endWithRepeated:
			candidate = removeSuffixRun(candidate, r.position.suffix)
		}
		best := len(s) + 1
		var path *inflectionPath
		for j := range r.paths {
			p := &r.paths[j]
			start := len(candidate) - p.width()
			if start >= from && start < best && p.matches(candidate, start) {
				best, path = start, p
			}
		}
		if path != nil {
			return best, stop, path
		}
	}
	return 0, 0, nil
}
func (r inflectionRule) replace(s, low string) (string, bool) {
	a, z, p := r.find(low, 0)
	if p == nil {
		return "", false
	}
	var b strings.Builder
	copied := 0
	for p != nil {
		b.WriteString(s[copied:a])
		for _, piece := range p.replacement {
			if piece.text != "" {
				b.WriteString(piece.text)
			} else {
				b.WriteString(s[a+piece.start : a+piece.end])
			}
		}
		copied = z
		next := z
		if a == z {
			next++
		}
		a, z, p = r.find(low, next)
	}
	b.WriteString(s[copied:])
	return b.String(), true
}
func capitalizeASCII(s string) string {
	if s == "" || !lowerByte(s[0]) {
		return s
	}
	return string(asciiUpper(s[0])) + s[1:]
}
func (v Runtime) inflectCase(s, original string) string {
	if v.Lower(original) != original {
		if v.Upper(original) == original {
			return upperBytes(s)
		}
		if !lowerByte(original[0]) {
			return capitalizeASCII(s)
		}
	}
	return s
}
func (v Runtime) inflect(s string, un []uninflected, ir [][2]string, rules []inflectionRule) string {
	if s == "" {
		return s
	}
	low := lowerBytes(s)
	line := strings.TrimSuffix(low, "\n")
	for _, u := range un {
		switch u.kind {
		case exact:
			if line == u.word {
				return s
			}
		case wordPrefix:
			if p, ok := strings.CutSuffix(line, u.word); ok && p != "" && onlyBytes(p, func(b byte) bool { return alnumByte(b) || b == '_' }) {
				return s
			}
		case lineSuffix:
			if strings.HasSuffix(line, u.word) && !strings.Contains(line, "\n") {
				return s
			}
		}
	}
	if result, ok := pairLookup(ir, low); ok {
		if upperByte(s[0]) {
			result = capitalizeASCII(result)
		}
		return v.inflectCase(result, s)
	}
	for _, r := range rules {
		if result, ok := r.replace(s, low); ok {
			return v.inflectCase(result, s)
		}
	}
	return s
}

// Plural implements Str::plural. For example, Plural("city") returns "cities".
func Plural(s string, count ...format.PhpNumber) string { return PHP84.Plural(s, count...) }

// Plural implements Str::plural for v. For example, PHP85.Plural("city") returns "cities".
func (v Runtime) Plural(s string, count ...format.PhpNumber) string {
	n := math.Abs(arg(count, format.Int(2)).Float64())
	line := strings.TrimSuffix(s, "\n")
	r, _ := utf8.DecodeLastRuneInString(line)
	if n >= 1 && n < 2 || strings.Contains(line, "\n") || !(r < 128 && alnumByte(byte(r)) || r >= 128 && r <= 0xffff) || line == "" {
		return s
	}
	for _, u := range inflectLaravelUncountable {
		if lowerBytes(s) == u {
			return s
		}
	}
	return v.inflect(s, inflectPluralUninflected, inflectIrregularPlurals, inflectPluralRules)
}

// Singular implements Str::singular. For example, Singular("children") returns "child".
func Singular(s string) string {
	return PHP84.inflect(s, inflectSingularUninflected, inflectIrregularSingulars, inflectSingularRules)
}

// PluralStudly implements Str::pluralStudly. For example, PluralStudly("BlogPost") returns "BlogPosts".
func PluralStudly(s string, count ...format.PhpNumber) string {
	for i := len(s) - 1; i >= 1; i-- {
		if upperByte(s[i]) && s[i-1] != '\n' {
			return s[:i] + Plural(s[i:], count...)
		}
	}
	return Plural(s, count...)
}

// PluralPascal implements Str::pluralPascal. For example, PluralPascal("StepChild") returns "StepChildren".
func PluralPascal(s string, count ...format.PhpNumber) string { return PluralStudly(s, count...) }
func groupedEnglish(n format.PhpNumber) string {
	var s string
	if n.IsInt() {
		s = strconv.FormatInt(n.Int64(), 10)
	} else {
		f := n.Float64()
		if f == 0 {
			return "0"
		}
		if math.IsInf(f, 1) {
			return "∞"
		}
		if math.IsInf(f, -1) {
			return "-∞"
		}
		if math.IsNaN(f) {
			return "NaN"
		}
		s = strconv.FormatFloat(math.RoundToEven(f*1000)/1000, 'f', 3, 64)
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign = "-"
		s = s[1:]
	}
	whole, frac, dot := strings.Cut(s, ".")
	var b strings.Builder
	b.WriteString(sign)
	for i := range whole {
		if i != 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(whole[i])
	}
	if dot {
		b.WriteByte('.')
		b.WriteString(frac)
	}
	return b.String()
}

// Counted implements Str::counted and Str::plural with prependCount.
// For example, Counted("city", format.Int(1200)) returns "1,200 cities".
func Counted(s string, n format.PhpNumber) string { return groupedEnglish(n) + " " + Plural(s, n) }
