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
)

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
	contracts, findings := load.Load(dir)
	for _, finding := range findings {
		// Shape-only fixtures can omit the local catalogue and test index.
		if finding.Check == "load" && finding.Message == "file does not exist" &&
			(finding.File == "catalogue.json" || finding.File == "contract-tests.md") {
			continue
		}
		t.Fatalf("loading contracts: %+v", finding)
		return
	}
	schema, err := load.NewCompiler(contracts).Compile(schemaID)
	if err != nil {
		t.Fatalf("compiling %s: %v", schemaID, err)
		return
	}
	count := visitInstances(contracts.VectorDocs, schemaID, func(id, location string, value any, query bool) {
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
