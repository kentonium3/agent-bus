---
work_package_id: WP02
title: 'Membership: attach handle, redemption, tagged gate'
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-010
- NFR-001
- C-001
- C-005
planning_base_branch: feat/slice-4e2a-hosted-lifecycle
merge_target_branch: feat/slice-4e2a-hosted-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a-hosted-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a-hosted-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a-hosted-lifecycle-01M919WP
base_commit: 8fa34ea2b29d1ed1b346f98e642d7cdd387ff58e
created_at: '2026-12-05T01:57:22.262957+00:00'
subtasks:
- T006
- T007
- T008
- T009
- T010
- T011
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent:
- internal/membership/hosted_attach_integration.go
- internal/membership/hosted_attach_integration_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/membership/hosted_attach_integration.go
- internal/membership/hosted_attach_integration_test.go
- internal/membership/join.go
- internal/membership/seat_join.go
- internal/membership/seats.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Membership: attach handle, redemption, tagged gate

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [plan](../plan.md):
  - "Design revision after the post-plan review, round 2", especially **R2-A** (handle) and **R2-C** (gate by build tag);
  - the "Confirmation-pass items" (FR-002 vectors, no proof in any durable result, the release test);
  - "R2-D ruling" (membership stays inside its cap).
- [spec](../spec.md): the FR-002 clarification at the end.
- [data-model](../data-model.md): "Attach handle".
- Existing seams to reuse:
  - `joinLaunch` and `unboundLaunch` (`seat_join.go:74-150`);
  - `rotateSeatReadiness`, `confirmLaunchChannel` and `projectLaunchChallenge` (`seat_join.go:210-300`);
  - the `session.join` op and its `Project` hook (`join.go:70-75`);
  - `hostedLaunchClosed` (`seats.go:297`);
  - the deadline sweep `applySeatDeadline` (`seat_evidence.go:141-153`);
  - `hostedPlaceholderDigest` (`seat_start.go:19`).

## Standing rules (binding for this WP)

- **Build-tag gate (R2-C).** Everything that mints or redeems a handle, or relaxes `hostedLaunchClosed()`, lives in `hosted_attach_integration.go` under `//go:build hostedintegration && (linux || darwin)`.
  - Untagged files get at most a **nil-by-default hook variable** that the tagged file installs in `init`, following the pattern of the existing tagged hooks.
  - The shipped binary has no code path that stored data could open.
- **Membership stays inside its current cap** (141 lines of headroom (re-measured 2026-12-05 on feat 6f19f45b, current main), `internal/buildgate/gates_test.go`). The counter includes tagged files. Do **not** raise the membership cap. If it cannot fit, stop and report.
- **Secrets.** The raw launch proof and the handle never enter a stored result, a log, an error or a test failure message. Only digests are stored. Use only synthetic secrets in tests.
- **No new operation name and no catalogue row** without the lead's OK. Redemption is an additive, tagged form of `session.join`. Minting is an additive, tagged form of an existing launcher-authenticated operation (see T006). If neither fits, stop and report.
- **Hygiene.** Run `gofmt` before finishing. Never print the process environment. Use `kentonium3/agent-bus#N`, never a bare `#N`.

## Objective

The controller mints a single-use attach handle for a reserved hosted launch, valid until the launch's join deadline. It redeems the handle in one transaction that also mints the launch proof, binds the session and delivers the proof once. The existing D66/D65 readiness then works unchanged. All of this exists only in tagged builds.

## Subtasks

### T006 — In-memory handle table (tagged)

