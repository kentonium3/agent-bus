// TestCIWorkflowContract compares the CI workflows with internal/buildgate/ciroots.json
// and pins the parts that decide a required check. It reads text and does not prove that:
//   - a named command runs its tests: go test -run '^$' names the package and tests nothing;
//   - a removal is right: a command deleted together with its table entry passes, so a
//     person must review every removal from the table.

package buildgate

import (
	"cmp"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

// The two workflows, the roots table that ciselect reads and the operator's copy of the pin.
const (
	mainWorkflow  = ".github/workflows/ci.yml"
	shardWorkflow = ".github/workflows/slice1-shard.yml"
	rootsTable    = "internal/buildgate/ciroots.json"
	gateReadme    = "internal/buildgate/vectorgate/README.md"
	gateSource    = "internal/buildgate/vectorgate/main.go"
	format4Vector = "docs/design/slice-1-contracts/vectors/store-reopen.json"
)

// ciLayout is the wiring that TestCIWorkflowContract expects.
type ciLayout struct {
	condition string   // the job condition of every native row
	call      string   // the job condition of every slice-1 call
	selector  []string // the programs that the select job may run
}

type nativeRow struct {
	job, name, family string
	runners           []string
}

var (
	allRunners  = []string{"ubuntu-latest", "macos-latest", "windows-latest"} // in matrix order
	unixRunners = allRunners[:2]
	runnerOS    = map[string]string{"macos-latest": "darwin", "ubuntu-latest": "linux", "windows-latest": "windows"}

	// These jobs and the reducers own the 19 protected check names of ci.yml. The companion workflow owns all-pending.
	nativeRows = []nativeRow{
		{"test", "", "test", allRunners}, // GitHub names its rows "test (ubuntu-latest)" and so on
		{"vectors-slice4a", "Slice-4a vectors (${{ matrix.os }})", "slice4a", allRunners},
		{"vectors-slice4", "Slice-4 vectors (${{ matrix.os }})", "slice4", unixRunners},
		{"native-tmux-slice4", "Slice-4 native tmux (${{ matrix.os }})", "tmux", unixRunners},
		{"vectors-slice5", "Slice-5 vectors and rehearsals (${{ matrix.os }})", "slice5", allRunners},
		{"vectors-slice6", "Slice-6 vectors and rehearsals (${{ matrix.os }})", "slice6", allRunners},
	}
	// Each reducer owns the required slice-1 name of its runner.
	reducers = []struct {
		job, runner string
		count       int
	}{{"s1_windows", "windows-latest", 4}, {"s1_ubuntu", "ubuntu-latest", 3}, {"s1_macos", "macos-latest", 2}}
)

const (
	traceCondition  = "failure() && steps.gate.outputs.owner == 'true' && steps.gate.outputs.probe == 'failed'"
	migrationOwner  = "shard owns st-migrate-format-2"
	vectorgateRoot  = "internal/buildgate/vectorgate"
	releaseFixtures = "internal/contracttest/releasefixture/"
	sameText        = "(nothing more)"
)

// contractRuns lists every direct contract-test run. pinnedRuns holds the gates.
var contractRuns = []string{
	"slice1 run docs/design/slice-1-contracts", "test validate docs/design/slice-1-contracts", "test validate docs/design/slice-4-contracts",
	"test validate docs/design/slice-4a-contracts", "test validate docs/design/slice-5-contracts", "test validate docs/design/slice-6-contracts",
}

// pinnedRuns are scripts whose status decides a required check. Each must start with
// one text and end with the other; the lines between them are not compared. A script
// with sameText as its end must be exactly the first text.
var pinnedRuns = []struct{ file, job, step, start, end string }{
	{shardWorkflow, "gate", "sources", `set -euo pipefail
verify() {
  local head
  head="$(git -C "$1" rev-parse HEAD)"
  if [[ "$head" != "$2" ]]; then
    echo "$1 is at $head, not $2" >&2
    exit 1
  fi
}
verify . "$GITHUB_SHA"
verify format2-source "$FORMAT2_PIN"
verify format4-source "$FORMAT4_PIN"
`, sameText},
	{shardWorkflow, "gate", "gate", `set -o pipefail
log="$RUNNER_TEMP/vectorgate.txt"
SECONDS=0
trap 'printf "seconds=%s\n" "$SECONDS" >> "$GITHUB_OUTPUT"' EXIT
gate_status=0
go run ./internal/buildgate/vectorgate --shard "$SHARD" --logical-time --bin "$RUNNER_TEMP/agent-bus$EXE" --secondary-bin "$RUNNER_TEMP/agent-bus-format2$EXE" --secondary-format4-bin "$RUNNER_TEMP/agent-bus-format4$EXE" --select all-ci --require-zero-gaps --vector-timeout 15m --result-file "$RUNNER_TEMP/shard-result.json" docs/design/slice-1-contracts 2>&1 | tee "$log" || gate_status=$?
`, "\nexit \"$gate_status\"\n"},
	{mainWorkflow, "vectors-slice4a", "gate", `set -o pipefail
go run ./internal/buildgate/vectorgate --logical-time --bin "$RUNNER_TEMP/agent-bus$EXE" --secondary-bin "$RUNNER_TEMP/agent-bus-format2$EXE" --select all-ci --require-zero-gaps docs/design/slice-4a-contracts | tee "$RUNNER_TEMP/vectorgate-slice4a.txt"
`, sameText},
	{mainWorkflow, "vectors-slice4", "gate", `set -euo pipefail
export AGENT_BUS_4C_BASE_BIN="$RUNNER_TEMP/agent-bus-format3"
go run ./internal/buildgate/vectorgate --legacy-channel-meta --bin "$AGENT_BUS_4C_BASE_BIN" --secondary-bin "$RUNNER_TEMP/agent-bus-format2" --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps format3-source/docs/design/slice-4-contracts 2>&1 | tee "$RUNNER_TEMP/vectorgate-slice4-base.txt"
grep -Fx 'passed (60)' "$RUNNER_TEMP/vectorgate-slice4-base.txt"
export AGENT_BUS_4D_PRODUCT_BIN="$RUNNER_TEMP/agent-bus-release"
export AGENT_BUS_4D_TEST_BIN="$RUNNER_TEMP/hosted-integration.test"
export AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN="$RUNNER_TEMP/agent-bus-tagged"
go run -mod=readonly ./internal/buildgate/vectorgate --logical-time --bin "$RUNNER_TEMP/agent-bus" --secondary-bin "$RUNNER_TEMP/agent-bus-format2" --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts 2>&1 | tee "$RUNNER_TEMP/vectorgate-slice4.txt"
`, ""},
	{mainWorkflow, "vectors-slice5", "gate", `set -o pipefail
go run ./internal/buildgate/vectorgate --logical-time --bin "$RUNNER_TEMP/agent-bus$EXE" --secondary-bin "$RUNNER_TEMP/agent-bus-format2$EXE" --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-5-contracts | tee "$RUNNER_TEMP/vectorgate-slice5.txt"
`, sameText},
	{mainWorkflow, "vectors-slice6", "gate", `set -o pipefail
extra=()
if [[ "$RUNNER_OS" == macOS ]]; then extra+=(--allow-capability=service-manager); fi
log="$RUNNER_TEMP/vectorgate-slice6.txt"
go run ./internal/buildgate/vectorgate --bin "$RUNNER_TEMP/agent-bus$EXE" --secondary-bin "$RUNNER_TEMP/agent-bus-format2$EXE" \
  --select all-ci --require-zero-gaps --require-opt-in "${extra[@]}" docs/design/slice-6-contracts | tee "$log"
`, ""},
}

// reducerRun is the whole script of a reducer: its slots, GOOS and slot count vary.
const reducerRun = `set -euo pipefail
if [[ "$(git rev-parse HEAD)" != "$GITHUB_SHA" ]]; then echo 'the checkout is not the tested commit' >&2; exit 1; fi
if ! jq -e 'all(.[]; .result != "cancelled")' <<<"$NEEDS"; then echo 'the run was cancelled' >&2; exit 1; fi
jq -c '[%s]
  | map({slot, result: .need.result, manifest: (.need.outputs.manifest // "")})' <<<"$NEEDS" > "$RUNNER_TEMP/workers.json"
if [[ "$WORK" == omit ]]; then
  jq -e 'all(.[]; .result == "skipped" and .manifest == "")' "$RUNNER_TEMP/workers.json" || { echo 'slice 1 is omitted, but a shard ran' >&2; exit 1; }
  exit 0
fi
go run ./internal/buildgate/civerify shards --contracts docs/design/slice-1-contracts --goos %s --count %d \
  --sha "$GITHUB_SHA" --run-id "$GITHUB_RUN_ID" --attempt "$GITHUB_RUN_ATTEMPT" --workers "$RUNNER_TEMP/workers.json"
`

// ciRoot is one entry of the roots table. The table has one entry per command
// site, so a second use of a package cannot hide a deleted one.
type ciRoot struct {
	Family string   `json:"family"`
	Kind   string   `json:"kind"`
	Path   string   `json:"path"`
	Tags   []string `json:"tags"`
	OS     []string `json:"os"`
	Tree   string   `json:"tree"`
}

func (r ciRoot) String() string {
	return fmt.Sprintf("%s %s %s tags=%s os=%s tree=%s", r.Family, r.Kind, r.Path,
		strings.Join(slices.Sorted(slices.Values(r.Tags)), ","), strings.Join(slices.Sorted(slices.Values(r.OS)), ","), r.Tree)
}

type ciReader struct {
	Family       string   `json:"family"`
	Under        string   `json:"under"`
	Suffix       string   `json:"suffix"`
	ExceptSuffix string   `json:"exceptSuffix"`
	ExceptDirs   []string `json:"exceptDirs"`
}

// ciSite is one package argument of a Go command in a workflow.
type ciSite struct {
	root  ciRoot
	where string
	words []string
}

// subprocess proves that a family's own command reaches a Go command in the source.
type subprocess struct {
	via    string // the path of the family's direct root
	source string // the file that starts the subprocess
	call   string // the function that starts it
	target string // its literal package; a trailing slash means that the vector supplies the last element
	vector string // text of an active vector step that asks for it, if via is the gate
}

// indirectRoots are the table entries that no workflow step names. Seat-entry
// drivers are absent: ciselect derives them from the tree.
var indirectRoots = []struct {
	root  ciRoot
	sites []subprocess
}{
	{ciRoot{"slice4", "test", "cmd/agent-bus", nil, []string{"darwin", "linux"}, "current"}, []subprocess{
		{vectorgateRoot, "internal/contracttest/run/hosted.go", "runHostedTest", "cmd/agent-bus", `"hosted_lock"`}}},
	{ciRoot{"slice4", "test", "internal/install", nil, []string{"darwin", "linux"}, "current"}, []subprocess{
		{vectorgateRoot, "internal/contracttest/run/hosted.go", "runHostedTest", "internal/install", `"interrupt_before_publication"`}}},
	{ciRoot{"slice5", "program", "cmd/agent-bus", nil, []string{"darwin", "linux", "windows"}, "current"}, []subprocess{
		{"internal/e2e", "internal/e2e/restore_test.go", "Command", "./cmd/agent-bus", ""}}},
	{ciRoot{"slice6", "program", releaseFixtures + "wrapper", nil, []string{"darwin", "linux", "windows"}, "current"}, []subprocess{
		{"internal/e2e", "internal/e2e/install_helpers_test.go", "CommandContext", "./" + releaseFixtures + "wrapper", ""},
		{vectorgateRoot, "internal/contracttest/run/install.go", "CommandContext", module + releaseFixtures, `"wrapper"`}}},
	{ciRoot{"slice6", "program", releaseFixtures + "stall", nil, []string{"darwin", "linux", "windows"}, "current"}, []subprocess{
		{vectorgateRoot, "internal/contracttest/run/install.go", "CommandContext", module + releaseFixtures, `"stall"`}}},
}

// sourceReaders are the tests that parse files outside their own package.
var sourceReaders = []struct {
	reader         ciReader
	source, needle string
}{
	{ciReader{"slice4", "internal", ".go", "_test.go", []string{"internal/storage/storagetest"}},
		"internal/api/logops_test.go", `rel == "storage/storagetest"`},
}

// checkCIWorkflow holds the two workflows, the roots table and the sources they reach to one another.
func checkCIWorkflow(tree fs.FS, layout ciLayout) error {
	files := map[string]*yamlNode{}
	var errs []error
	for _, name := range []string{mainWorkflow, shardWorkflow} {
		text, err := fs.ReadFile(tree, name)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if files[name], err = parseYAML(string(text)); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			continue
		}
		// These settings change what a command runs or builds, and a masked failure hides that it broke.
		if found := regexp.MustCompile(`\b(BASH_ENV|GOFLAGS|GOOS|GOARCH|GOWORK|continue-on-error|secrets: inherit)\b`).Find(text); found != nil {
			errs = append(errs, fmt.Errorf("%s: unsupported setting %s", name, found))
		}
	}
	if errs != nil {
		return errors.Join(errs...)
	}
	main, shard := files[mainWorkflow], files[shardWorkflow]
	pins, err := checkPins(tree, main, shard)
	if err != nil {
		return err // every checkout and pinned build would fail with it
	}
	errs = append(errs, checkLayout(main, shard, layout), checkSelection(main))

	var sites []ciSite
	for _, row := range nativeRows {
		found, err := scanJob(main, mainWorkflow, row.job, row.family, row.runners, pins, workTerm, "guard", "verdict")
		sites, errs = append(sites, found...), append(errs, err)
	}
	for _, reducer := range reducers {
		found, err := scanJob(main, mainWorkflow, reducer.job, "slice1", []string{"ubuntu-latest"}, pins, "")
		sites, errs = append(sites, found...), append(errs, err)
	}
	found, err := scanJob(shard, shardWorkflow, "gate", "slice1", allRunners, pins, "")
	sites, errs = append(sites, found...), append(errs, err)
	found, err = scanJob(main, mainWorkflow, "select", "select", []string{"ubuntu-latest"}, pins, selectorTerm, "checkout", "preflight")
	errs = append(errs, err)
	var programs []string
	for _, site := range found {
		programs = append(programs, site.root.Path)
	}
	if !slices.Equal(programs, layout.selector) {
		errs = append(errs, fmt.Errorf("%s job select: runs Go programs %q, want %q", mainWorkflow, programs, layout.selector))
	}
	return errors.Join(append(errs, checkContracts(sites), checkRoots(tree, sites))...)
}

