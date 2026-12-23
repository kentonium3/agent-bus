---
work_package_id: WP02
title: Command builders and the grammar check
dependencies:
- WP01
requirement_refs:
- FR-009
- FR-010
- NFR-001
- NFR-003
- SC-001
- SC-004
planning_base_branch: feat/next-step-commands
merge_target_branch: feat/next-step-commands
branch_strategy: Planning artifacts for this mission were generated on feat/next-step-commands. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/next-step-commands unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-next-step-commands-01MAD7JA
base_commit: 136cab2776c0d39c0bf25d123faba6c50aec8525
created_at: '2026-12-21T21:57:46.117247+00:00'
subtasks:
- T006
- T007
- T008
- T009
agent: claude
history:
- at: '2026-12-21T21:37:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contract/
create_intent:
- internal/contract/nextcommands.go
- internal/cli/returnedcommand_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/contract/nextcommands.go
- internal/cli/returnedcommand_test.go
- internal/cli/commands.go
role: implementer
---
# Work Package Prompt: WP02 – Command builders and the grammar check

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Put every returned command of this mission in one file, with a test that keeps them complete.

**Independent test**: `go test ./internal/contract ./internal/cli` passes, and dropping an option from a builder fails with the command named.

Read first, in `kitty-specs/next-step-commands-01MAD7JA/`: `spec.md`, `plan.md` (design decisions AD-1 to AD-11), `data-model.md` and `contracts/contract-deltas.md`. `research.md` has the reasons.

## Branch Strategy

- Planning branch and merge target: `feat/next-step-commands`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP02 --agent claude --mission next-step-commands-01MAD7JA`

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

### T006 Grammar test

`internal/cli/returnedcommand_test.go`, package `cli`:

- `parseReturnedCommand(t, command) (operation string, refusal *contract.Refusal)`. It splits the command as a POSIX shell would for plain words and single quotes, requires the first word to be `agent-bus`, replaces declared placeholders with a valid value, and calls `parseArgs`. A `<...>` that isn't declared fails the test and names the command. Mission B reuses this helper, so keep its signature small.
- Case table 1: every builder, with the options that must be present. Parsing alone doesn't catch a missing `--program`, or a missing `--conversation` that would switch to the operator's credential.
- Case table 2: every `next_step.command` in `docs/design/*/vectors/*.json`. If a step has a `templates` entry for that field, read the template. If the field or a parent is under `ignore`, skip it.
- The operator placeholders already in the contract (`ROOT`, `<workspace>`, `<absolute-t3-program>`, `<absolute-t3-home>`, and those in T008) are a separate named list in the test file.
- One named exemption: the bare `agent-bus session join`, owned by mission B. The test fails if no vector uses it any more, so that the exemption gets deleted.

### T007 Builders

`internal/contract/nextcommands.go`: one function per row of the table in `data-model.md`, and `Placeholders` with `<outcome>`, `<assignee>`, `<subject>` and `<message>`. Builders write placeholders in single quotes. Take plain strings that the caller has already validated. Add a comment that says so, and that caller text such as a subject or body must never be passed in. No generic command-builder type: these are seven or eight one-line functions.

### T008 `hosted pair`

In `HostedPairMain`, return one command: `agent-bus hosted pair --root '<root>' --model '<provider>=<model>'`. `cmd/agent-bus/hosted_tty_test.go` checks for both option names and must pass unchanged.

### T009 Proof

Remove one required option and then one optional but necessary option (`--program`) from a builder. Record both failures in the hand-off, then restore the code.

## Definition of Done

- The helper and both tables exist.
- The only exemption is the bare `session join`.
- T009 evidence is recorded.
- No builder accepts a subject or body.
- Tests failed before the change and pass after it, with both results in the hand-off.
- `gofmt` and `go vet` are clean.

## Risks

- A too-clever shell splitter. Plain words and single quotes are enough.

## Reviewer guidance

Reviewer: Codex `gpt-6.2-astra`, high effort, read-only. The implementer never reviews its own work. At most two rounds. Quote the lean rule above word for word.

Check that the vector walk really visits commands (assert a minimum count), and that `ignore` handling cannot hide a changed field.
