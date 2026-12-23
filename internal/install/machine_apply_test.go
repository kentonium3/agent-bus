package install

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func machineFixtures(t *testing.T, manager string) (string, *updateManager, []*controllerFixture) {
	t.Helper()
	root := tempInstallRoot(t)
	m := fakeUpdateManager(t, manager)
	useApplyChild(t, applyFixtureChild)
	t.Setenv("AGENT_BUS_TEST_UNIT_PREFIX", serviceTestPrefix)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	maintenanceOK(t, platform.WriteAtomic(filepath.Join(root, ".agent-bus-test-allocation"), []byte(serviceTestPrefix), 0600))
	buses := []string{applyStore(t, storage.CurrentFormat), applyStore(t, storage.CurrentFormat)}
	slices.SortFunc(buses, func(a, b string) int {
		return strings.Compare(platform.ToContractPath(a), platform.ToContractPath(b))
	})
	fixtures := make([]*controllerFixture, 0, len(buses))
	for _, bus := range buses {
		settingstest.Write(t, bus, adminsettings.File{})
		f := &controllerFixture{root: root, bus: bus}
		f.name = recordUpdateUnit(t, m, root, bus, service.Active)
		maintenanceOK(t, writeServiceRun(bus, servicePriorRun))
		fixtures = append(fixtures, f)
	}
	m.stopFor = func(name string) error {
		for _, f := range fixtures {
			if f.name == name {
				f.releaseStore()
				f.ready.Store(false)
				return os.Remove(filepath.Join(f.bus, "controller.run"))
			}
		}
		t.Error("unexpected unit stop")
		return os.ErrInvalid
	}
	m.startFor = func(name string) error {
		for _, f := range fixtures {
			if f.name == name {
				return f.startRun(t, serviceNextRun)(t.Context())
			}
		}
		t.Error("unexpected unit start")
		return os.ErrInvalid
	}
	return root, m, fixtures
}

func machineStatusFixture(t *testing.T, f *controllerFixture, credential string) *atomic.Int32 {
	t.Helper()
	authenticated := statusServer(t, f, credential, storage.CurrentFormat, "")
	editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) { meta.BusOrigin = f.origin })
	f.holdStore(t)
	f.ready.Store(true)
	return authenticated
}

// statusServer makes the fixture's endpoint a controller that answers the
// readiness probe and, for the root's own fixture credential alone, the
// status call with the given store format; extra follows the last member of
// that reply's data. It writes that credential to the root as configure does.
func statusServer(t *testing.T, f *controllerFixture, credential string, format int, extra string) *atomic.Int32 {
	t.Helper()
	var authenticated atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scope := &contract.Scope{Origin: "https://" + r.Host}
		switch r.URL.Path {
		case "/v1/health/ready":
			if f.ready.Load() {
				_, _ = w.Write(contract.Envelope("health.ready", contract.Result{
					Code: contract.CodeOK, Scope: scope, Data: json.RawMessage(`{"store":"ready","generation":7}`),
				}))
				return
			}
		case "/v1/controller/status":
			if r.Header.Get("Authorization") == "Bearer "+credential {
				authenticated.Add(1)
				_, _ = w.Write(contract.Envelope("controller.status", contract.Result{
					Code: contract.CodeOK, Scope: scope, Data: json.RawMessage(fmt.Sprintf(`{
						"server":{"version":"1.0.0","started_at":"2026-01-01T00:00:00.000Z","ready":true},
						"store":{"format":%d,"binary_format":%d,"generation":7,"file_bytes":1,"last_reopen_ms":0},
						"migrations":[],"sessions":{"idle":0,"working":0,"away":0,"gone":0,"left":0,"retired":0},
						"components":[],"counters":{},"families":[],"retention":[],"stalled_pending":[]%s
					}`, format, format, extra)),
				}))
				return
			}
		}
		w.WriteHeader(http.StatusUnauthorized)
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
	maintenanceOK(t, platform.WriteAtomic(filepath.Join(f.bus, operatorBearer), []byte(credential+"\n"), 0600))
	f.origin = server.URL
	return &authenticated
}

