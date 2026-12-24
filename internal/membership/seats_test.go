package membership

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var seatOperator = op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 7)}

// seatEntryStore is the join fixture with a second project, so a seat can
// change its project. "lead" needs approval in both.
func seatEntryStore(t *testing.T) (*Service, *storage.Store, op.Principal) {
	t.Helper()
	s, store, base := joinStore(t)
	policies := s.deps.Policies.(*fakePolicies)
	role, current := policies.RoleFunc, policies.CurrentFunc
	policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
		entry, _, err := role(tx, exampleProject, name)
		return entry, (project == exampleProject || project == "other-project") && slices.Contains([]string{"lead", "reviewer", "worker"}, name), err
	}
	policies.CurrentFunc = func(tx *storage.Tx, _ string) (core.PolicyView, bool, error) { return current(tx, exampleProject) }
	return s, store, base
}

func seatBody(seat string, with map[string]any) map[string]any {
	body := map[string]any{"schema_version": 1, "seat": seat, "project": exampleProject, "role": "lead", "machine": "example",
		"backend": "terminal", "provider": "claude_code"}
	maps.Copy(body, with)
	return body
}

// seatData returns the seat view a result carries, as the wire would.
func seatData(t *testing.T, result contract.Result) map[string]any {
	t.Helper()
	raw, err := json.Marshal(result.Data)
	if err != nil {
		t.Fatal(err)
	}
	var data struct{ Seat map[string]any }
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	return data.Seat
}

func configureSeatOK(t *testing.T, s *Service, store *storage.Store, body map[string]any, code contract.Code) map[string]any {
	t.Helper()
	result, err := callMembership(t, store, seatOperator, exampleTime, s.configureSeat, body)
	if err != nil || result.Code != code {
		t.Fatalf("configure %v = %s, %v; want %s", body, result.Code, err, code)
	}
	return seatData(t, result)
}

func seatStatusView(t *testing.T, s *Service, store *storage.Store, seat string, at time.Time) map[string]any {
	t.Helper()
	var view map[string]any
	mustView(t, store, func(tx *storage.Tx) error {
		result, err := s.seatStatus(&op.Call{Tx: tx, Now: at, Principal: seatOperator, Query: map[string]string{"seat": seat}})
		if err == nil {
			view = seatData(t, result)
		}
		return err
	})
	return view
}

// storedSeat is the raw stored record, so a derived member cannot hide in it.
func storedSeat(t *testing.T, s *Service, store *storage.Store, seat string) map[string]any {
	t.Helper()
	var stored map[string]any
	mustView(t, store, func(tx *storage.Tx) error {
		raw, found, err := s.owned.In(tx).Get("seats", []any{seat})
		if err != nil || !found {
			return err
		}
		return json.Unmarshal(raw, &stored)
	})
	return stored
}

// seatShapeRefusal decodes a body with the operation's registered shape.
func seatShapeRefusal(t *testing.T, s *Service, operation string, body map[string]any) *contract.Refusal {
	t.Helper()
	ops := s.seatOps()
	i := slices.IndexFunc(ops, func(o op.Op) bool { return o.Name == operation })
	raw, err := json.Marshal(body)
	if i < 0 || err != nil {
		t.Fatalf("operation %s: %v", operation, err)
	}
	_, refusal := contract.Decode(raw, ops[i].Shape)
	return refusal
}

