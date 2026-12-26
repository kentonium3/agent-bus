package gates

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/validate"
)

func TestCoverageDelegation(t *testing.T) {
	checkRealTree(t, func(root string) []string {
		return checkDelegations(filepath.Join(root, "docs", "design"), root)
	})
}

// goTestCodes are the only codes a delegation may cover with a Go test and no
// vector (D134): no CLI or HTTP operation returns them, only the two join tools
// of the attach MCP server, and no vector step kind can call an MCP tool.
var goTestCodes = []string{
	"join_form_unavailable", "join_cancelled", "join_declined", "join_not_accepting", "join_choice_invalid",
	"join_choice_stale", "join_choice_conflict", "join_form_busy", "join_already_joined", "join_acknowledge_unexpected",
}

// attachHarness names the test helpers that start the attach process from an
// agent-bus executable. A delegated Go test must call one of them.
var attachHarness = []string{"startCandidateBus"}

// checkDelegations checks the packages under root; module is the module root
// that a delegation's go_test is resolved against.
func checkDelegations(root, module string) []string {
	dirs, err := os.ReadDir(root)
	if err != nil {
		return []string{"cannot read contract package directory"}
	}
	packages := make(map[string]string)
	for _, dir := range dirs {
		if dir.IsDir() {
			packages[dir.Name()] = filepath.Join(root, dir.Name())
		}
	}
	var failures []string
	declaredBy := make(map[string]string)
	for _, dir := range dirs {
		id := dir.Name()
		if !dir.IsDir() || !strings.HasSuffix(id, "-contracts") {
			continue
		}
		entries, err := load.ReadCoverageDelegations(packages[id])
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s/%s: %v", id, load.CoverageDelegationFile, err))
			continue
		}
		if len(entries) == 0 {
			continue
		}
		pkg, _ := load.Load(packages[id])
		codes, err := load.DeclaredCodes(pkg)
		for _, entry := range entries {
			label := fmt.Sprintf("%s: code %q, owner %q", id, entry.Code, entry.Owner)
			catalogueHasCode := slices.ContainsFunc(codes, func(code model.CodeEntry) bool { return code.Code == entry.Code })
			if prior, exists := declaredBy[entry.Code]; exists {
				failures = append(failures, fmt.Sprintf("%s: duplicate delegation (also declared by %s)", label, prior))
				continue
			}
			declaredBy[entry.Code] = label
			switch {
			case err != nil || !catalogueHasCode:
				failures = append(failures, label+": code is absent from the declaring catalogue")
			case packages[entry.Owner] == "":
				failures = append(failures, label+": unknown owner package")
			default:
				if reason := checkDelegationOwner(packages, id, entry, module); reason != "" {
					failures = append(failures, label+": "+reason)
				}
			}
		}
	}
	return failures
}

func checkDelegationOwner(packages map[string]string, declaring string, entry load.CoverageDelegation, module string) string {
	seen := make(map[string]bool)
	for id := entry.Owner; packages[id] != "" && !seen[id]; {
		seen[id] = true
		base, err := load.BasePackageID(packages[id])
		if err != nil {
			return fmt.Sprintf("invalid base declaration in %s: %v", id, err)
		}
		if base == declaring && entry.Owner != declaring {
			if entry.GoTest != "" {
				return checkDelegationGoTest(module, entry)
			}
			pkg, findings := load.Load(packages[entry.Owner])
			if len(findings) != 0 {
				return fmt.Sprintf("cannot load owner package: %s: %s", findings[0].File, findings[0].Message)
			}
			if validate.LiteralCICodes(pkg)[entry.Code] {
				return ""
			}
			return "owner has no literal CI vector for code"
		}
		id = base
	}
	return "owner base chain does not include the declaring package"
}

