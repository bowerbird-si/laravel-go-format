# Strings

Laravel Str slugs, case transforms, display-width limits, Markdown, Stringable chains, PCRE regex helpers, identifiers, and arr lookups in Go.

Use the `str` package for Unicode-aware string helpers and `arr` for Laravel array lookups and joins. Runnable examples live in [str/example_test.go](../str/example_test.go) and [arr/example_test.go](../arr/example_test.go).

## Slugs and transliteration

`str.Slug` defaults to English transliteration, `"-"` as the separator, and `@` mapped to `"at"`:

```go
str.Slug("Café & tea @ noon") // "cafe-tea-at-noon"
```

Pass `str.SlugOptions` to customize the separator, transliteration language, or replacement dictionary:

```go
str.Slug("Café & tea", str.SlugOptions{
	Separator:  "_",
	Language:   "en",
	Dictionary: [][2]string{{"&", "and"}},
}) // "cafe_and_tea"
```

> **Note:** The zero value of `SlugOptions.Language` is `""`, which disables transliteration just like PHP's `Str::slug($s, '_', null)`. Set `Language: "en"` (or another supported code) whenever you supply a custom `SlugOptions` struct and still want ASCII transliteration. Passing `Dictionary: nil` keeps the default `{"@", "at"}` entry; passing a non-nil slice replaces it.

For direct transliteration without slugifying, call `str.ASCII(s, "de")`, `str.Transliterate(s)`, or `str.TransliterateStrict(s, unknown, transform)`.

## Case conversion and English inflections

Common Laravel case and word helpers work on UTF-8 strings:

| Function | Example input | Output |
| --- | --- | --- |
| `str.Headline` | `"release_notes_2026"` | `"Release Notes 2026"` |
| `str.Title` | `"hello world"` | `"Hello World"` |
| `str.Apa` | `"a guide to go formatting"` | `"A Guide to Go Formatting"` |
| `str.Camel` | `"foo_bar_baz"` | `"fooBarBaz"` |
| `str.Pascal` / `str.Studly` | `"foo_bar_baz"` | `"FooBarBaz"` |
| `str.Snake` | `"fooBarBaz"` | `"foo_bar_baz"` |
| `str.Kebab` | `"fooBarBaz"` | `"foo-bar-baz"` |
| `str.Plural` | `("criterion", format.Int(2))` | `"criteria"` |
| `str.Singular` | `"criteria"` | `"criterion"` |
| `str.Counted` | `("city", format.Int(1200))` | `"1,200 cities"` |
| `str.PluralStudly` | `("VerifiedHuman", format.Int(2))` | `"VerifiedHumans"` |
| `str.Squish` | `"  hello\t\nworld  "` | `"hello world"` |

`str.Plural`, `str.PluralPascal`, `str.PluralStudly`, and `str.Counted` accept an optional `format.PhpNumber` count so `1` stays singular and plural or fractional counts inflect the same way as Laravel. For PHP's `MB_CASE_*` numeric modes, call `str.ConvertCase(s, mode)`.

```go
fmt.Println(str.Headline("release_notes_2026"))              // Release Notes 2026
fmt.Println(str.Apa("a guide to go formatting"))             // A Guide to Go Formatting
fmt.Println(str.Plural("criterion", format.Int(2)))          // criteria
fmt.Println(str.Singular("criteria"))                        // criterion
fmt.Println(str.Counted("city", format.Int(1200)))           // 1,200 cities
```

## Display-width truncation, excerpts, masking, padding, and wrapping

`str.Limit` follows PHP's `mb_strimwidth` width rules (East Asian wide characters count as 2 columns), not byte length or rune count:

```go
str.Limit("東京", 2)                                                  // "東..."
str.Limit("東京タワー", 4, str.LimitOptions{End: "…"})                // "東京…"
str.Limit("Shipping updates for winter orders", 20, str.LimitOptions{
	End:           "…",
	PreserveWords: true,
})                                                                    // "Shipping updates for…"
```

Other text shaping helpers:

- `str.Words(s, n, end...)` — truncates by whitespace-delimited words.
- `str.Excerpt(s, phrase, str.ExcerptOptions{Radius: format.Int(5), Omission: "…"})` — extracts context around `phrase` (returns `(string, bool)`).
- `str.WordWrap(s, str.WordWrapOptions{Width: 10, Break: "\n", CutLongWords: false})` — wraps text at column boundaries.
- `str.Mask(s, "*", 5, 6)` — replaces a rune slice with the mask character (`"user-secret-token"` -> `"user-******-token"`).
- `str.PadBoth(s, 6, "-")`, `str.PadLeft(s, 5, "0")`, `str.PadRight(s, 5, ".")` — Unicode rune padding.
- `str.Wrap(s, "[", "]")` and `str.Unwrap(s, "[", "]")` — adds or strips surrounding delimiters.
- `str.After`, `str.AfterLast`, `str.Before`, `str.BeforeLast`, `str.Between`, `str.BetweenFirst`, `str.ChopStart`, `str.ChopEnd`, `str.Start`, `str.Finish`, `str.Take`, `str.Substr`, `str.SubstrReplace`, `str.CharAt`, `str.Reverse` — slicing and boundary utilities.

