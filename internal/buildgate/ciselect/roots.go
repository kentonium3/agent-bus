package main

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"slices"
	"strconv"
	"strings"
)

const (
	rootsFile = "internal/buildgate/ciroots.json"
	seatsFile = "internal/contracttest/run/seat_entry.go"
	seatCheck = "seat_entry_check"
)

type reader struct {
	family, under, suffix, exceptSuffix string
	exceptDirs                          []string
}

// owners maps changed files to the families that test or read them.
type owners struct {
	tests   []testRoot
	readers []reader
}

type testRoot struct {
	family, dir string
	descendants bool
}

func (o owners) testersOf(dir string) []string {
	var out []string
	for _, item := range o.tests {
		if dir == item.dir || item.descendants && within(item.dir, dir) {
			out = append(out, item.family)
		}
	}
	return out
}

func (o owners) readersOf(name string) []string {
	var out []string
	for _, item := range o.readers {
		// An empty exceptSuffix excludes nothing.
		excluded := item.exceptSuffix != "" && strings.HasSuffix(name, item.exceptSuffix) || withinAny(item.exceptDirs, name)
		if within(item.under, name) && strings.HasSuffix(name, item.suffix) && !excluded {
			out = append(out, item.family)
		}
	}
	return out
}

func loadOwners(r repository, tested *snapshot) (owners, error) {
	var out owners
	data, err := r.file(tested, rootsFile)
	if err != nil {
		return out, err
	}
	if out, err = parseRoots(data, tested); err != nil {
		return out, fmt.Errorf("%s: %w", rootsFile, err)
	}
	seats, err := seatRoots(r, tested)
	if err != nil {
		return out, err
	}
	out.tests = append(out.tests, seats...)
	return out, nil
}

func (r repository) file(tested *snapshot, name string) ([]byte, error) {
	file, ok := tested.files[name]
	if !ok || file.mode != regularFile {
		return nil, fmt.Errorf("%s is missing or not a regular file", name)
	}
	data, err := r.contents([]object{file})
	return data[file.id], err
}

func parseRoots(data []byte, tested *snapshot) (owners, error) {
	// Pointers tell an absent member from an empty one.
	var table struct {
		Roots *[]struct {
			Family *string   `json:"family"`
			Kind   *string   `json:"kind"`
			Path   *string   `json:"path"`
			Tags   *[]string `json:"tags"`
			OS     *[]string `json:"os"`
			Tree   *string   `json:"tree"`
		} `json:"roots"`
		Readers *[]struct {
			Family       *string   `json:"family"`
			Under        *string   `json:"under"`
			Suffix       *string   `json:"suffix"`
			ExceptSuffix *string   `json:"exceptSuffix"`
			ExceptDirs   *[]string `json:"exceptDirs"`
		} `json:"readers"`
	}
	var out owners
	if err := jsonv2.Unmarshal(data, &table, jsonv2.RejectUnknownMembers(true)); err != nil {
		return out, errors.New("the table does not have the reviewed shape")
	}
	if table.Roots == nil || table.Readers == nil {
		return out, errors.New("the table needs roots and readers")
	}
	declared := map[string]bool{}
	for i, item := range *table.Roots {
		if item.Family == nil || item.Kind == nil || item.Path == nil || item.Tags == nil || item.OS == nil || item.Tree == nil {
			return out, fmt.Errorf("root %d is incomplete", i)
		}
		dir, descendants, ok := parsePattern(*item.Path)
		if !ok || !slices.Contains(families, *item.Family) || !slices.Contains([]string{"program", "test"}, *item.Kind) ||
			!slices.Contains([]string{"current", "format2", "format3", "format4", "pre6b"}, *item.Tree) ||
			len(*item.OS) == 0 || slices.ContainsFunc(*item.OS, func(name string) bool {
			return !slices.Contains([]string{"darwin", "linux", "windows"}, name)
		}) {
			return out, fmt.Errorf("root %d has an unknown shape", i)
		}
		declared[*item.Family] = true
		if *item.Kind != "test" || *item.Tree != "current" {
			continue
		}
		added := testRoot{*item.Family, dir, descendants}
		if !added.exists(tested) {
			return out, fmt.Errorf("root %d has no package at %q", i, *item.Path)
		}
		out.tests = append(out.tests, added)
	}
	for _, family := range families {
		if !declared[family] {
			return out, fmt.Errorf("family %s has no root", family)
		}
	}
	for i, item := range *table.Readers {
		if item.Family == nil || item.Under == nil || item.Suffix == nil || item.ExceptSuffix == nil || item.ExceptDirs == nil {
			return out, fmt.Errorf("reader %d is incomplete", i)
		}
		added := reader{*item.Family, *item.Under, *item.Suffix, *item.ExceptSuffix, *item.ExceptDirs}
		if !slices.Contains(families, added.family) || !fs.ValidPath(added.under) ||
			slices.ContainsFunc(added.exceptDirs, func(dir string) bool { return !fs.ValidPath(dir) }) {
			return out, fmt.Errorf("reader %d has an unknown shape", i)
		}
		if !tested.hasDirectory(added.under) {
			return out, fmt.Errorf("reader %d has no directory %q", i, added.under)
		}
		out.readers = append(out.readers, added)
	}
	return out, nil
}

