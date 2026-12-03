package gates

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/validate"
)

const (
	sliceFourA = "docs/design/slice-4a-contracts"
	sliceFive  = "docs/design/slice-5-contracts"
	sliceSix   = "docs/design/slice-6-contracts"
)

var frozenPackages = []string{sliceOne, sliceFourA, sliceFive, sliceSix, sliceFour}

func readFrozenIDs(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := markdownLines(data)
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	var ids []string
	seen := make(map[string]bool, len(lines))
	var previous string
	for i, id := range lines {
		switch {
		case id == "":
			return nil, fmt.Errorf("line %d: blank vector id", i+1)
		case strings.TrimSpace(id) != id:
			return nil, fmt.Errorf("line %d: surrounding whitespace", i+1)
		case strings.HasPrefix(id, "#"):
			previous = ""
			continue
		case seen[id]:
			return nil, fmt.Errorf("line %d: duplicate vector id %q", i+1, id)
		case id < previous:
			return nil, fmt.Errorf("line %d: vector id %q is out of order", i+1, id)
		}
		seen[id] = true
		ids = append(ids, id)
		previous = id
	}
	return ids, nil
}

func checkFrozenIDs(root string, frozen []string) []string {
	var failures []string
	ids := make(map[string]string)
	for _, pkg := range frozenPackages {
		for id, path := range readVectorIDs(root, filepath.Join(pkg, "vectors"), &failures) {
			if first, duplicate := ids[id]; duplicate {
				failures = append(failures, fmt.Sprintf("duplicate vector id across packages: %s (%s, %s)", id, first, path))
				continue
			}
			ids[id] = path
		}
	}
	for _, id := range frozen {
		if _, exists := ids[id]; !exists {
			failures = append(failures, "frozen vector id missing: "+id)
		}
		delete(ids, id)
	}
	for id, path := range ids {
		path = strings.TrimPrefix(path, sliceOne+"/")
		failures = append(failures, fmt.Sprintf("vector id not in frozen list: %s (%s)", id, path))
	}
	slices.Sort(failures)
	return failures
}

