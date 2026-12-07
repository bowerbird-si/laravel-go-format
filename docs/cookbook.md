# Cookbook

End-to-end recipes for slugs, Markdown policies, multi-locale numbers, Carbon schedules, PHP payloads, limits, and Laravel templates.

Every snippet below is compiled and verified in [cookbook_test.go](../cookbook_test.go) and [laravel/cookbook_test.go](../laravel/cookbook_test.go).

## 1. Build clean slugs, headlines and display-width excerpts

Combine `str.Slug`, `str.Of` fluent chains, East Asian display-width `str.Limit` and `arr` lookups/joins when normalizing content titles and metadata.

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-format/arr"
	"github.com/bowerbird-si/laravel-go-format/php"
	"github.com/bowerbird-si/laravel-go-format/str"
)

func main() {
	// Default slug: "-" separator, English transliteration, "@" -> "at".
	fmt.Println(str.Slug("Café & tea @ noon")) // cafe-tea-at-noon

	// Custom SlugOptions: set Language explicitly to keep transliteration on.
	customSlug := str.Slug("Café & tea", str.SlugOptions{
		Separator:  "_",
		Language:   "en",
		Dictionary: [][2]string{{"&", "and"}},
	})
	fmt.Println(customSlug) // cafe_and_tea

	// Immutable Stringable chain and display-width truncation.
	cleaned := str.Of("  release_notes_2026  ").Trim().Headline().String()
	summary := str.Limit("Shipping updates for winter orders", 20, str.LimitOptions{
		End:           "…",
		PreserveWords: true,
	})
	cjk := str.Limit("東京タワー", 4, str.LimitOptions{End: "…"})
	fmt.Println(cleaned) // Release Notes 2026
	fmt.Println(summary) // Shipping updates for…
	fmt.Println(cjk)     // 東京…

	// Dotted lookup on a nested PHP array and natural-language join.
	meta := php.NewArray()
	meta.Insert(php.StringKey("region"), "EU")
	payload := php.NewArray()
	payload.Insert(php.StringKey("meta"), meta)

	region := arr.Get(payload, "meta.region", "US")
	list, err := arr.JoinWith([]string{"Go", "SQL", "HTML"}, ", ", " and ")
	if err != nil {
		panic(err)
	}
	fmt.Println(php.Strval(region)) // EU
	fmt.Println(php.Strval(list))   // Go, SQL and HTML
}
```

## 2. Format multi-locale invoices and parse localized input

Construct an immutable `number.Locale` once per locale, format amounts and taxes safely across goroutines, parse user-entered decimals back into `float64`, and reach for `php.NumberFormat` when you need PHP's half-away-from-zero rounding or exact 64-bit integers.

```go
package main

import (
	"fmt"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/number"
	"github.com/bowerbird-si/laravel-go-format/php"
)

func main() {
	de, err := number.NewLocale("de", number.ICU76)
	if err != nil {
		panic(err)
	}
	de = de.WithCurrency("EUR")

	amount, ok := de.Currency(format.Float(1234.5), "")
	if !ok {
		panic("currency formatting failed")
	}
	tax := de.Percentage(format.Float(21), number.WithPrecision(1))
	size := number.FileSize(format.Int(2048), number.WithPrecision(1))
	// ICU rounds ties half-to-even, so 1.25M abbreviates to 1.2M.
	compact := number.Abbreviate(format.Int(1250000), number.WithPrecision(1))

	fmt.Println(amount)  // 1.234,50 € (with U+00A0 non-breaking space)
	fmt.Println(tax)     // 21,0 % (with U+00A0 non-breaking space)
	fmt.Println(size)    // 2.0 KB
	fmt.Println(compact) // 1.2M

	// Parse localized user input back to float64.
	parsed, ok := de.ParseFloat("1.234,50")
	fmt.Println(parsed, ok) // 1234.5 true

	// Contrast ICU half-even (number.Format) with PHP half-away-from-zero (php.NumberFormat).
	fmt.Println(number.Format(format.Float(2.5), number.WithPrecision(0))) // 2
	phpRounded, err := php.NumberFormat(format.Float(2.5), 0)
	if err != nil {
		panic(err)
	}
	fmt.Println(phpRounded) // 3

	// Preserve every digit of large 64-bit integers using format.Int.
	exactInt, err := php.NumberFormat(format.Int(9007199254740993), 0)
	if err != nil {
		panic(err)
	}
	fmt.Println(exactInt) // 9,007,199,254,740,993
}
```

## 3. Parse Carbon dates, format localized diffs and generate schedules

Parse relative dates in an explicit timezone, format localized labels in any of the 28 built-in locales (or all 824 with `-tags carbon_locale_all`), and generate recurring dates with `carbon.Interval` and `carbon.Period`.

```go
package main

