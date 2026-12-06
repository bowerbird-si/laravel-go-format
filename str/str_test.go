package str

import (
	"errors"
	"fmt"
	"math"
	"testing"

	format "github.com/bowerbird-si/laravel-go-format"
)

// ExampleOf demonstrates Str::of and its immutable chain.
func ExampleOf() {
	fmt.Println(Of("  Café Berlin  ").Trim().Slug())
	// Output: cafe-berlin
}

func TestExpansionLimits(t *testing.T) {
	for _, test := range []struct {
		name string
		call func() (string, error)
	}{
		{"repeat", func() (string, error) { return Repeat("🙂", math.MaxInt) }},
		{"padding", func() (string, error) { return PadBoth("a", math.MaxInt, "🙂") }},
		{"regex pattern", func() (string, error) { p := "/" + string(make([]byte, 16*1024)) + "/"; return Match(p, "a") }},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := test.call(); !errors.Is(err, format.ErrLimitExceeded) {
				t.Fatalf("expected limit error, got %v", err)
			}
		})
	}
}

func TestWildcardRejectsInvalidUTF8(t *testing.T) {
	if Is("x*", string([]byte{0xff})) {
		t.Fatal("wildcard accepted an invalid UTF-8 subject")
	}
	if Is(string([]byte{0xff})+"*", "x") {
		t.Fatal("wildcard accepted an invalid UTF-8 pattern")
	}
}

func TestStrictTransliterationRequiresTransformOnlyForNonASCII(t *testing.T) {
	if got, err := TransliterateStrict("abc", nil, nil); err != nil || got != "abc" {
		t.Fatalf("ASCII path: got %q, %v", got, err)
	}
	if _, err := TransliterateStrict("é", nil, nil); !errors.Is(err, format.ErrUnsupported) {
		t.Fatalf("missing transform: got %v", err)
	}
}
