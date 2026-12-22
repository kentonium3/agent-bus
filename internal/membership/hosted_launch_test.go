package membership

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestHostedConfigurationAndWorkspaceApprovalReopen(t *testing.T) {
	fixture, _, _ := joinStore(t)
	root := t.TempDir()
	store, err := storage.Create(root, storage.Meta{Hat: fixture.deps.Hat, BusOrigin: fixture.deps.Origin}, Families(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	deps := Deps{Policies: &fakePolicies{
		RoleFunc: func(*storage.Tx, string, string) (core.RoleEntry, bool, error) {
			return core.RoleEntry{Limit: 4}, true, nil
		},
	}}
	s := New(store.Owner("membership"), nil, deps)
	principal := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 1)}
	type pair struct{ id, backend, provider string }
	pairs := []pair{{"claude-hosted", "hosted", "claude_code"}, {"codex-hosted", "hosted", "codex"}, {"claude-terminal", "terminal", "claude_code"}}
	config := func(p pair) map[string]any {
		return map[string]any{"seat": p.id, "project": exampleProject, "role": "worker",
			"machine": "example-machine", "backend": p.backend, "provider": p.provider}
	}
	refuseMembership(t, store, principal, s.configureSeat, config(pair{"codex-terminal", "terminal", "codex"}), contract.CodeUnsupported, "", false)
	for _, pair := range pairs {
		if got, err := callMembership(t, store, principal, exampleTime, s.configureSeat, config(pair)); err != nil || got.Code != contract.CodeOK {
			t.Fatalf("configure %s: %s, %v", pair.id, got.Code, err)
		}
		choice := refuseMembership(t, store, principal, s.startSeat, map[string]any{
			"seat": pair.id, "mode": "new", "launch_proof_sha256": strings.Repeat("a", 64),
		}, contract.CodeChoiceRequired, "", false).Data.(map[string]any)["choices"].([]intentChoice)[0]
		if choice.Approver != "operator" || choice.Command == nil {
			t.Fatal("workspace approval lacks an operator command")
		}
		args := strings.Fields(*choice.Command)
		if len(args) != 17 || !slices.Equal(args[:3], []string{"agent-bus", "seat", "configure"}) {
			t.Fatalf("invalid workspace approval command %q", *choice.Command)
		}
		approved := make(map[string]any)
		for i := 3; i < len(args); i += 2 {
			approved[strings.TrimPrefix(args[i], "--")] = args[i+1]
		}
		if approved["workspace"] != "<workspace>" {
			t.Fatal("workspace approval command must ask for the approved location")
		}
		approved["workspace"] = "/example/approved-workspace"
		if got, err := callMembership(t, store, principal, exampleTime, s.configureSeat, approved); err != nil || got.Code != contract.CodeOK {
			t.Fatalf("approval for %s: %s, %v", pair.id, got.Code, err)
		}
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	next, err := storage.Open(root, Families(), storage.Options{})
	if err != nil {
		t.Fatal(err)
	}
	store = next
	s = New(store.Owner("membership"), nil, deps)
	mustView(t, store, func(tx *storage.Tx) error {
		menu, err := s.seatMenu(&op.Call{Tx: tx, Principal: principal, Query: map[string]string{"project": exampleProject, "role": "worker"}})
		if err != nil {
			return err
		}
		choices := menu.Data.(map[string]any)["choices"].([]map[string]any)
		if len(choices) != len(pairs) {
			t.Fatalf("menu omitted a supported seat: %d choices", len(choices))
		}
		for _, choice := range choices {
			seat := choice["seat"].(seatView)
			i := slices.IndexFunc(pairs, func(p pair) bool { return p.id == seat.ID })
			if i < 0 || seat.Backend != pairs[i].backend || seat.Provider != pairs[i].provider ||
				seat.Workspace == nil || *seat.Workspace != "/example/approved-workspace" {
				t.Errorf("seat %s did not retain its approved configuration", seat.ID)
			}
		}
		return nil
	})
}

func TestHostedSeatSnapshotIncludesIndependentBlockersAcrossScopes(t *testing.T) {
	s, store := sessionStore(t)
	sessionID := seedSession(t, s, store, 1, "idle", "lead", exampleTime.Add(time.Minute))
	// Risk: an away session's seat reads as free, and hosted is disabled under it (D109).
	awayID := seedSession(t, s, store, 2, "away", "worker", exampleTime)
	seatID, awaySeat := "live", "away"
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		for id, seat := range map[string]*string{sessionID: &seatID, awayID: &awaySeat} {
			session := readSession(t, s, tx, id)
			session.Seat = seat
			if err := s.saveSession(tx, &session); err != nil {
				return err
			}
			bound := hostedSeatRecord(*seat, "ready", "completed")
			bound.BoundSession = &id
			if err := s.saveSeat(tx, bound); err != nil {
				return err
			}
		}
		live := hostedSeatRecord("live", "paused", "completed")
		live.BoundSession = &sessionID
		live.Hold = true
		outstanding := hostedSeatRecord("outstanding", "ready", "outstanding")
		outstanding.Project = "other-project"
		unresolved := hostedSeatRecord("unresolved", "uncertain", "completed")
		unresolved.Role = "worker"
		for _, seat := range []seatRecord{live, outstanding, unresolved, hostedSeatRecord("retired", "retired", "")} {
			if err := s.saveSeat(tx, seat); err != nil {
				return err
			}
		}
		return nil
	})
	mustView(t, store, func(tx *storage.Tx) error {
		got, err := s.HostedSeatSnapshot(tx)
		if err != nil {
			return err
		}
		want := []core.HostedSeat{
			{ID: "away", Backend: "hosted", Away: true},
			{ID: "live", Backend: "hosted", Live: true},
			{ID: "unresolved", Backend: "hosted", Unresolved: true},
			{ID: "outstanding", Backend: "hosted", Outstanding: true},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("snapshot = %+v, want %+v", got, want)
		}
		return nil
	})
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := hostedSeatRecord("bad-binding", "ready", "completed")
		missing := exampleID('s', 90)
		r.BoundSession = &missing
		return s.saveSeat(tx, r)
	})
	mustView(t, store, func(tx *storage.Tx) error {
		if rows, err := s.HostedSeatSnapshot(tx); err == nil || rows != nil {
			t.Fatal("incoherent binding did not fail the snapshot")
		}
		return nil
	})
}

