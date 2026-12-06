package format_test

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/number"
	"github.com/bowerbird-si/laravel-go-format/php"
	"github.com/bowerbird-si/laravel-go-format/str"
)

func TestFormattingLimits(t *testing.T) {
	l := format.Limits{MaxOutputBytes: 8, MaxCollectionItems: 2}
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"number precision", func() error {
			_, err := php.NumberFormatWithLimits(format.Int(0), math.MaxInt32, ".", ",", l)
			return err
		}},
		{"byte padding", func() error { _, err := php.StrPadWithLimits("a", math.MaxInt64, ".", php.PadLeft, l); return err }},
		{"Unicode padding", func() error { _, err := php.MbStrPadWithLimits("a", 3, "🦋", php.PadBoth, l); return err }},
		{"repeat overflow", func() error { _, err := php.StrRepeatWithLimits("🦋", math.MaxInt64, l); return err }},
		{"sprintf width", func() error { _, err := php.SprintfWithLimits("%*s", l, 100000, nil); return err }},
		{"sprintf fragments", func() error { _, err := php.SprintfWithLimits("%6s%%end", l, "hello"); return err }},
		{"JSON escapes", func() error { _, err := php.JSONEncodeWithLimits("🦋", php.JSONNone, 512, l); return err }},
		{"split items", func() error { _, err := php.PregSplitWithLimits("/,/", "a,b,c", php.SplitOptions{}, l); return err }},
		{"split bytes", func() error {
			_, err := php.PregSplitWithLimits("/,/", "🦋,abcdef", php.SplitOptions{}, l)
			return err
		}},
		{"pairs items", func() error {
			_, err := number.Pairs(format.Int(10), format.Int(5), number.WithLimits(format.Limits{MaxOutputBytes: 1024, MaxCollectionItems: 2}))
			return err
		}},
		{"pairs bytes", func() error { _, err := number.Pairs(format.Int(10), format.Int(5), number.WithLimits(l)); return err }},
		{"growth overflow", func() error { return format.UnlimitedLimits().CheckGrowth(math.MaxInt, 1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); !errors.Is(err, format.ErrLimitExceeded) {
				t.Fatalf("got %v, want limit error", err)
			}
		})
	}
	if got, err := php.StrRepeatWithLimits("🦋", 2, l); err != nil || got != "🦋🦋" {
		t.Errorf("exact byte limit: %q, %v", got, err)
	}
	if got, err := php.SprintfWithLimits("%.1s", l, "abcdefghijk"); err != nil || got != "a" {
		t.Errorf("truncate before counting output: %q, %v", got, err)
	}
}

func TestArrayDepthAndCycles(t *testing.T) {
	nested := func(depth int) any {
		var v any = "leaf"
		for range depth {
			v = php.NewArray(v)
		}
		return v
	}
	if _, err := php.TryOwnedValue(nested(format.ArrayDepthLimit)); err != nil {
		t.Fatalf("array at limit: %v", err)
	}
	deep := nested(format.ArrayDepthLimit + 1)
	if _, err := php.TryOwnedValue(deep); !errors.Is(err, format.ErrLimitExceeded) {
		t.Errorf("copy past depth limit: %v", err)
	}
	if _, err := php.HTTPBuildQuery(deep); !errors.Is(err, format.ErrLimitExceeded) {
		t.Errorf("query past depth limit: %v", err)
	}

	cycle := func() *php.PhpArray {
		a := php.NewArray("leaf")
		a.Insert(php.StringKey("nested"), a)
		return a
	}
	a, b := cycle(), cycle()
	if eq, err := php.TryLooseEq(a, b); eq || !errors.Is(err, format.ErrLimitExceeded) || php.LooseEq(a, b) {
		t.Errorf("compare cycles: %v, %v", eq, err)
	}
	if _, err := php.TryOwnedValue(a); !errors.Is(err, format.ErrLimitExceeded) {
		t.Errorf("copy cycle: %v", err)
	}
	if got, err := php.HTTPBuildQuery(a); err != nil || got != "0=leaf" {
		t.Errorf("query skips the cycle: %q, %v", got, err)
	}
	for name, shallow := range map[string]func(any) (*php.PhpArray, error){"filter": php.ArrayFilter, "values": php.ArrayValues} {
		got, err := shallow(a)
		if err != nil || got.Len() != 2 || got.Entries()[1].Value.Array() != a {
			t.Errorf("%s should not traverse nested values: %v", name, err)
		}
	}
}

