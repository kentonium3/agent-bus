package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (*Service) Authorize(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error) {
	return core.SessionView{}, contract.ErrNotBuilt
}
func (*Service) Renew(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error) {
	return core.SessionView{}, contract.ErrNotBuilt
}
func (*Service) Grants(tx *storage.Tx, sessionID string) ([]string, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) State(tx *storage.Tx, sessionID string) (state string, ok bool, err error) {
	return "", false, contract.ErrNotBuilt
}
func (*Service) Activity(tx *storage.Tx, sessionID string, presence *string, at time.Time) (core.SessionView, error) {
	return core.SessionView{}, contract.ErrNotBuilt
}
func (*Service) Session(tx *storage.Tx, id string) (core.SessionView, bool, error) {
	return core.SessionView{}, false, contract.ErrNotBuilt
}
func (*Service) LiveInRole(tx *storage.Tx, project, role string) ([]string, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) Candidates(tx *storage.Tx, project, role string) ([]core.SessionView, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) IdleSince(tx *storage.Tx, sessionID string) (*time.Time, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) Available(tx *storage.Tx, project string) ([]core.AgentWaiting, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) Agent(tx *storage.Tx, agentID string) (core.AgentView, error) {
	return core.AgentView{}, contract.ErrNotBuilt
}
func (*Service) RetireAgentSessions(tx *storage.Tx, agentID string, at time.Time) ([]contract.Effect, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) LiveLeadAt(tx *storage.Tx, project string, at time.Time) (string, bool, error) {
	return "", false, contract.ErrNotBuilt
}
func (*Service) Due(tx *storage.Tx, upTo time.Time) ([]core.Due, error) {
	return nil, contract.ErrNotBuilt
}
func (*Service) Apply(tx *storage.Tx, due core.Due) error          { return contract.ErrNotBuilt }
func (s *Service) RestartFloor(tx *storage.Tx, at time.Time) error { return contract.ErrNotBuilt }

// sessionOps registers session.refresh, session.leave, session.status and session.remove.
func (s *Service) sessionOps() []op.Op     { panic(contract.ErrNotBuilt) }
func membershipFamilies() []storage.Family { panic(contract.ErrNotBuilt) }
func (s *Service) loadSession(tx *storage.Tx, id string) (sessionRecord, bool, error) {
	return sessionRecord{}, false, contract.ErrNotBuilt
}
func (s *Service) saveSession(tx *storage.Tx, record *sessionRecord) error {
	return contract.ErrNotBuilt
}
func (s *Service) sessionView(tx *storage.Tx, record *sessionRecord) (core.SessionView, error) {
	return core.SessionView{}, contract.ErrNotBuilt
}
func (s *Service) putSessionByConversation(tx *storage.Tx, agent, conversation, sessionID string) error {
	return contract.ErrNotBuilt
}
func (s *Service) replaceLeaseDeadline(tx *storage.Tx, sessionID string, previous *time.Time, next time.Time) error {
	return contract.ErrNotBuilt
}
