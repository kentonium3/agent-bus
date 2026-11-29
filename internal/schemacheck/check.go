package schemacheck

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const schemaHost = "schemas.invalid"

// schemaLoader exposes only the schema documents found under the schema directory.
type schemaLoader map[string]any

func (documents schemaLoader) Load(address string) (any, error) {
	if doc, ok := documents[address]; ok {
		return doc, nil
	}
	return nil, fmt.Errorf("no local schema for %q", address)
}

// Check compiles the contract schemas, parses the catalogue and vectors,
// and checks vector-local CLI step labels.
func Check(contractsDir string) error {
	documents, schemas, problems := loadDocuments(contractsDir)
	compiler := newCompiler(documents)
	for _, schema := range schemas {
		if _, err := compiler.Compile(schema.address); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", schema.file, err))
		}
	}

	catalogue := filepath.Join(contractsDir, "catalogue.json")
	if _, err := readJSON(catalogue); err != nil {
		problems = append(problems, fmt.Errorf("%s: %w", catalogue, err))
	}
	walkErr := walkJSON(filepath.Join(contractsDir, "vectors"), ".json", func(file string) {
		document, err := readJSON(file)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", file, err))
			return
		}
		problems = append(problems, checkVectorLabels(file, document)...)
	})
	return errors.Join(append(problems, walkErr)...)
}

type schemaDocument struct {
	file, address string
}

func loadDocuments(contractsDir string) (schemaLoader, []schemaDocument, []error) {
	var problems []error
	documents := make(schemaLoader)
	var schemas []schemaDocument
	schemaDir := filepath.Join(contractsDir, "schemas")
	walkErr := walkJSON(schemaDir, ".schema.json", func(file string) {
		doc, err := readJSON(file)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", file, err))
			return
		}
		relative, err := filepath.Rel(schemaDir, file)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", file, err))
			return
		}
		base := url.URL{Scheme: "https", Host: schemaHost, Path: "/" + filepath.ToSlash(relative)}
		address := base.String()
		object, _ := doc.(map[string]any)
		if id, ok := object["$id"].(string); ok && id != "" {
			canonical, err := base.Parse(id)
			if err == nil {
				canonical.Fragment = ""
				id = canonical.String()
				if _, exists := documents[id]; exists && id != address {
					problems = append(problems, fmt.Errorf("%s: duplicate schema ID %q", file, id))
				} else {
					documents[id] = doc
				}
			}
		}
		documents[address] = doc
		schemas = append(schemas, schemaDocument{file, address})
	})
	return documents, schemas, append(problems, walkErr)
}

func newCompiler(documents schemaLoader) *jsonschema.Compiler {
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(documents)
	return compiler
}

func checkVectorLabels(file string, document any) []error {
	root, _ := document.(map[string]any)
	vectors, _ := root["vectors"].([]any)
	if _, isFixture := root["fixture"].(string); isFixture {
		vectors = []any{root}
	}

	var problems []error
	for _, value := range vectors {
		vector, _ := value.(map[string]any)
		id, _ := vector["id"].(string)
		if fixture, ok := vector["fixture"].(string); ok {
			id = fixture
		}
		seen := make(map[string]bool)
		// Nested step lists participate in the enclosing vector's source order.
		var checkSteps func(any)
		checkSteps = func(list any) {
			steps, _ := list.([]any)
			for _, value := range steps {
				step, _ := value.(map[string]any)
				_, isCLI := step["cli"].(map[string]any)
				if label, ok := step["label"].(string); isCLI && ok {
					if seen[label] {
						problems = append(problems, fmt.Errorf("%s: vector %s: duplicate CLI step label %q", file, id, label))
					}
					seen[label] = true
				}
				harness, _ := step["harness"].(map[string]any)
				args, _ := harness["args"].(map[string]any)
				if harness["action"] == "stderr_assert" {
					label, _ := args["step"].(string)
					if !seen[label] {
						problems = append(problems, fmt.Errorf("%s: vector %s: stderr_assert.step %q must name an earlier CLI step", file, id, label))
					}
				}
				checkSteps(args["steps"])
			}
		}
		checkSteps(vector["steps"])
	}
	return problems
}

func walkJSON(dir, suffix string, visit func(string)) error {
	var problems []error
	err := filepath.WalkDir(dir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			problems = append(problems, err)
		} else if !entry.IsDir() && strings.HasSuffix(file, suffix) {
			if entry.Type().IsRegular() {
				visit(file)
			} else {
				problems = append(problems, fmt.Errorf("%s: expected a regular file", file))
			}
		}
		return nil
	})
	return errors.Join(append(problems, err)...)
}

func readJSON(file string) (any, error) {
	input, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer input.Close()
	return jsonschema.UnmarshalJSON(input)
}
