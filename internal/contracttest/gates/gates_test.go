package gates

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

const (
	sliceOne  = "docs/design/slice-1-contracts"
	sliceFour = "docs/design/slice-4-contracts"
)

func checkRealTree(t *testing.T, check func(string) []string) {
	t.Helper()
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	if failures := check(root); len(failures) != 0 {
		t.Errorf("real tree:\n%s", strings.Join(failures, "\n"))
	}
}

func checkControl(t *testing.T, check func(string) []string, control string, want ...string) {
	t.Helper()
	failures := check(filepath.Join("testdata", control))
	if len(failures) != len(want) {
		t.Fatalf("control %s: got %v, want %d violations", control, failures, len(want))
	}
	for _, message := range want {
		found := false
		for _, failure := range failures {
			found = found || strings.Contains(failure, message)
		}
		if !found {
			t.Errorf("control %s: missing %q in %v", control, message, failures)
		}
	}
}

func readFile(root, path string, failures *[]string) ([]byte, bool) {
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		*failures = append(*failures, filepath.ToSlash(path)+": cannot read file")
	}
	return data, err == nil
}

func walkFiles(root, dir string, failures *[]string, visit func(string)) {
	err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err == nil {
			visit(filepath.ToSlash(relative))
		}
		return err
	})
	if err != nil {
		*failures = append(*failures, dir+": cannot walk directory")
	}
}

func violation(path string, line int, message string) string {
	return fmt.Sprintf("%s:%d: %s", path, line, message)
}

func markdownLines(data []byte) []string {
	return strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
}

func markdownStructure(lines []string) (map[int]string, []bool) {
	headings := make(map[int]string)
	fenced := make([]bool, len(lines))
	var fence string
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			fenced[i] = true
			marker := strings.TrimLeft(trimmed, trimmed[:1])
			delimiter := trimmed[:len(trimmed)-len(marker)]
			switch {
			case fence == "":
				fence = delimiter
			case strings.HasPrefix(delimiter, fence) && marker == "":
				fence = ""
			}
			continue
		}
		if fence != "" {
			fenced[i] = true
			continue
		}
		hashes, title, ok := strings.Cut(line, " ")
		if ok && len(hashes) >= 1 && len(hashes) <= 6 && strings.Trim(hashes, "#") == "" {
			headings[i] = strings.TrimSpace(title)
		}
	}
	return headings, fenced
}
