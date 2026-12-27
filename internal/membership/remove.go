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
	// Every transition due by now applies first, at its own time, so an
	// unswept lapse runs its away hooks before the removal ends the hold.
	// The preview judges the same state and writes nothing; a transition
	// to gone that it only projects would stall every claim the session holds.
	judge, stalled := s.advance, false
	if body.DryRun {
		judge, stalled = s.effective, r.State != "gone"
	}
	if _, err := judge(c.Tx, &r, c.Now); err != nil {
		return contract.Result{}, err
	}
	// A deliberate removal supersedes a rule retirement, so it cannot resume.
	supersede := r.Retirement != nil && r.Retirement.Cause == "rule"
	if r.departed() && !supersede {
		return s.departureResult(c.Tx, &r, contract.CodeUnchanged, []contract.Effect{})
	}
	// A rule-retired session holds no claim, and its removal has the three
	// ordinary effects. Only revocation reports the single record.
	preview := departureEffects(r.ID, "will_apply", "will_keep")
	if !supersede && !(stalled && r.State == "gone") {
		claims, err := s.deps.Holds.HeldClaims(c.Tx, r.ID)
		if err != nil {
			return contract.Result{}, err
		}
		for _, claim := range claims {
			preview = append(preview, contract.Effect{Kind: "work_claim", Target: claim.DeliveryID, Result: "will_apply"})
		}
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
	var effects []contract.Effect
	if supersede {
		_, err = s.supersedeRule(c.Tx, &r)
		effects = departureEffects(r.ID, "applied", "kept")
	} else {
		effects, err = s.depart(c.Tx, &r, "retired", c.Now)
	}
	if err != nil {
		return contract.Result{}, err
	}
	return s.departureResult(c.Tx, &r, contract.CodeOK, effects)
}

// supersedeRule makes a rule retirement deliberate and keeps its time. The
// conversation can no longer come back, so its join seat is retired (D135).
func (s *Service) supersedeRule(tx *storage.Tx, r *sessionRecord) ([]contract.Effect, error) {
	r.Retirement = &core.SessionRetirement{Cause: "deliberate", At: r.Retirement.At}
	if err := s.endJoinSeat(tx, *r, true); err != nil {
		return nil, err
	}
	return []contract.Effect{{Kind: "session_record", Target: r.ID, Result: "applied"}}, s.saveSession(tx, r)
}

func departureEffects(id, applied, kept string) []contract.Effect {
	return []contract.Effect{
		{Kind: "session_record", Target: id, Result: applied},
		{Kind: "access", Target: id, Result: applied},
		{Kind: "addressed_mail", Target: id, Result: kept},
	}
}

// depart ends a session by command: left, or retired deliberately. From away
// it also ends the hold.
func (s *Service) depart(tx *storage.Tx, r *sessionRecord, state string, at time.Time) ([]contract.Effect, error) {
	lead, away := leadCandidate(*r, r.Project), r.State == "away"
	rule, deadline, err := pendingDeadline(r)
	if err != nil {
		return nil, err
	}
	r.State, r.AwaySince = state, nil
	if state == "retired" {
		r.Retirement = &core.SessionRetirement{Cause: "deliberate", At: contract.FormatTime(at)}
	}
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
	if away {
		if err := s.sessionBack(tx, r, at); err != nil {
			return nil, err
		}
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
