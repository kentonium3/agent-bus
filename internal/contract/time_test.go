package contract

import (
	"testing"
	"time"
)

func TestTime(t *testing.T) {
	tt := time.UnixMilli(1234)
	const wire = "1970-01-01T00:00:01.234Z"
	if got := FormatTime(tt.In(time.FixedZone("offset", 3600))); got != wire {
		t.Fatal(got)
	}
	got, err := ParseTime(wire)
	if err != nil || UnixMS(got) != 1234 {
		t.Fatalf("parse: %v %v", got, err)
	}
	for _, invalid := range []string{"1970-01-01T00:00:01.23Z", "1970-01-01T00:00:01.234+00:00", "1970-01-01T00:00:01,234Z"} {
		if _, err := ParseTime(invalid); err == nil {
			t.Errorf("parsed %s", invalid)
		}
	}
}