// checkDelegationGoTest checks what can be read from the source of the Go test
// a delegation names. It fails closed. It cannot prove that the test asserts
// the code, that the executable is the one built from this tree, or that the
// test calls no internal function: contract-tests.md records these limits.
func checkDelegationGoTest(module string, entry load.CoverageDelegation) string {
	if !slices.Contains(goTestCodes, entry.Code) {
		return "go_test is allowed only for the listed codes with no CLI or HTTP surface"
	}
	dir, name, _ := strings.Cut(entry.GoTest, ".")
	files, _ := filepath.Glob(filepath.Join(module, filepath.FromSlash(dir), "*_test.go"))
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
		if err != nil {
			return "cannot parse a test file of " + dir
		}
		for _, decl := range file.Decls {
			test, ok := decl.(*ast.FuncDecl)
			if !ok || test.Recv != nil || test.Name.Name != name || test.Body == nil {
				continue
			}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if comment.Pos() < file.Package && (strings.HasPrefix(comment.Text, "//go:build") || strings.HasPrefix(comment.Text, "// +build")) {
						return "test file has a build constraint, so CI's untagged job may not run it"
					}
				}
			}
			var literal, attach, harness, skips, environment bool
			ast.Inspect(test.Body, func(node ast.Node) bool {
				switch node := node.(type) {
				case *ast.BasicLit:
					if value, err := strconv.Unquote(node.Value); node.Kind == token.STRING && err == nil {
						literal = literal || value == entry.Code
						attach = attach || value == "attach"
					}
				case *ast.CallExpr:
					switch called := node.Fun.(type) {
					case *ast.Ident:
						harness = harness || slices.Contains(attachHarness, called.Name)
					case *ast.SelectorExpr:
						skips = skips || slices.Contains([]string{"Skip", "Skipf", "SkipNow"}, called.Sel.Name)
						if pkg, ok := called.X.(*ast.Ident); ok && pkg.Name == "os" {
							environment = environment || slices.Contains([]string{"Getenv", "LookupEnv", "Environ"}, called.Sel.Name)
						}
					}
				}
				return true
			})
			switch {
			case skips:
				return "test can skip"
			case environment:
				return "test reads the environment, so it may not run everywhere"
			case !literal:
				return "code literal is absent from the test"
			case !harness || !attach:
				return "test does not start the attach process through " + strings.Join(attachHarness, " or ")
			}
			return ""
		}
	}
	return "named test is missing: " + entry.GoTest
}

func TestCoverageDelegationControls(t *testing.T) {
	for _, tc := range []struct {
		name, diagnostic string
	}{
		{"good", ""},
		{"unknown-owner", `base-contracts: code "sample", owner "missing-contracts": unknown owner package`},
		{"unrelated-owner", `base-contracts: code "sample", owner "owner-contracts": owner base chain does not include`},
		{"no-vector", `base-contracts: code "sample", owner "owner-contracts": owner has no literal CI vector`},
		{"no-ci", `base-contracts: code "sample", owner "owner-contracts": owner has no literal CI vector`},
		{"placeholder", `base-contracts: code "sample", owner "owner-contracts": owner has no literal CI vector`},
		{"fixture-only", `base-contracts: code "sample", owner "owner-contracts": owner has no literal CI vector`},
		{"misspelled", `base-contracts: code "sampl", owner "owner-contracts": code is absent`},
		{"two-owners", `other-contracts: code "sample", owner "second-contracts": duplicate delegation (also declared by base-contracts`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := readDelegationFixture(t, "good")
			if tc.name != "good" {
				maps.Copy(files, readDelegationFixture(t, tc.name))
			}
			root := t.TempDir()
			writeDelegationTree(t, root, files)
			got := checkDelegations(root, root)
			if tc.diagnostic == "" {
				if len(got) != 0 {
					t.Fatalf("got %v, want no findings", got)
				}
			} else if len(got) != 1 || !strings.Contains(got[0], tc.diagnostic) {
				t.Fatalf("got %v, want one finding containing %q", got, tc.diagnostic)
			}
		})
	}
}

func writeDelegationTree(t *testing.T, root string, files map[string][]byte) {
	t.Helper()
	for path, data := range files {
		pkg, _, _ := strings.Cut(path, "/")
		for _, dir := range []string{pkg + "/schemas", pkg + "/vectors", filepath.Dir(path)} {
			if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(root, pkg, "contract-tests.md"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

// Control files overlay a small shared package tree.
func readDelegationFixture(t *testing.T, name string) map[string][]byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "delegation", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	files := make(map[string][]byte, len(raw))
	for path, contents := range raw {
		files[path] = contents
	}
	return files
}
