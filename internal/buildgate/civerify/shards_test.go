package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/buildgate/slice1policy"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

const (
	testSHA   = "0123456789abcdef0123456789abcdef01234567"
	testRunID = "991"
)

// fixtureSuites is a small frozen tree. It holds every pinned ID, a nested
// suite, an omitted and an explicit ci flag, a parked ID, a malformed file under
// the fixture subtree and a non-suite file.
var fixtureSuites = map[string]string{
	"vectors/alpha.json": `{"suite":"alpha","vectors":[{"id":"cl-launch-seat-workspace"},{"id":"cl-launch-unsafe"},{"id":"cl-location-not-writable"},{"id":"cl-run","ci":true},
		{"id":"cli-interrupted"},{"id":"cli-kill-after-send"},{"id":"plain-one"},{"id":"parked-one","ci":false}]}`,
	"vectors/nested/deeper/beta.json": `{"suite":"beta","vectors":[{"id":"plain-two"},{"id":"plain-three","ci":true},{"id":"plain-four"}]}`,
	"vectors/fixtures/junk.json":      `not json`,
	"vectors/notes.txt":               `not a suite`,
}

var fixtureActive = []string{
	"cl-launch-seat-workspace", "cl-launch-unsafe", "cl-location-not-writable", "cl-run", "cli-interrupted", "cli-kill-after-send",
	"plain-four", "plain-one", "plain-three", "plain-two",
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, data := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// capture is one workers file and the arguments that verify it. A manifest is a
// map until encoding; a string is written as it stands.
type capture struct {
	contracts, goos string
	count, attempt  int
	workers         []map[string]any
}

// passingCapture deals the IDs round-robin over the slots. Odd slots carry a
// result from attempt 1 and even slots one from attempt 2.
func passingCapture(contracts, goos string, count int, ids []string) *capture {
	c := &capture{contracts: contracts, goos: goos, count: count, attempt: 2}
	for slot := 1; slot <= count; slot++ {
		passed, excluded := []string{}, []string{}
		for i := slot - 1; i < len(ids); i += count {
			if slices.Contains(slice1policy.Exclusions(), ids[i]+"/"+goos) {
				excluded = append(excluded, ids[i])
			} else {
				passed = append(passed, ids[i])
			}
		}
		c.workers = append(c.workers, map[string]any{"slot": slot, "result": "success", "manifest": map[string]any{
			"version": 1, "sha": testSHA, "run_id": testRunID, "attempt": 2 - slot%2, "goos": goos,
			"slot": slot, "count": count, "passed": passed, "excluded": excluded,
		}})
	}
	return c
}

func (c *capture) manifest(i int) map[string]any { return c.workers[i]["manifest"].(map[string]any) }

func (c *capture) ids(i int, list string) []string { return c.manifest(i)[list].([]string) }

func (c *capture) encode(t *testing.T) []byte {
	t.Helper()
	entries := make([]map[string]any, len(c.workers))
	for i, worker := range c.workers {
		entries[i] = maps.Clone(worker)
		if manifest, ok := worker["manifest"].(map[string]any); ok {
			data, err := json.Marshal(manifest)
			if err != nil {
				t.Fatal(err)
			}
			entries[i]["manifest"] = string(data)
		}
	}
	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func (c *capture) args(t *testing.T, workers []byte) []string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "workers.json")
	if err := os.WriteFile(path, workers, 0o600); err != nil {
		t.Fatal(err)
	}
	return []string{
		"shards", "--contracts", c.contracts, "--goos", c.goos, "--count", strconv.Itoa(c.count),
		"--sha", testSHA, "--run-id", testRunID, "--attempt", strconv.Itoa(c.attempt), "--workers", path,
	}
}

func verifyBytes(t *testing.T, c *capture, workers []byte) (int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(c.args(t, workers), &stdout, &stderr)
	return code, stderr.String()
}