func hostedSeatRecord(id, state, dispatch string) seatRecord {
	workspace := "/example/workspace"
	seat := seatRecord{RecordMeta: storage.RecordMeta{ID: id}, State: state, HoldEpoch: 7,
		seatConfiguration: seatConfiguration{Project: exampleProject, Role: "lead", Machine: "example", Backend: "hosted", Provider: "codex", Workspace: &workspace}}
	if dispatch != "" {
		seat.Reservation = &seatLaunch{
			seatLaunchView: seatLaunchView{ID: exampleID('l', 1), Conversation: "00000000-0000-4000-8000-000000000001", Mode: "new",
				ReservedAt: contract.FormatTime(exampleTime), Deadline: contract.FormatTime(exampleTime.Add(time.Minute)),
				Dispatch: dispatch, Process: "unknown"},
			Launcher: exampleID('c', 1), Proof: strings.Repeat("a", 64),
		}
	}
	return seat
}

func TestHostedJoinAndAcknowledgementPreserveReservation(t *testing.T) {
	s, store, base := joinStore(t)
	proof := strings.Repeat("A", 43)
	digest := sha256.Sum256([]byte(proof))
	presented := exampleJoinHash
	seat := hostedSeatRecord("example-seat", "starting", "outstanding")
	seat.Role = "worker"
	seat.Reservation.Proof = hex.EncodeToString(digest[:])
	if hostedAttachOpened != nil {
		seat.Reservation.Proof = hostedPlaceholderDigest
	}
	intent := intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 1)}, State: intentAck,
		Principal: intentPrincipal{Agent: base.AgentID, Base: base.CredentialID}, Scope: &core.IntentScope{Project: exampleProject, Role: "worker"},
		ConversationRef: seat.Reservation.Conversation, Hat: s.deps.Hat, Origin: s.deps.Origin, PresentedDigest: &presented,
		Deadline: seat.Reservation.Deadline, LaunchID: &seat.Reservation.ID, BearerSHA256: exampleJoinHash, Choices: []intentChoice{},
	}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
	refuseMembership(t, store, base, s.join, map[string]any{
		"launch_id": seat.Reservation.ID, "launch_proof": proof, "conversation_ref": seat.Reservation.Conversation,
		"bearer_sha256": exampleOtherHash,
	}, contract.CodeStateConflict, "", false)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveIntent(tx, &intent) })
	var beforeSeat, afterSeat seatRecord
	var beforeIntent, afterIntent intentRecord
	read := func(savedSeat *seatRecord, savedIntent *intentRecord) {
		mustView(t, store, func(tx *storage.Tx) error {
			var err error
			*savedSeat, err = s.seat(tx, seat.ID)
			if err != nil {
				return err
			}
			*savedIntent, _, err = s.loadIntent(tx, intent.ID)
			return err
		})
	}
	read(&beforeSeat, &beforeIntent)
	refuseMembership(t, store, base, s.acknowledge, ackRequest(intent.ID), contract.CodeStateConflict, "", false)
	read(&afterSeat, &afterIntent)
	if !reflect.DeepEqual(beforeSeat, afterSeat) || !reflect.DeepEqual(beforeIntent, afterIntent) {
		t.Fatal("refused join or acknowledgement altered the hosted reservation or intent")
	}
}

