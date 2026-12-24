//go:build contractclock

package clockwire

import (
	"context"
	"crypto/subtle"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

// processClock is the only clock of a tagged controller: the later of the
// clock file and the last beat. It never goes back, also not between the
// answer to a plan and the harness's move of the file.
type processClock struct {
	Wire
	last atomic.Int64  // Unix nanoseconds of the last beat, 0 before the first
	turn chan struct{} // holds one item while a sweep or a plan runs
}

func newProcessClock(wire Wire) *processClock {
	return &processClock{Wire: wire, turn: make(chan struct{}, 1)}
}

func (c *processClock) Now() time.Time { return c.notBeforeBeat(c.Wire.Now()) }

func (c *processClock) notBeforeBeat(at time.Time) time.Time {
	if last := c.last.Load(); last > at.UnixNano() {
		return time.Unix(0, last).UTC()
	}
	return at
}

// take waits for a running sweep or plan to end. The caller must call release.
func (c *processClock) take(ctx context.Context) (release func(), err error) {
	select {
	case c.turn <- struct{}{}:
		return func() { <-c.turn }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// waitUntil returns when the process clock has reached a time. It treats a
// failed read of the clock file as Wire.Wait does.
func (c *processClock) waitUntil(ctx context.Context, at time.Time) error {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		file, err := c.Read(Time)
		if err == nil && !c.notBeforeBeat(file).Before(at) {
			return nil
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// Limits of one inner request. The harness has the same ones for a request
// over the network.
const (
	innerLimit = 30 * time.Second
	innerBody  = 16 << 20
)

// catchUpRoute replays a CatchUpPlan through the controller's own handler.
type catchUpRoute struct {
	clock     *processClock
	next      http.Handler
	deferSync func(run func() error) error
	limit     time.Duration
	busy      sync.Mutex
}

func newCatchUpRoute(clock *processClock, next http.Handler, deferSync func(func() error) error) *catchUpRoute {
	return &catchUpRoute{clock: clock, next: next, deferSync: deferSync, limit: innerLimit}
}

// catchUpPath keeps the route's text in the program: for a comparison with the
// constant, arm64 has only numbers, and the isolation check searches the text.
var catchUpPath = CatchUpRoute

func (c *catchUpRoute) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != catchUpPath || r.Method != http.MethodPost || !c.tokenMatches(r.Header.Values(CatchUpHeader)) {
		c.next.ServeHTTP(w, r)
		return
	}
	// Read to the end before anything else: the server then lifts its read
	// timeout and notices a client that goes away.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, CatchUpMaxBody))
	if err != nil {
		answerCatchUp(w, http.StatusBadRequest, nil, fmt.Errorf("cannot read a plan of at most %d bytes", CatchUpMaxBody))
		return
	}
	if !c.busy.TryLock() {
		answerCatchUp(w, http.StatusConflict, nil, errors.New("another plan is running"))
		return
	}
	defer c.busy.Unlock()
	release, err := c.clock.take(r.Context())
	if err != nil {
		answerCatchUp(w, http.StatusInternalServerError, nil, errors.New("cancelled before the first beat"))
		return
	}
	defer release()
	plan, err := parseCatchUp(body, c.clock.Now())
	if err != nil {
		answerCatchUp(w, http.StatusBadRequest, nil, err)
		return
	}
	var results []CatchUpResult
	// A panic passes through: the flush has run by then, and the server logs
	// it and ends the connection, as for any other request.
	err = c.deferSync(func() (err error) {
		results, err = c.replay(r, plan)
		return err
	})
	status := http.StatusOK
	if err != nil {
		status = http.StatusInternalServerError
	}
	answerCatchUp(w, status, results, err)
}

func answerCatchUp(w http.ResponseWriter, status int, results []CatchUpResult, err error) {
	answer := CatchUpAnswer{Results: results}
	if err != nil {
		answer.Error = err.Error()
	}
	raw, _ := jsonv2.Marshal(answer)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

// tokenMatches compares the sent token with the one in the owner-only directory.
func (c *catchUpRoute) tokenMatches(sent []string) bool {
	token, err := platform.ReadOwnerFile(filepath.Join(string(c.clock.Wire), CatchUpKeyFile))
	return err == nil && len(token) >= CatchUpTokenSize && len(sent) == 1 &&
		subtle.ConstantTimeCompare(token, []byte(sent[0])) == 1
}

// parseCatchUp checks the whole plan against the process clock. Its errors
// name the beat, never a credential.
func parseCatchUp(body []byte, now time.Time) (plan CatchUpPlan, err error) {
	if err := jsonv2.Unmarshal(body, &plan, jsonv2.RejectUnknownMembers(true)); err != nil {
		return plan, errors.New("the body is not a plan")
	}
	if n := len(plan.Beats); n == 0 || n > CatchUpMaxBeats {
		return plan, fmt.Errorf("a plan has 1 to %d beats, not %d", CatchUpMaxBeats, n)
	}
	for i, bearer := range plan.Bearers {
		if !headerWord(bearer) {
			return plan, fmt.Errorf("bearer %d cannot be sent", i)
		}
	}
	at := now.UnixNano()
	for i, beat := range plan.Beats {
		switch {
		case beat.At < at:
			return plan, fmt.Errorf("beat %d: its time goes back", i)
		case beat.Actor < 0 || beat.Actor >= len(plan.Bearers):
			return plan, fmt.Errorf("beat %d: unknown actor", i)
		case beat.Refresh != (beat.Key != ""):
			return plan, fmt.Errorf("beat %d: a retry key belongs to a renewal, and only there", i)
		case beat.Refresh && !headerWord(beat.Key):
			return plan, fmt.Errorf("beat %d: its retry key cannot be sent", i)
		case !beat.Refresh && !beat.Read:
			return plan, fmt.Errorf("beat %d: no request", i)
		}
		at = beat.At
	}
	return plan, nil
}

// headerWord reports visible ASCII, which a header carries unchanged.
func headerWord(value string) bool {
	return value != "" && !strings.ContainsFunc(value, func(r rune) bool { return r <= ' ' || r > '~' })
}

func (c *catchUpRoute) replay(outer *http.Request, plan CatchUpPlan) (results []CatchUpResult, err error) {
	send := func(i int, method, target, body, key string) error {
		if outer.Context().Err() != nil {
			return fmt.Errorf("beat %d: cancelled before %s", i, target)
		}
		result := c.send(outer, method, target, body, plan.Bearers[plan.Beats[i].Actor], key)
		results = append(results, result)
		if result.Failure != "" {
			return fmt.Errorf("beat %d: %s: %s", i, target, result.Failure)
		}
		return nil
	}
	for i, beat := range plan.Beats {
		c.clock.last.Store(beat.At)
		if beat.Refresh {
			if err := send(i, http.MethodPost, "/v1/session/refresh", `{"schema_version":1}`, beat.Key); err != nil {
				return results, err
			}
		}
		if beat.Read {
			if err := send(i, http.MethodGet, "/v1/message/read?wait_seconds=0", "", ""); err != nil {
				return results, err
			}
		}
	}
	return results, nil
}

// send makes one inner request and checks its answer as the harness checks one
// from the network. A handler that ignores its context is waited for: left
// alone it could still write after the flush.
func (c *catchUpRoute) send(outer *http.Request, method, target, body, bearer, key string) CatchUpResult {
	ctx, cancel := context.WithTimeout(outer.Context(), c.limit)
	defer cancel()
	w := &innerWriter{header: make(http.Header)}
	c.next.ServeHTTP(w, innerRequest(ctx, outer, method, target, body, bearer, key))
	result := CatchUpResult{Status: w.status}
	switch {
	case outer.Context().Err() != nil:
		result.Failure = "cancelled"
	case ctx.Err() != nil:
		result.Failure = "timeout"
	case w.status == 0:
		result.Failure = "no answer"
	case w.size > innerBody:
		result.Failure = "answer over 16 MiB"
	case w.status >= http.StatusInternalServerError:
		result.Failure = "status 500 or higher"
	}
	return result
}

// innerRequest is the request the server would build from the one the harness
// sends today. A test compares the two field by field.
func innerRequest(ctx context.Context, outer *http.Request, method, target, body, bearer, key string) *http.Request {
	path, query, _ := strings.Cut(target, "?")
	r := (&http.Request{
		Method: method, URL: &url.URL{Path: path, RawQuery: query}, RequestURI: target,
		Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1, Close: true, Body: http.NoBody,
		Host: outer.Host, RemoteAddr: outer.RemoteAddr, TLS: outer.TLS,
		Header: http.Header{
			"Accept-Encoding": {"gzip"}, "Authorization": {"Bearer " + bearer},
			"Connection": {"close"}, "User-Agent": {"Go-http-client/1.1"},
		},
	}).WithContext(ctx)
	if method == http.MethodPost {
		r.Body, r.ContentLength = io.NopCloser(strings.NewReader(body)), int64(len(body))
		r.Header["Content-Length"] = []string{strconv.Itoa(len(body))}
		r.Header["Content-Type"] = []string{"application/json"}
		r.Header["Idempotency-Key"] = []string{key}
	}
	return r
}

// innerWriter keeps what is checked: the first status, if any, and the size.
type innerWriter struct {
	header       http.Header
	status, size int
}

func (w *innerWriter) Header() http.Header { return w.header }

func (w *innerWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

func (w *innerWriter) Write(p []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	w.size += len(p)
	return len(p), nil
}
