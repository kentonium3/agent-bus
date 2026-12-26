package gates

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Risk guarded (D134, the lead's ruling (a) of 2026-12-26): a code is delegated
// to a Go test that does not exist, cannot run in CI's untagged job, never
// names the code, or never starts the attach process; or a code that a CLI or
// HTTP vector could cover escapes its vector by naming a Go test.
func TestCoverageDelegationGoTestControls(t *testing.T) {
	const good = `package wake

import "testing"

func TestJoinFormOutcomes(t *testing.T) {
	bus := startCandidateBus(t, buildCandidate(t))
	for _, code := range []string{"join_cancelled"} {
		t.Run(code, func(t *testing.T) { bus.command("attach", "--conversation", "example-conversation") })
	}
}
`
	const entry = `[{"code": "sample", "owner": "owner-contracts"}, {"code": "join_cancelled", "owner": "owner-contracts", "go_test": "internal/wake.TestJoinFormOutcomes"}]`
	const catalogue = `{"codes": [{"code": "sample"}, {"code": "join_cancelled"}]}`
	replace := func(old, new string) string {
		if !strings.Contains(good, old) {
			t.Fatalf("the good source has no %q", old)
		}
		return strings.Replace(good, old, new, 1)
	}
	for _, tc := range []struct {
		name, source, delegation, catalogue, diagnostic string
	}{
		{"good", good, entry, catalogue, ""},
		{"missing-test", replace("TestJoinFormOutcomes", "TestJoinFormOutcome"), entry, catalogue, "named test is missing"},
		{"missing-package", "", entry, catalogue, "named test is missing"},
		{"helper-file-only", replace("TestJoinFormOutcomes(t *testing.T)", "testJoinFormOutcomes(t *testing.T)"), entry, catalogue, "named test is missing"},
		{"no-literal", replace(`"join_cancelled"`, `"join_declined"`), entry, catalogue, "code literal is absent from the test"},
		{"literal-outside-test", replace(`"join_cancelled"`, `code`) + "\nconst code = \"join_cancelled\"\n", entry, catalogue, "code literal is absent from the test"},
		{"skip", replace("bus := ", "t.Skip(\"later\")\n\tbus := "), entry, catalogue, "test can skip"},
		{"skipf-in-subtest", replace("{ bus.command", "{ t.Skipf(\"later\"); bus.command"), entry, catalogue, "test can skip"},
		{"environment", replace("bus := ", "if os.Getenv(\"EXAMPLE_CANDIDATE\") == \"\" {\n\t\treturn\n\t}\n\tbus := "), entry, catalogue, "test reads the environment"},
		{"build-tag", "//go:build hostedintegration\n\n" + good, entry, catalogue, "test file has a build constraint"},
		{"old-build-tag", "// +build hostedintegration\n\n" + good, entry, catalogue, "test file has a build constraint"},
		{"no-harness", replace("startCandidateBus(t, buildCandidate(t))", "startBus(t, false)"), entry, catalogue, "test does not start the attach process"},
		{"no-attach", replace(`"attach", `, ""), entry, catalogue, "test does not start the attach process"},
		{"code-outside-list", replace(`"join_cancelled"`, `"sample"`), `[{"code": "sample", "owner": "owner-contracts", "go_test": "internal/wake.TestJoinFormOutcomes"}]`, `{"codes": [{"code": "sample"}]}`,
			"go_test is allowed only for the listed codes with no CLI or HTTP surface"},
		{"unrelated-owner", good, strings.ReplaceAll(entry, `"join_cancelled", "owner": "owner-contracts"`, `"join_cancelled", "owner": "base-contracts"`), catalogue, "owner base chain does not include"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := readDelegationFixture(t, "good")
			maps.Copy(files, map[string][]byte{
				"base-contracts/catalogue.json":           []byte(tc.catalogue),
				"base-contracts/coverage-delegation.json": []byte(tc.delegation),
			})
			root := t.TempDir()
			writeDelegationTree(t, root, files)
			if tc.source != "" {
				dir := filepath.Join(root, "internal", "wake")
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				name := "joinform_test.go"
				if tc.name == "helper-file-only" {
					name = "joinform.go" // Only _test.go files hold tests.
				}
				if err := os.WriteFile(filepath.Join(dir, name), []byte(tc.source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			got := checkDelegations(root, root)
			if tc.diagnostic == "" {
				if len(got) != 0 {
					t.Fatalf("got %v, want no findings", got)
				}
			} else if len(got) != 1 || !strings.Contains(got[0], tc.diagnostic) {
				t.Fatalf("got %v, want one finding containing %q", got, tc.diagnostic)
			}
		})
	}
}

// Risk guarded (D134): a code on the gate's list has no place in the versioned
// result schema of either join tool, so the Go test that covers it has no
// contract to assert against.
func TestGoTestCodesAreInTheJoinToolSchemas(t *testing.T) {
	checkRealTree(t, func(root string) []string {
		data, err := os.ReadFile(filepath.Join(root, "docs", "design", "slice-4a-contracts", "schemas", "local", "mcp-tools.schema.json"))
		if err != nil {
			return []string{"cannot read the tool descriptors"}
		}
		var failures []string
		for _, code := range goTestCodes {
			if !strings.Contains(string(data), `"`+code+`"`) {
				failures = append(failures, "the tool descriptors do not name "+code)
			}
		}
		return failures
	})
}
