package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func wantRefusal(t *testing.T, err error, code contract.Code, role string) *contract.Refusal {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code ||
		role != "" && !reflect.DeepEqual(refusal.Data, map[string]string{"role": role}) {
		t.Fatalf("got %v, want %s (role %s)", err, code, role)
	}
	return refusal
}

func TestClientConfigShape(t *testing.T) {
	assertLocalShape(t, "client-config", clientConfigShape, configFixture(), map[string][]any{
		"origin": {"http://bus.example.test", "https://Bus.example.test"},
		"hat":    {"bad_hat"}, "machine": {nil}, "connect": {"invalid", "bus.example.test:443", nil},
		"response_timeout_seconds": {nil, 0, 1, 3600, 3601, 1.5},
		"launch_account":           {nil, "example", "Invalid"}, "account_switch_program": {"", "example"},
		"schema_version": {0, "1"}, "future": {true},
	})
	data, err := json.Marshal(configFixture())
	if err != nil {
		t.Fatal(err)
	}
	var got Config
	if err := decodeMachine(data, clientConfigShape, &got, contract.Refuse(contract.CodeStateConflict)); err != nil ||
		!reflect.DeepEqual(got, configFixture()) {
		t.Fatalf("client shape decode = %+v, %v", got, err)
	}
}

// The frozen vectors contain no instances for these machine-file schemas.
// Compare real fixture documents and mutations against the schemas directly.
func assertLocalShape(t *testing.T, name string, shape *contract.Shape, fixture any, mutations map[string][]any) {
	t.Helper()
	root := filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas")
	compiler := jsonschema.NewCompiler()
	id := "urn:agent-bus:contract:local." + name + ":1"
	for address, path := range map[string]string{
		"urn:agent-bus:contract:common:1": "common.schema.json",
		id:                                filepath.Join("local", name+".schema.json"),
	} {
		f, err := os.Open(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(address, doc); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(id)
	if err != nil {
		t.Fatal(err)
	}
	base, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(base, &fields); err != nil {
		t.Fatal(err)
	}
	if _, refusal := contract.Decode(base, shape); refusal != nil {
		t.Fatal(refusal)
	}
	if err := schema.Validate(fields); err != nil {
		t.Fatal(err)
	}
	compare := func(key string) {
		data, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		_, refusal := contract.Decode(data, shape)
		if schemaErr := schema.Validate(fields); (schemaErr == nil) != (refusal == nil) {
			t.Errorf("%s: Go verdict %v, frozen schema verdict %v", key, refusal, schemaErr)
		}
	}
	for key, value := range fields {
		delete(fields, key)
		compare(key + " missing")
		fields[key] = value
	}
	for key, values := range mutations {
		original, existed := fields[key]
		for _, value := range values {
			fields[key] = value
			compare(key)
		}
		if existed {
			fields[key] = original
		} else {
			delete(fields, key)
		}
	}
}

func localFixture(t *testing.T) *Local {
	t.Helper()
	dir := t.TempDir()
	local := NewLocal(filepath.Join(dir, "config"), filepath.Join(dir, "state"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "xdg-config"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(dir, "xdg-state"))
	t.Setenv("AGENT_BUS_CLIENT_DIR", "") // A test run inside an attended seat must not use the seat's profile.
	os.Unsetenv("AGENT_BUS_CLIENT_DIR")
	return local
}

func configFixture() Config {
	return Config{SchemaVersion: 1, Origin: "https://bus.example.test", Hat: "example", Machine: "example",
		TrustRootFile: "example.crt", ProviderProgram: "example-provider", ResponseTimeoutSeconds: 30}
}

func TestConfigLocations(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	l, err := DefaultLocal()
	if err != nil {
		t.Fatal(err)
	}
	if l.ConfigFile() != filepath.Join(home, ".config", "agent-bus", "client.json") ||
		l.stateDir != filepath.Join(home, ".local", "state", "agent-bus") {
		t.Fatal("XDG fallback differs from the documented locations")
	}
	_, err = l.ReadConfig()
	wantRefusal(t, err, contract.CodeCredentialMissing, "")
	cfg := configFixture()
	if err := l.WriteConfig(cfg, nil); err != nil {
		t.Fatal(err)
	}
	got, err := l.ReadConfig()
	if err != nil || !reflect.DeepEqual(cfg, got) {
		t.Fatalf("configuration round trip failed: %v", err)
	}
	if err := platform.CheckOwnerOnly(l.ConfigFile()); err != nil {
		t.Fatal(err)
	}

	if runtime.GOOS == "windows" {
		return
	}
	for _, bad := range []struct {
		path         string
		wrong, right os.FileMode
	}{
		{l.ConfigFile(), 0644, 0600},
		{l.configDir, 0775, 0700},
	} {
		if err := os.Chmod(bad.path, bad.wrong); err != nil {
			t.Fatal(err)
		}
		_, err = l.ReadConfig()
		wantRefusal(t, err, contract.CodeUnsafeLocation, "config")
		if err := os.Chmod(bad.path, bad.right); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(l.ConfigFile()); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, "absent"), l.ConfigFile()); err != nil {
		t.Fatal(err)
	}
	_, err = l.ReadConfig()
	wantRefusal(t, err, contract.CodeUnsafeLocation, "config")
}

func TestRepairProtectedPathsDoesNotCreatePaths(t *testing.T) {
	root := t.TempDir()
	config, state := filepath.Join(root, "config"), filepath.Join(root, "state")
	want := []string{
		config, state, filepath.Join(config, "client.json"),
		filepath.Join(config, "bearers.json"), filepath.Join(config, "bearers.json.lock"),
	}
	got := NewLocal(config, state).ProtectedPaths()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("protected paths = %v, want %v", got, want)
	}
	for _, path := range got {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatalf("inventory touched %s: %v", path, err)
		}
	}
}