func machineOfflineRegistration(t *testing.T, root, bus string) {
	t.Helper()
	name, err := service.ResolveUnitName(root, bus)
	maintenanceOK(t, err)
	maintenanceOK(t, service.WriteRecord(root, service.Record{
		SchemaVersion: 1, Unit: name, Manager: service.NoManager, BusRoot: platform.ToContractPath(bus),
		InstallRoot: platform.ToContractPath(root), Exec: filepath.Join(root, currentPointer, installedBinaryName()),
		RegisteredAt: "2026-01-01T00:00:00.000Z",
	}))
}

func assertMachineNoJournal(t *testing.T, root string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(root, journalDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("preflight created a journal directory")
	}
}

func TestMachineApplyReplayAndCredentialIsolation(t *testing.T) {
	root, m, fixtures := machineFixtures(t, "systemd")
	credentials := []string{"test-suite-one-operator", "test-suite-two-operator"}
	first := machineStatusFixture(t, fixtures[0], credentials[0])
	second := machineStatusFixture(t, fixtures[1], credentials[1])
	inactive := applyStore(t, storage.CurrentFormat)
	recordUpdateUnit(t, m, root, inactive, service.Inactive)
	machineOfflineRegistration(t, root, applyStore(t, storage.CurrentFormat))
	var stores [][]byte
	for _, f := range fixtures {
		raw, err := os.ReadFile(filepath.Join(f.bus, maintenanceDB))
		maintenanceOK(t, err)
		stores = append(stores, raw)
	}
	opts, plan := rollbackApplyOptions(t, root, "", "1.1.0", storage.CurrentFormat)
	var stdout, stderr bytes.Buffer
	checkSecretFree := func(surface string, raw []byte) {
		t.Helper()
		for _, credential := range credentials {
			if bytes.Contains(raw, []byte(credential)) {
				t.Fatalf("credential exposed in %s", surface)
			}
		}
	}
	cliRun := func(args []string, want contract.Code) {
		t.Helper()
		stdout.Reset()
		stderr.Reset()
		cli.MainWithHandlers(append(slices.Clone(args), "--json"), nil, &stdout, &stderr, Handlers())
		checkSecretFree("stdout", stdout.Bytes())
		checkSecretFree("stderr", stderr.Bytes())
		var body struct{ Code contract.Code }
		if json.Unmarshal(stdout.Bytes(), &body) != nil || body.Code != want {
			t.Fatalf("unexpected CLI result for %s", want)
		}
	}
	planArgs := installSourceArgs("plan", root, opts["source"], opts["sha256"], "")
	apply, err := applyArgs(root, opts)
	maintenanceOK(t, err)
	cliRun(planArgs, contract.CodeOK)
	if first.Load() == 0 || second.Load() == 0 {
		t.Fatal("status probes did not authenticate to both roots")
	}

	bearer := filepath.Join(fixtures[1].bus, operatorBearer)
	maintenanceOK(t, os.Remove(bearer))
	cliRun(planArgs, contract.CodeBusy)
	cliRun(apply, contract.CodeBusy)
	if !bytes.Contains(stdout.Bytes(), []byte("status_unreadable")) || len(m.mutations) != 0 {
		t.Fatal("unreadable status did not refuse before effects")
	}
	assertMachineNoJournal(t, root)
	maintenanceOK(t, platform.WriteAtomic(bearer, []byte(credentials[1]+"\n"), 0600))

	pause := errors.New("stop outcome lost")
	useApplyCheckpoint(t, func(point string) error {
		if point == "before controller_stopped" && len(m.mutations) == 2 {
			return pause
		}
		return nil
	})
	_, err = applyRelease(t.Context(), opts, nil)
	if !errors.Is(err, pause) || m.states[fixtures[0].name] != service.Inactive || m.states[fixtures[1].name] != service.Active {
		t.Fatal("interruption did not follow the first stop")
	}
	open, err := findOpenJournal(root)
	maintenanceOK(t, err)
	if open == nil || !slices.Equal(open.Resume.Argv, apply) {
		t.Fatal("missing original resume arguments")
	}
	if !slices.Equal(open.Effects, []string{"controller"}) {
		t.Fatalf("effects after stopping first suite = %v", open.Effects)
	}
	priorLinger := readStatusLinger
	readStatusLinger = func() (*service.LingerInfo, error) { return nil, nil }
	t.Cleanup(func() { readStatusLinger = priorLinger })
	cliRun([]string{"install", "status", "--install-root", root}, contract.CodeUpdateIncomplete)
	var status struct {
		Data struct{ Resume resumeCommand }
	}
	maintenanceOK(t, json.Unmarshal(stdout.Bytes(), &status))
	if !reflect.DeepEqual(status.Data.Resume, open.Resume) {
		t.Fatal("status changed the resume command")
	}
	swaps := 0
	originalSwap := swapApplyPointer
	swapApplyPointer = func(root, name, target string) error {
		swaps++
		return originalSwap(root, name, target)
	}
	t.Cleanup(func() { swapApplyPointer = originalSwap })
	useApplyCheckpoint(t, func(point string) error {
		if point == "after pointer" {
			return pause
		}
		return nil
	})
	_, err = applyRelease(t.Context(), opts, nil)
	if !errors.Is(err, pause) || swaps != 1 {
		t.Fatal("interruption did not follow pointer publication")
	}
	useApplyCheckpoint(t, func(string) error { return nil })
	cliRun(status.Data.Resume.Argv, contract.CodeOK)
	entry := validatedApplyJournal(t, root, contract.CodeOK)
	if !slices.Equal(entry.Effects, []string{"pointer"}) {
		t.Fatalf("effects after restarting suites = %v", entry.Effects)
	}
	raw, err := os.ReadFile(filepath.Join(root, journalDir, entry.OperationID+".json"))
	maintenanceOK(t, err)
	checkSecretFree("journal", raw)
	if swaps != 1 || len(m.mutations) != 8 || entry.stepForBus("controller_starting", platform.ToContractPath(inactive)) != nil {
		t.Fatal("replay repeated an effect or started an inactive suite")
	}
	assertApplyPointer(t, root, plan.Release.ID)
	for i, f := range fixtures {
		run, err := service.ReadRun(f.bus)
		maintenanceOK(t, err)
		if run == nil || run.RunID != serviceNextRun || m.states[f.name] != service.Active {
			t.Fatal("suite did not restart with fresh run evidence")
		}
		raw, err := os.ReadFile(filepath.Join(f.bus, maintenanceDB))
		maintenanceOK(t, err)
		if !bytes.Equal(raw, stores[i]) {
			t.Fatal("machine apply changed a store")
		}
	}
	before, err := readPointerRecord(root)
	maintenanceOK(t, err)
	again := maps.Clone(opts)
	reapply, _, err := buildInstallPlan(t.Context(), again)
	maintenanceOK(t, err)
	again["approve"] = reapply.Plan.Digest
	applyFixture(t, again, contract.CodeUnchanged)
	after, err := readPointerRecord(root)
	maintenanceOK(t, err)
	if !reflect.DeepEqual(before, after) || len(m.mutations) != 8 || swaps != 1 {
		t.Fatal("same-release reapply changed pointer metadata or service state")
	}
}

