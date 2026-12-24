---
work_package_id: WP02
title: Autostart enable and disable commands
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-011
planning_base_branch: feat/seat-autostart
merge_target_branch: feat/seat-autostart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-autostart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-autostart unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-autostart-01MAK5TT
base_commit: 322dbc6974dd2cad32eb697bfd580d6646df8b0b
created_at: '2026-12-24T05:21:31.604547+00:00'
subtasks:
- T005
- T006
- T007
phase: Phase 2 — Integration
history:
- at: '2026-12-24T05:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/autostart.go
create_intent:
- internal/cli/autostart.go
- internal/cli/autostart_test.go
- internal/install/autostart.go
- internal/install/autostart_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/autostart.go
- internal/cli/autostart_test.go
- internal/install/autostart*.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 – Autostart enable and disable commands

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
- **Report progress** with `spec-kitty agent tasks add-history WP02 --note "..."`.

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

- [ ] `agent-bus autostart enable|disable` exist for operators, use WP01's service functions, and answer in the frozen response shapes.
- [ ] The unit's executable is the install `current` pointer.
- [ ] Added non-test Go lines ≤ 144 (120 + 20%), or the overrun is recorded.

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
spec-kitty agent action implement WP02 --agent claude --mission seat-autostart-01MAK5TT
```

## Subtasks & Detailed Guidance

### Subtask T005 – Add `autostart enable` and `autostart disable` commands

**Steps**

1. Define `autostart.enable` and `autostart.disable` as local operator commands in a new `internal/cli/autostart.go`, following the existing local-command pattern (`internal/cli/commands.go` `define`, local commands such as `install`/`controller`).
2. Responses follow `cli/autostart.enable.response.schema.json` and `cli/autostart.disable.response.schema.json`: codes ok, unchanged, unsupported, service_unavailable, service_unverified, usage_invalid, credential_missing, unsafe_location; `data.unit` is the `local/service-unit` record or null.
3. The profile is the one selected by the environment's configuration and state homes; `credential_missing` when no operator credential is provisioned (enable only).

**Files**

- `internal/cli/autostart.go`

**Validation**

- [ ] Each response validates against its frozen schema in the owning test.

### Subtask T006 – Choose the executable and wire installer steps

**Steps**

1. Use the install root's `current` pointer path for the unit's executable, as the controller unit does (`internal/install/controller_service.go:149`), so an update never needs to re-render the autostart unit.
2. If an install update or rollback must touch the autostart unit, add the minimum kind-aware step in a new `internal/install/autostart.go`; otherwise record in the hand-in that none is needed and why.

**Files**

- `internal/install/autostart.go`

**Validation**

- [ ] An install-level test proves the rendered executable path is the `current` pointer path.

### Subtask T007 – Command-level checks

**Steps**

1. One CLI test per normal path: enable then enable again (`unchanged`), disable then disable again (`unchanged`), Windows refusal, missing lingering refusal passed through with its remedy.
2. Help text and the command catalogue list the commands for operators only; no agent-facing surface (C-006, P18).

**Files**

- `internal/cli/autostart_test.go`

**Validation**

- [ ] `go test -count=1 ./internal/cli -run Autostart` green.


## Test Strategy

- Owner tests in `internal/cli/autostart_test.go` and `internal/install/autostart_test.go`; behaviour of the unit itself is owned by WP01's tests, not repeated here.
- Run `go test -count=1 ./internal/cli/... ./internal/install/...`.

## Definition of Done

- [ ] T005–T007 done with validation.
- [ ] Schemas validated; no agent-facing surface added.
- [ ] `internal/cli/autostart.go` leaves room for WP03's `autostart run` (WP03 defines `run` in its own file).

## Risks

- Pointing the unit at a release directory instead of `current` would leave a stale binary after updates.
- An agent-facing exposure of admin settings would breach P18.

## Reviewer Guidance

- Check the schema validation is against the frozen files, not copies.
- Check no behaviour from WP01 is re-tested here.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.
