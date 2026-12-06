package carbon

import (
	"math"
	"math/bits"
	"strconv"
	"strings"
)

// phpDecimal is PHP's general float representation at its default precision of 14.
func phpDecimal(value float64) string {
	magnitude := math.Abs(value)
	raw := strconv.FormatFloat(magnitude, 'e', 13, 64)
	mantissa, exp, _ := strings.Cut(raw, "e")
	exponent, _ := strconv.Atoi(exp)
	leading, fraction, _ := strings.Cut(mantissa, ".")
	scientific := exponent < -4 || exponent >= 14
	if !(scientific && strings.HasSuffix(fraction, "0") && downwardMidpoint(magnitude, exponent-len(fraction), len(fraction))) {
		fraction = strings.TrimRight(fraction, "0")
	}
	sign := ""
	if math.Signbit(value) {
		sign = "-"
	}
	if scientific {
		if fraction == "" {
			fraction = "0"
		}
		expSign := ""
		if exponent >= 0 {
			expSign = "+"
		}
		return sign + leading + "." + fraction + "E" + expSign + strconv.Itoa(exponent)
	}
	if exponent < 0 {
		return sign + "0." + strings.Repeat("0", -exponent-1) + leading + fraction
	}
	whole := min(exponent, len(fraction))
	out := sign + leading + fraction[:whole] + strings.Repeat("0", exponent-whole)
	if whole < len(fraction) {
		out += "." + fraction[whole:]
	}
	return out
}
func downwardMidpoint(v float64, power, places int) bool {
	b := math.Float64bits(v)
	exponent := int(b >> 52)
	sig := b & ((1 << 52) - 1)
	if exponent != 0 {
		sig |= 1 << 52
	}
	trailing := bits.TrailingZeros64(sig)
	if sig == 0 || max(exponent, 1)-1075+trailing != power-1 {
		return false
	}
	if power > 0 {
		factor := uint64(1)
		for i := 0; i < power; i++ {
			if factor > math.MaxUint64/5 {
				return false
			}
			factor *= 5
		}
		if (sig>>trailing)%factor != 0 {
			return false
		}
	}
	mantissa, _, _ := strings.Cut(strconv.FormatFloat(v, 'e', places+1, 64), "e")
	return strings.HasSuffix(mantissa, "05")
}
