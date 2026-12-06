package carbon

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bowerbird-si/laravel-go-format/internal/conftest"
)

func inspect(d DateTime) string { return Format(d, "Y-m-d H:i:s.u P U") }
func mustDate(s string) DateTime {
	d, err := Parse(s, "UTC", DateTime{})
	if err != nil {
		panic(fmt.Sprintf("fixture date %q: %v", s, err))
	}
	return d
}
func dateArg(c *conftest.Case, i int) DateTime { return mustDate(c.Arg(i).StrVal) }
func caseClock(c *conftest.Case) DateTime {
	if c.Now != "" {
		return mustDate(c.Now)
	}
	return DateTime{}
}

func TestPHPStrtotime(t *testing.T) {
	conftest.RunGroup(t, "php_strtotime", func(c *conftest.Case, _ conftest.Runtime) (conftest.V, error) {
		s, z, now := c.Arg(0).StrMust(), c.Arg(1).StrMust(), caseClock(c)
		var d DateTime
		var err error
		switch c.Func {
		case "strtotime":
			n, ok := StrToTime(s, z, now)
			if !ok {
				return conftest.Bool(false), nil
			}
			return conftest.Int(n), nil
		case "date_create":
			d, err = DateCreate(s, z, now)
		case "carbon_parse":
			d, err = Parse(s, z, now)
		case "carbon_modify":
			now, err = now.SetTimezone(z)
			if err != nil {
				return conftest.V{}, err
			}
			d, err = Modify(now, s)
		default:
			return conftest.V{}, fmt.Errorf("unknown operation %s", c.Func)
		}
		if err != nil {
			return conftest.Bool(false), nil
		}
		return conftest.Str(inspect(d)), nil
	})
}

func TestCarbonFormat(t *testing.T) {
	conftest.RunGroup(t, "carbon_format", func(c *conftest.Case, _ conftest.Runtime) (conftest.V, error) {
		switch c.Func {
		case "parse_date":
			d, e := Parse(c.Arg(0).StrMust(), c.Arg(1).StrMust(), caseClock(c))
			if e != nil {
				return conftest.Bool(false), nil
			}
			return conftest.Str(inspect(d)), nil
		case "create_from_format":
			d, e := CreateFromFormat(c.Arg(0).StrMust(), c.Arg(1).StrMust(), c.Arg(2).StrMust(), caseClock(c))
			if e != nil {
				return conftest.Str(e.Error()), nil
			}
			return conftest.Str(inspect(d)), nil
		case "create_from_timestamp":
			d, e := CreateFromTimestamp(c.Arg(0).FloatMust(), c.Arg(1).StrMust())
			if e != nil {
				return conftest.V{}, e
			}
			return conftest.Str(inspect(d)), nil
		}
		d := dateArg(c, 0)
		var s string
		switch c.Func {
		case "format":
			s = Format(d, c.Arg(1).StrMust())
		case "to_iso_string", "to_iso_string_keep_offset":
			v, ok := ToISOString(d, c.Func == "to_iso_string_keep_offset")
			if !ok {
				return conftest.Null(), nil
			}
			s = v
		case "to_date_time_string", "to_date_time_string_with":
			var p []string
			if x, ok := c.Opt(1); ok {
				p = append(p, x.StrMust())
			}
			v, e := ToDateTimeString(d, p...)
			if e != nil {
				s = e.Error()
			} else {
				s = v
			}
		case "to_iso8601_string":
			s = ToISO8601String(d)
		case "to_date_string":
			s = ToDateString(d)
		case "to_time_string":
			s = ToTimeString(d)
		case "to_atom_string":
			s = ToAtomString(d)
		case "to_rfc2822_string":
			s = ToRFC2822String(d)
		case "to_formatted_date_string":
			s = ToFormattedDateString(d)
		case "to_day_date_time_string":
			s = ToDayDateTimeString(d)
		case "to_cookie_string":
			s = ToCookieString(d)
		case "to_rss_string":
			s = ToRSSString(d)
		case "to_w3c_string":
			s = ToW3CString(d)
		default:
			return conftest.V{}, fmt.Errorf("unknown operation %s", c.Func)
		}
		return conftest.Str(s), nil
	})
}

