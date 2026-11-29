package install

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func writeTestFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	// platform.WriteAtomic gives Windows files the owner-only DACL the product requires.
	if err := platform.WriteAtomic(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func installOptions(t *testing.T) (map[string]string, string) {
	t.Helper()
	configHome := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	trust := filepath.Join(t.TempDir(), "trust-root.crt")
	writeTestFile(t, trust, "example trust root", 0600)
	return map[string]string{"origin": testOrigin, "hat": "example-hat", "machine": "example-machine", "trust-root-file": trust},
		filepath.Join(configHome, "agent-bus")
}

func runConfigure(t *testing.T, opts map[string]string, want contract.Code) map[string]string {
	t.Helper()
	result, err := Configure(context.Background(), opts, nil)
	if err != nil || result.Code != want {
		t.Fatalf("install configure = %s, %v, want %s", result.Code, err, want)
	}
	return result.Data.(map[string]string)
}

func requireMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("%s should be absent, got %v", filepath.Base(path), err)
	}
}

func TestInstallAccountOnly(t *testing.T) {
	opts, dir := installOptions(t)
	opts["provider-program"] = filepath.Join(t.TempDir(), "absent")
	opts["connect"] = "localhost:8080"
	out := runConfigure(t, opts, contract.CodeOK)
	path := filepath.Join(dir, "client.json")
	if out["config_file"] != path || len(out) != 4 {
		t.Fatal("unexpected account-only response")
	}
	requireOwners(t, dir)
	requireOwners(t, path)
	before := snapshot(t, path)
	runConfigure(t, opts, contract.CodeUnchanged)
	requireUnchanged(t, path, before)
	requireMissing(t, filepath.Join(dir, "bearers.json"))
}

func TestInstallChecksLocationsFirst(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX directory mode")
	}
	opts, dir := installOptions(t)
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	opts["wake-config"] = filepath.Join(t.TempDir(), "wake.json")
	opts["provider-program"] = filepath.Join(t.TempDir(), "absent")
	_, err := Configure(context.Background(), opts, nil)
	requireRefusal(t, err, contract.CodeUnsafeLocation, map[string]string{"role": "config"})
	requireMissing(t, filepath.Join(dir, "client.json"))
}

func TestInstallProvisioningTuple(t *testing.T) {
	opts, dir := installOptions(t)
	bearer, err := cli.GenerateSecret()
	if err != nil {
		t.Fatal("secret generation failed")
	}
	path := filepath.Join(t.TempDir(), "operator.bearer")
	writeTestFile(t, path, bearer+"\n", 0600)
	opts["operator-bearer-file"] = path
	runConfigure(t, opts, contract.CodeOK)
	configPath, storePath := filepath.Join(dir, "client.json"), filepath.Join(dir, "bearers.json")
	requireOwners(t, storePath)
	requireOwners(t, storePath+".lock")
	config, store := snapshot(t, configPath), snapshot(t, storePath)
	runConfigure(t, opts, contract.CodeUnchanged)
	requireUnchanged(t, configPath, config)
	requireUnchanged(t, storePath, store)

	opts["trust-root-file"] = filepath.Join(t.TempDir(), "other.crt")
	writeTestFile(t, opts["trust-root-file"], "other trust root", 0600)
	_, err = Configure(context.Background(), opts, nil)
	requireRefusal(t, err, contract.CodeStateConflict, nil)
	requireUnchanged(t, configPath, config)
	requireUnchanged(t, storePath, store)

	delete(opts, "operator-bearer-file")
	runConfigure(t, opts, contract.CodeOK)
	requireUnchanged(t, storePath, store)
}
