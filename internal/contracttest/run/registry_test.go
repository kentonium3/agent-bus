package run

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

// Use only built-ins so the pre-extension baseline stays valid as parts register actions.
func TestFrozenPendingSnapshot(t *testing.T) {
	want := map[string]string{
		"cl-launch-seat-workspace":           "harness:seated_workspace",
		"cl-launch-new":                      "harness:fake_provider",
		"cl-launch-resume":                   "harness:fake_provider",
		"cl-launch-unsafe":                   "harness:fake_provider",
		"cl-launch-workspace-source":         "harness:fake_provider",
		"cl-enroll-wait-range":               "harness:relay_reset_count",
		"cl-enroll-boundary":                 "harness:relay",
		"attach-ack-out-of-band":             "harness:fake_provider",
		"attach-answer-stale":                "harness:fake_provider",
		"attach-channel-unconfirmed":         "harness:fake_provider",
		"attach-last-notified":               "harness:fake_provider",
		"attach-muted-replacement":           "harness:fake_provider",
		"attach-readiness-timing":            "harness:fake_provider",
		"attach-duplicate-refused":           "harness:fake_provider",
		"attach-restart":                     "harness:fake_provider",
		"attach-restart-expired":             "harness:fake_provider",
		"attach-wake-hint":                   "harness:fake_provider",
		"attach-wrong-nonce":                 "harness:fake_provider",
		"cl-install-conversation":            "harness:fake_provider",
		"cl-provider-floor":                  "harness:fake_provider",
		"cli-bearer-bound":                   "harness:relay_reset_count",
		"cli-discard":                        "harness:relay",
		"cli-first-uncertain":                "harness:relay",
		"cli-insecure-endpoint":              "harness:relay_reset_count",
		"cli-interrupted":                    "harness:relay_reset_count",
		"cli-invalid-success-receipt":        "harness:relay",
		"cli-join-lost-first-reply":          "harness:relay",
		"cli-kill-after-send":                "harness:relay",
		"cli-long-poll-deadline":             "harness:relay",
		"cli-lost-begin":                     "harness:relay",
		"cli-lost-finish":                    "harness:relay",
		"cli-lost-reply":                     "harness:relay",
		"cli-partial-write":                  "harness:relay",
		"cli-proxy":                          "harness:proxy_start",
		"cli-read-transport":                 "harness:relay",
		"cli-remove-unknown-effect":          "harness:relay",
		"cli-replay-not-ok":                  "harness:relay",
		"cli-response-deadline":              "harness:relay",
		"cli-restart-in-flight":              "harness:relay",
		"cli-unusable-reply":                 "harness:relay",
		"cli-work-defer":                     "harness:relay", // WP05 defer transport coverage.
		"identity-lockout-expiry":            "store",
		"identity-lockout-known-expired":     "store",
		"identity-renew-base-lost-reply":     "harness:relay_reset_count",
		"identity-renew-session-lost-reply":  "harness:relay_reset_count",
		"id-register-other-bearer":           "store",
		"join-approval-kept-on-slot-failure": "store",
		"join-approval-legacy-ack":           "store",
		"join-approval-legacy-read":          "store",
		"join-approval-no-longer-required":   "store",
		"join-approval-reoffer-project":      "store",
		"join-approval-reoffer-role":         "store",
		"join-approval-required-ack":         "store",
		"join-approval-required-read":        "store",
		"join-workspace-first-use":           "store",
		"join-workspace-first-use-different": "store",
		"join-workspace-first-use-omitted":   "store",
		"join-workspace-other-base":          "store",
		"lx-expired-before-sweep":            "harness:rule_sweep_hold",
		"msg-work-related":                   "store", // WP03 inspects the activity stamp in the stopped store.
		"prj-approve-replaces-scope":         "store",
		"prj-approve-stale-role":             "store",
		"rec-ack-nonce-lost":                 "harness:relay",
		"rec-attach-rotation-lost":           "harness:fake_provider",
		"rec-issue-lost":                     "harness:relay",
		"rec-non-join-keeps-entry":           "harness:relay",
		"rec-register-lost":                  "harness:relay",
		"rec-rejoin-rotation-lost":           "harness:relay",
		"rh-durable-publication":             "harness:relay_reset_count",
		"rh-power-loss":                      "harness:fault_injector",
		"st-approval-scope-reopen":           "store",
		"st-a1":                              "store",
		"st-a2":                              "store",
		"st-b":                               "store",
		"st-c1":                              "store",
		"st-corrupt":                         "store",
		"st-d":                               "store",
		"st-e":                               "store",
		"st-f":                               "store",
		"st-g":                               "store",
		"st-format-2-unknown-member":         "store",
		"st-lockout-record":                  "store",
		"st-migrate-slice1":                  "harness:migration_snapshot_inspect",
		"st-newer-format-3":                  "store",
		"st-program-record":                  "store",
		"st-older-format":                    "store",
		"st-request-expiry":                  "harness:rule_sweep_hold",
		"work-cancel-cooperative-finish":     "store", // WP04 inspects the durable cancellation and assignee notices.
		"work-destination-no-dedup":          "harness:provider_handover",
		"work-read-facts":                    "store", // Follow-up WP03 compares stall.since with the inactive alert record.
		"work-reconcile-destination":         "harness:provider_handover",

		"id-epoch-stale-bearer":                       "harness:store_record_replace_member",
		"id-epoch-stale-key-replay":                   "harness:store_record_replace_member",
		"id-epoch-stale-locked":                       "harness:store_record_replace_member",
		"id-epoch-stale-renew":                        "harness:store_record_replace_member",
		"id-epoch-stale-wrong-kind":                   "harness:store_record_replace_member",
		"st-migrate-format-4-acknowledgements":        "harness:store_record_replace_member",
		"st-migrate-format-4-corrupt-acknowledgement": "harness:store_record_replace_member",
		"st-format-2-binary-refuses-format-3":         "store",
		"st-migrate-corrupt-identity-rollback":        "harness:configure_historical_store",
		"st-migrate-format-2":                         "harness:configure_historical_store",
		"st-migrate-format-3-unchanged":               "harness:file_inspect",
		"st-migrate-legacy-approval":                  "harness:configure_historical_store",
		"st-migrate-scoped-approval":                  "harness:configure_historical_store",
		"commitment-create":                           "harness:store_record_members", // Commitments WP02: no bearer id in the operator's record.
		"commitment-end":                              "harness:store_record_members", // Commitments WP03: no bearer id in the operator's withdraw.
		"commitment-away":                             "store",                        // D109: no stored commitment_abandoned alert after the 72-hour tie.
		"work-assignee-gone":                          "store",                        // D109: one stored alert per rule and target; publication order is unspecified.
		"work-away-no-alarm":                          "store",                        // D109: one stored alert per rule and target; publication order is unspecified.
		"lead-absent":                                 "harness:store_record_members", // Commitments WP06: the absence record keeps its rule attribution.
		"wait-end":                                    "harness:store_record_members", // Operator extensions retain operator attribution.
		"waits":                                       "harness:store_record_members", // Declared waits WP01 checks the stored operator attribution.
		// seat-lifecycle-resume WP02 (D109): away, resume and the 4 to 5 migration.
		"st-migrate-format-5":                 "harness:store_record_digest",
		"st-migrate-format-5-rollback":        "harness:store_record_digest",
		"st-format-4-binary-refuses-format-5": "harness:store_record_members",
		"work-force-cancel-away":              "harness:store_record_members",
		"join-resume-retired-past-window":     "harness:relay_reset_count",
		// seat-restart WP01 (D121): the attach order is observed by a fixed wake test.
		"attach-resume-launch-first":       "harness:seat_entry_check",
		"attach-reconnect-current-binding": "harness:seat_entry_check",
	}
	dir := filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts")
	pkg, findings := load.Load(dir)
	if len(findings) != 0 {
		t.Fatalf("load frozen package: %+v", findings)
	}
	reg := builtinRegistry()
	got := make(map[string]string)
	histogram := make(map[string]int)
	for _, suite := range pkg.Suites {
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			setup := suite.Setup
			if v.Setup != nil {
				setup = *v.Setup
			}
			chain, ok := fixtureChain(pkg, setup)
			if !ok {
				t.Fatalf("%s: fixture chain unresolved", v.ID)
			}
			if reason, pending := preflightWith(reg, chain, v, Managed, "linux"); pending {
				got[v.ID] = reason
				histogram[reason]++
			}
		}
	}
	for id, reason := range want {
		if got[id] != reason {
			t.Errorf("%s: pending reason %q, want %q", id, got[id], reason)
		}
	}
	for id, reason := range got {
		if _, ok := want[id]; !ok {
			t.Errorf("%s: unexpected pending reason %q", id, reason)
		}
	}
	wantHistogram := map[string]int{
		"harness:seated_workspace": 1,
		"harness:relay":            23, "harness:relay_reset_count": 8, "harness:fake_provider": 18,
		"store": 39, "harness:provider_handover": 2, "harness:proxy_start": 1,
		"harness:rule_sweep_hold": 2, "harness:fault_injector": 1,
		"harness:configure_historical_store": 4, "harness:file_inspect": 1,
		"harness:migration_snapshot_inspect": 1, "harness:store_record_replace_member": 7,
		"harness:store_record_members": 7, "harness:store_record_digest": 2,
		"harness:seat_entry_check": 2,
	}
	if len(got) != 119 || !maps.Equal(histogram, wantHistogram) {
		t.Errorf("pending count %d, reason counts %v", len(got), histogram)
	}
}

