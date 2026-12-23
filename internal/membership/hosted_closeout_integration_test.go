//go:build hostedintegration && (linux || darwin)

package membership

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func hostedSeatOperation(s *Service, name string) op.Op {
	for _, operation := range s.seatOps() {
		if operation.Name == name {
			return operation
		}
	}
	panic("missing seat operation: " + name)
}

// Exercise the writer after admission, with the API's feature fence owned by WP02.
func admittedHostedStart(s *Service) func(*op.Call) (contract.Result, error) {
	policies := s.deps.Policies.(*fakePolicies)
	current := policies.CurrentFunc
	policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
		policy, ok, err := current(tx, project)
		policy.Expiry.LaunchJoinSeconds = 60
		return policy, ok, err
	}
	return func(c *op.Call) (contract.Result, error) { return s.startSeatWithAdmission(c, true) }
}

func hostedReportBody(seat seatRecord) map[string]any {
	return map[string]any{"schema_version": 1, "seat": seat.ID, "launch_id": seat.Reservation.ID, "hold_epoch": seat.HoldEpoch}
}

func resetHostedAttachMaps() {
	attachMu.Lock()
	defer attachMu.Unlock()
	clear(attachHandles)
}

func TestHostedNewSeatBindsAfterControllerRestart(t *testing.T) {
	// Losing transient attach state must not strand a redeemed launch before
	// acknowledgement, channel confirmation or readiness can bind it.
	s, store, base := joinStore(t)
	enableMint(s)
	s.deps.ClearReadiness = func(*storage.Tx, string) error { return nil }
	seat := hostedSeatRecord("example-seat", "starting", "outstanding")
	seat.Role, seat.Reservation.Proof = "worker", hostedPlaceholderDigest
	launch := seat.Reservation
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })

	launcher := op.Principal{Kind: op.Operator, CredentialID: launch.Launcher}
	mint := hostedReportBody(seat)
	mint["thread_id"] = "example-thread"
	minted, _, err := callAttach(t, store, hostedSeatOperation(s, "seat.report"), launcher, exampleTime, "restart-mint", mint, nil)
	if err != nil || minted["attach_handle"] == "" {
		t.Fatal("could not mint the test handle")
	}
	body := joinRequest("")
	body["launch_id"], body["conversation_ref"] = launch.ID, launch.Conversation
	body["thread_id"], body["attach_handle"] = mint["thread_id"], minted["attach_handle"]
	join := s.joinOps()[0]
	redeemed, _, err := callAttach(t, store, join, base, exampleTime, "restart-redeem", body, nil)
	var intent struct{ ID string }
	proof := redeemed["launch_proof"]
	if err != nil || proof == "" || json.Unmarshal([]byte(redeemed["intent"]), &intent) != nil {
		t.Fatal("could not redeem the new-mode launch")
	}

	resetHostedAttachMaps()
	ack := mustAcknowledge(t, s, store, base, intent.ID).Data.(map[string]any)
	session := op.Principal{Kind: op.Session, SessionID: ack["session"].(core.SessionView).ID, AgentID: base.AgentID}
	at := exampleTime.Add(time.Second)
	confirmed, _, err := callAttach(t, store, join, session, at, "restart-confirm", map[string]any{
		"schema_version": 1, "conversation_ref": launch.Conversation, "launch_id": launch.ID,
		"launch_proof": proof, "channel_confirmation": "current",
	}, nil)
	if err != nil || confirmed["readiness_challenge"] == "" {
		t.Fatal("redeemed launch could not confirm its channel after restart")
	}
	verifyHostedAttachReadiness(t, s, store, session, launch.ID, proof, confirmed["readiness_challenge"], at)
	saved := readHostedSeat(t, s, store, seat.ID)
	if saved.State != "ready" || saved.BoundSession == nil || *saved.BoundSession != session.SessionID {
		t.Fatal("redeemed launch lost its seat binding after restart")
	}
}

