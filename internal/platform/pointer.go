package platform

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// PublishedUnconfirmed reports that a name changed but its durability could
// not be confirmed.
type PublishedUnconfirmed struct {
	Err error
}

func (e *PublishedUnconfirmed) Error() string {
	return "published without durability confirmation: " + e.Err.Error()
}
func (e *PublishedUnconfirmed) Unwrap() error { return e.Err }

// POSIX flushes the parent after the rename. Windows publishes write-through.
var syncPublishedParent = syncPublicationDir

// PublishDir persists a staged release tree and renames it into place.
// The staging tree must contain only regular files and directories.
func PublishDir(staging, final string) error {
	info, err := os.Lstat(staging)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return &os.PathError{Op: "publish directory", Path: staging, Err: fs.ErrInvalid}
	}
	if err := syncReleaseTree(staging); err != nil {
		return err
	}
	return publishDir(staging, final)
}

func syncReleaseTree(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		switch {
		case entry.IsDir():
			err = syncReleaseTree(path)
		case entry.Type().IsRegular():
			err = syncReleaseFile(path)
		default:
			return &os.PathError{Op: "sync release entry", Path: path, Err: fs.ErrInvalid}
		}
		if err != nil {
			return err
		}
	}
	return syncPublicationDir(dir)
}

// SwapPointer creates or updates an install pointer to a target relative to root.
func SwapPointer(root, name, target string) error {
	if !validPointerName(name) || !filepath.IsLocal(target) {
		return fs.ErrInvalid
	}
	temp := filepath.Join(root, pointerTempPrefix(name)+rand.Text())
	return swapPointer(root, filepath.Join(root, name), temp, filepath.Clean(target))
}

// ReadPointer returns the relative symlink target or absolute junction target.
func ReadPointer(path string) (string, error) {
	return os.Readlink(path)
}

// RemoveStalePointerTemps removes unpublished pointer entries left by a swap.
func RemoveStalePointerTemps(root, name string) error {
	if !validPointerName(name) {
		return fs.ErrInvalid
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	prefix := pointerTempPrefix(name)
	var result error
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), prefix) {
			if err := os.Remove(filepath.Join(root, entry.Name())); err != nil && !errors.Is(err, fs.ErrNotExist) {
				result = errors.Join(result, err)
			}
		}
	}
	return result
}

func validPointerName(name string) bool {
	return name != "." && filepath.IsLocal(name) && name == filepath.Base(name)
}

func pointerTempPrefix(name string) string { return name + ".new-" }