const (
	rehearsalStep = `{"harness":{"action":"rule_sweep_hold","args":{"hold":true}}}`
	failStep      = `{"harness":{"action":"test_failure"}}`
)

func registryVector(t *testing.T, id string, steps ...string) model.Vector {
	t.Helper()
	return model.Vector{ID: id, Steps: testSteps(t, "["+strings.Join(steps, ",")+"]")}
}

func runRegistryVectors(t *testing.T, ctx context.Context, reg *registry, vectors ...model.Vector) Report {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	t.Setenv("TEMP", tmp)
	pkg := selfTestPackage(t)
	pkg.Suites = []*model.Suite{{Vectors: vectors}}
	opts := Options{CLI: fakeCLI, ListenHost: "127.0.0.1"}
	return runWithRegistry(ctx, pkg, opts, reg)
}

func registryReason(t *testing.T, reg *registry, chain []*model.Fixture, v *model.Vector, goos, want string) {
	t.Helper()
	reason, pending := preflightWith(reg, chain, v, Managed, goos)
	if reason != want || pending != (want != "") {
		t.Fatalf("preflight = %q, %t, want %q", reason, pending, want)
	}
}

func TestDefaultRegistryLiftsRegistered(t *testing.T) {
	v := registryVector(t, "rehearsal", rehearsalStep)
	reg := builtinRegistry()
	registryReason(t, reg, nil, &v, "linux", "harness:rule_sweep_hold")
	calls := 0
	reg.add(registration{name: "rule_sweep_hold", handler: func(context.Context, *executor, model.Step, []byte, string) error {
		calls++
		return nil
	}})
	registryReason(t, reg, nil, &v, "linux", "")
	report := runRegistryVectors(t, t.Context(), reg, v)
	if calls != 1 || report.Passed != 1 {
		t.Fatalf("handler ran %d times, report %+v", calls, report)
	}
}

