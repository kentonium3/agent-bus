package membership

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestActivityAndIdleSince(t *testing.T) {
	s, store := sessionStore(t)
	id := seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Minute))
	notified := exampleTime.Add(time.Second)
	s.deps.Notifications.(*fakeNotifications).LastNotifiedFunc = func(*storage.Tx, string) (*time.Time, error) { return &notified, nil }
	working, idle := "working", "idle"
	for i, test := range []struct {
		presence *string
		idleAt   *time.Time
	}{
		{nil, &exampleTime}, {&working, nil}, {&idle, nil}, {nil, nil},
	} {
		at := exampleTime.Add(time.Duration(i+2)*time.Second + 990*time.Microsecond)
		if i == 2 {
			test.idleAt = &at
		}
		if i == 3 {
			previous := at.Add(-time.Second)
			test.idleAt = &previous
		}
		var result core.SessionView
		mustUpdate(t, store, at, func(tx *storage.Tx) error {
			var err error
			result, err = s.Activity(tx, id, test.presence, at)
			return err
		})
		mustView(t, store, func(tx *storage.Tx) error {
			r := readSession(t, s, tx, id)
			projected, found, err := s.Session(tx, id)
			if err != nil {
				return err
			}
			deadline := at.Add(90 * time.Second).Truncate(time.Millisecond)
			if !found || !reflect.DeepEqual(projected, result) || result.LastNotifiedAt == nil ||
				*result.LastNotifiedAt != contract.FormatTime(notified) || r.Revision != uint64(i+2) ||
				r.LeaseDeadline != contract.FormatTime(deadline) {
				t.Fatalf("activity = %+v, projection = %+v, stored = %+v", result, projected, r)
			}
			got, err := s.IdleSince(tx, id)
			if err != nil || !reflect.DeepEqual(test.idleAt, got) {
				t.Fatalf("idle since = %v, %v, want %v", got, err, test.idleAt)
			}
			return checkDue(s, tx, deadline.Add(time.Hour), core.Due{Deadline: deadline, Rule: core.RuleSessionLease, Subject: id, Owner: "membership"})
		})
	}
	rejected := errors.New("example commit failure")
	err := runUpdate(store, exampleTime.Add(time.Minute), func(tx *storage.Tx) error {
		if _, err := s.Activity(tx, id, &working, tx.Now()); err != nil {
			return err
		}
		tx.OnCommitting(func(*storage.Tx) error { return rejected })
		return nil
	})
	if !errors.Is(err, rejected) {
		t.Fatalf("rollback error = %v", err)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		at, err := s.IdleSince(tx, id)
		if err != nil || at == nil || !at.Equal(exampleTime.Add(4*time.Second+990*time.Microsecond)) {
			t.Fatalf("rollback changed idle since: %v, %v", at, err)
		}
		return nil
	})
}

func TestLiveLeadAtPublication(t *testing.T) {
	s, store := sessionStore(t)
	at := exampleTime.Add(time.Minute)
	seedSession(t, s, store, 3, "working", "lead", at.Add(time.Minute))
	first := seedSession(t, s, store, 2, "idle", "lead", at.Add(time.Second))
	seedSession(t, s, store, 1, "idle", "lead", at)
	lookupErr := errors.New("example policy lookup failure")
	for _, step := range []struct {
		name, want string
		published  bool
		err        error
	}{
		{"published", first, true, nil},
		{"removed", "", false, nil},
		{"restored", first, true, nil},
		{"lookup failure", "", false, lookupErr},
	} {
		calls := 0
		s.deps.Policies.(*fakePolicies).RoleFunc = func(_ *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
			if project != exampleProject || role != "lead" {
				t.Fatalf("policy lookup = %q/%q", project, role)
			}
			calls++
			return core.RoleEntry{}, step.published, step.err
		}
		mustView(t, store, func(tx *storage.Tx) error {
			got, found, err := s.LiveLeadAt(tx, exampleProject, at)
			if got != step.want || found != (step.want != "") || !errors.Is(err, step.err) || calls != 1 {
				t.Errorf("%s: LiveLeadAt = %q, %t, %v (%d lookups), want %q, %v (1 lookup)", step.name, got, found, err, calls, step.want, step.err)
			}
			return nil
		})
	}
}

