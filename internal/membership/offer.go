package membership

import (
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type WaitingSelection struct {
	Agent        core.AgentView
	WaitingSince string
	Handle       string
}

type offerBody struct {
	Selection string `json:"selection"`
	Project   string `json:"project"`
	Role      string `json:"role"`
}

type intentOffer struct {
	By      string `json:"by"`
	Project string `json:"project"`
	Role    string `json:"role"`
}

const intentOffered = "offered"

func (s *Service) offerOps() []op.Op {
	return []op.Op{{Name: "session.offer", Method: "POST", Bearers: op.Session | op.Operator, Owner: "membership", OK: 200,
		Shape: offerShape, Scope: s.offerRetryScope, Handle: s.offer,
		Policy: sessionWritePolicy,
	}}
}

func selectionHandle(project, intent string) string {
	sum := sha256.Sum256([]byte(project + "/" + intent))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (s *Service) Waiting(tx *storage.Tx, project string) ([]WaitingSelection, error) {
	oldest := make(map[string]intentRecord)
	err := s.owned.In(tx).Scan("join_intents", nil, func(_ []any, raw []byte) error {
		var r intentRecord
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		if r.State == intentAvailable && (r.Scope == nil || r.inProject(project)) {
			id := r.Principal.Agent
			if previous, ok := oldest[id]; !ok || r.UpdatedAt < previous.UpdatedAt {
				oldest[id] = r
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	waiting := make([]WaitingSelection, 0, len(oldest))
	for id, r := range oldest {
		agent, err := s.Agent(tx, id)
		if err != nil {
			return nil, err
		}
		waiting = append(waiting, WaitingSelection{Agent: agent, WaitingSince: r.UpdatedAt, Handle: selectionHandle(project, r.ID)})
	}
	slices.SortFunc(waiting, func(a, b WaitingSelection) int {
		if order := cmp.Compare(a.WaitingSince, b.WaitingSince); order != 0 {
			return order
		}
		return cmp.Compare(a.Agent.ID, b.Agent.ID)
	})
	return waiting, nil
}

func (s *Service) offerCaller(c *op.Call, project string) (string, error) {
	if c.Principal.Kind == op.Operator {
		return "operator", nil
	}
	r, ok, err := s.loadSession(c.Tx, c.Principal.SessionID)
	if err != nil {
		return "", err
	}
	if !ok || !r.live() || r.Role != "lead" || r.Project != project {
		return "", contract.Refuse(contract.CodeForbidden)
	}
	deadline, err := contract.ParseTime(r.LeaseDeadline)
	if err != nil {
		return "", err
	}
	if !deadline.After(c.Now) {
		return "", contract.Refuse(contract.CodeForbidden)
	}
	_, published, err := s.deps.Policies.Role(c.Tx, project, "lead")
	if err != nil {
		return "", err
	}
	if !published {
		return "", contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "lead"})
	}
	return r.ID, nil
}

func (s *Service) offerRetryScope(c *op.Call) ([]any, error) {
	var body offerBody
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return nil, err
	}
	if _, err := s.offerCaller(c, body.Project); err != nil {
		return nil, err
	}
	// The project-bound selection identifies the target intent across offer retries.
	return []any{"offer", body.Project, body.Selection}, nil
}

func (s *Service) offer(c *op.Call) (contract.Result, error) {
	var body offerBody
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	by, err := s.offerCaller(c, body.Project)
	if err != nil {
		return contract.Result{}, err
	}
	var target intentRecord
	err = s.owned.In(c.Tx).Scan("join_intents", nil, func(_ []any, raw []byte) error {
		var r intentRecord
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		if selectionHandle(body.Project, r.ID) == body.Selection && (r.Scope == nil || r.inProject(body.Project)) {
			target = r
		}
		return nil
	})
	if err != nil {
		return contract.Result{}, err
	}
	if target.ID == "" {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	if target.State != intentAvailable {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	role, found, err := s.deps.Policies.Role(c.Tx, body.Project, body.Role)
	if err != nil {
		return contract.Result{}, err
	}
	if !found {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	scope := core.IntentScope{Project: body.Project, Role: body.Role}
	occupied, err := s.occupiedSlots(c.Tx)
	if err != nil {
		return contract.Result{}, err
	}
	if occupied[scope] >= role.Limit {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	target.State = intentOffered
	target.Scope = &scope
	target.Offer = &intentOffer{By: by, Project: body.Project, Role: body.Role}
	target.Choices = offerChoices(target)
	if err := s.saveIntent(c.Tx, &target); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"intent": target.view(), "choices": target.Choices}}, nil
}

func (s *Service) answerOffer(c *op.Call, r intentRecord, body joinBody) (contract.Result, error) {
	if r.BearerSHA256 != body.BearerSHA256 {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"intent": r.view(), "choices": r.Choices})
	}
	if body.Choice == "decline_offer" {
		if err := s.resetToMenu(c.Tx, &r); err != nil {
			return contract.Result{}, err
		}
		return joinResult(c, r, nil, nil), nil
	}
	open, err := s.joinRoleOpen(c.Tx, body)
	if err != nil {
		return contract.Result{}, err
	}
	if !open {
		return contract.Result{}, s.returnToMenu(c.Tx, &r)
	}
	policy, err := s.intentPolicy(c.Tx, r)
	if err != nil {
		return contract.Result{}, err
	}
	reference := body.WorkspaceRef
	if reference == "" && r.Workspace != nil {
		reference = r.Workspace.Reference
	}
	if err := s.prepareScopedIntent(c.Tx, &r, policy, reference); err != nil {
		return contract.Result{}, err
	}
	if err := s.saveIntent(c.Tx, &r); err != nil {
		return contract.Result{}, err
	}
	return joinResult(c, r, presentedPolicy(r, policy), nil), nil
}
