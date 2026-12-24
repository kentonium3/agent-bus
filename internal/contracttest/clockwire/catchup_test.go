//go:build contractclock

package clockwire

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/fixture"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	catchToken = "example-catch-up-token-0123456789"
	catchHost  = "bus.example.test:8443"
	refreshURI = "/v1/session/refresh"
	readURI    = "/v1/message/read?wait_seconds=0"
)

// catchFixture is the route before a recorded ordinary handler.
type catchFixture struct {
	t     *testing.T
	wire  Wire
	start time.Time
	clock *processClock
	route *catchUpRoute

	mu       sync.Mutex
	calls    []string    // request targets the ordinary handler got, in order
	times    []time.Time // the process clock at each
	flushes  int
	flushErr error
	serve    func(call int, w http.ResponseWriter, r *http.Request)
}

func newCatchFixture(t *testing.T) *catchFixture {
	t.Helper()
	wire, start := testWire(t)
	if err := platform.WriteAtomic(filepath.Join(string(wire), CatchUpKeyFile), []byte(catchToken), 0600); err != nil {
		t.Fatal(err)
	}
	f := &catchFixture{t: t, wire: wire, start: start, clock: newProcessClock(wire)}
	f.route = newCatchUpRoute(f.clock, http.HandlerFunc(f.ordinary), f.deferSync)
	return f
}

func (f *catchFixture) ordinary(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	call := len(f.calls)
	f.calls = append(f.calls, r.Method+" "+r.URL.RequestURI())
	f.times = append(f.times, f.clock.Now())
	f.mu.Unlock()
	if f.serve != nil {
		f.serve(call, w, r)
		return
	}
	_, _ = io.WriteString(w, `{}`)
}

func (f *catchFixture) deferSync(run func() error) (err error) {
	defer func() {
		f.flushes++
		err = errors.Join(err, f.flushErr)
	}()
	return run()
}

func (f *catchFixture) at(offset time.Duration) int64 { return f.start.Add(offset).UnixNano() }

// plan has a renewing and reading session and one that only renews.
func (f *catchFixture) plan(beats int) CatchUpPlan {
	plan := CatchUpPlan{Bearers: []string{"example-lead", "example-worker"}}
	for i := range beats {
		plan.Beats = append(plan.Beats, CatchUpBeat{
			At: f.at(time.Duration(i+1) * time.Second), Actor: i % 2, Refresh: true, Read: i%2 == 0,
			Key: "example-key-" + strings.Repeat("k", i%7+1),
		})
	}
	return plan
}

func catchRequest(ctx context.Context, plan any) *http.Request {
	raw, ok := plan.([]byte)
	if !ok {
		raw, _ = json.Marshal(plan)
	}
	r := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://"+catchHost+CatchUpRoute, bytes.NewReader(raw))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(CatchUpHeader, catchToken)
	return r
}

func (f *catchFixture) send(plan any) (int, CatchUpAnswer) {
	f.t.Helper()
	w := httptest.NewRecorder()
	f.route.ServeHTTP(w, catchRequest(f.t.Context(), plan))
	var answer CatchUpAnswer
	if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil {
		f.t.Errorf("answer %d is not JSON: %q", w.Code, w.Body)
	}
	return w.Code, answer
}

