package str

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	format "github.com/bowerbird-si/laravel-go-format"
)

// ExampleOf demonstrates Str::of and its immutable chain.
func ExampleOf() {
	fmt.Println(Of("  Café Berlin  ").Trim().Slug())
	// Output: cafe-berlin
}

func TestExpansionLimits(t *testing.T) {
	for _, test := range []struct {
		name string
		call func() (string, error)
	}{
		{"repeat", func() (string, error) { return Repeat("🙂", math.MaxInt) }},
		{"padding", func() (string, error) { return PadBoth("a", math.MaxInt, "🙂") }},
		{"regex pattern", func() (string, error) { p := "/" + string(make([]byte, 16*1024)) + "/"; return Match(p, "a") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := test.call(); !errors.Is(err, format.ErrLimitExceeded) {
				t.Fatalf("expected limit error, got %v", err)
			}
		})
	}
}

func TestWildcardRejectsInvalidUTF8(t *testing.T) {
	if Is("x*", string([]byte{0xff})) {
		t.Fatal("wildcard accepted an invalid UTF-8 subject")
	}
	if Is(string([]byte{0xff})+"*", "x") {
		t.Fatal("wildcard accepted an invalid UTF-8 pattern")
	}
}

func TestStrictTransliterationRequiresTransformOnlyForNonASCII(t *testing.T) {
	if got, err := TransliterateStrict("abc", nil, nil); err != nil || got != "abc" {
		t.Fatalf("ASCII path: got %q, %v", got, err)
	}
	if _, err := TransliterateStrict("é", nil, nil); !errors.Is(err, format.ErrUnsupported) {
		t.Fatalf("missing transform: got %v", err)
	}
}

