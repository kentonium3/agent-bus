// These checks cover how ci.yml turns a selector decision into omitted work. The static part
// compares the wiring. The scripts part runs the shell text of ci.yml itself against fixtures.
// Neither proves how GitHub evaluates conditions, statuses and contexts; the hosted probes do.

package buildgate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const (
	workTerm     = "steps.guard.outputs.work == 'run'"
	selectorTerm = "steps.preflight.outputs.selector == 'allowed'"

	guardOutline    = "{id: guard, env: {SELECT_RESULT: ${{ needs.select.result }}, DECISION: ${{ needs.select.outputs.%s }}}, shell: bash}"
	verdictOutline  = "{id: verdict, if: always(), env: {STEPS: ${{ toJSON(steps) }}, REQUIRED: %s, JOB_STATUS: ${{ job.status }}}, shell: bash}"
	cancelledStep   = "{name: Refuse a cancelled run, id: cancelled, if: cancelled(), shell: bash, run: echo 'the run was cancelled' >&2\nexit 1\n}"
	checkoutOutline = "{id: checkout, uses: actions/checkout@v5}"
	setupGoOutline  = "{id: go, uses: actions/setup-go@v6, with: {go-version-file: go.mod, cache: false}}"
	eventHead       = "HEAD: ${{ github.event.pull_request.head.sha }}"
)

// selectSteps are the steps of the select job without their names and scripts.
var selectSteps = []string{
	"{id: checkout, uses: actions/checkout@v5, with: {fetch-depth: 0}}",
	"{id: preflight, env: {BASE_REF: ${{ github.event.pull_request.base.ref }}, EVENT_BASE: ${{ github.event.pull_request.base.sha }}, " + eventHead + "}, shell: bash}",
	strings.Replace(setupGoOutline, "id: go", "id: go, if: "+selectorTerm, 1),
	"{id: decide, if: " + selectorTerm + ", env: {BASE: ${{ steps.preflight.outputs.base }}, " + eventHead + "}, shell: bash}",
}

// requiredSteps lists the steps before the verdict of each required job. The verdict has its own
// copy, so a step cannot leave the workflow without a change here and there.
var requiredSteps = map[string]string{
	"test": "guard autocrlf checkout go gofmt build vet unit hosted_catalogue windows_refusals controller_clock windows_fallback size_gate stopped_store " +
		"validate_slice1 validate_slice5 validate_slice6 validate_slice4 validate_slice4a hygiene",
	"vectors-slice4a": "guard checkout go format2_source candidate format2 gate summary",
	"vectors-slice4": "guard checkout go format2_source format3_source candidate release hosted_offline hosted_tests tagged hosted origin_mismatch " +
		"format2 format3 moves gate upload",
	"native-tmux-slice4": "guard checkout go tmux smoke upload",
	"vectors-slice5":     "guard checkout go format2_source candidate format2 gate rehearsals summary",
	"vectors-slice6":     "guard checkout go format2_source pre6b_source candidate format2 pre6b linux_service_setup gate service acl_audit rehearsals summary",
	"s1_windows":         "guard checkout go reduce",
	"s1_ubuntu":          "guard checkout go reduce",
	"s1_macos":           "guard checkout go reduce",
}

var selectFamilies = []string{"test", "slice1", "slice4", "slice4a", "tmux", "slice5", "slice6"}

// withoutGate removes the required term of a step condition. What is left must not offer a way around it.
func withoutGate(condition, term string) (string, error) {
	if condition == term {
		return "", nil
	}
	rest, ok := strings.CutSuffix(condition, " && "+term)
	if !ok || strings.Contains(rest, "||") {
		return "", fmt.Errorf("the condition %q must end with %q and have no ||", condition, term)
	}
	return rest, nil
}

// checkSelection compares the select job, and the first and last step of every required row.
func checkSelection(main *yamlNode) error {
	var errs []error
	expect := func(where, got, want string) {
		if got != want {
			errs = append(errs, fmt.Errorf("%s job %s is %q, want %q", mainWorkflow, where, got, want))
		}
	}
	outline := func(step *yamlNode) string {
		short := &yamlNode{fields: map[string]*yamlNode{}}
		if step != nil {
			short.fields = step.fields
		}
		for _, key := range step.names() {
			if key != "name" && key != "run" {
				short.keys = append(short.keys, key)
			}
		}
		return short.render()
	}

	job := main.get("jobs", "select")
	expect("select: keys", strings.Join(job.names(), " "), "runs-on outputs steps")
	expect("select: runs-on", job.get("runs-on").str(), "ubuntu-latest")
	var outputs, steps []string
	for _, family := range selectFamilies {
		outputs = append(outputs, fmt.Sprintf("%[1]s: ${{ steps.decide.outputs.%[1]s }}", family))
	}
	for _, step := range job.steps() {
		steps = append(steps, outline(step))
	}
	expect("select: outputs", job.get("outputs").render(), "{"+strings.Join(outputs, ", ")+"}")
	expect("select: steps", strings.Join(steps, "\n"), strings.Join(selectSteps, "\n"))

	row := func(name, family, exception string, verdict *yamlNode) {
		steps := main.get("jobs", name).steps()
		if n := len(steps) - 1; family == "slice1" && n > 0 {
			// always() keeps a reducer running on a cancelled run, so its last step looks again.
			expect(name+": cancelled step", steps[n].render(), cancelledStep)
			steps = steps[:n]
		}
		if len(steps) < 3 {
			errs = append(errs, fmt.Errorf("%s job %s has %d steps", mainWorkflow, name, len(steps)))
			return
		}
		first, last := steps[0], steps[len(steps)-1]
		expect(name+": first step", outline(first), fmt.Sprintf(guardOutline, family))
		expect(name+": guard script", withoutComments(first.get("run").str()), "work=run\n"+
			`if [[ "$SELECT_RESULT" == success && "$DECISION" == omit:`+family+exception+" ]]; then work=omit; fi\n"+
			`echo "work=$work" | tee -a "$GITHUB_OUTPUT"`+"\n")
		var ids []string
		for _, step := range steps[:len(steps)-1] {
			ids = append(ids, step.get("id").str())
		}
		expect(name+": steps", strings.Join(ids, " "), requiredSteps[name])
		expect(name+": last step", outline(last), fmt.Sprintf(verdictOutline, requiredSteps[name]))
		expect(name+": verdict script", last.get("run").str(), verdict.get("run").str())
	}
	for _, native := range nativeRows {
		exception := ""
		if native.family == "test" {
			exception = ` && "$RUNNER_OS" != Linux`
		}
		row(native.job, native.family, exception, main.get("jobs", "test").step("verdict"))
	}
	for _, reducer := range reducers {
		row(reducer.job, "slice1", "", main.get("jobs", reducers[0].job).step("verdict"))
		expect(reducer.job+": checkout", outline(main.get("jobs", reducer.job).step("checkout")), checkoutOutline)
		expect(reducer.job+": go", outline(main.get("jobs", reducer.job).step("go")), setupGoOutline)
		expect(reducer.job+": reduce", outline(main.get("jobs", reducer.job).step("reduce")),
			"{id: reduce, env: {NEEDS: ${{ toJSON(needs) }}, WORK: ${{ steps.guard.outputs.work }}}, shell: bash}")
	}
	return errors.Join(errs...)
}