func TestCarbonLocale(t *testing.T) {
	conftest.RunGroup(t, "carbon_locale", func(c *conftest.Case, _ conftest.Runtime) (conftest.V, error) {
		loc := c.Arg(0).StrMust()
		d := dateArg(c, 1)
		var s string
		switch c.Func {
		case "iso_format":
			s = ISOFormat(d, c.Arg(2).StrMust(), loc)
		case "translated_format":
			s = TranslatedFormat(d, c.Arg(2).StrMust(), loc)
		case "calendar":
			s = Calendar(d, dateArg(c, 2), loc)
		case "diff_for_humans_in":
			b, explicit := caseClock(c), false
			if _, ok := c.Opt(2); ok {
				b, explicit = dateArg(c, 2), true
			}
			v, e := DiffForHumans(d, b, explicit, HumanOptions{Locale: loc})
			if e != nil {
				return conftest.V{}, e
			}
			s = v
		default:
			return conftest.V{}, fmt.Errorf("unknown operation %s", c.Func)
		}
		return conftest.Str(s), nil
	})
}

func optBool(c *conftest.Case, i int) bool { v, _ := c.Opt(i); return v.BoolVal }
func fixtureNumber(v conftest.V) float64 {
	if v.Kind == conftest.KindString {
		n, err := strconv.ParseFloat(v.StrVal, 64)
		if err != nil {
			panic(err)
		}
		return n
	}
	return v.FloatMust()
}
func humanFixtureOptions(v conftest.V) HumanOptions {
	var o HumanOptions
	get := func(key string) conftest.V { f, _ := v.Get(key); return f }
	o.Syntax = DiffSyntax(get("syntax").IntVal)
	o.Short = get("short").BoolVal
	o.Article = get("aUnit").BoolVal
	if p, ok := v.Get("parts"); ok {
		o.Parts = int(p.IntMust())
		if o.Parts == 0 {
			o.Parts = 1
		}
	}
	o.Flags = uint32(get("options").IntVal)
	o.Locale = get("locale").StrVal
	o.MinimumUnit = get("minimumUnit").StrVal
	if skip := get("skip"); skip.Kind == conftest.KindString {
		o.Skip = []string{skip.StrVal}
	} else {
		for _, v := range skip.ListVal {
			o.Skip = append(o.Skip, v.StrMust())
		}
	}
	j := get("join")
	switch j.Kind {
	case conftest.KindBool:
		o.Join = j.BoolVal
	case conftest.KindString:
		o.Glue = &[2]string{j.StrVal, j.StrVal}
	case conftest.KindList:
		o.Glue = &[2]string{j.ListVal[0].StrMust(), j.ListVal[1].StrMust()}
	}
	return o
}

