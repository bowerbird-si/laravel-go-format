# Security

Controls, limits, and safe defaults for formatting untrusted input with `laravel-go-format`.

For vulnerability reporting and response timelines, see [SECURITY.md](../SECURITY.md).

## Resource limits (`format.Limits`)

Every bounded helper accepts a `format.Limits` value (defaulting to `format.DefaultLimits()`: `MaxOutputBytes: 8 MiB`, `MaxCollectionItems: 100_000`) and returns `format.ErrLimitExceeded` before allocating unbounded memory:

- **Markdown:** use `str.MarkdownWithLimits` and `str.InlineMarkdownWithLimits` for untrusted input so input size, table cell counts (`MaxCollectionItems`), and rendered HTML output (`MaxOutputBytes`, including reference-link expansion) are all bounded. The non-erroring `str.Markdown` and `str.InlineMarkdown` helpers still cap GFM table cell counts at 100,000 cells, but callers should bound input length or prefer the `*WithLimits` variants for untrusted input.
- **Regex:** `str.Match`, `str.MatchAll`, `str.ReplaceMatches`, and `str.SplitRegex` enforce a 50 ms per-match timeout, a 16 KiB source pattern cap, a 256 KiB translated pattern cap, and output/item budgets.
- **JSON and PHP arrays:** `php.JSONEncodeWithLimits` and array helpers check nesting depth (`format.ArrayDepthLimit = 512`), detect cycles, and enforce `MaxOutputBytes` and `MaxCollectionItems`.

## Untrusted Markdown

Calling `str.Markdown(input)` with no options mirrors Laravel's `Str::markdown` defaults (`HTMLInput: "allow"`, `AllowUnsafeLinks: true`), which allows raw HTML (subject only to the GFM disallowed-tag filter) and unsafe URL schemes.

`str.Markdown` is not a full HTML sanitizer. For untrusted Markdown:

1. Use `str.MarkdownWithLimits` or `str.InlineMarkdownWithLimits` with a `format.Limits` budget.
2. Set `HTMLInput: "strip"` or `HTMLInput: "escape"`, `AllowUnsafeLinks: false`, and `SoftBreak: "\n"`.
3. Apply your application's HTML safety policy before marking rendered output as trusted HTML.

When a `str.MarkdownOptions` struct is supplied explicitly, empty (`""`) or unrecognized `HTMLInput` values fail closed by escaping raw HTML. With `AllowUnsafeLinks: false`, `javascript:`, `vbscript:`, `file:`, and non-raster `data:` URLs (including `data:image/svg+xml` and `data:image/png+xml`) are dropped from `href` and `src`.

## JavaScript encoding (`js.From`) and templates

`js.From` encodes values as JSON with mandatory hex escapes (`\u0022`, `\u0026`, `\u0027`, `\u003C`, `\u003E`, `\u2028`, `\u2029`) for safe embedding inside JavaScript expressions. Use `laravel`'s `js` template helper only in JavaScript expression positions—never as raw HTML, a URL attribute, or template source.

## Random passwords and identifiers

`str.Password`, `str.Random`, `str.UUID`, `str.OrderedUUID`, `str.UUID7`, and `str.ULID` draw randomness from Go's `crypto/rand`. Pass explicit timestamps only to `str.UUID7(at)` or `str.ULID(at)` when deterministic timestamps are needed in tests; never seed password generation from a clock.
