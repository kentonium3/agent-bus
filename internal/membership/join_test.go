package membership

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const exampleConversation = "example-conversation"

func TestSeatPrincipalPropagatesAgentDecodeError(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('a', 1)
	seat := seatRecord{seatConfiguration: seatConfiguration{Machine: "example-machine", Provider: "codex"}}
	seedPartialRecord(t, s, store, "agents", []any{id}, `{"machine":"example-machine","provider":"codex","capabilities_declared":true}`)
	mustView(t, store, func(tx *storage.Tx) error {
		// Catch seat_join accepting the matching partial agent or masking its decode error as a refusal.
		requireDecodeTypeError(t, s.seatPrincipal(tx, seat, id, ""), "capabilities_declared")
		return nil
	})
}

const exampleJoinHash = "0000000000000000000000000000000000000000000000000000000000000015"
const exampleOtherHash = "0000000000000000000000000000000000000000000000000000000000000016"

func joinStore(t *testing.T, extraFamilies ...storage.Family) (*Service, *storage.Store, op.Principal) {
	t.Helper()
	s, store := sessionStore(t, extraFamilies...)
	s.deps.Origin, s.deps.Hat = "https://bus.example.test", "example"
	s.deps.Credentials = &fakeCredentials{
		HashTakenFunc: func(*storage.Tx, string) (bool, error) { return false, nil },
	}
	s.deps.Policies = &fakePolicies{
		CurrentFunc: func(_ *storage.Tx, project string) (core.PolicyView, bool, error) {
			return core.PolicyView{RoleDigests: map[string]string{
				"lead": exampleJoinHash, "reviewer": exampleJoinHash, "worker": exampleJoinHash,
			}, Expiry: core.Expiry{JoinIntentSeconds: 100, SessionLeaseSeconds: 60, RetirementSeconds: 604800}}, project == exampleProject, nil
		},
		RoleFunc: func(_ *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
			return core.RoleEntry{Role: role, Limit: 1, Instructions: "Example instructions", NeedsApproval: role == "lead"},
				project == exampleProject && slices.Contains([]string{"lead", "reviewer", "worker"}, role), nil
		},
		RolesFunc: func(*storage.Tx) ([]core.ProjectRole, error) {
			return []core.ProjectRole{{Project: exampleProject, Role: "lead", Limit: 1, NeedsApproval: true},
				{Project: exampleProject, Role: "reviewer", Limit: 1}, {Project: exampleProject, Role: "worker", Limit: 1}}, nil
		},
	}
	s.SetEffective(fakeEffective(func(tx *storage.Tx, project, role, _ string, _ time.Time) (core.PolicyView, bool, error) {
		policy, ok, err := s.deps.Policies.Current(tx, project)
		if err != nil || !ok {
			return core.PolicyView{}, false, err
		}
		entry, hasRole, err := s.deps.Policies.Role(tx, project, role)
		return core.PolicyView{Digest: policy.RoleDigests[role], Role: entry, Expiry: policy.Expiry}, hasRole, err
	}))
	p := op.Principal{Kind: op.Base, CredentialID: exampleID('c', 1)}
	s.SetWorkspaces(fakeWorkspaces{
		{p.CredentialID, exampleProject, "example-workspace"}:          exampleID('p', 90),
		{p.CredentialID, strings.Repeat("p", 48), "example-workspace"}: exampleID('p', 90),
	})
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		var err error
		p.AgentID, err = s.CreateAgent(tx, core.AgentSpec{BaseID: p.CredentialID, Machine: "example", Provider: "codex", Model: "example"})
		return err
	})
	return s, store, p
}

func callMembership(t *testing.T, store *storage.Store, p op.Principal, at time.Time, handler func(*op.Call) (contract.Result, error), body map[string]any) (contract.Result, error) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	var result contract.Result
	err = runUpdate(store, at, func(tx *storage.Tx) error {
		var err error
		result, err = handler(&op.Call{Tx: tx, Now: at, Principal: p, Body: raw})
		return err
	})
	return result, err
}

