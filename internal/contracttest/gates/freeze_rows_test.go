package gates

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

type freezePin struct {
	heading string
	table   int
	label   string
	digest  string
}

// RED stub: replaced in phase 2
func checkFreezeRows(root string, pins []freezePin) []string { return nil }

// RED stub: replaced in phase 2
func buildPins(root string) []freezePin { return nil }

func TestFreezeRowsDetectsDeletedD32(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	const path = sliceOne + "/freeze.md"
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(string(data), "\n")
	row, matches := -1, 0
	for i, line := range lines {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		label, _, ok := strings.Cut(line[1:], "|")
		if ok && strings.TrimSpace(label) == "D32" {
			row = i
			matches++
		}
	}
	if matches != 1 {
		t.Fatalf("found %d D32 table rows, want exactly one", matches)
	}
	lines = slices.Delete(lines, row, row+1)

	tempRoot := t.TempDir()
	tempPath := filepath.Join(tempRoot, path)
	if err := os.MkdirAll(filepath.Dir(tempPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tempPath, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if failures := checkFreeze(tempRoot); len(failures) != 0 {
		t.Fatalf("checkFreeze returned %v after deleting D32, want zero failures", failures)
	}

	realPins := buildPins(root)
	failures := checkFreezeRows(tempRoot, realPins)
	for _, failure := range failures {
		if strings.Contains(failure, "removed frozen row") && strings.Contains(failure, "D32") {
			return
		}
	}
	t.Fatalf("checkFreezeRows returned %v, want a failure containing %q and %q", failures, "removed frozen row", "D32")
}