func TestMachineApplyStaleAndUnverified(t *testing.T) {
	for _, mode := range []string{"approval", "late drift", "blocked replacement", "unready"} {
		t.Run(mode, func(t *testing.T) {
			root, m, fixtures := machineFixtures(t, "systemd")
			machineStatusFixture(t, fixtures[0], "test-suite-one-operator")
			machineStatusFixture(t, fixtures[1], "test-suite-two-operator")
			opts, plan := rollbackApplyOptions(t, root, "", "1.0.0", storage.CurrentFormat)
			if mode == "approval" {
				machineOfflineRegistration(t, root, applyStore(t, storage.CurrentFormat))
				applyRollbackAttempt(t, opts, contract.CodeApprovalStale)
				assertMachineNoJournal(t, root)
				assertApplyPointer(t, root, "")
				if len(m.mutations) != 0 {
					t.Fatal("stale approval mutated services")
				}
				return
			}
			want := contract.CodeApprovalStale
			if mode == "unready" {
				want = contract.CodeServiceUnverified
				start := m.startFor
				m.startFor = func(unit string) error {
					if unit == fixtures[0].name {
						return context.DeadlineExceeded
					}
					return start(unit)
				}
			} else {
				useApplyCheckpoint(t, func(point string) error {
					if point == "after controller stopped" && len(m.mutations) == 4 {
						bus := fixtures[1].bus
						editApplyStoreMeta(t, bus, func(meta *storage.Meta) { meta.Hat = "changed" })
						if mode == "blocked replacement" {
							return os.Remove(filepath.Join(bus, operatorBearer))
						}
						path := filepath.Join(bus, "endpoint.json")
						raw, err := platform.ReadOwnerFile(path)
						maintenanceOK(t, err)
						raw = bytes.Replace(raw, []byte(`"example"`), []byte(`"changed"`), 1)
						return platform.WriteAtomic(path, raw, 0600)
					}
					return nil
				})
			}
			refusal := applyRollbackAttempt(t, opts, want)
			validatedApplyResponse(t, contract.RefusalEnvelope(applyOperation, refusal))
			validatedApplyJournal(t, root, want)
			data := refusal.Data.(map[string]any)
			outcomes := data["suites"].([]map[string]any)
			if len(outcomes) != 2 || outcomes[1]["restart"] != "ready" || m.states[fixtures[1].name] != service.Active {
				t.Fatal("finalization did not reach the second suite")
			}
			if mode == "unready" {
				if outcomes[0]["restart"] != "unverified" || outcomes[0]["command"] == nil {
					t.Fatal("first suite did not report its recovery command")
				}
				assertApplyPointer(t, root, plan.Release.ID)
			} else {
				assertApplyPointer(t, root, "")
				if (data["plan"] == nil) != (mode == "blocked replacement") || outcomes[0]["restart"] != "ready" ||
					m.states[fixtures[0].name] != service.Active || len(m.mutations) != 8 {
					t.Fatal("stale result lost the restart outcomes or replacement preview")
				}
				if replacement, ok := data["plan"].(digestedPlan); ok && replacement.Digest == plan.Digest {
					t.Fatal("replacement preview did not bind changed store identity")
				}
			}
		})
	}
}

