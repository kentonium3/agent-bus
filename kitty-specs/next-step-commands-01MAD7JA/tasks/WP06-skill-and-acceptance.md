---
work_package_id: WP06
title: Skill, guide and acceptance
dependencies:
- WP02
- WP03
- WP04
- WP05
requirement_refs:
- FR-011
- C-004
- C-006
planning_base_branch: feat/next-step-commands
merge_target_branch: feat/next-step-commands
branch_strategy: Planning artifacts for this mission were generated on feat/next-step-commands. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/next-step-commands unless the human explicitly redirects the landing branch.
subtasks:
- T023
- T024
- T025
history:
- at: '2026-12-21T21:37:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
role: implementer
agent: claude
model: claude-fable-5-2
execution_mode: code_change
authoritative_surface: internal/install/skills/agent-bus/
create_intent: []
owned_files:
- internal/install/skills/agent-bus/shared.md
- docs/collaboration.md
---
# Work Package Prompt: WP06 – Skill, guide and acceptance

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Make the text agents read match the bus, and show the whole mission working.

**Independent test**: The full suite passes, and the skill contains no rule that the bus now makes unnecessary.

Read first, in `kitty-specs/next-step-commands-01MAD7JA/`: `spec.md`, `plan.md` (design decisions AD-1 to AD-11), `data-model.md` and `contracts/contract-deltas.md`. `research.md` has the reasons.

## Branch Strategy

- Planning branch and merge target: `feat/next-step-commands`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP06 --agent claude --mission next-step-commands-01MAD7JA`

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

### T023 Skill

In `shared.md`:

- Replace the `membership_changed` paragraph. Say that when `data.actor` is `operator`, the agent stops and gives the operator the attempt id. Remove "Do not run the offered `--discard`".
- Add one sentence near the placeholder table: a quoted `'<name>'` in a returned command is a value for the agent to choose, and it is replaced by one quoted argument. Don't list the four names.

Keep the change small: both peers edit other paragraphs of this file. If a test pins skill text, update it and record the one-line reason.

### T024 Guide

`docs/collaboration.md` quotes the wake hint in two places. Update both to the full form.

### T025 Acceptance

```sh
test -z "$(gofmt -l .)" && go build ./... && go vet ./... && go test ./...
```

Then run the contract validators, and `vectorgate` for slices 1 and 4a with the options in `.github/workflows`. Follow `quickstart.md`. Record what ran, what passed and anything that couldn't run on this host.

## Definition of Done

- The discard warning is gone.
- The placeholder sentence names no values.
- T025 results are recorded truthfully, including anything skipped.
- Tests failed before the change and pass after it, with both results in the hand-off.
- `gofmt` and `go vet` are clean.

## Risks

- Skill text is easy to grow. The aim is fewer words, not more.

## Reviewer guidance

Reviewer: Codex `gpt-6.2-astra`, high effort, read-only. The implementer never reviews its own work. At most two rounds. Quote the lean rule above word for word.

Read the skill as a new agent would. Could it act on every returned command without another rule?
