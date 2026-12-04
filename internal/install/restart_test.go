package install

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

func TestInstallRestartPowerShellQuoting(t *testing.T) {
	installRoot := "install’s 'files"
	busRoot := "store‘s 'root"
	executable := "installer’s 'binary"
	want := "& 'installer’’s ''binary' 'controller' 'start' '--root' 'store‘‘s ''root' '--install-root' 'install’’s ''files'"
	if got := controllerStartCommand(executable, installRoot, busRoot, true); got != want {
		t.Fatalf("PowerShell restart = %q, want %q", got, want)
	}
}

func TestInstallRestartResult(t *testing.T) {
	if code, err := restartResult("install-root", ""); code != contract.CodeOK || err != nil {
		t.Fatalf("binary-only restart result = %s, %v", code, err)
	}
	command := restartCommand("install-root", "example-root", runtime.GOOS == "windows")
	code, err := restartResult("install-root", "example-root")
	refusal := assertReleaseRefusal(t, err, contract.CodeRestartRequired)
	want := map[string]any{"restart": map[string]string{"command": command}}
	if code != contract.CodeRestartRequired || !reflect.DeepEqual(refusal.Data, want) ||
		refusal.Command != command {
		t.Fatalf("scoped restart result = %s, %+v", code, refusal)
	}
}

func TestInstallRestartEnvelopeCommandBoundary(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-6-contracts")
	if len(findings) != 0 {
		t.Fatalf("loading contract schemas: %v", findings)
	}
	compiler := load.NewCompiler(pkg)
	tempBase := "/tmp"
	if runtime.GOOS == "windows" {
		tempBase = ""
	}
	for _, limit := range []int{300, 301} {
		t.Run(strconv.Itoa(limit), func(t *testing.T) {
			parent, err := os.MkdirTemp(tempBase, "ab-")
			maintenanceOK(t, err)
			t.Cleanup(func() { maintenanceOK(t, os.RemoveAll(parent)) })
			physical, err := filepath.EvalSymlinks(parent)
			maintenanceOK(t, err)
			root, bus := filepath.Join(physical, "install"), filepath.Join(physical, "store")
			windows := runtime.GOOS == "windows"
			executable, err := os.Executable()
			maintenanceOK(t, err)
			file, err := os.Open(executable)
			maintenanceOK(t, err)
			digest, err := maintenanceFileHash(file)
			maintenanceOK(t, err)
			maintenanceOK(t, file.Close())
			retained := filepath.Join(root, "installer", digest[:12], installedBinaryName())
			padding := limit - utf8.RuneCountInString(controllerStartCommand(retained, root, bus, windows))
			if padding < 0 {
				t.Fatal("test roots exceed the command length under test")
			}
			root += strings.Repeat("x", padding/2)
			bus += strings.Repeat("x", padding%2)
			createApplyStore(t, bus, 3)
			maintenanceOK(t, platform.CreateOwnerOnlyDir(root))
			retained, err = retainInstaller(root)
			maintenanceOK(t, err)
			command := restartCommand(root, bus, windows)
			if utf8.RuneCountInString(command) != limit || command != controllerStartCommand(retained, root, bus, windows) {
				t.Fatal("unexpected retained restart command")
			}

			check := func(args []string) {
				t.Run(args[1], func(t *testing.T) {
					var out bytes.Buffer
					exit := cli.MainWithHandlers(append(args, "--json"), nil, &out, &out, Handlers())
					var reply struct {
						Code     contract.Code
						Data     struct{ Restart struct{ Command string } }
						NextStep *struct{ Command *string } `json:"next_step"`
					}
					maintenanceOK(t, json.Unmarshal(out.Bytes(), &reply))
					if exit != 0 || reply.Code != contract.CodeRestartRequired {
						t.Fatalf("exit = %d, code = %s", exit, reply.Code)
					}
					schema, err := compiler.Compile("urn:agent-bus:contract:cli.install." + args[1] + ".response:1")
					maintenanceOK(t, err)
					doc, err := match.Decode(out.Bytes())
					maintenanceOK(t, err)
					if err := schema.Validate(doc); err != nil {
						t.Errorf("invalid restart envelope: %v", err)
					}
					if reply.Data.Restart.Command != command {
						t.Error("data.restart.command differs from the full restart command")
					}
					if reply.NextStep == nil {
						t.Fatal("missing next_step")
					}
					if cmd := reply.NextStep.Command; (limit == 300 && (cmd == nil || *cmd != command)) ||
						(limit == 301 && cmd != nil) {
						t.Errorf("unexpected next_step.command at %d characters", limit)
					}
				})
			}

			useApplyChild(t, applyFixtureChild)
			old, _ := rollbackApplyOptions(t, root, bus, "1.0.0", 3)
			applyFixture(t, old, contract.CodeRestartRequired)
			update, _ := rollbackApplyOptions(t, root, bus, "1.1.0", 3)
			args, err := applyArgs(root, update)
			maintenanceOK(t, err)
			check(args)

			_, err = rollbackRelease(t.Context(), map[string]string{"install-root": root}, nil)
			approval := assertReleaseRefusal(t, err, contract.CodeApprovalRequired)
			data, err := json.Marshal(approval.Data)
			maintenanceOK(t, err)
			var proposal struct{ Choices []rollbackChoice }
			maintenanceOK(t, json.Unmarshal(data, &proposal))
			if len(proposal.Choices) != 1 {
				t.Fatalf("rollback approval has %d choices", len(proposal.Choices))
			}
			check(rollbackArgs(root, proposal.Choices[0].Digest))
		})
	}
}