func TestHostedContinuityAcknowledgementPreservesIntentUnderPolicyDrift(t *testing.T) {
	s, store, base := joinStore(t)
	sessionID := seedSession(t, s, store, 1, "gone", "worker", exampleTime)
	presented := exampleJoinHash
	intent := intentRecord{
		RecordMeta: storage.RecordMeta{ID: exampleID('j', 1)}, State: intentAck,
		Principal: intentPrincipal{Agent: base.AgentID, Base: base.CredentialID},
		Scope:     &core.IntentScope{Project: exampleProject, Role: "worker"},
		Hat:       s.deps.Hat, Origin: s.deps.Origin, PresentedDigest: &presented,
		Deadline: contract.FormatTime(exampleTime.Add(time.Minute)), Session: &sessionID,
		BearerSHA256: exampleOtherHash, Choices: []intentChoice{},
	}
	seat := hostedSeatRecord("example-seat", "ready", "completed")
	seat.Backend, seat.Role, seat.BoundSession = "terminal", "worker", &sessionID
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		session := readSession(t, s, tx, sessionID)
		session.Agent, session.Seat = base.AgentID, &seat.ID
		intent.ConversationRef = session.ConversationRef
		seat.ConversationRef = &session.ConversationRef
		if err := s.saveSession(tx, &session); err != nil {
			return err
		}
		if err := s.saveSeat(tx, seat); err != nil {
			return err
		}
		return s.saveIntent(tx, &intent)
	})
	s.SetEffective(fakeEffective(func(*storage.Tx, string, string, string, time.Time) (core.PolicyView, bool, error) {
		return core.PolicyView{Digest: exampleOtherHash}, true, nil
	}))
	readIntent := func() (saved intentRecord) {
		t.Helper()
		mustView(t, store, func(tx *storage.Tx) error {
			var found bool
			var err error
			saved, found, err = s.loadIntent(tx, intent.ID)
			if err == nil && !found {
				t.Fatal("continuity intent is missing")
			}
			return err
		})
		return saved
	}
	// Confirm this fixture takes the committing digest-refresh path for a
	// terminal seat, then restore the stale intent and seed a hosted binding.
	refuseMembership(t, store, base, s.acknowledge, ackRequest(intent.ID), contract.CodeChoiceRequired, "", true)
	if saved := readIntent(); saved.PresentedDigest == nil || *saved.PresentedDigest != exampleOtherHash {
		t.Fatal("terminal acknowledgement did not refresh the policy digest")
	}
	seat.Backend = "hosted"
	if hostedAttachOpened != nil {
		seat.Reservation.Proof = hostedPlaceholderDigest
	}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		if err := s.saveSeat(tx, seat); err != nil {
			return err
		}
		return s.saveIntent(tx, &intent)
	})
	before := readIntent()
	refuseMembership(t, store, base, s.acknowledge, ackRequest(intent.ID), contract.CodeStateConflict, "", false)
	if !reflect.DeepEqual(before, readIntent()) {
		t.Fatal("refused acknowledgement changed the retained hosted intent")
	}
}