func withoutComments(script string) string {
	var out strings.Builder
	for line := range strings.Lines(script) {
		if !strings.HasPrefix(line, "#") {
			out.WriteString(line)
		}
	}
	return out.String()
}

// selectionMutants break the wiring between a decision and the work that it omits.
var selectionMutants = []mutant{
	{"selector on every event", mainWorkflow, "        id: decide\n        if: " + selectorTerm + "\n", "        id: decide\n", "job select step decide: the condition"},
	{"Go before the preflight", mainWorkflow, "      - id: go\n        if: " + selectorTerm + "\n", "      - id: go\n", "job select step go: the condition"},
	{"selector with the event's base", mainWorkflow, "BASE: ${{ steps.preflight.outputs.base }}", "BASE: ${{ github.event.pull_request.base.sha }}", "job select: steps"},
	{"cached selection", mainWorkflow, "          cache: false\n      - name: Decide which", "          cache: true\n      - name: Decide which", "job select: steps"},
	{"cached verification", mainWorkflow, "          cache: false\n      - name: Verify the result", "      - name: Verify the result", "job s1_windows: go"},
	{"startup script of the workflow", mainWorkflow, "\nenv:\n", "\nenv:\n  BASH_ENV: x.sh\n", "unsupported setting BASH_ENV"},
	{"startup script of a job", mainWorkflow, "      AGENT_BUS_SERVICE_SMOKE:", "      BASH_ENV: x.sh\n      AGENT_BUS_SERVICE_SMOKE:", "unsupported setting BASH_ENV"},
	{"startup script of a step", shardWorkflow, "          SHARD:", "          BASH_ENV: x.sh\n          SHARD:", "unsupported setting BASH_ENV"},
	{"shallow selection", mainWorkflow, "        with:\n          fetch-depth: 0\n      - name: Check that the selector", "      - name: Check that the selector", "job select: steps"},
	{"crossed publication", mainWorkflow, "slice5: ${{ steps.decide.outputs.slice5 }}", "slice5: ${{ steps.decide.outputs.slice4 }}", "job select: outputs"},
	{"unpublished family", mainWorkflow, "      tmux: ${{ steps.decide.outputs.tmux }}\n", "", "job select: outputs"},
	{"tolerated selector failure", mainWorkflow, "  select:\n", "  select:\n    timeout-minutes: 1\n", "job select: keys"},
	{"crossed guard input", mainWorkflow, "needs.select.outputs.slice4a }}", "needs.select.outputs.slice4 }}", "job vectors-slice4a: first step"},
	{"crossed guard literal", mainWorkflow, "== omit:tmux ", "== omit:slice4 ", "job native-tmux-slice4: guard script"},
	{"guard without the select result", mainWorkflow, `"$SELECT_RESULT" == success && "$DECISION" == omit:slice5`, `"$DECISION" == omit:slice5`, "job vectors-slice5: guard script"},
	{"omitted Ubuntu test row", mainWorkflow, ` && "$RUNNER_OS" != Linux ]]`, " ]]", "job test: guard script"},
	{"crossed reducer guard", mainWorkflow, "== omit:slice1 ", "== omit:slice4 ", "job s1_windows: guard script"},
	{"guard after the checkout", mainWorkflow, "        id: guard\n", "        id: late\n", "job test: first step"},
	{"unguarded step", mainWorkflow, "      - id: vet\n        if: " + workTerm + "\n", "      - id: vet\n", "job test step vet: the condition"},
	{"unguarded upload", mainWorkflow, "        if: always() && " + workTerm + "\n        uses:", "        if: always()\n        uses:", "job vectors-slice4 step upload: the condition"},
	{"way around the guard", mainWorkflow, "if: runner.os == 'Linux' && " + workTerm, "if: always() || runner.os == 'Linux' && " + workTerm, "job test step hygiene: the condition"},
	{"new unguarded step", mainWorkflow, "        id: stopped_store\n", "        id: extra\n        run: echo\n      - name: Stopped store\n        id: stopped_store\n", "job test step extra: the condition"},
	{"condition on another family", mainWorkflow, "      - id: vet\n        if: " + workTerm + "\n", "      - id: vet\n        if: needs.select.outputs.slice4 != 'omit:slice4'\n", "job test step vet: the condition"},
	{"verdict only on success", mainWorkflow, "        id: verdict\n        if: always()\n", "        id: verdict\n", "job test: last step"},
	{"verdict on conclusions", mainWorkflow, ".value.outcome != $want", ".value.conclusion != $want", "job vectors-slice4a: verdict script"},
	{"verdict without the job status", mainWorkflow, "          JOB_STATUS: ${{ job.status }}\n", "", "job test: last step"},
	{"deleted step", mainWorkflow, "      - id: gofmt\n        if: " + workTerm + "\n        run: test -z \"$(gofmt -l .)\"\n        shell: bash\n", "", "job test: steps"},
	{"step missing from the verdict", mainWorkflow, "REQUIRED: guard autocrlf checkout go gofmt build", "REQUIRED: guard autocrlf checkout go build", "job test: last step"},
	{"verdict that ignores missing steps", mainWorkflow, "($required | split(\" \")) - keys", "[]", "verdict script"},
	{"reducer without its last check", mainWorkflow, "        if: cancelled()\n", "        if: failure()\n", "job s1_windows: cancelled step"},
	{"step after the verdict", mainWorkflow, "\n  # Slice 1 runs in nine", "      - id: late\n        if: " + workTerm + "\n        run: echo\n\n  # Slice 1 runs in nine", "job test: last step"},
	{"skippable reducer setup", mainWorkflow, "      - id: checkout\n        uses: actions/checkout@v5\n      - id: go\n", "      - id: checkout\n        if: " + workTerm + "\n        uses: actions/checkout@v5\n      - id: go\n", "job s1_windows: checkout"},
	{"call for another family", mainWorkflow, "outputs.slice1 == 'omit:slice1') }}", "outputs.slice4 == 'omit:slice4') }}", "job s1_windows_1: definition"},
	{"call without the select result", mainWorkflow, "!(needs.select.result == 'success' && needs.select.outputs.slice1 ==", "!(needs.select.outputs.slice1 ==", "job s1_windows_1: definition"},
	{"call that a failed select stops", mainWorkflow, "    if: ${{ !cancelled() && !(needs", "    if: ${{ !(needs", "job s1_windows_1: definition"},
	{"unchecked omitted shard", mainWorkflow, ` and .manifest == ""`, "", "job s1_windows step reduce"},
}