// Rules 4 and 7: the plan's order, each beat at its time, one result each.
func TestCatchUpReplaysInOrder(t *testing.T) {
	f := newCatchFixture(t)
	f.serve = func(call int, w http.ResponseWriter, _ *http.Request) {
		if call == 1 {
			w.WriteHeader(http.StatusForbidden) // today's loop goes on after a 4xx
		}
		_, _ = io.WriteString(w, `{}`)
	}
	plan := f.plan(3)
	plan.Beats[1].At = plan.Beats[0].At // overdue beats share a time
	status, answer := f.send(plan)
	want := []string{"POST " + refreshURI, "GET " + readURI, "POST " + refreshURI, "POST " + refreshURI, "GET " + readURI}
	if status != http.StatusOK || answer.Error != "" || !slices.Equal(f.calls, want) {
		t.Fatalf("status %d, error %q, requests %v", status, answer.Error, f.calls)
	}
	first, last := f.start.Add(time.Second), f.start.Add(3*time.Second)
	for i, at := range []time.Time{first, first, first, last, last} {
		if !f.times[i].Equal(at) {
			t.Errorf("request %d ran at %s, want %s", i, f.times[i], at)
		}
	}
	if !slices.Equal(answer.Results, []CatchUpResult{{Status: 200}, {Status: 403}, {Status: 200}, {Status: 200}, {Status: 200}}) {
		t.Errorf("results = %+v", answer.Results)
	}
	if f.flushes != 1 {
		t.Errorf("flushes = %d, want 1", f.flushes)
	}
}