// Risk guarded (Directive 6, FR-003, C-2): a session, or a supplied identity,
// stamps the standing role approval; an approval outlives the project or role
// it was given for; a seat is written without its format-6 members; or the
// derived phase becomes a second stored state.
func TestSeatConfigureApprovalAndFields(t *testing.T) {
	s, store, _ := seatEntryStore(t)
	// A created seat stores the three format-6 members at their defaults.
	created := configureSeatOK(t, s, store, seatBody("desk", nil), contract.CodeOK)
	stored := storedSeat(t, s, store, "desk")
	for member, want := range map[string]any{"autostart": false, "role_approval": nil, "operator_profile": nil} {
		if got, present := stored[member]; !present || got != want {
			t.Errorf("stored %s = %v (present %t), want %v", member, got, present, want)
		}
	}
	if _, storedPhase := stored["phase"]; storedPhase || created["phase"] != nil {
		t.Errorf("phase is stored (%t) or served by a plain configure: %v", storedPhase, created)
	}
	// Status serves the entry members. Phase is derived there and nowhere stored.
	view := seatStatusView(t, s, store, "desk", exampleTime)
	want := map[string]any{"autostart": false, "role_approval": nil, "operator_profile": nil, "conversation_ref": nil, "phase": "requested", "session_state": nil}
	for member, value := range want {
		if got, present := view[member]; !present || got != value {
			t.Errorf("status %s = %v (present %t), want %v", member, got, present, value)
		}
	}

	// The server stamps the approval from the operator credential and its clock.
	profile := map[string]any{"config_home": "/example/config", "state_home": "/example/state"}
	approved := configureSeatOK(t, s, store, seatBody("desk", map[string]any{"role_approval": true, "autostart": true, "operator_profile": profile}), contract.CodeOK)
	stamp, _ := approved["role_approval"].(map[string]any)
	if stamp["by"] != seatOperator.CredentialID || stamp["at"] != contract.FormatTime(exampleTime) || approved["autostart"] != true ||
		!maps.Equal(approved["operator_profile"].(map[string]any), profile) || approved["phase"] != "requested" {
		t.Fatalf("approved seat = %v", approved)
	}
	// The request is a flag: it cannot carry an author, and a session cannot send it.
	forged := seatBody("desk", map[string]any{"role_approval": map[string]any{"by": exampleID('c', 9), "at": contract.FormatTime(exampleTime)}})
	if refusal := seatShapeRefusal(t, s, "seat.configure", forged); refusal == nil || refusal.Code != contract.CodeRequestInvalid {
		t.Errorf("a supplied approval author was accepted: %v", refusal)
	}
	if ops := s.seatOps(); ops[0].Name != "seat.configure" || ops[0].Bearers != op.Operator {
		t.Errorf("seat.configure admits %v", ops[0].Bearers)
	}
	// Omitted members keep their values, the same request is unchanged, and a
	// later approval keeps its first stamp.
	later := exampleTime.Add(time.Hour)
	result, err := callMembership(t, store, seatOperator, later, s.configureSeat, seatBody("desk", map[string]any{"role_approval": true}))
	if kept := seatData(t, result); err != nil || result.Code != contract.CodeUnchanged || kept["autostart"] != true || kept["operator_profile"] == nil ||
		kept["role_approval"].(map[string]any)["at"] != contract.FormatTime(exampleTime) {
		t.Fatalf("repeat = %s, %v, %v", result.Code, err, kept)
	}
	// An explicit null clears the profile, and false clears the approval.
	cleared := configureSeatOK(t, s, store, seatBody("desk", map[string]any{"role_approval": false, "operator_profile": nil}), contract.CodeOK)
	if cleared["role_approval"] != nil || cleared["operator_profile"] != nil || cleared["autostart"] != true {
		t.Fatalf("cleared seat = %v", cleared)
	}
	// A role that needs no approval records none.
	if plain := configureSeatOK(t, s, store, seatBody("plain", map[string]any{"role": "worker", "role_approval": true}), contract.CodeOK); plain["role_approval"] != nil {
		t.Errorf("worker approval = %v", plain["role_approval"])
	}
	// Machine, backend and provider are fixed.
	for member, value := range map[string]any{"machine": "elsewhere", "backend": "attended"} {
		if _, err := callMembership(t, store, seatOperator, exampleTime, s.configureSeat, seatBody("desk", map[string]any{member: value})); err == nil {
			t.Errorf("configure changed %s", member)
		}
	}
	// Later seat packages add their operation and view members through the hooks.
	seatEntryOps = func(*Service) []op.Op { return []op.Op{{Name: "seat.example"}} }
	seatEntryProjection = func(_ *Service, _ *op.Call, r seatRecord, view *seatEntry) { view.Questions = len(r.ID) }
	t.Cleanup(func() { seatEntryOps, seatEntryProjection = nil, nil })
	if ops := s.seatOps(); ops[len(ops)-1].Name != "seat.example" || seatStatusView(t, s, store, "desk", exampleTime)["questions"] != float64(4) {
		t.Error("a registered seat entry hook was not used")
	}
}

