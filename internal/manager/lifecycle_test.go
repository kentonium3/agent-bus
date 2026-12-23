package manager

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// awayService is a manager over a temp store whose owner reads come from the
// two flags: covered (another live holder of the role) and away.
func awayService(t *testing.T, now *time.Time, covered, away *bool) (*storage.Store, *Service) {
	t.Helper()
	store := storagetest.TempStore(t, Families(), nil)
	return store, New(store.Owner("manager"), stepClock{now}, Deps{
		Publisher: &fakePublisher{PublishAlertFunc: func(*storage.Tx, string, string, core.AlertEvent, time.Time) (string, error) {
			return "m-00000000000000000000000001", nil
		}},
		Leads: &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
			return "s-00000000000000000000000020", true, nil
		}},
		Members: &fakeMembers{
			OwnerSessionFunc: func(*storage.Tx, string, string, string, time.Time) (string, bool, bool, error) {
				return "s-00000000000000000000000002", *covered, true, nil
			},
			OwnerAwayFunc: func(*storage.Tx, string, string, string, time.Time) (bool, error) { return *away, nil },
		},
		Policy: &fakePolicy{
			ExpiryFunc:        func(*storage.Tx, string) (core.Expiry, bool, error) { return core.Expiry{}, true, nil },
			ProgramFloorsFunc: func(*storage.Tx, string) (int, int, error) { return 0, 0, nil },
			ProjectFunc:       func(*storage.Tx, string) (bool, error) { return true, nil },
		},
	})
}

func awayUpdate(t *testing.T, store *storage.Store, at time.Time, fn func(*storage.Tx) error) {
	t.Helper()
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(at)
		tx.Change(storage.Change{By: "command", Name: "commitment.create"})
		return fn(tx)
	}); err != nil {
		t.Fatal(err)
	}
}