// checkPins returns the commit of each pinned checkout.
func checkPins(tree fs.FS, main, shard *yamlNode) (map[string]string, error) {
	format2, format4 := main.get("env", "FORMAT2_PIN").str(), shard.get("env", "FORMAT4_PIN").str()
	pins := map[string]string{"format2": format2, "format4": format4, "pre6b": main.get("env", "PRE6B_PIN").str()}
	readme, err := fs.ReadFile(tree, gateReadme)
	if err != nil {
		return nil, err
	}
	if got := shard.get("env", "FORMAT2_PIN").str(); got != format2 {
		return nil, fmt.Errorf("format-2 pin: %s has %q, %s has %q", shardWorkflow, got, mainWorkflow, format2)
	}
	if format2 == "" || !strings.Contains(string(readme), "`"+format2+"` (`FORMAT2_PIN`") {
		return nil, fmt.Errorf("format-2 pin: %s does not name %q", gateReadme, format2)
	}
	text, err := fs.ReadFile(tree, mainWorkflow)
	if err != nil {
		return nil, err
	}
	if strings.Contains(string(text), "FORMAT4_PIN") || format4 == "" || strings.Contains(string(text), format4) {
		return nil, fmt.Errorf("format-4 pin: only %s may set it", shardWorkflow)
	}
	vector, err := fs.ReadFile(tree, format4Vector)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(string(vector), "format-4 binary pinned at "+format4+".") {
		return nil, fmt.Errorf("format-4 pin: %s does not name %q", format4Vector, format4)
	}
	return pins, nil
}