// entryCase runs one named case of a seat entry vector (D110). The vector
// gate passes the case names; an ordinary run covers them all.
func entryCase(t *testing.T, name string, run func(t *testing.T)) {
	t.Helper()
	t.Run(name, run)
}

// Risk guarded (C-2, C-3, AD-4): a seat autostarts on a backend that cannot,
// a bound conversation is replaced, an approval survives a change of scope, or
// two seats come to own one conversation. Owner of vector entry-configure.
func TestSeatConfigureEntry(t *testing.T) {
	entryCase(t, "autostart", func(t *testing.T) {
		s, store, _ := seatEntryStore(t)
		body := seatBody("desk", map[string]any{"backend": "attended", "autostart": true})
		refusal := seatShapeRefusal(t, s, "seat.configure", body)
		if refusal == nil || refusal.Code != contract.CodeRequestInvalid || refusal.Data.(map[string]string)["pointer"] != "/autostart" {
			t.Fatalf("attended autostart = %+v", refusal)
		}
		body["autostart"] = false
		if refusal := seatShapeRefusal(t, s, "seat.configure", body); refusal != nil {
			t.Fatalf("attended seat refused: %+v", refusal)
		}
		configureSeatOK(t, s, store, body, contract.CodeOK)
		// The stored shape refuses it too, so no path writes such a seat.
		err := runUpdate(store, exampleTime, func(tx *storage.Tx) error {
			r, err := s.seat(tx, "desk")
			if err != nil {
				return err
			}
			r.Autostart = true
			return s.saveSeat(tx, r)
		})
		if err == nil || storedSeat(t, s, store, "desk")["autostart"] != false {
			t.Fatalf("an attended seat stored autostart: %v", err)
		}
		// The vector's own clause: the CLI refuses the flag as usage_invalid,
		// before any request. It runs when the vector gate supplies the CLI.
		if candidate := os.Getenv("AGENT_BUS_SEAT_CANDIDATE"); candidate != "" {
			command := exec.Command(candidate, "seat", "configure", "--seat", "desk", "--project", exampleProject, "--role", "lead", "--machine", "example",
				"--backend", "attended", "--provider", "claude_code", "--autostart", "--json")
			home := t.TempDir()
			command.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home, "XDG_CONFIG_HOME="+home, "XDG_STATE_HOME="+home, "LOCALAPPDATA="+home, "APPDATA="+home)
			if out, _ := command.Output(); !strings.Contains(string(out), `"code":"usage_invalid"`) {
				t.Fatalf("the CLI did not refuse attended autostart as usage_invalid: %s", out)
			}
		}
	})
	entryCase(t, "bound", func(t *testing.T) {
		s, store, _ := seatEntryStore(t)
		configureSeatOK(t, s, store, seatBody("desk", map[string]any{"conversation_ref": "conversation-c"}), contract.CodeOK)
		bound := exampleID('s', 4)
		mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
			r, err := s.seat(tx, "desk")
			if err != nil {
				return err
			}
			r.State, r.BoundSession = "ready", &bound
			return s.saveSeat(tx, r)
		})
		for _, replacement := range []any{"conversation-d", nil} {
			refuseMembership(t, store, seatOperator, s.configureSeat, seatBody("desk", map[string]any{"conversation_ref": replacement}), contract.CodeStateConflict, "", false)
		}
		if view := seatStatusView(t, s, store, "desk", exampleTime); view["conversation_ref"] != "conversation-c" {
			t.Fatalf("status names %v", view["conversation_ref"])
		}
	})
	for name, change := range map[string]map[string]any{"clear-project": {"project": "other-project"}, "clear-role": {"role": "reviewer"}} {
		entryCase(t, name, func(t *testing.T) {
			s, store, _ := seatEntryStore(t)
			if approved := configureSeatOK(t, s, store, seatBody("desk", map[string]any{"role_approval": true}), contract.CodeOK); approved["role_approval"] == nil {
				t.Fatal("the first scope was not approved")
			}
			changed := configureSeatOK(t, s, store, seatBody("desk", change), contract.CodeOK)
			if changed["role_approval"] != nil || changed["project"] != seatBody("", change)["project"] || changed["role"] != seatBody("", change)["role"] {
				t.Fatalf("seat after %s = %v", name, changed)
			}
			// Changing back does not bring the old stamp back.
			if back := configureSeatOK(t, s, store, seatBody("desk", nil), contract.CodeOK); back["role_approval"] != nil {
				t.Fatalf("the old approval returned: %v", back["role_approval"])
			}
		})
	}
	entryCase(t, "duplicate", func(t *testing.T) {
		s, store, _ := seatEntryStore(t)
		configureSeatOK(t, s, store, seatBody("first", map[string]any{"conversation_ref": "conversation-c"}), contract.CodeOK)
		refuseMembership(t, store, seatOperator, s.configureSeat, seatBody("second", map[string]any{"conversation_ref": "conversation-c"}), contract.CodeStateConflict, "", false)
		if second := storedSeat(t, s, store, "second"); second != nil {
			t.Fatalf("the refused seat was stored: %v", second)
		}
		// A retired seat no longer owns its conversation.
		configureSeatOK(t, s, store, seatBody("first", map[string]any{"remove": true}), contract.CodeOK)
		configureSeatOK(t, s, store, seatBody("second", map[string]any{"conversation_ref": "conversation-c"}), contract.CodeOK)
	})
	entryCase(t, "reservation", func(t *testing.T) {
		s, store, _ := seatEntryStore(t)
		configureSeatOK(t, s, store, seatBody("first", map[string]any{"role": "worker", "workspace": "/example"}), contract.CodeOK)
		result, err := callMembership(t, store, seatOperator, exampleTime, s.startSeat, map[string]any{"seat": "first", "mode": "new", "launch_proof_sha256": strings.Repeat("a", 64)})
		if err != nil {
			t.Fatal(err)
		}
		reserved := result.Data.(seatStartResult).Launch
		refuseMembership(t, store, seatOperator, s.configureSeat, seatBody("desk", map[string]any{"backend": "attended", "conversation_ref": reserved.Conversation}), contract.CodeStateConflict, "", false)
		if first := storedSeat(t, s, store, "first"); first["reservation"].(map[string]any)["launch_id"] != reserved.ID || first["state"] != "starting" {
			t.Fatalf("the original reservation changed: %v", first)
		}
	})
	// The reservation's own check, apart from configure's: two seats that
	// already record one conversation (seeded past configure) reserve it once.
	entryCase(t, "reserve", func(t *testing.T) {
		s, store, _ := seatEntryStore(t)
		reserve := func(seat string) error {
			_, err := callMembership(t, store, seatOperator, exampleTime, s.startSeat, map[string]any{"seat": seat, "mode": "new", "launch_proof_sha256": strings.Repeat("a", 64)})
			return err
		}
		configureSeatOK(t, s, store, seatBody("first", map[string]any{"role": "reviewer", "workspace": "/example", "conversation_ref": "conversation-c"}), contract.CodeOK)
		configureSeatOK(t, s, store, seatBody("second", map[string]any{"role": "worker", "workspace": "/example"}), contract.CodeOK)
		if err := reserve("first"); err != nil {
			t.Fatal(err)
		}
		// The second seat records the reserved conversation past configure's check.
		mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
			r, err := s.seat(tx, "second")
			r.ConversationRef = new("conversation-c")
			return cmp.Or(err, s.saveSeat(tx, r))
		})
		requireRefusal(t, reserve("second"), contract.CodeStateConflict, false)
		if stored := storedSeat(t, s, store, "second"); stored["reservation"] != nil {
			t.Fatalf("the second seat reserved the conversation: %v", stored)
		}
	})
	entryCase(t, "race", func(t *testing.T) {
		s, store, _ := seatEntryStore(t)
		var wg sync.WaitGroup
		codes := make([]contract.Code, 2)
		for i, seat := range []string{"first", "second"} {
			wg.Go(func() {
				body := seatBody(seat, map[string]any{"role": "reviewer", "workspace": "/example", "conversation_ref": "conversation-c"})
				result, err := callMembership(t, store, seatOperator, exampleTime, s.configureSeat, body)
				if err == nil {
					result, err = callMembership(t, store, seatOperator, exampleTime, s.startSeat, map[string]any{"seat": seat, "mode": "new", "launch_proof_sha256": strings.Repeat("a", 64)})
				}
				codes[i] = result.Code
				if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
					codes[i] = refusal.Code
				}
			})
		}
		wg.Wait()
		slices.Sort(codes)
		if !slices.Equal(codes, []contract.Code{contract.CodeOK, contract.CodeStateConflict}) {
			t.Fatalf("outcomes = %v, want one reservation and one state_conflict", codes)
		}
		reservations := 0
		for _, seat := range []string{"first", "second"} {
			if stored := storedSeat(t, s, store, seat); stored != nil && stored["reservation"] != nil {
				reservations++
				if stored["reservation"].(map[string]any)["conversation_ref"] != "conversation-c" {
					t.Fatalf("reservation = %v", stored["reservation"])
				}
			}
		}
		if reservations != 1 {
			t.Fatalf("%d reservations hold the conversation", reservations)
		}
	})
}