func TestCarbonDiff(t *testing.T) {
	conftest.RunGroup(t, "carbon_diff", func(c *conftest.Case, _ conftest.Runtime) (conftest.V, error) {
		if c.Func != "diff_for_humans" && c.Func != "diff_for_humans_localized" && c.Func != "diff_for_humans_join_callback" {
			return conftest.V{}, fmt.Errorf("unknown operation %s", c.Func)
		}
		var o HumanOptions
		other, explicit := c.Opt(1)
		params, hasParams := c.Opt(2)
		if other.Kind == conftest.KindMap {
			params, hasParams = other, true
			other, explicit = params.Get("other")
			explicit = explicit && !other.IsNull()
		}
		b := caseClock(c)
		if explicit {
			b = mustDate(other.StrVal)
		}
		if hasParams && params.Kind == conftest.KindMap {
			o = humanFixtureOptions(params)
		} else if hasParams {
			o.Syntax = DiffSyntax(params.IntMust())
			o.Short = optBool(c, 3)
			if v, ok := c.Opt(4); ok {
				o.Parts = max(1, min(7, int(v.IntMust())))
			}
			if v, ok := c.Opt(5); ok {
				o.Flags = uint32(v.IntMust())
			}
		}
		if c.Func == "diff_for_humans_localized" {
			o.Locale = c.Arg(3).StrMust()
		}
		if c.Func == "diff_for_humans_join_callback" {
			o.JoinFunc = func(s []string) string { return "[" + strings.Join(s, " | ") + "]" }
		}
		s, e := DiffForHumans(dateArg(c, 0), b, explicit, o)
		if e != nil {
			if _, ok := e.(translationError); ok {
				return conftest.Err(`Symfony\Component\Translation\Exception\InvalidArgumentException`, e.Error()), nil
			}
			return conftest.V{}, e
		}
		return conftest.Str(s), nil
	})
}
func describeInterval(i Interval) conftest.V {
	return conftest.List([]conftest.V{conftest.Str(i.Format("%R|%r|%y|%m|%d|%h|%i|%s|%f|%a")), conftest.Str(i.Spec()), conftest.Str(i.SpecWith(true, true))})
}
func partsArg(v conftest.V) Interval {
	a := v.ListVal
	return NewInterval(IntervalParts{a[0].IntMust(), a[1].IntMust(), a[2].IntMust(), a[3].IntMust(), a[4].IntMust(), a[5].IntMust(), storedMicros(a[6].IntMust()), a[7].BoolMust()})
}
func TestCarbonInterval(t *testing.T) {
	conftest.RunGroup(t, "carbon_interval", func(c *conftest.Case, _ conftest.Runtime) (conftest.V, error) {
		var zero conftest.V
		switch c.Func {
		case "spec", "format", "from_string", "humans":
			i, e := ParseInterval(c.Arg(0).StrMust())
			if e != nil {
				return zero, e
			}
			if c.Func == "format" {
				return conftest.Str(i.Format(c.Arg(1).StrMust())), nil
			}
			if c.Func == "humans" {
				s, e := i.ForHumans(humanFixtureOptions(c.Arg(1)))
				return conftest.Str(s), e
			}
			return describeInterval(i), nil
		case "constructor", "parts":
			var i Interval
			var err error
			if c.Func == "constructor" {
				i, err = IntervalOf(Unit(c.Arg(0).StrMust()), c.Arg(1).IntMust())
			} else {
				i = partsArg(c.Arg(0))
			}
			if err != nil {
				return zero, err
			}
			j, err := i.Cascade()
			if err != nil {
				return zero, err
			}
			return conftest.List([]conftest.V{describeInterval(i), describeInterval(j)}), nil
		case "total":
			n, e := partsArg(c.Arg(0)).Total(Unit(c.Arg(1).StrMust()))
			return conftest.Float(n), e
		case "custom":
			factors, e := (CascadeFactors{}).WithRatio("hour", c.Arg(1).IntMust())
			if e != nil {
				return zero, e
			}
			factors, e = factors.WithRatio("day", c.Arg(2).IntMust())
			if e != nil {
				return zero, e
			}
			i := partsArg(c.Arg(0))
			n, e := i.Total("hour", factors)
			if e != nil {
				return zero, e
			}
			j, e := i.Cascade(factors)
			if e != nil {
				return zero, e
			}
			return conftest.List([]conftest.V{conftest.Float(n), describeInterval(j)}), nil
		case "diff":
			i := DiffAsCarbonInterval(dateArg(c, 0), dateArg(c, 1), c.Arg(2).BoolMust())
			n, e := i.Total("hour")
			return conftest.List([]conftest.V{describeInterval(i), conftest.Float(n)}), e
		}
		return zero, fmt.Errorf("unknown operation %s", c.Func)
	})
}

func TestCarbonPeriod(t *testing.T) {
	conftest.RunGroup(t, "carbon_period", func(c *conftest.Case, _ conftest.Runtime) (conftest.V, error) {
		var zero conftest.V
		var p Period
		var flags int64
		var err error
		switch c.Func {
		case "shift_timezone":
			d, e := dateArg(c, 0).ShiftTimezone(c.Arg(1).StrMust())
			return conftest.Str(Format(d, "Y-m-d H:i:s.u P")), e
		case "week":
			d, loc := dateArg(c, 0), c.Arg(1).StrMust()
			pattern := "Y-m-d H:i:s.u P"
			return conftest.List([]conftest.V{conftest.Str(Format(d.StartOfWeekIn(loc), pattern)), conftest.Str(Format(d.EndOfWeekIn(loc), pattern)), conftest.Int(int64(d.WeekIn(loc))), conftest.Int(int64(d.ISOWeek()))}), nil
		case "iso":
			p, err = ParsePeriod(c.Arg(0).StrMust())
			flags = c.Arg(1).IntMust()
		case "bounds":
			i, e := ParseInterval(c.Arg(2).StrMust())
			if e != nil {
				return zero, e
			}
			p, err = NewPeriod(dateArg(c, 0)).WithEnd(dateArg(c, 1)).WithInterval(i.Invert(c.Arg(3).BoolMust()))
			flags = c.Arg(4).IntMust()
		default:
			return zero, fmt.Errorf("unknown operation %s", c.Func)
		}
		if err != nil {
			return zero, err
		}
		p = p.Excluding(flags&1 != 0, flags&2 != 0)
		dates, e := p.ToArray()
		if e != nil {
			return zero, e
		}
		a := make([]conftest.V, 0, len(dates))
		for _, d := range dates {
			a = append(a, conftest.Str(Format(d, `Y-m-d\TH:i:s.uP`)))
		}
		return conftest.List([]conftest.V{conftest.Str(p.Spec()), conftest.Str(p.String()), conftest.List(a)}), nil
	})
}