// stepRun is the result of one script.
type stepRun struct {
	failed               bool
	log, output, summary string
}

// runStep runs a step's own script as the runner does. values gives each expression in its
// environment; an expression without a value fails the test.
func runStep(t *testing.T, step *yamlNode, dir string, values map[string]string, extra ...string) stepRun {
	t.Helper()
	temp := t.TempDir()
	env := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + temp, "RUNNER_TEMP=" + temp, "GIT_CONFIG_NOSYSTEM=1"}
	for _, name := range []string{"GITHUB_OUTPUT", "GITHUB_STEP_SUMMARY"} {
		env = append(env, name+"="+filepath.Join(temp, name))
	}
	for _, name := range step.get("env").names() {
		expression := strings.TrimSuffix(strings.TrimPrefix(step.get("env", name).str(), "${{ "), " }}")
		value, ok := values[expression]
		if !ok {
			t.Fatalf("step %s: no value for %s", step.get("id").str(), expression)
		}
		env = append(env, name+"="+value)
	}
	script := filepath.Join(temp, "script.sh")
	if err := os.WriteFile(script, []byte(step.get("run").str()), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", script)
	cmd.Dir, cmd.Env = dir, append(env, extra...) // the last value of a name wins
	log, err := cmd.CombinedOutput()
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
		t.Fatal(err)
	}
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(temp, name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		return string(data)
	}
	return stepRun{err != nil, string(log), read("GITHUB_OUTPUT"), read("GITHUB_STEP_SUMMARY")}
}

// checkSelectionScripts runs the decision, guard, reduction and verdict scripts of ci.yml.
// The required Ubuntu row always runs it. Windows lacks a certain bash on PATH.
func checkSelectionScripts(t *testing.T, tree fs.FS) {
	if runtime.GOOS == "windows" {
		t.Skip("the scripts are tested on Linux and macOS")
	}
	for _, tool := range []string{"bash", "jq", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			if runtime.GOOS == "linux" {
				t.Fatal(err)
			}
			t.Skip(err)
		}
	}
	text, err := fs.ReadFile(tree, mainWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	main, err := parseYAML(string(text))
	if err != nil {
		t.Fatal(err)
	}
	jobs := main.get("jobs")
	t.Run("preflight", func(t *testing.T) {
		checkPreflight(t, jobs.get("select").step("preflight"), jobs.get("select").step("decide"))
	})
	t.Run("decide", func(t *testing.T) { checkDecide(t, jobs.get("select").step("decide")) })
	t.Run("guard", func(t *testing.T) { checkGuards(t, jobs) })
	t.Run("verdict", func(t *testing.T) { checkVerdicts(t, jobs) })
	t.Run("reduce", func(t *testing.T) { checkReduce(t, jobs) })
}

// pullRequest is a repository whose HEAD merges head into base. Their merge base is start.
type pullRequest struct {
	t                        *testing.T
	dir                      string
	start, base, head, merge string
	commits                  int
}

