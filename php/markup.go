package php

import "strings"

// StripTags implements PHP strip_tags(), allowing tag names from a list or "<b><p>" syntax.
func StripTags(text string, allowed ...any) string {
	tags := ""
	if len(allowed) > 0 {
		v := Value(allowed[0])
		if v.Kind() == KindArray {
			var b strings.Builder
			for _, e := range v.Array().entries {
				name := Strval(e.Value)
				if !(strings.HasPrefix(name, "<") && strings.HasSuffix(name, ">")) {
					name = "<" + name + ">"
				}
				b.WriteString(name)
			}
			tags = b.String()
		} else {
			tags = Strval(v)
		}
	}
	tags, _, _ = strings.Cut(Strtolower(tags), "\x00")
	var out strings.Builder
	depth := 0
	for i := 0; i < len(text); {
		switch {
		case text[i] == '<' && !nextSpace(text, i):
			end, tag := scanMarkup(text, i, tags != "", &depth)
			if tag != "" && strings.Contains(tags, normalizedTag(tag)) {
				out.WriteString(tag)
			}
			i = end
		case text[i] == '>' && depth > 0:
			depth--
			i++
		case text[i] == 0:
			i++
		default:
			out.WriteByte(text[i])
			i++
		}
	}
	return out.String()
}

func markupSpace(b byte) bool        { return b >= '\t' && b <= '\r' || b == ' ' }
func nextSpace(s string, i int) bool { return i+1 < len(s) && markupSpace(s[i+1]) }
func normalizedTag(s string) string {
	s = strings.TrimLeft(s[1:len(s)-1], " \t\r\n\v\f")
	s = strings.TrimPrefix(s, "/")
	s = strings.TrimSuffix(s, "/")
	if i := strings.IndexAny(s, " \t\r\n\v\f"); i >= 0 {
		s = s[:i]
	}
	return "<" + Strtolower(s) + ">"
}

const (
	tagMarkup = iota
	declarationMarkup
	instructionMarkup
)
const (
	noQuote = iota
	singleQuote
	doubleQuote
	doubleWithApostrophe
	closedDoubleWithApostrophe
)

func markupQuote(q int, c byte, mode int) int {
	switch {
	case q == noQuote && c == '\'':
		return singleQuote
	case q == noQuote && c == '"':
		return doubleQuote
	case q == singleQuote && c == '\'' || q == doubleQuote && c == '"':
		return noQuote
	case q == doubleQuote && c == '\'' && mode == instructionMarkup:
		return doubleWithApostrophe
	case q == doubleWithApostrophe && c == '"':
		return closedDoubleWithApostrophe
	case q == closedDoubleWithApostrophe && c == '"':
		return doubleWithApostrophe
	case q == closedDoubleWithApostrophe && c == '\'':
		return singleQuote
	default:
		return q
	}
}
func scanMarkup(s string, start int, capture bool, depth *int) (int, string) {
	mode, quote, parens, xml := tagMarkup, noQuote, 0, false
	var candidate strings.Builder
	if capture {
		candidate.WriteByte('<')
	}
	for i := start + 1; i < len(s); i++ {
		b, prev := s[i], s[i-1]
		switch {
		case (b == '\'' || b == '"') && (mode == tagMarkup || prev != '\\'):
			quote = markupQuote(quote, b, mode)
			if capture && mode == tagMarkup {
				candidate.WriteByte(b)
			}
		case b == '<' && mode == tagMarkup:
			if quote == noQuote {
				if nextSpace(s, i) {
					if capture {
						candidate.WriteByte(b)
					}
				} else {
					*depth++
				}
			}
		case b == '?' && mode != declarationMarkup && prev == '<':
			xml = i > 1 && len(s)-i >= 4 && Strtolower(s[i+1:i+4]) == "xml"
			if !xml {
				mode = instructionMarkup
			}
		case b == '!' && mode == tagMarkup && prev == '<':
			mode = declarationMarkup
		case b == '-' && mode == declarationMarkup && prev == '!' && i+1 < len(s) && s[i+1] == '-':
			if quote == noQuote {
				if end := strings.Index(s[i:], "-->"); end >= 0 {
					return i + end + 3, ""
				}
			}
			return len(s), ""
		case (b == 'd' || b == 'D') && mode == declarationMarkup && len(s)-i >= 7 && Strtolower(s[i:i+7]) == "doctype":
			mode = tagMarkup
			i += 6
		case b == '(' && mode == instructionMarkup && quote == noQuote:
			parens++
		case b == ')' && mode == instructionMarkup && quote == noQuote:
			parens--
		case b == '>' && *depth != 0:
			*depth--
		case b == '>' && xml && mode == tagMarkup && prev == '-':
		case b == '>' && quote == noQuote && mode != instructionMarkup:
			if mode == tagMarkup && capture {
				candidate.WriteByte('>')
				return i + 1, candidate.String()
			}
			return i + 1, ""
		case b == '>' && mode == instructionMarkup && prev == '?' && quote == noQuote && parens == 0:
			return i + 1, ""
		case b == '>' || b == 0:
		case capture && mode == tagMarkup:
			candidate.WriteByte(b)
		}
	}
	return len(s), ""
}
