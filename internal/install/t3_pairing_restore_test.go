package install

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func TestT3PairingRestoreRetainsUnsafeDirectory(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	f := newRestoreFixture(t)
	leaf := filepath.Join(f.root, t3PairingFile)
	maintenanceOK(t, os.MkdirAll(filepath.Join(leaf, "retained"), 0700))
	_, err := ControllerRestore(migrate.Families(), api.Reset)(t.Context(), f.opts(expectedConfirmation(f, snapshot(t, f.live()).data)), nil)
	maintenanceOK(t, err)
	_, err = os.Lstat(filepath.Join(f.root, hostedFeatureLock))
	maintenanceOK(t, err)
	if runtime.GOOS == "windows" {
		if _, err = os.Lstat(leaf); !os.IsNotExist(err) {
			t.Fatalf("expected pairing path to be absent, got %v", err)
		}
	} else {
		_, err = os.Stat(filepath.Join(leaf, "retained"))
		maintenanceOK(t, err)
	}
	assertOperatorEpoch(t, f.root, 2)
}
