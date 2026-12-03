package install

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

type journalHistory struct {
	OperationID string
	Journal     *updateJournal // nil if only the closed header could be read.
	ClosedAt    time.Time
}

// walkJournalHistory supplies open lookup and retention from the same scan.
func walkJournalHistory(root string, visit func(journalHistory) error) error {
	dir := filepath.Join(root, journalDir)
	if err := platform.CheckOwnerOnly(dir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, file := range files {
		id, ok := strings.CutSuffix(file.Name(), ".json")
		if !ok || !stageOperationID.MatchString(id) {
			continue
		}
		raw, err := readOwnerFile(filepath.Join(dir, file.Name()))
		if err != nil {
			return err
		}
		history := journalHistory{OperationID: id}
		var entry updateJournal
		if err := decodeJournal(raw, &entry); err != nil {
			history.ClosedAt = damagedJournalCloseTime(raw, id)
			if history.ClosedAt.IsZero() {
				return err
			}
		} else {
			if entry.OperationID != id || !entry.valid() {
				return os.ErrInvalid
			}
			history.Journal = &entry
			if entry.State == "closed" {
				history.ClosedAt = entry.Steps[len(entry.Steps)-1].At
			}
		}
		if err := visit(history); err != nil {
			return err
		}
	}
	return nil
}

func damagedJournalCloseTime(raw []byte, id string) time.Time {
	// Closure evidence lives inside the record. Damage from the first byte is
	// treated as open: status refuses with its normal advice and keeps the file.
	prefix := []byte(`{"schema_version":1,"operation_id":"` + id + `","state":"closed","steps":`)
	tail, ok := bytes.CutPrefix(raw, prefix)
	if !ok || json.Valid(raw) {
		return time.Time{}
	}
	var steps []journalStep
	decoder := json.NewDecoder(bytes.NewReader(tail))
	if decoder.Decode(&steps) != nil || len(steps) == 0 {
		return time.Time{}
	}
	tail = tail[decoder.InputOffset():]
	if len(tail) == 0 || tail[0] != ',' {
		return time.Time{}
	}
	return steps[len(steps)-1].At
}