func joinRequest(role string) map[string]any {
	body := map[string]any{"schema_version": 1, "conversation_ref": exampleConversation, "bearer_sha256": exampleJoinHash}
	if role != "" {
		body["project"], body["role"], body["workspace_ref"] = exampleProject, role, "example-workspace"
	}
	return body
}

func mustJoin(t *testing.T, s *Service, store *storage.Store, p op.Principal, n int, body map[string]any) (joinData, []contract.Warning) {
	t.Helper()
	result, err := callMembership(t, store, p, exampleTime.Add(time.Duration(n)*time.Second), s.join, body)
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("join = %#v, %v", result, err)
	}
	return result.Data.(joinData), result.Warnings
}

func refuseMembership(t *testing.T, store *storage.Store, p op.Principal, handler func(*op.Call) (contract.Result, error), body map[string]any, code contract.Code, command string, commit bool) *contract.Refusal {
	t.Helper()
	before := generation(t, store)
	_, err := callMembership(t, store, p, exampleTime.Add(10*time.Second), handler, body)
	r := requireRefusal(t, err, code, commit)
	if commit {
		before++
	}
	if after := generation(t, store); after != before || r.Command != command {
		t.Fatalf("generation = %d, command = %q, want %d, %q", after, r.Command, before, command)
	}
	return r
}

func TestJoinRequestShapes(t *testing.T) {
	shapetest.AssertMatches(t, joinShape, "urn:agent-bus:contract:op.session.join.request:1")
	shapetest.AssertMatches(t, acknowledgeShape, "urn:agent-bus:contract:op.governance.acknowledge.request:1")
}

func TestJoinOps(t *testing.T) {
	s := &Service{}
	for i, want := range []struct {
		name    string
		bearers op.BearerKind
		shape   *contract.Shape
		replay  bool
	}{{"session.join", op.Base | op.Session, joinShape, true}, {"governance.acknowledge", op.Base | op.Session, acknowledgeShape, true}} {
		d := s.Ops()[i]
		shapeMatches := d.Shape == want.shape
		if i == 0 && configureHostedAttach != nil {
			shapeMatches = d.Shape != joinShape
		}
		if d.Name != want.name || d.Bearers != want.bearers || !shapeMatches || d.Method != "POST" ||
			d.Owner != "membership" || d.OK != 200 || d.Grant != "" || d.Handle == nil || d.Warnings == nil ||
			d.Scope == nil || d.Wait != nil || (d.Replay != nil) != want.replay ||
			d.Policy(nil, op.Principal{}) != (op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}) {
			t.Fatalf("unexpected descriptor for %s: %#v", want.name, d)
		}
	}
}

func TestAcknowledgeProgramReplayReturnsSavedReceiptForAdmittedRole(t *testing.T) {
	s, store := sessionStore(t)
	session := seedSession(t, s, store, 1, "idle", "lead", exampleTime.Add(time.Minute))
	const id = "example-program"
	programs := fakePrograms{id: {ID: id, Projects: []string{exampleProject}, Digest: exampleJoinHash}}
	s.deps.Programs = programs
	p := op.Principal{Kind: op.Session, SessionID: session}
	body := map[string]any{"schema_version": 1, "scope": programScope(id), "digest": exampleJoinHash}
	saved, err := callMembership(t, store, p, exampleTime, s.acknowledge, body)
	if err != nil || saved.Code != contract.CodeOK {
		t.Fatalf("initial acknowledgement = %#v, %v", saved, err)
	}
	programs[id] = ProgramView{ID: id, Projects: []string{exampleProject}, Digest: exampleOtherHash,
		RoleFilter: []RoleFilterEntry{{Project: exampleProject, Roles: []string{"lead"}}}}
	before := generation(t, store)
	replayed, err := callMembership(t, store, p, exampleTime.Add(time.Second), func(c *op.Call) (contract.Result, error) {
		return s.replayAcknowledge(c, saved)
	}, body)
	if err != nil || !reflect.DeepEqual(replayed, saved) || generation(t, store) != before {
		t.Fatalf("replay = %#v, %v; want the saved acknowledgement without writes", replayed, err)
	}
}