// Rule 5: between the answer and the harness's move of the clock file, no
// reader in the controller sees a time before the last beat.
func TestCatchUpClockNeverGoesBack(t *testing.T) {
	f := newCatchFixture(t)
	if status, answer := f.send(f.plan(4)); status != http.StatusOK {
		t.Fatalf("status %d, %+v", status, answer)
	}
	last := f.start.Add(4 * time.Second)
	if got := f.clock.Now(); !got.Equal(last) {
		t.Fatalf("clock after the answer = %s, want the last beat %s", got, last)
	}
	poll := httptest.NewRequest("GET", "/v1/message/read", nil)
	poll.Header.Set(PollHeader, "poll-1")
	held := contractPollClock(f.clock)(poll)
	if got := held.Now(); !got.Equal(last) {
		t.Errorf("poll clock = %s, want %s", got, last)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if err := <-held.WaitUntil(ctx, last); err != nil {
		t.Errorf("a poll timer due at the last beat did not fire: %v", err)
	}
	swept := make(chan time.Time, 1)
	stop := errors.New("stop")
	go func() {
		_ = contractSweeper(f.clock)(ctx, func(at time.Time) error { swept <- at; return stop })
	}()
	if got := <-swept; !got.Equal(last) {
		t.Errorf("sweep at %s, want %s", got, last)
	}
	target := last.Add(500 * time.Millisecond)
	if err := f.wire.Mark(Time, target); err != nil {
		t.Fatal(err)
	}
	if got := f.clock.Now(); !got.Equal(target) {
		t.Errorf("clock after the move = %s, want the file's %s", got, target)
	}
}

// A sweep asked for at an older time than the last beat runs at the last beat,
// and is still confirmed under the time that was asked for.
func TestCatchUpSweepAfterPlanIsNotOlder(t *testing.T) {
	f := newCatchFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	swept := make(chan time.Time, 2)
	go func() {
		_ = contractSweeper(f.clock)(ctx, func(at time.Time) error { swept <- at; return nil })
	}()
	if _, err := f.wire.Wait(ctx, Controller, f.start); err != nil {
		t.Fatal(err)
	}
	<-swept
	f.send(f.plan(4))
	asked := f.start.Add(time.Second)
	if err := f.wire.Mark(Sweep, asked); err != nil {
		t.Fatal(err)
	}
	if got, want := <-swept, f.start.Add(4*time.Second); !got.Equal(want) {
		t.Errorf("sweep at %s, want %s", got, want)
	}
	if got, err := f.wire.Wait(ctx, Swept, asked); err != nil || !got.Equal(asked) {
		t.Errorf("sweep confirmed for %s, %v, want %s", got, err, asked)
	}
}

// Rule 1: no valid token, no route. The ordinary handler gets the request as
// it came, body included.
func TestCatchUpNeedsTheToken(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(f *catchFixture, r *http.Request)
	}{
		{"no token", func(_ *catchFixture, r *http.Request) { r.Header.Del(CatchUpHeader) }},
		{"wrong token", func(_ *catchFixture, r *http.Request) { r.Header.Set(CatchUpHeader, catchToken[:32]+"x") }},
		{"two tokens", func(_ *catchFixture, r *http.Request) { r.Header.Add(CatchUpHeader, catchToken) }},
		{"other method", func(_ *catchFixture, r *http.Request) { r.Method = http.MethodPut }},
		{"no token file", func(f *catchFixture, _ *http.Request) {
			f.clock.Wire = Wire(f.t.TempDir())
			_ = f.clock.Mark(Time, f.start)
		}},
		{"token file that others can read", func(f *catchFixture, _ *http.Request) {
			if runtime.GOOS == "windows" {
				f.t.Skip("Windows has no mode bits for others")
			}
			if err := os.Chmod(filepath.Join(string(f.wire), CatchUpKeyFile), 0644); err != nil {
				f.t.Fatal(err)
			}
		}},
		{"short token file", func(f *catchFixture, r *http.Request) {
			r.Header.Set(CatchUpHeader, "short")
			if err := platform.WriteAtomic(filepath.Join(string(f.wire), CatchUpKeyFile), []byte("short"), 0600); err != nil {
				f.t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCatchFixture(t)
			var body []byte
			f.serve = func(_ int, w http.ResponseWriter, r *http.Request) {
				body, _ = io.ReadAll(r.Body)
				w.WriteHeader(http.StatusNotFound)
			}
			plan, _ := json.Marshal(f.plan(1))
			r, w := catchRequest(t.Context(), plan), httptest.NewRecorder()
			tc.edit(f, r)
			f.route.ServeHTTP(w, r)
			if w.Code != http.StatusNotFound || !slices.Equal(f.calls, []string{r.Method + " " + CatchUpRoute}) || !bytes.Equal(body, plan) {
				t.Fatalf("status %d, ordinary handler got %v with %d bytes", w.Code, f.calls, len(body))
			}
		})
	}
}

// Without the clock variable the configuration stays as it was: no route.
func TestCatchUpNeedsTheClockVariable(t *testing.T) {
	t.Setenv(Env, "")
	if config, _, _ := Candidate(nil, nil); config != nil {
		t.Fatal("the configuration changed without the clock variable")
	}
	wire, _ := testWire(t)
	t.Setenv(Env, string(wire))
	config, _, _ := Candidate(nil, nil)
	if config("").CatchUp == nil {
		t.Fatal("control: no route with the clock variable")
	}
}

// Rule 3: the whole plan is checked before the first beat.
func TestCatchUpRefusesABadPlan(t *testing.T) {
	for _, tc := range []struct {
		name string
		plan func(f *catchFixture) any
	}{
		{"no JSON", func(*catchFixture) any { return []byte("{") }},
		{"two values", func(f *catchFixture) any { raw, _ := json.Marshal(f.plan(1)); return append(raw, raw...) }},
		{"unknown field", func(f *catchFixture) any {
			raw, _ := json.Marshal(f.plan(1))
			return bytes.Replace(raw, []byte(`"at"`), []byte(`"readiness":"on","at"`), 1)
		}},
		{"over 8 MiB", func(f *catchFixture) any {
			raw, _ := json.Marshal(f.plan(1))
			return append(raw, bytes.Repeat([]byte(" "), CatchUpMaxBody)...)
		}},
		{"no beats", func(f *catchFixture) any { return f.plan(0) }},
		{"too many beats", func(f *catchFixture) any { return f.plan(CatchUpMaxBeats + 1) }},
		{"before the process clock", func(f *catchFixture) any { p := f.plan(3); p.Beats[0].At = f.at(-1); return p }},
		{"time going back", func(f *catchFixture) any { p := f.plan(3); p.Beats[2].At = p.Beats[1].At - 1; return p }},
		{"unknown actor", func(f *catchFixture) any { p := f.plan(3); p.Beats[2].Actor = 2; return p }},
		{"negative actor", func(f *catchFixture) any { p := f.plan(3); p.Beats[2].Actor = -1; return p }},
		{"renewal without a key", func(f *catchFixture) any { p := f.plan(3); p.Beats[2].Key = ""; return p }},
		{"key without a renewal", func(f *catchFixture) any { p := f.plan(3); p.Beats[2].Refresh = false; return p }},
		{"beat without a request", func(f *catchFixture) any { p := f.plan(3); p.Beats[1] = CatchUpBeat{At: p.Beats[1].At}; return p }},
		{"key that is no header value", func(f *catchFixture) any { p := f.plan(3); p.Beats[2].Key = "a\r\nb"; return p }},
		{"bearer that is no header value", func(f *catchFixture) any { p := f.plan(3); p.Bearers[1] = "a b"; return p }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCatchFixture(t)
			status, answer := f.send(tc.plan(f))
			if status != http.StatusBadRequest || answer.Error == "" || strings.Contains(answer.Error, "example-") {
				t.Errorf("status %d, error %q", status, answer.Error)
			}
			if len(f.calls) != 0 || f.flushes != 0 || !f.clock.Now().Equal(f.start) {
				t.Errorf("a refused plan made %d requests and %d flushes, clock %s, want %s", len(f.calls), f.flushes, f.clock.Now(), f.start)
			}
		})
	}
	t.Run("control: the longest plan", func(t *testing.T) {
		f := newCatchFixture(t)
		plan := f.plan(CatchUpMaxBeats)
		if status, answer := f.send(plan); status != http.StatusOK || len(f.calls) != CatchUpMaxBeats*3/2 {
			t.Errorf("status %d, error %q, %d requests", status, answer.Error, len(f.calls))
		}
		plan = f.plan(1)
		if status, _ := f.send(plan); status != http.StatusBadRequest {
			t.Errorf("a plan before the last beat of the former plan: status %d", status)
		}
	})
}

