package platform

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCaptureIdentityErrors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	if info, err := CaptureIdentity(missing); info != nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("capture missing entry = %v, %v, want nil and ErrNotExist", info, err)
	}
	if info, err := CaptureIdentity(missing + "\x00"); info != nil || err == nil || errors.Is(err, os.ErrNotExist) {
		t.Fatalf("capture invalid path = %v, %v, want a non-absence error", info, err)
	}
}
