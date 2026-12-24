package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	subjectOp      = "test.adopt"
	subjectOther   = "example-other-session-bearer"
	subjectUnknown = "example-unknown-bearer"
	subjectSaved   = "example-saved-adoption"
)

// subjectFixture is the real wiring (identity, lockout, membership, retry
// receipts) plus one keyed operator operation that declares a session
// subject. seat.adopt is that operation in the product; the rules are the
// pipeline's, so a test-only operation pins them.
type subjectFixture struct {
	wakeSelfFixture
	agent   string
	handled int
}

func newSubjectFixture(t *testing.T) *subjectFixture {
	t.Helper()
	f := &subjectFixture{wakeSelfFixture: newWakeSelfFixture(t)}
	operation := testOp(subjectOp, http.MethodPost, op.Operator)
	operation.SessionSubject = true
	operation.Policy = keyedPolicy(op.RenewNever)
	operation.Shape = &contract.Shape{Kind: contract.ObjectKind, Open: true}
	operation.Handle = func(c *op.Call) (contract.Result, error) {
		f.handled++
		if c.Principal.Kind != op.Operator || c.Subject == nil || c.Subject.Kind != op.Session ||
			c.Subject.SessionID != f.session || c.Subject.AgentID != f.agent {
			t.Error("the handler ran without the operator and the proven session subject")
		}
		return contract.Result{Code: contract.CodeOK, Data: map[string]string{"saved": subjectSaved}}, nil
	}
	app := f.h.app
	app.Ops = append(app.Ops, operation)
	f.h = Config{Clock: f.clock}.newHandler(f.store, testOrigin, app)
	attachMust(t, f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(f.clock.Now())
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		subject, err := app.Authenticator.Lookup(tx, op.Session, wakeSelfBearer)
		if err != nil {
			return err
		}
		f.agent = subject.AgentID
		// A current session credential of another agent.
		_, err = app.Identity.CreateSession(tx, wiringHash(subjectOther), "a-"+id26(8), "s-"+id26(9))
		return err
	}))
	return f
}

// adopt sends the operation for the fixture's session with one header value
// per subject bearer.
func (f *subjectFixture) adopt(operator string, subjects ...string) *httptest.ResponseRecorder {
	f.t.Helper()
	body, err := json.Marshal(map[string]any{"schema_version": 1, "agent": f.agent, "session": f.session})
	attachMust(f.t, err)
	r := request(http.MethodPost, "/v1/test/adopt", string(body), operator)
	r.Header.Set("Idempotency-Key", exampleKey)
	for _, bearer := range subjects {
		r.Header.Add(contract.SessionAuthorizationHeader, "Bearer "+bearer)
	}
	return respond(f.h, r)
}

// refused requires unauthenticated and that the handler did not run again.
func (f *subjectFixture) refused(handled int, w *httptest.ResponseRecorder) {
	f.t.Helper()
	assertRefusal(f.t, w, subjectOp, contract.Refuse(contract.CodeUnauthenticated))
	if f.handled != handled {
		f.t.Fatalf("the handler ran %d times, want %d", f.handled, handled)
	}
}

// failures reports whether this peer has counted failures in a bearer class.
func (f *subjectFixture) failures(kind op.BearerKind) (counted bool) {
	f.t.Helper()
	key := identity.LockoutKey(peerKey(request(http.MethodGet, "/", "", "")), kind)
	attachMust(f.t, f.store.View(func(tx *storage.Tx) (err error) {
		counted, err = f.h.app.Identity.HasAuthFailures(tx, key)
		return err
	}))
	return counted
}