// Rule 2: the body is read to its end first, then one plan runs at a time.
func TestCatchUpTakesOnePlanAtATime(t *testing.T) {
	f := newCatchFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	f.serve = func(call int, w http.ResponseWriter, _ *http.Request) {
		if call == 0 {
			close(entered)
			<-release
		}
		_, _ = io.WriteString(w, `{}`)
	}
	first := make(chan int, 1)
	go func() { status, _ := f.send(f.plan(1)); first <- status }()
	<-entered
	second := catchRequest(t.Context(), f.plan(1))
	w := httptest.NewRecorder()
	f.route.ServeHTTP(w, second)
	if w.Code != http.StatusConflict {
		t.Errorf("second plan: status %d, want 409", w.Code)
	}
	if left, _ := io.ReadAll(second.Body); len(left) != 0 {
		t.Errorf("the refused body has %d unread bytes", len(left))
	}
	close(release)
	if status := <-first; status != http.StatusOK {
		t.Errorf("first plan: status %d", status)
	}
	if len(f.calls) != 2 {
		t.Errorf("requests = %v", f.calls)
	}
	if status, _ := f.send(f.plan(1)); status != http.StatusOK {
		t.Errorf("the next plan: status %d", status)
	}
}

// Rule 4: today's checks of a single request end the plan at that request.
func TestCatchUpStopsAtTheFirstFailure(t *testing.T) {
	big := make([]byte, innerBody)
	for _, tc := range []struct {
		name    string
		fail    func(w http.ResponseWriter, r *http.Request)
		status  int
		failure string
	}{
		{"500", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500); _, _ = w.Write([]byte(`{}`)) }, 500, "status 500 or higher"},
		{"over 16 MiB", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(big); _, _ = w.Write([]byte("x")) }, 200, "answer over 16 MiB"},
		{"no answer", func(http.ResponseWriter, *http.Request) {}, 0, "no answer"},
		{"slow without an answer", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, 0, "timeout"},
		{"slow with a late answer", func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(innerLimit + time.Second)
			_, _ = w.Write([]byte(`{}`))
		}, 200, "timeout"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCatchFixture(t)
			synctest.Test(t, func(t *testing.T) {
				f.t = t
				f.serve = func(call int, w http.ResponseWriter, r *http.Request) {
					if call == 3 { // the renewal of the third beat, which also reads
						tc.fail(w, r)
						return
					}
					_, _ = io.WriteString(w, `{}`)
				}
				ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
				defer cancel()
				w, began := httptest.NewRecorder(), time.Now()
				f.route.ServeHTTP(w, catchRequest(ctx, f.plan(5)))
				var answer CatchUpAnswer
				_ = json.Unmarshal(w.Body.Bytes(), &answer)
				if w.Code != http.StatusInternalServerError || answer.Error == "" {
					t.Errorf("status %d, error %q", w.Code, answer.Error)
				}
				if len(f.calls) != 4 {
					t.Errorf("%d requests ran, want none after the fourth", len(f.calls))
				}
				if n := len(answer.Results); n != 4 || answer.Results[3] != (CatchUpResult{Status: tc.status, Failure: tc.failure}) {
					t.Errorf("results = %+v", answer.Results)
				}
				if took := time.Since(began); tc.failure == "timeout" && (took < innerLimit || tc.status == 0 && took != innerLimit) {
					t.Errorf("gave up after %s, want %s", took, innerLimit)
				}
				if f.flushes != 1 {
					t.Errorf("flushes = %d", f.flushes)
				}
			})
		})
	}
	t.Run("control: just in time and exactly 16 MiB", func(t *testing.T) {
		f := newCatchFixture(t)
		synctest.Test(t, func(t *testing.T) {
			f.t = t
			f.serve = func(_ int, w http.ResponseWriter, _ *http.Request) {
				time.Sleep(innerLimit - time.Nanosecond)
				_, _ = w.Write(big)
			}
			if status, answer := f.send(f.plan(3)); status != http.StatusOK || len(answer.Results) != 5 {
				t.Errorf("status %d, %+v", status, answer)
			}
		})
	})
	if innerBody != fixture.MaxHTTPBody {
		t.Errorf("the inner limit %d differs from the harness's %d", innerBody, fixture.MaxHTTPBody)
	}
}

