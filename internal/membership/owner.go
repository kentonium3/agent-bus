package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// OwnerSession resolves a commitment owner, a role or a seat of the project, to
// its live session at `at`. known is false for a role outside the project's
// policy, and for an unknown seat or a seat configured for another project (one
// answer for both, so no other project's seat names leak).
func (s *Service) OwnerSession(tx *storage.Tx, project, role, seat string, at time.Time) (session string, live, known bool, err error) {
	liveAt := func(r sessionRecord) (bool, error) {
		if r.Project != project || !r.live() {
			return false, nil
		}
		deadline, err := contract.ParseTime(r.LeaseDeadline)
		return err == nil && deadline.After(at), err
	}
	var candidates []sessionRecord
	if seat != "" {
		r, found, err := loadMembershipRecord[seatRecord](s, tx, "seats", seat)
		if err != nil || !found || r.Project != project {
			return "", false, false, err
		}
		if r.BoundSession != nil {
			bound, found, err := s.loadSession(tx, *r.BoundSession)
			if err != nil {
				return "", false, true, err
			}
			if found {
				candidates = append(candidates, bound)
			}
		}
	} else {
		if _, known, err = s.deps.Policies.Role(tx, project, role); err != nil || !known {
			return "", false, known, err
		}
		if candidates, err = s.sessions(tx, func(r sessionRecord) bool { return r.Role == role }); err != nil {
			return "", false, true, err
		}
	}
	for _, r := range candidates {
		if live, err := liveAt(r); err != nil || live {
			return r.ID, live, true, err
		}
	}
	return "", false, true, nil
}
