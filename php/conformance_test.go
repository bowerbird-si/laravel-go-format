package php

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	format "github.com/bowerbird-si/laravel-go-format"
	cf "github.com/bowerbird-si/laravel-go-format/internal/conftest"
)

func fixtureValue(v cf.V) PhpValue {
	switch v.Kind {
	case cf.KindNull:
		return Value(nil)
	case cf.KindBool:
		return Value(v.BoolVal)
	case cf.KindInt:
		return Value(v.IntVal)
	case cf.KindFloat:
		return Value(v.FloatVal)
	case cf.KindString:
		return Value(v.StrVal)
	case cf.KindList:
		a := NewArray()
		for _, item := range v.ListVal {
			a.Append(fixtureValue(item))
		}
		return Value(a)
	case cf.KindMap:
		a := NewArray()
		for _, item := range v.MapVal {
			k := StringKey(item.Key.StrVal)
			if item.Key.IsInt {
				k = IntKey(item.Key.IntVal)
			}
			a.Insert(k, fixtureValue(item.Val))
		}
		return Value(a)
	default:
		panic("unexpected PHP fixture value kind")
	}
}
func fixtureOutput(v PhpValue) cf.V {
	switch data := v.Interface().(type) {
	case nil:
		return cf.Null()
	case bool:
		return cf.Bool(data)
	case int64:
		return cf.Int(data)
	case float64:
		return cf.Float(data)
	case string:
		return cf.Str(data)
	case *PhpArray:
		list := true
		for i, e := range data.entries {
			if e.Key != IntKey(int64(i)) {
				list = false
				break
			}
		}
		if list {
			vs := make([]cf.V, data.Len())
			for i, e := range data.entries {
				vs[i] = fixtureOutput(e.Value)
			}
			return cf.List(vs)
		}
		es := make([]cf.MapEntry, data.Len())
		for i, e := range data.entries {
			k := cf.StrKey(e.Key.String())
			if e.Key.IsInt() {
				k = cf.IntKey(e.Key.Int64())
			}
			es[i] = cf.MapEntry{Key: k, Val: fixtureOutput(e.Value)}
		}
		return cf.Map(es)
	default:
		panic("unexpected PHP result kind")
	}
}
func outcome(v cf.V, err error) (cf.V, error) {
	if err == nil {
		return v, nil
	}
	var pe *format.Error
	if !errors.As(err, &pe) {
		return cf.V{}, err
	}
	classes := map[format.ErrorKind]string{format.KindInvalidArgument: "ValueError", format.KindTypeError: "TypeError", format.KindArgumentCount: "ArgumentCountError", format.KindArrayIndexOverflow: "Error", format.KindJSONException: "JsonException"}
	if class, ok := classes[pe.Kind()]; ok {
		return cf.Err(class, pe.Message()), nil
	}
	return cf.V{}, err
}
func stringOutcome(s string, e error) (cf.V, error) { return outcome(cf.Str(s), e) }
func bytesOutcome(b []byte, e error) (cf.V, error)  { return outcome(cf.Str(Bin2hex(b)), e) }
func unknownFixture(c *cf.Case) (cf.V, error) {
	return cf.V{}, fmt.Errorf("unknown fixture function %s", c.Func)
}

func runFixtureGroup(t *testing.T, group string, run func(*cf.Case, cf.Runtime) (cf.V, error)) {
	t.Helper()
	cf.RunGroup(t, group, run)
}

