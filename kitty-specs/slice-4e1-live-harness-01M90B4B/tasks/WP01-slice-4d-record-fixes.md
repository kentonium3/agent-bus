---
work_package_id: WP01
title: Slice 4d record fixes
dependencies: []
requirement_refs:
- FR-011
- C-004
- C-005
- C-006
planning_base_branch: feat/slice-4e1-live-harness
merge_target_branch: feat/slice-4e1-live-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e1-live-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e1-live-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e1-live-harness-01M90B4B
base_commit: a410639d769d9d947a91235669fcb158ca167f97
created_at: '2026-12-04T11:31:46.124461+00:00'
subtasks:
- T001
- T002
- T003
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-4-contracts/vectors/hosted.json
- docs/design/slice-4-contracts/contract-tests.md
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
role: implementer
tags: []
tracker_refs: []
---

# WP01: Slice 4d record fixes

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Use the lead's post-plan revision and amendments in the mission [plan](../plan.md) and [spec](../spec.md). The Slice 4d [analysis report](../../slice-4d-hosted-transport-01M8YJG8/analysis-report.md) records the title mismatch as I12.

## Standing rules (binding for this WP)

- Stay within the three owned files. Keep provider behavior, vector IDs, schema and managed actions as recorded. The two-CLI-homes guard belongs to Slice 4e.2 (C-004).
- Run gofmt on owned Go files before finishing. This work package owns no Go files.
- Never print the process environment. In commit text, use `kentonium3/agent-bus#N` for issue references. No bare `#N`. Leave hosts, IPs, secrets, token paths and personal paths out of public records (C-006).
- Codex implements and Sonnet reviews, at most two rounds (C-005). If the provider filter forces Claude Opus to implement, Codex reviews read-only. If no qualifying independent reviewer can complete review, park the WP. Keep the lean slice-end audit.

## Objective

Correct the frozen `hc-launch-lost-reply` title to describe its actual managed proof and record the two-CLI-homes race as a Slice 4d known limit (FR-011). Regenerate and verify the Slice 4b contract pins.

## Context

The vector's note covers a kill after valid reply and a pre-commit drop, exact reopen and two concurrent reopens for both providers. The focused 4d tests cover hook returns. This WP has no dependency and can land independently of the harness.

## Detailed Subtasks

### Subtask T001: Align the frozen lost-reply title (FR-011)

**Purpose.** Keep the frozen title within the proof described by the note.

- In `docs/design/slice-4-contracts/vectors/hosted.json` edit only the `title` of `hc-launch-lost-reply`. Name recovery across process interruption and reopen. Remove the hook-return claim.
- Preserve the note, ID, cites, setup, managed action and steps byte-for-byte. A JSON reformat would add unrelated changes.

**Validation.** Read the title against the note. A title such as “Recover the original hosted create across interruption and reopen” matches the proof.

### Subtask T002: Record the two-CLI-homes known limit (FR-011, C-004)

**Purpose.** Preserve the scope boundary for the guard.

- In `docs/design/slice-4-contracts/contract-tests.md` record the race when two separate CLI homes act on the same hosted work and do not share their local coordination. Identify the guard as Slice 4e.2 work.
- Keep the existing inventory and behavior claims intact. The entry is a known-limit record.

**Validation.** Check that the entry names the race and the follow-up without claiming that Slice 4d or 4e.1 guards it.

### Subtask T003: Regenerate and verify the frozen pins (FR-011)

**Purpose.** Bind the revised contract text to its pin gate.

- Regenerate `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` with `TestSlice4bContractPins`. Re-run that test without update mode, then run the contract gates and validator.
- Read back pin changes. Every changed line must directly result from the two approved text edits.

## Definition of Done

- The title agrees with the frozen note and the two-CLI-homes race is documented.
- Regenerated pins pass in read-only mode. The contract gates pass and validation reports `errors=0`.
- The work stays within the three owned files.

## Acceptance commands

Run from the repository root with the local toolchain. These contract checks use the ordinary build.

```bash
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
go test -mod=readonly -count=1 ./internal/contracttest/gates -run 'TestSlice4bContractPins$' -update-slice4b-pins
go test -mod=readonly -count=1 ./internal/contracttest/gates -run 'TestSlice4bContractPins$'
go test -mod=readonly -count=1 ./internal/contracttest/gates
go run -mod=readonly ./cmd/contract-test validate docs/design/slice-4-contracts
```

## Size

Two focused text edits and generated pin rows. No added Go or new test scaffolding. Build to the low end, one table per family, shared 4d helpers, no per-case scaffolding. Reuse the existing generator and validator.

## Risks

- Pin regeneration can absorb unrelated contract edits. Verify the pin delta against the owned text changes.

## Reviewer Guidance

Compare the frozen title with the existing note and verify the exact pin update and read-only replay. Check that the known limit assigns the guard to Slice 4e.2.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts are on `kitty/mission-slice-4e1-live-harness-01M90B4B`, consolidating into `feat/slice-4e1-live-harness` for one PR to `main`. Execution worktrees are allocated per computed lane from `lanes.json`. Use the computed lane and let the workflow select the base.

Implementation command:

```bash
spec-kitty agent action implement WP01 --agent <name> --mission slice-4e1-live-harness-01M90B4B
```
