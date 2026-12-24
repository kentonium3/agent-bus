package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

const migrationID = "st-migrate-format-2"

// writeSlice1 writes a small synthetic package that the real gate can load.
func writeSlice1(t *testing.T, vectors ...string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "slice-1-contracts")
	for _, sub := range []string{"schemas", "vectors"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for name, content := range map[string]string{
		"catalogue.json":    `{}`,
		"contract-tests.md": "",
		"vectors/s.json":    `{"suite":"s","vectors":[` + strings.Join(vectors, ",") + `]}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func runnable(id string) string {
	return fmt.Sprintf(`{"id":%q,"steps":[{"http":{}}]}`, id)
}

// osExcluded declares a step for an OS that does not exist, so it is excluded on every host.
func osExcluded(id string) string {
	return fmt.Sprintf(`{"id":%q,"steps":[{"cli":{"actor":"operator","argv":["x"]},"supported":"os:nowhere"}]}`, id)
}

func harnessGap(id string) string {
	return fmt.Sprintf(`{"id":%q,"steps":[{"harness":{"action":"fault_injector"}}]}`, id)
}

// fakeRunner replaces the managed runner with an in-memory report. Selected
// IDs pass unless outcomes names them; "omit" drops the result.
type fakeRunner struct {
	calls    [][]string
	outcomes map[string]run.VectorResult
	during   func(context.Context)
}

func (f *fakeRunner) install(t *testing.T) *fakeRunner {
	t.Helper()
	previous := runVectors
	t.Cleanup(func() { runVectors = previous })
	runVectors = func(ctx context.Context, _ *model.Package, opts run.Options) run.Report {
		f.calls = append(f.calls, slices.Clone(opts.Only))
		if f.during != nil {
			f.during(ctx)
		}
		var report run.Report
		for _, id := range opts.Only {
			result, ok := f.outcomes[id]
			if !ok {
				result = run.VectorResult{Outcome: "passed"}
			}
			result.ID = id
			switch result.Outcome {
			case "omit":
				continue
			case "passed":
				report.Passed++
			case "failed":
				report.Failed++
			default:
				report.Pending++
			}
			report.Total++
			report.Results = append(report.Results, result)
		}
		return report
	}
	return f
}

func gateOutput(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := gate(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func resultArgs(shard, path, dir string) []string {
	return []string{"--shard", shard, "--result-file", path, "--logical-time",
		"--bin", "candidate", "--secondary-bin", "format2", "--secondary-format4-bin", "format4",
		"--select", "all-ci", "--require-zero-gaps", "--vector-timeout", "10m", dir}
}

func syntheticRun(t *testing.T) {
	t.Helper()
	t.Setenv("GITHUB_SHA", strings.Repeat("a1", 20))
	t.Setenv("GITHUB_RUN_ID", "42")
	t.Setenv("GITHUB_RUN_ATTEMPT", "2")
}

func readResult(t *testing.T, path string) shardResult {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var result shardResult
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
	if bytes.Count(data, []byte("\n")) != 1 || !bytes.HasSuffix(data, []byte("\n")) {
		t.Fatalf("result is not a single line: %q", data)
	}
	return result
}

func assertEntries(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, want) {
		t.Fatalf("directory holds %v, want %v", names, want)
	}
}

func TestShardCLI(t *testing.T) {
	dir := writeSlice1(t, runnable("v-a"), runnable("v-b"), osExcluded("v-c"))

	t.Run("runs only its slot", func(t *testing.T) {
		fake := (&fakeRunner{}).install(t)
		code, stdout, stderr := gateOutput("--bin", "candidate", "--shard", "2/2", dir)
		if code != 0 || !reflect.DeepEqual(fake.calls, [][]string{{"v-b"}}) || !strings.HasPrefix(stdout, "passed (1)\n  v-b\n") {
			t.Fatalf("exit %d, calls %v\nstdout: %s\nstderr: %s", code, fake.calls, stdout, stderr)
		}
	})

	t.Run("exclusion-only slot never invokes the runner", func(t *testing.T) {
		fake := (&fakeRunner{}).install(t)
		code, stdout, stderr := gateOutput("--bin", "candidate", "--shard", "3/3", dir)
		if code != 0 || len(fake.calls) != 0 || !strings.Contains(stdout, "declared OS exclusions (1)\n  v-c — os:"+runtime.GOOS+"\n") ||
			!strings.HasPrefix(stdout, "passed (0)\n") {
			t.Fatalf("exit %d, calls %v\nstdout: %s\nstderr: %s", code, fake.calls, stdout, stderr)
		}
	})

	t.Run("usage errors", func(t *testing.T) {
		usage := func(name string, args ...string) {
			t.Run(name, func(t *testing.T) {
				fake := (&fakeRunner{}).install(t)
				code, stdout, stderr := gateOutput(args...)
				if code != 2 || len(fake.calls) != 0 || stderr == "" || stdout != "" {
					t.Fatalf("exit %d, calls %v\nstdout: %s\nstderr: %s", code, fake.calls, stdout, stderr)
				}
			})
		}
		for _, value := range []string{"", "1", "/2", "1/", "0/1", "1/0", "2/1", "01/2", "1/02", "+1/2", "-1/2", " 1/2", "1/2 ", "1/2/3", "a/b", "1.0/2", "1/99999999999999999999"} {
			usage("syntax "+value, "--bin", "candidate", "--shard", value, dir)
		}
		usage("count beyond active inventory", "--bin", "candidate", "--shard", "1/4", dir)
		usage("http-only selection", "--bin", "candidate", "--shard", "1/1", "--select", "http-only", dir)
		usage("local selection", "--bin", "candidate", "--shard", "1/1", "--select", "all-ci-local", dir)
		other := filepath.Join(filepath.Dir(dir), "slice-4-contracts")
		usage("another package", "--bin", "candidate", "--shard", "1/1", other)

		path := filepath.Join(t.TempDir(), "result.json")
		full := resultArgs("1/1", path, dir)
		for name, flag := range map[string]string{
			"result without shard": "--shard", "result without logical time": "--logical-time",
			"result without format 2": "--secondary-bin", "result without format 4": "--secondary-format4-bin",
			"result without zero gaps": "--require-zero-gaps",
		} {
			at := slices.Index(full, flag)
			width := 2
			if flag == "--logical-time" || flag == "--require-zero-gaps" {
				width = 1
			}
			usage(name, slices.Delete(slices.Clone(full), at, at+width)...)
		}
		usage("empty result path", resultArgs("1/1", "", dir)...)
	})

	t.Run("unsharded gate is unchanged", func(t *testing.T) {
		for _, tc := range []struct {
			selection string
			only      []string
		}{
			{"all-ci", []string{"v-a", "v-b"}},
			{"all-ci-local", []string{"v-a", "v-b"}},
		} {
			fake := (&fakeRunner{}).install(t)
			code, stdout, stderr := gateOutput("--bin", "candidate", "--select", tc.selection, dir)
			want := "passed (2)\n  v-a\n  v-b\nharness gaps (0)\nproduct failures (0)\ndeclared OS exclusions (1)\n  v-c — os:" + runtime.GOOS + "\n"
			if code != 0 || !reflect.DeepEqual(fake.calls, [][]string{tc.only}) || stdout != want || stderr != "" {
				t.Fatalf("%s: exit %d, calls %v\nstdout: %s\nstderr: %s", tc.selection, code, fake.calls, stdout, stderr)
			}
		}
		fake := (&fakeRunner{}).install(t)
		code, stdout, _ := gateOutput("--bin", "candidate", "--select", "http-only", dir)
		if code != 0 || !reflect.DeepEqual(fake.calls, [][]string{{"v-a", "v-b"}}) || !strings.Contains(stdout, "declared OS exclusions (0)\n") {
			t.Fatalf("http-only: exit %d, calls %v\nstdout: %s", code, fake.calls, stdout)
		}
	})
}

func expectationsFor(ids ...string) map[string]expectation {
	expected := map[string]expectation{}
	for _, id := range ids {
		expected[id] = expectation{}
	}
	return expected
}

func slots(t *testing.T, count int, expected map[string]expectation, goos string, weights shardWeights) [][]string {
	t.Helper()
	all := make([][]string, count)
	for slot := 1; slot <= count; slot++ {
		assigned, err := assignShard(shardSpec{slot, count}, expected, goos, weights)
		if err != nil {
			t.Fatal(err)
		}
		for id, want := range assigned {
			if want != expected[id] {
				t.Fatalf("%s: expectation changed to %+v", id, want)
			}
		}
		all[slot-1] = slices.Sorted(maps.Keys(assigned))
	}
	return all
}

func frozenSlice1(t *testing.T) *model.Package {
	t.Helper()
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	pkg, findings := load.Load(filepath.Join(root, "docs/design/slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatalf("load slice 1: %v", findings)
	}
	return pkg
}

func TestShardAssignment(t *testing.T) {
	linux := func(costs map[string]float64) shardWeights {
		return shardWeights{Version: 1, DefaultSeconds: 2, ByOS: map[string]map[string]float64{"linux": costs}}
	}
	for _, tc := range []struct {
		name  string
		count int
		costs map[string]float64
		ids   []string
		want  [][]string
	}{
		{name: "equal costs go by ID, then count, then slot", count: 3,
			ids: []string{"e", "d", "c", "b", "a"}, want: [][]string{{"a", "d"}, {"b", "e"}, {"c"}}},
		{name: "heaviest first, equal sums broken by count", count: 2, costs: map[string]float64{"d": 4},
			ids: []string{"a", "b", "c", "d"}, want: [][]string{{"c", "d"}, {"a", "b"}}},
		// The last two slots tie at 1.6 with three and two vectors.
		{name: "equal sums go to the slot with fewer", count: 2, costs: map[string]float64{"a": 0.9, "b": 0.8, "c": 0.8, "d": 0.6, "e": 0.1, "f": 0.1},
			ids: []string{"a", "b", "c", "d", "e", "f"}, want: [][]string{{"a", "d", "e"}, {"b", "c", "f"}}},
		// In floating point 0.7+0.2 is below 0.9; in tenths they tie and the count decides.
		{name: "sums in tenths", count: 2, costs: map[string]float64{"a": 0.9, "b": 0.7, "c": 0.2, "d": 0.2},
			ids: []string{"a", "b", "c", "d"}, want: [][]string{{"a", "d"}, {"b", "c"}}},
		{name: "unlisted costs two seconds", count: 2, costs: map[string]float64{"z": 3.9},
			ids: []string{"a", "b", "z"}, want: [][]string{{"z"}, {"a", "b"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := slots(t, tc.count, expectationsFor(tc.ids...), "linux", linux(tc.costs)); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("slots = %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("count beyond inventory", func(t *testing.T) {
		if got, err := assignShard(shardSpec{1, 3}, expectationsFor("a", "b"), "linux", linux(nil)); err == nil {
			t.Fatalf("assigned %v", got)
		}
	})

	t.Run("frozen inventory partitions on every OS", func(t *testing.T) {
		pkg := frozenSlice1(t)
		weights, err := loadWeights(embeddedWeights)
		if err != nil {
			t.Fatal(err)
		}
		for goos, counts := range map[string][]int{"windows": {4, 7}, "linux": {3, 1}, "darwin": {2}} {
			expected, err := selectVectors(pkg, "all-ci", goos)
			if err != nil {
				t.Fatal(err)
			}
			ids := slices.Sorted(maps.Keys(expected))
			for _, count := range counts {
				first := slots(t, count, expected, goos, weights)
				union := slices.Concat(first...)
				slices.Sort(union)
				if !slices.Equal(union, ids) {
					t.Fatalf("%s/%d: union has %d IDs, inventory %d", goos, count, len(union), len(ids))
				}
				reversed := map[string]expectation{}
				for _, id := range slices.Backward(ids) {
					reversed[id] = expected[id]
				}
				if again := slots(t, count, reversed, goos, weights); !reflect.DeepEqual(first, again) {
					t.Fatalf("%s/%d: assignment depends on input order", goos, count)
				}
			}
		}
	})
}

// unknownWeights lists the weight keys that name no active vector on their OS.
func unknownWeights(t *testing.T, pkg *model.Package, weights shardWeights) []string {
	t.Helper()
	var unknown []string
	for goos, costs := range weights.ByOS {
		active, err := selectVectors(pkg, "all-ci", goos)
		if err != nil {
			t.Fatal(err)
		}
		for id := range costs {
			if _, ok := active[id]; !ok {
				unknown = append(unknown, goos+"/"+id)
			}
		}
	}
	slices.Sort(unknown)
	return unknown
}

func TestShardWeights(t *testing.T) {
	pkg := frozenSlice1(t)
	weights, err := loadWeights(embeddedWeights)
	if err != nil {
		t.Fatal(err)
	}
	if weights.DefaultSeconds != 2 || len(weights.ByOS["linux"]) == 0 || len(weights.ByOS["darwin"]) == 0 || len(weights.ByOS["windows"]) == 0 {
		t.Fatalf("weights are incomplete: %+v", weights)
	}
	if unknown := unknownWeights(t, pkg, weights); len(unknown) != 0 {
		t.Fatalf("weights name parked or unknown vectors: %v", unknown)
	}

	t.Run("rejects parked and unknown keys", func(t *testing.T) {
		parked, _ := slice1NonCIInventory(t, pkg)
		seeded := shardWeights{ByOS: map[string]map[string]float64{"linux": {parked[0]: 9, "no-such-vector": 9}}}
		want := []string{"linux/" + parked[0], "linux/no-such-vector"}
		slices.Sort(want)
		if got := unknownWeights(t, pkg, seeded); !slices.Equal(got, want) {
			t.Fatalf("unknown = %v, want %v", got, want)
		}
	})

	t.Run("rejects malformed files", func(t *testing.T) {
		const valid = `{"version":1,"default_seconds":2,"by_os":{"linux":{"a":8.3},"darwin":{},"windows":{}}}`
		if _, err := loadWeights([]byte(valid)); err != nil {
			t.Fatal(err)
		}
		for name, edit := range map[string][2]string{
			"version":       {`"version":1`, `"version":2`},
			"default":       {`"default_seconds":2`, `"default_seconds":3`},
			"missing OS":    {`,"windows":{}`, ``},
			"other OS":      {`"windows"`, `"plan9"`},
			"unknown field": {`"version":1`, `"version":1,"extra":0`},
			"zero cost":     {`8.3`, `0`},
			"hundredths":    {`8.3`, `8.35`},
			"duplicate ID":  {`{"a":8.3}`, `{"a":8.3,"a":9}`},
			"duplicate OS":  {`"windows":{}`, `"windows":{},"windows":{}`},
			"huge cost":     {`8.3`, `6e17`},
			"above an hour": {`8.3`, `3600.1`},
			"trailing data": {`"windows":{}}}`, `"windows":{}}} {}`},
		} {
			if got, err := loadWeights([]byte(strings.Replace(valid, edit[0], edit[1], 1))); err == nil {
				t.Errorf("%s: accepted %+v", name, got)
			}
		}
	})
}

func TestShardResult(t *testing.T) {
	// With equal costs and two slots: a and c (excluded) in slot 1, b and d in slot 2.
	dir := writeSlice1(t, runnable("v-a"), runnable("v-b"), osExcluded("v-c"), runnable("v-d"))

	t.Run("publishes observed outcomes", func(t *testing.T) {
		syntheticRun(t)
		(&fakeRunner{}).install(t)
		out := t.TempDir()
		path := filepath.Join(out, "result.json")
		if code, stdout, stderr := gateOutput(resultArgs("1/2", path, dir)...); code != 0 {
			t.Fatalf("exit %d\nstdout: %s\nstderr: %s", code, stdout, stderr)
		}
		want := shardResult{Version: 1, SHA: strings.Repeat("a1", 20), RunID: "42", Attempt: 2, GOOS: runtime.GOOS,
			Slot: 1, Count: 2, Passed: []string{"v-a"}, Excluded: []string{"v-c"}}
		if got := readResult(t, path); !reflect.DeepEqual(got, want) {
			t.Fatalf("result = %+v, want %+v", got, want)
		}
		assertEntries(t, out, "result.json")
	})

	t.Run("empty arrays are encoded", func(t *testing.T) {
		syntheticRun(t)
		(&fakeRunner{}).install(t)
		for slot, want := range map[string]string{"2/2": `"excluded":[]`, "3/4": `"passed":[]`} {
			path := filepath.Join(t.TempDir(), "result.json")
			if code, _, stderr := gateOutput(resultArgs(slot, path, dir)...); code != 0 {
				t.Fatalf("%s: exit %d: %s", slot, code, stderr)
			}
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Contains(data, []byte(want)) {
				t.Fatalf("%s: %s (%v), want %s", slot, data, err, want)
			}
		}
	})

	t.Run("slots together match the whole gate", func(t *testing.T) {
		syntheticRun(t)
		fake := (&fakeRunner{}).install(t)
		var passed, excluded []string
		for _, slot := range []string{"1/3", "2/3", "3/3"} {
			path := filepath.Join(t.TempDir(), "result.json")
			if code, _, stderr := gateOutput(resultArgs(slot, path, dir)...); code != 0 {
				t.Fatalf("%s: exit %d: %s", slot, code, stderr)
			}
			result := readResult(t, path)
			passed, excluded = append(passed, result.Passed...), append(excluded, result.Excluded...)
		}
		ran := slices.Concat(fake.calls...)
		fake.calls = nil
		if code, _, stderr := gateOutput("--bin", "candidate", "--require-zero-gaps", dir); code != 0 {
			t.Fatalf("whole gate: exit %d: %s", code, stderr)
		}
		slices.Sort(ran)
		slices.Sort(passed)
		if !slices.Equal(ran, fake.calls[0]) || !slices.Equal(passed, fake.calls[0]) || !slices.Equal(excluded, []string{"v-c"}) {
			t.Fatalf("ran %v, passed %v, excluded %v; whole gate ran %v", ran, passed, excluded, fake.calls[0])
		}
	})

	gapDir := writeSlice1(t, runnable("v-a"), harnessGap("v-b"))
	for _, tc := range []struct {
		name, dir string
		extra     []string
		outcomes  map[string]run.VectorResult
	}{
		{name: "product failure", dir: dir, outcomes: map[string]run.VectorResult{"v-a": {Outcome: "failed"}}},
		{name: "unexpected pending", dir: dir, outcomes: map[string]run.VectorResult{"v-a": {Outcome: "pending", Reason: "store"}}},
		{name: "missing result", dir: dir, outcomes: map[string]run.VectorResult{"v-a": {Outcome: "omit"}}},
		{name: "harness gap", dir: gapDir, outcomes: map[string]run.VectorResult{"v-b": {Outcome: "pending", Reason: "harness:fault_injector"}}},
		{name: "zero exclusions", dir: dir, extra: []string{"--require-zero-exclusions"}},
	} {
		t.Run("no result after "+tc.name, func(t *testing.T) {
			syntheticRun(t)
			fake := (&fakeRunner{outcomes: tc.outcomes}).install(t)
			out := t.TempDir()
			args := append(slices.Clone(tc.extra), resultArgs("1/1", filepath.Join(out, "result.json"), tc.dir)...)
			code, stdout, stderr := gateOutput(args...)
			if code != 1 || len(fake.calls) != 1 {
				t.Fatalf("exit %d, calls %v\nstdout: %s\nstderr: %s", code, fake.calls, stdout, stderr)
			}
			assertEntries(t, out)
		})
	}

	t.Run("no result after interruption", func(t *testing.T) {
		syntheticRun(t)
		self, err := os.FindProcess(os.Getpid())
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS == "windows" {
			t.Skip("a process cannot send itself an interrupt on Windows")
		}
		(&fakeRunner{during: func(ctx context.Context) {
			if err := self.Signal(os.Interrupt); err != nil {
				t.Error(err)
				return
			}
			<-ctx.Done()
		}}).install(t)
		out := t.TempDir()
		code, _, stderr := gateOutput(resultArgs("1/1", filepath.Join(out, "result.json"), dir)...)
		if code != 1 || !strings.Contains(stderr, "runner interrupted") {
			t.Fatalf("exit %d: %s", code, stderr)
		}
		assertEntries(t, out)
	})

	t.Run("existing destination is refused before running", func(t *testing.T) {
		syntheticRun(t)
		fake := (&fakeRunner{}).install(t)
		out := t.TempDir()
		path := filepath.Join(out, "result.json")
		if err := os.WriteFile(path, []byte("earlier"), 0o600); err != nil {
			t.Fatal(err)
		}
		code, _, stderr := gateOutput(resultArgs("1/1", path, dir)...)
		data, err := os.ReadFile(path)
		if code != 1 || len(fake.calls) != 0 || err != nil || string(data) != "earlier" {
			t.Fatalf("exit %d, calls %v, file %q (%v): %s", code, fake.calls, data, err, stderr)
		}
		assertEntries(t, out, "result.json")
	})

	t.Run("destination created during the run is kept", func(t *testing.T) {
		syntheticRun(t)
		out := t.TempDir()
		path := filepath.Join(out, "result.json")
		(&fakeRunner{during: func(context.Context) {
			if err := os.WriteFile(path, []byte("earlier"), 0o600); err != nil {
				t.Error(err)
			}
		}}).install(t)
		code, _, stderr := gateOutput(resultArgs("1/1", path, dir)...)
		data, err := os.ReadFile(path)
		if code != 1 || err != nil || string(data) != "earlier" {
			t.Fatalf("exit %d, file %q (%v): %s", code, data, err, stderr)
		}
		assertEntries(t, out, "result.json")
	})

	t.Run("invalid run metadata", func(t *testing.T) {
		for _, tc := range []struct{ name, value string }{
			{"GITHUB_SHA", ""}, {"GITHUB_SHA", "abc123"}, {"GITHUB_SHA", strings.Repeat("A", 40)},
			{"GITHUB_RUN_ID", ""}, {"GITHUB_RUN_ID", "0"}, {"GITHUB_RUN_ID", "1x"},
			{"GITHUB_RUN_ATTEMPT", ""}, {"GITHUB_RUN_ATTEMPT", "0"}, {"GITHUB_RUN_ATTEMPT", "+1"},
		} {
			syntheticRun(t)
			t.Setenv(tc.name, tc.value)
			fake := (&fakeRunner{}).install(t)
			out := t.TempDir()
			code, _, stderr := gateOutput(resultArgs("1/1", filepath.Join(out, "result.json"), dir)...)
			if code != 1 || len(fake.calls) != 0 || !strings.Contains(stderr, tc.name) {
				t.Errorf("%s=%q: exit %d, calls %v: %s", tc.name, tc.value, code, fake.calls, stderr)
			}
			assertEntries(t, out)
		}
	})

	t.Run("no metadata needed without a result file", func(t *testing.T) {
		for _, name := range []string{"GITHUB_SHA", "GITHUB_RUN_ID", "GITHUB_RUN_ATTEMPT"} {
			t.Setenv(name, "")
		}
		(&fakeRunner{}).install(t)
		if code, _, stderr := gateOutput("--bin", "candidate", "--shard", "1/1", dir); code != 0 {
			t.Fatalf("exit %d: %s", code, stderr)
		}
	})

	t.Run("classified set must match the slot", func(t *testing.T) {
		expected := expectationsFor("a", "b", "c")
		results := func(ids ...string) (out []run.VectorResult) {
			for _, id := range ids {
				out = append(out, run.VectorResult{ID: id})
			}
			return out
		}
		build := func(out classification) (shardResult, error) {
			return newShardResult(runMetadata{}, "darwin", shardSpec{1, 1}, expected, out)
		}
		got, err := build(classification{passes: results("b", "a"), excluded: results("c")})
		if err != nil || !slices.Equal(got.Passed, []string{"a", "b"}) || !slices.Equal(got.Excluded, []string{"c"}) {
			t.Fatalf("result = %+v (%v)", got, err)
		}
		for name, out := range map[string]classification{
			"dropped pass":       {passes: results("a"), excluded: results("c")},
			"capability only":    {passes: results("a"), excluded: results("c"), accepted: results("b")},
			"gap":                {passes: results("a"), excluded: results("c"), gaps: results("b")},
			"duplicate":          {passes: results("a", "a", "b"), excluded: results("c")},
			"passed and omitted": {passes: results("a", "b", "c"), excluded: results("c")},
			"unassigned":         {passes: results("a", "b", "d"), excluded: results("c")},
		} {
			if got, err := build(out); err == nil {
				t.Errorf("%s: published %+v", name, got)
			}
		}
	})

	t.Run("one of two writers wins", func(t *testing.T) {
		for range 20 {
			out := t.TempDir()
			path := filepath.Join(out, "result.json")
			var group sync.WaitGroup
			errs := make([]error, 2)
			for i := range errs {
				group.Add(1)
				go func() {
					defer group.Done()
					errs[i] = publishResult(path, shardResult{Version: 1, Slot: i + 1, Passed: []string{}, Excluded: []string{}})
				}()
			}
			group.Wait()
			if (errs[0] == nil) == (errs[1] == nil) {
				t.Fatalf("writers returned %v", errs)
			}
			winner := 1
			if errs[1] == nil {
				winner = 2
			}
			if got := readResult(t, path); got.Slot != winner {
				t.Fatalf("file holds slot %d, winner was %d", got.Slot, winner)
			}
			assertEntries(t, out, "result.json")
		}
	})

	t.Run("failed write", func(t *testing.T) {
		syntheticRun(t)
		(&fakeRunner{}).install(t)
		out := t.TempDir()
		code, _, stderr := gateOutput(resultArgs("1/1", filepath.Join(out, "missing", "result.json"), dir)...)
		if code != 1 || !strings.Contains(stderr, "result file") {
			t.Fatalf("exit %d: %s", code, stderr)
		}
		assertEntries(t, out)
	})
}

func TestShardMigrationOwner(t *testing.T) {
	const marker = "shard owns " + migrationID + "\n"
	dir := writeSlice1(t, runnable(migrationID), runnable("v-a"))
	for _, tc := range []struct {
		name  string
		args  []string
		owns  bool
		fails bool
	}{
		{name: "owner", args: []string{"--shard", "1/2"}, owns: true},
		{name: "failing owner", args: []string{"--shard", "1/2"}, owns: true, fails: true},
		{name: "sibling", args: []string{"--shard", "2/2"}},
		{name: "unsharded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			var beforeRun string
			fake := &fakeRunner{during: func(context.Context) { beforeRun = stdout.String() }}
			if tc.fails {
				fake.outcomes = map[string]run.VectorResult{migrationID: {Outcome: "failed"}}
			}
			fake.install(t)
			code := gate(append(append([]string{"--bin", "candidate"}, tc.args...), dir), &stdout, &stderr)
			if (code != 0) != tc.fails {
				t.Fatalf("exit %d: %s", code, stderr.String())
			}
			want := 0
			if tc.owns {
				want = 1
				if beforeRun != marker {
					t.Fatalf("output before the run = %q, want %q", beforeRun, marker)
				}
			}
			if got := strings.Count(stdout.String(), marker); got != want {
				t.Fatalf("marker printed %d times, want %d:\n%s", got, want, stdout.String())
			}
		})
	}
}
