// TestDocsOnlyDecision runs scripts/ci/docs-only.sh, the decision of the select job in ci.yml,
// against scratch repositories. It does not prove how GitHub builds a pull request's merge
// commit or fills the event; the first documents-only pull request after a change shows that.

package buildgate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const decisionScript = "scripts/ci/docs-only.sh"

// scratch is a repository whose HEAD merges head into base. Their merge base is start.
type scratch struct {
	t                        *testing.T
	dir                      string
	start, base, head, merge string
	commits                  int
	env                      map[string]string // what the script sees
}

func (s *scratch) git(args ...string) string {
	s.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = s.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=example-author",
		"GIT_AUTHOR_EMAIL=example-author@example.test", "GIT_COMMITTER_NAME=example-author", "GIT_COMMITTER_EMAIL=example-author@example.test")
	output, err := cmd.CombinedOutput()
	if err != nil {
		s.t.Fatalf("git %v: %v\n%s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

func (s *scratch) write(name, text string) {
	s.t.Helper()
	file := filepath.Join(s.dir, name)
	if err := errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(text), 0o644)); err != nil {
		s.t.Fatal(err)
	}
}

// commit makes the change on top of from and returns the new commit.
func (s *scratch) commit(from string, change func(*scratch)) string {
	s.t.Helper()
	if from != "" {
		s.git("checkout", "-q", "--detach", from)
	}
	if change != nil {
		change(s)
	}
	s.commits++ // two equal commits in one second would be one commit
	s.git("add", "-A")
	s.git("commit", "-q", "--allow-empty", "-m", fmt.Sprint("example-commit ", s.commits))
	return s.git("rev-parse", "HEAD")
}

// tested makes a commit with the tree of another one the event's tested commit.
func (s *scratch) tested(tree string, parents ...string) {
	s.t.Helper()
	s.commits++
	args := []string{"commit-tree", "-m", fmt.Sprint("example-commit ", s.commits)}
	for _, parent := range parents {
		args = append(args, "-p", parent)
	}
	s.merge = s.git(append(args, tree+"^{tree}")...)
	s.env["GITHUB_SHA"] = s.merge
	s.git("checkout", "-q", "--detach", s.merge)
}

// open makes the pull request: a head with the change, merged into the base as GitHub would.
func (s *scratch) open(change func(*scratch)) {
	s.t.Helper()
	s.head = s.commit(s.start, change)
	s.git("checkout", "-q", "--detach", s.base)
	s.git("-c", "merge.directoryRenames=false", "merge", "-q", "--no-ff", "-m", "example-merge", s.head)
	s.merge = s.git("rev-parse", "HEAD")
	s.git("update-ref", "refs/remotes/origin/main", s.base)
	s.env = map[string]string{"GITHUB_EVENT_NAME": "pull_request", "BASE_REF": "main", "EVENT_BASE": s.base, "HEAD_SHA": s.head, "GITHUB_SHA": s.merge}
}

// newScratch has documents, a design note and code. The base has moved on since the start.
func newScratch(t *testing.T, seed func(s *scratch)) *scratch {
	t.Helper()
	s := &scratch{t: t, dir: t.TempDir()}
	s.git("init", "-q")
	s.start = s.commit("", func(*scratch) {
		s.write("README.md", "example-readme\n")
		s.write("docs/example-guide.md", "example-guide\n")
		s.write("docs/operator/example-page.md", "example-page\n")
		s.write("docs/design/example-design.md", "example-design\n")
		s.write("docs/design/example-contracts/embed.go", "package example\n")
		s.write("internal/example/example.go", "package example\n")
		if seed != nil {
			seed(s)
		}
	})
	s.base = s.commit(s.start, func(*scratch) { s.write("internal/example/example-other.go", "package example\n") })
	return s
}

