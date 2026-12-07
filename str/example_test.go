package str_test

import (
	"fmt"
	"strings"
	"time"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/str"
)

func ExampleSlug() {
	fmt.Println(str.Slug("Café & tea @ noon"))
	fmt.Println(str.Slug("Café & tea", str.SlugOptions{
		Separator:  "_",
		Language:   "en",
		Dictionary: [][2]string{{"&", "and"}},
	}))
	// Output:
	// cafe-tea-at-noon
	// cafe_and_tea
}

func ExampleHeadline() {
	fmt.Println(str.Headline("release_notes_2026"))
	fmt.Println(str.Headline("emailNotificationSent"))
	// Output:
	// Release Notes 2026
	// Email Notification Sent
}

func ExampleLimit() {
	// East Asian wide characters count as width 2, matching PHP mb_strimwidth.
	fmt.Println(str.Limit("東京", 2))
	fmt.Println(str.Limit("東京タワー", 4, str.LimitOptions{End: "…"}))
	fmt.Println(str.Limit("Shipping updates for winter orders", 20, str.LimitOptions{
		End:           "…",
		PreserveWords: true,
	}))
	// Output:
	// 東...
	// 東京…
	// Shipping updates for…
}

func ExampleCamel() {
	fmt.Println(str.Camel("foo_bar_baz"))
	fmt.Println(str.Pascal("foo_bar_baz"))
	fmt.Println(str.Studly("foo_bar_baz"))
	fmt.Println(str.Snake("fooBarBaz"))
	fmt.Println(str.Kebab("fooBarBaz"))
	fmt.Println(str.Title("hello world"))
	fmt.Println(str.Apa("a guide to go formatting"))
	// Output:
	// fooBarBaz
	// FooBarBaz
	// FooBarBaz
	// foo_bar_baz
	// foo-bar-baz
	// Hello World
	// A Guide to Go Formatting
}

func ExamplePlural() {
	fmt.Println(str.Plural("criterion", format.Int(2)))
	fmt.Println(str.Plural("criterion", format.Int(1)))
	fmt.Println(str.Singular("criteria"))
	fmt.Println(str.Counted("city", format.Int(1200)))
	fmt.Println(str.PluralStudly("VerifiedHuman", format.Int(2)))
	// Output:
	// criteria
	// criterion
	// criterion
	// 1,200 cities
	// VerifiedHumans
}

func ExampleMask() {
	masked, err := str.Mask("user-secret-token", "*", 5, 6)
	if err != nil {
		panic(err)
	}
	fmt.Println(masked)
	// Output: user-******-token
}

func ExamplePadBoth() {
	both, err := str.PadBoth("Go", 6, "-")
	if err != nil {
		panic(err)
	}
	left, err := str.PadLeft("42", 5, "0")
	if err != nil {
		panic(err)
	}
	right, err := str.PadRight("Go", 5, ".")
	if err != nil {
		panic(err)
	}
	fmt.Println(both, left, right)
	// Output: --Go-- 00042 Go...
}

func ExampleWrap() {
	fmt.Println(str.Wrap("Laravel", "\""))
	fmt.Println(str.Wrap("item", "[", "]"))
	fmt.Println(str.Unwrap("[item]", "[", "]"))
	// Output:
	// "Laravel"
	// [item]
	// item
}

