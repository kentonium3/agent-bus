---
work_package_id: "WP07"
title: "Capacity proposals (IC-06)"
dependencies:
- "WP06"
requirement_refs:
- "FR-006"
planning_base_branch: "feat/slice-3-work-lifecycle"
merge_target_branch: "feat/slice-3-work-lifecycle"
branch_strategy: "Planning artifacts for this mission were generated on feat/slice-3-work-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-work-lifecycle unless the human explicitly redirects the landing branch."
subtasks:
- "T029"
- "T030"
- "T031"
- "T032"
- "T041"
phase: "Phase 3 - Behaviour"
history:
- at: "2026-12-12T11:00:00Z"
  actor: system
  action: "Prompt generated via /spec-kitty.tasks"
agent_profile: "implementer-ivan"
authoritative_surface: "internal/messaging/"
create_intent:
- "internal/messaging/capacity.go"
- "docs/design/slice-1-contracts/vectors/capacity.json"
- "docs/design/slice-1-contracts/schemas/http/capacity.request.request.schema.json"
- "docs/design/slice-1-contracts/schemas/http/capacity.request.response.schema.json"
- "docs/design/slice-1-contracts/schemas/cli/capacity.request.response.schema.json"
- "docs/design/slice-1-contracts/schemas/http/capacity.read.request.schema.json"
- "docs/design/slice-1-contracts/schemas/http/capacity.read.response.schema.json"
- "docs/design/slice-1-contracts/schemas/cli/capacity.read.response.schema.json"
execution_mode: "code_change"
model: ""
owned_files:
- "docs/design/slice-1-contracts/schemas/http/capacity.*"
- "docs/design/slice-1-contracts/schemas/cli/capacity.*"
- "internal/messaging/capacity.go"
- "docs/design/slice-1-contracts/vectors/capacity.json"
role: "implementer"
tags: []
task_type: "implement"
tracker_refs: []
---
# Work Package Prompt: WP07 – Capacity proposals (IC-06)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP07 --note "..."` (stored in the status event log).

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

Implement non-binding capacity proposals and their read.

Done when `capacity-proposal` passes and the roster vectors stay green.

## Context & Constraints

- `research.md` R-06; data-model.md `messaging/capacity`.
- **Sanctioned out-of-map edits:** `messages.go` `messagingFamilies`, the `messaging/api.go` op list, and the `commands.go` rows.

## Subtasks & Detailed Guidance

### Subtask T029 – Proposal family and record

**Purpose.** A bounded, advisory record (R-06).

**Steps.**
1. Create `internal/messaging/capacity.go`, owning the family `messaging/capacity`. The shape is registered by WP02's in-place format-3 widening; register the family in `messagingFamilies` (`messages.go:91`, sanctioned edit).
2. **Key:** (project, role, proposer), one live proposal per key; a new proposal replaces the old one.
3. **ID:** `cp-` + a 26-character ID, minted the way message IDs are.
4. Store `{project, role, proposer, proposed_capacity, reason, at}`.

### Subtask T030 – Ops

**Purpose.** `capacity.request` and `capacity.read`.

**Steps.**
1. Register both ops in `messaging/api.go`'s op aggregation (sanctioned edit).
2. **Grant:** the caller must be a ready, acknowledged member of the project; use the least grant that existing read and send ops require. Anyone outside the project is refused under the existing scope rules.
3. **`capacity.request`:** the role must exist in the project policy, otherwise `request_invalid` with pointer `/role`. Bounds are 0–64. The write is a retried, idempotent write, as for every write.
4. **`capacity.read`:** returns the proposals for the caller's project, plus `effective: [{role, capacity}]` read from the governance policy.
5. **Never** write governance or roster state.

### Subtask T031 – CLI rows

**Steps.** In `internal/cli/commands.go` (sanctioned row edits):
- `capacity.request`: `role:R proposed-capacity:N reason:T`, following the convention for text input;
- `capacity.read`: no arguments.

Confirm the HTTP route is `/v1/capacity/request` and `/v1/capacity/read`, through `define()` and `api/routes.go`.

### Subtask T032 – Owning vector

**Steps.** Create `docs/design/slice-1-contracts/vectors/capacity.json` with the vector `capacity-proposal`:
- **(a)** a worker proposes, and `capacity read` lists the proposal with effective capacity unchanged;
- **(b)** `project roster` eligibility is unchanged;
- **(c)** a second proposal by the same proposer for the same role replaces the first;
- **(d)** an unknown role gives `request_invalid`;
- **(e)** a session outside the project is refused;
- **(f)** replay with the same key gives the same proposal ID.

Index the file and add the ID to `frozen-vector-ids.txt`.

### Subtask T041 – Capacity schemas and routes

**Purpose.** Publish the capacity surfaces with their code (moved here from WP01 on 2026-12-12).

**Steps.**
1. Add a `capacity_proposal` definition to `common.schema.json`. This is a sanctioned out-of-map edit; WP01 owns the file. The definition count pinned in `internal/wake` `TestToolSchemaDefinitionsMatchContracts` goes from 63 to 64 (sanctioned edit), and the bundles are refreshed only if a tool references the definition.
2. Create the `capacity.request` request and response schemas under http/ and cli/:
   - **request:** `{schema_version, role (the governance role-name pattern), proposed_capacity (integer 0–64), reason (1–2000)}`;
   - **`ok`:** `data {proposal}`, where the proposal is `{id ^cp-[0-9a-z]{26}$, role, proposer, proposed_capacity, reason, at}`.
3. Create `capacity.read`: the request is `{schema_version}`, and `ok` is `data {proposals, effective: [{role, capacity}]}`.
4. Validator check 7 needs owning vectors for every capacity operation/result pair, including `busy`, in HTTP and CLI. Cover them in `capacity-proposal` and a CLI vector.
5. If `catalogue.json` lists operations, add both. Update the fixed route-count expectations (39 after this WP).
6. Append the files to freeze row D83 and regenerate the pins.

## Test Strategy

Owning vector `capacity-proposal`. No new Go test.

## Risks & Mitigations

- **The proposal accidentally changes capacity:** step (b) asserts that roster eligibility is unchanged.

## Review Guidance

- Advisory only.
- Bounded at one proposal per key.
- Scoped to the project.
- No governance writes.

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

- **Record a progress note**: `spec-kitty agent tasks add-history WP07 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP07 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP07 --agent codex --mission slice-3-work-lifecycle-01M9MWX3
```


## Amendment 2026-12-12: cancelled

Per the lead ruling 2026-12-12 19:04Z (bus discussion lead-a-slice3-smaller-cut), under Kent's 2026-12-12 decisions D4 (cutover needs slice 3 stall detection) and D5 (cutover on 2026-12-13): FR-006 is descoped to a follow-up mission, and this WP is cancelled.