func TestShardVerifier(t *testing.T) {
	contracts := writeTree(t, fixtureSuites)

	for goos, count := range map[string]int{"linux": 3, "darwin": 2, "windows": 4} {
		t.Run("accepts mixed attempts on "+goos, func(t *testing.T) {
			c := passingCapture(contracts, goos, count, fixtureActive)
			if code, stderr := verifyBytes(t, c, c.encode(t)); code != 0 {
				t.Fatalf("exit %d: %s", code, stderr)
			}
		})
	}

	// In the Linux/3 capture slot 1 holds cl-launch-seat-workspace first and
	// slot 2 holds cl-launch-unsafe first.
	set := func(i int, key string, value any) func(*capture) {
		return func(c *capture) { c.manifest(i)[key] = value }
	}
	entry := func(i int, key string, value any) func(*capture) {
		return func(c *capture) { c.workers[i][key] = value }
	}
	cases := []struct {
		name, goos string
		damage     func(*capture)
		want       string // substring of stderr
	}{
		{"missing slot", "linux", func(c *capture) { c.workers = slices.Delete(c.workers, 1, 2) }, "slot 2: no record"},
		{"extra slot", "linux", func(c *capture) {
			c.workers = append(c.workers, map[string]any{"slot": 4, "result": "success", "manifest": ""})
		}, "slot 4"},
		{"duplicate slot", "linux", func(c *capture) { c.workers = append(c.workers, c.workers[0]) }, "slot 1: duplicate"},
		{"slot zero", "linux", entry(0, "slot", 0), "slot 0"},
		{"slot not an integer", "linux", entry(0, "slot", "1"), "slot"},
		{"null slot", "linux", entry(0, "slot", nil), "slot"},
		{"latest failure over old success", "linux", entry(0, "result", "failure"), `slot 1: latest result is "failure"`},
		{"latest cancelled", "linux", entry(2, "result", "cancelled"), `slot 3: latest result is "cancelled"`},
		{"latest skipped", "linux", entry(1, "result", "skipped"), `slot 2: latest result is "skipped"`},
		{"all skipped", "linux", func(c *capture) {
			for _, worker := range c.workers {
				worker["result"], worker["manifest"] = "skipped", ""
			}
		}, `latest result is "skipped"`},
		{"result case", "linux", entry(0, "result", "Success"), "latest result"},
		{"empty manifest", "linux", entry(1, "manifest", ""), "slot 2: manifest"},
		{"manifest not a string", "linux", entry(1, "manifest", 7), "slot 2"},
		{"manifest not an object", "linux", entry(1, "manifest", "[]"), "slot 2: manifest"},
		{"manifest trailing data", "linux", entry(1, "manifest", "{} {}"), "slot 2: manifest"},
		{"manifest repeated key", "linux", func(c *capture) {
			data, _ := json.Marshal(c.manifest(0))
			c.workers[0]["manifest"] = strings.Replace(string(data), "{", `{"passed":[],`, 1)
		}, "repeated"},
		{"entry extra key", "linux", entry(0, "name", "x"), "slot 1"},
		{"entry missing result", "linux", func(c *capture) { delete(c.workers[0], "result") }, "result"},
		{"manifest extra key", "linux", set(0, "note", "x"), "slot 1: manifest"},
		{"manifest missing key", "linux", func(c *capture) { delete(c.manifest(0), "excluded") }, "excluded"},
		{"manifest key case", "linux", func(c *capture) {
			c.manifest(0)["Excluded"] = c.manifest(0)["excluded"]
			delete(c.manifest(0), "excluded")
		}, "excluded"},
		{"null list", "linux", set(0, "excluded", nil), "excluded"},
		{"list of numbers", "linux", set(0, "excluded", []int{1}), "excluded"},
		{"null ID", "linux", set(0, "excluded", []any{nil}), "slot 1"},
		{"version", "linux", set(0, "version", 2), "version"},
		{"attempt as text", "linux", set(0, "attempt", "1"), "attempt"},
		{"wrong sha", "linux", set(1, "sha", strings.Repeat("f", 40)), "slot 2: sha"},
		{"wrong run", "linux", set(1, "run_id", "992"), "slot 2: run_id"},
		{"wrong goos", "linux", set(1, "goos", "darwin"), "slot 2: goos"},
		{"inner slot", "linux", set(1, "slot", 3), "slot 2: manifest slot"},
		{"inner count", "linux", set(1, "count", 4), "slot 2: count"},
		{"future attempt", "linux", set(1, "attempt", 3), "slot 2: attempt"},
		{"attempt zero", "linux", set(1, "attempt", 0), "slot 2: attempt"},
		{"empty assignment", "linux", func(c *capture) {
			c.manifest(0)["passed"] = append(c.ids(0, "passed"), c.ids(1, "passed")...)
			c.manifest(1)["passed"] = []string{}
		}, "slot 2: empty assignment"},
		{"dropped vector", "linux", func(c *capture) { c.manifest(0)["passed"] = c.ids(0, "passed")[1:] },
			"cl-launch-seat-workspace"},
		{"duplicate within a slot at unchanged count", "linux", func(c *capture) {
			c.ids(0, "passed")[1] = c.ids(0, "passed")[0]
		}, "duplicate vector cl-launch-seat-workspace"},
		{"duplicate across slots at unchanged count", "linux", func(c *capture) {
			c.ids(1, "passed")[0] = c.ids(0, "passed")[0]
		}, "slot 2: duplicate vector cl-launch-seat-workspace"},
		{"duplicate across dispositions", "linux", set(1, "excluded", []string{"cl-launch-seat-workspace"}),
			"duplicate vector cl-launch-seat-workspace"},
		{"unknown ID", "linux", func(c *capture) { c.ids(0, "passed")[0] = "no-such-vector" }, "no-such-vector"},
		{"parked ID", "linux", func(c *capture) { c.ids(0, "passed")[0] = "parked-one" }, "parked-one"},
		{"invented exclusion", "linux", func(c *capture) {
			passed := c.ids(0, "passed")
			c.manifest(0)["passed"], c.manifest(0)["excluded"] = passed[1:], passed[:1]
		}, "cl-launch-seat-workspace"},
		{"windows exclusion claimed as a pass", "windows", func(c *capture) {
			c.manifest(0)["passed"] = append(c.ids(0, "passed"), c.ids(0, "excluded")...)
			c.manifest(0)["excluded"] = []string{}
		}, "cl-launch-seat-workspace"},
		// In the Darwin/2 capture slot 2 holds cli-kill-after-send, the one Darwin exclusion.
		{"darwin exclusion claimed as a pass", "darwin", func(c *capture) {
			if !slices.Equal(c.ids(1, "excluded"), []string{"cli-kill-after-send"}) {
				panic("the Darwin exclusion is not in slot 2")
			}
			c.manifest(1)["passed"] = append(c.ids(1, "passed"), c.ids(1, "excluded")...)
			c.manifest(1)["excluded"] = []string{}
		}, "cli-kill-after-send"},
	}
	counts := map[string]int{"linux": 3, "darwin": 2, "windows": 4}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := passingCapture(contracts, tc.goos, counts[tc.goos], fixtureActive)
			tc.damage(c)
			code, stderr := verifyBytes(t, c, c.encode(t))
			if code != 1 || !strings.Contains(stderr, tc.want) {
				t.Errorf("exit %d, stderr %q; want exit 1 naming %q", code, stderr, tc.want)
			}
		})
	}

	for name, workers := range map[string]string{
		"empty file": "", "null": "null", "object": "{}", "empty array": "[]", "entry not an object": "[1]",
	} {
		t.Run("workers "+name, func(t *testing.T) {
			c := passingCapture(contracts, "linux", 3, fixtureActive)
			if code, stderr := verifyBytes(t, c, []byte(workers)); code != 1 {
				t.Errorf("exit %d, stderr %q; want exit 1", code, stderr)
			}
		})
	}
	t.Run("workers trailing data", func(t *testing.T) {
		c := passingCapture(contracts, "linux", 3, fixtureActive)
		if code, stderr := verifyBytes(t, c, append(c.encode(t), "[]"...)); code != 1 {
			t.Errorf("exit %d, stderr %q; want exit 1", code, stderr)
		}
	})
}