import (
	"fmt"
	"time"

	"github.com/bowerbird-si/laravel-go-format/carbon"
)

func main() {
	now := carbon.FromTime(time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC))

	due, err := carbon.Parse("next monday 09:00", "Europe/Brussels", now)
	if err != nil {
		panic(err)
	}
	fmt.Println(carbon.Format(due, "Y-m-d H:i T"))            // 2026-12-07 09:00 CET
	fmt.Println(carbon.TranslatedFormat(due, "l j F Y", "nl")) // maandag 7 december 2026

	published := carbon.FromTime(time.Date(2026, 12, 6, 11, 30, 0, 0, time.UTC))
	rel, err := carbon.DiffForHumans(published, now, false, carbon.HumanOptions{Locale: "fr"})
	if err != nil {
		panic(err)
	}
	fmt.Println(rel) // il y a 3 heures

	step, err := carbon.IntervalOf("week", 1)
	if err != nil {
		panic(err)
	}
	period, err := carbon.NewPeriod(due).WithInterval(step)
	if err != nil {
		panic(err)
	}
	dates, err := period.WithRecurrences(3).ToArray()
	if err != nil {
		panic(err)
	}
	for _, d := range dates {
		fmt.Println(carbon.ToDateString(d))
	}
	// 2026-12-07
	// 2026-12-14
	// 2026-12-21
}
```

## 4. Split, format and serialize structured payloads the PHP way

Use `php.PregSplitWith` for PHP flag semantics, `php.Sprintf` for positional arguments, `php.NewArray()` for deterministic PHP key order in `php.HTTPBuildQuery`, and `js.From` for safe JavaScript expression embedding.

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-format/js"
	"github.com/bowerbird-si/laravel-go-format/php"
)

func main() {
	parts, err := php.PregSplitWith("/[,;]+/", "alpha,,beta;gamma", php.SplitOptions{
		Flags: php.PREG_SPLIT_NO_EMPTY | php.PREG_SPLIT_OFFSET_CAPTURE,
	})
	if err != nil {
		panic(err)
	}
	for _, p := range parts {
		fmt.Printf("%s@%d ", string(p.Text), p.Offset)
	}
	fmt.Println() // alpha@0 beta@7 gamma@12

	line, err := php.Sprintf("%2$s: %1$04d", 42, "Invoice")
	if err != nil {
		panic(err)
	}
	fmt.Println(line) // Invoice: 0042

	// Preserve exact PHP insertion order ("sort" before "page").
	ordered := php.NewArray()
	ordered.Insert(php.StringKey("sort"), "created_at")
	ordered.Insert(php.StringKey("page"), 2)

	query, err := php.HTTPBuildQuery(ordered)
	if err != nil {
		panic(err)
	}
	fmt.Println(query) // sort=created_at&page=2

	// Blade @js / Js::from hex-escapes quotes and HTML-sensitive characters.
	expr, err := js.From(ordered, php.JSONNone, 512)
	if err != nil {
		panic(err)
	}
	fmt.Println(expr)
	// JSON.parse('{\u0022sort\u0022:\u0022created_at\u0022,\u0022page\u0022:2}')
}
```

## 5. Enforce resource limits and inspect typed errors

When formatting untrusted input (such as user-provided repeat counts, regex patterns, or delimited lists), pass a tighter `format.Limits` budget and match failures with `errors.Is` or `errors.As`.

```go
package main

import (
	"errors"
	"fmt"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/php"
)

func main() {
	tight := format.Limits{
		MaxOutputBytes:     32,
		MaxCollectionItems: 5,
	}

	if _, err := php.StrRepeatWithLimits("abcd", 16, tight); errors.Is(err, format.ErrLimitExceeded) {
		var fmtErr *format.Error
		if errors.As(err, &fmtErr) {
			fmt.Println("blocked:", fmtErr.Kind(), fmtErr.Message())
		}
	}

	if _, err := php.PregSplitWithLimits("/,/", "a,b,c,d,e,f", php.SplitOptions{}, tight); errors.Is(err, format.ErrLimitExceeded) {
		fmt.Println("item cap enforced")
	}
}
```

