package membership

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Risk guarded (D112, D121; WP03 review): the resume of a rule-retired
// session inside the window is compared with the role's holders only, so a
// seat launch that already reserved the last slot is not counted and two
// starts take one slot. The refusal is the resume decision's own: not_member
// with reason session_retired and the enrol command, with no limit, occupancy
// or source. The role has limit 1 and no holder in either case.
func TestSeatResumeRoomCountsReservations(t *testing.T) {
	retired := exampleTime.Add(time.Hour)
	at := retired.Add(time.Hour)
	const otherSeat, otherConversation = "desk-two", "example-second-conversation"
	workspace := "/example/workspace-two"
	other := seatRecord{RecordMeta: storage.RecordMeta{ID: otherSeat}, State: "vacant",
		seatConfiguration: seatConfiguration{Project: exampleProject, Role: "worker", Machine: "example", Backend: "terminal", Provider: "claude_code", Workspace: &workspace}}
	refused := func(t *testing.T, err error, conversation string) {
		t.Helper()
		r := requireRefusal(t, err, contract.CodeNotMember, true)
		want := map[string]any{"reason": "session_retired"}
		if command := core.EnrolCommand(conversation, exampleProject, "worker"); !reflect.DeepEqual(r.Data, want) || r.Command != command {
			t.Fatalf("refusal data = %#v, command = %q; want %v and %q", r.Data, r.Command, want, command)
		}
	}

	t.Run("resume into a full role", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", retired)
		// Another seat's new launch holds the slot until its deadline.
		digest := sha256.Sum256([]byte(restartProof))
		reserved := other
		reserved.State = "starting"
		reserved.Reservation = &seatLaunch{seatLaunchView: seatLaunchView{ID: exampleID('l', 2), Conversation: otherConversation, Mode: "new",
			ReservedAt: contract.FormatTime(retired), Deadline: contract.FormatTime(at.Add(time.Minute)), Dispatch: "outstanding", Process: "unknown"},
			Launcher: seatOperator.CredentialID, Proof: hex.EncodeToString(digest[:])}
		mustUpdate(t, f.store, exampleTime, func(tx *storage.Tx) error { return f.s.saveSeat(tx, reserved) })
		_, err := f.start("resume", at)
		refused(t, err, exampleConversation)
		f.requireVacant()
	})

	t.Run("two rule-retired resumes race for the last slot", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", retired)
		policies := f.s.deps.Policies.(*fakePolicies)
		current := policies.CurrentFunc
		policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
			view, ok, err := current(tx, project)
			view.Expiry.LaunchJoinSeconds = 60
			return view, ok, err
		}
		// A second seat with its own rule-retired session in the window.
		agent := f.register(6, "example", "claude_code")
		session := seedResumeSession(t, f.s, f.store, 2, agent, "worker", otherConversation, "retired", "rule", retired)
		seat, conversation, launch := otherSeat, otherConversation, exampleID('l', 2)
		mustUpdate(t, f.store, exampleTime, func(tx *storage.Tx) error {
			r := readSession(t, f.s, tx, session)
			r.Seat = &seat
			if err := f.s.saveSession(tx, &r); err != nil {
				return err
			}
			vacant := other
			vacant.ConversationRef = &conversation
			if err := f.s.saveSeat(tx, vacant); err != nil {
				return err
			}
			return f.s.saveIntent(tx, &intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 8)}, State: intentJoined,
				Principal: intentPrincipal{Agent: agent, Base: exampleID('c', 6)}, ConversationRef: conversation,
				Hat: f.s.deps.Hat, Origin: f.s.deps.Origin, Scope: &core.IntentScope{Project: exampleProject, Role: "worker"},
				Choices: []intentChoice{}, Deadline: contract.FormatTime(exampleTime), LaunchID: &launch, BearerSHA256: exampleJoinHash, Session: &session})
		})
		if first, err := f.start("resume", at); err != nil || first.Disposition != "resume" || first.Launch == nil {
			t.Fatalf("the first resume = %+v, %v; want the last slot reserved", first, err)
		}
		digest := sha256.Sum256([]byte(restartProof))
		_, err := callMembership(t, f.store, seatOperator, at, f.s.startSeat,
			map[string]any{"seat": otherSeat, "mode": "resume", "launch_proof_sha256": hex.EncodeToString(digest[:])})
		refused(t, err, otherConversation)
		mustView(t, f.store, func(tx *storage.Tx) error {
			if r, err := f.s.seat(tx, otherSeat); err != nil || r.State != "vacant" || r.Reservation != nil {
				t.Fatalf("the refused resume reserved a launch: %+v, %v", r, err)
			}
			return nil
		})
	})
}
