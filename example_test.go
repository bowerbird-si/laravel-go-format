package format_test

import (
	"errors"
	"fmt"
	"math"
	"time"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/carbon"
	"github.com/bowerbird-si/laravel-go-format/number"
	"github.com/bowerbird-si/laravel-go-format/php"
	"github.com/bowerbird-si/laravel-go-format/str"
)

func Example() {
	slug := str.Slug("Café & tea")
	amount, err := php.NumberFormat(format.Float(1234.5), 2)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(slug, amount)
	// Output: cafe-tea 1,234.50
}

func ExampleInt() {
	// 9007199254740993 exceeds float64's exact integer precision (2^53),
	// so format.Int preserves every digit just like PHP int64.
	exact, err := php.NumberFormat(format.Int(9007199254740993), 0)
	if err != nil {
		panic(err)
	}
	fmt.Println(exact)
	// Output: 9,007,199,254,740,993
}

func ExampleFloat() {
	fmt.Println(number.Percentage(format.Float(12.5), number.WithPrecision(1)))
	// Output: 12.5%
}

func ExampleUint64() {
	small := format.Uint64(42)
	large := format.Uint64(math.MaxInt64 + 1)
	fmt.Println(small.IsInt(), small.Int64())
	fmt.Println(large.IsFloat(), large.IsInt())
	// Output:
	// true 42
	// true false
}

func ExampleFromNumericString() {
	i, okInt := format.FromNumericString("  42  ")
	f, okFloat := format.FromNumericString("12.50")
	_, okBad := format.FromNumericString("12px")
	fmt.Println(okInt, i.IsInt(), i.Int64())
	fmt.Println(okFloat, f.IsFloat(), f.Float64())
	fmt.Println(okBad)
	// Output:
	// true true 42
	// true true 12.5
	// false
}

func ExampleDefaultLimits() {
	date := carbon.FromTime(time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC))
	label := carbon.Format(date, "Y-m-d H:i T")
	fmt.Println(label, format.DefaultLimits().CheckOutput(len(label)))
	// Output: 2026-12-06 14:30 UTC <nil>
}

func ExampleLimits_CheckOutput() {
	tight := format.Limits{MaxOutputBytes: 16, MaxCollectionItems: 4}
	fmt.Println(tight.CheckOutput(16))
	fmt.Println(errors.Is(tight.CheckOutput(17), format.ErrLimitExceeded))
	// Output:
	// <nil>
	// true
}

func ExampleUnlimitedLimits() {
	u := format.UnlimitedLimits()
	fmt.Println(u.CheckOutput(100_000_000))
	// Output: <nil>
}

func ExampleCheckArrayDepth() {
	fmt.Println(format.CheckArrayDepth(format.ArrayDepthLimit - 1))
	fmt.Println(errors.Is(format.CheckArrayDepth(format.ArrayDepthLimit), format.ErrLimitExceeded))
	// Output:
	// <nil>
	// true
}

func ExampleError() {
	tight := format.Limits{MaxOutputBytes: 8, MaxCollectionItems: 2}
	_, err := php.StrRepeatWithLimits("abcd", 4, tight)
	fmt.Println(errors.Is(err, format.ErrLimitExceeded))

	var fmtErr *format.Error
	if errors.As(err, &fmtErr) {
		fmt.Println(fmtErr.Kind() == format.KindLimitExceeded)
	}

	_, badArg := php.Sprintf("%2$s", "only-one")
	fmt.Println(errors.Is(badArg, format.ErrArgumentCount))
	// Output:
	// true
	// true
	// true
}