func TestLiveLeadAndRetireAgentSessions(t *testing.T) {
	s, store := sessionStore(t)
	at := exampleTime.Add(time.Minute)
	expiring := seedSession(t, s, store, 1, "idle", "lead", at)
	lead := seedSession(t, s, store, 2, "working", "lead", at.Add(time.Millisecond))
	gone := seedSession(t, s, store, 3, "gone", "lead", at)
	left := seedSession(t, s, store, 4, "left", "lead", at)
	mustView(t, store, func(tx *storage.Tx) error {
		views, err := s.Candidates(tx, exampleProject, "lead")
		if err != nil || len(views) != 3 || views[0].ID != expiring || views[1].ID != lead || views[2].ID != gone {
			t.Fatalf("candidates = %+v, %v", views, err)
		}
		ids, err := s.LiveInRole(tx, exampleProject, "lead")
		if err != nil || !slices.Equal(ids, []string{expiring, lead}) {
			t.Fatalf("live sessions = %v, %v", ids, err)
		}
		if got, ok, err := s.LiveLeadAt(tx, exampleProject, at); err != nil || !ok || got != lead {
			t.Fatalf("lead at lease boundary = %q, %t, %v", got, ok, err)
		}
		return nil
	})
	var stalled []string
	s.deps.Holds.(*fakeHolds).StallHeldByFunc = func(_ *storage.Tx, id string, appliedAt time.Time) ([]contract.Effect, error) {
		if !appliedAt.Equal(at) {
			t.Fatalf("stall at %v, want %v", appliedAt, at)
		}
		stalled = append(stalled, id)
		return []contract.Effect{{Kind: "work_claim", Target: exampleID('d', len(stalled)), Result: "applied"}}, nil
	}
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		effects, err := s.RetireAgentSessions(tx, exampleID('a', 1), at)
		if err != nil {
			return err
		}
		var want []contract.Effect
		ids := []string{expiring, lead, gone}
		for i, id := range ids {
			want = append(want, departureEffects(id, "applied", "kept")...)
			want = append(want, contract.Effect{Kind: "work_claim", Target: exampleID('d', i+1), Result: "applied"})
			if state := readSession(t, s, tx, id).State; state != "retired" {
				t.Fatalf("session %q = %q", id, state)
			}
		}
		if !slices.Equal(stalled, ids) || !slices.Equal(effects, want) || readSession(t, s, tx, left).State != "left" {
			t.Fatalf("retire effects = %v, stalled = %v", effects, stalled)
		}
		empty, err := s.RetireAgentSessions(tx, exampleID('a', 1), at)
		if err != nil || empty == nil || len(empty) != 0 {
			t.Fatalf("repeat retirement = %v, %v", empty, err)
		}
		return checkDue(s, tx, at.Add(8*24*time.Hour))
	})
}

func TestLoadAgentPartialDecode(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('a', 1)
	seedPartialRecord(t, s, store, "agents", []any{id}, `{"machine":"example-machine","capabilities_declared":true}`)
	mustView(t, store, func(tx *storage.Tx) error {
		// Catch loss of the partial agent or the found flag, and Agent masking the decode error.
		record, found, err := loadMembershipRecord[agentRecord](s, tx, "agents", id)
		if record.Machine != "example-machine" || record.CapabilitiesDeclared != nil || !found {
			t.Fatalf("agent read = %+v, %t, %v; want a found partial agent", record, found, err)
		}
		requireDecodeTypeError(t, err, "capabilities_declared")
		_, err = s.Agent(tx, id)
		requireDecodeTypeError(t, err, "capabilities_declared")
		return nil
	})
}

