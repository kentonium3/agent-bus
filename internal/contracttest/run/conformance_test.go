package run

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

var integrationBuild struct {
	once   sync.Once
	binary []byte
	err    error
}

func buildIntegrationRunner(t *testing.T) string {
	t.Helper()
	integrationBuild.once.Do(func() {
		integrationBuild.binary, integrationBuild.err = os.ReadFile(buildContractTest(t).runner)
	})
	if integrationBuild.err != nil {
		t.Fatal("cannot read built contract-test binary")
	}
	name := "contract-test"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(t.TempDir(), name)
	if os.WriteFile(path, integrationBuild.binary, 0700) != nil {
		t.Fatal("cannot install contract-test binary")
	}
	return path
}

func integrationTemp(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(name, dir)
	}
}

func runIntegrationCLI(t *testing.T, binary, stub, path, only string, jsonReport bool) ([]byte, []byte) {
	t.Helper()
	args := []string{"run", "--cli", stub, "--listen-host", "127.0.0.1"}
	if only != "" {
		args = append(args, "--only", only)
	}
	if jsonReport {
		args = append(args, "--json")
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(t.Context(), binary, append(args, path)...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatal("expected managed contract-test run to exit 1")
	}
	return out, stderr.Bytes()
}

func decodeIntegrationReport(t *testing.T, out []byte) Report {
	t.Helper()
	var report Report
	if json.Unmarshal(out, &report) != nil {
		t.Fatal("cannot decode managed JSON report")
	}
	return report
}

func loadIntegrationPackage(t *testing.T, path string) *model.Package {
	t.Helper()
	pkg, findings := load.Load(path)
	if len(findings) != 0 {
		t.Fatalf("cannot load integration package (%d findings)", len(findings))
	}
	return pkg
}

type conformanceExpectation struct {
	ci              bool
	platformPending string
}

func expectedConformance(t *testing.T, pkg *model.Package, goos string) map[string]conformanceExpectation {
	t.Helper()
	expected := make(map[string]conformanceExpectation, len(pkg.Index))
	reg := defaultRegistry()
	var rehearsals []string
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if _, exists := expected[vector.ID]; exists || len(pkg.Index[vector.ID]) != 1 {
				t.Errorf("%s: expected one vector and one index row", vector.ID)
			}
			ci := vector.CI == nil || *vector.CI
			setup := suite.Setup
			if vector.Setup != nil {
				setup = *vector.Setup
			}
			chain, ok := fixtureChain(pkg, setup)
			if !ok {
				t.Fatalf("%s: cannot resolve fixture chain", vector.ID)
			}
			expectation := conformanceExpectation{ci: ci}
			if reason, _ := preflightWith(reg, chain, &vector, Managed, goos); reason == "os:"+goos {
				expectation.platformPending = reason
			}
			expected[vector.ID] = expectation
			if !ci {
				rehearsals = append(rehearsals, vector.ID)
			}
		}
	}
	for id := range pkg.Index {
		if _, ok := expected[id]; !ok {
			t.Errorf("%s: index row has no loaded vector", id)
		}
	}
	slices.Sort(rehearsals)
	want := []string{"lx-expired-before-sweep", "rh-durable-publication", "rh-power-loss", "st-request-expiry"}
	if !slices.Equal(rehearsals, want) {
		t.Errorf("unexpected ci:false ids %v", rehearsals)
	}
	return expected
}

var stubConformancePasses = map[string]struct{}{
	"cl-install-tuple":  {},
	"cl-run":            {},
	"st-lockout-record": {},
	"st-program-record": {},
	// D121: a fixed wake test observes these two, whatever the target is.
	"attach-reconnect-current-binding": {},
	"attach-resume-launch-first":       {},
}

func gradeConformance(report Report, expected map[string]conformanceExpectation, goos string) []string {
	var findings []string
	counts := make(map[string]int)
	unseen := maps.Clone(expected)
	for _, row := range report.Results {
		counts[row.Outcome]++
		expectation, known := expected[row.ID]
		_, wantPass := stubConformancePasses[row.ID]
		_, first := unseen[row.ID]
		delete(unseen, row.ID)
		problem := ""
		switch {
		case !known:
			problem = "unexpected id"
		case !first:
			problem = "duplicate id"
		case expectation.platformPending == "os:"+goos:
			if row.Outcome != "pending" || row.Reason != expectation.platformPending {
				problem = "expected platform pending"
			}
		case wantPass:
			if row.Outcome != "passed" {
				problem = "expected root fixture pass"
			}
		case !expectation.ci:
			switch row.Reason {
			case "harness:rule_sweep_hold", "harness:fault_injector", "harness:reboot_client", "harness:attempt_files_assert":
				if row.Outcome != "pending" {
					problem = "expected pending rehearsal"
				}
			default:
				problem = "expected pending rehearsal"
			}
		case row.Outcome == "failed" && row.Reason != "":
		case goos != "linux" && row.Outcome == "pending" && row.Reason == "managed-only":
		default:
			problem = "expected CI vector failure with a reason"
		}
		if problem != "" {
			findings = append(findings, fmt.Sprintf("%s %s %s (%s)", row.ID, row.Outcome, row.Reason, problem))
		}
	}
	if report.Total != len(expected) || report.Total != len(report.Results) ||
		report.Passed != counts["passed"] || report.Failed != counts["failed"] || report.Pending != counts["pending"] {
		findings = append(findings, fmt.Sprintf(
			"report invalid totals: total=%d passed=%d failed=%d pending=%d, rows=%d passed=%d failed=%d pending=%d, expected vectors=%d",
			report.Total, report.Passed, report.Failed, report.Pending,
			len(report.Results), counts["passed"], counts["failed"], counts["pending"], len(expected),
		))
	}
	for id := range unseen {
		findings = append(findings, id+" missing no report row")
	}
	slices.Sort(findings)
	return findings
}

