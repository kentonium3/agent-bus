package install

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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
	// An inherited client directory would be used before the XDG directories.
	unsetEnv(t, platform.ClientDirVariable)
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

const (
	testConnect      = "relay.example.test:8443"
	testOtherConnect = "tunnel.example.test:9443"
)

// requireConnect checks the connect address the profile's client config
// holds. The word null stands for a config with no address.
func requireConnect(t *testing.T, want string) {
	t.Helper()
	local, err := cli.DefaultLocal()
	maintenanceOK(t, err)
	cfg, err := local.ReadConfig()
	maintenanceOK(t, err)
	got := "null"
	if cfg.Connect != nil {
		got = *cfg.Connect
	}
	if got != want {
		t.Fatalf("saved connect = %s, want %s", got, want)
	}
}

// runPrintedConfigure fills the placeholders of a printed install configure
// next step, each from the option before it, and runs the command through the
// CLI grammar as an operator would.
func runPrintedConfigure(t *testing.T, printed string, values map[string]string) {
	t.Helper()
	start := strings.Index(printed, "agent-bus install configure ")
	if start < 0 {
		t.Fatalf("the next step %q is not an install configure command", printed)
	}
	args := strings.Fields(printed[start:])[1:]
	for i, arg := range args {
		if !strings.HasPrefix(arg, "<") {
			continue
		}
		value, ok := values[args[i-1]]
		if !ok {
			t.Fatalf("the next step %q has a placeholder this test does not fill: %s", printed, arg)
		}
		args[i] = value
	}
	var stdout, stderr bytes.Buffer
	if exit := cli.MainWithHandlers(args, nil, &stdout, &stderr, cli.Handlers{"install.configure": Configure}); exit != 0 {
		t.Fatalf("the printed install configure: exit %d: %s %s", exit, &stdout, &stderr)
	}
}

// Risk: a repeat run that does not name the server address again clears it,
// so the client dials the origin's host instead of the relay or tunnel.
func TestConfigureKeepsConnect(t *testing.T) {
	opts, dir := installOptions(t)
	opts["connect"] = testConnect
	runConfigure(t, opts, contract.CodeOK)
	path := filepath.Join(dir, "client.json")
	before := snapshot(t, path)
	delete(opts, "connect")
	runConfigure(t, opts, contract.CodeUnchanged)
	requireUnchanged(t, path, before)
	requireConnect(t, testConnect)
}

// Risk: a saved address cannot be removed, or the word that removes it is
// saved as an address.
func TestConfigureConnectNoneClears(t *testing.T) {
	opts, dir := installOptions(t)
	opts["connect"] = testConnect
	runConfigure(t, opts, contract.CodeOK)
	opts["connect"] = "none"
	runConfigure(t, opts, contract.CodeOK)
	requireConnect(t, "null")
	path := filepath.Join(dir, "client.json")
	before := snapshot(t, path)
	runConfigure(t, opts, contract.CodeUnchanged)
	delete(opts, "connect")
	runConfigure(t, opts, contract.CodeUnchanged)
	requireUnchanged(t, path, before)
	requireConnect(t, "null")

	// On a profile with no config the word leaves no address either.
	opts, _ = installOptions(t)
	opts["connect"] = "none"
	runConfigure(t, opts, contract.CodeOK)
	requireConnect(t, "null")
}

// Risk: the address saved for one origin is carried to another origin, or
// comes back when the first origin is configured again.
func TestConfigureConnectDroppedOnOriginChange(t *testing.T) {
	opts, _ := installOptions(t)
	opts["connect"] = testConnect
	runConfigure(t, opts, contract.CodeOK)
	delete(opts, "connect")
	opts["origin"] = "https://other.example.test:8443"
	runConfigure(t, opts, contract.CodeOK)
	requireConnect(t, "null")
	opts["origin"] = testOrigin
	runConfigure(t, opts, contract.CodeOK)
	requireConnect(t, "null")
}

// Risk: a new address does not replace the saved one.
func TestConfigureConnectReplaced(t *testing.T) {
	opts, _ := installOptions(t)
	opts["connect"] = testConnect
	runConfigure(t, opts, contract.CodeOK)
	opts["connect"] = testOtherConnect
	runConfigure(t, opts, contract.CodeOK)
	requireConnect(t, testOtherConnect)
}

