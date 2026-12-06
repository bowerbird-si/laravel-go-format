package number_test

import (
	"errors"
	"fmt"
	"testing"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/number"
)

func ExampleFormat() {
	fmt.Println(number.Format(format.Float(1234.5), number.WithPrecision(2)))
	// Output: 1,234.50
}

func ExampleSummarize() {
	fmt.Println(number.Summarize(format.Int(1500),
		number.WithUnits(map[int]string{3: " k"}), number.WithMaxPrecision(2)))
	// Output: 1.5 k
}

func TestLocaleDefaultsAreIndependent(t *testing.T) {
	german, err := number.NewLocale("de-de", number.ICU76)
	if err != nil {
		t.Fatal(err)
	}
	withEuro := german.WithCurrency("EUR")
	for _, c := range []struct {
		id                     string
		l                      number.Locale
		locale, currency, want string
	}{
		{"default", number.Locale{}, "en", "USD", "$1,234.50"},
		{"localized", withEuro, "de_DE", "EUR", "1.234,50\u00a0€"},
	} {
		t.Run(c.id, func(t *testing.T) {
			t.Parallel()
			got, ok := c.l.Currency(format.Float(1234.5), "")
			if !ok || got != c.want {
				t.Fatalf("Currency = %q, %t; want %q, true", got, ok, c.want)
			}
			if locale, currency := c.l.DefaultLocale(), c.l.DefaultCurrency(); locale != c.locale || currency != c.currency {
				t.Fatalf("locale and currency = %q, %q; want %q, %q", locale, currency, c.locale, c.currency)
			}
		})
	}
	if german.DefaultCurrency() != number.DefaultCurrency() {
		t.Fatal("WithCurrency altered the original locale")
	}
	if _, err := number.NewLocale("unknown", number.ICU76); !errors.Is(err, format.ErrUnsupported) {
		t.Fatalf("NewLocale returned %v for an unsupported locale", err)
	}
}

func TestPairsLimitsAndNonAdvancingStep(t *testing.T) {
	_, err := number.Pairs(format.Int(10), format.Int(5),
		number.WithLimits(format.Limits{MaxOutputBytes: 1024, MaxCollectionItems: 2}))
	if !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("Pairs returned %v for a terminal pair beyond the limit", err)
	}
	_, err = number.Pairs(format.Float(1e21), format.Int(1), number.WithStart(format.Float(1e20)))
	if !errors.Is(err, format.ErrUnsupported) {
		t.Fatalf("Pairs returned %v for a non-advancing step", err)
	}
}
