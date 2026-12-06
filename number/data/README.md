# Number data provenance

The embedded `icu72-*` and `icu76-*` files reproduce the public PHP intl
behavior of ICU 72.1 and 76.1. The source is
`bowerbird-si/laravel-rust-format` at commit
`4b6a1782bcc91cf04fab9c047804073fd67acaec`,
under `crates/core/src/number/ext/data`. Apart from the added provenance
headers, the tables are unchanged. The English standalone RBNF files are
retained alongside the localized catalogs, which also contain the English
rules and are the runtime source.

The original generator names are in the file headers. Use the generators in
the source repository to update the snapshots. The sibling port is
[MIT licensed](MIT-LICENSE.txt). ICU/CLDR data is covered by the
[Unicode License v3](UNICODE-LICENSE.txt).
