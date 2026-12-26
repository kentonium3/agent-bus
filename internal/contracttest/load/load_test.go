package load

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMinimal(t *testing.T) {
	pkg, findings := Load("testdata/minimal")
	if len(findings) != 0 {
		t.Fatalf("load findings: %v", findings)
	}
	if len(pkg.Schemas) != 2 || len(pkg.Suites) != 1 || len(pkg.Fixtures) != 2 || len(pkg.Index) != 1 || len(pkg.Files) != 7 {
		t.Fatalf("unexpected counts: %d schemas, %d suites, %d fixtures, %d index IDs, %d files",
			len(pkg.Schemas), len(pkg.Suites), len(pkg.Fixtures), len(pkg.Index), len(pkg.Files))
	}
	rows := pkg.Index["example"]
	if len(rows) != 1 || rows[0].Section != "Example" || rows[0].Line != 7 {
		t.Fatalf("unexpected vector rows: %v", rows)
	}
	if child := pkg.Fixtures["child"]; child == nil || child.Extends == nil || *child.Extends != "root" {
		t.Fatal("expected child fixture to extend root")
	}
}

func TestLoadNegative(t *testing.T) {
	for _, tc := range []struct{ name, file, contents, message, reportedFile string }{
		{"fixture cycle", "vectors/fixtures/root.json", `{"fixture":"root","extends":"child","steps":[]}`, "fixture inheritance cycle", "vectors/fixtures/child.json"},
		{"unknown fixture", "vectors/fixtures/root.json", `{"fixture":"root","extends":"missing","steps":[]}`, "unknown parent fixture", ""},
		{"duplicate schema", "schemas/second.schema.json", `{"$id":"urn:agent-bus:contract:common:1"}`, "duplicate schema $id", ""},
		{"duplicate code", "catalogue.json", `{"codes":[{"code":"ok"},{"code":"ok"}]}`, "duplicate catalogue code", ""},
		{"duplicate suite", "vectors/b.json", `{"suite":"a","vectors":[]}`, "duplicate suite", ""},
		{"unknown document", "vectors/b.json", `{}`, "expected a named suite", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS("testdata/minimal")); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, tc.file), []byte(tc.contents), 0o644); err != nil {
				t.Fatal(err)
			}
			_, findings := Load(dir)
			expectedFile := tc.file
			if tc.reportedFile != "" {
				expectedFile = tc.reportedFile
			}
			if len(findings) != 1 || findings[0].File != expectedFile || findings[0].Check != "load" ||
				!strings.Contains(findings[0].Message, tc.message) {
				t.Fatalf("unexpected findings: %v", findings)
			}
		})
	}
}

func TestLoadSliceOne(t *testing.T) {
	root, err := FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "docs", "design", "slice-1-contracts")
	if _, err := fs.Stat(os.DirFS(dir), "contract-tests.md"); err != nil {
		t.Fatal(err)
	}
	pkg, findings := Load(dir)
	if len(pkg.Schemas) == 0 || len(pkg.Suites) == 0 || len(pkg.Fixtures) == 0 || len(pkg.Index) == 0 {
		t.Fatalf("expected positive real-package counts; load findings: %v", findings)
	}
}

func TestLoadCoverageDelegations(t *testing.T) {
	for _, tc := range []struct{ name, contents, message string }{
		{"empty array", `[]`, ""},
		{"valid", `[{"code":"sample","owner":"slice-6-contracts"}]`, ""},
		{"object", `{}`, "expected an array"},
		{"null", `null`, "expected an array"},
		{"null entry", `[null]`, "exactly code and owner"},
		{"missing key", `[{"code":"sample"}]`, "exactly code and owner"},
		{"extra key", `[{"code":"sample","owner":"next","extra":"value"}]`, "exactly code and owner"},
		{"case mismatch", `[{"Code":"sample","owner":"next"}]`, "exactly code and owner"},
		{"duplicate key", `[{"code":"sample","code":"other","owner":"next"}]`, "exactly code and owner"},
		{"empty code", `[{"code":"","owner":"next"}]`, "non-empty strings"},
		{"empty owner", `[{"code":"sample","owner":""}]`, "non-empty strings"},
		{"non-string", `[{"code":"sample","owner":1}]`, "non-empty strings"},
		{"path", `[{"code":"sample","owner":"../next"}]`, "invalid owner package id"},
		{"long owner", `[{"code":"sample","owner":"` + strings.Repeat("x", 64) + `"}]`, "invalid owner package id"},
		{"duplicate code", `[{"code":"sample","owner":"next"},{"code":"sample","owner":"other"}]`, "duplicate delegation"},
		{"go test", `[{"code":"sample","owner":"next","go_test":"internal/wake.TestSample"}]`, ""},
		{"empty go test", `[{"code":"sample","owner":"next","go_test":""}]`, "non-empty strings"},
		{"go test path", `[{"code":"sample","owner":"next","go_test":"../wake.TestSample"}]`, "invalid go_test"},
		{"go test without a test name", `[{"code":"sample","owner":"next","go_test":"internal/wake.sample"}]`, "invalid go_test"},
		{"go test and extra key", `[{"code":"sample","owner":"next","go_test":"internal/wake.TestSample","extra":"value"}]`, "exactly code and owner"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS("testdata/minimal")); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, CoverageDelegationFile), []byte(tc.contents), 0600); err != nil {
				t.Fatal(err)
			}
			_, findings := Load(dir)
			if tc.message == "" {
				if len(findings) != 0 {
					t.Fatalf("unexpected findings: %v", findings)
				}
			} else if len(findings) != 1 || findings[0].File != CoverageDelegationFile ||
				findings[0].Check != "load" || !strings.Contains(findings[0].Message, tc.message) {
				t.Fatalf("got %v, want a delegation load finding containing %q", findings, tc.message)
			}
		})
	}
}

func TestIndexIgnoresCodeBlocks(t *testing.T) {
	text := strings.Join([]string{
		"## Real section",
		"   ````markdown",
		"## Fence heading",
		"```",
		"| Vector | Description |",
		"| --- | --- |",
		"| `fenced` | fake |",
		"````",
		"~~~",
		"| Vector | Description |",
		"| --- | --- |",
		"| `tilde` | fake |",
		"~~~",
		"    | Vector | Description |",
		"    | --- | --- |",
		"\t| `indented` | fake |",
		" | Vector | Description |",
		" | --- | --- |",
		" | `real` | actual |",
	}, "\n")
	index := parseIndex("contract-tests.md", text)
	rows := index["real"]
	if len(index) != 1 || len(rows) != 1 || rows[0].Section != "Real section" || rows[0].Line != 19 {
		t.Fatalf("unexpected index: %v", index)
	}
}
