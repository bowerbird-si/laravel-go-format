package format_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/carbon"
	"github.com/bowerbird-si/laravel-go-format/js"
	"github.com/bowerbird-si/laravel-go-format/number"
	"github.com/bowerbird-si/laravel-go-format/php"
	"github.com/bowerbird-si/laravel-go-format/str"
)

func FuzzRegex(f *testing.F) {
	f.Add(`/(?<word>\w+)(!)?/u`, "café foo!", `${1}<$0>\2`)
	f.Add(`/\X+/u`, "🇧🇪🦋", "$0$0")
	f.Add(`/(?:|a)/`, "a", "$0!")
	f.Add(`/^(a+)+$/`, strings.Repeat("a", 16)+"!", "$1")
	f.Add(`/[a/`, "\xff\x00", "\\$")
	f.Fuzz(func(t *testing.T, pattern, subject, replacement string) {
		if len(pattern) > 1024 || len(subject) > 4096 || len(replacement) > 1024 {
			return
		}
		_, _ = str.Match(pattern, subject)
		result, err := str.ReplaceMatches(pattern, replacement, subject)
		if err == nil && len(result) > format.DefaultLimits().MaxOutputBytes {
			t.Fatal("replacement exceeded the output limit")
		}
		_, _ = str.SplitRegexWithLimits(pattern, subject, -1, 7, format.Limits{MaxOutputBytes: 1024, MaxCollectionItems: 64})
	})
}

func FuzzJSONEncode(f *testing.F) {
	for _, seed := range []struct {
		s             string
		flags         uint32
		depth, budget uint16
	}{
		{"</script>\u2028🦋", uint32(php.JSONBlade), 3, 512},
		{"\x00\xff\xf0\x9f", uint32(php.JSONInvalidUTF8Substitute), 2, 1024},
		{"\xff", uint32(php.JSONPartialOutputOnError), 0, 100},
		{"00012.50e+1", uint32(php.JSONNumericCheck), 3, 36},
		{"", 0, 1, 8},
	} {
		f.Add(seed.s, seed.flags, seed.depth, seed.budget)
	}
	f.Fuzz(func(t *testing.T, input string, bits uint32, depth, budget uint16) {
		if len(input) > 8192 {
			return
		}
		value := map[string]any{"bytes": []byte(input), "list": []any{input, php.NewArray(input)}}
		lim := format.Limits{MaxOutputBytes: int(budget % 4096), MaxCollectionItems: 8}
		out, err := php.JSONEncodeWithLimits(value, php.JSONFlags(bits), int64(depth%16), lim)
		if err == nil && (len(out) > lim.MaxOutputBytes || !json.Valid([]byte(out)) || !utf8.ValidString(out)) {
			t.Fatalf("invalid JSON result within budget %d: %q", lim.MaxOutputBytes, out)
		}
		_, _ = php.JSONDecodeWith(input, false, int64(depth%16), php.JSONFlags(bits))
	})
}

func FuzzStrtotime(f *testing.F) {
	for _, s := range []string{"next Monday +2 hours", "2000-02-29T13:14:15+05:30", "2024-03-10 02:30:00", "@-1.25", "last day of February", "\xff\x00", strings.Repeat("9", 64)} {
		f.Add(s)
	}
	now := carbon.FromTime(time.Date(2024, 3, 9, 12, 0, 0, 0, time.UTC))
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) <= 8192 {
			_, _ = carbon.Strtotime(input, "America/New_York", now)
		}
	})
}

func FuzzNumberParse(f *testing.F) {
	for _, s := range []string{"1,234.50", "1\u202f234,5", "١٬٢٣٤٫٥", "-0", "INF", "1e9999", "9223372036854775808", "\xff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, input string) {
		if len(input) <= 8192 {
			_, _ = number.ParseInt(input)
			_, _ = number.ParseFloat(input)
		}
	})
}

func FuzzJSFrom(f *testing.F) {
	for _, s := range []string{"</script><script>", "'\"&<>\\", "\u2028\u2029", "\xf0\x9f\xff", "🦋", ""} {
		f.Add(s, false)
		f.Add(s, true)
	}
	f.Fuzz(func(t *testing.T, input string, collection bool) {
		if len(input) > 8192 {
			return
		}
		var value any = input
		if collection {
			value = map[string][]byte{input: []byte(input)}
		}
		out, err := js.From(value, php.JSONNone, 512)
		if err == nil && strings.ContainsAny(out, "<>&\u2028\u2029") {
			t.Fatalf("unescaped HTML-sensitive character or JS line terminator: %q", out)
		}
	})
}
