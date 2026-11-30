package validate

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestCurrentFormatAdvisories(t *testing.T) {
	const status = `"http":{},"expect":{"body":{"operation":"controller.status","code":"ok","data":{
		"store":{"format":2.0,"binary_format":2}}}}`
	const relay = `"harness":{"action":"relay","args":{"mode":"respond","response":{
		"body":{"operation":"controller.status","data":{"store":{"format":2,"binary_format":2}}}}}}`
	const snapshot = `"http":{},"expect":{"body":{"operation":"controller.snapshot","code":"ok",
		"data":{"manifest":{"format_version":2}}}}`
	const snapshotInspect = `"harness":{"action":"snapshot_inspect","args":{"expect_manifest":{"format_version":2}}}`
	const meta = `"store":{"bucket":"storage","family":"meta","records":[{"body":{"format_version":2}}]}`
	const rawMeta = `"store_write":{"bucket":"storage","family":"meta","raw_text":"{\"format_version\":2}"}`
	const migrate = `"cli":{},"expect":{"body":{"operation":"controller.migrate","code":"unchanged",
		"data":{"from_version":2,"to_version":2,"pending":[]}}}`
	for _, tc := range []struct {
		name, step string
		pointers   []string
	}{
		{"status", status, []string{"/expect/body/data/store/format", "/expect/body/data/store/binary_format"}},
		{"synthetic status", relay, []string{"/harness/args/response/body/data/store/format", "/harness/args/response/body/data/store/binary_format"}},
		{"snapshot manifest", snapshot, []string{"/expect/body/data/manifest/format_version"}},
		{"snapshot inspection", snapshotInspect, []string{"/harness/args/expect_manifest/format_version"}},
		{"meta read", meta, []string{"/store/records/0/body/format_version"}},
		{"meta write", `"store_write":{"bucket":"storage","family":"meta","record":{"format_version":2}}`,
			[]string{"/store_write/record/format_version"}},
		{"raw meta write", rawMeta, []string{"/store_write/raw_text"}},
		{"migration endpoints", migrate, []string{"/expect/body/data/from_version", "/expect/body/data/to_version"}},
		{"historical migration", `"cli":{},"expect":{"body":{"operation":"controller.migrate","code":"ok",
			"data":{"from_version":1,"to_version":2,"steps":[{"from":1,"to":2}]}}}`, nil},
		{"migration refusal", `"cli":{},"expect":{"body":{"operation":"controller.migrate","code":"migration_required",
			"data":{"from_version":2}}}`, nil},
		{"historical and newer status", `"http":{},"expect":{"body":{"operation":"controller.status","code":"ok",
			"data":{"store":{"format":1,"binary_format":3}}}}`, nil},
		{"unrelated status shape", `"http":{},"expect":{"body":{"operation":"example","code":"ok",
			"data":{"store":{"format":2,"binary_format":2}}}}`, nil},
		{"unrelated store family", `"store_write":{"bucket":"example","family":"meta","record":{"format_version":2}}`, nil},
		{"ignored status subtree", `"http":{},"expect":{"ignore":["/data/store"],"body":{"operation":"controller.status",
			"code":"ok","data":{"store":{"format":2,"binary_format":2}}}}`, nil},
		{"captured and compared status formats", `"http":{},"expect":{"bind":{"/data/store/format":"example"},
			"vars":{"/data/store/binary_format":"current_format"},"body":{"operation":"controller.status","code":"ok",
			"data":{"store":{"format":2,"binary_format":2}}}}`, nil},
		{"templated manifest", `"http":{},"expect":{"templates":{"/data/manifest":"{example}"},"body":{
			"operation":"controller.snapshot","code":"ok","data":{"manifest":{"format_version":2}}}}`, nil},
		{"meta read differs", `"store":{"bucket":"storage","family":"meta","records":[{"body":{"format_version":2},
			"differs":{"/format_version":"example"}}]}`, nil},
		{"substituted inspection", snapshotInspect + `,"subst":{"/harness/args/expect_manifest/format_version":"current_format"}`, nil},
		{"substituted relay body", relay + `,"subst":{"/harness/args/response/body":"example"}`, nil},
		{"substituted raw write", rawMeta + `,"subst":{"/store_write/raw_text":"example"}`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const stepPointer = "/vectors/0/steps/0"
			step := formatTestStep(t, tc.step, stepPointer)
			v := validation{format: "2", groups: []vectorSteps{{file: suiteFile, id: "example", steps: []model.Step{step}}}}
			var got []string
			for _, advisory := range v.checkFormatLiterals(nil) {
				if advisory.Check != formatAdvisory || advisory.File != suiteFile {
					t.Fatalf("unexpected advisory: %+v", advisory)
				}
				got = append(got, advisory.Pointer)
			}
			var want []string
			for _, pointer := range tc.pointers {
				want = append(want, stepPointer+pointer)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("advisory pointers = %v, want %v", got, want)
			}
		})
	}
}