// Risk (FR-008): the away hook pauses a commitment another live session still
// holds, or one the session does not own; the return clears or rewrites an
// operator pause, or restarts a ladder whose pause it did not clear.
func TestAwayHookPausesAndClearsOnlyItsOwnAwayPauses(t *testing.T) {
	const project = "example-project"
	now, covered, away := testTime, true, false
	store, service := awayService(t, &now, &covered, &away)
	seat := "example-seat"
	view := core.SessionView{ID: "s-00000000000000000000000001", Project: project, Role: "worker", Seat: &seat, State: "away"}
	owners := []commitmentOwner{{Seat: seat}, {Role: "worker"}, {Role: "reviewer"}, {Seat: "other-seat"}, {Role: "worker"}}
	ids := make([]string, len(owners))
	awayUpdate(t, store, now, func(tx *storage.Tx) error {
		for i, owner := range owners {
			ids[i] = "cm-0000000000000000000000000" + string(rune('1'+i))
			r := commitmentRecord{commitmentFields: commitmentFields{Project: project, Owner: owner, Statement: "Example statement.",
				Tracks: []string{}, CreatedBy: "operator", State: "active", Ladder: commitmentLadder{Stage: "none", ClockStart: contract.FormatTime(now)}}}
			r.ID = ids[i]
			if err := service.owned.In(tx).PutRecord(commitmentsFamily, []any{project, r.ID}, r); err != nil {
				return err
			}
		}
		return nil
	})
	read := func() (got []commitmentRecord) {
		if err := store.View(func(tx *storage.Tx) error {
			for _, id := range ids {
				r, err := loadCommitment(service.owned.In(tx), project, id)
				if err != nil {
					return err
				}
				got = append(got, r)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return got
	}
	sources := func(got []commitmentRecord) (s string) {
		for _, r := range got {
			if r.Pause == nil {
				s += "- "
			} else {
				s += r.Pause.Source + "@" + r.Pause.Since + " "
			}
		}
		return s
	}
	since := contract.FormatTime(testTime.Add(time.Minute))
	lapse := func(want string) {
		t.Helper()
		awayUpdate(t, store, testTime.Add(time.Hour), func(tx *storage.Tx) error {
			return service.SessionAway(tx, view, 1, testTime.Add(time.Minute))
		})
		if got := sources(read()); got != want {
			t.Fatalf("pauses after the lapse (another live holder %t) = %q, want %q", covered, got, want)
		}
	}
	// Another live session holds the role: only the seat-owned commitment pauses.
	lapse("away@" + since + " - - - - ")
	// The session is the role's only holder: the role-owned ones pause too, from away_since.
	covered = false
	lapse("away@" + since + " away@" + since + " - - away@" + since + " ")
	// The operator takes over the last one during the absence.
	awayUpdate(t, store, testTime.Add(2*time.Hour), func(tx *storage.Tx) error {
		return service.SetAway(tx, project, ids[4], &Away{Source: operatorActor, Reason: "Example reason."}, testTime.Add(2*time.Hour))
	})
	before, back := read(), testTime.Add(3*time.Hour)
	awayUpdate(t, store, testTime.Add(4*time.Hour), func(tx *storage.Tx) error { return service.SessionBack(tx, view, back) })
	after := read()
	for i, r := range after {
		cleared := i < 2
		if cleared && (r.Pause != nil || r.Ladder.ClockStart != contract.FormatTime(back) || r.Ladder.Stage != "none") {
			t.Errorf("commitment %d after the return: pause %+v, ladder %+v; want the away pause cleared and the clock at the return", i, r.Pause, r.Ladder)
		}
		if !cleared && (r.Revision != before[i].Revision || r.Ladder.ClockStart != before[i].Ladder.ClockStart) {
			t.Errorf("commitment %d was written by the return (revision %d to %d): only a cleared away pause restarts a ladder", i, before[i].Revision, r.Revision)
		}
	}
	if p := after[4].Pause; p == nil || p.Source != operatorActor {
		t.Errorf("the operator pause after the return = %+v, want it kept", p)
	}
}

// Risk (FR-008, R-16 item 10): a commitment created while its owner is away
// starts its clock, or one created for a vacant owner starts paused and never
// reaches quiet with the owner unreachable.
func TestCreateWhileOwnerAwayStartsPausedAndVacantKeepsItsLadder(t *testing.T) {
	for _, ownerAway := range []bool{true, false} {
		now, covered, away := testTime, false, ownerAway
		store, service := awayService(t, &now, &covered, &away)
		var created struct {
			Commitment commitmentView `json:"commitment"`
		}
		awayUpdate(t, store, now, func(tx *storage.Tx) error {
			result, err := service.createCommitment(&op.Call{Tx: tx, Now: now, Principal: op.Principal{Kind: op.Operator},
				Body: json.RawMessage(`{"owner_seat":"example-seat","statement":"Example statement.","project":"example-project"}`)})
			if err != nil {
				return err
			}
			raw, err := json.Marshal(result.Data)
			if err == nil {
				err = json.Unmarshal(raw, &created)
			}
			return err
		})
		pause := created.Commitment.Pause
		if ownerAway && (pause == nil || pause.Source != "away" || pause.Since != contract.FormatTime(now)) {
			t.Fatalf("created for an away owner: pause %+v, want source away since the creation", pause)
		}
		if !ownerAway && pause != nil {
			t.Fatalf("created for a vacant owner: pause %+v, want none", pause)
		}
		now = testTime.Add(time.Hour)
		none := &fakeRuleSource{DueFunc: func(*storage.Tx, time.Time) ([]core.Due, error) { return nil, nil }}
		if err := NewSweeper(store, service, none, none, nil, &fakeBroadcaster{BroadcastFunc: func() {}}).Sweep(now); err != nil {
			t.Fatal(err)
		}
		var ladder commitmentLadder
		if err := store.View(func(tx *storage.Tx) error {
			r, err := findCommitment(service.owned.In(tx), "", created.Commitment.ID)
			ladder = r.Ladder
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if want := map[bool]string{true: "none", false: "quiet"}[ownerAway]; ladder.Stage != want || ladder.OwnerUnreachable == ownerAway {
			t.Fatalf("owner away %t, one window later: ladder %+v, want stage %s", ownerAway, ladder, want)
		}
	}
}

func putCommitment(t *testing.T, store *storage.Store, service *Service, id string, at time.Time, pause *commitmentPause) {
	t.Helper()
	awayUpdate(t, store, at, func(tx *storage.Tx) error {
		r := commitmentRecord{commitmentFields: commitmentFields{Project: "example-project", Owner: commitmentOwner{Role: "worker"},
			Statement: "Example statement.", Tracks: []string{}, CreatedBy: "operator", State: "active", Pause: pause,
			Ladder: commitmentLadder{Stage: "none", ClockStart: contract.FormatTime(at)}}}
		r.ID = id
		return service.owned.In(tx).PutRecord(commitmentsFamily, []any{r.Project, id}, r)
	})
}

func getCommitment(t *testing.T, store *storage.Store, service *Service, id string) (r commitmentRecord) {
	t.Helper()
	if err := store.View(func(tx *storage.Tx) (err error) {
		r, err = loadCommitment(service.owned.In(tx), "example-project", id)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return r
}

// Risk (D109): an operator resumes a commitment after its owner's lease
// deadline but before the sweep; the sweep then applies that earlier lapse and
// pauses the commitment again, backdated before the resume. Only the owner's
// next lapse may pause it.
func TestLapseAlreadyCoveredByAResumeDoesNotPauseAgain(t *testing.T) {
	const id = "cm-00000000000000000000000001"
	now, covered, away := testTime, false, false
	store, service := awayService(t, &now, &covered, &away)
	view := core.SessionView{ID: "s-00000000000000000000000001", Project: "example-project", Role: "worker", State: "away"}
	lapse, resume := testTime.Add(time.Minute), testTime.Add(2*time.Minute)
	putCommitment(t, store, service, id, testTime, &commitmentPause{Source: operatorActor, Reason: "Example reason.", Since: contract.FormatTime(testTime)})
	awayUpdate(t, store, resume, func(tx *storage.Tx) error { return service.SetAway(tx, "example-project", id, nil, resume) })
	before := getCommitment(t, store, service, id)
	awayUpdate(t, store, testTime.Add(3*time.Minute), func(tx *storage.Tx) error { return service.SessionAway(tx, view, 1, lapse) })
	if r := getCommitment(t, store, service, id); r.Pause != nil || r.Revision != before.Revision || r.Ladder.ClockStart != contract.FormatTime(resume) {
		t.Fatalf("after the sweep of the earlier lapse: pause %+v, revision %d (was %d), clock %s; want the resume kept", r.Pause, r.Revision, before.Revision, r.Ladder.ClockStart)
	}
	next := testTime.Add(time.Hour)
	awayUpdate(t, store, next, func(tx *storage.Tx) error { return service.SessionAway(tx, view, 2, next) })
	if p := getCommitment(t, store, service, id).Pause; p == nil || p.Source != "away" || p.Since != contract.FormatTime(next) {
		t.Fatalf("after the owner's next lapse: pause %+v, want away since that lapse", p)
	}
}

// Risk (surfaces.md "operator writes record operator"; slice-5 rule_applied):
// a clear is stamped away_hold although no hold ended (a confirmed stop of an
// away session is the stop's own write), loses the command that
// caused it, or records an operator's credential id in the commitment.
func TestSessionBackKeepsTheCauseOfTheClear(t *testing.T) {
	const id, session, lead, operatorKey = "cm-00000000000000000000000001", "s-00000000000000000000000001", "s-00000000000000000000000020", "c-00000000000000000000000009"
	command := func(name, actor string) storage.Change {
		return storage.Change{By: "command", Name: name, Actor: &actor}
	}
	hold := storage.Change{By: "rule", Name: core.RuleAwayHold}
	for _, test := range []struct {
		name, state string
		in, want    storage.Change
	}{
		{"in-place return", "idle", command("session.refresh", session), command("session.refresh", session)},
		{"hold end", "gone", hold, hold},
		{"confirmed stop", "gone", command("seat.report", operatorKey), command("seat.report", operatorActor)},
		{"operator removal", "retired", command("session.remove", operatorKey), command("session.remove", operatorActor)},
		{"revocation", "retired", command("credential.revoke", operatorKey), command("credential.revoke", operatorActor)},
		{"lead removal", "retired", command("session.remove", lead), command("session.remove", lead)},
	} {
		now, covered, away := testTime, false, false
		store, service := awayService(t, &now, &covered, &away)
		view := core.SessionView{ID: session, Project: "example-project", Role: "worker", State: test.state}
		putCommitment(t, store, service, id, testTime, &commitmentPause{Source: "away", Reason: awayReason, Since: contract.FormatTime(testTime)})
		var after storage.Change
		awayUpdate(t, store, testTime.Add(time.Hour), func(tx *storage.Tx) error {
			tx.Change(test.in)
			err := service.SessionBack(tx, view, testTime.Add(time.Hour))
			after = tx.CurrentChange()
			return err
		})
		got := getCommitment(t, store, service, id).LastChange
		same := func(a, b storage.Change) bool {
			return a.By == b.By && a.Name == b.Name && (a.Actor == nil) == (b.Actor == nil) && (a.Actor == nil || *a.Actor == *b.Actor)
		}
		if !same(got, test.want) || getCommitment(t, store, service, id).Pause != nil {
			actor := "<nil>"
			if got.Actor != nil {
				actor = *got.Actor
			}
			t.Errorf("%s: cleared with last_change {%s %s %s}, want %+v", test.name, got.By, got.Name, actor, test.want)
		}
		if !same(after, test.in) {
			t.Errorf("%s: the hook left the transaction's change altered", test.name)
		}
	}
}
