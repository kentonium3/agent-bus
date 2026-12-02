package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/service"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func validateApplyDocument(t *testing.T, id string, raw []byte) {
	t.Helper()
	pkg, findings := load.Load("../../docs/design/slice-6-contracts")
	if len(findings) != 0 {
		t.Fatal("could not load install schemas")
	}
	schema, err := load.NewCompiler(pkg).Compile(id)
	maintenanceOK(t, err)
	doc, err := match.Decode(raw)
	maintenanceOK(t, err)
	maintenanceOK(t, schema.Validate(doc))
}

func validatedApplyResponse(t *testing.T, raw []byte) {
	t.Helper()
	validateApplyDocument(t, "urn:agent-bus:contract:cli.install.apply.response:1", raw)
}

func validatedApplyJournal(t *testing.T, root string, code contract.Code) *updateJournal {
	t.Helper()
	files, err := os.ReadDir(filepath.Join(root, journalDir))
	maintenanceOK(t, err)
	if len(files) != 1 {
		t.Fatalf("wanted one apply journal, got %d", len(files))
	}
	path := filepath.Join(root, journalDir, files[0].Name())
	raw, err := os.ReadFile(path)
	maintenanceOK(t, err)
	validateApplyDocument(t, "urn:agent-bus:contract:local.update-journal:1", raw)
	entry, err := readJournal(root, strings.TrimSuffix(files[0].Name(), ".json"))
	maintenanceOK(t, err)
	if entry.State != "closed" || entry.Result == nil || *entry.Result != code || slices.Contains(entry.Effects, "controller") {
		t.Fatal("incorrect terminal journal state")
	}
	return entry
}

func TestServiceApplyCrashReplay(t *testing.T) {
	for _, point := range []string{"before controller stop", "before controller_stopped", "after controller stopped",
		"after finalizing", "before controller start", "before controller_started", "after controller started"} {
		t.Run(point, func(t *testing.T) {
			m, f, opts, _ := newServiceApply(t, 3, service.Active, "systemd")
			crash := errors.New("checkpoint crash")
			useApplyCheckpoint(t, func(at string) error {
				if at == point {
					return crash
				}
				return nil
			})
			_, err := applyRelease(t.Context(), opts, nil)
			if !errors.Is(err, crash) {
				t.Fatalf("did not reach crash point %q: %v", point, err)
			}
			open, err := findOpenJournal(f.root)
			maintenanceOK(t, err)
			if open == nil || slices.Contains(open.Effects, "controller") != (point != "after controller started") {
				t.Fatal("open journal did not describe the in-flight controller")
			}
			useApplyCheckpoint(t, func(string) error { return nil })
			got, err := applyRelease(t.Context(), opts, nil)
			maintenanceOK(t, err)
			entry := validatedApplyJournal(t, f.root, contract.CodeOK)
			u := applySession{root: f.root, busRoot: f.bus, journal: entry}
			want := contract.Envelope(applyOperation, contract.Result{Code: contract.CodeOK,
				Data: map[string]any{"controller": map[string]any{"code": contract.CodeOK, "command": u.controllerCommand()}}})
			raw := contract.Envelope(applyOperation, got)
			if !bytes.Equal(raw, want) || m.states[f.name] != service.Active || u.step("controller_starting").Outcome != "prior_run:"+servicePriorRun {
				t.Fatal("resume did not confirm the new run against the original baseline")
			}
			validatedApplyResponse(t, raw)
			if point == "before controller_stopped" && !slices.Equal(m.mutations, []string{"disable", "stop", "disable", "stop", "enable", "start"}) {
				t.Fatal("resume skipped the stop sequence after stop but before confirmation was durable")
			}
			if point == "before controller_started" && !slices.Equal(m.mutations, []string{"disable", "stop", "enable", "start", "enable", "start"}) {
				t.Fatal("resume skipped the start sequence after the fresh run was published")
			}
		})
	}
}

