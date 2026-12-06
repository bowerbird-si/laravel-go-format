package php

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"strings"

	format "github.com/bowerbird-si/laravel-go-format"
)

// Addslashes implements PHP addslashes(), escaping quotes, backslashes and NUL.
func Addslashes(s string) string { return escapeBytes(s, "'\"\\\x00", true) }

// Stripslashes implements PHP stripslashes(), e.g. Stripslashes(`\'`) gives a quote.
func Stripslashes(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b == '\\' {
			i++
			if i == len(s) {
				break
			}
			b = s[i]
			if b == '0' {
				b = 0
			}
		}
		out.WriteByte(b)
	}
	return out.String()
}

// Quotemeta implements PHP quotemeta(), e.g. Quotemeta("a.b") gives `a\.b`.
func Quotemeta(s string) string { return escapeBytes(s, `.\+*?[^]$()`, false) }
func escapeBytes(s, chars string, nul bool) string {
	var out strings.Builder
	for i := 0; i < len(s); i++ {
		b := s[i]
		if strings.IndexByte(chars, b) >= 0 {
			out.WriteByte('\\')
		}
		if nul && b == 0 {
			b = '0'
		}
		out.WriteByte(b)
	}
	return out.String()
}

// QueryEncoding is the PHP http_build_query() encoding mode, e.g. QueryRFC3986.
type QueryEncoding int64

const (
	// QueryRFC1738 is PHP PHP_QUERY_RFC1738, representing spaces as +.
	QueryRFC1738 QueryEncoding = 1
	// QueryRFC3986 is PHP PHP_QUERY_RFC3986, representing spaces as %20.
	QueryRFC3986 QueryEncoding = 2
)

// QueryEncodingFromPHP converts PHP query modes, treating any value other than 2 as RFC 1738.
func QueryEncodingFromPHP(n int64) QueryEncoding {
	if n == 2 {
		return QueryRFC3986
	}
	return QueryRFC1738
}

// Urlencode implements PHP urlencode(), e.g. Urlencode("a b~") gives "a+b%7E".
func Urlencode(s string) string { return urlEncode(s, QueryRFC1738) }

// Rawurlencode implements PHP rawurlencode(), e.g. Rawurlencode("a b~") gives "a%20b~".
func Rawurlencode(s string) string { return urlEncode(s, QueryRFC3986) }
func urlEncode(s string, mode QueryEncoding) string {
	var out strings.Builder
	const h = "0123456789ABCDEF"
	for i := 0; i < len(s); i++ {
		b := s[i]
		switch {
		case isAlnum(b) || b == '-' || b == '_' || b == '.' || b == '~' && mode == QueryRFC3986:
			out.WriteByte(b)
		case b == ' ' && mode != QueryRFC3986:
			out.WriteByte('+')
		default:
			out.WriteByte('%')
			out.WriteByte(h[b>>4])
			out.WriteByte(h[b&15])
		}
	}
	return out.String()
}

// Urldecode implements PHP urldecode(), replacing + with space and decoding valid percent bytes.
func Urldecode(s string) []byte { return urlDecode(s, true) }

// Rawurldecode implements PHP rawurldecode(), without replacing +.
func Rawurldecode(s string) []byte { return urlDecode(s, false) }
func urlDecode(s string, plusSpace bool) []byte {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b == '%' && len(s)-i >= 3 {
			a, b := hexDigit(s[i+1]), hexDigit(s[i+2])
			if a >= 0 && b >= 0 {
				out = append(out, byte(a*16+b))
				i += 2
				continue
			}
		}
		if b == '+' && plusSpace {
			b = ' '
		}
		out = append(out, b)
	}
	return out
}
func hexDigit(b byte) int {
	switch {
	case b >= '0' && b <= '9':
		return int(b - '0')
	case asciiLower(b) >= 'a' && asciiLower(b) <= 'f':
		return int(asciiLower(b)-'a') + 10
	}
	return -1
}

// HTTPBuildQuery implements PHP http_build_query() with RFC 1738 encoding and & separators.
func HTTPBuildQuery(data any) (string, error) { return HTTPBuildQueryWith(data, "", "&", QueryRFC1738) }

