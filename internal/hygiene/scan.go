package hygiene

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

const allowMarker = "hygiene:" + "allow"

type Hit struct {
	Path     string `json:"path"`
	Line     int    `json:"line"`
	Detector string `json:"detector"`
	Blocking bool   `json:"blocking"`
	Commit   string `json:"commit,omitempty"`
}

type Result struct {
	Files   int   `json:"files"`
	Missing int   `json:"-"`
	Hits    []Hit `json:"hits"`
}

type pattern struct {
	name string
	re   *regexp.Regexp
}

type Options struct {
	PatternsFile string
}

func loadPatterns(path string) ([]pattern, error) {
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.New("could not read private patterns file")
	}
	if !utf8.Valid(raw) {
		return nil, errors.New("private patterns file is not valid UTF-8")
	}
	var patterns []pattern
	for index, line := range strings.Split(string(raw), "\n") {
		expression, _, _ := strings.Cut(line, "#")
		expression = strings.TrimSpace(expression)
		if expression == "" {
			continue
		}
		re, err := regexp.Compile("(?i)" + expression)
		if err != nil {
			return nil, fmt.Errorf("pattern:%d: invalid regex", index+1)
		}
		patterns = append(patterns, pattern{fmt.Sprintf("pattern:%d", index+1), re})
	}
	return patterns, nil
}

// Scan checks worktree files. With no paths it scans the repository's tracked files.
// A hit on a file's name uses line 0 and a redacted name.
func Scan(paths []string, options Options) (result Result, err error) {
	result.Hits = []Hit{}
	defer func() {
		slices.SortFunc(result.Hits, func(a, b Hit) int {
			if a.Path != b.Path {
				return strings.Compare(a.Path, b.Path)
			}
			if a.Line != b.Line {
				return a.Line - b.Line
			}
			return strings.Compare(a.Detector, b.Detector)
		})
	}()

	patterns, err := loadPatterns(options.PatternsFile)
	if err != nil {
		return result, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return result, errors.New("could not determine working directory")
	}
	gitRoot, gitErr := gitOutput(cwd, nil, "rev-parse", "--show-toplevel")
	root := filepath.Clean(strings.TrimSuffix(strings.TrimSuffix(string(gitRoot), "\n"), "\r"))
	var allowances []allowance
	if gitErr == nil {
		allowances, err = loadAllowlist(filepath.Join(root, ".hygiene-allow"))
		if err != nil {
			return result, err
		}
	}
	base := cwd
	var files []string
	if len(paths) == 0 {
		if gitErr != nil {
			return result, errors.New("could not locate Git worktree")
		}
		base = root
		tracked, err := gitOutput(base, nil, "ls-files", "-z", "--cached")
		if err != nil {
			return result, errors.New("could not list tracked files")
		}
		for _, name := range splitNUL(tracked) {
			files = append(files, filepath.Join(base, filepath.FromSlash(name)))
		}
	} else {
		files, err = collectPaths(cwd, paths, patterns)
		if err != nil {
			return result, err
		}
	}
	slices.Sort(files)
	files = slices.Compact(files)

	var attributes map[string]string
	if gitErr == nil {
		attributes, err = gitAttributes(root, files)
		if err != nil {
			return result, err
		}
	}
	for _, file := range files {
		relative := repoRelative(root, file)
		label, nameHits := fileLabel(base, file, relative, patterns)
		info, err := os.Lstat(file)
		if len(paths) == 0 && errors.Is(err, fs.ErrNotExist) {
			result.Missing++
			continue
		}
		if err != nil {
			return result, fmt.Errorf("%s: could not read file", label)
		}
		result.addHits(label, "", 0, relative, allowances, nameHits)
		attr := attributes[relative]
		if attr == "unset" || binaryExtension(file) {
			continue
		}
		raw, err := readWorktreeFile(file, info)
		if err != nil {
			return result, fmt.Errorf("%s: could not read file", label)
		}
		if raw == nil || (attr == "unspecified" || attr == "") && bytes.IndexByte(raw[:min(8000, len(raw))], 0) >= 0 {
			continue
		}
		if !utf8.Valid(raw) {
			return result, fmt.Errorf("%s: input is not valid UTF-8", label)
		}
		result.Files++
		var goCalls map[int][]int
		if filepath.Ext(file) == ".go" && info.Mode().IsRegular() {
			goCalls = goTokenCalls(raw)
		}
		for index, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSuffix(line, "\r")
			hits := detectors(line, patterns, goCalls[index+1])
			if strings.Contains(line, allowMarker) {
				// Inline exceptions never apply to private patterns.
				hits = slices.DeleteFunc(hits, func(hit string) bool { return !strings.HasPrefix(hit, "pattern:") })
			}
			result.addHits(label, "", index+1, relative, allowances, hits)
		}
	}
	return result, nil
}

