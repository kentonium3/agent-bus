package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestMigrateMissingBusyAndCurrent(t *testing.T) {
	root := filepath.Join(physicalTempDir(t), "controller")
	_, err := Migrate(t.Context(), root)
	assertRootNotFound(t, root, err)
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	_, err = Migrate(t.Context(), root)
	assertRootNotFound(t, root, err)

	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Migrate(t.Context(), root)
	var r *contract.Refusal
	if !errors.As(err, &r) || r.Code != contract.CodeBusy || r.RetryAfter != 1 {
		t.Errorf("migrate while open: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	settings := settingstest.Write(t, root, adminsettings.File{})
	result, err := Migrate(t.Context(), root)
	if err != nil || result.Code != contract.CodeUnchanged {
		t.Fatalf("current store: %s, %v", result.Code, err)
	}
	reply := contract.Envelope("controller.migrate", result)
	for _, fragment := range []string{fmt.Sprintf(`"from_version":%d`, storage.CurrentFormat), fmt.Sprintf(`"to_version":%d`, storage.CurrentFormat), `"steps":[]`, `"snapshot":null`,
		fmt.Sprintf(`"admin_settings":{"path":%q,"sha256":"%x","superseded":[]}`, platform.ToContractPath(adminsettings.Path(root)), sha256.Sum256(settings))} {
		if !bytes.Contains(reply, []byte(fragment)) {
			t.Errorf("unchanged envelope missing %q", fragment)
		}
	}
	if _, err := os.Lstat(filepath.Join(root, "snapshots")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected snapshot directory: %v", err)
	}
}

// Risk: the cutover leaves a store its own controller refuses, because a row
// kept a member format 7 dropped or because no usable settings file was
// published. The store was written by the last format-6 build.
func TestMigratedStoreStarts(t *testing.T) {
	root, _ := controllerFixture(t, nil)
	raw, err := os.ReadFile(filepath.Join("..", "storage", "migrate", "testdata", "format6", "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(os.Remove(adminsettings.Path(root)), os.WriteFile(filepath.Join(root, "store.db"), raw, 0600)); err != nil {
		t.Fatal(err)
	}
	if refusal, _ := runRefused(t, root); refusal == nil || refusal.Code != contract.CodeMigrationRequired {
		t.Fatalf("start before the migration = %v", refusal)
	}
	if result, err := Migrate(t.Context(), root); err != nil || result.Code != contract.CodeOK {
		t.Fatalf("migrate: %s, %v", result.Code, err)
	}
	if refusal, lines := runRefused(t, root); refusal != nil {
		t.Fatalf("start after the migration: %v %v, log %v", refusal, refusal.Data, lines)
	}
}

func TestMigrateCurrentStrictlyValidatesProductFamilies(t *testing.T) {
	root := filepath.Join(physicalTempDir(t), "controller")
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), func(s *storage.Store, tx *storage.Tx) error {
		return s.Owner("messaging").In(tx).Put("messages", []any{uint64(1)}, []byte("{}"))
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	_, err = Migrate(t.Context(), root)
	var r *contract.Refusal
	if !errors.As(err, &r) || r.Code != contract.CodeRecordCorrupt {
		t.Fatalf("migrate corrupt store: %v", err)
	}
	data, _ := r.Data.(map[string]any)
	if data["bucket"] != "messaging" || data["family"] != "messages" {
		t.Fatalf("migrate corrupt store: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, "snapshots")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected snapshot directory: %v", err)
	}
}

func TestMigrateHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	root := filepath.Join(physicalTempDir(t), "not-created")
	_, err := Migrate(ctx, root)
	var r *contract.Refusal
	if !errors.Is(err, context.Canceled) || !errors.As(err, &r) || r.Code != contract.CodeInternalError {
		t.Fatalf("canceled migration = %v", err)
	}
}
