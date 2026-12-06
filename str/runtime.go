package str

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/width"
)

// Runtime selects the Unicode tables used by Laravel's Str::convertCase and other
// version-sensitive Str helpers. For example, PHP85.Upper("\U00016ebb") returns "\U00016ea0".
type Runtime uint8

const (
	// PHP84 is the default Str runtime, with mbstring Unicode 16 and PCRE Unicode 15.
	PHP84 Runtime = iota
	// PHP84PCRE16 is the Str runtime with mbstring Unicode 16 and PCRE Unicode 16.
	PHP84PCRE16
	// PHP85 is the Str runtime with mbstring Unicode 17 and PCRE Unicode 16.
	PHP85
)

func (v Runtime) pcre16() bool { return v == PHP84PCRE16 || v == PHP85 }
func (v Runtime) mb17() bool   { return v == PHP85 }
func (v Runtime) pcreAssigned(r rune) bool {
	return !inRanges(r, unicodeAge17) && (v.pcre16() || !inRanges(r, unicodeAge16))
}
func (v Runtime) pcreFold(r rune) string {
	if v.pcre16() {
		if s, ok := unicode16FoldDelta[r]; ok {
			return s
		}
	}
	return mapped(r, mbPcreFold)
}
func (v Runtime) foldPCRE(s string) string {
	if !v.pcre16() {
		return caseMap(s, mbPcreFold)
	}
	var b strings.Builder
	for _, r := range s {
		b.WriteString(v.pcreFold(r))
	}
	return b.String()
}
func (v Runtime) isCased(r rune) bool {
	if v.mb17() {
		return inRanges(r, unicode17Cased)
	}
	return cased(r)
}
func (v Runtime) isIgnorable(r rune) bool {
	if v.mb17() {
		return inRanges(r, unicode17Ignorable)
	}
	return ignorable(r)
}
func (v Runtime) caseUpper(r rune) string {
	if c, ok := caseUpper[r]; ok {
		return c
	}
	if v.mb17() {
		return string(unicode.ToUpper(r))
	}
	return string(r)
}
func (v Runtime) caseLower(r rune) string {
	if c, ok := caseLower[r]; ok {
		return c
	}
	if v.mb17() {
		return string(unicode.ToLower(r))
	}
	return string(r)
}
func (v Runtime) caseTitle(r rune) string {
	if c, ok := caseTitleOverrides[r]; ok {
		return c
	}
	return v.caseUpper(r)
}
func (v Runtime) upperLetter(r rune) bool {
	if inRanges(r, caseUppercaseLetter) {
		return true
	}
	if !v.pcre16() {
		return false
	}
	// Unicode 16 added these Lu entries. PCRE stays on Unicode 16 in PHP 8.5.
	return r == 0x1c89 || r == 0xa7cb || r == 0xa7cc || r == 0xa7da || r == 0xa7dc || r >= 0x10d50 && r <= 0x10d65
}
func (v Runtime) lowerLetter(r rune) bool {
	if inRanges(r, mbLowercaseLetter) {
		return true
	}
	if !v.pcre16() {
		return false
	}
	return r == 0x1c8a || r == 0xa7cd || r == 0xa7db || r >= 0x10d70 && r <= 0x10d85
}
func (v Runtime) wide(r rune) bool {
	if inRanges(r, displayWide) {
		return true
	}
	if !v.mb17() {
		return false
	}
	k := width.LookupRune(r).Kind()
	return k == width.EastAsianWide || k == width.EastAsianFullwidth
}

// Upper implements Str::upper for v. For example, PHP85.Upper("\U00016ebb") returns "\U00016ea0".
func (v Runtime) Upper(s string) string {
	if !v.mb17() {
		return caseMap(s, caseUpper)
	}
	var b strings.Builder
	for _, r := range s {
		b.WriteString(v.caseUpper(r))
	}
	return b.String()
}

// Lower implements Str::lower for v. For example, PHP85.Lower("\U00016ea0") returns "\U00016ebb".
func (v Runtime) Lower(s string) string { return v.lowerTitle(s, false) }

// Title implements Str::title for v. For example, PHP85.Title("\U00016ebb!") returns "\U00016ea0!".
func (v Runtime) Title(s string) string { return v.lowerTitle(s, true) }

// Ucfirst implements Str::ucfirst for v. For example, PHP85.Ucfirst("ꟓ") returns "꟒".
func (v Runtime) Ucfirst(s string) string {
	if s == "" {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return v.caseTitle(r) + s[n:]
}

// Lcfirst implements Str::lcfirst for v. For example, PHP85.Lcfirst("꟒") returns "ꟓ".
func (v Runtime) Lcfirst(s string) string {
	if s == "" {
		return s
	}
	r, n := utf8.DecodeRuneInString(s)
	return v.caseLower(r) + s[n:]
}