func (p *pullRequest) git(args ...string) string {
	p.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.test",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.test")
	output, err := cmd.CombinedOutput()
	if err != nil {
		p.t.Fatalf("git %v: %v\n%s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}

// commit adds one commit to from. An empty text removes the file.
func (p *pullRequest) commit(from string, files map[string]string) string {
	p.t.Helper()
	if from != "" {
		p.git("checkout", "-q", "--detach", from)
	}
	for name, text := range files {
		file := filepath.Join(p.dir, name)
		err := os.Remove(file)
		if text != "" {
			err = errors.Join(os.MkdirAll(filepath.Dir(file), 0o755), os.WriteFile(file, []byte(text), 0o644))
		}
		if err != nil {
			p.t.Fatal(err)
		}
	}
	p.commits++ // two equal commits in one second would be one commit
	p.git("add", "-A")
	p.git("commit", "-q", "--allow-empty", "-m", fmt.Sprint("commit ", p.commits))
	return p.git("rev-parse", "HEAD")
}

// tested checks out a new commit with the tree of another one and makes it the event's tested commit.
func (p *pullRequest) tested(event map[string]string, tree string, parents ...string) {
	p.t.Helper()
	p.commits++
	args := []string{"commit-tree", "-m", fmt.Sprint("commit ", p.commits)}
	for _, parent := range parents {
		args = append(args, "-p", parent)
	}
	event["GITHUB_SHA"] = p.git(append(args, tree+"^{tree}")...)
	p.git("checkout", "-q", "--detach", event["GITHUB_SHA"])
}

// open merges a head with the given changes into the base.
func (p *pullRequest) open(files map[string]string) {
	p.t.Helper()
	p.head = p.commit(p.start, files)
	p.git("checkout", "-q", "--detach", p.base)
	// A rename must not move the files of the base.
	p.git("-c", "merge.directoryRenames=false", "merge", "-q", "--no-ff", "-m", "merge", p.head)
	p.merge = p.git("rev-parse", "HEAD")
}

func checkPreflight(t *testing.T, step, decide *yamlNode) {
	// Only main is permitted. A hosted probe may permit its own base branch instead: no pull
	// request to main and no push passes with that change.
	_, after, _ := strings.Cut(step.get("run").str(), "\npermitted_base=")
	permitted, _, _ := strings.Cut(after, "\n")
	if permitted != "main" && (permitted == "" || permitted != os.Getenv("GITHUB_BASE_REF")) {
		t.Errorf("the permitted base is %q, want main", permitted)
	}
	protected := []string{".github/workflows/ci.yml", ".github/workflows/new.yml", "internal/buildgate/ciselect/main.go", "internal/buildgate/ciroots.json",
		"internal/buildgate/gates_test.go", "internal/buildgate/new_test.go", "internal/buildgate/civerify/main.go", "internal/buildgate/slice1policy/exclusions.go",
		"internal/buildgate/vectorgate/weights.json", "go.mod", "go.sum", "go.work", "go.work.sum", "tools/go.mod"}
	const prose = "docs/page.md"
	p := &pullRequest{t: t, dir: t.TempDir()}
	p.git("init", "-q")
	first := map[string]string{prose: "one\n", "docs/other.md": "one\n"}
	for _, name := range protected {
		if !strings.Contains(name, "new") {
			first[name] = strings.Repeat("content of "+name+"\n", 9)
		}
	}
	p.start = p.commit("", first)
	// The base has its own protected change, which no pull request below makes.
	mainTip := p.commit(p.start, map[string]string{"docs/main.md": "two\n", ".github/workflows/main.yml": "x\n"})
	sibling := p.commit(p.start, map[string]string{"docs/sibling.md": "two\n"})
	remote := "refs/remotes/origin/" + permitted
	stranger := p.git("commit-tree", "-m", "unrelated", p.start+"^{tree}")

	const allowed, protects = "selector=allowed\n", "a protected file changes"
	const notMerge, otherHead = "the tested commit does not have two parents", "the second parent is not the head"
	const offBranch, strayBase = "the merge is not built on the base branch", "the base branch no longer holds the event's base"
	otherBase := "the base is not " + permitted
	edit := map[string]string{prose: "two\n"}
	type test struct {
		name   string
		files  map[string]string
		change func(event map[string]string) // after the merge
		want   string
	}
	tests := []test{
		{"prose", edit, nil, allowed},
		{"near misses of protected paths", map[string]string{"internal/buildgate/sub/x_test.go": "x", "internal/buildgate/x.go": "x", "docs/go.mod.md": "x", "docs/.github/workflows/x": "x",
			"internal/api/a_test.go": "x", "cargo.mod": "x"}, nil, allowed},
		{"a name with a line break", map[string]string{"docs/a\ngo.mod": "x", "docs/ b \"c\"\\.md": "x"}, nil, allowed},
		{"push", edit, func(e map[string]string) { e["GITHUB_EVENT_NAME"] = "push" }, "not a pull request"},
		{"schedule", edit, func(e map[string]string) { e["GITHUB_EVENT_NAME"] = "schedule" }, "not a pull request"},
		{"manual run", edit, func(e map[string]string) { e["GITHUB_EVENT_NAME"] = "workflow_dispatch" }, "not a pull request"},
		{"other target event", edit, func(e map[string]string) { e["GITHUB_EVENT_NAME"] = "pull_request_target" }, "not a pull request"},
		{"other base", edit, func(e map[string]string) { e["base.ref"] = "feat/x" }, otherBase},
		{"base in another case", edit, func(e map[string]string) { e["base.ref"] = strings.ToUpper(permitted) }, otherBase},
		{"longer base", edit, func(e map[string]string) { e["base.ref"] = permitted + "2" }, otherBase},
		{"no base", edit, func(e map[string]string) { e["base.ref"], e["base.sha"], e["head.sha"] = "", "", "" }, otherBase},
		{"older event base", edit, func(e map[string]string) { e["base.sha"] = p.start }, allowed},
		{"base branch moved on", edit, func(e map[string]string) {
			p.git("update-ref", remote, p.commit(p.base, nil))
			p.git("checkout", "-q", p.merge)
		}, allowed},
		{"three parents", edit, func(e map[string]string) { p.tested(e, p.merge, p.base, p.head, sibling) }, notMerge},
		{"head without a merge", edit, func(e map[string]string) { p.tested(e, p.merge, p.head) }, notMerge},
		{"no parent and no head", edit, func(e map[string]string) { p.tested(e, p.merge); e["head.sha"] = "" }, notMerge},
		{"second parent is not the head", edit, func(e map[string]string) { e["head.sha"] = sibling }, otherHead},
		{"swapped parents", edit, func(e map[string]string) { p.tested(e, p.merge, p.head, p.base) }, otherHead},
		{"replaced merge", edit, func(e map[string]string) {
			p.tested(e, p.merge, p.base, sibling)
			p.git("replace", e["GITHUB_SHA"], p.merge)
		}, otherHead},
		{"other tested commit", edit, func(e map[string]string) { e["GITHUB_SHA"] = p.base }, "the checkout is not the tested commit"},
		{"base that is not on the branch", edit, func(e map[string]string) { p.git("update-ref", remote, sibling); e["base.sha"] = p.start }, offBranch},
		{"missing base branch", edit, func(e map[string]string) {
			p.git("update-ref", "-d", remote)
			p.git("update-ref", "refs/heads/origin/"+permitted, p.base) // only the full name counts
		}, offBranch},
		{"event base that is not an ancestor", edit, func(e map[string]string) { e["base.sha"] = sibling }, strayBase},
		{"newer event base", edit, func(e map[string]string) { e["base.sha"] = p.merge }, strayBase},
		{"unknown event base", edit, func(e map[string]string) { e["base.sha"] = strings.Repeat("a", 40) }, strayBase},
		{"no event base", edit, func(e map[string]string) { e["base.sha"] = "" }, strayBase},
		{"no change", nil, nil, "a comparison is empty"},
		{"change that the base has", map[string]string{"docs/main.md": "two\n"}, nil, "a comparison is empty"},
		{"unrelated base", edit, func(e map[string]string) {
			p.git("update-ref", remote, stranger)
			e["base.sha"] = stranger
			p.tested(e, p.merge, stranger, p.head)
		}, "there is no merge base"},
		{"two merge bases", edit, func(e map[string]string) {
			p.tested(e, p.merge, p.base, p.head)
			one := e["GITHUB_SHA"]
			p.tested(e, p.merge, p.head, p.base)
			e["head.sha"] = e["GITHUB_SHA"]
			p.git("update-ref", remote, one)
			p.tested(e, p.merge, one, e["head.sha"])
		}, "there is no single merge base"},
		{"protected change only in the merge", edit, func(e map[string]string) {
			p.tested(e, p.commit(p.merge, map[string]string{"go.mod": "other\n"}), p.base, p.head)
		}, protects},
		{"protected change that the base has", map[string]string{prose: "two\n", "go.sum": "same\n"}, func(e map[string]string) {
			p.git("update-ref", remote, p.commit(p.base, map[string]string{"go.sum": "same\n"}))
			p.git("merge", "-q", "--no-ff", "-m", "merge", p.head)
			e["GITHUB_SHA"] = p.git("rev-parse", "HEAD")
		}, protects},
	}
	for _, name := range protected {
		tests = append(tests, test{"edit of " + name, map[string]string{prose: "two\n", name: "changed\n"}, nil, protects})
		if text := first[name]; text != "" {
			tests = append(tests, test{"rename of " + name, map[string]string{name: "", "docs/moved.md": text}, nil, protects})
		}
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p.t, p.base = t, mainTip
			p.git("update-ref", remote, p.base)
			p.open(tc.files)
			event := map[string]string{"GITHUB_EVENT_NAME": "pull_request", "GITHUB_SHA": p.merge, "base.ref": permitted, "base.sha": p.base, "head.sha": p.head}
			if tc.change != nil {
				tc.change(event)
			}
			base := checkPreflightRun(t, step, p.dir, event, tc.want)
			if tc.want == allowed {
				if base != p.base {
					t.Errorf("the derived base is %q, want the first parent %s", base, p.base)
				}
				checkSelectorCall(t, decide, base, p.head, p.merge)
			}
		})
	}
	// Each rule on the merge and its base must stop its case alone: without its line, the case is allowed.
	for name, message := range map[string]string{"other base": "the base is not $permitted_base", "three parents": notMerge, "second parent is not the head": otherHead,
		"base that is not on the branch": offBranch, "missing base branch": offBranch, "event base that is not an ancestor": strayBase} {
		t.Run("only rule against "+name, func(t *testing.T) {
			tc := tests[slices.IndexFunc(tests, func(tc test) bool { return tc.name == name })]
			var script strings.Builder
			removed := 0
			for line := range strings.Lines(step.get("run").str()) {
				if strings.Contains(line, message) {
					removed++
					continue
				}
				script.WriteString(line)
			}
			if removed != 1 {
				t.Fatalf("%d lines contain %q", removed, message)
			}
			open := *step
			open.fields = maps.Clone(step.fields)
			open.fields["run"] = &yamlNode{text: script.String()}
			p.t, p.base = t, mainTip
			p.git("update-ref", remote, p.base)
			p.open(tc.files)
			event := map[string]string{"GITHUB_EVENT_NAME": "pull_request", "GITHUB_SHA": p.merge, "base.ref": permitted, "base.sha": p.base, "head.sha": p.head}
			tc.change(event)
			checkPreflightRun(t, &open, p.dir, event, allowed)
		})
	}
	t.Run("shallow history", func(t *testing.T) {
		p.t, p.base = t, mainTip
		p.git("update-ref", remote, p.base)
		p.open(edit)
		clone := filepath.Join(t.TempDir(), "clone")
		p.git("clone", "-q", "--depth=2", "file://"+p.dir, clone)
		event := map[string]string{"GITHUB_EVENT_NAME": "pull_request", "GITHUB_SHA": p.merge, "base.ref": permitted, "base.sha": p.base, "head.sha": p.head}
		checkPreflightRun(t, step, clone, event, "the history is not complete")
	})
}