func TestUnregisteredActionPending(t *testing.T) {
	const unknown = `{"harness":{"action":"not_registered"}}`
	reg := builtinRegistry()
	t.Run("fixture", func(t *testing.T) {
		chain := []*model.Fixture{{Steps: registryVector(t, "fixture", unknown).Steps}}
		registryReason(t, reg, chain, &model.Vector{}, "linux", "harness:not_registered")
	})
	t.Run("vector", func(t *testing.T) {
		v := registryVector(t, "vector", unknown)
		registryReason(t, reg, nil, &v, "linux", "harness:not_registered")
	})
	t.Run("background", func(t *testing.T) {
		v := registryVector(t, "vector", `{"harness":{"action":"background","args":{"steps":[`+unknown+`]}}}`)
		registryReason(t, reg, nil, &v, "linux", "harness:not_registered")
	})
}

func TestRegistryDefaultReasons(t *testing.T) {
	for _, tc := range []struct {
		name, key, raw, goos, reason string
	}{
		{"store", storeKey, `{"store":{}}`, "linux", "store"},
		{"store write", storeWriteKey, `{"store_write":{}}`, "linux", "store"},
		{"relay signal", cliRelayReplyKey, `{"cli":{"signal":{"on":"relay_reply"}}}`, "linux", "harness:relay"},
		{"relay signal on Windows", cliRelayReplyKey, `{"cli":{"signal":{"on":"relay_reply"}}}`, "windows", "harness:relay"},
		{"other signal", "cli:signal_event", `{"cli":{"signal":{"on":"signal_event"}}}`, "linux", "harness:signal_event"},
		{"programs", programsKey, `{"harness":{"action":"write_cli_state","args":{"programs":"fake"}}}`, "linux", "harness:fake_provider"},
		{"plain CLI state", "", `{"harness":{"action":"write_cli_state"}}`, "linux", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reg := builtinRegistry()
			v := registryVector(t, "reason", tc.raw)
			registryReason(t, reg, nil, &v, tc.goos, tc.reason)
			if tc.key != "" {
				reg.add(registration{name: tc.key})
				registryReason(t, reg, nil, &v, tc.goos, "")
			}
		})
	}
}

