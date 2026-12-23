package membership

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const launchWindow = 30 * time.Second

var admissionOperator = op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 9)}

// admissionStore is the join fixture with a launch window, a mint, and role
// limits the test can change: a role missing from limits has left the policy.
func admissionStore(t *testing.T, limits map[string]int) (*Service, *storage.Store, op.Principal) {
	t.Helper()
	s, store, _ := joinStore(t)
	enableMint(s)
	// A terminal seat takes a claude_code agent on its own machine.
	base := op.Principal{Kind: op.Base, CredentialID: exampleID('c', 2)}
	s.SetWorkspaces(fakeWorkspaces{{base.CredentialID, exampleProject, "example-workspace"}: exampleID('p', 90)})
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) (err error) {
		base.AgentID, err = s.CreateAgent(tx, core.AgentSpec{BaseID: base.CredentialID, Machine: "example", Provider: "claude_code", Model: "example"})
		return err
	})
	s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		return exampleID('c', 11), nil
	}
	s.deps.ClearReadiness = func(*storage.Tx, string) error { return nil }
	policies := s.deps.Policies.(*fakePolicies)
	current := policies.CurrentFunc
	policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
		view, ok, err := current(tx, project)
		view.Expiry.LaunchJoinSeconds = int(launchWindow / time.Second)
		return view, ok, err
	}
	policies.RoleFunc = func(_ *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
		limit, ok := limits[role]
		return core.RoleEntry{Role: role, Limit: limit, Instructions: "Example instructions"}, ok && project == exampleProject, nil
	}
	policies.RolesFunc = func(*storage.Tx) ([]core.ProjectRole, error) {
		var roles []core.ProjectRole
		for _, role := range []string{"reviewer", "worker"} {
			if limit, ok := limits[role]; ok {
				roles = append(roles, core.ProjectRole{Project: exampleProject, Role: role, Limit: limit})
			}
		}
		return roles, nil
	}
	return s, store, base
}

func after(seconds int) time.Time { return exampleTime.Add(time.Duration(seconds) * time.Second) }

func launchProof(seat string) string { return strings.Repeat("A", 42-len(seat)) + "-" + seat }

// reserve configures a worker seat for the fixture agent's machine and starts
// it new at second n.
func reserve(t *testing.T, s *Service, store *storage.Store, seat string, n int) (*seatLaunchView, error) {
	t.Helper()
	if _, err := callMembership(t, store, admissionOperator, after(n), s.configureSeat, map[string]any{
		"seat": seat, "project": exampleProject, "role": "worker", "machine": "example",
		"backend": "terminal", "provider": "claude_code", "workspace": "/example",
	}); err != nil {
		t.Fatal(err)
	}
	result, err := callMembership(t, store, admissionOperator, after(n), s.startSeat, map[string]any{
		"seat": seat, "mode": "new", "launch_proof_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(launchProof(seat)))),
	})
	if err != nil {
		return nil, err
	}
	return result.Data.(seatStartResult).Launch, nil
}

func hashOf(n int) string { return fmt.Sprintf("%064x", n) }

// redeem sends the launched conversation's join at second n.
func redeem(t *testing.T, s *Service, store *storage.Store, base op.Principal, seat string, launch *seatLaunchView, n int) (contract.Result, error) {
	t.Helper()
	return callMembership(t, store, base, after(n), s.join, map[string]any{"schema_version": 1, "conversation_ref": launch.Conversation,
		"bearer_sha256": hashOf(len(seat) * 1000), "launch_id": launch.ID, "launch_proof": launchProof(seat)})
}

// admit joins the worker role from a fresh conversation at second n and
// acknowledges it one second later.
func admit(t *testing.T, s *Service, store *storage.Store, base op.Principal, n int) (contract.Result, error) {
	t.Helper()
	result, err := callMembership(t, store, base, after(n), s.join, map[string]any{"schema_version": 1,
		"conversation_ref": fmt.Sprintf("example-conv-%d", n), "bearer_sha256": hashOf(n),
		"project": exampleProject, "role": "worker", "workspace_ref": "example-workspace"})
	if err != nil {
		t.Fatalf("join at %d: %v", n, err)
	}
	return acknowledgeAt(t, s, store, base, result, n+1)
}

func acknowledgeAt(t *testing.T, s *Service, store *storage.Store, base op.Principal, joined contract.Result, n int) (contract.Result, error) {
	t.Helper()
	data := joined.Data.(joinData)
	if data.Intent.State != intentAck {
		t.Fatalf("join = %+v, want a presented policy", data)
	}
	return callMembership(t, store, base, after(n), s.acknowledge, ackRequest(data.Intent.ID))
}

