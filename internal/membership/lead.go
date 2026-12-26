package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// LeadStatus records the result of evaluating a session's lead authority.
type LeadStatus uint8

const (
	notLead LeadStatus = iota
	leadUnpublished
	currentLead
)

// isLeadRole names the lead role for code that orders or labels roles and
// has no session to judge.
func isLeadRole(role string) bool { return role == "lead" }

func leadCandidate(r sessionRecord, project string) bool {
	return r.Project == project && r.live() && r.Role == "lead"
}

func leadEligible(r sessionRecord, project string, at time.Time) (bool, error) {
	if !leadCandidate(r, project) {
		return false, nil
	}
	deadline, err := contract.ParseTime(r.LeaseDeadline)
	return err == nil && deadline.After(at), err
}

func (s *Service) leadPublished(tx *storage.Tx, project string) (bool, error) {
	_, published, err := s.deps.Policies.Role(tx, project, "lead")
	return published, err
}

// LeadStanding evaluates a session against its stored membership and current policy.
func (s *Service) LeadStanding(tx *storage.Tx, sessionID, project string, at time.Time) (LeadStatus, error) {
	r, ok, err := s.loadSession(tx, sessionID)
	if err != nil || !ok {
		return notLead, err
	}
	eligible, err := leadEligible(r, project, at)
	if err != nil || !eligible {
		return notLead, err
	}
	published, err := s.leadPublished(tx, project)
	if err != nil {
		return notLead, err
	}
	if !published {
		return leadUnpublished, nil
	}
	return currentLead, nil
}

// CurrentLead reports whether the session currently has lead authority in the project.
func (s *Service) CurrentLead(tx *storage.Tx, sessionID, project string, at time.Time) (bool, error) {
	standing, err := s.LeadStanding(tx, sessionID, project, at)
	return standing == currentLead, err
}

// ReturnedAt is the session's last in-place return from away: the inactivity
// baseline of the work it holds (D109). It is absent until the first return.
func (s *Service) ReturnedAt(tx *storage.Tx, sessionID string) (time.Time, bool, error) {
	r, ok, err := s.loadSession(tx, sessionID)
	if err != nil || !ok || r.ReturnedAt == nil {
		return time.Time{}, false, err
	}
	at, err := contract.ParseTime(*r.ReturnedAt)
	return at, err == nil, err
}
