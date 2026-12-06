// Package laravel registers PHP, Str, Number and Carbon helpers in Laravel
// for Go's html/template views.
package laravel

import (
	"context"
	"fmt"
	"html/template"
	"math"
	"reflect"
	"sync"
	"time"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/carbon"
	"github.com/bowerbird-si/laravel-go-format/js"
	"github.com/bowerbird-si/laravel-go-format/number"
	"github.com/bowerbird-si/laravel-go-format/php"
	"github.com/bowerbird-si/laravel-go-format/str"
	"go.laravel.com"
	"go.laravel.com/date"
)

type settings struct {
	clock  func(context.Context) time.Time
	zone   *time.Location
	locale number.Locale
}

// Option configures the view equivalents of PHP and Laravel formatting helpers.
// For example, Package(WithTimezone("UTC")) displays dates in UTC.
type Option func(*settings) error

// WithTimezone sets the display and default parsing zone for the Carbon helpers,
// like Carbon's setTimezone. For example, WithTimezone("Europe/Brussels") uses Brussels civil time.
func WithTimezone(name string) Option {
	return func(s *settings) error {
		if name == "" {
			return format.InvalidArgument("formatting timezone must not be empty")
		}
		zone, err := time.LoadLocation(name)
		if err != nil {
			return fmt.Errorf("formatting timezone %q: %w", name, err)
		}
		s.zone = zone
		return nil
	}
}

// WithClock changes the reference clock used by carbon_now, relative parsing,
// and Carbon's diffForHumans. Without this option the helpers use Laravel's
// application clock. For example, WithClock(func(context.Context) time.Time
// { return time.Unix(0, 0) }) fixes the clock at the Unix epoch.
func WithClock(clock func(context.Context) time.Time) Option {
	return func(s *settings) error {
		if clock == nil {
			return format.InvalidArgument("formatting clock must not be nil")
		}
		s.clock = clock
		return nil
	}
}

// WithNumberLocale chooses the locale and currency for Number's view helpers.
// For example, WithNumberLocale(number.Locale{}.WithCurrency("EUR")) selects
// EUR without changing the app's locale or PHP's number_format.
func WithNumberLocale(locale number.Locale) Option {
	return func(s *settings) error {
		s.locale = locale
		return nil
	}
}

// Package installs template equivalents of PHP number_format, Laravel Str and
// Number methods, Carbon date helpers and Blade's @js directive.
// For example, include Package() in laravel.Options.Packages.
func Package(opts ...Option) laravel.Package {
	s := settings{clock: date.Now, zone: time.UTC}
	for _, opt := range opts {
		if opt == nil {
			return registration{err: format.InvalidArgument("formatting option must not be nil")}
		}
		if err := opt(&s); err != nil {
			return registration{err: err}
		}
	}
	return registration{settings: s}
}

type registration struct {
	settings
	err error
}

func (p registration) Register(app *laravel.Registrar) error {
	if p.err != nil {
		return p.err
	}
	app.ViewFuncs(p.funcs)
	return nil
}

