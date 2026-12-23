---
work_package_id: WP01
title: Warnings carry an exact command (IC-01)
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-013
- NFR-001
- NFR-002
- NFR-003
- C-001
- C-004
planning_base_branch: feat/d6-foundations
merge_target_branch: feat/d6-foundations
branch_strategy: Planning artifacts for this mission were generated on feat/d6-foundations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/d6-foundations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-d6-foundations-01MAD2JM
base_commit: 8e0529e52f0f9ab84980d08f5958514cff9c08a2
created_at: '2026-12-21T20:36:54.686947+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
phase: Phase 1 - Warnings
history:
- at: '2026-12-21T20:33:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contract/
create_intent: []
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- internal/contract/refusal.go
- internal/contract/envelope.go
- internal/contract/envelope_test.go
- internal/api/op/op.go
- internal/api/pipeline.go
- internal/api/retry.go
- internal/api/wire.go
- internal/api/stale_standing_acceptance_test.go
- internal/governance/api.go
- internal/governance/inspect.go
- internal/governance/inspect_test.go
- internal/governance/exceptions_test.go
- internal/cli/api.go
- internal/cli/client.go
- internal/cli/client_test.go
- internal/cli/render.go
- internal/cli/render_test.go
- internal/cli/seat_attempt.go
- internal/install/launchprint.go
- internal/roster/roster.go
- internal/messaging/messages.go
- internal/membership/seat_start.go
- internal/wake/poller.go
- internal/wake/poller_test.go
- internal/wake/notify.go
- internal/wake/tools.go
- internal/wake/tools_test.go
- internal/wake/testdata/tool-schema-bundles.json
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/schemas/http/governance.inspect.response.schema.json
- docs/design/slice-1-contracts/schemas/cli/governance.inspect.response.schema.json
- docs/design/slice-1-contracts/vectors/governance-republish.json
- docs/design/slice-1-contracts/vectors/program-messaging.json
- docs/design/slice-1-contracts/vectors/join-workspace.json
- docs/design/slice-1-contracts/vectors/store-migrate.json
- docs/design/slice-1-contracts/vectors/work.json
- docs/design/slice-1-contracts/vectors/fixtures/program_team.json
- docs/design/slice-4a-contracts/vectors/wake-notify.json
- docs/design/slice-4a-contracts/vectors/fixtures/wake-program-channel.json
- internal/contracttest/gates/frozen_fields_test.go
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 - Warnings carry an exact command (IC-01)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`, model `gpt-6.2-astra`, reasoning effort `xhigh`

---

## Review Feedback

Check `spec-kitty agent tasks status` for a `review_ref` on this work package. Address every item before finishing, and record what changed with `spec-kitty agent tasks add-history WP01 --note "..."`.

## Delivery posture (quoted verbatim from postures/lean-delivery@1.md)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The source posture has no digest line; this recorded line is copied verbatim from the style template:

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objective

A stale session gets one warning per stale scope, each with the exact inspect command. The inspect reply carries the finished acknowledge command. Text output, JSON and the wake reminder show the same command.

Done when:

- [ ] A session stale in its project and one program reads two warnings, project first, each with its own inspect command.
- [ ] Running only commands returned by the bus makes both scopes current.
- [ ] The operator's inspect reply has no `acknowledge_command`, and no warning carries an acknowledge command.
- [ ] A new client accepts and prints an old server's stale warning (old text, no command).
- [ ] A stale wake poll makes no `session.status` request.

## Context & Constraints

- Read `spec.md`, `plan.md`, `research.md`, `data-model.md` and `contracts/contract-deltas.md` in `kitty-specs/d6-foundations-01MAD2JM/` first. Where they differ from this prompt, stop and report it.
- AD-1 to AD-5, K-1 to K-5, K-13 and K-14 govern this WP.
- `contract.Result.Warnings` is `[]Code` today (`internal/contract/refusal.go:39`); the envelope writes code and message (`internal/contract/envelope.go:38-45`).
- `internal/api/pipeline.go:138-148` already computes the ordered stale list, and each entry already has its inspect command (`internal/membership/standing.go`, `StaleAcknowledgements`).
- The client compares warning text at `internal/cli/client.go:262-265`. `TestReplyWarnings` pins that as "changed message"; the lead approved flipping it.
- WP02 owns `join.go`, `acknowledge.go` and the other membership menu files. Changing the return type of `joinWarnings` and `acknowledgementWarnings` there is an expected out-of-map edit: types only.
- Line numbers were read before `main` was last merged. Find the named function if a line has moved.
- Go 1.27.4 and the standard library only. No compatibility layer, no new dependency.
- **Out-of-map rule:** stay inside `owned_files`. If a shared file must change (for example `contract-tests.md`, `frozen-vector-ids.txt`, the gate exceptions, the MCP mirror, or an existing test that pins old behaviour), make the smallest edit and record one line of reason with `spec-kitty agent tasks add-history`.
- Use throwaway bus roots. Never read or change a live bus, its credentials or its configuration. Never print a credential.
- Do not push, open a pull request or edit files under `kitty-specs/`.

## Branch Strategy

- Planning base and merge target: `feat/d6-foundations`.
- Work in the workspace that the implement command gives you. Do not choose a base branch or create another worktree.

```bash
spec-kitty agent action implement WP01 --agent codex --mission d6-foundations-01MAD2JM
```

## Subtasks & Detailed Guidance

### Subtask T001 - Contracts for warnings, stale text and inspect

**Purpose**: Put K-1 to K-4 in place before the code.

**Steps**

1. Add optional `command` (string, 1 to 300) to `properties.warnings.items` in the envelope schema. Remove its fixed-text condition for `acknowledgement_stale` only; keep the others.
2. Set the catalogue text to exactly: "Some of your instructions changed. Run the command to read them, then acknowledge the digest it shows."
3. Add optional `acknowledge_command` (string, max 400) to both inspect response schemas.
4. Update every stale step in the owned vectors: new text, a `command` built from that actor's own conversation, and one warning per stale scope in order. Add steps that pin `acknowledge_command` for a session and its absence for the operator.
5. Update the gate exceptions for exactly the changed steps. Regenerate the slice-4b pins with the gate's own flag and review the diff.

**Validation**

- [ ] `go run ./cmd/contract-test validate` passes for slice 1 and slice 4a.
- [ ] A step whose session is stale in two scopes expects two warnings.
- [ ] Gates pass without update flags.

### Subtask T002 - Warning type and envelope

**Purpose**: Carry a command from the operation to the wire (AD-1).

**Steps**

1. Add `type Warning struct { Code Code; Command string }` to `internal/contract` and change `Result.Warnings` to `[]Warning`.
2. Write `command` with `omitempty`. The message stays the catalogue text.
3. Change the `Warnings` hook in `internal/api/op/op.go` and its use in `retry.go`.
4. Convert every producer: join, acknowledge, seat start, roster, send, launch print. None of them gains a command.

**Validation**

- [ ] A warning without a command serializes without the member, never `null` or empty.
- [ ] Replayed writes return the same warnings as before.

### Subtask T003 - Client accepts and keeps warnings

**Purpose**: Make a new client work with an old and a new server (R2-5).

**Steps**

1. Accept the optional `command` in `envelopeShape`; keep the closed list of codes.
2. Delete the warning text comparison. Keep the comparison of the top-level message.
3. Keep the received message and command in the client's warning, so a relayed warning prints what was received.
4. Flip only the "changed message" case of `TestReplyWarnings`. Add an old stale reply (old text, no command) as a fixture.

**Validation**

- [ ] Uncatalogued codes are still rejected.
- [ ] A `null`, empty or 301-character command is rejected.

### Subtask T004 - Stale warnings per scope and the acknowledge command

**Purpose**: AD-2 and AD-4.

**Steps**

1. In the pipeline, append one warning per entry of the stale list, using its command.
2. Let the governance session dependency return the conversation reference. Update the adapter in `wire.go` and the test fakes.
3. For a session caller, add `acknowledge_command`: `agent-bus governance acknowledge --conversation <C> --scope <scope> --digest <digest>`, always with `--scope`.
4. Leave `stale_acknowledgements` in `session.status` unchanged.

**Validation**

- [ ] The command's scope and digest equal the reply's own `scope` and `digest`.
- [ ] After a further republish, the older command is refused and nothing is recorded; the current one succeeds on the same fixture.

### Subtask T005 - Text output

**Purpose**: Show the command wherever warnings are printed (FR-005).

**Steps**

1. In `render.go`, print the command on the line after its warning.
2. For `TextOutput` results, keep warnings and commands on stderr so stdout stays pasteable.

**Validation**

- [ ] `launch print` stdout still holds only the launch command.

### Subtask T006 - Wake reminder

**Purpose**: AD-5: use the warnings already received.

**Steps**

1. Collect the stale warnings from the last page read in the poll.
2. Build the reminder as message then command, one pair per warning, on the first notification sent.
3. Delete `staleReminders`, `staleReminder` and the `session.status` request.

**Validation**

- [ ] The test counts requests on a stale poll and finds no `session.status`.
- [ ] The program-delivery authorization read is unchanged.

### Subtask T007 - MCP mirror and round trip

**Purpose**: K-14 and NFR-001.

**Steps**

1. Update the envelope and inspect definitions in `tools.go`, the bundle golden file and the definition count.
2. Extend `stale_standing_acceptance_test.go`: take the returned command strings, run them through the real command line, and check both scopes' stored standing after each step.
3. Validate an old server's stale reply against the new tool schema.

**Validation**

- [ ] The test types no scope, digest or conversation of its own after the first read.
- [ ] Swapping the two scopes' commands makes the test fail.

## Test Strategy

- Write the behaviour test first and see it fail for the stated reason. Record the failing output in the commit message.
- One owning test per behaviour, named for the risk it guards. Test through the real command line or HTTP entry point where the behaviour is visible there.
- Run the focused packages while working, then `go test ./...`, `go vet ./...`, `go run ./cmd/hygiene` and the contract validations before handing over.

## Definition of Done

- [ ] Every item under Objective holds and every validation box is met.
- [ ] Contracts changed before or with the code, and gates pass without update flags.
- [ ] Changes are committed with a clear message, and the tree is clean.

## Reviewer Guidance

- The reviewer is a Claude model, never the implementer. Quote the lean rule above in the review brief.
- Name NFR-002 (commands grant nothing) and User Story 3 (the requested role is kept) as security properties.
- Revert one independent part of the change at a time and confirm that its test fails.
- Check every item marked "Unreviewed fold" by name.
