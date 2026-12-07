# Formatting threat model

The assets are password unpredictability, safe template output, and the
availability of the calling process. Inputs can include attacker-controlled
strings, byte slices, patterns, replacements, and nested values. The package
does not send them over the network.

| Surface | Boundary and controls |
| --- | --- |
| `str.Password` | Selects from the enabled pools with Go's `crypto/rand`, not a seed or application clock. Pool choices and length are caller policy. Callers must store and transmit the resulting password as a secret. |
| `js.From` and the Laravel view adapter | Encode values, not code. Mandatory Blade hex escapes keep HTML-sensitive characters and quotes out of the expression. The adapter marks only that encoded expression as `template.JS` to skip automatic JS quoting. Use it in a JavaScript expression position, not as arbitrary HTML, a URL, or template source. Go adapters implementing `php.AsPhpValue` are trusted application code. |
| `str.Markdown` | The default mirrors Laravel and allows raw HTML and unsafe links. It is not a sanitizer. For untrusted Markdown, use `str.MarkdownWithLimits` or `str.InlineMarkdownWithLimits` (enforcing `MaxOutputBytes` and `MaxCollectionItems` on input, table cells, and rendered output), strip or escape raw HTML (unrecognized/empty `HTMLInput` fails closed to `"escape"`), leave unsafe links disabled (blocking `javascript:`, `vbscript:`, `file:`, and non-raster `data:` URLs including `*+xml`), and apply the application's HTML safety policy before marking the output trusted. The non-erroring `str.Markdown` / `str.InlineMarkdown` helpers still cap GFM table expansion at 100,000 cells, but callers should bound input length or use `*WithLimits` for untrusted input. Options such as the literal soft break are application-controlled. |
| Regex | The compatibility engine is `regexp2`, with a per-match timeout. The port caps source patterns at 16 KiB, checks translated patterns against 256 KiB before appending, and caps subject length and match counts. Replacement literals and captures are checked against the remaining output budget before being appended. A caller-supplied replacement callback is trusted Go code. These limits are not an overall request deadline. |
| JSON and PHP arrays | JSON encoding checks container depth before visiting children, counts items before traversal or map sorting, detects cycles, and checks remaining bytes before writing. PHP's partial-output flag bypasses the caller's JSON depth but not the hard nesting, byte or item limits. Other recursive PHP array helpers have their own depth and cycle rules. Set application request limits independently of these operation-level checks. |
| PHP byte strings | Arbitrary and non-UTF-8 bytes are valid inputs to byte-oriented helpers. Unicode regex rejects malformed UTF-8. JSON errors on malformed UTF-8 unless caller flags choose omission, replacement, or partial output. Do not treat byte-oriented output as validated UTF-8 or safe markup. |

Regression tests cover resource ceilings and template escaping. Go fuzz seeds
exercise regex, JSON, date and number parsing, JavaScript encoding, and Markdown rendering.
