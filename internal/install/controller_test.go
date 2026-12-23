package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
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
		t.Fatal("cannot read fixture snapshot")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal("cannot stat fixture snapshot")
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
	configure := ControllerConfigureWithHosted(families, nil, CheckHostedTarget)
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
	for _, name := range []string{"endpoint.json", "trust-root.crt", "tls-server.crt", "tls-server.private", "operator.bearer", "store.db", platform.StoreLockFile, adminsettings.FileName} {
		path := filepath.Join(root, name)
		requireOwners(t, path)
		files[name] = snapshot(t, path)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != len(files) {
		t.Fatalf("expected exactly eight files, got %d, %v", len(entries), err)
	}
	var ep endpoint
	requireEndpointBytes(t, root, opts, files["endpoint.json"].data)
	if first.Data.(map[string]string)["endpoint_file"] != filepath.Join(root, "endpoint.json") {
		t.Fatal("configure returned an unexpected endpoint destination")
	}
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
	requireEndpointBytes(t, root, opts, files["endpoint.json"].data)
	if changed.Data.(map[string]string)["endpoint_file"] != endpointPath {
		t.Fatal("reconfigure returned an unexpected endpoint destination")
	}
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

// Risk: a new root starts on values nobody wrote down, or a reconfigure
// replaces the admin's edits (FR-006). A fresh configure leaves the complete
// built-in defaults, owner-only, and an existing root's file is never touched:
// not rewritten when present and not recreated when absent.
func TestConfigureWritesTheDefaultSettingsOnlyOnANewRoot(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	root := filepath.Join(parent, "bus")
	configure := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)
	opts := controllerOptions(root)
	_, err = configure(context.Background(), opts, nil)
	maintenanceOK(t, err)
	path := adminsettings.Path(root)
	requireOwners(t, path)
	created := snapshot(t, path)
	if !bytes.Equal(created.data, adminsettings.Encode(adminsettings.Default(opts["hat"]))) {
		t.Fatalf("configure wrote %s, want the encoded defaults", created.data)
	}
	settings, failures, err := adminsettings.Load(root, opts["hat"])
	if err != nil || len(failures) != 0 || len(settings.File().Defaults) != 14 {
		t.Fatalf("created file: %v, %+v, %d defaults", err, failures, len(settings.File().Defaults))
	}

	edited := adminsettings.Default(opts["hat"])
	edited.Defaults["session_lease_seconds"] = 120
	maintenanceOK(t, adminsettings.Replace(root, adminsettings.Encode(edited)))
	before := snapshot(t, path)
	opts["listen"] = "localhost:8080"
	if result, err := configure(context.Background(), opts, nil); err != nil || result.Code != contract.CodeOK {
		t.Fatalf("reconfigure = %s, %v", result.Code, err)
	}
	requireUnchanged(t, path, before)

	maintenanceOK(t, os.Remove(path))
	opts["listen"] = "localhost:8081"
	if result, err := configure(context.Background(), opts, nil); err != nil || result.Code != contract.CodeOK {
		t.Fatalf("reconfigure without a file = %s, %v", result.Code, err)
	}
	requireMissing(t, path)
}

func requireEndpointBytes(t *testing.T, root string, opts map[string]string, raw []byte) {
	t.Helper()
	quote := func(value string) []byte {
		data, err := json.Marshal(value)
		maintenanceOK(t, err)
		return data
	}
	path := func(name string) []byte { return quote(platform.ToContractPath(filepath.Join(root, name))) }
	want := fmt.Appendf(nil, `{"schema_version":1,"hat":%s,"origin":%s,"listen":%s,"trust_root_file":%s,"tls_certificate_file":%s,"tls_private_file":%s}`+"\n",
		quote(opts["hat"]), quote(opts["origin"]), quote(opts["listen"]),
		path("trust-root.crt"), path("tls-server.crt"), path("tls-server.private"))
	if !bytes.Equal(raw, want) {
		t.Fatal("endpoint bytes or field order changed")
	}
}

func TestReconfigureEndpointRefusals(t *testing.T) {
	root := maintenanceRoot(t, identity.Families(), "example-hat", testOrigin)
	path := filepath.Join(root, "endpoint.json")
	raw := snapshot(t, path).data
	configure := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)
	opts := controllerOptions(root)

	for _, name := range []string{"trust-root.crt", "tls-server.crt", "tls-server.private"} {
		t.Run(name, func(t *testing.T) {
			invalid := bytes.Replace(raw, []byte(name), []byte("unexpected-"+name), 1)
			maintenanceOK(t, platform.WriteAtomic(path, invalid, 0600))
			before := snapshot(t, path)
			_, err := configure(t.Context(), opts, nil)
			requireRefusal(t, err, contract.CodeStateConflict, nil)
			requireUnchanged(t, path, before)
		})
	}
	writeUnsupportedEndpoint(t, path, raw)
	_, err := configure(t.Context(), opts, nil)
	requireRefusal(t, err, contract.CodeStateConflict, nil)

	maintenanceOK(t, os.Remove(path))
	maintenanceOK(t, platform.CreateOwnerOnlyDir(path))
	_, err = configure(t.Context(), opts, nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "root"})
}

