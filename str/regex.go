package str

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/dlclark/regexp2"
)

const maxExpandedRegexBytes = 256 * 1024

func regexExpansionLimit() error {
	return format.NewError(format.KindLimitExceeded, "expanded regex exceeds 256 KiB")
}

// reserveRegex caps backing capacity as well as the translated pattern length.
func reserveRegex(buf []byte, extra int) []byte {
	need := len(buf) + extra
	if need <= cap(buf) {
		return buf
	}
	out := make([]byte, len(buf), min(maxExpandedRegexBytes, max(need, 2*cap(buf))))
	copy(out, buf)
	return out
}

func newRegex(s string, opt regexp2.RegexOptions) (*regexp2.Regexp, error) {
	if len(s) > maxExpandedRegexBytes {
		return nil, regexExpansionLimit()
	}
	re, err := regexp2.Compile(s, opt)
	if err != nil {
		return nil, format.InvalidArgument(err.Error())
	}
	re.MatchTimeout = 50 * time.Millisecond
	return re, nil
}

type preparedRegex struct {
	re, retry *regexp2.Regexp
	names     map[string][]int
	groups    int
	utf, crlf bool
}

func patternParts(pattern string) (string, string, error) {
	pattern = strings.TrimLeftFunc(pattern, nativeSpace)
	bad := func() (string, string, error) { return "", "", format.InvalidArgument("invalid PHP regex delimiter") }
	if len(pattern) < 2 || pattern[0] >= 128 || alnumByte(pattern[0]) || pattern[0] == '\\' || pattern[0] == 0 {
		return bad()
	}
	open := pattern[0]
	close := open
	switch open {
	case '(':
		close = ')'
	case '[':
		close = ']'
	case '{':
		close = '}'
	case '<':
		close = '>'
	}
	depth := 1
	for i := 1; i < len(pattern); i++ {
		if pattern[i] == '\\' {
			i++
			continue
		}
		if open != close && pattern[i] == open {
			depth++
		}
		if pattern[i] == close {
			depth--
			if depth == 0 {
				return pattern[1:i], strings.Trim(pattern[i+1:], " \r\n\t"), nil
			}
		}
	}
	return bad()
}

const horizontal = `\x09\x20\xA0\x{1680}\x{180E}\x{2000}-\x{200A}\x{202F}\x{205F}\x{3000}`
const vertical = `\x0A-\x0D\x85\x{2028}\x{2029}`
const unicodeSpace = `\x09-\x0D\x20\x85\xA0\x{1680}\x{180E}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}`
const asciiSpace = `\x09-\x0D\x20`
const grapheme = `(?:\r\n|[\x{1F1E6}-\x{1F1FF}]{1,2}|[^\r\n](?:\p{M}|[\x{1F3FB}-\x{1F3FF}])*(?:\x{200D}[^\r\n](?:\p{M}|[\x{1F3FB}-\x{1F3FF}])*)*|[\r\n])`

var hexBrace = regexp.MustCompile(`\\x\{([0-9A-Fa-f]+)\}`)
var propertyLong = regexp.MustCompile(`^\{([^{}]+)\}`)
var curlyQuant = regexp.MustCompile(`^\{[0-9]+(?:,[0-9]*)?\}`)
var namedBack = regexp.MustCompile(`\\k(?:<([A-Za-z_]\w*)>|'([A-Za-z_]\w*)'|\{([A-Za-z_]\w*)\})`)
var possessiveTail = regexp.MustCompile(`^(?:\*|\+|\?|\{[0-9]+(?:,[0-9]*)?\})`)

func encodedRunes(s string) []rune {
	rs := make([]rune, len(s))
	for i := 0; i < len(s); i++ {
		rs[i] = rune(s[i])
	}
	return rs
}
func compilePHP(pattern string) (*preparedRegex, error) { return PHP84.compilePHP(pattern) }