// Rule 4: a cancel between or in requests ends the plan, also when the
// handler had already answered.
func TestCatchUpStopsAfterCancel(t *testing.T) {
	for _, answered := range []bool{true, false} {
		f := newCatchFixture(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		f.serve = func(call int, w http.ResponseWriter, _ *http.Request) {
			if call == 1 {
				cancel()
				if !answered {
					return
				}
			}
			_, _ = io.WriteString(w, `{}`)
		}
		w := httptest.NewRecorder()
		f.route.ServeHTTP(w, catchRequest(ctx, f.plan(5)))
		if w.Code != http.StatusInternalServerError || len(f.calls) != 2 || f.flushes != 1 {
			t.Errorf("answered %t: status %d after %d requests, %d flushes", answered, w.Code, len(f.calls), f.flushes)
		}
	}
}

// Rule 6: a failed flush is a failure even if every request succeeded, and a
// panic neither skips the flush nor blocks the next plan.
func TestCatchUpFlushFailureAndPanic(t *testing.T) {
	f := newCatchFixture(t)
	f.flushErr = errors.New("example flush failure")
	status, answer := f.send(f.plan(1))
	if status != http.StatusInternalServerError || !strings.Contains(answer.Error, "example flush failure") || len(answer.Results) != 2 {
		t.Errorf("failed flush: status %d, %+v", status, answer)
	}
	f = newCatchFixture(t)
	f.serve = func(call int, w http.ResponseWriter, _ *http.Request) {
		if call == 1 {
			panic("example panic")
		}
		_, _ = io.WriteString(w, `{}`)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic did not reach the server, which ends the connection")
			}
		}()
		f.send(f.plan(3))
	}()
	if f.flushes != 1 || len(f.calls) != 2 {
		t.Errorf("after a panic: %d flushes, %d requests", f.flushes, len(f.calls))
	}
	f.serve = nil
	if status, _ := f.send(f.plan(4)); status != http.StatusOK {
		t.Errorf("the plan after a panic: status %d", status)
	}
}

