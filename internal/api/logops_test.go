package api

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"net/http"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestRoutedOperationLogSchema(t *testing.T) {
	var logs bytes.Buffer
	clock := platform.SystemClock{}
	logger := serverLogger(&logs, clock)
	store := storagetest.TempStore(t, Families(), nil)
	app := wire(store, store.Owner("membership"), clock, testOrigin, "example", logger, t.TempDir(), Config{settings: settingsWith(t, nil)})
	logger.SetOperations(logOperations(app.Ops))
	h := newHandler(store, testOrigin, clock, app).(*handler)

	check := func(name, path string, wantStatus int) {
		t.Run(name+" "+path, func(t *testing.T) {
			logs.Reset()
			// Resolve the route without executing its operation.
			response := respond(h, request(http.MethodDelete, path, "", ""))
			if response.Code != wantStatus {
				t.Fatalf("HTTP status = %d, want %d", response.Code, wantStatus)
			}
			var line struct{ Operation string }
			if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
				t.Fatal(err)
			}
			if line.Operation != name {
				t.Fatalf("logged operation = %q, want %q", line.Operation, name)
			}
			checkControllerSchema(t, "local.log-line:1", logs.Bytes())
		})
	}
	paths := slices.Sorted(maps.Keys(h.routes))
	for _, path := range paths {
		check(h.routes[path].Name, path, http.StatusMethodNotAllowed)
	}
	check("http.unresolved", "/no-such-route", http.StatusNotFound)

	// Each sweeper rule must be registered, or its name logs as "unregistered".
	for _, rule := range []string{"join_deadline", core.RuleInactive, core.RuleAssigneeGone, core.RuleLeadAbsent,
		core.RuleCommitmentQuiet, core.RuleCommitmentUnresponsive, core.RuleCommitmentAbandoned, "session_away"} {
		t.Run("Rule "+rule, func(t *testing.T) {
			logs.Reset()
			logRules(logger, status.ComponentSweeper, []string{rule})
			var line struct{ Rule string }
			if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
				t.Fatal(err)
			}
			if line.Rule != rule {
				t.Fatalf("logged rule = %q, want %s", line.Rule, rule)
			}
			checkControllerSchema(t, "local.log-line:1", logs.Bytes())
		})
	}

	t.Run("LastChange", func(t *testing.T) {
		pkg, findings := load.Load("../../docs/design/slice-5-contracts")
		if len(findings) != 0 {
			t.Fatal(findings)
		}
		schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:op.controller.status.response:1#/$defs/last_change/properties/name")
		if err != nil {
			t.Fatal(err)
		}
		if schema.Enum == nil {
			t.Fatal("controller.status last_change.name has no enum")
		}
		checkName := func(name, source string) {
			if !slices.Contains(schema.Enum.Values, any(name)) {
				t.Errorf("controller.status last_change.name enum is missing %q (%s)", name, source)
			}
		}

		for _, path := range paths {
			operation := h.routes[path]
			// Authorization stamps protected operations. A lockout write can
			// stamp storage/meta even when the operation itself is read-only.
			if operation.Bearers != 0 {
				checkName(commandChange(operation.Name, op.Principal{}).Name, path)
			}
		}
		// Manager alerts and their publications are limited to these two stall rules.
		for _, name := range []string{core.RuleNotBegun, core.RuleDeliveryStalled} {
			checkName(name, "stall alerts")
		}
		for _, rule := range status.RetentionRules {
			checkName(rule.Name, "retention rules")
		}
		checkChangeProducers(t, checkName)
	})
}

const internalImport = "github.com/kentonium3/agent-bus/internal/"

type changeSource struct {
	file    string
	imports map[string]string
}

