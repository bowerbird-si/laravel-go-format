package str

import (
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
)

type mbEncoding struct {
	width int
	utf16 bool
	order byte
	table *[256]byte
}

func parseEncoding(name, argument string) (mbEncoding, error) {
	name = Before(name, "\x00")
	n := lowerBytes(name)
	switch n {
	case "utf-8", "utf8":
		return mbEncoding{}, nil
	case "utf-16", "utf16":
		return mbEncoding{width: 2, utf16: true, order: 'd'}, nil
	case "utf-16be":
		return mbEncoding{width: 2, utf16: true}, nil
	case "utf-16le":
		return mbEncoding{width: 2, utf16: true, order: 'l'}, nil
	case "ucs-2", "iso-10646-ucs-2", "ucs2", "unicode":
		return mbEncoding{width: 2, order: 'd'}, nil
	case "ucs-2be", "byte2be":
		return mbEncoding{width: 2}, nil
	case "ucs-2le", "byte2le":
		return mbEncoding{width: 2, order: 'l'}, nil
	case "utf-32", "utf32", "ucs-4", "iso-10646-ucs-4", "ucs4":
		return mbEncoding{width: 4, order: 'd'}, nil
	case "utf-32be", "ucs-4be", "byte4be":
		return mbEncoding{width: 4}, nil
	case "utf-32le", "ucs-4le", "byte4le":
		return mbEncoding{width: 4, order: 'l'}, nil
	}
	if table, ok := singleByteEncoding(n); ok {
		return mbEncoding{width: 1, table: table}, nil
	}
	if _, ok := slices.BinarySearch(knownEncodingNames, n); ok {
		return mbEncoding{}, format.Unsupported(fmt.Sprintf("encoding %q is unsupported", name))
	}
	return mbEncoding{}, format.InvalidArgument(fmt.Sprintf(`%s ($encoding) must be a valid encoding, "%s" given`, argument, name))
}

const invalidPoint = rune(-1)

func (e mbEncoding) points(s string) []rune {
	if e.width == 0 {
		return []rune(s)
	}
	out := make([]rune, 0, len(s)/e.width+1)
	if e.width == 1 {
		for i := 0; i < len(s); i++ {
			b := s[i]
			if e.table != nil {
				b = e.table[b]
			}
			out = append(out, rune(b))
		}
		return out
	}
	var order interface {
		binary.ByteOrder
		binary.AppendByteOrder
	} = binary.BigEndian
	if e.order == 'l' {
		order = binary.LittleEndian
	}
	if e.order == 'd' {
		be, le := "\xfe\xff", "\xff\xfe"
		if e.width == 4 {
			be, le = "\x00\x00\xfe\xff", "\xff\xfe\x00\x00"
		}
		switch {
		case strings.HasPrefix(s, be):
			s = s[e.width:]
		case strings.HasPrefix(s, le):
			s = s[e.width:]
			order = binary.LittleEndian
		}
	}
	for len(s) >= e.width {
		var r rune
		if e.width == 4 {
			r = rune(order.Uint32([]byte(s[:4])))
		} else {
			r = rune(order.Uint16([]byte(s[:2])))
		}
		s = s[e.width:]
		if e.utf16 && r >= 0xd800 && r <= 0xdbff && len(s) >= 2 {
			second := rune(order.Uint16([]byte(s[:2])))
			if second >= 0xdc00 && second <= 0xdfff {
				r = utf16.DecodeRune(r, second)
				s = s[2:]
			}
		}
		if !utf8.ValidRune(r) {
			r = invalidPoint
		}
		out = append(out, r)
	}
	if s != "" {
		out = append(out, invalidPoint)
	}
	return out
}

// LengthEncoded implements Str::length with an explicit encoding. For example,
// LengthEncoded("é", "8bit") returns 2, nil.
func LengthEncoded(s, encoding string) (int, error) {
	e, err := parseEncoding(encoding, "mb_strlen(): Argument #2")
	if err != nil {
		return 0, err
	}
	if e.width == 0 {
		return Length(s), nil
	}
	if e.utf16 {
		return len(e.points(s)), nil
	}
	return len(s) / e.width, nil
}

// SubstrEncoded implements Str::substr with an explicit encoding. For example,
// SubstrEncoded("é", "8bit", 1) returns "\xa9", nil.
func SubstrEncoded(s, encoding string, offset int, length ...int) (string, error) {
	e, err := parseEncoding(encoding, "mb_substr(): Argument #4")
	if err != nil {
		return "", err
	}
	if e.width == 0 {
		return Substr(s, offset, length...), nil
	}
	if e.utf16 {
		points := e.points(s)
		a := clampedOffset(offset, len(points))
		z := sliceEnd(a, len(points), length)
		var order interface {
			binary.ByteOrder
			binary.AppendByteOrder
		} = binary.BigEndian
		if e.order == 'l' {
			order = binary.LittleEndian
		}
		b := make([]byte, 0, (z-a)*2)
		for _, r := range points[a:z] {
			if r == invalidPoint {
				r = '?'
			}
			if r <= 0xffff {
				b = order.AppendUint16(b, uint16(r))
			} else {
				x, y := utf16.EncodeRune(r)
				b = order.AppendUint16(b, uint16(x))
				b = order.AppendUint16(b, uint16(y))
			}
		}
		return string(b), nil
	}
	size := len(s) / e.width
	a := len(s)
	if offset >= 0 && offset <= size {
		a = offset * e.width
	} else if offset < 0 {
		a = clampedOffset(offset, size) * e.width
	}
	z := len(s)
	if len(length) > 0 {
		n := length[0]
		if n < 0 {
			z = max(a, clampedOffset(n, size)*e.width)
		} else if n <= (len(s)-a)/e.width {
			z = a + n*e.width
		}
	}
	return s[a:z], nil
}
func findUnits(s, n []rune, start int) int {
	if len(n) == 0 {
		return start
	}
	if len(n) > len(s)-start {
		return -1
	}
	prefix := make([]int, len(n))
	k := 0
	for i := 1; i < len(n); i++ {
		for k > 0 && n[i] != n[k] {
			k = prefix[k-1]
		}
		if n[i] == n[k] {
			k++
		}
		prefix[i] = k
	}
	k = 0
	for i := start; i < len(s); i++ {
		for k > 0 && s[i] != n[k] {
			k = prefix[k-1]
		}
		if s[i] == n[k] {
			k++
		}
		if k == len(n) {
			return i - k + 1
		}
	}
	return -1
}

// PositionEncoded implements Str::position with an explicit encoding. For example,
// PositionEncoded("éa", "a", "8bit", 0) returns 2, true, nil.
func PositionEncoded(s, needle, encoding string, offset int) (int, bool, error) {
	e, err := parseEncoding(encoding, "mb_strpos(): Argument #4")
	if err != nil {
		return 0, false, err
	}
	if e.width == 0 {
		return Position(s, needle, offset)
	}
	if e.width == 1 && e.table == nil {
		a, ok := signedOffset(offset, len(s))
		if !ok {
			return 0, false, format.InvalidArgument("mb_strpos(): Argument #3 ($offset) must be contained in argument #1 ($haystack)")
		}
		pos := strings.Index(s[a:], needle)
		return a + pos, pos >= 0, nil
	}
	p, n := e.points(s), e.points(needle)
	a, ok := signedOffset(offset, len(p))
	if !ok {
		return 0, false, format.InvalidArgument("mb_strpos(): Argument #3 ($offset) must be contained in argument #1 ($haystack)")
	}
	i := findUnits(p, n, a)
	return i, i >= 0, nil
}
