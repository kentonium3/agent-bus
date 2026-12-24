package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var selectorBinary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ciselect")
	if err != nil {
		panic(err)
	}
	// A path that does not exist hides the user's own Git configuration.
	if err := errors.Join(os.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(dir, "none")), os.Setenv("GIT_CONFIG_NOSYSTEM", "1")); err != nil {
		panic(err)
	}
	selectorBinary = filepath.Join(dir, "ciselect")
	if runtime.GOOS == "windows" {
		selectorBinary += ".exe"
	}
	code := 1
	if output, err := exec.Command("go", "build", "-o", selectorBinary, ".").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "build ciselect: %v\n%s", err, output)
	} else {
		code = m.Run()
	}
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// The directive is split so that this file never looks like an embedder.
const embedDirective = "//go" + ":embed "

const rootsTable = `{
  "roots": [
    {"family":"test","kind":"test","path":"./...","tags":[],"os":["darwin","linux","windows"],"tree":"current"},
    {"family":"slice1","kind":"program","path":"cmd/agent-bus","tags":["contractclock"],"os":["darwin","linux","windows"],"tree":"current"},
    {"family":"slice4","kind":"program","path":"cmd/agent-bus","tags":[],"os":["darwin","linux"],"tree":"format3"},
    {"family":"slice4","kind":"test","path":"internal/api","tags":["hostedintegration"],"os":["darwin","linux"],"tree":"current"},
    {"family":"slice4","kind":"test","path":"internal/hostedtransport/...","tags":["hostedintegration"],"os":["darwin","linux"],"tree":"current"},
    {"family":"slice4a","kind":"program","path":"cmd/agent-bus","tags":["contractclock"],"os":["darwin","linux","windows"],"tree":"current"},
    {"family":"tmux","kind":"test","path":"internal/cli","tags":[],"os":["darwin","linux"],"tree":"current"},
    {"family":"slice5","kind":"test","path":"internal/e2e","tags":[],"os":["darwin","linux","windows"],"tree":"current"},
    {"family":"slice6","kind":"test","path":"internal/e2e","tags":[],"os":["darwin","linux","windows"],"tree":"current"},
    {"family":"slice6","kind":"test","path":"internal/old","tags":[],"os":["linux"],"tree":"pre6b"}
  ],
  "readers": [
    {"family":"slice4","under":"internal","suffix":".go","exceptSuffix":"_test.go","exceptDirs":["internal/storage/storagetest"]},
    {"family":"slice5","under":"internal/read","suffix":"_test.go","exceptSuffix":"","exceptDirs":["internal/read/skip"]},
    {"family":"slice6","under":"docs/read","suffix":".md","exceptSuffix":"","exceptDirs":[]}
  ]
}`

const seatDrivers = `package run

var seatEntryDrivers = map[string]struct{ pkg, test string }{
	"entry-pointers": {"internal/wake", "TestPointers"},
	"entry-unit":     {"internal/service", "TestUnit"},
}
`

type file struct{ mode, data string }

type tree map[string]file

func (tr tree) set(path, data string) { tr[path] = file{"100644", data} }

func suite(vectors string) string {
	return `{"schema_version":1,"suite":"s","vectors":[` + vectors + `]}`
}

func seatVector(id, ci string) string {
	return `{"id":"` + id + `",` + ci + `"steps":[{"harness":{"action":"seat_entry_check","args":{"cases":{"a":{}}}}}]}`
}

func newTree() tree {
	tr := tree{}
	for path, data := range map[string]string{
		"go.mod":                                  "module example.invalid/fixture\n",
		"README.md":                               "# Fixture\n",
		"AGENTS.md":                               "# Agents\n",
		"cmd/agent-bus/main.go":                   "package main\n\nfunc main() {}\n",
		"docs/guide.md":                           "# Guide\n\nHow to use the fixture, step by step.\n",
		"docs/manual/manual.go":                   "package manual\n\nimport _ \"embed\"\n\n" + embedDirective + "page.md \"all:chapters\"\nvar Page string\n",
		"docs/manual/page.md":                     "# Page\n",
		"docs/manual/chapters/one.md":             "# One\n",
		"docs/manual/plain.md":                    "# Plain\n",
		"docs/read/input.md":                      "# Read by slice 6\n",
		"docs/design/slice-1-contracts/README.md": "# Frozen contract\n\nThis text is frozen for good.\n",
		"docs/design/slice-1-contracts/vectors/a.json":             suite(`{"id":"one","steps":[{"http":{}}]}`),
		"docs/design/slice-1-contracts/vectors/fixtures/root.json": `{"fixture":"root","steps":[{"harness":{"action":"start"}}]}`,
		"docs/design/slice-4-contracts/vectors/a.json":             suite(`{"id":"four","steps":[]}`),
		"docs/design/slice-4a-contracts/vectors/seat.json":         suite(seatVector("entry-pointers", `"ci":true,`)),
		"docs/design/slice-5-contracts/vectors/a.json":             suite(`{"id":"five","steps":[]}`),
		"docs/design/slice-6-contracts/vectors/seat.json":          suite(seatVector("entry-unit", `"ci":false,`)),
		"internal/buildgate/ciroots.json":                          rootsTable,
		"internal/contracttest/run/seat_entry.go":                  seatDrivers,
		"internal/install/skills/agent-bus/claude.md":              "# Skill\n",
		"internal/testonly/only_test.go":                           "package testonly\n",
		"internal/read/skip/skip_test.go":                          "package skip\n",
		"kitty-specs/demo-01/spec.md":                              "# Spec\n",
		"kitty-specs/demo-01/status.events.jsonl":                  "{}\n",
		"kitty-specs/demo-01/check.txt":                            "ok\n",
		"scripts/live.sh":                                          "#!/bin/sh\n",
	} {
		tr.set(path, data)
	}
	for _, dir := range []string{"api", "apiextra", "cli", "e2e", "hostedtransport/double", "read", "service", "storage/storagetest", "wake"} {
		name := filepath.Base(dir)
		tr.set("internal/"+dir+"/"+name+".go", "package "+name+"\n\nfunc Ready() bool { return true }\n")
		tr.set("internal/"+dir+"/"+name+"_test.go", "package "+name+"\n\n// Tests for "+dir+" live here.\n// They cover the ready state.\n")
	}
	return tr
}

