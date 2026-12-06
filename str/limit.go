package str

import "strings"

func (v Runtime) widthPrefix(s string, width int) string {
	for i, r := range s {
		w := 1
		if v.wide(r) {
			w++
		}
		if width < w {
			return s[:i]
		}
		width -= w
	}
	return s
}

// LimitOptions configures Str::limit. For example, LimitOptions{End: "…", PreserveWords: true} avoids cutting a word when possible.
type LimitOptions struct {
	// End is the Str::limit suffix, for example "…".
	End string
	// PreserveWords enables Str::limit's word-boundary behavior, for example true.
	PreserveWords bool
}

// Limit implements Str::limit. For example, Limit("東京", 2) returns "東...".
func Limit(s string, width int, options ...LimitOptions) string {
	return PHP84.Limit(s, width, options...)
}

// Limit implements Str::limit for v. For example, PHP85.Limit("x🪊y",2) returns "x...".
func (v Runtime) Limit(s string, width int, options ...LimitOptions) string {
	p := v.widthPrefix(s, width)
	if p == s {
		return s
	}
	o := arg(options, LimitOptions{End: "..."})
	if !o.PreserveWords {
		return strings.TrimRight(p, phpTrimSet) + o.End
	}
	s = strings.Trim(stripMarkup(s, true, ""), phpTrimSet)
	p = strings.TrimRight(v.widthPrefix(s, width), phpTrimSet)
	if c, _ := CharAt(s, width); c != " " {
		if last := strings.LastIndexFunc(p, nativeSpace); last >= 0 {
			p = p[:last]
		}
	}
	return p + o.End
}

// Words implements Str::words. For example, Words("one two three", 2) returns "one two...".
func Words(s string, n int, end ...string) string {
	if n <= 0 || n > 65535 {
		return s
	}
	boundary := true
	for i, r := range s {
		space := regexSpace(r)
		if boundary && !space {
			if n == 0 {
				return strings.TrimRight(s[:i], phpTrimSet) + arg(end, "...")
			}
			n--
		}
		boundary = space
	}
	return s
}

// StripTags implements Str::of($value)->stripTags. For example, StripTags("<b>hi</b>") returns "hi".
func StripTags(s string, allowed ...string) string {
	return stripMarkup(s, false, strings.Join(allowed, ""))
}
func stripMarkup(s string, collapse bool, allowed string) string {
	var b strings.Builder
	open := 0
	xml := false
	line := false
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '<' && !spaceByteAt(s, i+1):
			z := tagEnd(s, i, &open, &xml)
			if allowed != "" && z > i && s[z-1] == '>' {
				t := s[i+1 : z-1]
				t = strings.TrimPrefix(t, "/")
				if k := strings.IndexFunc(t, func(r rune) bool { return nativeSpace(r) || r == '/' }); k >= 0 {
					t = t[:k]
				}
				if strings.Contains(lowerBytes(allowed), "<"+lowerBytes(t)+">") {
					b.WriteString(s[i:z])
				}
			}
			i = z
		case c == '>' && open > 0:
			open--
			i++
		case c == 0:
			i++
		case collapse && (c == '\r' || c == '\n'):
			if !line {
				b.WriteByte(' ')
			}
			line = true
			i++
		default:
			b.WriteByte(c)
			line = false
			i++
		}
	}
	return b.String()
}
func spaceByteAt(s string, i int) bool { return i < len(s) && nativeSpace(rune(s[i])) }
func tagEnd(s string, start int, open *int, xml *bool) int {
	const (
		tag = iota
		declaration
		instruction
	)
	const (
		unquoted = iota
		single
		double
		doubleWithApostrophe
		closedDoubleWithApostrophe
	)
	kind, q, par := tag, unquoted, 0
	for i := start + 1; i < len(s); i++ {
		c, prev := s[i], s[i-1]
		switch {
		case (c == '\'' || c == '"') && (kind == tag || prev != '\\'):
			switch {
			case q == unquoted && c == '\'':
				q = single
			case q == unquoted && c == '"':
				q = double
			case q == single && c == '\'' || q == double && c == '"':
				q = unquoted
			case q == double && c == '\'' && kind == instruction:
				q = doubleWithApostrophe
			case q == doubleWithApostrophe && c == '"':
				q = closedDoubleWithApostrophe
			case q == closedDoubleWithApostrophe && c == '"':
				q = doubleWithApostrophe
			case q == closedDoubleWithApostrophe && c == '\'':
				q = single
			}
		case c == '<' && kind == tag && q == unquoted && !spaceByteAt(s, i+1):
			(*open)++
		case c == '?' && kind != declaration && prev == '<':
			if i > 1 && len(s)-i >= 4 && strings.EqualFold(s[i+1:i+4], "xml") {
				*xml = true
				kind = tag
			} else {
				kind = instruction
			}
		case c == '!' && kind == tag && prev == '<':
			kind = declaration
		case c == '-' && kind == declaration && prev == '!' && i+1 < len(s) && s[i+1] == '-':
			if q != unquoted {
				return len(s)
			}
			if j := strings.Index(s[i:], "-->"); j >= 0 {
				return i + j + 3
			}
			return len(s)
		case (c == 'D' || c == 'd') && kind == declaration:
			if len(s)-i >= 7 && strings.EqualFold(s[i:i+7], "doctype") {
				kind = tag
			}
		case c == '(' && kind == instruction && q == unquoted:
			par++
		case c == ')' && kind == instruction && q == unquoted:
			par--
		case c == '>' && *open != 0:
			(*open)--
		case c == '>' && *xml && kind == tag && prev == '-':
		case c == '>' && q == unquoted && kind != instruction:
			if kind == tag {
				*xml = false
			}
			return i + 1
		case c == '>' && kind == instruction && prev == '?' && q == unquoted && par == 0:
			return i + 1
		}
	}
	return len(s)
}
