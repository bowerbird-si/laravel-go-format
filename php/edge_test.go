package php

import (
	"errors"
	"io"
	"math"
	"testing"

	format "github.com/bowerbird-si/laravel-go-format"
)

func TestJSONDecode(t *testing.T) {
	v, err := JSONDecodeWith(`{"0":4,"02":9223372036854775808,"mixed":[true,"\uD83D\uDC31",null]}`, false, 512, JSONBigIntAsString)
	if err != nil {
		t.Fatal(err)
	}
	if v.Kind() != KindObject {
		t.Fatalf("got kind %v", v.Kind())
	}
	encoded, err := JSONEncode(v, JSONUnescapedUnicode)
	if err != nil || encoded != `{"0":4,"02":"9223372036854775808","mixed":[true,"🐱",null]}` {
		t.Fatalf("%q %v", encoded, err)
	}
	for _, tc := range []struct {
		text  string
		depth int64
		want  string
	}{
		{`[1]`, 1, "Maximum stack depth exceeded"},
		{`"\uD800x"`, 512, "Single unpaired UTF-16 surrogate in unicode escape"},
		{`01`, 512, "Syntax error"},
	} {
		_, e := JSONDecodeWith(tc.text, false, tc.depth, JSONNone)
		if !errors.Is(e, format.ErrJSONException) || e.Error() != tc.want {
			t.Fatalf("%q at depth %d: %v", tc.text, tc.depth, e)
		}
	}
}

func TestPHPArrayOffsets(t *testing.T) {
	a := NewArray()
	a.Insert(StringKey("-5"), "start")
	a.Insert(StringKey("01"), "not normalized")
	a.Insert(IntKey(1), nil)
	k, err := a.Append("next")
	if k != 2 || err != nil {
		t.Fatalf("append got key %d, %v", k, err)
	}
	if v, ok := OffsetGet(a, "1"); !ok || v.Kind() != KindNull {
		t.Fatal("explicit null must be present")
	}
	if v, ok := OffsetGet(a, StringKey("01")); !ok || Echo(v) != "not normalized" {
		t.Fatal("explicit key lookup failed")
	}
	if v := OffsetCoalesce(a, 1, "fallback"); Echo(v) != "fallback" {
		t.Fatal("null coalescing failed")
	}
	if b, ok := OffsetGet("é", 1); !ok || Bin2hex(Strval(b)) != "a9" {
		t.Fatal("PHP string offsets measure bytes")
	}
	if v := OffsetCoalesce("abc", "1x", "fallback"); Echo(v) != "fallback" {
		t.Fatal("coalescing does not accept trailing nonnumeric bytes")
	}
	if v, ok := OffsetGet("abc", "1x"); !ok || Echo(v) != "b" {
		t.Fatal("direct string offset accepts a leading integer")
	}
	a.Insert(IntKey(math.MaxInt64), true)
	if _, err = a.Append(false); !errors.Is(err, format.ErrArrayIndexOverflow) {
		t.Fatalf("append overflow: %v", err)
	}
}

func TestValueAndOutputBudgets(t *testing.T) {
	recursive := map[string]any{}
	recursive["self"] = recursive
	got, e := JSONEncode(recursive, JSONPartialOutputOnError)
	if e != nil || got != `{"self":null}` {
		t.Fatalf("recursive map: %q, %v", got, e)
	}
	if _, e = TryOwnedValue(recursive); !errors.Is(e, format.ErrLimitExceeded) {
		t.Fatalf("recursive copy: %v", e)
	}
	ceiling := Limits{MaxOutputBytes: 5, MaxCollectionItems: 10}
	if _, e = JSONEncodeWithLimits("猫", JSONNone, 512, ceiling); !errors.Is(e, format.ErrLimitExceeded) {
		t.Fatalf("JSON budget: %v", e)
	}
	if _, e = SprintfWithLimits("%1000000000d", ceiling, 1); !errors.Is(e, format.ErrLimitExceeded) {
		t.Fatalf("sprintf budget: %v", e)
	}
	if _, e = MbStrPadWithLimits("x", 5, "猫", PadBoth, ceiling); !errors.Is(e, format.ErrLimitExceeded) {
		t.Fatalf("padding budget: %v", e)
	}
	if _, e = Printf(shortWriter{}, "%d", 1); !errors.Is(e, format.ErrWriteFailed) {
		t.Fatalf("short write: %v", e)
	}
}

type shortWriter struct{}

func (shortWriter) Write([]byte) (int, error) { return 0, nil }

var _ io.Writer = shortWriter{}

func TestPregSplitByteAndUnicodeOffsets(t *testing.T) {
	options := SplitOptions{Flags: PREG_SPLIT_NO_EMPTY | PREG_SPLIT_OFFSET_CAPTURE}
	byteParts, e := PregSplitWith("//", "é", options)
	if e != nil || len(byteParts) != 2 || Bin2hex(byteParts[0].Text) != "c3" || byteParts[1].Offset != 1 {
		t.Fatalf("byte mode: %v, %v", byteParts, e)
	}
	unicodeParts, e := PregSplitWith("//u", "é", options)
	if e != nil || len(unicodeParts) != 1 || string(unicodeParts[0].Text) != "é" || unicodeParts[0].Offset != 0 {
		t.Fatalf("Unicode mode: %v, %v", unicodeParts, e)
	}
	capture, e := PregSplitWith("/(,)/", "a,b", SplitOptions{Flags: PREG_SPLIT_DELIM_CAPTURE | PREG_SPLIT_OFFSET_CAPTURE})
	if e != nil || len(capture) != 3 || string(capture[1].Text) != "," || capture[1].Offset != 1 {
		t.Fatalf("capture: %v, %v", capture, e)
	}
}