func TestShippedHostedAttachRefusals(t *testing.T) {
	if configureHostedAttach != nil {
		t.Skip("requires the shipped build")
	}
	seat := hostedSeatRecord("example-seat", "starting", "outstanding")
	if !seat.hostedLaunchClosed() {
		t.Fatal("a stored proof digest opened a hosted launch")
	}
	s := &Service{}
	for _, operation := range s.Ops() {
		var body map[string]any
		switch operation.Name {
		case "session.join":
			body = joinRequest("")
			body["launch_id"], body["attach_handle"] = seat.Reservation.ID, strings.Repeat("H", 43)
			body["conversation_ref"] = seat.Reservation.Conversation
		case "seat.report":
			body = map[string]any{"schema_version": 1, "seat": seat.ID, "launch_id": seat.Reservation.ID,
				"hold_epoch": seat.HoldEpoch, "thread_id": "example-thread"}
		default:
			continue
		}
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		if _, refusal := contract.Decode(raw, operation.Shape); refusal == nil || refusal.Code != contract.CodeRequestInvalid {
			t.Fatalf("%s accepted the tagged request", operation.Name)
		}
	}
}

func TestJoinCheck(t *testing.T) {
	for field, value := range map[string]string{"project": exampleProject, "role": "worker", "launch_proof": strings.Repeat("A", 43)} {
		body := joinRequest("")
		body[field] = value
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		_, r := contract.Decode(raw, joinShape)
		missing := map[string]string{"project": "/role", "role": "/project", "launch_proof": "/launch_id"}[field]
		if r == nil || r.Code != contract.CodeRequestInvalid ||
			!reflect.DeepEqual(r.Data, map[string]any{"pointer": missing, "reason": "missing"}) {
			t.Errorf("%s: refusal = %#v, want missing %s", field, r, missing)
		}
	}
}

func TestJoinMenu(t *testing.T) {
	s, store, p := joinStore(t)
	got, warnings := mustJoin(t, s, store, p, 1, joinRequest(""))
	if got.Intent.State != intentAvailable || got.Intent.Scope != nil || len(got.Choices) != 4 ||
		got.Policy != nil || got.Session != nil || len(warnings) != 0 {
		t.Fatalf("unexpected menu: %#v, %v", got, warnings)
	}
	before := generation(t, store)
	repeated, _ := mustJoin(t, s, store, p, 2, joinRequest(""))
	if !reflect.DeepEqual(got, repeated) || generation(t, store) != before {
		t.Fatal("rereading the menu changed the intent or choice commands")
	}
	body := joinRequest("")
	body["bearer_sha256"] = exampleOtherHash
	refusal := refuseMembership(t, store, p, s.join, body, contract.CodeStateConflict, "", false)
	if !reflect.DeepEqual(refusal.Data, map[string]any{"intent": got.Intent}) {
		t.Fatal("menu hash conflict did not return the pending intent")
	}
}

