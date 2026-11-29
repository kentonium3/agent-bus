package gates

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func checkFragments(root string) []string {
	const path = sliceOne + "/fragments"
	if _, err := os.Lstat(filepath.Join(root, path)); !errors.Is(err, os.ErrNotExist) {
		return []string{path + ": fragments still present or inaccessible"}
	}
	return nil
}

func TestFragments(t *testing.T) {
	checkRealTree(t, checkFragments)
	checkControl(t, checkFragments, "fragments", "fragments still present")
}
