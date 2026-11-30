package membership

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) GovernanceScope(tx *storage.Tx, id string) (project, role, base string, exists bool, err error) {
	r, ok, err := s.loadSession(tx, id)
	if err != nil || !ok {
		return "", "", "", false, err
	}
	raw, ok, err := s.owned.In(tx).Get("agents", []any{r.Agent})
	if err != nil {
		return "", "", "", false, err
	}
	if !ok {
		return "", "", "", false, fmt.Errorf("agent %q missing", r.Agent)
	}
	var agent agentRecord
	if err := json.Unmarshal(raw, &agent); err != nil {
		return "", "", "", false, err
	}
	return r.Project, r.Role, agent.Base, true, nil
}

func (s *Service) Current(tx *storage.Tx, sessionID string) (bool, error) {
	current, _, err := s.EffectiveStanding(tx, sessionID)
	return current, err
}

func (s *Service) EffectiveStanding(tx *storage.Tx, sessionID string) (current bool, grants []string, err error) {
	policy, ok, err := s.sessionPolicy(tx, sessionID)
	if err != nil || !ok {
		return false, []string{}, err
	}
	_, digest, ack, err := s.Standing(tx, sessionID, projectScope)
	if err != nil {
		return false, []string{}, err
	}
	return ack && digest == policy.Digest, append([]string{}, policy.Role.Grants...), nil
}

func (s *Service) sessionPolicy(tx *storage.Tx, sessionID string) (core.PolicyView, bool, error) {
	if s.deps.Effective == nil {
		return core.PolicyView{}, false, fmt.Errorf("membership effective policy is not wired")
	}
	project, role, base, exists, err := s.GovernanceScope(tx, sessionID)
	if err != nil || !exists {
		return core.PolicyView{}, false, err
	}
	return s.deps.Effective.EffectivePolicy(tx, project, role, base, tx.Now())
}

type ProjectStanding struct{ Session, Standing string }

func (s *Service) ProjectStanding(tx *storage.Tx, project string) ([]ProjectStanding, error) {
	sessions, err := s.sessions(tx, func(r sessionRecord) bool { return r.Project == project && !r.departed() })
	if err != nil {
		return nil, err
	}
	slices.SortFunc(sessions, func(a, b sessionRecord) int {
		return cmp.Or(cmp.Compare(a.Role, b.Role), cmp.Compare(a.ID, b.ID))
	})
	standing := make([]ProjectStanding, 0, len(sessions))
	for _, session := range sessions {
		state, digest, ack, err := s.Standing(tx, session.ID, projectScope)
		if err != nil {
			return nil, err
		}
		if ack {
			policy, found, err := s.sessionPolicy(tx, session.ID)
			if err != nil {
				return nil, err
			}
			state = "stale"
			if found && digest == policy.Digest {
				state = "current"
			}
		}
		standing = append(standing, ProjectStanding{Session: session.ID, Standing: state})
	}
	return standing, nil
}
