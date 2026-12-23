//go:build hostedintegration && (linux || darwin)

package membership

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestHostedAttachReleaseLeavesUnboundReservation(t *testing.T) {
	s, store, _ := joinStore(t)
	seat := hostedSeatRecord("example-seat", "starting", "outstanding")
	seat.Role, seat.Hold = "worker", true
	seat.Reservation.Proof = hostedPlaceholderDigest
	operator := op.Principal{Kind: op.Operator, CredentialID: seat.Reservation.Launcher}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		return s.saveSeat(tx, seat)
	})

	beforeDeadline := exampleTime.Add(10 * time.Second)
	release := map[string]any{"schema_version": 1, "seat": seat.ID, "release": true}
	start := map[string]any{"schema_version": 1, "seat": seat.ID, "mode": "new", "launch_proof_sha256": hostedPlaceholderDigest}
	checkRelease := func(at time.Time, state string, code contract.Code) {
		t.Helper()
		released, err := callMembership(t, store, operator, at, s.pauseSeat, release)
		if err != nil || released.Code != contract.CodeOK {
			t.Fatalf("seat.pause = %s, %v", released.Code, err)
		}
		view := released.Data.(map[string]any)["seat"].(seatView)
		if view.Hold || view.State != state || view.Bound != nil || view.Launch == nil || view.Launch.ID != seat.Reservation.ID {
			t.Fatalf("release did not leave the unbound %s reservation in place", state)
		}
		_, err = callMembership(t, store, operator, at, s.startSeat, start)
		requireRefusal(t, err, code, false)
	}
	checkRelease(beforeDeadline, "starting", contract.CodeBusy)

	deadline, err := contract.ParseTime(seat.Reservation.Deadline)
	if err != nil {
		t.Fatal(err)
	}
	mustUpdate(t, store, deadline, func(tx *storage.Tx) error {
		return s.applySeatDeadline(tx, core.Due{Rule: core.RuleIntentDeadline, Subject: "seat:" + seat.ID, Deadline: deadline})
	})
	checkRelease(deadline, "uncertain", contract.CodeCouldNotCheck)
}

