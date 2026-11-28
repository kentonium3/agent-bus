package schemacheck

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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

// Check compiles the contract schemas and parses the catalogue and vectors.
func Check(contractsDir string) error {
	var problems []error
	documents := make(schemaLoader)
	var schemas []struct{ file, address string }
	schemaDir := filepath.Join(contractsDir, "schemas")
	problems = append(problems, walkJSON(schemaDir, ".schema.json", func(file string) {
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
		schemas = append(schemas, struct{ file, address string }{file, address})
	}))

	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(documents)
	compiler.UseRegexpEngine(compilePattern)
	for _, schema := range schemas {
		if _, err := compiler.Compile(schema.address); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", schema.file, err))
		}
	}

	parse := func(file string) {
		if _, err := readJSON(file); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", file, err))
		}
	}
	parse(filepath.Join(contractsDir, "catalogue.json"))
	problems = append(problems, walkJSON(filepath.Join(contractsDir, "vectors"), ".json", parse))
	return errors.Join(problems...)
}

func compilePattern(pattern string) (jsonschema.Regexp, error) {
	if pattern == `^/.{0,4095}$` {
		// Go caps a counted repeat at 1000. Adjacent bounded repeats
		// preserve the full range of lengths in the absolute-path contract.
		const char = `[^\r\n\x{2028}\x{2029}]`
		pattern = `^/` + strings.Repeat(char+`{0,1000}`, 4) + char + `{0,95}$`
	}
	return regexp.Compile(pattern)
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
