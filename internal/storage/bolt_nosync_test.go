package storage

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func noSync(t *testing.T, s *Store) bool {
	t.Helper()
	engine, ok := s.engine.(*Bolt)
	if !ok {
		t.Fatalf("engine = %T, want *Bolt", s.engine)
	}
	return engine.db.NoSync
}

// TestDisableSyncForTestsAffectsLaterOpens covers agent-bus#245: the hook
// turns on bbolt NoSync for stores opened after it, through the openBoltOnce seam
// that Create, Open, OpenPinned, migration and evidence reads all share.
func TestDisableSyncForTestsAffectsLaterOpens(t *testing.T) {
	t.Cleanup(func() { syncDisabled.Store(false) })
	meta := Meta{Hat: "example", BusOrigin: "https://bus.example.test"}

	before := t.TempDir()
	store, err := Create(before, meta, nil, nil)
	mustOK(t, err)
	if noSync(t, store) {
		t.Fatal("NoSync before the hook = true, want false")
	}
	mustOK(t, store.Close())

	DisableSyncForTests()
	root := t.TempDir()
	created, err := Create(root, meta, nil, nil)
	mustOK(t, err)
	if !noSync(t, created) {
		t.Fatal("Create after the hook: NoSync = false, want true")
	}
	mustOK(t, created.Close())
	opened, err := Open(root, nil, Options{})
	mustOK(t, err)
	if !noSync(t, opened) {
		t.Fatal("Open after the hook: NoSync = false, want true")
	}
	mustOK(t, opened.Close())
	readOnly, err := openBolt(filepath.Join(root, storeFile), openTimeout, os.OpenFile, true)
	mustOK(t, err)
	if !readOnly.db.NoSync {
		t.Fatal("openBolt after the hook: NoSync = false, want true")
	}
	mustOK(t, readOnly.Close())

	syncDisabled.Store(false)
	again, err := Open(root, nil, Options{})
	mustOK(t, err)
	if noSync(t, again) {
		t.Fatal("Open after reset: NoSync = true, want false")
	}
	mustOK(t, again.Close())
}

// TestSyncHookCallers is a regression check, not a proof: it pins every file
// in the module that names the hook or its flag, every use of the flag in
// bolt.go, and the single Windows-guarded call in the internal/api TestMain
// (agent-bus#245).
func TestSyncHookCallers(t *testing.T) {
	allowed := map[string]bool{
		"internal/storage/bolt.go":             true,
		"internal/storage/bolt_nosync_test.go": true,
		"internal/api/main_test.go":            true,
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	mustOK(t, err)
	hook, flag := []byte("DisableSyncForTests"), []byte("syncDisabled")
	seen := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); path != root && (strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Contains(data, hook) && !bytes.Contains(data, flag) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		seen[rel] = true
		if !allowed[rel] {
			t.Errorf("%s names the test-only sync hook; only %v may", rel, allowed)
		}
		return nil
	})
	mustOK(t, err)
	if !seen["internal/api/main_test.go"] {
		t.Error("internal/api/main_test.go no longer names the hook; update the allowlist")
	}
	flagUses := map[string]int{}
	walkInFuncs(t, "bolt.go", func(fn string, n ast.Node) {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if x, ok := n.X.(*ast.Ident); ok && x.Name == "syncDisabled" {
				flagUses[fn+": "+n.Sel.Name]++
			}
		case *ast.Ident:
			if n.Name == "syncDisabled" {
				flagUses["ident"]++
			}
		}
	})
	want := map[string]int{"DisableSyncForTests: Store": 1, "openBoltOnce: Load": 1, "ident": 3}
	if !maps.Equal(flagUses, want) {
		t.Errorf("bolt.go uses of syncDisabled = %v, want %v (declaration, the hook's Store, openBoltOnce's Load)", flagUses, want)
	}
	calls := 0
	walkInFuncs(t, filepath.Join("..", "api", "main_test.go"), func(fn string, n ast.Node) {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok || fn != "TestMain" || types.ExprString(ifStmt.Cond) != `runtime.GOOS == "windows"` {
			return
		}
		ast.Inspect(ifStmt.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && types.ExprString(call.Fun) == "storage.DisableSyncForTests" {
				calls++
			}
			return true
		})
	})
	var total int
	walkInFuncs(t, filepath.Join("..", "api", "main_test.go"), func(_ string, n ast.Node) {
		if call, ok := n.(*ast.CallExpr); ok && strings.HasSuffix(types.ExprString(call.Fun), "DisableSyncForTests") {
			total++
		}
	})
	if calls != 1 || total != 1 {
		t.Errorf("internal/api/main_test.go calls the hook %d times, %d of them in TestMain under runtime.GOOS == \"windows\"; want exactly one, guarded", total, calls)
	}
}

// TestDeferSyncCallers is a regression check, not a proof: it pins every file
// in the module that names the delayed flush of the contract harness
// (agent-bus#320), or that uses bbolt's NoSync switch itself. The product
// files among them have the contractclock tag, and the only product caller
// takes the hook once.
func TestDeferSyncCallers(t *testing.T) {
	const definer, caller = "internal/storage/defersync_contractclock.go", "internal/api/catchup_contractclock.go"
	allowed := map[string]bool{
		definer: true,
		caller:  true,
		"internal/storage/defersync_contractclock_test.go": true,
		"internal/storage/bolt_nosync_test.go":             true,
		"internal/api/catchup_contractclock_test.go":       true,
		"internal/buildgate/catchup_isolation_test.go":     true,
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	mustOK(t, err)
	seen := map[string]bool{}
	mustOK(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); path != root && (strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc([]string{"DeferSync", "ErrSyncDeferred", "syncDeferring", ".NoSync"}, func(name string) bool {
			return bytes.Contains(data, []byte(name))
		}) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		seen[rel] = true
		if !allowed[rel] {
			t.Errorf("%s names the test-only delayed flush or NoSync; only %v may", rel, allowed)
		}
		if (rel == definer || rel == caller) && !bytes.HasPrefix(data, []byte("//go:build contractclock\n")) {
			t.Errorf("%s names the test-only delayed flush and lacks the contractclock tag", rel)
		}
		return nil
	}))
	if !seen[definer] || !seen[caller] {
		t.Errorf("%s or %s no longer names the hook; update the allowlist", definer, caller)
	}
	var uses []string
	walkInFuncs(t, filepath.Join("..", "api", "catchup_contractclock.go"), func(fn string, n ast.Node) {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "DeferSync" {
			uses = append(uses, fn+": "+types.ExprString(sel))
		}
	})
	if want := []string{"withCatchUp: store.DeferSync"}; !slices.Equal(uses, want) {
		t.Errorf("%s uses of the hook = %v, want %v", caller, uses, want)
	}
}

// walkInFuncs visits every node of a Go file with the name of the enclosing
// top-level function, or "" outside one.
func walkInFuncs(t *testing.T, path string, visit func(fn string, n ast.Node)) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	mustOK(t, err)
	for _, decl := range file.Decls {
		fn := ""
		if f, ok := decl.(*ast.FuncDecl); ok {
			fn = f.Name.Name
		}
		ast.Inspect(decl, func(n ast.Node) bool {
			if n != nil {
				visit(fn, n)
			}
			return true
		})
	}
}