// Owner of vector adopt-session-credential (D122, CD-2): each named case of the
// vector is a subtest here, with its risk beside it.
func TestSeatAdoptSessionCredential(t *testing.T) {
	refusedSubject := func(subjects ...string) func(*testing.T) {
		return func(t *testing.T) {
			f := newSubjectFixture(t)
			f.refused(0, f.adopt(wiringOperator, subjects...))
			// Nothing was kept: the same key with the proof runs the handler fresh.
			if w := f.adopt(wiringOperator, wakeSelfBearer); w.Code != http.StatusOK || f.handled != 1 {
				t.Fatalf("the accepted request after the refusal: HTTP %d, handled %d", w.Code, f.handled)
			}
		}
	}
	// Risk (post-plan round 2, finding 4): a digest is accepted as proof, so
	// whoever reads the stored lookup key can adopt the session.
	t.Run("digest-as-credential", func(t *testing.T) {
		refusedSubject(wiringHash(wakeSelfBearer))(t)
	})
	// Risk: an operator alone adopts another agent's session.
	t.Run("no-subject", refusedSubject())
	// Risk: the pipeline picks one of two values, so a request can carry a
	// proof for a session it does not name.
	t.Run("two-subjects", refusedSubject(wakeSelfBearer, subjectOther))
	// Risk: a non-session credential stands in for possession of the session.
	t.Run("base-in-subject", refusedSubject(wiringBase))
	t.Run("operator-in-subject", refusedSubject(wiringOperator))
	// Risk: the bearer of session T proves session S.
	t.Run("other-session", refusedSubject(subjectOther))

	// Risk: a saved receipt is served to a caller that did not prove the
	// session, which would answer a replay for someone else's adoption.
	t.Run("no-receipt-before-subject", func(t *testing.T) {
		f := newSubjectFixture(t)
		if w := f.adopt(wiringOperator, wakeSelfBearer); w.Code != http.StatusOK || f.handled != 1 {
			t.Fatalf("first request: HTTP %d, handled %d", w.Code, f.handled)
		}
		for _, subjects := range [][]string{nil, {subjectOther}, {subjectUnknown}} {
			w := f.adopt(wiringOperator, subjects...)
			f.refused(1, w)
			if strings.Contains(w.Body.String(), subjectSaved) || strings.Contains(w.Body.String(), "replayed") {
				t.Fatal("a refused replay returned the saved receipt")
			}
		}
		// Control: the receipt exists and is served once the subject passes.
		w := f.adopt(wiringOperator, wakeSelfBearer)
		if w.Code != http.StatusOK || f.handled != 1 || !strings.Contains(w.Body.String(), subjectSaved) {
			t.Fatalf("the proven replay: HTTP %d, handled %d", w.Code, f.handled)
		}
	})

	// Risk: the subject lookup runs the session gate and brings an away hand
	// session back in place, so the seat's later start refuses session_live.
	t.Run("away-not-revived", func(t *testing.T) {
		f := newSubjectFixture(t)
		f.clock.at = f.deadline()
		attachMust(t, f.h.app.Sweeper.Sweep(f.clock.at))
		away := f.record()
		var stored struct{ State string }
		if err := json.Unmarshal(away, &stored); err != nil || stored.State != "away" {
			t.Fatalf("fixture session state = %q, want away (%v)", stored.State, err)
		}
		if w := f.adopt(wiringOperator, wakeSelfBearer); w.Code != http.StatusOK || f.handled != 1 {
			t.Fatalf("an away session's bearer: HTTP %d, handled %d", w.Code, f.handled)
		}
		if !bytes.Equal(f.record(), away) {
			t.Fatal("the subject lookup changed the away session's record")
		}
	})

	// Risk: a good operator credential clears the counters while the subject
	// keeps failing, so guessing a session bearer never locks out.
	t.Run("failures-clear-after-both", func(t *testing.T) {
		f := newSubjectFixture(t)
		f.refused(0, f.adopt("example-unknown-operator", wakeSelfBearer))
		if !f.failures(op.Operator) || f.failures(op.Session) {
			t.Fatal("an operator failure was not counted on the operator counter alone")
		}
		f.refused(0, f.adopt(wiringOperator, subjectUnknown))
		if !f.failures(op.Operator) || !f.failures(op.Session) {
			t.Fatal("a good operator with a failed subject cleared a counter, or the subject failure was not counted")
		}
		if w := f.adopt(wiringOperator, wakeSelfBearer); w.Code != http.StatusOK || f.handled != 1 {
			t.Fatalf("both credentials: HTTP %d, handled %d", w.Code, f.handled)
		}
		if f.failures(op.Operator) || f.failures(op.Session) {
			t.Fatal("the counters did not clear after both credentials passed")
		}
	})
}
