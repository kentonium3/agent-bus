package membership

import (
	"encoding/json"
	"errors"

	"github.com/kentonium3/agent-bus/internal/storage"
)

type Summary struct{ Idle, Working, Away, Gone, Left, Retired int }

func (s *Service) Summary(tx *storage.Tx) (Summary, error) {
	var summary Summary
	err := s.owned.In(tx).Scan("sessions", nil, func(_ []any, raw []byte) error {
		var r sessionRecord
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		switch r.State {
		case "idle":
			summary.Idle++
		case "working":
			summary.Working++
		case "away":
			summary.Away++
		case "gone":
			summary.Gone++
		case "left":
			summary.Left++
		case "retired":
			summary.Retired++
		default:
			return errors.New("unknown session state")
		}
		return nil
	})
	if err != nil {
		return Summary{}, err
	}
	return summary, nil
}

func (s *Service) EndedSessions(tx *storage.Tx) ([]string, error) {
	records, err := s.sessions(tx, sessionRecord.departed)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(records))
	for _, r := range records {
		ids = append(ids, r.ID)
	}
	return ids, nil
}

func (s *Service) SessionScope(tx *storage.Tx, session string) (project, role, state string, found bool, err error) {
	r, found, err := s.loadSession(tx, session)
	if err != nil || !found {
		return "", "", "", false, err
	}
	return r.Project, r.Role, r.State, true, nil
}
