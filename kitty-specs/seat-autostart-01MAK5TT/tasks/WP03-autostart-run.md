---
work_package_id: WP03
title: One-shot autostart run
dependencies:
- WP02
requirement_refs:
- FR-005
- FR-006
- FR-007
- FR-008
- FR-011
- NFR-003
- NFR-005
planning_base_branch: feat/seat-autostart
merge_target_branch: feat/seat-autostart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-autostart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-autostart unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-autostart-01MAK5TT
base_commit: b7647617dcdf1be8d629022ca480c69812577b93
created_at: '2026-12-24T05:38:19.460161+00:00'
subtasks:
- T008
- T009
- T010
- T011
- T012
phase: Phase 2 — Integration
history:
- at: '2026-12-24T05:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/autostart_run
create_intent:
- internal/cli/autostart_run.go
- internal/cli/autostart_run_test.go
- internal/cli/autostart_sleep.go
- internal/cli/autostart_sleep_contractclock.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/autostart_run*.go
- internal/cli/autostart_sleep*.go
- internal/cli/start_decision.go
- internal/cli/seat_attempt.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 – One-shot autostart run

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (build model Fable 5.2; the reviewer is a different Claude model)

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete.
- **Report progress** with `spec-kitty agent tasks add-history WP03 --note "..."`.

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `<div>`, `<script>`. Use language identifiers in code blocks.

---

## Delivery posture (quoted verbatim from postures/lean-delivery@1.md)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Done when:

- [ ] `agent-bus autostart run` waits for the bus, enumerates this machine's autostart seats and applies the shared start decision once per seat, dispatch only.
- [ ] Every frozen reason is produced by the table test; removed/revoked seats are left with nothing recorded (lead ruling m-8w1j1ta5i5k0pf5lh0z93dm6ga, 2026-12-24: follow the frozen row; a rule retirement past the window still starts fresh).
- [ ] Manual `start --seat` behaviour unchanged.
- [ ] Added non-test Go lines ≤ 312 (220 + 40 sleeper/driver, +20%), or the overrun is recorded.

## Context & Constraints

