package manager

import (
	"errors"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// seatedMembers is one worker session bound to seat; named says whether the
// seat is a join seat, which is only the agent's name.
type seatedMembers struct {
	fakeMembers
	seat  string
	named bool
}

func (m *seatedMembers) Session(_ *storage.Tx, id string) (core.SessionView, bool, error) {
	return core.SessionView{ID: id, Project: "example-project", Role: "worker", Seat: &m.seat}, true, nil
}

func (m *seatedMembers) JoinSeat(*storage.Tx, string) (bool, error) { return m.named, nil }

func (m *seatedMembers) CurrentLead(*storage.Tx, string, string, time.Time) (bool, error) {
	return false, nil
}

// lostLease is a request whose caller no longer holds its lease.
type lostLease struct{ Requests }

func (lostLease) Holder(*storage.Tx, string, string) (string, bool, error) { return "", false, nil }

// Risk (D135, lead ruling m-deml3vbtncz9stoog2ynvkwklc): a name adds
// authority. Every joined session now has a seat, so a declarer that lost its
// lease on the request could still renew or clear its wait because its name
// matches the wait's declarer seat. A join seat must be refused with the
// owner capability; an operator's seat still keeps its declarer authority.
func TestJoinSeatAddsNoWaitAuthority(t *testing.T) {
	const project, wait, seat = "example-project", "wt-00000000000000000000000001", "example-m-example-project-worker-1"
	for _, test := range []struct {
		name  string
		named bool
	}{
		{"a join seat is refused", true},
		{"an operator seat keeps its authority", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			now, covered, away := testTime, true, false
			store, service := awayService(t, &now, &covered, &away)
			service.deps.Members = &seatedMembers{fakeMembers: *service.deps.Members.(*fakeMembers), seat: seat, named: test.named}
			service.deps.Requests = lostLease{}
			err := store.Update(func(tx *storage.Tx) error {
				tx.SetNow(now)
				tx.Change(storage.Change{By: "command", Name: "wait.declare"})
				at := contract.FormatTime(now)
				w := waitRecord{ID: wait, DeclaredBy: map[string]any{"role": "worker", "seat": seat}, DeclaredAt: at, SpellStart: at, State: "open"}
				w.Project, w.Subject = project, waitSubject{Request: "m-00000000000000000000000001", Delivery: "d-00000000000000000000000001"}
				w.Awaited, w.Reason, w.Deadline = core.WaitAwaited{Kind: "external", Ref: "example:event"}, "Example reason.", contract.FormatTime(now.Add(time.Hour))
				if err := service.owned.In(tx).PutRecord(waitsFamily, []any{project, wait}, w); err != nil {
					return err
				}
				_, _, err := service.authorizeWaitChange(&op.Call{Tx: tx, Now: now, Body: []byte(`{"project":"` + project + `","id":"` + wait + `"}`),
					Principal: op.Principal{Kind: op.Session, SessionID: "s-00000000000000000000000001"}}, &waitChangeRequest{})
				return err
			})
			refusal, refused := errors.AsType[*contract.Refusal](err)
			switch {
			case !test.named && err != nil:
				t.Fatalf("operator seat declarer without the lease: %v, want its declarer authority", err)
			case test.named && (!refused || refusal.Code != contract.CodeForbidden || refusal.Data.(map[string]string)["capability"] != "owner"):
				t.Fatalf("join seat declarer without the lease: %v, want forbidden with capability owner", err)
			}
		})
	}
}