func TestMachineApplyCompensationPreservesScopedPredecessor(t *testing.T) {
	for _, damaged := range []bool{false, true} {
		name := "verified"
		if damaged {
			name = "damaged predecessor"
		}
		t.Run(name, func(t *testing.T) {
			root, _, fixtures := machineFixtures(t, "systemd")
			bus := applyStore(t, storage.CurrentFormat)
			old, predecessor := rollbackApplyOptions(t, root, bus, "1.0.0", storage.CurrentFormat)
			applyFixture(t, old, contract.CodeRestartRequired)
			record, err := readPointerRecord(root)
			maintenanceOK(t, err)
			machineStatusFixture(t, fixtures[0], "test-suite-one-operator")
			machineStatusFixture(t, fixtures[1], "test-suite-two-operator")
			next, plan := rollbackApplyOptions(t, root, "", "1.1.0", storage.CurrentFormat)
			want := contract.CodePostSwitchCheckFailed
			if damaged {
				want = contract.CodePreviousReleaseIncomplete
			}
			useApplyChild(t, func(_ context.Context, executable string, args ...string) ([]byte, error) {
				if !slices.Equal(args, []string{"--help"}) {
					t.Fatal("machine compensation probed the scoped predecessor's store")
				}
				if executable == filepath.Join(root, currentPointer, installedBinaryName()) {
					current, err := readCurrentRelease(root)
					maintenanceOK(t, err)
					if current == plan.Release.ID {
						if damaged {
							maintenanceOK(t, os.Remove(filepath.Join(root, "releases", predecessor.Release.ID, installedBinaryName())))
						}
						return nil, errors.New("new binary failed its check")
					}
				}
				return nil, nil
			})
			refusal := applyRollbackAttempt(t, next, want)
			validatedApplyResponse(t, contract.RefusalEnvelope(applyOperation, refusal))
			for _, outcome := range refusal.Data.(map[string]any)["suites"].([]map[string]any) {
				if outcome["restart"] != "ready" {
					t.Fatal("compensation result lost a suite restart outcome")
				}
			}
			if damaged {
				assertApplyPointer(t, root, plan.Release.ID)
			} else {
				assertApplyPointer(t, root, predecessor.Release.ID)
				restored, err := readPointerRecord(root)
				maintenanceOK(t, err)
				if !reflect.DeepEqual(record.Current, restored.Current) {
					t.Fatal("compensation changed the scoped predecessor metadata")
				}
			}
		})
	}
}