func checkLayout(main, shard *yamlNode, layout ciLayout) error {
	var errs []error
	fail := func(where, format string, args ...any) {
		errs = append(errs, fmt.Errorf(where+": "+format, args...))
	}
	expect := func(where, what, got, want string) {
		if got != want {
			fail(where, "%s is %q, want %q", what, got, want)
		}
	}
	on := main.get("on")
	expect(mainWorkflow, "triggers", on.render(),
		`{pull_request: , push: {branches: [main]}, schedule: [{cron: 17 3 * * *}], workflow_dispatch: }`)
	expect(mainWorkflow, "concurrency", main.get("concurrency").render(),
		`{group: ${{ github.workflow }}-${{ github.event_name == 'pull_request' && github.ref || github.run_id }}, cancel-in-progress: ${{ github.event_name == 'pull_request' }}}`)
	expect(shardWorkflow, "triggers", shard.get("on").render(), `{workflow_call: {inputs: {`+
		`os: {required: true, type: string}, slot: {required: true, type: number}, count: {required: true, type: number}}, `+
		`outputs: {manifest: {value: ${{ jobs.gate.outputs.manifest }}}}}}`)
	for name, file := range map[string]*yamlNode{mainWorkflow: main, shardWorkflow: shard} {
		expect(name, "permissions", file.get("permissions").render(), "{contents: read}")
		expect(name, "defaults", file.get("defaults").render(), "absent") // they would move every command
		for _, id := range file.get("jobs").names() {
			for _, key := range []string{"permissions", "defaults"} {
				if file.get("jobs", id, key) != nil {
					fail(name+" job "+id, "sets %s", key)
				}
			}
		}
	}

	pin := func(where string, job *yamlNode, id, condition, start, end string) {
		step := job.step(id)
		rest, ok := strings.CutPrefix(step.get("run").str(), start)
		if !ok || end == sameText && rest != "" || end != sameText && !strings.HasSuffix(rest, end) ||
			step.get("if").str() != condition || step.get("shell").str() != "bash" {
			fail(where+" step "+id, "must have the condition %q and bash, start with %q and end with %q", condition, start, end)
		}
	}
	for _, item := range pinnedRuns {
		file, condition := main, workTerm
		if item.file == shardWorkflow {
			file, condition = shard, ""
		}
		pin(item.file+" job "+item.job, file.get("jobs", item.job), item.step, condition, item.start, item.end)
	}

	jobs := main.get("jobs")
	wantJobs := []string{"select"}
	for _, row := range nativeRows {
		where, job := mainWorkflow+" job "+row.job, jobs.get(row.job)
		wantJobs = append(wantJobs, row.job)
		expect(where, "name", job.get("name").str(), row.name)
		expect(where, "needs", job.get("needs").render(), "select")
		expect(where, "if", job.get("if").str(), layout.condition)
		expect(where, "runs-on", job.get("runs-on").str(), "${{ matrix.os }}")
		expect(where, "strategy", job.get("strategy").render(), "{fail-fast: false, matrix: {os: ["+strings.Join(row.runners, ", ")+"]}}")
		errs = append(errs, checkStepIDs(where, job))
	}
	for _, reducer := range reducers {
		where, job := mainWorkflow+" job "+reducer.job, jobs.get(reducer.job)
		wantJobs = append(wantJobs, reducer.job)
		needs, slots := []string{"select"}, []string{}
		for slot := 1; slot <= reducer.count; slot++ {
			id := fmt.Sprintf("%s_%d", reducer.job, slot)
			call, at := jobs.get(id), mainWorkflow+" job "+id
			wantJobs, needs = append(wantJobs, id), append(needs, id)
			slots = append(slots, fmt.Sprintf("{slot: %d, need: .%s}", slot, id))
			expect(at, "definition", call.render(), fmt.Sprintf(`{name: Slice-1 shard (%[1]s %[2]d/%[3]d), needs: select, if: %[4]s, `+
				`uses: ./%[5]s, with: {os: %[1]s, slot: %[2]d, count: %[3]d}}`, reducer.runner, slot, reducer.count, layout.call, shardWorkflow))
		}
		expect(where, "name", job.get("name").str(), "Slice-1 vector gate ("+reducer.runner+")")
		expect(where, "needs", job.get("needs").render(), "["+strings.Join(needs, ", ")+"]")
		expect(where, "if", job.get("if").str(), reducerCondition)
		expect(where, "runs-on", job.get("runs-on").str(), "ubuntu-latest")
		errs = append(errs, checkStepIDs(where, job))
		expect(where, "NEEDS", job.step("reduce").get("env", "NEEDS").str(), "${{ toJSON(needs) }}")
		run := fmt.Sprintf(reducerRun, strings.Join(slots, ", "), runnerOS[reducer.runner], reducer.count)
		pin(where, job, "reduce", "", run, sameText)
	}
	slices.Sort(wantJobs)
	if got := slices.Sorted(slices.Values(jobs.names())); !slices.Equal(got, wantJobs) {
		fail(mainWorkflow, "jobs are %v, want %v; add a new job to nativeRows or reducers", got, wantJobs)
	}

	where, gate := shardWorkflow+" job gate", shard.get("jobs", "gate")
	if names := shard.get("jobs").names(); !slices.Equal(names, []string{"gate"}) {
		fail(shardWorkflow, "jobs are %v, want only gate", names)
	}
	expect(where, "runs-on", gate.get("runs-on").str(), "${{ inputs.os }}")
	expect(where, "outputs", gate.get("outputs").render(), "{manifest: ${{ steps.manifest.outputs.manifest }}}")
	expect(where, "SHARD", gate.step("gate").get("env", "SHARD").str(), "${{ inputs.slot }}/${{ inputs.count }}")
	expect(where, "step probe_trace condition", gate.step("probe_trace").get("if").str(), traceCondition)
	if !strings.Contains(gate.step("gate").get("run").str(), "grep -Fxq '"+migrationOwner+"'") {
		fail(where, "step gate does not read the line %q", migrationOwner)
	}
	return errors.Join(append(errs, checkStepIDs(where, gate))...)
}

func checkStepIDs(where string, job *yamlNode) error {
	var errs []error
	seen := map[string]bool{}
	for _, step := range job.steps() {
		id := step.get("id").str()
		if id == "" {
			errs = append(errs, fmt.Errorf("%s line %d: the step has no id", where, step.line))
		} else if seen[id] {
			errs = append(errs, fmt.Errorf("%s line %d: duplicate step id %s", where, step.line, id))
		}
		seen[id] = true
	}
	if len(seen) == 0 {
		errs = append(errs, fmt.Errorf("%s: no steps", where))
	}
	return errors.Join(errs...)
}

// scanJob finds the Go commands of one job and the checkout that each runs in.
// If term is not empty, the condition of every step except the free ones must include it.
func scanJob(file *yamlNode, name, id, family string, runners []string, pins map[string]string, term string, free ...string) ([]ciSite, error) {
	job := file.get("jobs", id)
	var sites []ciSite
	var errs []error
	checkouts := map[string]string{"": "current"}
	for _, step := range job.steps() {
		label := step.get("id").str()
		if label == "" {
			label = strconv.Quote(step.get("name").str())
		}
		where := fmt.Sprintf("%s:%d job %s step %s", name, step.line, id, label)
		fail := func(err error) { errs = append(errs, fmt.Errorf("%s: %w", where, err)) }

		condition := step.get("if").str()
		if label == "probe_trace" && condition == traceCondition {
			condition = "" // the table lists the diagnostic as if it always ran
		}
		var err error
		if term != "" && !slices.Contains(free, label) {
			if condition, err = withoutGate(condition, term); err != nil {
				fail(err)
				continue
			}
		}
		oses, err := conditionOS(condition, runners)
		if err != nil {
			fail(err)
			continue
		}
		uses := step.get("uses").str()
		if strings.HasPrefix(uses, ".") || strings.HasPrefix(uses, "docker://") {
			fail(fmt.Errorf("%s can hide Go commands", uses))
		}
		if strings.HasPrefix(uses, "actions/checkout@") {
			if err := addCheckout(file, step, pins, checkouts); err != nil {
				fail(err)
			}
			continue
		}
		run := step.get("run")
		if run == nil {
			continue
		}
		source, ok := checkouts[step.get("working-directory").str()]
		if !ok {
			fail(fmt.Errorf("working directory %q is not a checkout", step.get("working-directory").str()))
			continue
		}
		commands, err := goCommands(run.text)
		if err != nil {
			fail(err)
			continue
		}
		if len(oses) == 0 && len(commands) != 0 {
			fail(errors.New("runs Go only after a failure"))
		}
		for _, command := range commands {
			if command.verb == "vet" || slices.Contains(command.packages, "./...") {
				if family != "test" || source != "current" {
					fail(fmt.Errorf("%q covers the whole tree outside the test family", strings.Join(command.words, " ")))
				}
			}
			kind := map[string]string{"build": "program", "run": "program", "test": "test", "vet": "vet"}[command.verb]
			for _, pkg := range command.packages {
				if pkg != "./..." {
					pkg = strings.TrimPrefix(pkg, "./")
				}
				sites = append(sites, ciSite{ciRoot{family, kind, pkg, command.tags, oses, source}, where, command.words})
			}
		}
	}
	return sites, errors.Join(errs...)
}

var conditionTerms = regexp.MustCompile(`^(runner\.os|'\w+'|(failure|always)\(\)|[!=]=|&&|\|\||[!() ])*$`)

// conditionOS returns the systems on which a step runs when nothing has failed.
func conditionOS(condition string, runners []string) ([]string, error) {
	text := strings.TrimSuffix(strings.TrimPrefix(condition, "${{ "), " }}")
	unsupported := fmt.Errorf("unsupported condition %q; combine only runner.os, failure() and always(), or extend conditionOS", condition)
	if !conditionTerms.MatchString(text) {
		return nil, unsupported
	}
	var out []string
	for _, runner := range runners {
		goos := runnerOS[runner]
		// With its terms replaced, the condition is a constant Go expression. GitHub ignores case.
		expression := strings.NewReplacer("runner.os", strconv.Quote(strings.Replace(goos, "darwin", "macos", 1)), "failure()", "false", "always()", "true", "'", `"`).Replace(strings.ToLower(text))
		value, err := types.Eval(token.NewFileSet(), nil, token.NoPos, cmp.Or(expression, "true"))
		if err != nil || value.Value == nil || value.Value.Kind() != constant.Bool {
			return nil, unsupported
		}
		if constant.BoolVal(value.Value) {
			out = append(out, goos)
		}
	}
	return out, nil
}

// addCheckout records which tree a checkout puts in which directory.
func addCheckout(file, step *yamlNode, pins, checkouts map[string]string) error {
	dir, ref := step.get("with", "path").str(), step.get("with", "ref").str()
	if dir == "" && ref == "" {
		return nil
	}
	source, ok := strings.CutSuffix(dir, "-source")
	if name, isEnv := strings.CutPrefix(ref, "${{ env."); isEnv {
		ref = file.get("env", strings.TrimSuffix(name, " }}")).str()
	}
	if !ok || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(ref) {
		return fmt.Errorf("checkout of %q in %q is not a pinned tree", step.get("with", "ref").str(), dir)
	}
	if source != "format3" && pins[source] != ref || source == "format3" && slices.Contains(slices.Collect(maps.Values(pins)), ref) {
		return fmt.Errorf("%s holds %s, which is not the %s pin", dir, ref, source)
	}
	checkouts[dir] = source
	return nil
}

