package platform

import (
	"errors"
	"os"
	"path/filepath"
)

func VerifiedPath(name string) (string, error) {
	path, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if relative, err := filepath.Rel(path, resolved); err != nil || relative != "." {
		return "", os.ErrPermission
	}
	return path, nil
}

func OpenOwnerRoot(name string) (*os.Root, error) {
	path, err := VerifiedPath(name)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	opened, err := root.Stat(".")
	if err == nil {
		err = CheckOwnerOnly(path)
	}
	if err == nil {
		err = MatchOwnerPath(path, opened)
	}
	if err != nil {
		root.Close()
		return nil, err
	}
	return root, nil
}

func MatchOwnerPath(path string, opened os.FileInfo) error {
	if _, err := VerifiedPath(path); err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err == nil && !os.SameFile(opened, current) {
		err = os.ErrPermission
	}
	return err
}

func VerifiedDatabase(root *os.Root) func(string, int, os.FileMode) (*os.File, error) {
	return func(path string, flags int, mode os.FileMode) (*os.File, error) {
		checked, err := OpenOwnerOnly(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return nil, os.ErrNotExist
			}
			return nil, errors.New("cannot open owner-only controller database")
		}
		defer checked.Close()
		file, err := root.OpenFile(filepath.Base(path), flags, mode)
		if err == nil {
			verified, checkErr := checked.Stat()
			opened, statErr := file.Stat()
			if checkErr == nil && statErr == nil && os.SameFile(verified, opened) &&
				MatchOwnerPath(path, opened) == nil {
				return file, nil
			}
			file.Close()
		}
		return nil, errors.New("cannot open verified controller database")
	}
}
