package arr

import (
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
		panic("unexpected Arr fixture kind")
	}
}
func output(v php.PhpValue) cf.V {
	switch s := v.Interface().(type) {
	case nil:
		return cf.Null()
	case bool:
		return cf.Bool(s)
	case int64:
		return cf.Int(s)
	case float64:
		return cf.Float(s)
	case string:
		return cf.Str(s)
	case *php.PhpArray:
		entries := s.Entries()
		list := true
		for i, e := range entries {
			if e.Key != php.IntKey(int64(i)) {
				list = false
				break
			}
		}
		if list {
			a := make([]cf.V, len(entries))
			for i, e := range entries {
				a[i] = output(e.Value)
			}
			return cf.List(a)
		}
		a := make([]cf.MapEntry, len(entries))
		for i, e := range entries {
			k := cf.StrKey(e.Key.String())
			if e.Key.IsInt() {
				k = cf.IntKey(e.Key.Int64())
			}
			a[i] = cf.MapEntry{Key: k, Val: output(e.Value)}
		}
		return cf.Map(a)
	default:
		panic("unexpected Arr result kind")
	}
}

func TestArrConformance(t *testing.T) {
	cf.RunGroup(t, "arr", func(c *cf.Case, _ cf.Runtime) (cf.V, error) {
		v, glue := input(c.Arg(0)), c.Arg(1).StrMust()
		final, hasFinal := c.Opt(2)
		var out cf.V
		var err error
		switch c.Func {
		case "arr_join", "collection_join":
			if hasFinal {
				f := JoinWith
				if c.Func == "collection_join" {
					f = CollectionJoinWith
				}
				var p php.PhpValue
				p, err = f(v, glue, final.StrMust())
				out = output(p)
			} else {
				f := Join
				if c.Func == "collection_join" {
					f = CollectionJoin
				}
				var s string
				s, err = f(v, glue)
				out = cf.Str(s)
			}
		default:
			return cf.V{}, fmt.Errorf("unknown Arr fixture %s", c.Func)
		}
		if errors.Is(err, format.ErrInvalidArgument) {
			if err.Error() != c.Out.ErrMsg {
				return cf.V{}, fmt.Errorf("exception message differs: %q", err.Error())
			}
			return cf.Err("InvalidArgumentException", err.Error()), nil
		}
		return out, err
	})
}

func TestGet(t *testing.T) {
	a := php.NewArray()
	a.Insert(php.StringKey("a.b"), nil)
	a.Insert(php.StringKey("nested"), php.NewArray("x"))
	if !Accessible(a) || Accessible(2) {
		t.Fatal("unexpected accessible results")
	}
	if v := Get(a, "a.b", "fallback"); v.Kind() != php.KindNull {
		t.Fatal(v)
	}
	if v := Get(a, "nested.0"); php.Strval(v) != "x" {
		t.Fatal(v)
	}
	if v := Get(a, "nested.2", "fallback"); php.Strval(v) != "fallback" {
		t.Fatal(v)
	}
}