func ExampleWordWrap() {
	wrapped, err := str.WordWrap("alpha beta gamma delta", str.WordWrapOptions{
		Width: 10,
		Break: "\n",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(wrapped)
	// Output:
	// alpha beta
	// gamma
	// delta
}

func ExampleExcerpt() {
	out, ok := str.Excerpt("This is my name and my story", "my name", str.ExcerptOptions{
		Radius:   format.Int(5),
		Omission: "…",
	})
	fmt.Println(ok, out)
	// Output: true …s is my name and…
}

func ExampleMarkdown() {
	// GFM table with an escaped pipe inside a cell.
	table := "| Expr | Result |\n| --- | --- |\n| a \\| b | ok |\n"
	fmt.Print(str.Markdown(table))

	// Safe HTML policies: "strip" removes raw tags; "escape" encodes them.
	fmt.Print(str.Markdown("Hello <script>alert(1)</script> **world**", str.MarkdownOptions{
		HTMLInput: "strip",
		SoftBreak: "\n",
	}))
	fmt.Print(str.Markdown("Hello <em>raw</em>", str.MarkdownOptions{
		HTMLInput: "escape",
		SoftBreak: "\n",
	}))
	// Output:
	// <table>
	// <thead>
	// <tr>
	// <th>Expr</th>
	// <th>Result</th>
	// </tr>
	// </thead>
	// <tbody>
	// <tr>
	// <td>a | b</td>
	// <td>ok</td>
	// </tr>
	// </tbody>
	// </table>
	// <p>Hello alert(1) <strong>world</strong></p>
	// <p>Hello &lt;em&gt;raw&lt;/em&gt;</p>
}

func ExampleInlineMarkdown() {
	// Block unsafe javascript: links by leaving AllowUnsafeLinks false.
	safe := str.InlineMarkdown("Click [here](javascript:alert(1)) and **read**", str.MarkdownOptions{
		HTMLInput:        "escape",
		AllowUnsafeLinks: false,
		SoftBreak:        "\n",
	})
	fmt.Print(safe)
	// Output: Click <a>here</a> and <strong>read</strong>
}

func ExampleMatch() {
	ok, err := str.IsMatch("/^v[0-9]+\\.[0-9]+$/", "v1.4")
	if err != nil {
		panic(err)
	}
	ver, err := str.Match("/v([0-9]+\\.[0-9]+)/", "release v1.4 ready")
	if err != nil {
		panic(err)
	}
	tags, err := str.MatchAll("/#([a-z]+)/", "ship #go and #laravel")
	if err != nil {
		panic(err)
	}
	fmt.Println(ok, ver, strings.Join(tags, ","))
	// Output: true 1.4 go,laravel
}

func ExampleReplaceMatches() {
	out, err := str.ReplaceMatches("/[0-9]+/", "#", "order 42 item 9")
	if err != nil {
		panic(err)
	}
	cb, err := str.ReplaceMatchesFunc("/(?P<word>[a-z]+)/", "go 1.27", func(m str.RegexMatch) string {
		return strings.ToUpper(m.Named["word"].Text)
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
	fmt.Println(cb)
	// Output:
	// order # item #
	// GO 1.27
}

func ExampleOf_chain() {
	cleaned := str.Of("  release_notes_2026  ").
		Trim().
		Headline().
		Append(" (v1)").
		String()
	fmt.Println(cleaned)
	// Output: Release Notes 2026 (v1)
}

func ExampleStringable_Scan() {
	parts, err := str.Of("invoice-0042 19.95").Scan("%[a-z]-%d %f")
	if err != nil {
		panic(err)
	}
	fmt.Println(parts[0], parts[1], parts[2])
	// Output: invoice 42 19.95
}

func ExampleUUID7() {
	// Pass an explicit timestamp instead of using a global freeze hook.
	ts := time.UnixMilli(0).UTC()
	id, err := str.UUID7(ts)
	if err != nil {
		panic(err)
	}
	// Timestamp 0 encodes to "00000000-0000-7..." and validates as UUIDv7.
	fmt.Println(strings.HasPrefix(id, "00000000-0000-7"), str.IsUUID(id, 7))
	// Output: true true
}

func ExampleULID() {
	// Pass an explicit timestamp to keep identifier generation caller-scoped.
	ts := time.UnixMilli(0).UTC()
	id, err := str.ULID(ts)
	if err != nil {
		panic(err)
	}
	// Timestamp 0 encodes to ten leading Crockford zeroes and validates as ULID.
	fmt.Println(strings.HasPrefix(id, "0000000000"), str.IsULID(id))
	// Output: true true
}

func ExampleSplitRegex() {
	parts, err := str.SplitRegex("/[\\s,]+/", "go, rust  php", -1, 0)
	if err != nil {
		panic(err)
	}
	for _, p := range parts {
		fmt.Println(p.Text)
	}
	// Output:
	// go
	// rust
	// php
}

func ExampleIs() {
	fmt.Println(str.Is("orders.*", "orders.create"))
	fmt.Println(str.Is("orders.*", "users.index"))
	fmt.Println(str.IsAny([]string{"admin/*", "api/*"}, "api/v1/items"))
	// Output:
	// true
	// false
	// true
}

func ExampleMarkdownWithLimits() {
	out, err := str.MarkdownWithLimits("**Hello** <script>alert(1)</script>", format.DefaultLimits(), str.MarkdownOptions{
		HTMLInput:        "strip",
		AllowUnsafeLinks: false,
		SoftBreak:        "\n",
	})
	if err != nil {
		panic(err)
	}
	fmt.Print(out)
	// Output: <p><strong>Hello</strong> alert(1)</p>
}

func ExampleInlineMarkdownWithLimits() {
	out, err := str.InlineMarkdownWithLimits("See [docs](javascript:alert(1)) & **notes**", format.DefaultLimits(), str.MarkdownOptions{
		HTMLInput:        "escape",
		AllowUnsafeLinks: false,
		SoftBreak:        "\n",
	})
	if err != nil {
		panic(err)
	}
	fmt.Print(out)
	// Output: See <a>docs</a> &amp; <strong>notes</strong>
}
