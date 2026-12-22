package install

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	serviceTestPrefix = "agent-bus-test-fixture-"
	servicePriorRun   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	serviceNextRun    = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

type controllerFixture struct {
	root, bus, name, exe, config   string
	origin                         string
	state                          service.State
	registered, enabled            bool
	unavailable, leaveRun          bool
	rejectRegistration             bool
	calls                          int
	mutations                      []string
	available, start, active, stop func(context.Context) error
	opts                           map[string]string
	ready                          atomic.Bool
	probes                         atomic.Int32
	releaseStore                   func()
}

func newControllerFixture(t *testing.T, installed bool) *controllerFixture {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("systemd runner fixture")
	}
	f := newControllerServiceFixture(t, installed)
	useControllerRunner(t, f.run)
	return f
}

func newControllerServiceFixture(t *testing.T, installed bool) *controllerFixture {
	t.Helper()
	// A start needs a store at this binary's format and a valid settings file.
	f := &controllerFixture{root: tempInstallRoot(t), bus: applyStore(t, storage.CurrentFormat), config: t.TempDir(), state: service.Absent}
	settingstest.Write(t, f.bus, adminsettings.File{})
	if installed {
		useApplyChild(t, applyFixtureChild)
		opts, _ := rollbackApplyOptions(t, f.root, "", "1.0.0", 3)
		applyFixture(t, opts, contract.CodeOK)
	}
	t.Setenv("AGENT_BUS_TEST_UNIT_PREFIX", serviceTestPrefix)
	maintenanceOK(t, platform.WriteAtomic(filepath.Join(f.root, ".agent-bus-test-allocation"), []byte(serviceTestPrefix), 0600))
	var err error
	f.name, err = service.ResolveUnitName(f.root, f.bus)
	maintenanceOK(t, err)
	f.exe = filepath.Join(f.root, currentPointer, installedBinaryName())
	f.opts = map[string]string{"install-root": f.root, "root": f.bus, "wait-seconds": "1"}
	f.endpoint(t)
	// A running controller holds the store and answers for its format.
	f.live(t, storage.CurrentFormat)
	return f
}

func useControllerRunner(t *testing.T, run service.Runner) {
	t.Helper()
	prior := controllerManager
	controllerManager = func(goos string, _ service.Runner) (service.Manager, error) {
		return service.ForOS(goos, run)
	}
	t.Cleanup(func() { controllerManager = prior })
}

func (f *controllerFixture) endpoint(t *testing.T) {
	t.Helper()
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.probes.Add(1)
		if !f.ready.Load() || r.URL.Path != "/v1/health/ready" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Write(contract.Envelope("health.ready", contract.Result{
			Code: contract.CodeOK, Scope: &contract.Scope{Origin: "https://" + r.Host},
			Data: json.RawMessage(`{"store":"ready","generation":7}`),
		}))
	}))
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	t.Cleanup(server.Close)
	trust := filepath.Join(f.bus, "trust.crt")
	maintenanceOK(t, platform.WriteAtomic(trust, pem.EncodeToMemory(&pem.Block{
		Type: "CERTIFICATE", Bytes: server.Certificate().Raw,
	}), 0600))
	raw, err := marshalEndpoint(endpoint{
		SchemaVersion: 1, Hat: "example", Origin: server.URL, Listen: server.Listener.Addr().String(),
		TrustRoot: trust, Certificate: filepath.Join(f.bus, "server.crt"), PrivateKey: filepath.Join(f.bus, "server.key"),
	})
	maintenanceOK(t, err)
	maintenanceOK(t, platform.WriteAtomic(filepath.Join(f.bus, "endpoint.json"), raw, 0600))
}

func writeServiceRun(bus, id string) error {
	raw, err := json.Marshal(service.RunRecord{SchemaVersion: 1, RunID: id, PID: 42, StartedAt: contract.FormatTime(time.Now())})
	if err != nil {
		return err
	}
	return platform.WriteAtomic(filepath.Join(bus, "controller.run"), raw, 0600)
}

func (f *controllerFixture) holdStore(t *testing.T) {
	t.Helper()
	unlock, err := storage.LockRoot(f.bus)
	maintenanceOK(t, err)
	f.releaseStore = sync.OnceFunc(func() { maintenanceOK(t, unlock()) })
	t.Cleanup(f.releaseStore)
}

