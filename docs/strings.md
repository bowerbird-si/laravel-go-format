# Strings

Laravel `Str` slugs, case transforms, display-width limits, `Stringable` chains, regex helpers, and `arr` lookups in Go.

Use the `str` package for Unicode-aware string helpers and `arr` for Laravel array lookups and joins.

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

For direct transliteration without slugifying, call `str.ASCII(s, "de")` or `str.Transliterate(s)`.

## Case conversion and English inflections

Common Laravel case and word helpers work on UTF-8 strings:

| Function | Example input | Output |
| --- | --- | --- |
| `str.Headline` | `"release_notes_2026"` | `"Release Notes 2026"` |
| `str.Title` | `"hello world"` | `"Hello World"` |
| `str.Apa` | `"a guide to go formatting"` | `"A Guide to Go Formatting"` |
| `str.Camel` | `"foo_bar_baz"` | `"fooBarBaz"` |
| `str.Pascal` / `str.Studly` | `"foo_bar_baz"` | `"FooBarBaz"` |
| `str.Snake` | `"fooBar"` | `"foo_bar"` |
| `str.Kebab` | `"fooBar"` | `"foo-bar"` |
| `str.Plural` | `("criterion", format.Int(2))` | `"criteria"` |
| `str.Singular` | `"criteria"` | `"criterion"` |
| `str.Squish` | `"  hello\t\nworld  "` | `"hello world"` |

`str.Plural`, `str.PluralPascal`, `str.PluralStudly` and `str.Counted` accept an optional `format.PhpNumber` count so `1` stays singular and fractional or plural counts inflect the same way as Laravel.

## Display-width truncation, excerpts and wrapping

`str.Limit` follows PHP's `mb_strimwidth` width rules (East Asian wide characters count as 2 columns), not byte length or rune count:

```go
str.Limit("東京", 2)                                                  // "東..."
str.Limit("東京タワー", 4, str.LimitOptions{End: "…"})                // "東京…"
str.Limit("Shipping updates for winter orders", 20, str.LimitOptions{
	End:           "…",
	PreserveWords: true,
})                                                                    // "Shipping updates for…"
```

Other text helpers with dedicated option structs:

- `str.Words(s, n, end...)` — truncates by whitespace-delimited words.
- `str.Excerpt(s, phrase, str.ExcerptOptions{Radius: format.Int(8), Omission: "…"})` — extracts context around `phrase`.
- `str.WordWrap(s, str.WordWrapOptions{Width: 75, Break: "\n", CutLongWords: false})` — wraps text at column boundaries.
- `str.Mask(s, "*", 3, 4)` — masks a rune slice of a string.
- `str.Markdown(s, str.MarkdownOptions{HTMLInput: "strip"})` and `str.InlineMarkdown(...)` — renders CommonMark via Goldmark with `"allow"`, `"escape"` or `"strip"` raw HTML handling.
- `str.Password(str.PasswordOptions{Length: 24, Letters: true, Numbers: true, Symbols: true})`, `str.Random(32)`, `str.UUID()`, `str.UUID7()`, `str.OrderedUUID()` and `str.ULID()` — generate tokens and identifiers.

## Fluent `Stringable` chains

`str.Of(s)` returns an immutable `str.Stringable`. Every transformation returns a new `Stringable`; call `.String()` at the end:

```go
title := str.Of("  release_notes_2026  ").Trim().Headline().String()
// "Release Notes 2026"
```

Because Go does not have dynamic runtime macros, all `Stringable` methods are statically typed methods on `str.Stringable`.

## Wildcards, PCRE regex and PHP 8.5 runtime

- `str.Is("orders.*", path)` and `str.IsAny(patterns, path)` perform Laravel's wildcard matching (`*`), not regex.
- `str.IsMatch`, `str.Match`, `str.MatchAll`, `str.ReplaceMatches`, `str.ReplaceMatchesFunc`, `str.ReplaceMatchesMany` and `str.SplitRegex` accept PHP delimited PCRE patterns (such as `"/^v([0-9]+)$/"`) and return an error on invalid syntax, unsupported PCRE constructs or exhausted time/output budgets.
- Package-level functions default to PHP 8.4 behavior (`str.PHP84`). Methods that differ in PHP 8.5 (such as updated Unicode width/trim tables) accept `str.PHP85` on runtime-parameterized helpers.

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

- `arr.Accessible(v)` returns `true` for PHP arrays (`KindArray`), slices, and string-keyed Go maps, and `false` for scalars or `php.NewObject` (`KindObject`).
- `arr.JoinWith` preserves a singleton element's original `php.PhpValue` type when `finalGlue` is non-empty, matching Laravel's `Arr::join`.
- `arr.CollectionJoin` and `arr.CollectionJoinWith` pluck nested array paths when the first element is itself an array.

## Laravel view helpers

In Laravel for Go templates, the adapter exposes `str_slug`, `str_headline`, `str_title`, `str_limit` and `str_plural`. All five return plain text escaped automatically by `html/template`.
