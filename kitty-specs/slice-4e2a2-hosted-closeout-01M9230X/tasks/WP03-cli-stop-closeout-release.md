---
work_package_id: WP03
title: 'CLI: stop, closeout and release'
dependencies:
- WP01
- WP02
requirement_refs:
- FR-005
- FR-006
- FR-007
- FR-012
- FR-014
- NFR-002
- C-005
- C-006
- SC-007
planning_base_branch: feat/slice-4e2a2-hosted-closeout
merge_target_branch: feat/slice-4e2a2-hosted-closeout
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a2-hosted-closeout. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a2-hosted-closeout unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a2-hosted-closeout-01M9230X
base_commit: a661e07901e6771d975feec90b618690fbee1a2c
created_at: '2026-12-05T17:33:53.193851+00:00'
subtasks:
- T012
- T013
- T014
- T015
- T016
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/hosted_closeout_integration.go
- internal/cli/hosted_closeout_integration_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/hosted_closeout_integration.go
- internal/cli/hosted_closeout_integration_test.go
- internal/cli/seat_evidence.go
- internal/cli/seat_attempt.go
- internal/cli/hosted_create_integration.go
- internal/cli/hosted_create_integration_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: CLI: stop, closeout and release

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [plan](../plan.md): "Summary", "FR-005 stop", "FR-006 closeout", "FR-007 two-homes guard", "Deferred a1 items folded in", and the round-1 amendments **R1-2, R1-5, R1-7, R1-9, R1-10, R1-13, R1-14**.
- [spec](../spec.md): Stories 1–3 and 7, FR-005, FR-006, FR-007, FR-014, C-005, C-006, C-007.
- WP01's transport additions (`Interrupt`, `ForceStop`, `RunFor` guard, `NonTerminal`, `QueueHeld`) and WP02's controller behaviour (case 1 and case 2 release, `hosted_step: claim`).
- Existing code:
  - `observeLaunch`, `sendStop`, `reconcileSeat`, `readDispatchJournal`, `dispatchEvidence` (`internal/cli/seat_evidence.go:80-232`);
  - the hosted create hook `InstallHostedCreate` (`internal/cli/hosted_create_integration.go`): lock, journal, claim the area, `Discover`, `Launch`, `Lookup`, attach hook;
  - the hook gate in `seatWrite` (`internal/cli/seat_attempt.go:134`, `intent.Mode == "new"`);
  - `hostedClosed()` on `seatView`.

## Standing rules (binding for this WP)

- **Build tag.** New behaviour lives in tagged files (`hostedintegration && (linux || darwin)`). Untagged files get at most nil-by-default hook variables. In a shipped build, `session stop` and the `seat status` reconcile on a hosted seat refuse exactly as today.
- **Evidence rule (C-005).** Only the exact projection counts: a unique terminal run for the journaled message ID, with a non-empty run ID, **and** no non-terminal run on the thread. Every other case is `unknown`.
- **Never probe by writing (C-006).** No re-dispatch. The only T3 writes are one `run.interrupt` and at most one `forceStopThread` per stop, and only as described in T012.
- **Bounded waits (NFR-002).** Every poll and retry has an explicit bound inside the operation's existing deadline. State the bound for waiting on the launch lock held by a concurrent create (R1-14).
- **Caps.** cli: 6,240/6,240, measured 2026-12-05. Raise the `cli` budget in `internal/buildgate/gates_test.go` by the **measured** delta in the same commit, with the number in the commit message. Ceiling for this WP: +140. Out-of-map edit of WP01's file, rationale: the cap rule. If you would exceed it, stop and report.
- **Hygiene.** `gofmt`. Never print the process environment. Write `kentonium3/agent-bus#N`.

## Objective

Make `session stop --seat` and the `seat status --seat` reconcile work for hosted seats in tagged builds by turning the exact T3 projection into the `dispatch`/`process` evidence the controller already understands, and set the two-homes claim before any T3 create.

## Subtasks

### T012 — The `hostedEvidence` hook

In `hosted_closeout_integration.go`, implement `hostedEvidence(ctx, journal launchJournal, interrupt bool) (dispatch string, process launcher.Observation)`:
1. **Journal guard (R1-7).** A missing, unreadable or corrupt journal, a nil `journal.Hosted` or a nil `journal.HostedTurn` returns `unknown`/`Unknown` with no T3 call and no dereference. This is also what a second home with no journal gets.
2. **Discover** the environment through the same suite binding as create. `journal.Hosted.Environment != env.ID()` → `unknown`.
3. **Lookup** once. Find the run with `RunFor(journal.HostedTurn.Message)`. No unique run → `unknown`.
4. **Queued work (R1-2).** If `interrupt` is set and the projection has any **queued** run other than the exact run, skip the interrupt and return `unknown`: an interrupt would let T3 start that queued work.
5. **Interrupt.** If `interrupt` is set and the exact run is non-terminal, call `Interrupt` with its run ID. A lost reply is fine; only the projection counts.
6. **Poll** `Lookup` within the bound. If the exact run is still non-terminal at the bound and `interrupt` is set, call `ForceStop` once with its run ID, ignore the outcome (and `superseded`), and `Lookup` once more.
7. **Affirmative (C-005)** → `process: absent`, `dispatch: completed` if the run's status is `completed`, else `abandoned`. Anything else → `unknown`/`Unknown`.