func TestRegistryDispatchesStoreSteps(t *testing.T) {
	reg := builtinRegistry()
	var calls []string
	for _, key := range []string{storeKey, storeWriteKey} {
		reg.add(registration{name: key, handler: func(_ context.Context, _ *executor, step model.Step, original []byte, pointer string) error {
			if step.Kind != key || step.Label != "bound" || !strings.Contains(string(original), "placeholder") || pointer == "" {
				return errors.New("store handler did not get the substituted step and original location")
			}
			calls = append(calls, key)
			return nil
		}})
	}
	reg.add(registration{name: "test_bind", handler: func(_ context.Context, x *executor, _ model.Step, _ []byte, _ string) error {
		return x.bind("store.label", "bound")
	}})
	v := registryVector(t, "store",
		`{"harness":{"action":"test_bind"}}`,
		`{"store":{},"label":"placeholder","subst":{"/label":"store.label"}}`,
		`{"store_write":{},"label":"placeholder","subst":{"/label":"store.label"}}`)
	report := runRegistryVectors(t, t.Context(), reg, v)
	if report.Passed != 1 || !slices.Equal(calls, []string{storeKey, storeWriteKey}) {
		t.Fatalf("handler calls %v, report %+v", calls, report)
	}
}

func TestRegistryDuplicatePanics(t *testing.T) {
	for _, tc := range []struct {
		key string
		add func(string)
	}{
		{"example", func(key string) {
			reg := builtinRegistry()
			reg.add(registration{name: key})
			reg.add(registration{name: key})
		}},
		{"server_start", func(key string) { register(registration{name: key}) }},
	} {
		t.Run(tc.key, func(t *testing.T) {
			defer func() {
				message, _ := recover().(string)
				if !strings.Contains(message, tc.key) {
					t.Errorf("duplicate panic %q does not name %q", message, tc.key)
				}
			}()
			tc.add(tc.key)
		})
	}
}

