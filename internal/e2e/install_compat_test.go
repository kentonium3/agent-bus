package e2e

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestInstallCompat(t *testing.T) {
	serviceSmokeOptIn(t)
	pre6b := os.Getenv("AGENT_BUS_PRE6B_BIN")
	if pre6b == "" || os.Getenv("AGENT_BUS_FORMAT3_BIN") == "" {
		t.Skip("mixed-version rehearsal binaries are missing")
	}
	manager := serviceSmokeEnv(t)
	pre6b, err := filepath.Abs(pre6b)
	if err != nil {
		t.Fatal("could not resolve the pinned pre-6b binary")
	}
	a := newSmokeAllocation(t, manager, "")
	a.control(t, "start", contract.CodeOK)
	a.configureOperator(t)
	_, digest := a.apply(t, "0.5.0", true, contract.CodeOK)
	a.journal(t, digest, contract.CodeOK).requireControllerUpdate(t)
	a.stop(t)

	// The old verifier needs the stopped-store lock. Both old commands
	// scan the on-disk journals before reading the current release.
	for _, verb := range []string{"status", "verify"} {
		var data struct {
			Current struct {
				Version string
			}
		}
		decodeData(t, a.run(t, pre6b, contract.CodeOK, "install", verb, "--install-root", a.rootDir), &data)
		if data.Current.Version != "0.5.0" {
			t.Fatal("the pre-6b reader did not report the applied release")
		}
	}

	reply, digest := a.apply(t, "0.6.0", true, contract.CodeRestartRequired)
	var data struct{ Restart struct{ Command string } }
	decodeData(t, reply, &data)
	j := a.journal(t, digest, contract.CodeRestartRequired)
	retained, decodeErr := platform.FromContractPath(j.Resume.Executable)
	relative, relErr := filepath.Rel(filepath.Join(a.rootDir, "installer"), retained)
	if decodeErr != nil || relErr != nil || !filepath.IsLocal(relative) || filepath.Base(relative) != installBinaryName() {
		t.Fatal("the restart journal does not name an executable in the retained installer directory")
	}
	command := data.Restart.Command
	executable, _, found := strings.Cut(j.Resume.Command, " 'install' 'apply' ")
	if !found || executable == "" || !strings.HasPrefix(command, executable+" 'controller' 'start' ") {
		t.Fatal("restart command does not start the controller with the retained installer")
	}
	shell, args := "sh", []string{"-c", command}
	timeout := 45 * time.Second
	if runtime.GOOS == "windows" {
		shell, args = "powershell", []string{"-NoProfile", "-Command", command}
		timeout = platform.PowerShellTimeout
	}
	a.requireAllocation(t)
	ctx, cancel := context.WithTimeout(t.Context(), timeout)
	defer cancel()
	if a.command(ctx, shell, args...).Run() != nil {
		t.Fatal("the rendered restart command failed in the native shell")
	}
	a.requireReady(t)
	a.stop(t)
}
