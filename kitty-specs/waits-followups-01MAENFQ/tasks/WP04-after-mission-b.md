---
work_package_id: WP04
title: Holder seat, live-lead step and known limits after mission B (IC-04)
dependencies:
- WP01
- WP02
- WP03
requirement_refs:
- FR-013
- FR-014
- FR-015
- NFR-001
- NFR-004
- NFR-005
- C-004
- C-006
- C-007
planning_base_branch: feat/waits-followups
merge_target_branch: feat/waits-followups
branch_strategy: Planning artifacts for this mission were generated on feat/waits-followups. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits-followups unless the human explicitly redirects the landing branch.
subtasks:
- T020
- T021
- T022
- T023
- T024
phase: Phase 3 - After mission B
history:
- at: '2026-12-22T11:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/messaging/
create_intent: []
execution_mode: code_change
model: fable-5.2
owned_files:
- internal/messaging/api.go
- internal/manager/api.go
- internal/manager/owned.go
- docs/design/slice-1-contracts/vectors/work-wait.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP04 - Holder seat, live-lead step and known limits after mission B

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## ⛔ External dependency: mission B must be merged first

This WP depends on **mission B, branch `feat/seat-lifecycle-resume`, being merged into `main`**. That mission is outside this one, so the dependency is not in the frontmatter; it is stated here and in `tasks.md` (C-004). Do not claim or start WP04 until the lead confirms B's merge. WP01, WP02 and WP03 must also be approved or done.

## Objective

- **FR-013 (item 23)**: `Requests.Holder` stops returning the seat nobody reads.
- **FR-014 (item 18, if cheap)**: a vector step shows that the holder's copy of a wait-raised alert is suppressed when the holder is the live lead.
- **FR-015**: recheck known limits 1 (inactive timer after a policy change), 2 (retained inactive alert during a hold), 3 (seatless re-begin) and 8 (budget across re-leases) against `main` after B, then state each in one line in `docs/collaboration.md`, or record that B made it moot.

Read first: spec FR-013 to FR-015 and C-004, plan IC-04, research R-8, and the #301 triage rows 1, 2, 3, 8, 18 and 23 (`~/agent-bus-work/da71c6be/i301/triage.md`). Context-only reference: issue #301.

## Branch Strategy

- Planning/base branch: `feat/waits-followups`. Final merge target: `feat/waits-followups`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP04 --agent <name> --mission waits-followups-01MAENFQ`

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

Out-of-map note: `internal/manager/waits.go` (the two `Holder` call sites), `docs/collaboration.md`, slice-1 `contract-tests.md` and `internal/buildgate/gates_test.go` are owned by earlier WPs. Edit them here as recorded out-of-map edits; those WPs are done by the time this one starts.

## Test budget (stated up front)

FR-013 is a signature change checked by the build and the existing suites. FR-014 is one vector step with a mutant. FR-015 is a doc change backed by a written recheck (file and line evidence on post-B `main`).

---

## Subtask T020 - Precondition

1. Confirm with the orchestrator that `feat/seat-lifecycle-resume` is merged into `main`, and note its merge commit.
2. The mission branch takes `main` the way the orchestrator directs (do not merge or rebase on your own initiative). Rerun `go test ./...` on the result before changing anything.

## Subtask T021 - `Requests.Holder` drops the seat (FR-013)

1. `internal/manager/api.go` ~:93: change the interface to `Holder(tx *storage.Tx, request, session string) (delivery string, leasedOpen bool, err error)`.
2. `internal/messaging/api.go` ~:135-177: drop the seat from the implementation.
3. Update the callers: `internal/manager/owned.go` ~:70 and `internal/manager/waits.go` ~:219 and ~:579 (out-of-map). Recheck for any caller or fake B added.
4. The build and all suites pass; behaviour is unchanged.

## Subtask T022 - Holder-is-live-lead step (FR-014, if cheap)

In `vectors/work-wait.json` (setup `team`, contract clock): the holder of a request is the live lead; a wait on that request expires; the lead gets one alert, and no separate holder copy is sent. Needs a live-lead holder fixture plus the existing sweep steps. Mutant: remove the suppression at `internal/messaging/inactive.go` (~:105-108 on pre-B main; find it again after B). Drop under C-006 if it needs a new setup.

## Subtask T023 - Recheck and document limits 1, 2, 3, 8 (FR-015)

For each limit, reread the triage evidence against post-B `main` and decide: still real (add one line to the waits limits paragraph in `docs/collaboration.md` ~:198) or moot (record in the hand-off with file and line evidence why B removed it). Write the recheck table in the hand-off: limit, evidence, verdict.

## Subtask T024 - Gates and caps

Run the full validation list above. Report the measured counts of `manager` and `messaging` and the repo total.

## Definition of Done

- B's merge confirmed and recorded; `Holder` narrowed with all callers updated.
- FR-014 step with mutant evidence, or a recorded drop.
- FR-015 recheck table and doc lines (or moot records).
- All gates green with CI flags; caps raised by the measured delta only; repo total reported.

## Reviewer guidance (Codex gpt-6.2-astra, high)

Quote the posture block above in the review prompt. Check that the recheck verdicts cite post-B code, that no caller still expects a seat, and that the doc lines are accurate.
