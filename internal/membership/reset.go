package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/storage"
)

const ruleRestore = "restore"

func (s *Service) RetireAll(tx *storage.Tx, now time.Time) (int, error) {
	defer ruleChange(tx, ruleRestore)()

	records, err := s.sessions(tx, func(r sessionRecord) bool { return !r.departed() })
	if err != nil {
		return 0, err
	}
	for _, r := range records {
		if _, err := s.depart(tx, &r, "retired", now); err != nil {
			return 0, err
		}
	}
	return len(records), nil
}
