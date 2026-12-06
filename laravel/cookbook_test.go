package laravel_test

import (
	"context"
	"html/template"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	formatting "github.com/bowerbird-si/laravel-go-format/laravel"
	"github.com/bowerbird-si/laravel-go-format/number"
	"go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/view"
)

func TestCookbookLaravelViews(t *testing.T) {
	fr, err := number.NewLocale("fr", number.ICU76)
	if err != nil {
		t.Fatal(err)
	}
	frozen := time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC)

	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Packages: []laravel.Package{
			formatting.Package(
				formatting.WithTimezone("Europe/Brussels"),
				formatting.WithNumberLocale(fr.WithCurrency("EUR")),
				formatting.WithClock(func(context.Context) time.Time { return frozen }),
			),
		},
		Views: fstest.MapFS{
			"invoice.html": &fstest.MapFile{
				Data: []byte(strings.Join([]string{
					`<h1>{{str_headline .Title}}</h1>`,
					`<p>{{number_currency .Total}} ({{number_percentage .TaxRate 1}})</p>`,
					`<p>{{number_format .Total 2}} | {{str_plural "criterion" 2}}</p>`,
					`<time>{{carbon_format .IssuedAt "Y-m-d H:i"}} ({{carbon_diff_for_humans .IssuedAt}})</time>`,
					`<script>const state = {{js .State}};</script>`,
				}, "\n")),
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})

	rendered, err := view.Render(app.Context(t.Context()), "invoice", map[string]any{
		"Title":    "december_invoice",
		"Total":    1234.5,
		"TaxRate":  21.0,
		"IssuedAt": frozen.Add(-2 * time.Hour),
		"State":    map[string]any{"currency": "EUR", "draft": false},
	})
	if err != nil {
		t.Fatal(err)
	}

	got := string(rendered)
	for _, want := range []string{
		"<h1>December Invoice</h1>",
		"<p>1\u202f234,50\u00a0€ (21,0\u00a0%)</p>",
		"<p>1,234.50 | criteria</p>",
		"<time>2026-12-06 13:30 (2 hours ago)</time>",
		`<script>const state = JSON.parse('{\u0022currency\u0022:\u0022EUR\u0022,\u0022draft\u0022:false}');</script>`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("rendered template missing %q:\n%s", want, got)
		}
	}
}

func TestCookbookViewOverride(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{formatting.Package()},
		Views: fstest.MapFS{
			"override.html": &fstest.MapFile{Data: []byte(`{{str_title "status"}}`)},
		},
		ViewFuncs: func(context.Context) template.FuncMap {
			return template.FuncMap{"str_title": strings.ToUpper}
		},
	})
	got, err := view.Render(client.Context(), "override", nil)
	if err != nil || string(got) != "STATUS" {
		t.Fatalf("override = %q, %v, want STATUS", got, err)
	}
}
