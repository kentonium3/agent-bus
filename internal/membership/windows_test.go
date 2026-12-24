package membership

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Risk (NFR-001): a window becomes configurable. No CLI flag, MCP tool schema
// member or policy type member may name or read AwayHold or ResumeWindow. The
// scan matches names and references, not values: the 72-hour commitment away
// limit (commitment_away_limit_seconds) is a separate, configurable setting.
func TestAwayWindowsStayConstants(t *testing.T) {
	named := regexp.MustCompile(`(?i)away[-_]?hold|resume[-_]?window`)
	scan := func(path string) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for n, line := range strings.Split(string(raw), "\n") {
			// The frozen autostart.run reason (slice-6 surfaces.md) is an
			// outcome the CLI reports, not a window it names or reads.
			line = strings.ReplaceAll(line, `"resume_window_expired"`, "")
			if found := named.FindString(line); found != "" {
				t.Errorf("%s:%d names %q; the away windows are code constants", path, n+1, found)
			}
		}
	}
	cli, err := filepath.Glob("../cli/*.go")
	if err != nil || len(cli) == 0 {
		t.Fatalf("no CLI sources found: %v", err)
	}
	for _, path := range cli {
		if !strings.HasSuffix(path, "_test.go") {
			scan(path)
		}
	}
	// The MCP tool schemas, the policy types and the policy request shapes.
	for _, path := range []string{"../wake/testdata/tool-schema-bundles.json", "../core/types.go", "../governance/shapes.go"} {
		scan(path)
	}
}
