package validate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

const (
	contractSchema = "urn:agent-bus:contract:"
	vectorSchema   = contractSchema + "vector:1"
	metaSchema     = "https://json-schema.org/draft/2020-12/schema"
)

func (v *validation) checkMetaschemas() []model.Finding {
	var findings []model.Finding
	meta, err := v.compiler.Compile(metaSchema)
	if err != nil {
		return []model.Finding{finding("schemas", "", "1", "cannot compile bundled 2020-12 metaschema")}
	}
	for id, schema := range v.pkg.Schemas {
		metaErr := meta.Validate(schema.Doc)
		if metaErr != nil {
			findings = append(findings, schemaFindings(schema.File, "", "1", metaErr)...)
		}
		if _, err := v.compiler.Compile(id); err != nil {
			var invalid *jsonschema.InvalidRegexError
			var loadError *jsonschema.LoadURLError
			var invalidSchema *jsonschema.SchemaValidationError
			message := "cannot compile schema " + id
			switch {
			case errors.As(err, &invalid):
				message += ": pattern is invalid in RE2"
			case errors.As(err, &invalidSchema):
				if strings.TrimSuffix(invalidSchema.URL, "#") != id {
					message += fmt.Sprintf(": referenced schema %q fails its metaschema", invalidSchema.URL)
				} else if metaErr == nil {
					findings = append(findings, schemaFindings(schema.File, "", "1", invalidSchema.Err)...)
					continue
				} else {
					continue // The explicit metaschema check already reported the failure.
				}
			case errors.As(err, &loadError):
				message += fmt.Sprintf(": no local schema for %q", loadError.URL)
			}
			findings = append(findings, finding(schema.File, "", "1", message))
		}
	}
	return findings
}

func (v *validation) checkReferences() []model.Finding {
	var findings []model.Finding
	for _, schema := range v.pkg.Schemas {
		base, err := url.Parse(schema.ID)
		if err != nil {
			findings = append(findings, finding(schema.File, "/$id", "2", "invalid schema ID URI"))
			continue
		}
		var walk func(any, string, *url.URL)
		walk = func(value any, pointer string, base *url.URL) {
			switch node := value.(type) {
			case map[string]any:
				if id, ok := node["$id"].(string); ok {
					if relative, err := base.Parse(id); err == nil {
						base = relative
					}
				}
				if ref, ok := node["$ref"].(string); ok {
					if message := v.referenceProblem(base, ref); message != "" {
						findings = append(findings, finding(schema.File, pointer+"/$ref", "2", message))
					}
				}
				for key, child := range node {
					walk(child, pointer+"/"+pointerPart(key), base)
				}
			case []any:
				for i, child := range node {
					walk(child, fmt.Sprintf("%s/%d", pointer, i), base)
				}
			}
		}
		walk(schema.Doc, "", base)
	}
	return findings
}

func (v *validation) referenceProblem(base *url.URL, ref string) string {
	address, err := base.Parse(ref)
	if err != nil {
		return fmt.Sprintf("unresolved $ref %q: invalid URI", ref)
	}
	fragment := address.Fragment
	address.Fragment, address.RawFragment = "", ""
	schema := v.pkg.Schemas[address.String()]
	if schema == nil {
		return fmt.Sprintf("no local schema for %q", address.String())
	}
	if !resolvesPointer(schema.Doc, fragment) {
		return fmt.Sprintf("unresolved $ref %q: no target at %s", ref, fragment)
	}
	return ""
}

func resolvesPointer(doc any, pointer string) bool {
	if pointer == "" {
		return true
	}
	if !strings.HasPrefix(pointer, "/") {
		return false
	}
	for _, part := range strings.Split(pointer[1:], "/") {
		for i := 0; i < len(part); i++ {
			if part[i] == '~' && (i+1 == len(part) || (part[i+1] != '0' && part[i+1] != '1')) {
				return false
			}
		}
		part = strings.NewReplacer("~1", "/", "~0", "~").Replace(part)
		switch node := doc.(type) {
		case map[string]any:
			var exists bool
			doc, exists = node[part]
			if !exists {
				return false
			}
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(node) || part != strconv.Itoa(i) {
				return false
			}
			doc = node[i]
		default:
			return false
		}
	}
	return true
}

func (v *validation) checkVectorFiles() []model.Finding {
	findings := v.duplicateVectors()
	if v.pkg.Schemas[vectorSchema] == nil {
		return append(findings, finding("schemas/vector.schema.json", "", "3", "no local schema for "+strconv.Quote(vectorSchema)))
	}
	schema, err := v.compiler.Compile(vectorSchema)
	if err != nil {
		return findings // Check 1 reports this compilation failure.
	}
	for file, doc := range v.pkg.VectorDocs {
		findings = append(findings, schemaFindings(file, "", "3", schema.Validate(doc))...)
	}
	return findings
}

