package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// restartRelease settles a seat's bound session for a restart (D121) at the
// evidence time. Every transition due by then applies first, at its own time.
// A session that is still live then becomes away with its lease ended at the
// evidence time, through the ordinary lapse, so its claims stay held. An away,
// gone or retired session is left as it is. Nothing is made gone or stalled.
func (s *Service) restartRelease(tx *storage.Tx, r *sessionRecord, at time.Time) error {
	if _, err := s.advance(tx, r, at); err != nil || !r.live() {
		return err
	}
	stored, err := contract.ParseTime(r.LeaseDeadline)
	if err != nil {
		return err
	}
	// The lapse deletes the lease key at its own time. Move the stored key
	// there first, or it would stay behind at the later deadline.
	at = at.Truncate(time.Millisecond)
	r.LeaseDeadline = contract.FormatTime(at)
	if err := s.replaceDeadline(tx, core.RuleSessionLease, r.ID, &stored, &at); err != nil {
		return err
	}
	return s.lapse(tx, r, at, true)
}
