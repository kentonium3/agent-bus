package load

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestLoadBasePackage(t *testing.T) {
	pkg, findings := Load(filepath.Join("testdata", "base-root", "derived"))
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	if pkg.Fixtures["base"] == nil || pkg.Fixtures["derived"] == nil ||
		pkg.VectorDocs["../base/vectors/fixtures/base.json"] == nil {
		t.Fatal("expected inherited fixture and derived fixture")
	}
	if len(pkg.Catalogue.Codes) != 2 || len(pkg.Schemas) != 2 {
		t.Fatal("expected one resolved definition per contract")
	}
	for _, code := range []string{"base_code", "local_code"} {
		if _, ok := pkg.Catalogue.Code(code); !ok {
			t.Errorf("missing catalogue code %q", code)
		}
	}
	declared, err := DeclaredCodes(pkg)
	if err != nil || len(declared) != 1 || declared[0].Code != "local_code" {
		t.Fatalf("expected coverage for the local catalogue code, got %v, error: %v", declared, err)
	}
	compiler := NewCompiler(pkg)
	schema, err := compiler.Compile("urn:agent-bus:contract:vector:1")
	if err != nil || schema.Validate("derived") != nil || schema.Validate("base") == nil {
		t.Fatalf("expected declared schema extension, compile error: %v", err)
	}
	if _, err := compiler.Compile("urn:example:base"); err != nil {
		t.Fatal(err)
	}
}

func TestLoadRejectsInheritedRedeclarations(t *testing.T) {
	for _, test := range []struct {
		name, path, contents, want string
	}{
		{"schema", "schemas/base.schema.json", `{"$id":"urn:example:base"}`, "duplicate inherited schema"},
		{"catalogue code", "catalogue.json", `{"codes":[{"code":"base_code"}]}`, "duplicate inherited catalogue code"},
		{"fixture", "vectors/fixtures/base.json", `{"fixture":"base","steps":[]}`, "duplicate inherited fixture"},
		{"undeclared extension", "package.json", `{"base":"../base"}`, "duplicate inherited schema"},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			if err := os.CopyFS(root, os.DirFS(filepath.Join("testdata", "base-root"))); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(root, "derived")
			if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(test.path)), []byte(test.contents), 0600); err != nil {
				t.Fatal(err)
			}
			_, findings := Load(dir)
			if !slices.ContainsFunc(findings, func(f model.Finding) bool {
				return f.Check == "load" && strings.Contains(f.Message, test.want)
			}) {
				t.Fatalf("wanted %q, got %v", test.want, findings)
			}
		})
	}
}

func TestLoadSliceOneWithoutBase(t *testing.T) {
	root, err := FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "docs", "design", "slice-1-contracts")
	got, findings := Load(dir)
	want, localFindings := loadLocal(dir)
	if len(findings) != 0 || len(localFindings) != 0 || !reflect.DeepEqual(got, want) {
		t.Fatalf("base-aware load diverged from the local load: %v %v", findings, localFindings)
	}
}
