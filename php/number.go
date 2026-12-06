package php

import (
	"fmt"
	"math"
	"math/bits"
	"strconv"
	"strings"

	format "github.com/bowerbird-si/laravel-go-format"
)

// RoundingMode is PHP's RoundingMode, for example HalfEven.
type RoundingMode int64

const (
	// HalfAwayFromZero is PHP RoundingMode::HalfAwayFromZero, for example 2.5 to 3.
	HalfAwayFromZero RoundingMode = iota + 1
	// HalfTowardsZero is PHP RoundingMode::HalfTowardsZero, for example 2.5 to 2.
	HalfTowardsZero
	// HalfEven is PHP RoundingMode::HalfEven, for example 2.5 to 2.
	HalfEven
	// HalfOdd is PHP RoundingMode::HalfOdd, for example 2.5 to 3.
	HalfOdd
	// PositiveInfinity is PHP RoundingMode::PositiveInfinity, for example 2.1 to 3.
	PositiveInfinity
	// NegativeInfinity is PHP RoundingMode::NegativeInfinity, for example -2.1 to -3.
	NegativeInfinity
	// TowardsZero is PHP RoundingMode::TowardsZero, for example -2.9 to -2.
	TowardsZero
	// AwayFromZero is PHP RoundingMode::AwayFromZero, for example -2.1 to -3.
	AwayFromZero
	// PHP_ROUND_HALF_UP is PHP's legacy constant for HalfAwayFromZero.
	PHP_ROUND_HALF_UP = HalfAwayFromZero
	// PHP_ROUND_HALF_DOWN is PHP's legacy constant for HalfTowardsZero.
	PHP_ROUND_HALF_DOWN = HalfTowardsZero
	// PHP_ROUND_HALF_EVEN is PHP's legacy constant for HalfEven.
	PHP_ROUND_HALF_EVEN = HalfEven
	// PHP_ROUND_HALF_ODD is PHP's legacy constant for HalfOdd.
	PHP_ROUND_HALF_ODD = HalfOdd
)

// RoundingModeFromPHP checks the integer argument to PHP round(), e.g. 3 for HalfEven.
func RoundingModeFromPHP(mode int64) (RoundingMode, error) {
	if mode < 1 || mode > 8 {
		return 0, format.InvalidArgument("round(): Argument #3 ($mode) must be a valid rounding mode (RoundingMode::*)")
	}
	return RoundingMode(mode), nil
}

// Round implements PHP round() with half-away-from-zero, e.g. Round(format.Float(1.005), 2).
func Round(n format.PhpNumber, precision int32) float64 {
	return RoundWith(n, precision, HalfAwayFromZero)
}

// RoundWith implements PHP round() using an explicit mode, e.g. HalfEven for banker's rounding.
func RoundWith(n format.PhpNumber, precision int32, mode RoundingMode) float64 {
	v := n.Float64()
	if (n.IsInt() && precision >= 0) || math.IsNaN(v) || math.IsInf(v, 0) || v == 0 || precision > 308 || (precision == 0 && math.Trunc(v) == v) {
		return v
	}
	if precision < -308 {
		return 0
	}
	scale := phpDecimalScale(int(max(precision, -precision)))
	a := math.Abs(v)
	scaled := a * scale
	unscale := func(u float64) float64 { return u / scale }
	if precision < 0 {
		scaled = a / scale
		unscale = func(u float64) float64 { return u * scale }
	}
	if scaled >= 1e16 {
		return v
	}
	units := math.Floor(scaled)
	if unscale(units+1) == a {
		units++
	}
	var up bool
	switch mode {
	case TowardsZero:
	case AwayFromZero:
		up = a > unscale(units)
	case PositiveInfinity:
		up = v > 0 && a > unscale(units)
	case NegativeInfinity:
		up = v < 0 && a > unscale(units)
	default:
		midpoint := unscale(units + 0.5)
		up = a > midpoint || a == midpoint && (mode == HalfAwayFromZero || mode == HalfEven && math.Mod(units, 2) != 0 || mode == HalfOdd && math.Mod(units, 2) == 0)
	}
	if up {
		units++
	}
	if precision >= -22 && precision <= 22 {
		return math.Copysign(unscale(units), v)
	}
	if units == 0 {
		return 0
	}
	f, e := strconv.ParseFloat(strconv.FormatFloat(units, 'f', 0, 64)+"e"+strconv.Itoa(-int(precision)), 64)
	if e != nil {
		return v
	}
	return math.Copysign(f, v)
}

// NumberFormat implements PHP number_format(), e.g. NumberFormat(format.Int(1234), 2) gives "1,234.00".
func NumberFormat(n format.PhpNumber, decimals int32) (string, error) {
	return NumberFormatWith(n, decimals, ".", ",")
}

// NumberFormatWith implements PHP number_format() with literal separators, e.g. "," and " ".
func NumberFormatWith(n format.PhpNumber, decimals int32, point, separator string) (string, error) {
	return NumberFormatWithLimits(n, decimals, point, separator, format.DefaultLimits())
}