// Rule 8: a sweep that is due during a plan waits for its end, and a plan
// waits for the end of a running sweep.
func TestCatchUpRunsNoSweepDuringAPlan(t *testing.T) {
	f := newCatchFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	sweeps := make(chan int, 4)
	go func() {
		_ = contractSweeper(f.clock)(ctx, func(time.Time) error {
			f.mu.Lock()
			defer f.mu.Unlock()
			sweeps <- len(f.calls)
			return nil
		})
	}()
	if _, err := f.wire.Wait(ctx, Controller, f.start); err != nil {
		t.Fatal(err)
	}
	<-sweeps
	f.serve = func(call int, w http.ResponseWriter, _ *http.Request) {
		if call == 0 {
			if err := f.wire.Mark(Sweep, f.start.Add(time.Second)); err != nil {
				t.Error(err)
			}
			// Long enough for the sweeper, which looks every 10 ms, to see it.
			select {
			case <-sweeps:
				t.Error("a sweep ran during the plan")
			case <-time.After(200 * time.Millisecond):
			}
		}
		_, _ = io.WriteString(w, `{}`)
	}
	if status, _ := f.send(f.plan(3)); status != http.StatusOK {
		t.Errorf("status %d", status)
	}
	select {
	case after := <-sweeps:
		if after != 5 {
			t.Errorf("the sweep ran after %d requests, want 5", after)
		}
	case <-ctx.Done():
		t.Error("the sweep never ran")
	}
}

// The marker must be there before the harness sees the controller's own.
func TestCatchUpMarkerComesBeforeController(t *testing.T) {
	wire, start := testWire(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	go func() {
		_ = contractSweeper(newProcessClock(wire))(ctx, func(time.Time) error {
			if _, err := wire.Read(CatchUpReady); err == nil {
				t.Error("marker written before the first sweep has ended")
			}
			return nil
		})
	}()
	if _, err := wire.Wait(ctx, Controller, start); err != nil {
		t.Fatal(err)
	}
	if at, err := wire.Read(CatchUpReady); err != nil || !at.Equal(start) {
		t.Fatalf("marker = %s, %v, want %s", at, err, start)
	}
}

// catchServer serves a handler over TLS as the controller does.
func catchServer(t *testing.T, h http.Handler) *http.Client {
	t.Helper()
	server := httptest.NewUnstartedServer(h)
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.TLS = &tls.Config{MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}}
	server.StartTLS()
	t.Cleanup(server.Close)
	transport, err := fixture.HostedTransport(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}))
	if err != nil {
		t.Fatal(err)
	}
	transport.DisableKeepAlives = true // as the harness's client
	transport.TLSClientConfig.ServerName = "example.com"
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	return &http.Client{Transport: transport}
}

func sendCatchUp(ctx context.Context, client *http.Client, plan CatchUpPlan) (int, CatchUpAnswer, error) {
	raw, _ := json.Marshal(plan)
	resp, err := fixture.SendHTTP(ctx, client, "https://"+catchHost, &model.HTTPStep{
		Method: http.MethodPost, Path: CatchUpRoute, Body: raw, Headers: map[string]string{CatchUpHeader: catchToken},
	}, "", false, nil, "")
	var answer CatchUpAnswer
	if err == nil {
		err = json.Unmarshal(resp.Body, &answer)
	}
	return resp.Status, answer, err
}

