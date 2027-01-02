// These checks cover how ci.yml turns the documents-only decision of the select job into
// skipped work (D-039). The static part compares the wiring with the tables below. TestCIRowScripts
// runs the guard, verdict and reducer scripts of ci.yml itself. Neither proves how GitHub
// evaluates conditions, statuses and contexts.

package buildgate

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

var updateVerdictTables = flag.Bool("update-verdict-tables", false, "rewrite the verdict tables of ci.yml from rowTables")

const (
	// modeRule is the one reading of the decision: a run is documents-only exactly when it holds.
	modeRule = "needs.select.result == 'success' && needs.select.outputs.docs_only == 'true'"
	modeEnv  = "DOCS_ONLY: ${{ " + modeRule + " }}"
	// guardTerm ends the condition of every step that does work in a native row.
	guardTerm     = "steps.guard.outputs.full == 'true'"
	callCondition = "${{ !cancelled() && !(" + modeRule + ") }}"

	selectOutputs  = "{docs_only: ${{ steps.decide.outputs.docs_only }}}"
	decisionRun    = "bash " + decisionScript
	guardOutline   = "{id: guard, env: {" + modeEnv + "}, shell: bash}"
	verdictOutline = "{id: verdict, if: always(), env: {" + modeEnv + ", STEPS: ${{ toJSON(steps) }}, JOB_STATUS: ${{ job.status }}, TABLE: %s}, shell: bash}"
	reduceOutline  = "{id: reduce, env: {NEEDS: ${{ toJSON(needs) }}, " + modeEnv + "}, shell: bash}"

	// guardRun is the guard of a row. Only the test row names an exception: its Ubuntu row always does its work.
	guardRun      = "full=true\nif [[ \"$DOCS_ONLY\" == true%s ]]; then full=false; fi\necho \"full=$full\" | tee -a \"$GITHUB_OUTPUT\"\n"
	testException = ` && "$RUNNER_OS" != Linux`

	// verdictRun reads the mode from the select job again, not from the guard, and compares every step with the table.
	verdictRun = `set -euo pipefail
mode=full
if [[ "$DOCS_ONLY" == true ]]; then mode=docs; elif [[ "$DOCS_ONLY" != false ]]; then echo 'the run has no readable mode' >&2; exit 1; fi
jq -er --arg table "$TABLE" --arg mode "$mode" --arg os "$RUNNER_OS" --arg status "$JOB_STATUS" --arg row "$GITHUB_JOB ($RUNNER_OS)" '
  ($table | split("\n") | map(sub("\r$"; "") | select(. != "") | split(" "))
    | map({key: .[0], value: {full: (.[1] | ltrimstr("full:") | split(",")), docs: (.[2] | ltrimstr("docs:") | split(","))}}) | from_entries) as $rows
  | . as $steps
  | [(if $status != "success" then "the job is \($status)" else empty end),
     ((($rows | keys) - ($steps | keys))[] | "step \(.) left no result"),
     ((($steps | keys) - ($rows | keys))[] | "step \(.) is not in the table"),
     ($steps | to_entries[] | select($rows[.key] != null)
       | (if any($rows[.key][$mode][]; . == $os) then "success" else "skipped" end) as $want
       | select(.value.outcome != $want) | "step \(.key) is \(.value.outcome), want \($want)")]
  | if . != [] then error("\($row): " + join("; ")) else "\($row), \($mode) run: every step matches the table." end' <<<"$STEPS" | tee -a "$GITHUB_STEP_SUMMARY"
`
)

// selectSteps are the steps of the select job without their names and scripts.
var selectSteps = []string{
	"{id: checkout, uses: actions/checkout@v5, with: {fetch-depth: 0}}",
	"{id: decide, env: {BASE_REF: ${{ github.event.pull_request.base.ref }}, EVENT_BASE: ${{ github.event.pull_request.base.sha }}, " +
		"HEAD_SHA: ${{ github.event.pull_request.head.sha }}}, shell: bash}",
}

// rowStep is one line of a row's table: a step, its condition, and the systems on which it
// does its work on a full run and on a documents-only run. Everywhere else it must be skipped.
type rowStep struct{ id, condition, full, docs string }

const (
	everywhere = "Linux,macOS,Windows"
	unix       = "Linux,macOS"
	nowhere    = "-"

	onWindows    = "runner.os == 'Windows' && " + guardTerm
	onLinux      = "runner.os == 'Linux' && " + guardTerm
	afterAll     = "always() && " + guardTerm
	afterFailure = "failure() && runner.os == 'Linux' && " + guardTerm
)

func rowSteps(condition, full, docs string, ids ...string) []rowStep {
	var out []rowStep
	for _, id := range ids {
		out = append(out, rowStep{id, condition, full, docs})
	}
	return out
}

