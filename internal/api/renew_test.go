package api

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/messaging"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestReadRenewalPreservesSessionLastChange(t *testing.T) {
	id := "s-example0000000000000000020"
	agent := "a-example0000000000000000005"
	sentAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	deadline := sentAt.Add(90 * time.Second)
	send := storage.Change{By: "command", Name: "message.send", Actor: &id}
	store := storagetest.TempStore(t, Families(), nil)
	bucket := store.Owner("membership")
	key := []any{id}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sentAt)
		tx.Change(send)
		if err := seedGateAgent(tx, bucket, agent); err != nil {
			return err
		}
		err := bucket.In(tx).PutRecord("sessions", key, map[string]any{
			"id": id, "agent": agent, "conversation_ref": "example-conversation",
			"project": "example-project", "role": "lead", "state": "idle", "presence": "idle",
			"restriction": "none", "lease_deadline": contract.FormatTime(deadline),
			"away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil, "retire_deadline": nil, "incarnation": 1, "seat": nil,
		})
		if err != nil {
			return err
		}
		return bucket.In(tx).PutIndex("deadlines", []any{uint64(deadline.UnixMilli()), core.RuleSessionLease, id}, nil)
	}); err != nil {
		t.Fatal(err)
	}
	clock := fixedClock(sentAt.Add(10 * time.Second))
	gov := governance.New(store.Owner("governance"), clock, governance.Deps{})
	members := membership.New(bucket, clock, membership.Deps{
		Policies:      gov,
		Effective:     gov,
		Notifications: status.New(store.Owner("status"), clock, status.Deps{}),
	})
	read := testOp("session.status", http.MethodGet, op.Session)
	write := testOp("message.ack", http.MethodPost, op.Session)
	write.Policy = func(json.RawMessage, op.Principal) op.Policy {
		return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewOnSuccess}
	}
	app := &components{
		Ops:         []op.Op{read, write},
		SessionGate: members,
		Authenticator: &fakeAuthenticator{LookupFunc: func(*storage.Tx, op.BearerKind, string) (op.Principal, error) {
			return op.Principal{Kind: op.Session, SessionID: id}, nil
		}},
	}

	before := generation(t, store)
	for i, tt := range []struct {
		method, path string
		body         string
		change       storage.Change
	}{
		{http.MethodGet, "/v1/session/status", "", send},
		{http.MethodPost, "/v1/message/ack", "{}", storage.Change{By: "command", Name: write.Name, Actor: &id}},
	} {
		at := time.Time(clock).Add(time.Duration(i) * time.Second)
		handler := newHandler(store, testOrigin, fixedClock(at), app)
		if w := respond(handler, request(tt.method, tt.path, tt.body, "example-session")); w.Code != http.StatusOK {
			t.Fatalf("%s returned HTTP %d: %s", tt.method, w.Code, w.Body)
		}
		if err := store.View(func(tx *storage.Tx) error {
			raw, _, err := bucket.In(tx).Get("sessions", key)
			if err != nil {
				return err
			}
			var record struct {
				storage.RecordMeta
				LeaseDeadline string `json:"lease_deadline"`
			}
			if err := json.Unmarshal(raw, &record); err != nil {
				return err
			}
			if !reflect.DeepEqual(record.LastChange, tt.change) {
				t.Fatalf("%s last_change = %+v, want %+v", tt.method, record.LastChange, tt.change)
			}
			next := at.Add(90 * time.Second)
			if record.Revision != uint64(i+2) || record.Generation != before+uint64(i+1) ||
				record.Generation != tx.Generation() || record.LeaseDeadline != contract.FormatTime(next) {
				t.Fatalf("%s stored lease = %s, revision = %d, generation = %d", tt.method,
					record.LeaseDeadline, record.Revision, record.Generation)
			}
			due, err := members.Due(tx, next)
			want := []core.Due{{Deadline: next, Rule: core.RuleSessionLease, Subject: id, Owner: "membership"}}
			if err == nil && !slices.Equal(due, want) {
				t.Fatalf("%s deadline entries = %v, want %v", tt.method, due, want)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReadRenewalFailsClosedWithoutReadRenewer(t *testing.T) {
	operation := testOp("session.status", http.MethodGet, op.Session)
	operation.Handle = func(*op.Call) (contract.Result, error) {
		t.Fatal("operation ran without a read renewal")
		return contract.Result{}, nil
	}
	store, app := fixture(t, operation)
	gate := app.SessionGate.(*fakeSessionGate)
	calls := 0
	gate.RenewFunc = func(*storage.Tx, string, time.Time) (core.SessionView, error) {
		calls++
		return core.SessionView{}, nil
	}
	app.SessionGate = struct{ SessionGate }{gate}
	w := respond(testHandler(store, app), request(http.MethodGet, "/v1/session/status", "", "example-session"))
	assertRefusal(t, w, operation.Name, contract.Refuse(contract.CodeInternalError))
	if calls != 0 {
		t.Fatalf("write renewal called %d times", calls)
	}
}

func TestWriteRenewalRules(t *testing.T) {
	for _, tt := range []struct {
		name          string
		rule          op.RenewRule
		state, bearer string
		want          int
	}{
		{"never", op.RenewNever, "working", "example-session", 0},
		{"success", op.RenewOnSuccess, "idle", "example-session", 1},
		{"handler", op.RenewByHandler, "idle", "example-session", 0},
		{"still live", op.RenewIfStillLive, "working", "example-session", 1},
		{"left", op.RenewIfStillLive, "left", "example-session", 0},
		{"operator", op.RenewOnSuccess, "idle", "example-operator", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			operation := testOp("session.remove", "POST", op.Session|op.Operator)
			operation.Policy = func(json.RawMessage, op.Principal) op.Policy {
				return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: tt.rule}
			}
			state := "idle"
			operation.Handle = func(*op.Call) (contract.Result, error) {
				state = tt.state
				return contract.Result{Code: contract.CodeOK}, nil
			}
			store, app := fixture(t, operation)
			gate := app.SessionGate.(*fakeSessionGate)
			gate.StateFunc = func(*storage.Tx, string) (string, bool, error) { return state, true, nil }
			var calls int
			gate.RenewFunc = func(tx *storage.Tx, _ string, now time.Time) (core.SessionView, error) {
				calls++
				if !now.Equal(tx.Now()) || now.IsZero() {
					t.Error("renewal used the wrong transaction time")
				}
				return core.SessionView{}, nil
			}
			req := request("POST", "/v1/session/remove", "{}", tt.bearer)
			if w := respond(testHandler(store, app), req); w.Code != http.StatusOK || calls != tt.want {
				t.Fatalf("HTTP %d, renewals %d, want %d", w.Code, calls, tt.want)
			}
		})
	}
}

// Risk (AD-4, FR-012): through the pipeline a replayed heartbeat presents the
// timers but leaves the lease where the first answer put it, so a client whose
// reply was lost lapses on the old deadline; or the replay shows a deadline
// other than the stored one.
func TestReplayedRefreshRenewsThroughThePipeline(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := &adjustableClock{at: now}
	store, app, p := seededGate(t, clock, now.Add(time.Minute), "idle", core.RuleSessionLease)
	h := newHandler(store, testOrigin, clock, app)
	refresh := func() (reply struct {
		Replayed bool
		Data     struct{ Session core.SessionView }
	}) {
		t.Helper()
		req := request("POST", "/v1/session/refresh", `{"schema_version":1}`, "example-session")
		req.Header.Set("Idempotency-Key", exampleKey)
		w := respond(h, req)
		if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil || w.Code != http.StatusOK {
			t.Fatalf("refresh HTTP %d: %s (%v)", w.Code, w.Body, err)
		}
		return reply
	}
	if first := refresh(); first.Replayed || first.Data.Session.LeaseDeadline != contract.FormatTime(now.Add(90*time.Second)) {
		t.Fatalf("first refresh = %+v", first)
	}
	clock.at = now.Add(30 * time.Second)
	second, want := refresh(), contract.FormatTime(now.Add(120*time.Second))
	if !second.Replayed || second.Data.Session.LeaseDeadline != want {
		t.Fatalf("replayed refresh = %+v, want a replay showing the renewed deadline %s", second, want)
	}
	if err := store.View(func(tx *storage.Tx) error {
		view, _, err := app.Membership.Session(tx, p.SessionID)
		if err == nil && view.LeaseDeadline != want {
			t.Errorf("stored deadline after the replay = %s, want %s", view.LeaseDeadline, want)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// Risk (AD-4, review round 1, security): identity.renew rotates a session's
// credential without changing its incarnation, so an old continuity join,
// replayed with the agent's base credential, keeps extending a session whose
// credential that join no longer names.
func TestReplayedJoinStopsRenewingAfterCredentialRotation(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := &adjustableClock{at: start}
	f := newWiringFixtureWithConfig(t, storagetest.TempStore(t, Families(), nil), Config{Root: t.TempDir(), Clock: clock})
	const first, second, third, workspace = "example-rotation-first", "example-rotation-second", "example-rotation-third", "example-rotation-workspace"
	id := f.mint(f.join(first, workspace), first)
	rejoin := func(bearer string) (reply struct {
		Replayed bool
		Data     struct{ Session core.SessionView }
	}) {
		t.Helper()
		w := f.post("session/join", bearer, "rotation-rejoin", map[string]any{
			"conversation_ref": first, "project": wiringProject, "role": "worker", "bearer_sha256": wiringHash(second),
		})
		if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil || w.Code != http.StatusOK {
			t.Fatalf("join HTTP %d: %s (%v)", w.Code, w.Body, err)
		}
		return reply
	}
	stored := func() string {
		t.Helper()
		var deadline string
		if err := f.store.View(func(tx *storage.Tx) error {
			view, _, err := f.h.app.Membership.Session(tx, id)
			deadline = view.LeaseDeadline
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return deadline
	}
	clock.at = start.Add(61*time.Second + membership.AwayHold) // past the fixture's 60 s lease and the away hold (D109)
	if w := respond(f.h, request(http.MethodGet, "/v1/message/read", "", first)); w.Code != http.StatusUnauthorized {
		t.Fatalf("read past the lease HTTP %d, want the lapse: %s", w.Code, w.Body)
	}
	joined := rejoin(first)
	if joined.Replayed || joined.Data.Session.Incarnation != 2 {
		t.Fatalf("continuity join = %+v", joined)
	}
	clock.at = clock.at.Add(10 * time.Second)
	if replay, want := rejoin(wiringBase), contract.FormatTime(clock.at.Add(60*time.Second)); !replay.Replayed || stored() != want {
		t.Fatalf("replay before rotation left deadline %s, want the renewed %s", stored(), want)
	}
	f.ok(f.post("identity/renew", second, "rotation-renew", map[string]any{"bearer_sha256": wiringHash(third)}), http.StatusOK, nil)
	before := stored()
	clock.at = clock.at.Add(10 * time.Second)
	replay := rejoin(wiringBase)
	if after := stored(); !replay.Replayed || after != before || replay.Data.Session.LeaseDeadline == contract.FormatTime(clock.at.Add(60*time.Second)) {
		t.Fatalf("replay after rotation moved the deadline %s -> %s (shown %s), want it unchanged", before, after, replay.Data.Session.LeaseDeadline)
	}
	// The replay returns what the first join saved, not a newer view of the session.
	if got, want := replay.Data.Session.LeaseDeadline, joined.Data.Session.LeaseDeadline; got != want {
		t.Fatalf("replay after rotation shows deadline %s, want the first join's saved %s", got, want)
	}
}

type adjustableClock struct{ at time.Time }

func (c *adjustableClock) Now() time.Time { return c.at }

func seedGateAgent(tx *storage.Tx, owner *storage.Owned, id string) error {
	return owner.In(tx).PutRecord("agents", []any{id}, map[string]any{
		"id": id, "base": "c-" + id26(1), "machine": "example-machine",
		"provider": "codex", "model": "example-model", "capabilities_declared": []string{},
	})
}

func seedGateSession(t *testing.T, tx *storage.Tx, owner *storage.Owned, at time.Time, agent, conversation, state, rule string) string {
	t.Helper()
	id, err := contract.NewID('s')
	if err != nil {
		t.Fatal(err)
	}
	var retirement *string
	if state == "gone" {
		value := contract.FormatTime(at)
		retirement = &value
	}
	tx.SetNow(at.Add(-time.Minute))
	tx.Change(storage.Change{By: "command", Name: "session.join"})
	if err := owner.In(tx).PutRecord("sessions", []any{id}, map[string]any{
		"id": id, "agent": agent, "conversation_ref": conversation, "project": "example-project",
		"role": "lead", "state": state, "presence": "idle", "restriction": "none", "incarnation": 1,
		"lease_deadline": contract.FormatTime(at), "away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil, "retire_deadline": retirement, "seat": nil,
	}); err != nil {
		t.Fatal(err)
	}
	if err := owner.In(tx).PutIndex("session_by_conversation", []any{agent, conversation, "example-project", "lead"}, id); err != nil {
		t.Fatal(err)
	}
	if err := owner.In(tx).PutIndex("deadlines", []any{uint64(at.UnixMilli()), rule, id}, nil); err != nil {
		t.Fatal(err)
	}
	return id
}

func seededGate(t *testing.T, clock *adjustableClock, at time.Time, state, rule string) (*storage.Store, *components, op.Principal) {
	t.Helper()
	var app *components
	agent, err := contract.NewID('a')
	if err != nil {
		t.Fatal(err)
	}
	p := op.Principal{Kind: op.Session, AgentID: agent}
	store := storagetest.TempStore(t, Families(), func(store *storage.Store, tx *storage.Tx) error {
		owner := store.Owner("membership")
		p.SessionID = seedGateSession(t, tx, owner, at, agent, "own-conversation", state, rule)
		if err := seedGateAgent(tx, owner, agent); err != nil {
			return err
		}
		gov := governance.New(store.Owner("governance"), clock, governance.Deps{})
		members := membership.New(owner, clock, membership.Deps{
			Origin: testOrigin, Hat: "example", Policies: gov, Effective: gov,
			Notifications: status.New(store.Owner("status"), clock, status.Deps{}),
		})
		messages := messaging.New(store.Owner("messaging"), clock, messaging.Deps{Members: members, Policy: gov})
		members.SetHolds(messages)
		app = &components{Membership: members, Messaging: messages, SessionGate: members, Ops: members.Ops()}
		app.Identity = identity.New(store.Owner("identity"), clock, identity.Deps{})
		members.SetCredentials(app.Identity)
		return nil
	})
	app.Authenticator = &fakeAuthenticator{LookupFunc: func(_ *storage.Tx, _ op.BearerKind, bearer string) (op.Principal, error) {
		if bearer == "example-base" {
			return op.Principal{Kind: op.Base, AgentID: p.AgentID, CredentialID: "c-" + id26(1)}, nil
		}
		return p, nil
	}}
	return store, app, p
}

func TestContinuityJoinRejectsOtherMembershipsBeforeReplay(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := &adjustableClock{at: now}
	store, app, _ := seededGate(t, clock, now.Add(time.Minute), "gone", core.RuleRetirement)
	h := newHandler(store, testOrigin, clock, app)
	post := func(bearer, key, conversation, project, role string) *http.Request {
		body, _ := json.Marshal(map[string]any{"schema_version": 1, "conversation_ref": conversation,
			"project": project, "role": role, "bearer_sha256": strings.Repeat("1", 64)})
		req := request("POST", "/v1/session/join", string(body), bearer)
		req.Header.Set("Idempotency-Key", key)
		return req
	}
	if w := respond(h, post("example-base", exampleKey, "other-conversation", "example-project", "lead")); w.Code != 200 {
		t.Fatalf("base join HTTP %d: %s", w.Code, w.Body)
	}
	before := generation(t, store)
	for _, tc := range []struct{ key, conversation, project, role string }{
		{exampleKey, "other-conversation", "example-project", "lead"},
		{"new-example-key-1", "third-conversation", "example-project", "lead"},
		{"new-example-key-2", "own-conversation", "other-project", "lead"},
		{"new-example-key-3", "own-conversation", "example-project", "worker"},
	} {
		w := respond(h, post("example-session", tc.key, tc.conversation, tc.project, tc.role))
		assertRefusal(t, w, "session.join", contract.Refuse(contract.CodeStateConflict))
	}
	if generation(t, store) != before {
		t.Fatal("continuity refusals changed persisted state")
	}
}

func TestJoinCommitsDueRetirementBeforeDecoding(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := &adjustableClock{at: now}
	store, app, p := seededGate(t, clock, now, "gone", core.RuleRetirement)
	h := newHandler(store, testOrigin, clock, app)
	req := request("POST", "/v1/session/join", "invalid", "example-session")
	key := seedAuthFailure(t, store, app.Identity, req, op.Base|op.Session, now)
	before := generation(t, store)
	w := respond(h, req)
	// The fixture publishes no policy, so the session the rule just
	// retired has no slot to resume into: the tagged refusal, unchanged (D109).
	assertRefusal(t, w, "session.join", contract.Refuse(contract.CodeNotMember).WithData(map[string]any{"reason": "session_retired"}).
		WithCommand("agent-bus enroll advance --conversation own-conversation --project example-project --role lead"))
	if err := store.View(func(tx *storage.Tx) error {
		state, _, err := app.Membership.State(tx, p.SessionID)
		if err == nil && (state != "retired" || tx.Generation() != before+1) {
			t.Fatalf("state %q, generation %d", state, tx.Generation())
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	assertAuthFailures(t, store, app.Identity, key, true)
}

// Risk (D109, round-3 fix 1): a write whose renewal passes its lease deadline
// commits its work, or its rollback re-authorization returns the session it
// just found lapsed. The write is answered session_expired, the session is
// away, and its next request returns it.
func TestWriteExpiryRollsBackOperationAndCommitsTransition(t *testing.T) {
	deadline := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := &adjustableClock{at: deadline.Add(-time.Second)}
	store, app, p := seededGate(t, clock, deadline, "idle", core.RuleSessionLease)
	operation := testOp("message.ack", "POST", op.Session)
	operation.Policy = func(json.RawMessage, op.Principal) op.Policy {
		return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewOnSuccess}
	}
	operation.Handle = func(c *op.Call) (contract.Result, error) {
		clock.at = deadline
		_, err := app.Messaging.PublishAlert(c.Tx, "example-project", p.SessionID,
			core.AlertEvent{Rule: core.RuleNotBegun, Delivery: "d-" + id26(1), Episode: 1}, c.Now)
		return contract.Result{Code: contract.CodeOK}, err
	}
	app.Ops = append(app.Ops, operation)
	req := request("POST", "/v1/message/ack", "{}", "example-session")
	key := seedAuthFailure(t, store, app.Identity, req, op.Session, clock.Now())
	before := generation(t, store)
	req.Header.Set("Idempotency-Key", exampleKey)
	w := respond(newHandler(store, testOrigin, clock, app), req)
	assertRefusal(t, w, operation.Name, contract.Refuse(contract.CodeSessionExpired).WithCommand("agent-bus session join --conversation own-conversation"))
	if err := store.View(func(tx *storage.Tx) error {
		state, _, err := app.Membership.State(tx, p.SessionID)
		if err != nil {
			return err
		}
		if state != "away" || tx.Generation() != before+1 {
			t.Fatalf("state %q, generation %d", state, tx.Generation())
		}
		_, found, err := tx.Reservation([]any{"session", p.SessionID}, exampleKey)
		if err != nil || found {
			t.Fatalf("rollback left a retry receipt: found=%v, err=%v", found, err)
		}
		read := testOp("message.read", "GET", op.Session)
		for _, candidate := range app.Messaging.Ops() {
			if candidate.Name == read.Name {
				read = candidate
			}
		}
		result, err := read.Handle(&op.Call{Tx: tx, Now: clock.Now(), Principal: p, Query: map[string]string{}})
		if err != nil {
			return err
		}
		empty, err := emptyPoll(result.Data)
		if err == nil && !empty {
			t.Fatal("rollback left the operation's published delivery")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	assertAuthFailures(t, store, app.Identity, key, false)
}

// Risk (D109): a business refusal of the returning call rolls back the return
// with the refused work, so an away session's first request leaves it away; or
// the replay that keeps the return also commits the refused work.
func TestBusinessRefusalKeepsReturnAndDropsWork(t *testing.T) {
	deadline := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	back := deadline.Add(time.Hour) // the stored row is still live and overdue: lapse, then return
	clock := &adjustableClock{at: back}
	store, app, p := seededGate(t, clock, deadline, "idle", core.RuleSessionLease)
	operation := testOp("message.ack", "POST", op.Session)
	operation.Policy = func(json.RawMessage, op.Principal) op.Policy {
		return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewOnSuccess}
	}
	refusal := contract.Refuse(contract.CodeRecipientUnknown)
	operation.Handle = func(c *op.Call) (contract.Result, error) {
		if _, err := app.Messaging.PublishAlert(c.Tx, "example-project", p.SessionID,
			core.AlertEvent{Rule: core.RuleNotBegun, Delivery: "d-" + id26(1), Episode: 1}, c.Now); err != nil {
			return contract.Result{}, err
		}
		return contract.Result{}, refusal
	}
	app.Ops = append(app.Ops, operation)
	req := request("POST", "/v1/message/ack", "{}", "example-session")
	req.Header.Set("Idempotency-Key", exampleKey)
	assertRefusal(t, respond(newHandler(store, testOrigin, clock, app), req), operation.Name, refusal)
	if err := store.View(func(tx *storage.Tx) error {
		view, _, err := app.Membership.Session(tx, p.SessionID)
		if err != nil {
			return err
		}
		if view.State != "idle" || view.Presence != "idle" || view.Incarnation != 1 || view.Away != nil ||
			view.LeaseDeadline != contract.FormatTime(back.Add(90*time.Second)) {
			t.Fatalf("the refused call did not return the session in place: %+v", view)
		}
		read := testOp("message.read", "GET", op.Session)
		for _, candidate := range app.Messaging.Ops() {
			if candidate.Name == read.Name {
				read = candidate
			}
		}
		result, err := read.Handle(&op.Call{Tx: tx, Now: clock.Now(), Principal: p, Query: map[string]string{}})
		if err != nil {
			return err
		}
		empty, err := emptyPoll(result.Data)
		if err == nil && !empty {
			t.Fatal("the refused work was committed with the return")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