func requireComparison(t *testing.T, err error, code contract.Code, committing bool, want map[string]any) *contract.Refusal {
	t.Helper()
	r := requireRefusal(t, err, code, committing)
	data, _ := r.Data.(map[string]any)
	for name, value := range maps.All(want) {
		if data[name] != value {
			t.Fatalf("refusal data = %#v, want %s = %v", r.Data, name, value)
		}
	}
	return r
}

func full(limit, occupancy int) map[string]any {
	return map[string]any{"limit": limit, "occupancy": occupancy, "source": "admin_settings"}
}

func readSeat(t *testing.T, s *Service, store *storage.Store, id string) seatRecord {
	t.Helper()
	var r seatRecord
	mustView(t, store, func(tx *storage.Tx) (err error) {
		r, err = s.seat(tx, id)
		return err
	})
	return r
}

// Owner of vector entry-admission (D112): each named case of the vector is a
// subtest here, and each keeps its own risk beside the function that runs it.
func TestSeatEntryAdmission(t *testing.T) {
	reservationHoldsASlotOnlyUntilItsLaunchDeadline(t)
	entryCase(t, "retained-slot", loweredLimitSparesHoldersAndStopsAdditions)
	entryCase(t, "late-redemption-removed-role", roleThatLeftThePolicyIsFull)
	entryCase(t, "retired-resume-slot-taken", retiredResumeAfterItsSlotWasTaken)
	entryCase(t, "two-holders-limit-two", limitOfTwoAdmitsTwoHolders)
}

// Risk (FR-015): a limit above the built-in 1 is not honoured, so a role the
// file gives two holders admits one, or a third. With a limit of 2 two
// conversations join and hold the role, a third gets a menu with no worker
// choice, and a new seat for the role reserves nothing.
func limitOfTwoAdmitsTwoHolders(t *testing.T) {
	s, store, base := admissionStore(t, map[string]int{"worker": 2})
	for _, n := range []int{0, 2} {
		if _, err := admit(t, s, store, base, n); err != nil {
			t.Fatalf("holder joining at %d: %v", n, err)
		}
	}
	joined, err := callMembership(t, store, base, after(4), s.join, map[string]any{"schema_version": 1,
		"conversation_ref": "example-conv-third", "bearer_sha256": hashOf(4), "project": exampleProject, "role": "worker", "workspace_ref": "example-workspace"})
	if err != nil {
		t.Fatal(err)
	}
	menu := joined.Data.(joinData)
	if menu.Intent.State != intentAvailable || len(menu.FullRoles) != 1 || menu.FullRoles[0].Role != "worker" ||
		menu.FullRoles[0].Limit != 2 || menu.FullRoles[0].Holders != 2 {
		t.Fatalf("a third join = %+v", menu)
	}
	_, err = reserve(t, s, store, "seat-a", 5)
	requireComparison(t, err, contract.CodeChoiceRequired, false, full(2, 2))
	if r := readSeat(t, s, store, "seat-a"); r.Reservation != nil || r.State != "vacant" {
		t.Fatalf("the refused start reserved a launch: %+v", r)
	}
}

