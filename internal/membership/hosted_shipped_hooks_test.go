//go:build !hostedintegration && (linux || darwin)

package membership

import (
	"bytes"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestHostedShippedHooksPreserveClosedReplies(t *testing.T) {
	// Risk: promoting the hosted hooks changes shipped behaviour while admission is closed.
	s, store, base := joinStore(t)
	operator := op.Principal{Kind: op.Operator, CredentialID: base.CredentialID}
	for _, provider := range []string{"claude_code", "codex"} {
		if core.HostedLaunchAllowed(runtime.GOOS, provider) {
			t.Skip("requires both shipped providers to be closed")
		}
	}
	closedReplies := func() map[string][]byte {
		seat := hostedSeatRecord("hosted-seat", "starting", "outstanding")
		mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
		ops := make(map[string]op.Op)
		for _, row := range append(s.seatOps(), s.joinOps()...) {
			ops[row.Name] = row
		}
		request := func(name string, principal op.Principal, body map[string]any) []byte {
			t.Helper()
			body["schema_version"] = 1
			raw, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			operation := ops[name]
			if _, invalid := contract.Decode(raw, operation.Shape); invalid != nil {
				return contract.RefusalEnvelope(name, invalid)
			}
			reply, err := callMembership(t, store, principal, exampleTime, operation.Handle, body)
			if err != nil {
				var refusal *contract.Refusal
				if !errors.As(err, &refusal) {
					t.Fatal(err)
				}
				return contract.RefusalEnvelope(name, refusal)
			}
			return contract.Envelope(name, reply)
		}
		evidence := func() map[string]any {
			return map[string]any{"seat": seat.ID, "launch_id": seat.Reservation.ID, "hold_epoch": seat.HoldEpoch,
				"dispatch": "completed", "process": "absent"}
		}
		report := evidence()
		report["dispatch"], report["process"] = "outstanding", "alive"
		step := func(name string) []byte {
			return request("seat.report", operator, map[string]any{"seat": seat.ID, "launch_id": seat.Reservation.ID,
				"hold_epoch": seat.HoldEpoch, "hosted_step": name})
		}
		replies := map[string][]byte{
			"start": request("seat.start", operator, map[string]any{"seat": seat.ID, "mode": "new", "launch_proof_sha256": hostedPlaceholderDigest}),
			"join": request("session.join", base, map[string]any{"launch_id": seat.Reservation.ID, "conversation_ref": seat.Reservation.Conversation,
				"attach_handle": strings.Repeat("H", 43), "thread_id": "example-thread", "bearer_sha256": exampleJoinHash}),
			"report":  request("seat.report", operator, report),
			"stop":    request("session.stop", operator, evidence()),
			"arm":     step("arm"),
			"abandon": step("abandon"),
		}
		// Give the foreign claim an otherwise eligible reservation.
		seat.Reservation.Proof, seat.Reservation.Launcher = hostedPlaceholderDigest, operator.CredentialID
		mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
		claimBody := func() map[string]any {
			return map[string]any{"seat": seat.ID, "launch_id": seat.Reservation.ID, "hold_epoch": seat.HoldEpoch, "claim": exampleJoinHash}
		}
		replies["unknown_step"] = step("foo")
		replies["claim_without_step"] = request("seat.report", operator, claimBody())
		replies["step_without_claim"] = step("claim")
		malformed := claimBody()
		malformed["hosted_step"], malformed["claim"] = "claim", "invalid"
		replies["malformed_claim"] = request("seat.report", operator, malformed)
		withDispatch := claimBody()
		withDispatch["hosted_step"], withDispatch["dispatch"] = "claim", "completed"
		replies["claim_with_dispatch"] = request("seat.report", operator, withDispatch)
		foreign := op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 9)}
		foreignClaim := claimBody()
		foreignClaim["hosted_step"] = "claim"
		replies["foreign_claim"] = request("seat.report", foreign, foreignClaim)
		return replies
	}
	configure, report, redeem, opened, gate := configureHostedAttach, configureHostedReport, redeemHostedAttach, hostedAttachOpened, hostedEvidenceGate
	t.Cleanup(func() {
		configureHostedAttach, configureHostedReport, redeemHostedAttach, hostedAttachOpened, hostedEvidenceGate = configure, report, redeem, opened, gate
	})
	configureHostedAttach, configureHostedReport, redeemHostedAttach, hostedAttachOpened, hostedEvidenceGate = nil, nil, nil, nil, nil
	before := closedReplies()
	configureHostedAttach, configureHostedReport, redeemHostedAttach, hostedAttachOpened, hostedEvidenceGate = configure, report, redeem, opened, gate
	// Risk: the shipped D79 shape drifts or a foreign launcher reaches the open-provider claim path.
	for name, want := range map[string][2]string{
		"unknown_step":        {"/hosted_step", "format"},
		"claim_without_step":  {"/hosted_step", "missing"},
		"step_without_claim":  {"/claim", "missing"},
		"malformed_claim":     {"/claim", "format"},
		"claim_with_dispatch": {"/dispatch", "not_allowed"},
		"foreign_claim":       {"", "unknown_member"},
	} {
		before[name] = contract.RefusalEnvelope("seat.report", contract.Refuse(contract.CodeRequestInvalid).
			WithData(map[string]string{"pointer": want[0], "reason": want[1]}))
	}
	for name, after := range closedReplies() {
		t.Run(name, func(t *testing.T) {
			if !bytes.Equal(before[name], after) {
				t.Errorf("closed hosted %s reply = %s, want %s", name, after, before[name])
			}
		})
	}

	// An existing create reservation still needs its launcher claim before dispatch.
	seat := hostedSeatRecord("hosted-seat", "starting", "outstanding")
	seat.Reservation.Proof, seat.Reservation.Launcher = hostedPlaceholderDigest, operator.CredentialID
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSeat(tx, seat) })
	for _, operation := range s.seatOps() {
		if operation.Name != "seat.report" {
			continue
		}
		body := map[string]any{"schema_version": 1, "seat": seat.ID, "launch_id": seat.Reservation.ID,
			"hold_epoch": seat.HoldEpoch, "hosted_step": "claim", "claim": exampleJoinHash}
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		if _, invalid := contract.Decode(raw, operation.Shape); invalid != nil {
			t.Fatalf("closed hosted create claim rejected at decoding: %s", invalid.Code)
		}
		reply, err := callMembership(t, store, operator, exampleTime, operation.Handle, body)
		if err != nil || reply.Code != contract.CodeOK {
			t.Fatalf("closed hosted create claim did not succeed: %s, %v", reply.Code, err)
		}
		body["claim"] = strings.Repeat("b", 64)
		refuseMembership(t, store, operator, operation.Handle, body, contract.CodeStateConflict, "", false)
	}
}
