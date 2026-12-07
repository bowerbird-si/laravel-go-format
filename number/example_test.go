package number_test

import (
	"fmt"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/number"
)

func ExampleFormat_rounding() {
	fmt.Println(number.Format(format.Float(1234.5)))
	fmt.Println(number.Format(format.Float(1234.5), number.WithPrecision(2)))
	// ICU rounds ties half-to-even, so 2.5 rounds to 2.
	fmt.Println(number.Format(format.Float(2.5), number.WithPrecision(0)))
	// Output:
	// 1,234.5
	// 1,234.50
	// 2
}

func ExampleParse() {
	whole, okInt := number.Parse("12.9", number.ParseInt64)
	dec, okFloat := number.Parse("1,234.50", number.ParseDouble)
	fmt.Println(okInt, whole.IsInt(), whole.Int64())
	fmt.Println(okFloat, dec.IsFloat(), dec.Float64())
	// Output:
	// true true 12
	// true true 1234.5
}

func ExampleCurrency() {
	usd, okUSD := number.Currency(format.Float(1234.5), "USD")
	jpy, okJPY := number.Currency(format.Float(1234.5), "JPY")
	fmt.Println(okUSD, usd)
	fmt.Println(okJPY, jpy)
	// Output:
	// true $1,234.50
	// true ¥1,234
}

func ExamplePercentage() {
	// Matching Laravel's Number::percentage, pass the pre-scaled percentage value.
	fmt.Println(number.Percentage(format.Float(12.5), number.WithPrecision(1)))
	fmt.Println(number.Percentage(format.Int(100)))
	// Output:
	// 12.5%
	// 100%
}

func ExampleFileSize() {
	fmt.Println(number.FileSize(format.Int(1000)))
	fmt.Println(number.FileSize(format.Int(2048), number.WithPrecision(1)))
	fmt.Println(number.FileSize(format.Int(1_500_000), number.WithMaxPrecision(2)))
	// Output:
	// 1 KB
	// 2.0 KB
	// 1.43 MB
}

func ExampleAbbreviate() {
	// ICU rounds ties half-to-even, so 1.25M abbreviates to 1.2M.
	fmt.Println(number.Abbreviate(format.Int(1_250_000), number.WithPrecision(1)))
	fmt.Println(number.Abbreviate(format.Int(4_800)))
	// Output:
	// 1.2M
	// 5K
}

func ExampleForHumans() {
	fmt.Println(number.ForHumans(format.Int(1000)))
	fmt.Println(number.ForHumans(format.Int(1_230_000), number.WithPrecision(2)))
	fmt.Println(number.ForHumans(format.Int(1_230_000), number.WithPrecision(2), number.WithAbbreviation(true)))
	// Output:
	// 1 thousand
	// 1.23 million
	// 1.23M
}

func ExampleOrdinal() {
	o1, err := number.Ordinal(format.Int(1))
	if err != nil {
		panic(err)
	}
	o3, err := number.Ordinal(format.Int(3))
	if err != nil {
		panic(err)
	}
	spelled, err := number.SpellOrdinal(format.Int(3))
	if err != nil {
		panic(err)
	}
	fmt.Println(o1, o3, spelled)
	// Output: 1st 3rd third
}

func ExampleSpell() {
	words, err := number.Spell(format.Int(42))
	if err != nil {
		panic(err)
	}
	after, err := number.Spell(format.Int(5), number.WithAfter(10))
	if err != nil {
		panic(err)
	}
	until, err := number.Spell(format.Int(25), number.WithUntil(10))
	if err != nil {
		panic(err)
	}
	fmt.Println(words)
	fmt.Println(after)
	fmt.Println(until)
	// Output:
	// forty-two
	// 5
	// 25
}

func ExampleNewLocale() {
	de, err := number.NewLocale("de", number.ICU76)
	if err != nil {
		panic(err)
	}
	de = de.WithCurrency("EUR")

	amount, ok := de.Currency(format.Float(1234.5), "")
	tax := de.Percentage(format.Float(21), number.WithPrecision(1))
	parsedFloat, okFloat := de.ParseFloat("1.234,50")
	parsedInt, okInt := de.ParseInt("1.234")

	fmt.Printf("%v %q\n", ok, amount)
	fmt.Printf("%q\n", tax)
	fmt.Println(okFloat, parsedFloat)
	fmt.Println(okInt, parsedInt)
	// Output:
	// true "1.234,50\u00a0€"
	// "21,0\u00a0%"
	// true 1234.5
	// true 1234
}

func ExampleClamp() {
	fmt.Println(number.Clamp(format.Int(15), format.Int(0), format.Int(10)).Int64())
	fmt.Println(number.Clamp(format.Int(-5), format.Int(0), format.Int(10)).Int64())
	// Output:
	// 10
	// 0
}

func ExamplePairs() {
	// Default offset is 1, matching Laravel's Number::pairs(10, 5).
	pairs, err := number.Pairs(format.Int(10), format.Int(5))
	if err != nil {
		panic(err)
	}
	for i, p := range pairs {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("[%d,%d]", p[0].Int64(), p[1].Int64())
	}
	fmt.Println()

	// Pass WithOffset(format.Int(0)) for contiguous half-open boundaries.
	contiguous, err := number.Pairs(format.Int(10), format.Int(5), number.WithOffset(format.Int(0)))
	if err != nil {
		panic(err)
	}
	for i, p := range contiguous {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("[%d,%d]", p[0].Int64(), p[1].Int64())
	}
	fmt.Println()
	// Output:
	// [0,4] [5,9] [10,10]
	// [0,5] [5,10]
}

func ExampleTrim() {
	trimmed := number.Trim(format.Float(12.0))
	kept := number.Trim(format.Float(12.5))
	fmt.Println(trimmed.IsInt(), trimmed.String())
	fmt.Println(kept.IsFloat(), kept.String())
	// Output:
	// true 12
	// true 12.5
}
