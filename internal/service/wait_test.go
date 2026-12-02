package service

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	priorRunID   = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	currentRunID = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func writeWaitRun(t *testing.T, bus, id string, pid int) {
	t.Helper()
	raw, err := json.Marshal(RunRecord{SchemaVersion: 1, RunID: id, PID: pid, StartedAt: fixtureTimestamp})
	if err != nil {
		t.Fatal("encode controller run fixture")
	}
	writeServiceFixture(t, filepath.Join(bus, runFile), raw)
}

func holdWaitLock(t *testing.T, bus string) func() {
	t.Helper()
	unlock, err := storage.LockRoot(bus)
	if err != nil {
		t.Fatal("acquire fixture store lock")
	}
	release := sync.OnceFunc(func() {
		if err := unlock(); err != nil {
			t.Error("release fixture store lock")
		}
	})
	t.Cleanup(release)
	return release
}

func readyEndpoint(t *testing.T, bus string) *atomic.Int32 {
	t.Helper()
	var probes atomic.Int32
	server := httptest.NewUnstartedServer(nil)
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/health/ready" || r.Method != http.MethodGet || r.Header.Get("Authorization") != "" {
			t.Error("unexpected health.ready request")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		probes.Add(1)
		w.Write(contract.Envelope("health.ready", contract.Result{
			Code: contract.CodeOK, Scope: &contract.Scope{Origin: server.URL},
			Data: json.RawMessage(`{"store":"ready","generation":1}`),
		}))
	})
	server.StartTLS()
	t.Cleanup(server.Close)
	trust := filepath.Join(bus, "trust.crt")
	writeServiceFixture(t, trust, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}))
	raw, err := json.Marshal(map[string]any{
		"schema_version": 1, "hat": "example", "origin": server.URL, "listen": server.Listener.Addr().String(),
		"trust_root_file":      platform.ToContractPath(trust),
		"tls_certificate_file": platform.ToContractPath(filepath.Join(bus, "server.crt")),
		"tls_private_file":     platform.ToContractPath(filepath.Join(bus, "server.key")),
	})
	if err != nil {
		t.Fatal("encode endpoint fixture")
	}
	writeServiceFixture(t, filepath.Join(bus, "endpoint.json"), raw)
	return &probes
}

func assertWaitRefusal(t *testing.T, got Observed, err error, action string, state State) *contract.Refusal {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeServiceUnverified || got.State != state {
		t.Fatal("expected service_unverified with the last mapped state")
	}
	data, ok := refusal.Data.(map[string]any)
	if !ok || data["action"] != action || data["observed"] != state || data["waited_seconds"] != got.WaitedSeconds {
		t.Fatal("refusal did not carry the action and observation")
	}
	return refusal
}

func TestPreLaunchCheck(t *testing.T) {
	bus := serviceRoot(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := PreLaunchCheck(ctx, bus); err != nil {
		t.Fatal("pre-launch check refused an empty root")
	}
	readyEndpoint(t, bus)
	assertManagerRefusal(t, PreLaunchCheck(ctx, bus), contract.CodeControllerUnmanaged,
		map[string]string{"root": platform.ToContractPath(bus), "reason": "listener_in_use"})
}

func TestWaitReadyConfirmsHealthyInstance(t *testing.T) {
	prior := priorRunID
	for _, tc := range []struct {
		name, goos string
		baseline   *string
	}{
		{"persisted baseline", "linux", &prior},
		{"no baseline", "linux", nil},
		{"task running without PID", "windows", &prior},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := serviceRoot(t)
			probes := readyEndpoint(t, bus)
			writeWaitRun(t, bus, currentRunID, 42)
			release := holdWaitLock(t, bus)
			calls := 0
			m := testManager(t, tc.goos, func(_ context.Context, _ string, args, _ []string) ([]byte, int, error) {
				calls++
				if calls != 1 || probes.Load() != 1 {
					t.Fatal("active observation must follow the successful TLS probe")
				}
				if tc.goos == "windows" {
					if !slices.Equal(args, taskStep(taskActive, "", 0).args) {
						t.Fatal("unexpected Task Scheduler action")
					}
					return []byte("Running"), 0, nil
				}
				return []byte("ActiveState=active\nMainPID=42"), 0, nil
			})
			got, err := WaitReady(context.Background(), m, testUnitName, bus, tc.baseline, time.Now().Add(5*time.Second))
			if err != nil || got.State != Active || calls != 1 {
				t.Fatal("healthy instance was not confirmed")
			}
			release()
			holdWaitLock(t, bus)
		})
	}
}

