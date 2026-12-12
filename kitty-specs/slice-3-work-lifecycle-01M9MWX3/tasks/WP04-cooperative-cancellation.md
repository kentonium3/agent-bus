---
work_package_id: WP04
title: Cooperative cancellation and cancelled finish (IC-02)
dependencies:
- WP03
requirement_refs:
- FR-002
- FR-003
- FR-001
- C-006
planning_base_branch: feat/slice-3-work-lifecycle
merge_target_branch: feat/slice-3-work-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-work-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-work-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-work-lifecycle-01M9MWX3
base_commit: 7b764c3085fb5c9a087c319fc6e47fa42d00f1eb
created_at: '2026-12-12T17:04:12.225916+00:00'
subtasks:
- T015
- T016
- T017
- T018
- T019
- T039
phase: Phase 3 - Behaviour
history:
- at: '2026-12-12T11:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- internal/messaging/cancel.go
- docs/design/slice-1-contracts/vectors/work-cancel.json
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-1-contracts/schemas/http/work.cancel.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.cancel.response.schema.json
- internal/messaging/work.go
- internal/messaging/cancel.go
- docs/design/slice-1-contracts/vectors/work.json
- docs/design/slice-1-contracts/vectors/work-cancel.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 – Cooperative cancellation and cancelled finish (IC-02)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

**Read this first if you are implementing this task!**

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete. Feedback items are your implementation TODO list.
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP04 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

## Delivery posture (quoted verbatim; you write tests in this WP, so it applies to you)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Implement cooperative cancellation of begun work (O5), the `cancelled` finish (O3), cancellation of deferred pending work (PP-4) and the authority rule (PP-6).

Done when `work-cancel-begun` (now positive) and `work-cancel-cooperative-finish` pass, and every existing work vector stays green.

## Context & Constraints

- `research.md` R-02, plus folds PP-4, PP-5 and PP-6. state-machines.md O3–O6, D10, D11 and the serialization rule.
- **Sanctioned out-of-map edits:** the `work.cancel` and `work.finish` rows in `commands.go`, and the vector `work-cancel-begun` in `work.json`.

## Subtasks & Detailed Guidance

### Subtask T015 – Cancel paths

**Purpose.** Implement O5, and keep D11/O4/O6 correct (FR-002, PP-4).

**Steps.**
1. In `internal/messaging/work.go`, `cancelShape` (around :20): accept an optional boolean `force` and an optional `reason`. Remove the check that refuses `force: false`.
2. Move the non-forced logic into a new file, `internal/messaging/cancel.go`. In `cancel` (around :368), with no force or `force: false`:
   - **Pending delivery**, never begun *or deferred*: as today's D11/O4, the delivery is `withdrawn` and the obligation `cancelled`. Replace the guard "pending and ClaimEpoch==0" with "pending" (PP-4).
   - **Leased or stalled delivery, with `cancel_requested` false:** in one transaction, set `cancel_requested=true`, `cancel_requested_by`, `cancel_requested_at` and the optional `cancel_reason`. Then publish the owner-composed notice with WP03's `publishRelated`: kind `question`, sender the canceller, recipient the assignee. The subject is fixed text, for example "Cancellation requested". The body says the requester asks to stop, and that the assignee should finish with `--outcome cancelled` if no work happened, or report `completed`/`failed` honestly. It includes the reason if one was given.
   - **Already requested:** `unchanged`. No second notice.
   - **Terminal obligation:** `state_conflict`.
3. Return `ok` with `data.cancellation_requested: true` for O5.
4. `force: true` keeps its behaviour exactly (O6/D10).

### Subtask T016 – Authority (PP-6)

**Purpose.** Only the current requesting session or the project's current lead may cancel.

**Steps.**
1. The existing code already allows the requester or the current lead (freeze row D42: "non-requester `work.cancel`"). Keep using membership's `CurrentLead`.
2. Check the op-level grant in `workOps()` (around :37–45; `work.cancel` uses Grant `assign`):
   - **If the grant layer refuses a current requesting session that no longer holds `assign`** (a stepped-down lead), move the authority decision into the handler, so the requester path works. Document the change in the commit message.
   - **Either way, a worker holding a delegated `assign` grant who is neither the requester nor the current lead gets `forbidden`.**

### Subtask T017 – Cancelled finish (O3)