// schemaFindings reports the path and keyword of every leaf. The library's
// formatted errors can quote instance values, including secret markers.
func schemaFindings(file, pointer, check string, err error) []model.Finding {
	if err == nil {
		return nil
	}
	var failure *jsonschema.ValidationError
	if !errors.As(err, &failure) {
		return []model.Finding{finding(file, pointer, check, "schema validation failed")}
	}
	var findings []model.Finding
	var visit func(*jsonschema.ValidationError)
	visit = func(failure *jsonschema.ValidationError) {
		if len(failure.Causes) != 0 {
			for _, cause := range failure.Causes {
				visit(cause)
			}
			return
		}
		location := pointer
		for _, part := range failure.InstanceLocation {
			location += "/" + pointerPart(part)
		}
		message := "schema validation failed"
		if format, ok := failure.ErrorKind.(*kind.Format); check == "1" && ok && format.Want == "regex" {
			message = "pattern is invalid in RE2"
		}
		if keyword := strings.Join(failure.ErrorKind.KeywordPath(), "/"); keyword != "" {
			message += " at keyword " + keyword
		}
		findings = append(findings, finding(file, location, check, message))
	}
	visit(failure)
	return findings
}

func (v *validation) checkInstances() []model.Finding {
	var findings []model.Finding
	check := func(file, pointer, id string, raw json.RawMessage) {
		findings = append(findings, v.checkInstance(file, pointer, "4", id, raw)...)
	}
	for _, group := range v.groups {
		for _, step := range group.steps {
			if step.RequestSchemaSet {
				pointer, raw := step.Pointer+"/request_schema", json.RawMessage(nil)
				if step.HTTP != nil {
					switch {
					case step.HTTP.Method == "GET":
						pointer = step.Pointer + "/http/query"
						raw = json.RawMessage("{}")
						if step.HTTP.Query != nil {
							raw, _ = json.Marshal(step.HTTP.Query)
						}
					case step.HTTP.Body != nil:
						pointer, raw = step.Pointer+"/http/body", step.HTTP.Body
					}
				}
				check(group.file, pointer, step.RequestSchema, raw)
			}
			if step.Expect != nil && step.Expect.Schema != "" && step.Expect.Body != nil {
				findings = append(findings, v.checkExpectedInstance(group.file, step.Pointer+"/expect/body",
					step.Expect.Schema, step.Expect.Body, step.Expect.Vars)...)
			}
			if step.Store != nil {
				for i, record := range step.Store.Records {
					if record.Body != nil {
						pointer := fmt.Sprintf("%s/store/records/%d/body", step.Pointer, i)
						findings = append(findings, v.checkExpectedInstance(group.file, pointer, record.Schema, record.Body, record.Vars)...)
					}
				}
			}
			if write := step.StoreWrite; write != nil && write.Record != nil && (write.SchemaValid == nil || *write.SchemaValid) {
				check(group.file, step.Pointer+"/store_write/record", storeSchema(write), write.Record)
			}
		}
	}
	return findings
}

func (v *validation) checkExpectedInstance(file, pointer, id string, raw json.RawMessage, vars map[string]string) []model.Finding {
	for _, name := range vars {
		if name != match.CurrentFormat {
			continue
		}
		if v.formatErr != nil {
			return []model.Finding{finding(file, pointer, "4", "cannot materialize current_format: "+v.formatErr.Error())}
		}
		var err error
		raw, err = match.MaterializeCurrentFormat(raw, vars, v.format)
		if err != nil {
			return []model.Finding{finding(file, pointer, "4", "cannot materialize current_format: "+err.Error())}
		}
		break
	}
	return v.checkInstance(file, pointer, "4", id, raw)
}

func storeSchema(write *model.StoreWriteStep) string {
	return contractSchema + "store." + write.Bucket + "." + write.Family + ":1"
}

func (v *validation) checkInstance(file, pointer, check, id string, raw json.RawMessage) []model.Finding {
	documentID, _, _ := strings.Cut(id, "#")
	if v.pkg.Schemas[documentID] == nil {
		return []model.Finding{finding(file, pointer, check, "no local schema for "+strconv.Quote(id))}
	}
	schema, err := v.compiler.Compile(id)
	if err != nil {
		return []model.Finding{finding(file, pointer, check, "cannot compile named schema "+strconv.Quote(id))}
	}
	if raw == nil {
		return nil // The schema was declared without an instance.
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		if check == "5" {
			return nil // Malformed JSON cannot pass the schema.
		}
		return []model.Finding{finding(file, pointer, check, "invalid JSON instance")}
	}
	v.report.Instances++
	err = schema.Validate(doc)
	if check == "5" {
		if err == nil {
			return []model.Finding{finding(file, pointer, check, "record marked schema_valid:false passes "+id)}
		}
		return nil
	}
	return schemaFindings(file, pointer, check, err)
}
