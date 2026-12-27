package membership

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const exampleName = "example-m-example-project-worker-"

type anyWorkspace struct{}

func (anyWorkspace) ResolveWorkspace(*storage.Tx, string, string, string, string) (string, bool, error) {
	return exampleID('p', 90), true, nil
}

// namesStore is the admission fixture with a worker limit and an agent on
// machine example-m. Every workspace is mapped.
func namesStore(t *testing.T, limit int, provider string) (*Service, *storage.Store, op.Principal) {
	t.Helper()
	s, store, _ := admissionStore(t, map[string]int{"worker": limit, "reviewer": 1})
	s.SetWorkspaces(anyWorkspace{})
	return s, store, namedAgent(t, s, store, 21, "example-m", provider)
}

func namedAgent(t *testing.T, s *Service, store *storage.Store, n int, machine, provider string) op.Principal {
	t.Helper()
	base := op.Principal{Kind: op.Base, CredentialID: exampleID('c', n)}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) (err error) {
		base.AgentID, err = s.CreateAgent(tx, core.AgentSpec{BaseID: base.CredentialID, Machine: machine, Provider: provider, Model: "example"})
		return err
	})
	return base
}

// named joins the worker role from a fresh conversation at second n and
// returns the minted session, which must carry the wanted name.
func named(t *testing.T, s *Service, store *storage.Store, base op.Principal, n int, want string) core.SessionView {
	t.Helper()
	result, err := admit(t, s, store, base, n)
	if err != nil {
		t.Fatalf("join at %d: %v", n, err)
	}
	view := result.Data.(map[string]any)["session"].(core.SessionView)
	if view.Seat == nil || *view.Seat != want {
		t.Fatalf("join at %d: session.seat = %v, want %s", n, view.Seat, want)
	}
	return view
}

func isJoinSeat(t *testing.T, s *Service, store *storage.Store, id string) (listed bool) {
	t.Helper()
	mustView(t, store, func(tx *storage.Tx) (err error) {
		_, listed, err = s.owned.In(tx).Get("join_seats", []any{id})
		return err
	})
	return listed
}

// goneAt lapses the session to gone and returns the time it happened.
func goneAt(t *testing.T, s *Service, store *storage.Store, id string) (at time.Time) {
	t.Helper()
	lapse(t, s, store, id)
	mustView(t, store, func(tx *storage.Tx) (err error) {
		at, err = contract.ParseTime(readSession(t, s, tx, id).LeaseDeadline)
		return err
	})
	return at
}

// ruleRetired lapses the session to gone, retires it by rule and returns the
// retirement time.
func ruleRetired(t *testing.T, s *Service, store *storage.Store, id string) (at time.Time) {
	t.Helper()
	goneAt(t, s, store, id)
	mustView(t, store, func(tx *storage.Tx) (err error) {
		at, err = retirementDeadline(new(readSession(t, s, tx, id)))
		return err
	})
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		return s.Apply(tx, core.Due{Deadline: at, Rule: core.RuleRetirement, Subject: id})
	})
	return at
}

func comeBack(t *testing.T, s *Service, store *storage.Store, base op.Principal, view core.SessionView, at time.Time) *core.SessionView {
	t.Helper()
	result, err := callMembership(t, store, continuityPrincipal(base, view.ID), at, s.join, continuityJoin(view.ConversationRef))
	if err != nil {
		t.Fatalf("continuity join: %v", err)
	}
	return result.Data.(joinData).Session
}

func wantSeat(t *testing.T, s *Service, store *storage.Store, id, state string, bound *string) seatRecord {
	t.Helper()
	seat := readSeat(t, s, store, id)
	if seat.State != state || !reflect.DeepEqual(seat.BoundSession, bound) || seat.Reservation != nil {
		t.Fatalf("seat %s = %s bound %v reservation %v; want %s bound %v, no reservation", id, seat.State, seat.BoundSession, seat.Reservation, state, bound)
	}
	return seat
}

