package storage

import (
	"errors"
	"testing"
)

func TestProbeRootLockReturnsReleaseError(t *testing.T) {
	releaseErr := errors.New("release failed")
	err := probeRootLock("test root", func(root string) (func() error, error) {
		if root != "test root" {
			t.Fatalf("acquire root = %q", root)
		}
		return func() error { return releaseErr }, nil
	})
	if !errors.Is(err, releaseErr) {
		t.Fatalf("probe error = %v, want %v", err, releaseErr)
	}
}