func TestWaitReadyRequiresReplacementOfStaleRun(t *testing.T) {
	bus := serviceRoot(t)
	probes := readyEndpoint(t, bus)
	writeWaitRun(t, bus, priorRunID, 42)
	holdWaitLock(t, bus)
	calls := 0
	m := testManager(t, "linux", func(context.Context, string, []string, []string) ([]byte, int, error) {
		calls++
		switch calls {
		case 1:
			// An active manager and a matching stale PID are insufficient.
		case 2:
			writeWaitRun(t, bus, currentRunID, 42)
			return []byte("ActiveState=activating"), 0, nil
		case 3:
			if probes.Load() == 0 {
				t.Fatal("fresh run needs a successful TLS probe before manager confirmation")
			}
		default:
			t.Fatal("unexpected extra manager observation")
		}
		return []byte("ActiveState=active\nMainPID=42"), 0, nil
	})
	baseline := priorRunID
	got, err := WaitReady(context.Background(), m, testUnitName, bus, &baseline, time.Now().Add(8*time.Second))
	if err != nil || got.State != Active || calls != 3 || baseline != priorRunID {
		t.Fatal("readiness must wait for a fresh run and keep the caller's baseline")
	}
}

func TestWaitReadyRefusesUncorrelatedEvidence(t *testing.T) {
	for _, tc := range []struct {
		name           string
		run, tls, lock bool
		pid            string
	}{
		{"competing listener without a run record", false, true, true, "42"},
		{"run PID belongs to another process", true, true, true, "43"},
		{"store lock is free", true, true, false, "42"},
		{"readiness endpoint is absent", true, false, true, "42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := serviceRoot(t)
			if tc.tls {
				probes := readyEndpoint(t, bus)
				// Prove the endpoint exists even in the no-run case, where the
				// waiter is allowed to skip its own probe.
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if PreLaunchCheck(ctx, bus) == nil || probes.Load() != 1 {
					t.Fatal("fixture listener must answer ready")
				}
			}
			if tc.run {
				writeWaitRun(t, bus, currentRunID, 42)
			}
			if tc.lock {
				holdWaitLock(t, bus)
			}
			m := testManager(t, "linux", func(context.Context, string, []string, []string) ([]byte, int, error) {
				return []byte("ActiveState=active\nMainPID=" + tc.pid), 0, nil
			})
			deadline := time.Now().Add(750 * time.Millisecond)
			got, err := WaitReady(context.Background(), m, testUnitName, bus, nil, deadline)
			assertWaitRefusal(t, got, err, "start", Active)
			if time.Now().Before(deadline) {
				t.Fatal("active without matching readiness evidence should keep waiting")
			}
			if !tc.lock {
				holdWaitLock(t, bus)
			}
		})
	}
}

func TestWaitReadyRejectsRunChangeDuringManagerRead(t *testing.T) {
	bus := serviceRoot(t)
	readyEndpoint(t, bus)
	writeWaitRun(t, bus, priorRunID, 42)
	holdWaitLock(t, bus)
	calls := 0
	m := testManager(t, "linux", func(context.Context, string, []string, []string) ([]byte, int, error) {
		calls++
		writeWaitRun(t, bus, currentRunID, 43)
		return []byte("ActiveState=active\nMainPID=42"), 0, nil
	})
	deadline := time.Now().Add(750 * time.Millisecond)
	got, err := WaitReady(context.Background(), m, testUnitName, bus, nil, deadline)
	assertWaitRefusal(t, got, err, "start", Active)
	if calls != 1 {
		t.Fatal("expected one manager sample during the run change")
	}
}

