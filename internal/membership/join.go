package membership

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var intentIDShape = pattern(`^j-[0-9a-z]{26}$`)

type joinBody struct {
	ConversationRef string `json:"conversation_ref"`
	BearerSHA256    string `json:"bearer_sha256"`
	Project         string `json:"project"`
	Role            string `json:"role"`
	LaunchID        string `json:"launch_id"`
	FromIntent      string `json:"from_intent"`
	Choice          string `json:"choice"`
	WorkspaceRef    string `json:"workspace_ref"`
}

func joinPolicy(json.RawMessage, op.Principal) op.Policy {
	return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}
}

func (s *Service) boundJoinBody(c *op.Call) (joinBody, error) {
	var body joinBody
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return body, err
	}
	if c.Principal.Kind == op.Session {
		r, ok, err := s.loadSession(c.Tx, c.Principal.SessionID)
		if err != nil {
			return body, err
		}
		if !ok || r.State != "gone" || r.Agent != c.Principal.AgentID ||
			r.ConversationRef != body.ConversationRef || r.Project != body.Project || r.Role != body.Role {
			return body, contract.Refuse(contract.CodeStateConflict)
		}
	}
	return body, nil
}

func (s *Service) joinRetryScope(c *op.Call) ([]any, error) {
	body, err := s.boundJoinBody(c)
	if err != nil {
		return nil, err
	}
	return []any{"base", c.Principal.AgentID, body.ConversationRef}, nil
}

func (s *Service) joinOps() []op.Op {
	return []op.Op{
		{Name: "session.join", Method: "POST", Bearers: op.Base | op.Session, Owner: "membership",
			OK: 200, Shape: joinShape, Policy: joinPolicy, Scope: s.joinRetryScope, Handle: s.join, Warnings: joinWarnings},
		{Name: "governance.acknowledge", Method: "POST", Bearers: op.Base | op.Session, Owner: "membership",
			OK: 200, Shape: acknowledgeShape, Policy: sessionWritePolicy, Scope: s.acknowledgeRetryScope, Handle: s.acknowledge, Warnings: acknowledgementWarnings},
	}
}

func (s *Service) checkJoinHash(tx *storage.Tx, hash string) error {
	taken, err := s.deps.Credentials.HashTaken(tx, hash)
	if err == nil && taken {
		return contract.Refuse(contract.CodeStateConflict)
	}
	return err
}

func (s *Service) join(c *op.Call) (contract.Result, error) {
	body, err := s.boundJoinBody(c)
	if err != nil {
		return contract.Result{}, err
	}
	if body.LaunchID != "" {
		return contract.Result{}, contract.Refuse(contract.CodeUnsupported).WithData(map[string]any{
			"pointer": "/launch_id", "supported": []string{},
		})
	}
	if err := s.checkJoinHash(c.Tx, body.BearerSHA256); err != nil {
		return contract.Result{}, err
	}
	agent := c.Principal.AgentID
	intents, err := s.conversationIntents(c.Tx, agent, body.ConversationRef)
	if err != nil {
		return contract.Result{}, err
	}
	var answer intentRecord
	if body.FromIntent != "" {
		if c.Principal.Kind == op.Base {
			for _, r := range intents {
				if r.ID == body.FromIntent && r.Principal.Base != c.Principal.CredentialID {
					return contract.Result{}, contract.Refuse(contract.CodeNotFound)
				}
			}
		}
		if err := checkMenuAnswer(intents, body); err != nil {
			return contract.Result{}, err
		}
		answer = newestIntent(intents)
		if answer.State == intentOffered && body.Choice == "decline_offer" {
			return s.answerOffer(c, answer, body)
		}
		if answer.State == intentOffered || answer.State == intentWorkspace {
			body.Project, body.Role = answer.Scope.Project, answer.Scope.Role
		}
	}
	scope := core.IntentScope{Project: body.Project, Role: body.Role}
	gone, err := s.joinSession(c.Tx, agent, body.ConversationRef, scope)
	if err != nil {
		return contract.Result{}, err
	}
	if gone.ID != "" {
		if c.Principal.Kind != op.Session || c.Principal.SessionID != gone.ID {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
		return s.rejoin(c, body, &gone, intents)
	}
	if answer.State == intentOffered {
		return s.answerOffer(c, answer, body)
	}
	for _, r := range intents {
		if c.Principal.Kind == op.Base && r.Principal.Base != c.Principal.CredentialID {
			continue
		}
		if r.pending() && (body.Project == "" && (r.Scope == nil || r.State == intentOffered) ||
			r.Scope != nil && *r.Scope == scope) {
			if r.BearerSHA256 != body.BearerSHA256 {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict).
					WithData(map[string]any{"intent": r.view()})
			}
			if body.WorkspaceRef != "" {
				if r.State == intentWorkspace {
					return s.chooseWorkspace(c, r, body.WorkspaceRef)
				}
				if r.Workspace != nil && r.Workspace.Reference != body.WorkspaceRef {
					return contract.Result{}, choiceConflict(r)
				}
			}
			return s.pendingJoinResult(c, r)
		}
	}
	return s.newJoin(c, body, intents)
}

