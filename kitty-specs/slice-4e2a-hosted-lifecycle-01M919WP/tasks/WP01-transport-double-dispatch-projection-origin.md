---
work_package_id: WP01
title: 'Transport and double: turn dispatch, run projection, origin binding'
dependencies: []
requirement_refs:
- FR-008
- FR-011
- FR-012
- NFR-002
- NFR-003
- C-001
- C-004
planning_base_branch: feat/slice-4e2a-hosted-lifecycle
merge_target_branch: feat/slice-4e2a-hosted-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a-hosted-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a-hosted-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a-hosted-lifecycle-01M919WP
base_commit: 53126d57eb2fa085b9b2cc51e5a93ccbd6a48b0a
created_at: '2026-12-05T01:57:13.380940+00:00'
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
- internal/hostedtransport/dispatch.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/hostedtransport/rpc.go
- internal/hostedtransport/create.go
- internal/hostedtransport/discovery.go
- internal/hostedtransport/exchange.go
- internal/hostedtransport/dispatch.go
- internal/hostedtransport/hostedtransport_test.go
- internal/hostedtransport/t3double/double.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP01: Transport and double: turn dispatch, run projection, origin binding

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [plan](../plan.md): the Design section, the round-1 revision (R1-d origin, R1-e dedup), the round-2 revision, and the R2-D cap ruling.
- [research](../research.md): R5 (`commandId` dedup and its qualification).
- [data-model](../data-model.md): "Run" and "Hosted target".
- T3 v0.1.11 shapes: the attach audit (`t3-audit-attach.md` §1 and §10, kept outside the repository; the driver supplies excerpts on request). Never fetch T3 or contact anything live (NFR-003).

## Standing rules (binding for this WP)

- **Files.** Stay within the owned files. All new code is in the tagged transport package (`hostedintegration && (linux || darwin)`, the same build constraint as the existing files). The shipped build graph must not change (C-001).
- **Secrets.** Bearers never appear in errors, logs or test output. Reuse the `Credential` redaction.
- **Hygiene.** Run `gofmt -l` on the owned files before finishing. Never print the process environment. Reference issues as `kentonium3/agent-bus#N`, never a bare `#N`. No hosts, IPs or personal paths in code or tests.
- **Caps.** Transport has 2 lines of headroom and the double 9 (re-measured 2026-12-05 on feat 6f19f45b, current main). Raise the `transport` and `t3double` budgets in `internal/buildgate/gates_test.go` by the **measured** delta, in the same commit as the code, with the number in the commit message. Ceilings: transport +90, t3double +100. If you would exceed a ceiling, stop and report.
- **Lean rule.** No fault framework in the double. Reuse its existing fault-stage callback (`t3double.New(fault func(stage string) Action)`). No speculative generality.

## Objective

Give the transport two new capabilities against an existing thread: sending one turn, and reading runs with their initiating message. Bind the origin so that a second listener with the same environment ID never receives a credential. Model both capabilities in the double at the v0.1.11 shapes.

## Subtasks

### T001 — `message.dispatch` through `orchestration.dispatchCommand`

- Add `func (e Environment) Dispatch(ctx context.Context, c Credential, in DispatchInput) (DispatchResult, error)` in `dispatch.go`.
- `DispatchInput` carries `ThreadID`, `CommandID`, `MessageID` and `Text`. It encodes the v0.1.11 command `{"type":"message.dispatch","commandId","threadId","messageId","text","attachments":[],"dispatchMode":{"type":"start_immediately"},"createdBy":"user","creationSource":"web"}`. Never set `freshContext`, and never send `modelSelection`. **Corrected 2026-12-05 (lead ruling 02:01Z; see plan.md "WP01 dispatch payload correction"):** at the pin, `dispatchMode` is a tagged union of objects, and `createdBy` and `creationSource` are required. The double must require exactly these members and refuse a payload without them, or with the old string form.
- Route it through the existing `rpc` path, so `Verify`, the credential check and the bounded limits apply. Give it **possible-write semantics**, as `launchThread` has today: a lost reply after the payload was sent maps to the possible-write `RPCError`, and the caller treats it as an unknown outcome. Generalise the `launch := method == launchMethod` test in `rpc.go` to "this method is a possible write" without widening any other method.
- **Reply.** Decode only `{sequence}`. Anything else is `ResponseInvalid`. `DispatchResult` exposes the sequence and nothing more.
- **Bound.** Use the existing write limit (`rpcLimits[true]`). Add no new timer.

### T002 — Typed run projection

