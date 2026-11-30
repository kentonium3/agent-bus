package status

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/messaging"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type statusClock struct{ at time.Time }

func (c *statusClock) Now() time.Time { return c.at }

func TestIdleRetentionPreservesSnapshotBytes(t *testing.T) {
	f := newStatusFixture(t, messaging.Families()...)
	s := New(f.store.Owner("status"), &statusClock{testTime}, Deps{
		Ended: func(*storage.Tx) ([]string, error) { return nil, nil },
	})
	snapshot := func() []byte {
		var out bytes.Buffer
		requireNoStatusError(t, f.store.WithSnapshot(func(_ storage.Meta, _ uint64, write func(io.Writer) error) error {
			return write(&out)
		}))
		return out.Bytes()
	}
	before := snapshot()
	generation := storeGeneration(t, f.store)
	requireNoStatusError(t, s.runRetention(f.store))
	if storeGeneration(t, f.store) != generation || !bytes.Equal(before, snapshot()) {
		t.Fatal("idle retention changed snapshot bytes or generation")
	}
}

func TestMaintainTimingAndIdleGeneration(t *testing.T) {
	f := newStatusFixture(t, messaging.Families()...)
	synctest.Test(t, func(t *testing.T) {
		clock := &statusClock{testTime}
		var readyCalls, endedCalls int
		var readyErr, retentionErr error
		var logs bytes.Buffer
		s := New(f.store.Owner("status"), clock, Deps{
			Root: f.root,
			Ready: func() error {
				readyCalls++
				return readyErr
			},
			Ended: func(*storage.Tx) ([]string, error) {
				endedCalls++
				return nil, retentionErr
			},
			Logger: platform.NewLogger(&logs, clock, platform.Registry{
				Events: []string{"beat_failed"}, Components: []string{ComponentAPI, ComponentMaintenance},
				Codes: []string{"internal_error"},
			}),
		})
		requireNoStatusError(t, f.store.View(s.LoadCounters))
		generation := storeGeneration(t, f.store)
		requireNoStatusError(t, f.store.WithSnapshot(func(meta storage.Meta, _ uint64, write func(io.Writer) error) error {
			if meta.Generation != generation {
				t.Error("snapshot read an unexpected generation")
			}
			return write(io.Discard)
		}))
		s.Count("snapshots.taken", 1)
		s.Count("requests.refused", 2)

		beat := make(chan time.Time)
		first := make(chan time.Time)
		repeat := make(chan time.Time)
		tickers := map[time.Duration]chan time.Time{
			30 * time.Second: beat, 5 * time.Second: first, 600 * time.Second: repeat,
		}
		var periods, stopped []time.Duration
		tick := func(interval time.Duration) (<-chan time.Time, func()) {
			periods = append(periods, interval)
			return tickers[interval], func() { stopped = append(stopped, interval) }
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- s.maintain(ctx, f.store, tick) }()
		synctest.Wait()
		if readyCalls != 1 || endedCalls != 0 || !slices.Equal(periods, []time.Duration{30 * time.Second, 5 * time.Second}) {
			t.Fatal("unexpected startup calls or ticker intervals")
		}
		beats := s.Beats(clock.Now())
		if beats[0].State != BeatFresh || beats[1].State != BeatUnknown || beats[2].State != BeatUnknown {
			t.Fatalf("startup states = %+v", beats)
		}

		advance := func(at time.Duration, ticks chan time.Time) {
			t.Helper()
			clock.at = testTime.Add(at)
			ticks <- clock.Now()
			synctest.Wait()
		}
		checkPass := func(at time.Duration, passes int) {
			t.Helper()
			if endedCalls != len(RetentionRules)*passes {
				t.Fatalf("ended calls = %d after %d passes", endedCalls, passes)
			}
			for _, rule := range RetentionRules {
				view := s.retention[rule.Name]
				if view.LastRun == nil || !view.LastRun.Equal(testTime.Add(at)) {
					t.Errorf("%s LastRun = %v", rule.Name, view.LastRun)
				}
			}
			if got := s.Beats(clock.Now())[2]; !got.At.Equal(clock.Now()) || got.State != BeatFresh {
				t.Errorf("maintenance beat = %+v", got)
			}
		}
		advance(5*time.Second, first)
		checkPass(5*time.Second, 1)
		if !slices.Equal(periods, []time.Duration{30 * time.Second, 5 * time.Second, 600 * time.Second}) ||
			!slices.Equal(stopped, []time.Duration{5 * time.Second}) {
			t.Fatal("retention did not switch to its recurring interval")
		}

		readyErr = errors.New("fixture readiness failure")
		advance(30*time.Second, beat)
		if got := s.Beats(clock.Now())[0]; got.State != BeatFailing || !got.At.Equal(clock.Now()) ||
			readyCalls != 2 || s.pending["beats.api.failures"] != 1 {
			t.Errorf("failed readiness beat = %+v", got)
		}
		if strings.Contains(logs.String(), readyErr.Error()) || !strings.Contains(logs.String(), `"event":"beat_failed"`) {
			t.Error("heartbeat failure log must use registered fields")
		}
		advance(605*time.Second, repeat)
		checkPass(605*time.Second, 2)
		retentionErr = errors.New("fixture retention failure")
		advance(1205*time.Second, repeat)
		if got := s.Beats(clock.Now())[2]; got.State != BeatFailing || !got.At.Equal(clock.Now()) {
			t.Errorf("failed retention beat = %+v", got)
		}
		retentionErr = nil
		advance(1805*time.Second, repeat)
		checkPass(1805*time.Second, 4)

		if storeGeneration(t, f.store) != generation {
			t.Error("snapshot, counts, heartbeats, or empty retention advanced generation")
		}
		checkCounter(t, f.store, s, "snapshots.taken", 0)
		cancel()
		synctest.Wait()
		select {
		case err := <-done:
			requireNoStatusError(t, err)
		default:
			t.Fatal("maintenance did not return after cancellation")
		}
	})
}
