//go:build unix

package platform

import "os"

func atomicTemp(dir string) (*os.File, error) {
	// CreateTemp creates a file with mode 0600 before the umask is applied.
	return os.CreateTemp(dir, ".agent-bus-*")
}

func atomicMode(f *os.File, perm os.FileMode) error { return f.Chmod(perm) }

func replaceFile(from, to, dir string) error {
	if err := os.Rename(from, to); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
