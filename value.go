package format

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// PhpNumber holds a PHP int (64-bit signed) or float (IEEE 754 float64).
//
// PHP formats integers and floats differently (for example, number_format on
// 9007199254740993 keeps every digit for an integer but cannot for a float64),
// so functions accepting PHP numbers preserve the distinction.
type PhpNumber struct {
	isFloat bool
	intVal  int64
	fltVal  float64
}

// Int constructs an integer PhpNumber.
func Int(v int64) PhpNumber {
	return PhpNumber{intVal: v}
}

// Float constructs a floating-point PhpNumber.
func Float(v float64) PhpNumber {
	return PhpNumber{isFloat: true, fltVal: v}
}

// Uint64 converts an unsigned 64-bit integer to PhpNumber, overflowing above MaxInt64 to float64 like PHP.
func Uint64(v uint64) PhpNumber {
	if v <= math.MaxInt64 {
		return Int(int64(v))
	}
	return Float(float64(v))
}

// IsInt reports whether n holds a PHP int.
func (n PhpNumber) IsInt() bool { return !n.isFloat }

// IsFloat reports whether n holds a PHP float.
func (n PhpNumber) IsFloat() bool { return n.isFloat }

// Int64 returns the integer value when IsInt is true.
func (n PhpNumber) Int64() int64 { return n.intVal }

// Float64 returns the numeric value as float64, matching PHP conversion.
func (n PhpNumber) Float64() float64 {
	if n.isFloat {
		return n.fltVal
	}
	return float64(n.intVal)
}

// String formats n for Go debugging (use php.Echo for PHP's echo formatting).
func (n PhpNumber) String() string {
	if n.isFloat {
		return fmt.Sprintf("%v", n.fltVal)
	}
	return strconv.FormatInt(n.intVal, 10)
}

// IsPHPWhitespace reports whether b is ASCII whitespace recognized by PHP numeric parsing.
func IsPHPWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\x0b' || b == '\x0c'
}

func trimPHPWhitespace(s string) string {
	start := 0
	for start < len(s) && IsPHPWhitespace(s[start]) {
		start++
	}
	end := len(s)
	for end > start && IsPHPWhitespace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func trimStartPHPWhitespace(s string) string {
	start := 0
	for start < len(s) && IsPHPWhitespace(s[start]) {
		start++
	}
	return s[start:]
}

// NumericPrefix returns the longest leading PHP decimal numeric prefix after skipping PHP whitespace.
func NumericPrefix(input string) (string, bool) {
	s := trimStartPHPWhitespace(input)
	if len(s) == 0 {
		return "", false
	}
	i := 0
	if s[0] == '+' || s[0] == '-' {
		i = 1
	}
	intEnd := scanDigits(s, i)
	hasDigits := intEnd != i
	i = intEnd
	if i < len(s) && s[i] == '.' {
		fracStart := i + 1
		i = scanDigits(s, fracStart)
		if i != fracStart {
			hasDigits = true
		}
	}
	if !hasDigits {
		return "", false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		expStart := i + 1
		if expStart < len(s) && (s[expStart] == '+' || s[expStart] == '-') {
			expStart++
		}
		expEnd := scanDigits(s, expStart)
		if expEnd != expStart {
			i = expEnd
		}
	}
	return s[:i], true
}

func scanDigits(s string, start int) int {
	i := start
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i
}

// FromNumericString parses a PHP numeric string following PHP's is_numeric() rules.
// Integer-looking strings fitting in int64 become Int (except MinInt64 with trailing PHP whitespace,
// which PHP parses as float64); fractions, exponents, and out-of-range integers become Float.
func FromNumericString(input string) (PhpNumber, bool) {
	trimmed := trimPHPWhitespace(input)
	prefix, ok := NumericPrefix(trimmed)
	if !ok || len(prefix) != len(trimmed) {
		return PhpNumber{}, false
	}
	if !strings.ContainsAny(prefix, ".eE") {
		neg := false
		digits := prefix
		if len(digits) > 0 && (digits[0] == '+' || digits[0] == '-') {
			neg = digits[0] == '-'
			digits = digits[1:]
		}
		for len(digits) > 0 && digits[0] == '0' {
			digits = digits[1:]
		}
		if len(digits) == 0 {
			return Int(0), true
		}
		if len(digits) <= 19 {
			var mag uint64
			for i := 0; i < len(digits); i++ {
				mag = mag*10 + uint64(digits[i]-'0')
			}
			if !neg && mag <= math.MaxInt64 {
				return Int(int64(mag)), true
			}
			if neg && mag <= uint64(math.MaxInt64)+1 {
				if mag == uint64(math.MaxInt64)+1 {
					endsWS := len(input) > 0 && IsPHPWhitespace(input[len(input)-1])
					if !endsWS {
						return Int(math.MinInt64), true
					}
				} else {
					return Int(-int64(mag)), true
				}
			}
		}
		// Any integer with more than 309 significant decimal digits overflows IEEE 754 float64 to ±Inf.
		if len(digits) > 309 {
			if neg {
				return Float(math.Inf(-1)), true
			}
			return Float(math.Inf(1)), true
		}
	}
	f, err := strconv.ParseFloat(prefix, 64)
	if err != nil && !math.IsInf(f, 0) {
		return PhpNumber{}, false
	}
	return Float(f), true
}

// RadixPrefix scans a base-radix unsigned integer prefix, returning byte count, magnitude, and whether it did not overflow uint64.
func RadixPrefix(s string, radix uint64) (length int, magnitude uint64, ok bool) {
	ok = true
	for i := 0; i < len(s); i++ {
		d, valid := digitVal(s[i], radix)
		if !valid {
			break
		}
		length++
		if ok {
			if magnitude > (math.MaxUint64-d)/radix {
				ok = false
			} else {
				magnitude = magnitude*radix + d
			}
		}
	}
	return length, magnitude, ok
}

func digitVal(b byte, radix uint64) (uint64, bool) {
	var d uint64
	switch {
	case b >= '0' && b <= '9':
		d = uint64(b - '0')
	case b >= 'a' && b <= 'z':
		d = uint64(b-'a') + 10
	case b >= 'A' && b <= 'Z':
		d = uint64(b-'A') + 10
	default:
		return 0, false
	}
	if d >= radix {
		return 0, false
	}
	return d, true
}

// SignedMagnitude clamps a scanned unsigned magnitude with sign into int64 like PHP integer casts.
func SignedMagnitude(magnitude uint64, valid, negative bool) int64 {
	if !valid {
		if negative {
			return math.MinInt64
		}
		return math.MaxInt64
	}
	if negative {
		if magnitude >= uint64(math.MaxInt64)+1 {
			return math.MinInt64
		}
		return -int64(magnitude)
	}
	if magnitude > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(magnitude)
}
