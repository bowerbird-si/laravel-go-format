package format_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/arr"
	"github.com/bowerbird-si/laravel-go-format/carbon"
	"github.com/bowerbird-si/laravel-go-format/js"
	"github.com/bowerbird-si/laravel-go-format/number"
	"github.com/bowerbird-si/laravel-go-format/php"
	"github.com/bowerbird-si/laravel-go-format/str"
)

func TestHomeExamples(t *testing.T) {
	// Example 1: The traps it removes.
	if got := fmt.Sprintf("%.2f", 1.005); got != "1.00" {
		t.Fatalf("fmt.Sprintf = %q, want 1.00", got)
	}
	numOut, err := php.NumberFormat(format.Float(1.005), 2)
	if err != nil || numOut != "1.01" {
		t.Fatalf("php.NumberFormat = %q, %v, want 1.01", numOut, err)
	}
	if got := php.Echo(0.1 + 0.2); got != "0.3" {
		t.Fatalf("php.Echo = %q, want 0.3", got)
	}
	if got := str.Limit("東京", 2); got != "東..." {
		t.Fatalf("str.Limit = %q, want 東...", got)
	}
	if got := str.Slug("Café Mañana & Co."); got != "cafe-manana-co" {
		t.Fatalf("str.Slug = %q, want cafe-manana-co", got)
	}
	if got := str.Plural("criterion", format.Int(2)); got != "criteria" {
		t.Fatalf("str.Plural = %q, want criteria", got)
	}
	if got := number.FileSize(format.Int(1000)); got != "1 KB" {
		t.Fatalf("number.FileSize = %q, want 1 KB", got)
	}
	jpy, ok := number.Currency(format.Float(1234.5), "JPY")
	if !ok || jpy != "¥1,234" {
		t.Fatalf("number.Currency JPY = %q, %v, want ¥1,234", jpy, ok)
	}
	date := carbon.FromTime(time.Date(2026, 12, 3, 14, 30, 7, 0, time.UTC))
	if got := carbon.Format(date, "l jS F"); got != "Thursday 3rd December" {
		t.Fatalf("carbon.Format = %q, want Thursday 3rd December", got)
	}

	// Example 3: Relative dates, the Carbon way.
	now := carbon.FromTime(time.Date(2026, 12, 3, 14, 30, 0, 0, time.UTC))
	created := carbon.FromTime(time.Date(2026, 11, 3, 14, 30, 0, 0, time.UTC))
	soon := carbon.FromTime(time.Date(2027, 1, 2, 14, 30, 0, 0, time.UTC))
	seen := carbon.FromTime(time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC))

	if got, err := carbon.DiffForHumans(created, now, false); err != nil || got != "1 month ago" {
		t.Fatalf("created vs now = %q, %v", got, err)
	}
	if got, err := carbon.DiffForHumans(soon, now, false); err != nil || got != "4 weeks from now" {
		t.Fatalf("soon vs now = %q, %v", got, err)
	}
	if got, err := carbon.DiffForHumans(created, soon, true); err != nil || got != "1 month before" {
		t.Fatalf("created vs soon = %q, %v", got, err)
	}
	if got, err := carbon.DiffForHumans(seen, now, false, carbon.HumanOptions{Short: true}); err != nil || got != "2h ago" {
		t.Fatalf("seen short = %q, %v", got, err)
	}
	if got, err := carbon.DiffForHumans(seen, now, false, carbon.HumanOptions{Parts: 2, Join: true}); err != nil || got != "2 hours and 30 minutes ago" {
		t.Fatalf("seen parts=2 join = %q, %v", got, err)
	}
}