// Risk (FR-001, SC-001, D-10): an ordinary join has no name, the name is not
// <machine>-<project>-<role>-<N>, the seat has the wrong shape or is not
// marked as a join seat, a Codex agent is left unnamed, or the join loses its
// wake_not_observed warning now that it has a seat.
func TestNames(t *testing.T) {
	s, store, base := namesStore(t, 2, "codex")
	for n, want := range []string{exampleName + "1", exampleName + "2"} {
		result, err := admit(t, s, store, base, 1+2*n)
		if err != nil {
			t.Fatal(err)
		}
		view := result.Data.(map[string]any)["session"].(core.SessionView)
		conversation := view.ConversationRef
		wanted := seatRecord{seatConfiguration: seatConfiguration{Project: exampleProject, Role: "worker", Machine: "example-m",
			Backend: "attended", Provider: "codex"}, State: "ready", BoundSession: &view.ID, ConversationRef: &conversation}
		got := readSeat(t, s, store, want)
		wanted.RecordMeta = got.RecordMeta
		if view.Seat == nil || *view.Seat != want || got.ID != want || !reflect.DeepEqual(got, wanted) || !isJoinSeat(t, s, store, want) {
			t.Fatalf("session.seat = %v, seat = %+v; want the join seat %s as %+v", view.Seat, got, want, wanted)
		}
		saved, err := json.Marshal(result.Data)
		if err != nil {
			t.Fatal(err)
		}
		warning := []contract.Warning{{Code: contract.WarnWakeNotObserved}}
		if !slices.Equal(result.Warnings, warning) || !slices.Equal(acknowledgementWarnings(nil, json.RawMessage(saved)), warning) {
			t.Fatalf("warnings = %v, replayed %v; want wake_not_observed on both", result.Warnings, acknowledgementWarnings(nil, json.RawMessage(saved)))
		}
	}
}

// Risk (FR-002, SC-003): a number is given twice. Leaving, an operator's
// retire or reconfigure and a refused mint must never free one, and an id an
// operator seat already has is skipped.
func TestNamesNeverReused(t *testing.T) {
	s, store, base := namesStore(t, 8, "claude_code")
	operatorSeat := func(id string, with map[string]any) error {
		body := map[string]any{"schema_version": 1, "seat": id, "project": exampleProject, "role": "worker", "machine": "example-m",
			"backend": "attended", "provider": "claude_code"}
		for name, value := range with {
			body[name] = value
		}
		_, err := callMembership(t, store, admissionOperator, after(200), s.configureSeat, body)
		return err
	}
	// An operator seat from before the counter: nothing counted it.
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		return s.saveSeat(tx, seatRecord{RecordMeta: storage.RecordMeta{ID: exampleName + "3"}, State: "vacant", seatConfiguration: seatConfiguration{
			Project: exampleProject, Role: "worker", Machine: "example-m", Backend: "attended", Provider: "claude_code"}})
	})
	first := named(t, s, store, base, 1, exampleName+"1")
	second := named(t, s, store, base, 3, exampleName+"2")
	named(t, s, store, base, 5, exampleName+"4") // 3 is the operator's

	if _, err := callMembership(t, store, continuityPrincipal(base, second.ID), after(7), s.leave, map[string]any{"schema_version": 1}); err != nil {
		t.Fatal(err)
	}
	wantSeat(t, s, store, exampleName+"2", "retired", nil)
	named(t, s, store, base, 8, exampleName+"5")

	goneAt(t, s, store, first.ID)
	if err := operatorSeat(exampleName+"1", map[string]any{"remove": true}); err != nil {
		t.Fatalf("retire the vacant join seat: %v", err)
	}
	wantSeat(t, s, store, exampleName+"1", "retired", nil)
	named(t, s, store, base, 210, exampleName+"6")

	// A new operator seat that fits the pattern is counted, and stays counted
	// when it moves to another role.
	if err := operatorSeat("example-desk-example-project-worker-9", nil); err != nil {
		t.Fatal(err)
	}
	if err := operatorSeat("example-desk-example-project-worker-9", map[string]any{"role": "reviewer"}); err != nil {
		t.Fatal(err)
	}
	// A mint refused after the name was chosen gives no number.
	credentials := s.deps.Credentials.(*fakeCredentials)
	create := credentials.CreateSessionFunc
	credentials.CreateSessionFunc = func(*storage.Tx, string, string, string) (string, error) {
		return "", contract.Refuse(contract.CodeStateConflict)
	}
	if _, err := admit(t, s, store, base, 220); err == nil {
		t.Fatal("the mint was not refused")
	}
	credentials.CreateSessionFunc = create
	if seat := readSeat(t, s, store, exampleName+"10"); seat.ID != "" {
		t.Fatalf("a refused mint left the seat %+v", seat)
	}
	named(t, s, store, base, 230, exampleName+"10")

	// Risk (post-merge r1 finding 3): a vacant operator seat that moves into
	// a pair is not counted there, so a join from another machine takes the
	// number it already carries and two seats of one pair share a number.
	if err := operatorSeat("example-desk-example-project-worker-11", map[string]any{"role": "reviewer"}); err != nil {
		t.Fatal(err)
	}
	if err := operatorSeat("example-desk-example-project-worker-11", nil); err != nil {
		t.Fatal(err)
	}
	named(t, s, store, base, 240, exampleName+"12")
}

