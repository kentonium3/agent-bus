//go:build windows

package platform

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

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

func replaceFile(from, to, _ string) error {
	src, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	dst, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	if err := windows.MoveFileEx(src, dst, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH); err != nil {
		return &os.LinkError{Op: "replace", Old: from, New: to, Err: err}
	}
	return nil
}
