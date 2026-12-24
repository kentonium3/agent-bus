//go:build contractclock

package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"go.etcd.io/bbolt"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/contracttest/fixture"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const catchUpToken = "example-catch-up-token-0123456789"

var catchUpBearers = []string{"example-catch-up-lead", "example-catch-up-worker"}

// catchUpController is api.Run with the harness's configuration, over TLS.
type catchUpController struct {
	t       *testing.T
	root    string
	wire    clockwire.Wire
	client  *http.Client
	cancel  context.CancelFunc
	done    chan error
	log     string
	address string
}

func startCatchUpController(t *testing.T, root string, at time.Time, edit func(*api.Config)) *catchUpController {
	t.Helper()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	c := &catchUpController{t: t, root: root, wire: clockwire.Wire(filepath.Join(t.TempDir(), "clock")), done: make(chan error, 1)}
	must(platform.CreateOwnerOnlyDir(string(c.wire)))
	must(c.wire.Mark(clockwire.Time, at))
	must(platform.WriteAtomic(filepath.Join(string(c.wire), clockwire.CatchUpKeyFile), []byte(catchUpToken), 0600))
	t.Setenv(clockwire.Env, string(c.wire))
	t.Setenv(clockwire.ElapsedEnv, "")
	configure, _, _ := clockwire.Candidate(nil, nil)
	config := configure(root)
	if edit != nil {
		edit(&config)
	}
	listener, err := net.Listen("tcp", "localhost:0")
	must(err)
	config.Listen = listener.Addr().String()
	must(listener.Close())
	c.address = config.Listen
	trust, err := platform.ReadFile(filepath.Join(root, "server.crt"))
	must(err)
	transport, err := fixture.HostedTransport(trust)
	must(err)
	transport.DisableKeepAlives = true
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, config.Listen)
	}
	c.client = &http.Client{Transport: transport}

	// The controller logs to the standard error it finds when it starts.
	logs, err := os.Create(filepath.Join(t.TempDir(), "service.log"))
	must(err)
	c.log = logs.Name()
	stderr := os.Stderr
	os.Stderr = logs
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		c.done <- api.Run(ctx, config)
	}()
	t.Cleanup(func() {
		cancel()
		<-exited
		os.Stderr = stderr
		_ = logs.Close()
	})
	ready, stop := context.WithTimeout(t.Context(), 20*time.Second)
	defer stop()
	go func() {
		select {
		case <-exited:
			stop()
		case <-ready.Done():
		}
	}()
	if _, err := c.wire.Wait(ready, clockwire.Controller, at); err != nil {
		select {
		case err = <-c.done:
		default:
		}
		t.Fatalf("controller did not start: %v", err)
	}
	return c
}

func (c *catchUpController) send(ctx context.Context, step model.HTTPStep, query, bearer string) (match.HTTPResponse, error) {
	if bearer != "" {
		step.Auth, _ = json.Marshal(map[string]string{"literal": bearer})
	}
	return fixture.SendHTTP(ctx, c.client, "https://bus.example.test", &step, query, false, nil, "")
}

func (c *catchUpController) batch(ctx context.Context, plan clockwire.CatchUpPlan) (int, clockwire.CatchUpAnswer, error) {
	raw, _ := json.Marshal(plan)
	resp, err := c.send(ctx, model.HTTPStep{Method: http.MethodPost, Path: clockwire.CatchUpRoute, Body: raw,
		Headers: map[string]string{clockwire.CatchUpHeader: catchUpToken}}, "", "")
	var answer clockwire.CatchUpAnswer
	if err == nil {
		err = json.Unmarshal(resp.Body, &answer)
	}
	return resp.Status, answer, err
}