func TestAvailableAndAgent(t *testing.T) {
	s, store := sessionStore(t)
	bearer := exampleID('c', 1)
	for i := 1; i <= 3; i++ {
		agent := agentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('a', i)}, Base: bearer,
			Machine: "example-machine", Provider: "codex", Model: "example-model", CapabilitiesDeclared: []string{"example-capability"}}
		mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
			return s.owned.In(tx).PutRecord("agents", []any{agent.ID}, &agent)
		})
	}
	for i, test := range []struct {
		agent  int
		offset time.Duration
		scope  *core.IntentScope
	}{
		{2, time.Second, nil},
		{1, 2 * time.Second, nil},
		{1, 3 * time.Second, nil},
		{3, time.Second, &core.IntentScope{Project: "other-project", Role: "worker"}},
	} {
		intent := intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', i+1)}, State: "available",
			Principal: intentPrincipal{Agent: exampleID('a', test.agent), Base: bearer}, ConversationRef: "example-conversation",
			Hat: "example", Origin: "https://bus.example.test", Choices: []intentChoice{}, Deadline: contract.FormatTime(exampleTime.Add(time.Minute)),
			Scope: test.scope, BearerSHA256: strings.Repeat("0", 64)}
		mustUpdate(t, store, exampleTime.Add(test.offset), func(tx *storage.Tx) error {
			return s.owned.In(tx).PutRecord("join_intents", []any{intent.ID}, &intent)
		})
	}
	mustView(t, store, func(tx *storage.Tx) error {
		waiting, err := s.Available(tx, exampleProject)
		if err != nil || len(waiting) != 2 {
			t.Fatalf("waiting = %v, %v", waiting, err)
		}
		for i, item := range waiting {
			if item.Agent.ID != exampleID('a', 2-i) || item.Agent.RegisteredAt != contract.FormatTime(exampleTime) ||
				item.WaitingSince != contract.FormatTime(exampleTime.Add(time.Duration(i+1)*time.Second)) {
				t.Fatalf("waiting[%d] = %+v", i, item)
			}
		}
		return nil
	})
}

// Risk: role mail reaches a worker whose lease has lapsed but is not yet
// swept (D109, review r1). LiveInRole judges each session at the
// transaction's time and stores nothing.
func TestLiveInRoleJudgesTheTransactionTime(t *testing.T) {
	s, store := sessionStore(t)
	deadline := exampleTime.Add(time.Minute)
	lapsing := seedSession(t, s, store, 1, "idle", "worker", deadline)
	live := seedSession(t, s, store, 2, "working", "worker", deadline.Add(time.Hour))
	seedSession(t, s, store, 3, "away", "worker", exampleTime)
	for _, tc := range []struct {
		at   time.Time
		want []string
	}{
		{deadline.Add(-time.Millisecond), []string{lapsing, live}},
		{deadline, []string{live}},
	} {
		mustUpdate(t, store, tc.at, func(tx *storage.Tx) error {
			ids, err := s.LiveInRole(tx, exampleProject, "worker")
			if err == nil && !slices.Equal(ids, tc.want) {
				t.Fatalf("live workers at %s = %v, want %v", contract.FormatTime(tc.at), ids, tc.want)
			}
			return err
		})
	}
	mustView(t, store, func(tx *storage.Tx) error {
		state, _, err := s.State(tx, lapsing)
		if err == nil && state != "idle" {
			t.Fatalf("the read stored the lapse: state %q", state)
		}
		return err
	})
}

// Risk: a signal skips a session that is away or gone, which hears nothing
// about a level it was told of, or reaches one that has left or retired. The
// read also judges a lapsed lease at the given time and stores nothing.
func TestPresentListsEverySessionThatHasNotDeparted(t *testing.T) {
	s, store := sessionStore(t)
	deadline := exampleTime.Add(time.Minute)
	lapsing := seedSession(t, s, store, 1, "idle", "worker", deadline)
	live := seedSession(t, s, store, 2, "working", "lead", deadline.Add(time.Hour))
	away := seedSession(t, s, store, 3, "away", "worker", exampleTime)
	gone := seedSession(t, s, store, 4, "gone", "reviewer", exampleTime)
	seedSession(t, s, store, 5, "left", "worker", exampleTime)
	seedSession(t, s, store, 6, "retired", "worker", exampleTime)
	states := func(at time.Time) (got []string) {
		mustView(t, store, func(tx *storage.Tx) error {
			views, err := s.Present(tx, at)
			for _, view := range views {
				got = append(got, view.ID+" "+view.Project+" "+view.Role+" "+view.State)
			}
			return err
		})
		return got
	}
	row := func(id, role, state string) string { return id + " " + exampleProject + " " + role + " " + state }
	want := []string{row(lapsing, "worker", "idle"), row(live, "lead", "working"), row(away, "worker", "away"), row(gone, "reviewer", "gone")}
	if got := states(exampleTime); !slices.Equal(got, want) {
		t.Fatalf("present = %v, want %v", got, want)
	}
	want[0] = row(lapsing, "worker", "away")
	if got := states(deadline); !slices.Equal(got, want) {
		t.Fatalf("present at the lease deadline = %v, want %v", got, want)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		state, _, err := s.State(tx, lapsing)
		if err == nil && state != "idle" {
			t.Fatalf("the read stored the lapse: state %q", state)
		}
		return err
	})
}
