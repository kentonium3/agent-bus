---
work_package_id: WP19
title: CI on three OSes, live-check runbook, vector report
dependencies:
- WP01
- WP02
- WP03
- WP04
- WP05
- WP06
- WP07
- WP08
- WP09
- WP10
- WP11
- WP12
- WP13
- WP14
- WP15
- WP16
- WP17
- WP18
requirement_refs:
- FR-014
- NFR-002
- NFR-003
- SC-002
- SC-003
- SC-006
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: b9ad0dc5862f40fff54ffd701acbad114eabfa58
created_at: '2026-11-30T04:08:37.155704+00:00'
subtasks:
- T083
- T084
- T085
- T086
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: scripts/
create_intent:
- docs/reports/slice-5-status-operations/vector-report.md
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- .github/workflows/ci.yml
- scripts/live-check.sh
- docs/reports/slice-5-status-operations/vector-report.md
role: implementer
tags: []
tracker_refs: []
---

# WP19: CI on three OSes, live-check runbook, vector report

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Close the slice: run the slice-5 vectors and the restore rehearsals in CI on Linux, macOS and Windows,
extend the live-check runbook script with the slice-5 operator steps (program root and hat only, both
guards), and write the slice-5 vector report with the OI-56 measurement and its runner class.

## Context

- `.github/workflows/ci.yml` today (read it in full) has two jobs:
  - `test`: matrix `os: [ubuntu-latest, macos-latest, windows-latest]`; gofmt, `go build ./...`,
    `go vet ./...`, `go test ./...`, the buildgate tests
    (`go test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`), the
    stoppedstore import test, `contract-test validate` for slice 1 and `--deferred` for slice 4, and the
    Linux-only hygiene step.
  - `vectors`: "Slice-1 vector gate", `runs-on: ubuntu-latest`, builds `bin/agent-bus` and runs
    `go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci --require-zero-gaps docs/design/slice-1-contracts`
    with a summary step.
- **WP04 already made one sanctioned edit to `ci.yml`** (lead ruling 21:39Z): a `contract-test validate`
  step for `docs/design/slice-5-contracts` and the vector gate's selection of the slice-5 package. You own the
  file now: KEEP WP04's steps (you may move them into the job structure below, but the new package must stay
  inside both gates, never outside one).
- Plan decisions for CI (R2-13): the **slice-1 full-suite vector gate stays Linux-only** (existing pattern;
  `cl-install` needs `loosen_config_dir`, which is non-Windows); the **slice-5 vectors and the restore
  rehearsals run on all three OSes** with a per-runner executable suffix (`.exe` on Windows) built at
  `$RUNNER_TEMP/agent-bus$EXE`.
- WP18 wrote `internal/e2e/{restore,compact,reopen}_test.go`; `go test ./...` in the `test` job already runs
  them on all three OSes. The OI-56 test prints one line:
  `OI-56 population sessions=50 messages=5000 obligations=500 observations=100 reopen_ms=<n> status_ms=<n> goos=<os> goarch=<arch> cpus=<n>`.
- `scripts/live-check.sh` (POSIX sh, 391 lines) is slice 1's live-check: usage
  `live-check.sh --bin PATH --root DIR --hat NAME --port N [--guard PATH]... [--guard-port P]... [--dry-run]`;
  a real run refuses without at least one `--guard` and one `--guard-port`; it refuses a root overlapping a
  guard path or a guard port equal to `--port`; the dry run prints the planned steps; guard evidence
  (`guards.before`, `guards.after`) is compared. Extend it; do not weaken any refusal.
- The slice-5 live check (plan.md "Live-check runbook", quickstart.md "Live check"): with a new, previously
  nonexistent root, the program hat, a free port and both guards:
  1. server stopped: `controller migrate --root R --plan --json` is `unchanged`;
  2. start; `controller status --root R --json` validates, names no path, heartbeats `fresh`;
  3. `controller snapshot --root R --json`; generation unchanged;
  4. stop; `controller compact --root R --json`: `ok`, file not larger, digest equal;
  5. restore the snapshot (`--snapshot <name>`, then `--confirm <digest>` from the `confirmation_required`
     reply); follow the post-restore runbook through issuing one registration key with the new operator
     bearer;
  6. every stderr log line validates (JSON per line); no secret marker appears.