func encodeDate(d DateTime) conftest.V { return conftest.Date(Format(d, `Y-m-d\TH:i:s.uP[e]`)) }
func TestCarbonCalendar(t *testing.T) {
	conftest.RunGroup(t, "carbon_calendar", runCalendar)
}
func runCalendar(c *conftest.Case, _ conftest.Runtime) (conftest.V, error) {
	a := dateArg(c, 0)
	name := c.Func
	argInt := func(i int) int { return int(c.Arg(i).IntMust()) }
	resultDate := func(d DateTime, e error) (conftest.V, error) {
		if e != nil {
			return conftest.V{}, e
		}
		return encodeDate(d), nil
	}
	unitError := func(e error) conftest.V { return conftest.Err(`Carbon\Exceptions\UnknownUnitException`, e.Error()) }
	if strings.HasPrefix(name, "add_") || strings.HasPrefix(name, "sub_") {
		add := strings.HasPrefix(name, "add_")
		s := name[4:]
		if s == "span" {
			i, e := ParseInterval(c.Arg(1).StrMust())
			if e != nil {
				return conftest.V{}, e
			}
			if add {
				return resultDate(a.AddInterval(i))
			}
			return resultDate(a.SubInterval(i))
		}
		u := Unit(strings.TrimSuffix(strings.TrimSuffix(s, "_with_overflow"), "_no_overflow"))
		overflow := !strings.HasSuffix(s, "_no_overflow")
		index := 1
		if s == "unit" {
			u = Unit(c.Arg(1).StrMust())
			index = 2
			if v, ok := c.Opt(3); ok {
				overflow = v.BoolMust()
			}
		}
		n := fixtureNumber(c.Arg(index))
		if !add {
			n = -n
		}
		return resultDate(a.AddUnit(u, n, overflow))
	}
	if s, ok := strings.CutPrefix(name, "diff_in_"); ok {
		u := Unit(s)
		index := 2
		if s == "unit" {
			u = Unit(c.Arg(2).StrMust())
			index = 3
		}
		n, e := a.DiffInUnit(dateArg(c, 1), u, DifferenceOptions{optBool(c, index), optBool(c, index+1)})
		if e != nil {
			return unitError(e), nil
		}
		if s == "weekdays" || s == "weekend_days" {
			return conftest.Int(int64(n)), nil
		}
		return conftest.Float(n), nil
	}
	end := strings.HasPrefix(name, "end_of_")
	if end || strings.HasPrefix(name, "start_of_") {
		s := name[len("end_of_"):]
		if !end {
			s = name[len("start_of_"):]
		}
		if s == "week_on" {
			w := time.Weekday(argInt(1))
			if end {
				return encodeDate(a.EndOfWeekOn(w)), nil
			}
			return encodeDate(a.StartOfWeekOn(w)), nil
		}
		if s == "unit" {
			s = c.Arg(1).StrMust()
		}
		d, e := boundary(a, Unit(s), end)
		if e != nil {
			return unitError(e), nil
		}
		return encodeDate(d), nil
	}
	for _, p := range []string{"is_next_", "is_current_", "is_last_"} {
		if s, ok := strings.CutPrefix(name, p); ok && c.Now != "" {
			if s == "unit" {
				s = c.Arg(1).StrMust()
			}
			shift := map[string]int{"is_next_": 1, "is_current_": 0, "is_last_": -1}[p]
			n, e := a.IsRelativeUnit(caseClock(c), Unit(s), shift)
			return conftest.Bool(n), e
		}
	}
	if v, ok := propertyCase(a, name); ok {
		return v, nil
	}
	switch name {
	case "age":
		return conftest.Int(a.Age(caseClock(c))), nil
	case "local":
		n, e := a.IsLocal(c.Arg(1).StrMust())
		return conftest.Bool(n), e
	case "offset_hours":
		n := a.OffsetHours()
		if n == float64(int64(n)) {
			return conftest.Int(int64(n)), nil
		}
		return conftest.Float(n), nil
	case "timestamp_float":
		return conftest.Float(a.PreciseTimestamp()), nil
	case "copy":
		return encodeDate(a), nil
	case "set_timezone":
		return resultDate(a.SetTimezone(c.Arg(1).StrMust()))
	case "set_date":
		return encodeDate(a.SetDate(argInt(1), argInt(2), argInt(3))), nil
	case "set_iso_date":
		return encodeDate(a.SetISODate(argInt(1), argInt(2), argInt(3))), nil
	case "set_time":
		return encodeDate(a.SetTime(argInt(1), argInt(2), argInt(3), argInt(4))), nil
	case "next":
		return encodeDate(a.Next(time.Weekday(argInt(1)))), nil
	case "previous":
		return encodeDate(a.Previous(time.Weekday(argInt(1)))), nil
	case "is_start_of_day", "is_start_of_day_with_precision":
		return conftest.Bool(a.IsStartOfDay(optBool(c, 1))), nil
	case "is_end_of_day", "is_end_of_day_with_precision":
		return conftest.Bool(a.IsEndOfDay(optBool(c, 1))), nil
	case "is_start_of_day_with_interval", "is_end_of_day_with_interval":
		i, e := ParseInterval(c.Arg(1).StrMust())
		if e != nil {
			return conftest.V{}, e
		}
		var n bool
		if strings.HasPrefix(name, "is_start") {
			n, e = a.IsStartOfDayWithin(i)
		} else {
			n, e = a.IsEndOfDayWithin(i)
		}
		return conftest.Bool(n), e
	case "is_today", "is_tomorrow", "is_yesterday":
		shift := map[string]int{"is_today": 0, "is_tomorrow": 1, "is_yesterday": -1}[name]
		return conftest.Bool(a.IsRelativeDay(caseClock(c), shift)), nil
	case "is_past", "is_future", "is_now_or_past", "is_now_or_future":
		compare := a.Compare(caseClock(c))
		return conftest.Bool(map[string]bool{"is_past": compare < 0, "is_future": compare > 0, "is_now_or_past": compare <= 0, "is_now_or_future": compare >= 0}[name]), nil
	}
	for _, p := range []string{"first_of_", "last_of_", "nth_of_"} {
		if s, ok := strings.CutPrefix(name, p); ok {
			if p == "nth_of_" {
				d, ok := a.NthOf(Unit(s), argInt(1), time.Weekday(argInt(2)))
				if !ok {
					return conftest.Bool(false), nil
				}
				return encodeDate(d), nil
			}
			var w *time.Weekday
			if v, ok := c.Opt(1); ok {
				x := time.Weekday(v.IntMust())
				w = &x
			}
			if p == "first_of_" {
				return resultDate(a.FirstOf(Unit(s), w))
			}
			return resultDate(a.LastOf(Unit(s), w))
		}
	}
	if q, ok := strings.CutPrefix(name, "is_"); ok {
		if n, ok := weekdayWord(q); ok {
			return conftest.Bool(mondayIndex(a.t) == n), nil
		}
	}
	b := dateArg(c, 1)
	if s, ok := strings.CutPrefix(name, "is_same_"); ok {
		switch s {
		case "unit":
			s = c.Arg(2).StrMust()
		case "month_with_year":
			return conftest.Bool(a.IsSameMonth(b, optBool(c, 2))), nil
		case "quarter_with_year":
			return conftest.Bool(a.IsSameQuarter(b, optBool(c, 2))), nil
		}
		n, e := a.IsSameUnit(b, Unit(s))
		if e != nil {
			return conftest.Err(`Carbon\Exceptions\BadComparisonUnitException`, e.Error()), nil
		}
		return conftest.Bool(n), nil
	}
	cmp := a.Compare(b)
	switch name {
	case "eq":
		return conftest.Bool(cmp == 0), nil
	case "ne":
		return conftest.Bool(cmp != 0), nil
	case "gt":
		return conftest.Bool(cmp > 0), nil
	case "gte":
		return conftest.Bool(cmp >= 0), nil
	case "lt":
		return conftest.Bool(cmp < 0), nil
	case "lte":
		return conftest.Bool(cmp <= 0), nil
	case "min":
		return encodeDate(a.Min(b)), nil
	case "max":
		return encodeDate(a.Max(b)), nil
	case "between", "between_included", "between_excluded":
		return conftest.Bool(a.Between(b, dateArg(c, 2), name == "between_included" || name == "between" && optBool(c, 3))), nil
	case "closest":
		return encodeDate(a.Closest(b, dateArg(c, 2))), nil
	case "farthest":
		return encodeDate(a.Farthest(b, dateArg(c, 2))), nil
	case "average":
		return encodeDate(a.Average(b)), nil
	case "is_birthday":
		return conftest.Bool(a.IsBirthday(b)), nil
	}
	return conftest.V{}, fmt.Errorf("unknown operation %s", name)
}