func TestConformanceFrozenPackage(t *testing.T) {
	requireLoopback(t)
	integrationTemp(t)
	path := frozenProviderPackage()
	expected := expectedConformance(t, loadIntegrationPackage(t, path), runtime.GOOS)
	stub, binary := buildStubTarget(t, ""), buildIntegrationRunner(t)
	start := time.Now()
	out, _ := runIntegrationCLI(t, binary, stub, path, "", true)
	t.Logf("conformance run: %s", time.Since(start))
	report := decodeIntegrationReport(t, out)
	for _, finding := range gradeConformance(report, expected, runtime.GOOS) {
		t.Error(finding)
	}
	t.Logf("managed JSON report: total=%d passed=%d failed=%d pending=%d", report.Total, report.Passed, report.Failed, report.Pending)
	if runtime.GOOS == "linux" && !t.Failed() {
		t.Run("real-report-controls", func(t *testing.T) {
			checkConformanceControls(t, report, expected)
		})
	}
}

func TestGradeConformanceControls(t *testing.T) {
	expected := map[string]conformanceExpectation{
		"ci-vector": {ci: true}, "cl-install-tuple": {ci: true}, "cl-run": {ci: true}, "rh-power-loss": {},
	}
	report := Report{Total: len(expected), Passed: 2, Failed: 1, Pending: 1, Results: []VectorResult{
		{ID: "ci-vector", Outcome: "failed", Reason: "operation failed"},
		{ID: "cl-install-tuple", Outcome: "passed"},
		{ID: "cl-run", Outcome: "passed"},
		{ID: "rh-power-loss", Outcome: "pending", Reason: "harness:fault_injector"},
	}}
	if findings := gradeConformance(report, expected, "linux"); len(findings) != 0 {
		t.Fatalf("valid report had %d findings", len(findings))
	}
	checkConformanceControls(t, report, expected)
}

func TestGradeConformanceDarwin(t *testing.T) {
	const id = "cli-kill-after-send"
	pkg := loadIntegrationPackage(t, frozenProviderPackage())
	loaded := expectedConformance(t, pkg, "darwin")
	expectation, ok := loaded[id]
	if !ok || expectation.platformPending != "os:darwin" {
		t.Fatal("expected the loaded vector to be pending on Darwin")
	}
	expected := map[string]conformanceExpectation{id: expectation}
	report := Report{Total: 1, Pending: 1, Results: []VectorResult{
		{ID: id, Outcome: "pending", Reason: "os:darwin"},
	}}
	if findings := gradeConformance(report, expected, "darwin"); len(findings) != 0 {
		t.Fatalf("Darwin report findings: %v", findings)
	}
	if findings := gradeConformance(report, expected, "linux"); len(findings) != 1 || !strings.HasPrefix(findings[0], id+" ") {
		t.Fatalf("expected Linux to flag the Darwin-only result, got %v", findings)
	}
}

