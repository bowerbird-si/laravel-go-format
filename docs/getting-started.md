# Getting started

Use the formatting packages directly in Go 1.27 or later, or install the adapter in a Laravel for Go application.

This module is pre-release. Pin a commit when trying it in another module.

```sh
go get github.com/bowerbird-si/laravel-go-format@<commit>
```

For example, `str.Slug("Café & tea")` returns `"cafe-tea"`. Use
`php.NumberFormat(format.Float(1234.5), 2)` for `"1,234.50"`.
See the [runnable example](../example_test.go) for the imports and error handling.

## Laravel views

Register the package in the options passed to `laravel.New`. The app's own
`ViewFuncs` can override a helper without changing the package.

```go
import (
    formatting "github.com/bowerbird-si/laravel-go-format/laravel"
    "go.laravel.com"
)

var packages = []laravel.Package{
    formatting.Package(formatting.WithTimezone("Europe/Brussels")),
}
```

Assign `packages` to `laravel.Options.Packages`. The adapter uses Laravel's
application clock and UTC by default. `WithClock` supplies an alternative
clock and `WithNumberLocale` sets the Number locale and default currency for
this package registration. No changes are made to other apps or the built-in
view helpers.

```html
<h1>{{str_headline .Title}}</h1>
<p>{{number_format .Price 2}}</p>
<time>{{carbon_format .PublishedAt "Y-m-d H:i"}}</time>
<script>const product = {{js .ProductData}};</script>
```

Pass a supported PHP-compatible value, such as a string, slice or string-keyed
map, to `js`. Use the result as a JavaScript expression without wrapping it in
quotes. The string and date helpers return ordinary text for `html/template`
to escape.