// checkPreflightRun returns the published base of an allowed run.
func checkPreflightRun(t *testing.T, step *yamlNode, dir string, event map[string]string, want string) string {
	t.Helper()
	got := runStep(t, step, dir, map[string]string{"github.event.pull_request.base.ref": event["base.ref"], "github.event.pull_request.base.sha": event["base.sha"],
		"github.event.pull_request.head.sha": event["head.sha"]}, "GITHUB_EVENT_NAME="+event["GITHUB_EVENT_NAME"], "GITHUB_SHA="+event["GITHUB_SHA"])
	if got.failed {
		t.Fatalf("the script failed:\n%s", got.log)
	}
	if strings.HasPrefix(want, "selector=") {
		base, ok := strings.CutSuffix(strings.TrimPrefix(got.output, "base="), "\n"+want)
		if !ok || got.summary != "" {
			t.Errorf("output %q, summary %q, want a base and %q", got.output, got.summary, want)
		}
		return base
	}
	if got.output != "" || !strings.Contains(got.summary, want) {
		t.Errorf("output %q, summary %q, want no output and %q", got.output, got.summary, want)
	}
	return ""
}

// stubGo puts a go command on PATH that records its arguments, prints text and exits with status.
func stubGo(t *testing.T, text string, status int) (path, calls string) {
	t.Helper()
	dir := t.TempDir()
	calls = filepath.Join(dir, "calls")
	if err := errors.Join(
		os.WriteFile(filepath.Join(dir, "text"), []byte(text), 0o600),
		os.WriteFile(filepath.Join(dir, "go"), fmt.Appendf(nil, "#!/bin/sh\necho \"$*\" >> '%s'\ncat '%s/text'\nexit %d\n", calls, dir, status), 0o700),
	); err != nil {
		t.Fatal(err)
	}
	return "PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), calls
}