func TestHostedAttachRedemption(t *testing.T) {
	for _, scenario := range []string{"fresh and replay", "expired"} {
		t.Run(scenario, func(t *testing.T) {
			s, store, base := joinStore(t)
			enableMint(s)
			s.deps.ClearReadiness = func(*storage.Tx, string) error { return nil }
			// A caller-chosen digest must not mark a new reservation redeemed.
			seat := hostedSeatRecord("example-seat", "vacant", "")
			seat.Role = "worker"
			operator := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 1)}
			start := admittedHostedStart(s)
			bodyStart := map[string]any{"schema_version": 1, "seat": seat.ID, "mode": "new",
				"launch_proof_sha256": strings.Repeat("a", 64)}
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
			_, err := callMembership(t, store, operator, exampleTime, start, bodyStart)
			if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeRequestInvalid {
				t.Error("caller-chosen hosted start digest was not refused as request_invalid")
				mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
			}
			bodyStart["launch_proof_sha256"] = hostedPlaceholderDigest
			if result, err := callMembership(t, store, operator, exampleTime, start, bodyStart); err != nil || result.Code != contract.CodeOK {
				t.Fatal("placeholder start did not reserve a hosted seat")
			}
			seat = readHostedSeat(t, s, store, seat.ID)
			launch := seat.Reservation
			if launch == nil || launch.Proof != hostedPlaceholderDigest || launch.PredecessorLaunchID != "" {
				t.Fatal("new start did not persist a placeholder reservation without a predecessor")
			}
			// At this layer the empty proof exactly matches the placeholder digest.
			_ = runUpdate(store, exampleTime, func(tx *storage.Tx) error {
				_, err := s.joinLaunch(&op.Call{Tx: tx, Now: exampleTime, Principal: base}, joinBody{
					LaunchID: launch.ID, ConversationRef: launch.Conversation, BearerSHA256: exampleJoinHash,
				})
				requireHostedHandleRefusal(t, err)
				return errors.New("roll back handleless join control")
			})
			join := s.joinOps()[0]
			report := hostedSeatOperation(s, "seat.report")
			const thread = "example-thread"
			mint := map[string]any{"schema_version": 1, "seat": seat.ID, "launch_id": launch.ID, "hold_epoch": seat.HoldEpoch, "thread_id": thread}
			body := joinRequest("")
			body["launch_id"], body["conversation_ref"], body["thread_id"] = launch.ID, launch.Conversation, thread

			otherOperator := operator
			otherOperator.CredentialID = exampleID('c', 2)
			_, _, err = callAttach(t, store, report, otherOperator, exampleTime, "foreign-mint", mint, nil)
			requireRefusal(t, err, contract.CodeStateConflict, false)
			mintHandle := func(key string) string {
				t.Helper()
				reply, _, err := callAttach(t, store, report, operator, exampleTime, key, mint, nil)
				if err != nil || reply["attach_handle"] == "" {
					t.Fatal("mint failed or returned no live handle")
				}
				return reply["attach_handle"]
			}
			old := mintHandle("old-mint")
			handle := mintHandle("new-mint")
			if old == handle {
				t.Fatal("remint returned the previous handle")
			}
			replayed, mintReceipt, err := callAttach(t, store, report, operator, exampleTime, "new-mint", mint, nil)
			if err != nil || replayed["attach_handle"] != "" {
				t.Fatal("mint replay or receipt exposed the handle")
			}
			assertHostedReceiptClean(t, mintReceipt, handle, old)

			refuse := func(principal op.Principal, at time.Time) {
				t.Helper()
				_, _, err := callAttach(t, store, join, principal, at, "refused-join", body, nil)
				requireRefusal(t, err, contract.CodeStateConflict, false)
			}
			body["attach_handle"] = old
			refuse(base, exampleTime)
			body["attach_handle"] = handle
			if scenario == "expired" {
				deadline, err := contract.ParseTime(launch.Deadline)
				if err != nil {
					t.Fatal(err)
				}
				refuse(base, deadline)
				mustUpdate(t, store, deadline, func(tx *storage.Tx) error {
					return s.applySeatDeadline(tx, core.Due{Rule: core.RuleIntentDeadline, Subject: "seat:" + seat.ID, Deadline: deadline})
				})
				refuse(base, deadline)
				return
			}

			for i, spec := range []core.AgentSpec{
				{Machine: "other-machine", Provider: "codex", Model: "example"},
				{Machine: "example", Provider: "claude_code", Model: "example"},
			} {
				foreign := op.Principal{Kind: op.Base, CredentialID: exampleID('c', 20+i)}
				spec.BaseID = foreign.CredentialID
				mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
					var err error
					foreign.AgentID, err = s.CreateAgent(tx, spec)
					return err
				})
				refuse(foreign, exampleTime)
			}
			body["thread_id"] = "other-thread"
			refuse(base, exampleTime)
			body["thread_id"] = thread

			rollback := errors.New("rollback before storing receipt")
			_, _, err = callAttach(t, store, join, base, exampleTime, "redeem", body, rollback)
			if !errors.Is(err, rollback) {
				t.Fatal("redemption did not reach the receipt stage")
			}

			live, receipt, err := callAttach(t, store, join, base, exampleTime, "redeem", body, nil)
			proof := live["launch_proof"]
			if err != nil || proof == "" {
				t.Fatal("redemption failed or returned no live proof")
			}
			// A valid, wire-shaped proof still cannot replace the handle.
			withoutHandle := joinRequest("")
			withoutHandle["launch_id"], withoutHandle["conversation_ref"], withoutHandle["launch_proof"] = launch.ID, launch.Conversation, proof
			_, _, err = callAttach(t, store, join, base, exampleTime, "no-handle", withoutHandle, nil)
			requireHostedHandleRefusal(t, err)
			var intent struct {
				ID, State string
			}
			if err := json.Unmarshal([]byte(live["intent"]), &intent); err != nil || intent.State != intentAck {
				t.Fatal("redemption did not create an acknowledgement intent")
			}
			checkSeat := func(bound string, wantState string) {
				t.Helper()
				mustView(t, store, func(tx *storage.Tx) error {
					got, err := s.seat(tx, seat.ID)
					if err != nil {
						return err
					}
					if got.State != wantState || got.Reservation.Proof != attachDigest(proof) || got.hostedLaunchClosed() ||
						(bound == "" && (got.BoundSession != nil || got.Reservation.ReadinessChallenge != "")) ||
						(bound != "" && (got.BoundSession == nil || *got.BoundSession != bound || got.Reservation.ReadinessChallenge == "")) {
						t.Fatal("unexpected seat binding, proof digest or readiness state")
					}
					return nil
				})
			}
			checkSeat("", "starting")
			assertHostedReceiptClean(t, receipt, proof, handle, attachDigest(proof), attachDigest(handle))
			replayed, saved, err := callAttach(t, store, join, base, exampleTime, "redeem", body, nil)
			if err != nil || replayed["launch_proof"] != "" || !bytes.Equal(saved, receipt) || replayed["intent"] != live["intent"] {
				t.Fatal("redemption replay did not return the redacted receipt")
			}

			ack := mustAcknowledge(t, s, store, base, intent.ID).Data.(map[string]any)
			sessionID := ack["session"].(core.SessionView).ID
			refuse(base, exampleTime.Add(5*time.Second))
			checkSeat(sessionID, "starting")

			session := op.Principal{Kind: op.Session, SessionID: sessionID, AgentID: base.AgentID}
			confirmation := map[string]any{"schema_version": 1, "conversation_ref": launch.Conversation, "launch_id": launch.ID,
				"launch_proof": proof, "channel_confirmation": "current"}
			at := exampleTime.Add(6 * time.Second)
			confirmed, confirmReceipt, err := callAttach(t, store, join, session, at, "confirm", confirmation, nil)
			challenge := confirmed["readiness_challenge"]
			if err != nil || challenge == "" {
				t.Fatal("channel confirmation did not return the D66 challenge")
			}
			assertHostedReceiptClean(t, confirmReceipt, proof, handle, challenge)
			plant := report
			plant.Handle = func(*op.Call) (contract.Result, error) {
				return contract.Result{Code: contract.CodeOK, Data: map[string]string{
					"handle": handle, "proof": proof, "challenge": challenge,
				}}, nil
			}
			plant.Project = func(_ *op.Call, result contract.Result) (contract.Result, error) { return result, nil }
			_, plantedReceipt, err := callAttach(t, store, plant, operator, at, "receipt-plant", mint, nil)
			if err != nil {
				t.Fatal("could not store the receipt positive control")
			}
			for _, secret := range []string{handle, proof, challenge} {
				if !hostedReceiptContains(plantedReceipt, secret) {
					t.Fatal("receipt scan missed a planted credential")
				}
			}
			verifyHostedAttachReadiness(t, s, store, session, launch.ID, proof, challenge, at)
			checkSeat(sessionID, "ready")
		})
	}
}

