package validate

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const suiteFile = "vectors/a.json"

func validateDir(dir string, opts Options) Report {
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
		{"transport ok status", suiteFile, `"status": 201`, `"status": 200`, "6", "/vectors/0/steps/0/expect/status", "Transport table 201"},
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

func TestSchemaReferencePointers(t *testing.T) {
	const (
		targetID = "urn:agent-bus:contract:target:1"
		sourceID = "urn:agent-bus:contract:source:1"
		file     = "schemas/source.schema.json"
	)
	target := &model.Schema{ID: targetID, Doc: map[string]any{
		"":           map[string]any{"child": true},
		"a/b":        []any{map[string]any{"leaf": true}},
		"~":          true,
		"~1":         nil,
		"space name": true,
	}}
	for _, tc := range []struct {
		name, fragment, missing string
	}{
		{"root", "#", ""},
		{"empty key", "#/", ""},
		{"empty intermediate key", "#//child", ""},
		{"escaped slash and canonical index", "#/a~1b/0/leaf", ""},
		{"escaped tilde", "#/~0", ""},
		{"single pass tilde escape", "#/~01", ""},
		{"percent decoded fragment", "#%2Fa%7E1b%2F0%2Fleaf", ""},
		{"percent decoded key", "#/space%20name", ""},
		{"dangling escape", "#/~", "/~"},
		{"bad escape", "#/%7E2", "/~2"},
		{"non pointer", "#leaf", "leaf"},
		{"empty index", "#/a~1b/", "/a~1b/"},
		{"leading zero", "#/a~1b/00", "/a~1b/00"},
		{"plus sign", "#/a~1b/+0", "/a~1b/+0"},
		{"minus sign", "#/a~1b/-0", "/a~1b/-0"},
		{"overflow", "#/a~1b/42949672960000000000", "/a~1b/42949672960000000000"},
		{"out of range", "#/a~1b/1", "/a~1b/1"},
		{"missing key", "#/not%20there", "/not there"},
		{"past a scalar", "#//child/leaf", "//child/leaf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref := targetID + tc.fragment
			source := &model.Schema{ID: sourceID, File: file, Doc: map[string]any{
				"allOf": []any{map[string]any{"$ref": ref}},
			}}
			v := validation{pkg: &model.Package{Schemas: map[string]*model.Schema{
				targetID: target,
				sourceID: source,
			}}}
			findings := v.checkReferences()
			if tc.missing == "" {
				if len(findings) != 0 {
					t.Fatalf("reference %q produced findings: %v", ref, findings)
				}
				return
			}
			want := model.Finding{
				File:    file,
				Pointer: "/allOf/0/$ref",
				Check:   "2",
				Message: fmt.Sprintf("unresolved $ref %q: no target at %s", ref, tc.missing),
			}
			if !slices.Equal(findings, []model.Finding{want}) {
				t.Fatalf("findings = %v, want [%v]", findings, want)
			}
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

func TestHarnessNonceVariableReferences(t *testing.T) {
	for _, tc := range []struct {
		name, action, args, field, undefined string
	}{
		{"read attempt before binding", "read_attempt", `"actor":"worker","into":"attempt","channel_nonce":"launch.nonce"`, "channel_nonce", "attempt"},
		{"read attempt with empty into", "read_attempt", `"actor":"worker","into":"","channel_nonce":"launch.nonce"`, "channel_nonce", "undefined"},
		{"channel candidate", "channel_candidate_assert", `"actor":"worker","conversation":"example","nonce":"launch.nonce"`, "nonce", "undefined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyBase(t)
			const fixture = "vectors/fixtures/root.json"
			writeTestFile(t, dir, fixture, fmt.Sprintf(`{"fixture":"root","steps":[
				{"harness":{"action":"fake_provider","args":{"into":"launch"}}},
				{"harness":{"action":"channel_candidate_assert","args":{"actor":"worker","conversation":"example","absent":true}}},
				{"harness":{"action":%q,"args":{%s}}},
				{"harness":{"action":"set_time","args":{"into":"example.time"}}}
			]}`, tc.action, tc.args))
			if report := validateDir(dir, Options{}); len(report.Errors) != 0 {
				t.Fatalf("expected all variables to resolve: %v", report.Errors)
			}
			replaceIn(t, dir, fixture, `"launch.nonce"`, fmt.Sprintf("%q", tc.undefined))
			requireFinding(t, validateDir(dir, Options{}), "8", "/steps/2/harness/args/"+tc.field, "variable used before it is defined")
		})
	}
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
	for _, name := range []string{"slice-1-contracts", "slice-4-contracts", "slice-4a-contracts"} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(root, "docs", "design", name)
			start := time.Now()
			report := validateDir(dir, Options{})
			if report.Schemas == 0 || report.Files == 0 || report.Vectors == 0 || report.Steps == 0 || report.Instances == 0 {
				t.Fatal("expected positive schema, file, vector, step and instance counts")
			}
			elapsed := time.Since(start)
			if elapsed > 30*time.Second {
				t.Fatalf("validation took %v, limit is 30 seconds", elapsed)
			}
			t.Logf("found %d errors in %v", len(report.Errors), elapsed)
			if len(report.Errors) != 0 {
				t.Fatalf("%s findings: %v", name, report.Errors)
			}
		})
	}
}