// checkSelectorCall runs the decide script on the output of the preflight.
func checkSelectorCall(t *testing.T, decide *yamlNode, base, head, merge string) {
	t.Helper()
	path, calls := stubGo(t, "", 1)
	runStep(t, decide, t.TempDir(), map[string]string{"steps.preflight.outputs.base": base, "github.event.pull_request.head.sha": head}, path, "GITHUB_SHA="+merge)
	args, err := os.ReadFile(calls)
	if want := "run ./internal/buildgate/ciselect --base " + base + " --head " + head + " --merge " + merge + "\n"; err != nil || string(args) != want {
		t.Errorf("the selector ran as %q (%v), want %q", args, err, want)
	}
}

func checkDecide(t *testing.T, step *yamlNode) {
	sha, base, head := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40)
	record := func(edits map[string]any) string {
		families := map[string]any{}
		for _, family := range selectFamilies {
			families[family] = "omit:" + family
		}
		maps.Copy(families, edits)
		maps.DeleteFunc(families, func(_ string, value any) bool { return value == nil })
		text, err := json.Marshal(map[string]any{"sha": sha, "families": families})
		if err != nil {
			t.Fatal(err)
		}
		return string(text) + "\n"
	}
	for _, tc := range []struct {
		name, text string
		status     int
		want       string // the value of slice4, or none for a refused decision
	}{
		{"prose", record(nil), 0, "omit:slice4"},
		{"API test", record(map[string]any{"test": "run:test", "slice4": "run:slice4"}), 0, "run:slice4"},
		{"unknown extra family", record(map[string]any{"extra\ntest": "omit:test"}), 0, "omit:slice4"},
		{"failed selector", record(nil), 1, ""},
		{"wrong commit", strings.Replace(record(nil), sha, head, 1), 0, ""},
		{"commit in upper case", strings.Replace(record(nil), sha, strings.ToUpper(sha), 1), 0, ""},
		{"missing family", record(map[string]any{"tmux": nil}), 0, ""},
		{"mixed case", record(map[string]any{"slice4": "Omit:slice4"}), 0, ""},
		{"crossed family", record(map[string]any{"slice5": "omit:slice4"}), 0, ""},
		{"unknown action", record(map[string]any{"slice5": "skip:slice5"}), 0, ""},
		{"not a string", record(map[string]any{"slice5": true}), 0, ""},
		{"line break", record(map[string]any{"slice5": "run:slice5\ntest=omit:test"}), 0, ""},
		{"two records", record(nil) + record(nil), 0, ""},
		{"no record", "", 0, ""},
		{"cut record", record(nil)[:60], 0, ""},
		{"no families", `{"sha":"` + sha + `"}`, 0, ""},
		{"list", "[]", 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path, calls := stubGo(t, tc.text, tc.status)
			got := runStep(t, step, t.TempDir(), map[string]string{"steps.preflight.outputs.base": base, "github.event.pull_request.head.sha": head}, path, "GITHUB_SHA="+sha)
			if args, err := os.ReadFile(calls); err != nil || string(args) != "run ./internal/buildgate/ciselect --base "+base+" --head "+head+" --merge "+sha+"\n" {
				t.Errorf("the selector ran as %q (%v)", args, err)
			}
			if tc.want == "" {
				if !got.failed || got.output != "" {
					t.Errorf("failed %v, output %q, want a failure and no output\n%s", got.failed, got.output, got.log)
				}
				return
			}
			lines := strings.Split(strings.TrimSpace(got.output), "\n")
			if got.failed || len(lines) != len(selectFamilies) || !slices.Contains(lines, "slice4="+tc.want) || !strings.Contains(got.summary, sha) {
				t.Errorf("failed %v, output %q, summary %q\n%s", got.failed, got.output, got.summary, got.log)
			}
		})
	}
}

