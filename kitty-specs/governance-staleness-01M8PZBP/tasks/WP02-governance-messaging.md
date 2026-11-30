---
work_package_id: WP02
title: 'Governance and messaging: delete the dead program write (J-8); planner assign offer (#45)'
dependencies:
- WP01
requirement_refs:
- FR-005
- FR-008
- NFR-002
- NFR-003
- SC-001
- SC-002
planning_base_branch: fix/governance-staleness
merge_target_branch: fix/governance-staleness
branch_strategy: Planning artifacts for this mission were generated on fix/governance-staleness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/governance-staleness unless the human explicitly redirects the landing branch.
subtasks:
- T005
- T006
- T007
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/governance/programs.go
- internal/governance/programs_test.go
- internal/messaging/plan.go
- internal/messaging/plan_test.go
- docs/design/slice-1-contracts/vectors/messaging.json
role: implementer
tags: []
tracker_refs: []
---

# WP02: Governance and messaging: delete the dead program write (J-8); planner assign offer (#45)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Delete the dead program-staleness write now that WP01 derives program standing (J-8), and make `message.plan` offer `work assign` only to a lead whose effective grants contain `assign` (#45).

## Context

- Read `spec.md`, `plan.md` ("S1 work package shape") and `research.md` (R-4), plus /home/kgale/agent-notes/agent-bus-go-p5/gs/postplan.answer.md finding 6 (J-8) and finding 7 (msg-plan).
- WP01 is merged into your workspace: program.status now derives standing.
- Lead ruling Q3: check the role first. A non-lead gets `lead`; a lead without assign gets `assign`. Frozen `msg-plan` step 0 must stay unchanged.
- Sanctioned out-of-map edits (record each in your report): program.json (the J-8 vector), contract-tests.md rows, frozen-vector-ids.txt, surfaces.md (the plan's assign condition ~:876-879).

### Subtask T005: Delete markProgramStale (J-8)
- Remove the program MarkStale write (governance/programs.go ~:57-89) and anything only it used.
- A Go test asserts that program reconfiguration makes ZERO MarkStale calls (a fake acknowledgements seam) and leaves the acknowledgement records unchanged.
- Vector in program.json: keep a second member project (empty `projects` is refused); remove the first project and re-add it with changed directives; program.status for its sessions follows the digests.
- Update programs_test.go's stored-state test (~:118) to the derived behaviour.

### Subtask T006: Planner assign offer (#45)
- plan.go (~:43-45): offer `agent-bus work assign` only when the caller's role is `lead` AND `c.Principal.Grants` contains `assign`. Name `lead` when the role fails, else `assign`.
- Tests: all four role/grant combinations.
- New vector in messaging.json: a lead whose assign is denied by a live exception gets no assign offer, and the capability is `assign`.
- Frozen msg-plan step 0 stays unchanged.

### Subtask T007: Gates
- gofmt, vet, `go test ./...`, cross-builds, validate on both packages, both vectorgates (they need sockets; list what couldn't run).
- Report governance, messaging and membership production lines.

## Definition of Done
- T005-T007 done; the new vectors fail on 0709ebb8 where applicable and pass now; frozen vectors unchanged.

## Reviewer Guidance
- Make sure nothing else reads the stored program flag.
- Mutation: restore the role-only plan check, and the #45 vector must fail.

## Refusals

If a permission check or a safety check refuses any action, stop. Don't retry it, reword it or work around it. Report it in your final answer.

## Implementation command

```bash
spec-kitty agent action implement WP02 --agent codex --mission governance-staleness-01M8PZBP
```
