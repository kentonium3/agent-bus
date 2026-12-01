package install

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func (u *applySession) compensateFirstInstall() error {
	dir, err := platform.OpenPublicationDir(u.root)
	if err != nil {
		return u.interrupted("interrupted")
	}
	defer dir.Close()
	if err := u.removeCompensatedFile(dir, currentPointer, "current_removed"); err != nil {
		return err
	}
	return u.removeCompensatedFile(dir, pointerRecordFile, "pointer_record_removed")
}

func (u *applySession) removeCompensatedFile(dir *platform.PublicationDir, name, step string) error {
	if err := applyCheckpoint("before remove " + name); err != nil {
		return err
	}
	if err := dir.RemoveDurably(name); err != nil {
		return u.interrupted("interrupted")
	}
	if _, err := os.Lstat(filepath.Join(u.root, name)); !errors.Is(err, os.ErrNotExist) {
		return u.interrupted("interrupted")
	}
	if name == currentPointer {
		u.journal.Effects = []string{}
	}
	if err := applyCheckpoint("after remove " + name); err != nil {
		return err
	}
	return u.completeRollbackStep(step)
}