func TestCookbookStringsAndArrays(t *testing.T) {
	// Default slug uses "-", English transliteration, and "@" -> "at".
	if got := str.Slug("Café & tea @ noon"); got != "cafe-tea-at-noon" {
		t.Fatalf("default Slug = %q", got)
	}

	// Custom SlugOptions must set Language explicitly if transliteration is wanted.
	customSlug := str.Slug("Café & tea", str.SlugOptions{
		Separator:  "_",
		Language:   "en",
		Dictionary: [][2]string{{"&", "and"}},
	})
	if customSlug != "cafe_and_tea" {
		t.Fatalf("custom Slug = %q", customSlug)
	}

	// Fluent Stringable chain and display-width truncation.
	cleaned := str.Of("  release_notes_2026  ").Trim().Headline().String()
	if cleaned != "Release Notes 2026" {
		t.Fatalf("Stringable Headline = %q", cleaned)
	}
	summary := str.Limit("Shipping updates for winter orders", 20, str.LimitOptions{
		End:           "…",
		PreserveWords: true,
	})
	if summary != "Shipping updates for…" {
		t.Fatalf("Limit PreserveWords = %q", summary)
	}
	if got := str.Limit("東京タワー", 4, str.LimitOptions{End: "…"}); got != "東京…" {
		t.Fatalf("CJK Limit = %q", got)
	}

	// Dotted lookup and natural-language list joining with arr.
	meta := php.NewArray()
	meta.Insert(php.StringKey("region"), "EU")
	payload := php.NewArray()
	payload.Insert(php.StringKey("meta"), meta)

	region := arr.Get(payload, "meta.region", "US")
	if php.Strval(region) != "EU" {
		t.Fatalf("arr.Get = %q", php.Strval(region))
	}
	list, err := arr.JoinWith([]string{"Go", "SQL", "HTML"}, ", ", " and ")
	if err != nil || php.Strval(list) != "Go, SQL and HTML" {
		t.Fatalf("arr.JoinWith = %q, %v", php.Strval(list), err)
	}
}

func TestCookbookNumbersAndLocales(t *testing.T) {
	// Value-scoped locales are safe to reuse across concurrent requests.
	de, err := number.NewLocale("de", number.ICU76)
	if err != nil {
		t.Fatal(err)
	}
	de = de.WithCurrency("EUR")

	amount, ok := de.Currency(format.Float(1234.5), "")
	if !ok || amount != "1.234,50\u00a0€" {
		t.Fatalf("de.Currency = %q, %v", amount, ok)
	}
	tax := de.Percentage(format.Float(21), number.WithPrecision(1))
	if tax != "21,0\u00a0%" {
		t.Fatalf("de.Percentage = %q", tax)
	}
	size := number.FileSize(format.Int(2048), number.WithPrecision(1))
	if size != "2.0 KB" {
		t.Fatalf("FileSize = %q", size)
	}
	// ICU rounds ties half-to-even, so 1.25M abbreviates to 1.2M.
	compact := number.Abbreviate(format.Int(1250000), number.WithPrecision(1))
	if compact != "1.2M" {
		t.Fatalf("Abbreviate = %q", compact)
	}

	// Parse localized decimal input back into a Go float64.
	parsed, ok := de.ParseFloat("1.234,50")
	if !ok || parsed != 1234.5 {
		t.Fatalf("de.ParseFloat = %v, %v", parsed, ok)
	}

	// Contrast ICU half-even (Number) with PHP half-away-from-zero (php.NumberFormat).
	if got := number.Format(format.Float(2.5), number.WithPrecision(0)); got != "2" {
		t.Fatalf("number.Format(2.5, 0) = %q, want 2", got)
	}
	phpRounded, err := php.NumberFormat(format.Float(2.5), 0)
	if err != nil || phpRounded != "3" {
		t.Fatalf("php.NumberFormat(2.5, 0) = %q, %v, want 3", phpRounded, err)
	}
	// Preserve every digit of large 64-bit integers with format.Int.
	exactInt, err := php.NumberFormat(format.Int(9007199254740993), 0)
	if err != nil || exactInt != "9,007,199,254,740,993" {
		t.Fatalf("php.NumberFormat large int = %q, %v", exactInt, err)
	}
}

