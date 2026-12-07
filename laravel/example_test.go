package laravel_test

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"
	"time"

	formatting "github.com/bowerbird-si/laravel-go-format/laravel"
	"github.com/bowerbird-si/laravel-go-format/number"
	"go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/view"
)

func ExamplePackage() {
	frozen := time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC)

	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Packages: []laravel.Package{
			formatting.Package(
				formatting.WithTimezone("UTC"),
				formatting.WithClock(func(context.Context) time.Time { return frozen }),
			),
		},
		Views: fstest.MapFS{
			"summary.html": &fstest.MapFile{
				Data: []byte(strings.Join([]string{
					`{{str_headline .Title}} ({{str_slug .Title}})`,
					`{{number_currency .Total "USD"}} | {{number_format .Total 2}} | {{str_plural "item" .Count}}`,
					`{{carbon_format .IssuedAt "Y-m-d H:i"}} — {{carbon_diff_for_humans .IssuedAt}}`,
					`<script>const state = {{js .State}};</script>`,
				}, "\n")),
			},
		},
	})
	if err != nil {
		panic(err)
	}
	defer func() { _ = app.Close() }()

	out, err := view.Render(app.Context(context.Background()), "summary", map[string]any{
		"Title":    "december_order",
		"Total":    1234.5,
		"Count":    2,
		"IssuedAt": frozen.Add(-2 * time.Hour),
		"State":    map[string]any{"paid": true},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(out))
	// Output:
	// December Order (december-order)
	// $1,234.50 | 1,234.50 | items
	// 2026-12-06 12:30 — 2 hours ago
	// <script>const state = JSON.parse('{\u0022paid\u0022:true}');</script>
}

func ExampleWithNumberLocale() {
	de, err := number.NewLocale("de", number.ICU76)
	if err != nil {
		panic(err)
	}

	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Packages: []laravel.Package{
			formatting.Package(
				formatting.WithNumberLocale(de.WithCurrency("EUR")),
			),
		},
		Views: fstest.MapFS{
			"price.html": &fstest.MapFile{
				Data: []byte(`{{number_decimal .Price 2}} | {{number_currency .Price}} | {{number_percentage .Tax 1}}`),
			},
		},
	})
	if err != nil {
		panic(err)
	}
	defer func() { _ = app.Close() }()

	out, err := view.Render(app.Context(context.Background()), "price", map[string]any{
		"Price": 1234.5,
		"Tax":   19.0,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%q\n", string(out))
	// Output: "1.234,50 | 1.234,50\u00a0€ | 19,0\u00a0%"
}
