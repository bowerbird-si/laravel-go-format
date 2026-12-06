package carbon_test

import (
	"fmt"
	"time"

	"github.com/bowerbird-si/laravel-go-format/carbon"
)

func ExampleParse() {
	now := carbon.FromTime(time.Date(2024, 1, 31, 9, 0, 0, 0, time.UTC))
	d, err := carbon.Parse("next friday noon", "Europe/Brussels", now)
	if err != nil {
		panic(err)
	}
	fmt.Println(d.Format("Y-m-d H:i:s e"))
	// Output: 2024-02-02 12:00:00 Europe/Brussels
}

func ExampleISOFormat() {
	d := carbon.FromTime(time.Date(2024, 2, 29, 14, 30, 0, 0, time.UTC))
	fmt.Println(carbon.ISOFormat(d, "D MMMM YYYY", "pl"))
	// Output: 29 lutego 2024
}

func ExampleDifferenceOptions() {
	a := carbon.FromTime(time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC))
	b := carbon.FromTime(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	hours, err := a.DiffInUnit(b, "hour", carbon.DifferenceOptions{Absolute: true})
	if err != nil {
		panic(err)
	}
	fmt.Println(hours)
	// Output: 24
}

func ExampleParsePeriod() {
	p, err := carbon.ParsePeriod("R2/2024-01-01/P3D")
	if err != nil {
		panic(err)
	}
	dates, err := p.All()
	if err != nil {
		panic(err)
	}
	for d := range dates {
		fmt.Println(carbon.ToDateString(d))
	}
	// Output:
	// 2024-01-01
	// 2024-01-04
}