// decisionCase is one pull request, or one event, and the decision that it must get.
type decisionCase struct {
	name   string
	want   bool
	reason string           // text that the log must hold when the run is full
	seed   func(s *scratch) // files of the first commit
	change func(s *scratch) // the pull request's own change
	after  func(s *scratch) // what differs from an ordinary event, once the merge exists
	fail   string           // "tool argument status": the tool fails when it gets the argument
	broken bool             // the script itself must fail
}

func decisionCases() []decisionCase {
	add := func(name string) func(*scratch) {
		return func(s *scratch) { s.write(name, "example-text\n") }
	}
	guide := add("docs/example-guide.md")
	both := func(changes ...func(*scratch)) func(*scratch) {
		return func(s *scratch) {
			for _, change := range changes {
				change(s)
			}
		}
	}
	const notDocument, notPlain, unsearched = "is not a document", "is not a plain added or changed file", "failed"
	cases := []decisionCase{
		{name: "one document added", want: true, change: add("docs/example-new.md")},
		{name: "one document changed", want: true, change: guide},
		{name: "the readme changed", want: true, change: add("README.md")},
		{name: "two documents", want: true, change: both(add("README.md"), add("docs/example-new.md"))},
		{name: "a nested document", want: true, change: add("docs/operator/example-page.md")},
		{name: "an event base older than the merge's base", want: true, change: guide, after: func(s *scratch) { s.env["EVENT_BASE"] = s.start }},

		{name: "a Go file", reason: notDocument, change: add("internal/example/example.go")},
		{name: "a Go file beside a document", reason: notDocument, change: both(guide, add("internal/example/example.go"))},
		{name: "a design note", reason: "is under docs/design", change: add("docs/design/example-design.md")},
		{name: "a design note in capitals", reason: "is under docs/design", change: add("docs/DESIGN/example-new.md")},
		{name: "a Go file tracked under docs", reason: "a Go file is tracked", seed: add("docs/example-area/example.go"), change: guide},
		{name: "a Go file tracked at the root", reason: "a Go file is tracked", seed: add("example.go"), change: guide},
		{name: "a folder named go.mod", reason: "has the component go.mod", change: add("docs/go.mod/example.md")},
		{name: "a folder named testdata", reason: "has the component testdata", change: add("docs/testdata/example.md")},
		{name: "a folder named Fixtures", reason: "has the component fixtures", change: add("docs/Fixtures/example.md")},
		{name: "a name that Windows reserves", reason: "Windows reserves", change: add("docs/con.md")},
		{name: "a reserved name in capitals, with two extensions", reason: "Windows reserves", change: add("docs/LPT1.example.md")},
		{name: "a folder that ends in a dot", reason: "ends in a dot", change: add("docs/example-a./example.md")},
		{name: "two paths that differ only in case", reason: "differ only in case", change: add("docs/Example-Guide.md")},
		{name: "a new folder that differs from a document only in case", reason: "differ only in case", change: add("docs/EXAMPLE-GUIDE.md/example-appendix.md")},
		{name: "a new document that differs from a folder only in case", reason: "differ only in case", seed: add("docs/example-topic.md/example-part.md"), change: add("docs/Example-Topic.md")},
		{name: "a new folder that differs from a folder only in case", reason: "differ only in case", change: add("docs/Operator/example-new.md")},
		{name: "a deleted document", reason: notPlain, change: func(s *scratch) { s.git("rm", "-q", "docs/example-guide.md") }},
		{name: "a renamed document", reason: notPlain, change: func(s *scratch) { s.git("mv", "docs/example-guide.md", "docs/example-moved.md") }},
		{name: "an executable document", reason: notPlain, change: func(s *scratch) {
			if err := os.Chmod(filepath.Join(s.dir, "docs/example-guide.md"), 0o755); err != nil {
				s.t.Fatal(err)
			}
		}},
		{name: "a symbolic link", reason: notPlain, change: func(s *scratch) {
			if err := os.Symlink("example-guide.md", filepath.Join(s.dir, "docs/example-link.md")); err != nil {
				s.t.Fatal(err)
			}
		}},
		{name: "a submodule", reason: notPlain, change: func(s *scratch) {
			// A repository inside the tree is added as a link to its commit.
			s.git("init", "-q", "docs/example-module.md")
			s.git("-C", "docs/example-module.md", "commit", "-q", "--allow-empty", "-m", "example-commit")
		}},
		{name: "a submodule that is set to be ignored, updated beside the readme", reason: notDocument, seed: func(s *scratch) {
			// Without --ignore-submodules=none, a comparison leaves out a submodule with ignore = all.
			s.git("init", "-q", "example-module")
			s.git("-C", "example-module", "commit", "-q", "--allow-empty", "-m", "example-commit 1")
			s.write(".gitmodules", "[submodule \"example-module\"]\n\tpath = example-module\n\turl = ./example-module\n\tignore = all\n")
			s.git("add", "-f", "example-module")
		}, change: func(s *scratch) {
			s.write("README.md", "example-text\n")
			s.git("-C", "example-module", "commit", "-q", "--allow-empty", "-m", "example-commit 2")
			s.git("add", "-f", "example-module")
		}},
		{name: "a document that starts with #!", reason: "starts with #!", change: func(s *scratch) { s.write("docs/example-new.md", "#!/bin/sh\n") }},
		{name: "a name outside ASCII", reason: "a character outside", change: add("docs/example-\u00e9.md")},
		{name: "a name with a trailing space", reason: "a character outside", change: add("docs/example-new.md ")},
		{name: "a name with a space inside", reason: "a character outside", change: add("docs/example new.md")},
		{name: "a path of 200 characters", want: true, change: add("docs/" + strings.Repeat("a", 200-len("docs/.md")) + ".md")},
		{name: "a path of 201 characters", reason: "longer than 200", change: add("docs/" + strings.Repeat("a", 201-len("docs/.md")) + ".md")},
		{name: "a drawing under docs", reason: notDocument, change: add("docs/diagrams/example.svg")},
		{name: "a document outside docs", reason: notDocument, change: add("internal/example/README.md")},
		{name: "no change", reason: "a comparison is empty", change: func(*scratch) {}},
		{name: "a shallow history", reason: "the history is not complete", change: guide, after: func(s *scratch) {
			// The first commit has no parent, so cutting the history there hides nothing.
			s.write(".git/shallow", s.git("rev-list", "--max-parents=0", "HEAD")+"\n")
		}},
		{name: "one parent", reason: "does not have two parents", change: guide, after: func(s *scratch) { s.tested(s.merge, s.base) }},
		{name: "three parents", reason: "does not have two parents", change: guide, after: func(s *scratch) { s.tested(s.merge, s.base, s.head, s.start) }},
		{name: "a second parent that is not the head", reason: "the second parent is not", change: guide, after: func(s *scratch) {
			s.tested(s.merge, s.base, s.commit(s.head, add("docs/example-later.md")))
		}},
		{name: "a checkout of another commit", reason: "the checkout is not the tested commit", change: guide, after: func(s *scratch) { s.git("checkout", "-q", "--detach", s.head) }},
		{name: "a merge that is not built on main", reason: "is not built on main", change: guide, after: func(s *scratch) { s.git("update-ref", "refs/remotes/origin/main", s.start) }},
		{name: "an event base that main does not hold", reason: "no longer holds", change: guide, after: func(s *scratch) {
			s.env["EVENT_BASE"] = s.commit(s.start, add("docs/example-elsewhere.md"))
			s.git("checkout", "-q", "--detach", s.merge)
		}},
		{name: "a second merge base", reason: "no single merge base", change: guide, after: func(s *scratch) {
			// Two lines that merged each other: the base and the head then share two merge bases.
			left := s.commit(s.start, add("internal/example/example-left.go"))
			right := s.commit(s.start, add("internal/example/example-right.go"))
			s.git("merge", "-q", "--no-ff", "-m", "example-merge", left)
			joined := s.git("rev-parse", "HEAD")
			s.tested(joined, left, right)
			s.base = s.merge
			s.tested(joined, right, left)
			s.open0(s.base, s.commit(s.merge, guide))
		}},
		{name: "a merge that changes code which the pull request does not", reason: notDocument, change: guide, after: func(s *scratch) {
			s.tested(s.commit(s.merge, add("internal/example/example.go")), s.base, s.head)
		}},
		{name: "a pull request whose code change the merge drops", reason: notDocument, change: both(guide, add("internal/example/example.go")), after: func(s *scratch) {
			s.tested(s.commit(s.base, guide), s.base, s.head)
		}},
		{name: "a push", reason: "this is not a pull request", change: guide, after: func(s *scratch) { s.env["GITHUB_EVENT_NAME"] = "push" }},
		{name: "a merge group", reason: "this is not a pull request", change: guide, after: func(s *scratch) { s.env["GITHUB_EVENT_NAME"] = "merge_group" }},
		{name: "a base other than main", reason: "the base is not main", change: guide, after: func(s *scratch) { s.env["BASE_REF"] = "example-release" }},
		{name: "an event without its head", reason: "does not name its commits", change: guide, after: func(s *scratch) { s.env["HEAD_SHA"] = "" }},
		{name: "a summary that cannot be written", broken: true, change: guide, after: func(s *scratch) {
			s.env["GITHUB_STEP_SUMMARY"] = filepath.Join(s.dir, "example-absent", "summary")
		}},
	}
	// Every git call and both searches must run in full when the tool fails. A search that finds nothing exits with 1.
	for _, command := range []string{"rev-parse", "rev-list", "merge-base", "diff-tree", "cat-file", "ls-tree"} {
		cases = append(cases, decisionCase{name: "a failed git " + command, reason: unsearched, change: guide, fail: "git " + command + " 128"})
	}
	for _, status := range []string{"2", "127"} {
		cases = append(cases,
			decisionCase{name: "the search for what lies outside docs/design exits with " + status, reason: unsearched, change: guide, fail: "grep -v " + status},
			decisionCase{name: "the search for Go files exits with " + status, reason: unsearched, change: guide, fail: "grep -q " + status})
	}
	return cases
}