// Risk guarded (m-sctk3mp9fdeabejfta9ahz7120, Codex WP05 round 1 finding 1):
// once an ordinary stop must name its binding, the hosted resume cleanup can
// no longer release the still-unbound reservation it refuses to dispatch.
func TestHostedCleanupStopNamesNoBinding(t *testing.T) {
	if !core.HostedLaunchAllowed(runtime.GOOS, "codex") {
		t.Skip("hosted launches are closed in this build")
	}
	s, store, _ := seatEntryStore(t)
	seat := hostedSeatRecord("example-seat", "starting", "outstanding")
	seat.Reservation.Proof = hostedPlaceholderDigest
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
	// The body internal/cli/hosted_resume_integration.go sends.
	body := map[string]any{"schema_version": 1, "seat": seat.ID, "launch_id": seat.Reservation.ID, "hold_epoch": seat.HoldEpoch,
		"dispatch": "unknown", "process": "unknown", "bound_session": nil}
	launcher := op.Principal{Kind: op.Operator, CredentialID: seat.Reservation.Launcher}
	if _, err := callMembership(t, store, launcher, exampleTime, s.stopSeat, body); err != nil {
		t.Fatal(err)
	}
	if stored := storedSeat(t, s, store, seat.ID); stored["state"] != "vacant" || stored["reservation"] != nil {
		t.Fatalf("the cleanup stop left the reservation: %v", stored)
	}
}

