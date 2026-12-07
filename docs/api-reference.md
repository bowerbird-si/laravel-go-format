# API reference

Index of exported functions, types, and options across all eight laravel-go-format packages, mapped to their PHP and Laravel equivalents.

For full Go doc signatures and runnable examples, run `go doc` locally or browse [pkg.go.dev](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-format).

## Root package (`format`)

Import: `format "github.com/bowerbird-si/laravel-go-format"` — see [Getting started](getting-started.md#core-types-phpnumber-limits-and-errors).

| Exported item | Purpose | PHP / Laravel equivalent |
| --- | --- | --- |
| `PhpNumber`, `Int`, `Float`, `Uint64`, `FromNumericString` | Tagged 64-bit integer or IEEE 754 float preserving PHP numeric semantics | PHP `int` / `float` / `is_numeric()` |
| `Limits`, `DefaultLimits`, `UnlimitedLimits`, `ArrayDepthLimit` | Output byte (`8 MiB`), collection item (`100,000`), and nesting (`512`) caps | Guard rails for untrusted formatting input |
| `CheckArrayDepth` | Rejects nesting depths `>= ArrayDepthLimit` with `ErrLimitExceeded` | PHP recursion/depth guard |
| `Error`, `ErrorKind`, `NewError`, `InvalidArgument`, `Unsupported` | Structured error with `Kind()`, `Message()`, and `Unwrap()` | PHP `ValueError`, `TypeError`, `ArgumentCountError`, `JsonException` |
| `ErrInvalidArgument`, `ErrTypeError`, `ErrArgumentCount`, `ErrJSONException`, `ErrArrayIndexOverflow`, `ErrUnsupported`, `ErrLimitExceeded`, `ErrWriteFailed` | Sentinel errors matched via `errors.Is` | Typed failure categories |
| `IsPHPWhitespace`, `NumericPrefix`, `RadixPrefix`, `SignedMagnitude` | Shared low-level PHP lexical and numeric scanning helpers | PHP string-to-number prefix rules |

## Strings (`str`)

Import: `"github.com/bowerbird-si/laravel-go-format/str"` — see [Strings](strings.md).

### Slugs, transliteration, case, and inflection

| Go function / type | PHP / Laravel equivalent | Notes |
| --- | --- | --- |
| `Slug`, `SlugOptions` | `Str::slug` | Default separator `"-"`, English transliteration, `@` -> `"at"`; set `Language: "en"` when passing `SlugOptions` |
| `ASCII`, `Transliterate`, `TransliterateStrict` | `Str::ascii`, `Str::transliterate` | Language-aware ASCII transliteration |
| `Headline`, `Title`, `Apa`, `Camel`, `Pascal`, `Studly`, `Snake`, `Kebab` | `Str::headline`, `title`, `apa`, `camel`, `pascal`, `studly`, `snake`, `kebab` | Unicode-aware case transforms |
| `Lower`, `Upper`, `Lcfirst`, `Ucfirst`, `Ucwords`, `ConvertCase`, `Ucsplit`, `Initials` | `Str::lower`, `upper`, `lcfirst`, `ucfirst`, `ucwords`, `convertCase`, `ucsplit`, `initials` | UTF-8 case and word-boundary helpers |
| `Plural`, `Singular`, `Counted`, `PluralPascal`, `PluralStudly` | `Str::plural`, `singular`, `plural(..., prependCount: true)`, `pluralPascal`, `pluralStudly` | English inflector accepting optional `format.PhpNumber` counts |

### Slicing, padding, wrapping, search, and replacement

| Go function / type | PHP / Laravel equivalent | Notes |
| --- | --- | --- |
| `Limit`, `LimitOptions`, `Words`, `Excerpt`, `ExcerptOptions` | `Str::limit`, `words`, `excerpt` | `Limit` counts East Asian display width (`mb_strimwidth`) |
| `Mask`, `PadBoth`, `PadLeft`, `PadRight`, `Wrap`, `Unwrap`, `WordWrap`, `WordWrapOptions` | `Str::mask`, `padBoth`, `padLeft`, `padRight`, `wrap`, `unwrap`, `wordWrap` | Rune-aware masking, padding, and wrapping |
| `After`, `AfterLast`, `Before`, `BeforeLast`, `Between`, `BetweenFirst`, `Take`, `Substr`, `SubstrEncoded`, `SubstrReplace`, `CharAt`, `Reverse` | `Str::after`, `before`, `between`, `take`, `substr`, `substrReplace`, `charAt`, `reverse` | Substring extraction and slicing |
| `Trim`, `Ltrim`, `Rtrim`, `Squish`, `Deduplicate`, `Start`, `Finish`, `ChopStart`, `ChopEnd`, `Repeat`, `StripTags` | `Str::trim`, `ltrim`, `rtrim`, `squish`, `deduplicate`, `start`, `finish`, `chopStart`, `chopEnd`, `repeat`, `stripTags` | Whitespace and boundary normalization |
| `Replace`, `ReplaceMany`, `ReplaceFirst`, `ReplaceLast`, `ReplaceStart`, `ReplaceEnd`, `ReplaceArray`, `Remove`, `Swap` | `Str::replace`, `replaceFirst`, `replaceLast`, `replaceStart`, `replaceEnd`, `replaceArray`, `remove`, `swap` | Literal string substitution |
| `Contains`, `ContainsAny`, `ContainsAll`, `DoesntContain`, `StartsWith`, `EndsWith`, `DoesntStartWith`, `DoesntEndWith`, `Position`, `PositionEncoded`, `SubstrCount`, `Length`, `LengthEncoded`, `WordCount`, `Numbers` | `Str::contains`, `startsWith`, `endsWith`, `position`, `substrCount`, `length`, `wordCount`, `numbers` | Predicates and character counts |
| `Is`, `IsAny`, `IsASCII`, `IsJSON`, `IsURL`, `IsUUID`, `IsULID` | `Str::is`, `isAscii`, `isJson`, `isUrl`, `isUuid`, `isUlid` | Wildcard and format checks |
| `ToBase64`, `FromBase64`, `ParseCallback`, `FlushCache` | `Str::toBase64`, `fromBase64`, `parseCallback`, `flushCache` | Encoding and callback parsing (`FlushCache` is a no-op) |

### Markdown, regex, identifiers, `Stringable`, and runtime

| Go function / type | PHP / Laravel equivalent | Notes |
| --- | --- | --- |
| `Markdown`, `InlineMarkdown`, `MarkdownWithLimits`, `InlineMarkdownWithLimits`, `MarkdownOptions` | `Str::markdown`, `Str::inlineMarkdown` | Goldmark with GFM tables (escaped pipes), task lists, autolinks, `"allow"`/`"escape"`/`"strip"` HTML policies (fail-closed on unknown/empty), and bounded `*WithLimits` variants |
| `IsMatch`, `IsMatchAny`, `Test`, `Match`, `MatchAll`, `ReplaceMatches`, `ReplaceMatchesFunc`, `ReplaceMatchesMany`, `SplitRegex`, `SplitRegexWithLimits`, `RegexMatch`, `RegexCapture`, `SplitPart` | `Str::isMatch`, `match`, `matchAll`, `replaceMatches`, `preg_split` | Bounded PCRE compatibility layer with 50 ms match timeout and output limits |
| `Random`, `Password`, `PasswordOptions`, `UUID`, `OrderedUUID`, `UUID7`, `ULID` | `Str::random`, `password`, `uuid`, `orderedUuid`, `uuid7`, `ulid` | `UUID7(at...)` and `ULID(at...)` accept explicit `time.Time` values |
| `Of`, `Stringable` | `Str::of`, `Illuminate\Support\Stringable` | Immutable fluent chain including `Append`, `Prepend`, `NewLine`, `When`, `Unless`, `Pipe`, `Scan`, `Explode`, `Split`, `ToBoolean`, `ToInteger`, `ToFloat` |
| `Runtime`, `PHP84`, `PHP85` | PHP 8.4 vs PHP 8.5 Unicode/regex tables | Selects version-specific Unicode case, width, and regex behavior |

## Arrays (`arr`)

Import: `"github.com/bowerbird-si/laravel-go-format/arr"` — see [Strings](strings.md#array-lookups-and-joins-arr).

| Go function | PHP / Laravel equivalent | Notes |
| --- | --- | --- |
| `Accessible` | `Arr::accessible` | `true` for slices, string-keyed Go maps, and `php.KindArray`; `false` for `php.NewObject` (`KindObject`) and scalars |
| `Get` | `Arr::get` | Dotted path lookup with literal-key precedence and optional fallback |
| `Join`, `JoinWith`, `JoinWithLimits` | `Arr::join` | Preserves singleton `php.PhpValue` type when `finalGlue` is non-empty |
| `CollectionJoin`, `CollectionJoinWith` | `Collection::join` | Plucks nested array paths when the first element is an array |

## Numbers (`number`)

Import: `"github.com/bowerbird-si/laravel-go-format/number"` — see [Numbers](numbers.md).

| Go function / type | PHP / Laravel equivalent | Notes |
| --- | --- | --- |
| `Locale`, `NewLocale`, `Locale.WithCurrency`, `DefaultLocale`, `DefaultCurrency`, `ICUData`, `ICU72`, `ICU76` | `Number::useLocale`, `Number::useCurrency` | Immutable, concurrency-safe locale context selecting ICU 72.1 or ICU 76.1 |
| `Format`, `Currency`, `Percentage`, `FileSize`, `Abbreviate`, `ForHumans`, `Summarize` | `Number::format`, `currency`, `percentage`, `fileSize`, `abbreviate`, `forHumans`, `summarize` | Package defaults (`en`, `USD`, `ICU72`) and identical methods on `Locale` |
| `Ordinal`, `Spell`, `SpellOrdinal` | `Number::ordinal`, `spell`, `spellOrdinal` | RBNF-backed ordinals and spelled words |
| `Parse`, `ParseInt`, `ParseFloat`, `ParseType`, `ParseDouble`, `ParseInt64` | `Number::parse`, `parseInt`, `parseFloat` | Localized numeric parsing returning `(value, ok)` |
| `Clamp`, `Trim`, `Pairs` | `Number::clamp`, `trim`, `pairs` | Numeric utilities (`Pairs` defaults to offset `1`) |
| `Option`, `WithPrecision`, `WithMaxPrecision`, `WithAbbreviation`, `WithUnits`, `WithAfter`, `WithUntil`, `WithStart`, `WithOffset`, `WithLimits` | Optional parameters on `Number::*` | Functional options passed to `number` helpers |

## Dates (`carbon`)

Import: `"github.com/bowerbird-si/laravel-go-format/carbon"` — see [Dates](dates.md).

| Go function / type | PHP / Laravel equivalent | Notes |
| --- | --- | --- |
| `DateTime`, `FromTime`, `Parse`, `DateCreate`, `CreateFromFormat`, `CreateFromTimestamp`, `Modify`, `Strtotime` / `StrToTime` | `CarbonImmutable`, `Carbon::parse`, `createFromFormat`, `createFromTimestamp`, `strtotime` | Immutable value preserving PHP timezone kind and microseconds; convert back with `d.Time()` |
| `Format`, `TranslatedFormat`, `ISOFormat`, `Calendar` | `$d->format()`, `translatedFormat()`, `isoFormat()`, `calendar()` | PHP date tokens, Moment/ISO tokens, and localized calendar labels (28 locales by default; 824 with `-tags carbon_locale_all`) |
| `ToDateString`, `ToTimeString`, `ToDateTimeString`, `ToDayDateTimeString`, `ToFormattedDateString`, `ToISO8601String`, `ToISOString`, `ToAtomString`, `ToRFC2822String`, `ToCookieString`, `ToRSSString`, `ToW3CString` | Carbon `to*String()` methods | Standard date and wire-format shorthands |
| `DiffForHumans`, `HumanOptions`, `DiffSyntax` (`DiffAuto`, `DiffAbsolute`, `DiffRelativeToNow`, `DiffRelativeToOther`), flag constants (`NoZeroDiff`, `JustNow`, `OneDayWords`, `TwoDayWords`, `SequentialPartsOnly`, `RoundDiff`, `FloorDiff`, `CeilDiff`) | `$d->diffForHumans(...)` | Explicit `explicitOther` boolean distinguishes `"ago"`/`"from now"` from `"before"`/`"after"` |
| `DateTime` arithmetic and inspection (`AddUnit`, `SubUnit`, `AddInterval`, `SubInterval`, `StartOf`, `EndOf`, `FirstOf`, `LastOf`, `NthOf`, `Next`, `Previous`, `SetTimezone`, `ShiftTimezone`, `In`, `DiffInUnit`, `DifferenceOptions`, `Age`, `Between`, `IsWeekday`, `IsWeekend`, `IsDST`, `IsLeapYear`) | `CarbonImmutable` mutators and getters | Pure value methods returning updated `DateTime` values |
| `Interval`, `IntervalOf`, `NewInterval`, `IntervalParts`, `ParseInterval`, `DiffAsCarbonInterval`, `CascadeFactors`, `Unit` | `CarbonInterval` | Supports `ForHumans`, `Format`, `Spec`, `Cascade`, `Total`, `TotalDays`, `Invert` |
| `Period`, `NewPeriod`, `ParsePeriod` | `CarbonPeriod` | Builder methods `WithInterval`, `WithEnd`, `WithRecurrences`, `Excluding`, `ToArray`, `All` (`iter.Seq[DateTime]`) |

## PHP functions (`php`)

Import: `"github.com/bowerbird-si/laravel-go-format/php"` — see [PHP functions and JavaScript](php-functions.md).

| Go function / type | PHP equivalent | Notes |
| --- | --- | --- |
| `PhpValue`, `PhpArray`, `PhpKey`, `Entry`, `PhpKind`, `AsPhpValue`, `NewArray`, `NewObject`, `Value`, `TryValue`, `TryOwnedValue`, `IntKey`, `StringKey`, `KeyFromString`, `OffsetGet`, `OffsetCoalesce`, `ArrayFilter`, `ArrayValues` | PHP arrays, `stdClass`, `array_filter`, `array_values` | Ordered key/value storage; `TryValue` enforces `ArrayDepthLimit` |
| `NumberFormat`, `NumberFormatWith`, `NumberFormatWithLimits`, `Round`, `RoundWith`, `RoundingMode`, `RoundingModeFromPHP` | `number_format`, `round`, `RoundingMode` | Supports all 8 PHP 8.4 rounding modes (`HalfAwayFromZero` through `AwayFromZero`) |
| `Sprintf`, `SprintfBytes`, `SprintfWithLimits`, `SprintfBytesWithLimits`, `SprintfPHP85`, `Fprintf`, `Printf`, `Vprintf` | `sprintf`, `fprintf`, `printf`, `vprintf` | PHP format specifiers with positional argument swapping |
| `JSONEncode`, `JSONEncodeWith`, `JSONEncodeWithLimits`, `JSONEncodeBytes`, `JSONDecode`, `JSONDecodeWith`, `JSONFlags` (`JSONBlade`, `JSONHexTag`, `JSONPrettyPrint`, etc.) | `json_encode`, `json_decode` | Preserves `PhpArray` insertion order; Go maps sort lexically |
| `PregSplit`, `PregSplitWith`, `PregSplitWithLimits`, `SplitOptions`, `SplitPart`, `PREG_SPLIT_*` | `preg_split` | Byte offsets and bounded match/output limits |
| `Trim`, `Ltrim`, `Rtrim` (and `*With`), `Substr`, `MbSubstr`, `MbStrlen`, `MbStrwidth`, `MbStrwidthPHP85`, `MbStrimwidth`, `MbStrimwidthPHP85`, `MbStrSplit`, `MbStrPad*`, `StrPad*`, `StrRepeat*`, `Wordwrap*`, `Strrev`, `Strtolower`, `Strtoupper`, `Lcfirst`, `Ucfirst`, `Ucwords*`, `Strlen`, `StrWordCount`, `WidthPrefix` | Byte and `mb_*` string helpers | Preserves raw byte semantics where PHP operates on bytes |
| `Explode`, `Implode`, `StrReplace`, `StrIreplace`, `Strtr`, `ReplaceLongest` | `explode`, `implode`, `str_replace`, `str_ireplace`, `strtr` | Array and scalar search/replace |
| `E`, `EWith`, `Htmlspecialchars*`, `HTMLEntities*`, `HTMLEntityDecode*`, `StripTags`, `Nl2br*`, `Addslashes`, `Stripslashes`, `Quotemeta`, `ENT_*` | `e()`, `htmlspecialchars`, `htmlentities`, `strip_tags`, `nl2br`, `addslashes` | PHP 8.4 HTML translation tables |
| `Urlencode`, `Urldecode`, `Rawurlencode`, `Rawurldecode`, `HTTPBuildQuery`, `HTTPBuildQueryWith`, `QueryEncoding`, `Base64Encode`, `Base64Decode*`, `Bin2hex`, `CRC32` | `urlencode`, `rawurlencode`, `http_build_query`, `base64_*`, `bin2hex`, `crc32` | RFC 1738 and RFC 3986 encoding |
| `Boolval`, `Intval`, `Floatval`, `Strval`, `Echo`, `LooseEq`, `TryLooseEq`, `NumericBound` | PHP type casts, `echo`, `==` | PHP scalar coercion and loose comparison |

## JavaScript expressions (`js`)

Import: `"github.com/bowerbird-si/laravel-go-format/js"` — see [PHP functions and JavaScript](php-functions.md#json-and-jsfrom-laravel-jsfrom--blade-js).

| Go function | PHP / Laravel equivalent | Notes |
| --- | --- | --- |
| `From` | `Js::from($value)->toHtml()` / `@js($value)` | Hex-escapes HTML-sensitive characters and quotes; wraps non-empty arrays/objects in `JSON.parse('...')` |

## Laravel for Go view adapter (`laravel`)

Import: `formatting "github.com/bowerbird-si/laravel-go-format/laravel"` — see [Getting started](getting-started.md#laravel-views).

| Go function / type | Purpose |
| --- | --- |
| `Package(opts ...Option)` | Returns a `laravel.Package` registering 16 `html/template` helpers |
| `Option`, `WithTimezone`, `WithNumberLocale`, `WithClock` | Configures Carbon timezone, ICU number locale/currency, and reference clock |

## Next steps

- [Getting started](getting-started.md) — install the module and register Laravel for Go view helpers.
- [Migrating from PHP](migrating-from-php.md) — side-by-side PHP vs Go examples and deliberate differences.
- [Cookbook](cookbook.md) — end-to-end recipes verified by `go test`.
