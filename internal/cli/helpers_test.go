package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func tempStore(t testing.TB, families []storage.Family, first func(*storage.Store, *storage.Tx) error) *storage.Store {
	t.Helper()
	store, err := storage.Create(t.TempDir(), storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, first)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

func TestInstallOperatorChanged(t *testing.T) {
	root := t.TempDir()
	local := &Local{configDir: filepath.Join(root, "config"), stateDir: filepath.Join(root, "state")}
	tuple := ProvisioningTuple{"https://bus.example.test", "example", strings.Repeat("0", 64)}
	initial := strings.Repeat("A", 43)
	replacement := "B" + initial[1:]

	changed, err := local.InstallOperator(tuple, initial)
	if err != nil || !changed {
		t.Fatalf("first operator install: changed = %v, err = %v", changed, err)
	}
	for _, step := range []struct {
		name, value string
		want        bool
	}{
		{"same entry", initial, false},
		{"operator entry changes", replacement, true},
		{"replacement already installed", replacement, false},
	} {
		t.Run(step.name, func(t *testing.T) {
			changed, err := local.InstallOperator(tuple, step.value)
			if err != nil || changed != step.want {
				t.Fatalf("changed = %v, want %v, err = %v", changed, step.want, err)
			}
		})
	}
}

// ownerOnlyMode checks the POSIX mode, or the owner-only DACL where modes do not exist.
func ownerOnlyMode(path string, mode os.FileMode) error {
	if runtime.GOOS == "windows" {
		return platform.CheckOwnerOnly(path)
	}
	info, err := os.Stat(path)
	if err == nil && info.Mode().Perm() != mode {
		err = os.ErrPermission
	}
	return err
}
