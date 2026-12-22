package platform

import (
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// PublicationDir holds the verified directory through a group of publications.
type PublicationDir struct {
	*os.Root
	handle *os.File
}

// OpenPublicationDir creates or verifies an owner-only directory and
// persists its entry in the parent before files are published into it.
func OpenPublicationDir(path string) (*PublicationDir, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	parent := filepath.Dir(path)
	if _, err := VerifiedPath(parent); err != nil {
		return nil, err
	}
	if _, err := os.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		if err := createPublicationDir(path); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	dir, err := OpenOwnerRoot(path)
	if err != nil {
		return nil, err
	}
	handle, err := dir.Open(".")
	if err != nil {
		dir.Close()
		return nil, err
	}
	publication := &PublicationDir{Root: dir, handle: handle}
	if err := syncPublicationDir(parent); err != nil {
		publication.Close()
		return nil, err
	}
	return publication, nil
}

func (d *PublicationDir) Close() error {
	return errors.Join(d.handle.Close(), d.Root.Close())
}

func (d *PublicationDir) Verify() error {
	opened, err := d.handle.Stat()
	if err != nil {
		return err
	}
	return MatchOwnerPath(d.Name(), opened)
}

// Publish durably publishes an owner-only stream under a name chosen
// after writing, without replacing an existing destination.
func (d *PublicationDir) Publish(write func(io.Writer) error, name func() (string, error)) error {
	temp := ".agent-bus-" + rand.Text()
	f, err := d.createTemp(temp)
	if err != nil {
		return err
	}
	defer d.Remove(temp)
	defer f.Close()
	if err := atomicMode(f, 0600); err != nil {
		return err
	}
	if err := write(f); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	base, err := name()
	if err != nil {
		return err
	}
	if err := d.publishNew(temp, base); err != nil {
		return err
	}
	return d.Sync()
}

// MoveNew durably renames a published name. It never replaces: when to exists
// the error matches fs.ErrExist and from stays.
func (d *PublicationDir) MoveNew(from, to string) error {
	if err := d.publishNew(from, to); err != nil {
		return err
	}
	return d.Sync()
}

// RemoveDurably removes a published name before another file can be published.
func (d *PublicationDir) RemoveDurably(name string) error {
	if err := d.unpublish(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return d.Sync()
}
