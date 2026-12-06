# laravel-go-format guide

Format strings, numbers, dates and JavaScript values with Go APIs that follow the tested PHP and Laravel behavior.

Use the core packages (`format`, `str`, `number`, `carbon`, `php`, `arr`, `js`) in any Go 1.27+ program with zero framework dependencies, or register the `laravel` adapter to expose 16 helpers inside Laravel for Go's `html/template` views.

## Start here

- [Getting started](getting-started.md) — install the module, understand `PhpNumber`, limits and errors, and wire up Laravel for Go view helpers.
- [Migrating from PHP](migrating-from-php.md) — PHP-to-Go lookup table for `Str`, `Arr`, `Number`, `Carbon`, `Js` and core PHP helpers.

## Packages

- [Strings](strings.md) — `str` slugs, headlines, display-width `Limit`, `Stringable` chains, regex helpers and `arr` lookups/joins.
- [Numbers](numbers.md) — value-scoped ICU `number.Locale`, currency, percentages, file sizes, localized parsing and rounding differences.
- [Dates](dates.md) — `carbon.DateTime`, PHP date tokens, relative `DiffForHumans`, `Interval`, `Period` and locale tags.
- [PHP functions and JavaScript](php-functions.md) — `php` ordered arrays, `NumberFormat`, `Sprintf`, `PregSplit`, `JSONEncode` and `js.From`.

## Recipes and reference

- [Cookbook](cookbook.md) — end-to-end, test-backed recipes for slugs, multi-locale invoices, schedules, PHP payloads, limits and Laravel templates.
- [Troubleshooting](troubleshooting.md) — common rounding, `Percentage`, `SlugOptions`, `PhpArray`, locale and template quoting issues.
- [Parity and differences](parity.md) — conformance fixtures against `illuminate/support` 13.39.0 and documented scope differences.

Community package, not affiliated with Laravel.