// guardedJob is a required job with the family that may omit it. runners are the systems of its rows.
type guardedJob struct {
	name, family string
	runners      []string
}

func guardedJobs() []guardedJob {
	var out []guardedJob
	for _, row := range nativeRows {
		out = append(out, guardedJob{row.job, row.family, row.runners})
	}
	for _, reducer := range reducers {
		out = append(out, guardedJob{reducer.job, "slice1", []string{"ubuntu-latest"}})
	}
	return out
}

var runnerNames = map[string]string{"ubuntu-latest": "Linux", "macos-latest": "macOS", "windows-latest": "Windows"}

func checkGuards(t *testing.T, jobs *yamlNode) {
	for _, job := range guardedJobs() {
		for _, runner := range job.runners {
			decide := func(result, value string) string {
				values := map[string]string{"needs.select.result": result}
				for _, family := range selectFamilies {
					values["needs.select.outputs."+family] = "omit:" + family // only the own output may count
				}
				values["needs.select.outputs."+job.family] = value
				got := runStep(t, jobs.get(job.name).step("guard"), t.TempDir(), values, "RUNNER_OS="+runnerNames[runner])
				if got.failed {
					t.Fatalf("job %s: the guard failed:\n%s", job.name, got.log)
				}
				return got.output
			}
			own, omitted := "omit:"+job.family, "work=omit\n"
			if job.name == "test" && runner == "ubuntu-latest" {
				omitted = "work=run\n"
			}
			if got := decide("success", own); got != omitted {
				t.Errorf("job %s on %s: %q for %s, want %q", job.name, runner, got, own, omitted)
			}
			for _, result := range []string{"failure", "cancelled", "skipped", "Success", ""} {
				if got := decide(result, own); got != "work=run\n" {
					t.Errorf("job %s on %s: %q after select ended with %q", job.name, runner, got, result)
				}
			}
			values := []string{"", "run:" + job.family, "Omit:" + job.family, "omit:" + strings.ToUpper(job.family), own + " ", own + "x", "omit:", "*"}
			for _, family := range selectFamilies {
				if family != job.family {
					values = append(values, "omit:"+family)
				}
			}
			for _, value := range values {
				if got := decide("success", value); got != "work=run\n" {
					t.Errorf("job %s on %s: %q for %q", job.name, runner, got, value)
				}
			}
		}
	}
}

type stepOutcome struct {
	Outcome    string            `json:"outcome"`
	Conclusion string            `json:"conclusion"`
	Outputs    map[string]string `json:"outputs"`
}