func TestHostedStopAndCloseoutReleaseFromDurableEvidence(t *testing.T) {
	// A restart must preserve the evidence decision, and a foreign operator
	// must not be able to release a redeemed reservation with a report.
	for _, process := range []string{"alive", "unknown"} {
		t.Run(process, func(t *testing.T) {
			s, store, _ := joinStore(t)
			seat := hostedSeatRecord("example-seat", "starting", "outstanding")
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
			resetHostedAttachMaps()
			launcher := op.Principal{Kind: op.Operator, CredentialID: seat.Reservation.Launcher}
			foreign := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 2)}
			stop := hostedReportBody(seat)
			stop["dispatch"], stop["process"] = "completed", "absent"
			_, err := callMembership(t, store, foreign, exampleTime, s.stopSeat, stop)
			requireRefusal(t, err, contract.CodeStateConflict, false)

			stop["process"] = process
			got, err := callMembership(t, store, launcher, exampleTime, s.stopSeat, stop)
			if err != nil || got.Data.(seatStartResult).Seat.State != "uncertain" {
				t.Fatal("stop without absence released the redeemed reservation")
			}
			stop["process"] = "absent"
			handle := s.reportSeat
			if process == "alive" {
				handle = s.stopSeat
			}
			got, err = callMembership(t, store, launcher, exampleTime, handle, stop)
			if err != nil || got.Code != contract.CodeOK || readHostedSeat(t, s, store, seat.ID).Reservation != nil {
				t.Fatal("affirmative launcher evidence failed to release after restart")
			}
		})
	}
}

func TestHostedStopOrdersReleaseAgainstAttachRedemption(t *testing.T) {
	// Both orders run through the same controller write paths. Winning release
	// voids the handle, and winning redemption requires affirmative evidence.
	for i, order := range []string{"launcher releases first", "foreign operator releases first", "redemption first"} {
		t.Run(order, func(t *testing.T) {
			s, store, base := joinStore(t)
			seat := hostedSeatRecord("example-seat", "starting", "outstanding")
			seat.Role, seat.Reservation.Proof = "worker", hostedPlaceholderDigest
			launch := seat.Reservation
			launcher := op.Principal{Kind: op.Operator, CredentialID: launch.Launcher}
			stopper := launcher
			if i == 1 {
				stopper.CredentialID = exampleID('c', 2)
			}
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
			resetHostedAttachMaps()
			t.Cleanup(resetHostedAttachMaps)
			report := hostedSeatOperation(s, "seat.report")
			mint := hostedReportBody(seat)
			mint["thread_id"] = "example-thread"
			reply, _, err := callAttach(t, store, report, launcher, exampleTime, "mint", mint, nil)
			if err != nil || reply["attach_handle"] == "" {
				t.Fatal("could not mint the test handle")
			}
			body := joinRequest("")
			body["launch_id"], body["conversation_ref"] = launch.ID, launch.Conversation
			body["thread_id"], body["attach_handle"] = mint["thread_id"], reply["attach_handle"]
			redeem := func() (map[string]string, error) {
				reply, _, err := callAttach(t, store, s.joinOps()[0], base, exampleTime, "redeem", body, nil)
				return reply, err
			}
			stop := hostedReportBody(seat)
			stop["process"], stop["dispatch"] = "unknown", "unknown"
			otherID := exampleID('l', 2)
			other := attachHandle{thread: "other-thread"}
			attachMu.Lock()
			attachHandles[otherID] = other
			attachMu.Unlock()

			if i == 2 {
				reply, err := redeem()
				if err != nil || reply["launch_proof"] == "" {
					t.Fatal("redemption did not precede stop")
				}
				_, err = callMembership(t, store, stopper, exampleTime, s.stopSeat, stop)
				if err != nil || readHostedSeat(t, s, store, seat.ID).State != "uncertain" {
					t.Fatal("lost-handle stop released an unbound seat with a redeemed proof")
				}
				stop["process"], stop["dispatch"] = "absent", "completed"
			}
			_, err = callMembership(t, store, stopper, exampleTime, s.stopSeat, stop)
			if err != nil {
				t.Fatal("stop failed to release the reservation")
			}
			saved := readHostedSeat(t, s, store, seat.ID)
			if saved.State != "vacant" || saved.Reservation != nil || saved.BoundSession != nil {
				t.Fatal("release did not vacate the seat")
			}
			if i != 2 {
				_, err := redeem()
				requireRefusal(t, err, contract.CodeStateConflict, false)
				start, err := json.Marshal(map[string]any{"schema_version": 1, "seat": seat.ID,
					"mode": "new", "launch_proof_sha256": hostedPlaceholderDigest})
				if err != nil {
					t.Fatal(err)
				}
				mustView(t, store, func(tx *storage.Tx) error {
					call := &op.Call{Tx: tx, Now: exampleTime, Principal: launcher, Body: start}
					_, err := s.startSeat(call)
					if err != nil || call.HostedStartSeat != seat.ID {
						t.Fatal("released reservation still blocks a new start at membership admission")
					}
					return nil
				})
			}
			attachMu.Lock()
			_, handleLeft := attachHandles[launch.ID]
			otherHandle, otherPresent := attachHandles[otherID]
			attachMu.Unlock()
			if handleLeft || !otherPresent || otherHandle != other {
				t.Fatal("release failed to prune exactly one launch")
			}
		})
	}
}

