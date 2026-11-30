// Package shapetest compares decoder shapes against the frozen contract schemas.
// Import it only from tests.
package shapetest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

type localSchemas map[string]any

func (schemas localSchemas) Load(id string) (any, error) {
	if doc, ok := schemas[id]; ok {
		return doc, nil
	}
	return nil, fmt.Errorf("no local schema for %q", id)
}

func walkJSON(dir, suffix string, visit func(string, any) error) error {
	return filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(path, suffix) {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s: expected a regular file", path)
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		doc, err := jsonschema.UnmarshalJSON(f)
		if err == nil {
			err = visit(path, doc)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
}

// compileDirect compiles a package that declares no base, from its own
// schemas and vectors alone.
func compileDirect(dir, id string) (*jsonschema.Schema, map[string]any, error) {
	schemas := make(localSchemas)
	err := walkJSON(filepath.Join(dir, "schemas"), ".schema.json", func(_ string, doc any) error {
		id, _ := object(doc)["$id"].(string)
		if id == "" {
			return errors.New("missing schema ID")
		}
		if _, exists := schemas[id]; exists {
			return fmt.Errorf("duplicate schema ID %q", id)
		}
		schemas[id] = doc
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	docs := make(map[string]any)
	if err := walkJSON(filepath.Join(dir, "vectors"), ".json", func(path string, doc any) error {
		docs[path] = doc
		return nil
	}); err != nil {
		return nil, nil, fmt.Errorf("reading vectors: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(schemas)
	schema, err := compiler.Compile(id)
	return schema, docs, err
}

func contractsDir(pkg string) (string, error) {
	if pkg == "" || pkg == "." || strings.Contains(pkg, "..") || strings.ContainsAny(pkg, `/\:`) {
		return "", fmt.Errorf("invalid contract package name %q", pkg)
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		_, err := os.Stat(filepath.Join(dir, "go.mod"))
		switch {
		case err == nil:
			return filepath.Join(dir, "docs", "design", pkg), nil
		case !errors.Is(err, fs.ErrNotExist):
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("could not find module root")
		}
		dir = parent
	}
}

// AssertMatches checks validity agreement on annotated vector instances and
// one-change mutations of their fields and array items.
func AssertMatches(t testing.TB, shape *contract.Shape, schemaID string) {
	t.Helper()
	AssertMatchesIn(t, "slice-1-contracts", shape, schemaID)
}

// AssertMatchesIn checks validity agreement using schemas and vectors from
// the named directory under docs/design.
func AssertMatchesIn(t testing.TB, pkg string, shape *contract.Shape, schemaID string) {
	t.Helper()
	dir, err := contractsDir(pkg)
	if err != nil {
		t.Fatalf("locating contracts: %v", err)
		return
	}
	var schema *jsonschema.Schema
	var docs map[string]any
	if _, statErr := os.Stat(filepath.Join(dir, "package.json")); statErr == nil {
		contracts, findings := load.Load(dir)
		if len(findings) > 0 {
			t.Fatalf("loading contracts: %+v", findings[0])
			return
		}
		schema, err = load.NewCompiler(contracts).Compile(schemaID)
		docs = contracts.VectorDocs
	} else {
		schema, docs, err = compileDirect(dir, schemaID)
	}
	if err != nil {
		t.Fatalf("compiling %s: %v", schemaID, err)
		return
	}
	count := visitInstances(docs, schemaID, func(id, location string, value any, query bool) {
		check := func(path, mutation string, value any) {
			t.Helper()
			schemaErr := schema.Validate(value)
			decodeErr := goVerdict(shape, value, query)
			if (schemaErr == nil) != (decodeErr == nil) {
				t.Errorf("%s at %s, pointer %q (%s): Go = %v, schema = %v", id, location, path, mutation, decodeErr, schemaErr)
			}
		}
		check("", "base", value)
		mutate(value, shape, "", query, check)
	})
	if count == 0 {
		t.Errorf("no vector instances use %s", schemaID)
	}
}

func goVerdict(shape *contract.Shape, value any, query bool) error {
	var refusal *contract.Refusal
	if query {
		params := make(url.Values)
		for key, item := range object(value) {
			switch item := item.(type) {
			case string:
				params.Set(key, item)
			case []any:
				for _, entry := range item {
					text, ok := entry.(string)
					if !ok {
						return errors.New("query repeat is not a string")
					}
					params.Add(key, text)
				}
			default:
				return errors.New("query parameter is not a string")
			}
		}
		_, refusal = contract.DecodeQuery(params.Encode(), shape)
	} else {
		body, err := json.Marshal(value)
		if err != nil {
			return err
		}
		_, refusal = contract.Decode(body, shape)
	}
	if refusal != nil {
		return refusal
	}
	return nil
}