- `Projection.Runs` is `[]struct{}` today (`create.go:123-126`). Replace it with a typed run carrying `ID`, `UserMessageID` and `State`, using the v0.1.11 field names `id`, `userMessageId` and the run state field.
- Add `func (r Run) Terminal() bool`. Its terminal states come from the pinned contract enum (`packages/contracts/src/orchestrationV2.ts` at `59651c17`). Name the source line in a one-line comment.
- Keep `matches` (thread ID plus non-nil `Messages` and `Runs`), and keep the create path's existing checks exactly as they are. 4d's `hc-launch-*` behaviour must not move.
- Add `func (p Projection) RunFor(messageID string) (Run, bool)`. It returns `false` unless exactly one run carries that `userMessageId`, so a duplicate counts as a miss. a2 builds closeout on this, and a1 uses it in tests only.

### T003 — Origin retained before credential-bearing traffic

- Keep a binding from (suite, environment ID) to the first trusted origin, scoped to **one suite's hook installation**. It is a small value that `InstallHostedCreate`, in WP03, creates once and passes to every discovery it makes. Do **not** use a process global: the double's environment ID is a fixed constant (`t3double.EnvironmentID()`), so a global map would bind unrelated test fixtures to each other. WP01 provides the binding type and the checks, and WP03 threads it through the hook.
- `Exchange`, `rpc` and every later discovery in the process must match that binding **before** any credential-bearing HTTP request or WebSocket dial (`exchange.go:48`, `rpc.go:60-70`). Never check inside the payload `prepare` callback.
- A mismatch returns the transport's existing environment-mismatch `Kind`. Add no new refusal code.
- The binding does not survive a process restart. That is the documented known limit (OD-5) and needs no code.
- `Environment` already has the `origin` field (`discovery.go:24`). Keep the binding lookup small: one map and a mutex, or `sync.Map`.

### T004 — Double: dispatch, dedup, run projection

- In `t3double/double.go`, extend `dispatch` to accept `orchestration.dispatchCommand` with `message.dispatch`:
  - **Dedup by `commandId`.** The same `commandId` returns the same `{sequence}` and creates no second run. This models the persisted receipt (`research.md` R5).
  - **New run.** A new `commandId` creates one run with `userMessageId = messageId`, in a non-terminal state.
  - **Reply.** It is only `{sequence}`.
  - **Log the turn text** to the double's capture, so WP04's scan can see exactly what the bus sent into a turn. It stays out of the symbolic request log.
- Extend `lookup`'s projection to return runs with `id`, `userMessageId` and state. Give tests one small setter to mark a run terminal. Nothing else is needed.
- Route a blocked reply through the existing fault-stage callback, with a new stage name for dispatch, so tests can block the reply.
- Stay within the t3double ceiling (+100).

### T005 — Tests and caps

In `hostedtransport_test.go`, each row is paired with its success row on the same fixture:

1. **Dispatch.** The encoded payload has exactly the T001 members and no `freshContext`. A `{sequence}` reply decodes. An extra member in the reply is `ResponseInvalid`.
2. **Lost reply after send.** The fault stage drops the reply after the payload is written. The result is the possible-write error, not a definite failure.
3. **Dedup.** Dispatching twice with the same `commandId` gives one run and the same sequence.
4. **Run projection.** One run decodes with its `userMessageId` and state. `RunFor` succeeds for a unique match, and misses for no match or a duplicate. `Terminal()` matches the enum.
5. **Origin.**
   - Setup: two listeners advertise the same environment ID at different origins, and one binding value first binds to listener A.
   - Exchange and dispatch against listener B are refused.
   - Listener B receives **zero** credential bytes: assert on its request log, with no `Authorization` header and no form body.
   - Listener A still succeeds.
6. **Bound (NFR-002).** With the reply blocked, `Dispatch` returns within the write limit plus 2 s.

Raise the transport and t3double budgets by the measured deltas. Run `go test ./internal/buildgate/...` and record the measured numbers in the commit message.

## Definition of Done

- [ ] T001–T005 implemented. `go test -tags hostedintegration ./internal/hostedtransport/...` and `go test ./internal/buildgate/...` pass. `gofmt -l` is clean.
- [ ] No change to the shipped build graph. `TestHostedIntegrationIsolation` passes.
- [ ] 4d create and lookup behaviour is unchanged, and the existing transport tests pass unmodified.
- [ ] Cap raises equal the measured deltas, are within the ceilings, and are stated in the commit message.

## Reviewer guidance

- **Origin.** Confirm the check happens before the first credential byte, by reading `rpc` and `Exchange` call order. Confirm listener B's log assertion is real.
- **Possible-write.** Confirm the generalisation covers exactly `launchThread` and `message.dispatch`.
- **Lean.** Check the double for speculative generality.

## Implementation command

```bash
spec-kitty agent action implement WP01 --agent codex --mission slice-4e2a-hosted-lifecycle-01M919WP
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a-hosted-lifecycle`. Execution worktrees are allocated per computed lane from `lanes.json`.
