package format_test

import (
	"fmt"
	"testing"

	"github.com/bowerbird-si/laravel-go-format/carbon"
	"github.com/bowerbird-si/laravel-go-format/internal/conftest"
	"github.com/bowerbird-si/laravel-go-format/number"
	"github.com/bowerbird-si/laravel-go-format/php"
	"github.com/bowerbird-si/laravel-go-format/str"
)

func TestRealWorldConformance(t *testing.T) {
	conftest.RunGroup(t, "realworld", runRealWorld)
}

func runRealWorld(c *conftest.Case, rt conftest.Runtime) (conftest.V, error) {
	var out string
	var err error
	switch c.Func {
	case "slug":
		out = str.Slug(c.Arg(0).StrMust())
	case "limit":
		out = str.Limit(c.Arg(0).StrMust(), int(c.Arg(1).IntMust()))
	case "headline":
		out = str.Headline(c.Arg(0).StrMust())
	case "title":
		out = str.Title(c.Arg(0).StrMust())
	case "plural":
		out = str.Plural(c.Arg(0).StrMust(), c.Arg(1).NumberMust())
	case "number_format":
		out, err = php.NumberFormat(c.Arg(0).NumberMust(), int32(c.Arg(1).IntMust()))
	case "file_size":
		out = number.FileSize(c.Arg(0).NumberMust(), number.WithPrecision(c.Arg(1).IntMust()))
	case "currency":
		var icu number.ICUData
		switch rt.ICUMajor {
		case 72:
			icu = number.ICU72
		case 76:
			icu = number.ICU76
		default:
			return conftest.V{}, fmt.Errorf("unknown ICU data %d", rt.ICUMajor)
		}
		var ok bool
		locale, e := number.NewLocale("en", icu)
		if e != nil {
			return conftest.V{}, e
		}
		out, ok = locale.Currency(c.Arg(0).NumberMust(), c.Arg(1).StrMust())
		if !ok {
			return conftest.Bool(false), nil
		}
	case "percentage":
		out = number.Percentage(c.Arg(0).NumberMust(), number.WithPrecision(c.Arg(1).IntMust()))
	case "abbreviate":
		out = number.Abbreviate(c.Arg(0).NumberMust(), number.WithPrecision(c.Arg(1).IntMust()))
	case "date_format", "diff_for_humans":
		date, e := carbon.Parse(c.Arg(0).StrVal, "UTC", carbon.DateTime{})
		if e != nil {
			return conftest.V{}, e
		}
		if c.Func == "date_format" {
			out = carbon.Format(date, c.Arg(1).StrMust())
			break
		}
		now, e := carbon.Parse(c.Now, "UTC", carbon.DateTime{})
		if e != nil {
			return conftest.V{}, e
		}
		out, err = carbon.DiffForHumans(date, now, false)
	default:
		return conftest.V{}, fmt.Errorf("unknown realworld operation %q", c.Func)
	}
	return conftest.Str(out), err
}
