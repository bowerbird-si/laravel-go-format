package number

import (
	"math"
	"strconv"
	"strings"

	php "github.com/bowerbird-si/laravel-go-format"
)

// decimal stores a magnitude as coefficient × 10^exponent. For doubles,
// ICU rounds the shortest round-tripping decimal representation, not the
// exact binary fraction. Go's shortest formatter also breaks those ties to even.
type decimal struct {
	coefficient uint64
	exponent    int
}

func decimalOf(n php.PhpNumber) decimal {
	if n.IsInt() {
		return decimal{coefficient: unsignedAbs(n.Int64())}
	}
	mantissa, power, _ := strings.Cut(strconv.FormatFloat(math.Abs(n.Float64()), 'e', -1, 64), "e")
	whole, fraction, _ := strings.Cut(mantissa, ".")
	coefficient, _ := strconv.ParseUint(whole+fraction, 10, 64)
	exponent, _ := strconv.Atoi(power)
	return decimal{coefficient, exponent - len(fraction)}
}

func (d *decimal) round(places int) {
	discard := -d.exponent - places
	if discard <= 0 {
		return
	}
	d.exponent = -places
	if discard > 19 {
		d.coefficient = 0
		return
	}
	divisor := uint64(1)
	for range discard {
		divisor *= 10
	}
	q, r := d.coefficient/divisor, d.coefficient%divisor
	if r > divisor/2 || r == divisor/2 && q%2 != 0 {
		q++
	}
	d.coefficient = q
}

func (d decimal) parts(minimum int) (whole, fraction string) {
	whole = "0"
	if d.coefficient != 0 {
		digits := strconv.FormatUint(d.coefficient, 10)
		point := len(digits) + d.exponent
		switch {
		case point <= 0:
			fraction = strings.Repeat("0", -point) + digits
		case point >= len(digits):
			whole = digits + strings.Repeat("0", d.exponent)
		default:
			whole, fraction = digits[:point], digits[point:]
		}
	}
	fraction = strings.TrimRight(fraction, "0")
	if len(fraction) < minimum {
		fraction += strings.Repeat("0", minimum-len(fraction))
	}
	return whole, fraction
}

func bounds(o options, minimum, maximum int, currency bool) (int, int) {
	if o.max != nil && !currency {
		switch n := int(int32(*o.max)); {
		case n == -1:
			return 0, 6
		case n < -1 || n >= 32768:
			return 0, math.MaxInt32
		default:
			return 0, n
		}
	}
	if o.exact == nil {
		return minimum, maximum
	}
	// The PHP attribute takes an int32. ICU stores fixed precision as int16.
	switch n := int(int32(*o.exact)); {
	case n == -1 && currency:
		return maximum, maximum
	case n >= 1000 && currency:
		return 999, 999
	case n == -1:
		return 0, 6
	case n < -1:
		return 0, math.MaxInt32
	default:
		switch n := int(int16(n)); {
		case n == -1:
			return 0, math.MaxInt32
		case n < -1:
			return 0, 0
		default:
			return n, n
		}
	}
}