func writeUnsupportedEndpoint(t *testing.T, path string, raw []byte) {
	t.Helper()
	unsupported := strings.Replace(string(raw), `"schema_version":1`, `"schema_version":2`, 1)
	if unsupported == string(raw) {
		t.Fatal("fixture did not have a supported endpoint version")
	}
	maintenanceOK(t, platform.WriteAtomic(path, []byte(unsupported), 0600))
	requireOwners(t, path)
}

func TestInstallUnsupportedEndpointVersion(t *testing.T) {
	t.Run("live status", func(t *testing.T) {
		root := maintenanceRoot(t, migrate.Families(), "example-hat", testOrigin)
		stamp := stampOf(readApplyEvidence(t, root))
		useLiveReply(t, root, stamp)
		got, _, _, err := readLiveStatus(t.Context(), root)
		maintenanceOK(t, err)
		if got != stamp {
			t.Fatal("valid endpoint did not return the fixture stamp")
		}
		path := filepath.Join(root, "endpoint.json")
		writeUnsupportedEndpoint(t, path, snapshot(t, path).data)
		_, _, _, err = readLiveStatus(t.Context(), root)
		refusal := assertReleaseRefusal(t, err, contract.CodeBusy)
		if refusal.RetryAfter != 1 || !reflect.DeepEqual(refusal.Data, map[string]string{"reason": "status_unreadable"}) {
			t.Fatal("invalid endpoint did not produce the one-second status retry")
		}
	})
	t.Run("registration", func(t *testing.T) {
		f := newRegistrationFixture(t)
		path := filepath.Join(f.bus, "endpoint.json")
		writeUnsupportedEndpoint(t, path, snapshot(t, path).data)
		_, err := registerSuite(t.Context(), f.opts, nil)
		requireRefusal(t, err, contract.CodeStateConflict, nil)
		if len(f.mutations) != 0 {
			t.Fatal("registration mutated the fixture manager")
		}
	})
	t.Run("restore", func(t *testing.T) {
		f := newRestoreFixture(t)
		path := filepath.Join(f.root, "endpoint.json")
		writeUnsupportedEndpoint(t, path, snapshot(t, path).data)
		before := snapshot(t, f.live())
		confirm := expectedConfirmation(f, before.data)
		restore := ControllerRestore(migrate.Families(), resetFixtureOperator)
		_, err := restore(t.Context(), f.opts(confirm), nil)
		requireRefusal(t, err, contract.CodeStateConflict, nil)
		requireUnchanged(t, f.live(), before)
	})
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
			_, err := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)(context.Background(), controllerOptions(root), nil)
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
	_, err := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)(context.Background(), controllerOptions(root), nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "root"})
}

func TestControllerRollsBackFirstTransactionFailure(t *testing.T) {
	root := filepath.Join(t.TempDir(), "bus")
	injected := errors.New("injected first transaction failure")
	configure := controllerConfigure(identity.Families(), func(*storage.Store, *storage.Tx, string, string) (string, error) {
		return "", injected
	}, nil, CheckHostedTarget)
	if _, err := configure(context.Background(), controllerOptions(root), nil); !errors.Is(err, injected) {
		t.Fatalf("expected first transaction failure, got %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != platform.StoreLockFile {
		t.Fatalf("rollback left %d files, read error %v", len(entries), err)
	}
	result, err := ControllerConfigureWithHosted(identity.Families(), nil, CheckHostedTarget)(context.Background(), controllerOptions(root), nil)
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("retry after rollback = %s, %v", result.Code, err)
	}
}

// Risk: a failed configure deletes a settings file it did not write (data
// loss). Another writer's file, published while this call runs, makes the
// configure fail and must survive its rollback, bytes intact.
func TestFailedConfigureKeepsAnotherWritersSettingsFile(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	root := filepath.Join(parent, "bus")
	sentinel := adminsettings.Encode(adminsettings.File{Hat: "example-hat", Defaults: adminsettings.Values{"session_lease_seconds": 120}})
	configure := controllerConfigure(identity.Families(), func(s *storage.Store, tx *storage.Tx, bearer, origin string) (string, error) {
		if err := adminsettings.Create(root, sentinel); err != nil {
			return "", err
		}
		return writeOperator(s, tx, bearer, origin)
	}, nil, CheckHostedTarget)
	if _, err := configure(context.Background(), controllerOptions(root), nil); err == nil {
		t.Fatal("configure over another writer's settings file succeeded")
	}
	if got, err := os.ReadFile(adminsettings.Path(root)); err != nil || !bytes.Equal(got, sentinel) {
		t.Fatalf("the other writer's file after the failed configure: %q, %v", got, err)
	}
	requireMissing(t, filepath.Join(root, "endpoint.json"))
	requireMissing(t, filepath.Join(root, "store.db"))

	// A configure that fails after writing its own defaults takes them back,
	// so the retry starts from an empty root.
	own := filepath.Join(parent, "own")
	configure = controllerConfigure(identity.Families(), func(s *storage.Store, tx *storage.Tx, bearer, origin string) (string, error) {
		if err := os.Mkdir(filepath.Join(own, "endpoint.json"), 0700); err != nil {
			return "", err
		}
		return writeOperator(s, tx, bearer, origin)
	}, nil, CheckHostedTarget)
	if _, err := configure(context.Background(), controllerOptions(own), nil); err == nil {
		t.Fatal("configure over a blocked endpoint file succeeded")
	}
	requireMissing(t, adminsettings.Path(own))
}