// checkContracts compares the direct contract-test runs with the contracts that they must read.
func checkContracts(sites []ciSite) error {
	var got []string
	for _, site := range sites {
		if site.words[1] == "run" && site.root.Path == "cmd/contract-test" {
			got = append(got, site.root.Family+" "+site.words[3]+" "+site.words[len(site.words)-1])
		}
	}
	if slices.Sort(got); !slices.Equal(got, contractRuns) {
		return fmt.Errorf("contract-test runs are %q, want %q", got, contractRuns)
	}
	return nil
}

// checkRoots matches the table with the direct and indirect command sites in both directions.
func checkRoots(tree fs.FS, sites []ciSite) error {
	data, err := fs.ReadFile(tree, rootsTable)
	if err != nil {
		return err
	}
	var table struct {
		Roots   []ciRoot   `json:"roots"`
		Readers []ciReader `json:"readers"`
	}
	if err := jsonv2.Unmarshal(data, &table, jsonv2.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("%s: %w", rootsTable, err)
	}
	var errs []error
	declared, vets := map[string]int{}, 0
	for _, root := range table.Roots {
		declared[root.String()]++
	}
	take := func(root ciRoot, where string) {
		if declared[root.String()] == 0 {
			errs = append(errs, fmt.Errorf("%s: %s has no entry left for %s", where, rootsTable, root))
			return
		}
		declared[root.String()]--
	}
	for _, site := range sites {
		if site.root.Kind == "vet" {
			vets++
			continue
		}
		take(site.root, site.where)
	}
	if vets != 1 {
		errs = append(errs, fmt.Errorf("%s job test: %d whole-tree vet commands, want 1", mainWorkflow, vets))
	}
	active, err := activeSteps(tree)
	if err != nil {
		return errors.Join(append(errs, err)...)
	}
	for _, indirect := range indirectRoots {
		where := "subprocess"
		for _, site := range indirect.sites {
			where = site.source
			if err := checkSubprocess(tree, indirect.root, site, sites, active[indirect.root.Family]); err != nil {
				errs = append(errs, fmt.Errorf("%s: indirect root %s: %w", site.source, indirect.root, err))
			}
		}
		take(indirect.root, where)
	}
	for _, root := range slices.Sorted(maps.Keys(declared)) {
		if declared[root] != 0 {
			errs = append(errs, fmt.Errorf("%s: %s declares %d entries without a command: %s", familyJobs(root), rootsTable, declared[root], root))
		}
	}

	var readers []ciReader
	for _, item := range sourceReaders {
		readers = append(readers, item.reader)
		if source, err := fs.ReadFile(tree, item.source); err != nil || !strings.Contains(string(source), item.needle) {
			errs = append(errs, fmt.Errorf("%s no longer reads %s as declared (%v)", item.source, item.reader.Under, err))
		}
		if !slices.ContainsFunc(sites, func(site ciSite) bool {
			return site.root.Family == item.reader.Family && site.root.Kind == "test" && site.root.Path == path.Dir(item.source)
		}) {
			errs = append(errs, fmt.Errorf("family %s does not test %s", item.reader.Family, path.Dir(item.source)))
		}
	}
	if fmt.Sprint(table.Readers) != fmt.Sprint(readers) {
		errs = append(errs, fmt.Errorf("%s: readers are %v, want %v", rootsTable, table.Readers, readers))
	}
	return errors.Join(errs...)
}

// familyJobs names the jobs that hold the commands of a root's family.
func familyJobs(root string) string {
	family, _, _ := strings.Cut(root, " ")
	for _, row := range nativeRows {
		if row.family == family {
			return mainWorkflow + " job " + row.job
		}
	}
	return shardWorkflow + " job gate or " + mainWorkflow + " job s1_*"
}

func checkSubprocess(tree fs.FS, root ciRoot, sub subprocess, sites []ciSite, active []string) error {
	if !slices.ContainsFunc(sites, func(site ciSite) bool {
		return site.root.Family == root.Family && site.root.Path == sub.via && site.root.Tree == "current" &&
			!slices.ContainsFunc(root.OS, func(goos string) bool { return !slices.Contains(site.root.OS, goos) })
	}) {
		return fmt.Errorf("no command of the family runs %s", sub.via)
	}
	if sub.via == vectorgateRoot {
		gate, err := fs.ReadFile(tree, gateSource)
		if err != nil || !strings.Contains(string(gate), strconv.Quote(module+path.Dir(sub.source))) {
			return fmt.Errorf("the gate no longer imports it (%v)", err)
		}
		if !slices.ContainsFunc(active, func(step string) bool { return strings.Contains(step, sub.vector) }) {
			return fmt.Errorf("no active vector asks for %s", sub.vector)
		}
	}
	source, err := fs.ReadFile(tree, sub.source)
	if err != nil {
		return err
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), sub.source, source, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	found := false
	ast.Inspect(parsed, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && calls(call, sub) {
			found = true
		}
		return true
	})
	if !found {
		return fmt.Errorf("no %s call starts %s", sub.call, sub.target)
	}
	return nil
}

// calls reports an untagged call of sub.call for sub.target.
func calls(call *ast.CallExpr, sub subprocess) bool {
	name := ""
	switch function := call.Fun.(type) {
	case *ast.Ident:
		name = function.Name
	case *ast.SelectorExpr:
		name = function.Sel.Name
	}
	var arguments []string
	for _, argument := range call.Args {
		if sum, ok := argument.(*ast.BinaryExpr); ok && sum.Op == token.ADD && strings.HasSuffix(sub.target, "/") {
			argument = sum.X
		}
		text := ""
		switch argument := argument.(type) {
		case *ast.BasicLit:
			text, _ = strconv.Unquote(argument.Value)
		case *ast.Ident:
			text = argument.Name
		}
		arguments = append(arguments, text)
	}
	// Without its own argv, the hosted driver runs an untagged go test. The others must be go build.
	mode := "build"
	if name == "runHostedTest" {
		mode = "nil"
	}
	return name == sub.call && slices.Contains(arguments, sub.target) && slices.Contains(arguments, mode) && !slices.Contains(arguments, "-tags")
}

// activeSteps returns the harness steps of every active vector, by family.
func activeSteps(tree fs.FS) (map[string][]string, error) {
	out := map[string][]string{}
	names, err := fs.Glob(tree, "docs/design/slice-*-contracts/vectors/*.json")
	if err != nil {
		return nil, err
	}
	for _, name := range names {
		data, err := fs.ReadFile(tree, name)
		if err != nil {
			return nil, err
		}
		var suite struct {
			Vectors []struct {
				CI    *bool
				Steps []struct{ Harness json.RawMessage }
			}
		}
		if err := json.Unmarshal(data, &suite); err != nil || len(suite.Vectors) == 0 {
			return nil, fmt.Errorf("%s: no readable vectors (%v)", name, err)
		}
		family := strings.Replace(strings.TrimSuffix(strings.Split(name, "/")[2], "-contracts"), "slice-", "slice", 1)
		for _, vector := range suite.Vectors {
			if vector.CI == nil || *vector.CI {
				for _, step := range vector.Steps {
					out[family] = append(out[family], string(step.Harness))
				}
			}
		}
	}
	return out, nil
}

// goCommand is one Go command of a shell script. Its words have no quotes, and
// $() stands for a substitution, whose own commands are separate.
type goCommand struct {
	words, packages, tags []string
	verb                  string
}

var (
	goText       = regexp.MustCompile(`(^|[^\w./-])go(\.exe|[0-9.]+)?\s+(build|run|test|vet|install|generate|tool|list)\b`)
	goVerbs      = []string{"build", "run", "test", "vet", "install", "generate", "tool", "list"}
	hidingWords  = []string{"eval", "source", ".", "bash", "sh", "pwsh", "alias", "cd", "pushd", "popd", "case", "select", "function"}
	goValueFlags = []string{"-o", "-run", "-tags"}
	goOtherFlags = regexp.MustCompile(`^-(v|c|count=\d+|timeout=\w+|mod=readonly)$`)
)

// goCommands returns the Go commands that a script runs. Text that might run
// another one is an error.
func goCommands(script string) ([]goCommand, error) {
	shell := &shellScript{text: script}
	if err := shell.parse(false); err != nil {
		return nil, err
	}
	generated := map[string]bool{}
	var out []goCommand
	for _, command := range shell.commands {
		words := command.words
		if command.heredoc {
			if !slices.Equal(words, []string{"cat"}) || len(command.files) != 1 {
				return nil, fmt.Errorf("a heredoc feeds %q, not one generated file", words)
			}
			generated[command.files[0]] = true
		}
		if len(words) == 0 {
			continue
		}
		if words[0] == "go" {
			parsed, err := parseGoCommand(words, generated)
			if err != nil {
				return nil, fmt.Errorf("%q: %w", strings.Join(words, " "), err)
			}
			out = append(out, parsed)
			continue
		}
		program := strings.TrimSuffix(path.Base(words[0]), ".exe")
		if slices.Contains(hidingWords, words[0]) || strings.HasPrefix(words[0], "./") || strings.HasPrefix(program, "go") && program != "gofmt" ||
			slices.Contains(words, "go") || slices.ContainsFunc(words, goText.MatchString) ||
			strings.HasPrefix(words[0], "$") && len(words) > 1 && slices.Contains(goVerbs, words[1]) {
			return nil, fmt.Errorf("%q could run an unseen Go command; call go directly from the root of the checkout, or extend goCommands", strings.Join(words, " "))
		}
	}
	return out, nil
}