// single sends the plan as the harness does today: move the clock file, then
// one request after the other over the network.
func (c *catchUpController) single(plan clockwire.CatchUpPlan) (results []clockwire.CatchUpResult) {
	c.t.Helper()
	send := func(step model.HTTPStep, query, bearer string) {
		c.t.Helper()
		resp, err := c.send(c.t.Context(), step, query, bearer)
		if err != nil {
			c.t.Fatal(err)
		}
		results = append(results, clockwire.CatchUpResult{Status: resp.Status})
	}
	for _, beat := range plan.Beats {
		c.move(time.Unix(0, beat.At))
		bearer := plan.Bearers[beat.Actor]
		if beat.Refresh {
			send(model.HTTPStep{Method: http.MethodPost, Path: "/v1/session/refresh", IdempotencyKey: &beat.Key,
				Body: json.RawMessage(`{"schema_version":1}`)}, "", bearer)
		}
		if beat.Read {
			send(model.HTTPStep{Method: http.MethodGet, Path: "/v1/message/read"}, "wait_seconds=0", bearer)
		}
	}
	return results
}

func (c *catchUpController) move(at time.Time) {
	c.t.Helper()
	if err := c.wire.Mark(clockwire.Time, at); err != nil {
		c.t.Fatal(err)
	}
}

// stop waits for the controller's own end and returns its log, without the
// real duration of each request.
func (c *catchUpController) stop() (lines []map[string]any) {
	c.t.Helper()
	c.cancel()
	select {
	case err := <-c.done:
		if err != nil {
			c.t.Fatalf("controller: %v", err)
		}
	case <-time.After(40 * time.Second):
		c.t.Fatal("the controller did not stop")
	}
	raw, err := os.ReadFile(c.log)
	if err != nil {
		c.t.Fatal(err)
	}
	for line := range bytes.Lines(raw) {
		var entry map[string]any
		if err := json.Unmarshal(line, &entry); err != nil {
			c.t.Fatalf("log line %q: %v", line, err)
		}
		delete(entry, "duration_ms")
		lines = append(lines, entry)
	}
	return lines
}

// records returns every key and value of the stopped store, and the counts of
// the carry file, whose batch ID is random.
func (c *catchUpController) records() map[string]string {
	c.t.Helper()
	records := storeRecords(c.t, c.root)
	raw, err := platform.ReadFile(filepath.Join(c.root, "counters.carry.json"))
	var carry struct{ Counts map[string]uint64 }
	if err != nil || json.Unmarshal(raw, &carry) != nil || len(carry.Counts) == 0 {
		c.t.Fatalf("no saved counters: %v", err)
	}
	for name, count := range carry.Counts {
		records["carry/"+name] = fmt.Sprint(count)
	}
	return records
}

