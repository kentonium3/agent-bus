//go:build unix && !linux && !darwin

package platform

import (
	"os"
	"path/filepath"
)

func publishNew(from, to string) error {
	if err := os.Link(from, to); err != nil {
		return err
	}
	return syncPublicationDir(filepath.Dir(to))
}