func TestPHPConformance(t *testing.T) {
	runFixtureGroup(t, "php", func(c *cf.Case, _ cf.Runtime) (cf.V, error) {
		x := c.Arg(0)
		switch c.Func {
		case "number_format":
			return stringOutcome(NumberFormatWith(x.NumberMust(), int32(intArg(c, 1, 0)), textArg(c, 2, "."), textArg(c, 3, ",")))
		case "round":
			return cf.Float(Round(x.NumberMust(), int32(intArg(c, 1, 0)))), nil
		case "round_with":
			v := c.Arg(2)
			var m RoundingMode
			if v.Kind == cf.KindString {
				var ok bool
				m, ok = map[string]RoundingMode{"HalfAwayFromZero": HalfAwayFromZero, "HalfTowardsZero": HalfTowardsZero, "HalfEven": HalfEven, "HalfOdd": HalfOdd, "TowardsZero": TowardsZero, "AwayFromZero": AwayFromZero, "PositiveInfinity": PositiveInfinity, "NegativeInfinity": NegativeInfinity}[v.StrVal]
				if !ok {
					return cf.V{}, fmt.Errorf("unknown rounding mode %s", v.StrVal)
				}
			} else {
				var e error
				m, e = RoundingModeFromPHP(v.IntMust())
				if e != nil {
					return outcome(cf.V{}, e)
				}
			}
			return cf.Float(RoundWith(x.NumberMust(), int32(intArg(c, 1, 0)), m)), nil
		case "echo":
			return cf.Str(Echo(x.NumberMust())), nil
		case "ucfirst":
			return cf.Str(Ucfirst(x.StrMust())), nil
		case "lcfirst":
			return cf.Str(Lcfirst(x.StrMust())), nil
		case "ucwords":
			return cf.Str(UcwordsWith(x.StrMust(), textArg(c, 1, " \t\r\n\v\f"))), nil
		case "strtolower":
			return cf.Str(Strtolower(x.StrMust())), nil
		case "strtoupper":
			return cf.Str(Strtoupper(x.StrMust())), nil
		default:
			return unknownFixture(c)
		}
	})
}
func TestNumericStringConformance(t *testing.T) {
	runFixtureGroup(t, "value", func(c *cf.Case, _ cf.Runtime) (cf.V, error) {
		if c.Func != "numeric" {
			return unknownFixture(c)
		}
		n, ok := format.FromNumericString(c.Arg(0).StrMust())
		if !ok {
			return cf.Null(), nil
		}
		return fixtureOutput(Value(n)), nil
	})
}
func TestPHPValuesConformance(t *testing.T) {
	runFixtureGroup(t, "php_values", func(c *cf.Case, _ cf.Runtime) (cf.V, error) {
		v := fixtureValue(c.Arg(0))
		switch c.Func {
		case "echo":
			return cf.Str(Echo(v)), nil
		case "boolval":
			return cf.Bool(Boolval(v)), nil
		case "intval":
			return cf.Int(Intval(v)), nil
		case "floatval":
			return cf.Float(Floatval(v)), nil
		case "strval":
			return cf.Str(Strval(v)), nil
		case "loose_eq":
			return cf.Bool(LooseEq(v, fixtureValue(c.Arg(1)))), nil
		case "loose_eq_self":
			return cf.Bool(LooseEq(v, v)), nil
		case "array_filter", "array_values", "array_append", "filter_append":
			a := v.Array()
			var e error
			if c.Func == "array_filter" || c.Func == "filter_append" {
				a, e = ArrayFilter(v)
			} else if c.Func == "array_values" {
				a, e = ArrayValues(v)
			}
			if e != nil {
				return outcome(cf.V{}, e)
			}
			for _, item := range c.Args[1:] {
				if _, e = a.Append(fixtureValue(item)); e != nil {
					return outcome(cf.V{}, e)
				}
			}
			return fixtureOutput(Value(a)), nil
		default:
			return unknownFixture(c)
		}
	})
}
func TestSprintfConformance(t *testing.T) {
	runFixtureGroup(t, "php_sprintf", func(c *cf.Case, rt cf.Runtime) (cf.V, error) {
		p := c.Arg(0).StrMust()
		args := make([]any, len(c.Args)-1)
		for i, a := range c.Args[1:] {
			args[i] = fixtureValue(a)
		}
		var out bytes.Buffer
		var n int
		var err error
		switch c.Func {
		case "sprintf":
			if rt.PHPMinor >= 5 {
				return stringOutcome(SprintfPHP85(p, args...))
			}
			return stringOutcome(Sprintf(p, args...))
		case "sprintf_bytes":
			if rt.PHPMinor >= 5 {
				s, e := SprintfPHP85(p, args...)
				return bytesOutcome([]byte(s), e)
			}
			return bytesOutcome(SprintfBytes(p, args...))
		case "printf":
			n, err = Printf(&out, p, args...)
		case "fprintf":
			n, err = Fprintf(&out, p, args...)
		case "vprintf":
			n, err = Vprintf(&out, p, args[0])
		default:
			return unknownFixture(c)
		}
		if err != nil && out.Len() != 0 {
			return cf.V{}, fmt.Errorf("format error wrote to sink: %w", err)
		}
		return outcome(cf.List([]cf.V{cf.Str(Bin2hex(out.Bytes())), cf.Int(int64(n))}), err)
	})
}

