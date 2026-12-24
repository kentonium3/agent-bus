package membership

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type seatGrantFixture struct {
	t     *testing.T
	s     *Service
	store *storage.Store
	owner *storage.Owned
	base  op.Principal
	at    time.Time
}

// seatGrantStore wires membership to the real governance service, with a
// claude_code agent on the seat's machine and room for three leads.
func seatGrantStore(t *testing.T) *seatGrantFixture {
	t.Helper()
	s, store, owner, _, _ := wireScopeApprovalTest(t)
	policies := s.deps.Policies.(*fakePolicies)
	gov := policies.Policies.(*governance.Service)
	gov.SetSeats(s)
	s.SetSeatGrants(gov)
	s.deps.ClearReadiness = func(*storage.Tx, string) error { return nil }
	role := policies.RoleFunc
	policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
		entry, ok, err := role(tx, project, name)
		entry.Limit = 3
		return entry, ok, err
	}
	base := op.Principal{Kind: op.Base, CredentialID: exampleID('c', 5)}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		var err error
		base.AgentID, err = s.CreateAgent(tx, core.AgentSpec{BaseID: base.CredentialID, Machine: "example", Provider: "claude_code", Model: "example"})
		return err
	})
	return &seatGrantFixture{t: t, s: s, store: store, owner: owner, base: base, at: exampleTime}
}

func (f *seatGrantFixture) call(p op.Principal, handler func(*op.Call) (contract.Result, error), body map[string]any) (contract.Result, error) {
	f.t.Helper()
	f.at = f.at.Add(time.Second)
	return callMembership(f.t, f.store, p, f.at, handler, body)
}

func (f *seatGrantFixture) configure(with map[string]any) map[string]any {
	f.t.Helper()
	result, err := f.call(seatOperator, f.s.configureSeat, seatBody("desk", with))
	if err != nil {
		f.t.Fatalf("configure %v: %v", with, err)
	}
	return seatData(f.t, result)
}

const seatGrantProof = "example-launch-proof"

func (f *seatGrantFixture) start(mode string) (seatLaunchView, error) {
	f.t.Helper()
	digest := sha256.Sum256([]byte(seatGrantProof))
	result, err := f.call(seatOperator, f.s.startSeat, map[string]any{"seat": "desk", "mode": mode, "launch_proof_sha256": hex.EncodeToString(digest[:])})
	if err != nil {
		return seatLaunchView{}, err
	}
	return *result.Data.(seatStartResult).Launch, nil
}

func (f *seatGrantFixture) join(body map[string]any) joinData {
	f.t.Helper()
	body["schema_version"], body["bearer_sha256"] = 1, exampleJoinHash
	result, err := f.call(f.base, f.s.join, body)
	if err != nil {
		f.t.Fatalf("join %v: %v", body, err)
	}
	return result.Data.(joinData)
}

type storedGrant struct {
	ID, State  string
	Kind       string
	BoundTo    string `json:"bound_to"`
	ApprovedBy string `json:"approved_by"`
	Basis      *struct {
		Seat       string
		LaunchID   string `json:"launch_id"`
		ApprovedAt string `json:"approved_at"`
	}
}

// grants lists the stored join approvals.
func (f *seatGrantFixture) grants() []storedGrant {
	f.t.Helper()
	var grants []storedGrant
	mustView(f.t, f.store, func(tx *storage.Tx) error {
		return f.owner.In(tx).Scan("approvals", nil, func(_ []any, raw []byte) error {
			var grant storedGrant
			if err := json.Unmarshal(raw, &grant); err != nil || grant.Kind != "intent" {
				return err // a workspace mapping is not a join approval
			}
			grants = append(grants, grant)
			return nil
		})
	})
	return grants
}

// admit starts the seat new, joins its launch and acknowledges: the whole
// admission with no operator step. It returns the launch and the intent.
func (f *seatGrantFixture) admit() (seatLaunchView, joinData) {
	f.t.Helper()
	launch, err := f.start("new")
	if err != nil {
		f.t.Fatalf("start new: %v", err)
	}
	joined := f.join(map[string]any{"conversation_ref": launch.Conversation, "launch_id": launch.ID, "launch_proof": seatGrantProof})
	if joined.Intent.State != intentAck || len(joined.Choices) != 1 || joined.Choices[0].Approver != "agent" {
		f.t.Fatalf("the launch-bound join asked a question: %+v", joined)
	}
	if result, err := f.call(f.base, f.s.acknowledge, ackRequest(joined.Intent.ID)); err != nil || result.Data.(map[string]any)["session"] == nil {
		f.t.Fatalf("acknowledge = %+v, %v", result, err)
	}
	return launch, joined
}

