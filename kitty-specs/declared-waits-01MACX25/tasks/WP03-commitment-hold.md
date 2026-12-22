---
work_package_id: WP03
title: 'Commitment hold: derived hold, resume and expiry (IC-03)'
dependencies:
- WP02
requirement_refs:
- FR-003
- FR-005
- FR-007
- FR-008
- FR-009
- FR-011
- NFR-001
- NFR-002
- NFR-004
- NFR-007
- NFR-008
- C-002
- SC-002
- SC-005
- FR-015
- FR-016
planning_base_branch: feat/waits
merge_target_branch: feat/waits
branch_strategy: Planning artifacts for this mission were generated on feat/waits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-declared-waits-01MACX25
base_commit: 55fdfbc85d8a1223e06ec00bd896b7fbb8250876
created_at: '2026-12-21T21:19:04.306057+00:00'
subtasks:
- T014
- T015
- T016
- T017
- T018
- T019
- T020
- T041
- T042
phase: Phase 3 - Commitment hold
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/ladder.go
create_intent:
- docs/design/slice-1-contracts/vectors/commitment-wait.json
execution_mode: code_change
model: ''
owned_files:
- internal/manager/ladder.go
- internal/manager/commitments.go
- internal/manager/progress.go
- internal/core/due.go
- internal/api/observe.go
- docs/design/slice-1-contracts/vectors/commitment-wait.json
- docs/design/slice-1-contracts/schemas/events/alert.schema.json
- docs/design/slice-1-contracts/vectors/commitment-ladder.json
- docs/design/slice-1-contracts/vectors/commitment-end.json
role: implementer
---
# Work Package Prompt: WP03 - Commitment hold: derived hold, resume and expiry (IC-03)

## Do This First: Load Agent Profile

Use the `spk-charter-profile-load` skill (in Codex, `$spk-charter-profile-load`) to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log (`spec-kitty agent tasks status`). Address every item.]*

---

## Objectives & Success Criteria

Make an open wait hold a commitment, and make the end of the hold re-enter the ladder correctly:

- **Derived hold (R-01):** the ladder treats a commitment as held while `pause != nil` **or** any open wait names it. The commitment record does not change shape. While held, the only due stage is `commitment_abandoned` at `spell_start + away_limit` (R-03, as superseded by fold 1) (FR-003, SC-002).
- **Expiry (FR-008):** the internal sweep rule `wait_expired` expires every open wait at its deadline, for **both** subject kinds, writing `state: expired` in the applying transaction (invariant 2, NFR-002, NFR-007). It is not an alert rule (R-05).
- **Hold end on a commitment (data-model "Hold-end transitions", last-hold rule):** met is progress; clear restarts the window or re-bases the stage; expiry and failure enter quiet now from stage none (owner prompt and lead alert, once each) or keep the stage and re-base `entered_at` (R-02). Nothing happens while another hold remains (FR-009: suspend, don't close).
- **Coexisting with pause (R-01):** an operator resume while a wait still holds clears `pause` only and keeps the ladder; a pause set while waits hold records `pause.since` as the current spell start (fold 1).
- **Reads (FR-011):** `commitment_view.waits` lists the open wait ids, `omitempty` (fold 6).

The request-subject hold end is WP04; this WP only expires request-subject waits (their state).

Done when `commitment-wait` passes, the T041/T042 steps in `commitment-ladder` and `commitment-end` pass, every existing commitments vector stays green, and a sweep with nothing due still writes nothing (NFR-008).

Requirement refs: FR-003, FR-005, FR-007, FR-008, FR-009, FR-011, FR-015, FR-016, NFR-001, NFR-002, NFR-004, NFR-007, NFR-008, C-002, SC-002, SC-005.

## Context

- **Ordering (C-008):** implementation starts only after PR #243 and mission A are on `main` and `feat/waits` has merged `main`. Re-check every `file:line` below; the survey was on `feat/commitments` at 20b91b0.
- Research R-01, R-02, R-03 (with its tie note), R-05, **folds 1 and 6**, and "Calls recorded" (overlapping waits: an expiry alerts only when the hold actually ends). Data model: "Derived hold", "Hold-end transitions", "Internal rule". Spec US2 scenarios 1-5, edge cases on overlap, the away limit, a wait on a paused commitment, and a store reopened mid-wait.
- Code map at 20b91b0 (confirm before editing):
  - `internal/manager/ladder.go`: the thresholds constants (`:19-25`), `thresholds` (`:31`), `nextStage` (`:56-75`, with the `case r.Pause != nil` branch anchored at `Pause.Since` to `awayLimit`), `Due` (`:79`), `Apply` (`:113-173`: the episode bump, the quiet branch with `OwnerSession`, the lead alert and `asRule`), `ladderAlert` (`:176`), `asRule` (`:185`);
  - `internal/manager/lifecycle.go:199-215` `SetAway` (a set writes `pause.since = at`; a resume resets the ladder to `none` with `clock_start = at`);
  - `internal/manager/progress.go:41` `noteProgress`;
  - `internal/manager/commitments.go:345` `commitmentView`;
  - `internal/core/due.go`: the rule constants (`:4-18`), `CompareDue` and `ruleOrder` (default 8 for the commitment rules);
  - `internal/manager/sweeper.go` `collectDue` and `applyInstant` (each entry is re-checked through `Due` before `Apply`) and `catchup.go` `CatchUp` (applies each passed deadline once at startup);
  - `internal/api/observe.go:54` (the sweeper-rule list in the server logger registry);
  - WP02's `endWait` in `waits.go`, the one place a wait leaves `open`.

## Branch Strategy

- **Planning base branch**: feat/waits
- **Merge target branch**: feat/waits
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.
- **Implementer effort**: Codex gpt-6.2-astra at xhigh (hold, ladder and concurrency code).

## Subtasks & Detailed Guidance

### Subtask T014 - Contracts first: commitment view, the rule name, D-W clause

**Steps.**
1. `common.schema.json` `$defs/commitment_view` gains `waits`: an array of `wait_id`, **not required** (fold 6: replayed pre-upgrade receipts must still validate).
2. Applying an expiry runs under `asRule(wait_expired)`, so `last_change.name` and the logged change name can be `wait_expired`. Add it to the slice-5 `last_change.name` enums (both `controller.status.response` schemas) and to the log-line rule or name enum where `commitment_quiet` already appears (`log-line.schema.json` near `:157`). Check `TestRoutedOperationLogSchema` (`internal/api/logops_test.go`).
3. D-W clause: "2026-12-2x, declared-waits WP03: derived commitment hold, wait_expired sweep rule, commitment_view.waits". Add `commitment-wait` to `frozen-vector-ids.txt` and index the file in `contract-tests.md`. Regenerate pins.

### Subtask T015 - The internal rule `wait_expired`

**Steps.**
1. `internal/core/due.go`: `RuleWaitExpired = "wait_expired"`, commented "manager's internal sweep key for an open wait's deadline; never stored as an alert (R-05)".
2. `ruleOrder`: give it an order **after** the commitment rules (for example `case RuleWaitExpired: return 9`), so that when an expiry and an abandonment share an instant, abandonment is applied first (R-03 tie). The contract budget is exact: set it to the measured value.
3. `internal/api/observe.go:54`: add `wait_expired` to the sweeper-rule list, as part 1 did for its rules.

### Subtask T016 - The derived hold in the ladder

**Steps.**
1. Add one helper in `ladder.go`, `holdOf(r commitmentRecord, open []waitRecord) (held bool, spellStart time.Time)`: held when `r.Pause != nil` or `len(open) > 0`; `spellStart` is the minimum of `pause.since` and the open waits' `spell_start`.
2. `nextStage` takes the hold. Replace the `case r.Pause != nil` branch with `case held:` -> `RuleCommitmentAbandoned` at `spellStart + th.awayLimit`. All other branches are unchanged.
3. `Due`: scan `manager/waits` **once** per call and group open commitment-subject waits by commitment id; do not scan per commitment. `Apply`'s re-validation of `nextStage` uses the same helper for the one commitment (it is in the transaction, so a single prefix scan is fine).
4. `SetAway` (`lifecycle.go`, R-01 required change and fold 1):
   - **set:** if open waits hold the commitment, `pause.since` = the current spell start (the minimum of their `spell_start`), else `at`;
   - **resume:** if an open wait still holds, set `pause = nil` **only** and leave the ladder untouched; otherwise behave as today (`clock_start = at`, stage `none`, episode kept).
   Keep `SetAway` the only writer of `pause` (`commitments-01MAB60T#FR-015`).
5. NFR-008: `Due` and the hold computation are read-only. A sweep with nothing due must still return after the read-only view without a write (`sweeper.go` `Sweep`).

### Subtask T017 - Expiry of every wait, at its deadline

**Steps.**
1. `Due` also returns, for every open wait (both subject kinds) whose `deadline <= upTo`, `core.Due{Deadline, Rule: RuleWaitExpired, Subject: <wait id>, Owner: "manager"}`.
2. `Apply` dispatches `RuleWaitExpired` to `applyWaitExpired`: find the wait by id (ids are unique; scan like `findCommitment(bucket, "", id)`), re-check that it is `open` and that its deadline equals `due.Deadline` (otherwise return an error, like the stage check), then call `endWait(expired, end{by: "rule", at: now})` under `asRule(tx, RuleWaitExpired, ...)`. The `state: expired` write is what removes it from the due set (invariant 2); an `Apply` that did not write would loop the sweep.
3. For a **request** subject, this WP writes the state only; WP04 adds the delivery hold end inside `endWait`. Note this in the hand-in note.
4. Restart: `CatchUp` applies each passed expiry once on the first sweep after a reopen (deadlines are absolute). No new catch-up code is expected; if `CatchUp` needs a change, record why (out of map).

### Subtask T018 - Hold-end transitions for a commitment subject, and the view

**Steps.**
1. Inside `endWait`, for a commitment subject, after the wait's state is written, compute the hold again **without** this wait (the last-hold rule; pause counts as a hold):
   - **met:** progress, whatever other holds remain (a fact about the commitment): `noteProgress(bucket, r, at)` closes the episode and restarts the clock (US2 scenarios 2 and 5). If other holds remain, the derived hold still governs `nextStage`.
   - **cleared,** no other hold: stage `none` -> `clock_start = now`; `quiet` or `unresponsive` -> keep the stage and set `entered_at = now` (R-02); `abandoned` -> no change.
   - **expired or failed,** no other hold: stage `none` -> **enter quiet now** with part 1's quiet behaviour (episode bump, owner prompt to the live owner unless the owner is the lead, lead alert, `owner_unreachable`), once each; `quiet` or `unresponsive` -> keep the stage, `entered_at = now`; `abandoned` -> no change.
   - **any end while another hold remains** (other than met): the wait is recorded terminal and nothing else changes (research "Calls recorded"; spec edge case as amended).
2. To enter quiet now without duplicating `Apply`'s quiet branch, extract the shared part of `Apply` into one `enterStage(tx, r, rule, dueAt, at)` used by both `Apply` and the hold end. The stage, episode and alert ids are written in the transaction that publishes the alerts (NFR-002: a restart never re-enters the stage).
3. Failure reaches this path from WP02's withdraw and `Closed` callers through `endWait`, so "the owner and the lead are told once" (FR-005, US2 scenario 4) holds wherever the failure comes from.
4. `commitmentView` (`commitments.go:345`) adds `waits`: the ids of the commitment's open waits, ordered by `declared_at` then `id`, omitted when empty.
5. C-002: none of this touches work, a seat or a session.

### Subtask T019 - Owning vector `commitment-wait`

New `vectors/commitment-wait.json`, HTTP, `setup: "team"`, under `--logical-time`; the policy window W = 1 h and the default away limit of 72 h (copy the policy setup from `commitment-ladder`). Steps, each naming its risk:
1. **Held across windows (SC-002):** commitment C1, owned by the worker; the worker declares W1 (external, deadline +4 h). Advance 3 W: no stage (`ladder.stage: none`, no alert in either inbox). `commitment.read` shows `waits: [W1]`.
2. **Expiry enters quiet (FR-008):** at W1's deadline, W1 is `expired`; exactly one owner prompt and one lead `commitment_quiet` alert, applied within one sweep plus 1 s of the deadline (NFR-007). Advance again: no repeat.
3. **Overlap, replacement and tie (fold 1):** C2. Declare A at t0; at t0+30 m declare B (`spell_start == t0`); clear A at t0+1 h; B still holds and no stage is due. The operator pauses C2 while B holds -> `pause.since == t0`. Then the operator declares an operator-kind wait at its 72 h cap from t0 and the pause is resumed: at t0+72 h abandonment (`commitment_abandoned`) is applied, and the expiry at the same instant changes nothing (R-03 tie).
4. **Suspend, don't close (FR-009, R-02):** C3 enters quiet after 1 W. Declare W3, advance 2 h, clear W3 -> the stage stays `quiet` with `entered_at` = the clear time, and unresponsive becomes due N x W after the clear, not before.
5. **Pause and wait coexist (R-01):** the operator pauses C4 and the worker declares W4. The operator resumes -> `pause: null`, the ladder is unchanged, and no stage is due while W4 is open. Reverse order on C5: W5 cleared while paused -> still held by the pause.
6. **Met is progress (US2 scenario 2):** a wait on C6 awaits commitment C7; keeping C7 makes it `met`, and C6's `clock_start` equals the keep time.
7. **Failure tells once (US2 scenario 4):** a wait on C8 awaits C9; withdrawing C9 makes it `failed`, and C8 (stage none) enters quiet: one owner prompt and one lead alert.
8. **Overlapping expiry (amended edge case):** C10 is held by W10a and W10b. W10a expires -> `expired`, no alert, no stage. W10b expires -> quiet is entered once.
9. **Away limit with waits:** C11 is kept held by operator-extended waits past 72 h -> abandoned at `spell_start + 72 h`.
10. **Restart (NFR-002, SC-005):** stop the bus during a spell so that one expiry passes during the downtime; on restart it is applied once, and across the restart 0 alerts are repeated (copy the restart step from `commitment-restart`).

### Subtask T041 - Commitment read: `next_stage` and `next_due_at` (FR-015; Directive 6 review, docs/reviews/directive-6-2026-12-21.md (PR #255), finding 4)

**Purpose.** The bus already computes the next rule and its deadline in `nextStage` (`internal/manager/ladder.go`). The read must return them, so the agent does not rebuild them from thresholds and floors.

**Steps.**
1. Add two optional members to `common#commitment_view`, each **omitted** when it has no value, never null, so replayed pre-upgrade receipts still validate (the fold-6 rule) (analysis fix, 2026-12-21):
   - `next_stage`: one of `quiet`, `unresponsive`, `abandoned`;
   - `next_due_at`: a timestamp.
   Both are omitted for a kept or withdrawn commitment, and before any next stage exists. List them in the D-W clause.
2. Fill them from `nextStage` in the view builder that `commitment.read` and the other `commitment.*` results use (`internal/manager/commitments.go`, around `view`). Do not compute them a second way. While a wait holds (T016), they show abandonment at `spell_start + away limit`, the only due stage, since T016 makes `nextStage` return that.
3. Keep `ladder.due_at`, and note in surfaces.md that it is the deadline that triggered the *current* stage.
4. Vector: add steps to `commitment-wait` (T019) or the existing `commitment-quiet`: one read before the first stage, one at quiet, and one while held.

**Edge cases.** A paused commitment shows abandonment at the away limit. A historical replay returns its saved view unchanged.

### Subtask T042 - Commitment alerts: `recipient_role`, command, `cause`, `owner_unreachable`; read actions (FR-016; Directive 6 review, docs/reviews/directive-6-2026-12-21.md (PR #255), finding 5)

**Purpose.** An alert must say who is told and why, and carry the exact command to run. A read must list what the caller may do.

**Steps.**
1. **Field shape (lead ruling to lab-worker-d, 2026-12-21; #257 confirmed to cover warnings only):** `command` is an optional string of at most 300 characters holding one complete `agent-bus` command line, the same form as `next_step.command`. It is omitted when there is no single command, never null. #257 adds it to envelope warnings (`envelope.schema.json` `warnings.items.command`; in Go, `Result.Warnings` becomes a list of `{code, command}`). **This WP adds the same-shaped optional `command` to `event.alert`**, so define it once in `common.schema.json` if #257 has not already, and reuse it. The CLI's text output prints the alert's command too. #257's freeze row is **D107** (lab-worker-d, 2026-12-21, after their post-plan review); cite it once #257 is on main. In Go, #257 makes `contract.Result.Warnings` a `[]contract.Warning{Code, Command}`, and the `Warnings` hook in `internal/api/op/op.go` returns the same type. #257 adds no shared schema def for the command, so define `alert_command` (or similar) in `common.schema.json` here. New warnings that waits add (for example `acknowledgement_stale` on wait ops, which can repeat once per stale scope) use #257's `{code, command}` type.
2. **Event fields:** for the commitment rules (`commitment_quiet`, `commitment_unresponsive`, `commitment_abandoned`), `event.alert` gains:
   - `recipient_role`: `owner` or `lead`, set per publication; the owner's and the lead's copies differ;
   - `command`: the exact `agent-bus commitment read --commitment <cm>` line;
   - `owner_unreachable`, on the unresponsive alert as well as the quiet one;
   - `cause`: `no_progress` or `away_limit`, on the abandoned alert. It is `away_limit` when abandonment came from a pause or a wait spell passing the away limit.
3. **Texts:** fix the catalogue texts that are untrue in a case the record knows:
   - the lead's abandonment text must not offer "keep", since only the owner keeps;
   - the unresponsive text must not say the owner was told while `owner_unreachable` holds.
   Use fixed texts per `recipient_role` and `cause`; never build prose from state.
4. **Read actions:** `commitment.read` returns `actions`, the operations this caller may run on this commitment now, each with its exact command (for example `keep` and `withdraw` for the owner, `withdraw` for the lead, and `pause` and `resume` for the operator). Compute it with the same authorizers the ops use (`authorizeKeep`, `authorizeWithdraw`); never with a second rule set.
5. **Vectors:** in `commitment-ladder`, assert the owner's and lead's copies of one alert, including `recipient_role` and `command`, and an `away_limit` abandonment. In `commitment-end`, assert `actions` for the owner and the lead.

**Edge cases.** An alert retained for a lead who arrives later keeps `recipient_role: lead`. A replayed read returns its saved actions.

### Subtask T020 - Size gate and validation

Estimates (plan): manager +90-130 (0 headroom), contract +1-2 (exact), api +1. Raise only what grew. Run the full validation list, including the all-ci vector gate for slice-1 and slice-5 (a widened common view and the slice-5 enums). Confirm with a short run that `commitment-quiet`, `commitment-ladder`, `commitment-pause` and `commitment-restart` stay green: they guard the `nextStage` rewrite.

## Sanctioned shared edits

Out of map; record each in the hand-in note:
- `internal/manager/waits.go` (WP01): the commitment branch of `endWait` and the wait scan helper.
- T042 (analysis fix C2, 2026-12-21): `internal/core/types.go` (WP01) for the `AlertEvent` fields; `internal/messaging/messages.go` (WP06 owns it later) for the per-recipient alert publication and texts; `docs/design/slice-1-contracts/catalogue.json` texts if the alert texts live there; the CLI text output of an alert; the wake MCP mirrors `internal/wake/tools.go` and `internal/wake/testdata/tool-schema-bundles.json` when the alert schema changes; `internal/manager/lifecycle.go` (WP02) for the `actions` computed by the authorizers.
- T042: `internal/storage/migrate/frozen.go` if it mirrors the alert shape (analysis re-check, 2026-12-21).
- T041: `common.schema.json` (WP01) for `next_stage` and `next_due_at`.
- `internal/manager/lifecycle.go` (WP02): `SetAway`'s set and resume (R-01 required change, fold 1).
- `docs/design/slice-1-contracts/{schemas/common.schema.json, freeze.md, contract-tests.md}`, `internal/contracttest/gates/testdata/{freeze-rows.txt, frozen-vector-ids.txt}`, `internal/buildgate/gates_test.go`, the slice-5 `controller.status.response` and `log-line` schemas, and `internal/api/logops_test.go` (WP01): this WP's view member, rule name, clause, id and caps.
- `internal/manager/catchup.go` and `internal/manager/sweeper.go`: not expected; only with a recorded reason.

## Definition of Done

- `commitment-wait` passes; part 1's commitment vectors stay green.
- `wait_expired` writes `state: expired` in the applying transaction, for both subject kinds.
- An operator resume never ends a wait's hold; a pause during waits keeps the spell start.
- An idle sweep still writes nothing.
- D-W clause, pins, vector id and index updated; caps raised by measured deltas.

## Risks & Mitigations

- **Sweep loop:** `applyWaitExpired` always writes or errors.
- **`SetAway(nil)` resetting a held ladder** (R-01): the coexist step (5).
- **Unresponsive due at the instant a long hold ends:** re-base `entered_at` (R-02); step 4.
- **Duplicate quiet alerts after a restart:** stage and alert ids written in one transaction; step 10.
- **Per-commitment wait scans** making `Due` quadratic: one scan per `Due`.

## Review Guidance

Addressed to the reviewer: the strongest available Claude model (Fable 5.2, else Opus 5.5). Codex implemented this WP, so the review is cross-vendor. Verify what is likely in normal use, data loss and security:
- **Directive 6:** no step leaves the agent to infer state, rebuild a rule from prose, or pick a next step the bus could return; refusals carry exact `next_step` commands (never on `ok`, which the envelope forbids; 2026-12-21); the skill text adds no rule the bus already enforces.
- The hold is derived (no new commitment field besides the view's `waits`) and counts both pause and open waits.
- Last-hold rule: no quiet entry, re-base or clock restart while another hold remains; met always counts as progress.
- Expiry is exactly once across restarts; the tie applies abandonment first.
- The spell start survives wait-to-wait and wait-to-pause handovers.
- No work, seat or session is touched (C-002); no new alert rule (R-05).
- Lean rule: plausible or rare findings go to notes (README via WP06), not code, unless they could lose data or weaken security.

## Rules that apply to every work package in this mission

- **Ordering (C-008), checked before the first edit:** implementation starts only after PR #243 (commitments, part 1) and mission A are both on `main`, **and** `feat/waits` has merged `main`. If either is missing from `feat/waits`, stop and tell the orchestrator; do not start. Every `file:line` reference in this prompt was surveyed on `feat/commitments` at 20b91b0 (research.md header). Line numbers **will** have moved: re-locate each cited function by name in the then-current code before editing, and if a cited function no longer exists or behaves differently from what this prompt says, stop and report rather than guess.
- **Read first:** `kitty-specs/declared-waits-01MACX25/spec.md`, `plan.md` (Implementation Concern Map, Test budget, WP guidance, Post-plan review), `research.md` (the **"Post-plan review folds" 1-7 at the end override** any earlier decision they contradict: per-wait `spell_start`, summed renewal budget, last-hold rule for deliveries with `work.read.waits` as an array, release clears waits, `commitment_view.waits` `omitempty`, both seams declared in WP01; fold 5 is withdrawn by the #252 ruling below), `data-model.md`, `contracts/surfaces.md` and `quickstart.md`. Kent's 2026-12-20 rulings on agent-bus#114 stand over the background research (C-001). If code and a contract disagree, stop and report; do not silently pick one.
- **Terminology and caps (agent-bus#252; Kent's ruling relayed by the lead, 2026-12-21):** the wait caps (86400 s, 259200 s for an operator wait) and the renewal limit (1) are **admin** settings. They are **not** policy members: they are named Go constants in `internal/manager/waits.go`, commented as admin settings pending the agent-bus#252 admin config file, which this mission does not build. Add no policy member, CLI command or flag, MCP tool or skill text that sets them. FR-010 still holds: the caps are enforced with these code defaults. Post-plan fold 5 (`wait_renewals` as `*int`) no longer applies. Say "operator" only for waits on a human decision (`awaited.kind: operator`), the decision ref, extension past the limits, and pause/resume.
- **Directive 6, deterministic detection, AI interpretation (Kent, 2026-12-21, relayed by the lead; kg-automation FELIX-CONSTITUTION Directive 6):** the bus decides everything checkable mechanically, in Go: deadlines, caps, the renewal budget, exact ref matching, holds and the last-hold rule, expiry, release, eligibility, and the next step after a refusal. An agent calls a command and interprets the result. Every wait refusal carries the exact `next_step` command where one exists, for example the operator's `wait renew` after `renewal_limit`. A successful result carries none (the envelope requires `next_step` null on `ok`; withdrawn 2026-12-21); its `wait_view` holds the id and ref. Skill text never restates a rule the bus enforces. A one-line step needs no new machinery (plan, "Directive 6 split").
- **Language:** Go (`go.mod`: Go 1.27.4). Standard library only. No dependency is added, upgraded or removed.
- **One lane, one chain.** WP01 -> WP02 -> WP03 -> WP04 -> WP05 -> WP06 run in order in a single lane; each builds on the previous one's merged code. Every WP touches the shared contract files, so none can run in parallel.
- **No live host changes.** Never touch a live bus root, port, unit or session. Open no credential, token or account file. Never print the process environment. Tests use temporary directories and the contract fixture only.
- **Sandbox and hand-in (Codex implements, 2026-12-21 to 2026-12-26):** you run sandboxed. Do **not** commit, stage, stash, rebase, push or run any Spec Kitty command (no safe-commit, mark-status or move-task); the orchestrator does all of those. Leave your changes in the lane worktree and end with a **hand-in note** that lists: every changed file (from `git status --porcelain`), each sanctioned or out-of-map edit with its reason, each seam's live entry point, every size-cap change with its measured delta, the validation commands you ran with their results, any evidence this prompt asks you to record, and any check the sandbox blocked (for example socket tests or `strace`), so the orchestrator runs it. The orchestrator writes the commit message from your note.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets and authority (NFR-003):** nothing you add may put a bearer, credential or credential id into a wait record, a view, a result, an alert or a log. Operator actions record the literal `"operator"` in `declared_by`, `end.by` and the record's `last_change.actor` (reuse part 1's `asOperator` helper in `internal/manager/commitments.go`). Every session op checks project membership, then authority, in that order. A stale project acknowledgement never refuses: success carries the D99 `acknowledgement_stale` warning (D97; lead ruling 2026-12-21), and every keyed op's `Replay` hook re-runs the same checks before returning the saved result. A wait, subject or awaited record of another project is `not_found`, never `forbidden`.
- **Waits never act on work (C-002), refs are opaque (C-003), no polling (C-004):** waits only hold, resume, record and alert. They never assign, reassign, cancel or transition an obligation, delivery, seat or session. `awaited.ref`, event refs, decision refs and reasons are stored as given (up to 512 bytes) and compared byte for byte for equality only: no prefix, case-folding, trimming or parsing. Nothing calls GitHub or any outside system; outside events arrive only through `event.report`.
- **One writer (P3):** manager alone writes `manager/waits`. Messaging reaches waits only through `messaging.Waits` (declared in WP01) and manager reaches deliveries only through `manager.Requests` (declared in WP01). The commitment record is still written only by part 1's writers; the hold is derived (R-01).
- **Contract discipline (P2, NFR-001) - contracts first:**
  - For each new or changed surface, write its schema, its refusal codes and its **owning black-box vector before the implementation**, and land them in the same change set as the code. Validator check 7 (`internal/contracttest/validate/coverage.go`) needs an owning vector step for every operation/result pair a response schema lists: list a code only if the op can return it, and drop it rather than add an artificial step.
  - The freeze row for this mission is written **D-W** in every prompt: the next free D-number in `docs/design/slice-1-contracts/freeze.md` at the moment `feat/waits` takes `main` (C-008). **D-W is D108**, allocated by the lead on 2026-12-21. The lead now allocates freeze numbers; D105-D107 and D109-D110 belong to other missions, so never take the "next free" number. If a second row is needed, ask the lead. When `feat/waits` merges `main`, keep D108 **at the end of the table**, even if a higher number is already there. If the freeze-row gate objects to the order, stop and tell the orchestrator (who tells the lead); never renumber (lead, 2026-12-21). WP01 creates the row under that number; every WP appends its schema and vector files and a dated clause ("2026-12-2x, declared-waits WPnn: ...") to it, then regenerates the pins with `go test ./internal/contracttest/gates -run '^TestFreezeRows' -update-freeze-rows`.
  - `internal/contracttest/gates/testdata/frozen-vector-ids.txt` is edited **by hand**: add each new vector ID (`frozen_ids_test.go` fails until it is listed). Index each new vectors file in `docs/design/slice-1-contracts/contract-tests.md` like the existing ones, with the risk sentence, the result codes and the requirement ids.
  - Edit JSON in place: no reserialization churn; unchanged lines stay byte-identical. Use only catalogued result codes (`docs/design/slice-1-contracts/catalogue.json`).
  - Before relying on a new vectors file, check the harness loads and runs it: `go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus` then `go run ./cmd/contract-test run --logical-time --cli "$W/agent-bus-cc" --only <id> docs/design/slice-1-contracts`. If it does not load, stop and report.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds per-component ceilings of non-test `.go` lines. If your change takes a component past its cap, raise that one cap **by exactly the measured delta**, with a one-line reason comment naming this WP (follow the existing `commitments WP05: measured +316 (+316 over prior cap) for ...` style), **in the same change set** as the growth. Lower nothing that did not shrink. The `contract` budget (`internal/contract`, `internal/core` and the embedded contracts package) is **exact**: set it to the measured value whenever you touch `internal/core` or a contract file it embeds. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate`. Survey values at 20b91b0 (re-measure after the merge with `main`): contract 1390 exact, manager 1795/1795, messaging 3671/3671, api 2144/2144, cli 8035 cap, governance 1407 cap, roster 359 cap, status 1737 cap, storage 3424 cap. Manager, messaging and api have no headroom.
- **Lean posture (NFR-004):** one owning check per behaviour, at one layer. The owning checks are black-box vectors (plan, Test budget); Go tests only where no vector reaches (the agent-instruction parse minimum). This mission adds **no new top-level Go `Test` function**; extend existing tables. Every test or vector step names the risk it guards. A rare internal fault gets a clear catalogue refusal or one known-limitation line, unless it threatens data or security (C-006). No speculative machinery: no MCP tools for waits (R-08), no new alert rule (R-05), no `manager/episodes`, no program floors on caps, no CI watcher (plan, "Not in this mission").
- **Integration check:** every new function, interface and seam must be called from a live entry point: an op returned by `Ops()`, the sweeper's rule sources, a hook or setter wired in `internal/api/wire.go`, or a CLI row. Name the entry point for each new seam in your hand-in note. Code reachable only from tests is a review rejection. The one sanctioned exception is WP01's seam placeholders (WP01 T004), each filled by the WP it names.
- **Validation before handing in:**
  - `gofmt -l .` is empty;
  - `go build ./... && go vet ./...` and `go test -count=1 ./...` (socket tests run in this environment);
  - `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...`;
  - `go test -count=1 -tags contractclock ./...` for packages with clock-tagged tests you touched;
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and `docs/design/slice-4-contracts`, `docs/design/slice-4a-contracts`, `docs/design/slice-5-contracts` when you touched them);
  - **whenever a store shape, a frozen shape or a vector changes**, the all-ci vector gate, which mirrors CI (`.github/workflows/ci.yml`, the slice-1 vectorgate step near `:144`). `vectorgate` takes exactly one contracts directory, so run it once per directory:

    ```bash
    W=$(mktemp -d)
    go build -tags contractclock -o "$W/agent-bus-cc" ./cmd/agent-bus
    mkdir "$W/format2-src"
    git archive "$(sed -n 's/^  FORMAT2_PIN: //p' .github/workflows/ci.yml)" | tar -x -C "$W/format2-src"
    (cd "$W/format2-src" && go build -o "$W/agent-bus-format2" ./cmd/agent-bus)
    for dir in docs/design/slice-1-contracts docs/design/slice-4a-contracts docs/design/slice-5-contracts; do
      go run ./internal/buildgate/vectorgate --logical-time --bin "$W/agent-bus-cc" \
        --secondary-bin "$W/agent-bus-format2" --select all-ci --require-zero-gaps "$dir" || break
    done
    ```

    Every run must report `product failures (0)` and `harness gaps (0)`. Remove `$W` afterwards. Bound every wait or poll you add to a script; stop any process you started by its PID.
- **Out-of-map edits:** stay inside `owned_files` plus the "Sanctioned shared edits" listed in this prompt. Anything else needs a one-line rationale in the hand-in note.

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

## Progress & Status

Progress and status live in the status event log (`status.events.jsonl`), never in this file. The orchestrator records them, commits your changes and runs every Spec Kitty command.

Implementation command (the orchestrator runs it):

```bash
spec-kitty agent action implement WP03 --mission declared-waits-01MACX25 --agent codex --profile implementer-ivan
```