func copyBase(t *testing.T) string {
	t.Helper()
	return copyPackage(t, filepath.Join("testdata", "base"))
}

func sliceDir(t *testing.T, name string) string {
	t.Helper()
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(root, "docs", "design", name)
}

func copyPackage(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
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

func requireFinding(t *testing.T, report Report, check, pointer, message string) {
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

func TestC17SeededDefects(t *testing.T) {
	const file = "vectors/identity.json"
	for _, tc := range []struct {
		name, old, replacement, check, pointer, message string
	}{
		{"replayed false", `"replayed": true`, `"replayed": false`, "4", "/vectors/1/steps/2/expect/body/replayed", "schema validation failed"},
		{"retry_after on non-busy", `"replayed": true`, `"replayed": true, "retry_after_seconds": 5`, "4", "/vectors/1/steps/2/expect/body/code", "schema validation failed"},
		{"ok status 201 as 200", `"status": 201,`, `"status": 200,`, "6", "/vectors/1/steps/0/expect/status", "Transport table 201"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyPackage(t, sliceDir(t, "slice-1-contracts"))
			if report := validateDir(dir, Options{}); len(report.Errors) != 0 {
				t.Fatalf("unmutated package: %v", report.Errors)
			}
			replaceIn(t, dir, file, tc.old, tc.replacement)
			requireSingleFinding(t, validateDir(dir, Options{}).Errors, file, tc.check, tc.pointer, tc.message)
		})
	}
}

func TestTransportSliceOne(t *testing.T) {
	root := copyPackage(t, sliceDir(t, "slice-1-contracts"))
	table, findings := loadTransport(root)
	if len(findings) != 0 {
		t.Fatalf("Transport findings: %v", findings)
	}
	want := map[string]struct {
		operation string
		status    int
	}{
		"GET /v1/health/live":             {"health.live", 200},
		"GET /v1/health/ready":            {"health.ready", 200},
		"POST /v1/identity/issue":         {"identity.issue", 201},
		"POST /v1/identity/register":      {"identity.register", 201},
		"POST /v1/identity/revoke":        {"identity.revoke", 200},
		"POST /v1/governance/plan":        {"governance.plan", 200},
		"POST /v1/governance/publish":     {"governance.publish", 200},
		"POST /v1/project/configure":      {"project.configure", 200},
		"POST /v1/session/join":           {"session.join", 200},
		"POST /v1/governance/acknowledge": {"governance.acknowledge", 200},
		"POST /v1/session/refresh":        {"session.refresh", 200},
		"POST /v1/session/leave":          {"session.leave", 200},
		"GET /v1/session/status":          {"session.status", 200},
		"POST /v1/session/remove":         {"session.remove", 200},
		"POST /v1/observation/report":     {"observation.report", 200},
		"POST /v1/message/send":           {"message.send", 201},
		"POST /v1/message/reply":          {"message.reply", 201},
		"GET /v1/message/read":            {"message.read", 200},
		"POST /v1/message/ack":            {"message.ack", 200},
		"GET /v1/message/plan":            {"message.plan", 200},
		"GET /v1/message/delivery":        {"message.delivery", 200},
		"POST /v1/message/reconcile":      {"message.reconcile", 200},
		"POST /v1/work/assign":            {"work.assign", 201},
		"POST /v1/work/begin":             {"work.begin", 200},
		"POST /v1/work/defer":             {"work.defer", 200},
		"POST /v1/work/finish":            {"work.finish", 201},
		"POST /v1/work/cancel":            {"work.cancel", 200},
		"GET /v1/work/read":               {"work.read", 200},
		"POST /v1/capacity/request":       {"capacity.request", 200},
		"GET /v1/capacity/read":           {"capacity.read", 200},
		"POST /v1/commitment/create":      {"commitment.create", 201},
		"GET /v1/commitment/read":         {"commitment.read", 200},
		"POST /v1/commitment/keep":        {"commitment.keep", 200},
		"POST /v1/commitment/withdraw":    {"commitment.withdraw", 200},
		"POST /v1/commitment/pause":       {"commitment.pause", 200},
		"POST /v1/commitment/resume":      {"commitment.resume", 200},
		"POST /v1/wait/declare":           {"wait.declare", 201},
		"POST /v1/wait/renew":             {"wait.renew", 200},
		"POST /v1/wait/clear":             {"wait.clear", 200},
		"POST /v1/event/report":           {"event.report", 200},
		"GET /v1/wait/list":               {"wait.list", 200},
		"GET /v1/project/roster":          {"project.roster", 200},
		"POST /v1/identity/renew":         {"identity.renew", 200},
		"GET /v1/identity/list":           {"identity.list", 200},
		"GET /v1/governance/inspect":      {"governance.inspect", 200},
		"GET /v1/governance/status":       {"governance.status", 200},
		"POST /v1/program/configure":      {"program.configure", 200},
		"GET /v1/program/status":          {"program.status", 200},
		"GET /v1/program/read":            {"program.read", 200},
		"POST /v1/session/offer":          {"session.offer", 200},
		"POST /v1/session/cancel":         {"session.cancel", 200},
		"GET /v1/join/choices":            {"join.choices", 200},
		"POST /v1/signal/issue":           {"signal.issue", 201},
		"POST /v1/signal/revoke":          {"signal.revoke", 200},
		"POST /v1/signal/emit":            {"signal.emit", 200},
		"GET /v1/signal/status":           {"signal.status", 200},
		"GET /v1/project/limits":          {"project.limits", 200},
	}
	if len(table) != 57 {
		t.Errorf("got %d Transport rows, want 57", len(table))
	}
	for route, expected := range want {
		row, ok := table[route]
		if !ok {
			t.Errorf("missing Transport route %s", route)
			continue
		}
		if row.method+" "+row.path != route || row.operation != expected.operation || row.okStatus != expected.status {
			t.Errorf("Transport route %s: got %+v, want %+v", route, row, expected)
		}
	}
	for route := range table {
		if _, ok := want[route]; !ok {
			t.Errorf("unexpected Transport route %s", route)
		}
	}
}

func TestAuthenticatedTransportAllowsBusy(t *testing.T) {
	root := sliceDir(t, "slice-1-contracts")
	pkg, findings := load.Load(root)
	if len(findings) != 0 {
		t.Fatalf("package findings: %v", findings)
	}
	table, findings := loadTransport(root)
	if len(findings) != 0 {
		t.Fatalf("Transport findings: %v", findings)
	}
	for _, row := range table {
		switch row.operation {
		case "health.live", "health.ready":
			continue
		}
		schema := pkg.Schemas[contractSchema+"op."+row.operation+".response:1"]
		_, codes := responseCodes(schema)
		if !slices.Contains(codes, "busy") {
			t.Errorf("authenticated route %s %s lacks busy in its response schema", row.method, row.path)
		}
	}
}

func TestTransportCoversSliceOneOkSteps(t *testing.T) {
	root := copyPackage(t, sliceDir(t, "slice-1-contracts"))
	pkg, findings := load.Load(root)
	if len(findings) != 0 {
		t.Fatalf("package findings: %v", findings)
	}
	table, findings := loadTransport(root)
	if len(findings) != 0 || len(table) != 57 {
		t.Fatalf("got %d Transport rows, want 57; findings: %v", len(table), findings)
	}

	count := 0
	seen := make(map[string]bool)
	checkSteps := func(file string, steps []model.Step, base string) {
		flat, problems := flatten(file, steps, base, nil)
		if len(problems) != 0 {
			t.Fatalf("step findings: %v", problems)
		}
		for _, step := range flat {
			if step.HTTP == nil || expectedBody(step)["code"] != "ok" {
				continue
			}
			count++
			route := step.HTTP.Method + " " + step.HTTP.Path
			seen[route] = true
			if _, ok := table[route]; !ok {
				t.Errorf("%s %s: no Transport row for %s", file, step.Pointer, route)
			}
		}
	}
	for _, fixture := range pkg.Fixtures {
		checkSteps(fixture.File, fixture.Steps, "")
	}
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			checkSteps(suite.File, vector.Steps, vector.Pointer)
		}
	}
	for route := range table {
		if !seen[route] {
			t.Errorf("Transport route %s is unused by code-ok HTTP steps", route)
		}
	}
	if count == 0 {
		t.Fatal("no code-ok HTTP steps")
	}
	t.Logf("found %d code-ok HTTP steps across %d routes", count, len(seen))
}

