# Parity and differences

The Go tests compare output with fixtures from illuminate/support 13.39.0 and its pinned PHP dependencies.

The synced groups contain 57,051 results per runtime, or 171,153 results
across PHP 8.4 with ICU 72, PHP 8.4 with ICU 76 and PHP 8.5 with ICU 76.
The kit-generated README shows the pinned owner's declared count of 133,206.
The Go tests replay the cases in the files, including 1,484 real-world cases
per runtime.

Use `go test ./...` to replay the fixtures, `scripts/kit parity validate` to
validate coverage references, and `scripts/kit ci parity` to check the local
fixture files against the pinned owner. Only the owner regenerates them.

The [coverage matrix](../parity.toml) covers the formatting inventory pinned
from `laravel-rust-format` and distinguishes covered, diverged and planned
abilities. Core parity accounts for all core rows in that inventory. It does
not claim that every possible input matches PHP or that every
Illuminate Support method is ported. Framework runtime and test hooks such
as `Str::createUuidsUsing`, `Str::createUuidsNormally`, and `Str::freezeUuids`
are outside the formatting inventory.

## Known differences

- UUIDv7 increments entropy by one within a millisecond. The PHP library can
  use random increments. Tests compare properties, not generated IDs.
- Go's Stringable methods are statically declared. There is no process-wide
  `Str::macro` registry.
- Custom Carbon translation catalogs are planned and not yet available.
- Regex helpers use a bounded PCRE compatibility layer, not native PCRE2.
  Untranslated syntax such as PCRE recursive subroutines is outside the
  supported subset. Time, pattern, subject and result budgets can stop a call.
- Markdown uses Goldmark rather than the PHP renderer. The tests compare the
  included block and inline fixtures, not all Markdown extensions or options.
