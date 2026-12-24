---
work_package_id: WP05
title: Contracts in CI, native evidence and rollout
dependencies: [WP01, WP02, WP03, WP04]
requirement_refs:
- FR-010
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- SC-001
- SC-002
- SC-003
- SC-004
planning_base_branch: feat/seat-autostart
merge_target_branch: feat/seat-autostart
branch_strategy: Planning artifacts for this mission were generated on kitty/mission-seat-autostart-01MAK5TT, targeting feat/seat-autostart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-autostart unless the human explicitly redirects the landing branch.
subtasks: [T016, T017, T018, T019, T020]
phase: Phase 2 — Integration
agent: claude
history:
- at: '2026-12-24T05:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files: [docs/design/slice-6-contracts/vectors/seat-entry.json, docs/design/slice-4-contracts/vectors/seat-entry.json, docs/design/slice-1-contracts/freeze.md, internal/contracttest/gates/testdata/**, .github/workflows/ci.yml, docs/deployment.md]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 – Contracts in CI, native evidence and rollout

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
- **Report progress** with `spec-kitty agent tasks add-history WP05 --note "..."`.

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

- [ ] The four vectors run in CI and pass; D125 records the change.
- [ ] Native Linux and macOS survival evidence exists (job runs or scratch VM records).
- [ ] The rollout note says how to turn autostart on and retire the host script.
- [ ] The size ledger is measured and recorded.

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
spec-kitty agent action implement WP05 --agent claude --mission seat-autostart-01MAK5TT
```

## Subtasks & Detailed Guidance

### Subtask T016 – Enable the vectors and record freeze row D125

**Steps**

1. Set `ci:true` on `entry-autostart-unit`, `entry-autostart-run`, `entry-autostart-refusals` (slice-6) and `entry-consent` (slice-4); drop their "Expected red until WP08." notes and the refusal vector's ignored `/next_step/command` (its note says to drop it when `autostart run` lands).
2. Add freeze row D125 to `docs/design/slice-1-contracts/freeze.md` naming exactly these edits and stating that no schema or expected body changed (the lead ruling m-8w1j1ta5i5k0pf5lh0z93dm6ga, 2026-12-24 kept the removed/revoked row as frozen).
3. Regenerate pins and freeze rows with the gate flags (`-update-slice4b-pins`, `-update-freeze-rows`); never hand-edit generated testdata.

**Files**

- `docs/design/slice-6-contracts/vectors/seat-entry.json`
- `docs/design/slice-4-contracts/vectors/seat-entry.json`
- `docs/design/slice-1-contracts/freeze.md`
- `internal/contracttest/gates/testdata/`

**Validation**

- [ ] `go test ./internal/contracttest/...` green; `vectors-slice6` selects the three vectors with `--require-zero-gaps`.

### Subtask T017 – Run consent in the native tmux job

**Steps**

1. In `.github/workflows/ci.yml`, make the native tmux job run the `entry-consent` driver without skips (today it runs only the smoke test, ~line 496).

**Files**

- `.github/workflows/ci.yml`

**Validation**

- [ ] The job runs the vector on Linux and macOS.

### Subtask T018 – Native survival evidence job

**Steps**

1. Add a CI job on GitHub-hosted Ubuntu (enable lingering with sudo `loginctl enable-linger`, user manager) and macOS (launchd user agent) that builds the binary, starts a scratch bus, marks two seats on the stub provider and leaves one unmarked, runs `autostart enable`, then: restarts the user manager or bootstraps the agent, checks both seats launched and the unmarked one untouched, stops the unit, disables autostart, and checks the seat processes still run; runs `autostart run` again and checks both seats are left (NFR-001, NFR-002, NFR-003).
2. If a runner cannot host a user manager, say so in the hand-in, and gather the same observations on a scratch VM; never on a live host (C-005), and never claim unit goldens as this evidence.

**Files**

- `.github/workflows/ci.yml`

**Validation**

- [ ] Job logs show the observations; the hand-in links the run.

### Subtask T019 – Rollout note and retiring the host script

**Steps**

1. In `docs/deployment.md`, add the operator steps: mark seats with `seat configure … autostart`, run `autostart enable`, check, then retire the host autostart script, its user unit and the keystroke helper (SC-004). General terms only; no host names or paths.
2. Record the deletable host lines (about 1,340) and the measured added Go lines (NFR-004) in the hand-in.

**Files**

- `docs/deployment.md`

**Validation**

- [ ] Doc reviewed for hygiene.

### Subtask T020 – Full CI-faithful gate

**Steps**

1. Run the CI-faithful gate recipe at `nice -n 19` (unit tests, vectors all-ci on Linux, gates) and record exact results.

**Files**



**Validation**

- [ ] All green, or each failure reported with output; no failure treated as baseline.


## Test Strategy

- No new unit tests; this WP enables existing ones and adds native evidence.
- Run the CI-faithful gate at `nice -n 19`.

## Definition of Done

- [ ] T016–T020 done.
- [ ] Generated testdata regenerated, not hand-edited.
- [ ] Evidence honest: missing native evidence stays incomplete.

## Risks

- A runner without a user manager gives no evidence: then a scratch VM, recorded.
- Flipping a vector whose behaviour is not implemented would turn CI red.

## Reviewer Guidance

- Check D125 lists every edited vector field and nothing else.
- Check the native job really observes process survival after unit stop and disable.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.