```go
masked, _ := str.Mask("user-secret-token", "*", 5, 6) // "user-******-token"
excerpt, ok := str.Excerpt("Shipping updates for winter orders", "winter", str.ExcerptOptions{
	Radius:   format.Int(8),
	Omission: "…",
})
inner := str.Between("order-[42]-ok", "[", "]") // "42"
fmt.Println(masked, excerpt, ok, inner)
```

## Markdown and inline Markdown

`str.Markdown` and `str.InlineMarkdown` render CommonMark with GFM extensions (tables including escaped pipes `\|`, strikethrough, task lists, and bare autolinks), matching Laravel's League CommonMark output across all 750 block and 748 inline conformance fixtures. For untrusted input, prefer `str.MarkdownWithLimits` and `str.InlineMarkdownWithLimits` so input size, table cell count, and rendered output bytes are bounded:

```go
// GFM table with an escaped pipe inside a cell.
html := str.Markdown("| Expr | Result |\n| --- | --- |\n| a \\| b | ok |\n")

// Untrusted input: enforce limits, strip raw HTML, and disallow unsafe URL schemes.
safe, err := str.MarkdownWithLimits("Hello <script>alert(1)</script> **world**", format.DefaultLimits(), str.MarkdownOptions{
	HTMLInput:        "strip",
	AllowUnsafeLinks: false,
	SoftBreak:        "\n",
})

// Single-line UI label with escaped HTML.
inline, err := str.InlineMarkdownWithLimits("Click [here](javascript:alert(1)) and **read**", format.DefaultLimits(), str.MarkdownOptions{
	HTMLInput:        "escape",
	AllowUnsafeLinks: false,
	SoftBreak:        "\n",
})
// "Click <a>here</a> and <strong>read</strong>\n"
```

`str.Markdown` is not a full HTML sanitizer; pair `HTMLInput: "strip"` or `"escape"` and `AllowUnsafeLinks: false` with your application's HTML safety policy before marking output as trusted. See [Security](security.md).

`str.MarkdownOptions` fields:

| Field | Default (when omitted) | Behavior |
| --- | --- | --- |
| `HTMLInput` | `"allow"` | `"allow"` applies the GFM disallowed-raw-HTML tag filter (`<script>`, `<iframe>`, `<style>`, etc.); `"escape"` HTML-escapes raw tags; `"strip"` removes raw HTML tags. Empty or unrecognized values fail closed to `"escape"` when `MarkdownOptions` is passed explicitly. |
| `AllowUnsafeLinks` | `true` | Set to `false` for untrusted input to drop `href`/`src` on `javascript:`, `vbscript:`, `file:`, and non-raster `data:` URLs (including `data:image/svg+xml` and `data:image/png+xml`). |
| `SoftBreak` | `"\n"` | Literal string emitted for soft line breaks. Always set `SoftBreak: "\n"` when constructing a custom `MarkdownOptions` struct if you want newline soft breaks. |

## Identifiers and random strings

- `str.Random(length...)` — cryptographically random alphanumeric bytes (default length 16).
- `str.Password(str.PasswordOptions{Length: 32, Letters: true, Numbers: true, Symbols: true, Spaces: false})` — ensures at least one character from each enabled pool.
- `str.UUID()` — random RFC 4122 UUIDv4.
- `str.OrderedUUID()` — timestamp-prefixed UUIDv4.
- `str.UUID7(at...)` and `str.ULID(at...)` — monotonic time-ordered identifiers. Pass an explicit `time.Time` (for example `str.UUID7(fixedTime)` or `str.ULID(fixedTime)`) instead of PHP's global freeze/factory hooks.
- Validate formats with `str.IsUUID(id, version...)`, `str.IsULID(id)`, `str.IsURL(s, protocols...)`, `str.IsJSON(s)`, and `str.IsASCII(s)`.

```go
fixed := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
id, _ := str.UUID7(fixed)
ulid, _ := str.ULID(fixed)
pwd, _ := str.Password(str.PasswordOptions{Length: 24, Letters: true, Numbers: true, Symbols: true})

fmt.Println(str.IsUUID(id), str.IsULID(ulid), len(pwd)) // true true 24
fmt.Println(str.IsURL("https://oss.bowerbird.si", "https")) // true
```

