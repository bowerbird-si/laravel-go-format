package php

import (
	"math"
	"strconv"
	"strings"

	format "github.com/bowerbird-si/laravel-go-format"
)

// Boolval implements PHP boolval(), including Boolval("0") == false.
func Boolval(x any) bool {
	switch v := Value(x).data.(type) {
	case nil:
		return false
	case bool:
		return v
	case int64:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v != "" && v != "0"
	case *PhpArray:
		return v.object || v.Len() != 0
	}
	return false
}

// Intval implements PHP intval() with base 10, e.g. Intval(" 12xyz") == 12.
func Intval(x any) int64 {
	switch v := Value(x).data.(type) {
	case int64:
		return v
	case float64:
		return floatToInt(v)
	case string:
		p, _ := format.NumericPrefix(v)
		n, ok := format.FromNumericString(p)
		if !ok {
			return 0
		}
		if n.IsInt() {
			return n.Int64()
		}
		f := n.Float64()
		switch {
		case math.IsInf(f, 0), math.IsNaN(f):
			return 0
		case f >= 0x1p63:
			return math.MaxInt64
		case f < -0x1p63:
			return math.MinInt64
		default:
			return int64(f)
		}
	default:
		if Boolval(x) {
			return 1
		}
		return 0
	}
}
func floatToInt(f float64) int64 {
	switch {
	case math.IsNaN(f), math.IsInf(f, 0):
		return 0
	case f >= -0x1p63 && f < 0x1p63:
		return int64(f)
	}
	u := uint64(math.Mod(math.Abs(f), 0x1p64))
	if math.Signbit(f) {
		u = -u
	}
	return int64(u)
}

// Floatval implements PHP floatval(), e.g. Floatval(" 12.5xyz") == 12.5.
func Floatval(x any) float64 {
	switch v := Value(x).data.(type) {
	case int64:
		return float64(v)
	case float64:
		return v
	case string:
		p, _ := format.NumericPrefix(v)
		f, _ := strconv.ParseFloat(p, 64)
		return f
	default:
		if Boolval(x) {
			return 1
		}
		return 0
	}
}

// Strval implements PHP strval(), e.g. Strval(true) == "1".
func Strval(x any) string { return Echo(x) }

// Echo implements PHP echo conversion with precision=14, e.g. Echo(1e14) == "1.0E+14".
func Echo(x any) string {
	switch v := Value(x).data.(type) {
	case bool:
		if v {
			return "1"
		}
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		switch {
		case math.IsNaN(v):
			return "NAN"
		case math.IsInf(v, 1):
			return "INF"
		case math.IsInf(v, -1):
			return "-INF"
		}
		return general(v, 14, 'E')
	case string:
		return v
	case *PhpArray:
		return "Array"
	}
	return ""
}

// LooseEq implements PHP's == operator, e.g. LooseEq("01", 1) == true.
func LooseEq(left, right any) bool { ok, _ := TryLooseEq(left, right); return ok }

// TryLooseEq implements PHP's == with a bounded array traversal, e.g. TryLooseEq("01", 1).
func TryLooseEq(left, right any) (bool, error) {
	a, err := TryValue(left)
	if err != nil {
		return false, err
	}
	b, err := TryValue(right)
	if err != nil {
		return false, err
	}
	return loose(a, b, 0)
}
func loose(a, b PhpValue, depth int) (bool, error) {
	x, y := a.Kind(), b.Kind()
	switch {
	case x == KindBool || y == KindBool:
		return Boolval(a) == Boolval(b), nil
	case x == KindNull && y == KindString:
		return b.data.(string) == "", nil
	case y == KindNull && x == KindString:
		return a.data.(string) == "", nil
	case x == KindNull || y == KindNull:
		return !Boolval(a) && !Boolval(b), nil
	case a.Array() != nil && b.Array() != nil:
		av, bv := a.Array(), b.Array()
		if x != y || av.Len() != bv.Len() {
			return false, nil
		}
		if av == bv {
			return true, nil
		}
		if e := format.CheckArrayDepth(depth); e != nil {
			return false, e
		}
		for _, e := range av.entries {
			v, ok := bv.Get(e.Key)
			if !ok {
				return false, nil
			}
			eq, err := loose(e.Value, v, depth+1)
			if !eq || err != nil {
				return eq, err
			}
		}
		return true, nil
	case a.Array() != nil || b.Array() != nil:
		return false, nil
	case x == KindString && y == KindString:
		sa, sb := a.data.(string), b.data.(string)
		if sa == sb {
			return true, nil
		}
		na, oa := format.FromNumericString(sa)
		nb, ob := format.FromNumericString(sb)
		if !oa || !ob {
			return false, nil
		}
		ia := na.IsFloat() && !strings.ContainsAny(sa, ".eE")
		ib := nb.IsFloat() && !strings.ContainsAny(sb, ".eE")
		if (ia && ib) || (ia && nb.IsInt()) || (ib && na.IsInt()) || math.IsInf(na.Float64(), 0) || math.IsInf(nb.Float64(), 0) {
			return false, nil
		}
		return equalNumbers(na, nb), nil
	case x == KindString || y == KindString:
		if x == KindString {
			a, b = b, a
		}
		s := b.data.(string)
		n, _ := NumericBound(a)
		if math.IsNaN(n.Float64()) {
			return false, nil
		}
		if q, ok := format.FromNumericString(s); ok {
			return equalNumbers(n, q), nil
		}
		return Echo(a) == s, nil
	default:
		na, _ := NumericBound(a)
		nb, _ := NumericBound(b)
		return equalNumbers(na, nb), nil
	}
}
func equalNumbers(a, b format.PhpNumber) bool {
	if a.IsInt() && b.IsInt() {
		return a.Int64() == b.Int64()
	}
	return a.Float64() == b.Float64()
}