// HTTPBuildQueryWith implements PHP http_build_query() with explicit prefix, separator and encoding.
func HTTPBuildQueryWith(data any, prefix, separator string, mode QueryEncoding) (string, error) {
	v, err := TryValue(data)
	if err != nil {
		return "", err
	}
	if v.Array() == nil {
		return "", format.NewError(format.KindTypeError, fmt.Sprintf("http_build_query(): Argument #1 ($data) must be of type array, %s given", phpType(v)))
	}
	var out strings.Builder
	lim := format.DefaultLimits()
	ancestors := map[*PhpArray]bool{v.Array(): true}
	var add func(PhpValue, string, int) error
	add = func(v PhpValue, path string, depth int) error {
		switch v.Kind() {
		case KindNull:
			return nil
		case KindArray, KindObject:
			a := v.Array()
			if ancestors[a] {
				return nil
			}
			if e := format.CheckArrayDepth(depth); e != nil {
				return e
			}
			ancestors[a] = true
			for _, item := range a.entries {
				k := urlEncode(item.Key.String(), mode)
				if e := lim.CheckGrowth(len(path)+6, len(k)); e != nil {
					return e
				}
				if e := add(item.Value, path+"%5B"+k+"%5D", depth+1); e != nil {
					return e
				}
			}
			delete(ancestors, a)
		default:
			sep := ""
			if out.Len() != 0 {
				sep = separator
			}
			s := Strval(v)
			if v.Kind() == KindBool && !Boolval(v) {
				s = "0"
			}
			s = urlEncode(s, mode)
			for _, p := range []string{sep, path, "=", s} {
				if e := lim.CheckGrowth(out.Len(), len(p)); e != nil {
					return e
				}
				out.WriteString(p)
			}
		}
		return nil
	}
	for _, item := range v.Array().entries {
		path := urlEncode(item.Key.String(), mode)
		if item.Key.IsInt() {
			path = prefix + path
		}
		if e := add(item.Value, path, 1); e != nil {
			return "", e
		}
	}
	return out.String(), nil
}

type bytesOrString interface{ ~string | ~[]byte }

// Base64Encode implements PHP base64_encode(), accepting a byte slice or string.
func Base64Encode[T bytesOrString](s T) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// Base64Decode implements PHP base64_decode() in non-strict mode, ignoring stray bytes.
func Base64Decode(s string) []byte { return Base64DecodeBytes([]byte(s)) }

// Base64DecodeBytes implements non-strict PHP base64_decode() for an arbitrary byte string.
func Base64DecodeBytes(s []byte) []byte { out, _ := decodeBase64(s, false); return out }

// Base64DecodeWith implements PHP base64_decode() with strictness, returning false for invalid input.
func Base64DecodeWith(s string, strict bool) ([]byte, bool) { return decodeBase64([]byte(s), strict) }
func decodeBase64(s []byte, strict bool) ([]byte, bool) {
	out := make([]byte, 0, len(s)/4*3)
	var partial byte
	var bits uint
	pad, digits := 0, 0
	for _, b := range s {
		var d byte
		switch {
		case b >= 'A' && b <= 'Z':
			d = b - 'A'
		case b >= 'a' && b <= 'z':
			d = b - 'a' + 26
		case b >= '0' && b <= '9':
			d = b - '0' + 52
		case b == '+':
			d = 62
		case b == '/':
			d = 63
		case b == '=':
			pad++
			continue
		case b == ' ' || b == '\t' || b == '\r' || b == '\n':
			continue
		default:
			if strict {
				return nil, false
			}
			continue
		}
		if strict && pad != 0 {
			return nil, false
		}
		digits++
		if bits >= 2 {
			out = append(out, partial<<(8-bits)|d>>(bits-2))
			bits -= 2
		} else {
			bits += 6
		}
		partial = d
	}
	if strict && (digits%4 == 1 || pad != 0 && (pad > 2 || (digits+pad)%4 != 0)) {
		return nil, false
	}
	return out, true
}

// Bin2hex implements PHP bin2hex(), e.g. Bin2hex("é") gives "c3a9".
func Bin2hex[T bytesOrString](s T) string { return hex.EncodeToString([]byte(s)) }

// CRC32 implements PHP crc32() as an unsigned checksum, e.g. CRC32("123456789").
func CRC32[T bytesOrString](s T) uint32 { return crc32.ChecksumIEEE([]byte(s)) }