func TestRegexBudgetsAndUTF8(t *testing.T) {
	if _, err := php.PregSplit("/^(a+)+$/", strings.Repeat("a", 200)+"!"); !errors.Is(err, format.ErrLimitExceeded) {
		t.Errorf("backtracking budget: %v", err)
	}
	if _, err := str.Match("/"+strings.Repeat("a", 16*1024)+"/", ""); !errors.Is(err, format.ErrLimitExceeded) {
		t.Errorf("pattern budget: %v", err)
	}
	limits := format.DefaultLimits()
	if _, err := str.IsMatch("/a/", strings.Repeat("a", limits.MaxOutputBytes+1)); !errors.Is(err, format.ErrLimitExceeded) {
		t.Errorf("subject budget: %v", err)
	}
	if _, err := str.MatchAll("/a/", strings.Repeat("a", limits.MaxCollectionItems+1)); !errors.Is(err, format.ErrLimitExceeded) {
		t.Errorf("match budget: %v", err)
	}
	replacement := strings.Repeat("x", limits.MaxOutputBytes/2)
	if _, err := str.ReplaceMatches("/a/", replacement, "aaa"); !errors.Is(err, format.ErrLimitExceeded) {
		t.Errorf("replacement budget: %v", err)
	}
	if _, err := php.PregSplit("/./u", []byte{0xff}); !errors.Is(err, format.ErrInvalidArgument) {
		t.Errorf("invalid UTF-8 subject: %v", err)
	}
	got, err := php.PregSplitWith("/(?<=é),/u", "é,a", php.SplitOptions{Flags: php.PREG_SPLIT_OFFSET_CAPTURE})
	if err != nil || len(got) != 2 || string(got[0].Text) != "é" || got[1].Offset != 3 {
		t.Errorf("lookbehind and byte offsets: %v, %v", got, err)
	}
	matches, err := str.MatchAll("/(?:|a)/", "a")
	if err != nil || !slices.Equal(matches, []string{"", "a", ""}) {
		t.Errorf("non-empty retry at the same offset: %q, %v", matches, err)
	}
}

func TestFormattingSignedZeroAndIntegerBounds(t *testing.T) {
	v := format.Float(math.Copysign(0, -1))
	if got := php.Round(v, 2); got != 0 || !math.Signbit(got) {
		t.Errorf("round must retain negative zero, got %v", got)
	}
	if got, err := php.NumberFormat(v, 2); err != nil || got != "0.00" {
		t.Errorf("number_format must suppress the sign: %q, %v", got, err)
	}
	if got, err := php.NumberFormat(format.Int(math.MinInt64), 0); err != nil || got != "-9,223,372,036,854,775,808" {
		t.Errorf("format minimum int64: %q, %v", got, err)
	}
	a := php.NewArray()
	a.Insert(php.IntKey(math.MaxInt64), "last")
	if _, err := a.Append("overflow"); !errors.Is(err, format.ErrArrayIndexOverflow) {
		t.Errorf("append past max int64: %v", err)
	}
}

func TestSlugASCIIDictionaryDefaults(t *testing.T) {
	var input strings.Builder
	for r := rune(0); r < 128; r++ {
		input.WriteString("A")
		input.WriteRune(r)
		input.WriteString("Z")
	}
	for _, sep := range []string{"-", "_"} {
		for _, lang := range []string{"", "en", "unknown"} {
			opts := str.SlugOptions{Separator: sep, Language: lang}
			defaulted := str.Slug(input.String(), opts)
			opts.Dictionary = [][2]string{{"@", "at"}}
			if got := str.Slug(input.String(), opts); got != defaulted {
				t.Errorf("default slug dictionary differs for %q/%q", sep, lang)
			}
		}
	}
}

