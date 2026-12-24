package install

import (
	json "encoding/json/v2"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var issuanceAttemptRef = contract.PatternedString(`^[a-z0-9]{6,16}$`).Pattern
var removeIssuanceAttempt = (*platform.PublicationDir).RemoveDurably
var syncIssuanceAttempts = (*platform.PublicationDir).Sync

// Discard attempts before publishing the new authority. A restore restarted
// after an interruption repeats this cleanup, including any partial progress.
func discardIssuanceAttempts(origin string) error {
	failure := contract.Refuse(contract.CodeInternalError)
	state, err := platform.ClientStateDir()
	if err != nil {
		return failure
	}
	// Match the CLI's state directory even when its parent is reached via a
	// symlink. The state directory and its children still require owner checks.
	parent, err := filepath.EvalSymlinks(filepath.Dir(state))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return failure
	}
	state = filepath.Join(parent, filepath.Base(state))
	path := filepath.Join(state, "attempts")
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return failure
	}
	dir, err := platform.OpenPublicationDir(path)
	if err != nil {
		return failure
	}
	defer dir.Close()
	entries, err := fs.ReadDir(dir.FS(), ".")
	if err != nil {
		return failure
	}
	for _, entry := range entries {
		name := entry.Name()
		ref, ok := strings.CutSuffix(name, ".json")
		if !ok || !issuanceAttemptRef.MatchString(ref) || !entry.Type().IsRegular() {
			continue
		}
		matches, err := isIssuanceAttempt(dir, name, ref, origin)
		if errors.Is(err, os.ErrPermission) {
			// The CLI cannot replay a file that fails owner-only checks.
			continue
		}
		if err != nil {
			return failure
		}
		if matches && discardLockedIssuance(dir, state, name, ref, origin) != nil {
			return failure
		}
	}
	// An earlier run may have unlinked the last attempt without syncing.
	if err := syncIssuanceAttempts(dir); err != nil {
		return failure
	}
	return nil
}

func discardLockedIssuance(dir *platform.PublicationDir, state, name, ref, origin string) error {
	locks, err := platform.OpenPublicationDir(filepath.Join(state, platform.AttemptLocksDir))
	if err != nil {
		return err
	}
	defer locks.Close()
	unlock, err := platform.Lock(filepath.Join(locks.Name(), ref+platform.AttemptLockSuffix))
	if err != nil {
		return err
	}
	matches, err := isIssuanceAttempt(dir, name, ref, origin)
	if err == nil && matches {
		err = removeIssuanceAttempt(dir, name)
	}
	return errors.Join(err, unlock())
}

func isIssuanceAttempt(dir *platform.PublicationDir, name, ref, origin string) (bool, error) {
	file, err := dir.OpenOwnerFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	raw, err := io.ReadAll(file)
	if err := errors.Join(err, file.Close()); err != nil {
		return false, err
	}
	var attempt struct {
		Ref       string `json:"attempt"`
		Operation string `json:"operation"`
		Scope     struct {
			Origin string `json:"origin"`
		} `json:"scope"`
	}
	return json.Unmarshal(raw, &attempt) == nil && attempt.Ref == ref &&
		(attempt.Operation == "identity.issue" || attempt.Operation == "signal.issue") && attempt.Scope.Origin == origin, nil
}