func storeRecords(t *testing.T, root string) map[string]string {
	t.Helper()
	records := make(map[string]string)
	db, err := bbolt.Open(filepath.Join(root, "store.db"), 0600, &bbolt.Options{ReadOnly: true, Timeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var walk func(path string, bucket *bbolt.Bucket) error
	walk = func(path string, bucket *bbolt.Bucket) error {
		return bucket.ForEach(func(key, value []byte) error {
			name := fmt.Sprintf("%s/%q", path, key)
			if value == nil {
				return walk(name, bucket.Bucket(key))
			}
			records[name] = string(value)
			return nil
		})
	}
	if err := db.View(func(tx *bbolt.Tx) error {
		return tx.ForEach(func(name []byte, bucket *bbolt.Bucket) error { return walk(string(name), bucket) })
	}); err != nil {
		t.Fatal(err)
	}
	return records
}

// operations counts the logged requests by operation and code.
func operations(lines []map[string]any) map[string]int {
	counts := make(map[string]int)
	for _, line := range lines {
		if line["event"] == "request" {
			counts[fmt.Sprintf("%v %v", line["operation"], line["code"])]++
		}
	}
	return counts
}

func receipts(records map[string]string) (count int) {
	for name := range records {
		if strings.HasPrefix(name, `storage/"retry_keys"/`) {
			count++
		}
	}
	return count
}

func copyRoot(t *testing.T, from string) string {
	t.Helper()
	// Beside the original, whose path is free of symlinks. Its endpoint file
	// goes on naming the original certificate.
	to := from + "-copy"
	if err := platform.CreateOwnerOnlyDir(to); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(from)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := platform.ReadFile(filepath.Join(from, entry.Name()))
		if err == nil {
			err = platform.WriteAtomic(filepath.Join(to, entry.Name()), raw, 0600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return to
}

// catchUpPlan has a renewing and reading session and one that only renews,
// every ten seconds.
func catchUpPlan(start time.Time, rounds int) clockwire.CatchUpPlan {
	plan := clockwire.CatchUpPlan{Bearers: catchUpBearers}
	for round := range rounds {
		at := start.Add(time.Duration(round+1) * 10 * time.Second).UnixNano()
		for actor := range catchUpBearers {
			plan.Beats = append(plan.Beats, clockwire.CatchUpBeat{At: at, Actor: actor, Refresh: true, Read: actor == 0,
				Key: fmt.Sprintf("example-beat-%d-%d", actor, round)})
		}
	}
	return plan
}

// Rules 4 and 7: 1,000 beats in one request leave the same records, counters
// and log lines as the same beats sent one by one. A third session that never
// beats lapses in both.
func TestCatchUpEqualsSingleRequests(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	plan := catchUpPlan(start, 500)
	last := time.Unix(0, plan.Beats[len(plan.Beats)-1].At).UTC()
	first := api.SeedCatchUpRoot(t, start, append(catchUpBearers[:2:2], "example-catch-up-silent")...)
	type outcome struct {
		results []clockwire.CatchUpResult
		status  map[string]any
		log     []map[string]any
		records map[string]string
		flushes int
	}
	run := func(t *testing.T, root string, batch bool) (out outcome) {
		c := startCatchUpController(t, root, start, func(cfg *api.Config) {
			wrap := cfg.CatchUp
			cfg.CatchUp = func(next http.Handler, deferSync func(func() error) error) http.Handler {
				return wrap(next, func(run func() error) error { out.flushes++; return deferSync(run) })
			}
		})
		began := time.Now()
		if batch {
			status, answer, err := c.batch(t.Context(), plan)
			if err != nil || status != http.StatusOK || answer.Error != "" {
				t.Fatalf("status %d, error %q, %v", status, answer.Error, err)
			}
			out.results = answer.Results
			c.move(last)
		} else {
			out.results = c.single(plan)
		}
		t.Logf("%d beats, %d requests: %s, %s per beat", len(plan.Beats), len(out.results), time.Since(began), time.Since(began)/time.Duration(len(plan.Beats)))
		if err := c.wire.Mark(clockwire.Sweep, last); err != nil {
			t.Fatal(err)
		}
		if _, err := c.wire.Wait(t.Context(), clockwire.Swept, last); err != nil {
			t.Fatal(err)
		}
		resp, err := c.send(t.Context(), model.HTTPStep{Method: http.MethodGet, Path: "/v1/controller/status"}, "", api.CatchUpOperator)
		var envelope struct{ Data map[string]any }
		if err != nil || resp.Status != http.StatusOK || json.Unmarshal(resp.Body, &envelope) != nil {
			t.Fatalf("controller status: %d, %v", resp.Status, err)
		}
		out.status = envelope.Data
		out.log = c.stop()
		out.records = c.records()
		return out
	}
	var single, batch outcome
	second := copyRoot(t, first)
	t.Run("single requests", func(t *testing.T) { single = run(t, first, false) })
	t.Run("batch", func(t *testing.T) { batch = run(t, second, true) })
	if t.Failed() {
		return
	}
	if single.flushes != 0 || batch.flushes != 1 {
		t.Errorf("delayed flushes: %d and %d, want 0 and 1", single.flushes, batch.flushes)
	}
	if want := len(plan.Beats) * 3 / 2; len(single.results) != want || !reflect.DeepEqual(single.results, batch.results) {
		t.Errorf("%d and %d results, want %d equal ones", len(single.results), len(batch.results), want)
	}
	for i, result := range single.results {
		if result.Status != http.StatusOK {
			t.Fatalf("control: single request %d got status %d", i, result.Status)
		}
	}
	if got := operations(single.log); got["session.refresh ok"] != 1000 || got["message.read ok"] != 500 {
		t.Errorf("control: logged requests = %v", got)
	}
	if len(single.log) != len(batch.log) {
		t.Errorf("%d and %d log lines: %v and %v", len(single.log), len(batch.log), operations(single.log), operations(batch.log))
	} else {
		for i := range single.log {
			if !reflect.DeepEqual(single.log[i], batch.log[i]) {
				t.Fatalf("log line %d: %v and %v", i, single.log[i], batch.log[i])
			}
		}
	}
	for name := range single.records {
		if batch.records[name] != single.records[name] {
			t.Errorf("record %s:\nsingle %s\nbatch  %s", name, single.records[name], batch.records[name])
		}
	}
	if len(single.records) != len(batch.records) {
		t.Errorf("%d and %d records", len(single.records), len(batch.records))
	}
	for _, status := range []map[string]any{single.status, batch.status} {
		delete(status["admin_settings"].(map[string]any), "path")  // two roots
		delete(status["store"].(map[string]any), "last_reopen_ms") // real time
		// The clean-up pass runs 5 s of real time after the start, so it meets
		// another simulated time in each run. What it deleted must be equal.
		for _, component := range status["components"].([]any) {
			delete(component.(map[string]any), "at")
			delete(component.(map[string]any), "state")
		}
		for _, rule := range status["retention"].([]any) {
			delete(rule.(map[string]any), "last_run")
		}
	}
	for key := range single.status {
		if !reflect.DeepEqual(single.status[key], batch.status[key]) {
			t.Errorf("controller status %s:\nsingle %v\nbatch  %v", key, single.status[key], batch.status[key])
		}
	}
}

// Rules 4, 6 and 7 on a real controller: each fault ends the plan at its
// request, the store is flushed, the harness gets a failure, and nothing later
// runs. The controller then stops cleanly.
func TestCatchUpFaultsOnARealController(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	seeded := api.SeedCatchUpRoot(t, start, catchUpBearers...)
	seededReceipts := receipts(storeRecords(t, seeded))
	oversized := make([]byte, 16<<20+1)
	before := map[string]int{"session.refresh ok": 2, "message.read ok": 1}
	unanswered := maps.Clone(before)
	unanswered["session.refresh internal_error"] = 1
	for i, tc := range []struct {
		name    string
		fail    func(c *catchUpController, next http.Handler, w http.ResponseWriter, r *http.Request, hangUp func())
		flush   error
		logged  map[string]int
		results int
		failure string // of the last result
		gone    bool   // the client gets no answer
	}{
		{name: "500 followed by a write", logged: before, results: 4, failure: "status 500 or higher",
			fail: func(_ *catchUpController, _ http.Handler, w http.ResponseWriter, _ *http.Request, _ func()) {
				w.WriteHeader(http.StatusInternalServerError)
			}},
		{name: "answer over 16 MiB", logged: before, results: 4, failure: "answer over 16 MiB",
			fail: func(_ *catchUpController, _ http.Handler, w http.ResponseWriter, _ *http.Request, _ func()) {
				_, _ = w.Write(oversized)
			}},
		{name: "stop request", logged: unanswered, results: 4, failure: "cancelled",
			fail: func(c *catchUpController, next http.Handler, w http.ResponseWriter, r *http.Request, _ func()) {
				raw, err := platform.ReadFile(filepath.Join(c.root, "controller.run"))
				var run struct {
					ID string `json:"run_id"`
				}
				if err == nil {
					err = json.Unmarshal(raw, &run)
				}
				if err == nil {
					err = platform.WriteAtomicStrict(filepath.Join(c.root, "controller.stop"), []byte(`{"run_id":"`+run.ID+`"}`), 0600)
				}
				if err != nil {
					t.Error(err)
					return
				}
				<-r.Context().Done()
				next.ServeHTTP(w, r)
			}},
		{name: "client gone", logged: unanswered, gone: true,
			fail: func(_ *catchUpController, next http.Handler, w http.ResponseWriter, r *http.Request, hangUp func()) {
				hangUp()
				<-r.Context().Done()
				next.ServeHTTP(w, r)
			}},
		{name: "failed flush", logged: map[string]int{"session.refresh ok": 6, "message.read ok": 3}, results: 9,
			flush: errors.New("example flush failure")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := copyRoot(t, seeded)
			t.Cleanup(func() { _ = os.Rename(root, fmt.Sprintf("%s-%d", root, i)) })
			ctx, hangUp := context.WithTimeout(t.Context(), 20*time.Second)
			defer hangUp()
			var c *catchUpController
			calls, flushes, ended := 0, 0, make(chan struct{})
			started := make(chan struct{})
			c = startCatchUpController(t, root, start, func(cfg *api.Config) {
				wrap := cfg.CatchUp
				cfg.CatchUp = func(next http.Handler, deferSync func(func() error) error) http.Handler {
					faulty := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						calls++
						if calls == 4 && tc.fail != nil {
							<-started
							tc.fail(c, next, w, r, hangUp)
							return
						}
						next.ServeHTTP(w, r)
					})
					route := wrap(faulty, func(run func() error) error {
						err := errors.Join(deferSync(run), tc.flush)
						flushes++
						return err
					})
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.URL.Path == clockwire.CatchUpRoute {
							defer close(ended)
						}
						route.ServeHTTP(w, r)
					})
				}
			})
			close(started)
			status, answer, err := c.batch(ctx, catchUpPlan(start, 3))
			if tc.gone != (err != nil) {
				t.Fatalf("answer %d, %v", status, err)
			}
			if !tc.gone {
				if status != http.StatusInternalServerError || answer.Error == "" || len(answer.Results) != tc.results {
					t.Fatalf("status %d, %+v", status, answer)
				}
				if got := answer.Results[len(answer.Results)-1].Failure; got != tc.failure {
					t.Errorf("last failure = %q, want %q", got, tc.failure)
				}
			}
			select {
			case <-ended:
			case <-time.After(20 * time.Second):
				t.Fatal("the plan did not end")
			}
			lines := c.stop()
			if got := operations(lines); !maps.Equal(got, tc.logged) {
				t.Errorf("logged requests = %v, want %v", got, tc.logged)
			}
			if flushes != 1 {
				t.Errorf("flushes = %d, want 1", flushes)
			}
			if end := lines[len(lines)-1]["event"]; end != "shutdown" {
				t.Errorf("last log line = %v", end)
			}
			// The beats before the failure are in the store, no later one is.
			if got, want := receipts(storeRecords(t, root)), seededReceipts+tc.logged["session.refresh ok"]; got != want {
				t.Errorf("stored receipts = %d, want %d", got, want)
			}
		})
	}
}

