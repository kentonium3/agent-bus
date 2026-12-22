package membership

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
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

func removeCall(tx *storage.Tx, id string, dry bool, digest string) *op.Call {
	body := fmt.Sprintf(`{"schema_version":1,"session":%q,"dry_run":%t`, id, dry)
	if !dry {
		body += fmt.Sprintf(`,"expected_effects_sha256":%q`, digest)
	}
	return &op.Call{Tx: tx, Now: tx.Now(), Principal: op.Principal{Kind: op.Operator}, Body: json.RawMessage(body + "}")}
}

func TestRemovePreviewWritesNothing(t *testing.T) {
	s, store := sessionStore(t)
	id := seedSession(t, s, store, 1, "working", "worker", exampleTime.Add(time.Minute))
	first := core.HeldClaim{DeliveryID: exampleID('d', 2), RequestSequence: 1}
	second := core.HeldClaim{DeliveryID: exampleID('d', 1), RequestSequence: 2}
	claims := []core.HeldClaim{first}
	stalls := 0
	holds := s.deps.Holds.(*fakeHolds)
	holds.HeldClaimsFunc = func(*storage.Tx, string) ([]core.HeldClaim, error) { return claims, nil }
	holds.StallHeldByFunc = func(_ *storage.Tx, got string, at time.Time) ([]contract.Effect, error) {
		stalls++
		if got != id || !at.Equal(exampleTime) {
			t.Fatalf("unexpected stall: %q at %v", got, at)
		}
		return []contract.Effect{{Kind: "work_claim", Target: first.DeliveryID, Result: "applied"},
			{Kind: "work_claim", Target: second.DeliveryID, Result: "applied"}}, nil
	}
	preview := func() string {
		t.Helper()
		before := generation(t, store)
		var digest string
		mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
			result, err := s.remove(removeCall(tx, id, true, ""))
			if err != nil {
				return err
			}
			data := result.Data.(map[string]any)
			effects := data["effects"].([]contract.Effect)
			want := departureEffects(id, "will_apply", "will_keep")
			for _, claim := range claims {
				want = append(want, contract.Effect{Kind: "work_claim", Target: claim.DeliveryID, Result: "will_apply"})
			}
			if data["session"].(core.SessionView).State != "working" || !slices.Equal(effects, want) {
				t.Fatalf("preview = %#v", result)
			}
			digest = data["effects_sha256"].(string)
			raw, err := contract.Canonical(effects)
			if err != nil {
				return err
			}
			if digest != fmt.Sprintf("%x", sha256.Sum256(raw)) {
				t.Fatalf("digest = %q, canonical effects = %s", digest, raw)
			}
			return nil
		})
		if actual := generation(t, store); actual != before || stalls != 0 {
			t.Fatalf("preview generation = %d, want %d, stall calls = %d", actual, before, stalls)
		}
		return digest
	}
	// A session caller's preview command names its own conversation, not the
	// target's; without one the preview would run with the operator's credential.
	caller := sessionRecord{RecordMeta: storage.RecordMeta{ID: exampleID('s', 2)}, Agent: exampleID('a', 2), ConversationRef: "example-conv-caller",
		Project: exampleProject, Role: "lead", State: "idle", Presence: "idle", Restriction: "none",
		LeaseDeadline: contract.FormatTime(exampleTime.Add(time.Minute)), Incarnation: 1}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error { return s.saveSession(tx, &caller) })
	before := generation(t, store)
	stale := preview()
	claims = append(claims, second)
	for _, tc := range []struct {
		principal op.Principal
		command   string
	}{
		{op.Principal{Kind: op.Operator}, "agent-bus session remove --session " + id + " --dry-run"},
		{op.Principal{Kind: op.Session, SessionID: caller.ID}, "agent-bus session remove --conversation example-conv-caller --session " + id + " --dry-run"},
	} {
		err := runUpdate(store, exampleTime, func(tx *storage.Tx) error {
			call := removeCall(tx, id, false, stale)
			call.Principal = tc.principal
			_, err := s.remove(call)
			return err
		})
		r := requireRefusal(t, err, contract.CodeApprovalStale, false)
		if r.Command != tc.command || generation(t, store) != before {
			t.Fatalf("stale refusal = %#v, want command %q, generation = %d", r, tc.command, generation(t, store))
		}
	}
	current := preview()
	for _, code := range []contract.Code{contract.CodeOK, contract.CodeUnchanged} {
		mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
			result, err := s.remove(removeCall(tx, id, false, current))
			if err != nil {
				return err
			}
			data := result.Data.(map[string]any)
			want := []contract.Effect{}
			if code == contract.CodeOK {
				want = append(departureEffects(id, "applied", "kept"),
					contract.Effect{Kind: "work_claim", Target: first.DeliveryID, Result: "applied"},
					contract.Effect{Kind: "work_claim", Target: second.DeliveryID, Result: "applied"})
			}
			if result.Code != code || data["session"].(core.SessionView).State != "retired" || !reflect.DeepEqual(data["effects"], want) {
				t.Fatalf("removal = %#v, want %s with effects %v", result, code, want)
			}
			return checkDue(s, tx, exampleTime.Add(time.Hour))
		})
	}
	if stalls != 1 {
		t.Fatalf("stall calls = %d, want 1", stalls)
	}
}

func TestRemovalValidationAndPolicy(t *testing.T) {
	s, store := sessionStore(t)
	descriptor := s.sessionOps()[3]
	if descriptor.Grant != "remove" || descriptor.Bearers != op.Session|op.Operator {
		t.Fatalf("remove descriptor = %#v", descriptor)
	}
	id := seedSession(t, s, store, 1, "left", "worker", exampleTime)
	mustView(t, store, func(tx *storage.Tx) error {
		_, err := s.remove(removeCall(tx, exampleID('s', 99), true, ""))
		requireRefusal(t, err, contract.CodeNotFound, false)
		result, err := s.remove(removeCall(tx, id, false, strings.Repeat("0", 64)))
		if err != nil || result.Code != contract.CodeUnchanged || !reflect.DeepEqual(result.Data.(map[string]any)["effects"], []contract.Effect{}) {
			t.Fatalf("remove left = %#v, %v", result, err)
		}
		return nil
	})
	for _, tc := range []struct {
		dry            bool
		suffix, reason string
	}{
		{false, "", "missing"},
		{true, fmt.Sprintf(`,"expected_effects_sha256":%q`, strings.Repeat("0", 64)), "not_allowed"},
	} {
		raw := fmt.Appendf(nil, `{"schema_version":1,"session":%q,"dry_run":%t%s}`, id, tc.dry, tc.suffix)
		_, err := contract.Decode(raw, descriptor.Shape)
		r := requireRefusal(t, err, contract.CodeRequestInvalid, false)
		if !reflect.DeepEqual(r.Data, map[string]any{"pointer": "/expected_effects_sha256", "reason": tc.reason}) {
			t.Fatalf("validation data = %#v", r.Data)
		}
	}
	for _, tc := range []struct {
		dry  bool
		kind op.BearerKind
		want op.Policy
	}{
		{true, op.Operator, op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}},
		{true, op.Session, op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}},
		{false, op.Operator, op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}},
		{false, op.Session, op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewIfStillLive}},
	} {
		raw := fmt.Appendf(nil, `{"dry_run":%t}`, tc.dry)
		if got := descriptor.Policy(raw, op.Principal{Kind: tc.kind}); got != tc.want {
			t.Fatalf("remove policy = %+v, want %+v", got, tc.want)
		}
	}
}