// Risk guarded (AD-7 clause (b), D121; entry-restart fresh-no-overwrite): the
// configure that replaces a conversation for a fresh start overwrites a newer
// conversation recorded since the decision, or replaces the conversation of a
// session that can still resume, and that identity's work is lost. Both are
// checked in the transaction that writes.
func TestSeatConfigureExpectedConversation(t *testing.T) {
	retired := exampleTime.Add(time.Hour)
	past, inside := 8*24*time.Hour, 6*24*time.Hour
	for _, c := range []struct {
		name, state, cause string
		at                 time.Duration
		setup              func(f *seatStartFixture)
		reason             string // empty: the configure is ok
	}{
		{name: "past the window", state: "retired", cause: "rule", at: past},
		{name: "removed", state: "retired", cause: "deliberate", at: time.Hour},
		{name: "revoked, registered again", state: "gone", at: time.Hour,
			setup: func(f *seatStartFixture) { f.register(2, "example", "claude_code"); f.revoke(f.base.AgentID) }},
		{name: "fresh-no-overwrite", state: "retired", cause: "rule", at: past, reason: "conversation_changed",
			setup: func(f *seatStartFixture) {
				mustUpdate(f.t, f.store, exampleTime, func(tx *storage.Tx) error {
					r, err := f.s.seat(tx, restartSeatID)
					r.ConversationRef = new("example-newer-conversation")
					return cmp.Or(err, f.s.saveSeat(tx, r))
				})
			}},
		{name: "inside the window", state: "retired", cause: "rule", at: inside, reason: "not_fresh_eligible"},
		{name: "unknown history", state: "retired", at: past, reason: "not_fresh_eligible", setup: (*seatStartFixture).forgetRetirement},
		{name: "gone", state: "gone", at: time.Hour, reason: "not_fresh_eligible"},
		{name: "live", state: "idle", at: -time.Minute, reason: "not_fresh_eligible"},
		{name: "revoked, nothing replaces it", state: "retired", cause: "rule", at: past, reason: "not_fresh_eligible",
			setup: func(f *seatStartFixture) { f.revoke(f.base.AgentID) }},
		{name: "no session of this seat", state: "retired", cause: "rule", at: past, reason: "not_fresh_eligible",
			setup: func(f *seatStartFixture) {
				mustUpdate(f.t, f.store, exampleTime, func(tx *storage.Tx) error {
					r := readSession(f.t, f.s, tx, f.session)
					r.Seat = nil
					return f.s.saveSession(tx, &r)
				})
			}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := restartSeat(t, c.state, c.cause, retired)
			if c.setup != nil {
				c.setup(f)
			}
			before := *f.seat().ConversationRef
			body := seatBody(restartSeatID, map[string]any{"role": "worker", "conversation_ref": "example-fresh-conversation", "expected_conversation": exampleConversation})
			if refusal := seatShapeRefusal(t, f.s, "seat.configure", body); refusal != nil {
				t.Fatalf("the request shape refuses expected_conversation: %#v", refusal)
			}
			_, err := callMembership(t, f.store, seatOperator, retired.Add(c.at), f.s.configureSeat, body)
			after := *f.seat().ConversationRef
			if c.reason == "" {
				if err != nil || after != "example-fresh-conversation" {
					t.Fatalf("fenced configure = %v, seat records %q", err, after)
				}
				return
			}
			r := requireRefusal(t, err, contract.CodeStateConflict, false)
			if want := map[string]any{"reason": c.reason}; !reflect.DeepEqual(r.Data, want) || r.Command != restartStartCommand || after != before {
				t.Fatalf("refusal data = %#v, command = %q, seat records %q; want %v and the seat unchanged", r.Data, r.Command, after, want)
			}
		})
	}
	s, _, _ := joinStore(t)
	for _, bad := range []any{nil, "", 7} {
		if seatShapeRefusal(t, s, "seat.configure", seatBody("desk", map[string]any{"expected_conversation": bad})) == nil {
			t.Errorf("the request shape accepts expected_conversation %v", bad)
		}
	}
}

