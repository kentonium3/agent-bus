package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// The shared fake uses the same scripted response for both renewal methods.
func (f *fakeSessionGate) RenewRead(tx *storage.Tx, id string, now time.Time) (core.SessionView, error) {
	return f.Renew(tx, id, now)
}

type pollNotifier struct {
	mu         sync.Mutex
	generation uint64
	changed    chan struct{}
}

func (n *pollNotifier) Subscribe() (uint64, <-chan struct{}) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.generation, n.changed
}

func (n *pollNotifier) Broadcast() {
	n.mu.Lock()
	defer n.mu.Unlock()
	close(n.changed)
	n.changed = make(chan struct{})
	n.generation++
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case result := <-ch:
		return result
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for request")
		var zero T
		return zero
	}
}

func pollOperation(wait time.Duration, read func() []string) op.Op {
	operation := testOp("message.read", "GET", op.Session)
	operation.Wait = func(*op.Call) time.Duration { return wait }
	operation.Handle = func(*op.Call) (contract.Result, error) {
		return contract.Result{Code: contract.CodeOK, Data: map[string]any{"items": read()}}, nil
	}
	return operation
}

func startPoll(t *testing.T, h http.Handler) <-chan *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	exited := make(chan struct{})
	t.Cleanup(func() {
		cancel()
		receive(t, exited)
	})
	req := request("GET", "/v1/message/read", "", "example-session").WithContext(ctx)
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		defer close(exited)
		done <- respond(h, req)
	}()
	return done
}

type subscribeHook struct {
	requestNotifier
	after func()
}

func (n subscribeHook) Subscribe() (uint64, <-chan struct{}) {
	generation, changed := n.requestNotifier.Subscribe()
	n.after()
	return generation, changed
}

func TestLongPollMatchingCommitRacesSubscription(t *testing.T) {
	var scans atomic.Int32
	operation := pollOperation(10*time.Second, func() []string {
		if scans.Add(1) > 1 {
			return []string{"example-match"}
		}
		return []string{}
	})
	store, app := fixture(t, operation)
	// Force a commit between subscription and the first empty snapshot.
	var once sync.Once
	app.Notifier = subscribeHook{app.Notifier, func() {
		once.Do(func() {
			err := store.Update(func(tx *storage.Tx) error {
				tx.SetNow(time.Now())
				tx.Change(storage.Change{By: "command", Name: "message.send"})
				return writeExample(tx, exampleKey)
			})
			if err != nil {
				t.Error(err)
			}
			app.Notifier.Broadcast()
		})
	}}
	w := receive(t, startPoll(t, testHandler(store, app)))
	if w.Code != 200 || scans.Load() != 2 {
		t.Fatalf("racing commit was missed: HTTP %d after %d reads", w.Code, scans.Load())
	}
}

func TestLongPollUnrelatedTrafficAndLeaseExpiry(t *testing.T) {
	for _, expire := range []bool{false, true} {
		name := "matching write"
		if expire {
			name = "lease expiry"
		}
		t.Run(name, func(t *testing.T) {
			var match, expired atomic.Bool
			var renewals atomic.Int32
			scanned := make(chan struct{}, 8)
			read := pollOperation(10*time.Second, func() []string {
				items := []string{}
				if match.Load() {
					items = append(items, "example-match")
				}
				scanned <- struct{}{}
				return items
			})
			send := testOp("message.send", "POST", op.Operator)
			send.Handle = func(c *op.Call) (contract.Result, error) {
				return contract.Result{Code: contract.CodeOK}, writeExample(c.Tx, exampleKey)
			}
			store, app := fixture(t, read, send)
			gate := app.SessionGate.(*fakeSessionGate)
			gate.RenewFunc = func(*storage.Tx, string, time.Time) (core.SessionView, error) {
				renewals.Add(1)
				return core.SessionView{}, nil
			}
			refusal := contract.Refuse(contract.CodeSessionExpired).WithCommand("agent-bus session join").Committing()
			gate.AuthorizeFunc = func(tx *storage.Tx, _ string, _ time.Time) (core.SessionView, error) {
				if expired.Load() {
					return core.SessionView{}, refusal
				}
				return core.SessionView{}, nil
			}
			h := testHandler(store, app)
			done := startPoll(t, h)
			receive(t, scanned)
			for range 3 {
				app.Notifier.Broadcast()
				receive(t, scanned)
				select {
				case w := <-done:
					t.Fatalf("unrelated write ended poll: HTTP %d", w.Code)
				default:
				}
			}
			if renewals.Load() != 1 {
				t.Fatalf("unrelated traffic caused %d renewals", renewals.Load())
			}
			match.Store(true)
			expired.Store(expire)
			write := make(chan int, 1)
			go func() {
				write <- respond(h, request("POST", "/v1/message/send", "{}", "example-operator")).Code
			}()
			if receive(t, write) != 200 {
				t.Fatal("write could not complete during held read")
			}
			w := receive(t, done)
			if expire {
				assertRefusal(t, w, read.Name, refusal)
				if renewals.Load() != 1 {
					t.Fatal("expired session renewed")
				}
			} else if w.Code != 200 || renewals.Load() != 2 {
				t.Fatalf("successful held read: HTTP %d, renewals %d", w.Code, renewals.Load())
			}
		})
	}
}