// Risk (promise to mission B): once another session holds the slot a
// rule-retired session released, starting its seat to resume it is answered
// with the comparison, or reserves a launch that can never redeem. The start
// keeps mission B's refusal and reserves nothing.
//
// Red until a seat start relays mission B's refusal: today it answers
// state_conflict for every retired session (resumeSeat reads gone sessions
// only). The relay is the seat entry mission's parked entry-restart work.
func retiredResumeAfterItsSlotWasTaken(t *testing.T) {
	s, store, base := admissionStore(t, map[string]int{"worker": 1})
	seat, conversation, workspace, launch := "seat-a", "example-conv-seated", "/example", exampleID('l', 1)
	retired := seedResumeSession(t, s, store, 1, base.AgentID, "worker", conversation, "retired", "rule", exampleTime)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, retired)
		r.Seat = &seat
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		if err := s.saveSeat(tx, seatRecord{RecordMeta: storage.RecordMeta{ID: seat}, State: "vacant", ConversationRef: &conversation,
			seatConfiguration: seatConfiguration{Project: exampleProject, Role: "worker", Machine: "example", Backend: "terminal", Provider: "claude_code", Workspace: &workspace}}); err != nil {
			return err
		}
		return s.saveIntent(tx, &intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 7)}, State: intentJoined,
			Principal: intentPrincipal{Agent: base.AgentID, Base: base.CredentialID}, ConversationRef: conversation,
			Hat: s.deps.Hat, Origin: s.deps.Origin, Scope: &core.IntentScope{Project: exampleProject, Role: "worker"},
			Choices: []intentChoice{}, Deadline: contract.FormatTime(exampleTime), LaunchID: &launch, BearerSHA256: exampleJoinHash, Session: &retired})
	})
	if _, err := admit(t, s, store, base, 1); err != nil {
		t.Fatalf("another session taking the released slot: %v", err)
	}
	_, err := callMembership(t, store, admissionOperator, after(3), s.startSeat, map[string]any{
		"seat": seat, "mode": "resume", "launch_proof_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(launchProof(seat)))),
	})
	var r *contract.Refusal
	if !errors.As(err, &r) || r.Code != contract.CodeNotMember {
		t.Fatalf("the start = %#v, %v; want not_member", r, err)
	}
	data, _ := r.Data.(map[string]any)
	_, limit := data["limit"]
	_, count := data["occupancy"]
	_, source := data["source"]
	if data["reason"] != "session_retired" || limit || count || source {
		t.Fatalf("refusal data = %#v, want the reason session_retired and no comparison", r.Data)
	}
	if got := readSeat(t, s, store, seat); got.Reservation != nil || got.State != "vacant" {
		t.Fatalf("the refused start reserved a launch: %+v", got)
	}
}

// Risk (FR-014, SC-004): lowering a limit below the number of holders removes
// one, or lets another in. With two holders and a limit lowered to 1, the away
// holder rejoins, the gone holder's seat is reserved and redeemed for its
// resume, and a new conversation gets a menu with no worker choice.
func loweredLimitSparesHoldersAndStopsAdditions(t *testing.T) {
	s, store, base := admissionStore(t, map[string]int{"worker": 1})
	seat, conversation, workspace, launch := "seat-a", "example-conv-seated", "/example", exampleID('l', 1)
	lapsed := after(10)
	away := seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, "away", "", lapsed)
	gone := seedResumeSession(t, s, store, 2, base.AgentID, "worker", conversation, "gone", "", lapsed)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, gone)
		r.Seat = &seat
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		if err := s.saveSeat(tx, seatRecord{RecordMeta: storage.RecordMeta{ID: seat}, State: "vacant", ConversationRef: &conversation,
			seatConfiguration: seatConfiguration{Project: exampleProject, Role: "worker", Machine: "example", Backend: "terminal", Provider: "claude_code", Workspace: &workspace}}); err != nil {
			return err
		}
		return s.saveIntent(tx, &intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 7)}, State: intentJoined,
			Principal: intentPrincipal{Agent: base.AgentID, Base: base.CredentialID}, ConversationRef: conversation,
			Hat: s.deps.Hat, Origin: s.deps.Origin, Scope: &core.IntentScope{Project: exampleProject, Role: "worker"},
			Choices: []intentChoice{}, Deadline: contract.FormatTime(exampleTime), LaunchID: &launch, BearerSHA256: exampleJoinHash, Session: &gone})
	})

	if _, err := callMembership(t, store, continuityPrincipal(base, away), after(20), s.join, continuityJoin(exampleConversation)); err != nil {
		t.Fatalf("the away holder's rejoin: %v", err)
	}
	started, err := callMembership(t, store, admissionOperator, after(21), s.startSeat, map[string]any{
		"seat": seat, "mode": "resume", "launch_proof_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(launchProof(seat)))),
	})
	if err != nil {
		t.Fatalf("the gone holder's seat resume: %v", err)
	}
	reservation := started.Data.(seatStartResult).Launch
	body := continuityJoin(conversation)
	body["launch_id"], body["launch_proof"] = reservation.ID, launchProof(seat)
	if _, err := callMembership(t, store, continuityPrincipal(base, gone), after(22), s.join, body); err != nil {
		t.Fatalf("the gone holder's redemption: %v", err)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		for _, id := range []string{away, gone} {
			if r := readSession(t, s, tx, id); !r.live() {
				t.Fatalf("holder %s = %s, want live", id, r.State)
			}
		}
		return nil
	})

	joined, err := callMembership(t, store, base, after(23), s.join, map[string]any{"schema_version": 1,
		"conversation_ref": "example-conv-new", "bearer_sha256": hashOf(23), "project": exampleProject, "role": "worker", "workspace_ref": "example-workspace"})
	if err != nil {
		t.Fatal(err)
	}
	menu := joined.Data.(joinData)
	if menu.Intent.State != intentAvailable || len(menu.FullRoles) != 1 || menu.FullRoles[0].Role != "worker" ||
		menu.FullRoles[0].Limit != 1 || menu.FullRoles[0].Holders != 2 {
		t.Fatalf("a new join above the lowered limit = %+v", menu)
	}
}

