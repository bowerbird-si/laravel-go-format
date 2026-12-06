package laravel

import (
	"context"
	"errors"
	"html/template"
	"math"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/number"
	"go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/view"
)

func TestNumberFormat(t *testing.T) {
	type cents int64
	for _, tc := range []struct {
		input    any
		decimals []int
		want     string
	}{
		{cents(math.MaxInt64), nil, "9,223,372,036,854,775,807"},
		{"1234.125", []int{2}, "1,234.13"},
		{format.Float(math.Copysign(0, -1)), []int{2}, "0.00"},
	} {
		got, err := numberFormat(tc.input, tc.decimals...)
		if err != nil || got != tc.want {
			t.Errorf("numberFormat(%v, %v) = %q, %v, want %q", tc.input, tc.decimals, got, err, tc.want)
		}
	}
	for _, bad := range []any{nil, true, "12x", []int{2}} {
		if _, err := numberFormat(bad); !errors.Is(err, format.ErrInvalidArgument) {
			t.Errorf("numberFormat(%v) error = %v", bad, err)
		}
	}
}

func TestPackageViews(t *testing.T) {
	fr, err := number.NewLocale("fr", number.ICU76)
	if err != nil {
		t.Fatal(err)
	}
	frozen := time.Date(2026, 12, 6, 23, 30, 0, 0, time.UTC)
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Packages: []laravel.Package{Package(
			WithTimezone("Europe/Brussels"),
			WithNumberLocale(fr.WithCurrency("EUR")),
			WithClock(func(context.Context) time.Time { return frozen }),
		)},
		Views: viewFiles(`{{number_format .Price 2}}|{{number_decimal .Price 2}}|{{number_currency 5}}|{{number_file_size 2048}}|{{number_percentage 5}}|{{number_abbreviate 1200 1}}
{{str_slug "Café & tea"}}|{{str_headline "some_title"}}|{{str_title .Payload}}|{{str_limit "東京" 2 "…"}}|{{str_plural "child" 2}}
{{carbon_format carbon_now "Y-m-d H:i"}}|{{carbon_format (carbon_parse "tomorrow") "Y-m-d H:i"}}|{{carbon_diff_for_humans .Earlier}}|{{carbon_diff_for_humans .Earlier carbon_now}}
<script>const payload = {{js .Payload}};</script>`),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	got, err := view.Render(app.Context(t.Context()), "format", map[string]any{
		"Price": 1234.5, "Earlier": frozen.Add(-time.Hour), "Payload": "</script><b>\"'&",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "1,234.50|1\u202f234,50|5,00\u00a0€|2 KB|5\u00a0%|1,2K\n" +
		"cafe-tea|Some Title|&lt;/Script&gt;&lt;B&gt;&#34;&#39;&amp;|東…|children\n" +
		"2026-12-07 00:30|2026-12-08 00:00|1 hour ago|1 hour before\n" +
		`<script>const payload = '\u003C\/script\u003E\u003Cb\u003E\u0022\u0027\u0026';</script>`
	if string(got) != want {
		t.Fatalf("view = %q\nwant   %q", got, want)
	}
}

func TestPackageClockAndOverride(t *testing.T) {
	pkg := Package()
	opts := laravel.Options{
		Packages: []laravel.Package{pkg, pkg},
		Views:    viewFiles(`{{carbon_format carbon_now "H:i"}}|{{str_title "hello"}}`),
		ViewFuncs: func(context.Context) template.FuncMap {
			return template.FuncMap{"str_title": strings.ToUpper}
		},
	}
	a, b := laraveltest.New(t, opts), laraveltest.New(t, opts)
	a.TravelTo(time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC))
	b.TravelTo(time.Date(2026, 12, 6, 17, 0, 0, 0, time.UTC))
	for _, tc := range []struct {
		client *laraveltest.Client
		want   string
	}{{a, "09:00|HELLO"}, {b, "17:00|HELLO"}} {
		got, err := view.Render(tc.client.Context(), "format", nil)
		if err != nil || string(got) != tc.want {
			t.Errorf("view = %q, %v, want %q", got, err, tc.want)
		}
	}
}

func TestPackageRejectsInvalidOptions(t *testing.T) {
	for _, opt := range []Option{nil, WithClock(nil), WithTimezone(""), WithTimezone("No/Such_Zone")} {
		app, err := laravel.New(laravel.Options{
			Config:   laraveltest.Config(),
			Packages: []laravel.Package{Package(opt)},
		})
		if err == nil {
			_ = app.Close()
			t.Fatal("New accepted an invalid formatting option")
		}
	}
}

func viewFiles(body string) fstest.MapFS {
	return fstest.MapFS{"format.html": &fstest.MapFile{Data: []byte(body)}}
}