func TestTransportTableParsing(t *testing.T) {
	const file = "surfaces.md"
	const header = "## Transport\n\n| Operation | Route | `ok` status |\n|---|---|---|\n"
	const row = "| `example` | `POST /example` | 201 |\n"
	for _, tc := range []struct {
		name, contents, pointer, message string
		wantRows                         int
	}{
		{"absent", "", "", "", 0},
		{"unreadable", "", "", "cannot read Transport table", 0},
		{"no table", "# Example surfaces\n", "", "", 0},
		{"empty table", header, "", "", 0},
		{"reordered", "## Transport\n\n| `ok` status | Route | Operation |\n|---|---|---|\n| 201 | `POST /example` | `example` |\n", "", "", 1},
		{"deferred heading", "#" + header + row, "", "", 1},
		{"invalid route", header + "| example | /example | 201 |\n", "line 5", "Transport row: route is not METHOD /path", 0},
		{"invalid status", header + "| example | POST /example | ok |\n", "line 5", "Transport row: ok status is not an integer", 0},
		{"duplicate route", header + row + row, "line 6", "Transport row: duplicate route", 1},
		{"multiple tables", header + row + "\n" + header + "| other | GET /other | 200 |\n", "", "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyBase(t)
			path := filepath.Join(dir, file)
			switch tc.name {
			case "absent", "unreadable":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
				if tc.name == "unreadable" {
					if err := os.Mkdir(path, 0o755); err != nil {
						t.Fatal(err)
					}
				}
			default:
				writeTestFile(t, dir, file, tc.contents)
			}

			table, findings := loadTransport(dir)
			if tc.message != "" {
				requireSingleFinding(t, findings, file, "6", tc.pointer, tc.message)
			} else if len(findings) != 0 {
				t.Fatalf("unexpected Transport findings: %v", findings)
			}
			if len(table) != tc.wantRows || (table != nil) != strings.Contains(tc.contents, "`ok` status") {
				t.Fatalf("unexpected Transport table: %v", table)
			}
			if tc.wantRows > 0 {
				want := transportRow{"example", "POST", "/example", 201, 5}
				if got := table["POST /example"]; got != want {
					t.Errorf("got %+v, want %+v", got, want)
				}
			}
			if tc.wantRows == 2 {
				want := transportRow{"other", "GET", "/other", 200, 11}
				if got := table["GET /other"]; got != want {
					t.Errorf("got %+v, want %+v", got, want)
				}
			}
		})
	}
}

