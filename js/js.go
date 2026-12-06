// Package js implements Laravel's Illuminate\Support\Js expression encoder.
package js

import (
	"reflect"
	"strings"

	"github.com/bowerbird-si/laravel-go-format/php"
)

// From implements Laravel Js::from(...)->toHtml() and Blade @js.
// For example, From([]int{1, 2}, php.JSONNone, 512) returns JSON.parse('[1,2]').
func From(value any, flags php.JSONFlags, depth int64) (string, error) {
	if adapter, ok := value.(php.AsPhpValue); ok {
		value = adapter.AsPhpValue()
	}
	isString := false
	switch v := value.(type) {
	case php.PhpValue:
		isString = v.Kind() == php.KindString
	case []byte:
		isString = true
	default:
		isString = reflect.ValueOf(value).Kind() == reflect.String
	}
	flags |= php.JSONBlade | php.JSONUnescapedUnicode | php.JSONThrowOnError
	s, err := php.JSONEncodeWith(value, flags|php.JSONInvalidUTF8Substitute, depth)
	if err != nil {
		return "", err
	}
	if isString {
		if len(s) < 2 {
			return "''", nil
		}
		return "'" + s[1:len(s)-1] + "'", nil
	}
	if s != "[]" && s != "{}" && len(s) > 0 && strings.IndexByte(`"[{`, s[0]) >= 0 {
		quoted, e := php.JSONEncode(s, flags)
		if e != nil {
			return "", e
		}
		return "JSON.parse('" + quoted[1:len(quoted)-1] + "')", nil
	}
	return s, nil
}