// NumberFormatWithLimits implements PHP number_format() with a ceiling on output bytes.
func NumberFormatWithLimits(n format.PhpNumber, decimals int32, point, separator string, limits Limits) (string, error) {
	places := int(max(0, decimals))
	v := n.Float64()
	if n.IsFloat() {
		special := ""
		if math.IsNaN(v) {
			special = "nan"
		} else if math.IsInf(v, 0) {
			special = "inf"
		}
		if special != "" {
			return special, limits.CheckOutput(len(special))
		}
		if decimals < 0 && v >= -0x1p63 && v < 0x1p63 && math.Trunc(v) == v {
			n = format.Int(int64(v))
		}
	}
	if e := limits.CheckOutput(places); e != nil {
		return "", e
	}
	var negative bool
	var digits string
	if n.IsInt() {
		i := n.Int64()
		u := uint64(i)
		if i < 0 {
			u = -u
		}
		if decimals < -19 {
			u = 0
		} else if decimals < 0 {
			scale := uint64(1)
			for j := int32(0); j > decimals; j-- {
				scale *= 10
			}
			u = (u/scale + uint64(boolInt(u%scale >= scale/2))) * scale
		}
		negative = i < 0 && u != 0
		digits = strconv.FormatUint(u, 10)
	} else {
		m := Round(format.Float(math.Abs(v)), decimals)
		negative = v < 0 && m != 0
		digits = strconv.FormatFloat(m, 'f', min(places, 318), 64)
	}
	whole, frac, _ := strings.Cut(digits, ".")
	groups := (len(whole) - 1) / 3
	size := len(whole) + boolInt(negative)
	if e := limits.CheckGrowth(size, places); e != nil {
		return "", e
	}
	size += places
	if places > 0 {
		if e := limits.CheckGrowth(size, len(point)); e != nil {
			return "", e
		}
		size += len(point)
	}
	if groups > 0 && len(separator) > (limits.MaxOutputBytes-size)/groups {
		return "", format.NewError(format.KindLimitExceeded, "formatting output byte limit exceeded")
	}
	var out strings.Builder
	out.Grow(size + groups*len(separator))
	if negative {
		out.WriteByte('-')
	}
	i := len(whole) - groups*3
	out.WriteString(whole[:i])
	for ; i < len(whole); i += 3 {
		out.WriteString(separator)
		out.WriteString(whole[i : i+3])
	}
	if places > 0 {
		out.WriteString(point)
		out.WriteString(frac)
		out.WriteString(strings.Repeat("0", places-len(frac)))
	}
	return out.String(), nil
}
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func general(value float64, precision int, marker byte) string {
	a := math.Abs(value)
	places, threshold := -1, 17
	if precision > 0 {
		places = precision - 1
		threshold = precision
	}
	m, e, _ := strings.Cut(strconv.FormatFloat(a, 'e', places, 64), "e")
	exp, _ := strconv.Atoi(e)
	lead, frac, _ := strings.Cut(m, ".")
	sci := exp < -4 || exp >= threshold
	if !(sci && strings.HasSuffix(frac, "0") && downwardMidpoint(a, exp-len(frac), len(frac))) {
		frac = strings.TrimRight(frac, "0")
	}
	sign := ""
	if math.Signbit(value) {
		sign = "-"
	}
	switch {
	case sci:
		if frac == "" {
			frac = "0"
		}
		return fmt.Sprintf("%s%s.%s%c%+d", sign, lead, frac, marker, exp)
	case exp < 0:
		return sign + "0." + strings.Repeat("0", -exp-1) + lead + frac
	default:
		whole := min(exp, len(frac))
		s := sign + lead + frac[:whole] + strings.Repeat("0", exp-whole)
		if whole < len(frac) {
			s += "." + frac[whole:]
		}
		return s
	}
}
func downwardMidpoint(v float64, power, places int) bool {
	b := math.Float64bits(v)
	exp := int(b >> 52)
	sig := (b & ((1 << 52) - 1)) | uint64(boolInt(exp != 0))<<52
	z := bits.TrailingZeros64(sig)
	if sig == 0 || max(exp, 1)-1075+z != power-1 {
		return false
	}
	for ; power > 0; power-- {
		sig >>= z
		z = 0
		if sig%5 != 0 {
			return false
		}
		sig /= 5
	}
	m, _, _ := strings.Cut(strconv.FormatFloat(v, 'e', places+1, 64), "e")
	return strings.HasSuffix(m, "05")
}
func asciiLower(b byte) byte {
	if 'A' <= b && b <= 'Z' {
		return b + 32
	}
	return b
}
func asciiUpper(b byte) byte {
	if 'a' <= b && b <= 'z' {
		return b - 32
	}
	return b
}

// Ucfirst implements PHP ucfirst(), e.g. Ucfirst("cat") == "Cat".
func Ucfirst(s string) string {
	if len(s) > 0 && asciiUpper(s[0]) != s[0] {
		return string([]byte{asciiUpper(s[0])}) + s[1:]
	}
	return s
}

// Lcfirst implements PHP lcfirst(), e.g. Lcfirst("Cat") == "cat".
func Lcfirst(s string) string {
	if len(s) > 0 && asciiLower(s[0]) != s[0] {
		return string([]byte{asciiLower(s[0])}) + s[1:]
	}
	return s
}

// Ucwords implements PHP ucwords(), e.g. Ucwords("one two") == "One Two".
func Ucwords(s string) string { return UcwordsWith(s, " \t\r\n\v\f") }

// UcwordsWith implements PHP ucwords() with custom byte separators, for example "-".
func UcwordsWith(s, separators string) string {
	b := []byte(s)
	mask := charMask(separators)
	for i := range b {
		if i == 0 || mask[b[i-1]] {
			b[i] = asciiUpper(b[i])
		}
	}
	return string(b)
}

// Strtolower implements PHP strtolower() for ASCII, e.g. Strtolower("CAFÉ") == "cafÉ".
func Strtolower(s string) string {
	b := []byte(s)
	for i, c := range b {
		b[i] = asciiLower(c)
	}
	return string(b)
}

// Strtoupper implements PHP strtoupper() for ASCII, e.g. Strtoupper("café") == "CAFé".
func Strtoupper(s string) string {
	b := []byte(s)
	for i, c := range b {
		b[i] = asciiUpper(c)
	}
	return string(b)
}