- A `Service`-scoped table keyed by launch ID holds the handle digest (SHA-256), the expiry (the launch's join deadline) and the state (`minted`, `redeemed` or `expired`). Protect it with a mutex.
- **Not persisted** (lead ruling 21:28Z): a controller restart loses it, and that is the documented known limit.
- **Mint.** Generate the handle with `core.GenerateSecret()`. Only the reservation's launcher (`launch.Launcher == c.Principal.CredentialID`) may mint, for a hosted seat in state `starting` whose launch digest is still `hostedPlaceholderDigest`.
  - Carry it as an additive, tagged form of an existing launcher-authenticated read or write, and deliver the raw handle through a **live projection only** (the T008 pattern).
  - Choose the smallest seam, and record the choice in the WP's review notes.
  - Re-minting for the same launch replaces the previous handle. Only the newest handle is valid.

### T007 — Redemption as a tagged `session.join` form

- Add an optional `attach_handle` member to `joinBody`. It is honoured only when the tagged hook is installed. An untagged controller treats a body carrying it as `request_invalid`, exactly as it treats any unknown member today. Check what the join shape does with unknown members, and keep that behaviour.
- **One transaction.** All of these must hold, and only then do the writes happen:
  - **Principal.** The principal is `op.Base`, and `seatPrincipal` matches the seat's machine and provider.
  - **Launch.** `unboundLaunch` finds the launch by ID and conversation, and the hosted digest is still the placeholder.
  - **Handle.** The handle digest matches the newest minted one, its state is `minted`, and `c.Now` is before the expiry. Check this directly, never through the seat state, so it holds both before and after the sweep has moved the seat to `uncertain`.
  - **Anti-crosstalk.** The presented `T3CODE_THREAD_ID` equals the reservation's thread. The thread ID comes from WP03's hook through the mint call. Label it in a comment as anti-crosstalk, not authentication.

  **Then:**
  1. mark the handle `redeemed`;
  2. mint the launch proof with `core.GenerateSecret()` and store only its SHA-256 as `launch.Proof`;
  3. proceed through the existing new-mode join and bind path, so `bindSeat` → `rotateSeatReadiness` mints the D66 challenge as today.
- **A refused redemption changes nothing.** The handle stays usable until it expires (lead ruling 21:29Z).
- **Refusal code** for every mismatch: `state_conflict`, as `joinLaunch` uses today. Add no new code.

### T008 — No proof in any durable result

- The join result that gets stored for a keyed write (`internal/api/pipeline.go:380-384`, `retry.go:110,126-128`) must **not** contain the proof.
- Deliver the proof through the op's `Project` hook on the live reply only, in the same way `projectLaunchChallenge` adds `data.readiness_challenge`. The plaintext is held only in memory between the transaction and the projection, keyed by launch ID, and dropped after first projection.
- A **replay** of the same keyed redemption returns the redacted stored result with no proof. The CLI then fails visibly, and the operator re-launches.
- Extend `projectLaunchChallenge` (or a sibling hook) without changing its behaviour for terminal seats.

### T009 — Tagged relaxation of `hostedLaunchClosed()`

- `hostedLaunchClosed()` gains one injectable predicate, nil by default, that the tagged file installs. It reports a hosted launch as open **only** if this controller process redeemed its handle.
- The shipped binary keeps `r.Backend == "hosted" && !core.HostedLaunchAllowed()` exactly.
- After redemption, `confirmLaunchChannel` and the readiness paths run the existing code unchanged for that launch.

### T010 — Tests (tagged unless noted)

Use the existing membership test harness. Each row is paired with its success row on the same fixture:

1. **Fresh.** Mint, then redeem → session bound. The live reply carries the proof once, and the D66 challenge is minted. Channel confirmation with the proof plus the session gives the readiness challenge. A D65 report is applied.
2. **Refused keeps the handle.** Redeeming with the wrong machine or provider principal, or the wrong thread, is refused. A redemption with the right principal and thread afterwards **succeeds**.
3. **Duplicate after success.** Refused, and the binding is unchanged.
4. **Expired.** Refused when exactly at expiry, both before and after `applySeatDeadline` has run.
5. **Re-mint.** The old handle is refused, and the new one succeeds.
6. **Stored result.** After a keyed redemption, the stored retry result contains neither the proof, the handle nor their digests. Inspect the stored bytes. A replay returns the redacted result.
7. **Untagged** (a test file without the tag, or a build-constraint split): a join body with `attach_handle` is refused, and a hosted seat stays closed.

D66 renewal from a bound session gets a new row **only if** no existing D66 test already covers it. Check `seat_join` tests first and name the covering test in the review notes.

### T011 — Restart recovery: pin the current refusal (lead ruling 2026-12-05 02:01Z, option a)

- Measured 2026-12-05: `seat.pause` with `release: true` only clears the hold (`internal/membership/seats.go`, `Hold = !Release`). It keeps the unbound hosted reservation, so a new `seat.start` is refused.
- One test pins today's behaviour on an unbound hosted seat with an unredeemed or lost handle: release returns `ok`, then a new `seat.start` is refused with `busy` while the seat is `starting` (before the deadline), and with `could_not_check` once `applySeatDeadline` has made it `uncertain`.
- Add **no** release path in a1. Releasing an unbound hosted reservation is closeout work and belongs to a2. a1 stays tagged-only with launch closed, so no shipped user can reach this state.

## Definition of Done

- [ ] T006–T011 implemented. `go test ./internal/membership/...` and `go test -tags hostedintegration ./internal/membership/...` pass. `gofmt` is clean.
- [ ] Membership is inside its current cap (`go test ./internal/buildgate/...`), with no cap edit.
- [ ] The shipped build is unchanged in behaviour. The terminal join, channel confirmation and readiness tests pass unmodified.
- [ ] No proof or handle appears in any stored result, log or failure text.

## Reviewer guidance

- **Atomicity.** Every check, then the consume, proof mint, digest store and bind, happen in one transaction. A refusal leaves the handle untouched.
- **Shipped path.** No shipped code path can open a hosted launch from stored data. The hook vars are nil without the tag.
- **Durable results.** Inspect the stored retry result bytes in test 6.

## Implementation command

```bash
spec-kitty agent action implement WP02 --agent codex --mission slice-4e2a-hosted-lifecycle-01M919WP
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a-hosted-lifecycle`. Execution worktrees are allocated per computed lane from `lanes.json`.