// Rule 4: the ordinary handler cannot tell an inner request from the one the
// harness sends today with fixture.SendHTTP.
func TestCatchUpInnerRequestEqualsTheRealOne(t *testing.T) {
	type seen struct {
		Method, URL, URI, Proto, Host, Peer string
		Major, Minor                        int
		Header, Trailer                     http.Header
		Length                              int64
		Encoding                            []string
		Close, NoBody, TLS                  bool
		Body                                string
	}
	f := newCatchFixture(t)
	var got []seen
	f.serve = func(_ int, w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		peer, _, _ := net.SplitHostPort(r.RemoteAddr)
		got = append(got, seen{r.Method, r.URL.String(), r.RequestURI, r.Proto, r.Host, peer, r.ProtoMajor, r.ProtoMinor,
			r.Header.Clone(), r.Trailer, r.ContentLength, r.TransferEncoding, r.Close, r.Body == http.NoBody, r.TLS != nil, string(body)})
		if r.Context().Value(http.ServerContextKey) == nil {
			t.Error("the request has no server context")
		}
		_, _ = io.WriteString(w, `{}`)
	}
	client := catchServer(t, f.route)
	const bearer, key = "example-lead", "example-key"
	auth := json.RawMessage(`{"literal":"example-lead"}`)
	for _, real := range []struct {
		step  model.HTTPStep
		query string
	}{
		{model.HTTPStep{Method: http.MethodPost, Path: "/v1/session/refresh", Auth: auth, IdempotencyKey: new(key), Body: json.RawMessage(`{"schema_version":1}`)}, ""},
		{model.HTTPStep{Method: http.MethodGet, Path: "/v1/message/read", Auth: auth}, "wait_seconds=0"},
	} {
		if _, err := fixture.SendHTTP(t.Context(), client, "https://"+catchHost, &real.step, real.query, false, nil, ""); err != nil {
			t.Fatal(err)
		}
	}
	status, answer, err := sendCatchUp(t.Context(), client, CatchUpPlan{Bearers: []string{bearer},
		Beats: []CatchUpBeat{{At: f.at(time.Second), Key: key, Refresh: true, Read: true}}})
	if err != nil || status != http.StatusOK {
		t.Fatalf("status %d, %+v, %v", status, answer, err)
	}
	if len(got) != 4 {
		t.Fatalf("the handler saw %d requests, want 4", len(got))
	}
	for i := range 2 {
		if !reflect.DeepEqual(got[i], got[i+2]) {
			t.Errorf("request over the network: %+v\ninner request:            %+v", got[i], got[i+2])
		}
	}
}

// The four faults over real TLS, as the harness meets them.
func TestCatchUpFaultsOverTLS(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail func(w http.ResponseWriter, r *http.Request, hangUp func())
	}{
		{"slow renewal", func(_ http.ResponseWriter, r *http.Request, _ func()) { <-r.Context().Done() }},
		{"answer over 16 MiB", func(w http.ResponseWriter, _ *http.Request, _ func()) { _, _ = w.Write(make([]byte, innerBody+1)) }},
		{"500", func(w http.ResponseWriter, _ *http.Request, _ func()) { w.WriteHeader(500) }},
		{"client gone", func(_ http.ResponseWriter, r *http.Request, hangUp func()) { hangUp(); <-r.Context().Done() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCatchFixture(t)
			ended := make(chan struct{})
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			f.serve = func(call int, w http.ResponseWriter, r *http.Request) {
				if call == 3 {
					tc.fail(w, r, cancel)
					return
				}
				_, _ = io.WriteString(w, `{}`)
			}
			if tc.name == "slow renewal" {
				f.route.limit = 100 * time.Millisecond
			}
			client := catchServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				defer close(ended)
				f.route.ServeHTTP(w, r)
			}))
			status, answer, err := sendCatchUp(ctx, client, f.plan(5))
			if err == nil && (status != http.StatusInternalServerError || answer.Error == "") {
				t.Errorf("status %d, error %q", status, answer.Error)
			}
			if (err != nil) != (tc.name == "client gone") {
				t.Errorf("transport: %v", err)
			}
			select {
			case <-ended:
			case <-time.After(10 * time.Second):
				t.Fatal("the plan did not end")
			}
			if len(f.calls) != 4 || f.flushes != 1 {
				t.Errorf("%d requests, %d flushes, want 4 and 1", len(f.calls), f.flushes)
			}
		})
	}
}