func checkVerdicts(t *testing.T, jobs *yamlNode) {
	run := func(t *testing.T, job, runner, status, steps string) stepRun {
		t.Helper()
		return runStep(t, jobs.get(job).step("verdict"), t.TempDir(), map[string]string{"toJSON(steps)": steps, "job.status": status, requiredSteps[job]: requiredSteps[job]},
			"RUNNER_OS="+runnerNames[runner], "GITHUB_JOB="+job, "GITHUB_SHA=tested")
	}
	// outcomes are the preceding steps of a row that did what its conditions say.
	outcomes := func(t *testing.T, job, runner, work string) map[string]stepOutcome {
		t.Helper()
		out := map[string]stepOutcome{}
		for _, step := range jobs.get(job).steps() {
			id, condition := step.get("id").str(), step.get("if").str()
			outcome := stepOutcome{Outcome: "success", Conclusion: "success"}
			switch {
			case id == "verdict" || id == "cancelled":
				continue
			case id == "guard":
				outcome.Outputs = map[string]string{"work": work}
			case condition != "": // a reducer step has none
				rest, err := withoutGate(condition, workTerm)
				if err != nil {
					t.Fatal(err)
				}
				if oses, err := conditionOS(rest, []string{runner}); err != nil {
					t.Fatal(err)
				} else if len(oses) == 0 || work == "omit" {
					outcome = stepOutcome{Outcome: "skipped", Conclusion: "skipped"}
				}
			}
			out[id] = outcome
		}
		return out
	}
	text := func(t *testing.T, steps map[string]stepOutcome) string {
		t.Helper()
		data, err := json.Marshal(steps)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	refuse := func(t *testing.T, got stepRun, want string) {
		t.Helper()
		if !got.failed || !strings.Contains(got.log, want) {
			t.Errorf("failed %v, want a failure that names %q\n%s", got.failed, want, got.log)
		}
	}

	for _, job := range guardedJobs() {
		for _, runner := range job.runners {
			t.Run(job.name+" on "+runner, func(t *testing.T) {
				for work, want := range map[string]string{"run": "every s", "omit": "omitted"} {
					good := outcomes(t, job.name, runner, work)
					if got := run(t, job.name, runner, "success", text(t, good)); got.failed || !strings.Contains(got.summary, "tested "+job.name) || !strings.Contains(got.summary, want) {
						t.Errorf("work %s: failed %v, summary %q\n%s", work, got.failed, got.summary, got.log)
					}
					refuse(t, run(t, job.name, runner, "cancelled", text(t, good)), "the job is cancelled")
					// Turn each step around: work that did not run, or work that ran although it was omitted.
					for id, outcome := range good {
						if id == "guard" {
							continue
						}
						bad := maps.Clone(good)
						other := map[string]string{"success": "skipped", "skipped": "success"}[outcome.Outcome]
						bad[id] = stepOutcome{Outcome: other, Conclusion: other}
						refuse(t, run(t, job.name, runner, "success", text(t, bad)), "step "+id+" is "+other)
						delete(bad, id)
						refuse(t, run(t, job.name, runner, "success", text(t, bad)), "step "+id+" left no result")
					}
				}
			})
		}
	}

	for _, job := range []string{"test", "s1_windows"} {
		good := func(t *testing.T) map[string]stepOutcome { return outcomes(t, job, "ubuntu-latest", "run") }
		for _, tc := range []struct {
			name, want string
			id         string
			outcome    stepOutcome
		}{
			{"new skipped step", "step brand_new is skipped", "brand_new", stepOutcome{"skipped", "skipped", nil}},
			{"masked failure", "step checkout is failure", "checkout", stepOutcome{"failure", "success", nil}},
			{"cancelled step", "step checkout is cancelled", "checkout", stepOutcome{"cancelled", "cancelled", nil}},
			{"unknown outcome", "step checkout is odd", "checkout", stepOutcome{"odd", "success", nil}},
			{"failed guard", "the guard made no decision", "guard", stepOutcome{"failure", "failure", map[string]string{"work": "run"}}},
			{"silent guard", "the guard made no decision", "guard", stepOutcome{"success", "success", nil}},
			{"unknown disposition", "the guard made no decision", "guard", stepOutcome{"success", "success", map[string]string{"work": "Omit"}}},
		} {
			t.Run(job+" "+tc.name, func(t *testing.T) {
				steps := good(t)
				steps[tc.id] = tc.outcome
				refuse(t, run(t, job, "ubuntu-latest", "success", text(t, steps)), tc.want)
			})
		}
		t.Run(job+" failed job", func(t *testing.T) {
			refuse(t, run(t, job, "ubuntu-latest", "failure", text(t, good(t))), "the job is failure")
		})
		for _, steps := range []string{"", "{}", "null", "[]", `{"guard":`, `"text"`} {
			t.Run(job+" malformed "+steps, func(t *testing.T) { refuse(t, run(t, job, "ubuntu-latest", "success", steps), "") })
		}
	}
}

func checkReduce(t *testing.T, jobs *yamlNode) {
	p := &pullRequest{t: t, dir: t.TempDir()}
	p.git("init", "-q")
	sha := p.commit("", map[string]string{"docs/page.md": "one\n"})
	type need struct {
		Result  string            `json:"result"`
		Outputs map[string]string `json:"outputs"`
	}
	for _, reducer := range reducers {
		for _, tc := range []struct {
			name, work, sha string
			slot            string // the last slot's result
			manifest        string
			selected        string
			verifies, fails bool
		}{
			{"omitted", "omit", sha, "skipped", "", "success", false, false},
			{"omitted with a manifest", "omit", sha, "skipped", "{}", "success", false, true},
			{"omitted but one shard ran", "omit", sha, "success", "", "success", false, true},
			{"omitted but one shard failed", "omit", sha, "failure", "", "success", false, true},
			{"omitted and cancelled", "omit", sha, "cancelled", "", "success", false, true},
			{"omitted on another commit", "omit", strings.Repeat("a", 40), "skipped", "", "success", false, true},
			{"run", "run", sha, "success", "{}", "success", true, false},
			{"run after a failed select", "run", sha, "success", "{}", "failure", true, false},
			{"run but every shard skipped", "run", sha, "skipped", "", "success", true, false}, // civerify refuses it
			{"no disposition", "", sha, "skipped", "", "success", true, false},
			{"cancelled select", "run", sha, "success", "{}", "cancelled", false, true},
		} {
			t.Run(reducer.job+" "+tc.name, func(t *testing.T) {
				needs := map[string]need{"select": {tc.selected, nil}}
				for slot := 1; slot <= reducer.count; slot++ {
					value := need{Result: "skipped"}
					if tc.work != "omit" {
						value = need{tc.slot, map[string]string{"manifest": tc.manifest}}
					}
					needs[fmt.Sprintf("%s_%d", reducer.job, slot)] = value
				}
				needs[fmt.Sprintf("%s_%d", reducer.job, reducer.count)] = need{tc.slot, map[string]string{"manifest": tc.manifest}}
				data, err := json.Marshal(needs)
				if err != nil {
					t.Fatal(err)
				}
				path, calls := stubGo(t, "", 0)
				got := runStep(t, jobs.get(reducer.job).step("reduce"), p.dir, map[string]string{"toJSON(needs)": string(data), "steps.guard.outputs.work": tc.work},
					path, "GITHUB_SHA="+tc.sha, "GITHUB_RUN_ID=1", "GITHUB_RUN_ATTEMPT=1")
				args, _ := os.ReadFile(calls)
				if got.failed != tc.fails || strings.HasPrefix(string(args), "run ./internal/buildgate/civerify shards ") != tc.verifies {
					t.Errorf("failed %v, verifier ran as %q\n%s", got.failed, args, got.log)
				}
			})
		}
	}
}
