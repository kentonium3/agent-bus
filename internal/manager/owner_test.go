package manager

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type roleMembers struct {
	fakeMembers
	holders []core.SessionView
}

func (m *roleMembers) RoleHolders(*storage.Tx, string, string, time.Time) ([]core.SessionView, error) {
	return m.holders, nil
}

func (m *roleMembers) Session(_ *storage.Tx, id string) (core.SessionView, bool, error) {
	for _, holder := range m.holders {
		if holder.ID == id {
			return core.SessionView{ID: id, Project: "example-project", Role: "worker", Seat: holder.Seat}, true, nil
		}
	}
	return core.SessionView{}, false, nil
}

func (m *roleMembers) CurrentLead(*storage.Tx, string, string, time.Time) (bool, error) {
	return false, nil
}

type rolePolicy struct {
	fakePolicy
	limit int
}

func (p *rolePolicy) Role(_ *storage.Tx, _, role string) (core.RoleEntry, bool, error) {
	return core.RoleEntry{Role: role, Limit: p.limit}, true, nil
}

// Risk (FR-016): a role with several holders, or one that allows several,
// owns a commitment, so nobody knows who owes it; or the refusal hides one
// failed condition, names another member's seat to a seated holder, or points
// at the settings file. Admission must also learn that a role owns a
// commitment, paused or not, and stop learning it for another role.
func TestRoleOwnedCommitmentNeedsOneOwner(t *testing.T) {
	const first, second = "s-00000000000000000000000001", "s-00000000000000000000000002"
	seatA, seatB := "example-seat-a", "example-seat-b"
	one := []core.SessionView{{ID: first}}
	two := []core.SessionView{{ID: first, Seat: &seatA}, {ID: second, Seat: &seatB}}
	for _, test := range []struct {
		name    string
		limit   int
		holders []core.SessionView
		caller  op.Principal
		data    map[string]any
		command string
	}{
		{"one owner", 1, one, op.Principal{Kind: op.Operator}, nil, ""},
		{"limit only", 3, nil, op.Principal{Kind: op.Operator}, map[string]any{"limit_not_one": map[string]int{"limit": 3}}, ""},
		{"holders only", 1, two, op.Principal{Kind: op.Operator},
			map[string]any{"occupancy_above_one": map[string][]string{"holders": {first, second}}}, "agent-bus commitment create --owner-seat " + seatA + " --statement <statement>"},
		{"both, from a seated holder", 3, two, op.Principal{Kind: op.Session, SessionID: second},
			map[string]any{"limit_not_one": map[string]int{"limit": 3}, "occupancy_above_one": map[string][]string{"holders": {first, second}}},
			"agent-bus commitment create --owner-seat " + seatB + " --statement <statement>"},
	} {
		t.Run(test.name, func(t *testing.T) {
			now, covered, away := testTime, false, true
			store, service := awayService(t, &now, &covered, &away)
			members := &roleMembers{fakeMembers: *service.deps.Members.(*fakeMembers), holders: test.holders}
			service.deps.Members = members
			service.deps.Policy = &rolePolicy{fakePolicy: *service.deps.Policy.(*fakePolicy), limit: test.limit}
			body := `{"owner_role":"worker","statement":"Example statement.","project":"example-project"}`
			if test.caller.Kind == op.Session {
				body = `{"owner_role":"worker","statement":"Example statement."}`
			}
			err := store.Update(func(tx *storage.Tx) error {
				tx.SetNow(now)
				tx.Change(storage.Change{By: "command", Name: "commitment.create"})
				_, err := service.createCommitment(&op.Call{Tx: tx, Now: now, Principal: test.caller, Body: json.RawMessage(body)})
				return err
			})
			refusal, refused := errors.AsType[*contract.Refusal](err)
			switch {
			case test.data == nil && err != nil:
				t.Fatalf("one holder of a limit-1 role: %v", err)
			case test.data != nil && (!refused || refusal.Code != contract.CodeRoleOwnerAmbiguous ||
				!reflect.DeepEqual(refusal.Data, test.data) || refusal.Command != test.command):
				t.Fatalf("refusal = %#v (%v), want role_owner_ambiguous with %v and command %q", refusal, err, test.data, test.command)
			}
			if err := store.View(func(tx *storage.Tx) error {
				for role, want := range map[string]bool{"worker": test.data == nil, "reviewer": false} {
					owns, err := service.RoleOwnsCommitments(tx, "example-project", role)
					if err != nil || owns != want {
						t.Errorf("%s owns commitments = %t, %v; want %t (the created one is paused: its owner is away)", role, owns, err, want)
					}
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}