func TestWaitReadyRefusesFailedOrExitedService(t *testing.T) {
	for _, tc := range []struct {
		name        string
		first, last State
		calls       int
	}{
		{"failed", Failed, Failed, 1},
		{"inactive after active", Active, Inactive, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := serviceRoot(t)
			synctest.Test(t, func(t *testing.T) {
				calls := 0
				m := testManager(t, "linux", func(context.Context, string, []string, []string) ([]byte, int, error) {
					calls++
					state := tc.last
					if calls == 1 {
						state = tc.first
					}
					return []byte("ActiveState=" + string(state)), 0, nil
				})
				deadline := time.Now().Add(5 * time.Second)
				got, err := WaitReady(context.Background(), m, testUnitName, bus, nil, deadline)
				assertWaitRefusal(t, got, err, "start", tc.last)
				if calls != tc.calls || !time.Now().Before(deadline) {
					t.Fatal("terminal state should refuse before the deadline")
				}
			})
		})
	}
}

func TestWaitStoppedQuiescence(t *testing.T) {
	for _, tc := range []struct {
		name, first string
		want        State
	}{
		{"queued task must settle", "Queued", Inactive},
		{"unknown refuses immediately", "unrecognized", Unknown},
		{"inactive while store locked", "Ready", Inactive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bus := serviceRoot(t)
			synctest.Test(t, func(t *testing.T) {
				var release func()
				if tc.first == "Ready" {
					release = holdWaitLock(t, bus)
				}
				calls := 0
				m := testManager(t, "windows", func(_ context.Context, _ string, args, _ []string) ([]byte, int, error) {
					if !slices.Equal(args, taskStep(taskActive, "", 0).args) {
						t.Fatal("quiescence triggered a fake mutation")
					}
					calls++
					if calls == 1 {
						return []byte(tc.first), 0, nil
					}
					if release != nil {
						release()
					}
					return []byte("Ready"), 0, nil
				})
				start := time.Now()
				got, err := WaitStopped(context.Background(), m, testUnitName, bus, start.Add(6*time.Second))
				if tc.want == Unknown {
					assertWaitRefusal(t, got, err, "stop", Unknown)
					if calls != 1 || !time.Now().Equal(start) {
						t.Fatal("unknown must be refused on the first observation")
					}
				} else if err != nil || got.State != Inactive || calls != 2 || got.WaitedSeconds < 2 {
					t.Fatal("quiescence returned before the task settled and the store lock was free")
				}
				holdWaitLock(t, bus)
			})
		})
	}
}

func TestWaitReadySharesDeadlineWithStalledManager(t *testing.T) {
	bus := serviceRoot(t)
	deadline := time.Now().Add(250 * time.Millisecond)
	called := false
	m := testManager(t, "linux", func(ctx context.Context, _ string, _, _ []string) ([]byte, int, error) {
		called = true
		if got, ok := ctx.Deadline(); !ok || got.After(deadline) {
			t.Fatal("manager received a deadline beyond the wait")
		}
		<-ctx.Done()
		return nil, 1, ctx.Err()
	})
	got, err := WaitReady(context.Background(), m, testUnitName, bus, nil, deadline)
	assertWaitRefusal(t, got, err, "start", Unknown)
	if !called || time.Now().After(deadline.Add(time.Second)) {
		t.Fatal("stalled manager did not return within the deadline margin")
	}
}

func assertStopRequest(t *testing.T, bus string) {
	t.Helper()
	f, err := platform.OpenOwnerOnly(filepath.Join(bus, stopFile))
	if err != nil {
		t.Fatal("expected an owner-only stop request")
	}
	defer f.Close()
	var request map[string]string
	if err := json.NewDecoder(f).Decode(&request); err != nil || len(request) != 1 || request["run_id"] != currentRunID {
		t.Fatal("stop request must be bound to the current run")
	}
}

