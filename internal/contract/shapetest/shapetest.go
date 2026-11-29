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
	"github.com/santhosh-tekuri/jsonschema/v6"
)

type localSchemas map[string]any

func (schemas localSchemas) Load(id string) (any, error) {
	if doc, ok := schemas[id]; ok {
		return doc, nil
	}
	return nil, fmt.Errorf("no local schema for %q", id)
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

func walkJSON(dir, suffix string, visit func(any) error) error {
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
			err = visit(doc)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
}

func compile(dir, id string) (*jsonschema.Schema, error) {
	schemas := make(localSchemas)
	err := walkJSON(filepath.Join(dir, "schemas"), ".schema.json", func(doc any) error {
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
		return nil, err
	}
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.UseLoader(schemas)
	return compiler.Compile(id)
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
	schema, err := compile(dir, schemaID)
	if err != nil {
		t.Fatalf("compiling %s: %v", schemaID, err)
		return
	}
	count, err := visitInstances(dir, schemaID, func(id, location string, value any, query bool) {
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
	if err != nil {
		t.Fatalf("reading vectors: %v", err)
		return
	}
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
