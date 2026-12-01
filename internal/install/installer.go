package install

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/platform"
)

// retainInstaller is called while holding the install lock, before the first effect.
func retainInstaller(installRoot string) (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	return materializeInstaller(installRoot, executable)
}

func materializeInstaller(installRoot, executable string) (string, error) {
	root, err := normalizedInstallRoot(installRoot)
	if err != nil {
		return "", err
	}
	source, err := os.Open(executable)
	if err != nil {
		return "", err
	}
	defer source.Close()
	info, err := source.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return "", os.ErrInvalid
	}
	hash := sha256.New()
	size, err := io.Copy(hash, source)
	if err != nil {
		return "", err
	}
	digest := hex.EncodeToString(hash.Sum(nil))
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	dir, err := platform.OpenPublicationDir(filepath.Join(root, "installer"))
	if err != nil {
		return "", err
	}
	defer dir.Close()
	final := filepath.Join(dir.Name(), digest[:12])
	if _, err := dir.Lstat(digest[:12]); errors.Is(err, os.ErrNotExist) {
		stage := filepath.Join(dir.Name(), ".copy-"+rand.Text())
		if err := platform.CreateOwnerOnlyDir(stage); err != nil {
			return "", err
		}
		defer os.RemoveAll(stage)
		if err := copyInstaller(stage, source, size, digest); err != nil {
			return "", err
		}
		if err := dir.Verify(); err != nil {
			return "", err
		}
		if err := platform.PublishDir(stage, final); err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	if !verifyInstaller(final, size, digest) {
		return "", errors.New("retained installer failed verification")
	}
	if err := dir.Sync(); err != nil {
		return "", err
	}
	return filepath.Join(final, installedBinaryName()), nil
}

func copyInstaller(dir string, source io.Reader, size int64, digest string) error {
	dest, err := platform.CreateOwnerOnly(filepath.Join(dir, installedBinaryName()))
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(dest, io.LimitReader(source, size+1))
	var modeErr error
	if runtime.GOOS != "windows" {
		modeErr = dest.Chmod(0700)
	}
	if err := errors.Join(copyErr, modeErr, dest.Close()); err != nil {
		return err
	}
	if !verifyInstaller(dir, size, digest) {
		return errors.New("installer copy failed verification")
	}
	return nil
}

func verifyInstaller(dir string, size int64, digest string) bool {
	root, err := platform.OpenOwnerRoot(dir)
	if err != nil {
		return false
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil || len(entries) != 1 {
		return false
	}
	name := installedBinaryName()
	if runtime.GOOS != "windows" {
		info, err := root.Lstat(name)
		if err != nil || info.Mode().Perm() != 0700 {
			return false
		}
	} else if platform.CheckOwnerOnly(filepath.Join(dir, name)) != nil {
		return false
	}
	return checkReleaseFile(root, name, size, digest, true)
}
