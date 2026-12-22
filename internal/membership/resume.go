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
// come back through session join (D109). The join (ordinary and seated), every
// session-authenticated call, acknowledgement continuity and seat resume all
// ask it, so they agree. r is judged as it stands: the caller applies due
// transitions first.
//
// It returns nil when the session resumes: away, gone, or retired by rule with
// now no later than retirement.at + ResumeWindow and its role slot free, and in
// every case no other session holding its conversation live or away
// (conversationHeld). Otherwise it returns the refusal to give:
//   - plain not_member for a session that left;
//   - unauthenticated (credential recovery) when a retired session's agent
//     has a revoked base credential, checked before the cause;
//   - state_conflict for an away or gone session whose conversation is held;
//   - not_member with reason session_retired and the enrol command for every
//     other retired session, with fresh_conversation when its conversation
//     is held.
func (s *Service) resumeDecision(tx *storage.Tx, r sessionRecord, now time.Time) (*contract.Refusal, error) {
	retired := r.State == "retired"
	if r.departed() && !retired {
		return contract.Refuse(contract.CodeNotMember).Committing(), nil
	}
	if retired {
		revoked, err := s.deps.Credentials.BaseRevoked(tx, r.Agent)
		if err != nil {
			return nil, err
		}
		if revoked {
			refusal := contract.Refuse(contract.CodeUnauthenticated)
			refusal.Header.Set("WWW-Authenticate", "Bearer")
			return refusal.Committing(), nil
		}
	}
	held, err := s.conversationHeld(tx, r.Agent, r.ConversationRef, r.ID, nil, now)
	if err != nil || !retired {
		return held, err
	}
	if held == nil && r.Retirement != nil && r.Retirement.Cause == "rule" {
		at, err := contract.ParseTime(r.Retirement.At)
		if err != nil {
			return nil, err
		}
		if !now.After(at.Add(ResumeWindow)) {
			free, err := s.slotFree(tx, core.IntentScope{Project: r.Project, Role: r.Role}, now)
			if err != nil || free {
				return nil, err
			}
		}
	}
	data := map[string]any{"reason": "session_retired"}
	if held != nil {
		data["fresh_conversation"] = true
	}
	return contract.Refuse(contract.CodeNotMember).WithData(data).
		WithCommand(fmt.Sprintf(enrolCommand, r.ConversationRef, r.Project, r.Role)).Committing(), nil
}

// slotFree reports whether the role has room for one more session at now. A
// role that the current policy no longer has has none.
func (s *Service) slotFree(tx *storage.Tx, scope core.IntentScope, now time.Time) (bool, error) {
	role, ok, err := s.deps.Policies.Role(tx, scope.Project, scope.Role)
	if err != nil || !ok {
		return false, err
	}
	occupied, err := s.occupiedSlotsAt(tx, now)
	return occupied[scope] < role.Limit, err
}

// conversationHeld is the one holder rule (D109). Another session of the agent
// that is live or away at now holds the conversation in every project and
// role: it blocks a fresh join, a resume and a continuity acknowledgement. A
// gone session blocks only a fresh join into its own scope (fresh names it),
// where its own bearer is the continuity proof. Holders are judged by their
// effective state and nothing is written; self is never a holder. A live
// holder answers with the leave command, any other plainly.
func (s *Service) conversationHeld(tx *storage.Tx, agent, conversation, self string, fresh *core.IntentScope, now time.Time) (*contract.Refusal, error) {
	var held *contract.Refusal
	err := s.owned.In(tx).Scan("session_by_conversation", []any{agent, conversation}, func(_ []any, raw []byte) error {
		var index sessionByConversationRecord
		if err := json.Unmarshal(raw, &index); err != nil || index.Target == self {
			return err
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
		switch {
		case r.live():
			held = contract.Refuse(contract.CodeStateConflict).WithCommand(fmt.Sprintf(leaveCommand, conversation))
		case held == nil && (r.State == "away" || r.State == "gone" && fresh != nil && r.Project == fresh.Project && r.Role == fresh.Role):
			held = contract.Refuse(contract.CodeStateConflict)
		}
		return nil
	})
	return held, err
}
