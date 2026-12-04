package install

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const migrateOperation = "controller.migrate"

func TestControllerMigratePassThrough(t *testing.T) {
	ctx := t.Context()
	root := filepath.Join("example", "root")
	snapshotPath := "/example/snapshots/backup"
	want := contract.Result{Code: contract.CodeOK, Data: struct {
		Root string `json:"root"`
		migrate.Result
	}{root, migrate.Result{
		FromVersion: 1, ToVersion: 3, Snapshot: &snapshotPath,
		Steps: []migrate.AppliedStep{
			{From: 1, To: 2, Name: "first", GenerationBefore: 3, GenerationAfter: 4},
			{From: 2, To: 3, Name: "second", GenerationBefore: 4, GenerationAfter: 5},
		},
	}}}
	for _, wantErr := range []error{nil, errors.New("migration failed")} {
		calls := 0
		handler := ControllerMigrate(func(gotCtx context.Context, gotRoot string) (contract.Result, error) {
			calls++
			if gotCtx != ctx || gotRoot != root {
				t.Error("run did not receive the original context and root")
			}
			return want, wantErr
		})
		got, err := handler(ctx, map[string]string{"root": root}, nil)
		if calls != 1 || err != wantErr ||
			!bytes.Equal(contract.Envelope(migrateOperation, got), contract.Envelope(migrateOperation, want)) {
			t.Fatalf("run changed its result or error, calls=%d, err=%v", calls, err)
		}
	}
}