func TestLongPollDeadlineWithEmptyResult(t *testing.T) {
	op := pollOperation(2*time.Second, func() []string { return []string{} })
	store, app := fixture(t, op)
	started := time.Now()
	w := receive(t, startPoll(t, testHandler(store, app)))
	if elapsed := time.Since(started); w.Code != 200 || elapsed < 2*time.Second || elapsed > 3*time.Second {
		t.Fatalf("empty poll: HTTP %d after %s", w.Code, elapsed)
	}
}

// Exercises the 46 s poll and following 46 s wait of lx-lead-reads-renew
// with the real authorization and renewal gate. Suppressing only the final
// renewal must leave the next read beyond the 84 s lease.
func TestHeldLeadPollRequiresFinalRenewal(t *testing.T) {
	for _, tc := range []struct {
		name     string
		suppress bool
		want     int
	}{
		{"renew", false, http.StatusOK},
		{"suppress-final", true, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := newWiringFixture(t)
				clock := &adjustableClock{at: f.h.clock.Now()}
				f.h.clock = clock
				body, _ := f.publication(1)
				export := body["export"].(map[string]any)
				expiry := export["expiry"].(core.Expiry)
				expiry.SessionLeaseSeconds = 84
				export["expiry"] = expiry
				var plan struct {
					ProjectDigest string `json:"project_digest"`
					Roles         []struct{ Digest string }
				}
				f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
				body["approved_digest"] = plan.ProjectDigest
				f.ok(f.post("governance/publish", wiringOperator, "held-read-publish", body), 200, nil)
				f.digest = plan.Roles[0].Digest
				const bearer = "example-held-session"
				f.mint(f.join(bearer, "example-held-workspace"), bearer)
				members := f.h.app.Membership
				scanned := false
				f.h.app.SessionGate = &fakeSessionGate{SessionGate: members,
					RenewFunc: func(tx *storage.Tx, id string, now time.Time) (core.SessionView, error) {
						if tc.suppress && scanned {
							return core.SessionView{}, nil
						}
						return members.RenewRead(tx, id, now)
					},
				}
				f.h.afterPollScan = func(*http.Request) error {
					scanned = true
					time.Sleep(46 * time.Second)
					clock.at = clock.at.Add(46 * time.Second)
					return nil
				}
				clock.at = clock.at.Add(46 * time.Second)
				started := time.Now()
				f.ok(respond(f.h, request("GET", "/v1/message/read?wait_seconds=46", "", bearer)), 200, nil)
				if !scanned || time.Since(started) < 46*time.Second {
					t.Fatal("expected the first scan and the full wall hold")
				}
				f.h.app.SessionGate = members
				clock.at = clock.at.Add(46 * time.Second)
				next := respond(f.h, request("GET", "/v1/message/read?wait_seconds=0", "", bearer))
				if tc.suppress {
					assertRefusal(t, next, "message.read", contract.Refuse(contract.CodeSessionExpired).WithCommand("agent-bus session join"))
				} else {
					f.ok(next, tc.want, nil)
				}
			})
		})
	}
}
