//go:build unix

package platform

import (
	"os"

	"golang.org/x/sys/unix"
)

func atomicTemp(dir string) (*os.File, error) {
	// CreateTemp creates a file with mode 0600 before the umask is applied.
	return os.CreateTemp(dir, ".agent-bus-*")
}

func atomicMode(f *os.File, perm os.FileMode) error { return f.Chmod(perm) }

func replaceFile(from, to, dir string, _ bool) error {
	if err := os.Rename(from, to); err != nil {
		return err
	}
	return syncPublicationDir(dir)
}

func createPublicationDir(path string) error { return CreateOwnerOnlyDir(path) }

func syncPublicationDir(path string) error {
	d, err := os.Open(path)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func (d *PublicationDir) createTemp(name string) (*os.File, error) {
	return d.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
}

func (d *PublicationDir) OpenOwnerFile(name string) (*os.File, error) {
	return openOwnerOnlyAt(int(d.handle.Fd()), name, unix.O_RDONLY, false)
}

func (d *PublicationDir) Sync() error { return d.handle.Sync() }

func (d *PublicationDir) unpublish(name string) error { return d.Remove(name) }