// Risk: a reference at its maximum length is refused by the request shape, or
// makes a command the choice schema rejects. The request and the menu take a
// 48-character project and role. A join by command is bounded by the agent
// name (D135): its project and role are the longest pair whose name still
// fits a seat id from the fixture machine, with the conversation at 128.
func TestJoinWithMaxLengthReferences(t *testing.T) {
	s, store, p := joinStore(t)
	conversation := strings.Repeat("c", 128)
	project, role := strings.Repeat("p", 48), strings.Repeat("r", 48)
	// "example-" + 19 + "-" + 18 + "-1" is 48 characters.
	scope := core.IntentScope{Project: strings.Repeat("p", 19), Role: strings.Repeat("r", 18)}
	published := func(requestedProject, requestedRole string) bool {
		return requestedProject == project && requestedRole == role || requestedProject == scope.Project && requestedRole == scope.Role
	}
	s.SetWorkspaces(fakeWorkspaces{{p.CredentialID, scope.Project, "example-workspace"}: exampleID('p', 90)})
	s.deps.Policies = &fakePolicies{
		CurrentFunc: func(_ *storage.Tx, requestedProject string) (core.PolicyView, bool, error) {
			return core.PolicyView{
				RoleDigests: map[string]string{role: exampleJoinHash, scope.Role: exampleJoinHash},
				Expiry:      core.Expiry{JoinIntentSeconds: 100, SessionLeaseSeconds: 60, RetirementSeconds: 604800},
			}, requestedProject == project || requestedProject == scope.Project, nil
		},
		RoleFunc: func(_ *storage.Tx, requestedProject, requestedRole string) (core.RoleEntry, bool, error) {
			return core.RoleEntry{Role: requestedRole, Limit: 1, Instructions: "Example instructions"}, published(requestedProject, requestedRole), nil
		},
		RolesFunc: func(*storage.Tx) ([]core.ProjectRole, error) {
			return []core.ProjectRole{{Project: project, Role: role, Limit: 1}}, nil
		},
	}

	body := joinRequest(role)
	body["conversation_ref"], body["project"] = conversation, project
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if _, refusal := contract.Decode(raw, joinShape); refusal != nil {
		t.Fatalf("maximum-length join request was rejected: %#v", refusal)
	}
	body["project"], body["role"] = scope.Project, scope.Role
	intent, _ := mustJoin(t, s, store, p, 1, body)
	if intent.Intent.State != intentAck || intent.Intent.Scope == nil || *intent.Intent.Scope != scope ||
		len(intent.Choices) != 1 || intent.Choices[0].Command == nil {
		t.Fatalf("unexpected scoped join: %#v", intent)
	}
	assertChoiceSchema(t, intent.Choices)

	menuBody := joinRequest("")
	menuBody["conversation_ref"] = conversation
	menuBody["bearer_sha256"] = exampleOtherHash
	menu, _ := mustJoin(t, s, store, p, 2, menuBody)
	if menu.Intent.State != intentAvailable || len(menu.Choices) != 2 || menu.Choices[0].Command == nil {
		t.Fatalf("unexpected join menu: %#v", menu)
	}
	if length := len(*menu.Choices[0].Command); length != 324 {
		t.Errorf("menu command length = %d, want 324", length)
	}
	assertChoiceSchema(t, menu.Choices)
}

func TestJoinStaleChoice(t *testing.T) {
	s, store, p := joinStore(t)
	old, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	mustJoin(t, s, store, p, 2, joinRequest("worker"))
	menuBody := joinRequest("")
	menuBody["bearer_sha256"] = exampleOtherHash
	latest, _ := mustJoin(t, s, store, p, 3, menuBody)
	body := joinRequest("worker")
	body["from_intent"] = old.Intent.ID
	r := refuseMembership(t, store, p, s.join, body, contract.CodeChoiceRequired, "", false)
	data := r.Data.(map[string]any)
	if !reflect.DeepEqual(data["intent"], latest.Intent) || !reflect.DeepEqual(data["choices"], latest.Choices) {
		t.Fatalf("stale choice: %#v", data)
	}
}

func TestJoinStaleAwaitingAck(t *testing.T) {
	s, store, p := joinStore(t)
	menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	body := joinRequest("worker")
	body["from_intent"] = menu.Intent.ID
	latest, _ := mustJoin(t, s, store, p, 2, body)
	r := refuseMembership(t, store, p, s.join, body, contract.CodeChoiceRequired, "", false)
	data := r.Data.(map[string]any)
	choices := data["choices"].([]intentChoice)
	if !reflect.DeepEqual(data["intent"], latest.Intent) || len(choices) != 2 ||
		*choices[0].Command != "agent-bus session join --conversation example-conversation --project example-project --role worker" ||
		choices[1].Number != 2 || *choices[1].Command != *latest.Choices[0].Command {
		t.Fatalf("stale acknowledgement choices: %#v", data)
	}
}