func (f *controllerFixture) run(ctx context.Context, _ string, args, _ []string) ([]byte, int, error) {
	f.calls++
	if _, ok := ctx.Deadline(); !ok || len(args) < 2 || args[0] != "--user" {
		return nil, 1, errors.New("unexpected manager invocation")
	}
	action := args[1]
	switch action {
	case "show-environment":
		if f.available != nil {
			if err := f.available(ctx); err != nil {
				return nil, 1, err
			}
		}
		if f.unavailable {
			return nil, 1, nil
		}
		return []byte("XDG_CONFIG_HOME=" + f.config), 0, nil
	case "show":
		if strings.HasPrefix(args[3], "ExecStart,") {
			if !f.registered {
				return nil, 1, nil
			}
			return fmt.Appendf(nil, "ExecStart={ path=%s ; argv[]=%q \"controller\" \"run\" \"--root\" %q ; }\n", f.exe, f.exe, f.bus), 0, nil
		}
		if f.active != nil {
			if err := f.active(ctx); err != nil {
				return nil, 1, err
			}
		}
		if f.state == service.Absent {
			return []byte("LoadState=not-found"), 1, nil
		}
		return fmt.Appendf(nil, "LoadState=loaded\nActiveState=%s\nMainPID=42", f.state), 0, nil
	}
	f.mutations = append(f.mutations, action)
	switch action {
	case "daemon-reload":
		if f.rejectRegistration {
			return nil, 1, nil
		}
		f.registered, f.state = true, service.Inactive
	case "enable":
		f.enabled = true
	case "start":
		f.state = service.Active
		if f.start != nil {
			return nil, 0, f.start(ctx)
		}
	case "disable":
		f.enabled = false
	case "stop":
		if f.stop != nil {
			if err := f.stop(ctx); err != nil {
				return nil, 1, err
			}
		}
		f.state = service.Inactive
		f.ready.Store(false)
		if f.releaseStore != nil {
			f.releaseStore()
		}
		if !f.leaveRun {
			err := os.Remove(filepath.Join(f.bus, "controller.run"))
			if err != nil && !os.IsNotExist(err) {
				return nil, 1, err
			}
		}
	}
	return nil, 0, nil
}

func (f *controllerFixture) startRun(t *testing.T, id string) func(context.Context) error {
	t.Helper()
	return func(context.Context) error {
		f.holdStore(t)
		f.ready.Store(true)
		return writeServiceRun(f.bus, id)
	}
}

func TestControllerWindowsFirstStartPreservesExistingXML(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("requires Windows directory ACLs")
	}
	f := newControllerServiceFixture(t, true)
	units := filepath.Join(f.root, "units")
	file := filepath.Join(units, f.name+".xml")
	const sentinel = "existing task XML bytes"
	maintenanceOK(t, platform.CreateOwnerOnlyDir(units))
	maintenanceOK(t, os.WriteFile(file, []byte(sentinel), 0600))
	useControllerRunner(t, func(_ context.Context, _ string, args, _ []string) ([]byte, int, error) {
		switch script := args[3]; {
		case strings.Contains(script, "$t.Actions"), strings.Contains(script, "$t.State"):
			return nil, 3, nil
		case strings.Contains(script, "Get-ScheduledTask"):
			return nil, 0, nil
		default:
			t.Error("unexpected scheduler command during first-start refusal")
			return nil, 1, nil
		}
	})

	_, err := controllerStart(t.Context(), f.opts, nil)
	assertReleaseRefusal(t, err, contract.CodeControllerUnmanaged)
	raw, err := os.ReadFile(file)
	maintenanceOK(t, err)
	if string(raw) != sentinel {
		t.Fatal("first start changed the existing task XML")
	}
}

func TestControllerWindowsFirstStartAndStop(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("requires Windows directory ACLs")
	}
	f := newControllerServiceFixture(t, true)
	units := filepath.Join(f.root, "units")
	file := filepath.Join(units, f.name+".xml")
	if _, err := os.Stat(units); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("first start requires an install root without a units directory")
	}
	start := f.startRun(t, serviceNextRun)
	useControllerRunner(t, func(ctx context.Context, _ string, args, _ []string) ([]byte, int, error) {
		if len(args) != 4 {
			t.Fatal("unexpected scheduler invocation")
		}
		script := args[3]
		switch {
		case strings.Contains(script, "Register-ScheduledTask"):
			maintenanceOK(t, platform.CheckOwnerOnly(units))
			_, err := os.Stat(file)
			maintenanceOK(t, err)
			f.state = service.Inactive
		case strings.Contains(script, "Start-ScheduledTask"):
			f.state, f.enabled = service.Active, true
			return nil, 0, start(ctx)
		case strings.Contains(script, "Stop-ScheduledTask"):
			f.enabled = false
		case strings.Contains(script, "$t.Actions"):
			if f.state == service.Absent {
				return nil, 3, nil
			}
			return fmt.Appendf(nil, "%s\r\ncontroller run --root \"%s\"\r\n", f.exe, f.bus), 0, nil
		case strings.Contains(script, "$t.State"):
			if f.state == service.Absent {
				return nil, 3, nil
			}
			if f.state == service.Active {
				_, err := os.Stat(filepath.Join(f.bus, "controller.stop"))
				if errors.Is(err, os.ErrNotExist) {
					return []byte("Running"), 0, nil
				}
				maintenanceOK(t, err)
				maintenanceOK(t, os.Remove(filepath.Join(f.bus, "controller.run")))
				f.releaseStore()
				f.state = service.Inactive
			}
			return []byte("Ready"), 0, nil
		case strings.Contains(script, "Get-ScheduledTask"):
		default:
			t.Fatal("unexpected scheduler script")
		}
		return nil, 0, nil
	})

	got, err := controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	data := got.Data.(map[string]any)
	if got.Code != contract.CodeOK || data["registered"] != "new" || !f.enabled {
		t.Fatal("first start did not register and enable the task")
	}
	unit := data["unit"].(map[string]string)
	if unit["file"] != file || unit["exec"] != f.exe {
		t.Fatal("start response did not report native task paths")
	}
	raw, err := os.ReadFile(filepath.Join(units, f.name+".json"))
	maintenanceOK(t, err)
	var record service.Record
	maintenanceOK(t, json.Unmarshal(raw, &record))
	if record.Manager != "task_scheduler" || record.File != file || record.Exec != f.exe {
		t.Fatal("task ownership record did not store native paths")
	}
	got, err = controllerStop(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK || got.Data.(map[string]any)["stop"] != "graceful" || f.enabled {
		t.Fatal("stop did not gracefully shut down and disable the task")
	}
}