func TestShardInventory(t *testing.T) {
	t.Run("active IDs", func(t *testing.T) {
		ids, err := activeInventory(writeTree(t, fixtureSuites))
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Sorted(maps.Keys(ids)); !slices.Equal(got, fixtureActive) {
			t.Errorf("active = %v, want %v", got, fixtureActive)
		}
	})

	one := `{"suite":"one","vectors":[{"id":"a"}]}`
	for name, files := range map[string]map[string]string{
		"no vectors directory":      {"readme": ""},
		"vectors is a file":         {"vectors": ""},
		"fixtures is a file":        {"vectors/one.json": one, "vectors/fixtures": ""},
		"malformed JSON":            {"vectors/one.json": one, "vectors/deep/two.json": `{"suite":`},
		"trailing data":             {"vectors/one.json": one + `{}`},
		"not an object":             {"vectors/one.json": one, "vectors/two.json": `[]`},
		"missing suite":             {"vectors/one.json": `{"vectors":[{"id":"a"}]}`},
		"numeric suite":             {"vectors/one.json": `{"suite":1,"vectors":[{"id":"a"}]}`},
		"empty suite":               {"vectors/one.json": `{"suite":"","vectors":[{"id":"a"}]}`},
		"missing vectors":           {"vectors/one.json": one, "vectors/two.json": `{"suite":"two"}`},
		"null vectors":              {"vectors/one.json": one, "vectors/two.json": `{"suite":"two","vectors":null}`},
		"object vectors":            {"vectors/one.json": `{"suite":"one","vectors":{}}`},
		"vector not an object":      {"vectors/one.json": `{"suite":"one","vectors":["a"]}`},
		"missing ID":                {"vectors/one.json": `{"suite":"one","vectors":[{"id":"a"},{}]}`},
		"numeric ID":                {"vectors/one.json": `{"suite":"one","vectors":[{"id":1}]}`},
		"invalid ID":                {"vectors/one.json": `{"suite":"one","vectors":[{"id":"A b"}]}`},
		"string ci":                 {"vectors/one.json": `{"suite":"one","vectors":[{"id":"a"},{"id":"b","ci":"false"}]}`},
		"null ci":                   {"vectors/one.json": `{"suite":"one","vectors":[{"id":"a","ci":null}]}`},
		"repeated ci":               {"vectors/one.json": `{"suite":"one","vectors":[{"id":"a"},{"id":"b","ci":true,"ci":false}]}`},
		"duplicate suite":           {"vectors/one.json": one, "vectors/two.json": `{"suite":"one","vectors":[{"id":"b"}]}`},
		"duplicate ID":              {"vectors/one.json": one, "vectors/two.json": `{"suite":"two","vectors":[{"id":"a"}]}`},
		"duplicate parked ID":       {"vectors/one.json": one, "vectors/two.json": `{"suite":"two","vectors":[{"id":"a","ci":false}]}`},
		"empty active inventory":    {"vectors/one.json": `{"suite":"one","vectors":[{"id":"a","ci":false}]}`},
		"no suites outside subtree": {"vectors/fixtures/one.json": one},
	} {
		t.Run(name, func(t *testing.T) {
			if ids, err := activeInventory(writeTree(t, files)); err == nil {
				t.Errorf("accepted: %v", ids)
			}
		})
	}

	link := func(t *testing.T, target, name string) {
		t.Helper()
		if err := os.Symlink(target, name); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	for name, at := range map[string]string{"suite": "vectors/linked.json", "directory": "vectors/linked", "fixtures": "vectors/fixtures"} {
		t.Run("symlinked "+name, func(t *testing.T) {
			root := writeTree(t, map[string]string{"vectors/one.json": one})
			link(t, t.TempDir(), filepath.Join(root, filepath.FromSlash(at)))
			if ids, err := activeInventory(root); err == nil {
				t.Errorf("accepted: %v", ids)
			}
		})
	}
	t.Run("symlinked vectors root", func(t *testing.T) {
		root := t.TempDir()
		link(t, filepath.Join(writeTree(t, fixtureSuites), "vectors"), filepath.Join(root, "vectors"))
		if ids, err := activeInventory(root); err == nil {
			t.Errorf("accepted: %v", ids)
		}
	})
	t.Run("unreadable suite", func(t *testing.T) {
		root := writeTree(t, map[string]string{"vectors/one.json": one, "vectors/two.json": `{"suite":"two","vectors":[{"id":"b"}]}`})
		path := filepath.Join(root, "vectors", "two.json")
		if err := os.Chmod(path, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := os.ReadFile(path); err == nil {
			t.Skip("file permissions are not enforced here")
		}
		if ids, err := activeInventory(root); err == nil {
			t.Errorf("accepted: %v", ids)
		}
	})

	t.Run("pin naming an absent active vector", func(t *testing.T) {
		files := maps.Clone(fixtureSuites)
		files["vectors/alpha.json"] = strings.Replace(files["vectors/alpha.json"], `{"id":"cli-kill-after-send"}`, `{"id":"cli-kill-after-send","ci":false}`, 1)
		ids := slices.DeleteFunc(slices.Clone(fixtureActive), func(id string) bool { return id == "cli-kill-after-send" })
		c := passingCapture(writeTree(t, files), "darwin", 2, ids)
		if code, stderr := verifyBytes(t, c, c.encode(t)); code != 1 || !strings.Contains(stderr, "cli-kill-after-send") {
			t.Errorf("exit %d, stderr %q; want exit 1 naming the absent pin", code, stderr)
		}
	})

	t.Run("policy is not shared mutable state", func(t *testing.T) {
		first := slice1policy.Exclusions()
		want := slices.Clone(first)
		first[0] = "changed/linux"
		if got := slice1policy.Exclusions(); !slices.Equal(got, want) || !slices.IsSorted(got) {
			t.Errorf("exclusions = %v, want sorted %v", got, want)
		}
	})

	// The loader is a second reader of the frozen tree. The verifier itself
	// must not use it.
	t.Run("real frozen inventory", func(t *testing.T) {
		root, err := load.FindModuleRoot(".")
		if err != nil {
			t.Fatal(err)
		}
		contracts := filepath.Join(root, "docs", "design", "slice-1-contracts")
		pkg, findings := load.Load(contracts)
		if len(findings) != 0 {
			t.Fatal(findings)
		}
		var want []string
		for _, suite := range pkg.Suites {
			for _, vector := range suite.Vectors {
				if vector.CI == nil || *vector.CI {
					want = append(want, vector.ID)
				}
			}
		}
		slices.Sort(want)
		ids, err := activeInventory(contracts)
		if err != nil {
			t.Fatal(err)
		}
		got := slices.Sorted(maps.Keys(ids))
		if len(got) == 0 || !slices.Equal(got, want) {
			t.Fatalf("verifier inventory has %d IDs, loader %d, or they differ", len(got), len(want))
		}
		for goos, count := range map[string]int{"linux": 3, "darwin": 2, "windows": 4} {
			c := passingCapture(contracts, goos, count, got)
			if code, stderr := verifyBytes(t, c, c.encode(t)); code != 0 {
				t.Errorf("%s: exit %d: %s", goos, code, stderr)
			}
		}
	})

	t.Run("imports no worker code", func(t *testing.T) {
		out, err := exec.Command("go", "list", "-deps", ".").CombinedOutput()
		if err != nil {
			t.Fatalf("go list: %v\n%s", err, out)
		}
		for _, dep := range strings.Fields(string(out)) {
			if strings.Contains(dep, "/internal/contracttest/") || strings.HasSuffix(dep, "/vectorgate") {
				t.Errorf("verifier depends on %s", dep)
			}
		}
	})
}

func TestShardVerifierCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "civerify")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build civerify: %v\n%s", err, out)
	}
	invoke := func(t *testing.T, args []string) (int, string) {
		t.Helper()
		var stderr bytes.Buffer
		command := exec.Command(binary, args...)
		command.Stderr = &stderr
		err := command.Run()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode(), stderr.String()
		}
		if err != nil {
			t.Fatal(err)
		}
		return 0, stderr.String()
	}
	contracts := writeTree(t, fixtureSuites)

	t.Run("pass, damage, restore", func(t *testing.T) {
		c := passingCapture(contracts, "linux", 3, fixtureActive)
		good := c.args(t, c.encode(t))
		if code, stderr := invoke(t, good); code != 0 {
			t.Fatalf("valid capture: exit %d: %s", code, stderr)
		}
		c.workers[0]["result"] = "failure"
		if code, stderr := invoke(t, c.args(t, c.encode(t))); code != 1 || !strings.Contains(stderr, "slot 1") {
			t.Errorf("latest failure: exit %d: %s", code, stderr)
		}
		c.workers[0]["result"] = "success"
		if code, stderr := invoke(t, c.args(t, c.encode(t))); code != 0 {
			t.Errorf("restored capture: exit %d: %s", code, stderr)
		}
	})

	c := passingCapture(contracts, "linux", 3, fixtureActive)
	good := c.args(t, c.encode(t))
	with := func(flag, value string) []string {
		args := slices.Clone(good)
		args[slices.Index(args, flag)+1] = value
		return args
	}
	without := func(flag string) []string {
		i := slices.Index(good, flag)
		return slices.Delete(slices.Clone(good), i, i+2)
	}
	for name, args := range map[string][]string{
		"no arguments":     {},
		"unknown command":  append([]string{"shard"}, good[1:]...),
		"help":             {"shards", "-h"},
		"unknown flag":     append(slices.Clone(good), "--extra"),
		"positional":       append(slices.Clone(good), "extra"),
		"no contracts":     without("--contracts"),
		"no goos":          without("--goos"),
		"no count":         without("--count"),
		"no sha":           without("--sha"),
		"no run ID":        without("--run-id"),
		"no attempt":       without("--attempt"),
		"no workers":       without("--workers"),
		"unknown goos":     with("--goos", "plan9"),
		"count zero":       with("--count", "0"),
		"count padded":     with("--count", "03"),
		"count signed":     with("--count", "+3"),
		"count word":       with("--count", "three"),
		"count overflow":   with("--count", "99999999999999999999"),
		"attempt zero":     with("--attempt", "0"),
		"attempt negative": with("--attempt", "-1"),
		"short sha":        with("--sha", "0123456"),
		"uppercase sha":    with("--sha", strings.ToUpper(testSHA)),
		"run ID":           with("--run-id", "0991"),
	} {
		t.Run("usage/"+name, func(t *testing.T) {
			if code, stderr := invoke(t, args); code != 2 || !strings.Contains(stderr, "usage") {
				t.Errorf("exit %d, stderr %q; want usage exit 2", code, stderr)
			}
		})
	}
	for name, args := range map[string][]string{
		"missing workers file":     with("--workers", filepath.Join(t.TempDir(), "absent.json")),
		"missing contracts":        with("--contracts", filepath.Join(t.TempDir(), "absent")),
		"count beyond the records": with("--count", "4"),
		"huge count":               with("--count", "9000000000000000000"),
	} {
		t.Run("evidence/"+name, func(t *testing.T) {
			if code, stderr := invoke(t, args); code != 1 {
				t.Errorf("exit %d, stderr %q; want exit 1", code, stderr)
			}
		})
	}
}
