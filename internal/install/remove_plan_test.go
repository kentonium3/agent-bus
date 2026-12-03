package install

import (
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestRemoveProtectsCLICredentialDirectory(t *testing.T) {
	root, bus := tempInstallRoot(t), applyStore(t, storage.CurrentFormat)
	record := registerRemovalFixture(t, root, bus)
	registration := filepath.Join(root, "units", record.Unit+".json")
	local := cli.NewLocal(registration, t.TempDir())
	opts := map[string]string{"install-root": root, "root": bus}
	_, err := removeApproved(t.Context(), opts, local.ProtectedPaths())
	assertReleaseRefusal(t, err, contract.CodeUnsafeLocation)
	got, err := service.ReadRecord(root, record.Unit)
	maintenanceOK(t, err)
	if got == nil || *got != record {
		t.Fatal("protected-path refusal changed the registration")
	}
	assertRemoveAbsent(t, filepath.Join(root, journalDir))
}

func TestRemoveForeignControllerWithNoManager(t *testing.T) {
	root, bus := tempInstallRoot(t), applyStore(t, storage.CurrentFormat)
	rec := registerRemovalFixture(t, root, bus)
	opts := map[string]string{"install-root": root, "root": bus}
	opts["approve"], opts["yes"] = approveRemove(t, opts, nil), "true"
	unlock, err := storage.LockRoot(bus)
	maintenanceOK(t, err)
	defer unlock()
	_, err = removeApproved(t.Context(), opts, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeBusy)
	if refusal.Data.(map[string]string)["reason"] != "controller_running" {
		t.Fatal("expected operator stop instruction")
	}
	registered, err := service.ReadRecord(root, rec.Unit)
	maintenanceOK(t, err)
	if registered == nil || *registered != rec {
		t.Fatal("foreign-controller refusal changed its registration")
	}
	assertRemoveAbsent(t, filepath.Join(root, journalDir))
}
