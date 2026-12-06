# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.0] - 2026-12-06

### Added

- Initial release with `php`, `arr`, `js`, `str`, `number`, and `carbon` formatting packages.
- Optional `laravel` view adapter for `go.laravel.com`.
- Formatting fixtures replayed on PHP 8.4 with ICU 72 and 76 and PHP 8.5 with ICU 76.
- Two documented differences from PHP: UUIDv7 increments entropy by one and
  Go has no runtime `Str::macro` registry. Custom Carbon translators are planned.
