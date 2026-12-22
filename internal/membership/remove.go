package membership

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var removeShape = func() *contract.Shape {
	shape := versioned(contract.RequiredMember("session", sessionIDShape), contract.RequiredMember("dry_run", boolShape),
		contract.Member{Name: "expected_effects_sha256", Shape: shaShape})
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		dryRun, _ := obj.Get("dry_run")
		if dryRun == obj.Has("expected_effects_sha256") {
			reason := "missing"
			if dryRun == true {
				reason = "not_allowed"
			}
			return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{
				"pointer": obj.Pointer("expected_effects_sha256"), "reason": reason,
			})
		}
		return nil
	}
	return shape
}()

type removalBody struct {
	Session  string `json:"session"`
	DryRun   bool   `json:"dry_run"`
	Expected string `json:"expected_effects_sha256"`
}

func removalPolicy(raw json.RawMessage, p op.Principal) op.Policy {
	var body struct {
		DryRun bool `json:"dry_run"`
	}
	_ = json.Unmarshal(raw, &body) // validated before policy selection
	if body.DryRun {
		return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
	}
	policy := op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}
	if p.Kind == op.Session {
		policy.Renew = op.RenewIfStillLive
	}
	return policy
}

func (s *Service) remove(c *op.Call) (contract.Result, error) {
	var body removalBody
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	r, ok, err := s.loadSession(c.Tx, body.Session)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	conversation := "" // the caller's own; the operator has none
	if c.Principal.Kind == op.Session {
		caller, ok, err := s.loadSession(c.Tx, c.Principal.SessionID)
		if err != nil {
			return contract.Result{}, err
		}
		if !ok || caller.Project != r.Project {
			return contract.Result{}, contract.Refuse(contract.CodeNotFound)
		}
		conversation = caller.ConversationRef
	}
	if r.departed() {
		return s.departureResult(c.Tx, &r, contract.CodeUnchanged, []contract.Effect{})
	}
	claims, err := s.deps.Holds.HeldClaims(c.Tx, r.ID)
	if err != nil {
		return contract.Result{}, err
	}
	preview := departureEffects(r.ID, "will_apply", "will_keep")
	for _, claim := range claims {
		preview = append(preview, contract.Effect{Kind: "work_claim", Target: claim.DeliveryID, Result: "will_apply"})
	}
	canonical, err := contract.Canonical(preview)
	if err != nil {
		return contract.Result{}, err
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(canonical))
	if body.DryRun {
		result, err := s.departureResult(c.Tx, &r, contract.CodeOK, preview)
		if err != nil {
			return contract.Result{}, err
		}
		result.Data.(map[string]any)["effects_sha256"] = digest
		return result, nil
	}
	if digest != body.Expected {
		return contract.Result{}, contract.Refuse(contract.CodeApprovalStale).
			WithCommand(contract.RemovalPreviewCommand(conversation, r.ID))
	}
	effects, err := s.depart(c.Tx, &r, "retired", c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	return s.departureResult(c.Tx, &r, contract.CodeOK, effects)
}

func departureEffects(id, applied, kept string) []contract.Effect {
	return []contract.Effect{
		{Kind: "session_record", Target: id, Result: applied},
		{Kind: "access", Target: id, Result: applied},
		{Kind: "addressed_mail", Target: id, Result: kept},
	}
}

func (s *Service) depart(tx *storage.Tx, r *sessionRecord, state string, at time.Time) ([]contract.Effect, error) {
	rule, lead := core.RuleSessionLease, leadCandidate(*r, r.Project)
	deadline, err := contract.ParseTime(r.LeaseDeadline)
	if r.State == "gone" {
		rule = core.RuleRetirement
		deadline, err = retirementDeadline(r)
	}
	if err != nil {
		return nil, err
	}
	r.State = state
	if err := s.saveSession(tx, r); err != nil {
		return nil, err
	}
	if err := s.replaceDeadline(tx, rule, r.ID, &deadline, nil); err != nil {
		return nil, err
	}
	if err := s.seatSessionEnded(tx, *r); err != nil {
		return nil, err
	}
	s.recordIdle(tx, r.ID, time.Time{}, false)
	claims, err := s.deps.Holds.StallHeldBy(tx, r.ID, at)
	if err != nil {
		return nil, err
	}
	if err := s.noteAssignee(tx, r.ID, at, false); err != nil {
		return nil, err
	}
	if err := s.leadDeparted(tx, r.Project, lead, at); err != nil {
		return nil, err
	}
	return append(departureEffects(r.ID, "applied", "kept"), claims...), nil
}

func (s *Service) departureResult(tx *storage.Tx, r *sessionRecord, code contract.Code, effects []contract.Effect) (contract.Result, error) {
	view, err := s.sessionView(tx, r)
	if err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: code, Data: map[string]any{"session": view, "effects": effects}}, nil
}