func TestTransportBase(t *testing.T) {
	const file = "surfaces.md"
	const pointer = "/vectors/0/steps/0/expect/status"
	for _, tc := range []struct {
		name, status, message string
	}{
		{"matching route", "200", "Transport table 201"},
		{"absent table", "200", ""},
		{"unmatched route", "200", ""},
		{"outside catalogue", "404", "HTTP status is not allowed by catalogue"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyBase(t)
			replaceIn(t, dir, suiteFile, `"status": 201`, `"status": `+tc.status)
			switch tc.name {
			case "absent table":
				if err := os.Remove(filepath.Join(dir, file)); err != nil {
					t.Fatal(err)
				}
			case "unmatched route":
				replaceIn(t, dir, file, "POST /example", "POST /other")
			}
			report := validateDir(dir, Options{})
			if tc.message != "" {
				requireSingleFinding(t, report.Errors, suiteFile, "6", pointer, tc.message)
			} else if len(report.Errors) != 0 {
				t.Fatalf("got %d errors, want 0: %v", len(report.Errors), report.Errors)
			}
		})
	}
}

func requireSingleFinding(t *testing.T, findings []model.Finding, file, check, pointer, message string) {
	t.Helper()
	if len(findings) != 1 {
		t.Fatalf("got %d errors, want 1: %v", len(findings), findings)
	}
	got := findings[0]
	if got.File != file || got.Check != check || got.Pointer != pointer || !strings.Contains(got.Message, message) {
		t.Fatalf("got %+v, want %s check %s at %s containing %q", got, file, check, pointer, message)
	}
}

