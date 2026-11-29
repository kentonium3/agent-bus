package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

func TestValidateCommand(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "internal", "contracttest", "validate", "testdata", "base")
	broken := t.TempDir()
	if err := os.CopyFS(broken, os.DirFS(base)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(broken, "contract-tests.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing")
	for _, tc := range []struct {
		name, stdout, stderr string
		args                 []string
		code                 int
	}{
		{"valid", "schemas=4 files=6 vectors=2 steps=4 instances=4 errors=0\n", "", []string{base}, 0},
		{"invalid", "error: vectors/a.json[/vectors/0/id]: check index:", "", []string{broken}, 1},
		{"deferred invalid", "warning: vectors/a.json[/vectors/0/id]: check index:", "", []string{"--deferred", broken}, 0},
		{"scoped", "errors=0\n", "", []string{"--files", " ," + filepath.Join("vectors", "a.json") + ", ", broken}, 0},
		{"unknown file", "error: vectors/unknown.json: check load:", "", []string{"--files", "vectors/unknown.json", base}, 1},
		{"missing package", "error: .: check load: package directory does not exist\n", "", []string{missing}, 1},
		{"deferred missing package", "warning: .: check load: package directory does not exist\n", "", []string{"--deferred", missing}, 0},
		{"too many arguments", "", "usage:", []string{base, broken}, 2},
		{"flags after argument", "", "usage:", []string{base, "--deferred"}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := validateCommand(tc.args, &stdout, &stderr)
			if code != tc.code || !strings.Contains(stdout.String(), tc.stdout) || !strings.Contains(stderr.String(), tc.stderr) {
				t.Fatalf("got code %d, stdout %q, stderr %q", code, &stdout, &stderr)
			}
			if (tc.code == 2 && stdout.Len() != 0) || (tc.code != 2 && stderr.Len() != 0) {
				t.Fatalf("unexpected stream contents: stdout %q, stderr %q", &stdout, &stderr)
			}
			if strings.HasPrefix(tc.name, "deferred") && strings.Contains(stdout.String(), "error:") {
				t.Fatalf("expected warnings, got %q", &stdout)
			}
		})
	}
}

func TestValidateUndefinedBearerSelector(t *testing.T) {
	base := filepath.Join("..", "..", "internal", "contracttest", "validate", "testdata", "base")
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(base)); err != nil {
		t.Fatal(err)
	}
	suite := filepath.Join(dir, "vectors", "a.json")
	raw, err := os.ReadFile(suite)
	if err != nil {
		t.Fatal(err)
	}
	const marker = "synthetic-selector-marker"
	data := strings.Replace(string(raw), `"method": "GET"`, `"method": "GET", "auth":{"bearer":"`+marker+`"}`, 1)
	if err := os.WriteFile(suite, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := validateCommand([]string{dir}, &stdout, &stderr)
	if code != 1 || !strings.Contains(stdout.String(), "/vectors/1/steps/0/http/auth/bearer") {
		t.Fatal("expected a finding at the bearer selector")
	}
	if strings.Contains(stdout.String()+stderr.String(), marker) {
		t.Fatal("validate exposed the selector value")
	}
}