func intArg(c *cf.Case, i int, fallback int64) int64 {
	if a, ok := c.Opt(i); ok {
		return a.IntMust()
	}
	return fallback
}
func textArg(c *cf.Case, i int, fallback string) string {
	if a, ok := c.Opt(i); ok {
		return a.StrMust()
	}
	return fallback
}
func boolArg(c *cf.Case, i int, fallback bool) bool {
	if a, ok := c.Opt(i); ok {
		return a.BoolMust()
	}
	return fallback
}
func optInt(c *cf.Case, i int) []int64 {
	if a, ok := c.Opt(i); ok {
		return []int64{a.IntMust()}
	}
	return nil
}
func optText(c *cf.Case, i int) []string {
	if a, ok := c.Opt(i); ok {
		return []string{a.StrMust()}
	}
	return nil
}
func stringList(s []string, e error) (cf.V, error) {
	a := make([]cf.V, len(s))
	for i, text := range s {
		a[i] = cf.Str(text)
	}
	return outcome(cf.List(a), e)
}
func TestPHPStringsConformance(t *testing.T) {
	runFixtureGroup(t, "php_strings", func(c *cf.Case, rt cf.Runtime) (cf.V, error) {
		arg := func(i int) PhpValue {
			if v, ok := c.Opt(i); ok {
				return fixtureValue(v)
			}
			return Value(nil)
		}
		s := func(i int) string { return c.Arg(i).StrMust() }
		i := func(index int, d int64) int64 { return intArg(c, index, d) }
		f := func(index int, d bool) bool { return boolArg(c, index, d) }
		x := func(index int, d string) string { return textArg(c, index, d) }
		text := func(value string) (cf.V, error) { return cf.Str(value), nil }
		raw := func(value []byte) (cf.V, error) { return text(Bin2hex(value)) }
		n := func(value int) (cf.V, error) { return cf.Int(int64(value)), nil }
		switch c.Func {
		case "nl2br":
			return text(Nl2brWith(s(0), f(1, true)))
		case "str_pad":
			return bytesOutcome(StrPadWith(s(0), i(1, 0), x(2, " "), Pad(i(3, 1))))
		case "mb_str_pad":
			return stringOutcome(MbStrPadWith(s(0), i(1, 0), x(2, " "), Pad(i(3, 1))))
		case "wordwrap":
			return bytesOutcome(WordwrapWith(s(0), i(1, 75), x(2, "\n"), f(3, false)))
		case "htmlspecialchars":
			return text(HtmlspecialcharsWith(s(0), i(1, 11), f(3, true)))
		case "htmlspecialchars_decode":
			return text(HtmlspecialcharsDecodeWith(s(0), i(1, 11)))
		case "html_entity_decode":
			return text(HTMLEntityDecodeWith(s(0), i(1, 11)))
		case "htmlentities":
			return text(HTMLEntitiesWith(s(0), i(1, 11), f(3, true)))
		case "e":
			return stringOutcome(EWith(arg(0), f(1, true)))
		case "strip_tags":
			return text(StripTags(s(0), arg(1)))
		case "trim":
			return raw(TrimWith(s(0), x(1, trimMask)))
		case "ltrim":
			return raw(LtrimWith(s(0), x(1, trimMask)))
		case "rtrim":
			return raw(RtrimWith(s(0), x(1, trimMask)))
		case "str_repeat":
			return stringOutcome(StrRepeat(s(0), i(1, 0)))
		case "strrev":
			return raw(Strrev(s(0)))
		case "substr":
			return raw(Substr(s(0), i(1, 0), optInt(c, 2)...))
		case "strlen":
			z, e := Strlen(arg(0))
			return outcome(cf.Int(int64(z)), e)
		case "mb_substr":
			return stringOutcome(MbSubstr(s(0), i(1, 0), optInt(c, 2)...))
		case "mb_strlen":
			return n(MbStrlen(s(0)))
		case "mb_strwidth":
			if rt.PHPMinor >= 5 {
				return n(MbStrwidthPHP85(s(0)))
			}
			return n(MbStrwidth(s(0)))
		case "mb_strimwidth":
			if rt.PHPMinor >= 5 {
				return stringOutcome(MbStrimwidthPHP85(s(0), i(1, 0), i(2, 0), x(3, "")))
			}
			return stringOutcome(MbStrimwidth(s(0), i(1, 0), i(2, 0), x(3, "")))
		case "mb_str_split":
			return stringList(MbStrSplit(s(0), i(1, 1)))
		case "str_word_count":
			return n(StrWordCount(s(0), optText(c, 1)...))
		case "strtr":
			return stringOutcome(Strtr(s(0), arg(1)))
		case "str_replace", "str_ireplace":
			r := StrReplace
			if c.Func == "str_ireplace" {
				r = StrIreplace
			}
			v, n, e := r(arg(0), arg(1), arg(2))
			return outcome(cf.List([]cf.V{fixtureOutput(v), cf.Int(int64(n))}), e)
		case "addslashes":
			return text(Addslashes(s(0)))
		case "stripslashes":
			return text(Stripslashes(s(0)))
		case "quotemeta":
			return text(Quotemeta(s(0)))
		case "urlencode":
			return text(Urlencode(s(0)))
		case "rawurlencode":
			return text(Rawurlencode(s(0)))
		case "urldecode":
			return raw(Urldecode(s(0)))
		case "rawurldecode":
			return raw(Rawurldecode(s(0)))
		case "http_build_query":
			return stringOutcome(HTTPBuildQueryWith(arg(0), x(1, ""), x(2, "&"), QueryEncodingFromPHP(i(3, 1))))
		case "base64_encode":
			return text(Base64Encode(s(0)))
		case "base64_decode":
			b, ok := Base64DecodeWith(s(0), f(1, false))
			if !ok {
				return cf.Bool(false), nil
			}
			return raw(b)
		case "bin2hex":
			return text(Bin2hex(s(0)))
		case "crc32":
			return cf.Int(int64(CRC32(s(0)))), nil
		case "implode":
			return stringOutcome(Implode(s(0), arg(1)))
		case "explode":
			return stringList(Explode(s(0), s(1), optInt(c, 2)...))
		default:
			return unknownFixture(c)
		}
	})
}

