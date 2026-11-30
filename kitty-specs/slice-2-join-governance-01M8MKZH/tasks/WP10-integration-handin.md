---
work_package_id: WP10
title: Integration, size, three-OS CI and hand-in
dependencies:
- WP03
- WP09
requirement_refs:
- FR-025
- NFR-001
- NFR-002
- NFR-003
- NFR-005
- C-004
- C-005
- C-006
- C-007
- SC-002
- SC-003
- SC-005
- SC-006
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: 0de2518fc014a0b379a80e8cfeb9017ae7585068
created_at: '2026-11-30T03:44:45.067728+00:00'
subtasks:
- T049
- T050
- T051
- T052
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/buildgate/
create_intent: []
execution_mode: code_change
owned_files:
- internal/buildgate/**
- .github/workflows/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP10 - Integration, size, three-OS CI and hand-in

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Prove the whole slice on the integrated mission branch: the managed vector run exactly as CI runs it passes with zero harness gaps, every component is at or under its size gate with each figure recorded, CI is green on Linux, macOS and Windows, and the hand-in (FR-025, R1-16) reports the evidence in separate counts. This WP is the closing integration check; it adds no product behaviour.

## Context

Every other WP lands on `feat/slice-2-join-governance`. WP10 starts only when WP03 (format-2 step) and WP09 (API, CLI and wake wiring) are done, which, through WP09's dependencies, means WP01, WP02, WP04 to WP08 and WP11 are done too. Its tests need everything, plus WP11's `load_store_fixture` action and the merged seam's `controller migrate` (plan.md "What each WP's tests need").

The slice is done when SC-002 holds: 100% of the CI vectors pass against the slice-2 binary, the 3 retired ids are gone from the package, and the hand-in reports baseline ids, unchanged expectations, measured passes and unexecuted cases as separate counts. SC-003, SC-004, SC-005 and SC-006 are evidenced here too.

Binding decisions and criteria (plan.md), each with its ref:

- **WP10 criterion 1 / N2-7**: the managed run uses `--require-zero-gaps`, as CI does, so a pending vector fails it. Every CI vector is green.
- **WP10 criterion 2 / N2-2 / D4**: the real CLI write returning `acknowledgement_required` with exit 2 (the vector WP01 wrote, the code WP02 and WP09 wired) passes in the managed run, not as `outcome_unknown`.
- **WP10 criterion 3**: sizes, three-OS CI, the hand-in.
- **D14 / R1-16**: baseline 216 ids (212 CI, 4 ci:false). After: 216 minus 3 retired plus 3 replacements plus about 45 new. The 4 ci:false ids stay unexecuted by the CI gate: `lx-expired-before-sweep`, `rh-power-loss`, `rh-durable-publication`, `st-request-expiry`. Any off-CI pass is claimed only with independent evidence.
- **D1 to D3**: retired `gov-publish-second`, `gov-publish-key-reuse`, `st-newer-format`; replaced by `gov-republish`, `gov-republish-key-reuse`, `st-newer-format-3` (plus the format-2 control vector beside `st-corrupt`).
- **D6, D7, D15**: recorded expectation changes under unchanged ids (21 `session.status` expectations; the reworded `wake_not_observed` in 29 literals in 27 vectors plus 3 in `fixtures/team.json`, 32 in all; the workspace reference in the frozen team join fixtures and the join vectors built on them). WP01's `internal/contracttest/gates/frozen_fields_test.go` is the machine-checked list (N2-1); the hand-in cites it, it does not re-derive it by hand.
- **NFR-001 / SC-005**: gates from plan.md "Size budget"; contract stops at 1,100; cli is the shared budget (3,700, or the figure the lead confirmed after WP02's measure).
- **NFR-003**: full suite under 5 minutes on a Linux CI runner; slice-2 vectors add at most 60 s to the managed vector run.
- **NFR-005**: no new third-party Go module (`TestLinkedModules` and `go.mod` unchanged in requires).
- **C-004**: public hygiene; the hand-in uses placeholders only (`bus.example.test`), no secrets, token paths, tailnet names or IPs.
- **C-005 / C-006**: out-of-scope items stay out (slice 3, 4, 5 work, `identity configure`, program conversations); review blockers only for likely normal-use failures, data or security failures, a false green, a credential or revocation regression or a migration hole; at most two review rounds per checkpoint.
- **C-007**: never move the mission branch by hand; main is integrated once, on the feature branch, after landing, never on the mission branch; nothing is merged to `main` by this mission.

Where the hand-in lives (important): plan.md's WP table lists `kitty-specs/slice-2-join-governance-01M8MKZH/handin.md` under WP10, but a code WP may not own `kitty-specs` paths. The hand-in document is therefore **not an owned file of this WP**. The hand-in text is delivered two ways: (a) as the PR body draft, and (b) as a file in the worker's durable working directory outside the repository (the directory the orchestrator names at WP start; confirm the path with the orchestrator, do not guess one inside the repo). The orchestrator may later copy it into the mission record. Do not create `handin.md` under `kitty-specs/`.

## Owned files

- `internal/buildgate/**` (the size budgets table and the checks in `internal/buildgate/gates_test.go`; `internal/buildgate/vectorgate/main.go` and `vectorgate_test.go`)
- `.github/workflows/**` (`ci.yml`, `contract-test-run.yml`)

**Sanctioned out-of-map edits: none named in plan.md.** The hand-in is delivered outside the repo (see Context). If the integration run exposes a defect in another WP's files, **STOP and ask the orchestrator**; do not edit another WP's owned files, the contract package, `docs/design/contract-standard.md` or `target-design.md`.

## Branch Strategy

- Planning base: `feat/slice-2-join-governance`. Final merge target: `feat/slice-2-join-governance`.
- Execution worktrees are allocated per computed lane from `lanes.json`; work in the worktree the implement command gives you.
- Never move the mission branch by hand. Never rebase a lane; on "rebase before review", merge the mission branch into the lane (spec-kitty#7927).

Start with: `spec-kitty agent action implement WP10 --agent codex --mission slice-2-join-governance-01M8MKZH`

### Subtask T049: The managed vector run exactly as CI runs it

**Purpose**: Show that every CI vector passes against the slice-2 binary with zero harness gaps, run the way CI runs it (N2-7), including the store-migrate vectors and the CLI write that must report `acknowledgement_required` with exit 2 (N2-2).

**Steps**:

1. In the WP10 worktree, merge the mission branch into the lane if the implement command says the lane is behind (never rebase). Confirm WP03 and WP09 are both in the lane's base.
2. Build the binary the way the CI `vectors` job does (`.github/workflows/ci.yml`, job `vectors`): `go build -o bin/agent-bus ./cmd/agent-bus`.
3. Run the gate exactly as CI does: `go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci --require-zero-gaps docs/design/slice-1-contracts`. Keep the full stdout; the gate (`internal/buildgate/vectorgate/main.go`, `classify` and `out.print`) prints the passes, gaps and failures. Save it to the durable working directory for T052.
4. Read the output for these specific proofs and record the vector id of each:
   - the store-migrate vectors (WP01's `vectors/store-migrate.json`): each loads the pinned slice-1 fixture with WP11's `load_store_fixture` (SHA-256 verified), runs the seam's `controller migrate`, and reads the same pending delivery and open obligation by id after strict reopen (R1-3, N2-5). Also the `st-newer-format-3` pair (server start and `controller migrate` both refuse; source, journal and prior backup unchanged, R1-19);
   - the real CLI write vector that expects `acknowledgement_required` with exit 2 (N2-2). It is a `kind: cli` step, so confirm it ran under `--select all-ci` (not `http-only`) and is in the pass list;
   - the two-session `session.status` vector that pins no peer readiness member (N2-6) and the lockout, renew and offer vectors, so the hand-in can name them.
5. If a vector fails or a gap remains: capture the exact vector id, step and output, then **STOP and report to the orchestrator** with the likely owning WP. Do not edit the vector, the runner, the contract package or another WP's code to make it pass. A failing vector is a review finding for its owner, not something to fix here (C-006 still decides whether it blocks).
6. Run the gate a second time and confirm the result is stable: a vector that passes once and fails once is a flake and is reported as one.
7. Time the run (`time`). NFR-003 allows slice-2 vectors to add at most 60 s over the slice-1 managed run; measure the slice-1 time on `main` 8df45d9f in a scratch worktree (not by `git stash`) and record both numbers.

**Files**: no owned file changes expected. If the CI job needs a change (see T051) it is in `.github/workflows/ci.yml`.

**Validation**: exit 0 from the gate with zero gaps; the three proof groups above are named by id in the saved output; the timing is recorded.

### Subtask T050: Sizes

**Purpose**: Record every component's measured non-test production lines against its gate (NFR-001, SC-005), and keep every gate honest.

**Steps**:

1. Run `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. The budgets live in the `budgets` table in `internal/buildgate/gates_test.go`; `TestSizeGate` logs `component lines limit` per row and a `total` row (cap 30,000), then the excluded directories.
2. Record each figure beside the plan.md "Size budget" row. Expected at 8df45d9f and the plan's expectation after slice 2:

   | Component | At 8df45d9f | Plan expects | Gate |
   |---|---|---|---|
   | api | 1,257 | about 1,417 | 1,500 |
   | storage | 2,022 | about 2,082 | 2,600 |
   | identity | 578 | about 878 | 1,700 |
   | governance | 588 | about 1,188 | 1,600 |
   | membership | 1,845 | about 2,495 | 3,200 |
   | messaging | 1,806 | about 1,926 | 3,200 |
   | roster | 258 | about 298 | 500 |
   | wake | 882 | about 962 | 1,900 |
   | cli | 3,655 | about 4,000 minus N7's saving | 3,700 (shared) or the lead's confirmed figure |
   | contract | 1,087 | about 1,095 | 1,100 (stop) |
   | total | 16,449 | about 18,800 | 30,000 |

   The other rows (platform, manager, status, install, launcher) are unchanged and are recorded as measured. Do not copy the plan's expectations as results: the hand-in carries the measured figures only, with the plan's number alongside for comparison.
3. A component over its gate, or contract past 1,100, is a stop: report the component, the figure and the file or WP that grew it to the orchestrator, and do not raise the gate. The cli gate is the shared budget: if it reads over 3,700, the lead's confirmed figure (from the WP02 and WP09 exchange) is the only other acceptable limit, and you cite where it was confirmed.
4. **Any gate change only with the lead's ruling, in its own commit.** If the lead rules a gate change, make it in `internal/buildgate/gates_test.go` as one commit whose message names the ruling (who, when, the old and new figure) and touches nothing else. Never fold a gate change into another commit and never change a gate to make the run pass on your own judgment.
5. Check the non-size gates in the same package stay green: `go test -count=1 -v -run 'TestLinkedModules|TestImportGraph' ./internal/buildgate` (NFR-005, no new module; import-graph edges unchanged by the slice's new owner interfaces). If `TestImportGraph` rejects a slice-2 edge, that is a defect in the WP that added the import, reported to the orchestrator, not a rule to loosen here.
6. Do not widen the `excluded` list in `gates_test.go` to hide growth.

**Files**: `internal/buildgate/gates_test.go` only, and only under the lead's ruling.

**Validation**: `TestSizeGate` passes and its log is saved; each figure and its gate go into the hand-in table; no gate edit unless a ruling is cited.

### Subtask T051: Three-OS CI and suite time

**Purpose**: Green CI on Linux, macOS and Windows for the final PR (NFR-002, SC-006), and the suite-time evidence (NFR-003).

**Steps**:

1. Read `.github/workflows/ci.yml`. The `test` job already runs the matrix `os: [ubuntu-latest, macos-latest, windows-latest]` with `fail-fast: false`: gofmt, `go build ./...`, `go vet ./...`, `go test ./...`, the buildgate checks (`TestSizeGate|TestLinkedModules|TestImportGraph`), the stopped-store import check, slice-1 and slice-4 contract validate, and hygiene on Linux. The `vectors` job runs the managed vector gate on `ubuntu-latest` with `--require-zero-gaps`. `contract-test-run.yml` runs validate and `TestFrozenRunMatchesIndex`.
2. **Edit the workflows only if a new job or step is needed.** Likely candidates, each to be justified in the commit message: none expected. If the new store-migrate vectors or the `controller migrate` runs need something the `vectors` job lacks (for example a writable temp root), fix it there. Do not add a new third-party action, do not loosen a step, do not remove `fail-fast: false`, and do not switch `--require-zero-gaps` off. Keep `permissions: contents: read`.
3. Open the PR for the final feature branch only when the orchestrator says so (that is not a WP10 action by itself). Otherwise push the WP10 lane branch as the implement command directs; the lane's CI run is the interim signal. Record the run URLs and the per-OS conclusion. Reading CI results is `gh run list` and `gh run view`; do not re-run or cancel anyone else's run.
4. A red macOS or Windows leg is a finding: capture the failing test and log lines, decide whether it is platform code (`internal/platform/*`), a test that assumes POSIX paths or umask, or a harness issue, and report to the orchestrator with the owning WP. Do not mark a leg green by skipping tests. Note the project memory that the free account's private-repo Actions minutes can run out; if checks fail unstarted rather than failing, report that, and verify locally instead of claiming a pass.
5. NFR-003: record the Linux `go test ./...` wall time (from the CI job's log, or `time go test ./...` locally) against the 5-minute cap, and the T049 managed-run delta against 60 s.
6. Check that public hygiene holds: `go run ./cmd/hygiene` (and the CI range scan reads clean). Nothing in a workflow file may contain a secret value; the existing `HYGIENE_PRIVATE_PATTERNS` reference is a secret name, not a value.

**Files**: `.github/workflows/ci.yml`, `.github/workflows/contract-test-run.yml`, only if a justified change is needed.

**Validation**: the three `test` legs and the `vectors` job are green on the final head, with run links; suite time recorded; a workflow diff, if any, is minimal and explained.

### Subtask T052: Hand-in

**Purpose**: Deliver the done evidence (FR-025, R1-16): what passed, what was not executed, what changed and why, each reported separately and with its evidence.

**Steps**:

1. Write the hand-in text once, as markdown. Deliver it as (a) the PR body draft and (b) a file in the worker's durable working directory outside the repository (confirm the directory with the orchestrator; do not write it under `kitty-specs/` or anywhere in the repo, because this WP does not own those paths). Both copies must be identical. The PR body is a draft for the lead: send the exact copy to the orchestrator, who relays it to the lead, before anything is posted; do not open or edit a PR yourself.
2. Sections, in this order, each with evidence beside every claim:
   1. **Done table.** The slice plan's Done line item by item (slice-1 vectors still passing except the superseded; each new code with its vectors; join and governance flows; lockout, renew and list; format-2 upgrade; CI on three OSes; sizes), each row with a pointer to its evidence (vector ids, test names, run links, the saved gate output). Cover SC-001 to SC-007 by number.
   2. **Counts, kept separate (R1-16).** Report these as five distinct numbers and never add them together into one "passed" figure:
      - baseline ids: 216 (212 CI, 4 ci:false) at `main` 8df45d9f;
      - frozen ids with unchanged expectations: the count, from WP01's gate (`TestFrozenVectorIDs` and `frozen_fields_test.go`);
      - frozen ids with recorded expectation changes: D6 (21), D7 (27 vectors, 29 literals, plus 3 in `fixtures/team.json`; 32 literals in all; 7 ids are in both lists, so 41 distinct ids across D6 and D7), D15 (the team join fixtures and the join vectors built on them; name the ids from WP01's list), each by id;
      - retired ids (3): `gov-publish-second`, `gov-publish-key-reuse`, `st-newer-format`, with their replacements `gov-republish`, `gov-republish-key-reuse`, `st-newer-format-3`; and the new ids (about 45, including the format-2 control vector), listed by id from the index;
      - measured passes: the exact pass count from the T049 managed run, with the CI run link; and the unexecuted ci:false ids by name.
      Recount all of these from the package and the run output now; do not copy plan.md's estimates.
   3. **The 4 ci:false ids, by name**: `lx-expired-before-sweep`, `rh-power-loss`, `rh-durable-publication`, `st-request-expiry`. For each: not executed by the CI gate, and either "no independent evidence" or the independent evidence you can cite (a named Go test that exercises the same behaviour, with its path and a passing run). `st-request-expiry` is also one of D6's 21 changed expectations; say so. Do not claim an off-CI pass without that evidence (FR-025).
   4. **Contract changes with reasons.** Take them from this mission's `freeze.md` section "Phase-5 contract changes (slice-2)" (WP01 appends it after the seam's "Phase-5 contract changes (migrate seam)" section at `docs/design/slice-1-contracts/freeze.md`): D1 to D18 as built, each with its reason. Where the built result differs from plan.md's list, say so and cite the freeze.md row. Include the supersessions, the format-2 fence (D10), `busy` on every authenticated route (D16), roster selection (D17) and `load_store_fixture` (D18).
   5. **Sizes.** The T050 table with measured figures against gates, and the cli budget status.
   6. **CI.** The three-OS run links, the vector gate summary, the NFR-003 timings.
   7. **Migration evidence (SC-004).** The WP03 Go tests (names), the managed `store-migrate` vectors, the snapshot-restore strict-reopen test, and the 10,000-record timing (NFR-006).
   8. **Integration note.** The branch topology: work lands on `feat/slice-2-join-governance`; `main` is integrated once on the feature branch after landing, never on the mission branch; nothing is merged to `main` by this mission (C-007). Slice 5 edits the same contract files; say which of this mission's edits were appends and which in-place (C-008).
   9. **Spec Kitty findings.** Anything unexpected the mission met: workflow faults, lane or worktree anomalies, the spec-kitty#7927 rebase caveat if it came up, review-round outcomes (C-006). List each with the exact command and error. Do not paste upstream issue copy here; filing is separate and gated on Kent's sign-off. If there are none, say "none observed" only after asking the orchestrator for the mission's recorded faults.
3. Placeholders only: `bus.example.test`; no tokens, secrets, token paths, tailnet names, IPs or local usernames in the text (C-004). `go run ./cmd/hygiene` is not applicable to a file outside the repo, so read the text once for those patterns before delivering it.
4. Do not @mention anyone in the hand-in. Cite GitHub issues as `agent-bus#12` style; review refs as `R1-7`, `N2-3`, never a bare number-sign form.
5. Report the PR-body draft path and its line count to the orchestrator when T052 is done.

**Files**: none in the repo. Output: the PR body draft and the durable-directory copy.

**Validation**: every number in the hand-in traces to saved output or a run link from T049 to T051; the five counts are separate; the four ci:false ids are named; each retired id has its replacement.

## Acceptance commands

Run from the WP10 worktree after merging the mission branch into the lane:

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go test -count=1 -v -run 'TestLinkedModules|TestImportGraph' ./internal/buildgate
go test ./internal/contracttest/gates -run TestFrozenVectorIDs
go build -o bin/agent-bus ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./cmd/hygiene
```

`gofmt -l .` must print nothing. `go run ./cmd/hygiene` runs before any push. The three-OS CI run on the pushed head is the last check.

## Size budget

WP10 itself adds no product lines. `internal/buildgate` and `.github/workflows` are not budgeted components (`internal/buildgate` is in the `excluded` list), so the WP's own edits do not move any gate. The WP measures every other component (T050). Stop and report to the orchestrator before passing any gate: contract at 1,100, cli at its shared gate (3,700 or the lead's confirmed figure), api 1,500, storage 2,600, identity 1,700, governance 1,600, membership 3,200, messaging 3,200, roster 500, wake 1,900, total 30,000. cli is a shared budget: do not change cli code, and do not raise its gate, without the lead's answer.

## Definition of Done

- [ ] T049: the managed vector run exits 0 with `--require-zero-gaps` on the integrated head; the store-migrate vectors, `st-newer-format-3` pair and the `acknowledgement_required` exit-2 CLI vector are named as passing; output saved.
- [ ] T050: `TestSizeGate` passes; every component's measured figure is recorded; any gate change has the lead's ruling in its own commit.
- [ ] T051: CI green on Linux, macOS and Windows plus the `vectors` job, with run links; suite time recorded (under 5 minutes; vector delta at most 60 s); workflow edits, if any, justified.
- [ ] T052: the hand-in exists as the PR body draft and a durable-directory file, identical, with the nine sections and separate counts; sent to the orchestrator for the lead before any posting.
- [ ] `go vet ./...`, `go test ./...`, `gofmt -l .`, offline validate and `go run ./cmd/hygiene` clean; no new Go module (NFR-005).
- [ ] Nothing outside the owned files changed; nothing merged to `main`.

Completion of each subtask is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced), not by ticking a checkbox. Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each path as a separate argument.

## Risks

| Risk | Handling |
|---|---|
| A vector fails or leaves a gap in the integrated run | Capture id, step and output; stop and report with the likely owning WP; do not edit other WPs' files or the vectors. |
| A false green: a vector passes because the harness skipped or no-opped a step | Read the runner output for the proof vectors named in T049; a pending or skipped vector fails under `--require-zero-gaps`; report any suspicion. |
| cli over its shared gate | Report the figure; the lead decides; a gate change is its own commit under the ruling. |
| contract past 1,100 | Stop and report; do not change the gate. |
| macOS or Windows leg fails on a POSIX assumption | Report with the log and owning WP; never skip a test to turn it green. |
| Actions minutes exhausted, checks fail unstarted | Report; verify locally; do not claim a CI pass without a run. |
| Hand-in claims an off-CI pass without evidence | Each of the four ci:false ids is listed as unexecuted unless a named test and run back it. |
| Plan estimates copied as measurements | Recount every number from the package and run output. |
| Hand-in contains non-placeholder hosts, paths or names | Read it for them before delivering; placeholders only. |
| Main integrated onto the mission branch or lane | Forbidden (C-007); integrate once on the feature branch after landing, by the orchestrator. |

## Reviewer Guidance

The Claude Sonnet per-WP reviewer must check:

- The managed run output shows the exact CI command with `--require-zero-gaps`, exit 0, and names the store-migrate vectors, the `st-newer-format-3` pair and the `acknowledgement_required` exit-2 CLI vector; the reviewer re-runs the build and the gate once rather than trusting pasted output.
- The size table is measured (`TestSizeGate` output), complete, and every component is at or under its gate; any gate edit sits in its own commit citing the lead's ruling; the `excluded` list was not widened.
- `.github/workflows/**` edits, if any, are minimal and explained; `--require-zero-gaps`, `fail-fast: false`, the three-OS matrix and `permissions: contents: read` are intact; no new third-party action or secret value.
- The hand-in keeps the five counts separate, names the four ci:false ids with honest evidence statements, lists retired ids with replacements, lists D6, D7 and D15 by id, takes the contract-change reasons from `freeze.md`, and is hygiene-clean (placeholders only, no @mentions).
- The hand-in is not an owned file of this WP: no `handin.md` was added under `kitty-specs/`; it exists as the PR body draft and the durable-directory copy.
- No other WP's file, the contract package, `contract-standard.md` or `target-design.md` was edited; nothing was merged to `main`; no force push; no lane rebase.
- This WP's own tests need only its declared dependencies (WP03 and WP09, and through them the rest of the slice, plus WP11's action and the seam's `controller migrate`); an acceptance command that needs anything else is a finding.
