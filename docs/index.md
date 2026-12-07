# laravel-go-format guide

Format strings, numbers, dates and JavaScript values with Go APIs that follow the tested PHP and Laravel behavior.

Use the core packages (`format`, `str`, `number`, `carbon`, `php`, `arr`, `js`) in any Go 1.27+ program with zero framework dependencies, or register the `laravel` adapter to expose 16 helpers inside Laravel for Go's `html/template` views.

## Start here

- [Getting started](getting-started.md) — install the module, understand `PhpNumber`, limits and errors, and wire up Laravel for Go view helpers.
- [Migrating from PHP](migrating-from-php.md) — side-by-side PHP vs Go examples, lookup table, and every deliberate difference from PHP.

## Packages

- [Strings](strings.md) — `str` slugs, headlines, display-width `Limit`, Markdown, `Stringable` chains, regex helpers, identifiers, and `arr` lookups/joins.
- [Numbers](numbers.md) — value-scoped ICU `number.Locale`, currency, percentages, file sizes, localized parsing, and rounding differences.
- [Dates](dates.md) — `carbon.DateTime`, PHP date tokens, relative `DiffForHumans`, timezone shifts, `Interval`, `Period`, and locale tags.
- [PHP functions and JavaScript](php-functions.md) — `php` ordered arrays, `NumberFormat`, `RoundWith`, `Sprintf`, `PregSplit`, `JSONEncode`, and `js.From`.

## Recipes and reference

- [Cookbook](cookbook.md) — ten end-to-end, test-backed recipes for slugs, Markdown policies, multi-locale numbers, schedules, PHP payloads, limits, and Laravel templates.
- [API reference](api-reference.md) — index of exported functions, types, and options across all eight packages mapped to PHP and Laravel equivalents.
- [Troubleshooting](troubleshooting.md) — common rounding, `Percentage`, `Pairs`, option struct zero-value, `Sprintf`, `PhpArray`, locale, and template quoting issues.
- [Security](security.md) — resource limits, untrusted Markdown policies, JavaScript encoding boundaries, and vulnerability reporting.
- [Parity and differences](parity.md) — conformance fixtures against `illuminate/support` 13.39.0 and documented scope differences.

Community package, not affiliated with Laravel.