## 6. Wire formatting helpers into Laravel for Go templates

Register `formatting.Package(...)` in `laravel.Options.Packages` with a timezone, ICU number locale and optional clock. All 16 template functions become available in `html/template`, and your app's own `ViewFuncs` can still override individual helpers.

```go
package main

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"
	"time"

	formatting "github.com/bowerbird-si/laravel-go-format/laravel"
	"github.com/bowerbird-si/laravel-go-format/number"
	"go.laravel.com"
	"go.laravel.com/view"
)

func renderInvoice(ctx context.Context, cfg laravel.Config) (string, error) {
	fr, err := number.NewLocale("fr", number.ICU76)
	if err != nil {
		return "", err
	}
	frozen := time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC)

	app, err := laravel.New(laravel.Options{
		Config: cfg,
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
		return "", err
	}
	defer app.Close()

	out, err := view.Render(app.Context(ctx), "invoice", map[string]any{
		"Title":    "december_invoice",
		"Total":    1234.5,
		"TaxRate":  21.0,
		"IssuedAt": frozen.Add(-2 * time.Hour),
		"State":    map[string]any{"currency": "EUR", "draft": false},
	})
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func main() {
	fmt.Println("See laravel/cookbook_test.go for the runnable test.")
}
```

Output rendered for the template above:

```html
<h1>December Invoice</h1>
<p>1 234,50 € (21,0 %)</p>
<p>1,234.50 | criteria</p>
<time>2026-12-06 13:30 (2 hours ago)</time>
<script>const state = JSON.parse('{\u0022currency\u0022:\u0022EUR\u0022,\u0022draft\u0022:false}');</script>
```

## 7. Render user Markdown with HTML policies, limits, and GFM tables

Render untrusted user comments with raw HTML stripped or escaped and unsafe URL schemes blocked, while keeping GFM tables (including escaped pipes `\|`) working identically to League CommonMark. `str.Markdown` is not a full HTML sanitizer: for untrusted input, use `str.MarkdownWithLimits` or `str.InlineMarkdownWithLimits` and apply your application's HTML safety policy before marking rendered output as trusted (see [Security](security.md)).

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-format/str"
)

func main() {
	// GFM table with an escaped pipe inside a cell.
	tableInput := "| Expr | Status |\n| --- | --- |\n| a \\| b | ok |\n"
	fmt.Print(str.Markdown(tableInput))

	// Strip raw HTML and disable javascript:/vbscript:/file:/non-image data: links.
	comment := "See <script>alert(1)</script>[docs](javascript:alert(1)) and **notes**."
	stripped := str.Markdown(comment, str.MarkdownOptions{
		HTMLInput:        "strip",
		AllowUnsafeLinks: false,
		SoftBreak:        "\n",
	})
	fmt.Print(stripped)
	// <p>See alert(1)<a>docs</a> and <strong>notes</strong>.</p>

	// Escape raw HTML in single-line inline labels.
	inline := str.InlineMarkdown("Use `<b>` or <em>emphasis</em> with [site](https://example.com)", str.MarkdownOptions{
		HTMLInput:        "escape",
		AllowUnsafeLinks: false,
		SoftBreak:        "\n",
	})
	fmt.Print(inline)
	// Use <code>&lt;b&gt;</code> or &lt;em&gt;emphasis&lt;/em&gt; with <a href="https://example.com">site</a>
}
```

Always set `SoftBreak: "\n"` when constructing a custom `str.MarkdownOptions` struct if you want newline soft breaks; the Go zero value `""` joins soft-wrapped lines directly.

## 8. Round-trip multi-locale numbers across ICU snapshots

Use separate immutable `number.Locale` instances when serving users in French (`fr`), German (`de`), or Indian English (`en_IN`) concurrently, and parse formatted values back into Go numbers.

```go
package main

import (
	"fmt"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/number"
)

