---
work_package_id: WP05
title: Holder defer (IC-04)
dependencies:
- WP04
requirement_refs:
- FR-004
planning_base_branch: feat/slice-3-work-lifecycle
merge_target_branch: feat/slice-3-work-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-work-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-work-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-work-lifecycle-01M9MWX3
base_commit: 107dc27330ff72444534b8969491dbe2e28fdceb
created_at: '2026-12-12T18:56:38.358722+00:00'
subtasks:
- T020
- T021
- T022
- T023
- T040
phase: Phase 3 - Behaviour
history:
- at: '2026-12-12T11:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- internal/messaging/defer.go
- docs/design/slice-1-contracts/vectors/work-defer.json
- docs/design/slice-1-contracts/schemas/http/work.defer.request.schema.json
- docs/design/slice-1-contracts/schemas/http/work.defer.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/work.defer.response.schema.json
execution_mode: code_change
model: ''
owned_files:
- docs/design/slice-1-contracts/schemas/http/work.defer.*
- docs/design/slice-1-contracts/schemas/cli/work.defer.*
- internal/messaging/defer.go
- internal/messaging/stall.go
- docs/design/slice-1-contracts/vectors/work-defer.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 – Holder defer (IC-04)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP05 --note "..."` (stored in the status event log).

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

Implement the holder-only `work defer` (D5), with the not-begun re-arm and the PP-7 guard.

Done when `work-defer` passes and `work-not-begun-alert` and the restart catch-up vectors stay green.

## Context & Constraints

- `research.md` R-03, plus folds PP-4 and PP-7.
- **Sanctioned out-of-map edits:** one `workOps()` row in `work.go`, and one row in `commands.go`.

## Subtasks & Detailed Guidance

### Subtask T020 – work.defer op

**Purpose.** Let the holder hand work back unexecuted (D5).

**Steps.**
1. Create `internal/messaging/defer.go` with the shape `{delivery, no_external_effect}`, where `no_external_effect` must be the literal `true`; anything else gives `request_invalid` with pointer `/no_external_effect`.
2. Register `work.defer` in `workOps()` in `work.go` (sanctioned edit: one table row). Use the same grant and activity policy as `work.begin`.
3. **Guards:**
   - The caller is the current holder: the delivery is `leased` and held by the caller's session at the current claim epoch.
   - A stalled delivery, someone else's delivery, or a session holding no delivery gets `state_conflict` (D6-L-09).
   - An unknown delivery gets `not_found`.

### Subtask T021 – Defer effect

**Purpose.** Return the delivery to waiting without losing the obligation or the capacity reservation.

**Steps.** In one transaction:
1. `leased → pending` and `PendingSince = now`. Follow the `pendingAge()` convention in `deliveries.go:33–51`.
2. Set `last_defer = {At: now, By: caller}` and `episode_seq++`.
3. Arm a fresh `not_begun` deadline with `notBegunDeadline` (`stall.go:124`). The threshold is captured now and never recomputed (PP-7).
4. Leave the obligation and its open count untouched, so capacity stays reserved.
5. Keep `ClaimEpoch` as it is. Do not reset it; it guards stale holders.
6. Leave a hook point for WP06 to drop the inactive deadline (`onDefer`), or let WP06 add that line.

### Subtask T022 – Not-begun guard (PP-7)

**Purpose.** Not-begun detection must work again after a defer, and catch-up after a restart must keep working.

**Steps.**
1. In `stall.go` `Apply` (around :170–205), replace the `ClaimEpoch != 0` refusal (around :189) for `not_begun` with this guard: the delivery is `pending`, the obligation is `open`, and the assignee is current.
2. This is safe because `begin` deletes the not-begun index entry (`deleteNotBegun`), so any remaining entry belongs to the current pending period. Add a comment saying so.
3. Leave `DeliveryState`'s episode value for `not_begun` (`ClaimEpoch+1`) unchanged. After a defer the epoch is ≥1, so the episode is new. Existing frozen vectors keep their values.

### Subtask T023 – CLI and owning vector

**Purpose.** Prove D5 black-box, plus PP-4 and SC-002.

**Steps.**
1. In `internal/cli/commands.go` (sanctioned row edit), add the row `work.defer`: `delivery:D no-external-effect`, so the flag-only option maps to `true`. Check that `define()` supports a flag-only boolean, as `[force]` does on `work.cancel`.
2. Create `docs/design/slice-1-contracts/vectors/work-defer.json` with the vector `work-defer`, as ordered steps on the contract clock:
   - **(a)** begin, then defer with the declaration: `ok`, and `work read` shows the delivery pending;
   - **(b)** a defer without the declaration: `request_invalid`;
   - **(c)** a non-holder defers: `state_conflict`;
   - **(d)** re-begin succeeds;
   - **(e)** defer again, let the not-begun threshold pass: exactly one `not_begun` alert;
   - **(f)** the lead cancels the deferred pending work without force: withdrawn and `cancelled` (PP-4);
   - **(g)** with two open requests to one worker, defer one and finish the other: the deferred one stays open (SC-002).
3. Index the file and add the ID to `frozen-vector-ids.txt`.

### Subtask T040 – Defer schemas and route

**Purpose.** Publish `work.defer` with its code (moved here from WP01 on 2026-12-12).

**Steps.**
1. Create `docs/design/slice-1-contracts/schemas/http/work.defer.request.schema.json` with the members `schema_version`, `delivery` (the common delivery-ID definition) and `no_external_effect` (`"const": true`, required).
2. Create `work.defer.response` under http/ and cli/:
   - `ok` carries `data {delivery, state: "pending"}`;
   - refusals: `state_conflict`, `request_invalid`, `not_found`, `forbidden` and `busy`, following the result set of `work.begin`.

   Copy `work.begin.*` for style.
3. Validator check 7 needs owning vectors for every `work.defer` operation/result pair in HTTP **and** CLI, including `busy` and `not_found`. Cover them in `work-defer` and a CLI vector. Copy how `work.begin`'s pairs are owned.
4. If `catalogue.json` lists operations, add `work.defer`. Update the fixed route-count expectations in the transport tests (37 after this WP). These are sanctioned out-of-map edits.
5. Append the files to freeze row D83 and regenerate the pins.

## Test Strategy

Owning vector `work-defer`. No new Go test.

## Risks & Mitigations

- **Changing the not-begun guard can re-fire an old deadline:** argue in a code comment why `deleteNotBegun` at begin prevents it.
- **Capacity accidentally released:** step (g) asserts it is not.

## Review Guidance

- Holder only.
- The declaration is required.
- The obligation and capacity are untouched.
- One alert per pending period.
- Existing not-begun vectors are unchanged.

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

- **Record a progress note**: `spec-kitty agent tasks add-history WP05 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP05 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP05 --agent codex --mission slice-3-work-lifecycle-01M9MWX3
```
