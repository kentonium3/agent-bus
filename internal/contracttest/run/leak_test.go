package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
)

func TestStderrAssertions(t *testing.T) {
	pkg := selfTestPackage(t)
	for _, tc := range []struct {
		id, want string
	}{
		{"clean-stderr", ""},
		{"leaked-key", `stderr_assert: step "lost-send" stderr contains not_contains_vars[0]`},
		{"unknown-label", `stderr_assert: unresolved step label "unknown"`},
	} {
		t.Run(tc.id, func(t *testing.T) {
			dir := t.TempDir()
			record := filepath.Join(dir, "attempt-copy.json")
			preset := map[string]match.Value{"attempt.copy": {V: record}}
			x := workspaceExecutor(t, dir)
			x.cli, x.schemas = fakeCLI, newSchemaCheck(pkg)
			x.vars.seed(preset)
			var reason string
			for _, suite := range pkg.Suites {
				for _, vector := range suite.Vectors {
					if vector.ID == tc.id {
						if err := x.runSteps(t.Context(), vector.Steps, nil, vector.Pointer); err != nil {
							reason = x.vars.redact(err.Error())
						}
					}
				}
			}
			checkStderrResult(t, record, reason, tc.want)
		})
	}
}

func TestLeakRunReport(t *testing.T) {
	requireLoopback(t)
	record := filepath.Join(t.TempDir(), "attempt-copy.json")
	report := Run(t.Context(), selfTestPackage(t), Options{
		CLI: fakeCLI, Only: []string{"leaked-key"}, Preset: map[string]match.Value{"attempt.copy": {V: record}},
	})
	assertResults(t, report, map[string]string{"leaked-key": "failed"})
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	checkStderrResult(t, record, report.Results[0].Reason, "stderr_assert: step")
	assertNoCapturedSecret(t, record, string(data))
}

func checkStderrResult(t *testing.T, file, reason, want string) {
	t.Helper()
	assertNoCapturedSecret(t, file, reason)
	if want != "" && !strings.Contains(reason, want) || want == "" && reason != "" {
		t.Errorf("unexpected stderr assertion result: %q", reason)
	}
}

func assertNoCapturedSecret(t *testing.T, file, output string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal("CLI did not create its attempt record")
	}
	var record struct {
		RetryKey string `json:"retry_key"`
	}
	if json.Unmarshal(data, &record) != nil || record.RetryKey == "" {
		t.Fatal("CLI did not write a retry key")
	}
	if strings.Contains(output, record.RetryKey) || strings.Contains(output, "private diagnostic") {
		t.Fatal("runner output exposed captured stderr")
	}
}
