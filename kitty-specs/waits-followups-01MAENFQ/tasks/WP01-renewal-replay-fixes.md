---
work_package_id: WP01
title: Renewal and replay fixes with the D108 clause (IC-01)
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-012
- NFR-001
- NFR-005
- C-001
- C-002
- C-003
- C-005
- C-007
- NFR-002
- NFR-003
- NFR-004
- SC-001
- SC-002
- SC-003
planning_base_branch: feat/waits-followups
merge_target_branch: feat/waits-followups
branch_strategy: Planning artifacts for this mission were generated on feat/waits-followups. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/waits-followups unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-waits-followups-01MAENFQ
base_commit: 8d414a39f688fbe93ddc2e28459f209ae770a6ab
created_at: '2026-12-22T11:01:39.255550+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
- T008
phase: Phase 1 - Behaviour fixes and contract
history:
- at: '2026-12-22T11:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/manager/
create_intent: []
execution_mode: code_change
model: fable-5.2
owned_files:
- internal/manager/waits.go
- docs/design/slice-1-contracts/vectors/wait-end.json
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/freeze.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/buildgate/gates_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 - Renewal and replay fixes with the D108 clause

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Two behaviour fixes and one refactor in `internal/manager/waits.go`, with their vector steps, surface text and the D108 clause:
- **FR-001 (item 4)**: a fresh, authorized session `wait.renew` of an open wait, whose deadline is valid and in the future but at or before the wait's current deadline (millisecond precision), returns 200 with the wait unchanged. Nothing is charged and nothing is stored.
- **FR-002 (item 5, option A)**: a replay of a saved `wait.declare` rechecks the caller's authority (membership, subject in the caller's project, owner or current lead for a commitment subject, and the caller's lease for a request subject). It does not recheck a commitment subject's state or the awaited event.
- **FR-003 (item 24)**: the session renew refusal command is chosen by `reason == "deadline_too_far"`, not by the Go type of the refusal data.
- **FR-012**: D108 gains clauses (10) and (11), committed only after the lead's go.

Read first: `kitty-specs/waits-followups-01MAENFQ/spec.md` (FR-001, FR-002, Assumptions with the 2026-12-22 amendments), `plan.md` D-1, D-2, D-3, D-5, D-7 (each with its 2026-12-22 amendment), `research.md` R-1 to R-3. Context-only reference: issue #301.

## Branch Strategy

