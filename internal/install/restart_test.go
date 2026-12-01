package install

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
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
)

func TestInstallRestartPowerShellQuoting(t *testing.T) {
	installRoot := "install’s 'files"
	busRoot := "store‘s 'root"
	want := "& 'install’’s ''files" + string(os.PathSeparator) + "current" +
		string(os.PathSeparator) + "agent-bus.exe' 'controller' 'run' '--root' 'store‘‘s ''root'"
	if got := restartCommand(installRoot, busRoot, true); got != want {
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
	for _, limit := range []int{300, 301} {
		t.Run(strconv.Itoa(limit), func(t *testing.T) {
			bus := applyStore(t, 3)
			parent, err := filepath.EvalSymlinks(t.TempDir())
			maintenanceOK(t, err)
			root := filepath.Join(parent, "install")
			windows := runtime.GOOS == "windows"
			padding := limit - utf8.RuneCountInString(restartCommand(root, bus, windows))
			if padding < 0 {
				t.Fatal("test roots exceed the command length under test")
			}
			root += strings.Repeat("x", padding)
			maintenanceOK(t, platform.CreateOwnerOnlyDir(root))
			command := restartCommand(root, bus, windows)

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
	if command == "" || refusal.Command != command {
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

func TestInstallRestartPOSIXRoundTrip(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is unavailable")
	}
	installRoot := filepath.Join(t.TempDir(), "install’s files")
	busRoot := filepath.Join(t.TempDir(), "store’s 'root")
	executable := filepath.Join(installRoot, "current", "agent-bus")
	maintenanceOK(t, os.MkdirAll(filepath.Dir(executable), 0700))
	maintenanceOK(t, os.WriteFile(executable, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\"\n"), 0700))
	command := restartCommand(installRoot, busRoot, false)
	t.Setenv("PATH", t.TempDir())
	out, err := exec.CommandContext(t.Context(), sh, "-c", command).CombinedOutput()
	want := strings.Join([]string{"controller", "run", "--root", busRoot, ""}, "\n")
	if err != nil || string(out) != want {
		t.Fatalf("sh -c %q = %q, %v, want %q", command, out, err, want)
	}
}