func TestRegexExpansionStopsBeforeAllocation(t *testing.T) {
	// This pattern fits the source cap but its translated graphemes do not.
	// An implementation that keeps translating will return an unsupported
	// verb error instead of hitting the expansion limit first.
	pattern := "/" + strings.Repeat(`\X`, 8000) + "(*UNKNOWN)/u"
	_, err := str.Match(pattern, "")
	if !errors.Is(err, format.ErrLimitExceeded) || err.Error() != "expanded regex exceeds 256 KiB" {
		t.Fatalf("translated pattern: %v", err)
	}
	requireSmallAllocation(t, 1<<20, func() {
		_, _ = str.Match(pattern, "")
	})

	// Allocate the input once outside the measurement. It must not be copied
	// into a replacement string when it cannot fit in the output.
	literal := strings.Repeat("x", format.DefaultLimits().MaxOutputBytes+1)
	if got, err := str.ReplaceMatches("/a/", literal, "a"); got != "" || !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("oversized literal: returned %d bytes, %v", len(got), err)
	}
	requireSmallAllocation(t, 128<<10, func() {
		_, _ = str.ReplaceMatches("/a/", literal, "a")
	})

	subject := strings.Repeat("x", 16<<10)
	replacement := strings.Repeat("$1", format.DefaultLimits().MaxOutputBytes/len(subject)+1)
	if got, err := str.ReplaceMatches("/(.+)/", replacement, subject); got != "" || !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("repeated captures: returned %d bytes, %v", len(got), err)
	}
	if got, err := str.ReplaceMatches("/(a)/", `\$${1}\1`, "za!"); err != nil || got != "z$aa!" {
		t.Fatalf("literal and capture on success: %q, %v", got, err)
	}
}

func requireSmallAllocation(t *testing.T, budget int64, call func()) {
	t.Helper()
	// Measure bytes per operation. An allocation count would miss a single
	// oversized temporary buffer.
	result := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			call()
		}
	})
	if got := result.AllocedBytesPerOp(); got > budget {
		t.Fatalf("allocated %d bytes before rejecting input, want at most %d", got, budget)
	}
}

type jsonProbe struct{ calls *int }

func (p jsonProbe) AsPhpValue() php.PhpValue {
	(*p.calls)++
	return php.Value("visited")
}

func TestJSONDepthBeforeDescent(t *testing.T) {
	type record struct{ Child any }
	containers := map[string]func(any) any{
		"map":    func(child any) any { return map[string]any{"child": child} },
		"slice":  func(child any) any { return []any{child} },
		"struct": func(child any) any { return record{child} },
		"pointer to struct": func(child any) any {
			return &record{child}
		},
		"PHP array": func(child any) any { return php.NewArray(child) },
	}
	for name, container := range containers {
		t.Run(name, func(t *testing.T) {
			calls := 0
			var leaf any = jsonProbe{&calls}
			if name == "PHP array" {
				// Build a preconverted PHP value without invoking a child adapter.
				leaf = math.NaN()
			}
			var nested any = leaf
			for range 513 {
				nested = container(nested)
			}
			if out, err := php.JSONEncode(nested, php.JSONNone); out != "" ||
				!errors.Is(err, format.ErrJSONException) || err.Error() != "Maximum stack depth exceeded" {
				t.Fatalf("default depth: output length %d, err %v", len(out), err)
			}
			if calls != 0 {
				t.Fatalf("visited an adapter below the depth ceiling")
			}

			nested = "leaf"
			for range 513 {
				nested = container(nested)
			}
			if out, err := php.JSONEncodeWith(nested, php.JSONNone, 513); err != nil || !strings.Contains(out, `"leaf"`) {
				t.Fatalf("caller depth should preserve the leaf: %d bytes, %v", len(out), err)
			}
		})
	}
	for _, native := range []any{
		makeNested(513, func(v any) any { return []any{v} }),
		makeNested(513, func(v any) any { return map[string]any{"x": v} }),
	} {
		if _, err := php.TryValue(native); !errors.Is(err, format.ErrLimitExceeded) || err.Error() != "PHP array nesting limit exceeded" {
			t.Errorf("Go conversion depth: %v", err)
		}
		if _, err := php.TryOwnedValue(native); !errors.Is(err, format.ErrLimitExceeded) {
			t.Errorf("owned Go conversion depth: %v", err)
		}
	}

	cycle := &record{}
	cycle.Child = cycle
	if _, err := php.JSONEncode(cycle, php.JSONNone); !errors.Is(err, format.ErrJSONException) || err.Error() != "Recursion detected" {
		t.Errorf("struct cycle: %v", err)
	}
	if got, err := php.JSONEncode(cycle, php.JSONPartialOutputOnError); got != `{"Child":null}` || err != nil {
		t.Errorf("partial struct cycle: %q, %v", got, err)
	}
}

