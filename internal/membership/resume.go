package membership

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const enrolCommand = "agent-bus enroll advance --conversation %s --project %s --role %s"

// resumeDecision is the one answer to whether a session that is not live can
// come back through session join (D109). The join, every session-authenticated
// call, acknowledgement continuity and seat resume all ask it, so they agree.
// r is judged as it stands: the caller applies due transitions first.
//
// It returns nil when the session resumes: away, gone, or retired by rule with
// now no later than retirement.at + ResumeWindow and its role slot and
// conversation still free. Otherwise it returns the refusal to give:
//   - unauthenticated (credential recovery) when the agent's base credential
//     is revoked, checked before the cause;
//   - not_member with reason session_retired and the enrol command for every
//     other retired session, with fresh_conversation when another session
//     holds the old conversation;
//   - plain not_member for a session that left.
func (s *Service) resumeDecision(tx *storage.Tx, r sessionRecord, now time.Time) (*contract.Refusal, error) {
	if !r.departed() {
		return nil, nil
	}
	if r.State != "retired" {
		return contract.Refuse(contract.CodeNotMember).Committing(), nil
	}
	revoked, err := s.deps.Credentials.BaseRevoked(tx, r.Agent)
	if err != nil {
		return nil, err
	}
	if revoked {
		refusal := contract.Refuse(contract.CodeUnauthenticated)
		refusal.Header.Set("WWW-Authenticate", "Bearer")
		return refusal.Committing(), nil
	}
	holders, err := s.conversationHolders(tx, r.Agent, r.ConversationRef, r.ID, now)
	if err != nil {
		return nil, err
	}
	if len(holders) == 0 && r.Retirement != nil && r.Retirement.Cause == "rule" {
		retired, err := contract.ParseTime(r.Retirement.At)
		if err != nil {
			return nil, err
		}
		if !now.After(retired.Add(ResumeWindow)) {
			free, err := s.slotFree(tx, core.IntentScope{Project: r.Project, Role: r.Role})
			if err != nil || free {
				return nil, err
			}
		}
	}
	data := map[string]any{"reason": "session_retired"}
	if len(holders) != 0 {
		data["fresh_conversation"] = true
	}
	return contract.Refuse(contract.CodeNotMember).WithData(data).
		WithCommand(fmt.Sprintf(enrolCommand, r.ConversationRef, r.Project, r.Role)).Committing(), nil
}

// slotFree reports whether the role has room for one more session. A role
// that the current policy no longer has has none.
func (s *Service) slotFree(tx *storage.Tx, scope core.IntentScope) (bool, error) {
	role, ok, err := s.deps.Policies.Role(tx, scope.Project, scope.Role)
	if err != nil || !ok {
		return false, err
	}
	occupied, err := s.occupiedSlots(tx)
	return occupied[scope] < role.Limit, err
}

// conversationHolders lists the agent's other sessions that hold the
// conversation at now, in any project or role: those that are live, away or
// gone. Each is judged by its effective state and nothing is written; self is
// never a holder.
func (s *Service) conversationHolders(tx *storage.Tx, agent, conversation, self string, now time.Time) ([]sessionRecord, error) {
	var holders []sessionRecord
	err := s.owned.In(tx).Scan("session_by_conversation", []any{agent, conversation}, func(_ []any, raw []byte) error {
		var index sessionByConversationRecord
		if err := json.Unmarshal(raw, &index); err != nil {
			return err
		}
		if index.Target == self {
			return nil
		}
		r, ok, err := s.loadSession(tx, index.Target)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("conversation index target %q missing", index.Target)
		}
		if _, err := s.effective(tx, &r, now); err != nil {
			return err
		}
		if !r.departed() {
			holders = append(holders, r)
		}
		return nil
	})
	return holders, err
}

// conversationHeld refuses a join while another session holds the
// conversation: a live holder with the leave command, an away one plainly. A
// gone holder blocks only a fresh join into its own scope, where its own
// bearer is the continuity proof; in another role it does not block, as
// before the away state.
func (s *Service) conversationHeld(tx *storage.Tx, agent, conversation, self string, fresh core.IntentScope, now time.Time) error {
	holders, err := s.conversationHolders(tx, agent, conversation, self, now)
	if err != nil {
		return err
	}
	var held error
	for _, r := range holders {
		switch {
		case r.live():
			return contract.Refuse(contract.CodeStateConflict).WithCommand(fmt.Sprintf(leaveCommand, conversation))
		case r.State == "away", self == "" && r.Project == fresh.Project && r.Role == fresh.Role:
			held = contract.Refuse(contract.CodeStateConflict)
		}
	}
	return held
}
