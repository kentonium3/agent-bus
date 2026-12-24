---
work_package_id: WP04
title: Detached consent confirmation
dependencies: []
requirement_refs:
- FR-009
- NFR-005
planning_base_branch: feat/seat-autostart
merge_target_branch: feat/seat-autostart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-autostart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-autostart unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-autostart-01MAK5TT
base_commit: 707339efc224060d37a01c10f157fbd323b5e012
created_at: '2026-12-24T05:00:05.672305+00:00'
subtasks:
- T013
- T014
- T015
phase: Phase 1 — Foundations
history:
- at: '2026-12-24T05:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/launch_child.go
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/launch_child.go
- internal/launcher/child.go
- internal/cli/seat_evidence.go
- internal/launcher/consent*.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 – Detached consent confirmation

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
- **Report progress** with `spec-kitty agent tasks add-history WP04 --note "..."`.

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

- [ ] A detached (tmux) seat's dev-channels prompt is confirmed by the launcher and recorded in the launch journal.
- [ ] The consent driver exercises the real dispatch and journal path.
- [ ] Added non-test Go lines ≤ 84 (70 + 20%), or the overrun is recorded.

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
spec-kitty agent action implement WP04 --agent claude --mission seat-autostart-01MAK5TT
```

## Subtasks & Detailed Guidance

### Subtask T013 – Call Consent after terminal dispatch in the launch child

**Steps**

1. In `internal/cli/launch_child.go` (the `Terminal.Start` caller, line ~118), call the existing `Terminal.Consent` (`internal/launcher/consent.go`) after a successful start.
2. Return the outcome (`confirmed` | `not_seen`) in a new `ChildResult` field (`internal/launcher/child.go`). A consent error records `not_seen` and never fails a successful dispatch. The attended backend is unchanged.

**Files**

- `internal/cli/launch_child.go`
- `internal/launcher/child.go`

**Validation**

- [ ] A test fails if Consent is never called after terminal dispatch.

### Subtask T014 – Record consent in the launch journal

**Steps**

1. Extend the strict journal decoder and writer (`internal/cli/seat_evidence.go`) with `consent`; older journals without it stay readable.
2. Keep the operator `choice_required` (`consentCommand`) only for `not_seen`.

**Files**

- `internal/cli/seat_evidence.go`

**Validation**

- [ ] A journal written after a confirmed exchange carries `consent: confirmed`; one without the field still decodes.

### Subtask T015 – Make the consent vector check the real path

**Steps**

1. Update the `entry-consent` driver (`internal/launcher/consent_test.go`) so it checks a real dispatch through the launch child and the persisted journal value, including the stale-screen and no-screen negatives already in the vector.
2. The vector flip to `ci:true` and the native tmux CI job are WP05's.

**Files**

- `internal/launcher/consent_test.go`

**Validation**

- [ ] `go test -count=1 ./internal/launcher/... ./internal/cli/...` green with tmux present; skips only where tmux is absent, as today.


## Test Strategy

- Owner tests: the consent-call test (T013), the journal decode test (T014), and the `entry-consent` driver (T015).
- Use the existing fake provider's consent mode; no real Claude.

## Definition of Done

- [ ] T013–T015 done with validation.
- [ ] Attended backend behaviour unchanged.

## Risks

- A consent exchange typing into the wrong pane would inject keys into a live provider: the existing exact-target and visible-pane rules (consent.go) must stay; the stale-screen negative guards it.
- A consent failure that fails the dispatch would strand a started seat.

## Reviewer Guidance

- Check Consent runs only after a successful terminal start, on the exact target.
- Check `not_seen` never fails dispatch and older journals still decode.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.