// rowTables is the table of every native row, in step order, without the verdict that ends it.
// The verdict of each row holds a copy; -update-verdict-tables rewrites the copies.
// A step after a failure is skipped whenever the row is green, so it does its work nowhere.
var rowTables = map[string][]rowStep{
	"test": slices.Concat(
		rowSteps("", everywhere, everywhere, "guard", "autocrlf", "checkout"),
		rowSteps(guardTerm, everywhere, "Linux", "go", "gofmt", "build", "vet", "unit", "signal_wake_delay", "hosted_catalogue"),
		rowSteps(onWindows, "Windows", nowhere, "windows_refusals"),
		rowSteps(guardTerm, everywhere, "Linux", "controller_clock"),
		rowSteps(onWindows, "Windows", nowhere, "windows_fallback"),
		rowSteps(guardTerm, everywhere, "Linux", "size_gate", "stopped_store", "validate_slice1", "validate_slice5", "validate_slice6", "validate_slice4", "validate_slice4a"),
		rowSteps(onLinux, "Linux", "Linux", "hygiene")),
	"vectors-slice4a": slices.Concat(
		rowSteps("", everywhere, everywhere, "guard", "checkout"),
		rowSteps(guardTerm, everywhere, nowhere, "go", "format2_source", "candidate", "format2", "gate"),
		rowSteps(afterAll, everywhere, nowhere, "summary")),
	"vectors-slice4": slices.Concat(
		rowSteps("", unix, unix, "guard", "checkout"),
		rowSteps(guardTerm, unix, nowhere, "go", "format2_source", "format3_source", "tmux", "candidate", "release", "hosted_offline", "hosted_tests", "tagged",
			"hosted", "origin_mismatch", "format2", "format3", "moves", "gate"),
		rowSteps(afterAll, unix, nowhere, "upload")),
	"native-tmux-slice4": slices.Concat(
		rowSteps("", unix, unix, "guard", "checkout"),
		rowSteps(guardTerm, unix, nowhere, "go", "tmux", "smoke", "consent"),
		rowSteps(onLinux, "Linux", nowhere, "linger"),
		rowSteps(guardTerm, unix, nowhere, "survival"),
		rowSteps(afterFailure, nowhere, nowhere, "unitlog"),
		rowSteps(afterAll, unix, nowhere, "survivalsummary", "survivalupload", "upload")),
	"vectors-slice5": slices.Concat(
		rowSteps("", everywhere, everywhere, "guard", "checkout"),
		rowSteps(guardTerm, everywhere, nowhere, "go", "format2_source", "candidate", "format2", "gate", "rehearsals"),
		rowSteps(afterAll, everywhere, nowhere, "summary")),
	"vectors-slice6": slices.Concat(
		rowSteps("", everywhere, everywhere, "guard", "checkout"),
		rowSteps(guardTerm, everywhere, nowhere, "go", "format2_source", "pre6b_source", "candidate", "clockbuild", "format2", "pre6b"),
		rowSteps(onLinux, "Linux", nowhere, "linux_service_setup"),
		rowSteps(guardTerm, everywhere, nowhere, "gate", "service"),
		rowSteps(onWindows, "Windows", nowhere, "acl_audit"),
		rowSteps(guardTerm, everywhere, nowhere, "rehearsals"),
		rowSteps(afterAll, everywhere, nowhere, "summary")),
}

// unguarded are the steps that run on every system in both modes. Every other step carries the guard term.
var unguarded = []string{"guard", "autocrlf", "checkout"}

var systemNames = map[string]string{"linux": "Linux", "darwin": "macOS", "windows": "Windows"}

// guardFull is the decision that the guard of a row must make.
func guardFull(job string, docsOnly bool, goos string) bool {
	return !docsOnly || job == "test" && goos == "linux"
}

// verdictTable renders the table of a row as its verdict holds it.
func verdictTable(job string) string {
	var out strings.Builder
	for _, step := range rowTables[job] {
		fmt.Fprintf(&out, "%s full:%s docs:%s\n", step.id, step.full, step.docs)
	}
	return out.String()
}

// withoutGuard removes the guard term of a step condition. What is left must not offer a way around it.
func withoutGuard(condition string) (string, error) {
	if condition == guardTerm {
		return "", nil
	}
	rest, ok := strings.CutSuffix(condition, " && "+guardTerm)
	if !ok || strings.Contains(rest, "||") || strings.Contains(rest, "steps.") {
		return "", fmt.Errorf("the condition %q must end with %q and have no ||", condition, guardTerm)
	}
	return rest, nil
}

