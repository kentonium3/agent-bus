package platform

import (
	"os"

	"golang.org/x/sys/unix"
)

func (d *PublicationDir) publishNew(from, to string) error {
	fd := int(d.handle.Fd())
	if err := unix.Renameat2(fd, from, fd, to, unix.RENAME_NOREPLACE); err != nil {
		return &os.LinkError{Op: "publish", Old: from, New: to, Err: err}
	}
	return nil
}