type repo struct{ dir, base, head, merge string }

func (r repo) args() []string {
	return []string{"--base", r.base, "--head", r.head, "--merge", r.merge}
}

func git(t *testing.T, dir, stdin string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Stdin = dir, strings.NewReader(stdin)
	output, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			err = fmt.Errorf("%w: %s", err, exit.Stderr)
		}
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(output))
}

type history struct {
	stream strings.Builder
	count  int
}

// commit writes objects without a working tree, so that modes and file names do
// not depend on the platform.
func (h *history) commit(tr tree, parents ...int) int {
	h.count++
	fmt.Fprintf(&h.stream, "commit refs/heads/c%d\nmark :%d\ncommitter Fixture <fixture@example.invalid> 1700000000 +0000\ndata 0\n", h.count, h.count)
	for i, parent := range parents {
		fmt.Fprintf(&h.stream, "%s :%d\n", []string{"from", "merge"}[min(i, 1)], parent)
	}
	h.stream.WriteString("deleteall\n")
	for _, path := range slices.Sorted(maps.Keys(tr)) {
		if f := tr[path]; f.mode == "160000" {
			fmt.Fprintf(&h.stream, "M %s %s %s\n", f.mode, f.data, strconv.Quote(path))
		} else {
			fmt.Fprintf(&h.stream, "M %s inline %s\ndata %d\n%s\n", f.mode, strconv.Quote(path), len(f.data), f.data)
		}
	}
	return h.count
}

// write leaves HEAD at the last commit and the local main at the first.
func (h *history) write(t *testing.T) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "", "init", "-q", "-b", "checkout")
	config, err := os.OpenFile(filepath.Join(dir, ".git", "config"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = config.WriteString("[user]\nname = Fixture\nemail = fixture@example.invalid\n" +
		"[core]\nprotectNTFS = false\n[fastimport]\nunpackLimit = 1000000\n")
	if err := errors.Join(err, config.Close()); err != nil {
		t.Fatal(err)
	}
	for ref, mark := range map[string]int{"main": 1, "checkout": h.count} {
		fmt.Fprintf(&h.stream, "reset refs/heads/%s\nfrom :%d\n\n", ref, mark)
	}
	for i := range h.count {
		fmt.Fprintf(&h.stream, "get-mark :%d\n", i+1)
	}
	shas := strings.Fields(git(t, dir, h.stream.String(), "fast-import", "--quiet"))
	if len(shas) != h.count {
		t.Fatalf("fast-import returned %d commits, want %d", len(shas), h.count)
	}
	return dir, shas
}

type edit func(tree)

func apply(tr tree, edits ...edit) tree {
	out := maps.Clone(tr)
	for _, change := range edits {
		if change != nil {
			change(out)
		}
	}
	return out
}

// pull builds a merge whose target branch has moved on with a production edit and
// whose local main still names the merge base.
func pull(t *testing.T, before, change, onlyInMerge edit) repo {
	t.Helper()
	upstream := func(tr tree) { tr.set("internal/api/upstream.go", "package api\n") }
	old := apply(newTree(), before)
	var h history
	ancestor := h.commit(old)
	base := h.commit(apply(old, upstream), ancestor)
	head := h.commit(apply(old, change), ancestor)
	h.commit(apply(old, upstream, change, onlyInMerge), base, head)
	dir, shas := h.write(t)
	return repo{dir, shas[1], shas[2], shas[3]}
}

func wantFamilies(selected ...string) map[string]string {
	all := []string{"test", "slice1", "slice4", "slice4a", "tmux", "slice5", "slice6"}
	if slices.Equal(selected, []string{"full"}) {
		selected = all
	}
	out := map[string]string{}
	for _, family := range all {
		out[family] = "omit:" + family
		if slices.Contains(selected, family) {
			out[family] = "run:" + family
		}
	}
	return out
}

func checkRecord(t *testing.T, stdout, stderr, sha string, want map[string]string, reason string) {
	t.Helper()
	var record map[string]json.RawMessage
	decoder := json.NewDecoder(strings.NewReader(stdout))
	if err := decoder.Decode(&record); err != nil || decoder.More() || len(record) != 2 {
		t.Fatalf("stdout = %q (%v), want one record with sha and families", stdout, err)
	}
	var gotSHA string
	got := map[string]string{}
	if err := errors.Join(json.Unmarshal(record["sha"], &gotSHA), json.Unmarshal(record["families"], &got)); err != nil {
		t.Fatal(err)
	}
	if gotSHA != sha || !maps.Equal(got, want) {
		t.Errorf("decision = %s %v\nwant %s %v\nreason: %s", gotSHA, got, sha, want, stderr)
	}
	if strings.TrimSpace(stderr) == "" || !strings.Contains(stderr, reason) || strings.Count(stderr, "\n") != 1 {
		t.Errorf("reason = %q, want one line containing %q", stderr, reason)
	}
}

func check(t *testing.T, r repo, reason string, selected ...string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := run(r.dir, r.args(), &stdout, &stderr); code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, &stderr)
	}
	checkRecord(t, stdout.String(), stderr.String(), r.merge, wantFamilies(selected...), reason)
}

type selectorCase struct {
	name                        string
	before, change, onlyInMerge edit
	reason                      string
	want                        []string
}