func TestFrozenVectorIDs(t *testing.T) {
	frozen, err := readFrozenIDs(filepath.Join("testdata", "frozen-vector-ids.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(frozen) == 0 {
		t.Fatal("frozen vector list is empty")
	}
	checkRealTree(t, func(root string) []string { return checkFrozenIDs(root, frozen) })

	file := filepath.Join("vectors", "http-common.json")
	t.Run("removed-with-row", func(t *testing.T) {
		root := copyPackages(t)
		const id = "hc-duplicate-member"
		editFrozenVector(t, root, sliceOne, file, id, "", false)
		requireValidFrozenControl(t, root, sliceOne)
		want := []string{"frozen vector id missing: " + id}
		if got := checkFrozenIDs(root, frozen); !slices.Equal(got, want) {
			t.Fatalf("failures = %q, want %q", got, want)
		}
	})
	t.Run("same-count-rename", func(t *testing.T) {
		root := copyPackages(t)
		var readFailures []string
		dir := filepath.Join(sliceOne, "vectors")
		before := readVectorIDs(root, dir, &readFailures)
		editFrozenVector(t, root, sliceOne, file, "hc-case-folded", "hc-case-folded-renamed", false)
		requireValidFrozenControl(t, root, sliceOne)
		after := readVectorIDs(root, dir, &readFailures)
		if len(readFailures) != 0 || len(after) != len(before) {
			t.Fatalf("read %d vector IDs, want %d, read failures: %v", len(after), len(before), readFailures)
		}
		want := []string{
			"frozen vector id missing: hc-case-folded",
			"vector id not in frozen list: hc-case-folded-renamed (vectors/http-common.json)",
		}
		got := checkFrozenIDs(root, frozen)
		for _, failure := range got {
			t.Logf("%s", failure)
		}
		if !slices.Equal(got, want) {
			t.Fatalf("failures = %q, want %q", got, want)
		}
	})
	t.Run("added-with-row", func(t *testing.T) {
		root := copyPackages(t)
		const id = "hc-method-copy"
		editFrozenVector(t, root, sliceOne, file, "hc-method", id, true)
		requireValidFrozenControl(t, root, sliceOne)
		want := []string{"vector id not in frozen list: hc-method-copy (vectors/http-common.json)"}
		if got := checkFrozenIDs(root, frozen); !slices.Equal(got, want) {
			t.Fatalf("failures = %q, want %q", got, want)
		}
		updated := append(slices.Clone(frozen), id)
		if got := checkFrozenIDs(root, updated); len(got) != 0 {
			t.Fatalf("failures with updated list = %q", got)
		}
	})
	t.Run("slice5-removed-with-row", func(t *testing.T) {
		root := copyPackages(t)
		const id = "ret-idle"
		editFrozenVector(t, root, sliceFive, filepath.Join("vectors", "retention.json"), id, "", false)
		requireValidFrozenControl(t, root, sliceFive)
		want := []string{"frozen vector id missing: " + id}
		got := checkFrozenIDs(root, frozen)
		if !slices.Equal(got, want) {
			t.Fatalf("failures = %q, want %q", got, want)
		}
		t.Log(got[0])
	})
	t.Run("slice5-duplicate-id", func(t *testing.T) {
		root := copyPackages(t)
		editFrozenVector(t, root, sliceFive, filepath.Join("vectors", "retention.json"), "ret-idle", "hc-duplicate-member", false)
		want := []string{
			"duplicate vector id across packages: hc-duplicate-member (" + sliceOne + "/vectors/http-common.json, " + sliceFive + "/vectors/retention.json)",
			"frozen vector id missing: ret-idle",
		}
		if got := checkFrozenIDs(root, frozen); !slices.Equal(got, want) {
			t.Fatalf("failures = %q, want %q", got, want)
		}
	})
	t.Run("empty-package", func(t *testing.T) {
		root := t.TempDir()
		for _, pkg := range frozenPackages {
			if err := os.MkdirAll(filepath.Join(root, pkg, "vectors"), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		want := make([]string, len(frozen))
		for i, id := range frozen {
			want[i] = "frozen vector id missing: " + id
		}
		slices.Sort(want)
		if got := checkFrozenIDs(root, frozen); !slices.Equal(got, want) {
			t.Fatalf("empty package: got %d failures, want one missing-id failure for each of %d entries", len(got), len(want))
		}
	})
}

func TestReadFrozenIDsRejects(t *testing.T) {
	for _, tc := range []struct {
		name string
		list string
		want string
	}{
		{"duplicate", "a\na\n", "line 2: duplicate vector id"},
		{"duplicate-across-blocks", "a\n# slice 5\na\n", "line 3: duplicate vector id"},
		{"unsorted", "b\na\n", "line 2: vector id \"a\" is out of order"},
		{"unsorted-in-slice-5", "z\n# slice 5\nb\na\n", "line 4: vector id \"a\" is out of order"},
		{"blank", "a\n\n", "line 2: blank vector id"},
		{"trailing-space", "a\nb \n", "line 2: surrounding whitespace"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "ids.txt")
			if err := os.WriteFile(path, []byte(tc.list), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := readFrozenIDs(path); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestReadFrozenIDsBlocks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ids.txt")
	if err := os.WriteFile(path, []byte("y\nz\n# slice 5\na\nb\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := []string{"y", "z", "a", "b"}
	if got, err := readFrozenIDs(path); err != nil || !slices.Equal(got, want) {
		t.Fatalf("ids = %q, err = %v, want %q", got, err, want)
	}
}

func copyPackages(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, pkg := range frozenPackages {
		copyFrozenPackage(t, root, pkg)
	}
	return root
}

func copySliceOne(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	copyFrozenPackage(t, root, sliceOne)
	return root
}

func copyFrozenPackage(t *testing.T, root, pkg string) {
	t.Helper()
	moduleRoot, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(moduleRoot, pkg)
	err = filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		dest := filepath.Join(root, pkg, rel)
		if entry.IsDir() {
			return os.MkdirAll(dest, 0o755)
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dest, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func editFrozenVector(t *testing.T, root, pkg, file, id, newID string, add bool) {
	t.Helper()
	path := filepath.Join(root, pkg, file)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var suite map[string]any
	if err := decoder.Decode(&suite); err != nil {
		t.Fatal(err)
	}
	vectors := suite["vectors"].([]any)
	index := slices.IndexFunc(vectors, func(vector any) bool {
		return vector.(map[string]any)["id"] == id
	})
	if index < 0 {
		t.Fatalf("vector %q not found in %s", id, file)
	}
	switch {
	case add:
		vector := make(map[string]any)
		for key, value := range vectors[index].(map[string]any) {
			vector[key] = value
		}
		vector["id"] = newID
		suite["vectors"] = append(vectors, vector)
	case newID == "":
		suite["vectors"] = slices.Delete(vectors, index, index+1)
	default:
		vectors[index].(map[string]any)["id"] = newID
	}
	data, err = json.MarshalIndent(suite, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	editFrozenIndexRow(t, root, pkg, id, newID, add)
}

func editFrozenIndexRow(t *testing.T, root, pkg, id, newID string, add bool) {
	t.Helper()
	path := filepath.Join(root, pkg, "contract-tests.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := markdownLines(data)
	oldCell := "| `" + id + "` |"
	newCell := "| `" + newID + "` |"
	row := -1
	for i, line := range lines {
		if strings.HasPrefix(line, oldCell) {
			if row >= 0 {
				t.Fatalf("more than one index row for %q", id)
			}
			row = i
		}
	}
	if row < 0 {
		t.Fatalf("missing index row for %q", id)
	}
	switch {
	case add:
		lines = slices.Insert(lines, row+1, newCell+strings.TrimPrefix(lines[row], oldCell))
	case newID == "":
		lines = slices.Delete(lines, row, row+1)
	default:
		lines[row] = newCell + strings.TrimPrefix(lines[row], oldCell)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

func requireValidFrozenControl(t *testing.T, root, dir string) {
	t.Helper()
	pkg, findings := load.Load(filepath.Join(root, dir))
	report := validate.Run(pkg, validate.Options{LoadFindings: findings})
	if len(report.Errors) != 0 {
		t.Fatalf("mutated package is invalid: %+v", report.Errors)
	}
}