func TestGracefulStopWindows(t *testing.T) {
	for _, outcome := range []string{"graceful", "unclean", "forced", "no live run", "unknown at entry", "unknown while waiting"} {
		t.Run(outcome, func(t *testing.T) {
			bus := serviceRoot(t)
			if outcome != "no live run" {
				writeWaitRun(t, bus, currentRunID, 42)
			}
			synctest.Test(t, func(t *testing.T) {
				probes, stops := 0, 0
				confirmedRunning := false
				var release func()
				if outcome == "forced" {
					release = holdWaitLock(t, bus)
				}
				softDeadline := time.Now().Add(3 * time.Second)
				deadline := softDeadline.Add(stopGrace)
				m := testManager(t, "windows", func(ctx context.Context, _ string, args, _ []string) ([]byte, int, error) {
					if at, ok := ctx.Deadline(); !ok || at.After(deadline) {
						t.Fatal("manager call must share the invocation deadline")
					}
					switch {
					case slices.Equal(args, taskStep(taskStop, "", 0).args):
						if outcome != "forced" || !confirmedRunning || ctx.Err() != nil {
							t.Fatal("force stop must follow the graceful wait and have time remaining")
						}
						assertStopRequest(t, bus)
						stops++
						release()
						return nil, 0, nil
					case !slices.Equal(args, taskStep(taskActive, "", 0).args):
						t.Fatal("unexpected Task Scheduler operation")
					}
					probes++
					if probes == 1 {
						switch outcome {
						case "no live run":
							return []byte("Ready"), 0, nil
						case "unknown at entry":
							return []byte("unrecognized"), 0, nil
						}
						return []byte("Running"), 0, nil
					}
					if outcome != "no live run" {
						assertStopRequest(t, bus)
					}
					switch outcome {
					case "graceful":
						if err := os.Remove(filepath.Join(bus, runFile)); err != nil {
							t.Fatal("simulate controller removing its run record")
						}
					case "unknown while waiting":
						return []byte("unrecognized"), 0, nil
					case "forced":
						if stops == 0 {
							confirmedRunning = !time.Now().Before(softDeadline)
							return []byte("Queued"), 0, nil
						}
					}
					return []byte("Ready"), 0, nil
				})

				got, err := GracefulStop(context.Background(), m, testUnitName, bus, deadline)
				switch outcome {
				case "unknown at entry", "unknown while waiting":
					var refusal *contract.Refusal
					if got != "" || !errors.As(err, &refusal) || refusal.Code != contract.CodeServiceUnverified || stops != 0 {
						t.Fatal("unknown stop state must refuse without forcing")
					}
					if outcome == "unknown at entry" {
						if _, err := os.Lstat(filepath.Join(bus, stopFile)); !errors.Is(err, os.ErrNotExist) {
							t.Fatal("unknown initial state must refuse before writing a stop request")
						}
					}
				case "no live run":
					if got != "graceful" || err != nil {
						t.Fatal("already-quiescent task should count as gracefully stopped")
					}
					if _, err := os.Lstat(filepath.Join(bus, stopFile)); !errors.Is(err, os.ErrNotExist) {
						t.Fatal("no stop request should be written without a run")
					}
				default:
					if err != nil || got != outcome || (outcome == "forced" && stops != 1) {
						t.Fatal("unexpected Windows stop outcome")
					}
				}
				holdWaitLock(t, bus)
			})
		})
	}
}