- Read the mission inputs first: `spec.md`, `plan.md` (AD-1..AD-6 and the post-plan review section), `research.md` (R-1..R-9), `data-model.md`, `quickstart.md`, `contracts/README.md`.
- Frozen contracts are authoritative: `docs/design/slice-6-contracts/surfaces.md` (autostart section and AD-6 table), `docs/design/slice-6-contracts/vectors/seat-entry.json`, `docs/design/slice-6-contracts/schemas/cli/autostart.*.schema.json`, `docs/design/slice-6-contracts/schemas/local/service-unit.schema.json`. Background only: `kitty-specs/seat-entry-point-01MACZKV/plan.md` AD-6/AD-7 and `tasks/WP08-autostart.md` (that mission's deferred package; its file allocations do not apply here).
- Go 1.27.4, standard library only. No new dependency, package-level framework or host script. No store format change (C-001).
- Keep credentials and bearer values out of output, logs and test fixtures; use scratch fixtures and generic origins (`bus.example.test`). Public-repo hygiene applies: no host names, home paths or IPs in committed files.
- If the frozen contracts and `main` disagree in a way that changes operator behaviour, stop and report to the lead (C-007); do not change a frozen vector or schema outside WP05's D125 row.
- Gate runs are CI-faithful (the CI toolchain and recipe) and run at `nice -n 19` on the shared host. Push the lane branch at the end of the WP (storm rule).

## Branch Strategy

- Planning base: `feat/seat-autostart` (mission branch `kitty/mission-seat-autostart-01MAK5TT`).
- Merge target: `feat/seat-autostart`, then one PR into `main` opened by the mission worker; the lead merges.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.

```bash
spec-kitty agent action implement WP03 --agent claude --mission seat-autostart-01MAK5TT
```

## Subtasks & Detailed Guidance

### Subtask T008 – Endpoint wait with an injected sleeper

**Steps**

1. In a new `internal/cli/autostart_run.go`, define `autostart.run` (local, operator profile) and its frozen response (`cli/autostart.run.response.schema.json`).
2. Load the profile: no credential → `credential_missing`, exit 2, `data.profile`, frozen next step text and a non-empty command.
3. Poll the bus every 5 s for at most 5 min through an injected sleeper. Still unreachable → `bus_unreachable`, exit 3, `data: null`, message "The bus could not be reached; nothing was checked."
4. Add `internal/cli/autostart_sleep_contractclock.go` (build tag `contractclock`) whose sleeper advances logical time instead of sleeping, and the default untagged sleeper (R-7). Constants stay 5 s and 5 min.

**Files**

- `internal/cli/autostart_run.go`
- `internal/cli/autostart_sleep.go`
- `internal/cli/autostart_sleep_contractclock.go`

**Validation**

- [ ] TestAutostartEndpointWait: a late endpoint dispatches once; a timeout gives `bus_unreachable`; no real sleeps.

### Subtask T009 – Enumerate this machine's autostart seats

**Steps**

1. Call `seat.status` in menu mode with the operator credential (`internal/membership/seats.go:463-494`). Keep seats whose `machine` equals the profile's machine, `autostart` is true and state is not retired.
2. An empty list is ok with `data.seats: []`.

**Files**

- `internal/cli/autostart_run.go`

**Validation**

- [ ] One subcase: another machine's seat and an unmarked seat are never started.

### Subtask T010 – Thread autostart options through the shared start path

**Steps**

1. Add an internal options value to the `planStart` → `seatWrite` chain (`internal/cli/start_decision.go`, `internal/cli/seat_attempt.go`), carried into the recursive `freshStart`: **dispatch only** (skip `waitSeat` after a successful dispatch) and **no fresh start after removal or revocation** (AD-3 item 4).
2. Manual `start --seat` passes the zero value and keeps its behaviour; existing `start_decision_test.go` and `seat_attempt_test.go` cases stay green unchanged.
3. No second decision function: autostart calls the same chain (C-002).

**Files**

- `internal/cli/start_decision.go`
- `internal/cli/seat_attempt.go`

**Validation**

- [ ] Existing manual-start tests unchanged and green; one new subcase proves manual start still waits and still starts fresh after a confirmed removal.

### Subtask T011 – Per-seat results that keep the evidence reason

**Steps**

1. A small internal result keeps the first evidence reason across the stop and reread, the fresh cause and `identity_resumed`, mapped to `{seat, action, reason, identity_resumed}` with reasons from the frozen enum only.
2. One seat's refusal is recorded and the loop continues; the run exits 0 with the per-seat list.

**Files**

- `internal/cli/autostart_run.go`

**Validation**

- [ ] Covered by T012's table; every frozen reason appears at least once.

### Subtask T012 – Reconciliation table test

**Steps**

1. Quickstart row 6 owner: `TestAutostartReconcileTable` in the new file `internal/cli/autostart_run_test.go`, with one named subcase per `entry-autostart-run` case: held, new, resume, expired, alive (run twice, one process), reboot-new, reboot-resume, same-boot, unknown, removed, endpoint. The harness selects them through `AGENT_BUS_SEAT_CASES` (`internal/contracttest/run/seat_entry.go`).
2. Use the existing fake bus and detached-child fixtures from `start_decision_test.go`/`seat_attempt_test.go`.

**Files**

- `internal/cli/autostart_run_test.go`

**Validation**

- [ ] All subcases pass; `removed` records nothing and dispatches nothing; `expired` records a fresh conversation.


## Test Strategy

- Owner tests: `TestAutostartEndpointWait`, `TestAutostartReconcileTable` (new file `autostart_run_test.go`). The black-box refusal vector is enabled in WP05.
- Run `go test -count=1 ./internal/cli/...` and `go test -tags contractclock ./internal/cli/...`.

## Definition of Done

- [ ] T008–T012 done with validation.
- [ ] Existing manual-start tests unchanged and green.
- [ ] `seat_attempt.go` edits are limited to the options parameter; WP04 also touches nearby launch code, so rebase on whichever lands first.

## Risks

- Sending a stop for a live provider, or starting a second process: the alive and stop/reread subcases guard it.
- Waiting for readiness at boot would stall the unit: the dispatch-only subcase guards it.
- A second start implementation would let autostart and manual start drift (C-002).

## Reviewer Guidance

- Trace each frozen AD-6 row to a named subcase and its expected action and reason.
- Check manual start's zero-value options keep #376 behaviour.
- Check no credential or bearer appears in output.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.