// open0 merges an existing head into an existing base.
func (s *scratch) open0(base, head string) {
	s.t.Helper()
	s.base, s.head = base, head
	s.git("checkout", "-q", "--detach", base)
	s.git("merge", "-q", "--no-ff", "-m", "example-merge", head)
	s.merge = s.git("rev-parse", "HEAD")
	s.git("update-ref", "refs/remotes/origin/main", base)
	s.env["EVENT_BASE"], s.env["HEAD_SHA"], s.env["GITHUB_SHA"] = base, head, s.merge
}

// failingTool puts a tool on PATH that exits with the status when it gets the argument, and is the real tool otherwise.
func failingTool(t *testing.T, fail string) string {
	t.Helper()
	fields := strings.Fields(fail)
	real, err := exec.LookPath(fields[0])
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	text := fmt.Sprintf("#!/bin/sh\nfor argument in \"$@\"; do\n  if [ \"$argument\" = %s ]; then exit %s; fi\ndone\nexec %s \"$@\"\n", fields[1], fields[2], real)
	if err := os.WriteFile(filepath.Join(dir, fields[0]), []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir + string(os.PathListSeparator)
}

// decide runs the script on the case. It returns what the script published, its log and whether it failed.
func (tc decisionCase) decide(t *testing.T, script string) (string, string, bool) {
	t.Helper()
	s := newScratch(t, tc.seed)
	s.open(tc.change)
	if tc.after != nil {
		tc.after(s)
	}
	temp, search := t.TempDir(), ""
	if tc.fail != "" {
		search = failingTool(t, tc.fail)
	}
	env := []string{"PATH=" + search + os.Getenv("PATH"), "HOME=" + temp, "RUNNER_TEMP=" + temp, "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GITHUB_OUTPUT=" + filepath.Join(temp, "output"), "GITHUB_STEP_SUMMARY=" + filepath.Join(temp, "summary")}
	for name, value := range s.env {
		env = append(env, name+"="+value) // the last value of a name wins
	}
	cmd := exec.Command("bash", "--noprofile", "--norc", script)
	cmd.Dir, cmd.Env = s.dir, env
	log, err := cmd.CombinedOutput()
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
		t.Fatal(err)
	}
	output, readErr := os.ReadFile(filepath.Join(temp, "output"))
	if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
		t.Fatal(readErr)
	}
	if left, _ := filepath.Glob(filepath.Join(temp, "docs-only.*")); len(left) != 0 {
		t.Errorf("the script left %v behind", left)
	}
	return string(output), string(log), err != nil
}

