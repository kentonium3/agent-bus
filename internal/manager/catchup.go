package manager

import (
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Sweeper) CatchUp(tx *storage.Tx, restart time.Time) error {
	defer beginExplicitPublication(tx)()
	for {
		due, err := s.collectDue(tx, restart)
		if err != nil {
			return err
		}
		first := slices.IndexFunc(due, func(entry core.Due) bool { return entry.Rule != core.RuleSessionLease })
		if first == -1 {
			return nil
		}
		if err := s.applyInstant(tx, due[first].Deadline, true); err != nil {
			return err
		}
	}
}
