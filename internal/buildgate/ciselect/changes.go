package main

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path"
	"strconv"
	"strings"
)

const regularFile = "100644"

// repository reads committed objects only, so an altered working tree cannot
// change a decision.
type repository struct{ dir string }

func (r repository) git(stdin string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"--no-replace-objects"}, args...)...)
	var stderr bytes.Buffer
	cmd.Dir, cmd.Stdin, cmd.Stderr = r.dir, strings.NewReader(stdin), &stderr
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %q", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(output), nil
}

// object is one side of a change or one tree entry. An absent side has no path.
type object struct{ path, mode, id string }

type change struct {
	status   string
	old, new object
}

func (c change) sides() []object {
	var sides []object
	for _, side := range []object{c.old, c.new} {
		if side.path != "" {
			sides = append(sides, side)
		}
	}
	return sides
}

type comparison struct {
	old, new *snapshot
	changes  []change
}

// sides returns the old or the new side of every change that has one.
func (c comparison) sides(after bool) []object {
	var sides []object
	for _, item := range c.changes {
		side := item.old
		if after {
			side = item.new
		}
		if side.path != "" {
			sides = append(sides, side)
		}
	}
	return sides
}

// compare returns the pull request's own changes and the changes that its tested
// merge makes to the event's base commit.
func (r repository) compare(base, head, merge string) ([]comparison, error) {
	commit, err := r.git("", "cat-file", "commit", merge)
	if err != nil {
		return nil, err
	}
	header, _, _ := strings.Cut(commit, "\n\n")
	var parents []string
	for line := range strings.Lines(header) {
		if parent, ok := strings.CutPrefix(line, "parent "); ok {
			parents = append(parents, strings.TrimSpace(parent))
		}
	}
	if len(parents) != 2 || parents[0] != base || parents[1] != head {
		return nil, errors.New("the merge's parents are not the base and the head, in that order")
	}
	shallow, err := r.git("", "rev-parse", "--is-shallow-repository")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(shallow) != "false" {
		return nil, errors.New("the history is shallow")
	}
	output, err := r.git("", "merge-base", "--all", base, head)
	if err != nil {
		return nil, fmt.Errorf("the base and the head have no merge base: %w", err)
	}
	ancestors := strings.Fields(output)
	if len(ancestors) != 1 || !shaPattern.MatchString(ancestors[0]) {
		return nil, errors.New("the base and the head have no unique merge base")
	}
	var out []comparison
	for _, pair := range [][2]string{{ancestors[0], head}, {base, merge}} {
		var c comparison
		if c.changes, err = r.diff(pair[0], pair[1]); err != nil {
			return nil, err
		}
		if c.old, err = r.snapshot(pair[0]); err != nil {
			return nil, err
		}
		if c.new, err = r.snapshot(pair[1]); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func (r repository) diff(from, to string) ([]change, error) {
	// Every option that a user's configuration could change is set here.
	output, err := r.git("", "diff-tree", "-r", "-z", "--raw", "--no-abbrev", "-M50%", "-C50%", "--find-copies-harder", "-l0", "--no-relative",
		"--no-ext-diff", "--no-textconv", "--ignore-submodules=none", from, to)
	if err != nil {
		return nil, err
	}
	if output == "" {
		return nil, errors.New("a comparison is empty")
	}
	malformed := errors.New("git diff-tree returned an unknown record")
	fields := strings.Split(output, "\x00")
	if fields[len(fields)-1] != "" {
		return nil, malformed
	}
	fields = fields[:len(fields)-1]
	var changes []change
	for len(fields) > 0 {
		record, ok := strings.CutPrefix(fields[0], ":")
		meta := strings.Split(record, " ")
		if !ok || len(meta) != 5 || len(fields) < 2 || fields[1] == "" {
			return nil, malformed
		}
		c := change{status: meta[4]}
		before, after := object{fields[1], meta[0], meta[2]}, object{fields[1], meta[1], meta[3]}
		fields = fields[2:]
		switch {
		case c.status == "M":
			c.old, c.new = before, after
		case c.status == "A":
			c.new = after
		case c.status == "D":
			c.old = before
		case strings.HasPrefix(c.status, "R"):
			if len(fields) == 0 || fields[0] == "" {
				return nil, malformed
			}
			after.path, fields = fields[0], fields[1:]
			c.old, c.new = before, after
		default:
			return nil, fmt.Errorf("%q has unsupported status %q", before.path, c.status)
		}
		changes = append(changes, c)
	}
	return changes, nil
}

// snapshot lists one commit's files and the directories that hold a Go package of
// the root module. spellings maps each file and directory in lower case to its
// name, or to "" if two names differ only in case.
type snapshot struct {
	files     map[string]object
	packages  map[string]bool
	spellings map[string]string
}

func (r repository) snapshot(commit string) (*snapshot, error) {
	output, err := r.git("", "ls-tree", "-r", "-z", "--full-tree", commit)
	if err != nil {
		return nil, err
	}
	out := &snapshot{map[string]object{}, map[string]bool{}, map[string]string{}}
	var modules []string
	for entry := range strings.SplitSeq(strings.TrimSuffix(output, "\x00"), "\x00") {
		info, name, ok := strings.Cut(entry, "\t")
		meta := strings.Split(info, " ")
		if !ok || len(meta) != 3 {
			return nil, errors.New("git ls-tree returned an unknown record")
		}
		out.files[name] = object{name, meta[0], meta[2]}
		for dir := name; dir != "."; dir = path.Dir(dir) {
			folded, spelling := strings.ToLower(dir), dir
			if known, ok := out.spellings[folded]; ok && known != dir {
				spelling = ""
			}
			out.spellings[folded] = spelling
		}
		if path.Base(name) == "go.mod" && path.Dir(name) != "." {
			modules = append(modules, path.Dir(name))
		}
	}
	for name, file := range out.files {
		if file.mode == regularFile && strings.HasSuffix(name, ".go") && !ignoredByGo(name) && !withinAny(modules, name) {
			out.packages[path.Dir(name)] = true
		}
	}
	return out, nil
}

// ignoredByGo reports whether "./..." skips the file.
func ignoredByGo(name string) bool {
	for part := range strings.SplitSeq(name, "/") {
		if strings.HasPrefix(part, "_") || strings.HasPrefix(part, ".") || part == "testdata" || part == "vendor" {
			return true
		}
	}
	return false
}

// within matches whole path components.
func within(dir, name string) bool {
	return dir == "." || name == dir || strings.HasPrefix(name, dir+"/")
}

func withinAny(dirs []string, name string) bool {
	for _, dir := range dirs {
		if within(dir, name) {
			return true
		}
	}
	return false
}

// contents returns the blobs by object ID.
func (r repository) contents(objects []object) (map[string][]byte, error) {
	out := map[string][]byte{}
	var ids []string
	for _, item := range objects {
		if _, seen := out[item.id]; !seen {
			out[item.id] = nil
			ids = append(ids, item.id)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	output, err := r.git(strings.Join(ids, "\n")+"\n", "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		header, rest, _ := strings.Cut(output, "\n")
		text, ok := strings.CutPrefix(header, id+" blob ")
		size, err := strconv.Atoi(text)
		if !ok || err != nil || size < 0 || len(rest) <= size || rest[size] != '\n' {
			return nil, fmt.Errorf("cannot read blob %s", id)
		}
		out[id] = []byte(rest[:size])
		output = rest[size+1:]
	}
	return out, nil
}