func main() {
	fr76, err := number.NewLocale("fr", number.ICU76)
	if err != nil {
		panic(err)
	}
	fr76 = fr76.WithCurrency("EUR")

	enIN, err := number.NewLocale("en_IN", number.ICU76)
	if err != nil {
		panic(err)
	}

	eur, _ := fr76.Currency(format.Float(1234.5), "")
	indian := enIN.Format(format.Int(1234567))

	parsedFR, okFR := fr76.ParseFloat("1\u202f234,50")
	parsedIN, okIN := enIN.ParseInt("12,34,567")

	fmt.Printf("%q %q\n", eur, indian)
	// "1\u202f234,50\u00a0€" "12,34,567"
	fmt.Println(okFR, parsedFR, okIN, parsedIN)
	// true 1234.5 true 1234567
}
```

## 9. Build DST-safe schedules, timezone shifts, and interval breakdowns

Combine `ShiftTimezone` (keep the wall clock and attach a zone), `SetTimezone` (convert an instant to UTC), exclusive `carbon.Period` bounds, and `DiffAsCarbonInterval`.

```go
package main

import (
	"fmt"
	"time"

	"github.com/bowerbird-si/laravel-go-format/carbon"
)

func main() {
	// Reinterpret 09:00 wall clock on EU DST spring-forward day as Brussels local time.
	wall := carbon.FromTime(time.Date(2026, 3, 29, 9, 0, 0, 0, time.UTC))
	brusselsWall, err := wall.ShiftTimezone("Europe/Brussels")
	if err != nil {
		panic(err)
	}
	utcInstant, err := brusselsWall.SetTimezone("UTC")
	if err != nil {
		panic(err)
	}
	fmt.Println(carbon.Format(brusselsWall, "Y-m-d H:i T")) // 2026-03-29 09:00 CEST
	fmt.Println(carbon.Format(utcInstant, "Y-m-d H:i T"))   // 2026-03-29 07:00 UTC

	// Half-open recurring period [start, end) with a 1-week step.
	start := carbon.FromTime(time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC))
	end := carbon.FromTime(time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC))
	step, err := carbon.IntervalOf("week", 1)
	if err != nil {
		panic(err)
	}
	period, err := carbon.NewPeriod(start).WithInterval(step)
	if err != nil {
		panic(err)
	}
	dates, err := period.WithEnd(end).Excluding(false, true).ToArray()
	if err != nil {
		panic(err)
	}
	for _, d := range dates {
		fmt.Println(carbon.ToDateString(d))
	}
	// 2026-12-01
	// 2026-12-08

	diff := carbon.DiffAsCarbonInterval(start, end, true)
	label, err := diff.ForHumans(carbon.HumanOptions{Parts: 2, Join: true})
	if err != nil {
		panic(err)
	}
	fmt.Println(label) // 2 weeks
}
```

## 10. Decode, preserve key order, and safely embed PHP JSON payloads

Decode JSON into an ordered associative PHP array (`associative = true`) vs a `stdClass` object (`associative = false`), re-encode with Blade HTML-escaping flags while keeping key order intact, and produce a safe inline JavaScript expression via `js.From`.

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-format/arr"
	"github.com/bowerbird-si/laravel-go-format/js"
	"github.com/bowerbird-si/laravel-go-format/php"
)

func main() {
	raw := `{"z":1,"a":"<script>x</script>","items":[10,20]}`

	assoc, err := php.JSONDecodeWith(raw, true, 512, php.JSONNone)
	if err != nil {
		panic(err)
	}
	obj, err := php.JSONDecodeWith(raw, false, 512, php.JSONNone)
	if err != nil {
		panic(err)
	}
	fmt.Println(arr.Accessible(assoc), arr.Accessible(obj)) // true false

	encoded, err := php.JSONEncode(assoc, php.JSONBlade|php.JSONUnescapedUnicode)
	if err != nil {
		panic(err)
	}
	fmt.Println(encoded)
	// {"z":1,"a":"\u003Cscript\u003Ex\u003C\/script\u003E","items":[10,20]}

	expr, err := js.From(assoc, php.JSONNone, 512)
	if err != nil {
		panic(err)
	}
	fmt.Println(expr)
	// JSON.parse('{\u0022z\u0022:1,\u0022a\u0022:\u0022\\u003Cscript\\u003Ex\\u003C\\\/script\\u003E\u0022,\u0022items\u0022:[10,20]}')
}
```

## Next steps

- [Getting started](getting-started.md) — install the module and register Laravel view helpers.
- [API reference](api-reference.md) — index of all exported functions, types, and options.
- [Migrating from PHP](migrating-from-php.md) — call mapping and PHP-to-Go differences.
- [Troubleshooting](troubleshooting.md) — `format.Error` sentinels, rounding, and timezone fixes.