// Risk (FR-003, SC-002): the same conversation loses its name when it comes
// back, a held seat comes back ready, or a continuity join binds a seat that
// is not its own: an operator's attended seat, which must never be bound
// without a launch, or a join seat that records another conversation.
func TestContinuityRebindsOwnJoinSeat(t *testing.T) {
	name := exampleName + "1"
	for _, row := range []struct {
		name    string
		prepare func(*testing.T, *Service, *storage.Store, core.SessionView) time.Time
		state   string
		unbound string // the seat the session named and must not bind
	}{
		{name: "gone", prepare: func(t *testing.T, s *Service, store *storage.Store, view core.SessionView) time.Time {
			return goneAt(t, s, store, view.ID).Add(time.Second)
		}, state: "ready"},
		{name: "gone and held", prepare: func(t *testing.T, s *Service, store *storage.Store, view core.SessionView) time.Time {
			if _, err := callMembership(t, store, admissionOperator, after(3), s.pauseSeat, map[string]any{"schema_version": 1, "seat": name}); err != nil {
				t.Fatal(err)
			}
			return goneAt(t, s, store, view.ID).Add(time.Second)
		}, state: "paused"},
		{name: "retired by rule, inside the window", prepare: func(t *testing.T, s *Service, store *storage.Store, view core.SessionView) time.Time {
			return ruleRetired(t, s, store, view.ID).Add(time.Second)
		}, state: "ready"},
		{name: "operator seat", prepare: func(t *testing.T, s *Service, store *storage.Store, view core.SessionView) time.Time {
			at := goneAt(t, s, store, view.ID)
			mustUpdate(t, store, at, func(tx *storage.Tx) error {
				// The same shape as a vacant join seat, but no join made it.
				seat, err := s.seat(tx, name)
				if err != nil {
					return err
				}
				seat.RecordMeta = storage.RecordMeta{ID: "example-desk"}
				if err := s.saveSeat(tx, seat); err != nil {
					return err
				}
				session := readSession(t, s, tx, view.ID)
				session.Seat = &seat.ID
				return s.saveSession(tx, &session)
			})
			return at.Add(time.Second)
		}, unbound: "example-desk"},
		{name: "another conversation's join seat", prepare: func(t *testing.T, s *Service, store *storage.Store, view core.SessionView) time.Time {
			at := goneAt(t, s, store, view.ID)
			mustUpdate(t, store, at, func(tx *storage.Tx) error {
				seat, err := s.seat(tx, name)
				if err != nil {
					return err
				}
				seat.ConversationRef = new("example-conv-other")
				return s.saveSeat(tx, seat)
			})
			return at.Add(time.Second)
		}, unbound: name},
	} {
		t.Run(row.name, func(t *testing.T) {
			s, store, base := namesStore(t, 2, "claude_code")
			view := named(t, s, store, base, 1, name)
			back := comeBack(t, s, store, base, view, row.prepare(t, s, store, view))
			if row.unbound != "" {
				if back.Seat != nil {
					t.Fatalf("session.seat = %s, want none", *back.Seat)
				}
				wantSeat(t, s, store, row.unbound, "vacant", nil)
				return
			}
			if back.ID != view.ID || back.Seat == nil || *back.Seat != name {
				t.Fatalf("continuity session = %+v, want %s named %s", back, view.ID, name)
			}
			if seat := wantSeat(t, s, store, name, row.state, &view.ID); *seat.ConversationRef != view.ConversationRef {
				t.Fatalf("seat conversation = %s", *seat.ConversationRef)
			}
		})
	}
}

