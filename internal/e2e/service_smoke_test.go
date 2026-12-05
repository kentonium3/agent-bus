package e2e

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

func TestServiceSmoke(t *testing.T) {
	manager := serviceSmokeEnv(t)
	t.Run("register_start_stop", func(t *testing.T) {
		a := newSmokeAllocation(t, manager, "")
		a.control(t, "start", contract.CodeOK)
		a.requireReady(t)
		a.stop(t)
		a.lock(t)()
		a.control(t, "stop", contract.CodeUnchanged)
	})
	switch runtime.GOOS {
	case "linux":
		t.Run("systemd_no_restart_on_2", func(t *testing.T) {
			newSmokeAllocation(t, manager, "").noRestartOnExit2(t)
		})
		t.Run("downtime", func(t *testing.T) {
			newSmokeAllocation(t, manager, "").measureDowntime(t)
		})
	case "windows":
		t.Run("windows_graceful_counters", func(t *testing.T) {
			newSmokeAllocation(t, manager, "").gracefulCounters(t)
		})
		t.Run("windows_action_readback", func(t *testing.T) {
			newSmokeAllocation(t, manager, "’s files").actionReadback(t)
		})
	}
}

func (a *smokeAllocation) requireReady(t *testing.T) {
	t.Helper()
	if _, err := cli.RootReady(t.Context(), a.root); err != nil {
		t.Fatal("controller did not answer authenticated readiness")
	}
}

func (a *smokeAllocation) configureOperator(t *testing.T) {
	t.Helper()
	a.run(t, a.head, contract.CodeOK, "install", "configure",
		"--origin", origin, "--hat", hat, "--machine", "example-operator",
		"--trust-root-file", filepath.Join(a.root, "trust-root.crt"),
		"--operator-bearer-file", filepath.Join(a.root, "operator.bearer"), "--connect", a.listen)
}

func (a *smokeAllocation) noRestartOnExit2(t *testing.T) {
	t.Helper()
	a.control(t, "start", contract.CodeOK)
	a.stop(t)
	unlock := a.lock(t)
	defer unlock()
	a.requireAllocation(t)

	// controller start refuses a held store lock before invoking systemd.
	// Start the existing test unit so the controller itself hits contention.
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	unit := a.unit + ".service"
	cmd := a.command(ctx, "systemctl", "--user", "start", "--no-block", unit)
	if cmd.Run() != nil {
		t.Fatal("could not queue the allocated systemd unit")
	}
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		raw, err := a.command(ctx, "systemctl", "--user", "show",
			"-p", "ActiveState,SubState,NRestarts,ExecMainCode,ExecMainStatus", unit).Output()
		if err != nil {
			t.Fatal("could not query the allocated systemd unit")
		}
		properties := make(map[string]string)
		for line := range strings.SplitSeq(string(raw), "\n") {
			key, value, ok := strings.Cut(line, "=")
			if ok {
				properties[key] = value
			}
		}
		if properties["SubState"] == "auto-restart" || properties["NRestarts"] != "0" {
			t.Fatal("systemd scheduled or performed an automatic restart")
		}
		if properties["ActiveState"] == "failed" {
			if properties["ExecMainCode"] != "1" || properties["ExecMainStatus"] != "2" || properties["SubState"] != "failed" {
				t.Fatal("systemd did not record a terminal exit 2")
			}
			return
		}
		select {
		case <-ctx.Done():
			t.Fatal("systemd did not report a failed unit after exit 2")
		case <-tick.C:
		}
	}
}

