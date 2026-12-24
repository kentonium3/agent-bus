package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

const recordingNotice = "recording run: not a gate result\n"

func TestRecordFlags(t *testing.T) {
	syntheticRun(t)
	dir := writeSlice1(t, runnable("first"), runnable("second"), osExcluded("excluded"))
	used := t.TempDir()
	if err := os.WriteFile(filepath.Join(used, "old"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	fresh := func() string { return filepath.Join(t.TempDir(), "recording") }
	base := []string{"--bin", "candidate", "--select", "all-ci"}
	for _, tc := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"only without record", []string{"--only", "first"}, 2, "--only requires --record"},
		{"empty record", []string{"--record", ""}, 2, "--record requires a directory"},
		{"empty only", []string{"--record", fresh(), "--only", ""}, 2, `unknown vector ""`},
		{"unknown id", []string{"--record", fresh(), "--only", "first,third"}, 2, `unknown vector "third"`},
		{"record with result file", []string{"--record", fresh(), "--shard", "1/1", "--logical-time", "--secondary-bin", "a", "--secondary-format4-bin", "b",
			"--require-zero-gaps", "--result-file", filepath.Join(t.TempDir(), "result.json")}, 2, "--record cannot be combined with --result-file"},
		{"only with shard", []string{"--record", fresh(), "--only", "first", "--shard", "1/1"}, 2, "--only cannot be combined with --shard"},
		{"used directory", []string{"--record", used}, 1, "not empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner := (&fakeRunner{}).install(t)
			code, stdout, stderr := gateOutput(slices.Concat(base, tc.args, []string{dir})...)
			if code != tc.code || !strings.Contains(stderr, tc.want) || len(runner.calls) != 0 {
				t.Errorf("code %d, calls %v, stdout %q, stderr %q", code, runner.calls, stdout, stderr)
			}
		})
	}
}

// The fake runner writes no recording, so a gate that ignored a missing one
// would report success here.
func TestRecordingRun(t *testing.T) {
	dir := writeSlice1(t, runnable("first"), runnable("second"))
	runner := (&fakeRunner{}).install(t)
	out := filepath.Join(t.TempDir(), "recording")
	code, stdout, stderr := gateOutput("--bin", "candidate", "--record", out, "--only", "second", dir)
	if len(runner.calls) != 1 || !slices.Equal(runner.calls[0], []string{"second"}) {
		t.Fatalf("calls = %v", runner.calls)
	}
	if !strings.Contains(stdout, recordingNotice) {
		t.Errorf("stdout = %q", stdout)
	}
	if code != 1 || !strings.Contains(stderr, "incomplete recordings: second") {
		t.Errorf("code %d, stderr %q", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(out, "run.json")); err != nil {
		t.Error(err)
	}
}

func TestOrdinaryRunHasNoRecorder(t *testing.T) {
	(&fakeRunner{}).install(t)
	inner := runVectors
	runVectors = func(ctx context.Context, pkg *model.Package, opts run.Options) run.Report {
		if opts.Recorder != nil {
			t.Error("a gate run got a recorder")
		}
		return inner(ctx, pkg, opts)
	}
	code, stdout, stderr := gateOutput("--bin", "candidate", writeSlice1(t, runnable("first")))
	if code != 0 || strings.Contains(stdout, "recording") {
		t.Errorf("code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}