func TestControllerStartAndStop(t *testing.T) {
	assertControllerStartAndStop(t, controllerStart, controllerStop)
}

func TestControllerStartAndStopDispatch(t *testing.T) {
	handlers := Handlers()
	start, stop := handlers["controller.start"], handlers["controller.stop"]
	if start == nil || stop == nil {
		t.Fatal("controller start or stop is missing from the handler table")
	}
	assertControllerStartAndStop(t, start, stop)
}

func assertControllerStartAndStop(t *testing.T, start, stop cli.Handler) {
	t.Helper()
	f := newControllerFixture(t, true)
	maintenanceOK(t, writeServiceRun(f.bus, servicePriorRun))
	f.start = f.startRun(t, serviceNextRun)

	got, err := start(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	data := got.Data.(map[string]any)
	rec, err := service.ReadRecord(f.root, f.name)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK || data["registered"] != "new" || data["ready"].(map[string]uint64)["generation"] != 7 ||
		rec == nil || rec.Exec != f.exe || !slices.Equal(f.mutations, []string{"daemon-reload", "enable", "start"}) {
		t.Fatal("new service was not registered and confirmed")
	}
	f.mutations = nil
	got, err = start(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeUnchanged || len(f.mutations) != 0 {
		t.Fatal("matching running service was not confirmed without effects")
	}

	for _, want := range []string{"graceful", "unclean"} {
		if want == "unclean" {
			f.state, f.enabled, f.leaveRun = service.Activating, true, true
			f.holdStore(t)
			maintenanceOK(t, writeServiceRun(f.bus, serviceNextRun))
		}
		f.mutations = nil
		got, err = stop(t.Context(), f.opts, nil)
		maintenanceOK(t, err)
		if got.Code != contract.CodeOK || got.Data.(map[string]any)["stop"] != want ||
			f.enabled || !slices.Equal(f.mutations, []string{"disable", "stop"}) {
			t.Fatalf("service was not disabled and confirmed %s", want)
		}
	}
	f.enabled, f.mutations = true, nil
	got, err = stop(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeUnchanged || f.enabled || !slices.Equal(f.mutations, []string{"disable", "stop"}) {
		t.Fatal("inactive registered service was not disabled")
	}
}

func TestControllerStartRestartsAndRefreshesOnlyOwnedUnit(t *testing.T) {
	f := newControllerFixture(t, true)
	f.start = f.startRun(t, servicePriorRun)
	_, err := controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)

	f.mutations = nil
	expectedExe := f.exe
	f.exe = filepath.Join(f.root, "other", installedBinaryName())
	for _, handler := range []cli.Handler{controllerStart, controllerStop} {
		_, err := handler(t.Context(), f.opts, nil)
		ref := assertReleaseRefusal(t, err, contract.CodeControllerUnmanaged)
		if ref.Data.(map[string]string)["reason"] != "other_install" || len(f.mutations) != 0 {
			t.Fatal("mismatched command caused manager effects")
		}
	}
	f.exe = expectedExe

	f.opts["restart"] = "true"
	f.start = f.startRun(t, serviceNextRun)
	got, err := controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK || got.Data.(map[string]any)["registered"] != "current" ||
		!slices.Equal(f.mutations, []string{"disable", "stop", "enable", "start"}) {
		t.Fatal("explicit restart did not stop and start the current unit")
	}

	delete(f.opts, "restart")
	rec, err := service.ReadRecord(f.root, f.name)
	maintenanceOK(t, err)
	if rec == nil {
		t.Fatal("missing registration record")
	}
	rec.ContentSHA256 = strings.Repeat("f", 64)
	maintenanceOK(t, service.WriteRecord(f.root, *rec))
	f.mutations = nil
	f.start = f.startRun(t, servicePriorRun)
	got, err = controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK || got.Data.(map[string]any)["registered"] != "refreshed" ||
		!slices.Equal(f.mutations, []string{"disable", "stop", "daemon-reload", "enable", "start"}) {
		t.Fatal("refresh did not quiesce the old unit before replacing it")
	}
}

func TestControllerStartRefusalsHaveNoEffects(t *testing.T) {
	for _, tc := range []struct {
		name   string
		code   contract.Code
		reason string
		calls  bool
	}{
		{"invalid wait", contract.CodeUsageInvalid, "", false},
		{"invalid allocation", contract.CodeUsageInvalid, "", false},
		{"empty install", contract.CodeReleaseInvalid, "", false},
		{"open journal", contract.CodeUpdateIncomplete, "", false},
		{"missing endpoint", contract.CodeRootNotFound, "", false},
		{"held store", contract.CodeControllerUnmanaged, "not_ours", false},
		{"foreign command", contract.CodeControllerUnmanaged, "other_install", true},
		{"unknown state", contract.CodeServiceUnverified, "", true},
		{"ready listener", contract.CodeControllerUnmanaged, "listener_in_use", true},
		{"unavailable manager", contract.CodeServiceUnavailable, "no_user_manager", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newControllerFixture(t, tc.name != "empty install")
			switch tc.name {
			case "invalid wait":
				f.opts["wait-seconds"] = "301"
			case "invalid allocation":
				maintenanceOK(t, os.Remove(filepath.Join(f.root, ".agent-bus-test-allocation")))
			case "open journal":
				opts, _ := rollbackApplyOptions(t, f.root, "", "1.1.0", 3)
				useApplyCheckpoint(t, func(point string) error {
					if point == "after approved" {
						return errors.New("fixture interruption")
					}
					return nil
				})
				_, _ = applyRelease(t.Context(), opts, nil)
				journal, err := findOpenJournal(f.root)
				maintenanceOK(t, err)
				if journal == nil {
					t.Fatal("fixture did not open a journal")
				}
			case "missing endpoint":
				maintenanceOK(t, os.Remove(filepath.Join(f.bus, "endpoint.json")))
			case "held store":
				f.holdStore(t)
			case "foreign command":
				f.registered, f.state = true, service.Active
				f.exe = filepath.Join(f.root, "other", installedBinaryName())
			case "unknown state":
				f.state = service.Unknown
			case "ready listener":
				f.ready.Store(true)
			case "unavailable manager":
				f.unavailable = true
			}
			_, err := controllerStart(t.Context(), f.opts, nil)
			refusal := assertReleaseRefusal(t, err, tc.code)
			if data, _ := refusal.Data.(map[string]string); tc.reason != "" && data["reason"] != tc.reason {
				t.Fatal("unexpected refusal reason")
			}
			if (f.calls != 0) != tc.calls || len(f.mutations) != 0 {
				t.Fatal("unexpected manager effects on start refusal")
			}
			if _, err := os.Stat(filepath.Join(f.root, "units")); !os.IsNotExist(err) {
				t.Fatal("start refusal created a unit record directory")
			}
		})
	}
}

func TestControllerStartUnverifiedOmitsUnverifiedUnitFile(t *testing.T) {
	f := newControllerFixture(t, true)
	f.state = service.Unknown
	const marker = "private-config-marker"
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(t.TempDir(), marker))
	var stdout, stderr bytes.Buffer
	exit := cli.MainWithHandlers([]string{"controller", "start", "--install-root", f.root, "--root", f.bus, "--json"},
		nil, &stdout, &stderr, Handlers())
	if strings.Contains(stdout.String(), marker) || strings.Contains(stderr.String(), marker) {
		t.Fatal("controller start disclosed the caller's config marker")
	}
	var reply struct {
		Code contract.Code
		Data struct {
			Unit map[string]string
		}
	}
	maintenanceOK(t, json.Unmarshal(stdout.Bytes(), &reply))
	if exit != contract.ExitCode(contract.CodeServiceUnverified) || reply.Code != contract.CodeServiceUnverified {
		t.Fatal("unknown manager state did not return service_unverified")
	}
	if _, exists := reply.Data.Unit["file"]; exists {
		t.Fatal("controller start reported an unverified unit file")
	}
	validateControllerServiceResponse(t, "start", stdout.Bytes())
}