func (a *smokeAllocation) gracefulCounters(t *testing.T) {
	t.Helper()
	a.control(t, "start", contract.CodeOK)
	run, err := service.ReadRun(a.root)
	if err != nil || run == nil {
		t.Fatal("could not read the running controller identity")
	}
	a.configureOperator(t)
	const counter = "codes.method_not_allowed"
	if a.counter(t, counter) != 0 {
		t.Fatal("the test counter must start at zero")
	}
	a.countWrongMethod(t)
	if a.counter(t, counter) != 1 {
		t.Fatal("the counted request did not increment the counter once")
	}
	a.requireWindowsServiceLog(t)
	a.stop(t)
	if after, err := service.ReadRun(a.root); err != nil || after != nil {
		t.Fatal("run record survived a graceful stop")
	}
	a.powershell(t, `
try { $process = [Diagnostics.Process]::GetProcessById([int]$env:SMOKE_PID) }
catch [ArgumentException] { exit 0 }
if ($process.WaitForExit(0)) { exit 0 }
exit 1`, "SMOKE_PID="+strconv.Itoa(run.PID))
	a.lock(t)()
	var carry struct{ Counts map[string]uint64 }
	if json.Unmarshal(readRehearsalFile(t, filepath.Join(a.root, installCarryFile)), &carry) != nil || carry.Counts[counter] != 1 {
		t.Fatal("the stopped controller did not carry the pending count")
	}
	a.control(t, "start", contract.CodeOK)
	if a.counter(t, counter) != 1 {
		t.Fatal("restart did not preserve exactly one counted request")
	}
	a.stop(t)
}

func (a *smokeAllocation) requireWindowsServiceLog(t *testing.T) {
	t.Helper()
	name, err := service.UnitName(service.DefaultPrefix, platform.ContractPathFor(a.root, true))
	if err != nil {
		t.Fatal("could not compute the Windows controller log name")
	}
	path := filepath.Join(a.rootDir, "logs", name+".log")
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		// ReadOwnerFile checks the ACL on the same handle used to read and
		// shares delete on Windows, so the check doesn't block rotation.
		if raw, err := platform.ReadOwnerFile(path); err == nil && hasServiceLogStart(string(raw)) {
			bearer := strings.TrimSuffix(string(readRehearsalFile(t, filepath.Join(a.root, "operator.bearer"))), "\n")
			if bearer == "" {
				t.Fatal("service smoke has an empty operator bearer")
			}
			scanServiceLogBearer(t, string(raw), bearer)
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("no owner-only controller log with a local.log-line:1 api start at %s", path)
		case <-tick.C:
		}
	}
}

func hasServiceLogStart(log string) bool {
	for line := range strings.SplitSeq(log, "\n") {
		var entry struct {
			Version   int    `json:"schema_version"`
			Component string `json:"component"`
			Event     string `json:"event"`
		}
		if json.Unmarshal([]byte(line), &entry) == nil && entry.Version == 1 &&
			entry.Component == "api" && entry.Event == "start" {
			return true
		}
	}
	return false
}

func scanServiceLogBearer(t *testing.T, log, bearer string) {
	t.Helper()
	quoted, _ := json.Marshal(bearer)
	raw := []byte(bearer)
	for _, form := range []string{
		bearer, string(quoted[1 : len(quoted)-1]), url.QueryEscape(bearer), url.PathEscape(bearer),
		fmt.Sprintf(`\u%04x%s`, bearer[0], bearer[1:]), fmt.Sprintf("%%%02X%s", bearer[0], bearer[1:]),
		base64.StdEncoding.EncodeToString(raw), base64.RawStdEncoding.EncodeToString(raw),
		base64.URLEncoding.EncodeToString(raw), base64.RawURLEncoding.EncodeToString(raw),
	} {
		if strings.Contains(log, form) {
			t.Fatal("controller log contains a form of the operator bearer")
		}
	}
}

func (a *smokeAllocation) counter(t *testing.T, name string) uint64 {
	t.Helper()
	var status struct{ Counters map[string]uint64 }
	decodeData(t, a.run(t, a.head, contract.CodeOK, "controller", "status"), &status)
	if status.Counters == nil {
		t.Fatal("controller status is missing counters")
	}
	return status.Counters[name]
}

