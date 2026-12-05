---
work_package_id: WP01
title: Core policy and hosted guarantees keyed on the backend
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-009
- C-003
planning_base_branch: feat/slice-4e2b-hosted-live-flip
merge_target_branch: feat/slice-4e2b-hosted-live-flip
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2b-hosted-live-flip. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2b-hosted-live-flip unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2b-hosted-live-flip-01M94920
base_commit: 04e38ec4a55c86046b91b6b250884af1fdc28e66
created_at: '2026-12-05T23:58:37.780696+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/core/hosted_launch_tagged.go
- internal/core/hosted_launch_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/core/hosted_launch.go
- internal/core/hosted_launch_tagged.go
- internal/core/hosted_launch_test.go
- internal/membership/seat_evidence.go
- internal/membership/seat_join.go
- internal/membership/seats.go
- internal/membership/seat_start.go
- internal/membership/hosted_closeout_integration.go
- internal/membership/hosted_closeout_integration_test.go
- internal/membership/hosted_attach_integration.go
- internal/membership/hosted_attach_integration_test.go
- internal/membership/hosted_launch_test.go
- internal/cli/seat.go
- internal/cli/seat_evidence.go
- internal/cli/seat_start_test.go
- docs/design/slice-1-contracts/schemas/common.schema.json
- docs/design/slice-1-contracts/freeze.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP01: Core policy and hosted guarantees keyed on the backend

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Read first
- [plan](../plan.md): the Decisions table, the lead's PD rulings (23:47Z), the **post-plan review amendments (round 1)** with the P5 ruling, the test-budget table and the sizing table. Amendments win where they differ from earlier text.
- [research](../research.md): the grounding with file:line anchors at `81da9c7`.
- [spec](../spec.md) and [data-model](../data-model.md).

## Standing rules (binding)
- Run no Spec Kitty command yourself. The driver commits, moves the task and pushes.
- Offline only; no live T3 or provider call (the live run is a separate, gated step).
- Shipped (untagged) admission stays **closed** in every WP before WP06. Tests and the live harness exercise the open path through the `hostedintegration` tag.
- Caps: raise a budget in `internal/buildgate/gates_test.go` only by the **measured** delta, in the same commit, with the number in the budget comment. This is an out-of-map edit of WP01's file, rationale: the cap rule. Do not compress code to fit.
- Every test names the risk it guards: one owning test per behaviour, reusing the a2 lifecycle fixture and the 4e.1 harness.
- Secrets: synthetic only. No proof, handle, bearer or pairing code in output, logs, errors or stored results.
- Hygiene: `gofmt`, `go run ./cmd/hygiene`. Refer to findings as `R<n>-<k>`, P-numbers or IDs, never a bare `#N`; issues as `kentonium3/agent-bus#N`.
- Verification: the full untagged `./...`, the full tagged `./...`, the slice vectorgates.

## Objective
The admission policy becomes per provider and per OS, and every hosted guarantee that 4e.2a keyed on closed admission is re-keyed on `backend == hosted`. This is proven red-to-green on an open-admission (tagged) build in this one WP (P1).

## Subtasks
### T001 — Core policy (P1, P4, PD-1)
- `internal/core/hosted_launch.go`: `func HostedLaunchAllowed(goos, provider string) bool`. It is a switch, so `windows` and any unknown provider return **false** in every build. For linux and darwin it returns the per-provider value.
- The per-provider values come from three files:
  - **shipped** (`//go:build !hostedintegration`): `hosted_launch_claude.go` (`claudeCodeOpen = false`) and `hosted_launch_codex.go` (`codexOpen = false`). **Create both files** as an out-of-map edit, rationale: WP06 and WP07 own them, and each flip changes one constant.
  - **tagged** (`hosted_launch_tagged.go`, `//go:build hostedintegration`): open for both.
- Keep a zero-argument shim only if callers outside this WP's ownership need it until WP02; otherwise update the call sites.
- `internal/api/longpoll.go:104` is WP02's file: change only its call expression, as an out-of-map edit, rationale: signature change.
- **Table test** (`hosted_launch_test.go`, linux): every goos × provider row in both build variants, including windows false and unknown false. This is FR-009's owning test.
### T002 — FR-002 re-key (SECURITY MUST-COVER)
- `membership/seat_evidence.go:52`: the hosted evidence gate applies whenever `Backend == "hosted"`, not only when admission is closed. Its two cases (`hosted_closeout_integration.go:12-20`) are unchanged: case 1 is launcher-only for a redeemed seat; case 2 is any operator stop on an unbound placeholder reservation.
- `seat_join.go:153`: a hosted launch join **requires** an attach handle in every build.
- `seats.go:304` `hostedLaunchClosed()`: keep the **unredeemed** distinction used at `seat_join.go:198,213,262` and `seat_evidence.go:233,265`, so that redeemed seats bind and become ready once admission is open.
### T003 — P3: placeholder digest required (SECURITY MUST-COVER)
- `membership/seat_start.go:45-47, :124`: a hosted start whose `launch_proof_sha256` is not the placeholder **refuses** (`request_invalid` or `state_conflict`, matching the existing digest-check style). Never store a caller-chosen digest for a hosted seat.
### T004 — FR-003 predecessor writer and D78
- `seat_start.go:71` discards the joined intent that `resumeSeat` returns. On a hosted resume, persist its `LaunchID` as `PredecessorLaunchID` before the reservation is saved (`:123-128`).
- Remove the test-only predecessor helper's role (a2 J5 moved it into a test file); tests use the real writer.
- **D78** (the next free label; confirm at commit): widen the public `reservation_view` in slice-1 `schemas/common.schema.json` (about :1099) with the optional `predecessor_launch_id`. Add the freeze row, regenerate pins through the gate's update path.
### T005 — P6 CLI checks
- `cli/seat.go:63` `hostedClosed()` and `cli/seat_evidence.go:163,198,231`: re-key on `Backend == "hosted"`, so that after the flip `consentCommand` never returns a terminal `AttachCommand` for a hosted seat. Update `cli/seat_start_test.go:905`.
### T006 — Tests (must-covers on an open, tagged build, same fixture)
- FR-002(a): extend `TestHostedStopAndCloseoutReleaseFromDurableEvidence`. Foreign-credential evidence on a redeemed hosted seat is **refused**, then identical launcher evidence **releases**.
- FR-002(b): `TestHostedStopOrdersReleaseAgainstAttachRedemption` (case 2) still passes.
- FR-002(c) + P3: in `TestHostedAttachRedemption`:
  - a hosted start with a non-placeholder digest refuses;
  - a placeholder start reserves;
  - a join **without a handle** but with otherwise valid proof refuses;
  - the handled join succeeds.
  Guard against a false pass from an earlier digest mismatch: assert the refusal reason.
- FR-003: `TestHostedResumeHandleArmAndAbandonGate` uses the real writer, and status shows the predecessor before dispatch.
- Show each must-cover failing on the pre-change code, and record the red output in your report.

## Definition of Done
- [ ] T001–T006; full untagged and tagged suites and vectorgates green; caps by measured delta (membership ceiling 5,140).
- [ ] Shipped admission is still closed (the policy table proves it).

## Reviewer guidance (security)
- No path lets a non-launcher release a redeemed hosted seat, or a handleless join bind, once admission is open.
- A hosted start can never store a caller-chosen digest.


## Implementation command

```bash
spec-kitty agent action implement WP01 --agent codex --mission slice-4e2b-hosted-live-flip-01M94920
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2b-hosted-live-flip`. Execution worktrees are allocated per computed lane from `lanes.json`.