func checkChangeProducers(t *testing.T, checkName func(name, source string)) {
	t.Helper()
	root := filepath.Join("..", "..", "internal")
	fset := token.NewFileSet()
	files := make(map[string]*ast.File)
	constants := make(map[string]map[string]ast.Expr)
	localConstants := make(map[*ast.Object]ast.Expr)
	err := filepath.WalkDir(root, func(filename string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, filename)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if entry.IsDir() {
			// Test fixtures and helpers cannot produce live storage stamps.
			if entry.Name() == "testdata" || rel == "storage/storagetest" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, filename, nil, 0)
		if err != nil {
			return err
		}
		files[rel] = file
		dir := path.Dir(rel)
		if constants[dir] == nil {
			constants[dir] = make(map[string]ast.Expr)
		}
		recordConstants := func(group *ast.GenDecl, names map[string]ast.Expr) {
			var values []ast.Expr
			for _, spec := range group.Specs {
				spec := spec.(*ast.ValueSpec)
				if len(spec.Values) != 0 {
					values = spec.Values
				}
				for i, name := range spec.Names {
					if i < len(values) {
						localConstants[name.Obj] = values[i]
						if names != nil {
							names[name.Name] = values[i]
						}
					}
				}
			}
		}
		for _, decl := range file.Decls {
			if group, ok := decl.(*ast.GenDecl); ok && group.Tok == token.CONST {
				recordConstants(group, constants[dir])
			}
			ast.Inspect(decl, func(node ast.Node) bool {
				if stmt, ok := node.(*ast.DeclStmt); ok {
					if group, ok := stmt.Decl.(*ast.GenDecl); ok && group.Tok == token.CONST {
						recordConstants(group, nil)
					}
				}
				return true
			})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	type site struct{ file, function string }
	// Each exemption is tied to the source expression and the number of sites
	// using it. The route table, stall rules, and RetentionRules cover their
	// respective domains. ruleChange and alert stamp forwarding are checked below.
	dynamic := map[site]map[string]int{
		{"api/pipeline.go", "commandChange"}:      {"name": 1},
		{"manager/alerts.go", "putAlert"}:         {"change": 1},
		{"manager/alerts.go", "stall"}:            {"change": 1},
		{"manager/alerts.go", "Stalled"}:          {"rule": 1},
		{"manager/ladder.go", "asRule"}:           {"rule": 1}, // commitments WP05: the ladder rules, in the log-line enum
		{"manager/publish.go", "publish"}:         {"record.Rule": 2},
		{"membership/expiry.go", "ruleChange"}:    {"rule": 1},
		{"messaging/messages.go", "PublishAlert"}: {"event.Rule": 1},
		{"status/retention.go", "retain"}:         {"rule.Name": 1},
	}

	sources := make(map[string]changeSource)
	for rel, file := range files {
		source := changeSource{file: rel, imports: make(map[string]string)}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			alias := path.Base(imported)
			if spec.Name != nil {
				alias = spec.Name.Name
			}
			source.imports[alias] = imported
		}
		sources[rel] = source
	}
	var stringValue func(ast.Expr) constant.Value
	stringValue = func(expr ast.Expr) constant.Value {
		switch expr := expr.(type) {
		case *ast.BasicLit:
			if expr.Kind == token.STRING {
				return constant.MakeFromLiteral(expr.Value, token.STRING, 0)
			}
		case *ast.ParenExpr:
			return stringValue(expr.X)
		case *ast.BinaryExpr:
			if expr.Op == token.ADD {
				left, right := stringValue(expr.X), stringValue(expr.Y)
				if left.Kind() == constant.String && right.Kind() == constant.String {
					return constant.BinaryOp(left, token.ADD, right)
				}
			}
		case *ast.Ident:
			if expr.Obj != nil {
				return stringValue(localConstants[expr.Obj])
			} else {
				rel, _ := filepath.Rel(root, fset.Position(expr.Pos()).Filename)
				return stringValue(constants[path.Dir(filepath.ToSlash(rel))][expr.Name])
			}
		case *ast.SelectorExpr:
			if pkg, ok := expr.X.(*ast.Ident); ok && pkg.Obj == nil {
				rel, _ := filepath.Rel(root, fset.Position(expr.Pos()).Filename)
				imported := sources[filepath.ToSlash(rel)].imports[pkg.Name]
				if dir, ok := strings.CutPrefix(imported, internalImport); ok {
					return stringValue(constants[dir][expr.Sel.Name])
				}
			}
		}
		return constant.MakeUnknown()
	}

	for _, rel := range slices.Sorted(maps.Keys(files)) {
		source, file := sources[rel], files[rel]
		checkExpr := func(function string, expr ast.Expr) {
			position := fset.Position(expr.Pos()).String()
			if value := stringValue(expr); value.Kind() == constant.String {
				checkName(constant.StringVal(value), position)
				return
			}
			text := types.ExprString(expr)
			allowed := dynamic[site{rel, function}]
			if allowed[text] == 0 {
				t.Errorf("%s: unrecognized dynamic last_change.name %s in %s", position, text, function)
				return
			}
			allowed[text]--
		}
		inspect := func(function string, node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CompositeLit:
				if source.isStorageChange(node.Type) && len(node.Elts) != 0 {
					if name := changeLiteralName(node); name != nil {
						checkExpr(function, name)
					} else {
						t.Errorf("%s: storage.Change literal omits Name", fset.Position(node.Pos()))
					}
				}
			case *ast.CallExpr:
				// Tx.Change is the storage setter. Forwarding existing Change
				// values preserves their names. These helpers take a name directly.
				dir := path.Dir(rel)
				switch callee := node.Fun.(type) {
				case *ast.Ident:
					if dir == "membership" && callee.Name == "ruleChange" {
						checkExpr(function, node.Args[1])
					}
				case *ast.SelectorExpr:
					if dir == "manager" {
						switch callee.Sel.Name {
						case "putAlert":
							checkExpr(function, node.Args[2])
						case "stall":
							checkExpr(function, node.Args[3])
						}
					}
				}
			}
			return true
		}
		for _, decl := range file.Decls {
			var function string
			if fn, ok := decl.(*ast.FuncDecl); ok {
				function = fn.Name.Name
			}
			ast.Inspect(decl, func(node ast.Node) bool { return inspect(function, node) })
		}
	}
}