func TestCurrentFormatAdvisoryAncestorSubstitution(t *testing.T) {
	const status = `{"http":{},"expect":{"body":{"operation":"controller.status","code":"ok","data":{"store":{"format":2}}}}}`
	parent := formatTestStep(t, `"harness":{"action":"schedule","args":{"steps":[
		{"harness":{"action":"background","args":{"name":"example","steps":[`+status+`,`+status+`]}}}
	]}},
	"subst":{"/harness/args/steps/0/harness/args/steps/0/expect/body/data/store/format":"current_format"}`, "")
	steps, problems := flatten(suiteFile, []model.Step{parent}, "/vectors/0", nil)
	if len(problems) != 0 {
		t.Fatal(problems)
	}
	v := validation{format: "2", groups: []vectorSteps{{file: suiteFile, steps: steps}}}
	const unbound = "/vectors/0/steps/0/harness/args/steps/0/harness/args/steps/1/expect/body/data/store/format"
	if got := v.checkFormatLiterals(nil); len(got) != 1 || got[0].Pointer != unbound {
		t.Fatalf("advisories = %+v, want one at %s", got, unbound)
	}
}

func TestCurrentFormatAdvisoryRawMigrationRefusal(t *testing.T) {
	pkg, findings := load.Load(filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if vector.ID != "st-newer-format-3" {
				continue
			}
			steps, problems := flatten(suite.File, vector.Steps, vector.Pointer, nil)
			if len(problems) != 0 {
				t.Fatal(problems)
			}
			v := validation{format: "3", groups: []vectorSteps{{file: suite.File, id: vector.ID, steps: steps}}}
			if got := v.checkFormatLiterals(nil); len(got) != 0 {
				t.Fatalf("advisories with anchor 3 = %+v, want none", got)
			}
			return
		}
	}
	t.Fatal("st-newer-format-3 vector is missing")
}

func TestCurrentFormatAdvisoriesScope(t *testing.T) {
	pkg := formatTestPackage(t, "2")
	step := formatTestStep(t, `"harness":{"action":"snapshot_inspect","args":{"expect_manifest":{"format_version":2}}}`, "")
	pkg.Suites[0].Vectors[0].Steps = append(pkg.Suites[0].Vectors[0].Steps, step)
	const otherFile = "vectors/b.json"
	pkg.Suites = append(pkg.Suites, &model.Suite{File: otherFile, Vectors: []model.Vector{{ID: "other", Steps: []model.Step{step}}}})
	pkg.Files = append(pkg.Files, otherFile)
	for _, file := range []string{suiteFile, otherFile, "catalogue.json"} {
		t.Run(file, func(t *testing.T) {
			report := Run(pkg, Options{Files: []string{file}})
			if len(report.Errors) != 0 {
				t.Fatalf("validation errors: %v", report.Errors)
			}
			if file == "catalogue.json" {
				if len(report.Advisories) != 0 {
					t.Fatalf("out-of-scope advisories: %v", report.Advisories)
				}
			} else if len(report.Advisories) != 1 || report.Advisories[0].File != file {
				t.Fatalf("expected one advisory for %s, got %v", file, report.Advisories)
			}
		})
	}
}

func formatTestStep(t *testing.T, members, pointer string) model.Step {
	t.Helper()
	var step model.Step
	if err := json.Unmarshal([]byte("{"+members+"}"), &step); err != nil {
		t.Fatal(err)
	}
	step.Pointer = pointer
	return step
}