func TestGracefulStopWindowsDoesNotForceOnStalledStatus(t *testing.T) {
	bus := serviceRoot(t)
	writeWaitRun(t, bus, currentRunID, 42)
	synctest.Test(t, func(t *testing.T) {
		probes, stops := 0, 0
		deadline := time.Now().Add(time.Second + stopGrace)
		m := testManager(t, "windows", func(ctx context.Context, _ string, args, _ []string) ([]byte, int, error) {
			switch {
			case slices.Equal(args, taskStep(taskActive, "", 0).args):
				probes++
				if probes == 1 {
					return []byte("Running"), 0, nil
				}
				assertStopRequest(t, bus)
				<-ctx.Done()
				return nil, 1, ctx.Err()
			case slices.Equal(args, taskStep(taskStop, "", 0).args):
				stops++
			default:
				t.Fatal("unexpected Task Scheduler operation")
			}
			return nil, 0, nil
		})

		got, err := GracefulStop(context.Background(), m, testUnitName, bus, deadline)
		var refusal *contract.Refusal
		if got != "" || !errors.As(err, &refusal) || refusal.Code != contract.CodeServiceUnverified ||
			probes != 3 || stops != 0 || time.Now().After(deadline) {
			t.Fatal("stalled status must refuse within the deadline without forcing")
		}
		if data, ok := refusal.Data.(map[string]any); !ok || data["observed"] != Unknown {
			t.Fatal("stalled status must be reported as unknown")
		}
	})
}

func TestGracefulStopUnix(t *testing.T) {
	for _, want := range []string{"graceful", "unclean"} {
		t.Run(want, func(t *testing.T) {
			bus := serviceRoot(t)
			if want == "unclean" {
				writeWaitRun(t, bus, currentRunID, 42)
			}
			show := systemdStep("show", "-p", "LoadState,ActiveState,SubState,MainPID", testUnitName+".service")
			show.out = "ActiveState=inactive"
			m := fakeManager(t, "linux", show)
			got, err := GracefulStop(context.Background(), m, testUnitName, bus, time.Now().Add(5*time.Second))
			if err != nil || got != want {
				t.Fatal("Unix stop outcome must reflect whether the run record was cleared")
			}
			if _, err := os.Lstat(filepath.Join(bus, stopFile)); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("Unix stop confirmation should not write a stop request")
			}
		})
	}
}

func TestWaitRedactsManagerOutput(t *testing.T) {
	var logs bytes.Buffer
	logger := log.Default()
	output := logger.Writer()
	logger.SetOutput(&logs)
	t.Cleanup(func() { logger.SetOutput(output) })
	bus := serviceRoot(t)
	for _, tc := range []struct {
		name, goos, action, stdout string
		exit                       int
		state                      State
	}{
		{"mapped failed state", "linux", "start", "ActiveState=failed\nUNRELATED=" + leakMarker, 0, Failed},
		{"successful quiescence", "darwin", "stop", leakMarker, 113, Absent},
		{"unrecognised stop state", "windows", "stop", leakMarker, 0, Unknown},
		{"failed stop observation", "windows", "stop", leakMarker, 7, Unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			m := testManager(t, tc.goos, func(context.Context, string, []string, []string) ([]byte, int, error) {
				calls++
				return []byte(tc.stdout), tc.exit, nil
			})
			ctx := context.Background()
			deadline := time.Now().Add(5 * time.Second)
			var got Observed
			var err error
			if tc.action == "stop" {
				got, err = WaitStopped(ctx, m, testUnitName, bus, deadline)
			} else {
				got, err = WaitReady(ctx, m, testUnitName, bus, nil, deadline)
			}
			raw, marshalErr := json.Marshal(got)
			if calls != 1 || marshalErr != nil || strings.Contains(string(raw), leakMarker) ||
				strings.Contains(logs.String(), leakMarker) {
				t.Fatal("manager output escaped the adapter boundary")
			}
			if tc.state == Absent {
				if err != nil || got.State != Absent {
					t.Fatal("absent job should be quiescent")
				}
				return
			}
			refusal := assertWaitRefusal(t, got, err, tc.action, tc.state)
			if strings.Contains(err.Error(), leakMarker) ||
				strings.Contains(string(contract.RefusalEnvelope("controller."+tc.action, refusal)), leakMarker) {
				t.Fatal("manager output escaped in the refusal")
			}
		})
	}
}
