package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

type gateClock struct{}

func (gateClock) Now() time.Time { return time.Now() }

// The registration gate runs on the WP10 base, before membership and
// messaging are integrated. Store writes and credential lookup are real.
type registrationAgents struct{ id string }

func (a *registrationAgents) CreateAgent(_ *storage.Tx, _ core.AgentSpec) (string, error) {
	id, err := contract.NewID('a')
	if err == nil {
		a.id = id
	}
	return id, err
}

func (*registrationAgents) RetireAgentSessions(*storage.Tx, string, time.Time) ([]contract.Effect, error) {
	return nil, contract.ErrNotBuilt
}

type gateNotifier struct {
	mu         sync.Mutex
	generation uint64
	changed    chan struct{}
}

func (n *gateNotifier) Subscribe() (uint64, <-chan struct{}) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.generation, n.changed
}

func (n *gateNotifier) Broadcast() {
	n.mu.Lock()
	defer n.mu.Unlock()
	close(n.changed)
	n.generation++
	n.changed = make(chan struct{})
}

func TestRegistrationOpaque401(t *testing.T) {
	const origin = "https://bus.example.test"
	clock := gateClock{}
	operator := "example-operator"
	base := "example-base"
	session := "example-session"
	registration := "example-registration"
	hash := func(value string) string {
		sum := sha256.Sum256([]byte(value))
		return hex.EncodeToString(sum[:])
	}
	agents := &registrationAgents{}
	var issuer *identity.Service
	store := storagetest.TempStore(t, Families(), func(store *storage.Store, tx *storage.Tx) error {
		issuer = wireIdentity(store, clock, agents)
		_, err := issuer.CreateOperator(tx, hash(operator), origin)
		return err
	})
	var live core.SessionView
	app := &components{
		Identity: issuer, Authenticator: issuer.Issuer(), Ops: issuer.Ops(),
		Notifier: &gateNotifier{changed: make(chan struct{})},
		SessionGate: &fakeSessionGate{
			StateFunc: func(_ *storage.Tx, id string) (string, bool, error) {
				return live.State, live.ID != "" && id == live.ID, nil
			},
			AuthorizeFunc: func(_ *storage.Tx, id string, now time.Time) (core.SessionView, error) {
				deadline, err := contract.ParseTime(live.LeaseDeadline)
				if err != nil || id != live.ID || live.State != "idle" || !now.Before(deadline) {
					return core.SessionView{}, contract.Refuse(contract.CodeSessionExpired)
				}
				return live, nil
			},
		},
	}
	handler := newHandler(store, origin, clock, app)
	post := func(path, bearer, key string, body any) *httptest.ResponseRecorder {
		t.Helper()
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, origin+"/v1/"+path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	issue := post("identity/issue", operator, "example-key-for-issue", map[string]any{
		"schema_version": 1, "bearer_sha256": hash(registration), "max_registrations": 4, "expires_in_seconds": 600,
	})
	if issue.Code != http.StatusCreated {
		t.Fatalf("issue returned HTTP %d: %s", issue.Code, issue.Body)
	}
	var issued struct {
		Data struct{ Registration struct{ ID string } }
	}
	if err := json.Unmarshal(issue.Body.Bytes(), &issued); err != nil || issued.Data.Registration.ID == "" {
		t.Fatalf("could not read issued registration key id: %v", err)
	}
	registrationBody := func(bearer string) map[string]any {
		return map[string]any{
			"schema_version": 1, "bearer_sha256": hash(bearer), "machine": "example-workstation",
			"provider": "claude_code", "model": "example-model", "capabilities_declared": []string{},
		}
	}
	register := post("identity/register", registration, "example-key-for-register", registrationBody(base))
	if register.Code != http.StatusCreated {
		t.Fatalf("register returned HTTP %d: %s", register.Code, register.Body)
	}
	var registered struct {
		Data struct{ Agent struct{ ID string } }
	}
	if err := json.Unmarshal(register.Body.Bytes(), &registered); err != nil || registered.Data.Agent.ID == "" {
		t.Fatalf("could not read registered agent id: %v", err)
	}
	if registered.Data.Agent.ID != agents.id {
		t.Fatal("registration did not use the agent created by the fixture")
	}
	sessionID, err := contract.NewID('s')
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(clock.Now())
		tx.Change(storage.Change{By: "command", Name: "governance.acknowledge"})
		_, err := app.Identity.CreateSession(tx, hash(session), registered.Data.Agent.ID, sessionID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	live = core.SessionView{
		ID: sessionID, Agent: agents.id, State: "idle", Incarnation: 1,
		LeaseDeadline: contract.FormatTime(clock.Now().Add(time.Hour)),
	}
	if err := store.View(func(tx *storage.Tx) error {
		tx.SetNow(clock.Now())
		for _, credential := range []struct {
			bearer string
			kind   op.BearerKind
		}{{operator, op.Operator}, {base, op.Base}, {session, op.Session}, {registration, op.Registration}} {
			principal, err := app.Authenticator.Lookup(tx, credential.kind, credential.bearer)
			if err != nil {
				return err
			}
			if principal.Kind != credential.kind {
				t.Errorf("seeded bearer kind = %v, want %v", principal.Kind, credential.kind)
			}
			if credential.kind == op.Session {
				state, ok, err := app.SessionGate.State(tx, principal.SessionID)
				if err != nil {
					return err
				}
				view, _, err := app.SessionGate.Authorize(tx, principal.SessionID, tx.Now(), membership.FirstAdmission)
				if err != nil {
					return err
				}
				if !ok || state != "idle" || view.Agent != principal.AgentID || view.ID != sessionID {
					t.Error("the seeded session bearer did not resolve to the live session")
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeded bearer lookup: %v", err)
	}

	revoke := post("identity/revoke", operator, "example-key-for-revoke", map[string]any{
		"schema_version": 1, "registration_key": issued.Data.Registration.ID,
	})
	if revoke.Code != http.StatusOK {
		t.Fatalf("revoke returned HTTP %d: %s", revoke.Code, revoke.Body)
	}
	generation := func() uint64 {
		t.Helper()
		var value uint64
		if err := store.View(func(tx *storage.Tx) error {
			value = tx.Generation()
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if value == 0 {
			t.Fatal("store generation is zero")
		}
		return value
	}
	want := contract.RefusalEnvelope("identity.register", contract.Refuse(contract.CodeUnauthenticated))
	for _, tt := range []struct{ name, bearer string }{
		{"operator", operator},
		{"base", base},
		{"session", session},
		{"unknown", "example-unknown"},
		{"revoked", registration},
		{"no-bearer", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			before := generation()
			rec := post("identity/register", tt.bearer, "example-key-for-"+tt.name, registrationBody("example-proposed"))
			if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != "Bearer" ||
				!bytes.Equal(rec.Body.Bytes(), want) {
				t.Fatalf("HTTP %d, WWW-Authenticate: %q, body %s", rec.Code, rec.Header().Get("WWW-Authenticate"), rec.Body)
			}
			// Known bearer hashes never count toward lockout. Unknown and missing bearers do.
			counts := tt.name == "unknown" || tt.name == "no-bearer"
			if got := generation(); (counts && got <= before) || (!counts && got != before) {
				t.Fatalf("unexpected generation change from %d to %d", before, got)
			}
		})
	}
}

func TestLongPollWaitsAfterWriteFreeReread(t *testing.T) {
	const origin = "https://bus.example.test"
	const wait = 500 * time.Millisecond
	store := storagetest.TempStore(t, nil, func(*storage.Store, *storage.Tx) error { return nil })
	clock := gateClock{}
	t0 := time.Unix(0, 0).UTC()
	pollClock := &leadPollClock{
		adjustableClock: &adjustableClock{at: t0},
		armed:           make(chan time.Time, 1),
		elapsed:         make(chan error, 1),
	}
	notifier := &gateNotifier{changed: make(chan struct{})}
	sessionID, err := contract.NewID('s')
	if err != nil {
		t.Fatal(err)
	}
	live := core.SessionView{ID: sessionID, State: "idle"}
	entryScanned, unrelatedScanned := make(chan struct{}), make(chan struct{})
	var scans, renewals atomic.Int32
	var matchVisible atomic.Bool
	app := &components{
		Notifier: notifier,
		Authenticator: &fakeAuthenticator{
			LookupFunc: func(*storage.Tx, op.BearerKind, string) (op.Principal, error) {
				return op.Principal{Kind: op.Session, SessionID: sessionID}, nil
			},
		},
		SessionGate: &fakeSessionGate{
			AuthorizeFunc: func(*storage.Tx, string, time.Time) (core.SessionView, error) {
				return live, nil
			},
			StateFunc:  func(*storage.Tx, string) (string, bool, error) { return live.State, true, nil },
			GrantsFunc: func(*storage.Tx, string) ([]string, error) { return nil, nil },
			RenewFunc: func(*storage.Tx, string, time.Time) (core.SessionView, error) {
				renewals.Add(1)
				return live, nil
			},
		},
		Ops: []op.Op{{
			Name: "message.read", Method: http.MethodGet, Bearers: op.Session, OK: http.StatusOK,
			Shape: &contract.Shape{Kind: contract.ObjectKind},
			Policy: func(json.RawMessage, op.Principal) op.Policy {
				return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
			},
			Wait: func(*op.Call) time.Duration { return wait },
			Handle: func(*op.Call) (contract.Result, error) {
				items := []string{}
				if matchVisible.Load() {
					items = append(items, "example-match")
				}
				switch scans.Add(1) {
				case 1:
					close(entryScanned)
				case 2:
					close(unrelatedScanned)
				}
				return contract.Result{Code: contract.CodeOK, Data: map[string]any{"items": items}}, nil
			},
		}},
	}
	handler := (Config{
		Clock:     clock,
		PollClock: func(*http.Request) platform.PollClock { return pollClock },
	}).newHandler(store, origin, app)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, origin+"/v1/message/read", nil).WithContext(ctx)
	req.Header.Set("Authorization", "Bearer example-reader")
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handler.ServeHTTP(rec, req)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	select {
	case <-entryScanned:
	case <-done:
		t.Fatalf("poll ended before the entry scan: HTTP %d", rec.Code)
	case <-ctx.Done():
		t.Fatal("entry scan timed out")
	}
	select {
	case <-unrelatedScanned:
		t.Fatal("write-free poll woke itself")
	case <-time.After(30 * time.Millisecond):
	}
	notifier.Broadcast() // Unrelated traffic wakes the poll but provides no match.
	select {
	case <-unrelatedScanned:
	case <-done:
		t.Fatal("poll ended before the unrelated notification was handled")
	case <-ctx.Done():
		t.Fatal("unrelated notification was not handled")
	}
	if got := renewals.Load(); got != 1 {
		t.Fatalf("lease renewals after unrelated traffic = %d, want 1", got)
	}
	var deadline time.Time
	select {
	case deadline = <-pollClock.armed:
		if want := t0.Add(wait); !deadline.Equal(want) {
			t.Fatalf("poll deadline = %v, want %v", deadline, want)
		}
	case <-done:
		t.Fatal("poll returned before release")
	case <-ctx.Done():
		t.Fatal("poll deadline was not armed")
	}
	checkStillWaiting := func() {
		select {
		case <-done:
			t.Fatal("poll returned before release")
		case <-time.After(30 * time.Millisecond):
		}
	}
	checkStillWaiting()
	// A match becomes visible after the empty reread without another notification.
	matchVisible.Store(true)
	checkStillWaiting()
	pollClock.at = deadline
	pollClock.elapsed <- nil
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("final poll scan timed out")
	}
	if scans.Load() != 3 || renewals.Load() != 2 {
		t.Fatalf("expected to wait until the deadline with three scans and two renewals, got %d scans and %d renewals",
			scans.Load(), renewals.Load())
	}
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"items":["example-match"]`)) {
		t.Fatalf("final scan did not return the match: HTTP %d, body %s", rec.Code, rec.Body)
	}
}