func TestCookbookCarbonDatesAndPeriods(t *testing.T) {
	now := carbon.FromTime(time.Date(2026, 12, 6, 14, 30, 0, 0, time.UTC))

	due, err := carbon.Parse("next monday 09:00", "Europe/Brussels", now)
	if err != nil {
		t.Fatal(err)
	}
	if got := carbon.Format(due, "Y-m-d H:i T"); got != "2026-12-07 09:00 CET" {
		t.Fatalf("carbon.Format = %q", got)
	}
	if got := carbon.TranslatedFormat(due, "l j F Y", "nl"); got != "maandag 7 december 2026" {
		t.Fatalf("TranslatedFormat nl = %q", got)
	}

	// Relative wording in another built-in locale (28 locales included by default).
	published := carbon.FromTime(time.Date(2026, 12, 6, 11, 30, 0, 0, time.UTC))
	rel, err := carbon.DiffForHumans(published, now, false, carbon.HumanOptions{Locale: "fr"})
	if err != nil || rel != "il y a 3 heures" {
		t.Fatalf("DiffForHumans fr = %q, %v", rel, err)
	}

	// Generate a recurring weekly schedule with CarbonPeriod.
	step, err := carbon.IntervalOf("week", 1)
	if err != nil {
		t.Fatal(err)
	}
	period, err := carbon.NewPeriod(due).WithInterval(step)
	if err != nil {
		t.Fatal(err)
	}
	dates, err := period.WithRecurrences(3).ToArray()
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 3 {
		t.Fatalf("len(dates) = %d, want 3", len(dates))
	}
	wantDates := []string{"2026-12-07", "2026-12-14", "2026-12-21"}
	for i, d := range dates {
		if got := carbon.ToDateString(d); got != wantDates[i] {
			t.Fatalf("dates[%d] = %q, want %q", i, got, wantDates[i])
		}
	}
}

func TestCookbookPHPAndJS(t *testing.T) {
	// Split a comma/semicolon list with PHP flags and byte offsets.
	parts, err := php.PregSplitWith("/[,;]+/", "alpha,,beta;gamma", php.SplitOptions{
		Flags: php.PREG_SPLIT_NO_EMPTY | php.PREG_SPLIT_OFFSET_CAPTURE,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 3 || string(parts[0].Text) != "alpha" || parts[1].Offset != 7 || string(parts[2].Text) != "gamma" {
		t.Fatalf("PregSplitWith = %+v", parts)
	}

	// PHP sprintf with positional argument swapping.
	line, err := php.Sprintf("%2$s: %1$04d", 42, "Invoice")
	if err != nil || line != "Invoice: 0042" {
		t.Fatalf("php.Sprintf = %q, %v", line, err)
	}

	// Deterministic PHP array key order (Go maps sort lexically in php.Value).
	ordered := php.NewArray()
	ordered.Insert(php.StringKey("sort"), "created_at")
	ordered.Insert(php.StringKey("page"), 2)
	query, err := php.HTTPBuildQuery(ordered)
	if err != nil || query != "sort=created_at&page=2" {
		t.Fatalf("HTTPBuildQuery = %q, %v", query, err)
	}

	// Encode a value as a Blade @js / Js::from JavaScript expression (hex-escaping quotes and HTML).
	expr, err := js.From(ordered, php.JSONNone, 512)
	if err != nil || expr != `JSON.parse('{\u0022sort\u0022:\u0022created_at\u0022,\u0022page\u0022:2}')` {
		t.Fatalf("js.From = %q, %v", expr, err)
	}
}

func TestCookbookLimitsAndErrors(t *testing.T) {
	tight := format.Limits{
		MaxOutputBytes:     32,
		MaxCollectionItems: 5,
	}

	_, err := php.StrRepeatWithLimits("abcd", 16, tight)
	if !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded, got %v", err)
	}

	var fmtErr *format.Error
	if !errors.As(err, &fmtErr) || fmtErr.Kind() != format.KindLimitExceeded {
		t.Fatalf("expected *format.Error KindLimitExceeded, got %T %v", err, err)
	}

	_, err = php.PregSplitWithLimits("/,/", "a,b,c,d,e,f", php.SplitOptions{}, tight)
	if !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("expected item limit ErrLimitExceeded, got %v", err)
	}
}

