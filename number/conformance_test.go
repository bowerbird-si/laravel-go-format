package number_test

import (
	"errors"
	"fmt"
	"testing"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/internal/conftest"
	"github.com/bowerbird-si/laravel-go-format/number"
)

func TestConformance(t *testing.T) {
	for _, group := range []string{"number", "number_ext", "number_parse", "number_spell"} {
		t.Run(group, func(t *testing.T) {
			conftest.RunGroup(t, group, func(c *conftest.Case, rt conftest.Runtime) (conftest.V, error) {
				return runNumber(c, rt, group)
			})
		})
	}
}

func runNumber(c *conftest.Case, rt conftest.Runtime, group string) (conftest.V, error) {
	var icu number.ICUData
	switch rt.ICUMajor {
	case 72:
		icu = number.ICU72
	case 76:
		icu = number.ICU76
	default:
		return conftest.Null(), fmt.Errorf("unknown ICU version %d", rt.ICUMajor)
	}
	s := func(index int, fallback string) string {
		if v, ok := c.Opt(index); ok {
			return v.StrMust()
		}
		return fallback
	}
	localeIndex := -1
	switch c.Func {
	case "ordinal", "spell_ordinal", "parse_int", "parse_float":
		localeIndex = 1
	case "parse", "currency":
		localeIndex = 2
	case "format", "percentage", "file_size", "for_humans", "abbreviate", "spell":
		localeIndex = 3
	}
	id := "en"
	if group != "number" && localeIndex >= 0 {
		id = s(localeIndex, id)
	}
	l, err := number.NewLocale(id, icu)
	if err != nil {
		return conftest.Null(), err
	}

	switch c.Func {
	case "parse", "parse_int", "parse_float":
		kind := number.ParseDouble
		switch c.Func {
		case "parse_int":
			n, ok := l.ParseInt(c.Arg(0).StrMust())
			if !ok {
				return conftest.Bool(false), nil
			}
			return conftest.Int(n), nil
		case "parse_float":
			n, ok := l.ParseFloat(c.Arg(0).StrMust())
			if !ok {
				return conftest.Bool(false), nil
			}
			return conftest.Float(n), nil
		default:
			if n, ok := c.Opt(1); ok {
				switch n.IntMust() {
				case 1:
					kind = number.ParseInt32
				case 2:
					kind = number.ParseInt64
				}
			}
			n, ok := l.Parse(c.Arg(0).StrMust(), kind)
			if !ok {
				return conftest.Bool(false), nil
			}
			return numberValue(n), nil
		}
	}

	n := c.Arg(0).NumberMust()
	var opts []number.Option
	addInt := func(index int, option func(int64) number.Option) {
		if v, ok := c.Opt(index); ok {
			opts = append(opts, option(v.IntMust()))
		}
	}
	switch c.Func {
	case "format", "percentage", "file_size", "abbreviate", "for_humans":
		addInt(1, number.WithPrecision)
		addInt(2, number.WithMaxPrecision)
	}
	switch c.Func {
	case "format":
		return conftest.Str(l.Format(n, opts...)), nil
	case "percentage":
		return conftest.Str(l.Percentage(n, opts...)), nil
	case "file_size":
		return conftest.Str(l.FileSize(n, opts...)), nil
	case "abbreviate":
		return conftest.Str(l.Abbreviate(n, opts...)), nil
	case "for_humans":
		if group == "number" {
			if v, ok := c.Opt(3); ok {
				opts = append(opts, number.WithAbbreviation(v.BoolMust()))
			}
		}
		return conftest.Str(l.ForHumans(n, opts...)), nil
	case "currency":
		if group == "number" {
			addInt(2, number.WithPrecision)
		} else {
			addInt(3, number.WithPrecision)
			l = l.WithCurrency(s(4, "USD"))
		}
		value, ok := l.Currency(n, s(1, ""), opts...)
		result := conftest.Bool(false)
		if ok {
			result = conftest.Str(value)
		}
		if group == "number" {
			return result, nil
		}
		return conftest.List([]conftest.V{conftest.Str(l.DefaultLocale()), conftest.Str(l.DefaultCurrency()), result}), nil
	case "trim":
		return numberValue(number.Trim(n)), nil
	case "clamp":
		return numberValue(number.Clamp(n, c.Arg(1).NumberMust(), c.Arg(2).NumberMust())), nil
	case "pairs":
		if v, ok := c.Opt(2); ok {
			opts = append(opts, number.WithStart(v.NumberMust()))
		}
		if v, ok := c.Opt(3); ok {
			opts = append(opts, number.WithOffset(v.NumberMust()))
		}
		pairs, err := number.Pairs(n, c.Arg(1).NumberMust(), opts...)
		if errors.Is(err, format.ErrInvalidArgument) {
			return conftest.Err("InvalidArgumentException", err.Error()), nil
		}
		items := make([]conftest.V, len(pairs))
		for i, pair := range pairs {
			items[i] = conftest.List([]conftest.V{numberValue(pair[0]), numberValue(pair[1])})
		}
		return conftest.List(items), err
	case "spell":
		addInt(1, number.WithAfter)
		addInt(2, number.WithUntil)
		s, err := l.Spell(n, opts...)
		return conftest.Str(s), err
	case "spell_ordinal":
		s, err := l.SpellOrdinal(n)
		return conftest.Str(s), err
	case "ordinal":
		s, err := l.Ordinal(n)
		return conftest.Str(s), err
	default:
		return conftest.Null(), fmt.Errorf("unknown number fixture function %q", c.Func)
	}
}

func numberValue(n format.PhpNumber) conftest.V {
	if n.IsInt() {
		return conftest.Int(n.Int64())
	}
	return conftest.Float(n.Float64())
}