func checkMenuAnswer(intents []intentRecord, body joinBody) error {
	id := body.FromIntent
	for _, r := range intents {
		if r.ID == id {
			newest := newestIntent(intents)
			if newest.ID != id {
				if body.Choice != "" {
					return choiceConflict(newest)
				}
				return choiceRequired(newest, staleChoices(newest))
			}
			switch {
			case newest.State == intentAvailable && body.Choice == "":
				return nil
			case newest.State == intentOffered && (body.Choice == "accept_offer" || body.Choice == "decline_offer"),
				newest.State == intentWorkspace && body.Choice == "use_approved_clone":
				if body.Project == "" || *newest.Scope == (core.IntentScope{Project: body.Project, Role: body.Role}) {
					return nil
				}
				return choiceConflict(newest)
			}
			return choiceRequired(newest, staleChoices(newest))
		}
	}
	if body.Choice != "" {
		return choiceConflict(newestIntent(intents))
	}
	return contract.Refuse(contract.CodeNotFound)
}

func (s *Service) joinSession(tx *storage.Tx, agent, conversation string, scope core.IntentScope) (sessionRecord, error) {
	var gone sessionRecord
	err := s.owned.In(tx).Scan("session_by_conversation", []any{agent, conversation}, func(_ []any, raw []byte) error {
		var index sessionByConversationRecord
		if err := json.Unmarshal(raw, &index); err != nil {
			return err
		}
		r, ok, err := s.loadSession(tx, index.Target)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("conversation index target %q missing", index.Target)
		}
		if r.live() {
			return contract.Refuse(contract.CodeStateConflict).WithCommand(fmt.Sprintf(leaveCommand, conversation))
		}
		if r.State == "gone" && r.Project == scope.Project && r.Role == scope.Role {
			gone = r
		}
		return nil
	})
	return gone, err
}

func (s *Service) newJoin(c *op.Call, body joinBody, intents []intentRecord) (contract.Result, error) {
	r, err := s.newIntent(c, body)
	if err != nil {
		return contract.Result{}, err
	}
	role, open, err := s.joinRole(c.Tx, body)
	if err != nil {
		return contract.Result{}, err
	}
	var policy core.PolicyView
	if open {
		r.Scope = &core.IntentScope{Project: body.Project, Role: body.Role}
		policy, _, err = s.deps.Policies.Current(c.Tx, body.Project)
		if err != nil {
			return contract.Result{}, err
		}
		reference := body.WorkspaceRef
		menu := newestIntent(intents)
		if reference == "" && menu.State == intentAvailable && menu.Scope == nil &&
			menu.Principal.Base == r.Principal.Base && menu.Workspace != nil {
			reference = menu.Workspace.Reference
		}
		if err := s.prepareScopedIntent(c.Tx, &r, role, policy, reference); err != nil {
			return contract.Result{}, err
		}
	} else {
		r.State = intentAvailable
		if body.WorkspaceRef != "" {
			r.Workspace = &intentWorkspaceRecord{Reference: body.WorkspaceRef}
		}
		r.Choices, err = s.menuChoices(c.Tx, r)
		if err != nil {
			return contract.Result{}, err
		}
	}
	if err := s.supersedeIntents(c.Tx, intents); err != nil {
		return contract.Result{}, err
	}
	if err := s.createIntent(c, &r, policy); err != nil {
		return contract.Result{}, err
	}
	return joinResult(c, r, presentedPolicy(r, role, policy), nil), nil
}

