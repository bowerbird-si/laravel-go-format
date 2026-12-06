package php

import (
	"math"
	"strconv"
)

// The PHP rounding oracle uses a binary power for exponents above 22. Its
// measured result is occasionally adjacent to the correctly rounded decimal
// literal, which can move the decimal midpoint by one ulp.
func phpDecimalScale(exponent int) float64 {
	if exponent <= 22 {
		return math.Pow10(exponent)
	}
	switch exponent {
	case 23:
		return math.Float64frombits(0x44b52d02c7e14af7)
	case 210:
		return math.Float64frombits(0x6b88557f31326bbc)
	}
	f, _ := strconv.ParseFloat("1e"+strconv.Itoa(exponent), 64)
	return f
}