- The slice-1 report is the model: `docs/reports/slice-1-walking-skeleton/vector-report.md` ("How it was
  run", "Counts" table `selected | passed | product failures | harness gaps`, "Harness gaps", "Product
  failures", "Not in CI").

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- "Fixes within gates" means: if a CI step you add fails because of product code, REPORT the failure with
  the step and vector or test name to the lead; do not edit product code, contracts or tests in this WP.
- The live check runs ONLY on the program's own root and hat, a new previously nonexistent root, with both
  guards; you deliver the script and its dry run; the real run is the orchestrator's, with its guards. Never
  run the script against any existing bus root.
- The vector report names the runner class (for example "GitHub-hosted ubuntu-latest, 4 vCPU") and never a
  machine or host name.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane: on "Rebase before review", merge the mission branch into the lane
instead (spec-kitty/spec-kitty#7927). Never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP19 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T083: CI jobs on three OSes

**Purpose**: SC-002, SC-003, NFR-003 enforced by CI.

**Steps**:
1. Keep the `test` job as is, including WP04's slice-5 `contract-test validate` step.
2. Keep the `vectors` job (slice-1 gate) Linux-only, unchanged except for its name if you need to
   distinguish it.
3. Add (or reshape WP04's step into) a job `vectors-slice5` with matrix
   `os: [ubuntu-latest, macos-latest, windows-latest]`, `fail-fast: false`, `shell: bash` for every `run`,
   the same checkout and setup-go steps, then:
   ```yaml
   - name: Build a fresh binary
     shell: bash
     run: |
       EXE=; [[ "$RUNNER_OS" == Windows ]] && EXE=.exe
       echo "EXE=$EXE" >> "$GITHUB_ENV"
       go build -o "$RUNNER_TEMP/agent-bus$EXE" ./cmd/agent-bus
   - name: Slice-5 vector gate (require zero harness gaps)
     shell: bash
     run: set -o pipefail; go run ./internal/buildgate/vectorgate --bin "$RUNNER_TEMP/agent-bus$EXE" --select all-ci --require-zero-gaps docs/design/slice-5-contracts | tee "$RUNNER_TEMP/vectorgate-slice5.txt"
   - name: Restore and compact rehearsals, OI-56
     shell: bash
     run: go test -count=1 -v -run 'TestRestoreRehearsals|TestCompactRehearsal|TestOI56StrictReopen' ./internal/e2e | tee "$RUNNER_TEMP/rehearsals.txt"
   ```
   plus a summary step (as the `vectors` job's) that appends the gate output and the `OI-56 population`
   line to `$GITHUB_STEP_SUMMARY`.
4. Make sure no step prints the environment and no secret is echoed; keep `permissions: contents: read`.
5. Validate the YAML locally (`go run` cannot parse workflows; use a careful read plus, if available
   offline, a YAML parse with the repository's existing tooling; no network).

**Files**: `.github/workflows/ci.yml`.

**Validation**: the YAML parses; the job names and commands match the plan; WP04's steps are still present.

### Subtask T084: Live-check script extension

**Purpose**: The operator's end-to-end check of the slice-5 surfaces (FR-014's runbook exercised).

**Steps**:
1. Extend `scripts/live-check.sh` after the slice-1 steps with the six slice-5 steps from Context, using the
   same helper style (`refuse`, evidence files under the work directory, exit status aggregation).
2. Root rule: refuse a `--root` that already exists (the slice-5 check needs a new, previously nonexistent
   root); keep every slice-1 guard refusal.
3. Step 5 reads `expected_digest` from the `confirmation_required` reply (parse with the tools the script
   already uses; no new dependency), re-runs with `--confirm`, then `install configure` with the new
   `R/operator.bearer` (never `cat` it), issues one key and checks `ok`.
4. Step 6: check each line of the server's captured stderr is one JSON object (the script's existing
   parsing approach) and that none contains a bearer value or registration key the run produced (compare
   against the files' contents without printing them).
5. `--dry-run` lists all steps, including the six new ones, and touches nothing.

**Files**: `scripts/live-check.sh`.

**Validation**:
```sh
sh -n scripts/live-check.sh
d=$(mktemp -d); sh scripts/live-check.sh --bin "$d/agent-bus" --root "$d/new-root" --hat example-hat --port 8443 --guard "$d" --guard-port 1 --dry-run
```
The dry run must list the slice-5 steps; a root that already exists is refused (test with `--root "$d"` in a
dry run if the refusal applies to dry runs, otherwise document it). Note that `--guard "$d"` overlapping the
root is refused by design; use two separate temp dirs.

### Subtask T085: The slice-5 vector report

**Purpose**: Record what passed, how, and the OI-56 measurement (SC-005).

**Steps**:
1. Create `docs/reports/slice-5-status-operations/vector-report.md` in the slice-1 report's structure:
   "How it was run" (the exact commands of T083 and WP18's acceptance, OS, Go toolchain, commit placeholder
   to be filled by the orchestrator), "Counts" (slice-5 gate per OS: selected, passed, product failures,
   harness gaps; slice-1 gate on Linux), "Harness gaps" (must be none), "Product failures" (must be none),
   "Not in CI".
2. Add a section "OI-56 strict reopen" with a table: population (sessions 50, messages 5,000, obligations
   500, observations 100), `reopen_ms`, `status_ms`, OS, runner class, pass criterion (< 1 s on Linux CI),
   verdict. Fill the values from a local run of WP18's test now and mark them "local run"; the orchestrator
   replaces them with the CI run's line.
3. Add a section "Restore rehearsals" listing each WP18 subtest and its result per OS.
4. Add "Gates": `TestSizeGate` final counts per component (from a local run), `TestLinkedModules`,
   `TestImportGraph` results.

**Files**: `docs/reports/slice-5-status-operations/vector-report.md` (new, about 80 lines).

**Validation**: no host or machine name; counts match the commands' output; the OI-56 line's values are
copied, not invented.

### Subtask T086: Full local run and hand-off

**Purpose**: One complete pass of every gate before the mission review.

**Steps**:
1. Run the full Acceptance block below on your OS.
2. Record each command's result in the completion note; for anything that fails, report it with the
   command and the vector or test name (no fix here).

**Files**: none.

**Validation**: Acceptance.

## Acceptance

Runnable with WP01-WP18 merged (all are dependencies):

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go build ./...
go vet ./...
go test ./...
go test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts
EXE=; [ "$(go env GOOS)" = windows ] && EXE=.exe
out=${RUNNER_TEMP:-$(mktemp -d)}; go build -o "$out/agent-bus$EXE" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin "$out/agent-bus$EXE" --select all-ci --require-zero-gaps docs/design/slice-5-contracts
go run ./internal/buildgate/vectorgate --bin "$out/agent-bus$EXE" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
sh -n scripts/live-check.sh
# live-check dry run with both guards (two separate temp dirs, a new root, a free port)
```

## Definition of Done

- CI runs the slice-5 vector gate and the restore rehearsals on Linux, macOS and Windows with a per-runner
  executable suffix; the slice-1 vector gate stays Linux-only; WP04's slice-5 validate step is kept.
- `scripts/live-check.sh` has the six slice-5 steps, refuses an existing root, keeps both guard
  refusals, and its dry run lists everything.
- `docs/reports/slice-5-status-operations/vector-report.md` exists with counts, gaps, failures, the OI-56
  measurement and the runner class.
- Every Acceptance command passes locally, or its failure is reported with names.
- Each subtask recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Windows path and shell differences** in CI: every `run` uses `shell: bash`; the binary path is built
  from `$RUNNER_TEMP` and `$EXE`.
- **Dropping WP04's gate wiring** while restructuring: the Definition of Done checks it; the reviewer diffs
  against WP04's version.
- **A live-check step that leaks a secret** to the log: never print bearer files; compare by content.
- **Long CI time** from the OI-56 population on three OSes: the e2e step is its own job, in parallel.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Diff `ci.yml` against main and against WP04's edit: the slice-5 package is inside the validate step and
  the vector gate; the slice-1 gate is unchanged and Linux-only; the slice-5 jobs cover three OSes.
- Run the live-check dry run yourself with two temp dirs; check the existing-root refusal and both guards.
- Check the report contains no host, machine or account name, and that its numbers trace to command output.