// outline renders a step without its name and script.
func outline(step *yamlNode) string {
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

func withoutComments(script string) string {
	var out strings.Builder
	for line := range strings.Lines(script) {
		if !strings.HasPrefix(line, "#") {
			out.WriteString(line)
		}
	}
	return out.String()
}

// checkDocsOnly compares the select job, the decision script's settings, the places that read
// the mode, and every native row with its table.
func checkDocsOnly(tree fs.FS, main *yamlNode) error {
	var errs []error
	expect := func(where, got, want string) {
		if got != want {
			errs = append(errs, fmt.Errorf("%s job %s is %q, want %q", mainWorkflow, where, got, want))
		}
	}
	texts := map[string]string{}
	for _, name := range []string{mainWorkflow, shardWorkflow, decisionScript} {
		data, err := fs.ReadFile(tree, name)
		if err != nil {
			return err
		}
		texts[name] = string(data)
	}

	// The mode rule stands in the guard and the verdict of each native row, in each slice-1 call and in each reducer, and nowhere else.
	text, calls := texts[mainWorkflow], 0
	for _, reducer := range reducers {
		calls += reducer.count
	}
	if got, want := strings.Count(text, modeRule), 2*len(nativeRows)+calls+len(reducers); got != want {
		errs = append(errs, fmt.Errorf("%s: the mode rule %q stands in %d places, want %d", mainWorkflow, modeRule, got, want))
	}
	rest := strings.ReplaceAll(strings.ReplaceAll(text, modeRule, ""), strings.Trim(selectOutputs, "{}"), "")
	reads := 2*len(nativeRows) + len(reducers)
	for word, want := range map[string]int{"needs.select": 0, "docs_only": 0, "docs-only": 1, "DOCS_ONLY:": reads, "DOCS_ONLY: ${{  }}": reads} {
		if got := strings.Count(rest, word) + strings.Count(texts[shardWorkflow], word); got != want {
			errs = append(errs, fmt.Errorf("%s: %q stands in %d places outside the mode rule, want %d", mainWorkflow, word, got, want))
		}
	}
	if got, want := strings.Count(text, "steps.guard"), strings.Count(text, guardTerm); got != want || strings.Contains(texts[shardWorkflow], "steps.guard") {
		errs = append(errs, fmt.Errorf("%s: the guard is read in %d places, but only %d are %q", mainWorkflow, got, want, guardTerm))
	}

	job := main.get("jobs", "select")
	expect("select: keys", strings.Join(job.names(), " "), "runs-on outputs steps")
	expect("select: runs-on", job.get("runs-on").str(), "ubuntu-latest")
	expect("select: outputs", job.get("outputs").render(), selectOutputs)
	var steps []string
	for _, step := range job.steps() {
		steps = append(steps, outline(step))
	}
	expect("select: steps", strings.Join(steps, "\n"), strings.Join(selectSteps, "\n"))
	expect("select: decision", job.step("decide").get("run").str(), decisionRun)

	script := texts[decisionScript]
	for text, want := range map[string]int{
		"\nset -euo pipefail\n": 1, "\nexport LC_ALL=C GIT_NO_REPLACE_OBJECTS=1\n": 1, "GITHUB_OUTPUT\"": 1,
		"printf 'docs_only=%s\\n' \"$decision\" >> \"$GITHUB_OUTPUT\"": 1, "docs_only=": 1, "\ndecision=false\n": 1, "decision=true": 1, "decision=": 3,
	} {
		if got := strings.Count(script, text); got != want {
			errs = append(errs, fmt.Errorf("%s holds %q %d times, want %d", decisionScript, text, got, want))
		}
	}
	if found := goText.FindString(script); found != "" {
		errs = append(errs, fmt.Errorf("%s runs a Go command: %q", decisionScript, found))
	}

	verdict := main.get("jobs", "test").step("verdict").get("run").str()
	expect("test: verdict script", verdict, verdictRun)
	for _, row := range nativeRows {
		errs = append(errs, checkRow(main, row, verdict))
	}
	for _, reducer := range reducers {
		where := mainWorkflow + " job " + reducer.job + " step reduce"
		if got := outline(main.get("jobs", reducer.job).step("reduce")); got != reduceOutline {
			errs = append(errs, fmt.Errorf("%s is %q, want %q", where, got, reduceOutline))
		}
	}
	return errors.Join(errs...)
}

// checkRow compares one native row with its table: the steps, their conditions, what the
// conditions give in each mode on each system, the guard and the verdict.
func checkRow(main *yamlNode, row nativeRow, verdict string) error {
	var errs []error
	fail := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf(mainWorkflow+" job "+row.job+format, args...))
	}
	table, steps := rowTables[row.job], main.get("jobs", row.job).steps()
	var ids, want []string
	for _, step := range steps {
		ids = append(ids, step.get("id").str())
	}
	for _, line := range table {
		want = append(want, line.id)
	}
	if want = append(want, "verdict"); !slices.Equal(ids, want) {
		fail(": steps are %q, want %q; change rowTables with the row", ids, want)
		return errors.Join(errs...)
	}
	for i, line := range table {
		condition := steps[i].get("if").str()
		if condition != line.condition {
			fail(" step %s: the condition is %q, want %q", line.id, condition, line.condition)
		}
		if slices.Contains(unguarded, line.id) {
			if line.condition != "" {
				fail(" step %s: the table gives it a condition, but it runs on every run", line.id)
			}
		} else if _, err := withoutGuard(line.condition); err != nil {
			fail(" step %s: %w", line.id, err)
			continue
		}
		for _, mode := range []struct {
			name, systems string
			docsOnly      bool
		}{{"full", line.full, false}, {"documents-only", line.docs, true}} {
			ran, err := conditionOS(line.condition, row.runners, func(goos string) bool { return guardFull(row.job, mode.docsOnly, goos) })
			if err != nil {
				fail(" step %s: %w", line.id, err)
				break
			}
			got := []string{}
			for _, goos := range ran {
				got = append(got, systemNames[goos])
			}
			if len(got) == 0 {
				got = []string{nowhere}
			}
			if strings.Join(got, ",") != mode.systems {
				fail(" step %s: on a %s run the condition %q does its work on %s, but the table says %s", line.id, mode.name, line.condition, strings.Join(got, ","), mode.systems)
			}
		}
	}

	first, last := steps[0], steps[len(steps)-1]
	if got := outline(first); got != guardOutline {
		fail(": first step is %q, want %q", got, guardOutline)
	}
	exception := ""
	if row.job == "test" {
		exception = testException
	}
	if got, want := withoutComments(first.get("run").str()), fmt.Sprintf(guardRun, exception); got != want {
		fail(": guard script is %q, want %q", got, want)
	}
	if got, want := last.get("env", "TABLE").str(), verdictTable(row.job); got != want {
		fail(": verdict table is %q, want %q; rewrite it with -update-verdict-tables", got, want)
	}
	if got, want := outline(last), fmt.Sprintf(verdictOutline, last.get("env", "TABLE").str()); got != want {
		fail(": last step is %q, want %q", got, want)
	}
	if got := last.get("run").str(); got != verdict {
		fail(": verdict script differs from that of the test row")
	}
	return errors.Join(errs...)
}