**Purpose.** `cancelled` is backed by a recorded request (FR-003).

**Steps.**
1. Add `cancelled` to `finishShape`'s outcome enum (around :18).
2. In `finish` (around :292), if the outcome is `cancelled` and `cancel_requested` is false, refuse with `state_conflict` and `data.reason: "cancel_not_requested"`.
3. Otherwise use exactly the guards and evidence rules of `failed`, including the stalled-recovery evidence of D8, and close the obligation as `cancelled` through `closeWork`.
4. A cancel and a finish still serialize. Whichever commits first wins; the other gets `state_conflict`.

### Subtask T018 – CLI and owning vectors

**Purpose.** Prove O3/O5 black-box (SC-001).

**Steps.**
1. `internal/cli/commands.go`: the `work.cancel` row gains `[reason-file:F|-]` or `[reason:R]`, whichever matches the existing text-input convention. The `work.finish` outcome help lists `cancelled`. This is a sanctioned row edit.
2. In `docs/design/slice-1-contracts/vectors/work.json`, turn `work-cancel-begun` into the positive O5 vector: a non-forced cancel of begun work returns `ok` with `cancellation_requested`, the assignee gets the notice, and the obligation is open. Lift any pending marker WP01 set. This is a sanctioned edit of that one vector.
3. Create `docs/design/slice-1-contracts/vectors/work-cancel.json` with the vector `work-cancel-cooperative-finish`:
   - **(a)** request cancellation, then finish `cancelled`: the obligation is `cancelled`;
   - **(b)** on a second request, request cancellation, then finish `completed`: the outcome stands;
   - **(c)** `cancelled` with no request: `state_conflict`, reason `cancel_not_requested`;
   - **(d)** a repeat request: `unchanged`, and exactly one notice;
   - **(e)** replay with the same key: the same result;
   - **(f)** a worker holding a delegated `assign` grant: `forbidden`;
   - **(g)** a third session receives no notice.
4. Index the file and add both IDs to `frozen-vector-ids.txt`.

### Subtask T019 – Ratchet

**Purpose.** FR-001's positive control.

**Steps.** The orchestrator runs the full conformance suite. Before handing in, list the existing vectors that must stay green: `work-happy`, `work-guards`, `work-capacity`, `work-cancel-pending`, `work-force-cancel`, `work-stalled-resume`, `work-stalled-finish` and the lost-response vectors. Run any of them you can without sockets. Report which ones you ran and which you could not.

### Subtask T039 – Cancel response schemas

**Purpose.** Publish the `work.cancel` result shapes with the code that produces them (moved here from WP01 on 2026-12-12).

**Steps.**
1. In `docs/design/slice-1-contracts/schemas/http/work.cancel.response.schema.json` and `docs/design/slice-1-contracts/schemas/cli/work.cancel.response.schema.json`:
   - allow `data.cancellation_requested: true` on `ok`;
   - allow `unchanged` for a repeated request.
2. Validator check 7 needs an owning vector for `work.cancel/unchanged` in both HTTP and CLI. Cover it in `work-cancel-cooperative-finish` (d) and a CLI step, or in a CLI vector beside it.
3. Append the files to freeze row D83 and regenerate the pins.

## Test Strategy

Owning vectors `work-cancel-begun` and `work-cancel-cooperative-finish`. No new Go test.

## Risks & Mitigations

- **Double notice on replay:** the notice must commit in the same transaction as the request record, so a replay returns the stored result.
- **Grant-layer refusal of a stepped-down requester (T016):** decide in the handler, and document it.

## Review Guidance

