package validate

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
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

type Report struct {
	model.ValidateReport
	Advisories []model.Finding
}

type vectorSteps struct {
	file, id, setup, setupPointer string
	inFixture                     bool
	steps                         []model.Step // In declaration order, including nested steps.
}

type validation struct {
	pkg       *model.Package
	compiler  *jsonschema.Compiler
	groups    []vectorSteps
	format    json.Number
	formatErr error
	report    Report
}

// Run validates a loaded package. When Files is set, package-wide coverage and
// index checks are omitted, and findings are scoped to those paths.
func Run(pkg *model.Package, opts Options) Report {
	v := validation{pkg: pkg}
	v.report.Deferred, v.report.Schemas = opts.Deferred, len(pkg.Schemas)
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
	if version, err := load.CurrentFormat(pkg); err == nil {
		v.format = json.Number(strconv.FormatInt(version, 10))
	} else {
		v.formatErr = err
	}
	// Apply the same step shape used by the package's fixture schema.
	nestedSchema, err := v.compiler.Compile(vectorSchema + "#/oneOf/1/properties/steps/items")
	if err != nil {
		nestedSchema, _ = v.compiler.Compile(vectorSchema + "#/$defs/steps/items")
	}
	findings := append([]model.Finding(nil), opts.LoadFindings...)
	addGroup := func(group vectorSteps, steps []model.Step, base string) {
		var problems []model.Finding
		group.steps, problems = flatten(group.file, steps, base, nestedSchema)
		findings = append(findings, problems...)
		v.groups = append(v.groups, group)
	}
	for _, fixture := range pkg.Fixtures {
		addGroup(vectorSteps{file: fixture.File, id: fixture.Name, inFixture: true}, fixture.Steps, "")
	}
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			v.report.Vectors++
			setup, pointer := suite.Setup, "/setup"
			if vector.Setup != nil {
				setup, pointer = *vector.Setup, vector.Pointer+"/setup"
			}
			addGroup(vectorSteps{file: suite.File, id: vector.ID, setup: setup, setupPointer: pointer}, vector.Steps, vector.Pointer)
		}
	}
	for _, group := range v.groups {
		v.report.Steps += len(group.steps)
	}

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
		findings = slices.DeleteFunc(findings, func(f model.Finding) bool { return !slices.Contains(opts.Files, f.File) })
		for _, file := range opts.Files {
			if !slices.Contains(pkg.Files, file) {
				findings = append(findings, finding(file, "", "load", "file is not in the package"))
			}
		}
	}
	slices.SortStableFunc(findings, compareFindings)
	v.report.Errors = findings
	v.report.Advisories = v.checkFormatLiterals(opts.Files)
	slices.SortStableFunc(v.report.Advisories, compareFindings)
	return v.report
}

func compareFindings(a, b model.Finding) int {
	return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Pointer, b.Pointer),
		cmp.Compare(a.Check, b.Check), cmp.Compare(a.Message, b.Message))
}

func (g vectorSteps) subject() string {
	if g.inFixture {
		return fmt.Sprintf("fixture %q", g.id)
	}
	return fmt.Sprintf("vector %q", g.id)
}

func finding(file, pointer, check, message string) model.Finding {
	return model.Finding{File: file, Pointer: pointer, Check: check, Message: message}
}

func flatten(file string, steps []model.Step, base string, nestedSchema *jsonschema.Schema) ([]model.Step, []model.Finding) {
	var result []model.Step
	var findings []model.Finding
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
			location := pointer + "/harness/args/steps"
			requiresSteps := step.Harness.Action != "on_launch"
			if json.Unmarshal(step.Harness.Args, &args) != nil || (requiresSteps && len(args.Steps) == 0) {
				if requiresSteps {
					findings = append(findings, finding(file, location, "3", "background or schedule requires a nonempty steps array"))
				}
				return
			}
			for i, raw := range args.Steps {
				childPointer := fmt.Sprintf("%s/%d", location, i)
				var child model.Step
				if json.Unmarshal(raw, &child) != nil {
					if requiresSteps {
						findings = append(findings, finding(file, childPointer, "3", "invalid nested step"))
					}
					continue
				}
				if requiresSteps && nestedSchema != nil {
					doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
					if err == nil {
						findings = append(findings, schemaFindings(file, childPointer, "3", nestedSchema.Validate(doc))...)
					}
				}
				visit(child, childPointer)
			}
		}
	}
	for i, step := range steps {
		visit(step, fmt.Sprintf("%s/steps/%d", base, i))
	}
	return result, findings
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