func TestHostedSchemaClosure(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	const prefix = "urn:agent-bus:contract:"
	const projection = prefix + "envelope:1#/$defs/hosted_backend"
	const journal, pairing = prefix + "local.launch-dispatch-journal:1", prefix + "local.t3-pairing:1"
	const original = `"schema_version":1,"attempt":"exampleattempt","launch_id":"l-example0000000000000000032","hold_epoch":0,"dispatch_end":null`
	const target = `"target":{"account":"fixture","switch_program":"","endpoint":"fixture-terminal"}`
	hostedCreate := `"hosted_create":{"command_id":"example-command","thread_id":"example-thread","environment_id":"example-environment","target_fingerprint":"` + strings.Repeat("a", 64) + `","request_sha256":"` + strings.Repeat("b", 64) + `"}`
	pairingRecord := `{"schema_version":1,"environment_id":"example-environment","access_token":"` + strings.Repeat("x", 32) + `","scopes":["orchestration:read","orchestration:operate"],"expires_at":"2026-01-01T00:00:00.000Z"}`
	pkg, findings := load.Load(filepath.Join(root, "docs", "design", "slice-4-contracts"))
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	compiler := load.NewCompiler(pkg)
	for _, tc := range []struct {
		name, schema, raw string
		valid             bool
	}{
		{"default off", projection, `{"setting":"off","source":"default","health":"ok"}`, true},
		{"record on", projection, `{"setting":"on","source":"feature_record","health":"ok"}`, true},
		{"degraded", projection, `{"setting":"unknown","source":"feature_record","health":"unreadable"}`, true},
		{"default unknown", projection, `{"setting":"unknown","source":"default","health":"unsafe"}`, false},
		{"record on unsafe", projection, `{"setting":"on","source":"feature_record","health":"unsafe"}`, false},
		{"redaction", projection, `{"setting":"on","source":"feature_record","health":"ok","visibility":true}`, false},
		{"original without target", journal, "{" + original + "}", true},
		{"original with target", journal, "{" + original + "," + target + "}", true},
		{"hosted create", journal, "{" + original + "," + hostedCreate + "}", true},
		{"hosted create missing command", journal, "{" + original + "," + strings.Replace(hostedCreate, `"command_id":"example-command",`, "", 1) + "}", false},
		{"hosted create extra member", journal, "{" + original + "," + strings.TrimSuffix(hostedCreate, "}") + `,"extra":true}}`, false},
		{"null hosted create", journal, "{" + original + `,"hosted_create":null}`, false},
		{"hosted create malformed digest", journal, "{" + original + "," + strings.Replace(hostedCreate, strings.Repeat("b", 64), strings.Repeat("B", 64), 1) + "}", false},
		{"hosted create with terminal target", journal, "{" + original + "," + target + "," + hostedCreate + "}", false},
		{"empty command", journal, "{" + original + "," + strings.Replace(hostedCreate, `"example-command"`, `""`, 1) + "}", false},
		{"malformed command", journal, "{" + original + "," + strings.Replace(hostedCreate, `"example-command"`, `42`, 1) + "}", false},
		{"empty thread", journal, "{" + original + "," + strings.Replace(hostedCreate, `"example-thread"`, `""`, 1) + "}", false},
		{"malformed thread", journal, "{" + original + "," + strings.Replace(hostedCreate, `"example-thread"`, `42`, 1) + "}", false},
		{"empty environment", journal, "{" + original + "," + strings.Replace(hostedCreate, `"example-environment"`, `""`, 1) + "}", false},
		{"malformed environment", journal, "{" + original + "," + strings.Replace(hostedCreate, `"example-environment"`, `42`, 1) + "}", false},
		{"pairing record", pairing, pairingRecord, true},
		{"pairing extra field", pairing, strings.TrimSuffix(pairingRecord, "}") + `,"extra":true}`, false},
		{"pairing extra scope", pairing, strings.Replace(pairingRecord, `"orchestration:operate"`, `"orchestration:operate","orchestration:extra"`, 1), false},
		{"pairing wrong version", pairing, strings.Replace(pairingRecord, `"schema_version":1`, `"schema_version":2`, 1), false},
		{"pairing empty bearer", pairing, strings.Replace(pairingRecord, strings.Repeat("x", 32), "", 1), false},
		{"pairing malformed expiry", pairing, strings.Replace(pairingRecord, "2026-01-01T00:00:00.000Z", "bad", 1), false},
		{"pairing missing scope", pairing, strings.Replace(pairingRecord, `,"orchestration:operate"`, "", 1), false},
		{"pairing repeated scope", pairing, strings.Replace(pairingRecord, "orchestration:operate", "orchestration:read", 1), false},
		{"pairing reordered scopes", pairing, strings.Replace(pairingRecord, `"orchestration:read","orchestration:operate"`, `"orchestration:operate","orchestration:read"`, 1), false},
		{"hosted action rejects args", prefix + "vector:1#/$defs/harness_step", `{"harness":{"action":"hosted_create_check","args":{"extra":true}}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schema, err := compiler.Compile(tc.schema)
			if err != nil {
				t.Fatal(err)
			}
			var value any
			if err := json.Unmarshal([]byte(tc.raw), &value); err != nil {
				t.Fatal(err)
			}
			if err := schema.Validate(value); (err == nil) != tc.valid {
				t.Fatalf("schema acceptance differs from expected %t", tc.valid)
			}
		})
	}
}

// TestStderrCodeLiteral guards the D92 stderr_code expectation: the code must
// be a literal catalogue code, and a substituted one earns no coverage.
func TestStderrCodeLiteral(t *testing.T) {
	const file = "vectors/cli-attach.json"
	const literal = `"stderr_code": "conversation_held"`
	t.Run("absent from catalogue", func(t *testing.T) {
		dir := copyPackage(t, sliceDir(t, "slice-1-contracts"))
		replaceIn(t, dir, file, literal, `"stderr_code": "conversation_hold"`)
		requireStderrFinding(t, validateDir(dir, Options{}).Errors, file, "6", `code "conversation_hold" is absent from the catalogue`)
	})
	t.Run("substituted", func(t *testing.T) {
		dir := copyPackage(t, sliceDir(t, "slice-1-contracts"))
		replaceIn(t, dir, file, `"/cli/argv/3": "w3.conv"
          },
          "note": "Same actor`, `"/cli/argv/3": "w3.conv", "/expect/stderr_code": "template:busy"
          },
          "note": "Same actor`)
		pkg, findings := load.Load(dir)
		if len(findings) != 0 {
			t.Fatalf("load: %v", findings)
		}
		requireStderrFinding(t, Run(pkg, Options{}).Errors, file, "6", "stderr_code must be a literal, not substituted")
		if LiteralCICodes(pkg)["conversation_held"] {
			t.Fatal("a substituted stderr_code earned literal coverage")
		}
	})
}