func TestInstallRestartTextMatchesApply(t *testing.T) {
	options, _ := approvedApply(t, applyStore(t, 3))
	useApplyChild(t, applyFixtureChild)
	_, err := applyRelease(t.Context(), options, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeRestartRequired)
	command := refusal.Data.(map[string]any)["restart"].(map[string]string)["command"]
	if command == "" || refusal.Command != nextStepCommand(command) {
		t.Fatalf("inconsistent apply restart command: %q, %q", command, refusal.Command)
	}
	for _, action := range []string{"status", "verify"} {
		args := []string{"install", action, "--install-root", options["install-root"]}
		var out bytes.Buffer
		if exit := cli.MainWithHandlers(args, nil, &out, &out, Handlers()); exit != 0 {
			t.Fatalf("%s exit = %d, output = %s", action, exit, &out)
		}
		if !strings.HasSuffix(out.String(), "\n"+command+"\n") {
			t.Fatalf("%s output does not end with apply's restart command %q: %s", action, command, &out)
		}
		out.Reset()
		if exit := cli.MainWithHandlers(append(args, "--json"), nil, &out, &out, Handlers()); exit != 0 ||
			bytes.Contains(out.Bytes(), []byte(`"restart"`)) || !bytes.Contains(out.Bytes(), []byte(`"next_step":null`)) {
			t.Fatalf("%s JSON changed: exit = %d, output = %s", action, exit, &out)
		}
	}
}

func TestInstallRestartUsesRetainedInstaller(t *testing.T) {
	root, bus := tempInstallRoot(t), tempInstallRoot(t)
	windows := runtime.GOOS == "windows"
	exe, err := os.Executable()
	maintenanceOK(t, err)
	exe, err = filepath.EvalSymlinks(exe)
	maintenanceOK(t, err)
	if got := restartCommand(root, bus, windows); got != controllerStartCommand(exe, root, bus, windows) {
		t.Fatal("restart did not fall back to the resolved running executable")
	}
	if _, err := os.Stat(filepath.Join(root, "installer")); !os.IsNotExist(err) {
		t.Fatal("read-only restart lookup created an installer directory")
	}
	retained, err := retainInstaller(root)
	maintenanceOK(t, err)
	want := controllerStartCommand(retained, root, bus, windows)
	if got := restartCommand(root, bus, windows); got != want {
		t.Fatal("restart did not use the retained installer")
	}
	rec := service.Record{Unit: "fixture", InstallRoot: platform.ToContractPath(root), BusRoot: platform.ToContractPath(bus)}
	entry := unitRestartEntry(rec, windows)
	if entry["unit"] != rec.Unit || entry["bus_root"] != rec.BusRoot || entry["command"] != want+" --restart" {
		t.Fatal("unexpected restart entry")
	}
}

func unitRestartEntry(rec service.Record, windows bool) map[string]string {
	root, _ := platform.FromContractPath(rec.InstallRoot)
	bus, _ := platform.FromContractPath(rec.BusRoot)
	return map[string]string{
		"unit": rec.Unit, "bus_root": rec.BusRoot, "command": restartCommand(root, bus, windows) + " --restart",
	}
}
