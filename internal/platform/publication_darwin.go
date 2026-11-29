package platform

import (
	"os"

	"golang.org/x/sys/unix"
)

func (d *PublicationDir) publishNew(from, to string) error {
	fd := int(d.handle.Fd())
	if err := unix.RenameatxNp(fd, from, fd, to, unix.RENAME_EXCL); err != nil {
		return &os.LinkError{Op: "publish", Old: from, New: to, Err: err}
	}
	return nil
}