func readHostedSeat(t *testing.T, s *Service, store *storage.Store, id string) (seat seatRecord) {
	t.Helper()
	mustView(t, store, func(tx *storage.Tx) error {
		var err error
		seat, err = s.seat(tx, id)
		return err
	})
	return seat
}

func TestHostedClaimReopensLegacyReservationAndFencesSecondHome(t *testing.T) {
	// Old format-3 reservations have no claim. The first claimant owns
	// creation, and a retry of that claim leaves the seat record untouched.
	fixture, _, _ := joinStore(t)
	root := t.TempDir()
	store, err := storage.Create(root, storage.Meta{Hat: fixture.deps.Hat, BusOrigin: fixture.deps.Origin}, Families(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	s := New(store.Owner("membership"), nil, fixture.deps)
	seat := hostedSeatRecord("example-seat", "starting", "outstanding")
	seat.Reservation.Proof = hostedPlaceholderDigest
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = storage.Open(root, Families(), storage.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s = New(store.Owner("membership"), nil, fixture.deps)
	if readHostedSeat(t, s, store, seat.ID).Reservation.HostedCreateClaim != "" {
		t.Fatal("legacy reservation acquired a claim on reopen")
	}
	launcher := op.Principal{Kind: op.Operator, CredentialID: seat.Reservation.Launcher}
	report := hostedSeatOperation(s, "seat.report")
	body := hostedReportBody(seat)
	body["hosted_step"], body["claim"] = "claim", exampleJoinHash
	_, receipt, err := callAttach(t, store, report, launcher, exampleTime, "claim", body, nil)
	if err != nil {
		t.Fatal("first claim failed")
	}
	assertHostedReceiptClean(t, receipt, exampleJoinHash)
	claimed := readHostedSeat(t, s, store, seat.ID)
	if claimed.Reservation.HostedCreateClaim != exampleJoinHash {
		t.Fatal("first claim was not saved")
	}
	if _, _, err := callAttach(t, store, report, launcher, exampleTime.Add(time.Second), "same", body, nil); err != nil {
		t.Fatal("same claim did not succeed")
	}
	body["claim"] = exampleOtherHash
	_, _, err = callAttach(t, store, report, launcher, exampleTime.Add(time.Second), "other", body, nil)
	requireRefusal(t, err, contract.CodeStateConflict, false)
	after := readHostedSeat(t, s, store, seat.ID)
	if after.Reservation.HostedCreateClaim != exampleJoinHash || after.UpdatedAt != claimed.UpdatedAt {
		t.Fatal("same or conflicting claim rewrote the seat")
	}
}

func TestHostedResumeHandleArmAndAbandonGate(t *testing.T) {
	// A join racing the own-run check cannot revive a session early. A
	// launcher can abandon any still-unbound placeholder, including after arm.
	for _, phase := range []string{"redeem", "abandon after arm", "abandon after restart"} {
		t.Run(phase, func(t *testing.T) {
			s, store, base := joinStore(t)
			enableMint(s)
			s.deps.ClearReadiness = func(*storage.Tx, string) error { return nil }
			s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(*storage.Tx, string, string) (string, error) {
				return exampleID('c', 11), nil
			}
			seat := hostedSeatRecord("example-seat", "starting", "outstanding")
			seat.Role, seat.Reservation.Proof = "worker", hostedPlaceholderDigest
			resetHostedAttachMaps()
			t.Cleanup(resetHostedAttachMaps)
			launcher := op.Principal{Kind: op.Operator, CredentialID: seat.Reservation.Launcher}
			report, join := hostedSeatOperation(s, "seat.report"), s.joinOps()[0]
			mint := func(at time.Time, key string) string {
				t.Helper()
				body := hostedReportBody(seat)
				body["thread_id"] = "example-thread"
				reply, _, err := callAttach(t, store, report, launcher, at, key, body, nil)
				if err != nil || reply["attach_handle"] == "" {
					t.Fatal("mint failed")
				}
				return reply["attach_handle"]
			}
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
			body := joinRequest("")
			body["launch_id"], body["conversation_ref"], body["thread_id"] = seat.Reservation.ID, seat.Reservation.Conversation, "example-thread"
			body["attach_handle"] = mint(exampleTime, "new-mint")
			reply, _, err := callAttach(t, store, join, base, exampleTime, "new-join", body, nil)
			oldProof := reply["launch_proof"]
			var intent struct{ ID string }
			if err != nil || oldProof == "" || json.Unmarshal([]byte(reply["intent"]), &intent) != nil {
				t.Fatal("could not attach the predecessor")
			}
			ack := mustAcknowledge(t, s, store, base, intent.ID).Data.(map[string]any)
			session := op.Principal{Kind: op.Session, AgentID: base.AgentID, CredentialID: exampleID('c', 10),
				SessionID: ack["session"].(core.SessionView).ID}
			at := exampleTime.Add(5 * time.Second)
			evidence := hostedReportBody(seat)
			evidence["process"], evidence["dispatch"] = "absent", "completed"
			evidence["bound_session"] = session.SessionID
			if _, err := callMembership(t, store, launcher, at, s.stopSeat, evidence); err != nil {
				t.Fatal("could not retire the predecessor session")
			}
			resetHostedAttachMaps()
			prior := seat.Reservation.ID
			start := map[string]any{"schema_version": 1, "seat": seat.ID, "mode": "resume",
				"launch_proof_sha256": hostedPlaceholderDigest}
			result, err := callMembership(t, store, launcher, at, admittedHostedStart(s), start)
			if err != nil || result.Code != contract.CodeOK {
				t.Fatal("admitted resume did not reserve a hosted seat")
			}
			mustView(t, store, func(tx *storage.Tx) error {
				status, err := s.seatStatus(&op.Call{Tx: tx, Principal: launcher, Now: at, Query: map[string]string{"seat": seat.ID}})
				if err != nil {
					return err
				}
				view := status.Data.(map[string]any)["seat"].(seatView)
				if view.Launch == nil || view.Launch.PredecessorLaunchID != prior || view.Launch.Dispatch != "outstanding" {
					t.Fatal("seat status did not show the predecessor before dispatch")
				}
				return nil
			})
			seat = readHostedSeat(t, s, store, seat.ID)
			launch := seat.Reservation
			handle := mint(at, "resume-mint")
			body["launch_id"], body["attach_handle"], body["bearer_sha256"] = launch.ID, handle, exampleOtherHash
			step := hostedReportBody(seat)
			stepCall := func(p op.Principal, name, key string) error {
				t.Helper()
				step["hosted_step"] = name
				_, receipt, err := callAttach(t, store, report, p, at, key, step, nil)
				if err == nil {
					assertHostedReceiptClean(t, receipt, handle)
				}
				return err
			}
			foreign := launcher
			foreign.CredentialID = exampleID('c', 2)
			step["claim"] = exampleJoinHash
			requireRefusal(t, stepCall(foreign, "claim", "foreign-claim"), contract.CodeStateConflict, false)
			delete(step, "claim")
			for _, name := range []string{"arm", "abandon"} {
				requireRefusal(t, stepCall(foreign, name, "foreign-"+name), contract.CodeStateConflict, false)
			}
			for _, name := range []string{"unknown", "arm"} {
				step["hosted_step"] = name
				if name == "arm" {
					step["thread_id"] = "example-thread"
				}
				raw, err := json.Marshal(step)
				if err != nil {
					t.Fatal(err)
				}
				if _, refusal := contract.Decode(raw, report.Shape); refusal == nil || refusal.Code != contract.CodeRequestInvalid {
					t.Fatal("ambiguous or unknown hosted step passed shape validation")
				}
			}
			delete(step, "thread_id")
			_, _, err = callAttach(t, store, join, session, at, "unarmed", body, nil)
			if requireRefusal(t, err, contract.CodeBusy, false).RetryAfter <= 0 {
				t.Fatal("unarmed refusal omitted retry advice")
			}
			if phase == "abandon after restart" {
				resetHostedAttachMaps()
				requireRefusal(t, stepCall(launcher, "arm", "missing-arm"), contract.CodeStateConflict, false)
			} else if err := stepCall(launcher, "arm", "arm"); err != nil {
				t.Fatal("matching launcher failed to arm")
			}
			if phase != "redeem" {
				if err := stepCall(launcher, "abandon", "abandon"); err != nil || readHostedSeat(t, s, store, seat.ID).State != "uncertain" {
					t.Fatal("abandon did not mark the seat uncertain")
				}
				requireRefusal(t, stepCall(launcher, "arm", "late-arm"), contract.CodeStateConflict, false)
				_, _, err := callAttach(t, store, join, session, at, "late-redeem", body, nil)
				requireRefusal(t, err, contract.CodeStateConflict, false)
				return
			}
			_, _, err = callAttach(t, store, join, base, at, "wrong-session", body, nil)
			requireRefusal(t, err, contract.CodeStateConflict, false)
			reply, receipt, err := callAttach(t, store, join, session, at, "armed", body, nil)
			if err != nil || reply["launch_proof"] == "" {
				t.Fatal("armed resume did not redeem")
			}
			var joined core.IntentView
			if json.Unmarshal([]byte(reply["intent"]), &joined) != nil || joined.LaunchID == nil || *joined.LaunchID != launch.ID {
				t.Fatal("the next resume would look up the wrong predecessor")
			}
			assertHostedReceiptClean(t, receipt, handle, reply["launch_proof"])
			saved := readHostedSeat(t, s, store, seat.ID)
			if saved.BoundSession == nil || *saved.BoundSession != session.SessionID || saved.Reservation.Proof != attachDigest(reply["launch_proof"]) {
				t.Fatal("resume failed to rebind the gone session")
			}
			// An old launch ID or proof must fail even with the current session.
			binding := map[string]any{"schema_version": 1, "conversation_ref": launch.Conversation,
				"launch_id": launch.ID, "launch_proof": reply["launch_proof"], "channel_confirmation": "current"}
			if _, err := callMembership(t, store, session, at, s.confirmLaunchChannel, binding); err != nil {
				t.Fatal("current launch binding was refused")
			}
			binding["launch_id"] = prior
			_, err = callMembership(t, store, session, at, s.confirmLaunchChannel, binding)
			requireRefusal(t, err, contract.CodeStateConflict, false)
			binding["launch_id"], binding["launch_proof"] = launch.ID, oldProof
			_, err = callMembership(t, store, session, at, s.confirmLaunchChannel, binding)
			requireRefusal(t, err, contract.CodeStateConflict, false)
			requireRefusal(t, stepCall(launcher, "abandon", "late-abandon"), contract.CodeStateConflict, false)
		})
	}
}
