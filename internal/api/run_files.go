package api

import (
	"crypto/tls"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func controllerPath(name string) (string, error) {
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

func openControllerRoot(name string) (*os.Root, error) {
	path, err := controllerPath(name)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	opened, err := root.Stat(".")
	if err == nil {
		err = platform.CheckOwnerOnly(path)
	}
	if err == nil {
		err = matchControllerFile(path, opened)
	}
	if err != nil {
		root.Close()
		return nil, err
	}
	return root, nil
}

func matchControllerFile(path string, opened os.FileInfo) error {
	if _, err := controllerPath(path); err != nil {
		return err
	}
	current, err := os.Lstat(path)
	if err == nil && !os.SameFile(opened, current) {
		err = os.ErrPermission
	}
	return err
}

func controllerDatabase(root *os.Root) func(string, int, os.FileMode) (*os.File, error) {
	return func(path string, flags int, mode os.FileMode) (*os.File, error) {
		checked, err := platform.OpenOwnerOnly(path)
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
				matchControllerFile(path, opened) == nil {
				return file, nil
			}
			file.Close()
		}
		return nil, errors.New("cannot open verified controller database")
	}
}

func controllerCertificate(ep endpoint) (tls.Certificate, error) {
	path, err := controllerPath(ep.PrivateKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	key, err := platform.OpenOwnerOnly(path)
	if err != nil {
		return tls.Certificate{}, err
	}
	defer key.Close()
	info, err := key.Stat()
	if err == nil {
		err = matchControllerFile(path, info)
	}
	if err != nil {
		return tls.Certificate{}, err
	}
	private, err := io.ReadAll(key)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert, err := os.ReadFile(ep.Certificate)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.X509KeyPair(cert, private)
}
