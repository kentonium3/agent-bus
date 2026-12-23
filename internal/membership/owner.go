package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// ownerHolders lists project's sessions that could hold a commitment owner: the
// session bound to the seat, or every session of the role, in any state. known
// is false for a role outside the project's policy, and for an unknown seat or
// a seat configured for another project (one answer for both, so no other
// project's seat names leak).
func (s *Service) ownerHolders(tx *storage.Tx, project, role, seat string) (holders []sessionRecord, known bool, err error) {
	if seat == "" {
		if _, known, err = s.deps.Policies.Role(tx, project, role); err != nil || !known {
			return nil, known, err
		}
		holders, err = s.sessions(tx, func(r sessionRecord) bool { return r.Role == role && r.Project == project })
		return holders, true, err
	}
	r, found, err := loadMembershipRecord[seatRecord](s, tx, "seats", seat)
	if err != nil || !found || r.Project != project || r.BoundSession == nil {
		return nil, err == nil && found && r.Project == project, err
	}
	bound, found, err := s.loadSession(tx, *r.BoundSession)
	if err == nil && found && bound.Project == project {
		holders = append(holders, bound)
	}
	return holders, true, err
}

// OwnerSession resolves a commitment owner, a role or a seat of the project, to
// its live session at `at`.
func (s *Service) OwnerSession(tx *storage.Tx, project, role, seat string, at time.Time) (session string, live, known bool, err error) {
	holders, known, err := s.ownerHolders(tx, project, role, seat)
	for _, r := range holders {
		if err != nil || !r.live() {
			continue
		}
		var deadline time.Time
		if deadline, err = contract.ParseTime(r.LeaseDeadline); err == nil && deadline.After(at) {
			return r.ID, true, true, nil
		}
	}
	return "", false, known, err
}

// OwnerAway reports whether a commitment owner has an actual away holder at
// `at` and no live one (FR-008). A vacant owner, and one whose holder is gone,
// left or retired, is not away. It judges the effective state, so a lapse or a
// hold end the sweeper has not applied yet counts.
func (s *Service) OwnerAway(tx *storage.Tx, project, role, seat string, at time.Time) (away bool, err error) {
	holders, _, err := s.ownerHolders(tx, project, role, seat)
	for i := range holders {
		if err != nil {
			break
		}
		if _, err = s.effective(tx, &holders[i], at); holders[i].live() {
			return false, err
		}
		away = away || holders[i].State == "away"
	}
	return away, err
}