## Fluent `Stringable` chains and `Scan`

`str.Of(s)` returns an immutable `str.Stringable`. Every transformation returns a new `Stringable`; call `.String()` (or `.ToString()`) at the end:

```go
cleaned := str.Of("  release_notes_2026  ").
	Trim().
	Headline().
	Append(" (v1)").
	String()
// "Release Notes 2026 (v1)"
```

`Stringable` also provides conditional and parsing methods:

- `When(cond, fn, otherwise...)`, `Unless(cond, fn, otherwise...)`, and `Pipe(fn)` for branching pipelines.
- `Scan(pattern)` parses PHP `sscanf` format strings: `str.Of("invoice-0042 19.95").Scan("%[a-z]-%d %f")` returns `[]any{"invoice", int64(42), 19.95}`.
- `ToBoolean()`, `ToInteger(base...)`, `ToFloat()`, `Explode(sep, limit...)`, and `Split(length)`.

Because Go does not have dynamic runtime macros, all `Stringable` methods are statically typed methods on `str.Stringable`.

## Wildcards, PCRE regex, and PHP 8.5 runtime

- `str.Is("orders.*", path)` and `str.IsAny(patterns, path)` perform Laravel's wildcard matching (`*`), not regex.
- `str.IsMatch`, `str.IsMatchAny`, `str.Test`, `str.Match`, `str.MatchAll`, `str.ReplaceMatches`, `str.ReplaceMatchesFunc`, `str.ReplaceMatchesMany`, and `str.SplitRegex` accept PHP delimited PCRE patterns (such as `"/v([0-9]+\\.[0-9]+)/"`).
- `str.ReplaceMatchesFunc` passes a `str.RegexMatch` with indexed `Groups []RegexCapture` and named `Named map[string]RegexCapture` where each capture holds `Text` and byte `Offset` (`-1` if unmatched).
- Regex calls enforce a 50 ms match timeout, a 16 KiB pattern cap, a 256 KiB expanded pattern cap, and `format.DefaultLimits()`. Invalid syntax returns `format.ErrInvalidArgument`, unsupported PCRE constructs return `format.ErrUnsupported`, and exhausted budgets return `format.ErrLimitExceeded`.
- Package-level functions default to PHP 8.4 Unicode and regex tables (`str.PHP84`). Call methods on `str.PHP85` (for example `str.PHP85.Upper(s)` or `str.PHP85.Limit(s, width)`) when you need PHP 8.5 Unicode table behavior.

```go
ver, _ := str.Match(`/v([0-9]+\.[0-9]+)/`, "release v1.24 ready") // "1.24"
all, _ := str.MatchAll(`/[0-9]+/`, "a1 b22 c333")                  // ["1", "22", "333"]
rewritten, _ := str.ReplaceMatchesFunc(`/(?P<tag>[a-z]+):(?P<id>[0-9]+)/`, "item:42", func(m str.RegexMatch) string {
	return strings.ToUpper(m.Named["tag"].Text) + "#" + m.Named["id"].Text
}) // "ITEM#42"
fmt.Println(ver, all, rewritten, str.Is("orders.*", "orders.created"))
```

## Array lookups and joins (`arr`)

Import `github.com/bowerbird-si/laravel-go-format/arr` for Laravel's `Arr` and `Collection` helpers operating on slices, string-keyed Go maps, or `*php.PhpArray`:

```go
meta := php.NewArray()
meta.Insert(php.StringKey("region"), "EU")
payload := php.NewArray()
payload.Insert(php.StringKey("meta"), meta)

region := arr.Get(payload, "meta.region", "US")         // php.Value("EU")
list, err := arr.JoinWith([]string{"Go", "SQL", "HTML"}, ", ", " and ")
// "Go, SQL and HTML"
```

- `arr.Accessible(v)` returns `true` for PHP arrays (`php.KindArray`), slices, and string-keyed Go maps, and `false` for scalars or `php.NewObject` (`php.KindObject`).
- `arr.Get(array, key, fallback...)` checks for an exact literal key first (so `"a.b"` matches a literal `"a.b"` entry before traversing `"a"` -> `"b"`).
- `arr.Join(array, glue)` joins elements with one glue string; `arr.JoinWith` and `arr.JoinWithLimits` add a final glue and preserve a singleton element's original `php.PhpValue` type when `finalGlue` is non-empty, matching Laravel's `Arr::join`.
- `arr.CollectionJoin` and `arr.CollectionJoinWith` pluck nested array paths (including `{first}` and `{last}` segments) when the first element is itself an array.

## Laravel view helpers

In Laravel for Go templates, the adapter exposes `str_slug`, `str_headline`, `str_title`, `str_limit`, and `str_plural`. All five return plain text escaped automatically by `html/template`.