// Risk (agent-bus#285): the client keeps an expired join's credential for the
// next join. If the server refused it, as it does after a cancel, the client
// would be right to delete it on any reply about the expired join.
func TestJoinAfterExpiryCreatesNewIntentForSameCredential(t *testing.T) {
	s, store, p := joinStore(t)
	old, _ := mustJoin(t, s, store, p, 1, joinRequest("worker"))
	due, err := contract.ParseTime(old.Intent.Deadline)
	if err != nil {
		t.Fatal(err)
	}
	mustUpdate(t, store, due, func(tx *storage.Tx) error {
		return s.applyIntentDeadline(tx, core.Due{Deadline: due, Subject: old.Intent.ID})
	})
	result, err := callMembership(t, store, p, due.Add(time.Second), s.join, joinRequest("worker"))
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("join with an expired intent's credential: %s, %v", result.Code, err)
	}
	next := result.Data.(joinData).Intent
	mustView(t, store, func(tx *storage.Tx) error {
		if r := readIntent(t, s, tx, old.Intent.ID); r.State != "expired" || next.ID == old.Intent.ID || next.State != old.Intent.State {
			t.Fatalf("old intent is %s; the join returned the same intent: %t, in %s", r.State, next.ID == old.Intent.ID, next.State)
		}
		return nil
	})
}

func TestJoinUnknownFromIntent(t *testing.T) {
	s, store, p := joinStore(t)
	menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	for _, id := range []string{menu.Intent.ID, exampleID('j', 1)} {
		body := joinRequest("worker")
		body["conversation_ref"], body["from_intent"] = "other-conversation", id
		if r := refuseMembership(t, store, p, s.join, body, contract.CodeNotFound, "", false); r.Data != nil {
			t.Fatalf("unexpected not-found data: %#v", r.Data)
		}
	}
}

func TestJoinOneLiveSession(t *testing.T) {
	s, store, p := joinStore(t)
	intent, _ := mustJoin(t, s, store, p, 1, joinRequest("worker"))
	enableMint(s)
	mustAcknowledge(t, s, store, p, intent.Intent.ID)
	r := refuseMembership(t, store, p, s.join, joinRequest("reviewer"), contract.CodeStateConflict,
		"agent-bus session leave --conversation example-conversation", false)
	if r.Data != nil {
		t.Fatalf("unexpected conflict data: %#v", r.Data)
	}
	p.AgentID, p.CredentialID = exampleID('a', 2), exampleID('c', 2)
	mustJoin(t, s, store, p, 5, joinRequest("reviewer"))
}

func TestRejoinWithRestoredDigest(t *testing.T) {
	s, store, base := joinStore(t)
	intent, _ := mustJoin(t, s, store, base, 1, joinRequest("worker"))
	enableMint(s)
	session := mustAcknowledge(t, s, store, base, intent.Intent.ID).Data.(map[string]any)["session"].(core.SessionView)
	lease, err := contract.ParseTime(session.LeaseDeadline)
	if err != nil {
		t.Fatal(err)
	}
	policies := s.deps.Policies.(*fakePolicies)
	original := policies.CurrentFunc
	policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
		policy, ok, err := original(tx, project)
		policy.RoleDigests["worker"] = exampleOtherHash
		return policy, ok, err
	}
	mustUpdate(t, store, exampleTime.Add(5*time.Second), func(tx *storage.Tx) error {
		marked, err := s.MarkStale(tx, exampleProject, projectScope, digestsByRole(map[string]string{"worker": exampleOtherHash}), tx.Now())
		if err == nil && !slices.Equal(marked, []string{session.ID}) {
			t.Fatalf("sessions marked stale = %v", marked)
		}
		return err
	})
	mustUpdate(t, store, lease, func(tx *storage.Tx) error {
		return lapseToGone(tx, s, session.ID, lease)
	})
	var before acknowledgementRecord
	mustView(t, store, func(tx *storage.Tx) error {
		var err error
		before, _, err = s.loadAcknowledgement(tx, session.ID, projectScope)
		return err
	})
	policies.CurrentFunc = original
	s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
		return exampleID('c', 11), nil
	}
	continuity := op.Principal{Kind: op.Session, AgentID: base.AgentID, SessionID: session.ID, CredentialID: exampleID('c', 10)}
	join := joinRequest("worker")
	join["bearer_sha256"] = exampleOtherHash
	got, _ := mustJoin(t, s, store, continuity, 70, join)
	if got.Session == nil || got.Session.ID != session.ID || got.Session.Incarnation != 2 ||
		got.Intent.State != intentJoined || got.Policy != nil || len(got.Choices) != 0 {
		t.Fatalf("rejoin with restored digest = %#v", got)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		after, _, err := s.loadAcknowledgement(tx, session.ID, projectScope)
		if err == nil && (after.State != "current" || after.Digest != before.Digest || after.AcknowledgedAt != before.AcknowledgedAt) {
			t.Fatalf("rejoined acknowledgement = %+v, previously %+v", after, before)
		}
		return err
	})
}

