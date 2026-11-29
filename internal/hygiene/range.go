package hygiene

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
)

// ScanRange checks commit messages and added patch lines, using the worktree's
// allowlist for patch paths. Line numbers refer to message or postimage lines.
func ScanRange(revisions string, options Options) (Result, error) {
	result := Result{Hits: []Hit{}}
	base, head, ok := strings.Cut(revisions, "..")
	if !ok || base == "" || head == "" || strings.HasPrefix(base, "-") ||
		strings.HasSuffix(base, ".") || strings.HasPrefix(head, ".") || strings.Contains(head, "..") {
		return result, errors.New("expected a commit range of the form base..head")
	}
	patterns, err := loadPatterns(options.PatternsFile)
	if err != nil {
		return result, err
	}
	rootOutput, err := gitOutput("", nil, "rev-parse", "--show-toplevel")
	if err != nil {
		return result, errors.New("could not locate Git worktree")
	}
	root := strings.TrimRight(string(rootOutput), "\r\n")
	allowances, err := loadAllowlist(filepath.Join(root, ".hygiene-allow"))
	if err != nil {
		return result, err
	}

	// NUL separators keep messages distinct from patch headers, even when
	// a message contains text that looks like a diff or a commit header.
	output, err := gitOutput(root, nil, "--no-pager", "log", "-p", "-U0", "--inter-hunk-context=0",
		"--format=%x00%x00%h%x00%B%x00", "--abbrev=7", "--no-show-signature", "--no-notes", "--no-color",
		"--no-ext-diff", "--no-textconv", "--no-prefix", "--find-renames",
		"--diff-merges=first-parent", "--ignore-submodules=none", "--submodule=short",
		"--output-indicator-new=+", "--output-indicator-old=-", "--output-indicator-context= ",
		revisions, "--")
	if err != nil {
		return result, errors.New("could not read Git commit range")
	}
	if len(output) == 0 {
		return result, nil
	}
	records, ok := strings.CutPrefix(string(output), "\x00\x00")
	if !ok {
		return result, errors.New("could not parse Git commit range")
	}
	for record := range strings.SplitSeq(records, "\n\x00\x00") {
		commit, rest, hasCommit := strings.Cut(record, "\x00")
		message, patch, hasMessage := strings.Cut(rest, "\x00")
		if !hasCommit || !hasMessage || len(commit) < 7 || strings.Trim(commit, "0123456789abcdef") != "" {
			return result, errors.New("could not parse Git commit record")
		}
		for line, content := range strings.Split(message, "\n") {
			result.addHits("message", commit, line+1, "", nil, detectors(strings.TrimSuffix(content, "\r"), patterns, nil))
		}
		if err := scanPatch(&result, commit, patch, patterns, allowances); err != nil {
			return result, err
		}
	}
	return result, nil
}

func scanPatch(result *Result, commit, patch string, patterns []pattern, allowances []allowance) error {
	var path, label string
	line := 0
	var goCalls map[int][]int
	goCallsLoaded := false
	for entry := range strings.SplitSeq(patch, "\n") {
		switch {
		case strings.HasPrefix(entry, "diff --git "):
			path, label, line = "", "", 0
			goCalls, goCallsLoaded = nil, false
		case line == 0 && strings.HasPrefix(entry, "+++ "):
			path = strings.TrimSuffix(entry[4:], "\t")
			if strings.HasPrefix(path, "\"") {
				var err error
				path, err = strconv.Unquote(path)
				if err != nil {
					return errors.New("could not parse Git patch path")
				}
			}
			if path == "/dev/null" {
				path = ""
				continue
			}
			label, _ = redactLabel(path, patterns)
			result.Files++
		case strings.HasPrefix(entry, "@@ ") && path != "":
			fields := strings.Fields(entry)
			if len(fields) < 4 {
				return errors.New("could not parse Git patch hunk")
			}
			start, _, _ := strings.Cut(strings.TrimPrefix(fields[2], "+"), ",")
			var err error
			line, err = strconv.Atoi(start)
			if err != nil {
				return errors.New("could not parse Git patch line number")
			}
		case line > 0 && strings.HasPrefix(entry, "+"):
			content := strings.TrimSuffix(entry[1:], "\r")
			if !goCallsLoaded && filepath.Ext(path) == ".go" &&
				(strings.Contains(content, ".Token(") || strings.Contains(content, ".token(")) {
				var err error
				goCalls, err = patchGoTokenCalls(commit, path)
				if err != nil {
					return err
				}
				goCallsLoaded = true
			}
			result.addHits(label, commit, line, path, allowances, detectors(content, patterns, goCalls[line]))
			line++
		}
	}
	return nil
}

func patchGoTokenCalls(commit, path string) (map[int][]int, error) {
	// A zero-context patch can start inside a raw string or block comment.
	// Read the committed source to recover its lexical context.
	entry, err := gitOutput("", nil, "--literal-pathspecs", "ls-tree", "--full-tree", "-z", commit, "--", path)
	if err != nil {
		return nil, errors.New("could not look up Go patch source")
	}
	metadata, _, _ := strings.Cut(string(entry), "\t")
	fields := strings.Fields(metadata)
	if len(fields) != 3 || fields[0] != "100644" && fields[0] != "100755" {
		return nil, nil
	}
	source, err := gitOutput("", nil, "cat-file", "blob", fields[2])
	if err != nil {
		return nil, errors.New("could not read Go patch source")
	}
	return goTokenCalls(source), nil
}
