package validate

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

type Options struct {
	Files        []string
	Deferred     bool
	LoadFindings []model.Finding
}

type vectorSteps struct {
	file, setup, setupPointer string
	inFixture                 bool
	steps                     []model.Step // In declaration order, including nested steps.
}

type validation struct {
	pkg      *model.Package
	compiler *jsonschema.Compiler
	groups   []vectorSteps
	report   model.ValidateReport
}

// Run validates a loaded package. When Files is set, package-wide coverage and
// index checks are omitted, and findings are scoped to those paths.
func Run(pkg *model.Package, opts Options) model.ValidateReport {
	v := validation{pkg: pkg, report: model.ValidateReport{
		Deferred: opts.Deferred, Schemas: len(pkg.Schemas),
	}}
	for _, finding := range opts.LoadFindings {
		if finding.File == "." {
			v.report.Errors = []model.Finding{finding}
			return v.report
		}
	}

	for _, file := range pkg.Files {
		if strings.HasPrefix(file, "schemas/") || strings.HasPrefix(file, "vectors/") {
			v.report.Files++
		}
	}
	v.compiler = load.NewCompiler(pkg)
	for _, fixture := range pkg.Fixtures {
		v.groups = append(v.groups, vectorSteps{file: fixture.File, inFixture: true, steps: flatten(fixture.Steps, "")})
	}
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			v.report.Vectors++
			setup, pointer := suite.Setup, "/setup"
			if vector.Setup != nil {
				setup, pointer = *vector.Setup, vector.Pointer+"/setup"
			}
			v.groups = append(v.groups, vectorSteps{
				file: suite.File, setup: setup, setupPointer: pointer, steps: flatten(vector.Steps, vector.Pointer),
			})
		}
	}
	for _, group := range v.groups {
		v.report.Steps += len(group.steps)
	}

	findings := append([]model.Finding(nil), opts.LoadFindings...)
	findings = append(findings, v.checkMetaschemas()...)
	findings = append(findings, v.checkReferences()...)
	findings = append(findings, v.checkVectorFiles()...)
	findings = append(findings, v.checkInstances()...)
	findings = append(findings, v.checkInvalidRecords()...)
	findings = append(findings, v.checkCatalogue()...)
	if len(opts.Files) == 0 {
		findings = append(findings, v.checkCoverage()...)
	}
	findings = append(findings, v.checkVariables()...)
	if len(opts.Files) == 0 {
		findings = append(findings, v.checkIndex()...)
	} else {
		findings = slices.DeleteFunc(findings, func(f model.Finding) bool {
			return !slices.Contains(opts.Files, f.File)
		})
		for _, file := range opts.Files {
			if !slices.Contains(pkg.Files, file) {
				findings = append(findings, finding(file, "", "load", "file is not in the package"))
			}
		}
	}
	slices.SortStableFunc(findings, func(a, b model.Finding) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Pointer, b.Pointer),
			cmp.Compare(a.Check, b.Check), cmp.Compare(a.Message, b.Message))
	})
	v.report.Errors = findings
	return v.report
}

func finding(file, pointer, check, message string) model.Finding {
	return model.Finding{File: file, Pointer: pointer, Check: check, Message: message}
}

func flatten(steps []model.Step, base string) []model.Step {
	var result []model.Step
	var visit func(model.Step, string)
	visit = func(step model.Step, pointer string) {
		step.Pointer = pointer
		result = append(result, step)
		if step.Harness == nil {
			return
		}
		switch step.Harness.Action {
		case "background", "schedule", "on_launch":
			var args struct{ Steps []json.RawMessage }
			if json.Unmarshal(step.Harness.Args, &args) != nil {
				return // Check 3 validates nested step syntax.
			}
			for i, raw := range args.Steps {
				var child model.Step
				if json.Unmarshal(raw, &child) == nil {
					visit(child, fmt.Sprintf("%s/harness/args/steps/%d", pointer, i))
				}
			}
		}
	}
	for i, step := range steps {
		visit(step, fmt.Sprintf("%s/steps/%d", base, i))
	}
	return result
}

func object(value any) map[string]any {
	doc, _ := value.(map[string]any)
	return doc
}

func list(value any) []any {
	items, _ := value.([]any)
	return items
}

func str(value any) string {
	s, _ := value.(string)
	return s
}

func pointerPart(part string) string {
	return strings.NewReplacer("~", "~0", "/", "~1").Replace(part)
}
