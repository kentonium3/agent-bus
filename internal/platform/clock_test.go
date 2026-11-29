package platform

import (
	"testing"
	"time"
)

func TestSystemClock(t *testing.T) {
	var clock Clock = SystemClock{}
	before := time.Now()
	got := clock.Now()
	after := time.Now()
	if got.Before(before) || got.After(after) {
		t.Fatalf("clock returned %v outside [%v, %v]", got, before, after)
	}
}