// Risk guarded (D122 finding 4): a fresh join takes a conversation in another
// scope while a gone session that a seat is adopting still owns it, so two
// identities come to run one conversation. Without the mark a gone session
// blocks only its own scope, as before.
func TestAdoptionMarkHoldsConversationAgainstFreshJoin(t *testing.T) {
	f := adoptStore(t)
	scope := core.IntentScope{Project: exampleProject, Role: "reviewer"}
	held := func() (refusal *contract.Refusal) {
		mustView(t, f.store, func(tx *storage.Tx) (err error) {
			refusal, err = f.s.conversationHeld(tx, f.base.AgentID, f.conversation, "", &scope, adoptGone)
			return err
		})
		return refusal
	}
	f.settle(adoptGone)
	if held() != nil {
		t.Fatal("an unmarked gone session holds its conversation in another scope")
	}
	f.mark(adoptGone, false)
	if held() == nil {
		t.Fatal("a marked gone session does not hold its conversation in another scope")
	}
	_, err := callMembership(t, f.store, f.base, adoptGone, f.s.join, map[string]any{"schema_version": 1, "conversation_ref": f.conversation,
		"bearer_sha256": hashOf(50), "project": scope.Project, "role": scope.Role, "workspace_ref": "example-workspace"})
	requireRefusal(t, err, contract.CodeStateConflict, false)
}
