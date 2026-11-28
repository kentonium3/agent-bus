package schemacheck

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestContracts(t *testing.T) {
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		} else if !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate go.mod")
		}
		dir = parent
	}
	if err := Check(filepath.Join(dir, "docs", "design", "slice-1-contracts")); err != nil {
		t.Fatal(err)
	}
}

func TestCheckLocalReferencesAndErrors(t *testing.T) {
	dir := t.TempDir()
	write := func(name, contents string) {
		t.Helper()
		file := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("catalogue.json", `{}`)
	write("vectors/group/example.json", `{}`)
	write("schemas/root.schema.json", `{"$ref":"parts/value.schema.json"}`)
	write("schemas/parts/value.schema.json", `{"type":"integer"}`)
	if err := Check(dir); err != nil {
		t.Fatal(err)
	}

	write("schemas/remote.schema.json", `{"$ref":"https://example.invalid/schema"}`)
	write("schemas/broken.schema.json", `{"type":"not-a-type"}`)
	write("vectors/group/example.json", `{} {}`)
	write("catalogue.json", `{`)
	err := Check(dir)
	if err == nil {
		t.Fatal("expected failures")
	}
	for _, name := range []string{"remote.schema.json", "broken.schema.json", "example.json", "catalogue.json"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("missing error for %s in %v", name, err)
		}
	}
}

func TestAbsolutePathPattern(t *testing.T) {
	pattern, err := compilePattern(`^/.{0,4095}$`)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		path string
		want bool
	}{
		{"/", true},
		{"/" + strings.Repeat("x", 4095), true},
		{"/" + strings.Repeat("x", 4096), false},
		{"relative", false},
		{"/line\nbreak", false},
	} {
		if got := pattern.MatchString(test.path); got != test.want {
			t.Errorf("match for path of length %d = %t, want %t", len(test.path), got, test.want)
		}
	}
}