func TestControllerStartAvailableDeadline(t *testing.T) {
	f := newControllerFixture(t, true)
	f.available = func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	_, err := controllerStart(ctx, f.opts, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeServiceUnverified)
	data := refusal.Data.(map[string]any)
	if data["observed"] != service.Unknown || data["action"] != "start" ||
		ctx.Err() != context.DeadlineExceeded || f.calls != 1 || len(f.mutations) != 0 {
		t.Fatal("availability deadline did not report unknown before further manager calls")
	}
}

func TestControllerStartRejectsStaleRun(t *testing.T) {
	f := newControllerFixture(t, true)
	maintenanceOK(t, writeServiceRun(f.bus, servicePriorRun))
	f.start = f.startRun(t, servicePriorRun)
	ctx, cancel := context.WithTimeout(t.Context(), 700*time.Millisecond)
	defer cancel()
	_, err := controllerStart(ctx, f.opts, nil)
	ref := assertReleaseRefusal(t, err, contract.CodeServiceUnverified)
	if ref.Data.(map[string]any)["observed"] != service.Active || f.probes.Load() != 1 {
		t.Fatal("stale instance was accepted or readiness probed despite the baseline")
	}
}

func TestControllerStopRefusals(t *testing.T) {
	f := newControllerFixture(t, true)
	got, err := controllerStop(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeUnchanged || got.Data.(map[string]any)["unit"] != nil || f.calls != 0 {
		t.Fatal("stop looked up the manager without an ownership record")
	}
	f.holdStore(t)
	_, err = controllerStop(t.Context(), f.opts, nil)
	ref := assertReleaseRefusal(t, err, contract.CodeControllerUnmanaged)
	if ref.Data.(map[string]string)["reason"] != "not_ours" || f.calls != 0 {
		t.Fatal("stop touched the manager with an unmanaged store owner")
	}
	f.releaseStore()
	f.start = f.startRun(t, serviceNextRun)
	_, err = controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	f.mutations = nil
	f.state = service.Unknown
	_, err = controllerStop(t.Context(), f.opts, nil)
	if ref := assertReleaseRefusal(t, err, contract.CodeServiceUnverified); ref.Data.(map[string]any)["observed"] != service.Unknown ||
		len(f.mutations) != 0 {
		t.Fatal("unknown stop state caused effects")
	}
	f.state = service.Active
	f.stop = func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	_, err = controllerStop(ctx, f.opts, nil)
	assertReleaseRefusal(t, err, contract.CodeServiceUnverified)
	if ctx.Err() != context.DeadlineExceeded {
		t.Fatal("stalled manager did not honor the command deadline")
	}
}

func TestControllerStopWindowsForced(t *testing.T) {
	bus := applyStore(t, 3)
	maintenanceOK(t, writeServiceRun(bus, serviceNextRun))
	unlock, err := storage.LockRoot(bus)
	maintenanceOK(t, err)
	release := sync.OnceFunc(func() { maintenanceOK(t, unlock()) })
	t.Cleanup(release)
	stopped := false
	m, err := service.ForOS("windows", func(_ context.Context, _ string, args, _ []string) ([]byte, int, error) {
		script := args[len(args)-1]
		if strings.Contains(script, "Stop-ScheduledTask") {
			raw, err := os.ReadFile(filepath.Join(bus, "controller.stop"))
			if err != nil || !bytes.Contains(raw, []byte(serviceNextRun)) {
				return nil, 1, errors.New("forced stop missing run-bound request")
			}
			stopped = true
			release()
		}
		if stopped {
			return []byte("Disabled"), 0, nil
		}
		return []byte("Running"), 0, nil
	})
	maintenanceOK(t, err)
	got, observed, err := stopUnit(t.Context(), m, "fixture", bus, time.Now().Add(5*time.Second))
	maintenanceOK(t, err)
	if !stopped || got != "forced" || observed.State != service.Inactive {
		t.Fatal("forced stop was not confirmed and reported")
	}
}

func assertServiceBusy(t *testing.T, verb string, f *controllerFixture) {
	t.Helper()
	var out bytes.Buffer
	exit := cli.MainWithHandlers([]string{"controller", verb, "--install-root", f.root, "--root", f.bus, "--json"},
		nil, &out, io.Discard, Handlers())
	var reply struct {
		Code       contract.Code
		RetryAfter int `json:"retry_after_seconds"`
	}
	maintenanceOK(t, json.Unmarshal(out.Bytes(), &reply))
	if exit != contract.ExitCode(contract.CodeBusy) || reply.Code != contract.CodeBusy || reply.RetryAfter != 1 {
		t.Fatal("controller lock contention did not return busy with retry metadata")
	}
	validateControllerServiceResponse(t, verb, out.Bytes())
}

func validateControllerServiceResponse(t *testing.T, verb string, raw []byte) {
	t.Helper()
	pkg, findings := load.Load("../../docs/design/slice-6-contracts")
	if len(findings) != 0 {
		t.Fatal("could not load service response schemas")
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli.controller." + verb + ".response:1")
	maintenanceOK(t, err)
	doc, err := match.Decode(raw)
	maintenanceOK(t, err)
	maintenanceOK(t, schema.Validate(doc))
}

func TestControllerStartSerializesApplyAndStop(t *testing.T) {
	f := newControllerFixture(t, true)
	update, _ := rollbackApplyOptions(t, f.root, "", "1.1.0", 3)
	startPause, startEntered := make(chan struct{}), make(chan struct{})
	readyPause, readyEntered := make(chan struct{}), make(chan struct{})
	unpauseStart := sync.OnceFunc(func() { close(startPause) })
	unpauseReady := sync.OnceFunc(func() { close(readyPause) })
	var workers sync.WaitGroup
	defer workers.Wait()
	defer unpauseReady()
	defer unpauseStart()
	launch := f.startRun(t, serviceNextRun)
	f.start = func(ctx context.Context) error {
		close(startEntered)
		select {
		case <-startPause:
			return launch(ctx)
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	f.active = func(ctx context.Context) error {
		if f.state == service.Active {
			close(readyEntered)
			f.active = nil
			select {
			case <-readyPause:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	}
	var got contract.Result
	var startErr error
	workers.Go(func() { got, startErr = controllerStart(t.Context(), f.opts, nil) })
	select {
	case <-startEntered:
	case <-time.After(5 * time.Second):
		t.Fatal("start did not reach the manager launch")
	}
	before, err := os.ReadDir(filepath.Join(f.root, journalDir))
	maintenanceOK(t, err)
	_, err = applyRelease(t.Context(), update, nil)
	if ref := assertReleaseRefusal(t, err, contract.CodeBusy); ref.RetryAfter != 1 {
		t.Fatal("concurrent apply omitted retry metadata")
	}
	open, err := findOpenJournal(f.root)
	maintenanceOK(t, err)
	after, err := os.ReadDir(filepath.Join(f.root, journalDir))
	maintenanceOK(t, err)
	if open != nil || len(before) != len(after) {
		t.Fatal("contending apply opened a journal")
	}
	unpauseStart()
	select {
	case <-readyEntered:
	case <-time.After(5 * time.Second):
		t.Fatal("start did not reach its readiness wait")
	}
	assertServiceBusy(t, "stop", f)
	unpauseReady()
	workers.Wait()
	maintenanceOK(t, startErr)
	if got.Code != contract.CodeOK || !f.enabled {
		t.Fatal("paused start did not finish enabled and ready")
	}
	got, err = controllerStop(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK || f.enabled || f.state != service.Inactive {
		t.Fatal("retrying stop did not quiesce the service")
	}
}

func TestControllerStartRefusesWhileApplyOwnsLock(t *testing.T) {
	f := newControllerFixture(t, true)
	update, _ := rollbackApplyOptions(t, f.root, "", "1.1.0", 3)
	pause, entered := make(chan struct{}), make(chan struct{})
	unpause := sync.OnceFunc(func() { close(pause) })
	var workers sync.WaitGroup
	defer workers.Wait()
	defer unpause()
	useApplyCheckpoint(t, func(point string) error {
		if point == "before retain installer" {
			close(entered)
			<-pause
		}
		return nil
	})
	var got contract.Result
	var applyErr error
	workers.Go(func() { got, applyErr = applyRelease(t.Context(), update, nil) })
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("apply did not acquire the install lock")
	}
	assertServiceBusy(t, "start", f)
	if f.calls != 0 {
		t.Fatal("start contacted the manager during apply")
	}
	unpause()
	workers.Wait()
	maintenanceOK(t, applyErr)
	if got.Code != contract.CodeOK {
		t.Fatal("apply did not finish after start refused")
	}
}

// Risk: a restart stops a working controller and the new one then refuses its
// settings file, leaving the bus down (FR-003, SC-005; quickstart step 3).
// Start validates before any service action: a restart and a changed service
// definition both leave the running controller untouched, and each refusal
// carries the exact repair command. A store that needs the migration is
// refused first.
func TestControllerStartValidatesSettingsBeforeItStops(t *testing.T) {
	f := newControllerFixture(t, true)
	f.start = f.startRun(t, servicePriorRun)
	_, err := controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	valid := snapshot(t, adminsettings.Path(f.bus)).data
	rec, err := service.ReadRecord(f.root, f.name)
	maintenanceOK(t, err)
	changed := *rec
	changed.ContentSHA256 = strings.Repeat("f", 64)

	refused := func(code contract.Code, command string) *contract.Refusal {
		t.Helper()
		for _, path := range []string{"restart", "changed definition"} {
			delete(f.opts, "restart")
			maintenanceOK(t, service.WriteRecord(f.root, *rec))
			if path == "restart" {
				f.opts["restart"] = "true"
			} else {
				maintenanceOK(t, service.WriteRecord(f.root, changed))
			}
			f.mutations, f.calls = nil, 0
			_, err := controllerStart(t.Context(), f.opts, nil)
			refusal := assertReleaseRefusal(t, err, code)
			if refusal.Command != command || contract.ExitCode(code) != 2 {
				t.Fatalf("%s: command %q, want %q", path, refusal.Command, command)
			}
			if len(f.mutations) != 0 || f.state != service.Active {
				t.Fatalf("%s: a refused start changed the service: %v", path, f.mutations)
			}
			validateControllerServiceResponse(t, "start", contract.RefusalEnvelope("controller.start", refusal))
			if path == "changed definition" {
				return refusal
			}
		}
		return nil
	}

	maintenanceOK(t, adminsettings.Replace(f.bus, []byte(`{"schema_version":1,"hat":"example","defaults":{"session_lease_seconds":0}}`)))
	refusal := refused(contract.CodeAdminSettingsInvalid, "agent-bus controller settings check --root "+f.bus)
	if failures := refusal.Data.(map[string]any)["failures"].([]adminsettings.Failure); len(failures) != 1 || failures[0].Pointer != "/defaults/session_lease_seconds" {
		t.Errorf("failures = %+v", failures)
	}

	if runtime.GOOS != "windows" {
		maintenanceOK(t, adminsettings.Replace(f.bus, valid))
		maintenanceOK(t, os.Chmod(adminsettings.Path(f.bus), 0644))
		refused(contract.CodeAdminSettingsInvalid, "chmod 600 "+adminsettings.Path(f.bus))
	}

	maintenanceOK(t, os.Remove(adminsettings.Path(f.bus)))
	refused(contract.CodeAdminSettingsMissing, "agent-bus controller settings init --root "+f.bus)

	// With the file back the same restart goes through.
	maintenanceOK(t, adminsettings.Replace(f.bus, valid))
	maintenanceOK(t, service.WriteRecord(f.root, *rec))
	f.opts["restart"] = "true"
	f.mutations = nil
	f.start = f.startRun(t, serviceNextRun)
	got, err := controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeOK || !slices.Equal(f.mutations, []string{"disable", "stop", "enable", "start"}) {
		t.Fatalf("restart on a valid file = %s, %v", got.Code, f.mutations)
	}
}

// Risk: start registers a service over a store that still needs the
// migration, and the refusal reaches only the service log. The store's format
// is checked before the settings file, so the refusal is not a missing file.
func TestControllerStartRefusesAStoreThatNeedsTheMigration(t *testing.T) {
	f := newControllerFixture(t, true)
	maintenanceOK(t, os.Remove(adminsettings.Path(f.bus)))
	editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) { meta.FormatVersion = 2 })
	_, err := controllerStart(t.Context(), f.opts, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeMigrationRequired)
	if refusal.Command != "agent-bus controller migrate --root "+f.bus || !reflect.DeepEqual(refusal.Data, map[string]any{"from_version": 2}) ||
		len(f.mutations) != 0 {
		t.Fatalf("start over an old store = %+v, changed %v", refusal, f.mutations)
	}
	validateControllerServiceResponse(t, "start", contract.RefusalEnvelope("controller.start", refusal))
}

// live makes the fixture's running controller answer the format probe with
// the given store format; format 0 makes the probe fail. No client profile
// and no credential is read.
func (f *controllerFixture) live(t *testing.T, format int) {
	t.Helper()
	useRootStatus(t, f.bus, format)
}

func useRootStatus(t *testing.T, bus string, format int) {
	t.Helper()
	prior := probeRootStatus
	probeRootStatus = func(ctx context.Context, root string) (int, string, string, error) {
		if root != bus {
			return prior(ctx, root)
		}
		if format == 0 {
			return 0, "", "", contract.Refuse(contract.CodeCredentialMissing)
		}
		return format, "example", "", nil
	}
	t.Cleanup(func() { probeRootStatus = prior })
}

// Risk: a restart stops a running controller whose store this binary cannot
// open, and the replacement then refuses to start: the bus is down until the
// admin migrates. The store is held, so its format is asked of the running
// controller before anything is stopped. An older format is refused with the
// migrate command, and a format that cannot be established is refused busy;
// either way the controller keeps running.
func TestControllerRestartEstablishesTheRunningStoreFormat(t *testing.T) {
	f := newControllerFixture(t, true)
	f.start = f.startRun(t, servicePriorRun)
	_, err := controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	f.opts["restart"] = "true"

	f.mutations = nil
	f.live(t, storage.CurrentFormat-1)
	_, err = controllerStart(t.Context(), f.opts, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeMigrationRequired)
	if refusal.Command != "agent-bus controller migrate --root "+f.bus || len(f.mutations) != 0 || f.state != service.Active {
		t.Fatalf("restart over an old running store: command %q, mutations %v", refusal.Command, f.mutations)
	}
	validateControllerServiceResponse(t, "start", contract.RefusalEnvelope("controller.start", refusal))

	// No answer: busy, with the way out. A stop frees the store, and the
	// start that follows reads the format from the file.
	f.live(t, 0)
	envelopeCommand := func(refusal *contract.Refusal) string {
		t.Helper()
		raw := contract.RefusalEnvelope("controller.start", refusal)
		validateControllerServiceResponse(t, "start", raw)
		var envelope struct {
			NextStep struct{ Command *string } `json:"next_step"`
		}
		maintenanceOK(t, json.Unmarshal(raw, &envelope))
		return *cmp.Or(envelope.NextStep.Command, new(string))
	}
	_, err = controllerStart(t.Context(), f.opts, nil)
	refusal = assertReleaseRefusal(t, err, contract.CodeBusy)
	if len(f.mutations) != 0 || f.state != service.Active {
		t.Fatalf("restart with no answer about the format stopped the controller: %v", f.mutations)
	}
	// The command names the root and the install root as given.
	if want := formatUnknown(f.bus, f.opts["install-root"], "controller", "start"); !reflect.DeepEqual(refusal, want) {
		t.Fatalf("busy = %+v, want %+v", refusal, want)
	}
	envelopeCommand(refusal)

	// The exact line, at roots short enough for next_step.command.
	for _, tc := range []struct{ root, install, want string }{
		{"/srv/bus", "", "agent-bus controller stop --root /srv/bus && agent-bus controller start --root /srv/bus"},
		{"/srv/my bus", "/opt/agent bus", "agent-bus controller stop --root '/srv/my bus' --install-root '/opt/agent bus' && " +
			"agent-bus controller start --root '/srv/my bus' --install-root '/opt/agent bus'"},
	} {
		refusal := formatUnknown(tc.root, tc.install, "controller", "start")
		if refusal.Code != contract.CodeBusy || refusal.Command != tc.want || envelopeCommand(refusal) != tc.want {
			t.Errorf("way out for %q = %q, want %q", tc.root, refusal.Command, tc.want)
		}
	}
	// A line too long for next_step.command is left out.
	if long := formatUnknown(filepath.Join("/srv", strings.Repeat("a", 150)), "", "controller", "start"); long.Command != "" || envelopeCommand(long) != "" {
		t.Errorf("long command = %q", long.Command)
	}
}

// Risk: an admin's unfinished edit makes a plain start of a healthy
// controller fail, though that start changes nothing (slice 6 promises
// unchanged). The file is validated only when the call would start, stop or
// replace the controller.
func TestControllerStartOfARunningUnchangedUnitIgnoresTheFileOnDisk(t *testing.T) {
	f := newControllerFixture(t, true)
	f.live(t, 0)
	f.start = f.startRun(t, servicePriorRun)
	_, err := controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	maintenanceOK(t, adminsettings.Replace(f.bus, []byte(`{"schema_version":1,"hat":"example","defaults":{"session_lease_seconds":0}}`)))
	f.mutations = nil
	got, err := controllerStart(t.Context(), f.opts, nil)
	maintenanceOK(t, err)
	if got.Code != contract.CodeUnchanged || len(f.mutations) != 0 {
		t.Fatalf("plain start of a running, unchanged unit = %s, %v", got.Code, f.mutations)
	}
}

// Risk: the repair command a refusal prints is itself refused. Start accepts
// a symlink as --root, and the settings commands refuse one, so the command
// names the resolved root when the given spelling is a link.
func TestControllerStartRepairCommandNamesARootTheCommandAccepts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink fixture")
	}
	f := newControllerFixture(t, true)
	maintenanceOK(t, os.Remove(adminsettings.Path(f.bus)))
	alias := filepath.Join(filepath.Dir(f.bus), "alias")
	maintenanceOK(t, os.Symlink(f.bus, alias))
	f.opts["root"] = alias
	_, err := controllerStart(t.Context(), f.opts, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeAdminSettingsMissing)
	if refusal.Command != "agent-bus controller settings init --root "+f.bus {
		t.Fatalf("command = %q, want the resolved root", refusal.Command)
	}
	if result, err := settingsInit(t.Context(), map[string]string{"root": f.bus}, nil); err != nil || result.Code != contract.CodeOK {
		t.Fatalf("the printed command failed: %v", err)
	}
	if _, err := settingsInit(t.Context(), map[string]string{"root": alias}, nil); err == nil {
		t.Fatal("the alias is accepted by settings init: the test premise is gone")
	}
}

// realProbe undoes the fixture's stand-in for the format probe, so the
// product's own probe runs against the fixture's status server. The client
// profile directories are scratch ones: no real credential is ever read.
func (f *controllerFixture) realProbe(t *testing.T) {
	t.Helper()
	prior := probeRootStatus
	probeRootStatus = cli.ProbeRootStatus
	t.Cleanup(func() { probeRootStatus = prior })
}

// Risk: a restart, the path every rollout takes, refuses a healthy
// controller because the admin's default client profile is not this bus's
// operator, or stops one it could not ask. The store's format is asked with
// the root's own credential when no matching profile answers. A controller
// that answers restarts with exactly a stop and a start; one that does not
// answer, or answers with an older format, is never stopped.
func TestControllerRestartProbesWithTheRootsOwnCredential(t *testing.T) {
	const rootOperator = "fixture-root-operator"
	for _, tc := range []struct {
		name    string
		profile func(t *testing.T)
		format  int
		answer  string // The credential the fixture controller accepts.
		extra   string // More members of the status reply's data.
		code    contract.Code
		probed  int32
	}{
		{"no default profile", func(*testing.T) {}, storage.CurrentFormat, rootOperator, "", contract.CodeOK, 1},
		{"default profile of another bus", otherBusProfile, storage.CurrentFormat, rootOperator, "", contract.CodeOK, 1},
		{"older format", func(*testing.T) {}, storage.CurrentFormat - 1, rootOperator, "", contract.CodeMigrationRequired, 1},
		{"older format beside a member that differs in case", func(*testing.T) {}, storage.CurrentFormat - 1, rootOperator,
			fmt.Sprintf(`,"Store":{"format":%d}`, storage.CurrentFormat), contract.CodeMigrationRequired, 1},
		{"no answer", func(*testing.T) {}, storage.CurrentFormat, "fixture-other-operator", "", contract.CodeBusy, 0},
		{"no answer, profile of another bus", otherBusProfile, storage.CurrentFormat, "fixture-other-operator", "", contract.CodeBusy, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			tc.profile(t)
			f := newControllerFixture(t, true)
			f.start = f.startRun(t, servicePriorRun)
			_, err := controllerStart(t.Context(), f.opts, nil)
			maintenanceOK(t, err)

			// The running controller: it holds the store and answers status
			// for one credential. The root's file holds the fixture's.
			probed := statusServer(t, f, tc.answer, tc.format, tc.extra)
			maintenanceOK(t, platform.WriteAtomic(filepath.Join(f.bus, operatorBearer), []byte(rootOperator+"\n"), 0600))
			f.realProbe(t)
			f.opts["restart"] = "true"
			f.start = f.startRun(t, serviceNextRun)
			f.mutations = nil
			got, err := controllerStart(t.Context(), f.opts, nil)
			if probed.Load() != tc.probed {
				t.Errorf("authenticated status calls = %d, want %d", probed.Load(), tc.probed)
			}
			if tc.code == contract.CodeOK {
				maintenanceOK(t, err)
				if got.Code != contract.CodeOK || !slices.Equal(f.mutations, []string{"disable", "stop", "enable", "start"}) || f.state != service.Active {
					t.Fatalf("restart = %s, %v", got.Code, f.mutations)
				}
				return
			}
			refusal := assertReleaseRefusal(t, err, tc.code)
			if len(f.mutations) != 0 || f.state != service.Active || !f.ready.Load() {
				t.Fatalf("a refused restart changed the service: %v, state %s", f.mutations, f.state)
			}
			run, err := service.ReadRun(f.bus)
			maintenanceOK(t, err)
			if run == nil || run.RunID != servicePriorRun {
				t.Fatalf("the running controller was replaced: %+v", run)
			}
			validateControllerServiceResponse(t, "start", contract.RefusalEnvelope("controller.start", refusal))
		})
	}
}

// otherBusProfile gives the caller a default client profile for another bus.
func otherBusProfile(t *testing.T) {
	t.Helper()
	opts, _ := installOptions(t)
	opts["provider-program"], opts["connect"] = filepath.Join(t.TempDir(), "absent"), "localhost:8080"
	runConfigure(t, opts, contract.CodeOK)
}