func requireStderrFinding(t *testing.T, findings []model.Finding, file, check, message string) {
	t.Helper()
	for _, f := range findings {
		if f.File == file && f.Check == check && strings.Contains(f.Message, message) {
			return
		}
	}
	t.Fatalf("no %s check-%s finding containing %q in %v", file, check, message, findings)
}

// Risk (seat-lifecycle-resume WP08, lead ruling): fresh_conversation tells a
// seat to abandon its conversation, so a refusal with another code or reason
// must not be able to carry it. The envelope sees both the code and the data.
func TestFreshConversationOnlyOnSessionRetired(t *testing.T) {
	const retired = "\"reason\": \"session_retired\",\n                                \"fresh_conversation\": true"
	for _, tc := range []struct{ name, file, old, replacement string }{
		// The reason is right, so only the code constraint can refuse this one.
		{"another code", "vectors/http-common.json", `"capability": "base"`, `"capability": "base", "reason": "session_retired", "fresh_conversation": true`},
		{"another reason", "vectors/join.json", retired, `"reason": "unknown", "fresh_conversation": true`},
		{"no reason", "vectors/join.json", retired, `"fresh_conversation": true`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyPackage(t, sliceDir(t, "slice-1-contracts"))
			replaceIn(t, dir, tc.file, tc.old, tc.replacement)
			errs := validateDir(dir, Options{}).Errors
			if len(errs) == 0 || errs[0].File != tc.file || !strings.Contains(errs[0].Message, "schema validation failed") {
				t.Fatalf("the misplaced fresh_conversation validated: %v", errs)
			}
		})
	}
}
