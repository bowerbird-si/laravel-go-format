package str

import (
	"errors"
	"fmt"
	"math"
	"testing"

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