func (s *Service) joinRole(tx *storage.Tx, body joinBody) (core.RoleEntry, bool, error) {
	if body.Project == "" {
		return core.RoleEntry{}, false, nil
	}
	role, ok, err := s.deps.Policies.Role(tx, body.Project, body.Role)
	if err != nil || !ok {
		return role, false, err
	}
	occupied, err := s.occupiedSlots(tx)
	return role, occupied[core.IntentScope{Project: body.Project, Role: body.Role}] < role.Limit, err
}

func (s *Service) pendingJoinResult(c *op.Call, r intentRecord) (contract.Result, error) {
	if r.State != intentAck {
		return joinResult(c, r, nil, nil), nil
	}
	policy, ok, err := s.deps.Policies.Current(c.Tx, r.Scope.Project)
	if err != nil {
		return contract.Result{}, err
	}
	role, roleOK, err := s.deps.Policies.Role(c.Tx, r.Scope.Project, r.Scope.Role)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok || !roleOK {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if r.PresentedDigest == nil || policy.RoleDigests[r.Scope.Role] != *r.PresentedDigest {
		if err := r.present(policy); err != nil {
			return contract.Result{}, err
		}
		if err := s.saveIntent(c.Tx, &r); err != nil {
			return contract.Result{}, err
		}
	}
	return joinResult(c, r, presentedPolicy(r, role, policy), nil), nil
}

func presentedPolicy(r intentRecord, role core.RoleEntry, policy core.PolicyView) any {
	if r.State != intentAck {
		return nil
	}
	if role.Grants == nil {
		role.Grants = []string{}
	}
	return map[string]any{"digest": r.PresentedDigest, "policy": map[string]any{
		"schema_version": 1, "project": r.Scope.Project, "role": role, "expiry": policy.Expiry,
	}}
}

type joinData struct {
	Intent  core.IntentView   `json:"intent"`
	Choices []intentChoice    `json:"choices"`
	Policy  any               `json:"policy"`
	Session *core.SessionView `json:"session"`
}

func joinResult(c *op.Call, r intentRecord, policy any, session *core.SessionView) contract.Result {
	data := joinData{Intent: r.view(), Choices: r.Choices, Policy: policy, Session: session}
	return contract.Result{Code: contract.CodeOK, Data: data, Warnings: joinWarnings(c.Body, data)}
}

func joinWarnings(raw json.RawMessage, saved any) []contract.Code {
	var body joinBody
	if json.Unmarshal(raw, &body) != nil || body.Project == "" || body.Role == "" {
		return nil
	}
	data, ok := saved.(joinData)
	if !ok {
		encoded, err := json.Marshal(saved)
		if err != nil || json.Unmarshal(encoded, &data) != nil {
			return nil
		}
	}
	if data.Intent.ID != "" && data.Intent.Scope == nil {
		return []contract.Code{contract.WarnScopeNotFound}
	}
	return nil
}

func (s *Service) rejoin(c *op.Call, body joinBody, session *sessionRecord, intents []intentRecord) (contract.Result, error) {
	retirement, err := retirementDeadline(session)
	if err != nil {
		return contract.Result{}, err
	}
	r, err := s.newIntent(c, body)
	if err != nil {
		return contract.Result{}, err
	}
	policy, _, err := s.deps.Policies.Current(c.Tx, session.Project)
	if err != nil {
		return contract.Result{}, err
	}
	r.Scope = &core.IntentScope{Project: session.Project, Role: session.Role}
	var joined []intentRecord
	for _, pending := range intents {
		if pending.Session == nil || *pending.Session != session.ID {
			continue
		}
		if pending.State == intentJoined {
			joined = append(joined, pending)
		}
		if pending.State == intentAck {
			if pending.BearerSHA256 != body.BearerSHA256 {
				return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"intent": pending.view()})
			}
			r = pending
			break
		}
	}
	if r.Session == nil {
		previous := newestIntent(joined)
		r.Approval, r.Workspace = previous.Approval, previous.Workspace
	}
	state, digest, _, err := s.Standing(c.Tx, session.ID, projectScope)
	if err != nil {
		return contract.Result{}, err
	}
	if state != "current" || digest != policy.RoleDigests[session.Role] {
		return s.presentContinuity(c, r, session.ID, body.WorkspaceRef, policy, intents)
	}
	if _, err := s.deps.Credentials.ReplaceSession(c.Tx, c.Principal.CredentialID, body.BearerSHA256); err != nil {
		return contract.Result{}, err
	}
	session.State, session.Presence = "idle", "idle"
	session.Incarnation++
	session.RetireDeadline = nil
	if err := s.replaceDeadline(c.Tx, core.RuleRetirement, session.ID, &retirement, nil); err != nil {
		return contract.Result{}, err
	}
	if err := s.startSessionLease(c, session); err != nil {
		return contract.Result{}, err
	}
	known := r.Session != nil
	if known {
		r.Choices = []intentChoice{}
		if err := s.closeIntent(c.Tx, &r, intentJoined); err != nil {
			return contract.Result{}, err
		}
	}
	if err := s.supersedeIntents(c.Tx, slices.DeleteFunc(intents, func(pending intentRecord) bool { return pending.ID == r.ID })); err != nil {
		return contract.Result{}, err
	}
	if !known {
		r.State, r.Session, r.Choices = intentJoined, &session.ID, []intentChoice{}
		if err := s.createIntent(c, &r, policy); err != nil {
			return contract.Result{}, err
		}
	}
	view, err := s.arrived(c, session)
	if err != nil {
		return contract.Result{}, err
	}
	return joinResult(c, r, nil, &view), nil
}