func TestApplyReplaysTerminalDecisions(t *testing.T) {
	for _, tc := range []struct {
		code   contract.Code
		reason string
	}{
		{contract.CodePostSwitchCheckFailed, ""},
		{contract.CodePreviousReleaseIncomplete, ""},
		{contract.CodeStagingFailed, "active_release_invalid"},
		{contract.CodeStagingIOFailed, "cannot write staging"},
		{contract.CodeRollbackUnverified, "store_written"},
		{contract.CodeRollbackUnverified, "snapshot_unusable"},
		{contract.CodeApprovalStale, ""},
	} {
		t.Run(string(tc.code)+"/"+tc.reason, func(t *testing.T) {
			_, f, opts, _ := newServiceApply(t, 3, service.Active, "systemd")
			crash := errors.New("before switching")
			useApplyCheckpoint(t, func(at string) error {
				if at == "after controller stopped" {
					return crash
				}
				return nil
			})
			if _, err := applyRelease(t.Context(), opts, nil); !errors.Is(err, crash) {
				t.Fatalf("did not reach controller stop: %v", err)
			}
			entry, err := findOpenJournal(f.root)
			maintenanceOK(t, err)
			u := applySession{root: f.root, journal: entry}
			maintenanceOK(t, json.Unmarshal(entry.Plan, &u.plan))
			maintenanceOK(t, u.validatePlan())
			decision := terminalDecision{code: tc.code, reason: tc.reason}
			if tc.code == contract.CodeApprovalStale {
				stamp := *u.plan.Store
				stamp.Generation++
				decision.stamp = &stamp
			}
			useApplyCheckpoint(t, func(at string) error {
				if at == "after finalizing" {
					return crash
				}
				return nil
			})
			if _, err := u.finish(t.Context(), decision); !errors.Is(err, crash) {
				t.Fatalf("did not reach decision checkpoint: %v", err)
			}
			useApplyCheckpoint(t, func(string) error { return nil })
			refusal := applyRollbackAttempt(t, opts, tc.code)
			data := refusal.Data.(map[string]any)
			if data["controller"].(map[string]any)["code"] != contract.CodeOK || tc.reason != "" && data["reason"] != tc.reason {
				t.Fatal("resume did not return the recorded decision and restart")
			}
			validatedApplyResponse(t, contract.RefusalEnvelope(applyOperation, refusal))
			validatedApplyJournal(t, f.root, tc.code)
		})
	}
}

func TestServiceApplyGenerationFloor(t *testing.T) {
	for _, change := range []string{"generation increased", "generation decreased", "hat changed", "origin changed"} {
		t.Run(change, func(t *testing.T) {
			_, f, opts, plan := newServiceApply(t, 2, service.Active, "systemd")
			f.releaseStore()
			editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) { meta.Generation = 10 })
			stamp := stampOf(readApplyEvidence(t, f.bus))
			useLiveReply(t, f.bus, stamp)
			f.holdStore(t)
			data, _, err := buildInstallPlan(t.Context(), opts)
			maintenanceOK(t, err)
			opts["approve"] = data.Plan.Digest
			useApplyCheckpoint(t, func(at string) error {
				if at == "after controller stopped" {
					editApplyStoreMeta(t, f.bus, func(meta *storage.Meta) {
						switch change {
						case "generation increased":
							meta.Generation = 15
						case "generation decreased":
							meta.Generation = 5
						case "hat changed":
							meta.Hat = "other"
						case "origin changed":
							meta.BusOrigin = "https://other.example.test"
						}
					})
				}
				return nil
			})
			if change == "generation increased" {
				applyFixture(t, opts, contract.CodeOK)
				entry := validatedApplyJournal(t, f.root, contract.CodeOK)
				u := applySession{journal: entry}
				if u.step("migrating").PreStamp.Generation != 15 || entry.Approval.Digest != data.Plan.Digest {
					t.Fatal("migration did not bind the locked generation while preserving the approval")
				}
				assertApplyPointer(t, f.root, plan.Release.ID)
				return
			}
			refusal := applyRollbackAttempt(t, opts, contract.CodeApprovalStale)
			if refusal.Data.(map[string]any)["controller"].(map[string]any)["code"] != contract.CodeOK {
				t.Fatal("stale approval was returned without a ready restart")
			}
			assertApplyPointer(t, f.root, "")
			validatedApplyJournal(t, f.root, contract.CodeApprovalStale)
		})
	}
}

func TestServiceApplyMigrationRetainsControllerEffect(t *testing.T) {
	_, f, opts, _ := newServiceApply(t, 2, service.Active, "systemd")
	var checkpoints []string
	useApplyCheckpoint(t, func(at string) error {
		if at == "after migrated" || at == "after controller_starting" {
			entry, err := findOpenJournal(f.root)
			maintenanceOK(t, err)
			if entry == nil || !slices.Equal(entry.Effects, []string{"pointer", "store", "controller"}) {
				t.Fatalf("on-disk journal lost migration or controller effects at %s", at)
			}
			checkpoints = append(checkpoints, at)
		}
		return nil
	})
	applyFixture(t, opts, contract.CodeOK)
	if !slices.Equal(checkpoints, []string{"after migrated", "after controller_starting"}) {
		t.Fatal("apply did not persist migration and controller start")
	}
	validatedApplyJournal(t, f.root, contract.CodeOK)
}