// Risk (review r1 finding 6): a session that ends leaves its join seat bound,
// or vacant for ever. Gone leaves it vacant for the conversation to come
// back; every departure for good retires it, a removal of a gone or
// rule-retired session and a base revocation included.
func TestEndJoinSeat(t *testing.T) {
	name := exampleName + "1"
	remove := func(t *testing.T, s *Service, store *storage.Store, id string, at time.Time) {
		t.Helper()
		mustUpdate(t, store, at, func(tx *storage.Tx) error {
			preview, err := s.remove(removeCall(tx, id, true, ""))
			if err != nil {
				return err
			}
			_, err = s.remove(removeCall(tx, id, false, preview.Data.(map[string]any)["effects_sha256"].(string)))
			return err
		})
	}
	for _, row := range []struct {
		name  string
		end   func(*testing.T, *Service, *storage.Store, op.Principal, core.SessionView)
		state string
	}{
		{"gone", func(t *testing.T, s *Service, store *storage.Store, _ op.Principal, view core.SessionView) {
			goneAt(t, s, store, view.ID)
		}, "vacant"},
		{"left", func(t *testing.T, s *Service, store *storage.Store, base op.Principal, view core.SessionView) {
			if _, err := callMembership(t, store, continuityPrincipal(base, view.ID), after(3), s.leave, map[string]any{"schema_version": 1}); err != nil {
				t.Fatal(err)
			}
		}, "retired"},
		{"live session removed", func(t *testing.T, s *Service, store *storage.Store, _ op.Principal, view core.SessionView) {
			remove(t, s, store, view.ID, after(3))
		}, "retired"},
		{"gone session removed", func(t *testing.T, s *Service, store *storage.Store, _ op.Principal, view core.SessionView) {
			remove(t, s, store, view.ID, goneAt(t, s, store, view.ID).Add(time.Second))
		}, "retired"},
		{"rule-retired session removed", func(t *testing.T, s *Service, store *storage.Store, _ op.Principal, view core.SessionView) {
			remove(t, s, store, view.ID, ruleRetired(t, s, store, view.ID).Add(time.Second))
		}, "retired"},
		{"rule-retired session, base revoked", func(t *testing.T, s *Service, store *storage.Store, base op.Principal, view core.SessionView) {
			at := ruleRetired(t, s, store, view.ID).Add(time.Second)
			mustUpdate(t, store, at, func(tx *storage.Tx) error {
				_, err := s.RetireAgentSessions(tx, base.AgentID, at)
				return err
			})
		}, "retired"},
	} {
		t.Run(row.name, func(t *testing.T) {
			s, store, base := namesStore(t, 2, "claude_code")
			view := named(t, s, store, base, 1, name)
			row.end(t, s, store, base, view)
			if seat := wantSeat(t, s, store, name, row.state, nil); seat.ConversationRef == nil || *seat.ConversationRef != view.ConversationRef {
				t.Fatalf("seat conversation = %v, want it kept", seat.ConversationRef)
			}
		})
	}
}