// Risk: a journal file that a worker removes between the two looks at it reads as unsafe
// to a reader (agent-bus#260), or the same removal stops being refused anywhere else.
func TestProvisioningPathRemovedDuringCheck(t *testing.T) {
	l := localFixture(t)
	removeAt := func(target string) {
		ownerCheck = func(checked string) error {
			if checked == target {
				if err := os.Remove(checked); err != nil {
					t.Error(err)
				}
			}
			return platform.CheckOwnerOnly(checked)
		}
	}
	t.Cleanup(func() { ownerCheck = platform.CheckOwnerOnly })
	record, err := l.stateFile("attempts", "example", ".json", true)
	if err != nil {
		t.Fatal(err)
	}
	plant := func(path string) {
		t.Helper()
		if err := platform.WriteAtomic(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}

	plant(record)
	removeAt(record)
	if _, err := l.stateFile("attempts", "example", ".json", false); err != nil {
		t.Fatalf("a file removed while a reader checked it is not missing: %v", err)
	}
	// The bearer store's lock is stable: a writer that sees it disappear must not make another.
	if err := l.mutateBearers(func(*bearerStore) (bool, error) { return false, nil }); err != nil {
		t.Fatal(err)
	}
	lock := l.bearerFile() + ".lock"
	removeAt(lock)
	err = l.mutateBearers(func(*bearerStore) (bool, error) {
		t.Error("the store was opened after its lock disappeared")
		return false, nil
	})
	wantRefusal(t, err, contract.CodeUnsafeLocation, "bearer_store")
	if _, err := os.Lstat(lock); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a second lock file was made: %v", err)
	}

	// A writer's check stays strict.
	removeAt(record)
	plant(record)
	_, err = l.stateFile("attempts", "example", ".json", true)
	wantRefusal(t, err, contract.CodeUnsafeLocation, "attempts")

	// A file that is still there and fails the owner check stays unsafe to a reader.
	plant(record)
	ownerCheck = func(checked string) error {
		if checked == record {
			return os.ErrPermission
		}
		return platform.CheckOwnerOnly(checked)
	}
	_, err = l.stateFile("attempts", "example", ".json", false)
	wantRefusal(t, err, contract.CodeUnsafeLocation, "attempts")
}
