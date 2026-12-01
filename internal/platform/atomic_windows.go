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

var flushReplacement = windows.FlushFileBuffers

func replaceFile(from, to, dir string, strict bool) error {
	src, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	delays := [...]time.Duration{10 * time.Millisecond, 25 * time.Millisecond, 50 * time.Millisecond}
	deadline := time.Now().Add(2 * time.Second)
	for attempt := 0; ; attempt++ {
		err = windows.MoveFileEx(src, dst, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
		if err == nil {
			return nil
		}
		if err != windows.ERROR_ACCESS_DENIED && err != windows.ERROR_SHARING_VIOLATION {
			break
		}
		if strict {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				break
			}
			time.Sleep(min(50*time.Millisecond, remaining))
			continue
		}
		if renamed, flushErr := replaceOpenFile(from, to, dir); renamed {
			if flushErr == nil {
				return nil
			}
			err = flushErr
			break
		}
		if attempt == len(delays) {
			break
		}
		time.Sleep(delays[attempt])
	}
	return &os.LinkError{Op: "replace", Old: from, New: to, Err: err}
}

func replaceOpenFile(from, to, dir string) (bool, error) {
	// Root.Rename uses POSIX rename semantics on Windows, so it can replace
	// an open destination while existing readers retain the original file.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false, err
	}
	defer root.Close()
	name := filepath.Base(to)
	if err := root.Rename(filepath.Base(from), name); err != nil {
		return false, err
	}
	file, err := root.OpenFile(name, os.O_WRONLY, 0)
	if err != nil {
		return true, err
	}
	err = flushReplacement(windows.Handle(file.Fd()))
	file.Close()
	if err != nil {
		return true, err
	}
	return true, flushReplacementDir(dir)
}

func flushReplacementDir(dir string) error {
	file, err := openWindowsFile(extendedReadPath(dir), windows.GENERIC_WRITE, shareReplace,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, nil)
	if err == nil {
		defer file.Close()
		err = windows.FlushFileBuffers(windows.Handle(file.Fd()))
	}
	// A directory flush is optional where the filesystem or directory ACL disallows it.
	switch {
	case errors.Is(err, windows.ERROR_ACCESS_DENIED), errors.Is(err, windows.ERROR_INVALID_HANDLE),
		errors.Is(err, windows.ERROR_INVALID_FUNCTION), errors.Is(err, windows.ERROR_NOT_SUPPORTED):
		return nil
	}
	return err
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

func (d *PublicationDir) unpublish(name string) error {
	temp := ".agent-bus-removed-" + rand.Text()
	if err := d.publishNew(name, temp); err != nil {
		return err
	}
	_ = d.Remove(temp)
	return nil
}
