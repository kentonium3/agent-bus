package service

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestWindowsServiceLogName(t *testing.T) {
	for _, root := range []string{`C:\example\bus root`, `\\server\share\bus root`} {
		name, err := UnitName(DefaultPrefix, platform.ContractPathFor(root, true))
		if err != nil {
			t.Fatal(err)
		}
		base, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		install := filepath.Join(base, "install")
		if err := platform.CreateOwnerOnlyDir(install); err != nil {
			t.Fatal(err)
		}
		exe := filepath.Join(install, "current", "agent-bus.exe")
		_, closeLog := platform.ServiceLog(exe, nil, root)
		defer closeLog()
		if _, err := os.Stat(filepath.Join(install, "logs", name+".log")); err != nil {
			t.Fatalf("missing log named for the default unit: %v", err)
		}
	}
}