func parseGoCommand(words []string, generated map[string]bool) (goCommand, error) {
	command := goCommand{words: words}
	if len(words) < 2 || !slices.Contains([]string{"build", "run", "test", "vet"}, words[1]) {
		return command, errors.New("unrecognized Go command")
	}
	command.verb = words[1]
	sources := 0
	for i := 2; i < len(words); i++ {
		word := words[i]
		switch {
		case slices.Contains(goValueFlags, word) || word == "-list":
			if i++; i == len(words) {
				return command, fmt.Errorf("%s has no value", word)
			}
			if word == "-tags" {
				if !regexp.MustCompile(`^[a-z_]+(,[a-z_]+)*$`).MatchString(words[i]) {
					return command, fmt.Errorf("tags %q are not literal", words[i])
				}
				command.tags = append(command.tags, strings.Split(words[i], ",")...)
			}
		case goOtherFlags.MatchString(word):
		case generated[word] && command.verb == "build":
			sources++ // a file that this script wrote has no package root
		case regexp.MustCompile(`^\./[a-z0-9_/-]+(/\.\.\.)?$|^\./\.\.\.$`).MatchString(word):
			command.packages = append(command.packages, word)
			if command.verb == "run" {
				return command, nil // the rest belongs to the program
			}
		default:
			return command, fmt.Errorf("unrecognized argument %q", word)
		}
	}
	if len(command.packages) == 0 && sources == 0 || command.verb == "vet" && !slices.Equal(words, []string{"go", "vet", "./..."}) {
		return command, errors.New("no package, or a vet of less than the whole tree")
	}
	return command, nil
}

// shellCommand is one simple command, without leading keywords and assignments.
type shellCommand struct {
	words, files []string
	heredoc      bool
}

// shellScript splits the shell subset that the workflows use into simple commands.
type shellScript struct {
	text     string
	pos      int
	commands []shellCommand
	pending  []string // delimiters of heredocs that start after this line
}

var (
	shellKeywords = []string{"if", "then", "else", "elif", "fi", "while", "until", "do", "done", "{", "}", "!", "time"}
	assignment    = regexp.MustCompile(`^[A-Za-z_]\w*\+?=`)
)

// parse reads commands up to the end of the text, or of the group if nested.
func (s *shellScript) parse(nested bool) error {
	var command shellCommand
	var word strings.Builder
	inWord, quoted, redirect := false, false, ""
	endWord := func() error {
		if !inWord {
			return nil
		}
		text := word.String()
		switch redirect {
		case "":
			command.words = append(command.words, text)
		case "<<":
			if !quoted {
				return fmt.Errorf("heredoc delimiter %s is not quoted", text)
			}
			command.heredoc = true
			s.pending = append(s.pending, text)
		case ">", ">>":
			command.files = append(command.files, text)
		}
		word.Reset()
		inWord, quoted, redirect = false, false, ""
		return nil
	}
	endCommand := func() error {
		if err := endWord(); err != nil {
			return err
		}
		if redirect != "" {
			return fmt.Errorf("redirection %s has no target", redirect)
		}
		for len(command.words) > 0 && (slices.Contains(shellKeywords, command.words[0]) || assignment.MatchString(command.words[0])) {
			command.words = command.words[1:]
		}
		if len(command.words) > 0 || command.heredoc {
			s.commands = append(s.commands, command)
		}
		command = shellCommand{}
		return nil
	}
	for s.pos < len(s.text) {
		c, rest := s.text[s.pos], s.text[s.pos+1:]
		s.pos++
		switch {
		case c == ' ' || c == '\t':
			if err := endWord(); err != nil {
				return err
			}
		case c == '\n':
			if err := endCommand(); err != nil {
				return err
			}
			for _, delimiter := range s.pending {
				body, after, found := strings.Cut(s.text[s.pos-1:], "\n"+delimiter+"\n")
				if !found {
					return fmt.Errorf("heredoc %s has no end", delimiter)
				}
				s.pos += len(body) + len(delimiter) + 1
				s.text = s.text[:s.pos] + after
			}
			s.pending = nil
		case c == ';' || c == '&' || c == '|':
			if err := endCommand(); err != nil {
				return err
			}
		case c == ')' && nested:
			return endCommand()
		case c == '(':
			if err := endWord(); err != nil {
				return err
			}
			if err := s.parse(true); err != nil {
				return err
			}
		case c == ')' || c == '`':
			return fmt.Errorf("unsupported shell syntax %q; rewrite the step, or extend shellScript", string(c))
		case c == '#' && !inWord:
			line, _, _ := strings.Cut(rest, "\n")
			s.pos += len(line)
		case (c == '<' || c == '>') && strings.HasPrefix(rest, "("):
			s.pos++
			inWord = true
			word.WriteString("$()")
			if err := s.parse(true); err != nil {
				return err
			}
		case c == '<' || c == '>':
			if _, err := strconv.Atoi(word.String()); err == nil && !quoted {
				word.Reset() // a file descriptor
				inWord = false
			}
			if err := endWord(); err != nil {
				return err
			}
			length := len(rest) - len(strings.TrimLeft(rest, "<>&|"))
			redirect = string(c) + rest[:length]
			s.pos += length
			if !slices.Contains([]string{"<", "<<", "<<<", ">", ">>", ">&"}, redirect) {
				return fmt.Errorf("unsupported redirection %s", redirect)
			}
		case c == '\\' && strings.HasPrefix(rest, "\n"):
			s.pos++
		case c == '\\' && rest != "":
			s.pos++
			inWord = true
			word.WriteByte(rest[0])
		case c == '\'':
			text, _, found := strings.Cut(rest, "'")
			if !found {
				return errors.New("unterminated single quote")
			}
			s.pos += len(text) + 1
			inWord, quoted = true, true
			word.WriteString(text)
		case c == '"':
			inWord, quoted = true, true
			if err := s.doubleQuoted(&word); err != nil {
				return err
			}
		case c == '$':
			inWord = true
			if err := s.expansion(&word); err != nil {
				return err
			}
		default:
			inWord = true
			word.WriteByte(c)
		}
	}
	if nested {
		return errors.New("unterminated group")
	}
	if len(s.pending) != 0 {
		return errors.New("heredoc has no body")
	}
	return endCommand()
}

func (s *shellScript) doubleQuoted(word *strings.Builder) error {
	for s.pos < len(s.text) {
		c := s.text[s.pos]
		s.pos++
		switch {
		case c == '"':
			return nil
		case c == '`':
			return errors.New("unsupported backquote")
		case c == '\\' && s.pos < len(s.text):
			word.WriteByte(s.text[s.pos])
			s.pos++
		case c == '$':
			if err := s.expansion(word); err != nil {
				return err
			}
		default:
			word.WriteByte(c)
		}
	}
	return errors.New("unterminated double quote")
}

// expansion reads what follows a dollar sign. The commands of a substitution count as commands.
func (s *shellScript) expansion(word *strings.Builder) error {
	rest := s.text[s.pos:]
	switch {
	case strings.HasPrefix(rest, "((") || strings.HasPrefix(rest, "'") || strings.HasPrefix(rest, "{{"):
		return fmt.Errorf("unsupported expansion $%s", rest[:2])
	case strings.HasPrefix(rest, "("):
		s.pos++
		word.WriteString("$()")
		return s.parse(true)
	case strings.HasPrefix(rest, "{"):
		body, _, found := strings.Cut(rest, "}")
		if !found || strings.ContainsAny(body, "$`") {
			return fmt.Errorf("unsupported expansion $%s", body)
		}
		s.pos += len(body) + 1
		word.WriteString("$" + body + "}")
	default:
		word.WriteByte('$')
	}
	return nil
}

// yamlNode is a scalar, a mapping or a sequence of the YAML subset that the workflows use.
type yamlNode struct {
	line   int
	text   string
	keys   []string
	fields map[string]*yamlNode
	items  []*yamlNode
}

func (n *yamlNode) get(names ...string) *yamlNode {
	for _, name := range names {
		if n == nil {
			return nil
		}
		n = n.fields[name]
	}
	return n
}

func (n *yamlNode) str() string {
	if n == nil {
		return ""
	}
	return n.text
}

func (n *yamlNode) names() []string {
	if n == nil {
		return nil
	}
	return n.keys
}

func (n *yamlNode) steps() []*yamlNode {
	if steps := n.get("steps"); steps != nil {
		return steps.items
	}
	return nil
}

func (n *yamlNode) step(id string) *yamlNode {
	for _, step := range n.steps() {
		if step.get("id").str() == id {
			return step
		}
	}
	return nil
}

