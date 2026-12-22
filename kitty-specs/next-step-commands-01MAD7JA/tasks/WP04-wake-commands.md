---
work_package_id: WP04
title: Wake hint and reply tool
dependencies:
- WP01
- WP02
requirement_refs:
- FR-003
- FR-006
- NFR-001
- NFR-002
planning_base_branch: feat/next-step-commands
merge_target_branch: feat/next-step-commands
branch_strategy: Planning artifacts for this mission were generated on feat/next-step-commands. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/next-step-commands unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-next-step-commands-01MAD7JA
base_commit: a6dcebabc58d0de5d992aaca0658f7f891f476b8
created_at: '2026-12-21T22:12:14.153350+00:00'
subtasks:
- T015
- T016
- T017
- T018
agent: claude
history:
- at: '2026-12-21T21:37:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/wake/notify.go
- internal/wake/tools.go
- internal/wake/tools_test.go
- internal/wake/poller_test.go
- internal/wake/policy_wait_test.go
- internal/wake/testdata/tool-schema-bundles.json
role: implementer
---
# Work Package Prompt: WP04 – Wake hint and reply tool

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Give the seat complete commands on the wake channel.

**Independent test**: `go test ./internal/wake` passes with the full commands asserted.

Read first, in `kitty-specs/next-step-commands-01MAD7JA/`: `spec.md`, `plan.md` (design decisions AD-1 to AD-11), `data-model.md` and `contracts/contract-deltas.md`. `research.md` has the reasons.

## Branch Strategy

- Planning branch and merge target: `feat/next-step-commands`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP04 --agent claude --mission next-step-commands-01MAD7JA`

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

Change the expected text in the existing tests first and see them fail.

### T015 Hint

`agent-bus: new deliveries are pending; run agent-bus message read --conversation <C>` The supervisor has the conversation. There is no closing full stop: a conversation reference may itself end in one, so a copied command could name the wrong conversation. An optional reminder still follows on its own line.

### T016 Reply tool

For an id that doesn't start with `program:`, return the reply command with the channel's conversation and `'<message>'`. Never repeat the id that was passed in. An unregistered program id still returns no command.

### T017 Schema mirror

Add `actor` to the `refusal_data` definition in `tools.go` to match `common.schema.json`, and regenerate `tool-schema-bundles.json` with the repository's own update flag. Don't edit the golden file by hand.

### T018 Verify

`go test ./internal/wake`, and `vectorgate` for slice 4a if the host can run it.

## Definition of Done

- The hint and the refusal carry the conversation.
- The schema mirror matches the contract.
- No caller-supplied id appears in output.
- Tests failed before the change and pass after it, with both results in the hand-off.
- `gofmt` and `go vet` are clean.

## Risks

- D6 foundations changes `notifyPending`, and all three missions regenerate the golden file.

## Reviewer guidance

Reviewer: Codex `gpt-6.2-astra`, high effort, read-only. The implementer never reviews its own work. At most two rounds. Quote the lean rule above word for word.

Copy the command to the end of the hint's first line and check that it parses to the right conversation.