func runCases(t *testing.T, cases []selectorCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			check(t, pull(t, tc.before, tc.change, tc.onlyInMerge), tc.reason, tc.want...)
		})
	}
}

func write(path, data string) edit { return func(tr tree) { tr.set(path, data) } }

func writeMode(path, mode, data string) edit {
	return func(tr tree) { tr[path] = file{mode, data} }
}

func remove(path string) edit { return func(tr tree) { delete(tr, path) } }

func move(from, to string) edit {
	return func(tr tree) {
		tr[to] = tr[from]
		delete(tr, from)
	}
}

func replace(path, from, to string) edit {
	return func(tr tree) {
		f := tr[path]
		if !strings.Contains(f.data, from) {
			panic("fixture " + path + " has no " + from)
		}
		f.data = strings.Replace(f.data, from, to, 1)
		tr[path] = f
	}
}

func touch(paths ...string) edit {
	return func(tr tree) {
		for _, path := range paths {
			f := tr[path]
			if f.mode == "" {
				f = file{"100644", "package " + filepath.Base(filepath.Dir(path)) + "\n\n// This file is new: " + path + "\n"}
			}
			f.data += "// touched\n"
			tr[path] = f
		}
	}
}

func edits(all ...edit) edit {
	return func(tr tree) {
		for _, change := range all {
			change(tr)
		}
	}
}

var (
	full       = []string{"full"}
	noFamilies []string
	tests      = []string{"test"}
)

func TestSelectorReplay(t *testing.T) {
	const mission = "kitty-specs/seat-lifecycle-01/"
	for _, tc := range []struct {
		name   string
		change edit
		want   []string
	}{
		{"344 api tests", touch("internal/api/api_test.go", "internal/api/enroll_advance_acceptance_test.go"), []string{"test", "slice4"}},
		{"326 service and wake tests", touch("internal/service/service_test.go", "internal/wake/wake_test.go"), []string{"test", "slice4a"}},
		{"300 wake helpers", touch("internal/wake/fakes_test.go", "internal/wake/wake_test.go"), []string{"test", "slice4a"}},
		{"336 mission records", edits(write(mission+"retrospective-human.md", "# Retrospective\n"),
			write(mission+"retrospective.yaml", "a: 1\n"), write(mission+"status.events.jsonl", `{"event":"done"}`+"\n")), noFamilies},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := pull(t, nil, tc.change, nil)
			cmd := exec.Command(selectorBinary, r.args()...)
			var stdout, stderr bytes.Buffer
			cmd.Dir, cmd.Stdout, cmd.Stderr = r.dir, &stdout, &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("ciselect: %v: %s", err, &stderr)
			}
			checkRecord(t, stdout.String(), stderr.String(), r.merge, wantFamilies(tc.want...), "")
		})
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken") }

func TestSelectorExitStatus(t *testing.T) {
	r := pull(t, nil, touch("docs/guide.md"), nil)
	for _, tc := range []struct {
		name, dir string
		args      []string
		code      int
	}{
		{"decision", r.dir, r.args(), 0},
		{"no arguments", r.dir, nil, 2},
		{"missing merge", r.dir, r.args()[:4], 2},
		{"short sha", r.dir, []string{"--base", r.base[:12], "--head", r.head, "--merge", r.merge}, 2},
		{"uppercase sha", r.dir, []string{"--base", strings.Repeat("A", 40), "--head", r.head, "--merge", r.merge}, 2},
		{"revision name", r.dir, []string{"--base", "main", "--head", r.head, "--merge", r.merge}, 2},
		{"newline after sha", r.dir, []string{"--base", r.base + "\n", "--head", r.head, "--merge", r.merge}, 2},
		{"extra argument", r.dir, append(r.args(), "extra"), 2},
		{"unknown flag", r.dir, append(r.args(), "--force"), 2},
		{"help is no decision", r.dir, []string{"-h"}, 2},
		{"no repository", t.TempDir(), r.args(), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(selectorBinary, tc.args...)
			var stdout, stderr bytes.Buffer
			cmd.Dir, cmd.Stdout, cmd.Stderr = tc.dir, &stdout, &stderr
			if err := cmd.Run(); cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.code {
				t.Fatalf("exit = %v, want %d: %s", err, tc.code, &stderr)
			}
			if (stdout.Len() != 0) != (tc.code == 0) || stderr.Len() == 0 {
				t.Errorf("stdout = %q, stderr = %q", &stdout, &stderr)
			}
		})
	}
	t.Run("write failure", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		if code := run(r.dir, r.args(), brokenWriter{}, &stderr); code != 1 {
			t.Errorf("broken stdout exit = %d, want 1", code)
		}
		if code := run(r.dir, r.args(), &stdout, brokenWriter{}); code != 1 || stdout.Len() != 0 {
			t.Errorf("broken stderr exit = %d with stdout %q, want 1 and nothing", code, &stdout)
		}
	})
	t.Run("full device", func(t *testing.T) {
		device, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
		if err != nil {
			t.Skip("no /dev/full on this platform")
		}
		defer device.Close()
		cmd := exec.Command(selectorBinary, r.args()...)
		cmd.Dir, cmd.Stdout = r.dir, device
		if err := cmd.Run(); cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 {
			t.Fatalf("exit = %v, want 1", err)
		}
	})
}