func (result *Result) addHits(label, commit string, line int, relative string, allowances []allowance, hits []string) {
	for _, detector := range hits {
		if !isAllowed(allowances, relative, detector) {
			result.Hits = append(result.Hits, Hit{Path: label, Line: line, Detector: detector, Blocking: isBlocking(detector), Commit: commit})
		}
	}
}

func collectPaths(base string, paths []string, patterns []pattern) ([]string, error) {
	var files []string
	for _, path := range paths {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return nil, errors.New("could not resolve input path")
		}
		err = filepath.WalkDir(absolute, func(name string, entry fs.DirEntry, err error) error {
			if err != nil {
				label, _ := fileLabel(base, name, "", patterns)
				return fmt.Errorf("%s: could not read input path", label)
			}
			if entry.Name() == ".git" {
				if entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if !entry.IsDir() {
				files = append(files, name)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}

// repoRelative returns file's slash-separated path relative to root. When the
// direct comparison fails (an aliased checkout, macOS /private temp dirs, or a
// Windows short-name root) it resolves both sides through symlinks, keeping the
// final component so a symlink is still matched by its own name.
func repoRelative(root, file string) string {
	if relative := localPath(root, file); relative != "" {
		return relative
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		resolvedRoot = root
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(file))
	if err != nil {
		return ""
	}
	return localPath(resolvedRoot, filepath.Join(parent, filepath.Base(file)))
}

func localPath(base, file string) string {
	if relative, err := filepath.Rel(base, file); err == nil && filepath.IsLocal(relative) {
		return filepath.ToSlash(relative)
	}
	return ""
}

func fileLabel(base, file, relative string, patterns []pattern) (string, []string) {
	label := localPath(base, file)
	if label == "" {
		// Fall back to the repo-relative path resolved through symlinks, so an
		// alias (or a Windows short-name root) never exposes an absolute path.
		label = relative
	}
	if label == "" {
		label = filepath.ToSlash(file)
	}
	return redactLabel(label, patterns)
}

func redactLabel(label string, patterns []pattern) (string, []string) {
	hits := detectors(label, patterns, nil)
	if len(hits) > 0 || strings.ContainsAny(label, "\r\n\t") || !utf8.ValidString(label) {
		sum := sha256.Sum256([]byte(label))
		label = fmt.Sprintf("<redacted-name-%x>", sum[:6])
	}
	return label, hits
}

func gitOutput(dir string, stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(stdin)
	return cmd.Output()
}

func splitNUL(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00")
}

func gitAttributes(root string, files []string) (map[string]string, error) {
	var input bytes.Buffer
	for _, file := range files {
		if relative := repoRelative(root, file); relative != "" {
			input.WriteString(relative)
			input.WriteByte(0)
		}
	}
	output, err := gitOutput(root, input.Bytes(), "check-attr", "-z", "--stdin", "diff", "binary")
	if err != nil {
		return nil, errors.New("could not check Git file attributes")
	}
	fields := splitNUL(output)
	attributes := make(map[string]string)
	for i := 0; i+2 < len(fields); i += 3 {
		file := fields[i]
		switch {
		case fields[i+1] == "binary" && fields[i+2] == "set":
			attributes[file] = "unset"
		case fields[i+1] == "diff":
			attributes[file] = fields[i+2]
		}
	}
	return attributes, nil
}

func readWorktreeFile(file string, info fs.FileInfo) ([]byte, error) {
	switch {
	case info.Mode().IsRegular():
		return os.ReadFile(file)
	case info.Mode()&os.ModeSymlink != 0:
		// Git stores the link target as text.
		target, err := os.Readlink(file)
		return []byte(target), err
	case info.IsDir():
		// A tracked Git submodule is a directory in the worktree.
		return nil, nil
	default:
		return nil, errors.New("expected a regular file or symbolic link")
	}
}

func binaryExtension(file string) bool {
	switch strings.ToLower(filepath.Ext(file)) {
	case ".7z", ".a", ".avi", ".bin", ".bmp", ".class", ".db", ".dll", ".dylib", ".exe",
		".gif", ".gz", ".ico", ".jar", ".jpeg", ".jpg", ".mov", ".mp3", ".mp4", ".o",
		".pdf", ".png", ".so", ".sqlite", ".tar", ".tif", ".tiff", ".wasm", ".webp", ".zip":
		return true
	}
	return false
}
