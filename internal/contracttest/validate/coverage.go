package validate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func (v *validation) checkCoverage() []model.Finding {
	var findings []model.Finding
	type operationCode struct{ operation, code string }
	anyCode := make(map[string]bool)
	vectorCode := make(map[string]bool)
	cliCode := make(map[string]bool)
	vectorOperation := make(map[operationCode]bool)
	httpOperation := make(map[operationCode]bool)
	for _, group := range v.groups {
		for _, step := range group.steps {
			body := expectedBody(step)
			code := str(body["code"])
			if code == "" && step.Expect != nil && !coversPointer("/expect/stderr_code", nil, step.Subst) {
				code = step.Expect.StderrCode
			}
			if code == "" || placeholder(step.Expect, "/code") {
				continue
			}
			anyCode[code] = true
			if group.inFixture {
				continue
			}
			pair := operationCode{str(body["operation"]), code}
			vectorCode[code] = true
			vectorOperation[pair] = true
			if step.HTTP != nil {
				httpOperation[pair] = true
			}
			if step.CLI != nil {
				cliCode[code] = true
			}
		}
	}
	entries, err := load.DeclaredCodes(v.pkg)
	if err != nil {
		findings = append(findings, finding("catalogue.json", "", "7", err.Error()))
	}
	// Delegations are local to the declaring catalogue and never inherited.
	delegations, _ := load.ReadCoverageDelegations(v.pkg.Root) // Load reports malformed metadata.
	declared := make(map[string]bool, len(entries))
	for _, entry := range entries {
		declared[entry.Code] = true
	}
	delegated := make(map[string]bool, len(delegations))
	for i, entry := range delegations {
		if !declared[entry.Code] {
			message := fmt.Sprintf("delegated code %q is absent from the local catalogue (owner %q)", entry.Code, entry.Owner)
			findings = append(findings, finding(load.CoverageDelegationFile, fmt.Sprintf("/%d/code", i), "7", message))
			continue
		}
		delegated[entry.Code] = true
	}
	for _, entry := range entries {
		if !anyCode[entry.Code] && !delegated[entry.Code] {
			findings = append(findings, finding("catalogue.json", "/codes", "7", fmt.Sprintf("catalogue code %q is not covered", entry.Code)))
		}
	}

	shared := []string{
		"request_invalid", "request_too_large", "version_unsupported", "method_not_allowed", "unauthenticated",
		"forbidden", "internal_error", "retry_key_reused", "session_expired", "not_member",
	}
	for id, schema := range v.pkg.Schemas {
		if strings.HasPrefix(schema.File, "../") {
			continue // The declaring package owns coverage for inherited schemas.
		}
		operation, codes := responseCodes(schema)
		if operation == "" || len(codes) == 0 {
			continue
		}
		isCLI := strings.HasPrefix(id, contractSchema+"cli.")
		var serverCodes []string
		if isCLI {
			_, serverCodes = responseCodes(v.pkg.Schemas[contractSchema+"op."+operation+".response:1"])
		}
		for _, code := range codes {
			var covered bool
			switch {
			case code == "internal_error":
				covered = cliCode[code]
			case slices.Contains(shared, code):
				covered = vectorCode[code]
			case !isCLI:
				covered = vectorOperation[operationCode{operation, code}]
			case slices.Contains(serverCodes, code):
				covered = httpOperation[operationCode{operation, code}]
			default:
				covered = cliCode[code]
			}
			if !covered {
				message := fmt.Sprintf("operation %q code %q in schema %q is not covered", operation, code, id)
				findings = append(findings, finding(schema.File, "", "7", message))
			}
		}
	}
	return findings
}

// LiteralCICodes reports response codes asserted literally by a package's own
// CI vectors. Fixture steps and non-literal body match rules do not count.
func LiteralCICodes(pkg *model.Package) map[string]bool {
	codes := make(map[string]bool)
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if vector.CI != nil && !*vector.CI {
				continue
			}
			steps, _ := flatten(suite.File, vector.Steps, vector.Pointer, nil)
			substitutions := make(map[string]string)
			for _, step := range steps {
				for pointer, source := range step.Subst {
					substitutions[step.Pointer+pointer] = source
				}
				expect := step.Expect
				if expect == nil || (step.HTTP == nil && step.CLI == nil) {
					continue
				}
				code := str(expectedBody(step)["code"])
				if code == "" && expect.StderrCode != "" {
					if !coversPointer(step.Pointer+"/expect/stderr_code", nil, substitutions) {
						codes[expect.StderrCode] = true
					}
					continue
				}
				if code != "" &&
					!coversPointer("/code", expect.Ignore, expect.Bind, expect.Vars, expect.Templates, expect.Differs) &&
					!coversPointer(step.Pointer+"/expect/body/code", nil, substitutions) {
					codes[code] = true
				}
			}
		}
	}
	return codes
}

func responseCodes(schema *model.Schema) (string, []string) {
	if schema == nil {
		return "", nil
	}
	var operation string
	var codes []string
	for _, clause := range list(object(schema.Doc)["allOf"]) {
		props := object(object(clause)["properties"])
		if op := str(object(props["operation"])["const"]); op != "" {
			operation = op
		}
		for _, entry := range list(object(props["code"])["enum"]) {
			if code, ok := entry.(string); ok {
				codes = append(codes, code)
			}
		}
	}
	return operation, codes
}
