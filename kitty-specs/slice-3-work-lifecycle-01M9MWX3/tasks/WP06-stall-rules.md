---
work_package_id: WP06
title: Stall rules inactive and assignee_gone (IC-05)
dependencies:
- WP05
requirement_refs:
- FR-007
- FR-009
- C-001
planning_base_branch: feat/slice-3-work-lifecycle
merge_target_branch: feat/slice-3-work-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-3-work-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-3-work-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-3-work-lifecycle-01M9MWX3
base_commit: 63a80a6e54b57f3b31c1314e2ed7d1fb91b5999b
created_at: '2026-12-12T19:23:18.799233+00:00'
subtasks:
- T024
- T025
- T026
- T027
phase: Phase 3 - Behaviour
history:
- at: '2026-12-12T11:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- internal/messaging/inactive.go
- docs/design/slice-1-contracts/vectors/work-stall.json
execution_mode: code_change
model: ''
owned_files:
- internal/messaging/inactive.go
- internal/manager/publish.go
- internal/manager/api.go
- internal/manager/sweeper.go
- internal/membership/expiry.go
- internal/membership/remove.go
- internal/membership/api.go
- docs/design/slice-1-contracts/vectors/work-stall.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP06 – Stall rules inactive and assignee_gone (IC-05)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP06 --note "..."` (stored in the status event log).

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

Implement the `inactive` and `assignee_gone` stall rules, with rule-specific episode republication, so that each episode gets exactly one alert and nothing happens automatically.

Done when `work-inactive` and `work-assignee-gone` pass, and every existing alert vector stays green. A leased delivery without `last_activity_at` (written before slice 3) has no inactive deadline until its next begin or related progress; that is the PP-1 known limitation (plan amendment, 2026-12-12).

## Context & Constraints

- `research.md` R-05, plus the PP-2, PP-3 and PP-8 folds (PP-1 is superseded by the plan amendment of 2026-12-12); target-design.md stall detection.
- **Sanctioned out-of-map edits:**
  - `stall.go`: `Due`, `DeliveryState` and `StallHeldBy`'s deadline deletion;
  - `manager/alerts.go`: `stall`;
  - the arming hook points left by WP03 and WP05;
  - `work.go`: the deletion of the inactive deadline in finish and in cancel-close;
  - the membership file that holds the rejoin path, if it is not in `owned_files`. Name it in the commit.

## Subtasks & Detailed Guidance

### Subtask T024 – Inactive deadline

**Purpose.** Detect begun work with no related activity (FR-007).

**Steps.**
1. Create `internal/messaging/inactive.go`.
2. **Arm** `[last_activity_at + InactiveSeconds(policy), RuleInactive, deliveryID]` (see `deadlineKey`, `stall.go:120`) at begin and in WP03's `onActivity`. Re-arming deletes the previous entry first.
3. **Delete** the entry on finish, on defer (WP05's hook), when a holder-loss stall makes the delivery stalled (`StallHeldBy`), and when a cancel closes the obligation.
4. **Due:** `Due` (`stall.go:144`) must pass `RuleInactive` entries.
5. **Apply guard:** the delivery is `leased`, its `episode_seq` equals the value recorded when the entry was armed, and `now >= last_activity_at + threshold`. Encode `episode_seq` so that `Apply` can compare it: if the index key has no room, read it back from the delivery and compare against `last_activity_at`.
6. **Apply effect:** raise the alert through the existing `StallHook`. **Never write the delivery or the obligation** (FR-009).

### Subtask T025 – assignee_gone

**Purpose.** Make open, unbegun work of a departed assignee visible (FR-007).

**Steps.**
1. Add a messaging function, `NoteAssigneeGone(tx, sessionID, at)`, next to `StallHeldBy` (`stall.go:45`). It visits the session's open obligations whose delivery is `pending` and raises one `assignee_gone` alert each, with episode `episode_seq`.
2. Call it from membership wherever `StallHeldBy` is called (`membership/expiry.go:87` and `remove.go:140`), covering gone, left and removed. Extend the membership `Holds` interface (`membership/api.go:39`).
3. Retirement of an already-gone session raises **no** second alert: the episode is the same, and the manager dedupes.
4. **Return:** when the assignee returns to a current session (find the continuity-rejoin path in membership), increment `episode_seq` on its pending deliveries and re-arm `not_begun` (PP-3). This ends the gone episode, so a later departure raises a new alert.
5. Leased deliveries stay with `StallHeldBy` and `delivery_stalled` (no double alert).

### Subtask T026 – Manager rules and rule-specific republication

**Purpose.** One alert per episode, retained while no lead is present, never stale (PP-3, PP-8, FR-009).

**Steps.**
1. `internal/manager/alerts.go`: `stall` (around :68) accepts `inactive` and `assignee_gone`, and their episode comes from the delivery's `episode_seq`. Extend `DeliveryState` (`stall.go:95`) to expose `episode_seq` and the assignee's current/not-current status, or add a narrow read for them.
2. `internal/manager/publish.go` `episodeOpen` (around :128) becomes rule-specific:
   - `not_begun`: pending, and the assignee is current;
   - `delivery_stalled`: stalled;
   - `inactive`: leased, at the same `episode_seq`;
   - `assignee_gone`: pending, the assignee not current, at the same `episode_seq`.
3. A retained `not_begun` alert whose assignee is now gone is no longer published.

### Subtask T027 – Owning vectors

**Purpose.** Prove the rules black-box on the contract clock (SC-003).

**Steps.** Create `docs/design/slice-1-contracts/vectors/work-stall.json` with:
- **`work-inactive`:**
  - begin; heartbeats and reads only past the threshold: exactly one `inactive` alert;
  - related progress before the threshold: no alert, and the clock restarts;
  - a policy that omits `stall_inactive_seconds`: no alert before 3600 s, using the fixture policy (PP-2);
  - restart while the alert is retained and no lead is present: the alert is delivered once when a lead arrives;
  - state is unchanged throughout.
- **`work-assignee-gone`:**
  - assign; the assignee goes gone before begin: exactly one `assignee_gone` alert;
  - gone → retired: no second alert;
  - with a held claim instead: only `delivery_stalled`;
  - return, then gone again: a second alert;
  - no reassignment, and the delivery and obligation are unchanged.

Index the file and add the IDs to `frozen-vector-ids.txt`.

## Test Strategy

Owning vectors `work-inactive` and `work-assignee-gone`. No new Go test.

## Risks & Mitigations

- **Double alerts across rules:** the vectors assert exactly one alert per episode.
- **Restart catch-up:** the existing sweeper must replay due `inactive` entries; check `collectDue`.
- **Lead guard:** use membership's decision functions (`lead_guard_test.go`).

## Review Guidance

- No stall path writes delivery, obligation or assignment state.
- Episodes come from `episode_seq` for the new rules; the existing rules are unchanged.
- Republication is rule-specific.
- An omitted threshold resolves to 3600.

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

- **Record a progress note**: `spec-kitty agent tasks add-history WP06 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP06 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP06 --agent codex --mission slice-3-work-lifecycle-01M9MWX3
```