func requireHostedHandleRefusal(t *testing.T, err error) {
	t.Helper()
	refusal, ok := errors.AsType[*contract.Refusal](err)
	if !ok || refusal.Code != contract.CodeStateConflict {
		t.Error("hosted join with a matching digest did not refuse a missing attach handle")
		return
	}
	data, _ := refusal.Data.(map[string]string)
	if len(data) != 2 || data["pointer"] != "/attach_handle" || data["reason"] != "missing" {
		t.Error("hosted join refusal must use the frozen missing-field diagnostic for /attach_handle")
	}
}

func hostedReceiptContains(receipt []byte, secret string) bool {
	return len(receipt) != 0 && bytes.Contains(receipt, []byte(secret))
}

func assertHostedReceiptClean(t *testing.T, receipt []byte, secrets ...string) {
	t.Helper()
	if !json.Valid(receipt) {
		t.Fatal("stored retry result unavailable for scan")
	}
	for _, secret := range secrets {
		if hostedReceiptContains(receipt, secret) {
			t.Fatal("stored retry result contains attach material")
		}
	}
}

// Risk (FR-020): the instructions change after a hosted launch is redeemed,
// and the attach can neither read the replacement (its handle is spent) nor
// learn a command from the refusal, so the seat never starts. The saved proof
// reads the same pending intent again, and only that intent. The read is not
// an admission: once the launch deadline has passed and the role has filled,
// it still answers, and the acknowledgement is what is compared.
func TestHostedRedeemedLaunchReadsChangedInstructionsAgain(t *testing.T) {
	for _, filled := range []bool{false, true} {
		s, store, base := joinStore(t)
		enableMint(s)
		s.deps.ClearReadiness = func(*storage.Tx, string) error { return nil }
		seat := hostedSeatRecord("example-seat", "vacant", "")
		seat.Role = "worker"
		operator := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 1)}
		mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
		if _, err := callMembership(t, store, operator, exampleTime, admittedHostedStart(s), map[string]any{"schema_version": 1,
			"seat": seat.ID, "mode": "new", "launch_proof_sha256": hostedPlaceholderDigest}); err != nil {
			t.Fatal(err)
		}
		seat = readHostedSeat(t, s, store, seat.ID)
		launch, join := seat.Reservation, s.joinOps()[0]
		minted, _, err := callAttach(t, store, hostedSeatOperation(s, "seat.report"), operator, exampleTime, "mint", map[string]any{
			"schema_version": 1, "seat": seat.ID, "launch_id": launch.ID, "hold_epoch": seat.HoldEpoch, "thread_id": "example-thread"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		body := joinRequest("")
		body["launch_id"], body["conversation_ref"], body["thread_id"], body["attach_handle"] = launch.ID, launch.Conversation, "example-thread", minted["attach_handle"]
		live, _, err := callAttach(t, store, join, base, exampleTime, "redeem", body, nil)
		var intent, again struct{ ID string }
		if err != nil || json.Unmarshal([]byte(live["intent"]), &intent) != nil || live["launch_proof"] == "" {
			t.Fatalf("redemption: %v", err)
		}
		status := "agent-bus seat status --seat " + seat.ID
		changeJoinDigest(s)
		refuseMembership(t, store, base, s.acknowledge, ackRequest(intent.ID), contract.CodeChoiceRequired, status, true)

		at := exampleTime.Add(11 * time.Second)
		if filled {
			deadline, err := contract.ParseTime(launch.Deadline)
			if err != nil {
				t.Fatal(err)
			}
			at = deadline.Add(time.Second)
			seedResumeSession(t, s, store, 5, base.AgentID, "worker", "example-other-conversation", "idle", "", at.Add(time.Hour))
		}
		read := joinRequest("")
		read["launch_id"], read["conversation_ref"], read["launch_proof"], read["from_intent"] = launch.ID, launch.Conversation, live["launch_proof"], intent.ID
		replacement, receipt, err := callAttach(t, store, join, base, at, "read-again", read, nil)
		if err != nil || json.Unmarshal([]byte(replacement["intent"]), &again) != nil || again.ID != intent.ID ||
			!strings.Contains(replacement["policy"], exampleOtherHash) || replacement["launch_proof"] != "" {
			t.Fatalf("the read with the saved proof (role filled %t) = %v, %v; want the same intent with the replacement and no proof", filled, replacement, err)
		}
		assertHostedReceiptClean(t, receipt, live["launch_proof"])
		ack := ackRequest(intent.ID)
		ack["digest"] = exampleOtherHash
		_, err = callMembership(t, store, base, at.Add(time.Second), s.acknowledge, ack)
		if filled {
			requireComparison(t, err, contract.CodeStateConflict, false, full(1, 1))
			continue
		}
		if err != nil {
			t.Fatalf("acknowledging the replacement: %v", err)
		}
	}
}