func TestCookbookMarkdownPolicies(t *testing.T) {
	// GFM table with an escaped pipe inside a cell.
	tableInput := "| Expr | Status |\n| --- | --- |\n| a \\| b | ok |\n"
	tableHTML := str.Markdown(tableInput)
	wantTable := "<table>\n<thead>\n<tr>\n<th>Expr</th>\n<th>Status</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td>a | b</td>\n<td>ok</td>\n</tr>\n</tbody>\n</table>\n"
	if tableHTML != wantTable {
		t.Fatalf("Markdown table =\n%q\nwant:\n%q", tableHTML, wantTable)
	}

	// Untrusted comment: strip raw HTML and neutralize unsafe links.
	comment := "See <script>alert(1)</script>[docs](javascript:alert(1)) and **notes**."
	stripped := str.Markdown(comment, str.MarkdownOptions{
		HTMLInput:        "strip",
		AllowUnsafeLinks: false,
		SoftBreak:        "\n",
	})
	if stripped != "<p>See alert(1)<a>docs</a> and <strong>notes</strong>.</p>\n" {
		t.Fatalf("Markdown strip = %q", stripped)
	}

	// Inline Markdown with HTML escaping for single-line UI labels.
	inline := str.InlineMarkdown("Use `<b>` or <em>emphasis</em> with [site](https://example.com)", str.MarkdownOptions{
		HTMLInput:        "escape",
		AllowUnsafeLinks: false,
		SoftBreak:        "\n",
	})
	wantInline := "Use <code>&lt;b&gt;</code> or &lt;em&gt;emphasis&lt;/em&gt; with <a href=\"https://example.com\">site</a>\n"
	if inline != wantInline {
		t.Fatalf("InlineMarkdown escape = %q, want %q", inline, wantInline)
	}
}

func TestCookbookMultiLocaleRoundTrip(t *testing.T) {
	fr72, err := number.NewLocale("fr", number.ICU72)
	if err != nil {
		t.Fatal(err)
	}
	fr76, err := number.NewLocale("fr", number.ICU76)
	if err != nil {
		t.Fatal(err)
	}
	enIN, err := number.NewLocale("en_IN", number.ICU76)
	if err != nil {
		t.Fatal(err)
	}

	// ICU 72 and ICU 76 French grouping use narrow no-break space U+202F; compare snapshots cleanly.
	fmt72 := fr72.WithCurrency("EUR")
	fmt76 := fr76.WithCurrency("EUR")
	got72, ok := fmt72.Currency(format.Float(1234.5), "")
	if !ok || got72 != "1\u202f234,50\u00a0€" {
		t.Fatalf("fr72 Currency = %q, %v", got72, ok)
	}
	got76, ok := fmt76.Currency(format.Float(1234.5), "")
	if !ok || got76 != "1\u202f234,50\u00a0€" {
		t.Fatalf("fr76 Currency = %q, %v", got76, ok)
	}

	// Indian grouping places commas at 2-digit intervals after the first 3 digits.
	inFormatted := enIN.Format(format.Int(1234567))
	if inFormatted != "12,34,567" {
		t.Fatalf("en_IN Format = %q, want 12,34,567", inFormatted)
	}

	// Round-trip localized decimal input back into Go floats and ints.
	parsedFR, ok := fmt76.ParseFloat("1\u202f234,50")
	if !ok || parsedFR != 1234.5 {
		t.Fatalf("fr76 ParseFloat = %v, %v", parsedFR, ok)
	}
	parsedIN, ok := enIN.ParseInt("12,34,567")
	if !ok || parsedIN != 1234567 {
		t.Fatalf("en_IN ParseInt = %v, %v", parsedIN, ok)
	}
}