// parsePattern accepts a module-relative directory, optionally with "/...".
func parsePattern(pattern string) (dir string, descendants, ok bool) {
	dir = strings.TrimPrefix(pattern, "./")
	if dir == "..." {
		return ".", true, true
	}
	dir, descendants = strings.CutSuffix(dir, "/...")
	return dir, descendants, fs.ValidPath(dir) && !strings.Contains(dir, "...")
}

func (t testRoot) exists(tested *snapshot) bool {
	if !t.descendants {
		return tested.packages[t.dir]
	}
	for dir := range tested.packages {
		if within(t.dir, dir) {
			return true
		}
	}
	return false
}

func (s *snapshot) hasDirectory(dir string) bool {
	for name := range s.files {
		if name != dir && within(dir, name) {
			return true
		}
	}
	return false
}

type step struct {
	Harness *struct{ Action string }
}

func invokesSeatCheck(steps []step) bool {
	return slices.ContainsFunc(steps, func(s step) bool { return s.Harness != nil && s.Harness.Action == seatCheck })
}

// seatRoots joins the active frozen vectors that run a seat driver to the package
// whose tests that driver runs.
func seatRoots(r repository, tested *snapshot) ([]testRoot, error) {
	source, err := r.file(tested, seatsFile)
	if err != nil {
		return nil, err
	}
	drivers, err := seatDriverPackages(source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", seatsFile, err)
	}
	var files []object
	for name, file := range tested.files {
		if _, _, ok := contractVectors(name); ok {
			files = append(files, file)
		}
	}
	data, err := r.contents(files)
	if err != nil {
		return nil, err
	}
	var out []testRoot
	found := map[string]bool{}
	for _, file := range files {
		family, fixture, _ := contractVectors(file.path)
		if file.mode != regularFile || !slices.Contains(families, family) {
			return nil, fmt.Errorf("%q is not a regular file of a known family", file.path)
		}
		// Decode as leniently as the contract runner does, so both see the same vectors.
		var document struct {
			Steps   []step
			Vectors *[]struct {
				ID    string
				CI    *bool
				Steps []step
			}
		}
		if err := json.Unmarshal(data[file.id], &document); err != nil {
			return nil, fmt.Errorf("cannot read %q", file.path)
		}
		if fixture {
			if invokesSeatCheck(document.Steps) {
				return nil, fmt.Errorf("%q runs a seat check from a fixture", file.path)
			}
			continue
		}
		if document.Vectors == nil {
			return nil, fmt.Errorf("%q has no vectors", file.path)
		}
		found[family] = true
		for _, vector := range *document.Vectors {
			if vector.CI != nil && !*vector.CI || !invokesSeatCheck(vector.Steps) {
				continue
			}
			pkg, ok := drivers[vector.ID]
			if !ok || !tested.packages[pkg] {
				return nil, fmt.Errorf("active seat vector %q has no driver package (%q)", vector.ID, pkg)
			}
			out = append(out, testRoot{family: family, dir: pkg})
		}
	}
	for _, family := range families {
		if strings.HasPrefix(family, "slice") && !found[family] {
			return nil, fmt.Errorf("family %s has no contract vectors", family)
		}
	}
	return out, nil
}

