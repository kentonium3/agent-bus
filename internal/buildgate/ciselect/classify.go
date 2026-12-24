package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
)

type class int

const (
	prose class = iota + 1
	goTest
)

// selectFamilies returns nil for a full run. It fails only when the checkout has no
// readable HEAD, because then no commit is known to be the tested one.
func selectFamilies(dir, base, head, merge string) (map[string]bool, string, error) {
	r := repository{dir}
	checkout, err := r.git("", "rev-parse", "--verify", "HEAD")
	if err != nil {
		return nil, "", err
	}
	if checkout = strings.TrimSpace(checkout); checkout != merge {
		return nil, fmt.Sprintf("full: HEAD is %q, not the tested merge", checkout), nil
	}
	selected, reason, err := reduce(r, base, head, merge)
	if err != nil {
		return nil, "full: " + err.Error(), nil
	}
	return selected, reason, nil
}

// reduce grants a smaller selection only when every rule holds. Any error is a
// reason to run everything.
func reduce(r repository, base, head, merge string) (map[string]bool, string, error) {
	comparisons, err := r.compare(base, head, merge)
	if err != nil {
		return nil, "", err
	}
	changed := map[string]class{}
	var sides []object
	for _, c := range comparisons {
		for _, item := range c.changes {
			kind, err := classify(item, c.old, c.new)
			if err != nil {
				return nil, "", err
			}
			if item.new.path != "" && item.status != "M" {
				if err := c.new.checkPortable(item.new.path); err != nil {
					return nil, "", err
				}
			}
			for _, side := range item.sides() {
				changed[side.path] = kind
				sides = append(sides, side)
			}
		}
	}
	data, err := r.contents(sides)
	if err != nil {
		return nil, "", err
	}
	for _, side := range sides {
		if err := checkContent(side.path, data[side.id]); err != nil {
			return nil, "", err
		}
	}
	if err := checkTestHeaders(r, comparisons, changed); err != nil {
		return nil, "", err
	}
	tested := comparisons[1].new
	if err := checkEmbedded(r, tested, changed); err != nil {
		return nil, "", err
	}
	owners, err := loadOwners(r, tested)
	if err != nil {
		return nil, "", err
	}

	selected := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(changed)) {
		readers := owners.readersOf(name)
		if changed[name] == prose {
			// Prose omits every family that could read it natively.
			if len(readers) != 0 {
				return nil, "", fmt.Errorf("prose %q has a source reader in %s", name, readers[0])
			}
			continue
		}
		selected["test"] = true
		for _, family := range append(readers, owners.testersOf(path.Dir(name))...) {
			selected[family] = true
		}
	}
	if len(selected) == 0 {
		return selected, fmt.Sprintf("prose only: %d paths", len(changed)), nil
	}
	return selected, fmt.Sprintf("ordinary tests and prose: %d paths select %s", len(changed),
		strings.Join(slices.Sorted(maps.Keys(selected)), ", ")), nil
}

func classify(c change, before, after *snapshot) (class, error) {
	var kind class
	var owner string
	for i, side := range c.sides() {
		sideKind, sideOwner, err := classifyPath(side.path)
		if err != nil {
			return 0, err
		}
		if side.mode != regularFile {
			return 0, fmt.Errorf("%q has mode %s", side.path, side.mode)
		}
		if i > 0 && (sideKind != kind || sideOwner != owner) {
			return 0, fmt.Errorf("%q moves to another class or owner as %q", c.old.path, side.path)
		}
		kind, owner = sideKind, sideOwner
	}
	if kind == prose && c.new.path == "" {
		return 0, fmt.Errorf("prose %q is deleted", c.old.path)
	}
	if kind == goTest && (!before.packages[owner] || !after.packages[owner]) {
		return 0, fmt.Errorf("%q has no Go package on both sides of the change", c.sides()[0].path)
	}
	return kind, nil
}

