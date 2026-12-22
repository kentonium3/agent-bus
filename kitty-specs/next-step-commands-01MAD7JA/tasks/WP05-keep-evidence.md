---
work_package_id: WP05
title: Keep the evidence of an uncertain write
dependencies:
- WP01
requirement_refs:
- FR-007
- FR-008
- FR-013
- SC-003
planning_base_branch: feat/next-step-commands
merge_target_branch: feat/next-step-commands
branch_strategy: Planning artifacts for this mission were generated on feat/next-step-commands. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/next-step-commands unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-next-step-commands-01MAD7JA
base_commit: 0a98e1ee5106260daafe6120d5bfd658628945f3
created_at: '2026-12-21T21:57:54.282151+00:00'
subtasks:
- T019
- T020
- T021
- T022
agent: claude
history:
- at: '2026-12-21T21:37:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/recovery.go
create_intent:
- internal/cli/enroll_recover_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/recovery.go
- internal/cli/recovery_test.go
- internal/cli/render.go
- internal/cli/enroll_recover.go
- internal/cli/enroll_recover_test.go
role: implementer
---
# Work Package Prompt: WP05 – Keep the evidence of an uncertain write

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Stop the bus suggesting, or enrolment causing, the deletion of an uncertain write's record.

**Independent test**: The recovery and enrolment tests show the attempt file still present and pending.

Read first, in `kitty-specs/next-step-commands-01MAD7JA/`: `spec.md`, `plan.md` (design decisions AD-1 to AD-11), `data-model.md` and `contracts/contract-deltas.md`. `research.md` has the reasons.

## Branch Strategy

- Planning branch and merge target: `feat/next-step-commands`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP05 --agent claude --mission next-step-commands-01MAD7JA`

## Rules

- Stay within `owned_files`. A small edit outside it needs a one-line reason in the hand-off.
- Mission B (seat-lifecycle-resume) owns `session_expired` and `authorize`. D6 foundations owns warnings and join menus. Don't change either.
- No live host changes. Don't run the installed bus, and never run `spec-kitty merge`.
- Record each finished subtask with `spec-kitty agent tasks mark-status`.

> **Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
> 1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
> 2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
> 3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
> 4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
> 5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
> 6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
> Project charters may tighten or relax this; say so explicitly.

## Subtasks

### T019 `membership_changed`

In `ReplayAttempt`, the reply has `attempt`, a null `next_step.command`, the unchanged catalogue text, and `data` `{"reason": "membership_changed", "actor": "operator"}`. The attempt is still recorded as `pending_reconciliation`, and nothing is sent. Don't change `withAttempt`'s signature or `finish`; mission B builds on both. A deliberate `--discard` still works: keep its existing test.

### T020 Plain text

In `render.go`, when a reply has an attempt and no command, print one line with the attempt id. The discard command used to be its only printed copy. The existing test helper always adds `--json`, so call the text path in the recovery test.

### T021 Enrolment

`enrollRecover` replays the newest unsettled acknowledgement for the conversation and settles a definite refusal, which deletes the record. Skip an attempt that belongs to an earlier session **before** choosing the newest. There are two forms:

1. `a.Scope.Session` is set.
2. The file `c.local.predecessor(a.Ref)` exists. A rejoin's acknowledgement records no session in the journal (`selectAcknowledgementBearer` clears it) and writes the old session id there (`secrets.go`). If the file can't be read for any reason other than not existing, skip the attempt.

Test both forms: the attempt file survives enrolment unchanged. Test that an earlier session's newer attempt doesn't hide an older first-join one. First-join recovery is already covered in `internal/api/enroll_join_acceptance_test.go` and must stay green. If a fixture there suits the new cases better than a new test file, use it and record the one-line reason.

### T022 Verify

`go test ./internal/cli ./internal/api`.

## Definition of Done

- No reply contains `--discard`.
- Both forms of attempt survive enrolment.
- First-join recovery still passes.
- The plain-text output shows the attempt id.
- Tests failed before the change and pass after it, with both results in the hand-off.
- `gofmt` and `go vet` are clean.

## Risks

- D6 foundations edits `render.go` and `enroll_recover.go`. Keep the skip self-contained.

## Reviewer guidance

Reviewer: Codex `gpt-6.2-astra`, high effort, read-only. The implementer never reviews its own work. At most two rounds. Quote the lean rule above word for word.

**Security note (lead ruling, 2026-12-21):** FR-013 fixes a path that deletes evidence. Confirm that enrolment never settles an earlier session's attempt in either form, and that first-join recovery still works. Look for any other caller of `settle` that can delete a `membership_changed` attempt.
