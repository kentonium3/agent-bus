---
work_package_id: WP08
title: Work read facts, MCP tools, help and README (IC-07)
dependencies:
- WP06
requirement_refs:
- FR-008
- FR-010
- NFR-004
- NFR-005
planning_base_branch: feat/slice-3-work-lifecycle
merge_target_branch: feat/slice-3-work-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-work-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-work-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-work-lifecycle-01M9MWX3
base_commit: a6b4157d6196daeaeed20fc412920e499cf7f708
created_at: '2026-12-12T20:06:46.981583+00:00'
subtasks:
- T033
- T034
- T035
- T036
- T037
phase: Phase 4 - Surfaces
history:
- at: '2026-12-12T11:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- docs/design/slice-1-contracts/vectors/work-read-facts.json
execution_mode: code_change
model: ''
owned_files:
- internal/messaging/obligations.go
- internal/wake/tools.go
- internal/wake/tools_test.go
- internal/wake/testdata/**
- docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json
- internal/cli/help.go
- README.md
- docs/design/slice-1-contracts/vectors/work-read-facts.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP08 – Work read facts, MCP tools, help and README (IC-07)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP08 --note "..."` (stored in the status event log).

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

Make the new facts readable, update the agent-facing tool contracts and help, and close the mission's surfaces.

Done when `work-read-facts` and the wake descriptor tests pass, the help and README describe every action, and the measured sizes are recorded.

## Context & Constraints

- `research.md` R-07 and R-08. The participation skill outside the repository belongs to the cutover mission (lead, 2026-12-12); do not look for it.
- **Sanctioned out-of-map edit:** the wake tool handler wiring file for `work_defer`, if it is not `tools.go`.

## Subtasks & Detailed Guidance

### Subtask T033 – obligation_view facts

**Purpose.** Inspect cancellation, defer and stall without private store access (FR-008).

**Steps.**
1. In `internal/messaging/obligations.go`, `obligationView` (around :35) and `readWork` (around :51) fill the optional `cancellation`, `last_defer` and `stall {rule, since}`.
2. `stall` is computed from messaging's own facts and membership status:
   - pending past its not-begun deadline, with the assignee current → `not_begun`;
   - leased past `last_activity_at + threshold` → `inactive`;
   - stalled → `delivery_stalled`;
   - pending with the assignee not current → `assignee_gone`.

   Do not read manager alert records (P3).
3. Reads stay nonconsuming, and successor-lead access is unchanged.

### Subtask T034 – Owning vector for read facts

**Steps.** Create `docs/design/slice-1-contracts/vectors/work-read-facts.json` with the vector `work-read-facts`:
- create a cancellation request, a defer and an inactive stall;
- read as the assignee, the lead and a successor lead; each sees the facts;
- assert that a second read returns identical output (nonconsuming).

Index the file and add the ID to `frozen-vector-ids.txt`.

### Subtask T035 – MCP tool descriptors (FR-010)

**Steps.**
1. In `internal/wake/tools.go`, `frozenToolDescriptors` (around :450–470):
   - `work_cancel`: `force` becomes an optional boolean; add `reason`;
   - `work_finish`: the outcome enum gains `cancelled`;
   - `message_send`: add `relates_to`;
   - add a new tool, `work_defer`, with a description that says it is holder-only and requires the no-external-effect declaration.
   Make each description state plainly which action reads, begins, discusses, defers or finishes.
2. Update `docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json` (`properties.tools.const`) and `internal/wake/testdata/tool-schema-bundles.json` to match, byte for byte.
3. `TestToolDescriptors` asserts 20 tools; it becomes 21. Wire `work_defer` to the `work.defer` op the way `work_begin` is wired.
4. Capacity tools are not added (R-08).

### Subtask T036 – CLI help and README

**Steps.**
1. In `internal/cli/help.go`, add help text for `work defer`, `capacity request` and `capacity read`, and update `work cancel` (cooperative versus `--force`), `work finish` (`cancelled`) and `message send` (`--relates-to`).
2. In `README.md`, add a short "Work actions" table in the existing work section, with one line each for read, begin, discuss (`--relates-to`), defer, finish and cancel (cooperative and force). Say what closes an obligation and what never does. Use generic names only.

### Subtask T037 – Final measurement

**Steps.** Run the full local CI mirror you can run without sockets. Record the measured component sizes against their budgets in your hand-in, and the history note, so the orchestrator's lean audit can cite them.

## Test Strategy

Owning vector `work-read-facts`. The existing wake descriptor tests are updated, not duplicated.

## Risks & Mitigations

- **Descriptor byte pin:** regenerate both pinned copies from one source.
- **`stall` computed differently from the manager rules:** reuse the same threshold helper and the same guards.

## Review Guidance

- The facts are visible to the assignee, the lead and a successor lead.
- Reads stay nonconsuming.
- 21 tools, with descriptions distinguishing the actions.
- The README table is accurate against the code.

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

- **Record a progress note**: `spec-kitty agent tasks add-history WP08 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP08 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP08 --agent codex --mission slice-3-work-lifecycle-01M9MWX3
```


## Amendment 2026-12-12 (smaller cut)

Per the lead ruling 2026-12-12 19:04Z (bus discussion lead-a-slice3-smaller-cut), under Kent's 2026-12-12 decisions D4 (cutover needs slice 3 stall detection) and D5 (cutover on 2026-12-13): do T036 (CLI help and README, for what landed) and T037 (final measurement) only. T033, T034 and T035 are not applicable here and move to the follow-up mission with FR-006 and FR-008. The README's known-limitations list still carries the WP08 carry items that concern landed work.
