package membership

import (
	"errors"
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

// CancelRestoreIntents invalidates candidates stored in the snapshot, carries
// cancellation records for later intents, and clears policy acknowledgements.
func (s *Service) CancelRestoreIntents(tx *storage.Tx, previous *storage.Store) error {
	defer ruleChange(tx, ruleRestore)()
	var snapshot []intentRecord
	if err := scanIntents(s.owned.In(tx), func(r intentRecord) error {
		if r.State != intentJoined {
			snapshot = append(snapshot, r)
		}
		return nil
	}); err != nil {
		return err
	}
	for _, r := range snapshot {
		if r.pending() {
			if err := s.closeIntent(tx, &r, "cancelled"); err != nil {
				return err
			}
		} else if r.LastChange.Name != ruleRestore {
			r.State = "cancelled"
			if err := s.saveIntent(tx, &r); err != nil {
				return err
			}
		}
	}
	if err := s.clearRestoreAcknowledgements(tx); err != nil {
		return err
	}
	if previous == nil {
		return nil
	}
	err := previous.View(func(prior *storage.Tx) error {
		return scanIntents(previous.Owner("membership").In(prior), func(r intentRecord) error {
			saved, exists, err := s.loadIntent(tx, r.ID)
			if err != nil {
				return err
			}
			if exists {
				if saved.BearerSHA256 != r.BearerSHA256 {
					return storage.ErrLiveJoinIntentCorrupt
				}
				return nil
			}
			r.State, r.Session, r.Approval = "cancelled", nil, nil
			return s.saveIntent(tx, &r)
		})
	})
	if errors.Is(err, errDamagedIntent) {
		return storage.ErrLiveJoinIntentCorrupt
	}
	return err
}

func (s *Service) clearRestoreAcknowledgements(tx *storage.Tx) error {
	bucket := s.owned.In(tx)
	var keys [][]any
	if err := bucket.Scan("acknowledgements", nil, func(key []any, _ []byte) error {
		keys = append(keys, key)
		return nil
	}); err != nil {
		return err
	}
	for _, key := range keys {
		if err := bucket.Delete("acknowledgements", key); err != nil {
			return err
		}
	}
	return nil
}
