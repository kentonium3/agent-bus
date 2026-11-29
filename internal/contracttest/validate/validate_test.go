package validate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const suiteFile = "vectors/a.json"

func validateDir(dir string, opts Options) model.ValidateReport {
	pkg, findings := load.Load(dir)
	opts.LoadFindings = findings
	return Run(pkg, opts)
}

func TestBase(t *testing.T) {
	report := validateDir("testdata/base", Options{})
	if len(report.Errors) != 0 {
		t.Fatalf("base findings: %v", report.Errors)
	}
	if report.Schemas != 4 || report.Files != 6 || report.Vectors != 2 || report.Steps != 4 || report.Instances != 4 {
		t.Fatalf("unexpected counts: %+v", report)
	}
}

func TestNegativeControls(t *testing.T) {
	for _, tc := range []struct {
		name, file, old, replacement, check, pointer, message string
	}{
		{"unknown ref", "schemas/response.schema.json", "common:1", "unknown:1", "2", "/allOf/0/$ref", "no local schema"},
		{"remote ref", "schemas/response.schema.json", "urn:agent-bus:contract:common:1#/$defs/object", "https://example.invalid/schema", "2", "/allOf/0/$ref", "no local schema"},
		{"ref in unused definition", "schemas/common.schema.json", `"object":`, `"unused":{"$ref":"urn:agent-bus:contract:common:1#/$defs/missing"},"object":`, "2", "/$defs/unused/$ref", "unresolved $ref"},
		{"malformed schema keyword", "schemas/common.schema.json", `"type": "object"`, `"type": "not-a-type"`, "1", "/$defs/object/type", "schema validation failed"},
		{"RE2 pattern", "schemas/common.schema.json", `"object":`, `"unused":{"pattern":"^a{0,1001}$"},"object":`, "1", "/$defs/unused/pattern", "RE2"},
		{"vector shape", suiteFile, `"vectors": [`, `"unexpected": [`, "3", "", "schema validation failed"},
		{"bad request", suiteFile, `"body": {}`, `"body": []`, "4", "/vectors/0/steps/0/http/body", "schema validation failed"},
		{"empty request schema", suiteFile, `"request_schema": "urn:agent-bus:contract:common:1#/$defs/object"`, `"request_schema": ""`, "4", "/vectors/0/steps/0/http/body", "no local schema"},
		{"bad expected envelope", suiteFile, `"operation": "example"`, `"operation": "different"`, "4", "/vectors/0/steps/0/expect/body/operation", "schema validation failed"},
		{"wrong status", suiteFile, `"status": "ok"`, `"status": "refused"`, "6", "/vectors/0/steps/0/expect/body/status", `code "ok": status "refused" != catalogue "ok"`},
		{"wrong HTTP status", suiteFile, `"status": 201`, `"status": 404`, "6", "/vectors/0/steps/0/expect/status", "HTTP status"},
		{"wrong message", suiteFile, `"message": "Found."`, `"message": "Mismatch."`, "6", "/vectors/0/steps/0/expect/body/message", "message differs"},
		{"wrong warning", suiteFile, `"message": "Example warning."`, `"message": "Mismatch."`, "6", "/vectors/0/steps/0/expect/body/warnings/0/message", "message differs"},
		{"wrong next step", suiteFile, "Check the name.", "Choose one.", "6", "/vectors/1/steps/0/expect/body/next_step/text", "next_step text differs"},
		{"variable timing", suiteFile, "example.time", "unix_ms:undefined", "8", "/vectors/0/steps/0/subst/~1http~1body~1time", "variable used before it is defined"},
		{"duplicate vector", suiteFile, `"id": "missing"`, `"id": "found"`, "3", "/vectors/1/id", "duplicate vector id"},
		{"missing index row", "contract-tests.md", "| `found` | Success |\n", "", "index", "/vectors/0/id", "has no row"},
		{"repeated index row", "contract-tests.md", "| `found` | Success |", "| `found` | Success |\n| `found` | Again |", "index", "line 7", "has 2 rows"},
		{"unknown index row", "contract-tests.md", "`found`", "`unknown`", "index", "line 7", "row names unknown vector"},
		{"valid negative record", suiteFile, `"record": {}`, `"record": {"id":"example"}`, "5", "/vectors/1/steps/1/store_write/record", "record marked schema_valid:false passes"},
		{"uncovered code", "catalogue.json", `"codes": [`, `"codes": [{"code":"uncovered"},`, "7", "/codes", `catalogue code "uncovered" is not covered`},
		{"uncovered operation", "schemas/response.schema.json", `"ok", "missing"`, `"ok", "missing", "other"`, "7", "", `operation "example" code "other"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyBase(t)
			replaceIn(t, dir, tc.file, tc.old, tc.replacement)
			requireFinding(t, validateDir(dir, Options{}), tc.check, tc.pointer, tc.message)
		})
	}
}

func TestScopedFiles(t *testing.T) {
	dir := copyBase(t)
	replaceIn(t, dir, suiteFile, "example.time", "undefined")
	writeTestFile(t, dir, "vectors/b.json", `{"suite":"b","setup":"root","vectors":[{"id":"found","steps":[{"subst":{"/path":"also_undefined"},"harness":{}}]}]}`)
	replaceIn(t, dir, "contract-tests.md", "`missing`", "`unknown`")
	replaceIn(t, dir, "catalogue.json", `"codes": [`, `"codes": [{"code":"uncovered"},`)
	report := validateDir(dir, Options{Files: []string{suiteFile}})
	if len(report.Errors) != 2 {
		t.Fatalf("expected scoped duplicate-vector and variable findings: %v", report.Errors)
	}
	for _, finding := range report.Errors {
		if finding.File != suiteFile || (finding.Check != "3" && finding.Check != "8") {
			t.Fatalf("unexpected scoped finding: %v", finding)
		}
	}
}

func TestNestedInstances(t *testing.T) {
	dir := copyBase(t)
	replaceIn(t, dir, "vectors/fixtures/root.json", `"steps": [`, `"steps":[{"harness":{"action":"background","args":{"steps":[
		{"harness":{"action":"schedule","args":{"steps":[
			{"store":{"records":[{"schema":"urn:agent-bus:contract:store.example.items:1","body":{}}]}},
			{"store_write":{"bucket":"example","family":"items","record":{}}}
		]}}}
	]}}},`)
	report := validateDir(dir, Options{})
	requireFinding(t, report, "4", "/steps/0/harness/args/steps/0/harness/args/steps/0/store/records/0/body", "schema validation failed")
	requireFinding(t, report, "4", "/steps/0/harness/args/steps/0/harness/args/steps/1/store_write/record", "schema validation failed")
	if report.Steps != 8 || report.Instances != 6 {
		t.Fatalf("expected nested steps and instances to be counted: %+v", report)
	}
}

func TestVariableReferences(t *testing.T) {
	dir := copyBase(t)
	const fixture = "vectors/fixtures/root.json"
	writeTestFile(t, dir, fixture, `{"fixture":"root","steps":[
		{"harness":{"action":"fake_provider","args":{"into":"launch"}}},
		{"harness":{"action":"on_launch","args":{"into":"extra","steps":[
			{"harness":{"action":"read_attempt","args":{"into":"attempt"}},"subst":{"/p":"extra.conv"}},
			{"harness":{"action":"provider_handover","args":{"into":"handover"}}}
		]}}},
		{"harness":{"action":"stderr_assert","args":{"not_contains_vars":["launch.nonce","extra.intent","attempt.retry_key","handover.receipt"]}}}
	]}`)
	replaceIn(t, dir, suiteFile, `"example.time"`, `"template:{launch.digest} {worker.bearer3} {o.example}","/args":"argv:handover.receipt"`)
	replaceIn(t, dir, suiteFile, `"status": 201,`, `"status": 201,"bind":{"/code":"first.code"},"vars":{"/message":"first.code"},`)
	if report := validateDir(dir, Options{}); len(report.Errors) != 0 {
		t.Fatalf("expected all variables to resolve: %v", report.Errors)
	}
	replaceIn(t, dir, fixture, `"launch.nonce"`, `"undefined"`)
	requireFinding(t, validateDir(dir, Options{}), "8", "/steps/2/harness/args/not_contains_vars/0", "variable used before it is defined")
}

func TestCoverageCLIPairing(t *testing.T) {
	dir := copyBase(t)
	cliFile := "schemas/cli.schema.json"
	writeTestFile(t, dir, cliFile, `{
		"$id":"urn:agent-bus:contract:cli.example.response:1",
		"allOf":[{"properties":{"operation":{"const":"example"},"code":{"enum":["ok","client_error"]}}}]
	}`)
	const clientEntry = `{"code":"client_error","status":"refused","message":"Try again.","exit":2},`
	replaceIn(t, dir, "catalogue.json", `"codes": [`, `"codes": [`+clientEntry)
	report := validateDir(dir, Options{})
	requireFinding(t, report, "7", "", `operation "example" code "client_error"`)
	for _, f := range report.Errors {
		if strings.Contains(f.Message, `operation "example" code "ok"`) {
			t.Fatalf("HTTP vector should cover its CLI pairing: %v", f)
		}
	}
	writeTestFile(t, dir, "vectors/b.json", `{"suite":"b","setup":"root","vectors":[{"id":"cli-error","steps":[
		{"cli":{},"expect":{"exit":2,"body":{"operation":"other","code":"client_error","status":"refused","message":"Try again.","next_step":null}}}
	]}]}`)
	replaceIn(t, dir, "contract-tests.md", "| `missing` | Refusal |", "| `missing` | Refusal |\n| `cli-error` | CLI error |")
	if report := validateDir(dir, Options{}); len(report.Errors) != 0 {
		t.Fatalf("CLI code should be covered on another operation: %v", report.Errors)
	}
}

func TestRealPackages(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, slice := range []int{1, 4} {
		name := fmt.Sprintf("slice-%d-contracts", slice)
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(root, "docs", "design", name)
			if _, err := os.Stat(dir); slice == 4 && os.IsNotExist(err) {
				t.Skip("slice 4 is pending in this worktree")
			}
			start := time.Now()
			report := validateDir(dir, Options{Deferred: slice == 4})
			if report.Schemas == 0 || report.Files == 0 || report.Vectors == 0 || report.Steps == 0 || report.Instances == 0 {
				t.Fatal("expected positive schema, file, vector, step and instance counts")
			}
			elapsed := time.Since(start)
			if elapsed > 30*time.Second {
				t.Fatalf("validation took %v, limit is 30 seconds", elapsed)
			}
			t.Logf("found %d errors in %v", len(report.Errors), elapsed)
		})
	}
}

func copyBase(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/base")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func replaceIn(t *testing.T, dir, file, old, replacement string) {
	t.Helper()
	data, err := fs.ReadFile(os.DirFS(dir), file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("mutation target not present in %s", file)
	}
	writeTestFile(t, dir, file, strings.Replace(string(data), old, replacement, 1))
}

func writeTestFile(t *testing.T, dir, file, contents string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(file)), []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func requireFinding(t *testing.T, report model.ValidateReport, check, pointer, message string) {
	t.Helper()
	for _, finding := range report.Errors {
		if finding.Check == check && finding.Pointer == pointer && strings.Contains(finding.Message, message) {
			return
		}
	}
	t.Fatalf("wanted check %s at %q containing %q, got %v", check, pointer, message, report.Errors)
}

func TestRequestSchemas(t *testing.T) {
	for _, tc := range []struct {
		name, http, schema, pointer, message string
	}{
		{"valid query", `"method":"GET","query":{"role":"worker"}`, "request:1", "", ""},
		{"missing required query field", `"method":"GET","query":{}`, "request:1", "/http/query", "required"},
		{"absent query checked as object", `"method":"GET"`, "request:1", "/http/query", "required"},
		{"unknown GET schema", `"method":"GET"`, "missing:1", "/http/query", "no local schema"},
		{"unknown bodyless POST schema", `"method":"POST"`, "missing:1", "/request_schema", "no local schema"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyBase(t)
			writeTestFile(t, dir, "schemas/request.schema.json", `{
				"$id":"urn:agent-bus:contract:request:1",
				"type":"object","required":["role"],"properties":{"role":{"type":"string"}}
			}`)
			replaceIn(t, dir, suiteFile, `"method": "GET", "path": "/example"},`,
				tc.http+`,"path":"/example"},"request_schema":"urn:agent-bus:contract:`+tc.schema+`",`)
			report := validateDir(dir, Options{})
			if tc.message == "" {
				if len(report.Errors) != 0 {
					t.Fatalf("valid GET query: %v", report.Errors)
				}
			} else {
				requireFinding(t, report, "4", "/vectors/1/steps/0"+tc.pointer, tc.message)
			}
		})
	}
}

func TestNestedHarnessStepShape(t *testing.T) {
	const path = "/steps/0/harness/args/steps"
	for _, tc := range []struct {
		name, steps, pointer, message string
	}{
		{"missing background steps", `{"harness":{"action":"background","args":{}}}`, path, "requires a nonempty steps array"},
		{"missing scheduled steps inside background",
			`{"harness":{"action":"background","args":{"steps":[{"harness":{"action":"schedule","args":{}}}]}}}`,
			path + "/0/harness/args/steps", "requires a nonempty steps array"},
		{"invalid scheduled step",
			`{"harness":{"action":"schedule","args":{"steps":[{"note":"no step kind"}]}}}`,
			path + "/0", "invalid nested step"},
		{"nested step violates step schema",
			`{"harness":{"action":"schedule","args":{"steps":[{"http":{}}]}}}`,
			path + "/0", "schema validation failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyBase(t)
			writeTestFile(t, dir, "vectors/fixtures/root.json", `{"fixture":"root","steps":[`+tc.steps+`]}`)
			requireFinding(t, validateDir(dir, Options{}), "3", tc.pointer, tc.message)
		})
	}
}
