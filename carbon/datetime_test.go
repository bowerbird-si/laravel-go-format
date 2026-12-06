package carbon

import (
	"testing"
	"time"
)

func TestZoneKind(t *testing.T) {
	now := FromTime(time.Unix(0, 0))
	fixed, err := Parse("2024-01-01T00:00:00+00:00", "UTC", now)
	if err != nil {
		t.Fatal(err)
	}
	named, err := fixed.SetTimezone("UTC")
	if err != nil {
		t.Fatal(err)
	}
	if !fixed.Equal(named) {
		t.Fatal("changing the zone should preserve the instant")
	}
	if got := Format(fixed, "e T"); got != "+00:00 GMT+0000" {
		t.Errorf("fixed zero zone = %q", got)
	}
	if got := Format(named, "e T"); got != "UTC UTC" {
		t.Errorf("named UTC zone = %q", got)
	}
}
