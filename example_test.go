package format_test

import (
	"fmt"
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

func ExampleFloat() {
	fmt.Println(number.Percentage(format.Float(12.5), number.WithPrecision(1)))
	// Output: 12.5%
}

func ExampleDefaultLimits() {
	date := carbon.FromTime(time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC))
	label := carbon.Format(date, "Y-m-d H:i T")
	fmt.Println(label, format.DefaultLimits().CheckOutput(len(label)))
	// Output: 2026-12-06 14:30 UTC <nil>
}
