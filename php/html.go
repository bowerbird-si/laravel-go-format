package php

import (
	"strings"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
)

const (
	// ENT_NOQUOTES is PHP ENT_NOQUOTES, preserving both kinds of quotes.
	ENT_NOQUOTES = 0
	// ENT_COMPAT is PHP ENT_COMPAT, escaping double quotes only.
	ENT_COMPAT = 2
	// ENT_QUOTES is PHP ENT_QUOTES, escaping both kinds of quotes.
	ENT_QUOTES = 3
	// ENT_IGNORE is PHP ENT_IGNORE, dropping malformed Unicode units.
	ENT_IGNORE = 4
	// ENT_SUBSTITUTE is PHP ENT_SUBSTITUTE, replacing malformed units with U+FFFD.
	ENT_SUBSTITUTE = 8
	// ENT_HTML401 is PHP ENT_HTML401, selecting the HTML 4.01 translation table.
	ENT_HTML401 = 0
	// ENT_XML1 is PHP ENT_XML1, selecting the XML 1.0 translation table.
	ENT_XML1 = 16
	// ENT_XHTML is PHP ENT_XHTML, selecting the XHTML translation table.
	ENT_XHTML = 32
	// ENT_HTML5 is PHP ENT_HTML5, selecting the HTML5 translation table.
	ENT_HTML5 = 48
	// ENT_DISALLOWED is PHP ENT_DISALLOWED, replacing disallowed code points with U+FFFD.
	ENT_DISALLOWED = 128
)
const defaultHTMLEntities = ENT_QUOTES | ENT_SUBSTITUTE | ENT_HTML401

// Htmlspecialchars implements PHP htmlspecialchars() in UTF-8, e.g. "<" becomes "&lt;".
func Htmlspecialchars(s string) string { return HtmlspecialcharsWith(s, defaultHTMLEntities, true) }

// HtmlspecialcharsWith implements PHP htmlspecialchars() with explicit entity flags and double-encoding.
func HtmlspecialcharsWith(s string, flags int64, doubleEncode bool) string {
	return htmlEncode(s, flags, doubleEncode, false)
}

// HtmlspecialcharsDecode implements PHP htmlspecialchars_decode(), e.g. "&lt;" becomes "<".
func HtmlspecialcharsDecode(s string) string {
	return HtmlspecialcharsDecodeWith(s, defaultHTMLEntities)
}

// HtmlspecialcharsDecodeWith implements PHP htmlspecialchars_decode() with explicit entity flags.
func HtmlspecialcharsDecodeWith(s string, flags int64) string { return htmlDecode(s, flags, false) }

// HTMLEntityDecode implements PHP html_entity_decode(), e.g. "&copy;" becomes "©".
func HTMLEntityDecode(s string) string { return HTMLEntityDecodeWith(s, defaultHTMLEntities) }

// HTMLEntityDecodeWith implements PHP html_entity_decode() with explicit entity flags.
func HTMLEntityDecodeWith(s string, flags int64) string { return htmlDecode(s, flags, true) }

// HTMLEntities implements PHP htmlentities(), e.g. "é" becomes "&eacute;".
func HTMLEntities(s string) string { return HTMLEntitiesWith(s, defaultHTMLEntities, true) }

// HTMLEntitiesWith implements PHP htmlentities() with explicit entity flags and double-encoding.
func HTMLEntitiesWith(s string, flags int64, doubleEncode bool) string {
	return htmlEncode(s, flags, doubleEncode, true)
}

// E implements Laravel's e() HTML escape helper, e.g. E("<tag>").
func E(v any) (string, error) { return EWith(v, true) }

// EWith implements Laravel's e() with optional double encoding, e.g. EWith("&amp;", false).
func EWith(v any, doubleEncode bool) (string, error) {
	value := Value(v)
	if value.Array() != nil {
		return "", format.NewError(format.KindTypeError, "htmlspecialchars(): Argument #1 ($string) must be of type string, "+phpType(value)+" given")
	}
	return HtmlspecialcharsWith(Strval(value), defaultHTMLEntities, doubleEncode), nil
}

