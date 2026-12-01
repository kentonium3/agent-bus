// Package load reads contract packages and supplies a local-only schema compiler.
package load

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// Load returns the readable parts of a package and all problems encountered.
func Load(dir string) (*model.Package, []model.Finding) {
	return loadPackage(dir, make(map[string]bool))
}

func loadLocal(dir string) (*model.Package, []model.Finding) {
	pkg := &model.Package{
		Root: dir, Schemas: make(map[string]*model.Schema),
		Fixtures: make(map[string]*model.Fixture), Index: make(map[string][]model.IndexRow),
		VectorDocs: make(map[string]any),
	}
	var findings []model.Finding
	problem := func(file, message string) {
		findings = append(findings, model.Finding{File: file, Check: "load", Message: message})
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		problem(".", fileProblem(err, "package directory"))
		return pkg, findings
	}

	read := func(file string) []byte {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(file)))
		if err != nil {
			problem(file, fileProblem(err, "file"))
			return nil
		}
		pkg.Files = append(pkg.Files, file)
		return data
	}
	walk := func(subdir, suffix string, visit func(string)) {
		_ = filepath.WalkDir(filepath.Join(dir, subdir), func(path string, entry fs.DirEntry, err error) error {
			relative, _ := filepath.Rel(dir, path)
			file := filepath.ToSlash(relative)
			switch {
			case err != nil:
				problem(file, fileProblem(err, "path"))
			case strings.HasSuffix(file, suffix):
				if !entry.Type().IsRegular() {
					problem(file, "expected a regular file")
					if entry.IsDir() {
						return filepath.SkipDir
					}
				} else {
					visit(file)
				}
			}
			return nil
		})
	}
	document := func(file string, data []byte) (any, bool) {
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			problem(file, "invalid JSON")
		}
		return doc, err == nil
	}
	walk("schemas", ".schema.json", func(file string) {
		if data := read(file); data != nil {
			doc, ok := document(file, data)
			if !ok {
				return
			}
			obj, _ := doc.(map[string]any)
			id, _ := obj["$id"].(string)
			id, _, _ = strings.Cut(id, "#")
			if id == "" {
				problem(file, "schema requires a non-empty string $id")
			} else if prior := pkg.Schemas[id]; prior != nil {
				problem(file, fmt.Sprintf("duplicate schema $id %q also declared in %s", id, prior.File))
			} else {
				pkg.Schemas[id] = &model.Schema{ID: id, File: file, Doc: doc}
			}
		}
	})

	decode := func(file string, data []byte, target any) bool {
		if err := json.Unmarshal(data, target); err != nil {
			problem(file, "JSON does not match the package model")
			return false
		}
		return true
	}
	const catalogueFile = "catalogue.json"
	if data := read(catalogueFile); data != nil {
		var catalogue *model.Catalogue
		if decode(catalogueFile, data, &catalogue) {
			if catalogue == nil {
				problem(catalogueFile, "expected a catalogue object")
			} else {
				pkg.Catalogue = catalogue
				for _, code := range catalogue.IndexCodes() {
					problem(catalogueFile, fmt.Sprintf("duplicate catalogue code %q", code))
				}
			}
		}
	}

	if delegations, err := ReadCoverageDelegations(dir); err != nil {
		pkg.Files = append(pkg.Files, CoverageDelegationFile)
		problem(CoverageDelegationFile, err.Error())
	} else if delegations != nil {
		pkg.Files = append(pkg.Files, CoverageDelegationFile)
	}

	suiteFiles := make(map[string]string)
	walk("vectors", ".json", func(file string) {
		data := read(file)
		if data == nil {
			return
		}
		doc, ok := document(file, data)
		if !ok {
			return
		}
		pkg.VectorDocs[file] = doc
		object, _ := doc.(map[string]any)
		fixture, _ := object["fixture"].(string)
		suite, _ := object["suite"].(string)
		if strings.HasPrefix(file, "vectors/fixtures/") {
			switch {
			case fixture == "":
				problem(file, "expected a named fixture")
			case pkg.Fixtures[fixture] != nil:
				problem(file, fmt.Sprintf("duplicate fixture %q also declared in %s", fixture, pkg.Fixtures[fixture].File))
			default:
				item := &model.Fixture{File: file}
				if decode(file, data, item) {
					setStepPointers(item.Steps, "")
					pkg.Fixtures[fixture] = item
				}
			}
		} else {
			if suite == "" {
				problem(file, "expected a named suite")
				return
			}
			if prior, exists := suiteFiles[suite]; exists {
				problem(file, fmt.Sprintf("duplicate suite %q also declared in %s", suite, prior))
			}
			suiteFiles[suite] = file
			item := &model.Suite{File: file}
			if decode(file, data, item) {
				for i := range item.Vectors {
					vector := &item.Vectors[i]
					vector.Pointer = fmt.Sprintf("/vectors/%d", i)
					setStepPointers(vector.Steps, vector.Pointer)
				}
				pkg.Suites = append(pkg.Suites, item)
			}
		}
	})
	const indexFile = "contract-tests.md"
	if data := read(indexFile); data != nil {
		pkg.Index = parseIndex(indexFile, string(data))
	}
	sort.Strings(pkg.Files)
	return pkg, findings
}

func setStepPointers(steps []model.Step, base string) {
	for i := range steps {
		steps[i].Pointer = fmt.Sprintf("%s/steps/%d", base, i)
	}
}

func checkFixtures(fixtures map[string]*model.Fixture, problem func(string, string)) {
	names := make([]string, 0, len(fixtures))
	for name := range fixtures {
		names = append(names, name)
	}
	sort.Strings(names)
	visiting := make(map[string]bool)
	visited := make(map[string]bool)
	var visit func(string)
	visit = func(name string) {
		fixture := fixtures[name]
		if visiting[name] {
			problem(fixture.File, fmt.Sprintf("fixture inheritance cycle at %q", name))
			return
		}
		if visited[name] {
			return
		}
		visiting[name] = true
		if fixture.Extends != nil {
			parent := *fixture.Extends
			if fixtures[parent] == nil {
				problem(fixture.File, fmt.Sprintf("unknown parent fixture %q", parent))
			} else {
				visit(parent)
			}
		}
		delete(visiting, name)
		visited[name] = true
	}
	for _, name := range names {
		visit(name)
	}
}

func fileProblem(err error, kind string) string {
	switch {
	case err == nil:
		return "expected a " + kind
	case errors.Is(err, fs.ErrNotExist):
		return kind + " does not exist"
	case errors.Is(err, fs.ErrPermission):
		return "permission denied reading " + kind
	default:
		return "cannot read " + kind
	}
}

// FindModuleRoot walks upwards from start to the first directory containing go.mod.
func FindModuleRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && info.Mode().IsRegular() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no go.mod found")
		}
		dir = parent
	}
}

type localSchemas map[string]any

func (schemas localSchemas) Load(address string) (any, error) {
	if doc, ok := schemas[address]; ok {
		return doc, nil
	}
	return nil, fmt.Errorf("no local schema for %q", address)
}

// NewCompiler uses the package registry and the library's bundled metaschemas.
func NewCompiler(pkg *model.Package) *jsonschema.Compiler {
	schemas := make(localSchemas, len(pkg.Schemas))
	for id, schema := range pkg.Schemas {
		schemas[id] = schema.Doc
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(schemas)
	return compiler
}