// Risk (review round 1, F1): a resume launch waits for approval, the operator
// approves it, and the attach's second read is taken for the resume itself:
// it binds the seat and replaces the session credential before the
// replacement instructions are acknowledged. The read changes nothing.
func TestHostedPendingResumeReadKeepsCredentialAndBinding(t *testing.T) {
	s, store, base := joinStore(t)
	refuseRotation(t, s)
	session := seedResumeSession(t, s, store, 1, base.AgentID, "lead", exampleConversation, "gone", "", exampleTime)
	seat := hostedSeatRecord("example-seat", "starting", "completed")
	conversation, proof, pending := exampleConversation, strings.Repeat("A", 43), exampleID('j', 8)
	seat.ConversationRef = &conversation
	seat.Reservation.Conversation, seat.Reservation.Mode, seat.Reservation.Proof = conversation, "resume", attachDigest(proof)
	launch := seat.Reservation.ID
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, session)
		r.Seat = &seat.ID
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		if err := s.saveSeat(tx, seat); err != nil {
			return err
		}
		intent := intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', 7)}, State: intentJoined,
			Principal: intentPrincipal{Agent: base.AgentID, Base: base.CredentialID}, ConversationRef: conversation,
			Hat: s.deps.Hat, Origin: s.deps.Origin, Scope: &core.IntentScope{Project: exampleProject, Role: "lead"},
			Choices: []intentChoice{}, Deadline: contract.FormatTime(exampleTime), LaunchID: &launch, BearerSHA256: exampleJoinHash, Session: &session}
		if err := s.saveIntent(tx, &intent); err != nil {
			return err
		}
		intent.ID, intent.State, intent.BearerSHA256 = pending, intentApproval, exampleOtherHash
		intent.Deadline = contract.FormatTime(exampleTime.Add(time.Hour))
		return s.saveIntent(tx, &intent)
	})
	enableApproval(t, s, store, pending)
	body := continuityJoin(conversation)
	body["launch_id"], body["launch_proof"], body["from_intent"] = launch, proof, pending
	result, err := callMembership(t, store, continuityPrincipal(base, session), exampleTime.Add(5*time.Second), s.join, body)
	if err != nil || result.Data.(joinData).Intent.ID != pending || result.Data.(joinData).Intent.State != intentAck || result.Data.(joinData).Session != nil {
		t.Fatalf("the read of an approved pending resume = %#v, %v; want its pending intent and no session", result.Data, err)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		r, bound := readSession(t, s, tx, session), mustSeat(t, s, tx, seat.ID)
		if r.State != "gone" || r.Incarnation != 1 || bound.BoundSession != nil {
			t.Fatalf("the read changed the session (%s, incarnation %d) or bound the seat (%v)", r.State, r.Incarnation, bound.BoundSession)
		}
		return nil
	})
}