// Risk (AD-2, R-13 B3): an ordinary join takes a slot that a launch has
// reserved; or a launch that never binds holds the slot for good; or a late
// redemption is admitted into a full role, or is refused in a way that loses
// the launch. The reservation counts until its stored deadline and not after,
// though its timer was never applied. The late redemption is refused
// role_full with nothing changed, and succeeds once the slot is free. While
// the reservation is expired its conversation still cannot join without it.
func reservationHoldsASlotOnlyUntilItsLaunchDeadline(t *testing.T) {
	s, store, base := admissionStore(t, map[string]int{"worker": 1})
	launch, err := reserve(t, s, store, "seat-a", 0)
	if err != nil {
		t.Fatal(err)
	}
	entryCase(t, "reserved-slot", func(t *testing.T) {
		_, err := admit(t, s, store, base, 1)
		requireComparison(t, err, contract.CodeChoiceRequired, true, full(1, 1))
		if r := readSeat(t, s, store, "seat-a"); r.State != "starting" || r.Reservation == nil || r.Reservation.ID != launch.ID {
			t.Fatalf("the refused join changed the reservation: %+v", r)
		}
	})
	var holder contract.Result
	entryCase(t, "expired-reservation", func(t *testing.T) {
		var err error
		holder, err = admit(t, s, store, base, 31)
		if err != nil {
			t.Fatalf("a join after the launch deadline: %v", err)
		}
		_, err = callMembership(t, store, base, after(33), s.join, map[string]any{"schema_version": 1, "conversation_ref": launch.Conversation,
			"bearer_sha256": hashOf(33), "project": exampleProject, "role": "reviewer", "workspace_ref": "example-workspace"})
		if r := requireRefusal(t, err, contract.CodeStateConflict, false); r.Data != nil {
			t.Fatalf("an ordinary join in the reserved conversation = %#v", r)
		}
	})
	entryCase(t, "late-redemption-full", func(t *testing.T) {
		before := generation(t, store)
		_, err := redeem(t, s, store, base, "seat-a", launch, 34)
		want := full(1, 1)
		want["reason"], want["seat"] = "role_full", "seat-a"
		if r := requireComparison(t, err, contract.CodeStateConflict, false, want); r.Command != "agent-bus seat status --seat seat-a" {
			t.Fatalf("late redemption command = %q", r.Command)
		}
		if generation(t, store) != before {
			t.Fatal("the refused redemption changed the store")
		}
	})
	entryCase(t, "late-redemption-room", func(t *testing.T) {
		mustUpdate(t, store, after(35), func(tx *storage.Tx) error {
			r := readSession(t, s, tx, holder.Data.(map[string]any)["session"].(core.SessionView).ID)
			r.State = "left"
			return s.saveSession(tx, &r)
		})
		joined, err := redeem(t, s, store, base, "seat-a", launch, 36)
		if err != nil {
			t.Fatalf("the same launch once the slot is free: %v", err)
		}
		if _, err := acknowledgeAt(t, s, store, base, joined, 37); err != nil {
			t.Fatal(err)
		}
		if r := readSeat(t, s, store, "seat-a"); r.BoundSession == nil {
			t.Fatalf("the redeemed launch is not bound: %+v", r)
		}
	})
}