func (a *smokeAllocation) countWrongMethod(t *testing.T) {
	t.Helper()
	trust := x509.NewCertPool()
	if !trust.AppendCertsFromPEM(readRehearsalFile(t, filepath.Join(a.root, "trust-root.crt"))) {
		t.Fatal("could not load the allocated controller's TLS trust root")
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{
		RootCAs: trust, ServerName: serverName, MinVersion: tls.VersionTLS12,
	}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	// Startup and readiness probes use GET. This counter belongs only to our request.
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://"+a.listen+"/v1/health/ready", nil)
	if err != nil {
		t.Fatal("could not construct the counted request")
	}
	response, err := client.Do(req)
	if err != nil {
		t.Fatal("could not drive the counted request")
	}
	_, readErr := io.Copy(io.Discard, io.LimitReader(response.Body, 1<<20))
	response.Body.Close()
	if readErr != nil || response.StatusCode != http.StatusMethodNotAllowed {
		t.Fatal("the counted request did not reach the expected refusal")
	}
}

func (a *smokeAllocation) actionReadback(t *testing.T) {
	t.Helper()
	a.control(t, "start", contract.CodeOK)
	var raw []byte
	// Use the manager adapter to read back and parse the task, retaining
	// the native argument string separately for the execution check.
	manager, err := service.ForOS("windows", func(ctx context.Context, program string, args, env []string) ([]byte, int, error) {
		cmd := a.command(ctx, program, args...)
		cmd.Env = env
		cmd.Stderr = nil // Capture stderr for fixed-category diagnostics only.
		out, err := platform.PowerShellOutput(ctx, cmd)
		raw = out
		if failure, ok := err.(*platform.PowerShellError); ok {
			return nil, failure.ExitCode(), failure
		}
		return out, 0, err
	})
	if err != nil {
		t.Fatal("could not create the Task Scheduler read-back adapter")
	}
	exe, args, err := manager.Registered(t.Context(), a.unit)
	if err != nil || exe != a.currentBinary() || !slices.Equal(args, []string{"controller", "run", "--root", a.root}) {
		t.Fatal("the registered task did not preserve the executable and argv")
	}
	_, line, ok := strings.Cut(strings.TrimRight(string(raw), "\r\n"), "\n")
	if !ok || line == "" {
		t.Fatal("the registered task is missing its argument string")
	}
	a.powershell(t, `
$process = Start-Process -FilePath $env:SMOKE_EXE -ArgumentList ($env:SMOKE_ARGS + ' --help') -NoNewWindow -Wait -PassThru
exit $process.ExitCode`, "SMOKE_EXE="+exe, "SMOKE_ARGS="+line)
	a.stop(t)
}

func (a *smokeAllocation) powershell(t *testing.T, script string, env ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), platform.PowerShellTimeout)
	defer cancel()
	cmd := a.command(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference = 'Stop'; "+script)
	cmd.Env = append(append([]string{}, a.env...), env...)
	if cmd.Run() != nil {
		t.Fatal("PowerShell service check failed")
	}
}

func (a *smokeAllocation) measureDowntime(t *testing.T) {
	t.Helper()
	a.control(t, "start", contract.CodeOK)
	a.configureOperator(t)
	_, digest := a.apply(t, "0.5.0", true, contract.CodeOK)
	j := a.journal(t, digest, contract.CodeOK)
	times := j.requireControllerUpdate(t)
	downtime := times["controller_started"].Sub(times["controller_stopping"])
	switchAndCheck := times["checked"].Sub(times["switching"])
	t.Logf("controller downtime %s (switch and check %s)", downtime, switchAndCheck)
	if downtime > switchAndCheck+10*time.Second {
		t.Fatal("controller downtime exceeded switch and check plus 10 seconds")
	}
	a.requireReady(t)
	a.stop(t)
}

func (j smokeJournal) requireControllerUpdate(t *testing.T) map[string]time.Time {
	t.Helper()
	names := []string{"controller_stopping", "controller_stopped", "switching", "switched", "checked",
		"controller_starting", "controller_started"}
	times := make(map[string]time.Time, len(names))
	var last time.Time
	next := 0
	for _, step := range j.Steps {
		if step.Name != names[next] {
			continue
		}
		if step.At.IsZero() || step.At.Before(last) ||
			step.Name == "controller_started" && step.Code != contract.CodeOK {
			t.Fatal("controller update journal has an invalid step outcome or timestamp")
		}
		times[step.Name], last = step.At, step.At
		next++
		if next == len(names) {
			break
		}
	}
	if next != len(names) || j.Migration != nil {
		t.Fatal("expected an ordered controller stop, switch, check and start with no migration")
	}
	return times
}