// Risk (D135, lead ruling m-ts2360m6fgdossejs6pf8ejphl): a named session may
// own its own commitment through owner_seat, a deliberate grant. The grant must
// stop at its own name: a non-lead must not create a commitment for another
// seat, nor keep, withdraw, or declare or clear a wait on one another seat owns.
func TestSeatOwnedCommitmentIsItsOwnersOnly(t *testing.T) {
	const project, mine, other = "example-project", "example-m-example-project-worker-1", "example-m-example-project-worker-2"
	const own, theirs, wait = "cm-00000000000000000000000001", "cm-00000000000000000000000002", "wt-00000000000000000000000001"
	now, covered, away := testTime, true, false
	store, service := awayService(t, &now, &covered, &away)
	service.deps.Members = &seatedMembers{fakeMembers: *service.deps.Members.(*fakeMembers), seat: mine, named: true}
	awayUpdate(t, store, now, func(tx *storage.Tx) error {
		at := contract.FormatTime(now)
		for id, seat := range map[string]string{own: mine, theirs: other} {
			r := commitmentRecord{commitmentFields: commitmentFields{Project: project, Owner: commitmentOwner{Seat: seat}, Statement: "Example statement.",
				Tracks: []string{}, CreatedBy: "operator", State: "active", Ladder: commitmentLadder{Stage: "none", ClockStart: at}}}
			r.ID = id
			if err := service.owned.In(tx).PutRecord(commitmentsFamily, []any{project, id}, r); err != nil {
				return err
			}
		}
		w := waitRecord{ID: wait, DeclaredBy: map[string]any{"role": "worker", "seat": other}, DeclaredAt: at, SpellStart: at, State: "open"}
		w.Project, w.Subject = project, waitSubject{Commitment: theirs}
		w.Awaited, w.Reason, w.Deadline = core.WaitAwaited{Kind: "external", Ref: "example:event"}, "Example reason.", contract.FormatTime(now.Add(time.Hour))
		return service.owned.In(tx).PutRecord(waitsFamily, []any{project, wait}, w)
	})
	call := func(tx *storage.Tx, body string) *op.Call {
		return &op.Call{Tx: tx, Now: now, Body: []byte(body), Principal: op.Principal{Kind: op.Session, SessionID: "s-00000000000000000000000001"}}
	}
	commitment := func(id string) string { return `{"commitment":"` + id + `"}` }
	for _, test := range []struct {
		name       string
		capability string // "" when the caller must be admitted
		run        func(tx *storage.Tx) error
	}{
		{"create for its own seat", "", func(tx *storage.Tx) error {
			_, _, err := service.authorizeCreate(call(tx, ""), createRequest{OwnerSeat: mine})
			return err
		}},
		{"create for another seat", "lead", func(tx *storage.Tx) error {
			_, _, err := service.authorizeCreate(call(tx, ""), createRequest{OwnerSeat: other})
			return err
		}},
		{"keep its own", "", func(tx *storage.Tx) error {
			_, _, err := service.authorizeKeep(call(tx, commitment(own)))
			return err
		}},
		{"keep another seat's", "owner", func(tx *storage.Tx) error {
			_, _, err := service.authorizeKeep(call(tx, commitment(theirs)))
			return err
		}},
		{"withdraw another seat's", "lead", func(tx *storage.Tx) error {
			_, _, _, err := service.authorizeWithdraw(call(tx, commitment(theirs)))
			return err
		}},
		{"declare a wait on another seat's", "owner", func(tx *storage.Tx) error {
			_, _, _, err := service.authorizeDeclare(call(tx, ""), &declareRequest{Project: project, Subject: waitSubject{Commitment: theirs},
				Awaited: core.WaitAwaited{Kind: "external", Ref: "example:other"}})
			return err
		}},
		{"clear a wait on another seat's", "owner", func(tx *storage.Tx) error {
			_, _, err := service.authorizeWaitChange(call(tx, `{"project":"`+project+`","id":"`+wait+`"}`), &waitChangeRequest{})
			return err
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := store.View(test.run)
			refusal, refused := errors.AsType[*contract.Refusal](err)
			switch {
			case test.capability == "" && err != nil:
				t.Fatalf("the owner was refused: %v", err)
			case test.capability != "" && (!refused || refusal.Code != contract.CodeForbidden || refusal.Data.(map[string]string)["capability"] != test.capability):
				t.Fatalf("got %v, want forbidden with capability %s", err, test.capability)
			}
		})
	}
}
