package governance

import (
	"encoding/json"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// seatApprovalStub answers as the seat owner does for one approved seat.
type seatApprovalStub struct{ by string }

func (f *seatApprovalStub) SeatApproval(_ *storage.Tx, seat string) (by, at, launch, conversation string, scope core.IntentScope, err error) {
	if seat != "desk" {
		return
	}
	return f.by, "2026-01-01T00:00:00.000Z", "l-00000000000000000000000001", "conversation-c", core.IntentScope{Project: "example-project", Role: "lead"}, nil
}

// Risk guarded (AD-3): a seat's standing approval must not approve any join
// but the one on that seat's own launch, conversation, project and role, and
// only governance may write the grant. A wrong argument gets no grant, so the
// join falls back to the ordinary operator approval.
func TestIssueSeatGrantBasisAndAuthority(t *testing.T) {
	const intent, launch, operator = "j-00000000000000000000000001", "l-00000000000000000000000001", "c-00000000000000000000000001"
	store := storagetest.TempStore(t, Families(), nil)
	seats := &seatApprovalStub{}
	service := New(store.Owner("governance"), nil, Deps{Seats: seats})
	scope := core.IntentScope{Project: "example-project", Role: "lead"}
	issue := func(seat, launch, conversation string, scope core.IntentScope) (id string) {
		t.Helper()
		if err := store.Update(func(tx *storage.Tx) (err error) {
			tx.SetNow(sampleTime)
			tx.Change(storage.Change{By: "command", Name: "session.join"})
			id, err = service.IssueSeatGrant(tx, intent, seat, launch, conversation, scope, sampleTime)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	unapproved := issue("desk", launch, "conversation-c", scope)
	seats.by = operator
	for name, id := range map[string]string{
		"seat":         issue("other", launch, "conversation-c", scope),
		"launch":       issue("desk", "l-00000000000000000000000002", "conversation-c", scope),
		"conversation": issue("desk", launch, "conversation-d", scope),
		"project":      issue("desk", launch, "conversation-c", core.IntentScope{Project: "other-project", Role: "lead"}),
		"role":         issue("desk", launch, "conversation-c", core.IntentScope{Project: "example-project", Role: "worker"}),
		"approval":     unapproved,
	} {
		if id != "" {
			t.Errorf("a wrong or missing %s got grant %s", name, id)
		}
	}
	id := issue("desk", launch, "conversation-c", scope)
	if err := store.View(func(tx *storage.Tx) error {
		// The join reads the grant as it reads any approval: by its intent.
		grant, found, err := service.Approval(tx, intent)
		want := core.ApprovalView{ID: id, Kind: "intent", BoundTo: intent, ApprovedBy: operator, ApprovedAt: contract.FormatTime(sampleTime), State: "approved", Project: scope.Project, Role: scope.Role}
		if err != nil || !found || grant != want {
			t.Fatalf("grant = %+v (found %t, %v), want %+v", grant, found, err, want)
		}
		var stored map[string]json.RawMessage
		raw, _, err := service.owned.In(tx).Get("approvals", []any{id})
		if err != nil || json.Unmarshal(raw, &stored) != nil || string(stored["basis"]) != `{"approved_at":"2026-01-01T00:00:00.000Z","launch_id":"`+launch+`","seat":"desk"}` {
			t.Fatalf("stored basis = %s (%v)", stored["basis"], err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