func TestJoinBadParams(t *testing.T) {
	s, store, p := joinStore(t)
	menu, _ := mustJoin(t, s, store, p, 1, joinRequest(""))
	body := joinRequest("unknown")
	body["from_intent"] = menu.Intent.ID
	got, warnings := mustJoin(t, s, store, p, 2, body)
	if got.Intent.State != intentAvailable || got.Intent.Scope != nil || !slices.Equal(warnings, []contract.Warning{{Code: contract.WarnScopeNotFound}}) {
		t.Fatalf("unknown role: %#v, %v", got, warnings)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var replayData any
	if err := json.Unmarshal(saved, &replayData); err != nil {
		t.Fatal(err)
	}
	if replay := joinWarnings(raw, replayData); !slices.Equal(replay, warnings) {
		t.Fatalf("replay warnings = %v, original %v", replay, warnings)
	}
}

func TestJoinPendingHashConflict(t *testing.T) {
	s, store, p := joinStore(t)
	body := joinRequest("worker")
	first, _ := mustJoin(t, s, store, p, 1, body)
	before := generation(t, store)
	again, _ := mustJoin(t, s, store, p, 2, body)
	if !reflect.DeepEqual(first, again) || generation(t, store) != before || first.Policy == nil {
		t.Fatalf("repeat changed the pending result: %#v", again)
	}
	body["bearer_sha256"] = exampleOtherHash
	r := refuseMembership(t, store, p, s.join, body, contract.CodeStateConflict, "", false)
	if !reflect.DeepEqual(r.Data, map[string]any{"intent": first.Intent}) {
		t.Fatalf("hash conflict data: %#v", r.Data)
	}
}

func TestJoinHashTaken(t *testing.T) {
	s, store, p := joinStore(t)
	s.deps.Credentials.(*fakeCredentials).HashTakenFunc = func(*storage.Tx, string) (bool, error) { return true, nil }
	body := joinRequest("worker")
	body["from_intent"] = exampleID('j', 1)
	if r := refuseMembership(t, store, p, s.join, body, contract.CodeStateConflict, "", false); r.Data != nil {
		t.Fatalf("unexpected hash-conflict data: %#v", r.Data)
	}
}

func TestJoinUnknownLaunch(t *testing.T) {
	s, store, p := joinStore(t)
	s.deps.Credentials = nil // the launch seam precedes the hash check
	body := joinRequest("worker")
	delete(body, "role")
	body["launch_id"], body["launch_proof"], body["from_intent"] = exampleID('l', 1), strings.Repeat("A", 43), exampleID('j', 1)
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if _, refusal := contract.Decode(raw, joinShape); refusal != nil {
		t.Fatalf("launch did not decode: %#v", refusal)
	}
	r := refuseMembership(t, store, p, s.join, body, contract.CodeStateConflict, "", false)
	if r.Data != nil {
		t.Fatalf("unexpected launch response: %#v", r.Data)
	}
}

func TestJoinSuperseded(t *testing.T) {
	s, store, p := joinStore(t)
	old, _ := mustJoin(t, s, store, p, 1, joinRequest("worker"))
	next, _ := mustJoin(t, s, store, p, 2, joinRequest("reviewer"))
	mustView(t, store, func(tx *storage.Tx) error {
		r := readIntent(t, s, tx, old.Intent.ID)
		if r.State != "superseded" {
			t.Fatalf("old state = %s", r.State)
		}
		due, err := s.Due(tx, exampleTime.Add(time.Hour))
		if err == nil && (len(due) != 1 || due[0].Subject != next.Intent.ID) {
			t.Fatalf("deadline entries = %v", due)
		}
		return err
	})
	refuseMembership(t, store, p, s.acknowledge, ackRequest(old.Intent.ID), contract.CodeStateConflict, "", false)
}

func TestWorkspaceChoice(t *testing.T) {
	for _, name := range []string{"mapped", "different reference", "different base", "omitted"} {
		t.Run(name, func(t *testing.T) {
			s, store, p := joinStore(t)
			originalBase := p.CredentialID
			body := joinRequest("worker")
			body["workspace_ref"] = "example-clone"
			switch name {
			case "different reference":
				body["workspace_ref"] = "another-clone"
			case "different base":
				p.CredentialID = exampleID('c', 81)
				mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
					var err error
					p.AgentID, err = s.CreateAgent(tx, core.AgentSpec{
						BaseID: p.CredentialID, Machine: "example", Provider: "codex", Model: "example",
					})
					return err
				})
			case "omitted":
				delete(body, "workspace_ref")
			}
			s.SetWorkspaces(fakeWorkspaces{{originalBase, exampleProject, "example-clone"}: exampleID('p', 81)})
			got, _ := mustJoin(t, s, store, p, 1, body)
			if name == "mapped" {
				if got.Intent.State != intentAck || got.Policy == nil {
					t.Fatalf("mapped join = %#v", got)
				}
				return
			}
			if got.Intent.State != intentWorkspace || got.Policy != nil || len(got.Choices) != 3 {
				t.Fatalf("workspace choice = %#v", got)
			}
			for i, want := range []string{"Map this clone", "Use the approved clone", "Cancel"} {
				if got.Choices[i].Label != want || got.Choices[i].Number != i+1 {
					t.Fatalf("choices = %#v", got.Choices)
				}
			}
			assertChoiceSchema(t, got.Choices)
		})
	}
}