// render prints a node in one line for comparison.
func (n *yamlNode) render() string {
	var parts []string
	switch {
	case n == nil:
		return "absent"
	case n.fields != nil:
		for _, key := range n.keys {
			parts = append(parts, key+": "+n.fields[key].render())
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case n.items != nil:
		for _, item := range n.items {
			parts = append(parts, item.render())
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	return n.text
}

type yamlScanner struct {
	lines []string
	next  int
}

var yamlKey = regexp.MustCompile(`^([A-Za-z_][\w-]*):(?: +(.*))?$`)

func parseYAML(text string) (*yamlNode, error) {
	s := &yamlScanner{lines: strings.Split(text, "\n")}
	root, err := s.block(0)
	if err == nil && s.peek() >= 0 {
		err = errors.New("unexpected indentation")
	}
	if err != nil {
		return nil, fmt.Errorf("line %d: unreadable workflow: %w", s.next+1, err)
	}
	return root, nil
}

// peek skips blanks and comments. It returns the next indentation, or -1 at the end.
func (s *yamlScanner) peek() int {
	for ; s.next < len(s.lines); s.next++ {
		line := s.lines[s.next]
		if text := strings.TrimLeft(line, " "); text != "" && text[0] != '#' {
			return len(line) - len(text)
		}
	}
	return -1
}

// block reads the mapping or sequence whose lines start at indent.
func (s *yamlScanner) block(indent int) (*yamlNode, error) {
	node := &yamlNode{}
	for s.peek() == indent {
		line := s.lines[s.next][indent:]
		if node.line == 0 {
			node.line = s.next + 1
		}
		if item, ok := strings.CutPrefix(line, "- "); ok {
			if node.fields != nil {
				return nil, errors.New("sequence item in a mapping")
			}
			var value *yamlNode
			var err error
			if yamlKey.MatchString(item) {
				s.lines[s.next] = strings.Repeat(" ", indent+2) + item
				value, err = s.block(indent + 2)
			} else {
				value, err = s.scalar(item, indent)
			}
			if err != nil {
				return nil, err
			}
			node.items = append(node.items, value)
			continue
		}
		match := yamlKey.FindStringSubmatch(line)
		if match == nil || node.items != nil {
			return nil, fmt.Errorf("unsupported syntax %q", line)
		}
		if node.fields == nil {
			node.fields = map[string]*yamlNode{}
		}
		if node.fields[match[1]] != nil {
			return nil, fmt.Errorf("duplicate key %s", match[1])
		}
		value, err := s.scalar(match[2], indent)
		if err != nil {
			return nil, err
		}
		node.keys = append(node.keys, match[1])
		node.fields[match[1]] = value
	}
	if s.peek() > indent {
		return nil, errors.New("unexpected indentation")
	}
	return node, nil
}

// scalar reads the value that starts on the current line.
func (s *yamlScanner) scalar(text string, indent int) (*yamlNode, error) {
	node := &yamlNode{line: s.next + 1}
	s.next++
	if text == "|" {
		var body []string
		inner := s.peekLiteral()
		for ; s.next < len(s.lines); s.next++ {
			line := s.lines[s.next]
			if strings.TrimSpace(line) != "" && len(line)-len(strings.TrimLeft(line, " ")) < inner || inner <= indent {
				break
			}
			body = append(body, line[min(inner, len(line)):])
		}
		node.text = strings.TrimRight(strings.Join(body, "\n"), "\n") + "\n"
		return node, nil
	}
	if text, _, _ = strings.Cut(text, " #"); strings.HasPrefix(text, "#") {
		text = ""
	}
	if text = strings.TrimSpace(text); text == "" {
		if s.peek() > indent {
			return s.block(s.peek())
		}
		return node, nil
	}
	if s.peek() > indent {
		return nil, errors.New("a scalar continues on the next line")
	}
	var err error
	switch text[0] {
	case '[':
		list, ok := strings.CutSuffix(text[1:], "]")
		if !ok || strings.ContainsAny(list, `[]{}"'`) {
			return nil, fmt.Errorf("unsupported list %q", text)
		}
		for _, item := range strings.Split(list, ",") {
			node.items = append(node.items, &yamlNode{line: node.line, text: strings.TrimSpace(item)})
		}
	case '"':
		node.text, err = strconv.Unquote(text)
	case '\'':
		node.text = strings.Trim(text, "'")
	case '{', '&', '*', '!', '|', '>', '%', '@', '`', '?':
		return nil, fmt.Errorf("unsupported value %q", text)
	default:
		node.text = text
	}
	return node, err
}

// peekLiteral returns the indentation of a literal block's first line.
func (s *yamlScanner) peekLiteral() int {
	for _, line := range s.lines[s.next:] {
		if text := strings.TrimLeft(line, " "); text != "" {
			return len(line) - len(text)
		}
	}
	return 0
}

// editedTree is a tree with some files replaced.
type editedTree struct {
	fs.FS
	edits fstest.MapFS
}

func (t editedTree) Open(name string) (fs.File, error) {
	if t.edits[name] != nil {
		return t.edits.Open(name)
	}
	return t.FS.Open(name)
}

func edited(t *testing.T, tree fs.FS, name, from, to string) fs.FS {
	t.Helper()
	data, err := fs.ReadFile(tree, name)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), from) {
		t.Fatalf("%s does not contain %q", name, from)
	}
	return editedTree{tree, fstest.MapFS{name: {Data: []byte(strings.Replace(string(data), from, to, 1))}}}
}

type mutant struct{ name, file, from, to, want string }

// checkCIMutants breaks one good input at a time. Every break must be reported as such.
func checkCIMutants(t *testing.T, tree fs.FS, layout ciLayout) {
	const (
		slice4aGate = `go run ./internal/buildgate/vectorgate --logical-time --bin "$RUNNER_TEMP/agent-bus$EXE" --secondary-bin "$RUNNER_TEMP/agent-bus-format2$EXE" --select all-ci --require-zero-gaps docs/design/slice-4a-contracts`
		clockTests  = "go test -tags contractclock ./internal/api ./internal/contracttest/clockwire"
		origin      = `out="$(go test -mod=readonly -count=1 -v -tags hostedintegration,contractclock -run '^TestHostedRenewGate$' ./internal/api)"`
		call        = "    if: ${{ !cancelled() && !(needs.select.result == 'success' && needs.select.outputs.slice1 == 'omit:slice1') }}\n    uses: ./.github/workflows/slice1-shard.yml\n    with:\n      os: macos-latest\n      slot: 2\n"
		format2     = "FORMAT2_PIN: 7e40c52ca0e811e298ecc13864478b6ed42851e0"
		drifted     = "FORMAT2_PIN: 8e40c52ca0e811e298ecc13864478b6ed42851e0"
		seatVectors = "docs/design/slice-4a-contracts/vectors/seat-entry.json"

		checkoutGuard = `          if [[ "$(git rev-parse HEAD)" != "$GITHUB_SHA" ]]; then echo 'the checkout is not the tested commit' >&2; exit 1; fi` + "\n"
		cancelGuard   = `          if ! jq -e 'all(.[]; .result != "cancelled")' <<<"$NEEDS"; then echo 'the run was cancelled' >&2; exit 1; fi` + "\n"
	)
	mutants := append(slices.Clone(selectionMutants), []mutant{
		{"reducer without bash", mainWorkflow, "          WORK: ${{ steps.guard.outputs.work }}\n        shell: bash\n", "          WORK: ${{ steps.guard.outputs.work }}\n        shell: bash -n {0}\n", "job s1_windows step reduce"},
		{"gate without bash", shardWorkflow, "          SHARD: ${{ inputs.slot }}/${{ inputs.count }}\n        shell: bash\n", "          SHARD: ${{ inputs.slot }}/${{ inputs.count }}\n        shell: sh\n", "job gate step gate"},
		{"verification without bash", shardWorkflow, "        id: sources\n        shell: bash\n", "        id: sources\n        shell: sh\n", "job gate step sources"},
		{"empty source verification", shardWorkflow, "              exit 1\n            fi\n          }\n", "            fi\n          }\n", "job gate step sources"},
		{"extended slice-4a gate", mainWorkflow, `tee "$RUNNER_TEMP/vectorgate-slice4a.txt"` + "\n", `tee "$RUNNER_TEMP/vectorgate-slice4a.txt"` + "\n          true\n", "job vectors-slice4a step gate"},
		{"extended slice-5 gate", mainWorkflow, `tee "$RUNNER_TEMP/vectorgate-slice5.txt"` + "\n", `tee "$RUNNER_TEMP/vectorgate-slice5.txt"` + "\n          true\n", "job vectors-slice5 step gate"},
		{"other format-4 commit", shardWorkflow, "FORMAT4_PIN: 2", "FORMAT4_PIN: 3", "format-4 pin"},
		{"workflow defaults", mainWorkflow, "\nenv:\n", "\ndefaults:\n  run:\n    working-directory: docs\nenv:\n", "ci.yml: defaults is"},
		{"worker defaults", shardWorkflow, "\nenv:\n", "\ndefaults:\n  run:\n    working-directory: docs\nenv:\n", "slice1-shard.yml: defaults is"},
		{"job defaults", mainWorkflow, "  native-tmux-slice4:\n", "  native-tmux-slice4:\n    defaults:\n      run:\n        working-directory: docs\n", "job native-tmux-slice4: sets defaults"},
		{"masked reducer", mainWorkflow, `--workers "$RUNNER_TEMP/workers.json"`, `--workers "$RUNNER_TEMP/workers.json" || true`, "job s1_windows step reduce"},
		{"reducer without its checkout guard", mainWorkflow, checkoutGuard, "", "job s1_windows step reduce"},
		{"reducer without its cancellation guard", mainWorkflow, cancelGuard, "", "job s1_windows step reduce"},
		{"reducer without pipefail", mainWorkflow, "          set -euo pipefail\n" + checkoutGuard, checkoutGuard, "job s1_windows step reduce"},
		{"reducer of another output", mainWorkflow, ".need.outputs.manifest", ".need.outputs.other", "job s1_windows step reduce"},
		{"overwritten shard results", mainWorkflow, "go run ./internal/buildgate/civerify", "cp old.json \"$RUNNER_TEMP/workers.json\"\n          go run ./internal/buildgate/civerify", "job s1_windows step reduce"},
		{"skipped reducer", mainWorkflow, "        id: reduce\n", "        id: reduce\n        if: failure()\n", "job s1_windows step reduce"},
		{"local action", mainWorkflow, "      - id: vet\n", "      - id: local\n        uses: ./.github/actions/test\n      - id: vet\n", "job test step local"},
		{"container action", shardWorkflow, "      - id: go\n", "      - id: container\n        uses: docker://golang:1.27\n      - id: go\n", "job gate step container"},
		{"unverified candidate", shardWorkflow, "          verify . \"$GITHUB_SHA\"\n", "", "job gate step sources"},
		{"unverified format 2", shardWorkflow, "          verify format2-source \"$FORMAT2_PIN\"\n", "", "job gate step sources"},
		{"unverified format 4", shardWorkflow, "          verify format4-source \"$FORMAT4_PIN\"\n", "", "job gate step sources"},
		{"lost gate status", shardWorkflow, "          exit \"$gate_status\"\n", "", "job gate step gate"},
		{"Go only after a failure", mainWorkflow, "        id: stopped_store\n        if: " + workTerm + "\n", "        id: stopped_store\n        if: failure() && " + workTerm + "\n", "job test step stopped_store: runs Go only after a failure"},
		{"Go on fewer systems", mainWorkflow, "        id: stopped_store\n        if: ", "        id: stopped_store\n        if: runner.os != 'macOS' && ", "has no entry left for test test internal/storage/stoppedstore tags= os=linux,windows"},
		{"deleted test", mainWorkflow, clockTests, "true", "entries without a command: test test internal/contracttest/clockwire tags=contractclock"},
		{"deleted whole-tree test", mainWorkflow, "run: go test ./...", "run: true", "entries without a command: test test ./..."},
		{"deleted vet", mainWorkflow, "run: go vet ./...", "run: true", "0 whole-tree vet commands"},
		{"deleted gate", mainWorkflow, slice4aGate, "true", "job vectors-slice4a|entries without a command: slice4a program internal/buildgate/vectorgate"},
		{"deleted command in a substitution", mainWorkflow, origin, `out="$(true)"`, "entries without a command: slice4 test internal/api tags=contractclock,hostedintegration"},
		{"deleted repeat of a package", mainWorkflow, `broad="$(AGENT_BUS_4E1_LIVE=1 go test -mod=readonly -count=1 -v -tags hostedintegration ./cmd/agent-bus -run TestHostedLive)"`, "true",
			"1 entries without a command: slice4 test cmd/agent-bus tags=hostedintegration"},
		{"deleted trace build", shardWorkflow, `go build -o "$RUNNER_TEMP/trace-format2$EXE" "$RUNNER_TEMP/trace-format2.go"`, `go build -o "$RUNNER_TEMP/trace-format2$EXE" ./cmd/agent-bus`,
			"step probe_trace: internal/buildgate/ciroots.json has no entry left for slice1 program cmd/agent-bus"},
		{"deleted validation", mainWorkflow, "go run ./cmd/contract-test validate docs/design/slice-1-contracts", "go run ./cmd/contract-test validate docs/design/slice-5-contracts", "contract-test runs are"},
		{"deleted reducer command", mainWorkflow, "go run ./internal/buildgate/civerify shards --contracts docs/design/slice-1-contracts --goos windows", "true --goos windows", "job s1_windows step reduce"},
		{"orphan root", rootsTable, `"path": "internal/hostedtransport/..."`, `"path": "internal/roster"`, "entries without a command: slice4 test internal/roster"},
		{"unlisted tag", mainWorkflow, clockTests, clockTests + "\n      - id: extra\n        if: " + workTerm + "\n        run: go test -tags hostedintegration ./internal/api", "step extra: internal/buildgate/ciroots.json has no entry left for test test internal/api tags=hostedintegration"},
		{"changed operating system", mainWorkflow, "if: runner.os == 'Windows'", "if: always()", "has no entry left for test test internal/cli tags= os=darwin,linux,windows"},
		{"pinned build in the current tree", mainWorkflow, "        working-directory: format3-source\n", "", "has no entry left for slice4 program cmd/agent-bus tags= os=darwin,linux tree=current"},
		{"pinned contracts replaced", mainWorkflow, "--trace-steps format3-source/docs", "--trace-steps docs", "job vectors-slice4 step gate"},
		{"swapped checkout", mainWorkflow, "ref: ${{ env.PRE6B_PIN }}", "ref: ${{ env.FORMAT2_PIN }}", "which is not the pre6b pin"},
		{"moving checkout", mainWorkflow, "ref: ${{ env.PRE6B_PIN }}", "ref: main", `checkout of "main" in "pre6b-source" is not a pinned tree`},
		{"missing step id", mainWorkflow, "        id: hygiene\n", "", "job test line"},
		{"duplicate step id", mainWorkflow, "id: windows_refusals", "id: windows_fallback", "duplicate step id windows_fallback"},
		{"format-2 pin in ci.yml", mainWorkflow, format2, drifted, "format-2 pin"},
		{"format-2 pin in the worker", shardWorkflow, format2, drifted, "format-2 pin"},
		{"format-2 pin in the README", gateReadme, "`7e40c5", "`8e40c5", "format-2 pin"},
		{"format-4 pin back in ci.yml", mainWorkflow, "  FORMAT2_PIN:", "  FORMAT4_PIN: 218db5506eb0c79b94e8ec4179a0628713f6fe15\n  FORMAT2_PIN:", "format-4 pin"},
		{"one call without its status function", mainWorkflow, call, strings.Replace(call, "!cancelled() && ", "", 1), "job s1_macos_2: definition"},
		{"row without its status function", mainWorkflow, "    needs: select\n    if: ${{ !cancelled() }}\n    strategy:", "    needs: select\n    strategy:", "job test: if is"},
		{"reducer that GitHub cannot cancel", mainWorkflow, "    if: " + reducerCondition + "\n", "    if: always()\n", "job s1_windows: if is"},
		{"reducer that a full run can lose", mainWorkflow, "    if: " + reducerCondition + "\n", "    if: ${{ !cancelled() }}\n", "job s1_windows: if is"},
		{"reducer that ignores a failed select", mainWorkflow, "    if: " + reducerCondition + "\n", "    if: ${{ !cancelled() || needs.select.outputs.slice1 != 'omit:slice1' }}\n", "job s1_windows: if is"},
		{"reducer on another output", mainWorkflow, "    if: " + reducerCondition + "\n", "    if: ${{ !cancelled() || needs.select.outputs.slice4 != 'omit:slice1' }}\n", "job s1_windows: if is"},
		{"reducer on another value", mainWorkflow, "    if: " + reducerCondition + "\n", "    if: ${{ !cancelled() || needs.select.outputs.slice1 != 'omit:slice4' }}\n", "job s1_windows: if is"},
		{"reducer with an inverted condition", mainWorkflow, "    if: " + reducerCondition + "\n", "    if: ${{ !cancelled() || needs.select.outputs.slice1 == 'omit:slice1' }}\n", "job s1_windows: if is"},
		{"reducer with an inverted status", mainWorkflow, "    if: " + reducerCondition + "\n", "    if: ${{ cancelled() || needs.select.outputs.slice1 != 'omit:slice1' }}\n", "job s1_windows: if is"},
		{"reducer without a condition", mainWorkflow, "    if: " + reducerCondition + "\n", "", "job s1_windows: if is"},
		{"reducer condition on a native row", mainWorkflow, "    needs: select\n    if: ${{ !cancelled() }}\n    strategy:", "    needs: select\n    if: " + reducerCondition + "\n    strategy:", "job test: if is"},
		{"crossed slots", mainWorkflow, "{slot: 1, need: .s1_ubuntu_1}", "{slot: 1, need: .s1_ubuntu_2}", "job s1_ubuntu step reduce"},
		{"renamed check", mainWorkflow, "name: Slice-4a vectors (", "name: Slice 4a vectors (", "job vectors-slice4a: name is"},
		{"dropped runner", mainWorkflow, "os: [ubuntu-latest, macos-latest, windows-latest]", "os: [ubuntu-latest, macos-latest]", "job test: strategy is"},
		{"second job", mainWorkflow, "\njobs:\n", "\njobs:\n  extra:\n    runs-on: ubuntu-latest\n    steps:\n      - run: go test ./internal/api\n", "jobs are"},
		{"shared main group", mainWorkflow, "|| github.run_id }}", "|| github.ref }}", "concurrency is"},
		{"path filter", mainWorkflow, "    branches: [main]\n", "    branches: [main]\n    paths: [internal]\n", "triggers is"},
		{"masked failure", mainWorkflow, "      - id: vet\n", "      - id: vet\n        continue-on-error: true\n", "unsupported setting continue-on-error"},
		{"job omission", mainWorkflow, "        id: hosted\n        if: ", "        id: hosted\n        if: needs.select.outputs.slice4 != 'omit:slice4' && ", "step hosted: unsupported condition"},
		{"other selector", mainWorkflow, "go run ./internal/buildgate/ciselect ", "go run ./cmd/contract-test ", "job select: runs Go programs"},
		{"legacy gate flag", shardWorkflow, "--shard \"$SHARD\" --logical-time", "--shard \"$SHARD\" --logical-time --legacy-channel-meta", "job gate step gate"},
		{"gate only after a failure", shardWorkflow, "        id: gate\n", "        id: gate\n        if: " + traceCondition + "\n", "step gate: unsupported condition"},
		{"unbound trace", shardWorkflow, "steps.gate.outputs.owner == 'true' && ", "", "step probe_trace"},
		{"renamed owner line", shardWorkflow, migrationOwner, "shard runs st-migrate-format-2", "does not read the line"},
		{"wrapped Go command", mainWorkflow, "run: go build ./...", "run: env CGO_ENABLED=0 go build ./...", "could run an unseen Go command"},
		{"unreadable shell", mainWorkflow, "run: go build ./...", "run: echo `go build ./...`", "unsupported shell syntax"},
		{"unreadable package", mainWorkflow, "run: go build ./...", "run: go build $PACKAGES", "unrecognized argument"},
		{"unreadable workflow", mainWorkflow, "    needs: select\n", "    needs: &all select\n", "unreadable workflow"},
		{"ambient Go flags", mainWorkflow, "\nenv:\n", "\nenv:\n  GOFLAGS: -tags=contractclock\n", "unsupported setting GOFLAGS"},
		{"moved subprocess target", "internal/contracttest/run/hosted.go", `x.runHostedTest(ctx, "internal/install",`, `x.runHostedTest(ctx, "internal/platform",`, "no runHostedTest call starts internal/install"},
		{"lost release helper", "internal/e2e/install_helpers_test.go", `"./internal/contracttest/releasefixture/wrapper"`, `"./internal/contracttest/releasefixture/stall"`, "releasefixture/wrapper"},
		{"lost gate import", gateSource, `"` + module + `internal/contracttest/run"`, `"` + module + `internal/contracttest/other"`, "the gate no longer imports it"},
		{"undeclared indirect root", rootsTable, releaseFixtures + "stall", releaseFixtures + "other", "has no entry left for slice6 program " + releaseFixtures + "stall"},
		{"removed reader", rootsTable, `"exceptSuffix": "_test.go"`, `"exceptSuffix": ""`, "readers are"},
		{"unreadable vectors", seatVectors, `"vectors"`, `"others"`, "no readable vectors"},
	}...)
	for _, gate := range []struct{ file, step, command string }{
		{shardWorkflow, "job gate step gate", `--require-zero-gaps --vector-timeout 15m --result-file "$RUNNER_TEMP/shard-result.json" docs/design/slice-1-contracts 2>&1 | tee "$log"`},
		{mainWorkflow, "job vectors-slice4a step gate", `--require-zero-gaps docs/design/slice-4a-contracts | tee "$RUNNER_TEMP/vectorgate-slice4a.txt"`},
		{mainWorkflow, "job vectors-slice4 step gate", `--require-zero-gaps --require-zero-exclusions --trace-steps format3-source/docs/design/slice-4-contracts 2>&1 | tee "$RUNNER_TEMP/vectorgate-slice4-base.txt"`},
		{mainWorkflow, "job vectors-slice4 step gate", `--require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts 2>&1 | tee "$RUNNER_TEMP/vectorgate-slice4.txt"`},
		{mainWorkflow, "job vectors-slice5 step gate", `--require-zero-gaps --vector-timeout 15m docs/design/slice-5-contracts | tee "$RUNNER_TEMP/vectorgate-slice5.txt"`},
		{mainWorkflow, "job vectors-slice6 step gate", `--require-zero-gaps --require-opt-in "${extra[@]}" docs/design/slice-6-contracts | tee "$log"`},
	} {
		_, contract, _ := strings.Cut(gate.command, "docs/design/")
		contract = strings.Fields(contract)[0]
		mutants = append(mutants,
			mutant{"gaps allowed in " + contract, gate.file, gate.command, strings.TrimPrefix(gate.command, "--require-zero-gaps "), gate.step},
			mutant{"masked " + contract, gate.file, gate.command, gate.command + " || true", gate.step})
	}
	for _, tc := range mutants {
		t.Run(tc.name, func(t *testing.T) {
			err := checkCIWorkflow(edited(t, tree, tc.file, tc.from, tc.to), layout)
			if err == nil {
				t.Fatal("the change passed")
			}
			t.Log(err)
			for _, want := range strings.Split(tc.want, "|") {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("the error does not mention %q", want)
				}
			}
		})
	}

	// The guard rule forbids these two forms in ci.yml, but the parser must still read them.
	for condition, want := range map[string][]string{
		"always() || failure()":                   {"darwin", "linux", "windows"},
		"${{ always() && runner.os != 'macOS' }}": {"linux", "windows"},
	} {
		t.Run("parsed "+condition, func(t *testing.T) {
			got, err := conditionOS(condition, allRunners)
			if slices.Sort(got); err != nil || !slices.Equal(got, want) {
				t.Errorf("%v (%v), want %v", got, err, want)
			}
		})
	}
	for _, condition := range []string{"failure()", "failure() && runner.os == 'Windows'", "always() && runner.os != 'macOS'"} {
		t.Run("accepted "+condition, func(t *testing.T) {
			if err := checkCIWorkflow(edited(t, tree, mainWorkflow, "        if: always() && "+workTerm+"\n        shell", "        if: "+condition+" && "+workTerm+"\n        shell"), layout); err != nil {
				t.Error(err)
			}
		})
	}
}

