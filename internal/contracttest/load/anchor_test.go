package load

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCurrentFormatRealPackages(t *testing.T) {
	root, err := FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	design := filepath.Join(root, "docs", "design")
	var schema struct {
		Properties struct {
			FormatVersion struct{ Const int64 } `json:"format_version"`
		}
	}
	data, err := os.ReadFile(filepath.Join(design, "slice-1-contracts", "schemas", "store", "storage-meta.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &schema); err != nil {
		t.Fatal(err)
	}
	want := schema.Properties.FormatVersion.Const
	for _, name := range []string{"slice-1-contracts", "slice-5-contracts"} {
		t.Run(name, func(t *testing.T) {
			pkg, findings := Load(filepath.Join(design, name))
			if len(findings) != 0 {
				t.Fatal(findings)
			}
			if got, err := CurrentFormat(pkg); err != nil || got != want {
				t.Fatalf("CurrentFormat = %d, %v, want %d", got, err, want)
			}
		})
	}
}

func TestCurrentFormatRejectsInvalidAnchor(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"schemas/store", "vectors"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(name)), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for file, data := range map[string]string{
		"catalogue.json":                         `{"codes":[]}`,
		"contract-tests.md":                      "",
		"schemas/store/storage-meta.schema.json": `{"$id":"` + storeMetaSchema + `","properties":{"format_version":{}}}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(file)), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	pkg, findings := Load(dir)
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	if _, err := CurrentFormat(pkg); err == nil {
		t.Fatal("accepted missing format_version const")
	}
	properties := pkg.Schemas[storeMetaSchema].Doc.(map[string]any)["properties"].(map[string]any)
	for _, value := range []any{"2", json.Number("2.5"), nil} {
		properties["format_version"] = map[string]any{"const": value}
		if _, err := CurrentFormat(pkg); err == nil {
			t.Errorf("accepted a non-integer format_version const %v", value)
		}
	}
}
