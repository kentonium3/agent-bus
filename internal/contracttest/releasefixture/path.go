package releasefixture

import (
	"os"
	"path/filepath"
)

// Executable resolves the installed fixture through the current pointer.
func Executable() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(path)
	if filepath.Base(dir) == "current" {
		// EvalSymlinks does not traverse Windows mount-point junctions.
		// Readlink handles the junction and the Unix symlink directly.
		target, err := os.Readlink(dir)
		if err != nil {
			return "", err
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(dir), target)
		}
		path = filepath.Join(target, filepath.Base(path))
	}
	return filepath.EvalSymlinks(path)
}