// checkGoCommands covers the shell forms that the workflows use, and forms that could hide a command.
func checkGoCommands(t *testing.T) {
	for _, tc := range []struct{ name, script, want string }{
		{"continuation", "go run ./internal/gate --bin \"$BIN\" \\\n  --select all | tee \"$log\" || status=$?\n", "run ./internal/gate"},
		{"substitutions", "out=\"$(go test -tags a,b -run '^(X|Y)$' ./internal/api)\" || { printf '%s\\n' \"$out\"; exit 1; }\ndone < <(go build ./cmd/x)\n",
			"test ./internal/api a,b; build ./cmd/x"},
		{"assignment prefix", "BIN=\"$TEMP/bin\" go test -count=1 -tags a ./cmd/x -run '^T$'\n", "test ./cmd/x a"},
		{"loops and conditions", "for i in 1 2; do\n  go test ./a ./b\ndone\nif go build ./c; then exit; fi\n", "test ./a; test ./b; build ./c"},
		{"comments and quotes", "# go test ./a\ngrep 'x # y' file # go test ./b\n", ""},
		{"generated program", "cat > \"$T/trace.go\" <<'GO'\npackage main // go test ./a\nGO\ngo build -o \"$T/trace\" \"$T/trace.go\" 2>&1 | tee x\ngo run ./cmd/x run\n", "build; run ./cmd/x"},
		{"temporary file without a source", "go build -o \"$T/trace\" \"$T/trace.go\"\n", "error"},
		{"open heredoc", "cat > \"$T/x.go\" <<GO\n$X\nGO\n", "error"},
		{"heredoc as a script", "bash <<'X'\ngo test ./a\nX\n", "error"},
		{"piped heredoc", "cat <<'X' | bash\ngo test ./a\nX\n", "error"},
		{"nested shell", "bash -c 'go test ./a'\n", "error"},
		{"script file", "./scripts/test.sh\n", "error"},
		{"Go in a variable", "\"$GO\" test ./a\n", "error"},
		{"other Go", "/usr/local/go/bin/go1.27 test ./a\n", "error"},
		{"other directory", "cd format3-source && go build ./cmd/x\n", "error"},
		{"Go directory flag", "go -C other build ./cmd/x\n", "error"},
		{"overlay", "go build -overlay=x ./cmd/x\n", "error"},
		{"computed tags", "go test -tags \"$TAGS\" ./a\n", "error"},
		{"workflow expression", "go test ${{ matrix.package }}\n", "error"},
		{"other Go verb", "go generate ./a\n", "error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commands, err := goCommands(tc.script)
			if (err != nil) != (tc.want == "error") {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
			if err != nil {
				return
			}
			var got []string
			for _, command := range commands {
				if len(command.packages) == 0 {
					got = append(got, command.verb)
				}
				for _, pkg := range command.packages {
					got = append(got, strings.TrimSpace(command.verb+" "+pkg+" "+strings.Join(command.tags, ",")))
				}
			}
			if strings.Join(got, "; ") != tc.want {
				t.Errorf("commands = %q, want %q", got, tc.want)
			}
		})
	}
}