// classifyPath returns the class and the owner within which a file may be renamed.
func classifyPath(name string) (class, string, error) {
	if !fs.ValidPath(name) || strings.Contains(name, `\`) {
		return 0, "", fmt.Errorf("%q is not a portable path", name)
	}
	if fullInput(name) {
		return 0, "", fmt.Errorf("%q is a frozen, fixture, installed skill or build input", name)
	}
	parts := strings.Split(name, "/")
	switch {
	case name == "README.md" || name == "AGENTS.md":
		return prose, ".", nil
	case parts[0] == "kitty-specs":
		// A mission holds records only, so its other files never count as tests.
		if slices.ContainsFunc([]string{".md", ".json", ".jsonl", ".yaml", ".yml", ".txt", ".gitkeep"},
			func(suffix string) bool { return strings.HasSuffix(name, suffix) }) {
			return prose, path.Join(parts[:min(2, len(parts)-1)]...), nil
		}
	case parts[0] == "docs" && strings.HasSuffix(name, ".md"):
		return prose, "docs", nil
	case strings.HasSuffix(name, "_test.go") && !ignoredByGo(name):
		return goTest, path.Dir(name), nil
	}
	return 0, "", fmt.Errorf("%q is neither ordinary prose nor an ordinary Go test", name)
}

// fullInput ignores case because two of the three platforms do.
func fullInput(name string) bool {
	parts := strings.Split(strings.ToLower(name), "/")
	return len(parts) > 3 && parts[0] == "docs" && parts[1] == "design" && strings.HasSuffix(parts[2], "-contracts") ||
		slices.Contains(parts, "testdata") || slices.Contains(parts, "fixtures") ||
		within("internal/install/skills", strings.ToLower(name)) || parts[0] == "scripts"
}

func checkContent(name string, data []byte) error {
	if bytes.HasPrefix(data, []byte("#!")) {
		return fmt.Errorf("%q starts with a shebang", name)
	}
	if !strings.HasSuffix(name, ".go") {
		return nil
	}
	patterns, err := embedPatterns(name, data)
	if err == nil && len(patterns) != 0 {
		err = fmt.Errorf("%q has an embed directive", name)
	}
	return err
}

// checkEmbedded needs only the tested tree: a directive that exists elsewhere but
// not there is itself a change.
func checkEmbedded(r repository, tested *snapshot, changed map[string]class) error {
	var sources []object
	for name, file := range tested.files {
		if strings.HasSuffix(name, ".go") && file.mode != "160000" {
			sources = append(sources, file)
		}
	}
	data, err := r.contents(sources)
	if err != nil {
		return err
	}
	for _, source := range sources {
		patterns, err := embedPatterns(source.path, data[source.id])
		if err != nil {
			return err
		}
		for _, pattern := range patterns {
			for name := range changed {
				embedded, err := embeds(path.Dir(source.path), pattern, name)
				if err != nil {
					return fmt.Errorf("%q has the embed pattern %q: %w", source.path, pattern, err)
				}
				if embedded {
					return fmt.Errorf("%q is embedded by %q", name, source.path)
				}
			}
		}
	}
	return nil
}

func embedPatterns(name string, source []byte) ([]string, error) {
	const directive = "//go:embed"
	if !bytes.Contains(source, []byte(directive)) {
		return nil, nil
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), "", source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("cannot parse %q, which mentions go:embed", name)
	}
	var patterns []string
	for _, group := range parsed.Comments {
		for _, comment := range group.List {
			text, ok := strings.CutPrefix(comment.Text, directive)
			if !ok || text != "" && !strings.HasPrefix(text, " ") && !strings.HasPrefix(text, "\t") {
				continue
			}
			found, err := splitPatterns(text)
			if err != nil {
				return nil, fmt.Errorf("%q has an unreadable embed directive", name)
			}
			patterns = append(patterns, found...)
		}
	}
	return patterns, nil
}

func splitPatterns(text string) ([]string, error) {
	var patterns []string
	for text = strings.TrimSpace(text); text != ""; text = strings.TrimSpace(text) {
		pattern := text
		if quoted, err := strconv.QuotedPrefix(text); err == nil {
			pattern, text = quoted, text[len(quoted):]
			if pattern, err = strconv.Unquote(quoted); err != nil {
				return nil, err
			}
		} else {
			if i := strings.IndexAny(text, " \t"); i >= 0 {
				pattern = text[:i]
			}
			text = text[len(pattern):]
			if strings.ContainsAny(pattern, "\"`") {
				return nil, errors.New("unsupported quoting")
			}
		}
		if pattern = strings.TrimPrefix(pattern, "all:"); pattern == "" {
			return nil, errors.New("empty pattern")
		}
		patterns = append(patterns, pattern)
	}
	if len(patterns) == 0 {
		return nil, errors.New("no pattern")
	}
	return patterns, nil
}

// embeds reports whether the pattern matches the file or a directory above it.
func embeds(dir, pattern, name string) (bool, error) {
	if _, err := path.Match(pattern, ""); err != nil {
		return false, err
	}
	if !within(dir, name) {
		return false, nil
	}
	if pattern == "." {
		return true, nil
	}
	parts := strings.Split(name, "/")
	if dir != "." {
		parts = parts[strings.Count(dir, "/")+1:]
	}
	depth := strings.Count(pattern, "/") + 1
	if len(parts) < depth {
		return false, nil
	}
	return path.Match(pattern, strings.Join(parts[:depth], "/"))
}
