package conftest

import "testing"

func TestSameAsChecksExactExceptionMessage(t *testing.T) {
	want := List([]V{Err("ValueError", "Bad argument.")})
	for _, tc := range []struct {
		actual V
		equal  bool
	}{
		{Err("ValueError", "Bad argument."), true},
		{Err("ValueError", "bad argument."), false},
		{Err("ValueError", "Bad argument"), false},
		{Err("ValueError", ""), false},
		{Err("TypeError", "Bad argument."), false},
	} {
		if got := want.SameAs(List([]V{tc.actual})); got != tc.equal {
			t.Errorf("%s versus %s: got %t, want %t", want.Show(), tc.actual.Show(), got, tc.equal)
		}
	}
}
