package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/build"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"io"
	"path"
	"regexp"
	"slices"
	"strings"
)

var (
	portableName = regexp.MustCompile(`^[A-Za-z0-9._-]*[A-Za-z0-9_-]$`)
	deviceName   = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\.|$)`)
)

// maxPath leaves room for the runner's checkout directory below the 260 characters of Windows.
const maxPath = 200

// checkPortable accepts a new path only if every system can check it out beside the other files.
// A pull request that omits the Windows and macOS rows never tries.
func (s *snapshot) checkPortable(name string) error {
	refused := func(why string) error { return fmt.Errorf("%q cannot be stored on every system: %s", name, why) }
	if len(name) > maxPath {
		return refused("the path is too long")
	}
	for part := range strings.SplitSeq(name, "/") {
		if !portableName.MatchString(part) || deviceName.MatchString(part) {
			return refused("a name is not portable")
		}
	}
	for dir := name; dir != "."; dir = path.Dir(dir) {
		if s.spellings[strings.ToLower(dir)] != dir {
			return refused("another name differs only in case")
		}
	}
	return nil
}

// testBuilds are the systems of the three test rows.
var testBuilds = [][2]string{{"linux", "amd64"}, {"darwin", "arm64"}, {"windows", "amd64"}}

// checkTestHeaders accepts a changed test file only if every build treats its header alike.
// A build reads the headers of all test files that its tags and system admit, and the omitted
// families build with tags that no test row uses.
func checkTestHeaders(r repository, comparisons []comparison, changed map[string]class) error {
	for _, c := range comparisons {
		for tree, sides := range map[*snapshot][]object{c.old: c.sides(false), c.new: c.sides(true)} {
			tests := slices.DeleteFunc(sides, func(side object) bool { return changed[side.path] != goTest })
			var files []object
			for name, file := range tree.files {
				if strings.HasSuffix(name, ".go") && !ignoredByGo(name) && file.mode == regularFile &&
					slices.ContainsFunc(tests, func(test object) bool { return path.Dir(test.path) == path.Dir(name) }) {
					files = append(files, file)
				}
			}
			data, err := r.contents(files)
			if err != nil {
				return err
			}
			packages := map[string]string{} // by directory
			for _, file := range files {
				name, err := packageName(file.path, data[file.id])
				if err != nil {
					return err
				}
				dir := path.Dir(file.path)
				if known, ok := packages[dir]; ok && known != name {
					return fmt.Errorf("%q holds more than one package: %s and %s", dir, known, name)
				}
				packages[dir] = name
			}
			for _, test := range tests {
				if err := checkUnconstrained(test.path, data[test.id]); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// packageName returns the name that all Go files of a directory must share.
func packageName(name string, source []byte) (string, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), "", source, parser.PackageClauseOnly)
	if err != nil {
		return "", fmt.Errorf("cannot parse %q", name)
	}
	if strings.HasSuffix(name, "_test.go") {
		return strings.TrimSuffix(parsed.Name.Name, "_test"), nil
	}
	return parsed.Name.Name, nil
}

func checkUnconstrained(name string, source []byte) error {
	parsed, err := parser.ParseFile(token.NewFileSet(), "", source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return fmt.Errorf("cannot parse %q", name)
	}
	for _, group := range parsed.Comments {
		for _, comment := range group.List {
			if constraint.IsGoBuild(comment.Text) || constraint.IsPlusBuild(comment.Text) {
				return fmt.Errorf("%q has a build constraint", name)
			}
		}
	}
	for _, target := range testBuilds {
		context := build.Default
		context.GOOS, context.GOARCH, context.CgoEnabled = target[0], target[1], true
		context.OpenFile = func(string) (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(source)), nil }
		matched, err := context.MatchFile(path.Dir(name), path.Base(name))
		if err != nil {
			return fmt.Errorf("cannot read the header of %q", name)
		}
		if !matched {
			return errors.New(name + " is built on some systems only")
		}
	}
	return nil
}