// Risk (review r1 finding 3): a named worker never becomes wake-ready,
// because its seat makes its ordinary readiness report look like a launch's
// with no proof. A seat with a launch still needs the launch's proof.
func TestJoinSeatReadiness(t *testing.T) {
	s, store, base := namesStore(t, 2, "claude_code")
	view := named(t, s, store, base, 1, exampleName+"1")
	allowed := func(query map[string]string) (ok bool) {
		t.Helper()
		mustView(t, store, func(tx *storage.Tx) (err error) {
			tx.SetNow(after(3))
			ok, err = s.ReadinessAllowed(&op.Call{Tx: tx, Now: after(3), Principal: continuityPrincipal(base, view.ID), Query: query}, true)
			return err
		})
		return ok
	}
	if !allowed(nil) || allowed(map[string]string{"launch_id": exampleID('l', 1)}) {
		t.Fatal("a named worker's ordinary readiness was refused, or one that names a launch was allowed")
	}
	mustUpdate(t, store, after(4), func(tx *storage.Tx) error {
		seat, err := s.seat(tx, *view.Seat)
		if err != nil {
			return err
		}
		seat.Reservation = questionLaunch(1, after(60))
		return s.saveSeat(tx, seat)
	})
	if allowed(nil) {
		t.Fatal("a launched seat's readiness was allowed without its launch")
	}
	// Review round 1 (Codex 2): only a join seat may report with no launch. An
	// operator's seat that is bound with no reservation is refused.
	mustUpdate(t, store, after(5), func(tx *storage.Tx) error {
		seat, err := s.seat(tx, *view.Seat)
		if err != nil {
			return err
		}
		seat.Reservation = nil
		if err := s.saveSeat(tx, seat); err != nil {
			return err
		}
		return s.owned.In(tx).Delete(joinSeatsFamily, []any{seat.ID})
	})
	if allowed(nil) {
		t.Fatal("an operator seat bound with no reservation was allowed to report readiness without a launch")
	}
}

