# PHP functions and JavaScript

Use the php package when you need PHP byte strings, array values, rounding, string formatting or JSON behavior in Go.

Use `php.NumberFormat` for PHP's rounding and digit grouping, and
`php.Sprintf` for PHP format strings. Use `php.NewArray` and
`php.StringKey` or `php.IntKey` when you need PHP array order or mixed keys.
A Go map does not preserve insertion order.

`php.PregSplit` returns byte strings. Use `php.PregSplitWith` for limit and
capture flags. Offsets count bytes even with the `u` modifier, which rejects
malformed UTF-8. The matcher supports a subset of PCRE2 and bounds match
time. Invalid patterns and exhausted budgets return errors.

Operations that accept `format.Limits` can constrain output bytes and
collection size. The defaults are 8 MiB and 100,000 items. Traversal of
nested PHP arrays is limited to 512 levels.

`js.From(value, php.JSONNone, 512)` returns a Laravel `Js::from` JavaScript
expression. In Laravel views, use `{{js .Data}}` for the template-safe
expression. Use `php.JSONEncode` when you need JSON, not an expression.