func (v Runtime) compilePHP(pattern string) (*preparedRegex, error) {
	if len(pattern) > 16384 {
		return nil, format.NewError(format.KindLimitExceeded, "regex pattern exceeds 16 KiB")
	}
	body, mod, err := patternParts(pattern)
	if err != nil {
		return nil, err
	}
	p := &preparedRegex{names: map[string][]int{}}
	ucp, anchored, dollar, ungreedy, noCapture, duplicate, multi, dotall, extended, ignore := false, false, false, false, false, false, false, false, false, false
	restricted := false
	for _, c := range mod {
		switch c {
		case 'u':
			p.utf = true
			ucp = true
		case 'A':
			anchored = true
		case 'D':
			dollar = true
		case 'U':
			ungreedy = true
		case 'n':
			noCapture = true
		case 'J':
			duplicate = true
		case 'm':
			multi = true
		case 's':
			dotall = true
		case 'x':
			extended = true
		case 'i':
			ignore = true
		case 'r':
			restricted = true
		case 'S', 'X':
		default:
			return nil, format.InvalidArgument(fmt.Sprintf("unsupported PHP regex modifier %q", c))
		}
	}
	for strings.HasPrefix(body, "(*") {
		i := strings.IndexByte(body, ')')
		if i < 0 {
			break
		}
		token := body[2:i]
		switch token {
		case "UTF", "UTF8":
			p.utf = true
		case "UCP":
			ucp = true
		case "CRLF":
			p.crlf = true
		case "LF", "NO_JIT", "NO_AUTO_POSSESS":
		default:
			if !strings.HasPrefix(token, "LIMIT_MATCH=") && !strings.HasPrefix(token, "LIMIT_DEPTH=") {
				goto directivesDone
			}
		}
		body = body[i+1:]
	}
directivesDone:
	if p.utf && !utf8.ValidString(body) {
		return nil, format.InvalidArgument("invalid UTF-8 regex")
	}
	if !p.utf {
		body = string(encodedRunes(body))
	}
	var opt regexp2.RegexOptions
	if extended {
		opt |= regexp2.IgnorePatternWhitespace
	}
	if ignore {
		opt |= regexp2.IgnoreCase
	}
	if dotall {
		opt |= regexp2.Singleline
	}
	if multi && !p.crlf {
		opt |= regexp2.Multiline
	}
	type groupFrame struct {
		start, branchBase, branchMax int
		extended                     bool
	}
	var groups []groupFrame
	var buf []byte
	var translationErr error
	emit := func(fragment string) {
		if translationErr != nil {
			return
		}
		if len(fragment) > maxExpandedRegexBytes-len(buf) {
			translationErr = regexExpansionLimit()
			return
		}
		buf = append(reserveRegex(buf, len(fragment)), fragment...)
	}
	atom := -1
	inClass := false
	classStart := 0
	for i := 0; i < len(body) && translationErr == nil; {
		a := i
		c := body[i]
		i++
		if extended && !inClass && c == '#' {
			j := strings.IndexByte(body[i:], '\n')
			if j < 0 {
				break
			}
			i += j + 1
			continue
		}
		if extended && !inClass && c < 128 && nativeSpace(rune(c)) {
			continue
		}
		if c == '\\' && i < len(body) {
			e := body[i]
			i++
			t := body[a:i]
			switch e {
			case 'd', 'D', 'w', 'W', 's', 'S', 'h', 'H', 'v', 'V':
				lower := asciiLower(e)
				chars := ""
				switch lower {
				case 'd':
					chars = "0-9"
					if ucp {
						chars = `\p{Nd}`
					}
				case 'w':
					chars = "A-Za-z0-9_"
					if ucp {
						chars = `\p{L}\p{N}\p{Mn}\p{Pc}`
					}
				case 's':
					chars = asciiSpace
					if ucp {
						chars = unicodeSpace
					}
				case 'h':
					chars = horizontal
				case 'v':
					chars = vertical
				}
				if inClass && lower == e {
					t = chars
				} else if lower == e {
					t = "[" + chars + "]"
				} else {
					t = "[^" + chars + "]"
					if inClass {
						return nil, format.Unsupported("negated shorthand inside a character class")
					}
				}
			case 'b', 'B':
				if !inClass {
					w := "A-Za-z0-9_"
					if ucp {
						w = `\p{L}\p{N}\p{Mn}\p{Pc}`
					}
					if e == 'b' {
						t = "(?:(?<![" + w + "])(?=[" + w + "])|(?<=[" + w + "])(?![" + w + "]))"
					} else {
						t = "(?:(?<![" + w + "])(?![" + w + "])|(?<=[" + w + "])(?=[" + w + "]))"
					}
				}
			case 'R':
				t = `(?>\r\n|[` + vertical + `])`
			case 'X':
				t = grapheme
			case 'C':
				if p.utf {
					return nil, format.InvalidArgument("PCRE rejects \\C in UTF mode")
				}
				t = `(?s:.)`
			case 'K':
				t = `(?<requestedKeep>)`
			case 'Q':
				k := strings.Index(body[i:], `\E`)
				if k < 0 {
					t = regexp.QuoteMeta(body[i:])
					i = len(body)
				} else {
					t = regexp.QuoteMeta(body[i : i+k])
					i += k + 2
				}
				if extended {
					t = strings.ReplaceAll(t, " ", "\\ ")
					t = strings.ReplaceAll(t, "#", "\\#")
				}
			case 'p', 'P':
				if match := propertyLong.FindStringSubmatch(body[i:]); match != nil {
					i += len(match[0])
					prop := match[1]
					negated := e == 'P'
					if strings.HasPrefix(prop, "^") {
						prop = prop[1:]
						negated = !negated
					}
					if class, ok := v.scriptClass(prop); ok {
						if !p.utf && !ucp && !v.pcre16() {
							// The Unicode 15 byte engine does not look up script records for Latin-1 bytes.
							class = ""
						}
						switch {
						case inClass && !negated:
							if class != "" {
								t = class
							} else {
								t = `\u0100`
							}
						case negated && class == "":
							t = `(?s:.)`
						case class == "":
							t = `(?!)`
						case negated:
							t = "[^" + class + "]"
						default:
							t = "[" + class + "]"
						}
					} else {
						t = body[a:i]
						if negated != (e == 'P') {
							if negated {
								t = `\P{` + prop + "}"
							} else {
								t = `\p{` + prop + "}"
							}
						}
						if _, ok := unicode.Categories[prop]; ok && !inClass && !negated {
							age := regexAfter16
							if !v.pcre16() {
								age += regexAfter15
							}
							t = "(?:(?![" + age + "])" + t + ")"
						}
					}
				}
			}
			if !inClass {
				atom = len(buf)
			}
			emit(t)
			continue
		}
		if inClass {
			if strings.HasPrefix(body[a:], "[:") {
				k := strings.Index(body[a:], ":]")
				if k >= 0 {
					posix := body[a+2 : a+k]
					i = a + k + 2
					switch posix {
					case "upper":
						if ucp {
							emit(`\p{Lu}`)
						} else {
							emit("A-Z")
						}
					case "lower":
						if ucp {
							emit(`\p{Ll}`)
						} else {
							emit("a-z")
						}
					case "digit":
						if ucp {
							emit(`\p{Nd}`)
						} else {
							emit("0-9")
						}
					case "alpha":
						if ucp {
							emit(`\p{L}`)
						} else {
							emit("A-Za-z")
						}
					case "alnum":
						if ucp {
							emit(`\p{L}\p{N}`)
						} else {
							emit("A-Za-z0-9")
						}
					case "space":
						if ucp {
							emit(unicodeSpace)
						} else {
							emit(asciiSpace)
						}
					default:
						return nil, format.Unsupported("unsupported PCRE POSIX class")
					}
					continue
				}
			}
			emit(body[a:i])
			if c == ']' && a > classStart && (a > classStart+1 || body[classStart] != '^') {
				inClass = false
			}
			continue
		}
		switch c {
		case '[':
			atom = len(buf)
			classStart = i
			inClass = true
			emit("[")
		case '(':
			if strings.HasPrefix(body[a:], "(*") {
				j := strings.IndexByte(body[i:], ')')
				if j < 0 {
					return nil, format.InvalidArgument("unclosed regex verb")
				}
				end := i + j
				verb := body[i+1 : end]
				i = end + 1
				switch {
				case verb == "SKIP" && (strings.HasPrefix(body[i:], "(*FAIL)") || strings.HasPrefix(body[i:], "(*F)")):
					if strings.HasPrefix(body[i:], "(*FAIL)") {
						i += len("(*FAIL)")
					} else {
						i += len("(*F)")
					}
					emit("(?<requestedSkip>)")
				case strings.HasPrefix(verb, "SKIP:"):
				// An unmatched named SKIP is ignored by PCRE.
				case verb == "FAIL" || verb == "F":
					emit("(?!)")
				case strings.HasPrefix(verb, "MARK:"):
				default:
					return nil, format.Unsupported("unsupported PCRE verb " + verb)
				}
				continue
			}
			frame := groupFrame{start: len(buf), branchBase: -1, extended: extended}
			switch {
			case strings.HasPrefix(body[i:], "?x:"):
				i += 3
				extended = true
				emit("(?x:")
			case strings.HasPrefix(body[i:], "?-x:"):
				i += 4
				extended = false
				emit("(?-x:")
			case strings.HasPrefix(body[i:], "?|"):
				frame.branchBase = p.groups
				frame.branchMax = p.groups
				i += 2
				emit("(?:")
			case strings.HasPrefix(body[i:], "?("):
				k := strings.IndexByte(body[i+2:], ')')
				if k < 0 {
					return nil, format.InvalidArgument("unclosed regex conditional")
				}
				i += 3 + k
				emit(body[a:i])
			case strings.HasPrefix(body[i:], "?P<") || strings.HasPrefix(body[i:], "?<") && i+2 < len(body) && body[i+2] != '=' && body[i+2] != '!':
				start := i + 2
				if body[i+1] == 'P' {
					start++
				}
				k := strings.IndexByte(body[start:], '>')
				if k < 0 {
					return nil, format.InvalidArgument("unclosed named group")
				}
				name := body[start : start+k]
				i = start + k + 1
				p.groups++
				if _, ok := p.names[name]; ok && !duplicate {
					return nil, format.InvalidArgument("duplicate named group")
				}
				p.names[name] = append(p.names[name], p.groups)
				emit("(?<" + strconv.Itoa(p.groups) + ">")
			case i < len(body) && body[i] == '?':
				// Emit the extension prefix without treating its punctuation as atoms.
				for _, prefix := range []string{"?:", "?=", "?!", "?<=", "?<!", "?>"} {
					if strings.HasPrefix(body[i:], prefix) {
						i += len(prefix)
						break
					}
				}
				emit(body[a:i])
			case noCapture:
				emit("(?:")
			default:
				p.groups++
				emit("(?<" + strconv.Itoa(p.groups) + ">")
			}
			groups = append(groups, frame)
			atom = -1
		case ')':
			emit(")")
			if len(groups) > 0 {
				frame := groups[len(groups)-1]
				groups = groups[:len(groups)-1]
				atom = frame.start
				extended = frame.extended
				if frame.branchBase >= 0 {
					p.groups = max(p.groups, frame.branchMax)
				}
			}
		case '|':
			if len(groups) > 0 {
				frame := &groups[len(groups)-1]
				if frame.branchBase >= 0 {
					frame.branchMax = max(frame.branchMax, p.groups)
					p.groups = frame.branchBase
				}
			}
			emit("|")
			atom = -1
		case '*', '+', '?', '{':
			q := possessiveTail.FindString(body[a:])
			if c == '{' {
				q = curlyQuant.FindString(body[a:])
			}
			if q == "" || atom < 0 {
				emit(body[a:i])
				continue
			}
			i = a + len(q)
			if i < len(body) && body[i] == '+' {
				i++
				if len(q)+4 > maxExpandedRegexBytes-len(buf) {
					return nil, regexExpansionLimit()
				}
				buf = slices.Insert(reserveRegex(buf, len(q)+4), atom, '(', '?', '>')
				emit(q)
				emit(")")
			} else if i < len(body) && body[i] == '?' {
				i++
				emit(q)
				if !ungreedy {
					emit("?")
				}
			} else {
				emit(q)
				if ungreedy {
					emit("?")
				}
			}
		case '^':
			atom = -1
			if p.crlf && multi {
				emit(`(?:\A|(?<=\r\n))`)
			} else {
				emit("^")
			}
		case '$':
			atom = -1
			if multi && p.crlf {
				emit(`(?=\r\n|\z)`)
			} else if dollar && !multi {
				emit(`\z`)
			} else if p.crlf {
				emit(`(?=\r\n\z|\z)`)
			} else {
				emit("$")
			}
		case '.':
			atom = len(buf)
			if p.crlf && !dotall {
				emit(`(?!\r\n)[\s\S]`)
			} else {
				emit(".")
			}
		default:
			atom = len(buf)
			if c >= 128 {
				_, n := utf8.DecodeRuneInString(body[a:])
				i = a + n
			}
			literal := body[a:i]
			r, _ := utf8.DecodeRuneInString(literal)
			if p.utf && ignore && (!v.pcreAssigned(r) || restricted && (r == 0x212a || r == 0x17f)) {
				emit("(?-i:" + literal + ")")
			} else if p.utf && ignore && restricted && r < 128 && alphaByte(byte(r)) {
				emit("(?-i:[" + string(asciiLower(byte(r))) + string(asciiUpper(byte(r))) + "])")
			} else {
				emit(literal)
			}
		}
	}
	if translationErr != nil {
		return nil, translationErr
	}
	body, err = rewriteRegex(string(buf), namedBack, func(s string) string {
		parts := namedBack.FindStringSubmatch(s)
		for _, name := range parts[1:] {
			if v, ok := p.names[name]; ok {
				return `\k<` + strconv.Itoa(v[0]) + ">"
			}
		}
		return s
	})
	if err != nil {
		return nil, err
	}
	body, err = rewriteRegex(body, hexBrace, func(s string) string {
		n, _ := strconv.ParseUint(s[3:len(s)-1], 16, 32)
		if n <= 0xffff {
			return fmt.Sprintf(`\u%04x`, n)
		}
		return regexp.QuoteMeta(string(rune(n)))
	})
	if err != nil {
		return nil, err
	}
	// The retry expression is the larger of the two compiled patterns.
	wrappers := len(`\G(?:`) + len(`)(?!\G)`)
	if anchored {
		wrappers += len(`\A(?:`) + len(")")
	}
	if len(body) > maxExpandedRegexBytes-wrappers {
		return nil, regexExpansionLimit()
	}
	if anchored {
		body = `\A(?:` + body + ")"
	}
	p.re, err = newRegex(body, opt)
	if err != nil {
		return nil, err
	}
	p.retry, err = newRegex(`\G(?:`+body+`)(?!\G)`, opt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// rewriteRegex performs the final syntax rewrites without allocating a match
// table or appending past the translated-pattern budget.
func rewriteRegex(s string, re *regexp.Regexp, replace func(string) string) (string, error) {
	m := re.FindStringIndex(s)
	if m == nil {
		return s, nil
	}
	var b strings.Builder
	for m != nil {
		fragment := replace(s[m[0]:m[1]])
		if m[0] > maxExpandedRegexBytes-b.Len() || len(fragment) > maxExpandedRegexBytes-b.Len()-m[0] {
			return "", regexExpansionLimit()
		}
		b.WriteString(s[:m[0]])
		b.WriteString(fragment)
		s = s[m[1]:]
		m = re.FindStringIndex(s)
	}
	if len(s) > maxExpandedRegexBytes-b.Len() {
		return "", regexExpansionLimit()
	}
	b.WriteString(s)
	return b.String(), nil
}

func regexRanges(ranges [][2]rune) string {
	var b strings.Builder
	encode := func(r rune) string {
		if r <= 0xffff {
			return fmt.Sprintf(`\u%04x`, r)
		}
		return string(r)
	}
	for _, p := range ranges {
		b.WriteString(encode(p[0]))
		if p[1] != p[0] {
			b.WriteByte('-')
			b.WriteString(encode(p[1]))
		}
	}
	return b.String()
}

var regexAfter15 = regexRanges(unicodeAge16)
var regexAfter16 = regexRanges(unicodeAge17)

func (v Runtime) scriptClass(raw string) (string, bool) {
	norm := strings.NewReplacer("_", "", " ", "", "-", "").Replace(lowerBytes(raw))
	kind, prop, found := strings.Cut(norm, ":")
	if !found {
		kind, prop, found = strings.Cut(norm, "=")
	}
	if !found {
		kind, prop = "scx", norm
	}
	switch kind {
	case "sc", "script", "scx", "scriptextensions":
	default:
		return "", false
	}
	alias, ok := unicodeScriptAlias[prop]
	if !ok {
		return "", false
	}
	base, extra := unicode15Script, unicode15ScriptExtra
	if v.pcre16() {
		base, extra = unicode16Script, unicode16ScriptExtra
	}
	result := base[alias]
	if kind == "scx" || kind == "scriptextensions" {
		result += extra[alias]
	}
	return result, true
}

// RegexCapture is a byte range and value from Str::match or Str::replaceMatches.
// For example, an unmatched group has Offset -1.
type RegexCapture struct {
	// Text is the captured substring from Str::match, for example "ab".
	Text string
	// Offset is the byte index from Str::replaceMatches, or -1 if unmatched.
	Offset int
}

// RegexMatch contains the whole match and indexed and named groups passed by Str::replaceMatches.
// Groups[0], for example, is the full match.
type RegexMatch struct {
	// Groups holds Str::replaceMatches' numeric captures in PCRE order.
	Groups []RegexCapture
	// Named holds Str::replaceMatches' named captures.
	Named map[string]RegexCapture
}

func (p *preparedRegex) walk(s string, visit func(RegexMatch, int) bool) error {
	limits := format.DefaultLimits()
	if err := limits.CheckOutput(len(s)); err != nil {
		return err
	}
	if p.utf && !utf8.ValidString(s) {
		return format.InvalidArgument("invalid UTF-8 regex subject")
	}
	var rs []rune
	var offsets []int
	if p.utf {
		rs = []rune(s)
		offsets = make([]int, 0, len(rs)+1)
		for i := range s {
			offsets = append(offsets, i)
		}
		offsets = append(offsets, len(s))
	} else {
		rs = encodedRunes(s)
	}
	byteAt := func(i int) int {
		if p.utf {
			return offsets[i]
		}
		return i
	}
	start := 0
	retry := false
	deadline := time.Now().Add(500 * time.Millisecond)
	for tries := 0; start <= len(rs); tries++ {
		if tries >= limits.MaxCollectionItems || time.Now().After(deadline) {
			return format.NewError(format.KindLimitExceeded, "regex match budget exceeded")
		}
		re := p.re
		if retry {
			re = p.retry
		}
		m, err := re.FindRunesMatchStartingAt(rs, start)
		if err != nil {
			return format.NewError(format.KindLimitExceeded, err.Error())
		}
		if m == nil {
			if retry {

				start++
				retry = false
				continue
			}
			break
		}
		end := m.Index + m.Length
		if g := m.GroupByName("requestedSkip"); g != nil && len(g.Captures) > 0 {
			start = end
			if start == m.Index {
				start++
			}
			retry = false
			continue
		}
		lo := m.Index
		if g := m.GroupByName("requestedKeep"); g != nil && len(g.Captures) > 0 {
			lo = g.Index
		}
		if lo < start || lo > end {
			return format.Unsupported("regex reset starts outside the current match window")
		}
		out := RegexMatch{Groups: make([]RegexCapture, p.groups+1)}
		out.Groups[0] = RegexCapture{s[byteAt(lo):byteAt(end)], byteAt(lo)}
		for i := 1; i <= p.groups; i++ {
			g := m.GroupByNumber(i)
			v := RegexCapture{Offset: -1}
			if g != nil && len(g.Captures) > 0 {
				a, z := byteAt(g.Index), byteAt(g.Index+g.Length)
				v = RegexCapture{s[a:z], a}
			}
			out.Groups[i] = v
		}
		if len(p.names) > 0 {
			out.Named = map[string]RegexCapture{}
			last := len(out.Groups) - 1
			for last > 0 && out.Groups[last].Offset < 0 {
				last--
			}
			for n, ids := range p.names {
				present := false
				for _, i := range ids {
					if i <= last {
						present = true
					}
					if out.Groups[i].Offset >= 0 {
						out.Named[n] = out.Groups[i]
					}
				}
				if _, ok := out.Named[n]; !ok && present {
					out.Named[n] = RegexCapture{Offset: -1}
				}
			}
		}
		if !visit(out, byteAt(end)) {
			break
		}
		start = end
		retry = lo == end
	}
	return nil
}
func selectedMatch(m RegexMatch) string {
	if len(m.Groups) > 1 {
		return m.Groups[1].Text
	}
	return m.Groups[0].Text
}

// Match implements Str::match. For example, Match("/(b)/", "abc") returns "b", nil.
func Match(pattern, s string) (string, error) { return PHP84.Match(pattern, s) }

// Match implements Str::match for the selected runtime, for example PHP85.Match("/b/", "abc").
func (v Runtime) Match(pattern, s string) (string, error) {
	p, e := v.compilePHP(pattern)
	if e != nil {
		return "", e
	}
	got := ""
	e = p.walk(s, func(m RegexMatch, _ int) bool {
		got = m.Groups[0].Text
		if len(m.Groups) > 1 && m.Groups[1].Offset >= 0 {
			got = m.Groups[1].Text
		} else if len(m.Groups) > 2 {
			for _, g := range m.Groups[2:] {
				if g.Offset >= 0 {
					got = ""
					break
				}
			}
		}
		return false
	})
	return got, e
}

// MatchAll implements Str::matchAll. For example, MatchAll("/[ab]/", "abc") returns ["a", "b"], nil.
func MatchAll(pattern, s string) ([]string, error) { return PHP84.MatchAll(pattern, s) }

// MatchAll implements Str::matchAll for the selected runtime, for example PHP85.MatchAll("/b/", "abc").
func (v Runtime) MatchAll(pattern, s string) ([]string, error) {
	p, e := v.compilePHP(pattern)
	if e != nil {
		return nil, e
	}
	out := []string{}
	bytes := 0
	var growth error
	limits := format.DefaultLimits()
	e = p.walk(s, func(m RegexMatch, _ int) bool {
		item := selectedMatch(m)
		growth = limits.CheckGrowth(bytes, len(item))
		if growth != nil {
			return false
		}
		bytes += len(item)
		out = append(out, item)
		return true
	})
	if e != nil {
		return nil, e
	}
	if growth != nil {
		return nil, growth
	}
	return out, nil
}

// IsMatch implements Str::isMatch. For example, IsMatch("/b/", "abc") returns true, nil.
func IsMatch(pattern, s string) (bool, error) { return PHP84.IsMatch(pattern, s) }

// IsMatch implements Str::isMatch for the selected runtime, for example PHP85.IsMatch("/b/", "abc").
func (v Runtime) IsMatch(pattern, s string) (bool, error) {
	p, e := v.compilePHP(pattern)
	if e != nil {
		return false, e
	}
	ok := false
	e = p.walk(s, func(RegexMatch, int) bool { ok = true; return false })
	return ok, e
}

// Test implements Stringable::test and Str::isMatch. For example, Test("/b/", "abc") returns true, nil.
func Test(pattern, s string) (bool, error) { return IsMatch(pattern, s) }

// IsMatchAny implements the list form of Str::isMatch. For example, IsMatchAny([]string{"/x/", "/b/"}, "abc") returns true, nil.
func IsMatchAny(patterns []string, s string) (bool, error) {
	var first error
	for _, p := range patterns {
		ok, err := IsMatch(p, s)
		if ok {
			return true, nil
		}
		if first == nil {
			first = err
		}
	}
	return false, first
}
func (v Runtime) replacePattern(pattern, s string, limit int, replace func(RegexMatch, func(string) bool) bool) (string, error) {
	p, e := v.compilePHP(pattern)
	if e != nil {
		return "", e
	}
	if limit == 0 {
		return s, nil
	}
	var b strings.Builder
	copied, n := 0, 0
	var growth error
	lim := format.DefaultLimits()
	emit := func(fragment string) bool {
		growth = lim.CheckGrowth(b.Len(), len(fragment))
		if growth != nil {
			return false
		}
		b.WriteString(fragment)
		return true
	}
	e = p.walk(s, func(m RegexMatch, end int) bool {
		a := m.Groups[0].Offset
		if !emit(s[copied:a]) || !replace(m, emit) {
			return false
		}
		copied = end
		n++
		return limit < 0 || n < limit
	})
	if e != nil {
		return "", e
	}
	if growth != nil {
		return "", growth
	}
	if e = lim.CheckGrowth(b.Len(), len(s)-copied); e != nil {
		return "", e
	}
	b.WriteString(s[copied:])
	return b.String(), nil
}

// ReplaceMatches implements Str::replaceMatches. For example, ReplaceMatches("/[ab]/", "x", "abc") returns "xxc", nil.
func ReplaceMatches(pattern, replacement, s string, limit ...int) (string, error) {
	return PHP84.ReplaceMatches(pattern, replacement, s, limit...)
}

// ReplaceMatches implements Str::replaceMatches for the selected runtime, for example PHP85.ReplaceMatches("/b/", "x", "abc").
func (v Runtime) ReplaceMatches(pattern, replacement, s string, limit ...int) (string, error) {
	return v.replacePattern(pattern, s, arg(limit, -1), func(m RegexMatch, emit func(string) bool) bool {
		return streamReplacement(replacement, func(i int) string {
			if i < len(m.Groups) {
				return m.Groups[i].Text
			}
			return ""
		}, emit)
	})
}

// ReplaceMatchesFunc implements the callback form of Str::replaceMatches. For example,
// ReplaceMatchesFunc("/x/", "x", func(m RegexMatch) string { return Upper(m.Groups[0].Text) }) returns "X", nil.
func ReplaceMatchesFunc(pattern, s string, callback func(RegexMatch) string, limit ...int) (string, error) {
	return PHP84.ReplaceMatchesFunc(pattern, s, callback, limit...)
}

// ReplaceMatchesFunc implements Str::replaceMatches with a callback for the selected runtime.
func (v Runtime) ReplaceMatchesFunc(pattern, s string, callback func(RegexMatch) string, limit ...int) (string, error) {
	return v.replacePattern(pattern, s, arg(limit, -1), func(m RegexMatch, emit func(string) bool) bool {
		return emit(callback(m))
	})
}

// ReplaceMatchesMany implements the array form of Str::replaceMatches. For example,
// ReplaceMatchesMany([]string{"/a/","/b/"}, []string{"b","c"}, "aba") returns "ccc", nil.
func ReplaceMatchesMany(patterns, replacements []string, s string, limit ...int) (string, error) {
	return PHP84.ReplaceMatchesMany(patterns, replacements, s, limit...)
}

// ReplaceMatchesMany implements Str::replaceMatches with multiple patterns for the selected runtime.
func (v Runtime) ReplaceMatchesMany(patterns, replacements []string, s string, limit ...int) (string, error) {
	var err error
	for i, p := range patterns {
		replacement := ""
		if i < len(replacements) {
			replacement = replacements[i]
		}
		s, err = v.ReplaceMatches(p, replacement, s, limit...)
		if err != nil {
			return "", err
		}
	}
	return s, nil
}

// SplitPart is a Stringable::split result and its byte offset, for example SplitPart{Text: "b", Offset: 2}.
type SplitPart struct {
	// Text is the Stringable::split field, for example "b".
	Text string
	// Offset is the Stringable::split byte offset, or -1 for an unmatched capture.
	Offset int
}

// SplitRegex implements Stringable::split with a PCRE pattern. For example,
// SplitRegex("/,/", "a,b", -1, 0) produces two fields.
func SplitRegex(pattern, s string, limit, flags int) ([]SplitPart, error) {
	return SplitRegexWithLimits(pattern, s, limit, flags, format.DefaultLimits())
}

// SplitRegexWithLimits implements PHP preg_split with output byte and item
// ceilings. For example, a two-item limit allows splitting "a,b" on /,/.
func SplitRegexWithLimits(pattern, s string, limit, flags int, lim format.Limits) ([]SplitPart, error) {
	p, e := compilePHP(pattern)
	if e != nil {
		return nil, e
	}
	if p.utf && !utf8.ValidString(s) {
		return nil, format.InvalidArgument("invalid UTF-8 regex subject")
	}
	out := []SplitPart{}
	copied, n := 0, 0
	var growth error
	bytes := 0
	emit := func(text string, offset int) bool {
		if text == "" && flags&1 != 0 {
			return false
		}
		if len(out) >= lim.MaxCollectionItems {
			growth = format.NewError(format.KindLimitExceeded, "regex split item limit exceeded")
			return false
		}
		growth = lim.CheckGrowth(bytes, len(text))
		if growth != nil {
			return false
		}
		bytes += len(text)
		out = append(out, SplitPart{text, offset})
		return true
	}
	if limit >= 2 || limit == 0 || limit == -1 {
		e = p.walk(s, func(m RegexMatch, z int) bool {
			a := m.Groups[0].Offset
			if emit(s[copied:a], copied) {
				n++
			}
			if growth != nil {
				return false
			}
			if flags&2 != 0 {
				last := len(m.Groups) - 1
				for last > 0 && m.Groups[last].Offset < 0 {
					last--
				}
				for _, g := range m.Groups[1 : last+1] {
					emit(g.Text, g.Offset)
					if growth != nil {
						return false
					}
				}
			}
			copied = z
			return limit <= 0 || n < limit-1
		})
	}
	if e != nil {
		return nil, e
	}
	if growth != nil {
		return nil, growth
	}
	emit(s[copied:], copied)
	return out, growth
}