// Risk (FR-008, NFR-001): a join whose name cannot be a seat id is presented
// or minted, a refusal leaves something behind, or a launch, which keeps its
// configured seat id, is refused for its agent's name.
func TestSeatNameTooLong(t *testing.T) {
	scoped := func(conversation string, n int) map[string]any {
		return map[string]any{"schema_version": 1, "conversation_ref": conversation, "bearer_sha256": hashOf(n),
			"project": exampleProject, "role": "worker", "workspace_ref": "example-workspace"}
	}
	t.Run("by command", func(t *testing.T) {
		s, store, _ := namesStore(t, 2, "claude_code")
		// 24 characters: the name would be 49 with a one-digit number.
		long := namedAgent(t, s, store, 22, "example-machine-abcdefgh", "claude_code")
		refuseMembership(t, store, long, s.join, scoped("example-conv-long", 1), contract.CodeSeatNameTooLong, "", false)
		// A conversation an operator's seat only records joins with no name,
		// so no name is measured.
		if _, err := callMembership(t, store, admissionOperator, after(2), s.configureSeat, map[string]any{"schema_version": 1,
			"seat": "example-desk", "project": exampleProject, "role": "worker", "machine": "example-machine-abcdefgh",
			"backend": "attended", "provider": "claude_code", "workspace": "/example", "conversation_ref": "example-conv-recorded"}); err != nil {
			t.Fatal(err)
		}
		if result, err := callMembership(t, store, long, after(3), s.join, scoped("example-conv-recorded", 3)); err != nil ||
			result.Data.(joinData).Intent.State != intentAck {
			t.Fatalf("a recorded conversation's join from the long machine = %+v, %v; want it presented", result.Data, err)
		}

		if _, err := callMembership(t, store, admissionOperator, after(11), s.configureSeat, map[string]any{"schema_version": 1,
			"seat": "example-seat", "project": exampleProject, "role": "worker", "machine": "example-machine-abcdefgh",
			"backend": "terminal", "provider": "claude_code", "workspace": "/example"}); err != nil {
			t.Fatal(err)
		}
		started, err := callMembership(t, store, admissionOperator, after(11), s.startSeat, map[string]any{"schema_version": 1,
			"seat": "example-seat", "mode": "new", "launch_proof_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(launchProof("example-seat"))))})
		if err != nil {
			t.Fatal(err)
		}
		if result, err := redeem(t, s, store, long, "example-seat", started.Data.(seatStartResult).Launch, 12); err != nil ||
			result.Data.(joinData).Intent.State != intentAck {
			t.Fatalf("a launch join from the long machine = %+v, %v; want it presented", result.Data, err)
		}
	})
	t.Run("at mint", func(t *testing.T) {
		s, store, _ := namesStore(t, 2, "claude_code")
		// 23 characters: 48 with one digit, 49 with two.
		edge := namedAgent(t, s, store, 22, "example-machine-abcdefg", "claude_code")
		joined, err := callMembership(t, store, edge, after(1), s.join, scoped("example-conv-edge", 1))
		if err != nil {
			t.Fatal(err)
		}
		mustUpdate(t, store, after(2), func(tx *storage.Tx) error { return s.raiseCounter(tx, exampleProject, "worker", 9) })
		before := generation(t, store)
		_, err = acknowledgeAt(t, s, store, edge, joined, 3)
		refusal := requireRefusal(t, err, contract.CodeSeatNameTooLong, true)
		mustView(t, store, func(tx *storage.Tx) error {
			intent := readIntent(t, s, tx, joined.Data.(joinData).Intent.ID)
			sessions, err := s.sessions(tx, func(sessionRecord) bool { return true })
			counter, _, _ := loadMembershipRecord[seatNumberRecord](s, tx, "seat_numbers", exampleProject, "worker")
			if refusal.Data != nil || intent.State != intentAvailable || intent.Scope != nil || len(sessions) != 0 || counter.Highest != 9 ||
				tx.Generation() != before+1 {
				t.Fatalf("refusal data %v, intent %s %v, %d sessions, counter %d, generation %d -> %d; want the menu and nothing minted",
					refusal.Data, intent.State, intent.Scope, len(sessions), counter.Highest, before, tx.Generation())
			}
			return err
		})
	})
}

// Risk (FR-003, review round 1 F1): a join by command mints a second seat for
// a conversation that an operator's seat already records, so one conversation
// holds two seats. With an outstanding reservation for it, the acknowledgement
// is refused state_conflict naming the operator's seat, and nothing is
// written. A seat that only records it (an adopted conversation, lead ruling
// m-4ut3fxwxycg5s3kx2kxblitu08) lets it join with no name and no join seat.
func TestMintRefusedForOperatorSeatConversation(t *testing.T) {
	const conversation = "example-conv-desk"
	for name, row := range map[string][2]bool{"the seat records the conversation": {true, false},
		"only its reservation names the conversation": {false, true}, "the seat records and reserves the conversation": {true, true}} {
		t.Run(name, func(t *testing.T) {
			recorded, reserved := row[0], row[1]
			s, store, base := namesStore(t, 2, "claude_code")
			joined, err := callMembership(t, store, base, after(1), s.join, map[string]any{"schema_version": 1, "conversation_ref": conversation,
				"bearer_sha256": hashOf(1), "project": exampleProject, "role": "worker", "workspace_ref": "example-workspace"})
			if err != nil {
				t.Fatal(err)
			}
			desk := map[string]any{"schema_version": 1, "seat": "example-desk", "project": exampleProject, "role": "worker",
				"machine": "example-m", "backend": "attended", "provider": "claude_code", "workspace": "/example"}
			if recorded {
				desk["conversation_ref"] = conversation
			}
			if _, err := callMembership(t, store, admissionOperator, after(2), s.configureSeat, desk); err != nil {
				t.Fatal(err)
			}
			if reserved {
				mustUpdate(t, store, after(2), func(tx *storage.Tx) error {
					seat, err := s.seat(tx, "example-desk")
					if err != nil {
						return err
					}
					seat.Reservation = questionLaunch(1, after(60))
					seat.Reservation.Conversation = conversation
					return s.saveSeat(tx, seat)
				})
			}
			before := generation(t, store)
			minted, err := acknowledgeAt(t, s, store, base, joined, 3)
			if !reserved {
				// Recorded only: it joins with no name, and no join seat is made.
				if err != nil {
					t.Fatal(err)
				}
				var counter seatNumberRecord
				mustView(t, store, func(tx *storage.Tx) (err error) {
					counter, _, err = loadMembershipRecord[seatNumberRecord](s, tx, "seat_numbers", exampleProject, "worker")
					return err
				})
				if view := minted.Data.(map[string]any)["session"].(core.SessionView); view.Seat != nil || readSeat(t, s, store, exampleName+"1").ID != "" || counter.Highest != 0 {
					t.Fatalf("session.seat = %v, counter %d; want no name, no join seat and no number given", view.Seat, counter.Highest)
				}
				wantSeat(t, s, store, "example-desk", "vacant", nil)
				return
			}
			refusal := requireRefusal(t, err, contract.CodeStateConflict, false)
			mustView(t, store, func(tx *storage.Tx) error {
				sessions, err := s.sessions(tx, func(sessionRecord) bool { return true })
				if !reflect.DeepEqual(refusal.Data, map[string]string{"seat": "example-desk"}) || len(sessions) != 0 || tx.Generation() != before {
					t.Fatalf("refusal data %v, %d sessions, generation %d -> %d; want the operator's seat named and nothing written",
						refusal.Data, len(sessions), before, tx.Generation())
				}
				return err
			})
		})
	}
}

// Risk (D-10, D-12, review r2 finding 7): a join seat shows in the default
// seat menu as if it could be started; the hosted snapshot loses it; an
// operator cannot retire a vacant Codex join seat; or a configure adopts a
// conversation a join seat already records. Risk (post-merge r1 finding 7):
// the full list gives a join seat `agent-bus start --seat` as its reach, and
// the operator who follows it gets state_conflict.
func TestJoinSeatInSeatSurfaces(t *testing.T) {
	s, store, base := namesStore(t, 2, "codex")
	name := exampleName + "1"
	view := named(t, s, store, base, 1, name)
	at := goneAt(t, s, store, view.ID).Add(time.Second)
	menu := func(all string) (ids []string) {
		t.Helper()
		mustView(t, store, func(tx *storage.Tx) error {
			tx.SetNow(at)
			query := map[string]string{"menu": "true"}
			if all != "" {
				query["all"] = all
			}
			result, err := s.seatStatus(&op.Call{Tx: tx, Now: at, Principal: admissionOperator, Query: query})
			if err != nil {
				return err
			}
			for _, choice := range result.Data.(map[string]any)["choices"].([]map[string]any) {
				seat := choice["seat"].(seatView)
				if reach, _ := json.Marshal(seat.Reach); string(reach) != "null" {
					t.Fatalf("join seat %s reach = %s, want null: seat.start refuses a join seat", seat.ID, reach)
				}
				ids = append(ids, seat.ID)
			}
			return nil
		})
		return ids
	}
	var snapshot []core.HostedSeat
	mustView(t, store, func(tx *storage.Tx) (err error) {
		snapshot, err = s.HostedSeatSnapshot(tx)
		return err
	})
	if got := menu(""); len(got) != 0 || !slices.Equal(menu("true"), []string{name}) || len(snapshot) != 1 || snapshot[0].ID != name {
		t.Fatalf("default menu %v, all %v, hosted snapshot %+v; want the join seat only in the last two", got, menu("true"), snapshot)
	}
	configure := func(with map[string]any) error {
		body := map[string]any{"schema_version": 1, "project": exampleProject, "role": "worker", "machine": "example-m", "backend": "attended"}
		for member, value := range with {
			body[member] = value
		}
		_, err := callMembership(t, store, admissionOperator, at, s.configureSeat, body)
		return err
	}
	var refusal *contract.Refusal
	err := configure(map[string]any{"seat": "example-desk", "provider": "claude_code", "backend": "terminal", "conversation_ref": view.ConversationRef})
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeStateConflict || !reflect.DeepEqual(refusal.Data, map[string]string{"seat": name}) {
		t.Fatalf("adopting a named conversation = %v, want state_conflict naming %s", err, name)
	}
	if err := configure(map[string]any{"seat": "example-codex-desk", "provider": "codex"}); err == nil {
		t.Fatal("seat.configure created an attended codex seat")
	}
	err = configure(map[string]any{"seat": name, "provider": "codex", "workspace": "/example"})
	if refusal = nil; !errors.As(err, &refusal) || refusal.Code != contract.CodeStateConflict || !reflect.DeepEqual(refusal.Data, map[string]string{"seat": name}) {
		t.Fatalf("configuring the codex join seat = %v, want state_conflict naming %s", err, name)
	}
	if err := configure(map[string]any{"seat": name, "provider": "codex", "remove": true}); err != nil {
		t.Fatalf("retire the vacant codex join seat: %v", err)
	}
	wantSeat(t, s, store, name, "retired", nil)
}
