# Strings

Use the str package for Laravel's Unicode-aware string helpers, including slugs, case conversion, search and truncation.

```go
str.Slug("Café & tea")                              // "cafe-tea"
str.Headline("some_title")                         // "Some Title"
str.Limit("東京", 2)                               // "東..."
str.Of("  Café Berlin  ").Trim().Slug().String()    // "cafe-berlin"
```

`Limit` counts display width, not bytes or grapheme clusters. Pass
`str.LimitOptions{End: "…", PreserveWords: true}` for a custom suffix and
word-boundary behavior. A Stringable chain returns new values.

Use `str.PHP85` for methods that offer a PHP 8.5-specific runtime. The
package-level functions use the PHP 8.4 behavior by default. Regex match
and replacement functions return errors for invalid patterns or budget
failures. `str.Is` is a wildcard check rather than a PCRE match.

Views provide `str_slug`, `str_headline`, `str_title`, `str_limit` and
`str_plural`. They return plain text.