func TestApplyFinalStartSerializesControllerStop(t *testing.T) {
	m, f, opts, _ := newServiceApply(t, 3, service.Active, "systemd")
	normalStart := m.start
	starting, resume := make(chan struct{}), make(chan struct{})
	completed := make(chan error, 1)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	m.start = func() error {
		close(starting)
		select {
		case <-resume:
			return normalStart()
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	go func() {
		_, err := applyRelease(ctx, opts, nil)
		completed <- err
	}()
	select {
	case <-starting:
	case err := <-completed:
		t.Fatalf("apply ended before final start: %v", err)
	}
	defer func() {
		close(resume)
		maintenanceOK(t, <-completed)
		validatedApplyJournal(t, f.root, contract.CodeOK)
		if !slices.Equal(m.mutations, []string{"disable", "stop", "enable", "start"}) {
			t.Fatal("concurrent stop mutated the unit")
		}
		_, err := controllerStop(t.Context(), map[string]string{"install-root": f.root, "root": f.bus}, nil)
		maintenanceOK(t, err)
		if m.states[f.name] != service.Inactive {
			t.Fatal("stop retry did not run after apply released the install lock")
		}
	}()
	_, err := controllerStop(t.Context(), map[string]string{"install-root": f.root, "root": f.bus}, nil)
	refusal := assertReleaseRefusal(t, err, contract.CodeBusy)
	if refusal.RetryAfter != 1 {
		t.Fatal("concurrent stop did not get the retry interval")
	}
	entry, err := findOpenJournal(f.root)
	maintenanceOK(t, err)
	u := applySession{journal: entry}
	if u.step("controller_starting") == nil || u.step("controller_started") != nil {
		t.Fatal("stop contention interfered with the apply journal")
	}
}

func TestBinaryApplyReportsUnitRestarts(t *testing.T) {
	for _, tc := range []struct {
		name   string
		states []service.State
		want   int
	}{
		{"no units", nil, 0},
		{"inactive", []service.State{service.Inactive}, 0},
		{"one unit", []service.State{service.Active}, 1},
		{"two units", []service.State{service.Active, service.Activating}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := tempInstallRoot(t)
			m := fakeUpdateManager(t, "systemd")
			for _, state := range tc.states {
				recordUpdateUnit(t, m, root, applyStore(t, 3), state)
			}
			useApplyChild(t, applyFixtureChild)
			opts, _ := rollbackApplyOptions(t, root, "", "1.0.0", 3)
			got, err := applyRelease(t.Context(), opts, nil)
			if tc.want == 0 {
				maintenanceOK(t, err)
				if got.Code != contract.CodeOK {
					t.Fatal("binary apply required an inactive unit restart")
				}
			} else {
				refusal := assertReleaseRefusal(t, err, contract.CodeRestartRequired)
				restart := refusal.Data.(map[string]any)["restart"].(map[string]any)
				units := restart["units"].([]map[string]string)
				if len(units) != tc.want || tc.want == 1 && refusal.Command != nextStepCommand(units[0]["command"]) ||
					tc.want > 1 && refusal.Command != "" {
					t.Fatal("binary apply returned incorrect restart commands")
				}
				for _, unit := range units {
					if !strings.HasSuffix(unit["command"], " --restart") {
						t.Fatal("unit command does not request a restart")
					}
				}
				validatedApplyResponse(t, contract.RefusalEnvelope(applyOperation, refusal))
			}
			validatedApplyJournal(t, root, got.Code)
			if len(m.mutations) != 0 {
				t.Fatal("binary apply mutated a unit")
			}
		})
	}
}

func TestLongServiceRecoveryCommand(t *testing.T) {
	m, f, opts, _ := newServiceApply(t, 3, service.Active, "systemd")
	m.start = func() error { return context.DeadlineExceeded }
	useApplyCheckpoint(t, func(at string) error {
		if at == "before controller start" {
			return errors.New("pause before restart")
		}
		return nil
	})
	_, err := applyRelease(t.Context(), opts, nil)
	if err == nil || err.Error() != "pause before restart" {
		t.Fatal("did not reach restart pause")
	}
	entry, err := findOpenJournal(f.root)
	maintenanceOK(t, err)
	entry.Resume.Executable += strings.Repeat("a", 310)
	maintenanceOK(t, writeJournal(f.root, *entry))
	useApplyCheckpoint(t, func(string) error { return nil })
	refusal := applyRollbackAttempt(t, opts, contract.CodeServiceUnverified)
	if refusal.Command != "" || len(refusal.Data.(map[string]any)["command"].(string)) <= 300 {
		t.Fatal("long recovery command did not move into data")
	}
	validatedApplyResponse(t, contract.RefusalEnvelope(applyOperation, refusal))
	validatedApplyJournal(t, f.root, contract.CodeServiceUnverified)
}
