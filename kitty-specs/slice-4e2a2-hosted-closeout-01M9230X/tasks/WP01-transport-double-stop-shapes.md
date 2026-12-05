---
work_package_id: WP01
title: 'Transport and double: exact-run stop shapes'
dependencies: []
requirement_refs:
- FR-005
- FR-011
- FR-012
- FR-016
- C-004
- C-007
planning_base_branch: feat/slice-4e2a2-hosted-closeout
merge_target_branch: feat/slice-4e2a2-hosted-closeout
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a2-hosted-closeout. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a2-hosted-closeout unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a2-hosted-closeout-01M9230X
base_commit: 138f939ddb17d2e666cf527c24b7f42b6eb443e8
created_at: '2026-12-05T16:31:50.450418+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/hostedtransport/
create_intent:
- internal/hostedtransport/stop.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/hostedtransport/create.go
- internal/hostedtransport/dispatch.go
- internal/hostedtransport/stop.go
- internal/hostedtransport/hostedtransport_test.go
- internal/hostedtransport/t3double/double.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP01: Transport and double: exact-run stop shapes

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [plan](../plan.md): "FR-005 stop, and FR-011 double (stop half)", round-1 amendment **R1-2**, and "Known limits" 4.
- [research](../research.md): **R5**, the T3 stop shapes at the pin `59651c17`. Copy every field name from there.
- [spec](../spec.md): FR-005, FR-011, C-004, C-007.
- Existing code to extend:
  - `Projection`, `Run`, `Run.Terminal()`, `Projection.RunFor()` and `Environment.Lookup()` (`internal/hostedtransport/create.go:131-193`);
  - `Environment.Dispatch()` (`internal/hostedtransport/dispatch.go`), which is the pattern for a `dispatchCommand` write that returns only `{sequence}`;
  - the double's `dispatch`, `projection()`, `SetRunState()` and `fault(stage)` hook (`internal/hostedtransport/t3double/double.go`).

## Standing rules (binding for this WP)

- **Build tag.** Every new or changed file in `internal/hostedtransport/` keeps `//go:build hostedintegration && (linux || darwin)`. The shipped binary compiles none of it.
- **Offline only.** No live T3 or provider call anywhere (NFR-003).
- **Pinned shapes.** T3 v0.1.11 at `59651c17` (C-004). Do not invent fields.
- **No fault framework.** The double's existing `fault(stage)` hook selects outcomes (FR-011).
- **Caps.** Transport has 0 lines of headroom (635/635) and the double 0 (465/465), measured 2026-12-05 on the mission branch. Raise the `transport` and `t3double` budgets in `internal/buildgate/gates_test.go` by the **measured** delta, in the same commit as the code, with the number in the commit message. Ceilings: transport +70, t3double +140. If you would exceed a ceiling, stop and report.
- **Hygiene.** Run `gofmt`. Never print the process environment. Write issue references as `kentonium3/agent-bus#N`, never a bare `#N`.

## Objective

Give the CLI exactly what the stop and closeout evidence needs: an interrupt of one exact run, a run-fenced force-stop, a projection read that exposes held queued work, and a `RunFor` that refuses an empty run ID. Model all of it in the double.

## Subtasks

### T001 — `Interrupt` by exact run

- Add `func (e Environment) Interrupt(ctx context.Context, c Credential, threadID, runID string) (DispatchResult, error)` in a new tagged file `stop.go`.
- It sends `orchestration.dispatchCommand` with `{type: "run.interrupt", commandId: <fresh>, threadId, runId}`. **Omit `holdQueue`**: T3 holds the queue only when it is `true` (research R5), and holding it would create the paused work that resume refuses (plan PD-4).
- Generate the `commandId` fresh per call, the same way `Dispatch` does for its turn.
- The reply carries only `{sequence}`. Map errors through the existing `RPCError` / `Kind` taxonomy. A lost reply is a possible write, as for `Dispatch`.
- Never send `thread.stop`. It can pick another run (C-007).

