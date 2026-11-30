package status

import (
	"sync"
	"testing"
	"time"
)

func TestHeartbeats(t *testing.T) {
	s := New(nil, nil, Deps{})
	for i, got := range s.Beats(testTime) {
		if got.Component != beatComponents[i].name || !got.At.IsZero() || got.State != BeatUnknown {
			t.Fatalf("unobserved heartbeat = %+v", got)
		}
	}
	s.Beat(Beat{Component: ComponentAPI, At: testTime, Interval: APIInterval, OK: true})
	if got := s.Beats(testTime)[0].State; got != BeatFresh {
		t.Fatalf("successful api heartbeat = %s", got)
	}

	var workers sync.WaitGroup
	for range 10 {
		workers.Go(func() {
			s.Beat(Beat{Component: ComponentSweeper, At: testTime, Interval: SweeperInterval})
			s.Beat(Beat{Component: "unregistered", At: testTime})
			_ = s.Beats(testTime)
		})
	}
	workers.Wait()

	boundary := testTime.Add(3 * SweeperInterval)
	if got := s.Beats(boundary)[1].State; got != BeatFailing {
		t.Fatalf("sweeper heartbeat at boundary = %s", got)
	}
	if got := s.Beats(boundary.Add(time.Millisecond))[1].State; got != BeatStale {
		t.Fatalf("sweeper heartbeat after boundary = %s", got)
	}
	if len(s.beats) != 2 || len(s.pending) != 1 || s.pending["beats.sweeper.failures"] != 10 {
		t.Fatal("unexpected components or failure counts")
	}
}