// rewriteVerdictTables replaces the table in the verdict of every native row of ci.yml.
func rewriteVerdictTables(t *testing.T, root string) {
	t.Helper()
	name := filepath.Join(root, filepath.FromSlash(mainWorkflow))
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	const key, indent = "          TABLE: |\n", "            "
	for _, row := range nativeRows {
		start := strings.Index(text, "\n  "+row.job+":\n")
		if start < 0 {
			t.Fatalf("%s has no job %s", mainWorkflow, row.job)
		}
		end := len(text)
		if next := regexp.MustCompile(`\n  [\w-]+:\n`).FindStringIndex(text[start+1:]); next != nil {
			end = start + 1 + next[0]
		}
		at := strings.Index(text[start:end], key)
		if at < 0 {
			t.Fatalf("%s job %s has no verdict table to rewrite", mainWorkflow, row.job)
		}
		from := start + at + len(key)
		to := from
		for strings.HasPrefix(text[to:], indent) {
			to += strings.Index(text[to:], "\n") + 1
		}
		var table strings.Builder
		for line := range strings.Lines(verdictTable(row.job)) {
			table.WriteString(indent + line)
		}
		text = text[:from] + table.String() + text[to:]
	}
	if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// testGuard and testSetup are the first three steps of the test row, as ci.yml writes them.
const (
	testGuard = "      - name: Decide whether this row does its work\n        id: guard\n        env:\n          " + modeEnv + "\n        shell: bash\n        run: |\n" +
		"          # The Ubuntu row does all its work on every run: it holds the hygiene scan and the tests that read documents.\n" +
		"          full=true\n          if [[ \"$DOCS_ONLY\" == true" + testException + " ]]; then full=false; fi\n          echo \"full=$full\" | tee -a \"$GITHUB_OUTPUT\"\n"
	testSetup = "      - id: autocrlf\n        run: git config --global core.autocrlf false\n        shell: bash\n" +
		"      - id: checkout\n        uses: actions/checkout@v5\n        with:\n          fetch-depth: 0\n"
)

// docsOnlyMutants break the wiring between the decision and the work that it skips.
var docsOnlyMutants = []mutant{
	{"select that defaults to true", mainWorkflow, "docs_only: ${{ steps.decide.outputs.docs_only }}", "docs_only: ${{ steps.decide.outputs.docs_only || 'true' }}", "job select: outputs"},
	{"select that tolerates a failure", mainWorkflow, "  select:\n", "  select:\n    continue-on-error: true\n", "unsupported setting continue-on-error"},
	{"select with a setting of its own", mainWorkflow, "  select:\n", "  select:\n    timeout-minutes: 1\n", "job select: keys"},
	{"shallow select", mainWorkflow, "        with:\n          fetch-depth: 0\n      - name: Decide whether only documents", "      - name: Decide whether only documents", "job select: steps"},
	{"decision on the event's merge commit", mainWorkflow, "HEAD_SHA: ${{ github.event.pull_request.head.sha }}", "HEAD_SHA: ${{ github.sha }}", "job select: steps"},
	{"other decision script", mainWorkflow, "run: " + decisionRun, "run: bash scripts/ci/other.sh", "could run an unseen Go command"},
	{"decision by a Go program", mainWorkflow, "run: " + decisionRun, "run: go run ./internal/buildgate/civerify shards", "job select: runs Go programs"},
	{"decision script in a second job", mainWorkflow, "run: go build ./...", "run: " + decisionRun, `"docs-only" stands in 2 places`},
	{"script that starts as true", decisionScript, "\ndecision=false\n", "\ndecision=true\n", decisionScript + " holds"},
	{"script that writes twice", decisionScript, "\ndecision=false\n", "\ndecision=false\necho docs_only=true >> \"$GITHUB_OUTPUT\"\n", decisionScript + " holds"},
	{"script that reads replaced objects", decisionScript, " GIT_NO_REPLACE_OBJECTS=1", "", decisionScript + " holds"},
	{"script in the runner's locale", decisionScript, " LC_ALL=C", "", decisionScript + " holds"},
	{"script that runs Go", decisionScript, "\ndecision=false\n", "\ndecision=false\ngo test ./...\n", decisionScript + " runs a Go command"},

	{"guard without the select result", mainWorkflow, "        id: guard\n        env:\n          DOCS_ONLY: ${{ needs.select.result == 'success' && ", "        id: guard\n        env:\n          DOCS_ONLY: ${{ ", "job test: first step"},
	{"verdict without the select result", mainWorkflow, "        if: always()\n        env:\n          DOCS_ONLY: ${{ needs.select.result == 'success' && ", "        if: always()\n        env:\n          DOCS_ONLY: ${{ ", "job test: last step"},
	{"call without the select result", mainWorkflow, "!(needs.select.result == 'success' && ", "!(", "job s1_windows_1: definition"},
	{"reducer without the select result", mainWorkflow, "NEEDS: ${{ toJSON(needs) }}\n          DOCS_ONLY: ${{ needs.select.result == 'success' && ", "NEEDS: ${{ toJSON(needs) }}\n          DOCS_ONLY: ${{ ", "job s1_windows step reduce"},
	{"call that a failed select stops", mainWorkflow, "    if: ${{ !cancelled() && !(needs", "    if: ${{ !(needs", "job s1_windows_1: definition"},
	{"required row skipped as a job", mainWorkflow, "    needs: select\n    if: ${{ !cancelled() }}\n    strategy:", "    needs: select\n    if: " + callCondition + "\n    strategy:", "job test: if is"},
	{"verdict that trusts the guard", mainWorkflow, "        if: always()\n        env:\n          " + modeEnv, "        if: always()\n        env:\n          DOCS_ONLY: ${{ steps.guard.outputs.full != 'true' }}", "job test: last step"},
	{"verdict that reads the guard's decision", mainWorkflow, "  | . as $steps\n", "  | . as $steps | .guard.outputs.full as $full\n", "job test: verdict script"},
	{"verdict on conclusions", mainWorkflow, ".value.outcome != $want", ".value.conclusion != $want", "job test: verdict script"},
	{"verdict that ignores missing steps", mainWorkflow, "(($rows | keys) - ($steps | keys))[]", "[][]", "job test: verdict script"},
	{"verdict that differs in one row", mainWorkflow, "          mode=full\n          if [[ \"$DOCS_ONLY\" == true ]]; then mode=docs; elif", "          mode=docs\n          if [[ \"$DOCS_ONLY\" == true ]]; then mode=docs; elif", "verdict script"},
	{"verdict only on success", mainWorkflow, "        id: verdict\n        if: always()\n", "        id: verdict\n", "job test: last step"},
	{"verdict without the job status", mainWorkflow, "          JOB_STATUS: ${{ job.status }}\n", "", "job test: last step"},

	{"work without the guard term", mainWorkflow, "      - id: vet\n        if: " + guardTerm + "\n", "      - id: vet\n", "job test step vet: the condition"},
	{"upload without the guard term", mainWorkflow, "        if: " + afterAll + "\n        uses:", "        if: always()\n        uses:", "job vectors-slice4 step upload: the condition"},
	{"guard term on autocrlf", mainWorkflow, "      - id: autocrlf\n", "      - id: autocrlf\n        if: " + guardTerm + "\n", "job test step autocrlf: the condition"},
	{"guard term on checkout", mainWorkflow, "      - id: checkout\n        uses: actions/checkout@v5\n        with:\n          fetch-depth: 0\n      - id: go\n",
		"      - id: checkout\n        if: " + guardTerm + "\n        uses: actions/checkout@v5\n        with:\n          fetch-depth: 0\n      - id: go\n", "job test step checkout: the condition"},
	{"way around the guard", mainWorkflow, "if: " + onLinux, "if: always() || " + onLinux, "job test step hygiene: the condition"},
	{"inverted guard term", mainWorkflow, "      - id: vet\n        if: " + guardTerm + "\n", "      - id: vet\n        if: steps.guard.outputs.full != 'true'\n", "job test step vet"},
	{"test guard that skips the Ubuntu row", mainWorkflow, testException + " ]]", " ]]", "job test: guard script"},
	{"guard that never skips", mainWorkflow, `if [[ "$DOCS_ONLY" == true ]]; then full=false; fi`, `if [[ "$DOCS_ONLY" == true ]]; then full=true; fi`, "job vectors-slice4a: guard script"},
	{"guard after the checkout", mainWorkflow, testGuard + testSetup, testSetup + testGuard, "job test: steps"},
	{"row without a step named guard", mainWorkflow, "        id: guard\n", "        id: late\n", "job test: steps"},
	{"step missing from a table", mainWorkflow, "            gofmt full:Linux,macOS,Windows docs:Linux\n", "", "job test: verdict table"},
	{"table that lets a step skip", mainWorkflow, "            unit full:Linux,macOS,Windows docs:Linux\n", "            unit full:Linux docs:Linux\n", "job test: verdict table"},
	{"table that skips the Ubuntu hygiene scan", mainWorkflow, "            hygiene full:Linux docs:Linux\n", "            hygiene full:Linux docs:-\n", "job test: verdict table"},
	{"deleted step", mainWorkflow, "      - id: gofmt\n        if: " + guardTerm + "\n        run: test -z \"$(gofmt -l .)\"\n        shell: bash\n", "", "job test: steps"},
	{"new step outside the table", mainWorkflow, "      - id: vet\n", "      - id: extra\n        if: " + guardTerm + "\n        run: echo\n      - id: vet\n", "job test: steps"},
	{"step after the verdict", mainWorkflow, "\n  # Slice 1 runs in nine", "      - id: late\n        run: echo\n\n  # Slice 1 runs in nine", "job test: steps"},
	{"reducer that accepts a shard that ran", mainWorkflow, `all(.[]; .result == "skipped" and .manifest == "")`, `all(.[]; .result != "failure")`, "job s1_windows step reduce"},
	{"reducer that accepts skipped shards on a full run", mainWorkflow, "if [[ \"$DOCS_ONLY\" == true ]]; then\n", "if [[ \"$DOCS_ONLY\" != never ]]; then\n", "job s1_windows step reduce"},
	{"reducer that skips its own check", mainWorkflow, "        id: reduce\n", "        id: reduce\n        if: " + guardTerm + "\n", "job s1_windows step reduce"},
}

// checkConditions covers what a step condition may hold: the guard term only in a native row, and only whole.
func checkConditions(t *testing.T) {
	full, docs := func(string) bool { return true }, func(goos string) bool { return guardFull("test", true, goos) }
	for _, tc := range []struct {
		condition string
		guard     func(string) bool
		want      string // the systems, or error
	}{
		{"", nil, "darwin linux windows"},
		{"failure()", nil, ""},
		{"failure() && runner.os == 'Windows'", nil, ""},
		{"${{ always() && runner.os != 'macOS' }}", nil, "linux windows"},
		{"always() || failure()", nil, "darwin linux windows"},
		{guardTerm, full, "darwin linux windows"},
		{guardTerm, docs, "linux"},
		{onWindows, full, "windows"},
		{onWindows, docs, ""},
		{onLinux, docs, "linux"},
		{afterAll, full, "darwin linux windows"},
		{afterAll, docs, "linux"},
		{afterFailure, full, ""},
		{guardTerm, nil, "error"}, // outside a native row
		{"steps.guard.outputs.full != 'false'", full, "error"},
		{"steps.guard.outputs.full", full, "error"},
		{"steps.guard.outputs.full == 'True'", full, "error"},
		{"steps.other.outputs.full == 'true'", full, "error"},
		{"steps.guard.outcome == 'success'", full, "error"},
		{modeRule, full, "error"},
		{"needs.select.outputs.docs_only != 'true'", full, "error"},
	} {
		mode := map[bool]string{true: "outside a row", false: "in a row"}[tc.guard == nil]
		t.Run("condition "+tc.condition+" "+mode+" gives "+tc.want, func(t *testing.T) {
			got, err := conditionOS(tc.condition, allRunners, tc.guard)
			slices.Sort(got)
			if text := strings.Join(got, " "); (err != nil) != (tc.want == "error") || err == nil && text != tc.want {
				t.Errorf("got %q (%v)", text, err)
			}
		})
	}
	for condition, ok := range map[string]bool{guardTerm: true, onLinux: true, afterFailure: true, "": false, "always()": false,
		guardTerm + " && always()": false, "always() || " + guardTerm: false, "steps.guard.outputs.full != 'true' && " + guardTerm: false} {
		if _, err := withoutGuard(condition); (err == nil) != ok {
			t.Errorf("withoutGuard(%q): %v", condition, err)
		}
	}
}

// runScript runs a step's script as the runner does. It returns the log, what the step published and its summary.
func runScript(t *testing.T, script, dir string, env ...string) (log, output, summary string, failed bool) {
	t.Helper()
	temp := t.TempDir()
	if dir == "" {
		dir = temp
	}
	file := filepath.Join(temp, "script.sh")
	if err := os.WriteFile(file, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", file)
	cmd.Dir = dir
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + temp, "RUNNER_TEMP=" + temp, "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GITHUB_OUTPUT=" + filepath.Join(temp, "output"), "GITHUB_STEP_SUMMARY=" + filepath.Join(temp, "summary")}, env...) // the last value of a name wins
	out, err := cmd.CombinedOutput()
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
	return string(out), read("output"), read("summary"), err != nil
}

