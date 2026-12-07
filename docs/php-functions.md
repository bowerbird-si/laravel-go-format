# PHP functions and JavaScript

Use the php package for PHP byte strings, ordered PhpArray values, rounding, sprintf, preg_split, and JSON, and js.From for Laravel's Js::from expressions.

Runnable examples live in [php/example_test.go](../php/example_test.go) and [js/example_test.go](../js/example_test.go).

## Ordered PHP arrays vs Go maps

PHP arrays preserve insertion order and allow mixed integer and string keys, whereas Go maps have randomized iteration order.

- **`php.NewArray(items...)`** creates an ordered PHP array (`php.KindArray`). Call `a.Append(v)` for sequential integer keys and `a.Insert(php.StringKey("k"), v)` or `a.Insert(php.IntKey(0), v)` for explicit key order.
- **`php.NewObject(entries...)`** creates a PHP `stdClass` (`php.KindObject`) whose keys are normalized to strings. Note that `arr.Accessible` and `arr.Get` treat `KindObject` as a non-array, just like PHP's `Arr::accessible(new stdClass())`.
- **`php.Value(goMap)`** converts a `map[string]T` into a `KindArray` with keys sorted **lexically**, not in insertion order.
- **`php.ArrayFilter` / `php.ArrayValues`** filter falsy PHP values or re-index keys sequentially.

```go
ordered := php.NewArray()
ordered.Insert(php.StringKey("sort"), "created_at")
ordered.Insert(php.StringKey("page"), 2)

query, err := php.HTTPBuildQuery(ordered)
// "sort=created_at&page=2"
```

Use `php.TryValue(x)` instead of `php.Value(x)` on untrusted or deeply nested Go structures so values exceeding `format.ArrayDepthLimit` (`512`) return `format.ErrLimitExceeded` instead of panicking.

## Numbers and rounding (`NumberFormat` and `Round`)

- `php.NumberFormat(n, decimals)` uses PHP's `.` decimal point, `,` thousands separator, and half-away-from-zero rounding (`1.005` -> `"1.01"`, `2.5` -> `"3"`).
- `php.NumberFormatWith(n, decimals, point, separator)` selects custom separators (for example `","` and `" "` -> `"1 234,50"`); `php.NumberFormatWithLimits(...)` adds an output byte budget.
- `php.Round(n, precision)` uses `php.HalfAwayFromZero`; `php.RoundWith(n, precision, mode)` supports all 8 PHP 8.4 rounding modes:

| Constant | Legacy alias | Example (`precision = 0`) |
| --- | --- | --- |
| `php.HalfAwayFromZero` | `php.PHP_ROUND_HALF_UP` | `2.5` -> `3` |
| `php.HalfTowardsZero` | `php.PHP_ROUND_HALF_DOWN` | `2.5` -> `2` |
| `php.HalfEven` | `php.PHP_ROUND_HALF_EVEN` | `2.5` -> `2` |
| `php.HalfOdd` | `php.PHP_ROUND_HALF_ODD` | `2.5` -> `3` |
| `php.PositiveInfinity` | — | `2.1` -> `3` |
| `php.NegativeInfinity` | — | `-2.1` -> `-3` |
| `php.TowardsZero` | — | `-2.9` -> `-2` |
| `php.AwayFromZero` | — | `-2.1` -> `-3` |

- `php.Echo(x)` formats floats, booleans, and scalars the way PHP's `echo` / `(string)` cast does (`0.1 + 0.2` -> `"0.3"`).

```go
fmt.Println(php.NumberFormat(format.Float(1234.5), 2))              // 1,234.50 <nil>
fmt.Println(php.NumberFormatWith(format.Float(1234.5), 2, ",", " ")) // 1 234,50 <nil>
fmt.Println(php.RoundWith(format.Float(2.5), 0, php.HalfEven))      // 2
fmt.Println(php.RoundWith(format.Float(2.5), 0, php.HalfAwayFromZero)) // 3
fmt.Println(php.Echo(0.1 + 0.2))                                    // 0.3
```

## `Sprintf` and string/byte utilities

`php.Sprintf` (and `SprintfBytes`, `SprintfWithLimits`, `SprintfBytesWithLimits`, `SprintfPHP85`, `Fprintf`, `Printf`, `Vprintf`) follow PHP's format specification, including positional argument swapping:

```go
line, err := php.Sprintf("%2$s: %1$04d (%3$.1f%%)", 42, "Invoice", 21.0)
// "Invoice: 0042 (21.0%)"
```

> **Note:** Matching PHP `sprintf`, positional specifiers (`%2$s`, `%1$04d`) do not advance the sequential argument counter. When you use positional indexes in a format string, index every placeholder explicitly (for example `%3$.1f`) so a later unnumbered specifier does not re-read argument 1.

Common PHP string, HTML, URL, and encoding helpers in `php`:

- **Trimming and slicing:** `Trim`, `Ltrim`, `Rtrim` (plus `*With`), `Substr`, `MbSubstr`, `MbStrlen`, `MbStrwidth`, `MbStrwidthPHP85`, `MbStrimwidth`, `MbStrimwidthPHP85`, `MbStrSplit`, `StrPad`, `MbStrPad`, `StrRepeat`, `Wordwrap`, `Strrev`, `Strtolower`, `Strtoupper`, `Lcfirst`, `Ucfirst`, `Ucwords`.
- **Splitting and replacing:** `Explode`, `Implode`, `StrReplace`, `StrIreplace`, `Strtr`, `ReplaceLongest`.
- **HTML escaping and cleanup:** `E`, `EWith`, `Htmlspecialchars`, `HtmlspecialcharsWith`, `HtmlspecialcharsDecode`, `HTMLEntities`, `HTMLEntityDecode`, `StripTags`, `Nl2br`, `Addslashes`, `Stripslashes`, `Quotemeta`.
- **URLs and binary encoding:** `Urlencode` (spaces as `+`), `Rawurlencode` (spaces as `%20`), `Urldecode`, `Rawurldecode`, `HTTPBuildQuery`, `HTTPBuildQueryWith`, `Base64Encode`, `Base64Decode`, `Base64DecodeWith`, `Bin2hex`, `CRC32`.

