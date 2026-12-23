---
work_package_id: WP03
title: Cheap vector coverage (IC-03)
dependencies: []
requirement_refs:
- FR-008
- FR-009
- FR-010
- NFR-001
- NFR-005
- C-006
- C-007
- SC-004
planning_base_branch: feat/waits-followups
merge_target_branch: feat/waits-followups
branch_strategy: Planning artifacts for this mission were generated on feat/waits-followups. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits-followups unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-waits-followups-01MAENFQ
base_commit: ad6839db059b9eb7d986a25fd8df36156dc96a19
created_at: '2026-12-22T11:02:09.426123+00:00'
subtasks:
- T015
- T016
- T017
- T018
- T019
phase: Phase 2 - Docs, cleanup and coverage
history:
- at: '2026-12-22T11:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/vectors/
create_intent: []
execution_mode: code_change
model: fable-5.2
owned_files:
- docs/design/slice-1-contracts/vectors/waits.json
- docs/design/slice-1-contracts/vectors/roster.json
- docs/design/slice-4-contracts/vectors/commitments-seat.json
- docs/design/slice-4-contracts/contract-tests.md
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 - Cheap vector coverage

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Pin branches that work on main but have no vector step ("coverage, if cheap"; C-006):
- **FR-008 (item 17)**: the assignee branch of the ended-request read.
- **FR-010 (item 20)**: a successful renew and clear by a stale session, and `not_member` for a departed session. The operator declare on a request already exists (`waits.json` ~:829, "The operator may declare on the request when exactly one open delivery is leased") and is credited; do not add a duplicate.
- **FR-009 (item 19)**: a cross-project assertion in `roster-waits`, and (if cheap) a step pinning `declared_by.seat` in the roster `Waiting` fact with a seated lead.

No Go code changes. This WP tests behaviour already on main, so it runs in parallel with WP01. Read first: spec FR-008 to FR-010 and C-006, plan D-6 (amended 2026-12-22), research R-7. Context-only reference: issue #301.

**C-006 drop rule**: drop an item, with a one-line reason in the hand-off and the WP activity log, if it needs a new vector setup, a harness change, a pinned slice-4 change the gate refuses, or more than about 40 lines.

## Branch Strategy