// TestCIRowScripts runs the guard, verdict and reducer scripts of ci.yml against every mode and system.
// The required Ubuntu row always runs it. Windows lacks a certain bash on PATH.
func TestCIRowScripts(t *testing.T) {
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
	text, err := fs.ReadFile(os.DirFS(moduleRoot(t)), mainWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	main, err := parseYAML(string(text))
	if err != nil {
		t.Fatal(err)
	}
	jobs := main.get("jobs")
	modes := map[string]bool{"true": true, "false": false, "": false, "True": false, "1": false}

	t.Run("guard", func(t *testing.T) {
		for _, row := range nativeRows {
			step := jobs.get(row.job).step("guard")
			for value, docsOnly := range modes {
				for _, runner := range row.runners {
					goos := runnerOS[runner]
					_, output, _, failed := runScript(t, step.get("run").str(), "", "DOCS_ONLY="+value, "RUNNER_OS="+systemNames[goos])
					if want := fmt.Sprintf("full=%v\n", guardFull(row.job, docsOnly, goos)); failed || output != want {
						t.Errorf("%s on %s with DOCS_ONLY=%q: published %q (failed: %v), want %q", row.job, goos, value, output, failed, want)
					}
				}
			}
		}
	})

	t.Run("verdict", func(t *testing.T) {
		// results gives every step of the table the result that the table wants.
		results := func(job string, docsOnly bool, system string) map[string]map[string]any {
			steps := map[string]map[string]any{}
			for _, line := range rowTables[job] {
				systems, outcome := line.full, "skipped"
				if docsOnly {
					systems = line.docs
				}
				if slices.Contains(strings.Split(systems, ","), system) {
					outcome = "success"
				}
				steps[line.id] = map[string]any{"outputs": map[string]string{}, "outcome": outcome, "conclusion": outcome}
			}
			return steps
		}
		verdict := func(t *testing.T, job, mode, system, status string, steps map[string]map[string]any) (string, bool) {
			t.Helper()
			data, err := json.MarshalIndent(steps, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			step := jobs.get(job).step("verdict")
			log, _, summary, failed := runScript(t, step.get("run").str(), "", "DOCS_ONLY="+mode, "RUNNER_OS="+system, "JOB_STATUS="+status,
				"GITHUB_JOB="+job, "STEPS="+string(data), "TABLE="+step.get("env", "TABLE").str())
			if !failed && !strings.Contains(summary, "every step matches the table") {
				t.Errorf("the verdict passed without its summary:\n%s", log)
			}
			return log, failed
		}
		for _, row := range nativeRows {
			for _, runner := range row.runners {
				system := systemNames[runnerOS[runner]]
				for _, mode := range []string{"true", "false"} {
					steps := results(row.job, mode == "true", system)
					if log, failed := verdict(t, row.job, mode, system, "success", steps); failed {
						t.Errorf("%s on %s with DOCS_ONLY=%s: the expected results failed:\n%s", row.job, system, mode, log)
					}
					// The results of the other mode are what a wrong guard leaves behind.
					other := results(row.job, mode != "true", system)
					if same := fmt.Sprint(other) == fmt.Sprint(steps); !same {
						if log, failed := verdict(t, row.job, mode, system, "success", other); !failed {
							t.Errorf("%s on %s with DOCS_ONLY=%s: the results of the other mode passed:\n%s", row.job, system, mode, log)
						}
					} else if row.job != "test" || system != "Linux" {
						t.Errorf("%s on %s: both modes want the same results", row.job, system)
					}
				}
			}
		}
		edit := func(change func(steps map[string]map[string]any)) map[string]map[string]any {
			steps := results("test", false, "Linux")
			change(steps)
			return steps
		}
		for _, tc := range []struct {
			name, mode, status, want string
			steps                    map[string]map[string]any
		}{
			{"a skipped step on a full run", "false", "success", "step unit is skipped, want success", edit(func(s map[string]map[string]any) { s["unit"]["outcome"] = "skipped" })},
			{"a skipped hygiene scan on a documents-only run", "true", "success", "step hygiene is skipped, want success", edit(func(s map[string]map[string]any) { s["hygiene"]["outcome"] = "skipped" })},
			{"a step of another system that ran", "false", "success", "step windows_refusals is success, want skipped", edit(func(s map[string]map[string]any) { s["windows_refusals"]["outcome"] = "success" })},
			{"a failed step", "false", "failure", "the job is failure; step vet is failure, want success", edit(func(s map[string]map[string]any) { s["vet"]["outcome"] = "failure" })},
			{"a masked failure", "false", "success", "step vet is failure, want success", edit(func(s map[string]map[string]any) { s["vet"]["outcome"] = "failure" })},
			{"a step without a result", "false", "success", "step gofmt left no result", edit(func(s map[string]map[string]any) { delete(s, "gofmt") })},
			{"a step outside the table", "false", "success", "step extra is not in the table", edit(func(s map[string]map[string]any) { s["extra"] = s["vet"] })},
			{"a cancelled job", "false", "cancelled", "the job is cancelled", edit(func(map[string]map[string]any) {})},
			{"no mode", "", "success", "the run has no readable mode", edit(func(map[string]map[string]any) {})},
			{"another mode", "True", "success", "the run has no readable mode", edit(func(map[string]map[string]any) {})},
			{"no results", "false", "success", "step guard left no result", map[string]map[string]any{}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if log, failed := verdict(t, "test", tc.mode, "Linux", tc.status, tc.steps); !failed || !strings.Contains(log, tc.want) {
					t.Errorf("failed: %v, want a failure that says %q:\n%s", failed, tc.want, log)
				}
			})
		}
		t.Run("an unreadable table", func(t *testing.T) {
			step := jobs.get("test").step("verdict")
			data, _ := json.Marshal(results("test", false, "Linux"))
			log, _, _, failed := runScript(t, step.get("run").str(), "", "DOCS_ONLY=false", "RUNNER_OS=Linux", "JOB_STATUS=success", "GITHUB_JOB=test",
				"STEPS="+string(data), "TABLE="+strings.ReplaceAll(step.get("env", "TABLE").str(), " docs:", "\ndocs:"))
			if !failed {
				t.Errorf("a table with broken lines passed:\n%s", log)
			}
		})
	})

	t.Run("reduce", func(t *testing.T) {
		// The reducer checks its checkout, and a full run ends in civerify: a stand-in records that it was reached.
		repo := t.TempDir()
		git := func(args ...string) string {
			cmd := exec.Command("git", args...)
			cmd.Dir = repo
			cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=example-author",
				"GIT_AUTHOR_EMAIL=example-author@example.test", "GIT_COMMITTER_NAME=example-author", "GIT_COMMITTER_EMAIL=example-author@example.test")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
			return strings.TrimSpace(string(out))
		}
		git("init", "-q")
		git("commit", "-q", "--allow-empty", "-m", "example-commit")
		sha := git("rev-parse", "HEAD")
		tools := t.TempDir()
		if err := os.WriteFile(filepath.Join(tools, "go"), []byte("#!/bin/sh\necho \"stand-in: $*\"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, reducer := range reducers {
			for _, tc := range []struct {
				name, mode, selected, first, manifest string
				others                                string
				want                                  string // passed, refused or verified (handed to civerify)
			}{
				{"documents only, every shard skipped", "true", "success", "skipped", "", "skipped", "passed"},
				{"documents only, one shard ran", "true", "success", "success", "", "skipped", "refused"},
				{"documents only, one shard failed", "true", "success", "failure", "", "skipped", "refused"},
				{"documents only, a skipped shard with a manifest", "true", "success", "skipped", "{}", "skipped", "refused"},
				{"documents only, one shard cancelled", "true", "success", "cancelled", "", "skipped", "refused"},
				{"full, every shard skipped", "false", "success", "skipped", "", "skipped", "verified"},
				{"full, every shard ran", "false", "success", "success", "{}", "success", "verified"},
				{"full, one shard cancelled", "false", "success", "cancelled", "", "success", "refused"},
				{"full after a failed select, every shard skipped", "false", "failure", "skipped", "", "skipped", "verified"},
				{"no mode, every shard skipped", "", "success", "skipped", "", "skipped", "verified"},
			} {
				t.Run(reducer.job+" "+tc.name, func(t *testing.T) {
					needs := map[string]any{"select": map[string]any{"result": tc.selected, "outputs": map[string]string{"docs_only": tc.mode}}}
					for slot := 1; slot <= reducer.count; slot++ {
						result, outputs := tc.others, map[string]string{}
						if slot == 1 {
							result = tc.first
							if tc.manifest != "" {
								outputs["manifest"] = tc.manifest
							}
						}
						needs[fmt.Sprintf("%s_%d", reducer.job, slot)] = map[string]any{"result": result, "outputs": outputs}
					}
					data, err := json.MarshalIndent(needs, "", "  ")
					if err != nil {
						t.Fatal(err)
					}
					script := jobs.get(reducer.job).step("reduce").get("run").str()
					log, _, _, failed := runScript(t, script, repo, "PATH="+tools+string(os.PathListSeparator)+os.Getenv("PATH"), "NEEDS="+string(data),
						"DOCS_ONLY="+tc.mode, "GITHUB_SHA="+sha, "GITHUB_RUN_ID=1", "GITHUB_RUN_ATTEMPT=1")
					got := map[bool]string{true: "refused", false: "passed"}[failed]
					if strings.Contains(log, "stand-in: run ./internal/buildgate/civerify shards") {
						got = "verified"
					}
					if got != tc.want {
						t.Errorf("%s, want %s:\n%s", got, tc.want, log)
					}
				})
			}
		}
	})
}