func TestCookbookCarbonSchedulesAndTimezones(t *testing.T) {
	// ShiftTimezone reinterprets the same wall clock in another zone; SetTimezone converts the instant.
	wall := carbon.FromTime(time.Date(2026, 3, 29, 9, 0, 0, 0, time.UTC))
	brusselsWall, err := wall.ShiftTimezone("Europe/Brussels")
	if err != nil {
		t.Fatal(err)
	}
	// 2026-03-29 09:00 in Brussels is after DST spring-forward (CEST, +02:00).
	if got := carbon.Format(brusselsWall, "Y-m-d H:i T"); got != "2026-03-29 09:00 CEST" {
		t.Fatalf("ShiftTimezone = %q", got)
	}
	utcInstant, err := brusselsWall.SetTimezone("UTC")
	if err != nil {
		t.Fatal(err)
	}
	if got := carbon.Format(utcInstant, "Y-m-d H:i T"); got != "2026-03-29 07:00 UTC" {
		t.Fatalf("SetTimezone = %q", got)
	}

	// Exclusive end bound on a recurring CarbonPeriod.
	start := carbon.FromTime(time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC))
	end := carbon.FromTime(time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC))
	step, err := carbon.IntervalOf("week", 1)
	if err != nil {
		t.Fatal(err)
	}
	period, err := carbon.NewPeriod(start).WithInterval(step)
	if err != nil {
		t.Fatal(err)
	}
	dates, err := period.WithEnd(end).Excluding(false, true).ToArray()
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 2 || carbon.ToDateString(dates[0]) != "2026-12-01" || carbon.ToDateString(dates[1]) != "2026-12-08" {
		t.Fatalf("period dates = %v", dates)
	}

	// Exact interval difference and human wording.
	diff := carbon.DiffAsCarbonInterval(start, end, true)
	label, err := diff.ForHumans(carbon.HumanOptions{Parts: 2, Join: true})
	if err != nil || label != "2 weeks" {
		t.Fatalf("Interval.ForHumans = %q, %v", label, err)
	}
}

func TestCookbookPHPPayloadInterop(t *testing.T) {
	// Decode JSON as an associative PHP array (preserving key order) vs stdClass object.
	raw := `{"z":1,"a":"<script>x</script>","items":[10,20]}`
	assoc, err := php.JSONDecodeWith(raw, true, 512, php.JSONNone)
	if err != nil {
		t.Fatal(err)
	}
	if !arr.Accessible(assoc) {
		t.Fatalf("decoded associative array should be arr.Accessible")
	}

	obj, err := php.JSONDecodeWith(raw, false, 512, php.JSONNone)
	if err != nil {
		t.Fatal(err)
	}
	if arr.Accessible(obj) {
		t.Fatalf("decoded stdClass object should not be arr.Accessible")
	}

	// Re-encode with Blade HTML-escaping flags, keeping original insertion order ("z" before "a").
	encoded, err := php.JSONEncode(assoc, php.JSONBlade|php.JSONUnescapedUnicode)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON := `{"z":1,"a":"\u003Cscript\u003Ex\u003C\/script\u003E","items":[10,20]}`
	if encoded != wantJSON {
		t.Fatalf("JSONEncode = %q, want %q", encoded, wantJSON)
	}

	// Embed safely as a JavaScript expression with js.From.
	expr, err := js.From(assoc, php.JSONNone, 512)
	if err != nil {
		t.Fatal(err)
	}
	wantExpr := `JSON.parse('{\u0022z\u0022:1,\u0022a\u0022:\u0022\\u003Cscript\\u003Ex\\u003C\\\/script\\u003E\u0022,\u0022items\u0022:[10,20]}')`
	if expr != wantExpr {
		t.Fatalf("js.From = %q, want %q", expr, wantExpr)
	}
}
