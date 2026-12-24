package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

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
	if held == nil {
		open, err := resumeWindowOpen(r, now)
		if err != nil {
			return nil, err
		}
		if open {
			// Only the launch that resumes this session is its own. Its
			// seat's reservation for another conversation holds its slot.
			exclude := ""
			if r.Seat != nil {
				seat, err := s.seat(tx, *r.Seat)
				if err != nil {
					return nil, err
				}
				if seat.Reservation != nil && seat.Reservation.Conversation == r.ConversationRef {
					exclude = seat.ID
				}
			}
			room, err := s.roleOccupancy(tx, core.IntentScope{Project: r.Project, Role: r.Role}, exclude, now)
			if err != nil || room.open() {
				return nil, err
			}
		}
	}
	data := map[string]any{"reason": "session_retired"}
	if held != nil {
		data["fresh_conversation"] = true
	}
	return contract.Refuse(contract.CodeNotMember).WithData(data).
		WithCommand(core.EnrolCommand(r.ConversationRef, r.Project, r.Role)).Committing(), nil
}

// resumeWindowOpen is the one reading of the resume window: retired by rule,
// and now no later than retirement.at + ResumeWindow.
func resumeWindowOpen(r sessionRecord, now time.Time) (bool, error) {
	if r.Retirement == nil || r.Retirement.Cause != "rule" {
		return false, nil
	}
	at, err := contract.ParseTime(r.Retirement.At)
	return err == nil && !now.After(at.Add(ResumeWindow)), err
}

// conversationHeld is the one holder rule (D109). Another session of the agent
// that is live or away at now holds the conversation in every project and
// role: it blocks a fresh join, a resume and a continuity acknowledgement. A
// gone session blocks only a fresh join into its own scope (fresh names it),
// where its own bearer is the continuity proof. Holders are judged by their
// effective state and nothing is written; self is never a holder. A live
// holder answers with the leave command, any other plainly.
//
// It reads the sessions themselves. The conversation index keeps one session
// per scope, so it cannot show a session whose entry another displaced.
func (s *Service) conversationHeld(tx *storage.Tx, agent, conversation, self string, fresh *core.IntentScope, now time.Time) (*contract.Refusal, error) {
	records, err := s.sessions(tx, func(r sessionRecord) bool {
		return r.Agent == agent && r.ConversationRef == conversation && r.ID != self && !r.departed()
	})
	// A session that a seat's adoption mark names holds the conversation in
	// every scope against a fresh join, even when gone (D122).
	marked := map[string]bool{}
	if err == nil && fresh != nil && len(records) != 0 {
		err = s.scanSeats(tx, func(seat seatRecord) error {
			if seat.PendingAdoption != nil && seat.State != "retired" {
				marked[seat.PendingAdoption.Session] = true
			}
			return nil
		})
	}
	var held *contract.Refusal
	for i := range records {
		r := &records[i]
		if _, err := s.effective(tx, r, now); err != nil {
			return nil, err
		}
		switch {
		case r.live():
			held = contract.Refuse(contract.CodeStateConflict).WithCommand(core.LeaveCommand(conversation))
		case held == nil && (r.State == "away" || r.State == "gone" && fresh != nil && (marked[r.ID] || r.Project == fresh.Project && r.Role == fresh.Role)):
			held = contract.Refuse(contract.CodeStateConflict)
		}
	}
	return held, err
}
