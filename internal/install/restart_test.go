package install

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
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
