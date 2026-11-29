//go:build windows

package platform

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"
)

func atomicTemp(dir string) (*os.File, error) {
	for {
		path := filepath.Join(dir, ".agent-bus-"+rand.Text())
		f, err := CreateOwnerOnly(path)
		if !errors.Is(err, fs.ErrExist) {
			return f, err
		}
	}
}

func atomicMode(*os.File, os.FileMode) error { return nil }

func replaceFile(from, to, dir string) error {
	src, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	for _, delay := range [...]time.Duration{0, 10 * time.Millisecond, 25 * time.Millisecond, 50 * time.Millisecond} {
		time.Sleep(delay)
		err = windows.MoveFileEx(src, dst, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
		if err == nil {
			return nil
		}
		if err != windows.ERROR_ACCESS_DENIED && err != windows.ERROR_SHARING_VIOLATION {
			break
		}
		if replaceOpenFile(from, to, dir) == nil {
			return nil
		}
	}
	return &os.LinkError{Op: "replace", Old: from, New: to, Err: err}
}

func replaceOpenFile(from, to, dir string) error {
	// Root.Rename uses POSIX rename semantics on Windows, so it can replace
	// an open destination while existing readers retain the original file.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	return root.Rename(filepath.Base(from), filepath.Base(to))
}

func createPublicationDir(path string) error {
	for {
		temp := filepath.Join(filepath.Dir(path), ".agent-bus-"+rand.Text())
		err := CreateOwnerOnlyDir(temp)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		defer os.Remove(temp)
		return publishNew(temp, path)
	}
}

// Publication uses write-through renames for directory entries on Windows.
func syncPublicationDir(string) error { return nil }

func publishNew(from, to string) error {
	src, err := windows.UTF16PtrFromString(extendedReadPath(from))
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(extendedReadPath(to))
	if err != nil {
		return err
	}
	if err := windows.MoveFileEx(src, dst, windows.MOVEFILE_WRITE_THROUGH); err != nil {
		return &os.LinkError{Op: "publish", Old: from, New: to, Err: err}
	}
	return nil
}

// os.OpenRoot holds the directory without FILE_SHARE_DELETE on Windows.
// Keep it open while using the write-through rename for directory durability.
func (d *PublicationDir) createTemp(name string) (*os.File, error) {
	if err := d.Verify(); err != nil {
		return nil, err
	}
	return CreateOwnerOnly(filepath.Join(d.Name(), name))
}

func (d *PublicationDir) OpenOwnerFile(name string) (*os.File, error) {
	if err := d.Verify(); err != nil {
		return nil, err
	}
	return OpenOwnerOnly(filepath.Join(d.Name(), name))
}

func (d *PublicationDir) publishNew(from, to string) error {
	if err := d.Verify(); err != nil {
		return err
	}
	return publishNew(filepath.Join(d.Name(), from), filepath.Join(d.Name(), to))
}

func (d *PublicationDir) Sync() error { return d.Verify() }
