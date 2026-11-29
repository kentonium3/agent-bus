package main

import (
	"bytes"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"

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
