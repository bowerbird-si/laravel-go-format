package number

import (
	"math"
	"strconv"
	"unsafe"

	php "github.com/bowerbird-si/laravel-go-format"
)

// Trim removes the fractional type as Number::trim would via a JSON round trip.
// For example, Trim(format.Float(12.0)) returns format.Int(12).
func Trim(n php.PhpNumber) php.PhpNumber {
	f := n.Float64()
	if n.IsFloat() && math.Abs(f) < 1e17 && math.Trunc(f) == f {
		s := strconv.FormatFloat(f, 'f', -1, 64)
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return php.Int(i)
		}
	}
	return n
}

// Clamp limits a value as Number::clamp. It preserves the selected argument's type.
// For example, Clamp(format.Int(25), format.Int(0), format.Float(10)) returns format.Float(10).
func Clamp(n, minimum, maximum php.PhpNumber) php.PhpNumber {
	if compare(n, minimum) == less || compare(n, minimum) == unordered && inexactMixed(n, minimum) {
		n = minimum
	}
	if compare(n, maximum) == less {
		return n
	}
	return maximum
}

// WithStart sets the start argument of Number::pairs (default 0).
// For example, Pairs(format.Int(9), format.Int(3), WithStart(format.Int(5))) starts its first pair at 5.
func WithStart(n php.PhpNumber) Option { return func(o *options) { o.start = &n } }

// WithOffset sets the end offset of Number::pairs (default 1).
// For example, Pairs(format.Int(9), format.Int(3), WithOffset(format.Int(0))) starts with [0, 3].
func WithOffset(n php.PhpNumber) Option { return func(o *options) { o.offset = &n } }

// WithLimits sets resource ceilings for Number::pairs.
// For example, WithLimits(format.UnlimitedLimits()) removes the default collection budget.
func WithLimits(limits php.Limits) Option { return func(o *options) { o.limits = &limits } }

// Pairs splits a range as Number::pairs. It returns an error for a zero or
// non-advancing step or when the output would exceed the resource budget.
// For example, Pairs(format.Int(10), format.Int(5)) returns [[0, 4], [5, 9], [10, 10]].
func Pairs(to, by php.PhpNumber, opts ...Option) ([][2]php.PhpNumber, error) {
	o := collect(opts)
	if by.Float64() == 0 {
		return nil, php.InvalidArgument("The $by argument must not be zero.")
	}
	limits := php.DefaultLimits()
	if o.limits != nil {
		limits = *o.limits
	}
	maxPairs := min(limits.MaxCollectionItems, limits.MaxOutputBytes/int(unsafe.Sizeof([2]php.PhpNumber{})))
	limitError := func() error { return php.NewError(php.KindLimitExceeded, "Number::pairs() collection limit exceeded") }
	lower, offset := php.Int(0), php.Int(1)
	if o.start != nil {
		lower = *o.start
	}
	if o.offset != nil {
		offset = *o.offset
	}
	step := absolute(by)
	if lower.IsInt() && to.IsInt() && step.IsInt() && lower.Int64() < to.Int64() {
		// Unsigned subtraction represents the full distance, even if it exceeds MaxInt64.
		distance := uint64(to.Int64()) - uint64(lower.Int64())
		count := (distance-1)/uint64(step.Int64()) + 1
		if maxPairs < 0 || count > uint64(maxPairs) {
			return nil, limitError()
		}
	}
	out := make([][2]php.PhpNumber, 0)
	for compare(lower, to) == less {
		next := arithmetic(lower, step, false)
		if next == lower {
			return nil, php.Unsupported("The step is too small to advance the lower bound.")
		}
		upper := arithmetic(next, offset, true)
		if compare(upper, to) == greater {
			upper = to
		}
		if len(out) >= maxPairs {
			return nil, limitError()
		}
		out = append(out, [2]php.PhpNumber{lower, upper})
		lower = next
	}
	if len(out) != 0 && compare(lower, to) == equal && compare(out[len(out)-1][1], to) == less {
		if len(out) >= maxPairs {
			return nil, limitError()
		}
		out = append(out, [2]php.PhpNumber{lower, to})
	}
	return out, nil
}

type ordering uint8

const (
	less ordering = iota
	equal
	greater
	unordered
)

func compare(a, b php.PhpNumber) ordering {
	if a.IsInt() && b.IsInt() {
		switch {
		case a.Int64() < b.Int64():
			return less
		case a.Int64() > b.Int64():
			return greater
		default:
			return equal
		}
	}
	x, y := a.Float64(), b.Float64()
	switch {
	case x < y:
		return less
	case x > y:
		return greater
	case x == y:
		return equal
	default:
		return unordered
	}
}

func inexactMixed(a, b php.PhpNumber) bool {
	if a.IsInt() == b.IsInt() {
		return false
	}
	if b.IsInt() {
		a = b
	}
	f := a.Float64()
	return f >= 1<<63 || int64(f) != a.Int64()
}

func arithmetic(a, b php.PhpNumber, subtract bool) php.PhpNumber {
	if a.IsInt() && b.IsInt() {
		x, y := a.Int64(), b.Int64()
		if subtract {
			d := x - y
			if (x^y)&(x^d) >= 0 {
				return php.Int(d)
			}
		} else {
			s := x + y
			if (x^s)&(y^s) >= 0 {
				return php.Int(s)
			}
		}
	}
	if subtract {
		return php.Float(a.Float64() - b.Float64())
	}
	return php.Float(a.Float64() + b.Float64())
}
