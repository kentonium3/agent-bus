package gates

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

func TestSlice6bDefinitions(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "docs", "design", "slice-6-contracts")
	for _, file := range []string{"systemd.service", "launchd.plist", "task.xml"} {
		t.Run(file, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join(dir, "units", file))
			if err != nil {
				t.Fatal(err)
			}
			if len(content) == 0 {
				t.Fatal("empty unit golden")
			}
			if bytes.ContainsRune(content, '\r') {
				t.Error("unit golden must use LF line endings")
			}
		})
	}

	pkg, findings := load.Load(dir)
	if len(findings) != 0 {
		t.Fatalf("load slice-6 contracts: %v", findings)
	}
	compiler := load.NewCompiler(pkg)
	for _, id := range []string{
		"urn:agent-bus:contract:local.service-unit:1",
		"urn:agent-bus:contract:local.controller-run:1",
	} {
		if _, err := compiler.Compile(id); err != nil {
			t.Errorf("compile %s: %v", id, err)
		}
	}
}