func (s *Service) prepareScopedIntent(tx *storage.Tx, r *intentRecord, role core.RoleEntry, policy core.PolicyView, reference string) error {
	r.Workspace = nil
	if reference != "" {
		r.Workspace = &intentWorkspaceRecord{Reference: reference}
		if s.deps.Workspaces != nil {
			mapping, ok, err := s.deps.Workspaces.ResolveWorkspace(tx, r.ID, r.Principal.Base, r.Scope.Project, reference)
			if err != nil {
				return err
			}
			if ok && mapping != "" {
				r.Workspace.MappingID = &mapping
				return r.afterWorkspace(role, policy)
			}
		}
	}
	r.State, r.Choices = intentWorkspace, workspaceChoices(*r)
	return nil
}

func (r *intentRecord) afterWorkspace(role core.RoleEntry, policy core.PolicyView) error {
	if role.NeedsApproval {
		r.State, r.Choices = intentApproval, approvalChoices(*r)
		return nil
	}
	return r.present(policy)
}

func (s *Service) chooseWorkspace(c *op.Call, r intentRecord, reference string) (contract.Result, error) {
	role, ok, err := s.deps.Policies.Role(c.Tx, r.Scope.Project, r.Scope.Role)
	if err != nil {
		return contract.Result{}, err
	}
	if !ok {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	policy, _, err := s.deps.Policies.Current(c.Tx, r.Scope.Project)
	if err != nil {
		return contract.Result{}, err
	}
	previous := r.Workspace
	if err := s.prepareScopedIntent(c.Tx, &r, role, policy, reference); err != nil {
		return contract.Result{}, err
	}
	if r.State != intentWorkspace || previous == nil || previous.Reference != reference {
		if err := s.saveIntent(c.Tx, &r); err != nil {
			return contract.Result{}, err
		}
	}
	return joinResult(c, r, presentedPolicy(r, role, policy), nil), nil
}

func (s *Service) presentContinuity(c *op.Call, r intentRecord, sessionID, reference string, policy core.PolicyView, intents []intentRecord) (contract.Result, error) {
	existing := r.Session != nil
	if !existing {
		if reference != "" && (r.Workspace == nil || r.Workspace.Reference != reference) {
			r.Workspace = &intentWorkspaceRecord{Reference: reference}
		}
		r.Session = &sessionID
	}
	if r.PresentedDigest == nil || *r.PresentedDigest != policy.RoleDigests[r.Scope.Role] {
		if err := r.present(policy); err != nil {
			return contract.Result{}, err
		}
		if existing {
			if err := s.saveIntent(c.Tx, &r); err != nil {
				return contract.Result{}, err
			}
		} else {
			if err := s.supersedeIntents(c.Tx, intents); err != nil {
				return contract.Result{}, err
			}
			if err := s.createIntent(c, &r, policy); err != nil {
				return contract.Result{}, err
			}
		}
	}
	return s.pendingJoinResult(c, r)
}
