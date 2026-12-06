package js

import (
	"encoding/hex"
	"errors"
	"fmt"
	"testing"

	format "github.com/bowerbird-si/laravel-go-format"
	cf "github.com/bowerbird-si/laravel-go-format/internal/conftest"
	"github.com/bowerbird-si/laravel-go-format/php"
)

func input(v cf.V) any {
	switch v.Kind {
	case cf.KindNull:
		return nil
	case cf.KindBool:
		return v.BoolVal
	case cf.KindInt:
		return v.IntVal
	case cf.KindFloat:
		return v.FloatVal
	case cf.KindString:
		return v.StrVal
	case cf.KindList:
		a := php.NewArray()
		for _, item := range v.ListVal {
			a.Append(input(item))
		}
		return a
	case cf.KindMap:
		a := php.NewArray()
		for _, item := range v.MapVal {
			k := php.StringKey(item.Key.StrVal)
			if item.Key.IsInt {
				k = php.IntKey(item.Key.IntVal)
			}
			a.Insert(k, input(item.Val))
		}
		return a
	default:
		panic("unexpected JSON fixture kind")
	}
}
func outcome(s string, e error) (cf.V, error) {
	if e == nil {
		return cf.Str(s), nil
	}
	if errors.Is(e, format.ErrJSONException) {
		return cf.Err("JsonException", e.Error()), nil
	}
	return cf.V{}, e
}

func TestJSONAndJsConformance(t *testing.T) {
	cf.RunGroup(t, "php_json", func(c *cf.Case, _ cf.Runtime) (cf.V, error) {
		return runJSONCase(c)
	})
}

func runJSONCase(c *cf.Case) (cf.V, error) {
	if c.Func == "json_depth" {
		var v any
		for i := int64(0); i < c.Arg(0).IntMust(); i++ {
			v = php.NewArray(v)
		}
		return outcome(php.JSONEncode(v, php.JSONNone))
	}
	flags := php.JSONFlags(c.Arg(1).IntMust())
	switch c.Func {
	case "json_encode":
		return outcome(php.JSONEncode(input(c.Arg(0)), flags))
	case "json_encode_bytes":
		b, e := hex.DecodeString(c.Arg(0).StrMust())
		if e != nil {
			return cf.V{}, e
		}
		return outcome(php.JSONEncodeBytes(b, flags))
	case "json_encode_with":
		v := input(c.Arg(0))
		if c.ID == "json_encode_with-recursive-partial" {
			a := php.NewArray()
			a.Append(a)
			v = a
		}
		return outcome(php.JSONEncodeWith(v, flags, c.Arg(2).IntMust()))
	case "js_from":
		return outcome(From(input(c.Arg(0)), flags, c.Arg(2).IntMust()))
	case "js_from_object":
		a := php.NewObject()
		for _, pair := range c.Arg(0).ListVal {
			a.Insert(php.StringKey(pair.ListVal[0].StrMust()), input(pair.ListVal[1]))
		}
		return outcome(From(a, flags, c.Arg(2).IntMust()))
	default:
		return cf.V{}, fmt.Errorf("unknown JSON fixture %s", c.Func)
	}
}