- Planning/base branch: `feat/waits-followups`. Final merge target: `feat/waits-followups`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP03 --agent <name> --mission waits-followups-01MAENFQ`

## Roles and models (C-007)

- **Implementer**: Fable 5.2. **Reviewer**: Codex gpt-6.2-astra at high effort. The implementer never reviews its own work; a review by the implementing model does not count.
- Review findings are ranked blocker or note under the charter's lean rule; two review rounds per checkpoint, then the lead decides.
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, mark-status, move to review). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never push, never `git stash` (use `git show HEAD:path` or a scratch worktree for baselines), never touch live bus files, `~/.local/share/agent-bus`, `~/agent-bus-go` or credentials.

## Posture (lean-delivery@1, quoted verbatim)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

## Validation (mirror CI exactly; NFR-001)

Copy each command from `.github/workflows/ci.yml` rather than retyping it. The set is:

- `go vet ./...` and `go test ./...`
- `go test -tags contractclock ./internal/api ./internal/contracttest/clockwire`
- Build the candidate with `go build -tags contractclock -o <T>/agent-bus ./cmd/agent-bus`, and the pinned format-2 binary from a checkout of `FORMAT2_PIN` (ci.yml "Build pinned format-2 agent-bus").
- Vector gates, each with the flags its CI job uses:
  - slice 1 (ci.yml ~:144): `--logical-time --select all-ci --require-zero-gaps docs/design/slice-1-contracts`
  - slice 4a (~:308): `--logical-time --select all-ci --require-zero-gaps docs/design/slice-4a-contracts`
  - slice 4 (~:404): `--logical-time --select all-ci --require-zero-gaps --require-zero-exclusions --trace-steps docs/design/slice-4-contracts`
  - slice 5 (~:521): `--logical-time --select all-ci --require-zero-gaps docs/design/slice-5-contracts`
  - slice 6 (~:608): no `--logical-time`; `--select all-ci --require-zero-gaps --require-opt-in docs/design/slice-6-contracts`
- `go run ./cmd/contract-test validate` for the slice-1, 4, 4a, 5 and 6 packages.
- `go test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`

A gate you cannot run locally (for example a host capability) is named in the hand-off with the reason; it is never reported as passed.

## Size caps (NFR-004)

Caps live in `internal/buildgate/gates_test.go`. Raise a cap only by the measured delta of this WP, with a dated comment in the existing style, in the same commit as the code. Report each touched package's measured count and the repo `total` line from the size gate in the hand-off.

Out-of-map note: WP01 owns `docs/design/slice-1-contracts/contract-tests.md` and `vectors/wait-end.json`. Put this WP's new slice-1 steps in `waits.json` and `roster.json` only. Update the risk text of the `waits` and `roster-waits` rows in slice-1 `contract-tests.md` as a recorded out-of-map edit, and rebase onto WP01 if it lands first (keep both WPs' edits).

## Test budget (stated up front)

One layer: contract vector steps. Each new step names its risk in `note` and must fail against a hand-applied mutant of the branch it covers (SC-004). No Go tests.

---

## Subtask T015 - Assignee ended-request read (FR-008)

In `waits.json`, near the existing ended-request steps: an assignee (not the requester) declares a wait awaiting a request whose obligation has closed -> `409 state_conflict` with command `agent-bus work read --conversation C --view assigned`. Use the work-assign steps the vector already has. Mutant: make the assignee branch of `RequestEnded` (`internal/messaging/api.go` ~:120-133) return the requested view; the step must fail.

## Subtask T016 - Stale and departed sessions (FR-010)

In `waits.json`:
1. A session whose acknowledgement is stale (the vector already republishes instructions to make one stale, ~steps 59-63) renews and then clears its own open wait -> 200 each, with the `acknowledgement_stale` warning.
2. A session that has left the project (a leave step) renews or clears a wait -> `not_member`.
3. Credit the existing operator-on-request step (~:829) in the hand-off.
Mutants: drop the stale warning hook on renew/clear; let a departed session pass `waitCaller`.

## Subtask T017 - Cross-project roster assertion (FR-009)

In `roster.json`, vector `roster-waits`: with a wait open in the second project, the first project's roster shows none of it (no `waits` member on any candidate from the other project). Reuse the two-project setup if the vector or setup already has one; otherwise drop under C-006. Mutant: drop the project filter in the roster `Waiting` fact (`internal/manager/owned.go` ~:55-81).

## Subtask T018 - Seated lead `declared_by.seat` (FR-009, if cheap)

In slice-4 `vectors/commitments-seat.json` (setup `seated`, vector `roster-commitments`): a seated lead declares a wait; the roster's `waits` fact for the seat shows it via `declared_by.seat`. Slice-4 active vector contents are pinned (`internal/contracttest/gates/testdata/slice4b-contract-pins.txt`, `slice4b_pins_test.go`); regenerate the pin with `go test ./internal/contracttest/gates -run Slice4b -update-slice4b-pins -count=1` (flag defined in `slice4b_pins_test.go`; check the exact test name there), rerun without the flag, and check the pin diff touches only `commitments-seat.json` lines; never hand-edit. Update slice-4 `contract-tests.md` for the row. If the pin or the gate's `--require-zero-exclusions` makes this more than a step, drop it under C-006. Mutant: remove the `declared_by.seat` clause at `internal/manager/owned.go` ~:64-66.

## Subtask T019 - Mutants, rows, gates

Record each mutant and the failing step. Update the contract-test rows. Run the full validation list above. No Go code changes means no cap change; report the repo total anyway.

## Definition of Done

- Each kept item has a step that fails against its mutant; each dropped item has a recorded reason.
- The existing operator-on-request step is credited to FR-010.
- All gates green with CI flags.

## Reviewer guidance (Codex gpt-6.2-astra, high)

Quote the posture block above in the review prompt. Check that each step guards the branch it claims (mutant evidence), that no duplicate of an existing step was added, and that pins were regenerated, not hand-edited.
