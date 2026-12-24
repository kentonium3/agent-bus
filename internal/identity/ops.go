package identity

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

func (s *Service) identityOps() []op.Op {
	keyed := func(json.RawMessage, op.Principal) op.Policy {
		return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}
	}
	return []op.Op{
		{Name: "identity.issue", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "identity", OK: http.StatusCreated, Shape: issueShape, Handle: s.issue},
		{Name: "identity.register", Method: http.MethodPost, Bearers: op.Registration, Policy: keyed, Owner: "identity", OK: http.StatusCreated, Shape: registerShape, Handle: s.register},
		{Name: "identity.revoke", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "identity", OK: http.StatusOK, Shape: revokeShape, Handle: s.revoke},
		{Name: "identity.renew", Method: http.MethodPost, Bearers: op.Base | op.Session, Policy: keyed, Owner: "identity", OK: http.StatusOK,
			Shape: renewShape, Handle: s.renew, Scope: func(c *op.Call) ([]any, error) {
				return []any{"credential", c.Principal.CredentialID}, nil
			}},
		{Name: "identity.list", Method: http.MethodGet, Bearers: op.Operator, Owner: "identity", OK: http.StatusOK,
			Shape: listShape, Handle: s.list, Policy: func(json.RawMessage, op.Principal) op.Policy {
				return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
			}},
		{Name: "signal.issue", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "identity", OK: http.StatusCreated, Shape: signalIssueShape, Handle: s.signalIssue},
		{Name: "signal.revoke", Method: http.MethodPost, Bearers: op.Operator, Policy: keyed, Owner: "identity", OK: http.StatusOK, Shape: signalRevokeShape, Handle: s.signalRevoke},
	}
}

func (s *Service) issue(c *op.Call) (contract.Result, error) {
	var req struct {
		Hash             string `json:"bearer_sha256"`
		MaxRegistrations int    `json:"max_registrations"`
		ExpiresIn        int    `json:"expires_in_seconds"`
	}
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	if err := s.requireAvailableHash(c.Tx, req.Hash); err != nil {
		return contract.Result{}, err
	}
	id, err := contract.NewID('r')
	if err != nil {
		return contract.Result{}, err
	}
	view := registrationView{ID: id, MaxRegistrations: req.MaxRegistrations,
		ExpiresAt: contract.FormatTime(c.Now.Add(time.Duration(req.ExpiresIn) * time.Second)), Status: "active"}
	epoch, err := c.Tx.IdentityEpoch()
	if err != nil {
		return contract.Result{}, err
	}
	key := registrationKey{registrationView: view, Hash: req.Hash, Epoch: epoch}
	if err := s.owned.In(c.Tx).PutRecord("registration_keys", []any{id}, key); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"registration": view}}, nil
}

func (s *Service) register(c *op.Call) (contract.Result, error) {
	bucket := s.owned.In(c.Tx)
	key, exists, err := getRecord[registrationKey](bucket, "registration_keys", c.Principal.CredentialID)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists || key.Uses >= key.MaxRegistrations {
		return contract.Result{}, unauthenticated()
	}
	var req struct {
		Hash                 string   `json:"bearer_sha256"`
		Machine              string   `json:"machine"`
		Provider             string   `json:"provider"`
		Model                string   `json:"model"`
		CapabilitiesDeclared []string `json:"capabilities_declared"`
	}
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	if err := s.requireAvailableHash(c.Tx, req.Hash); err != nil {
		return contract.Result{}, err
	}
	baseID, err := contract.NewID('c')
	if err != nil {
		return contract.Result{}, err
	}
	agentID, err := s.deps.Agents.CreateAgent(c.Tx, core.AgentSpec{
		BaseID: baseID, Machine: req.Machine, Provider: req.Provider, Model: req.Model,
		CapabilitiesDeclared: req.CapabilitiesDeclared,
	})
	if err != nil {
		return contract.Result{}, err
	}
	entry, err := newCredential(c.Tx, baseID, "base", agentID, req.Hash, "")
	if err != nil {
		return contract.Result{}, err
	}
	if err := s.putNewCredential(c.Tx, entry); err != nil {
		return contract.Result{}, err
	}
	key.Uses++
	if err := bucket.PutRecord("registration_keys", []any{key.ID}, key); err != nil {
		return contract.Result{}, err
	}
	agent := core.AgentView{ID: agentID, Machine: req.Machine, Provider: req.Provider, Model: req.Model,
		CapabilitiesDeclared: req.CapabilitiesDeclared, RegisteredAt: contract.FormatTime(c.Now)}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{
		"agent": agent,
		"base":  map[string]any{"id": baseID, "audience": entry.Audience},
	}}, nil
}

func (s *Service) revoke(c *op.Call) (contract.Result, error) {
	var req struct {
		Agent        string `json:"agent"`
		Registration string `json:"registration_key"`
	}
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	if req.Registration != "" {
		return s.revokeRegistration(c, req.Registration)
	}
	return s.revokeAgent(c, req.Agent)
}

func (s *Service) revokeRegistration(c *op.Call, id string) (contract.Result, error) {
	bucket := s.owned.In(c.Tx)
	key, exists, err := getRecord[registrationKey](bucket, "registration_keys", id)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	effects := []contract.Effect{}
	code := contract.CodeUnchanged
	if key.Status != "revoked" {
		key.Status = "revoked"
		if err := bucket.PutRecord("registration_keys", []any{id}, key); err != nil {
			return contract.Result{}, err
		}
		effects = append(effects, contract.Effect{Kind: "registration_key", Target: id, Result: "applied"})
		code = contract.CodeOK
	}
	return contract.Result{Code: code, Data: map[string]any{"registration": key.registrationView, "effects": effects}}, nil
}

func (s *Service) revokeAgent(c *op.Call, id string) (contract.Result, error) {
	entry, err := s.findCredential(c.Tx, func(entry credential) bool { return entry.Kind == "base" && entry.Subject == id })
	if err != nil {
		return contract.Result{}, err
	}
	if entry.ID == "" {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	effects := []contract.Effect{}
	code := contract.CodeUnchanged
	if entry.RevokedAt == nil {
		now := contract.FormatTime(c.Now)
		entry.RevokedAt = &now
		if err := s.owned.In(c.Tx).PutRecord("credentials", []any{entry.ID}, entry); err != nil {
			return contract.Result{}, err
		}
		retired, err := s.deps.Agents.RetireAgentSessions(c.Tx, id, c.Now)
		if err != nil {
			return contract.Result{}, err
		}
		effects = append(effects, contract.Effect{Kind: "credential", Target: entry.ID, Result: "applied"})
		effects = append(effects, retired...)
		code = contract.CodeOK
	}
	return contract.Result{Code: code, Data: map[string]any{"agent": id, "effects": effects}}, nil
}