```go
php.Htmlspecialchars(`<a href="x">A & 'B'</a>`) // "&lt;a href=&quot;x&quot;&gt;A &amp; &#039;B&#039;&lt;/a&gt;"
php.StripTags(`<p>Hello <b>world</b></p>`, "<b>") // "Hello <b>world</b>"
php.Urlencode("a b+c")                           // "a+b%2Bc"
php.Rawurlencode("a b+c")                        // "a%20b%2Bc"
```

Replace multiple terms, wrap text, convert line breaks and encode base64 with the matching PHP helpers:

```go
translated, _ := php.Strtr("hi {name}", map[string]string{"{name}": "team"}) // "hi team"
replaced, count, _ := php.StrReplace("foo", "bar", "foo and foo")            // "bar and bar", 2
wrapped, _ := php.WordwrapWith("alpha beta gamma", 10, "\n", false)          // "alpha beta\ngamma"
br := php.Nl2br("line 1\nline 2")                                            // "line 1<br />\nline 2"
fmt.Println(translated, replaced, count, string(wrapped), br)
```

## Resource budgets (`format.Limits`)

Entry points that can expand output or traverse nested inputs provide `*WithLimits` variants (`php.NumberFormatWithLimits`, `php.SprintfWithLimits`, `php.PregSplitWithLimits`, `php.JSONEncodeWithLimits`, `str.MarkdownWithLimits`, `number.WithLimits`). Pass a tighter `format.Limits` struct for untrusted templates or inputs so oversized output fails with `format.ErrLimitExceeded`:

```go
tight := format.DefaultLimits()
tight.MaxOutputBytes = 64

_, err := php.SprintfWithLimits("%100s", tight, "x")
fmt.Println(errors.Is(err, format.ErrLimitExceeded)) // true
```

## `PregSplit` and bounded regex budgets

`php.PregSplit` returns `[]php.SplitPart` where each `Text` is `[]byte`. Use `php.PregSplitWith` with `php.SplitOptions{Limit, Flags}` and PHP's flag constants (`PREG_SPLIT_NO_EMPTY`, `PREG_SPLIT_DELIM_CAPTURE`, `PREG_SPLIT_OFFSET_CAPTURE`):

```go
parts, err := php.PregSplitWith("/[,;]+/", "alpha,,beta;gamma", php.SplitOptions{
	Flags: php.PREG_SPLIT_NO_EMPTY | php.PREG_SPLIT_OFFSET_CAPTURE,
})
// parts[0]: "alpha" @ 0, parts[1]: "beta" @ 7, parts[2]: "gamma" @ 12
```

- Offsets are always **byte offsets**, even when the pattern includes the `/u` modifier (which validates UTF-8 and rejects malformed byte sequences).
- The matcher supports a bounded PCRE2 subset and caps match time, output bytes, and item counts (`format.DefaultLimits()`). Pass `php.PregSplitWithLimits` to enforce tighter budgets; exceeded budgets return `format.ErrLimitExceeded`.

## JSON and `js.From` (Laravel `Js::from` / Blade `@js`)

Use `php.JSONEncode`, `php.JSONEncodeWith`, `php.JSONEncodeWithLimits`, `php.JSONDecode`, and `php.JSONDecodeWith` for PHP-compatible JSON:

```go
val, err := php.JSONDecodeWith(`{"sort":"created_at","page":2}`, true, 512, php.JSONNone)
safeJSON, err := php.JSONEncode(val, php.JSONBlade|php.JSONUnescapedUnicode)
```

Common `php.JSONFlags` constants:

- `php.JSONNone` — default PHP JSON escaping (escapes `/` and non-ASCII Unicode).
- `php.JSONBlade` — shorthand for `JSONHexTag | JSONHexAmp | JSONHexApos | JSONHexQuot` (Blade `@json` escaping).
- `php.JSONUnescapedUnicode`, `php.JSONUnescapedSlashes`, `php.JSONPrettyPrint`, `php.JSONForceObject`, `php.JSONPreserveZeroFraction`, `php.JSONNumericCheck`.
- `php.JSONPartialOutputOnError`, `php.JSONInvalidUTF8Substitute`, `php.JSONInvalidUTF8Ignore`, `php.JSONBigIntAsString`, `php.JSONObjectAsArray`.
- Clear individual flags with `flags.Without(php.JSONHexTag)`.

Use `js.From(value, php.JSONNone, 512)` when you need a JavaScript expression safe to embed directly inside HTML `<script>` blocks or event attributes, matching Laravel's `Js::from($value)->toHtml()`:

```go
expr, err := js.From(ordered, php.JSONNone, 512)
// `JSON.parse('{\u0022sort\u0022:\u0022created_at\u0022,\u0022page\u0022:2}')`
```

`js.From` automatically enables `php.JSONBlade | php.JSONUnescapedUnicode | php.JSONThrowOnError` so quotes, angle brackets, and ampersands are hex-escaped (`\u0022`, `\u003C`, `\u003E`, `\u0026`). Strings emit single-quoted JavaScript literals, non-empty arrays and objects emit `JSON.parse('...')`, and empty slices (`[]`) or booleans/numbers emit direct literals. In Laravel for Go views, `{{js .State}}` wraps `js.From` as `template.JS` — place it directly in JavaScript expression position without surrounding quotes.
