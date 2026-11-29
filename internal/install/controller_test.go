package install

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const testOrigin = "https://bus.example.test:8443"

func controllerOptions(root string) map[string]string {
	return map[string]string{"root": root, "hat": "example-hat", "origin": testOrigin, "listen": "localhost:8443"}
}

func requireRefusal(t *testing.T, err error, code contract.Code, data any) {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code || !reflect.DeepEqual(refusal.Data, data) {
		t.Fatalf("expected %s with matching data, got %v", code, err)
	}
}

func requireOwners(t *testing.T, path string) {
	t.Helper()
	if err := platform.CheckOwnerOnly(path); err != nil {
		t.Fatal(err)
	}
}

type fileSnapshot struct {
	data []byte
	time time.Time
}

func snapshot(t *testing.T, path string) fileSnapshot {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fileSnapshot{raw, info.ModTime()}
}

func requireUnchanged(t *testing.T, path string, before fileSnapshot) {
	t.Helper()
	after := snapshot(t, path)
	if !bytes.Equal(after.data, before.data) || !after.time.Equal(before.time) {
		t.Errorf("%s changed", filepath.Base(path))
	}
}

func TestControllerConfigure(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("cannot resolve fixture directory")
	}
	root := filepath.Join(parent, "bus")
	families := identity.Families()
	configure := ControllerConfigure(families)
	opts := controllerOptions(root)
	first, err := configure(context.Background(), opts, nil)
	if err != nil || first.Code != contract.CodeOK {
		t.Fatalf("fresh configure = %s, %v", first.Code, err)
	}
	requireOwners(t, root)
	store, err := storage.Open(root, families, storage.Options{ReadOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	service := identity.New(store.Owner("identity"), platform.SystemClock{}, identity.Deps{})
	err = store.View(func(tx *storage.Tx) error {
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		if meta.Generation != 1 || meta.Hat != opts["hat"] || meta.BusOrigin != testOrigin {
			t.Error("unexpected generation or tuple on strict reopen")
		}
		id, err := service.OperatorID(tx)
		if err == nil && (id == "" || first.Data.(map[string]string)["operator_id"] != id) {
			t.Error("configure did not return the stored operator ID")
		}
		return err
	})
	if err := errors.Join(err, store.Close()); err != nil {
		t.Fatal(err)
	}

	files := map[string]fileSnapshot{}
	for _, name := range []string{"endpoint.json", "trust-root.crt", "tls-server.crt", "tls-server.private", "operator.bearer", "store.db", platform.StoreLockFile} {
		path := filepath.Join(root, name)
		requireOwners(t, path)
		files[name] = snapshot(t, path)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != len(files) {
		t.Fatalf("expected exactly seven files, got %d, %v", len(entries), err)
	}
	var ep endpoint
	if err := decodeMachine(files["endpoint.json"].data, endpointShape, &ep); err != nil {
		t.Fatal(err)
	}
	if ep.Origin != testOrigin || ep.Listen != opts["listen"] {
		t.Fatal("endpoint values differ from configured root and options")
	}
	for name, path := range map[string]string{
		"trust-root.crt": ep.TrustRoot, "tls-server.crt": ep.Certificate, "tls-server.private": ep.PrivateKey,
	} {
		want := filepath.Join(root, name)
		if path != platform.ToContractPath(want) {
			t.Errorf("endpoint %s: got %q, want %q", name, path, platform.ToContractPath(want))
		}
		if native, err := platform.FromContractPath(path); err != nil || native != want {
			t.Errorf("native %s: got %q, %v, want %q", name, native, err, want)
		}
	}
	if got := first.Data.(map[string]string)["trust_root_file"]; got != filepath.Join(root, "trust-root.crt") {
		t.Errorf("result contains a non-native trust root path %q", got)
	}
	verifyCertificates(t, files["trust-root.crt"].data, files["tls-server.crt"].data, files["tls-server.private"].data, "bus.example.test")

	repeat, err := configure(context.Background(), opts, nil)
	if err != nil || repeat.Code != contract.CodeUnchanged || !reflect.DeepEqual(first.Data, repeat.Data) {
		t.Fatalf("repeat configure = %s, %v", repeat.Code, err)
	}
	for name, before := range files {
		requireUnchanged(t, filepath.Join(root, name), before)
	}

	opts["listen"] = "localhost:8080"
	changed, err := configure(context.Background(), opts, nil)
	if err != nil || changed.Code != contract.CodeOK {
		t.Fatalf("listen-only configure = %s, %v", changed.Code, err)
	}
	endpointPath := filepath.Join(root, "endpoint.json")
	files["endpoint.json"] = snapshot(t, endpointPath)
	if err := decodeMachine(files["endpoint.json"].data, endpointShape, &ep); err != nil || ep.Listen != opts["listen"] {
		t.Fatalf("updated endpoint missing new listen address: %v", err)
	}

	for key, value := range map[string]string{"hat": "other-hat", "origin": "https://other.example.test"} {
		saved := opts[key]
		opts[key] = value
		_, err := configure(context.Background(), opts, nil)
		requireRefusal(t, err, contract.CodeStateConflict, nil)
		opts[key] = saved
	}
	for name, before := range files {
		requireUnchanged(t, filepath.Join(root, name), before)
	}
}

func TestControllerRefusesUnsafeRoot(t *testing.T) {
	for _, reason := range []string{"nonempty", "mode", "parent"} {
		t.Run(reason, func(t *testing.T) {
			root := t.TempDir()
			switch reason {
			case "nonempty":
				writeTestFile(t, filepath.Join(root, "extra"), "example", 0600)
			case "mode":
				if runtime.GOOS == "windows" {
					t.Skip("POSIX directory mode")
				}
				if err := os.Chmod(root, 0755); err != nil {
					t.Fatal(err)
				}
			case "parent":
				root = filepath.Join(root, "absent", "bus")
			}
			_, err := ControllerConfigure(identity.Families())(context.Background(), controllerOptions(root), nil)
			requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "root"})
		})
	}
}

func TestControllerRefusesLockDirectory(t *testing.T) {
	root := filepath.Join(t.TempDir(), "bus")
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	if err := platform.CreateOwnerOnlyDir(filepath.Join(root, platform.StoreLockFile)); err != nil {
		t.Fatal(err)
	}
	_, err := ControllerConfigure(identity.Families())(context.Background(), controllerOptions(root), nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "root"})
}

func TestControllerRollsBackFirstTransactionFailure(t *testing.T) {
	root := filepath.Join(t.TempDir(), "bus")
	injected := errors.New("injected first transaction failure")
	configure := controllerConfigure(identity.Families(), func(*storage.Store, *storage.Tx, string, string) (string, error) {
		return "", injected
	})
	if _, err := configure(context.Background(), controllerOptions(root), nil); !errors.Is(err, injected) {
		t.Fatalf("expected first transaction failure, got %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != platform.StoreLockFile {
		t.Fatalf("rollback left %d files, read error %v", len(entries), err)
	}
	result, err := ControllerConfigure(identity.Families())(context.Background(), controllerOptions(root), nil)
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("retry after rollback = %s, %v", result.Code, err)
	}
}