func TestSelectorChangeBoundary(t *testing.T) {
	const contract, record = "docs/design/slice-1-contracts/README.md", "kitty-specs/demo-01/"
	runCases(t, []selectorCase{
		// Every fixture's target tip differs from local main by a production edit.
		{name: "target tip is not local main", change: touch("docs/guide.md"), want: noFamilies},
		{name: "trigger only in the merge", change: touch("docs/guide.md"), onlyInMerge: touch("internal/api/api.go"), reason: `"internal/api/api.go"`, want: full},
		{name: "trigger that the base already has", change: edits(touch("docs/guide.md"), write("internal/api/upstream.go", "package api\n")), reason: `"internal/api/upstream.go"`, want: full},
		{name: "test only in the merge", change: touch("docs/guide.md"), onlyInMerge: touch("internal/api/api_test.go"), want: []string{"test", "slice4"}},
		{name: "change lost in the merge", change: touch("docs/guide.md"), onlyInMerge: write("docs/guide.md", newTree()["docs/guide.md"].data), reason: "empty", want: full},
		{name: "empty pull request", reason: "empty", want: full},
		{name: "space and newline in prose name", change: write(record+"a b\nc.md", "x\n"), reason: "on every system", want: full},
		{name: "newline hides a script", change: write(record+"a.md\nb.sh", "x\n"), reason: `a.md\nb.sh"`, want: full},
		{name: "contract moved into prose", change: move(contract, "docs/moved.md"), reason: contract, want: full},
		{name: "prose moved into contract", change: move("docs/guide.md", "docs/design/slice-1-contracts/guide.md"), reason: "slice-1-contracts/guide.md", want: full},
		{name: "prose moved within docs", change: move("docs/guide.md", "docs/manual/guide.md"), want: noFamilies},
		{name: "prose moved between missions", change: move(record+"spec.md", "kitty-specs/other-02/spec.md"), reason: "moves", want: full},
		{name: "prose moved from docs to a mission", change: move("docs/guide.md", record+"guide.md"), reason: "moves", want: full},
		{name: "deleted referenced document", change: remove("docs/guide.md"), reason: "deleted", want: full},
		{name: "copied unchanged prose", change: write("docs/copy.md", newTree()["docs/guide.md"].data), reason: "status", want: full},
		{name: "copied prose", change: edits(write("docs/copy.md", newTree()["docs/guide.md"].data), touch("docs/guide.md")), reason: "status", want: full},
		{name: "test renamed in its package", change: move("internal/api/api_test.go", "internal/api/renamed_test.go"), want: []string{"test", "slice4"}},
		{name: "test moved between packages", change: move("internal/api/api_test.go", "internal/wake/moved_test.go"), reason: "moves", want: full},
		{name: "test moved into prose", change: move("internal/api/api_test.go", "docs/api.md"), reason: "moves", want: full},
		{name: "test renamed to production", change: move("internal/api/api_test.go", "internal/api/more.go"), reason: "more.go", want: full},
		{name: "test added", change: write("internal/wake/new_test.go", "package wake_test\n"), want: []string{"test", "slice4a"}},
		{name: "test deleted", change: remove("internal/wake/wake_test.go"), want: []string{"test", "slice4a"}},
		{name: "new test-only package", change: write("internal/fresh/fresh_test.go", "package fresh\n"), reason: "package", want: full},
		{name: "test-only package removed", change: remove("internal/testonly/only_test.go"), reason: "package", want: full},
		{name: "test-only package edited", change: touch("internal/testonly/only_test.go"), want: tests},
		{name: "package removed", change: edits(remove("internal/wake/wake.go"), remove("internal/wake/wake_test.go")), reason: "internal/wake/", want: full},
		{name: "new package", change: write("internal/fresh/fresh.go", "package fresh\n"), reason: "fresh.go", want: full},
		{name: "executable prose", change: writeMode("docs/guide.md", "100755", newTree()["docs/guide.md"].data), reason: "mode 100755", want: full},
		{name: "formerly executable prose", before: writeMode("docs/tool.md", "100755", "x\n"), change: write("docs/tool.md", "x\n"), reason: "mode 100755", want: full},
		{name: "prose becomes a symlink", change: writeMode("docs/guide.md", "120000", "../README.md"), reason: `status "T"`, want: full},
		{name: "new symlink", change: writeMode("docs/link.md", "120000", "../README.md"), reason: "mode 120000", want: full},
		{name: "submodule", change: writeMode("docs/module.md", "160000", strings.Repeat("1", 40)), reason: "mode 160000", want: full},
	})

	t.Run("identity", func(t *testing.T) {
		r := pull(t, nil, touch("docs/guide.md"), nil)
		absent := strings.Repeat("1", 40)
		for _, tc := range []struct {
			name, head, reason string
			repo               repo
		}{
			{"wrong checkout", r.base, "HEAD", r},
			{"swapped parents", r.merge, "parents", repo{r.dir, r.head, r.base, r.merge}},
			{"missing base", r.merge, "parents", repo{r.dir, absent, r.head, r.merge}},
			{"missing head", r.merge, "parents", repo{r.dir, r.base, absent, r.merge}},
			{"missing merge", r.merge, "HEAD", repo{r.dir, r.base, r.head, absent}},
			{"not a merge", r.head, "parents", repo{r.dir, r.base, r.head, r.head}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				git(t, r.dir, "", "update-ref", "--no-deref", "HEAD", tc.head)
				check(t, tc.repo, tc.reason, full...)
			})
		}
	})
	t.Run("merge base", func(t *testing.T) {
		old, change := newTree(), touch("docs/guide.md")
		for _, tc := range []struct {
			name    string
			parents func(*history) (base, head []int)
		}{
			{"unrelated histories", func(*history) ([]int, []int) { return nil, nil }},
			{"criss-cross", func(h *history) ([]int, []int) {
				root := h.commit(old)
				one, two := h.commit(old, root), h.commit(apply(old, write("docs/two.md", "x\n")), root)
				return []int{one, two}, []int{two, one}
			}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var h history
				baseParents, headParents := tc.parents(&h)
				base := h.commit(old, baseParents...)
				head := h.commit(apply(old, change), headParents...)
				h.commit(apply(old, change), base, head)
				dir, shas := h.write(t)
				check(t, repo{dir, shas[base-1], shas[head-1], shas[h.count-1]}, "merge base", full...)
			})
		}
	})
	t.Run("octopus merge", func(t *testing.T) {
		old, change := newTree(), touch("docs/guide.md")
		var h history
		root := h.commit(old)
		base, head, extra := h.commit(old, root), h.commit(apply(old, change), root), h.commit(old, root)
		h.commit(apply(old, change), base, head, extra)
		dir, shas := h.write(t)
		check(t, repo{dir, shas[1], shas[2], shas[4]}, "parents", full...)
	})
	t.Run("shallow history", func(t *testing.T) {
		r := pull(t, nil, touch("docs/guide.md"), nil)
		ancestor := git(t, r.dir, "", "rev-parse", "refs/heads/main")
		if err := os.WriteFile(filepath.Join(r.dir, ".git", "shallow"), []byte(ancestor+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		check(t, r, "shallow", full...)
	})
	t.Run("missing object", func(t *testing.T) {
		r := pull(t, nil, touch("docs/guide.md"), nil)
		blob := git(t, r.dir, "", "rev-parse", r.merge+":docs/guide.md")
		loose := filepath.Join(r.dir, ".git", "objects", blob[:2], blob[2:])
		if err := errors.Join(os.Chmod(loose, 0600), os.Remove(loose)); err != nil {
			t.Fatal(err)
		}
		check(t, r, blob, full...)
	})
	t.Run("replace ref", func(t *testing.T) {
		r := pull(t, nil, write("docs/guide.md", "#!/bin/sh\n"), nil)
		git(t, r.dir, "", "replace", r.merge+":docs/guide.md", r.merge+":README.md")
		check(t, r, "shebang", full...)
	})
	t.Run("Git configuration", func(t *testing.T) {
		r := pull(t, nil, edits(touch("docs/guide.md"), move("internal/api/api_test.go", "internal/wake/moved_test.go")), nil)
		for name, value := range map[string]string{"diff.renames": "false", "diff.renameLimit": "1", "diff.relative": "true", "core.quotePath": "true"} {
			git(t, r.dir, "", "config", name, value)
		}
		r.dir = filepath.Join(r.dir, "docs")
		if err := os.Mkdir(r.dir, 0700); err != nil {
			t.Fatal(err)
		}
		check(t, r, "moves", full...)
	})
}

// Windows and macOS must be able to check out a merge although their rows are omitted.
func TestSelectorPortablePaths(t *testing.T) {
	const deep = "docs/a/b/c/d/e/f/g/h/i/j/k/l/m/n/"
	long := func(length int) string { return deep + strings.Repeat("x", length-len(deep)-3) + ".md" }
	var cases []selectorCase
	for _, name := range []string{"docs/how-to?.md", "docs/a:b.md", "docs/a b.md", "docs/ a.md", "docs/a~1.md", "docs/d\u00e9j\u00e0.md", "docs/a@1.md",
		"docs/a./b.md", "docs/a /b.md", "docs/aux.md", "docs/NUL.x.md", "docs/com1/a.md", "docs/Lpt9.md", long(201),
		"docs/Guide.md", "docs/Manual/other.md", "docs/Guide.MD/x.md", "internal/api/API_test.go", "internal/api/a+b_test.go"} {
		cases = append(cases, selectorCase{name: "added " + name[:min(len(name), 40)], change: write(name, "Text of "+name+"\n"), reason: "on every system", want: full})
	}
	cases = append(cases, []selectorCase{
		{name: "renamed to a device", change: move("docs/guide.md", "docs/con.md"), reason: "on every system", want: full},
		{name: "renamed test", change: move("internal/api/api_test.go", "internal/api/a b_test.go"), reason: "on every system", want: full},
		{name: "clash only in the merge", change: write("docs/Main.md", "x\n"), onlyInMerge: write("docs/main.md", "y\n"), reason: "on every system", want: full},
		{name: "case-only rename", change: move("docs/guide.md", "docs/Guide.md"), want: noFamilies},
		{name: "device name inside a longer name", change: write("docs/console.aux.md", "x\n"), want: noFamilies},
		{name: "longest path", change: write(long(200), "x\n"), want: noFamilies},
		{name: "edit of an old name", before: write("docs/a b.md", "one\n"), change: write("docs/a b.md", "two\n"), want: noFamilies},
	}...)
	runCases(t, cases)
}

// An omitted family builds with tags that no test row uses, and a build reads the header of
// every test file. So a file must look the same to every build.
func TestSelectorTestFileHeaders(t *testing.T) {
	const name, plain = "internal/api/extra_test.go", "package api\n\nfunc extra() {}\n"
	const tagged, oldStyle = "//go:build special\n\n" + plain, "// +build special\n\n" + plain
	api := []string{"test", "slice4"}
	runCases(t, []selectorCase{
		{name: "constraint added", change: write(name, tagged), reason: "build constraint", want: full},
		{name: "old constraint added", change: write(name, oldStyle), reason: "build constraint", want: full},
		{name: "constraint after other comments", change: write(name, "// Text.\n\n/* More. */\n"+tagged), reason: "build constraint", want: full},
		{name: "constraint kept", before: write(name, tagged), change: write(name, tagged+"// more\n"), reason: "build constraint", want: full},
		{name: "constraint removed", before: write(name, tagged), change: write(name, plain), reason: "build constraint", want: full},
		{name: "constrained file deleted", before: write(name, tagged), change: remove(name), reason: "build constraint", want: full},
		{name: "constrained file renamed", before: write(name, tagged), change: move(name, "internal/api/other_test.go"), reason: "build constraint", want: full},
		{name: "constraint only in the merge", change: write(name, plain), onlyInMerge: write(name, tagged), reason: "build constraint", want: full},
		{name: "system in the name", change: write("internal/api/x_windows_test.go", plain), reason: "on some systems", want: full},
		{name: "architecture in the name", change: write("internal/api/x_arm64_test.go", plain), reason: "on some systems", want: full},
		{name: "architecture that only macOS lacks", change: write("internal/api/x_amd64_test.go", plain), reason: "on some systems", want: full},
		{name: "system in the old name", before: write("internal/api/x_linux_test.go", plain), change: move("internal/api/x_linux_test.go", name), reason: "on some systems", want: full},
		{name: "system as the whole name", change: write("internal/api/windows_test.go", plain), want: api},
		{name: "constraint in a string", change: write(name, "package api\n\nconst text = `\n//go:build special\n`\n"), want: api},
		{name: "not Go", change: write(name, "package api\n\nfunc { // This body has no name.\n"), reason: "parse", want: full},
		{name: "empty file", change: write(name, ""), reason: "parse", want: full},
		{name: "other package", change: write(name, "package apis\n"), reason: "more than one package", want: full},
		{name: "other external package", change: write(name, "package apis_test\n"), reason: "more than one package", want: full},
		{name: "other package in the old version", before: write(name, "package apis\n"), change: write(name, plain), reason: "more than one package", want: full},
		{name: "beside an unreadable file", before: write("internal/api/bad.go", "not Go\n"), change: write(name, plain), reason: "bad.go", want: full},
	})
}

func TestSelectorPrecedence(t *testing.T) {
	const record = "kitty-specs/demo-01/contracts/"
	cases := []selectorCase{
		{name: "root prose", change: touch("README.md", "AGENTS.md"), want: noFamilies},
		{name: "prose and tests", change: touch("README.md", "internal/service/service_test.go"), want: tests},
		{name: "prose and production", change: touch("README.md", "internal/service/service.go"), reason: "service.go", want: full},
		{name: "tests and production", change: touch("internal/service/service_test.go", "internal/service/service.go"), reason: "service.go", want: full},
		{name: "production outside the release binary", change: touch("internal/storage/storagetest/storagetest.go"), reason: "storagetest.go", want: full},
		{name: "other root Markdown", change: write("CHANGES.md", "x\n"), reason: "CHANGES.md", want: full},
		{name: "nested README", change: write("internal/api/README.md", "x\n"), reason: "README.md", want: full},
		{name: "docs data", change: write("docs/labels.json", `{"label":1}`+"\n"), reason: "labels.json", want: full},
		{name: "docs script", change: write("docs/tool.sh", "x\n"), reason: "tool.sh", want: full},
		{name: "directory name prefix", change: write("docs-old/a.md", "x\n"), reason: "docs-old", want: full},
		{name: "unknown path", change: write("unknown", "x\n"), reason: "unknown", want: full},
		{name: "module manifest", change: touch("go.mod"), reason: "go.mod", want: full},
		{name: "workflow", change: write(".github/workflows/ci.yml", "x\n"), reason: "ci.yml", want: full},
		{name: "frozen Markdown", change: touch("docs/design/slice-1-contracts/README.md"), reason: "frozen", want: full},
		{name: "new contract directory", change: write("docs/design/slice-9-contracts/README.md", "x\n"), reason: "frozen", want: full},
		{name: "contract test file", change: write("docs/design/slice-1-contracts/x_test.go", "package contracts\n"), reason: "frozen", want: full},
		{name: "contract in another case", change: write("docs/Design/Slice-1-Contracts/README.md", "x\n"), reason: "frozen", want: full},
		{name: "installed skill", change: touch("internal/install/skills/agent-bus/claude.md"), reason: "skill", want: full},
		{name: "testdata Go test", change: write("internal/api/testdata/x_test.go", "package x\n"), reason: "fixture", want: full},
		{name: "testdata in a mission", change: write("kitty-specs/demo-01/testdata/a.md", "x\n"), reason: "fixture", want: full},
		{name: "fixtures in docs", change: write("docs/fixtures/a.md", "x\n"), reason: "fixture", want: full},
		{name: "embedded page", change: touch("docs/manual/page.md"), reason: "embedded", want: full},
		{name: "embedded directory", change: write("docs/manual/chapters/deep/two.md", "x\n"), reason: "embedded", want: full},
		{name: "beside embedded page", change: touch("docs/manual/plain.md"), want: noFamilies},
		{name: "embedded test file", before: write("internal/api/embed.go", "package api\n\n"+embedDirective+"*_test.go\nvar f string\n"),
			change: touch("internal/api/api_test.go"), reason: "embedded", want: full},
		{name: "embed directive added", change: write("internal/api/embed_test.go", "package api\n\n"+embedDirective+"x\nvar f string\n"), reason: "embed directive", want: full},
		{name: "embed directive removed", before: write("internal/api/embed_test.go", "package api\n\n"+embedDirective+"x\nvar f string\n"),
			change: write("internal/api/embed_test.go", "package api\n\nvar f string\n"), reason: "embed directive", want: full},
		{name: "embed text is no directive", change: write("internal/api/embed_test.go", "package api\n\nconst f = `\n"+embedDirective+"x\n`\n"), want: []string{"test", "slice4"}},
		{name: "unreadable embedder", before: write("internal/api/embed.go", "not Go\n"+embedDirective+"x\n"), change: touch("docs/guide.md"), reason: "embed.go", want: full},
		{name: "bad embed pattern", before: write("internal/api/embed.go", "package api\n\n"+embedDirective+"\"x\nvar f string\n"), change: touch("docs/guide.md"), reason: "embed.go", want: full},
		{name: "malformed embed glob", before: write("docs/embed.go", "package docs\n\n"+embedDirective+"[x\nvar f string\n"), change: touch("docs/guide.md"), reason: "docs/embed.go", want: full},
		{name: "shebang added", change: write(record+"run.txt", "#!/bin/sh\necho the mission is done\n"), reason: "shebang", want: full},
		{name: "shebang removed", before: write(record+"run.txt", "#!/bin/sh\necho\n"), change: write(record+"run.txt", "echo\n"), reason: "shebang", want: full},
		{name: "mission script", change: write(record+"run.sh", "x\n"), reason: "run.sh", want: full},
		{name: "mission Python", change: write(record+"run.py", "x\n"), reason: "run.py", want: full},
		{name: "mission Go test", change: write(record+"a_test.go", "package a\n"), reason: "a_test.go", want: full},
		{name: "mission suffix in another case", change: write(record+"A.MD", "x\n"), reason: "A.MD", want: full},
		{name: "ignored test file", change: write("internal/api/_x_test.go", "package api\n\n// Go ignores this file.\n"), reason: "_x_test.go", want: full},
		{name: "ignored package", before: write("internal/_old/a_test.go", "package old\n"), change: touch("internal/_old/a_test.go"), reason: "_old", want: full},
		{name: "nested module", before: edits(write("internal/nested/go.mod", "module nested\n"), write("internal/nested/a_test.go", "package nested\n")),
			change: touch("internal/nested/a_test.go"), reason: "package", want: full},
	}
	for _, name := range []string{"a.md", "a.json", "a.jsonl", "a.yaml", "a.yml", "a.txt", "a.gitkeep", ".gitkeep"} {
		cases = append(cases, selectorCase{name: "mission " + name, change: write(record+name, "x\n"), want: noFamilies})
	}
	runCases(t, cases)
}

func TestSelectorRoots(t *testing.T) {
	const table, seats = "internal/buildgate/ciroots.json", "internal/contracttest/run/seat_entry.go"
	const active, parked = "docs/design/slice-4a-contracts/vectors/seat.json", "docs/design/slice-6-contracts/vectors/seat.json"
	wake, api, guide := touch("internal/wake/wake_test.go"), touch("internal/api/api_test.go"), touch("docs/guide.md")
	cases := []selectorCase{
		{name: "active seat driver", change: wake, want: []string{"test", "slice4a"}},
		{name: "parked seat driver", change: touch("internal/service/service_test.go"), want: tests},
		{name: "vector without ci is active", before: write(parked, suite(seatVector("entry-unit", ""))), change: touch("internal/service/service_test.go"), want: []string{"test", "slice6"}},
		{name: "driver package changed", before: replace(seats, "internal/wake", "internal/service"), change: wake, want: tests},
		{name: "changed driver package selected", before: replace(seats, "internal/wake", "internal/service"), change: touch("internal/service/service_test.go"), want: []string{"test", "slice4a"}},
		{name: "vector parked", before: replace(active, `"ci":true`, `"ci":false`), change: wake, want: tests},
		{name: "vector in a subdirectory", before: move(active, "docs/design/slice-4a-contracts/vectors/more/seat.json"), change: wake, want: []string{"test", "slice4a"}},
		{name: "external test package", change: write("internal/api/x_test.go", "package api_test\n"), want: []string{"test", "slice4"}},
		{name: "directory prefix is no root", change: touch("internal/apiextra/apiextra_test.go"), want: tests},
		{name: "recursive root", change: touch("internal/hostedtransport/double/double_test.go"), want: []string{"test", "slice4"}},
		{name: "two families share a root", change: touch("internal/e2e/e2e_test.go"), want: []string{"test", "slice5", "slice6"}},
		{name: "union across directories", change: touch("internal/api/api_test.go", "internal/wake/wake_test.go", "internal/cli/cli_test.go"), want: []string{"test", "slice4", "slice4a", "tmux"}},
		{name: "source reader", change: touch("internal/read/read_test.go"), want: []string{"test", "slice5"}},
		{name: "source reader exclusion", change: touch("internal/read/skip/skip_test.go"), want: tests},
		{name: "source reader directory boundary", before: write("internal/reader/a_test.go", "package reader\n"), change: touch("internal/reader/a_test.go"), want: tests},
		{name: "prose with a family reader", change: touch("docs/read/input.md"), reason: "reader", want: full},

		{name: "table missing", before: remove(table), change: api, reason: table, want: full},
		{name: "table missing for prose", before: remove(table), change: guide, reason: table, want: full},
		{name: "table is a symlink", before: writeMode(table, "120000", "other.json"), change: guide, reason: table, want: full},
		{name: "drivers missing", before: remove(seats), change: guide, reason: seats, want: full},
		{name: "driver missing", before: replace(seats, `"entry-pointers"`, `"entry-other"`), change: wake, reason: "entry-pointers", want: full},
		{name: "driver package missing", before: replace(seats, "internal/wake", "internal/gone"), change: wake, reason: "internal/gone", want: full},
		{name: "suite malformed", before: write(parked, "{"), change: guide, reason: parked, want: full},
		{name: "suite without vectors", before: write(parked, `{"suite":"s"}`), change: guide, reason: parked, want: full},
		{name: "suites missing", before: remove(parked), change: guide, reason: "slice6", want: full},
		{name: "suite of an unknown family", before: write("docs/design/slice-9-contracts/vectors/a.json", suite("")), change: guide, reason: "slice-9", want: full},
		{name: "seat check in a fixture", before: write("docs/design/slice-1-contracts/vectors/fixtures/seat.json", `{"fixture":"seat","steps":[{"harness":{"action":"seat_entry_check"}}]}`),
			change: guide, reason: "fixtures/seat.json", want: full},
	}
	for name, change := range map[string][2]string{
		"syntax":              {`"roots"`, `roots`},
		"unknown member":      {`"readers"`, `"extra":[],"readers"`},
		"duplicate member":    {`"readers"`, `"roots":[],"readers"`},
		"other case":          {`"readers"`, `"Readers"`},
		"trailing data":       {`{`, `{}{`},
		"unknown family":      {`"family":"tmux"`, `"family":"tmuxx"`},
		"family without root": {`"family":"tmux"`, `"family":"slice1"`},
		"unknown kind":        {`"kind":"test"`, `"kind":"tests"`},
		"unknown tree":        {`"tree":"current"`, `"tree":"main"`},
		"unknown OS":          {`"os":["darwin","linux"]`, `"os":["darwin","macos"]`},
		"no OS":               {`"os":["darwin","linux"]`, `"os":[]`},
		"no tags":             {`"tags":[],`, ``},
		"stale path":          {`"path":"internal/api"`, `"path":"internal/gone"`},
		"stale recursive":     {`"path":"internal/hostedtransport/..."`, `"path":"internal/gone/..."`},
		"brace path":          {`"path":"internal/api"`, `"path":"internal/{api,cli}"`},
		"inner wildcard":      {`"path":"internal/hostedtransport/..."`, `"path":"internal/.../double"`},
		"parent path":         {`"path":"internal/api"`, `"path":"internal/../internal/api"`},
		"trailing slash":      {`"path":"internal/api"`, `"path":"internal/api/"`},
		"reader family":       {`"family":"slice5","under"`, `"family":"slice7","under"`},
		"reader directory":    {`"under":"docs/read"`, `"under":"docs/gone"`},
		"reader slash":        {`"under":"docs/read"`, `"under":"docs/read/"`},
		"reader exclusion":    {`"exceptDirs":["internal/read/skip"]`, `"exceptDirs":["internal/read/skip/"]`},
		"reader missing part": {`"suffix":".md",`, ``},
	} {
		cases = append(cases, selectorCase{name: "table " + name, before: replace(table, change[0], change[1]), change: guide, reason: table, want: full})
	}
	readers := strings.Index(rootsTable, `"readers"`)
	for name, data := range map[string]string{
		"null":         "null",
		"empty":        "{}",
		"no roots":     `{"roots":[],` + rootsTable[readers:],
		"null roots":   `{"roots":null,` + rootsTable[readers:],
		"null readers": rootsTable[:readers] + `"readers":null}`,
	} {
		cases = append(cases, selectorCase{name: "table " + name, before: write(table, data), change: guide, reason: table, want: full})
	}
	for name, drivers := range map[string]string{
		"syntax":          "package run\nvar",
		"no declaration":  "package run\n",
		"call":            "package run\nvar seatEntryDrivers = build()\n",
		"two in one":      "package run\nvar seatEntryDrivers, other = map[string]struct{ pkg, test string }{}, 1\n",
		"swapped fields":  "package run\nvar seatEntryDrivers = map[string]struct{ test, pkg string }{\"entry-pointers\": {\"internal/wake\", \"T\"}}\n",
		"named type":      "package run\nvar seatEntryDrivers = drivers{\"entry-pointers\": {\"internal/wake\", \"T\"}}\n",
		"constant key":    "package run\nvar seatEntryDrivers = map[string]struct{ pkg, test string }{key: {\"internal/wake\", \"T\"}}\n",
		"computed value":  "package run\nvar seatEntryDrivers = map[string]struct{ pkg, test string }{\"entry-pointers\": {\"internal/\" + \"wake\", \"T\"}}\n",
		"keyed value":     "package run\nvar seatEntryDrivers = map[string]struct{ pkg, test string }{\"entry-pointers\": {pkg: \"internal/wake\", test: \"T\"}}\n",
		"duplicate key":   "package run\nvar seatEntryDrivers = map[string]struct{ pkg, test string }{\"entry-pointers\": {\"internal/api\", \"T\"}, \"entry-pointers\": {\"internal/wake\", \"T\"}}\n",
		"assigned later":  seatDrivers + "\nfunc init() { seatEntryDrivers[\"entry-pointers\"] = seatEntryDrivers[\"entry-unit\"] }\n",
		"local shadowing": "package run\nfunc f() { var seatEntryDrivers = map[string]struct{ pkg, test string }{}; _ = seatEntryDrivers }\n",
	} {
		cases = append(cases, selectorCase{name: "drivers " + name, before: write(seats, drivers), change: guide, reason: seats, want: full})
	}
	runCases(t, cases)
}

// nonstandardImports reads every Go file that can be part of the program, whatever
// its build constraints.
func nonstandardImports(t *testing.T, dir string) []string {
	t.Helper()
	sources, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	paths := map[string]bool{}
	for _, source := range sources {
		if strings.HasSuffix(source, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), source, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range parsed.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			paths[path] = true
		}
	}
	if len(paths) == 0 {
		t.Fatal("no imports found")
	}
	args := append([]string{"list", "-e", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", "--"}, slices.Sorted(maps.Keys(paths))...)
	output, err := exec.Command("go", args...).Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	return strings.Fields(string(output))
}

func TestSelectorStandardLibraryImports(t *testing.T) {
	if got := nonstandardImports(t, "."); len(got) != 0 {
		t.Errorf("the selector imports %v, want only the standard library", got)
	}
	const local, external = "github.com/kentonium3/agent-bus/internal/core", "github.com/coder/websocket"
	dir := t.TempDir()
	for name, data := range map[string]string{
		"main.go":         "package main\n\nimport \"fmt\"\n",
		"main_windows.go": "package main\n\nimport \"" + local + "\"\n",
		"tagged.go":       "//go:build special\n\npackage main\n\nimport \"" + external + "\"\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	got := nonstandardImports(t, dir)
	slices.Sort(got)
	if want := []string{external, local}; !slices.Equal(got, want) {
		t.Errorf("control imports = %v, want %v", got, want)
	}
}