// Risk guarded (quickstart 6, AD-3, Directive 6): an approval role is admitted
// on a seat the operator never approved, a seat's approval reaches a
// conversation the seat does not own, the grant is not governance's ordinary
// one, or an identity past its window resumes on the standing approval.
// Owner of vector entry-role-grant.
func TestSeatRoleApprovalGrant(t *testing.T) {
	entryCase(t, "approved", func(t *testing.T) {
		f := seatGrantStore(t)
		approval := f.configure(map[string]any{"workspace": "/example", "role_approval": true, "conversation_ref": "conversation-c"})["role_approval"].(map[string]any)
		launch, joined := f.admit()
		grants := f.grants()
		if launch.Conversation != "conversation-c" || len(grants) != 1 {
			t.Fatalf("launch %+v, grants %+v", launch, grants)
		}
		grant := grants[0]
		if grant.ID[0] != 'p' || grant.BoundTo != joined.Intent.ID || grant.State != "consumed" || grant.ApprovedBy != approval["by"] ||
			grant.ApprovedBy != seatOperator.CredentialID || grant.Basis == nil || grant.Basis.Seat != "desk" || grant.Basis.LaunchID != launch.ID ||
			grant.Basis.ApprovedAt != approval["at"] {
			t.Fatalf("grant = %+v (basis %+v), approval %v", grant, grant.Basis, approval)
		}
	})
	entryCase(t, "unapproved", func(t *testing.T) {
		f := seatGrantStore(t)
		f.configure(map[string]any{"workspace": "/example"})
		_, err := f.start("new")
		refusal := requireRefusal(t, err, contract.CodeChoiceRequired, false)
		choices := refusal.Data.(map[string]any)["choices"].([]intentChoice)
		if len(choices) != 2 || choices[0].Command == nil || (*choices[0].Command)[:len("agent-bus session join ")] != "agent-bus session join " {
			t.Fatalf("choices = %+v", choices)
		}
		if stored := storedSeat(t, f.s, f.store, "desk"); stored["reservation"] != nil || len(f.grants()) != 0 {
			t.Fatalf("an unapproved start left a launch or a grant: %v, %v", stored, f.grants())
		}
	})
	entryCase(t, "scope", func(t *testing.T) {
		f := seatGrantStore(t)
		f.configure(map[string]any{"workspace": "/example", "role_approval": true})
		launch, err := f.start("new")
		if err != nil {
			t.Fatal(err)
		}
		// Another conversation for the role gets no seat grant, with or without
		// the seat's launch named. It waits for the ordinary operator approval.
		other := f.join(map[string]any{"conversation_ref": "another-conversation", "project": exampleProject, "role": "lead", "workspace_ref": "example-workspace"})
		_, err = f.call(f.base, f.s.join, map[string]any{"schema_version": 1, "bearer_sha256": exampleJoinHash,
			"conversation_ref": "another-conversation", "launch_id": launch.ID, "launch_proof": seatGrantProof})
		requireRefusal(t, err, contract.CodeStateConflict, false)
		if other.Intent.State == intentAck || other.Intent.State == intentJoined || len(f.grants()) != 0 {
			t.Fatalf("another conversation was admitted on the seat approval: %+v, grants %+v", other.Intent, f.grants())
		}
		// Governance itself refuses a request that is not the seat's launch.
		gov := f.s.deps.SeatGrants.(*governance.Service)
		mustUpdate(t, f.store, f.at, func(tx *storage.Tx) error {
			scope := core.IntentScope{Project: exampleProject, Role: "lead"}
			for _, wrong := range [][3]string{{launch.ID, "another-conversation", "lead"}, {exampleID('l', 9), launch.Conversation, "lead"}, {launch.ID, launch.Conversation, "worker"}} {
				scope.Role = wrong[2]
				if id, err := gov.IssueSeatGrant(tx, exampleID('j', 9), "desk", wrong[0], wrong[1], scope, f.at); id != "" || err != nil {
					t.Errorf("governance granted %v: %q, %v", wrong, id, err)
				}
			}
			return nil
		})
	})
	// Codex WP05 round 1 finding 5: the predecessor's grant is consumed and
	// bound to its own intent, so copying it sends an approved in-window resume
	// back to the operator. The resume gets its own seat grant; an identity
	// past its window gets none.
	entryCase(t, "resume", func(t *testing.T) {
		for _, expired := range []bool{false, true} {
			f := seatGrantStore(t)
			f.s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) { return exampleID('c', 11), nil }
			f.configure(map[string]any{"workspace": "/example", "role_approval": true})
			launch, _ := f.admit()
			bound := storedSeat(t, f.s, f.store, "desk")["bound_session"].(string)
			if _, err := f.call(seatOperator, f.s.stopSeat, map[string]any{"seat": "desk", "launch_id": launch.ID, "hold_epoch": 0, "dispatch": "completed", "process": "absent", "bound_session": bound}); err != nil {
				t.Fatal(err)
			}
			resumed, err := f.start("resume")
			if err != nil {
				t.Fatal(err)
			}
			if expired {
				// Gone retires by rule after seven days; the resume window is seven more.
				f.at = f.at.Add(15 * 24 * time.Hour)
			}
			session := op.Principal{Kind: op.Session, AgentID: f.base.AgentID, CredentialID: exampleID('c', 6), SessionID: bound}
			result, err := f.call(session, f.s.join, map[string]any{"schema_version": 1, "bearer_sha256": exampleOtherHash,
				"conversation_ref": resumed.Conversation, "launch_id": resumed.ID, "launch_proof": seatGrantProof})
			grants := f.grants()
			if expired {
				if requireRefusal(t, err, contract.CodeNotMember, true); len(grants) != 1 {
					t.Fatalf("an identity past its window was granted: %+v", grants)
				}
				continue
			}
			if err != nil {
				t.Fatal(err)
			}
			joined := result.Data.(joinData)
			i := slices.IndexFunc(grants, func(g storedGrant) bool { return g.BoundTo == joined.Intent.ID })
			if joined.Intent.State != intentJoined || len(grants) != 2 || i < 0 || grants[i].State != "consumed" || grants[i].Basis.LaunchID != resumed.ID {
				t.Fatalf("the approved resume waits on %s; grants %+v", joined.Intent.State, grants)
			}
			if view := storedSeat(t, f.s, f.store, "desk"); view["bound_session"] != bound {
				t.Fatalf("the resume did not keep the session: %v", view)
			}
		}
	})
	entryCase(t, "expired", func(t *testing.T) {
		f := seatGrantStore(t)
		f.configure(map[string]any{"workspace": "/example", "role_approval": true})
		launch, _ := f.admit()
		// The provider exits; the session passes its window and is retired by rule.
		bound := storedSeat(t, f.s, f.store, "desk")["bound_session"]
		if _, err := f.call(seatOperator, f.s.stopSeat, map[string]any{"seat": "desk", "launch_id": launch.ID, "hold_epoch": 0, "dispatch": "completed", "process": "absent", "bound_session": bound}); err != nil {
			t.Fatal(err)
		}
		mustUpdate(t, f.store, f.at.Add(8*24*time.Hour), func(tx *storage.Tx) error {
			var session sessionRecord
			sessions, err := f.s.sessions(tx, func(r sessionRecord) bool { return r.ConversationRef == launch.Conversation })
			if err != nil || len(sessions) != 1 {
				t.Fatalf("sessions = %+v, %v", sessions, err)
			}
			session = sessions[0]
			return f.s.retire(tx, &session, f.at.Add(8*24*time.Hour), true)
		})
		f.at = f.at.Add(16 * 24 * time.Hour)
		// The old identity neither resumes nor is replaced on the seat approval.
		_, err := f.start("resume")
		requireRefusal(t, err, contract.CodeNotMember, true)
		_, err = f.start("new")
		requireRefusal(t, err, contract.CodeStateConflict, false)
		if len(f.grants()) != 1 {
			t.Fatalf("a refused start issued a grant: %+v", f.grants())
		}
		// A new conversation on the same seat is admitted with a new grant.
		if kept := f.configure(map[string]any{"conversation_ref": "fresh-conversation"}); kept["role_approval"] == nil || kept["session_state"] != nil {
			t.Fatalf("seat after the fresh conversation = %v", kept)
		}
		fresh, joined := f.admit()
		grants := f.grants()
		if fresh.Conversation != "fresh-conversation" || len(grants) != 2 {
			t.Fatalf("launch %+v, grants %+v", fresh, grants)
		}
		for _, grant := range grants {
			if grant.Basis == nil || grant.State != "consumed" || (grant.Basis.LaunchID == fresh.ID) != (grant.BoundTo == joined.Intent.ID) {
				t.Fatalf("grant = %+v (basis %+v)", grant, grant.Basis)
			}
		}
	})
}