### T002 — `ForceStop` with a run fence

- Add `func (e Environment) ForceStop(ctx context.Context, c Credential, threadID, runID string) (string, error)`.
- It calls `orchestration.forceStopThread` with `{threadId, runId}`. `runId` is always set, so T3 fences against a newer run.
- Return the `outcome` string (`killed`, `released`, `releasing` or `shared`). Reject any other outcome as a shape error.
- The tagged error with `reason: "superseded"` maps to a **typed** error (for example a new `Kind` value `superseded`) that callers can test with `errors.Is`.
- Doc comment: no outcome is evidence of teardown; only the projection counts (C-007). Force-stop is not deduplicated (known limit 4).

### T003 — Projection reads: `RunFor` guard, `NonTerminal`, `QueueHeld`

- `Run` gains `ID` if it is not already exported for callers, and `QueueHeld bool` tagged `json:"queueHeld"`. T3 carries `queueHeld` as an optional boolean on the run (research R5), so an absent field decodes as `false`.
- `Projection.RunFor(messageID)` returns `false` when the unique match has an empty `ID` (a1 post-merge deferred item #14). Keep its existing uniqueness rule: a duplicate match is `false`.
- Add `func (p Projection) NonTerminal() []Run`, returning every run whose state is not `Terminal()`, in projection order.
- Do not change `Terminal()`'s state list (`completed`, `interrupted`, `failed`, `cancelled`, `rolled_back`).

### T004 — Double: interrupt, force-stop, superseded, held queued runs

Extend `t3double/double.go`:
- **`run.interrupt`** on an exact `runId` moves that run to `interrupted` by default, or to a status chosen by `fault("interrupt")`. An unknown `runId` gives the T3 not-found error. Record the command in the request log and counts.
- **`orchestration.forceStopThread`** returns `{outcome, sharedWithThreadIds: []}`, with the outcome chosen by `fault("force_stop")` (default `killed`). A fault can leave the run non-terminal, so the CLI's "outcomes are not evidence" rule is testable. Return the tagged `superseded` error when `runId` is not the thread's latest run.
- **Queued runs.** A test helper seeds a run in state `queued`, with or without `queueHeld: true`, after the current run. `projection()` emits `queueHeld` only when it is true.
- Keep the existing dispatch, `commandId` dedup and projection behaviour byte-for-byte.

### T005 — Tests and caps

Tagged tests in `hostedtransport_test.go`, each paired with its success row on the same fixture:
1. `Interrupt` sends exactly `run.interrupt` with `threadId`, `runId` and a fresh `commandId`, and no `holdQueue` key (assert on the raw request).
2. `ForceStop` returns each of the four outcomes, and a stale `runId` returns the typed `superseded` error.
3. `RunFor`: unique match with an ID is found; empty ID refuses; duplicate refuses; a miss refuses.
4. `NonTerminal` lists a running run and a queued run, and omits terminal ones. `QueueHeld` decodes `true`, and decodes `false` when the field is absent.
5. A lost interrupt reply is reported as a possible write, not a refusal.

Then measure and raise the transport and t3double caps (see Standing rules).

## Definition of Done

- [ ] T001–T005 implemented. `go test -tags hostedintegration ./internal/hostedtransport/...` passes; `gofmt` clean.
- [ ] The full untagged `go test ./...`, the full tagged set and the slice vectorgate pass.
- [ ] No `holdQueue` and no `thread.stop` anywhere in the transport.
- [ ] Caps raised by measured deltas within the ceilings, numbers in the commit message.

## Reviewer guidance

- Field names match research R5 exactly.
- `superseded` and every force-stop outcome are values, never evidence.
- The double's existing behaviour is unchanged (a1's tests pass unmodified).

## Implementation command

```bash
spec-kitty agent action implement WP01 --agent codex --mission slice-4e2a2-hosted-closeout-01M9230X
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a2-hosted-closeout`. Execution worktrees are allocated per computed lane from `lanes.json`.
