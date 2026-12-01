package buildgate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestLeadGuard(t *testing.T) {
	tree := os.DirFS(moduleRoot(t))
	err := fs.WalkDir(tree, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != "." && strings.HasPrefix(entry.Name(), ".") {
			return fs.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		source, err := fs.ReadFile(tree, path)
		if err != nil {
			return err
		}
		positions, err := leadChecks(path, source)
		for _, pos := range positions {
			t.Errorf("%s: use membership's current-lead decision", pos)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func leadChecks(path string, source []byte) ([]token.Position, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, path, source, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var positions []token.Position
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.FuncDecl:
			switch node.Name.Name {
			case "LeadStanding", "leadCandidate", "leadEligible", "leadPublished":
				return false
			}
		case *ast.BinaryExpr:
			if (node.Op == token.EQL || node.Op == token.NEQ) && (leadLiteral(node.X) || leadLiteral(node.Y)) {
				positions = append(positions, files.Position(node.Pos()))
			}
		case *ast.CaseClause:
			for _, expr := range node.List {
				if leadLiteral(expr) {
					positions = append(positions, files.Position(expr.Pos()))
				}
			}
		case *ast.CallExpr:
			if leadRoleLookup(node.Fun) {
				for _, arg := range node.Args {
					if leadLiteral(arg) {
						positions = append(positions, files.Position(arg.Pos()))
					}
				}
			}
		}
		return true
	})
	return positions, nil
}

func leadLiteral(expr ast.Expr) bool {
	literal, ok := ast.Unparen(expr).(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return false
	}
	value, err := strconv.Unquote(literal.Value)
	return err == nil && value == "lead"
}

func leadRoleLookup(expr ast.Expr) bool {
	var name string
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		name = expr.Name
	case *ast.SelectorExpr:
		name = expr.Sel.Name
	}
	switch name {
	case "Candidates", "EffectivePolicy":
		return true
	default:
		return strings.Contains(strings.ToLower(name), "role")
	}
}

func TestLeadGuardControl(t *testing.T) {
	source := []byte(`package membership
func leadCandidate(role string) bool {
	return role == "lead"
}
func bypass(tx any, project, role string) {
	_ = role == "lead"
	_ = "lead" != (role)
	switch role {
	case "worker", "lead":
	}
	members.LiveInRole(tx, project, "lead")
	policies.Role(tx, project, "lead")
	_ = map[string]string{"capability": "lead"}
}
`)
	positions, err := leadChecks("control.go", source)
	if err != nil {
		t.Fatal(err)
	}
	wantLines := []int{6, 7, 9, 11, 12}
	if len(positions) != len(wantLines) {
		t.Fatalf("guard reported %v, want lines %v", positions, wantLines)
	}
	for i, want := range wantLines {
		if positions[i].Line != want {
			t.Errorf("guard hit %d = %v, want line %d", i, positions[i], want)
		}
	}
}