func checkConformanceControls(t *testing.T, report Report, expected map[string]conformanceExpectation) {
	const rehearsal, root = "rh-power-loss", "cl-run"
	var ciID string
	for _, row := range report.Results {
		if _, wantPass := stubConformancePasses[row.ID]; expected[row.ID].ci && !wantPass {
			ciID = row.ID
			break
		}
	}
	if ciID == "" {
		t.Fatal("no ordinary CI vector in the report")
	}
	for _, tc := range []struct{ name, id, outcome, reason string }{
		{"missing", ciID, "", ""},
		{"duplicate", ciID, "duplicate", ""},
		{"pending-harness", ciID, "pending", "harness:relay"},
		{"pending-platform", ciID, "pending", "os:windows"},
		{"unexpected-pass", ciID, "passed", ""},
		{"empty-failure-reason", ciID, "failed", ""},
		{"rehearsal-failed", rehearsal, "failed", ""},
		{"root-failed", root, "failed", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			broken := report
			broken.Results = slices.Clone(report.Results)
			i := slices.IndexFunc(broken.Results, func(row VectorResult) bool { return row.ID == tc.id })
			if i < 0 {
				t.Fatalf("%s missing from control input", tc.id)
			}
			switch tc.outcome {
			case "":
				broken.Results = slices.Delete(broken.Results, i, i+1)
			case "duplicate":
				broken.Results = append(broken.Results, broken.Results[i])
			default:
				count := map[string]*int{"passed": &broken.Passed, "failed": &broken.Failed, "pending": &broken.Pending}
				*count[broken.Results[i].Outcome]--
				*count[tc.outcome]++
				broken.Results[i].Outcome, broken.Results[i].Reason = tc.outcome, tc.reason
			}
			findings := gradeConformance(broken, expected, "linux")
			for _, finding := range findings {
				if strings.HasPrefix(finding, tc.id+" ") {
					t.Log(finding)
					return
				}
			}
			t.Fatalf("expected a finding for %s, got %v", tc.id, findings)
		})
	}
	t.Run("counter-swap", func(t *testing.T) {
		broken := report
		broken.Passed++
		broken.Failed--
		findings := gradeConformance(broken, expected, "linux")
		if len(findings) != 1 || !strings.HasPrefix(findings[0], "report invalid totals") {
			t.Fatalf("expected one report totals finding, got %v", findings)
		}
	})
}

func twoPartPackage() string {
	return filepath.Join("testdata", "twopartpkg")
}

func integrationVector(t *testing.T, pkg *model.Package, id string) model.Vector {
	t.Helper()
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if vector.ID == id {
				return vector
			}
		}
	}
	t.Fatalf("%s: integration vector missing", id)
	return model.Vector{}
}

func controlPointer(t *testing.T, vector model.Vector, matches func(model.Step) bool) string {
	t.Helper()
	for _, step := range vector.Steps {
		if matches(step) && step.Pointer != "" {
			return step.Pointer
		}
	}
	t.Fatalf("%s: expected step is missing", vector.ID)
	return ""
}

func isStore(step model.Step) bool { return step.Store != nil }

func httpPath(path string) func(model.Step) bool {
	return func(step model.Step) bool { return step.HTTP != nil && step.HTTP.Path == path }
}

func TestTwoPartCopies(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("managed fake-provider integration is Linux-only in slice 1")
	}
	requireLoopback(t)
	integrationTemp(t)
	pkg := loadIntegrationPackage(t, twoPartPackage())
	want := make(map[string]string)
	failure := make(map[string]struct{ pointer, reason string })
	for _, id := range []string{
		"tp-wrong-nonce", "tp-readiness-timing", "tp-last-notified", "tp-rotation-lost",
		"tp-ack-nonce-lost", "tp-store-roundtrip",
	} {
		want[id] = "passed"
	}
	for _, tc := range []struct {
		id     string
		step   func(model.Step) bool
		reason string
	}{
		{"tp-wrong-nonce-control", isStore, "expected 0 records, found 1"},
		{"tp-readiness-timing-control", isStore, "expected 1 records, found 0"},
		{"tp-last-notified-control", isStore, "expected 1 records, found 0"},
		{"tp-rotation-lost-control", httpPath("/v1/test/rotation"), "number differs"},
		{"tp-ack-nonce-lost-control", func(step model.Step) bool {
			return step.Harness != nil && step.Harness.Action == "channel_candidate_assert" &&
				bytes.Contains(step.Harness.Args, []byte(`"nonce"`))
		}, "channel candidate nonce differs"},
		{"tp-store-roundtrip-control", isStore, "boolean differs"},
		{"tp-store-stub-blind-control", httpPath("/v1/stub/seed"), "boolean differs"},
	} {
		want[tc.id] = "failed"
		failure[tc.id] = struct{ pointer, reason string }{controlPointer(t, integrationVector(t, pkg, tc.id), tc.step), tc.reason}
	}
	ids := slices.Sorted(maps.Keys(want))
	out, _ := runIntegrationCLI(t, buildIntegrationRunner(t), buildStubTarget(t, ""), twoPartPackage(), strings.Join(ids, ","), true)
	report := decodeIntegrationReport(t, out)
	if report.Total != len(want) || len(report.Results) != len(want) {
		t.Fatal("unexpected two-part report size")
	}
	rows := gradeJSONReport(t, report, want)
	for _, id := range ids {
		if expected, ok := failure[id]; ok {
			row := rows[id]
			if !strings.HasPrefix(row.Reason, expected.pointer+": ") || !strings.Contains(row.Reason, expected.reason) {
				t.Errorf("%s: expected %s (%s), got %s", id, expected.pointer, expected.reason, row.Reason)
			} else {
				t.Logf("%s %s %s", id, row.Outcome, row.Reason)
			}
		}
	}
}