func cleanupRegistry(action func(context.Context, *executor) error) *registry {
	reg := builtinRegistry()
	reg.add(registration{name: "rule_sweep_hold", handler: func(ctx context.Context, x *executor, _ model.Step, _ []byte, _ string) error {
		return action(ctx, x)
	}})
	reg.add(registration{name: "test_failure", handler: func(context.Context, *executor, model.Step, []byte, string) error {
		return errors.New("test step failed")
	}})
	return reg
}

func TestCleanupReverseOrder(t *testing.T) {
	var order []int
	reg := cleanupRegistry(func(_ context.Context, x *executor) error {
		for i := 1; i <= 3; i++ {
			x.cleanup(func() error {
				order = append(order, i)
				return nil
			})
		}
		return nil
	})
	report := runRegistryVectors(t, t.Context(), reg, registryVector(t, "cleanup", rehearsalStep))
	if report.Passed != 1 || !slices.Equal(order, []int{3, 2, 1}) {
		t.Fatalf("cleanup order %v, report %+v", order, report)
	}
}

func TestCleanupRunsOnFailure(t *testing.T) {
	calls := [2]int{}
	reg := cleanupRegistry(func(_ context.Context, x *executor) error {
		for i := range calls {
			x.cleanup(func() error {
				calls[i]++
				return nil
			})
		}
		return nil
	})
	report := runRegistryVectors(t, t.Context(), reg, registryVector(t, "cleanup", rehearsalStep, failStep))
	if calls != [2]int{1, 1} || report.Failed != 1 || !strings.HasSuffix(report.Results[0].Reason, "test step failed") {
		t.Fatalf("cleanup calls %v, report %+v", calls, report)
	}
}

func TestStepOutcomesReportRedactedReasons(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	const sentinel = "synthetic-secret-marker"
	started := make(chan struct{})
	reg := cleanupRegistry(func(_ context.Context, x *executor) error {
		<-started
		if err := x.bindSecret("test.secret", sentinel); err != nil {
			return err
		}
		return errors.New("slot " + sentinel + " differs")
	})
	reg.add(registration{name: "wait_for_cancel", handler: func(ctx context.Context, _ *executor, _ model.Step, _ []byte, _ string) error {
		close(started)
		<-ctx.Done()
		return nil
	}})

	type stepOutcome struct{ id, pointer, outcome, reason string }
	var outcomes []stepOutcome
	var mu sync.Mutex
	x := &executor{
		vectorID: "vector", ctx: ctx, cancel: cancel, reg: reg, groups: make(map[string]*backgroundGroup),
		stepOutcome: func(id, pointer, outcome, reason string) {
			mu.Lock()
			defer mu.Unlock()
			outcomes = append(outcomes, stepOutcome{id, pointer, outcome, reason})
		},
	}
	x.vars.seed(nil)
	const group = `{"harness":{"action":"background","args":{"name":"worker","steps":[{"harness":{"action":"wait_for_cancel"}}]}}}`
	vector := registryVector(t, "vector", group, rehearsalStep)
	err := x.runSteps(ctx, vector.Steps, nil, "/vectors/0")
	cancel()
	x.background.Wait()
	if err == nil {
		t.Fatal("expected foreground failure")
	}
	want := map[stepOutcome]bool{
		{"vector", "/vectors/0/steps/0", "passed", ""}:                                        true,
		{"vector", "/vectors/0/steps/1", "failed", "slot <secret> differs"}:                   true,
		{"vector", "/vectors/0/steps/0/harness/args/steps/0", "failed", "execution canceled"}: true,
	}
	for _, event := range outcomes {
		if strings.Contains(event.reason, sentinel) {
			t.Fatal("step diagnostic exposed secret marker")
		}
		if !want[event] {
			t.Errorf("unexpected step outcome: %+v", event)
		}
		delete(want, event)
	}
	if len(want) != 0 {
		t.Errorf("missing step outcomes: %v", want)
	}
}

func TestCleanupRunsOnCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	started := make(chan struct{})
	reg := cleanupRegistry(func(stepCtx context.Context, _ *executor) error {
		close(started)
		<-stepCtx.Done()
		return stepCtx.Err()
	})
	var workspace string
	seen := [2]int{}
	reg.add(registration{name: "prepare_cleanup", handler: func(_ context.Context, x *executor, _ model.Step, _ []byte, _ string) error {
		workspace = x.tmp
		for i, name := range []string{"first", "second"} {
			path := filepath.Join(workspace, name)
			if err := os.WriteFile(path, nil, 0600); err != nil {
				return err
			}
			x.cleanup(func() error {
				if _, err := os.Stat(path); err == nil {
					seen[i]++
				}
				return nil
			})
		}
		return nil
	}})
	v := registryVector(t, "cleanup", `{"harness":{"action":"prepare_cleanup"}}`, rehearsalStep)
	canceled := make(chan bool, 1)
	go func() {
		select {
		case <-started:
			cancel()
			canceled <- true
		case <-ctx.Done():
			canceled <- false
		}
	}()
	report := runRegistryVectors(t, ctx, reg, v)
	if !<-canceled {
		t.Fatal("test did not cancel during the blocked step")
	}
	if report.Failed != 1 || report.Results[0].Reason != "execution canceled" || seen != [2]int{1, 1} {
		t.Fatalf("files seen by cleanups: %v, report %+v", seen, report)
	}
	if _, err := os.Stat(workspace); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("workspace still present: %v", err)
	}
}

func TestCleanupErrorFailsPassingVector(t *testing.T) {
	calls := 0
	reg := cleanupRegistry(func(_ context.Context, x *executor) error {
		x.cleanup(func() error {
			calls++
			return nil
		})
		x.cleanup(func() error { return errors.New("internal detail") })
		return nil
	})
	report := runRegistryVectors(t, t.Context(), reg,
		registryVector(t, "passing", rehearsalStep),
		registryVector(t, "failing", rehearsalStep, failStep),
	)
	if calls != 2 || report.Failed != 2 || report.Results[0].Reason != "part cleanup failed" ||
		!strings.HasSuffix(report.Results[1].Reason, "test step failed") {
		t.Fatalf("cleanup calls %d, report %+v", calls, report)
	}
}

func TestStateOncePerVector(t *testing.T) {
	var initialized atomic.Int32
	values := make(chan *int, 6)
	reg := cleanupRegistry(func(_ context.Context, x *executor) error {
		value := x.state("part", func() any {
			initialized.Add(1)
			return new(int)
		})
		values <- value.(*int)
		return nil
	})
	group := `{"harness":{"action":"background","args":{"name":"part","steps":[` + rehearsalStep + `]}}}`
	report := runRegistryVectors(t, t.Context(), reg,
		registryVector(t, "first", group, rehearsalStep, rehearsalStep),
		registryVector(t, "second", group, rehearsalStep, rehearsalStep),
	)
	if report.Passed != 2 || initialized.Load() != 2 || len(values) != 6 {
		t.Fatalf("initialized %d times, observed %d values, report %+v", initialized.Load(), len(values), report)
	}
	first, second := <-values, <-values
	third := <-values
	fourth, fifth, sixth := <-values, <-values, <-values
	if first != second || first != third || fourth != fifth || fourth != sixth || first == fourth {
		t.Fatal("state was not shared within each vector and isolated between vectors")
	}
}

func TestPromiseResolvesAfterLookupStarts(t *testing.T) {
	for _, tc := range []struct {
		name string
		bind func(*variables)
	}{
		{"commit", func(v *variables) { v.commit(map[string]match.Value{"future": {V: "bound"}}) }},
		{"commit session", func(v *variables) { v.commitSession(map[string]match.Value{"future": {V: "bound"}}, nil) }},
		{"bind secret", func(v *variables) { v.bindSecret("future", "bound") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var vars variables
				vars.seed(nil)
				vars.wait = 200 * time.Millisecond
				vars.promise("future")
				done := make(chan struct{})
				go func() {
					defer close(done)
					value, err := vars.Lookup("future")
					if err != nil || value.V != "bound" {
						t.Errorf("lookup = %v, %v", value, err)
					}
				}()
				synctest.Wait()
				tc.bind(&vars)
				<-done
			})
		})
	}
}