// Rule 1 on a real controller: without the token the route answers as any
// unknown path does.
func TestCatchUpRouteIsHiddenWithoutTheToken(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := startCatchUpController(t, api.SeedCatchUpRoot(t, start, catchUpBearers...), start, nil)
	raw, _ := json.Marshal(catchUpPlan(start, 1))
	post := func(path string, headers map[string]string) match.HTTPResponse {
		resp, err := c.send(t.Context(), model.HTTPStep{Method: http.MethodPost, Path: path, Body: raw, Headers: headers}, "", "")
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	unknown := post("/_contract/unknown", nil)
	for _, headers := range []map[string]string{nil, {clockwire.CatchUpHeader: "wrong-" + catchUpToken}} {
		if got := post(clockwire.CatchUpRoute, headers); got.Status != http.StatusNotFound || !bytes.Equal(got.Body, unknown.Body) {
			t.Errorf("status %d, body %s, want %s", got.Status, got.Body, unknown.Body)
		}
	}
	// The server still has the controller's logger for its own errors (rule 7).
	conn, err := net.Dial("tcp", c.address)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = conn.Write([]byte("this is no TLS handshake"))
	_, _ = io.Copy(io.Discard, conn)
	lines := c.stop()
	if got := operations(lines); !maps.Equal(got, map[string]int{"http.unresolved not_found": 3}) {
		t.Errorf("logged requests = %v", got)
	}
	if !slices.ContainsFunc(lines, func(line map[string]any) bool { return line["event"] == "transport_error" }) {
		t.Error("a broken handshake is not in the log")
	}
}
