// Package service requires ResolveUnitName before any manager mutation.
// An explicit test prefix requires a matching allocation in both roots.
package service

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const allocationMarker = ".agent-bus-test-allocation"

func ResolvePrefix(installRoot, busRoot string) (string, error) {
	prefix, set := os.LookupEnv("AGENT_BUS_TEST_UNIT_PREFIX")
	if !set {
		return DefaultPrefix, nil
	}
	if ValidTestPrefix(prefix) {
		temp, err := filepath.EvalSymlinks(os.TempDir())
		if err == nil && hasAllocation(temp, installRoot, prefix) && hasAllocation(temp, busRoot, prefix) {
			return prefix, nil
		}
	}
	return "", contract.Refuse(contract.CodeUsageInvalid)
}

// ResolveUnitName is the guarded name for mutations. Pass the physical bus root.
func ResolveUnitName(installRoot, busRoot string) (string, error) {
	prefix, err := ResolvePrefix(installRoot, busRoot)
	if err != nil {
		return "", err
	}
	return UnitName(prefix, platform.ToContractPath(busRoot))
}

func hasAllocation(temp, path, prefix string) bool {
	root, err := platform.OpenOwnerRoot(path)
	if err != nil {
		return false
	}
	defer root.Close()
	rel, err := filepath.Rel(temp, root.Name())
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return false
	}
	f, err := openRegular(root, allocationMarker)
	if err != nil {
		return false
	}
	defer f.Close()
	if !hasSingleLink(f) {
		return false
	}
	raw, err := io.ReadAll(io.LimitReader(f, int64(len(prefix)+2)))
	return err == nil && strings.TrimSuffix(string(raw), "\n") == prefix
}

// Match a no-follow owner-checked handle against the entry in the verified root.
func openRegular(root *os.Root, name string) (*os.File, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, os.ErrPermission
	}
	f, err := platform.OpenOwnerOnly(filepath.Join(root.Name(), name))
	if err != nil {
		return nil, err
	}
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		f.Close()
		return nil, os.ErrPermission
	}
	return f, nil
}
