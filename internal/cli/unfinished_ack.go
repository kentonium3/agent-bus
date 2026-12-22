package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// newestAttempt reads the journal and returns the newest record that keep
// accepts: the latest created_at, then the greater reference. keep runs on
// every record, so a newer record it rejects can't hide an older match. A
// record that can't be read is an error, never "none".
func (l *Local) newestAttempt(keep func(attemptRecord) bool) (newest attemptRecord, found bool, err error) {
	path, err := l.stateFile("attempts", "candidate", ".json", false)
	if err != nil {
		return attemptRecord{}, false, err
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if errors.Is(err, os.ErrNotExist) {
		return attemptRecord{}, false, nil
	}
	if err != nil {
		return attemptRecord{}, false, unsafeLocation("attempts")
	}
	for _, entry := range entries {
		ref, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !attemptRef.Pattern.MatchString(ref) {
			continue
		}
		a, err := l.readAttempt(ref)
		// Settlement can remove a journal entry between listing and reading it.
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return attemptRecord{}, false, err
		}
		if !keep(a) {
			continue
		}
		// Multiple retained records: the newest wins, without merging them.
		if a.Created > newest.Created || a.Created == newest.Created && a.Ref > newest.Ref {
			newest = a
		}
	}
	return newest, newest.Ref != "", nil
}