// Risk (review guidance 3): two launches, both past their deadlines, are
// redeemed while one slot is free, and both are minted. Each redemption is
// compared again in the transaction that mints, so the second is refused with
// the comparison and its seat stays unbound.
func TestTwoLateRedemptionsCannotShareTheLastSlot(t *testing.T) {
	s, store, base := admissionStore(t, map[string]int{"worker": 1})
	a, err := reserve(t, s, store, "seat-a", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = reserve(t, s, store, "seat-bb", 1)
	requireComparison(t, err, contract.CodeChoiceRequired, false, full(1, 1))
	b, err := reserve(t, s, store, "seat-bb", 31)
	if err != nil {
		t.Fatalf("a reservation after the first one's deadline: %v", err)
	}
	first, err := redeem(t, s, store, base, "seat-a", a, 70)
	if err != nil {
		t.Fatal(err)
	}
	second, err := redeem(t, s, store, base, "seat-bb", b, 71)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acknowledgeAt(t, s, store, base, first, 72); err != nil {
		t.Fatal(err)
	}
	_, err = acknowledgeAt(t, s, store, base, second, 73)
	requireComparison(t, err, contract.CodeStateConflict, false, full(1, 1))
	if r := readSeat(t, s, store, "seat-bb"); r.BoundSession != nil {
		t.Fatalf("the second redemption was bound: %+v", r)
	}
}

// Risk (promise to missions B and C): a role removed from the policy still
// admits the launch reserved for it. It counts as full with no holder, and the
// command names the returned seat.
func roleThatLeftThePolicyIsFull(t *testing.T) {
	limits := map[string]int{"worker": 1}
	s, store, base := admissionStore(t, limits)
	launch, err := reserve(t, s, store, "seat-a", 0)
	if err != nil {
		t.Fatal(err)
	}
	delete(limits, "worker")
	_, err = redeem(t, s, store, base, "seat-a", launch, 31)
	want := full(0, 0)
	want["reason"], want["seat"] = "role_full", "seat-a"
	if r := requireComparison(t, err, contract.CodeStateConflict, false, want); r.Command != "agent-bus seat status --seat seat-a" {
		t.Fatalf("command = %q", r.Command)
	}
}

// Risk (promise to mission C): a seat whose session was retired past the
// resume window restarts new in a role with limit 1, and the retired session
// still counts, so the restart is refused; or the fresh conversation does not
// count, so a second seat takes the same slot.
func TestPastWindowRestartCountsOnlyTheFreshConversation(t *testing.T) {
	s, store, base := admissionStore(t, map[string]int{"worker": 1})
	retired := seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, "retired", "rule", exampleTime.Add(-ResumeWindow-time.Hour))
	seat := "seat-a"
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, retired)
		r.Seat = &seat
		return s.saveSession(tx, &r)
	})
	if _, err := reserve(t, s, store, seat, 0); err != nil {
		t.Fatalf("the restart with a fresh conversation: %v", err)
	}
	_, err := reserve(t, s, store, "seat-bb", 1)
	requireComparison(t, err, contract.CodeChoiceRequired, false, full(1, 1))
}

// Risk (review round 1, F1): a session retired by rule rejoins inside the
// resume window and takes the slot its former seat has since reserved for a
// new conversation, so that launch can never redeem. Only a reservation that
// resumes this same session is left out of its comparison.
func TestRetiredRejoinCannotTakeItsSeatsNewReservation(t *testing.T) {
	s, store, base := admissionStore(t, map[string]int{"worker": 1})
	retired := seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, "retired", "rule", exampleTime)
	seat := "seat-a"
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, retired)
		r.Seat = &seat
		return s.saveSession(tx, &r)
	})
	launch, err := reserve(t, s, store, seat, 1)
	if err != nil {
		t.Fatalf("the start with a new conversation: %v", err)
	}
	_, err = callMembership(t, store, continuityPrincipal(base, retired), after(2), s.join, continuityJoin(exampleConversation))
	requireSessionRetired(t, err, "worker", false)
	if _, err := redeem(t, s, store, base, seat, launch, 3); err != nil {
		t.Fatalf("the reserved launch after the refused rejoin: %v", err)
	}
}

type ownedRoles struct {
	*fakeLeadHook
	owns bool
}

func (o ownedRoles) RoleOwnsCommitments(*storage.Tx, string, string) (bool, error) {
	return o.owns, nil
}

// Risk (FR-016): a role that owns commitments gets a second holder when its
// limit is raised, and its commitments lose their one owner. Additions are
// held at 1 while it owns any, and follow the setting once it owns none.
func TestRoleOwningCommitmentsAdmitsOne(t *testing.T) {
	s, store, base := admissionStore(t, map[string]int{"worker": 2})
	hook := &ownedRoles{&fakeLeadHook{}, true}
	s.deps.LeadHook = hook
	seedResumeSession(t, s, store, 1, base.AgentID, "worker", exampleConversation, "idle", "", after(3600))
	_, err := admit(t, s, store, base, 1)
	requireComparison(t, err, contract.CodeChoiceRequired, true, full(1, 1))
	hook.owns = false
	if _, err := admit(t, s, store, base, 3); err != nil {
		t.Fatalf("a join once the role owns no commitment: %v", err)
	}
}