func TestApproveWorkspace(t *testing.T) {
	for _, role := range []string{"worker", "lead"} {
		t.Run(role, func(t *testing.T) {
			s, store, p := joinStore(t)
			s.SetWorkspaces(fakeWorkspaces{})
			body := joinRequest(role)
			body["workspace_ref"] = "example-unmapped"
			got, _ := mustJoin(t, s, store, p, 1, body)
			mapping := exampleID('p', 81)
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
				view, err := s.ApproveWorkspace(tx, got.Intent.ID, mapping, exampleTime)
				if err != nil {
					return err
				}
				want := intentAck
				if role == "lead" {
					want = intentApproval
				}
				r := readIntent(t, s, tx, got.Intent.ID)
				if view.State != want || r.Workspace == nil || r.Workspace.MappingID == nil || *r.Workspace.MappingID != mapping || r.Approval != nil {
					t.Fatalf("approved workspace = %#v", r)
				}
				return nil
			})
		})
	}
}

func TestUseApprovedClone(t *testing.T) {
	s, store, p := joinStore(t)
	body := joinRequest("worker")
	body["workspace_ref"] = "example-unmapped"
	waiting, _ := mustJoin(t, s, store, p, 1, body)
	if waiting.Intent.State != intentWorkspace {
		t.Fatalf("initial join = %#v", waiting)
	}
	body["choice"], body["from_intent"] = "use_approved_clone", waiting.Intent.ID
	body["workspace_ref"] = "example-workspace"
	body["role"] = "reviewer"
	refuseMembership(t, store, p, s.join, body, contract.CodeStateConflict, "", false)
	body["role"] = "worker"
	got, _ := mustJoin(t, s, store, p, 2, body)
	if got.Intent.State != intentAck || got.Intent.ID == waiting.Intent.ID || got.Policy == nil {
		t.Fatalf("approved clone = %#v", got)
	}
}