- O5 never closes the obligation.
- `cancelled` requires the request.
- Force is unchanged.
- The notice is a `question` delivered only to the assignee.
- Delegated `assign` gets `forbidden`.
- Deferred pending work cancels like D11.

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/slice-3-work-lifecycle-01M9MWX3/spec.md`, `plan.md` (the Implementation Concern Map, the test layers and the cross-mission store-format risk), `research.md`, `data-model.md` and `contracts/work-lifecycle.md`. The **"Post-plan review folds" section at the end of `research.md` overrides** any earlier decision it contradicts. The normative design is `docs/design/state-machines.md` (O1–O6, D1–D11 and serialisation) and `docs/design/target-design.md` (stall detection, roster, and the M5 kinds table). If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed (charter P12).
- **One lane, one chain.** All WPs run in order (WP01→…→WP08) in a single lane, so each WP builds on the previous one's merged code. Do not edit a later WP's files except through the sanctioned out-of-map edits named in your prompt.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Git hygiene:** commit in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets (P11, NFR-003):** nothing you add may put a bearer, credential or secret into a result, projection, notice, alert or log.
- **Contract discipline (P2, P6, NFR-001):**
  - **Each WP publishes the schemas of its own surface in the same commit as its code** (orchestrator ruling, 2026-12-12). Validator check 7 needs an owning vector for every operation/result pair, the route-count tests compare the published operations with the code, and the store schemas mirror the Go shapes. So a schema published without its code is red.
  - Sanctioned out-of-map edits for every WP: appending your schemas to freeze row D83 in `freeze.md`, regenerating `internal/contracttest/gates/testdata/freeze-rows.txt` with `-update-freeze-rows`, and adding the definitions your own surface needs to `schemas/common.schema.json`.
  - Edit JSON in place: no reserialization churn. Unchanged lines stay byte-identical.
  - Use only catalogued result codes: no new codes.
  - Every new or changed behaviour has exactly one owning black-box vector, in this WP's own vectors file. Index that file in `docs/design/slice-1-contracts/contract-tests.md`, as the existing files are, and add its IDs to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` using the gate's own update mechanism. Both edits are sanctioned out-of-map edits for every WP.
  - Before relying on a new vectors file, check that the harness loads it (`go run ./cmd/contract-test run --cli <bin> --only <id> docs/design/slice-1-contracts`). If it does not, stop and report.
  - Clock-dependent vectors follow the pattern of the existing `work-not-begun-alert` vector in `vectors/work.json`.
- **Socket tests:** your sandbox cannot open loopback sockets. Write the vectors and HTTP tests, and run what you can (`go build`, `go vet`, unit tests that need no listener, `contract-test validate`). The orchestrator runs the socket-dependent suites (`internal/api`, the conformance run and `-tags contractclock`) outside the sandbox and returns any failures to you. Say in your hand-in which checks you could not run.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds the per-component budgets of non-test `.go` lines.
  - If your change takes a component past its budget, raise that one budget by exactly the measured delta, with a one-line reason naming this WP, in the same commit as the code.
  - `contract` (contract + core + embed) and `cli` are exact budgets: they must equal the measured count.
  - Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`.
  - WP02 owns `gates_test.go`. Every other WP may edit only the budget lines of components it grew, as a sanctioned out-of-map edit, and must say so in the commit message.
- **Test budget (lean posture, plan "Test layers"):**
  - Owning checks are vectors.
  - The whole mission adds **no new top-level Go `Test` function** (plan amendment, 2026-12-12, dropped the two migration tests). Extend an existing table only where a vector cannot reach the behaviour.
  - Every test or vector names the risk it guards.
- **Before handing in:**
  - `gofmt -l .` is empty.
  - `go build ./...`, `go vet ./...`, `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`.
  - `go test -count=1` on the packages you touched, plus `./internal/buildgate` and `./internal/contracttest/gates`.
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts`.
- **Out-of-map edits:** stay inside `owned_files`. The only exceptions are the sanctioned ones named here and in your prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history <WP> --note "..."`.
- **Run no Spec Kitty command yourself if you are the Codex implementer.** The orchestrator runs every spec-kitty and git-lifecycle command.

## Branch Strategy

- **Strategy**: Planning artifacts were generated on `kitty/mission-slice-3-work-lifecycle-01M9MWX3`; completed changes merge into `feat/slice-3-work-lifecycle`.
- **Planning base branch**: feat/slice-3-work-lifecycle
- **Merge target branch**: feat/slice-3-work-lifecycle
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.

> These fields are populated automatically by `spec-kitty agent mission finalize-tasks`.
> Do NOT change them manually unless you are certain the branch topology has changed.

## Progress & Status

Progress, history, and status all live in the status event log
(`status.events.jsonl`) — never in this prompt file. Do **not** hand-edit a
history section here.

- **Record a progress note**: `spec-kitty agent tasks add-history WP04 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP04 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP04 --agent codex --mission slice-3-work-lifecycle-01M9MWX3
```