func entityTables(doc int64) (map[string]string, map[string]string) {
	switch doc {
	case ENT_XML1:
		return xml1_encode, xml1_decode
	case ENT_XHTML:
		return xhtml_encode, xhtml_decode
	case ENT_HTML5:
		return html5_encode, html5_decode
	default:
		return html401_encode, html401_decode
	}
}
func allowedQuote(r rune, flags int64) bool {
	if r == '\'' {
		return flags&1 != 0
	}
	if r == '"' {
		return flags&ENT_COMPAT != 0
	}
	return true
}
func entityAllowed(s string, flags int64) bool {
	for _, r := range s {
		if !allowedQuote(r, flags) {
			return false
		}
	}
	return true
}
func specialEntity(r rune, doc int64) string {
	switch r {
	case '&':
		return "&amp;"
	case '<':
		return "&lt;"
	case '>':
		return "&gt;"
	case '"':
		return "&quot;"
	case '\'':
		if doc == ENT_HTML401 {
			return "&#039;"
		}
		return "&apos;"
	}
	return ""
}
func allowedInDocument(r rune, doc int64) bool {
	switch doc {
	case ENT_HTML401:
		return r == 9 || r == 10 || r == 13 || r >= 32 && r <= 126 || r >= 160
	case ENT_XML1, ENT_XHTML:
		return r == 9 || r == 10 || r == 13 || r >= 32 && r <= 0xfffd || r >= 0x10000
	default:
		return (r == 9 || r == 10 || r == 12 || r == 13 || r >= 32 && r <= 126 || r >= 160) && !(r >= 0xfdd0 && r <= 0xfdef) && r&0xffff < 0xfffe
	}
}
func parseEntity(s string) (n int, name string, code rune) {
	if s == "" {
		return 0, "", 0
	}
	if s[0] != '#' {
		i := 0
		for i < len(s) && isAlnum(s[i]) {
			i++
		}
		if i > 0 && i < len(s) && s[i] == ';' {
			return i + 1, s[:i], 0
		}
		return 0, "", 0
	}
	start, radix := 1, 10
	if len(s) > 1 && (s[1] == 'x' || s[1] == 'X') {
		start, radix = 2, 16
	}
	i := start
	value := 0
	for ; i < len(s); i++ {
		d := hexDigit(s[i])
		if d < 0 || d >= radix {
			break
		}
		value = value*radix + d
		if value > utf8.MaxRune {
			return 0, "", 0
		}
	}
	if i > start && i < len(s) && s[i] == ';' {
		return i + 1, "", rune(value)
	}
	return 0, "", 0
}
func htmlEncode(s string, flags int64, double, all bool) string {
	doc := flags & 48
	enc, dec := entityTables(doc)
	var out strings.Builder
	for len(s) > 0 {
		c, n := utf8.DecodeRuneInString(s)
		if c == utf8.RuneError && n == 1 {
			if flags&ENT_IGNORE == 0 {
				if flags&ENT_SUBSTITUTE == 0 {
					return ""
				}
				out.WriteRune(c)
			}
			s = s[malformedWidth(s):]
			continue
		}
		rest := s[n:]
		if c == '&' && !double {
			k, name, r := parseEntity(rest)
			allowed := false
			if k > 0 {
				if name != "" {
					_, allowed = dec[name]
				} else {
					allowed = flags&ENT_DISALLOWED == 0 || doc == ENT_HTML401 || (doc == ENT_HTML5 || utf8.ValidRune(r)) && allowedInDocument(r, doc) && (doc != ENT_HTML5 || r != 13)
				}
			}
			if allowed {
				out.WriteString(s[:n+k])
				s = rest[k:]
				continue
			}
		}
		if all && doc == ENT_HTML5 && rest != "" {
			_, m := utf8.DecodeRuneInString(rest)
			if e := enc[s[:n+m]]; e != "" {
				out.WriteString(e)
				s = rest[m:]
				continue
			}
		}
		entity := ""
		if allowedQuote(c, flags) {
			if all {
				entity = enc[s[:n]]
			} else {
				entity = specialEntity(c, doc)
			}
		}
		if entity != "" {
			out.WriteString(entity)
		} else if flags&ENT_DISALLOWED != 0 && !allowedInDocument(c, doc) {
			out.WriteRune(utf8.RuneError)
		} else {
			out.WriteString(s[:n])
		}
		s = rest
	}
	return out.String()
}
func htmlDecode(s string, flags int64, all bool) string {
	doc := flags & 48
	_, dec := entityTables(doc)
	var out strings.Builder
	for {
		i := strings.IndexByte(s, '&')
		if i < 0 {
			break
		}
		out.WriteString(s[:i])
		s = s[i+1:]
		n, name, r := parseEntity(s)
		if n > 0 {
			var decoded string
			if name != "" {
				if all {
					decoded = dec[name]
				} else {
					switch name {
					case "amp":
						decoded = "&"
					case "lt":
						decoded = "<"
					case "gt":
						decoded = ">"
					case "quot":
						decoded = "\""
					case "apos":
						if doc != ENT_HTML401 {
							decoded = "'"
						}
					}
				}
			} else if utf8.ValidRune(r) && (all && allowedInDocument(r, doc) && (doc != ENT_HTML5 || r != 13) || !all && specialEntity(r, doc) != "") {
				decoded = string(r)
			}
			if decoded != "" && entityAllowed(decoded, flags) {
				out.WriteString(decoded)
				s = s[n:]
				continue
			}
		}
		out.WriteByte('&')
	}
	out.WriteString(s)
	return out.String()
}