func TestPromiseTimesOut(t *testing.T) {
	checkPromiseTimeout(t, "future")
}

func TestPromisedSecretNameNotMinted(t *testing.T) {
	checkPromiseTimeout(t, "actor.bearer")
}

func checkPromiseTimeout(t *testing.T, name string) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		var vars variables
		vars.seed(nil)
		vars.wait = 200 * time.Millisecond
		vars.promise(name)
		_, err := vars.Lookup(name)
		if err == nil || err.Error() != "variable not bound in time" {
			t.Fatalf("lookup error = %v", err)
		}
	})
}

func TestPromiseFailIsValueFree(t *testing.T) {
	const sentinel = "private fixture value"
	synctest.Test(t, func(t *testing.T) {
		var vars variables
		vars.seed(nil)
		vars.promise("future")
		result := make(chan error, 1)
		go func() {
			_, err := vars.Lookup("future")
			result <- err
		}()
		synctest.Wait()
		vars.fail("future", "instructions malformed")
		vars.bindSecret("future", sentinel)
		if err := <-result; err == nil || err.Error() != "instructions malformed" {
			t.Errorf("lookup error = %v", err)
		}
	})

	reg := cleanupRegistry(func(_ context.Context, x *executor) error {
		x.vars.promise("future")
		x.vars.fail("future", "instructions malformed")
		x.cleanup(func() error {
			x.bindSecret("future", sentinel)
			return nil
		})
		return nil
	})
	waitStep := `{"harness":{"action":"wait","args":{"seconds":0}},"subst":{"/harness/args/seconds":"future"}}`
	report := runRegistryVectors(t, t.Context(), reg, registryVector(t, "promise", rehearsalStep, waitStep))
	if report.Failed != 1 || !strings.HasSuffix(report.Results[0].Reason, ": instructions malformed") {
		t.Fatalf("unexpected promise failure report: %+v", report)
	}
}

func TestPromiseCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var vars variables
		vars.seed(nil)
		done := make(chan struct{})
		vars.done = done
		vars.promise("future")
		result := make(chan error, 1)
		started := time.Now()
		go func() {
			_, err := vars.Lookup("future")
			result <- err
		}()
		synctest.Wait()
		close(done)
		if err := <-result; err == nil || err.Error() != "execution canceled" || time.Since(started) >= vars.wait {
			t.Fatalf("lookup error = %v after %v", err, time.Since(started))
		}
	})
}

func TestPromiseWaitIsTenSeconds(t *testing.T) {
	var vars variables
	vars.seed(nil)
	if promiseWait != 10*time.Second || vars.wait != promiseWait {
		t.Fatalf("promise bound is %v, seeded bound is %v", promiseWait, vars.wait)
	}
}

func TestBindSecretRedacted(t *testing.T) {
	const sentinel = "private fixture value"
	var vars variables
	vars.seed(nil)
	vars.bindSecret("plain.value", sentinel)
	if got := vars.redact("detail: " + sentinel); got != "detail: <secret>" {
		t.Fatal("explicit secret was not redacted")
	}
	reg := cleanupRegistry(func(_ context.Context, x *executor) error {
		x.bindSecret("plain.value", sentinel)
		return errors.New("detail: " + sentinel)
	})
	report := runRegistryVectors(t, t.Context(), reg, registryVector(t, "redaction", rehearsalStep))
	if report.Failed != 1 || !strings.HasSuffix(report.Results[0].Reason, "detail: <secret>") ||
		strings.Contains(report.Results[0].Reason, sentinel) {
		t.Fatal("vector failure did not redact the explicitly bound secret")
	}
}
