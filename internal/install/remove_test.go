package install

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

func writeRemoveFixture(t *testing.T, path, contents string) {
	t.Helper()
	maintenanceOK(t, makeParents(filepath.Dir(path)))
	maintenanceOK(t, platform.WriteAtomic(path, []byte(contents), 0600))
}

func approveRemove(t *testing.T, opts map[string]string, protected []string) string {
	t.Helper()
	preview, err := removeApproved(t.Context(), opts, protected)
	maintenanceOK(t, err)
	if preview.Code != contract.CodeOK {
		t.Fatalf("preview code = %s", preview.Code)
	}
	return preview.Data.(map[string]any)["choices"].([]any)[0].(map[string]any)["digest"].(string)
}

func pauseRemoval(t *testing.T, point string, opts map[string]string) {
	t.Helper()
	pause := errors.New("interrupted removal")
	prior := applyCheckpoint
	applyCheckpoint = func(seen string) error {
		if seen == point {
			return pause
		}
		return nil
	}
	defer func() { applyCheckpoint = prior }()
	_, err := removeApproved(t.Context(), opts, nil)
	if !errors.Is(err, pause) {
		t.Fatalf("did not interrupt at %s: %v", point, err)
	}
}

func assertRemoveFile(t *testing.T, path, content string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	maintenanceOK(t, err)
	if string(raw) != content {
		t.Fatalf("contents changed at %s", path)
	}
}

func assertRemoveAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("expected %s absent, got %v", path, err)
	}
}

func registerRemovalFixture(t *testing.T, root, bus string) service.Record {
	t.Helper()
	t.Setenv("AGENT_BUS_TEST_UNIT_PREFIX", serviceTestPrefix)
	writeRemoveFixture(t, filepath.Join(root, ".agent-bus-test-allocation"), serviceTestPrefix)
	unit, err := controllerUnit(root, bus)
	maintenanceOK(t, err)
	rec := service.Record{SchemaVersion: 1, Manager: service.NoManager, Unit: unit.Name, Exec: unit.Exe,
		InstallRoot: platform.ToContractPath(root), BusRoot: platform.ToContractPath(bus), RegisteredAt: "2026-12-02T12:00:00.000Z"}
	maintenanceOK(t, service.WriteRecord(root, rec))
	return rec
}
