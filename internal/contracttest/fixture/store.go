package fixture

import (
	"errors"
	"os"
	"path/filepath"
)

// StoreRoot is the trust boundary for opening a stopped suite's store: the
// harness opens a store.db only under a temp root it created itself, never one
// named by the target or the vector. It refuses any root outside that area
// (including symlink and .. escapes) and any store.db that is not a regular
// file. Within that area nothing else is assumed to race the path swap, so the
// open is by name.
func StoreRoot(workspace, path string, missing error) (string, error) {
	outside := errors.New("store root is outside the vector workspace")
	tmp, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		return "", outside
	}
	root, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", outside
	}
	rel, err := filepath.Rel(tmp, root)
	if err != nil || !filepath.IsLocal(rel) {
		return "", outside
	}
	info, err := os.Lstat(filepath.Join(root, "store.db"))
	if errors.Is(err, os.ErrNotExist) {
		return "", missing
	}
	if err != nil {
		return "", errors.New("cannot inspect store.db")
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("store.db is not a regular file")
	}
	if info.Size() == 0 {
		return "", missing
	}
	return root, nil
}
