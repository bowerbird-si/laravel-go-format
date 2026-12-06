//go:build carbon_locale_all

package carbon

import (
	"testing"
	"time"
)

func TestExtendedLocales(t *testing.T) {
	locales := make(map[string]bool)
	for code := range coreLocales {
		locales[code] = true
	}
	for code := range extendedLocales {
		locales[code] = true
	}
	if got := len(locales); got != 824 {
		t.Fatalf("installed %d locales, want 824", got)
	}
	d := FromTime(time.Date(2024, 2, 29, 14, 30, 0, 0, time.UTC))
	for code := range locales {
		l := getLocale(code)
		if l == nil || renderISO(l, d, "LLLL", "LLLL") == "" {
			t.Errorf("%s has no LLLL date rendering", code)
		}
	}
}