func (source changeSource) isStorageChange(expr ast.Expr) bool {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name == "Change" &&
			(path.Dir(source.file) == "storage" || source.imports["."] == internalImport+"storage")
	case *ast.SelectorExpr:
		pkg, ok := expr.X.(*ast.Ident)
		return ok && pkg.Obj == nil && expr.Sel.Name == "Change" && source.imports[pkg.Name] == internalImport+"storage"
	}
	return false
}

func changeLiteralName(literal *ast.CompositeLit) ast.Expr {
	if _, keyed := literal.Elts[0].(*ast.KeyValueExpr); !keyed {
		if len(literal.Elts) > 1 {
			return literal.Elts[1] // Change is ordered By, Name, Actor.
		}
		return nil
	}
	for _, element := range literal.Elts {
		field := element.(*ast.KeyValueExpr)
		if field.Key.(*ast.Ident).Name == "Name" {
			return field.Value
		}
	}
	return nil
}

func TestHostedRefusedRequestLog(t *testing.T) {
	f := newWiringFixture(t)
	f.ok(f.post("seat/configure", wiringOperator, "log-setup", hostedSeatConfig("example-seat", "hosted", "codex")), 200, nil)
	for _, tc := range []struct {
		name, status string
		enabled      bool
		code         contract.Code
	}{
		{"disabled", "refused", false, contract.CodeDisabled},
		{"closed-policy", "uncertain", true, contract.CodeCouldNotCheck},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			f.h.app.Logger = serverLogger(&logs, f.h.clock)
			f.h.app.Logger.SetOperations(logOperations(f.h.app.Ops))
			f.h.app.Hosted = &HostedAdmission{Acquire: func() (HostedFeature, string, func() error, error) {
				feature := hostedTestFeature
				feature.Enabled = tc.enabled
				return feature, "ok", func() error { return nil }, nil
			}}
			body := hostedStartBody("example-seat", "new")
			admitted := tc.name == "closed-policy" && hostedCloseoutTestBuild
			if admitted {
				body["launch_proof_sha256"] = wiringHash("")
				tc.code, tc.status = contract.CodeOK, contract.Status(contract.CodeOK)
			}
			w := f.post("seat/start", wiringOperator, "log-"+tc.name, body)
			if admitted {
				assertHostedStarted(t, f, w, "example-seat")
			} else {
				hostedCode(t, w, tc.code)
			}
			var line struct{ Operation, Status, Code string }
			if err := json.Unmarshal(logs.Bytes(), &line); err != nil || line.Operation != "seat.start" || line.Status != tc.status || line.Code != string(tc.code) {
				t.Fatalf("expected exactly one seat.start request log with status %s: %s", tc.status, logs.Bytes())
			}
			checkControllerSchema(t, "local.log-line:1", logs.Bytes())
			for _, private := range []string{hostedTestFeature.Program, hostedTestFeature.Home, wiringOperator, wiringHash(hostedTestProof)} {
				if bytes.Contains(logs.Bytes(), []byte(private)) || bytes.Contains(w.Body.Bytes(), []byte(private)) {
					t.Fatal("hosted refusal leaked a private value")
				}
			}
		})
	}
}

// Risk: a request refused with one of the admin settings codes is logged as
// "unregistered", or its counter has no name in the status contract, so an
// operator cannot tell these refusals apart.
func TestAdminSettingsRefusalsAreLogged(t *testing.T) {
	pkg, findings := load.Load("../../docs/design/slice-5-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	counters, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:op.controller.status.response:1#/$defs/counter_name")
	if err != nil || counters.Enum == nil {
		t.Fatalf("controller.status counter_name has no enum: %v", err)
	}
	var logs bytes.Buffer
	logger := serverLogger(&logs, platform.SystemClock{})
	logger.SetOperations([]string{"commitment.create"})
	for _, code := range []contract.Code{contract.CodeAdminSettingInExport, contract.CodeRoleOwnerAmbiguous} {
		logs.Reset()
		logger.Log("info", "api", "request", platform.Fields{Operation: "commitment.create", Status: "refused", Code: string(code)})
		var line struct{ Code contract.Code }
		if err := json.Unmarshal(logs.Bytes(), &line); err != nil || line.Code != code {
			t.Errorf("logged code = %q, want %s (%v)", line.Code, code, err)
		}
		checkControllerSchema(t, "local.log-line:1", logs.Bytes())
		if !slices.Contains(counters.Enum.Values, any("codes."+string(code))) {
			t.Errorf("controller.status counter_name enum is missing codes.%s", code)
		}
	}
}