func propertyCase(a DateTime, name string) (conftest.V, bool) {
	switch name {
	case "year":
		return conftest.Int(int64(a.Year())), true
	case "month":
		return conftest.Int(int64(a.Month())), true
	case "day":
		return conftest.Int(int64(a.Day())), true
	case "hour":
		return conftest.Int(int64(a.Hour())), true
	case "minute":
		return conftest.Int(int64(a.Minute())), true
	case "second":
		return conftest.Int(int64(a.Second())), true
	case "micro":
		return conftest.Int(int64(a.Micro())), true
	case "milli":
		return conftest.Int(int64(a.Milli())), true
	case "day_of_week":
		return conftest.Int(int64(a.DayOfWeek())), true
	case "day_of_week_iso":
		return conftest.Int(int64(a.DayOfWeekISO())), true
	case "day_of_year":
		return conftest.Int(int64(a.DayOfYear())), true
	case "week_of_year":
		return conftest.Int(int64(a.WeekOfYear())), true
	case "iso_week":
		return conftest.Int(int64(a.ISOWeek())), true
	case "iso_week_year":
		return conftest.Int(int64(a.ISOWeekYear())), true
	case "week_of_month":
		return conftest.Int(int64(a.WeekOfMonth())), true
	case "week_number_in_month":
		return conftest.Int(int64(a.WeekNumberInMonth())), true
	case "quarter":
		return conftest.Int(int64(a.Quarter())), true
	case "days_in_month":
		return conftest.Int(int64(a.DaysInMonth())), true
	case "days_in_year":
		return conftest.Int(int64(a.DaysInYear())), true
	case "days_in_quarter":
		return conftest.Int(int64(a.DaysInQuarter())), true
	case "offset":
		return conftest.Int(int64(a.Offset())), true
	case "decade":
		return conftest.Int(int64(a.Decade())), true
	case "century":
		return conftest.Int(int64(a.Century())), true
	case "millennium":
		return conftest.Int(int64(a.Millennium())), true
	case "timestamp":
		return conftest.Int(int64(a.Timestamp())), true
	case "timestamp_ms":
		return conftest.Int(int64(a.TimestampMS())), true
	case "is_leap_year":
		return conftest.Bool(a.IsLeapYear()), true
	case "is_weekend":
		return conftest.Bool(a.IsWeekend()), true
	case "is_weekday":
		return conftest.Bool(a.IsWeekday()), true
	case "is_long_year":
		return conftest.Bool(a.IsLongYear()), true
	case "is_long_iso_year":
		return conftest.Bool(a.IsLongISOYear()), true
	case "is_last_of_month":
		return conftest.Bool(a.IsLastOfMonth()), true
	case "dst":
		return conftest.Bool(a.IsDST()), true
	case "utc":
		return conftest.Bool(a.IsUTC()), true
	case "timezone_name":
		return conftest.Str(a.TimezoneName()), true
	case "tz_abbreviation":
		return conftest.Str(a.TZAbbreviation()), true
	}
	return conftest.V{}, false
}
