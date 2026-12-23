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
	// Exception (kentonium3/agent-bus#337): the CLI's resumeWindow default and
	// its one reader, resumeStartsFresh, in start_decision.go. Each line below
	// is excused once, by its exact text, in that file only. Mission
	// seat-restart-01MAGJTN slice 2 (FR-003) has seat.start return an
	// authoritative resume/fresh/recover disposition and removes this
	// exception with the constant.
	const excusedFile = "../cli/start_decision.go"
	excused := map[string]bool{
		"// resumeWindow is the resume window (D109): seven days from a rule":       true,
		"const resumeWindow = 7 * 24 * time.Hour":                                   true,
		`return r.Cause == "rule" && err == nil && now.After(at.Add(resumeWindow))`: true,
	}
	scan := func(path string) {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for n, line := range strings.Split(string(raw), "\n") {
			if text := strings.TrimSpace(line); filepath.ToSlash(path) == excusedFile && excused[text] {
				delete(excused, text)
				continue
			}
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
	for text := range excused {
		t.Errorf("%s no longer has the excused line %q; remove it from the exception", excusedFile, text)
	}
}