// contractVectors maps docs/design/slice-N-contracts/vectors/**.json to sliceN.
func contractVectors(name string) (family string, fixture, ok bool) {
	parts := strings.Split(name, "/")
	if len(parts) < 5 || parts[0] != "docs" || parts[1] != "design" || parts[3] != "vectors" || path.Ext(name) != ".json" {
		return "", false, false
	}
	slice, ok := strings.CutSuffix(parts[2], "-contracts")
	return strings.Replace(slice, "slice-", "slice", 1), parts[4] == "fixtures" && len(parts) > 5, ok
}

// seatDriverPackages reads the literal seatEntryDrivers map. It rejects any other
// form, because the package names must be known without running the code.
func seatDriverPackages(source []byte) (map[string]string, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), "", source, parser.SkipObjectResolution)
	if err != nil {
		return nil, errors.New("cannot parse the seat drivers")
	}
	const name = "seatEntryDrivers"
	unsupported := errors.New("unsupported " + name + " declaration")
	var literal *ast.CompositeLit
	uses, reads := 0, 0
	ast.Inspect(parsed, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.Ident:
			if node.Name == name {
				uses++
			}
		case *ast.AssignStmt:
			// "driver, ok := seatEntryDrivers[id]" is the only permitted use.
			if len(node.Rhs) == 1 && node.Tok == token.DEFINE {
				if index, ok := node.Rhs[0].(*ast.IndexExpr); ok && isIdent(index.X, name) {
					reads++
				}
			}
		}
		return true
	})
	for _, declaration := range parsed.Decls {
		general, ok := declaration.(*ast.GenDecl)
		if !ok || general.Tok != token.VAR {
			continue
		}
		for _, spec := range general.Specs {
			value := spec.(*ast.ValueSpec)
			if len(value.Names) == 1 && value.Names[0].Name == name && len(value.Values) == 1 {
				literal, _ = value.Values[0].(*ast.CompositeLit)
			}
		}
	}
	if literal == nil || uses != reads+1 || !isDriverMap(literal.Type) {
		return nil, unsupported
	}
	out := map[string]string{}
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return nil, unsupported
		}
		id, idOK := stringLiteral(pair.Key)
		driver, ok := pair.Value.(*ast.CompositeLit)
		if !idOK || !ok || driver.Type != nil || len(driver.Elts) != 2 {
			return nil, unsupported
		}
		pkg, pkgOK := stringLiteral(driver.Elts[0])
		_, testOK := stringLiteral(driver.Elts[1])
		if _, duplicate := out[id]; duplicate || !pkgOK || !testOK {
			return nil, unsupported
		}
		out[id] = pkg
	}
	return out, nil
}

func isIdent(expression ast.Expr, name string) bool {
	ident, ok := expression.(*ast.Ident)
	return ok && ident.Name == name
}

// isDriverMap matches map[string]struct{ pkg, test string }.
func isDriverMap(expression ast.Expr) bool {
	mapping, ok := expression.(*ast.MapType)
	if !ok || !isIdent(mapping.Key, "string") {
		return false
	}
	value, ok := mapping.Value.(*ast.StructType)
	if !ok {
		return false
	}
	var names []string
	for _, field := range value.Fields.List {
		if !isIdent(field.Type, "string") {
			return false
		}
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
	}
	return slices.Equal(names, []string{"pkg", "test"})
}

func stringLiteral(expression ast.Expr) (string, bool) {
	literal, ok := expression.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(literal.Value)
	return value, err == nil
}
