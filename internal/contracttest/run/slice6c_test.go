package run

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

func TestSlice6cClosedFixtureArguments(t *testing.T) {
	x := installTestExecutor(t)
	for _, test := range []struct {
		name, action, raw, reason string
	}{
		{"fixture unknown field", "install_fixture", `{"kind":"repair_unsafe","install_root":"install","mode":"bad"}`, "invalid install_fixture arguments"},
		{"fixture wrong branch", "install_fixture", `{"kind":"repair_unsafe","install_root":"install","root":"bus"}`, "fixture field"},
		{"whole removal is unavailable", "install_fixture", `{"kind":"partial_remove","install_root":"install","scope":"install","approval":"test","command":"test","root":"bus"}`, "fixture kind or scope"},
		{"missing command binding", "install_fixture", `{"kind":"partial_remove","install_root":"install","scope":"suite","approval":"test","root":"bus"}`, "fixture field"},
		{"command unknown field", "install_command", `{"operation":"install.apply","code":"ok","env":{}}`, "invalid install_command arguments"},
		{"unknown phase", "run_until_marker", `{"phase":"unknown","argv":["agent-bus","install","apply","--install-root","install"],"marker":"install/releases/id/stall.pid","into":"out"}`, "invalid stall phase"},
		{"escaped marker", "run_until_marker", `{"argv":["agent-bus","install","apply","--install-root","install"],"marker":"../stall.pid","into":"out"}`, "parent segment"},
		{"different install marker", "run_until_marker", `{"argv":["agent-bus","install","apply","--install-root","install"],"marker":"other/releases/id/stall.pid","into":"out"}`, "outside the requested install"},
		{"unguarded binary probe", "run_until_marker", `{"phase":"binary_probe","argv":["agent-bus","install","apply","--install-root","install"],"marker":"install/releases/id/stall.pid","into":"out"}`, "guarded rootless apply"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := runSlice5Step(t, x, installTestStep(t, test.action, json.RawMessage(test.raw)))
			if err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("expected %q, got %v", test.reason, err)
			}
		})
	}
}

func TestSlice6cInstallCommandLiteralSpelling(t *testing.T) {
	for _, test := range []struct {
		windows     bool
		input, path string
	}{
		{false, `'/example/owner'\''s space/bin' 'install' 'apply'`, "/example/owner's space/bin"},
		{true, `& 'C:\owner''s space\bin' 'install' 'apply'`, `C:\owner's space\bin`},
		{true, `& 'C:\owner’’s space\bin' 'install' 'apply'`, `C:\owner’s space\bin`},
	} {
		got, err := splitInstallCommand(test.input, test.windows)
		if err != nil || !reflect.DeepEqual(got, []string{test.path, "install", "apply"}) {
			t.Fatal("literal quoting did not round trip")
		}
		if _, err := splitInstallCommand(test.input+" | 'other'", test.windows); err == nil {
			t.Fatal("displayed command accepted shell syntax")
		}
	}
}