func TestDocsOnlyDecision(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the select job runs the script on Linux only")
	}
	for _, tool := range []string{"bash", "git", "grep"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatal(err)
		}
	}
	script := filepath.Join(moduleRoot(t), decisionScript)
	text, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	cases := decisionCases()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, log, failed := tc.decide(t, script)
			// The script writes its one line whatever happens, and only a finished decision is true.
			if want := fmt.Sprintf("docs_only=%v\n", tc.want); output != want || failed != tc.broken {
				t.Fatalf("published %q (failed: %v), want %q (failed: %v)\n%s", output, failed, want, tc.broken, log)
			}
			if !strings.Contains(log, tc.reason) {
				t.Errorf("the log does not say %q:\n%s", tc.reason, log)
			}
		})
	}

	// A broken script must not pass the cases above.
	for _, mutant := range []struct{ name, from, to string }{
		{"a decision that starts as true", "\ndecision=false\n", "\ndecision=true\n"},
		{"a tree listing by pattern", "git ls-tree -r -t -z --name-only --full-tree HEAD", "git ls-tree -r -t -z --name-only --full-tree HEAD -- '*.go'"},
		{"a tree listing without folders", "git ls-tree -r -t -z ", "git ls-tree -r -z "},
		{"comparisons that leave out ignored submodules", "--no-abbrev --ignore-submodules=none", "--no-abbrev"},
		{"no search for Go files", "  0) full 'a Go file is tracked", "  0) : 'a Go file is tracked"},
		{"no search for Go files at the root", `'^([^/]*|docs/.*)\.go$'`, `'^docs/.*\.go$'`},
		{"no search for Go files under docs", `'^([^/]*|docs/.*)\.go$'`, `'^[^/]*\.go$'`},
		{"a search that may fail", "  *) full 'the search for Go files failed' ;;", "  *) ;;"},
		{"only the pull request's own changes", `for range in "$fork $HEAD_SHA" "$base $GITHUB_SHA"; do`, `for range in "$fork $HEAD_SHA"; do`},
		{"only the merge's changes", `for range in "$fork $HEAD_SHA" "$base $GITHUB_SHA"; do`, `for range in "$base $GITHUB_SHA"; do`},
		{"paths matched as written", `lower="${path,,}"`, `lower="$path"`},
	} {
		t.Run(mutant.name, func(t *testing.T) {
			if strings.Count(string(text), mutant.from) != 1 {
				t.Fatalf("the script does not contain %q once", mutant.from)
			}
			broken := filepath.Join(t.TempDir(), "docs-only.sh")
			if err := os.WriteFile(broken, []byte(strings.Replace(string(text), mutant.from, mutant.to, 1)), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, tc := range cases {
				output, _, failed := tc.decide(t, broken)
				if output != fmt.Sprintf("docs_only=%v\n", tc.want) || failed != tc.broken {
					t.Logf("caught by: %s", tc.name)
					return
				}
			}
			t.Error("every case still gets its decision")
		})
	}
}
