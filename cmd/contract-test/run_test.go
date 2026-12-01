package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

func TestRunUsageErrors(t *testing.T) {
	pkg := filepath.Join("..", "..", "internal", "contracttest", "run", "testdata", "pkg")
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"both targets", []string{"--cli", "agent-bus", "--server", "https://bus.example.test:1", pkg}, "mutually exclusive"},
		{"standalone listen host", []string{"--listen-host", "localhost", pkg}, "requires --cli"},
		{"standalone secondary", []string{"--secondary-bin", "format-2", pkg}, "--secondary-bin requires --cli"},
		{"server with secondary", []string{"--server", "https://bus.example.test:8443", "--secondary-bin", "format-2", pkg}, "--secondary-bin requires --cli"},
		{"empty secondary", []string{"--cli", "agent-bus", "--secondary-bin", "", pkg}, "--secondary-bin requires a path"},
		{"two positionals", []string{pkg, pkg}, "usage:"},
		{"unknown vector", []string{"--only", "missing-vector", pkg}, "missing-vector"},
		{"not TLS", []string{"--server", "http://bus.example.test:1", pkg}, "https"},
		{"missing port", []string{"--server", "https://bus.example.test", pkg}, "port"},
		{"missing directory", []string{filepath.Join(pkg, "missing")}, "unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if code := runCommand(tc.args, io.Discard, &stderr); code != 2 {
				t.Errorf("usage exit = %d, want 2", code)
			}
			if !strings.Contains(stderr.String(), tc.want) || !strings.Contains(stderr.String(), runUsage) {
				t.Errorf("unexpected stderr: %s", stderr.String())
			}
		})
	}
}

func TestRunManagedSecondaryBinary(t *testing.T) {
	dir := filepath.Join("..", "..", "docs", "design", "slice-1-contracts")
	const id = "st-format-2-binary-refuses-format-3"
	args := []string{"--cli", "agent-bus", "--secondary-bin", "agent-bus-format-2", "--only", id, dir}
	runner := func(_ context.Context, pkg *model.Package, opts run.Options) run.Report {
		if opts.CLI != "agent-bus" || opts.SecondaryCLI != "agent-bus-format-2" || !slices.Equal(opts.Only, []string{id}) {
			t.Fatalf("runner options = %+v", opts)
		}
		if len(pkg.Index[id]) != 1 {
			t.Fatalf("two-binary vector %q missing from loaded package", id)
		}
		return run.Report{Passed: 1, Total: 1, Results: []run.VectorResult{{ID: id, Outcome: "passed"}}}
	}
	var stdout, stderr bytes.Buffer
	if code := runCommandWithRunner(args, &stdout, &stderr, runner); code != 0 ||
		stdout.String() != "passed "+id+"\npassed=1 failed=0 pending=0 total=1\n" {
		t.Fatalf("run exit = %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}

func TestRunNoTarget(t *testing.T) {
	pkg := filepath.Join("..", "..", "internal", "contracttest", "run", "testdata", "pkg")
	var stdout, stderr bytes.Buffer
	if code := dispatch([]string{"run", pkg}, &stdout, &stderr); code != 0 {
		t.Fatalf("run exit = %d: %s", code, stderr.String())
	}
	lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
	if len(lines) != 15 || lines[14] != "passed=0 failed=0 pending=14 total=14" {
		t.Fatalf("wrong result counts: %s", stdout.String())
	}
	for _, line := range lines[:14] {
		if !strings.HasPrefix(line, "pending ") || !strings.HasSuffix(line, " no-target") {
			t.Errorf("unexpected pending line: %s", line)
		}
	}

	stdout.Reset()
	stderr.Reset()
	args := []string{"--json", "--only", " passing-get, , touch-only ", pkg}
	if code := runCommand(args, &stdout, &stderr); code != 0 {
		t.Fatalf("run --json exit = %d: %s", code, stderr.String())
	}
	data := stdout.Bytes()
	var members map[string]json.RawMessage
	if err := json.Unmarshal(data, &members); err != nil || len(members) != 5 || !bytes.HasSuffix(data, []byte("\n")) {
		t.Fatalf("expected one JSON summary with five members and a newline: %s", data)
	}
	var report run.Report
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatal(err)
	}
	if report.Total != 2 || report.Pending != 2 || report.Total != report.Passed+report.Failed+report.Pending {
		t.Fatalf("unexpected result counts: %+v", report)
	}
	for i, id := range []string{"passing-get", "touch-only"} {
		result := report.Results[i]
		if result.ID != id || result.File == "" || result.Outcome != "pending" || result.Reason != "no-target" {
			t.Errorf("unexpected result: %+v", result)
		}
	}
}

func TestRunRejectsLoadErrors(t *testing.T) {
	base := filepath.Join("..", "..", "internal", "contracttest", "run", "testdata", "pkg")
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(base)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "vectors", "managed.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := runCommand([]string{"--json", dir}, &stdout, &stderr); code != 1 || stdout.Len() != 0 ||
		!strings.Contains(stderr.String(), "vectors/managed.json: load: invalid JSON") {
		t.Fatalf("malformed suite: exit %d, stdout %q, stderr %q", code, &stdout, &stderr)
	}
}

func TestRunPendingWithTarget(t *testing.T) {
	dir := filepath.Join("..", "..", "internal", "contracttest", "run", "testdata", "pkg")
	for _, args := range [][]string{{"--cli", "agent-bus"}, {"--server", "https://bus.example.test:8443"}} {
		t.Run(args[0], func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := append(args, "--only", "rehearsal-pending", "--json", dir)
			if code := runCommand(args, &stdout, &stderr); code != 1 {
				t.Fatalf("pending with target: exit %d, stderr %q", code, &stderr)
			}
			var report run.Report
			if err := json.Unmarshal(stdout.Bytes(), &report); err != nil || report.Pending != 1 || report.Failed != 0 {
				t.Fatalf("expected pending only, got %q", &stdout)
			}
			if len(report.Results) != 1 || report.Results[0].Reason != "harness:rule_sweep_hold" {
				t.Fatalf("unexpected pending results: %+v", report.Results)
			}
		})
	}
}

func TestFrozenRunMatchesIndex(t *testing.T) {
	dir := filepath.Join("..", "..", "docs", "design", "slice-1-contracts")
	pkg, findings := load.Load(dir)
	if len(findings) != 0 || len(pkg.Index) == 0 {
		t.Fatalf("cannot load frozen index: %v", findings)
	}
	var stdout, stderr bytes.Buffer
	if code := runCommand([]string{"--json", dir}, &stdout, &stderr); code != 0 {
		t.Fatalf("frozen run: exit %d, stderr %q", code, &stderr)
	}
	var report run.Report
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Passed != 0 || report.Failed != 0 || report.Pending != len(pkg.Index) || report.Total != len(pkg.Index) {
		t.Errorf("unexpected totals: passed=%d failed=%d pending=%d total=%d", report.Passed, report.Failed, report.Pending, report.Total)
	}
	for _, result := range report.Results {
		if len(pkg.Index[result.ID]) != 1 {
			t.Errorf("unexpected, duplicate, or multiply indexed result %q", result.ID)
		}
		delete(pkg.Index, result.ID)
		if result.Outcome != "pending" || result.Reason != "no-target" {
			t.Errorf("unexpected result: %+v", result)
		}
	}
	for id := range pkg.Index {
		t.Errorf("missing result for indexed vector %q", id)
	}
}
