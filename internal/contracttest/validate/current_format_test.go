package validate

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const testMetaSchema = "urn:agent-bus:contract:store.storage.meta:1"

func formatTestPackage(t *testing.T, format string) *model.Package {
	t.Helper()
	pkg, findings := load.Load("testdata/base")
	if len(findings) != 0 {
		t.Fatalf("load findings: %v", findings)
	}
	doc, err := match.Decode(fmt.Appendf(nil, `{
		"$id":%q, "type":"object", "required":["format_version"],
		"properties":{"format_version":{"const":%s}}
	}`, testMetaSchema, format))
	if err != nil {
		t.Fatal(err)
	}
	pkg.Schemas[testMetaSchema] = &model.Schema{ID: testMetaSchema, File: "schemas/store/storage-meta.schema.json", Doc: doc}
	return pkg
}

func TestCurrentFormatExpectedInstances(t *testing.T) {
	const body = `"schema":"` + testMetaSchema + `","body":{"format_version":2}`
	const binding = `,"vars":{"/format_version":"current_format"}`
	for _, tc := range []struct {
		name, format, binding string
		errors                int
	}{
		{"format 2 binding", "2", binding, 0},
		{"format 3 binding", "3", binding, 0},
		{"format 3 literal", "3", "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pkg := formatTestPackage(t, tc.format)
			steps := []model.Step{
				formatTestStep(t, `"http":{},"expect":{`+body+tc.binding+`}`, ""),
				formatTestStep(t, `"store":{"bucket":"storage","family":"meta","records":[{`+body+tc.binding+`}]}`, ""),
			}
			pkg.Suites[0].Vectors[0].Steps = steps
			report := Run(pkg, Options{Files: []string{suiteFile}})
			if len(report.Errors) != tc.errors {
				t.Fatalf("errors = %v, want %d", report.Errors, tc.errors)
			}
			for _, f := range report.Errors {
				if f.Check != "4" || !strings.HasSuffix(f.Pointer, "/body/format_version") {
					t.Errorf("unexpected schema error: %+v", f)
				}
			}
			for i, raw := range []string{string(steps[0].Expect.Body), string(steps[1].Store.Records[0].Body)} {
				if raw != `{"format_version":2}` {
					t.Errorf("step %d stored body changed: %s", i, raw)
				}
			}
		})
	}
}

func TestCurrentFormatVariables(t *testing.T) {
	const first = `"http":{"body":{"format_version":2}},"subst":{"/http/body/format_version":"current_format"},
		"expect":{"vars":{"/format_version":"current_format"},"templates":{"/filename":"store-f{current_format}-example.db"}}`
	for _, tc := range []struct {
		name, step, errorPointer string
	}{
		{"built-in", `"cli":{"argv":["agent-bus","example","2"]},"subst":{"/cli/argv/2":"template:{current_format}"}`, ""},
		{"same-step shadowing", `"http":{},"expect":{"bind":{"/captured":"current_format"},"vars":{"/format_version":"current_format"}}`,
			"/expect/bind/~1captured"},
		{"store capture", `"store":{"records":[{"bind":{"/format_version":"current_format"}}]}`, "/store/records/0/bind/~1format_version"},
		{"later overwrite", `"harness":{"action":"set_time","args":{"into":"current_format"}}`, "/harness/args/into"},
		{"file capture", `"harness":{"action":"file_inspect","args":{"expect":{"sha256_var":"current_format"}}}`, "/harness/args/expect/sha256_var"},
		{"provider prefix", `"harness":{"action":"fake_provider","args":{"into":"current_format"}}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const stepPointer = "/vectors/0/steps/1"
			pkg := formatTestPackage(t, "2")
			pkg.Suites[0].Vectors[0].Steps = []model.Step{
				formatTestStep(t, first, ""), formatTestStep(t, tc.step, ""),
			}
			report := Run(pkg, Options{Files: []string{suiteFile}})
			if tc.errorPointer == "" {
				if len(report.Errors) != 0 {
					t.Fatalf("unexpected errors: %v", report.Errors)
				}
				return
			}
			if len(report.Errors) != 1 || !slices.ContainsFunc(report.Errors, func(f model.Finding) bool {
				return f.Check == "8" && f.Pointer == stepPointer+tc.errorPointer &&
					strings.Contains(f.Message, `vector "found" cannot bind reserved variable current_format`)
			}) {
				t.Fatalf("expected reserved-name error at %s, got %v", stepPointer+tc.errorPointer, report.Errors)
			}
		})
	}
}