func (s settings) funcs(ctx context.Context) template.FuncMap {
	now := func() carbon.DateTime {
		return carbon.FromTime(s.clock(ctx).In(s.zone))
	}
	asDate := func(v any, clock func() carbon.DateTime) (carbon.DateTime, error) {
		switch v := v.(type) {
		case carbon.DateTime:
			return v.In(s.zone), nil
		case time.Time:
			return carbon.FromTime(v.In(s.zone)), nil
		case string:
			d, err := carbon.Parse(v, s.zone.String(), clock())
			if err != nil {
				return carbon.DateTime{}, err
			}
			return d.In(s.zone), nil
		default:
			return carbon.DateTime{}, format.InvalidArgument("expected a Carbon date, time.Time, or date string")
		}
	}
	return template.FuncMap{
		"number_decimal":    withPrecision(s.locale.Format),
		"number_format":     numberFormat,
		"number_percentage": withPrecision(s.locale.Percentage),
		"number_currency": func(value any, code ...string) (string, error) {
			n, err := asNumber(value)
			if err != nil {
				return "", err
			}
			if len(code) > 1 {
				return "", format.InvalidArgument("number_currency accepts at most one currency code")
			}
			currency := ""
			if len(code) == 1 {
				currency = code[0]
			}
			out, ok := s.locale.Currency(n, currency)
			if !ok {
				return "", format.InvalidArgument("number_currency could not format the currency code")
			}
			return out, nil
		},
		"number_file_size":  withPrecision(s.locale.FileSize),
		"number_abbreviate": withPrecision(s.locale.Abbreviate),
		"str_slug":          func(v string) string { return str.Slug(v) },
		"str_headline":      str.Headline,
		"str_title":         str.Title,
		"str_limit":         strLimit,
		"str_plural":        strPlural,
		"carbon_now":        now,
		"carbon_parse":      func(v string) (carbon.DateTime, error) { return asDate(v, now) },
		"carbon_format": func(v any, layout string) (string, error) {
			d, err := asDate(v, now)
			if err != nil {
				return "", err
			}
			return carbon.Format(d, layout), nil
		},
		"carbon_diff_for_humans": func(v any, other ...any) (string, error) {
			if len(other) > 1 {
				return "", format.InvalidArgument("carbon_diff_for_humans accepts at most one reference date")
			}
			reference := sync.OnceValue(now)
			d, err := asDate(v, reference)
			if err != nil {
				return "", err
			}
			if len(other) == 0 {
				return carbon.DiffForHumans(d, reference(), false)
			}
			ref, err := asDate(other[0], reference)
			if err != nil {
				return "", err
			}
			return carbon.DiffForHumans(d, ref, true)
		},
		"js": jsExpression,
	}
}

func asNumber(value any) (format.PhpNumber, error) {
	if number, ok := value.(format.PhpNumber); ok {
		return number, nil
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return format.Int(v.Int()), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return format.Uint64(v.Uint()), nil
	case reflect.Float32, reflect.Float64:
		return format.Float(v.Float()), nil
	case reflect.String:
		if n, ok := format.FromNumericString(v.String()); ok {
			return n, nil
		}
	}
	return format.PhpNumber{}, format.InvalidArgument(fmt.Sprintf("expected a number, got %T", value))
}

func numberFormat(value any, decimals ...int) (string, error) {
	n, err := asNumber(value)
	if err != nil {
		return "", err
	}
	var places int32
	switch len(decimals) {
	case 0:
	case 1:
		if decimals[0] < math.MinInt32 || decimals[0] > math.MaxInt32 {
			return "", format.InvalidArgument("number_format precision is outside the int32 range")
		}
		places = int32(decimals[0])
	default:
		return "", format.InvalidArgument("number_format accepts at most one precision")
	}
	return php.NumberFormat(n, places)
}

func withPrecision(render func(format.PhpNumber, ...number.Option) string) func(any, ...int) (string, error) {
	return func(value any, digits ...int) (string, error) {
		n, err := asNumber(value)
		if err != nil {
			return "", err
		}
		switch len(digits) {
		case 0:
			return render(n), nil
		case 1:
			return render(n, number.WithPrecision(int64(digits[0]))), nil
		default:
			return "", format.InvalidArgument("number helper accepts at most one precision")
		}
	}
}

func strLimit(s string, width int, end ...string) (string, error) {
	switch len(end) {
	case 0:
		return str.Limit(s, width), nil
	case 1:
		return str.Limit(s, width, str.LimitOptions{End: end[0]}), nil
	default:
		return "", format.InvalidArgument("str_limit accepts at most one suffix")
	}
}

func strPlural(s string, count ...any) (string, error) {
	switch len(count) {
	case 0:
		return str.Plural(s), nil
	case 1:
		n, err := asNumber(count[0])
		if err != nil {
			return "", err
		}
		return str.Plural(s, n), nil
	default:
		return "", format.InvalidArgument("str_plural accepts at most one count")
	}
}

func jsExpression(value any) (template.JS, error) {
	// Js::from hex-escapes HTML-sensitive characters and quotes. Only this
	// encoded expression, never the incoming value, bypasses JS auto-quoting.
	out, err := js.From(value, php.JSONNone, 512)
	return template.JS(out), err
}
