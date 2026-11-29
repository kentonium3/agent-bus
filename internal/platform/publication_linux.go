package platform

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func publishNew(from, to string) error {
	if err := unix.Renameat2(unix.AT_FDCWD, from, unix.AT_FDCWD, to, unix.RENAME_NOREPLACE); err != nil {
		return &os.LinkError{Op: "publish", Old: from, New: to, Err: err}
	}
	return syncPublicationDir(filepath.Dir(to))
}
