---
work_package_id: WP02
title: Docs, help, dead method and scoping test (IC-02)
dependencies: []
requirement_refs:
- FR-004
- FR-005
- FR-006
- FR-007
- FR-011
- NFR-001
- NFR-004
- NFR-005
- C-007
planning_base_branch: feat/waits-followups
merge_target_branch: feat/waits-followups
branch_strategy: Planning artifacts for this mission were generated on feat/waits-followups. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits-followups unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-waits-followups-01MAENFQ
base_commit: e9a63fb9ceeb18147af96d2e28abaac931adf92b
created_at: '2026-12-22T11:01:53.031893+00:00'
subtasks:
- T009
- T010
- T011
- T012
- T013
- T014
phase: Phase 2 - Docs, cleanup and coverage
history:
- at: '2026-12-22T11:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: []
execution_mode: code_change
model: fable-5.2
owned_files:
- internal/cli/help.go
- internal/cli/agent_instructions_test.go
- internal/membership/wiring.go
- internal/membership/wiring_test.go
- docs/collaboration.md
- internal/install/skills/agent-bus/shared.md
- internal/install/skills/agent-bus/claude.md
- internal/install/skills/agent-bus/codex.md
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP02 - Docs, help, dead method and scoping test

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

- **FR-011 (item 21)**: the session-scoping test checks every agent skill file and the session examples in `docs/collaboration.md`, case-insensitively, with documented operator forms exempt.
- **FR-006 (item 15)**: the `event report` example in `docs/collaboration.md` carries `--conversation C`.
- **FR-005 (item 14)**: one line in the wait command help and one in `docs/collaboration.md`: rerunning a command with the same retry key gets `retry_key_reused`; `--attempt` retries the original write (relevant for `+DURATION` deadlines).
- **FR-007 (items 6, 7, 13)**: three known-limit lines in the waits limits paragraph.
- **FR-004 (item 27)**: remove `membership.Service.Current`; move its test to `EffectiveStanding`.

Read first: spec FR-004 to FR-007 and FR-011, plan D-4, research R-4 to R-6. Context-only reference: issue #301. No behaviour change, so no vector steps and no D row.

## Branch Strategy

- Planning/base branch: `feat/waits-followups`. Final merge target: `feat/waits-followups`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP02 --agent <name> --mission waits-followups-01MAENFQ`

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

Out-of-map note: `internal/buildgate/gates_test.go` is owned by WP01. If the `cli` cap needs raising here, make that one-line edit as a recorded out-of-map edit (state it in the hand-off) and rebase onto WP01 if it has landed.

## Test budget (stated up front)

One layer: Go tests. The widened `TestAgentInstructionWaitCommandsAreSessionScoped` owns FR-011 and indirectly FR-006; the moved `wiring_test.go` case owns `EffectiveStanding`. Docs and help lines are checked by reading them; no test is added for prose.

---

## Subtask T009 - Widen the scoping test, red first (FR-011)

**Steps** (in `internal/cli/agent_instructions_test.go`):
1. Loop over `../install/skills/agent-bus/shared.md`, `claude.md`, `codex.md` and `../../docs/collaboration.md`.
2. For each verb in `wait list`, `wait declare`, `wait renew`, `wait clear`, `event report`, match case-insensitively and allow any run of spaces between words (a regexp such as `(?i)wait\s+list`).
3. Accept the per-file placeholder: `--conversation <C>` in skill files, `--conversation C` in `collaboration.md`.
4. Exempt an explicit, named list of documented operator forms in `collaboration.md` (for example `wait list --kind operator` used as the operator's queue, and any `--project P` operator form). Keep the list short and comment why each is exempt.
5. Keep the existing floor (at least 10 checked in `shared.md`, and the ended-wait list line).
6. Run it on the unchanged tree: it must fail on the bare `event report --ref R` at `docs/collaboration.md` ~:191. Record the failure. Then do T010.
7. Name the risk guarded in the test comment.

## Subtask T010 - Scoped `event report` example (FR-006)

Change `agent-bus event report --ref R` at `docs/collaboration.md` ~:191 to `agent-bus event report --conversation C --ref R`. T009's test now passes.

## Subtask T011 - Retry-key line (FR-005)

1. `internal/cli/help.go`: add one line to the help of `wait.declare` and `wait.renew` (the commands that take `+DURATION`), for example via the existing per-operation `switch` that prints the `--discard` warning, or by extending `workDescriptions`: "Rerunning this command with the same retry key is refused with retry_key_reused, because a +DURATION deadline changes; use --attempt to retry the original write." Keep it one line.
2. `docs/collaboration.md`, the "Retry keys and attempts" paragraph (~:65): add one sentence with the same meaning.

## Subtask T012 - Known-limit lines (FR-007)

In the waits limits paragraph (`docs/collaboration.md` ~:198), add one line each:
- item 6: a report or renewal that lands after the deadline but before the next expiry sweep wins over the expiry; `wait list` is a read and does not renew a session's lease.
- item 7: with several assignees on a request, the first obligation to close decides the outcome of a wait on that request.
- item 13: a conversation ref that starts with `--` breaks the generated `--conversation <ref>` command; `--conversation=<ref>` avoids it. Host-generated refs do not start with `--`.

## Subtask T013 - Remove `membership.Service.Current` (FR-004)

1. Recheck: no interface declares `Current(tx *storage.Tx, sessionID string) (bool, error)` (search all of `internal/` and `cmd/`). If one does, stop: keep the method and say so in the hand-off.
2. Delete `Current` from `internal/membership/wiring.go`.
3. Move the `wiring_test.go` (~:104) use to `EffectiveStanding`, asserting the same `current` value.

## Subtask T014 - Gates and caps

Run the full validation list above. Report the measured counts of `cli` and `membership` and the repo total.

## Definition of Done

- The widened test failed on the unchanged tree and passes after T010.
- Help and docs lines present; three known-limit lines present.
- `Current` removed (or kept with the interface named).
- All gates green with CI flags; caps raised by the measured delta only; repo total reported.

## Reviewer guidance (Codex gpt-6.2-astra, high)

Quote the posture block above in the review prompt. Check that the exemption list cannot hide a session example, that the test really reads all four files, that the doc lines are accurate against the code, and that no interface needed `Current`.