// TestPregSplitConformance replays the raw PHP cases shared with Stringable::split.
func TestPregSplitConformance(t *testing.T) {
	cf.RunGroupWhere(t, "str_stringable", func(c *cf.Case) bool {
		return c.Func == "preg_split"
	}, func(c *cf.Case, _ cf.Runtime) (cf.V, error) {
		limit, flags := 0, 0
		if v, ok := c.Opt(2); ok {
			limit = int(v.IntMust())
		}
		if v, ok := c.Opt(3); ok {
			flags = int(v.IntMust())
		}
		parts, err := PregSplitWith(c.Arg(0).StrMust(), c.Arg(1).StrMust(), SplitOptions{Limit: limit, Flags: flags})
		if err != nil {
			switch c.ID {
			case "preg-split-invalid-0", "preg-split-invalid-1", "preg-split-invalid-2", "preg-split-invalid-3":
				if errors.Is(err, format.ErrInvalidArgument) {
					return cf.Bool(false), nil
				}
			}
			return cf.V{}, err
		}
		out := make([]cf.V, len(parts))
		for i, part := range parts {
			out[i] = cf.Str(Bin2hex(part.Text))
			if flags&PREG_SPLIT_OFFSET_CAPTURE != 0 {
				out[i] = cf.List([]cf.V{out[i], cf.Int(int64(part.Offset))})
			}
		}
		return cf.List(out), nil
	})
}
