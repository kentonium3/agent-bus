---
work_package_id: WP02
title: API hosted admission path
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-009
planning_base_branch: feat/slice-4e2b-hosted-live-flip
merge_target_branch: feat/slice-4e2b-hosted-live-flip
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2b-hosted-live-flip. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2b-hosted-live-flip unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2b-hosted-live-flip-01M94920
base_commit: 0085710b93ffcf47db2a58fa4b87e4efaf96433a
created_at: '2026-12-06T00:59:54.348484+00:00'
subtasks:
- T007
- T008
- T009
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/api/longpoll.go
- internal/api/pipeline.go
- internal/api/op/op.go
- internal/api/hosted_admission_test.go
- internal/api/hosted_admission_integration_test.go
- .github/workflows/ci.yml
role: implementer
tags: []
tracker_refs: []
---

# WP02: API hosted admission path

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
Build the real hosted reservation path (today it refuses or reaches "unimplemented" at `api/longpoll.go:104-106`). It opens only where `core.HostedLaunchAllowed(goos, provider)` allows: in the tagged build, and in shipped builds only after a flip.

## Subtasks
### T007 — The admission transaction (P2, the lead's hardest-weighted item)
- **Today:** `membership/seat_start.go:103-108` sets `c.HostedStartSeat` and returns. `api/pipeline.go:121-127` returns before `retry.reserve`. `longpoll.go:34,73,104` has no success continuation.
- **Design:**
  1. After the suite, target, OS and provider checks, and **under the feature lock**, run a **second write transaction**.
  2. That transaction re-runs the full invoke/`startSeat` path with an **admitted** flag, so hold, slot limit, continuity, seat and provider are rechecked against current state.
  3. In the **same transaction**, it re-runs `findRetry` and `retry.reserve` (`pipeline.go:355,364,380-384`), so the outcome is stored atomically with the reservation.
  4. Read the provider from the **stored seat**.
- Keep pre-admission replay at `pipeline.go:355`. Use the hosted placeholder digest from WP01's P3 rule.
- Plumb `HostedStartSeat` and the admitted flag through `api/op/op.go:37` minimally.
### T008 — Tests (`TestHostedStartAdmission`, `api/hosted_admission_test.go:166`)
- **Tagged, open:** a real reservation is created, and the reply has the `seat.start` shape. Shipped (closed): refused with zero writes. Same fixture.
- **Same-key retry after success:** the identical reply is replayed, with **exactly one** reservation. Risk: a lost reply strands the seat. **Correction (2026-12-06, WP02 review X1; lead ruling 02:07Z):** a same-key retry of a still-PENDING hosted start must answer `busy` with `own_reservation: true` and the same `launch.launch_id` (frozen contract: `docs/design/state-machines.md:197`, `data-model.md:484`), never `ok` + `Replayed`. Only a SETTLED start replays its stored reply. Exactly one reservation either way.
- **Hold set between the snapshot and the write:** refuses with `operator_stopped`. Risk: reserving against a stale snapshot.
- **FR-009:** the Windows half is owned by WP01's policy table. Here, assert the api consults the policy with the real goos and provider.
### T009 — CI (P4)
- Add `./internal/api` to the tagged hosted-integration test step (`.github/workflows/ci.yml:368`).

## Definition of Done
- [ ] T007–T009; suites and vectorgates green; api cap by measured delta (ceiling 2,140).
- [ ] Shipped admission still closed.

## Reviewer guidance
- The success path is one atomic transaction: reservation + stored outcome + full recheck. Replay is correct after a lost reply.


## Implementation command

```bash
spec-kitty agent action implement WP02 --agent codex --mission slice-4e2b-hosted-live-flip-01M94920
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2b-hosted-live-flip`. Execution worktrees are allocated per computed lane from `lanes.json`.
