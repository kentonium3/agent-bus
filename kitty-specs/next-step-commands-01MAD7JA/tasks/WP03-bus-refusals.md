---
work_package_id: WP03
title: Refusals and notice from the bus
dependencies:
- WP01
- WP02
requirement_refs:
- FR-001
- FR-002
- FR-004
- FR-005
- FR-012
- FR-014
- NFR-001
- NFR-002
- SC-002
planning_base_branch: feat/next-step-commands
merge_target_branch: feat/next-step-commands
branch_strategy: Planning artifacts for this mission were generated on feat/next-step-commands. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/next-step-commands unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-next-step-commands-01MAD7JA
base_commit: 9d9ce90af2eee35713f26323ff47970b5d0a6279
created_at: '2026-12-21T22:12:05.104809+00:00'
subtasks:
- T010
- T011
- T012
- T013
- T014
agent: claude
history:
- at: '2026-12-21T21:37:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent:
- internal/api/explain_refusal_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/messaging/ack.go
- internal/messaging/ack_test.go
- internal/messaging/messages.go
- internal/messaging/messages_test.go
- internal/messaging/instruction.go
- internal/messaging/instruction_test.go
- internal/messaging/program_access_test.go
- internal/api/op/op.go
- internal/api/pipeline.go
- internal/api/notice_episodes_test.go
- internal/api/explain_refusal_test.go
- internal/membership/remove.go
- internal/membership/remove_test.go
role: implementer
---
# Work Package Prompt: WP03 – Refusals and notice from the bus

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Fill in the ids at each place where the bus refuses a request or sends the project notice.

**Independent test**: The refusal tables in `internal/messaging` and `internal/membership` assert the exact commands and pass.

Read first, in `kitty-specs/next-step-commands-01MAD7JA/`: `spec.md`, `plan.md` (design decisions AD-1 to AD-11), `data-model.md` and `contracts/contract-deltas.md`. `research.md` has the reasons.

## Branch Strategy

- Planning branch and merge target: `feat/next-step-commands`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP03 --agent claude --mission next-step-commands-01MAD7JA`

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

For each subtask, change the expected command in the owning test first and see it fail.

### T010 Begin, finish and wrong kind

- `ack.go`: name the delivery that caused the refusal. The replay path uses the same function.
- `messages.go` `reply`: build the finish command only after the existing recipient check. A request the caller doesn't hold still gets no command.
- `sendKindRefusal`: `reply` and `response` get the reply command with `'<message>'`. `request` gets the assignment command. Fill in the assignee only for a project send that addresses exactly one session id, when that session exists in the caller's project, isn't the caller and hasn't departed (the checks in `work.go`). Otherwise use `'<assignee>'`, so an unknown session looks the same as a hidden one.

### T011 Program address

`checkSendAddresses` runs during decoding and has no caller. Add `Explain func(*Call, *contract.Refusal) error` to `op.Op`. In `pipeline.go` `snapshot`, call it when `contract.Decode` refuses the body, after `authorize` has returned. Don't edit `authorize`; mission B is rewriting it.

Only `message.send` sets it, and it returns at once unless the reason is `program_address` and the pointer starts with `/to/`. The rules are in plan AD-3. With `relates_to`, there is no command: a program send would show a private message to the whole program. Remove the partial command from `checkSendAddresses`.

Cover this through the HTTP layer in `explain_refusal_test.go`, because the messaging fixture stops at decoder refusals: one publishable kind, one `relates_to` case with no command, and one case that shows the refusal still comes before the grant check.

### T012 Project notice

Body: `The instructions for project changed (digest <D>). Run "agent-bus governance inspect --conversation <C>" to read them, then acknowledge the digest that inspect shows.` Read the recipient's session once, for both scopes. Leave the program text exactly as it is.

### T013 Removal preview

After `approval_stale`, a session caller's command includes the caller's own conversation, not the target's. The operator's command doesn't change. The handler already loads the caller. Mission B edits nearby functions in `remove.go`, so change only this statement and what it needs.

### T014 Verify

`go test ./internal/messaging ./internal/membership ./internal/api ./internal/cli`, then `vectorgate` for slice 1 if the host can run it.

## Definition of Done

- Every command is asserted in full.
- The order of refusals is unchanged.
- `authorize` is untouched.
- No added bus request; at most one extra session read per refusal.
- Tests failed before the change and pass after it, with both results in the hand-off.
- `gofmt` and `go vet` are clean.

## Risks

- Reading the caller in `Explain` must not renew a lease or write.

## Reviewer guidance

Reviewer: Codex `gpt-6.2-astra`, high effort, read-only. The implementer never reviews its own work. At most two rounds. Quote the lean rule above word for word.

Security: look for any path that reveals whether an unknown session exists, copies caller text into a command, or suggests a wider audience for a related message.