// Risk: a first run that names no address saves one.
func TestConfigureFirstRunHasNoConnect(t *testing.T) {
	opts, _ := installOptions(t)
	runConfigure(t, opts, contract.CodeOK)
	requireConnect(t, "null")
}

// Risk: a value that is neither an address nor the lower-case word none is
// accepted, or a host that is named none stops being an address.
func TestConfigureConnectValues(t *testing.T) {
	for name, value := range map[string]string{"empty": "", "upper case": "NONE", "mixed case": "None", "no port": "relay.example.test"} {
		t.Run(name, func(t *testing.T) {
			opts, dir := installOptions(t)
			opts["connect"] = value
			_, err := Configure(context.Background(), opts, nil)
			requireRefusal(t, err, contract.CodeUsageInvalid, nil)
			requireMissing(t, filepath.Join(dir, "client.json"))
		})
	}
	opts, _ := installOptions(t)
	opts["connect"] = "none:1"
	runConfigure(t, opts, contract.CodeOK)
	requireConnect(t, "none:1")
}

// Risk: the command seat add prints for a profile that is not set up clears
// the address of a profile that already has one.
func TestConfigureSeatAddNextStepKeepsConnect(t *testing.T) {
	opts, _ := installOptions(t)
	// The command is taken from a profile with no config, where seat add prints it.
	_, err := seatAdd(context.Background(), map[string]string{"project": "sample", "role": "worker", "seat": "desk"}, nil)
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeCredentialMissing {
		t.Fatalf("seat add on a profile with no config = %v, want credential_missing with the configure command", err)
	}
	opts["connect"] = testConnect
	runConfigure(t, opts, contract.CodeOK)
	bearer, err := cli.GenerateSecret()
	maintenanceOK(t, err)
	bearerFile := filepath.Join(t.TempDir(), "operator.bearer")
	writeTestFile(t, bearerFile, bearer+"\n", 0600)
	runPrintedConfigure(t, refusal.Command, map[string]string{"--origin": opts["origin"], "--hat": opts["hat"], "--machine": opts["machine"],
		"--trust-root-file": opts["trust-root-file"], "--operator-bearer-file": bearerFile})
	requireConnect(t, testConnect)
}

// Risk: the command a late skill refusal prints clears the saved address.
func TestConfigureAgentsNextStepKeepsConnect(t *testing.T) {
	p := agentsFixture(t)
	p.opts["connect"] = testConnect
	p.run(t, contract.CodeOK)
	runPrintedConfigure(t, lateSkillRefusal().Command, map[string]string{"--origin": p.opts["origin"], "--hat": p.opts["hat"], "--machine": p.opts["machine"],
		"--trust-root-file": p.opts["trust-root-file"], "--agents": p.opts["agents"]})
	requireConnect(t, testConnect)
}

// Risk: the address follows the hat, the machine or the trust root, so a run
// that changes one of them for the same origin clears it.
func TestConfigureConnectFollowsOnlyOrigin(t *testing.T) {
	opts, _ := installOptions(t)
	opts["connect"] = testConnect
	runConfigure(t, opts, contract.CodeOK)
	delete(opts, "connect")
	opts["hat"], opts["machine"] = "other-hat", "other-machine"
	opts["trust-root-file"] = filepath.Join(t.TempDir(), "other.crt")
	writeTestFile(t, opts["trust-root-file"], "other trust root", 0600)
	runConfigure(t, opts, contract.CodeOK)
	requireConnect(t, testConnect)
}

// Risk: a later run that only adds the agent skills clears the saved address.
func TestConfigureAgentsRerunKeepsConnect(t *testing.T) {
	p := agentsFixture(t)
	delete(p.opts, "agents")
	p.opts["connect"] = testConnect
	runConfigure(t, p.opts, contract.CodeOK)
	delete(p.opts, "connect")
	p.opts["agents"] = "codex"
	p.run(t, contract.CodeOK)
	requireConnect(t, testConnect)
}

// Risk: a later run that only adds a wake file clears the saved address.
func TestConfigureWakeRerunKeepsConnect(t *testing.T) {
	opts, _ := installOptions(t)
	opts["provider-program"] = versionProvider(t)
	opts["connect"] = testConnect
	runConfigure(t, opts, contract.CodeOK)
	delete(opts, "connect")
	opts["wake-config"] = filepath.Join(tempInstallRoot(t), "wake.json")
	runConfigure(t, opts, contract.CodeOK)
	requireConnect(t, testConnect)
}
