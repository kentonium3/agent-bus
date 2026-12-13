package buildgate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// A copied program role-admission decision drifts from the single predicate (agent-bus#173).
func TestRoleAdmissionGuard(t *testing.T) {
	positions, err := roleAdmissionCopies(os.DirFS(moduleRoot(t)))
	if err != nil {
		t.Fatal(err)
	}
	for _, pos := range positions {
		t.Errorf("%s: use admission.Admits for program role admission", pos)
	}
}

func roleAdmissionCopies(tree fs.FS) ([]token.Position, error) {
	files := token.NewFileSet()
	var positions []token.Position
	for _, root := range []string{"internal", "cmd"} {
		err := fs.WalkDir(tree, root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if path == "internal/governance/admission" || slices.Contains(excluded, path) {
					return fs.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			source, err := fs.ReadFile(tree, path)
			if err != nil {
				return err
			}
			file, err := parser.ParseFile(files, path, source, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			for node := range ast.Preorder(file) {
				switch node := node.(type) {
				case *ast.FuncDecl:
					if node.Name.Name == "admits" {
						positions = append(positions, files.Position(node.Pos()))
					}
				case *ast.CallExpr:
					if isRoleListCheck(node) {
						positions = append(positions, files.Position(node.Pos()))
					}
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return positions, nil
}

func isRoleListCheck(call *ast.CallExpr) bool {
	fn, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || fn.Sel.Name != "Contains" || len(call.Args) == 0 {
		return false
	}
	pkg, ok := ast.Unparen(fn.X).(*ast.Ident)
	roles, selected := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
	return ok && pkg.Name == "slices" && selected && roles.Sel.Name == "Roles"
}

// Exercise the production walk and both detection rules on the three former copies.
func TestRoleAdmissionGuardControl(t *testing.T) {
	const oldPredicate = `package fixture
import "slices"
func (p ProgramView) admits(project, role string) bool {
	if !slices.Contains(p.Projects, project) {
		return false
	}
	for _, entry := range p.RoleFilter {
		if entry.Project == project {
			return slices.Contains(entry.Roles, role)
		}
	}
	return true
}
`
	paths := []string{"internal/governance/programs.go", "internal/membership/standing.go", "internal/messaging/program_access.go"}
	tree := fstest.MapFS{
		"cmd/main.go": {Data: []byte("package main\n")},
		paths[0]:      {Data: []byte(oldPredicate)},
		paths[1]:      {Data: []byte(oldPredicate)},
		paths[2]:      {Data: []byte(strings.Replace(oldPredicate, "ProgramView", "ProgramPolicy", 1))},
	}
	positions, err := roleAdmissionCopies(tree)
	if err != nil {
		t.Fatal(err)
	}
	if len(positions) != 2*len(paths) {
		t.Fatalf("guard reported %v, want two hits per former copy", positions)
	}
	for i, path := range paths {
		t.Logf("former copy detected at %s and %s", positions[2*i], positions[2*i+1])
		for j, line := range []int{3, 9} {
			pos := positions[2*i+j]
			if pos.Filename != path || pos.Line != line {
				t.Errorf("guard hit %s, want %s:%d", pos, path, line)
			}
		}
	}
}
