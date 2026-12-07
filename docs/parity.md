# Parity and differences

The Go tests compare output with fixtures from illuminate/support 13.39.0 and its pinned PHP dependencies.

The synced groups contain 57,133 results per runtime, or 171,399 results
across PHP 8.4 with ICU 72, PHP 8.4 with ICU 76 and PHP 8.5 with ICU 76.
The Go tests replay every case in those files, including 1,484 real-world cases
per runtime and all 750 block plus 748 inline Markdown fixtures with zero
differences against PHP 8.4 and League CommonMark.

Use `go test ./...` to replay the fixtures, `scripts/kit parity validate` to
validate coverage references, and `scripts/kit ci parity` to check the local
fixture files against the pinned owner. Only the owner regenerates them.

The [coverage matrix](../parity.toml) covers the formatting inventory pinned
from `laravel-rust-format` and distinguishes covered, diverged and planned
abilities. Core parity accounts for all core rows in that inventory. It does
not claim that every possible input matches PHP or that every
Illuminate Support method is ported. Global `Str` generator hooks
(`Str::createUuidsUsing`, `Str::createUuidsNormally`, `Str::freezeUuids`, and
their ULID and random-string counterparts) are recorded as diverged because Go
keeps timestamps and generator state caller-scoped.

## Known differences

- UUIDv7 increments entropy by one within a millisecond. The PHP library can
  use random increments. Tests compare properties, not generated IDs.
- Global `Str` factory, sequence, and freeze hooks are not provided; pass
  explicit timestamps to `str.UUID7(at)` and `str.ULID(at)` instead.
- Go's Stringable methods are statically declared. There is no process-wide
  `Str::macro` registry.
- Custom Carbon translation catalogs are planned and not yet available.
- Regex helpers use a bounded PCRE compatibility layer, not native PCRE2.
  Untranslated syntax such as PCRE recursive subroutines is outside the
  supported subset. Time, pattern, subject and result budgets can stop a call.
- Markdown uses Goldmark with League CommonMark table, raw HTML escape,
  whitespace, and GFM autolink rules. All 750 block and 748 inline Markdown
  conformance fixtures match PHP byte for byte, though arbitrary custom
  League CommonMark extensions and configuration maps are outside the Go
  `MarkdownOptions` struct.