func TestMarkdownParityRegressions(t *testing.T) {
	for _, tc := range []struct {
		name   string
		inline bool
		input  string
		opts   []MarkdownOptions
		want   string
	}{
		{
			name:  "table-escaped-pipes-double",
			input: "| Head | Tail |\n| :--- | ---: |\n| a\\\\|b | tail |",
			want:  "<table>\n<thead>\n<tr>\n<th align=\"left\">Head</th>\n<th align=\"right\">Tail</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td align=\"left\">a|b</td>\n<td align=\"right\">tail</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "table-escaped-pipes-trailing",
			input: "| Head | Tail |\n|---|---|\n| a\\\\|",
			want:  "<table>\n<thead>\n<tr>\n<th>Head</th>\n<th>Tail</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td>a|</td>\n<td></td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "table-invalid-header-escaped-pipe",
			input: "| a\\\\|b |\n|---|---|",
			want:  "<p>| a\\|b |\n|---|---|</p>\n",
		},
		{
			name:  "raw-html-escape-preserves-quotes",
			input: "| H | T |\n|---|---|\n| <i title=\"a\\\\|b\">x</i> | ok |",
			opts:  []MarkdownOptions{{HTMLInput: "escape", AllowUnsafeLinks: false, SoftBreak: "\n"}},
			want:  "<table>\n<thead>\n<tr>\n<th>H</th>\n<th>T</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td>&lt;i title=\"a\\|b\"&gt;x&lt;/i&gt;</td>\n<td>ok</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "tab-before-hard-break",
			input: "foo\t \t  \nbar",
			want:  "<p>foo\t \t<br />\nbar</p>\n",
		},
		{
			name:   "inline-tab-before-soft-break",
			inline: true,
			input:  "foo\t\nbar",
			want:   "foo\t\nbar\n",
		},
		{
			name:  "autolink-source-boundaries",
			input: "\"http://example.org\" <span>http://example.org</span> HTTP://example.org WWW.example.org",
			want:  "<p>&quot;http://example.org&quot; <span>http://example.org</span> <a href=\"HTTP://example.org\">HTTP://example.org</a> <a href=\"WWW.example.org\">WWW.example.org</a></p>\n",
		},
		{
			name:  "autolink-email-delimiters",
			input: "(_A_@_.A mailto:a@b.c/.d@e.f a@b.c- a@b.c_ a@b.c..",
			want:  "<p>(<a href=\"mailto:_A_@_.A\">_A_@_.A</a> mailto:<a href=\"mailto:a@b.c\">a@b.c</a>/<a href=\"mailto:.d@e.f\">.d@e.f</a> a@b.c- a@b.c_ <a href=\"mailto:a@b.c.\">a@b.c.</a>.</p>\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			if tc.inline {
				got = InlineMarkdown(tc.input, tc.opts...)
			} else {
				got = Markdown(tc.input, tc.opts...)
			}
			if got != tc.want {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

func TestMarkdownSecurityAndEdgeCases(t *testing.T) {
	// Edge cases from independent audit (#2, #3, #4, #5) and security review (M2, M3).
	for _, tc := range []struct {
		name   string
		inline bool
		input  string
		opts   []MarkdownOptions
		want   string
	}{
		{
			name:  "intraword-underscore-email-not-split",
			input: `"first_last@example.com" 'first_last@example.com' email=first_last@example.com`,
			want:  "<p>&quot;first_last@example.com&quot; 'first_last@example.com' email=first_last@example.com</p>\n",
		},
		{
			name:  "paren-url-followed-by-sentence-punct",
			input: "(http://example.com). (http://example.com)? http://example.com!? (see http://example.com), (http://example.com/a(b)). (http://google.com/ok.)",
			want:  "<p>(<a href=\"http://example.com\">http://example.com</a>). (<a href=\"http://example.com\">http://example.com</a>)? <a href=\"http://example.com\">http://example.com</a>!? (see <a href=\"http://example.com\">http://example.com</a>), (<a href=\"http://example.com/a(b)\">http://example.com/a(b)</a>). (<a href=\"http://google.com/ok.\">http://google.com/ok.</a>)</p>\n",
		},
		{
			name:  "table-trailing-empty-cell",
			input: "| a ||\n|---|---|\n| 1 | 2 |",
			want:  "<table>\n<thead>\n<tr>\n<th>a</th>\n<th></th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td>1</td>\n<td>2</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "table-after-mismatched-delimiter-in-paragraph",
			input: "intro\n|---|---|\n| A | B |\n|---|---|\n| 1 | 2 |",
			want:  "<p>intro\n|---|---|</p>\n<table>\n<thead>\n<tr>\n<th>A</th>\n<th>B</th>\n</tr>\n</thead>\n<tbody>\n<tr>\n<td>1</td>\n<td>2</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "underscore-email-inside-emphasis",
			input: "*_A_@_.A* ~_A_@_.A~",
			want:  "<p><em><a href=\"mailto:_A_@_.A\">_A_@_.A</a></em> <del><a href=\"mailto:_A_@_.A\">_A_@_.A</a></del></p>\n",
		},
		{
			name:  "triple-tilde-before-url",
			input: "foo~~~http://example.org",
			want:  "<p>foo~~~<a href=\"http://example.org\">http://example.org</a></p>\n",
		},
		{
			name:  "www-underscore-domain-with-question-mark",
			input: "www.xxx.yyy._zzz?",
			want:  "<p><a href=\"http://www.xxx.yyy\">www.xxx.yyy</a>._zzz?</p>\n",
		},
		{
			name:  "reject-ascii-symbol-or-punctuation-only-hosts",
			input: "http://--- http://... http://| http://=",
			want:  "<p>http://--- http://... http://| http://=</p>\n",
		},
		{
			name:  "block-data-image-plus-xml",
			input: "[x](data:image/png+xml;base64,PHN2Zz4=) ![y](data:image/gif+xml,<svg/>) ![ok](data:image/png;base64,AAAA) ![ok2](data:image/webp,AAAA)",
			opts:  []MarkdownOptions{{HTMLInput: "escape", AllowUnsafeLinks: false, SoftBreak: "\n"}},
			want:  "<p><a>x</a> <img src=\"\" alt=\"y\" /> <img src=\"data:image/png;base64,AAAA\" alt=\"ok\" /> <img src=\"data:image/webp,AAAA\" alt=\"ok2\" /></p>\n",
		},
		{
			name:  "empty-html-input-fails-closed",
			input: "<img src=x onerror=alert(1)> **ok**",
			opts:  []MarkdownOptions{{AllowUnsafeLinks: false, SoftBreak: "\n"}},
			want:  "<p>&lt;img src=x onerror=alert(1)&gt; <strong>ok</strong></p>\n",
		},
		{
			name:  "unrecognized-html-input-fails-closed",
			input: "<script>alert(1)</script>",
			opts:  []MarkdownOptions{{HTMLInput: "Strip", AllowUnsafeLinks: false, SoftBreak: "\n"}},
			want:  "&lt;script&gt;alert(1)&lt;/script&gt;\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			if tc.inline {
				got = InlineMarkdown(tc.input, tc.opts...)
			} else {
				got = Markdown(tc.input, tc.opts...)
			}
			if got != tc.want {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
		})
	}

	// H1 & M1: linear-time behavior under adversarial inputs.
	for _, tc := range []struct {
		name, input string
	}{
		{"repeated-open-parens", strings.Repeat("(", 64*1024)},
		{"repeated-spaces", strings.Repeat("a ", 32*1024)},
		{"repeated-invalid-http-hosts", strings.Repeat("(http://a[", 8*1024)},
		{"repeated-invalid-www-hosts", strings.Repeat("(www.a[", 8*1024)},
		{"repeated-dash-hosts-with-path", strings.Repeat("(http://---/", 16*1024)},
		{"repeated-bang-hosts-with-path", strings.Repeat("(http://a!b/", 16*1024)},
		{"repeated-bad-port-hosts-with-path", strings.Repeat("(http://a:b/", 16*1024)},
		{"repeated-short-www-hosts-with-path", strings.Repeat("(www.a/", 16*1024)},
		{"repeated-short-www-hosts-with-query", strings.Repeat("(www.a?", 16*1024)},
		{"repeated-colon-query-hosts", strings.Repeat("(http://a:?", 16*1024)},
		{"repeated-www-underscore-query", strings.Repeat("(www.a.b._c?", 16*1024)},
		{"repeated-underscore-www-tokens", strings.Repeat("_www.", 16*1024)},
		{"repeated-underscore-www-query", strings.Repeat("_www.", 16*1024) + "?"},
		{"repeated-underscore-www-slash", strings.Repeat("_www.", 16*1024) + "/"},
		{"repeated-underscore-www-bracket", strings.Repeat("_www.", 16*1024) + "["},
		{"repeated-underscore-www-dot-paren", strings.Repeat("_www.", 16*1024) + "a.)"},
		{"repeated-dot-underscore-www-tokens", strings.Repeat("._www.", 16*1024)},
		{"repeated-double-dot-www-tokens", strings.Repeat("_www..a", 16*1024)},
		{"repeated-colon-www-tokens", strings.Repeat("_www.a:", 16*1024)},
		{"repeated-tilde-www-hosts", "a" + strings.Repeat("~~~www.a", 16*1024)},
		{"repeated-tildes", "a" + strings.Repeat("~", 64*1024)},
		{"trailing-semicolons", "http://example.com/" + strings.Repeat(";", 32*1024)},
		{"backslash-lines-paragraph", strings.Repeat("\\\n", 15*1024)},
		{"backslash-lines-heading", strings.Repeat("\\\n", 15*1024) + "===\n"},
	} {
		t.Run("linear/"+tc.name, func(t *testing.T) {
			start := time.Now()
			_ = Markdown(tc.input)
			if elapsed := time.Since(start); elapsed > 2*time.Second {
				t.Fatalf("%s took %v (expected linear time)", tc.name, elapsed)
			}
		})
	}

	// H2: single-table and cumulative multi-table cell amplification ceilings.
	cols := 600
	header := strings.Repeat("a|", cols) + "a\n"
	delim := strings.Repeat("-|", cols) + "-\n"
	body := strings.Repeat("x\n", 200) // (200+1)*601 = 120,801 > 100,000
	wideTable := header + delim + body
	if out := Markdown(wideTable); strings.Contains(out, "<table>") {
		t.Fatalf("wide table exceeding default cell limit should not expand to <table>")
	}
	if _, err := MarkdownWithLimits(wideTable, format.DefaultLimits()); !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("wide table MarkdownWithLimits: want ErrLimitExceeded, got %v", err)
	}
	smallTable := strings.Repeat("a|", 19) + "a\n" + strings.Repeat("-|", 19) + "-\n" + strings.Repeat("x\n", 9) // 10*20 = 200 cells
	manyTables := strings.Repeat(smallTable+"\n", 10)                                                            // 2,000 cells total
	if _, err := MarkdownWithLimits(manyTables, format.Limits{MaxOutputBytes: 1 << 20, MaxCollectionItems: 500}); !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("multi-table cumulative limit: want ErrLimitExceeded, got %v", err)
	}

	// H3: reference-link output expansion aborts early (bounded CPU & memory) and enforces input byte limits.
	refBomb := "[a]: https://example.com/" + strings.Repeat("x", 1024) + "\n\n" + strings.Repeat("[a] ", 100)
	if _, err := MarkdownWithLimits(refBomb, format.Limits{MaxOutputBytes: 4096, MaxCollectionItems: 1000}); !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("reference bomb MarkdownWithLimits: want ErrLimitExceeded, got %v", err)
	}
	bigRefBomb := "[a]: https://example.com/" + strings.Repeat("x", 64*1024) + "\n\n" + strings.Repeat("[a]", 10_000)
	start := time.Now()
	if _, err := MarkdownWithLimits(bigRefBomb, format.Limits{MaxOutputBytes: 256 * 1024, MaxCollectionItems: 1000}); !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("big reference bomb MarkdownWithLimits: want ErrLimitExceeded, got %v", err)
	}
	if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
		t.Fatalf("big reference bomb took %v (expected early abort)", elapsed)
	}
	if _, err := InlineMarkdownWithLimits(refBomb, format.Limits{MaxOutputBytes: 4096, MaxCollectionItems: 1000}); !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("reference bomb InlineMarkdownWithLimits: want ErrLimitExceeded, got %v", err)
	}
	if _, err := MarkdownWithLimits(strings.Repeat("a", 128), format.Limits{MaxOutputBytes: 64, MaxCollectionItems: 100}); !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("oversized input MarkdownWithLimits: want ErrLimitExceeded, got %v", err)
	}
}