With `interrupt == false` (closeout), steps 4–6 make no T3 write: one bounded `Lookup` only.

### T013 — Wiring: `observeLaunch`, `sendStop`, `reconcileSeat` (R1-9)

- Change `observeLaunch` to receive what the hook needs (the journal or its path and ID) in addition to the current arguments. Update its call sites. For a hosted seat with the hook installed it calls `hostedEvidence` (interrupt for `--stop`, no interrupt for `--probe`). For a non-hosted seat it is unchanged.
- `sendStop` and `reconcileSeat` stop refusing on `view.hostedClosed()` **only** when the hook is installed. Otherwise the refusal is byte-identical.
- The hosted evidence feeds the existing report path (`addSeatEvidence`, `sendSeatReport`). The dispatch value comes from the hook, not from `dispatchEvidence`, for a hosted seat.
- **Crash replay (R1-10).** The evidence is computed inside the existing `a.State == "recorded"` block, before the intent is recorded. A crash and re-run is safe: terminal status is monotonic, an interrupt of a terminal run is skipped, and force-stop runs only on a non-terminal run with its run ID. Add one test for a crash between the interrupt and the report.
- **Lost-handle release (case 2)** needs no evidence: the controller releases an unbound placeholder-proof seat on stop. When the journal exists and the thread is known, the CLI may send its best-effort interrupt first (known limit 2), subject to step 4 of T012. A home with no journal still sends the stop (R1-13).
- The operator report stays the existing `could_not_check` + `uncertain` (plan PD-2).

### T014 — Two-homes claim before `Launch` (FR-007)

- In the create hook, after the journal is read or created and **before** `Launch`, send one tagged `seat.report` with `hosted_step: "claim"` and `claim = sha256(journal.Hosted.Command)` (lowercase hex).
- `ok` → continue. `state_conflict` → stop with `state_conflict` and **zero** T3 writes. A lost reply → `outcome_unknown`, no `Launch`.
- The same home retrying reads the same journal, so it sends the same claim.

### T015 — a1 deferred items #7 and #10; resume seam

- **#7.** On the create retry path (`Launch`, then `Lookup`, then the attach hook), keep the `Lookup` projection and pass it on. Refuse `state_conflict` before dispatch when the thread already has non-terminal work whose `userMessageId` is not the journaled turn's.
- **#10.** On a replayed `ok` for a settled hosted start, settle the local hosted attempt and return the committed receipt instead of `state_conflict`. No second dispatch.
- **Resume seam.** Widen the `seat_attempt.go:134` gate so `intent.Mode == "resume"` also enters the create hook. In the hook, a resume mode calls a nil-by-default `hostedResumeHook` variable declared in `hosted_create_integration.go`; when it is nil, resume refuses `state_conflict` exactly as today. WP04 installs it.

### T016 — Tests and cap

Tagged tests in `hosted_closeout_integration_test.go`, for **both providers**, each refusal paired with its success row on the same fixture:
1. **Stop affirmed.** Running seat → interrupt → terminal → seat vacant, records pruned.
2. **Stop uncertain.** Force-stop outcomes `releasing`, `shared`, `killed` and `released` with the run left non-terminal; `superseded`; a lost interrupt reply with a non-terminal run → seat `uncertain`, deliveries retained.
3. **Newer run.** Only the exact run is interrupted; the newer run is untouched.
4. **Queued work at stop (R1-2).** No interrupt sent (zero T3 writes), seat `uncertain`.
5. **Closeout.** Affirmative release; then miss, mismatch, duplicate, empty run ID, queued, waiting and changed environment each give `could_not_check` + `uncertain`, with zero T3 writes.
6. **Journal guard.** Missing, corrupt and nil-`Hosted` journals → `unknown`, no T3 call.
7. **Lost-handle release.** Never-redeemed seat → vacant after stop, from the launching home and from a second home with no journal; a new start is admitted.
8. **Claim.** Home A creates. Home B (same reservation, same retry key, its own journal) refuses with zero T3 creates (double counts).
9. **#7 and #10.** As above.
10. **Crash between interrupt and report** (R1-10).
11. **NFR-002.** A blocked double reply returns within the bound plus 2 s.

Then measure and raise the cli cap.

## Definition of Done

- [ ] T012–T016 implemented. `go test -tags hostedintegration ./internal/cli/...` passes. `gofmt` clean.
- [ ] Full untagged `./...`, full tagged set and the slice vectorgate pass.
- [ ] Shipped build: `session stop` and the reconcile on a hosted seat refuse as before.
- [ ] cli cap raised by the measured delta within the ceiling.

## Reviewer guidance

- The only T3 writes are the interrupt and one force-stop, never over queued work, never `thread.stop`, never a re-dispatch.
- Every non-affirmative path is `unknown`, so the seat stays `uncertain` with deliveries retained.
- The claim is sent before `Launch`, and a refused claim makes zero T3 writes.

## Implementation command

```bash
spec-kitty agent action implement WP03 --agent codex --mission slice-4e2a2-hosted-closeout-01M9230X
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a2-hosted-closeout`. Execution worktrees are allocated per computed lane from `lanes.json`.
