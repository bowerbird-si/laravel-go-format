package str

import (
	_ "embed"
	"encoding/binary"
	"slices"
	"strings"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
)

type languageRange struct {
	code        string
	first, last int
}

func normalizeLanguage(s string) string {
	s = strings.ReplaceAll(lowerBytes(s), "-", "_")
	var b strings.Builder
	for len(s) > 0 {
		n := 0
		for n < len(s) && lowerByte(s[n]) {
			n++
		}
		if n == 0 {
			b.WriteByte(s[0])
			s = s[1:]
			continue
		}
		run := s[:n]
		s = s[n:]
		b.WriteString(run)
		if len(s) > 0 && s[0] == '_' {
			for i := 0; i < len(run); i++ {
				if strings.HasPrefix(s[1:], run[i:]) {
					s = s[1+len(run)-i:]
					break
				}
			}
		}
	}
	return b.String()
}
func languageMap(lang string) ([][2]string, bool) {
	i, ok := slices.BinarySearchFunc(asciiLanguages, lang, func(a languageRange, b string) int { return strings.Compare(a.code, b) })
	if !ok {
		return nil, false
	}
	r := asciiLanguages[i]
	return asciiOverrides[r.first:r.last], true
}
func pairLookup(table [][2]string, key string) (string, bool) {
	i, ok := slices.BinarySearchFunc(table, key, func(a [2]string, b string) int { return strings.Compare(a[0], b) })
	if !ok {
		return "", false
	}
	return table[i][1], true
}
func printable(r rune) bool { return r >= ' ' && r <= '~' }
func asciiMap(s string, overrides [][2]string) string {
	full := len(s) > 64
	if !full {
		count := 0
		latinMark := false
		prev := rune(0)
		for _, r := range s {
			if !printable(r) {
				count++
			}
			if prev < 128 && alphaByte(byte(prev)) && r >= 0x300 && r <= 0x36f {
				latinMark = true
			}
			prev = r
		}
		full = count >= 2 && latinMark
	}
	var b strings.Builder
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		end := 0
		replacement := ""
		if full || !printable(r) {
			p := 0
			for k := 0; k < asciiMaxKeyChars && p < len(s); k++ {
				c, w := utf8.DecodeRuneInString(s[p:])
				if !full && printable(c) {
					break
				}
				p += w
				v, ok := pairLookup(overrides, s[:p])
				if !ok {
					v, ok = pairLookup(asciiGlobal, s[:p])
				}
				if ok {
					end, replacement = p, v
				}
			}
		}
		if end > 0 {
			b.WriteString(replacement)
			s = s[end:]
		} else {
			b.WriteString(s[:n])
			s = s[n:]
		}
	}
	return b.String()
}
func asciiFallback(s string) string {
	if IsASCII(s) {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069:
		case printable(r) || r == '\t' || r == '\r' || r == '\n':
			b.WriteRune(r)
		case r >= 128:
			bank, ok := slices.BinarySearch(asciiBankIds, uint16(r>>8))
			if ok {
				entry := asciiBankEntries[bank*256+int(r&255)]
				if entry != 0 {
					span := asciiFallbackSpans[entry]
					b.WriteString(asciiFallbackText[span>>8 : span>>8+(span&255)])
					continue
				}
			}
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ASCII implements Str::ascii. For example, ASCII("Straße") returns "Strasse".
func ASCII(s string, languages ...string) string {
	if onlyBytes(s, func(b byte) bool { return printable(rune(b)) }) {
		return s
	}
	raw := onlyBytes(s, func(b byte) bool { return b < 128 })
	if !raw || len(s) <= 64 {
		lang := normalizeLanguage(arg(languages, "en"))
		_, known := languageMap(lang)
		overrides, _ := languageMap(normalizeLanguage(lang))
		if !raw {
			s = asciiMap(s, overrides)
		}
		if !known {
			s = asciiFallback(s)
		}
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\r':
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
			b.WriteByte(' ')
		case c == '\n' || c == '\t':
			b.WriteByte(' ')
		case c == 0x10 || c == 0x13 || printable(rune(c)):
			b.WriteByte(c)
		}
	}
	return b.String()
}

// SlugOptions controls Str::slug. The zero value disables transliteration and uses an empty separator.
// For example, SlugOptions{Separator: "_", Language: "en"} enables English and uses underscores.
type SlugOptions struct {
	// Separator is the Str::slug separator, for example "_".
	Separator string
	// Language is the Str::slug transliteration language, for example "en". An empty string disables it.
	Language string
	// Dictionary is the ordered Str::slug dictionary, for example [][2]string{{"&", "and"}}.
	// A nil slice uses {"@", "at"}.
	Dictionary [][2]string
}

var defaultSlug = SlugOptions{Separator: "-", Language: "en"}

func replaceRuns(s string, match func(rune) bool, replacement string) string {
	var b strings.Builder
	start := -1
	emit := func(to int) {
		g := s[start:to]
		b.WriteString(expandReplacement(replacement, func(n int) string {
			if n == 0 {
				return g
			}
			return ""
		}))
		start = -1
	}
	for i, r := range s {
		if match(r) {
			if start < 0 {
				start = i
			}
		} else {
			if start >= 0 {
				emit(i)
			}
			b.WriteRune(r)
		}
	}
	if start >= 0 {
		emit(len(s))
	}
	return b.String()
}

// Slug implements Str::slug. For example, Slug("Café & tea") returns "cafe-tea".
func Slug(s string, options ...SlugOptions) string {
	opt := arg(options, defaultSlug)
	sep := opt.Separator
	if opt.Language != "" && opt.Language != "0" {
		s = ASCII(s, opt.Language)
	}
	flip := '-'
	if sep == "-" {
		flip = '_'
	}
	s = replaceRuns(s, func(r rune) bool { return r == flip }, sep)
	dict := opt.Dictionary
	if dict == nil {
		dict = [][2]string{{"@", "at"}}
	} else {
		ordered := make([][2]string, 0, len(dict))
		idx := make(map[string]int, len(dict))
		for _, p := range dict {
			if i, ok := idx[p[0]]; ok {
				ordered[i][1] = p[1]
			} else {
				idx[p[0]] = len(ordered)
				ordered = append(ordered, p)
			}
		}
		dict = ordered
	}
	for _, p := range dict {
		if p[0] != "" {
			s = strings.ReplaceAll(s, p[0], sep+p[1]+sep)
		}
	}
	isSep := func(r rune) bool { return strings.ContainsRune(sep, r) || inRanges(r, asciiWhitespace) }
	s = strings.Map(func(r rune) rune {
		if isSep(r) || inRanges(r, asciiLettersAndNumbers) {
			return r
		}
		return -1
	}, Lower(s))
	return trimBytes(replaceRuns(s, isSep, sep), byteMask(sep), true, true)
}

// Banks and value pool from bowerbird-si/laravel-rust-format (MIT), based on
// Portable ASCII 2.1.1 (MIT, see NOTICE).
//
//go:embed encoding_banks.bin
var encodingBankData string

//go:embed encoding_values.bin
var encodingValueData string

func portableRune(r rune) (string, bool) {
	bank, ok := slices.BinarySearch(encodingBanks, uint32(r>>8))
	if !ok {
		return "", false
	}
	slot := (bank*256 + int(r&255)) * 2
	i := int(uint16(encodingBankData[slot])|uint16(encodingBankData[slot+1])<<8) * 4
	if i == 0 {
		return "", false
	}
	a := binary.LittleEndian.Uint32([]byte(encodingValueData[i : i+4]))
	z := binary.LittleEndian.Uint32([]byte(encodingValueData[i+4 : i+8]))
	return encodingValueData[encodingValueIndexBytes+int(a) : encodingValueIndexBytes+int(z)], true
}
func cleanTransliteration(s string, unknown *string) string {
	if (unknown == nil || *unknown != "?") && onlyBytes(s, func(b byte) bool {
		return !(b == 0xc2 || b == 0xe2 || b <= 8 || b == 11 || b == 12 || b >= 14 && b <= 31 || b == 127)
	}) {
		return s
	}
	var out strings.Builder
	for _, r := range s {
		v, ok := encodingBidi[r]
		if !ok {
			v, ok = encodingWhitespace[r]
		}
		if !ok {
			v, ok = encodingMsword[r]
		}
		if ok {
			out.WriteString(v)
		} else if r > 8 && r != 11 && r != 12 && (r < 14 || r > 31) && r != 127 {
			out.WriteRune(r)
		}
	}
	return out.String()
}
func portable(s string, unknown *string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 128 {
			b.WriteRune(r)
			continue
		}
		v, ok := portableRune(r)
		switch {
		case ok && v != "":
			b.WriteString(v)
		case unknown == nil:
			b.WriteRune(r)
		case !ok:
			b.WriteString(*unknown)
		}
	}
	return b.String()
}

// Transliterate implements Str::transliterate. For example, Transliterate("déjà 🦋") returns "deja ?".
// A supplied nil replacement preserves unmapped characters.
func Transliterate(s string, replacement ...*string) string {
	if IsASCII(s) {
		return s
	}
	def := "?"
	unknown := arg(replacement, &def)
	return portable(cleanTransliteration(s, unknown), unknown)
}

// TransliterateStrict implements Str::transliterate with strict mode and a caller-supplied ICU transform.
// For example, TransliterateStrict("déjà", nil, transform) first calls transform("déjà") and then applies Portable ASCII.
func TransliterateStrict(s string, unknown *string, transform func(string) (string, error)) (string, error) {
	if IsASCII(s) {
		return s, nil
	}
	s = cleanTransliteration(s, unknown)
	if IsASCII(s) {
		return s, nil
	}
	if transform == nil {
		return "", format.Unsupported("strict transliteration requires an ICU transform")
	}
	v, err := transform(s)
	if err != nil {
		return "", err
	}
	return portable(v, unknown), nil
}