func TestSlice6cRetainedFixtureInstaller(t *testing.T) {
	x := installTestExecutor(t)
	const install = "install"
	contents := []byte("fixture executable")
	digest := sha256.Sum256(contents)
	dir := filepath.Join(install, "installer", fmt.Sprintf("%x", digest[:6]))
	for _, parent := range []string{install, filepath.Dir(dir), dir} {
		if err := x.makePrivateWorkspaceDir(parent); err != nil {
			t.Fatal(err)
		}
	}
	relative := filepath.Join(dir, releaseExecutable())
	if err := x.writePrivateWorkspaceFile(relative, contents); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(x.tmp, relative)
	if runtime.GOOS != "windows" {
		if _, err := x.retainedFixtureInstaller(install); err == nil {
			t.Fatal("accepted a non-executable installer")
		}
		if err := os.Chmod(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := x.retainedFixtureInstaller(install); err != nil || got != path {
		t.Fatalf("retainedFixtureInstaller() = %q, %v, want %q", got, err, path)
	}
}

func TestSlice6cInstallReplyUsesAllocationRuntime(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG_RUNTIME_DIR binding is Linux-specific")
	}
	x, allocation := serviceTestAllocation(t, &fakeServiceManager{})
	allocation.runtimeDir = "/example/allocated-runtime"
	x.schemas = func(string, []byte) error { return nil }
	binary := filepath.Join(x.tmp, "check-runtime")
	script := `#!/bin/sh
test "$XDG_RUNTIME_DIR" = /example/allocated-runtime || exit 1
printf '{"operation":"%s.%s","code":"ok","data":{}}\n' "$1" "$2"
`
	if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	installRoot := filepath.Join(x.tmp, "install")
	for _, test := range []struct {
		name, operation string
		argv            []string
	}{
		{
			name:      "status replay",
			operation: "install.apply",
			argv:      []string{"install", "apply", "--install-root", installRoot, "--approve", "fixture", "--yes"},
		},
		{
			name:      "scoped removal preview",
			operation: "install.remove",
			argv:      []string{"install", "remove", "--install-root", installRoot, "--root", filepath.Join(x.tmp, "suite")},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := x.installReply(t.Context(), "operator", binary, test.operation, test.argv, "ok"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSlice6cFreshFromJournal(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	const otherID = "abcdef0123456789abcdef0123456789"
	const intent = "2026-12-01T18:00:04.001Z"
	const before = "2026-12-01T18:00:04.000Z"
	for _, test := range []struct {
		name, outcome, started string
		fresh                  bool
	}{
		{"different ID", "prior_run:" + otherID, intent, true},
		{"same ID", "prior_run:" + id, intent, false},
		{"missing prefix", id, intent, false},
		{"missing ID", "prior_run:", intent, false},
		{"invalid ID", "prior_run:invalid", intent, false},
		{"graceful stop", "prior_run:none", intent, true},
		{"older than intent", "prior_run:none", before, false},
		{"invalid start time", "prior_run:none", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			journal := map[string]any{"steps": []any{
				map[string]any{"bus_root": "/suite", "name": "controller_starting", "outcome": "prior_run:" + otherID},
				map[string]any{"bus_root": "/suite", "name": "controller_starting", "outcome": test.outcome, "at": intent},
				map[string]any{"bus_root": "/other", "name": "controller_starting", "outcome": "prior_run:" + otherID},
			}}
			run := &service.RunRecord{RunID: id, StartedAt: test.started}
			if got := freshFromJournal(journal, "/suite", run); got != test.fresh {
				t.Fatalf("freshFromJournal() = %t, want %t", got, test.fresh)
			}
		})
	}
}

func TestSlice6cBoundsSuitePathsAndEvidence(t *testing.T) {
	x := installTestExecutor(t)
	for _, dir := range []string{"install", "suite-a", "suite-b"} {
		if err := x.makePrivateWorkspaceDir(dir); err != nil {
			t.Fatal(err)
		}
	}
	roots, err := x.installRoots(installInspectArgs{Roots: map[string]string{"a": "suite-a", "b": "suite-b"}})
	if err != nil || roots["a"] == roots["b"] {
		t.Fatal("distinct suite roots did not resolve")
	}
	if _, err := x.installRoots(installInspectArgs{Roots: map[string]string{"a": "suite-a", "b": roots["a"]}}); err == nil {
		t.Fatal("duplicate suite root accepted")
	}
	if err := platform.SwapPointer(x.tmp, "linked", "suite-a"); err != nil {
		t.Fatal(err)
	}
	if _, err := x.installPath(filepath.Join("linked", "store.db")); err == nil {
		t.Fatal("linked workspace ancestor accepted")
	}
	if err := x.inspectSuites(t.Context(), "install", installInspectArgs{},
		map[string]any{"service_steps": map[string]any{"a": map[string]any{"stop": 0, "start": 0}}}, nil); err == nil {
		t.Fatal("missing named suite binding accepted")
	}

	file := filepath.Join("suite-a", "fixture")
	if err := x.workspace.WriteFile(file, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	check := func(into string, expected any) error {
		return runSlice5Step(t, x, installTestStep(t, "install_inspect", map[string]any{
			"install_root": "install", "into": into, "files": map[string]string{"data": "suite-a"},
			"expect": expected,
		}))
	}
	if err := check("before", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	before := installTestBinding(t, x, "before")
	if err := check("", map[string]any{"same_files_as": before}); err != nil {
		t.Fatal(err)
	}
	if err := x.workspaceChmod("suite-a", 0775); err != nil {
		t.Fatal(err)
	}
	if err := check("", map[string]any{"same_files_as": before}); err == nil || !strings.Contains(err.Error(), "permissions changed") {
		t.Fatal("same-file inspection accepted changed directory permissions")
	}
	if _, err := os.Stat(filepath.Join(roots["a"], "fixture")); err != nil {
		t.Fatal(err)
	}
}