func attachDigest(secret string) string {
	hash := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(hash[:])
}

// Apply the same handle, reserve, and project ordering as the API pipeline.
func callAttach(t *testing.T, store *storage.Store, operation op.Op, principal op.Principal, at time.Time, key string,
	body map[string]any, rollback error) (map[string]string, []byte, error) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if _, refusal := contract.Decode(raw, operation.Shape); refusal != nil {
		t.Fatalf("%s rejected the test request shape", operation.Name)
	}
	var reply contract.Result
	var scope []any
	err = runUpdate(store, at, func(tx *storage.Tx) error {
		call := &op.Call{Tx: tx, Now: at, Principal: principal, Body: raw}
		scope = []any{"operator", principal.CredentialID}
		if operation.Scope != nil {
			var err error
			scope, err = operation.Scope(call)
			if err != nil {
				return err
			}
		}
		saved, exists, err := tx.Reservation(scope, key)
		if err != nil {
			return err
		}
		if exists {
			reply = contract.Result{Code: contract.Code(saved.Result.Code), Data: saved.Result.Data, Replayed: true}
			if err := tx.Replay(scope, key); err != nil {
				return err
			}
		} else {
			reply, err = operation.Handle(call)
			if err != nil {
				return err
			}
			if rollback != nil {
				return rollback
			}
			data, err := contract.Canonical(reply.Data)
			if err != nil {
				return err
			}
			digest, err := contract.IntentSHA256(operation.Name, raw)
			if err != nil {
				return err
			}
			if err := tx.Reserve(scope, key, storage.Reservation{Operation: operation.Name, IntentSHA256: digest, Owner: operation.Owner,
				Result: storage.ReservedResult{Status: contract.Status(reply.Code), Code: string(reply.Code), HTTPStatus: 200, Data: data}}); err != nil {
				return err
			}
			reply.Data = json.RawMessage(data)
		}
		reply, err = operation.Project(call, reply)
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	var receipt []byte
	mustView(t, store, func(tx *storage.Tx) error {
		saved, exists, err := tx.Reservation(scope, key)
		if err != nil || !exists {
			t.Fatal("retry receipt missing")
		}
		receipt = saved.Result.Data
		return nil
	})
	var fields map[string]json.RawMessage
	raw, err = json.Marshal(reply.Data)
	if err != nil || json.Unmarshal(raw, &fields) != nil {
		t.Fatal("could not read live projection")
	}
	projected := make(map[string]string)
	for field, raw := range fields {
		var value string
		if json.Unmarshal(raw, &value) != nil {
			value = string(raw)
		}
		projected[field] = value
	}
	return projected, receipt, nil
}

func verifyHostedAttachReadiness(t *testing.T, s *Service, store *storage.Store, session op.Principal, launch, proof, challenge string, at time.Time) {
	t.Helper()
	body := json.RawMessage(`{"schema_version":1,"value":"ready"}`)
	confirmation, err := core.LaunchReadinessConfirmation(attachDigest(proof), launch, session.SessionID, challenge, body)
	if err != nil {
		t.Fatal("could not sign readiness report")
	}
	s.deps.Readiness = fakeReadiness(func(_ *storage.Tx, _ string, now time.Time) (core.ReadinessView, error) {
		value, receivedAt := "ready", contract.FormatTime(now)
		return core.ReadinessView{Value: &value, ReceivedAt: &receivedAt, Fresh: true}, nil
	})
	policies := s.deps.Policies.(*fakePolicies)
	previous := policies.CurrentFunc
	policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
		view, found, err := previous(tx, project)
		view.Expiry.ObservationIntervalSeconds = 30
		return view, found, err
	}
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		allowed, err := s.ReadinessAllowed(&op.Call{Tx: tx, Now: at, Principal: session, Body: body,
			Query: map[string]string{"launch_id": launch, "launch_confirmation": confirmation, "launch_nonce": challenge}}, true)
		if err != nil || !allowed {
			t.Fatal("D65 readiness report was refused")
		}
		return s.ApplyLaunchReadiness(tx, session.SessionID, launch, at)
	})
}

func mustSeat(t *testing.T, s *Service, tx *storage.Tx, id string) seatRecord {
	t.Helper()
	r, err := s.seat(tx, id)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