func makeNested(depth int, container func(any) any) any {
	var nested any = "leaf"
	for range depth {
		nested = container(nested)
	}
	return nested
}

func TestJSONCollectionBudgetsBeforeTraversal(t *testing.T) {
	calls := 0
	probe := jsonProbe{&calls}
	for _, value := range []any{
		[]any{probe, probe},
		map[string]any{"a": probe, "b": probe},
		struct{ A, B any }{probe, probe},
		php.NewArray(math.NaN(), math.NaN()),
	} {
		for _, lim := range []format.Limits{
			{MaxOutputBytes: 512, MaxCollectionItems: 1},
			{MaxOutputBytes: 3, MaxCollectionItems: 10},
		} {
			out, err := php.JSONEncodeWithLimits(value, php.JSONNone, 512, lim)
			if out != "" || !errors.Is(err, format.ErrLimitExceeded) || calls != 0 {
				t.Errorf("%T: got %q, %v, %d child visits", value, out, err, calls)
			}
		}
	}

	wide := make(map[string]any, 16_384)
	for i := range 16_384 {
		wide[strconv.Itoa(i)] = probe
	}
	// Reject before reflect.MapKeys creates a slice proportional to the input,
	// for either a byte or an item failure.
	for _, lim := range []format.Limits{
		{MaxOutputBytes: 1 << 20, MaxCollectionItems: 1},
		{MaxOutputBytes: 8, MaxCollectionItems: 32_768},
	} {
		requireSmallAllocation(t, 32<<10, func() {
			_, _ = php.JSONEncodeWithLimits(wide, php.JSONNone, 512, lim)
		})
	}
	if calls != 0 {
		t.Fatal("visited children of the rejected map")
	}
	if _, err := php.JSONEncodeWithLimits([][]int{{1}, {2}}, php.JSONNone, 512, format.Limits{MaxOutputBytes: 32, MaxCollectionItems: 3}); !errors.Is(err, format.ErrLimitExceeded) {
		t.Errorf("collection budget should count all nested members: %v", err)
	}
	if got, err := php.JSONEncodeWithLimits([]int{0, 0}, php.JSONNone, 512, format.Limits{MaxOutputBytes: 5, MaxCollectionItems: 2}); err != nil || got != "[0,0]" {
		t.Errorf("exact byte and item ceiling: %q, %v", got, err)
	}

	// An addressable slice element holding a large fixed-size array must be
	// rejected before boxing copies the array onto the heap.
	var bigArray [1 << 18]int
	sliceWithBigArray := [][1 << 18]int{bigArray}
	lim := format.Limits{MaxOutputBytes: 1 << 20, MaxCollectionItems: 1}
	if _, err := php.JSONEncodeWithLimits(sliceWithBigArray, php.JSONNone, 512, lim); !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("slice containing large array: %v", err)
	}
	requireSmallAllocation(t, 16<<10, func() {
		_, _ = php.JSONEncodeWithLimits(sliceWithBigArray, php.JSONNone, 512, lim)
	})
	type bigArrayHolder struct{ Items [1 << 18]int }
	holder := &bigArrayHolder{}
	if _, err := php.JSONEncodeWithLimits(holder, php.JSONNone, 512, lim); !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("struct containing large array: %v", err)
	}
	requireSmallAllocation(t, 16<<10, func() {
		_, _ = php.JSONEncodeWithLimits(holder, php.JSONNone, 512, lim)
	})

	// JSONNumericCheck must bound oversized numeric strings before strconv error
	// formatting can copy the input string.
	hugeDigits := strings.Repeat("9", 1<<20)
	tinyLim := format.Limits{MaxOutputBytes: 64, MaxCollectionItems: 100}
	if _, err := php.JSONEncodeWithLimits(hugeDigits, php.JSONNumericCheck, 512, tinyLim); !errors.Is(err, format.ErrLimitExceeded) {
		t.Fatalf("oversized numeric string: %v", err)
	}
	requireSmallAllocation(t, 16<<10, func() {
		_, _ = php.JSONEncodeWithLimits(hugeDigits, php.JSONNumericCheck, 512, tinyLim)
	})
	requireSmallAllocation(t, 4<<10, func() {
		_, _ = format.FromNumericString(hugeDigits)
	})
}
