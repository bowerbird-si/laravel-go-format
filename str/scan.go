package str

import (
	"math"
	"strconv"
	"strings"

	format "github.com/bowerbird-si/laravel-go-format"
)

type scanToken struct {
	kind, lit   byte
	slot, width int
	set         string
}

func leadingSpace(s string) int {
	n := 0
	for n < len(s) && format.IsPHPWhitespace(s[n]) {
		n++
	}
	return n
}
func scanDecimal(s string) (int, bool, string) {
	n := 0
	for n < len(s) && digitByte(s[n]) {
		n++
	}
	if n == 0 {
		return 0, false, s
	}
	v, e := strconv.Atoi(s[:n])
	if e != nil {
		v = math.MaxInt
	}
	return v, true, s[n:]
}
func scanTokens(s string) ([]scanToken, int, error) {
	var tokens []scanToken
	assigned := map[int]bool{}
	numbered := -1
	slots := 0
	limits := format.DefaultLimits()
	bad := func(reason string) ([]scanToken, int, error) { return nil, 0, format.InvalidArgument(reason) }
	for len(s) > 0 {
		if len(tokens) >= limits.MaxCollectionItems {
			return nil, 0, format.NewError(format.KindLimitExceeded, "scan token limit exceeded")
		}
		c := s[0]
		s = s[1:]
		if format.IsPHPWhitespace(c) {
			tokens = append(tokens, scanToken{kind: ' '})
			s = s[leadingSpace(s):]
			continue
		}
		if c != '%' || strings.HasPrefix(s, "%") {
			tokens = append(tokens, scanToken{lit: c})
			if c == '%' {
				s = s[1:]
			}
			continue
		}
		suppressed := strings.HasPrefix(s, "*")
		if suppressed {
			s = s[1:]
		}
		width, hasWidth, rest := scanDecimal(s)
		s = rest
		position := -1
		if hasWidth && !suppressed && strings.HasPrefix(s, "$") {
			if width < 1 || width > 255 {
				return bad(`"%n$" argument index out of range`)
			}
			position = width - 1
			width, _, s = scanDecimal(s[1:])
		}
		if len(s) > 0 && strings.ContainsRune("hlL", rune(s[0])) {
			s = s[1:]
		}
		if len(s) == 0 {
			return bad(`Bad scan conversion character "`)
		}
		c = s[0]
		s = s[1:]
		set := ""
		switch c {
		case 'd', 'D', 'i', 'u', 'o', 'x', 'X', 'e', 'E', 'f', 'g', 'c', 's', 'n':
		case '[':
			start := 0
			if strings.HasPrefix(s, "^") {
				start++
			}
			if start < len(s) && s[start] == ']' {
				start++
			}
			i := strings.IndexByte(s[start:], ']')
			if i < 0 {
				return bad("Unmatched [ in format string")
			}
			set = s[:start+i]
			s = s[start+i+1:]
		default:
			return bad(`Bad scan conversion character "` + string([]byte{c}) + `"`)
		}
		slot := -1
		if !suppressed {
			mode := 0
			if position >= 0 {
				mode = 1
			}
			if numbered >= 0 && numbered != mode {
				return bad(`cannot mix "%" and "%n$" conversion specifiers`)
			}
			numbered = mode
			slot = slots
			if position >= 0 {
				slot = position
			}
			if assigned[slot] {
				return bad(`Variable is assigned by multiple "%n$" conversion specifiers`)
			}
			assigned[slot] = true
			slots = max(slots, slot+1)
		}
		if width == 0 {
			width = math.MaxInt
			if c == 'c' {
				width = 1
			}
		}
		tokens = append(tokens, scanToken{kind: c, slot: slot, width: width, set: set})
	}
	return tokens, slots, nil
}
func scanSet(s string) [256]bool {
	var set [256]bool
	neg := strings.HasPrefix(s, "^")
	if neg {
		s = s[1:]
		for i := range set {
			set[i] = true
		}
	}
	for i := 0; i < len(s); i++ {
		if i+2 < len(s) && s[i+1] == '-' {
			if s[i+2] != '-' || i+3 < len(s) {
				a, z := int(s[i]), int(s[i+2])
				for j := min(a, z); j <= max(a, z); j++ {
					set[j] = !neg
				}
			}
			i++
			continue
		}
		set[s[i]] = !neg
	}
	return set
}
func scanInteger(s string, kind byte) (int, any) {
	sign := 0
	neg := strings.HasPrefix(s, "-")
	if neg || strings.HasPrefix(s, "+") {
		sign = 1
	}
	digits := s[sign:]
	hex := len(digits) >= 3 && digits[0] == '0' && asciiLower(digits[1]) == 'x' && hexByte(digits[2])
	radix := uint64(10)
	switch {
	case kind == 'x' || kind == 'X' || kind == 'i' && hex:
		radix = 16
	case kind == 'o' || kind == 'i' && strings.HasPrefix(digits, "0"):
		radix = 8
	}
	prefix := 0
	if radix == 16 && hex {
		prefix = 2
	}
	n, v, ok := format.RadixPrefix(digits[prefix:], radix)
	if n == 0 {
		return 0, nil
	}
	if kind == 'u' {
		if !ok {
			v = math.MaxUint64
		} else if neg {
			v = -v
		}
		if v > math.MaxInt64 {
			return n + sign + prefix, strconv.FormatUint(v, 10)
		}
		return n + sign + prefix, int64(v)
	}
	return n + sign + prefix, format.SignedMagnitude(v, ok, neg)
}
func scan(input, pattern string) ([]any, error) {
	s := Before(input, "\x00")
	pattern = Before(pattern, "\x00")
	tokens, slots, err := scanTokens(pattern)
	if err != nil {
		return nil, err
	}
	out := make([]any, slots)
	used := 0
	converted := false
	bytes := 0
	limits := format.DefaultLimits()
	for _, t := range tokens {
		switch t.kind {
		case ' ':
			used += leadingSpace(s[used:])
			continue
		case 0:
			if used < len(s) && s[used] == t.lit {
				used++
				continue
			}
			if used == len(s) && !converted {
				out = out[:0]
			}
			return out, nil
		case 'n':
			if t.slot >= 0 {
				out[t.slot] = int64(used)
			}
			converted = true
			continue
		}
		if t.kind != 'c' && t.kind != '[' {
			used += leadingSpace(s[used:])
		}
		rest := s[used:]
		if rest == "" {
			if !converted {
				out = out[:0]
			}
			break
		}
		rest = rest[:min(len(rest), t.width)]
		n := 0
		var v any
		switch t.kind {
		case 'c', 's', '[':
			if t.kind == '[' {
				set := scanSet(t.set)
				for n < len(rest) && set[rest[n]] {
					n++
				}
			} else {
				for n < len(rest) && !format.IsPHPWhitespace(rest[n]) {
					n++
				}
			}
			if n > 0 || t.kind == 'c' {
				v = rest[:n]
			}
		case 'e', 'E', 'f', 'g':
			p, ok := format.NumericPrefix(rest[:min(63, len(rest))])
			if ok {
				n = len(p)
				f, _ := strconv.ParseFloat(p, 64)
				v = f
			}
		default:
			n, v = scanInteger(rest[:min(63, len(rest))], t.kind)
		}
		if v == nil {
			break
		}
		if t.slot >= 0 {
			if x, ok := v.(string); ok {
				if err := limits.CheckGrowth(bytes, len(x)); err != nil {
					return nil, err
				}
				bytes += len(x)
			}
			out[t.slot] = v
		}
		used += n
		converted = true
	}
	return out, nil
}
