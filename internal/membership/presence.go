package membership

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) requireLive(tx *storage.Tx, id string) (sessionRecord, error) {
	r, ok, err := s.loadSession(tx, id)
	if err == nil && (!ok || !r.live()) {
		err = contract.Refuse(contract.CodeNotMember)
	}
	return r, err
}

func (s *Service) leaseWindow(tx *storage.Tx, r sessionRecord, at time.Time) (old, next time.Time, err error) {
	lease, _, err := s.expiryFor(tx, r.Project)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	old, err = contract.ParseTime(r.LeaseDeadline)
	return old, at.Add(lease).Truncate(time.Millisecond), err
}

func (s *Service) writeLease(tx *storage.Tx, r *sessionRecord, old, next time.Time) error {
	r.LeaseDeadline = contract.FormatTime(next)
	if err := s.saveSession(tx, r); err != nil {
		return err
	}
	return s.replaceLeaseDeadline(tx, r.ID, &old, next)
}

func (s *Service) Activity(tx *storage.Tx, id string, presence *string, at time.Time) (core.SessionView, error) {
	r, err := s.requireLive(tx, id)
	if err != nil {
		return core.SessionView{}, err
	}
	old, next, err := s.leaseWindow(tx, r, at)
	if err != nil {
		return core.SessionView{}, err
	}
	wasIdle := r.State == "idle"
	if presence != nil {
		r.State, r.Presence = *presence, *presence
	}
	var idle time.Time
	if r.State == "idle" {
		idle = at
		if wasIdle {
			// Preserve the mint time even if nobody read the session before renewal.
			idle, err = contract.ParseTime(r.UpdatedAt)
			if err != nil {
				return core.SessionView{}, err
			}
		}
	}
	if err := s.writeLease(tx, &r, old, next); err != nil {
		return core.SessionView{}, err
	}
	s.recordIdle(tx, id, idle, wasIdle && r.State == "idle")
	return s.sessionView(tx, &r)
}

func (s *Service) recordIdle(tx *storage.Tx, id string, at time.Time, keepExisting bool) {
	// Update only after durable commit, including when a later commit hook fails.
	tx.OnCommitted(func() {
		s.idleMu.Lock()
		defer s.idleMu.Unlock()
		if at.IsZero() {
			delete(s.idleSince, id)
			return
		}
		if s.idleSince == nil {
			s.idleSince = make(map[string]time.Time)
		}
		if _, ok := s.idleSince[id]; !keepExisting || !ok {
			s.idleSince[id] = at
		}
	})
}

func (s *Service) IdleSince(tx *storage.Tx, sessionID string) (*time.Time, error) {
	r, ok, err := s.loadSession(tx, sessionID)
	if err != nil || !ok || r.State != "idle" {
		return nil, err
	}
	s.idleMu.RLock()
	at, ok := s.idleSince[sessionID]
	s.idleMu.RUnlock()
	if !ok {
		at, err = contract.ParseTime(r.UpdatedAt)
		if err != nil {
			return nil, err
		}
	}
	return &at, nil
}

func (s *Service) Session(tx *storage.Tx, id string) (core.SessionView, bool, error) {
	r, ok, err := s.loadSession(tx, id)
	if err != nil || !ok {
		return core.SessionView{}, ok, err
	}
	view, err := s.sessionView(tx, &r)
	return view, true, err
}

func (s *Service) sessions(tx *storage.Tx, include func(sessionRecord) bool) ([]sessionRecord, error) {
	var records []sessionRecord
	err := s.owned.In(tx).Scan("sessions", nil, func(key []any, raw []byte) error {
		var r sessionRecord
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		if r.ID != key[0] {
			return fmt.Errorf("session record ID does not match storage key")
		}
		if include(r) {
			records = append(records, r)
		}
		return nil
	})
	return records, err
}

func (s *Service) sessionViews(tx *storage.Tx, include func(sessionRecord) bool) ([]core.SessionView, error) {
	records, err := s.sessions(tx, include)
	if err != nil {
		return nil, err
	}
	views := make([]core.SessionView, 0, len(records))
	for _, r := range records {
		view, err := s.sessionView(tx, &r)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

func (s *Service) LiveInRole(tx *storage.Tx, project, role string) ([]string, error) {
	records, err := s.sessions(tx, func(r sessionRecord) bool { return r.Project == project && r.Role == role && r.live() })
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(records))
	for _, r := range records {
		ids = append(ids, r.ID)
	}
	return ids, nil
}

func (s *Service) Candidates(tx *storage.Tx, project, role string) ([]core.SessionView, error) {
	return s.sessionViews(tx, func(r sessionRecord) bool {
		return r.Project == project && r.Role == role && !r.departed()
	})
}

func (s *Service) LiveLeadAt(tx *storage.Tx, project string, at time.Time) (string, bool, error) {
	published, err := s.leadPublished(tx, project)
	if err != nil || !published {
		return "", false, err
	}
	records, err := s.sessions(tx, func(r sessionRecord) bool { return leadCandidate(r, project) })
	if err != nil {
		return "", false, err
	}
	for _, r := range records {
		eligible, err := leadEligible(r, project, at)
		if err != nil {
			return "", false, err
		}
		if eligible {
			return r.ID, true, nil
		}
	}
	return "", false, nil
}

func (s *Service) RetireAgentSessions(tx *storage.Tx, agentID string, at time.Time) ([]contract.Effect, error) {
	records, err := s.sessions(tx, func(r sessionRecord) bool { return r.Agent == agentID && !r.departed() })
	if err != nil {
		return nil, err
	}
	effects := []contract.Effect{}
	for _, r := range records {
		departed, err := s.depart(tx, &r, "retired", at)
		if err != nil {
			return nil, err
		}
		effects = append(effects, departed...)
	}
	return effects, nil
}

func (s *Service) Agent(tx *storage.Tx, agentID string) (core.AgentView, error) {
	raw, ok, err := s.owned.In(tx).Get("agents", []any{agentID})
	if err != nil {
		return core.AgentView{}, err
	}
	if !ok {
		return core.AgentView{}, fmt.Errorf("agent %q missing", agentID)
	}
	var r agentRecord
	if err := json.Unmarshal(raw, &r); err != nil {
		return core.AgentView{}, err
	}
	return core.AgentView{ID: r.ID, Machine: r.Machine, Model: r.Model, Provider: r.Provider,
		CapabilitiesDeclared: r.CapabilitiesDeclared, RegisteredAt: r.CreatedAt}, nil
}

func (s *Service) Available(tx *storage.Tx, project string) ([]core.AgentWaiting, error) {
	entries, err := s.Waiting(tx, project)
	if err != nil {
		return nil, err
	}
	waiting := make([]core.AgentWaiting, 0, len(entries))
	for _, entry := range entries {
		waiting = append(waiting, core.AgentWaiting{Agent: entry.Agent, WaitingSince: entry.WaitingSince})
	}
	return waiting, nil
}