- Planning/base branch: `feat/waits-followups`. Final merge target: `feat/waits-followups`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP01 --agent <name> --mission waits-followups-01MAENFQ`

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

## Test budget (stated up front)

One layer: contract vector steps in `docs/design/slice-1-contracts/vectors/wait-end.json`, run on a `contractclock` build with `--logical-time`. Manager has no unit test file for waits; add none unless a branch cannot be reached by a vector. Every new or changed step names the risk it guards in its `note`.

Fail-first (NFR-002): before changing Go code, build a `contractclock` binary from main `063f615a` in a scratch worktree, run the **whole** `wait-end` vector against it (so fixtures and bindings exist), and save the failing step names and output for the hand-off. The FR-001 and FR-002 steps must fail there and pass on the branch.

---

## Subtask T001 - Renewal steps (FR-001), red first

**Purpose**: pin the non-extending renewal and its order against the existing rules.

**Steps** (in `wait-end.json`):
1. **The two existing spent-budget steps** (lead ruling 2): the step with key `example-key-wait-end-10` (~:519, "A second renewal points to the precise operator command") and the step with key `example-key-wait-end-15` (~:887, "Clearing and redeclaring does not reset the consumed renewal") both resend the current deadline with the budget spent and expect `403 renewal_limit`. Under FR-001 that becomes a 200 no-op. Change **one** of them into the 200 no-op case (recommended: `-10`, expecting 200 with the wait unchanged and `renewals: 1`). Give the **other** (recommended: `-15`) a genuinely later deadline so it still expects `403 renewal_limit` and still checks the shared budget, with the operator command carrying the deadline asked for. Update both `note`s to name the risk. Confirm that the operator renewal-limit command is still pinned by at least one other step (for example the past-cap spent-budget step).
2. Add, with the budget still unspent on a fresh wait: renew to the **same** deadline -> 200, wait unchanged, `renewals: 0`; then renew to an **earlier** future deadline -> 200, wait unchanged, `renewals: 0`; then renew **later** within the cap -> 200, `renewals: 1` (proves the allowance was kept).
3. Add the operator-set case: an operator declares or extends a wait past the session cap on an event whose session budget is unspent; the session renews to exactly that deadline -> 200, wait unchanged, `renewals: 0`, not `deadline_too_far`.
4. Add an operator renewal to an **earlier** deadline -> 200 with the new, earlier deadline (C-005, operator unchanged; this kills the "drop the session-only guard" mutant).
5. Check that the existing past-deadline step (D108 point 9: `deadline_too_far`, null command) and the cleared-wait renew step (~:678, `409` with the history command) still hold; they guard "future check first" and "open-wait check first". Do not change them.

**Validation**: on the main build, the steps of items 1 (the 200 one), 2 and 3 fail; record that.

## Subtask T002 - Replay steps (FR-002, option A), red first

**Purpose**: the replay fix covers a commitment subject's state and an awaited event that has ended; the lease stays authority.

**Steps** (in `wait-end.json`):
1. **Owner replay after keep**: the commitment owner declares a wait on its own commitment with a retry key; the owner keeps the commitment; the owner replays the identical declaration with the same key -> 201 with the saved receipt (same wait id and declaration time). On main this is `409 state_conflict`.
2. **Owner replay after withdraw**: the same with a commitment that the lead withdraws (or another withdraw path the fixture allows) -> saved receipt.
3. **No side effect, lease moved** (lead ruling, option A form): a worker declares on its begun request with a retry key; the lease moves to another holder (defer, then the other worker begins, or the reassignment path the fixture already uses near steps ~89-100); the old holder replays the declaration -> `409 state_conflict` (as the frozen step `waits.json` ~:3571 expects for a deferral). Then read the new holder's state and show it untouched: its waits (`wait.list`), the request hold (`work.read` waits on the obligation) and the lease (the new holder still holds the delivery).
4. Keep the existing awaited-ended replay step (~step 73, "the new precondition is applied to a replay") unchanged; it already expects the saved receipt.
5. Keep the existing authority-loss steps (a caller who is not owner, lead or holder) unchanged.

**Validation**: items 1 and 2 fail on main; item 3 passes on main and on the branch (a ratchet: it guards option A).

## Subtask T003 - Non-extending renewal in `renewWait` (FR-001)

**Steps**:
1. In `renewWait`, keep `openWaitForChange` first, so cleared, expired, met and failed waits keep their refusals.
2. For a session caller only: parse the deadline and apply the "format" and "in the future" checks with today's refusals (format: the `refuseMember` refusal; past: `deadline_too_far` with `latest_deadline` and no command). Then, if the requested deadline, formatted like the stored one (`contract.FormatTime` of the millisecond-truncated time), is at or before `w.Deadline`, return `contract.Result{Code: contract.CodeOK, Data: map[string]any{"wait": w}}` without `saveWait` and without touching `Renewals`.
3. Only then run the existing budget, cap and `renewalLimit` logic unchanged.
4. Pick the smaller diff between splitting `waitDeadline` into a validity part and a cap part, or calling it once without the cap for the early check. Do not change `waitDeadline`'s refusal data or messages.
5. The comparison must be on the same representation as `w.Deadline` (string compare of `FormatTime` output is safe only if both are UTC with fixed millisecond width; otherwise compare parsed times).

**Edge cases**: a stale session still gets the `acknowledgement_stale` warning (the `Project: s.staleWarning` hook runs on the result); a replay of a renewal returns its saved result as today.

## Subtask T004 - Authority-only replay of a saved declaration (FR-002)

**Steps**:
1. `replayDeclare` stops calling `authorizeDeclare`. Add a small check, for example `authorizeReplay(c, request)`, that runs:
   - `waitCaller(c, request.Project)` (membership, project, D97 standing unchanged);
   - for a request subject: `requestInProject`, then `Requests.Holder` with today's lease and delivery checks and refusals (the lease is authority; frozen step `waits.json` ~:3571);
   - for a commitment subject: `findCommitment` in the caller's project and, for a session, `waitOwnerOrLead`; **no** `r.State != "active"` check;
   - no awaited-event lookup at all.
   Refusals use `waitReadStep` as today.
2. Alternatively thread a `replay bool` through `authorizeWaitSubject` to skip only the commitment `active` check; choose the smaller, clearer diff. Either way, the fresh `wait.declare` path is unchanged.
3. Update the comment above `authorizeDeclare` (~:252-256) so it states exactly what a replay rechecks.
4. The replay path must make no store write beyond what the saved receipt reflects.

## Subtask T005 - Command chosen by reason (FR-003)

**Steps**:
1. Replace `data, tooFar := refusal.Data.(map[string]string)` (~:626) with a read of the refusal's `reason` member. Note that `waitDeadline` uses `map[string]string` but `refuseMember` uses `map[string]any`, so read `reason` from either shape (a tiny helper) and take `latest_deadline` only when the reason is `deadline_too_far`.
2. Keep the "future deadline only" condition: a past deadline gets no command (D108 point 9).
3. Add a step if none exists: a session renew with a malformed deadline (budget left) -> `request_invalid` with a null command. It kills the "invert the reason check" mutant.

## Subtask T006 - Mutants (NFR-003)

Apply each mutant by hand on a scratch copy, run the `wait-end` vector (and `waits` where relevant), confirm it fails, revert. Record each mutant and the failing step in the hand-off.
- FR-001: `<=` to `<`; drop the session-only guard; move the check after the budget check; move it before the "in the future" check; move it before `openWaitForChange`.
- FR-002: drop the `Holder` lease check on replay (killed by T002 item 3 and `waits.json` ~:3571); keep the commitment `active` check on replay (T002 items 1-2); drop `waitOwnerOrLead` on replay (existing authority-loss step); drop `waitCaller` on replay.
- FR-003: invert the reason comparison; compare `renewal_limit` instead.

## Subtask T007 - Surface text, contract-test rows, D108 clause, pin

**Steps**:
1. `docs/design/slice-1-contracts/surfaces.md`, renewal paragraph (~:1751-1763): add one sentence for FR-001 (a session renewal of an open wait to a deadline at or before its current one returns the wait unchanged and charges nothing; a renewal cannot shorten a wait; `wait.clear` ends one early). Near the replay text (~:1715 or wherever replays of declarations are described), add one sentence for FR-002 matching clause (11). No other change.
2. `docs/design/slice-1-contracts/contract-tests.md`: update the `wait-end` row's risk text for the new and changed steps. If WP03 has already landed, keep its edits to the `waits` and `roster` rows.
3. **D108 clause, lead first (C-002)**. Do not commit `freeze.md` until the lead's go is relayed. When the code and steps are green, stop and hand the orchestrator the exact text to append at the end of D108's last cell (after "...its content is unchanged."), which is plan D-5's final text: the lead-in `2026-12-22, follow-ups of agent-bus#301 (amendment, no new row).`, then clause (10) and clause (11) verbatim, then `Also surfaces.md, vectors/wait-end.json.` (adjust only the file list, and say so, if you changed other files). Mark the subtask blocked until the go arrives. D108 stays the last row; nothing is renumbered.
4. After the go: append the text, then regenerate the pin with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows -count=1`, rerun without the flag, and check `git diff internal/contracttest/gates/testdata/freeze-rows.txt` changes only the D108 line.

## Subtask T008 - Gates and caps

Run the full validation list above. Raise the `manager` cap only by the measured delta. Report: the fail-first evidence, the mutant table, the gate results, the measured `manager` count and the repo total.

## Definition of Done

- FR-001, FR-002, FR-003 behave as specified; steps fail on main where stated and pass on the branch.
- All mutants killed and recorded.
- `surfaces.md`, `contract-tests.md` updated; D108 clause committed only after the lead's go; freeze-row pin changed only for D108.
- No schema, reason code, message, stored shape or frozen vector ID change (NFR-005).
- All gates green with CI flags; cap raised by the measured delta only; repo total reported.

## Risks

- Check order decides which refusal wins; the steps in T001 item 5 guard it.
- Replay must keep refusing a caller who lost the lease, the owner role or the lead role.
- The freeze-row pin covers every row; regenerate, never hand-edit.

## Reviewer guidance (Codex gpt-6.2-astra, high)

Quote the posture block above in the review prompt. Check: the no-op runs after `openWaitForChange` and after the future check, session only; the replay path keeps `Holder` and skips only the commitment `active` check and the awaited lookups; no store write on a no-op or replay; the two changed steps match the lead's ruling; the mutant table is complete; the D108 text equals plan D-5's final clauses.