func TestPlanSteps(t *testing.T) {
	steps := []migrate.Step{{From: 1, To: 2, Name: "first"}, {From: 2, To: 3, Name: "second"}}
	for _, tc := range []struct {
		name           string
		format, binary int
		steps          []migrate.Step
		want           []plannedStep
		code           contract.Code
	}{
		{"both", 1, 3, steps, []plannedStep{{1, 2, "first"}, {2, 3, "second"}}, ""},
		{"last", 2, 3, steps, []plannedStep{{2, 3, "second"}}, ""},
		{"first", 1, 2, steps, []plannedStep{{1, 2, "first"}}, ""},
		{"current", 3, 3, steps, []plannedStep{}, ""},
		{"newer", 4, 3, steps, nil, contract.CodeMigrationRequired},
		{"invalid", 0, 3, steps, nil, contract.CodeMigrationRequired},
		{"gap", 1, 3, steps[1:], nil, contract.CodeInternalError},
		{"truncated", 1, 3, steps[:1], nil, contract.CodeInternalError},
		{"nonadjacent", 1, 3, []migrate.Step{{From: 1, To: 3}}, nil, contract.CodeInternalError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := planSteps(tc.format, tc.binary, tc.steps)
			if tc.code != "" {
				var refusal *contract.Refusal
				if !errors.As(err, &refusal) || refusal.Code != tc.code {
					t.Fatalf("expected %s, got %v", tc.code, err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("plan = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestControllerMigratePlan(t *testing.T) {
	root := configuredMigrationRoot(t)
	path := filepath.Join(root, "store.db")
	before := snapshot(t, path)
	// Reporting must coexist with another reader holding the shared root lock.
	unlock, err := platform.LockWithin(filepath.Join(root, platform.StoreLockFile), true, 0)
	migrateReportMust(t, err)
	t.Cleanup(func() { migrateReportMust(t, unlock()) })
	assertMigrationReport(t, root, "plan", contract.CodeUnchanged, currentMigrationPlan(root))
	requireUnchanged(t, path, before)
}

func TestControllerMigratePlanRegistry(t *testing.T) {
	if storage.CurrentFormat != 1 {
		t.Skip("the format-1 synthetic step would overlap a production step")
	}
	// Register in a fresh copy of this test binary to isolate the global registry.
	const child = "migration-registry-child"
	if os.Args[len(os.Args)-1] != child {
		executable, err := os.Executable()
		migrateReportMust(t, err)
		cmd := exec.CommandContext(t.Context(), executable, "-test.run=^TestControllerMigratePlanRegistry$", "--", child)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("registry test failed: %v\n%s", err, output)
		}
		return
	}
	root := configuredMigrationRoot(t)
	migrateReportMust(t, migrate.Register(migrate.Step{From: 1, To: 2, Name: "synthetic",
		Apply: func(*storage.Tx) error {
			t.Error("planning applied a step")
			return nil
		},
	}))
	assertMigrationReport(t, root, "plan", contract.CodeUnchanged, currentMigrationPlan(root))
}

func TestControllerMigrateReportRefusals(t *testing.T) {
	root := configuredMigrationRoot(t)
	unlock, err := storage.LockRoot(root)
	migrateReportMust(t, err)
	t.Cleanup(func() { migrateReportMust(t, unlock()) })
	missing := filepath.Join(t.TempDir(), "absent")
	incomplete := filepath.Join(t.TempDir(), "incomplete")
	migrateReportMust(t, platform.CreateOwnerOnlyDir(incomplete))
	handler := ControllerMigrate(nil)
	for _, mode := range []string{"plan", "journal"} {
		_, err := handler(t.Context(), map[string]string{"root": root, mode: "true"}, nil)
		requireRefusal(t, err, contract.CodeBusy, nil)
		if !errors.Is(err, storage.ErrServerRunning) {
			t.Fatalf("%s did not preserve the storage lock error", mode)
		}
		for _, absent := range []string{missing, incomplete} {
			_, err := handler(t.Context(), map[string]string{"root": absent, mode: "true"}, nil)
			requireRefusal(t, err, contract.CodeRootNotFound, nil)
			var refusal *contract.Refusal
			digest := sha256.Sum256([]byte(absent))
			if !errors.As(err, &refusal) || refusal.Scope == nil || refusal.Scope.RootSHA256 != hex.EncodeToString(digest[:]) {
				t.Fatalf("%s did not return the root digest", mode)
			}
		}
		_, err = handler(t.Context(), map[string]string{mode: "true"}, nil)
		requireRefusal(t, err, contract.CodeUsageInvalid, nil)
	}
	requireMissing(t, missing)
	requireMissing(t, filepath.Join(incomplete, platform.StoreLockFile))
	_, err = handler(t.Context(), map[string]string{"root": root, "plan": "true", "journal": "true"}, nil)
	requireRefusal(t, err, contract.CodeUsageInvalid, nil)
}

func TestControllerMigrateJournal(t *testing.T) {
	root := configuredMigrationRoot(t)
	path := filepath.Join(root, "store.db")
	before := snapshot(t, path)
	assertMigrationReport(t, root, "journal", contract.CodeOK, map[string]any{"root": root, "rows": []any{}})
	requireUnchanged(t, path, before)

	const started = "2026-01-01T00:00:00.000Z"
	finished := "2026-01-01T00:00:01.000Z"
	applied := storage.MigrationView{
		Sequence: 2, FromVersion: 1, ToVersion: 2, GenerationBefore: 1, GenerationAfter: 2,
		StartedAt: started, FinishedAt: &finished, Result: "applied",
	}
	failed := storage.MigrationView{
		Sequence: 10, FromVersion: 2, ToVersion: 3, GenerationBefore: 2,
		StartedAt: started, Result: "failed",
	}
	func() {
		store, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
		migrateReportMust(t, err)
		defer func() { migrateReportMust(t, store.Close()) }()
		for _, row := range []storage.MigrationView{failed, applied} {
			// Marshal the ASCII-keyed fixture in canonical key order for raw storage.
			raw, err := json.Marshal(map[string]any{
				"schema_version": 1, "id": row.Result, "revision": 1, "generation": row.GenerationBefore,
				"created_at": started, "updated_at": started, "last_change": map[string]any{
					"by": "command", "name": migrateOperation, "actor": nil,
				},
				"from_version": row.FromVersion, "to_version": row.ToVersion, "snapshot": "/example/snapshots/backup",
				"generation_before": row.GenerationBefore, "generation_after": row.GenerationAfter,
				"started_at": row.StartedAt, "finished_at": row.FinishedAt, "result": row.Result,
			})
			migrateReportMust(t, err)
			migrateReportMust(t, store.Put("storage", "migrations", []any{row.Sequence}, raw))
		}
	}()
	before = snapshot(t, path)
	assertMigrationReport(t, root, "journal", contract.CodeOK, map[string]any{
		"root": root, "rows": []storage.MigrationView{applied, failed},
	})
	requireUnchanged(t, path, before)
}

func currentMigrationPlan(root string) map[string]any {
	return map[string]any{
		"root": root, "from_version": storage.CurrentFormat, "to_version": storage.CurrentFormat, "pending": []any{},
	}
}

func configuredMigrationRoot(t *testing.T) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	migrateReportMust(t, err)
	root := filepath.Join(parent, "controller")
	configure := ControllerConfigureWithHosted(migrate.Families(), nil, CheckHostedTarget)
	_, err = configure(t.Context(), controllerOptions(root), nil)
	migrateReportMust(t, err)
	return root
}

func assertMigrationReport(t *testing.T, root, mode string, code contract.Code, want any) {
	t.Helper()
	got, err := ControllerMigrate(nil)(t.Context(), map[string]string{"root": root, mode: "true"}, nil)
	migrateReportMust(t, err)
	if got.Code != code {
		t.Fatalf("%s code = %s, want %s", mode, got.Code, code)
	}
	compiler := jsonschema.NewCompiler()
	for _, path := range []string{
		"slice-1-contracts/schemas/common.schema.json",
		"slice-1-contracts/schemas/envelope.schema.json",
		"slice-5-contracts/schemas/cli/controller.migrate.response.schema.json",
	} {
		raw, err := os.ReadFile("../../docs/design/" + path)
		migrateReportMust(t, err)
		document, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		migrateReportMust(t, err)
		migrateReportMust(t, compiler.AddResource(document.(map[string]any)["$id"].(string), document))
	}
	schema, err := compiler.Compile("urn:agent-bus:contract:cli.controller.migrate.response:2")
	migrateReportMust(t, err)
	envelope, err := jsonschema.UnmarshalJSON(bytes.NewReader(contract.Envelope(migrateOperation, got)))
	migrateReportMust(t, err)
	migrateReportMust(t, schema.Validate(envelope))

	raw, err := json.Marshal(want)
	migrateReportMust(t, err)
	wantData, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	migrateReportMust(t, err)
	if data := envelope.(map[string]any)["data"]; !reflect.DeepEqual(data, wantData) {
		t.Fatalf("%s data = %#v, want %#v", mode, data, wantData)
	}
}

func migrateReportMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestControllerMigrateMissingRelativeRootDigest(t *testing.T) {
	t.Chdir(t.TempDir())
	sep := string(filepath.Separator)
	given := "." + sep + "uncreated" + sep + ".." + sep + "missing"
	want := fmt.Sprintf("%x", sha256.Sum256([]byte(given)))
	for _, mode := range []string{"plan", "journal"} {
		_, err := ControllerMigrate(nil)(t.Context(), map[string]string{"root": given, mode: "true"}, nil)
		refusal := assertReleaseRefusal(t, err, contract.CodeRootNotFound)
		if refusal.Scope == nil || refusal.Scope.RootSHA256 != want {
			t.Fatalf("%s scope = %+v, want literal operand digest %s", mode, refusal.Scope, want)
		}
	}
}
