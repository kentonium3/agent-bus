# Implementation Plan: Slice 4e.2a1 hosted attach, readiness and resume (offline, launch closed)

**Branch**: `kitty/mission-slice-4e2a-hosted-lifecycle-01M919WP` → `main` | **Date**: 2026-12-04 | **Spec**: `kitty-specs/slice-4e2a-hosted-lifecycle-01M919WP/spec.md`
**Input**: Mission specification from `kitty-specs/slice-4e2a-hosted-lifecycle-01M919WP/spec.md`, as narrowed by its scope amendment dated 2026-12-04 21:16Z (the split under C-008).

Driver: Claude Opus 5.5 (office4). Research and sizing: Codex gpt-6.2-astra, read-only (`research.md`). Lead rulings 2026-12-04 21:16Z are folded in.

## Summary

This mission is **a1**, the start side of the hosted seat lifecycle, behind the tagged test hook. It covers:
- attach of the reservation's one T3 thread to a seat and one new launch;
- launch-bound, single-use readiness;
- resume under a new launch on the same thread;
- the in-process origin binding;
- the bus-commands-only pre-allow (parked for Kent);
- the turn identity recorded before every dispatch.

Hosted launch stays closed in shipped builds (C-001). Every proof runs offline against the T3 double, extended with the v0.1.11 turn and run-projection shapes, for both providers.

**a2** is its own mission, specified after this plan's review. It covers stop, lost-reply recovery and release, the two-homes guard, the interrupt and force-stop shapes in the double, and the 4e.1 harness hardening.

## Decisions

| # | Decision | Status |
|---|---|---|
| OD-1 | Attach design D1 or D2 (C-005) | Lead, at the post-plan review. The plan assumes **D1**, and the lead leans D1 (`research.md` R2). |
| OD-2 | Pre-allow carrier (C-007 stop fired) | **Parked with Kent.** The lead recommends A for Claude and C for Codex. IC-06 waits. |
| OD-3 | Freeze rows | Ruled (lead 21:16Z). Use the next free rows at the a1 freeze commit, expected D76, and confirm at commit time. C-002 is amended by a dated note. a1 needs one row, for the journal field. The two-homes row moves to a2. |
| OD-4 | Split | Ruled (lead 21:16Z): yes. This mission is a1, and a2 is its own mission. |
| OD-5 | Origin across reopen | Ruled (lead 21:16Z): in-process binding only. Cross-reopen binding is a documented known limit, deferred with kentonium3/agent-bus#119 peer identity under C-003. No new row and no pairing-schema change. |
| OD-6 | Closeout evidence (FR-006) | Ruled (lead 21:16Z): approved as proposed (`research.md` R5). a1 records the turn identity; a2 implements recovery. |

## Technical Context

**Language/Version**: Go 1.27.4 (local toolchain, `GOTOOLCHAIN=local GOPROXY=off GOWORK=off`)
**Primary Dependencies**: standard library and `coder/websocket` (already a transport dependency). No new dependencies, so no supply-chain controls are triggered.
**Storage**: the owner-only per-reservation launch-dispatch journal (D63/D74), extended additively with the turn identity
**Testing**: focused Go tests in the owning package, plus the tagged `hostedintegration` suite in `cmd/agent-bus` and `internal/contracttest/run` against `internal/hostedtransport/t3double`
**Target Platform**: linux and darwin. Windows keeps refusing, unchanged.
**Project Type**: single Go module (`github.com/kentonium3/agent-bus`)
**Performance Goals**: none new. Every wait is bounded by the operation's existing deadline (NFR-002).
**Constraints**:
- Offline only (NFR-003).
- Launch stays closed (C-001).
- Freeze rows are add-only (C-002).
- T3 is pinned at `59651c17` (C-004).
- The size gates have no headroom (transport 538/538, double 356/360). Caps rise by measured amounts in the commit that needs them.

**Scale/Scope**: a1 under D1 is 410–533 product and 525–700 test/support Go lines, inside both C-008 thresholds (`research.md` R3).

## Charter Check

- **P1 Deterministic core:** pass. The bus decides attach, readiness and resume. The agent's only step is running the bus readiness command.
- **P2 Contracts first:** pass. Each behaviour has a vector or a focused test, and the journal field gets a superseding freeze row (OD-3).
- **P3 One writer:** pass. Membership owns readiness, the CLI owns the journal, and the transport owns T3 I/O.
- **P4 Explicit state machines:** pass. A launch is current or superseded, and a challenge is minted, consumed or expired. Resume refuses while any earlier run is not affirmatively terminal.
- **P5 Idempotent:** pass. Each turn carries a journaled `commandId`, and T3 deduplicates by it durably (R5).
- **Review rule:** pass. Codex gpt-6.2-sol implements. Claude Sonnet does the WP reviews and the final judgment, so the reviewer is a different vendor and model.
- **Lean rule:** pass. The plan is sized for a1 only.
- **Public-repo hygiene:** pass. No secrets, hosts or tailnet values. Notes outside the repository are named only.

## Design

### Attach and readiness (D1)

```mermaid
sequenceDiagram
  participant CLI as bus CLI (tagged hook)
  participant M as membership
  participant J as journal
  participant T as hostedtransport
  participant T3 as T3 (double)
  participant A as seat agent
  CLI->>M: new launch binding + challenge (single use, TTL)
  CLI->>J: record commandId + messageId (before dispatch)
  CLI->>T: message.dispatch(thread, commandId, messageId, challenge text)
  T->>T3: orchestration.dispatchCommand
  T3-->>A: turn
  A->>CLI: seat readiness command (challenge, T3CODE_THREAD_ID)
  CLI->>M: check thread, launch, TTL, unused → consume atomically → ready
```

### Evidence rules

- **Readiness** passes only if all of these hold:
  - the challenge was minted for this launch;
  - it is unexpired and unconsumed;
  - the presented thread is the reservation's thread;
  - the launch is current.

  Consumption is atomic, so a concurrent duplicate loses. Expired, used, copied, wrong-thread and superseded-launch answers never make the seat ready or unlock delivery.
- **Resume** reuses the thread and title and sends no `freshContext`. It creates nothing, mints a new launch and challenge, and refuses the old launch's binding and challenge. Until a2 delivers stop and closeout evidence, resume refuses whenever the exact projection does not show every earlier run terminal (the conservative fence).
- **Secrecy (FR-003, NFR-001).** A turn carries only the single-use challenge, never a bearer or any other reusable value. The canary scan covers turn payloads received by the double, journal records, output, logs, status, the request log, snapshots and evidence. Each scan has a planted positive control for the pairing code and the operator, session and pairing bearers.
- **Origin (FR-008, OD-5).** The transport keeps the discovered origin with the environment, and refuses a target with the same environment ID but a different origin within the process. A listener with the same ID but a different origin receives zero credentials and zero writes. The reopen case is the documented known limit.

## Design revision after the post-plan review, round 1 (2026-12-04)

Reviewer: Codex gpt-6.2-astra (read-only). Notes outside the repository: `s14/plan/review1.md`. This section supersedes "Attach and readiness (D1)" and "Evidence rules" above wherever they differ.

### R1-a. What the turn carries: a single-use launch proof, not the readiness challenge (findings 2 and 3)

The D1 turn carries the **launch proof** of the new launch, never the D66 readiness challenge. The existing seams already provide everything else:

1. **Mint.** After the 4d create (and on resume, after the fence), the controller-side CLI mints a fresh launch proof and records the turn identity in the journal (IC-02). It then replaces the hosted placeholder digest on the reservation (`hostedPlaceholderDigest`, `internal/membership/seat_start.go:19`) with the proof's digest, exactly once. That write must come from the reservation's launcher, while the seat is `starting` and the digest is still the placeholder. The seam is either the 4d hosted reservation write or one tagged membership operation; tasks choose the smaller.
2. **Dispatch.** `message.dispatch` carries the launch ID, the conversation and the raw launch proof. The proof is the only secret in the turn.
3. **Join.** The seat agent runs one tagged client entry point. It stores the proof in the CLI's local launch-proof state, the same place a terminal child's proof lives (`internal/cli/join.go:85-90`), then calls the existing `session.join` with `launch_id` and `launch_proof` (`joinRequest`, `internal/cli/join.go:125-140`) using the agent's own base credential. `joinLaunch` (`internal/membership/seat_join.go:92-150`) already checks the proof digest, the seat principal (machine and provider) and the unbound launch. Binding the session makes the proof **single use**: `unboundLaunch` requires `BoundSession == nil`, so a second join with the same proof is refused. The proof expires with the launch's existing join deadline (`LaunchJoinSeconds`).
4. **Readiness.** The bound session obtains the private D66 readiness challenge through the existing launch-bound channel confirmation (`confirmLaunchChannel` and `projectLaunchChallenge`, `seat_join.go:255-300`). It then reports readiness under D65. The challenge never enters a turn. Copying the proof is not enough to report readiness, because readiness also needs the session bearer, which stays in the joining CLI's local store.
5. **Lifting the hosted refusals.** `hostedLaunchClosed()` is relaxed only for a reservation whose real proof digest was set through the tagged path. Shipped builds never take that path (C-001), and the isolation gate (`internal/buildgate/gates_test.go:341-370`) stays green.
6. **Anti-crosstalk.** The tagged entry point also sends `T3CODE_THREAD_ID`, and the bus refuses if it is not the reservation's thread. This is a crosstalk check, not authentication.

IC-03 changes accordingly: readiness reuses D65 and D66 unchanged, and the new rules are proof single use (through the binding) plus expiry. IC-04 adds the tagged client entry point and the one-time digest replacement.

### R1-b. First-reader race (finding 1): an accepted D1 residual (lead ruling 2026-12-04 21:24Z)

Someone who reads the turn before the agent joins can join first with the copied proof and take the launch. On a single-user host (C-003), every party that can read the turn is the same UID, which D73 excludes. That covers T3's database, its logs and `orchestration:read` clients. D3 is not required before 4e.2b.

The lead's conditions:
1. **Visible failure and recovery.** The intended agent's join is refused with `state_conflict`, because `unboundLaunch` finds the launch already bound. The seat never becomes ready for it, so there is no silent mis-wiring. The operator recovers by re-launching the seat, which mints a new launch and proof. A proof is never re-used. The operator docs say so.
2. **Wording.** The `T3CODE_THREAD_ID` check is labelled anti-crosstalk, not authentication, everywhere it is documented.
3. **Tracking.** The residual is recorded on kentonium3/agent-bus#119, so it lifts with the peer-identity work.

**Lean.** Add one vector for the refused second join, but only if no existing vector already covers a second join on a bound launch.

### R1-c. Resume (findings 4 and 5)

- **Start state.** Resume starts only through the existing continuity path. The seat is vacant after its hosted session went `gone` inside the retirement window, with a joined intent and a matching principal (`resumeSeat`, `seat_join.go:18-60`). No state is reseeded.
- **Hook.** The tagged hook gains a `mode == "resume"` branch (today only `"new"`, `internal/cli/seat_attempt.go:134`).
- **Thread.** The thread is recovered from the predecessor launch's D74 `hosted_create` journal record, found through the seat's conversation reference. If no unique record matches, resume refuses.
- **Fence (replaces the vacuous one).** Before dispatch, the exact projection must show a **positive terminal match** for the predecessor's journaled `messageId`, and no non-terminal run on the thread. All of these refuse resume with zero dispatch:
  - an empty or bounded-out projection;
  - a missing journaled `messageId` (a pre-a1 launch);
  - a mismatch;
  - a queued or waiting run.
- **Serialization.** Competing bus resumes are already serialized by the seat's `starting` reservation in the start transaction.
- **Delivery.** Delivery opens only after readiness on the new launch. The old launch's proof and binding are refused, because the reservation now holds the new launch.

### R1-d. Origin (finding 6)

The process keeps the first trusted origin per (suite, environment ID). Every later discovery in the process must match it **before** any credential-bearing HTTP exchange or WebSocket open (`internal/hostedtransport/exchange.go:30-39`, `rpc.go:60-82`), not inside the payload callback. The vector serves the same ID from a second listener and asserts zero credential bytes received there. The reopen case is still the documented limit (OD-5).

### R1-e. Deduplication qualified (finding 7)

R5's guarantee holds **only while the receipt survives in the same T3 database**. An absent receipt takes the ordinary dispatch path, and the public reply is only `{sequence}`. So:
- The double models the public reply as `{sequence}` only.
- a1 never re-dispatches to discover state. A lost reply on the attach or resume turn leaves the attempt uncertain. Only the projection's `userMessageId` match counts as evidence.
- a2 must keep uncertainty whenever database continuity cannot be established.

`research.md` R5 gets the same qualification.

### R1-f. Pre-allow (finding 8)

IC-06 stays gated on Kent. If dedicated instances are approved, IC-06 also covers exact-instance selection before create, because the current selector returns `ProviderAmbiguous` when two instances share a driver and model (`internal/hostedtransport/create.go:65-83`).

### R1-g. Verification path (finding 9)

The quickstart is corrected:
- the vector gate runs through the provisioned CI invocation (`.github/workflows/ci.yml:348-379`);
- the expected pass count (78 today) and the ID list rise by exactly the a1 delta in the same commit;
- `TestHostedProviderSequence` runs only through the provisioned path. Its skip-with-reason stays in a2.

NFR-004's three uncached runs and NFR-002's blocked-reply deadline checks are assigned to IC-08.

### R1-h. Sizing (finding 10)

IC-01's product lines were wrongly zero. Dispatch encoding and typed run decoding are product code in `hostedtransport`. Re-estimated by owning component:

| Change | Product | Tests/support |
|---|---:|---:|
| IC-01 transport dispatch and run decoding | +40–60 | — |
| IC-04 tagged client entry point and one-time digest replacement | +40–70 | +30–50 |
| IC-03 readiness, now reusing D65/D66 | −30–40 | −20–30 |

| | Product | Tests/support |
|---|---:|---:|
| Net change | +50–90 | +10–20 |
| Revised a1 (D1) | **460–623** | **535–720** |

Both totals stay inside the C-008 thresholds. Component caps beyond transport and the double (`membership` and `cli`, `internal/buildgate/gates_test.go:36-45`) are checked against measured sizes when tasks are finalised.

## Design revision after the post-plan review, round 2 (lead rulings 2026-12-04 21:26Z)

Round 2 was Codex gpt-6.2-astra, read-only; its notes are outside the repository at `s14/plan/review2.md`. The lead approved A to D below. **This section supersedes R1-a, R1-c and the a1 sizing above wherever they differ.**

### R2-A. The turn carries a single-use, expiring handle (closes review finding 3, review finding 11, review finding 12 and review finding 1's new reason)

- **No proof in the turn.** The turn carries only an attach **handle**: random, single use, and expiring at the launch's join deadline. It never carries the launch proof. The proof is reusable: the CLI resends it for channel confirmation (`internal/membership/seat_join.go:243-247`) and derives the readiness HMAC key from it (`internal/cli/join.go:83-90`). This follows the D66 post-merge amendment pattern.
- **Mint.** The controller mints the handle for the reserved hosted launch and keeps only its digest, expiry and state, **in memory**. It adds no store field and no freeze row. A controller restart loses the handle, and attach then fails visibly: the operator re-launches.
- **Return to the worker.** The worker (the CLI hook) receives the handle over its existing authenticated launcher channel and puts it in the `message.dispatch` turn. It also records the turn identity in the journal first (IC-02).
- **Redeem in one controller transaction.** The seat agent's tagged client entry point presents the handle, the launch ID, the conversation and `T3CODE_THREAD_ID`, authenticated with the **agent's own bus base credential**. The transaction:
  1. checks the handle is unexpired and unused, which closes review finding 12 whether or not the sweep has moved the seat to `uncertain`;
  2. checks the seat principal (machine and provider) and the thread (anti-crosstalk, not authentication);
  3. consumes the handle;
  4. mints the launch proof and stores only its digest on the launch, replacing the hosted placeholder;
  5. binds the session;
  6. returns the raw proof in the reply to the redeeming CLI only. The CLI writes it to owner-only local launch state (`internal/cli/join.go:75-80`).

  A refused redemption changes nothing.
- **Readiness afterwards.** Readiness reuses the existing D66 channel confirmation and D65 report, from the bound session only. Copying the handle after redemption gets nothing, because it is consumed. The proof and the readiness challenge never enter a turn.
- **Canaries.** The turn-capture canaries cover the raw launch proof, the D66 readiness challenge, the session bearer, the operator bearer and the pairing code and bearer, each with a planted positive control.
- **R1-b residual, narrowed (lead 21:26Z).** Someone who reads the turn but has no bus base credential matching the seat's machine and provider cannot redeem the handle. That covers T3 guest share (`GuestShareService.ts:526-596` at the pin) and orchestration MCP readers of other threads. The residual narrows to a same-UID party that holds the agent's bus credential, which is exactly D73. The intended agent's failure symbol (`state_conflict`) and the recovery (re-launch, never re-use) are unchanged.
- **Docs boundary note.** T3 guest share and orchestration MCP readers can see the turn, so the turn must never carry anything beyond the handle. This goes in the operator docs and the threat-model row.

### R2-B. Resume moves to a2 (closes review finding 4 and review finding 5 by scope)

A gone hosted session leaves the seat `uncertain` and bound (`internal/membership/seat_evidence.go:101-165`). Only release clears it, and release depends on a2's stop and closeout evidence. FR-004 therefore moves to a2, through a dated amendment to `spec.md`. a2 also takes the round-2 resume findings: the predecessor launch ID for the journal lookup, two successive resumes with the retained session credential, and the intervening-T3-writer fence. IC-05 is withdrawn from a1. R1-c no longer applies to a1.

### R2-C. Gate by build tag, not by data (closes review finding 2)

- **Tagged controller only.** Minting and redeeming handles, and relaxing `hostedLaunchClosed()` for a redeemed launch, exist only in a controller built with `hostedintegration`. The shipped controller has no such code path, so stored data alone can never open it.
- **Shipped-refuses test.** A shipped binary opens the same store after a tagged bootstrap (redeemed handle, real proof digest, bound session) and must still refuse hosted join, channel confirmation and readiness. Hosted launch stays closed in shipped builds (C-001), and the isolation gate (`internal/buildgate/gates_test.go:341-370`) stays green.
- **Agent credential.** This is the agent's existing bus base credential on the host, the same one a terminal seat's agent uses. a1 provisions it in the fixture the way 4d's suite does.

### R2-D. Per-owner estimate against the component caps

Gate counting covers every non-`_test.go` file in a component, tagged files included (`internal/buildgate/gates_test.go:73-99`). Headroom is measured at this HEAD.

| Component (cap, headroom) | a1 change | Estimate | Over cap? |
|---|---|---:|---|
| transport (538, **0**) | dispatch encoding, typed run decoding, origin retention before credentials | +60–90 | **Yes, by 60–90** |
| t3double (360, **4**) | turn dispatch with `commandId` dedup, run projection with `userMessageId`, `{sequence}` reply | +75–100 | **Yes, by 71–96** |
| membership (4,925, 138) | tagged mint and redeem transaction, proof mint at redemption, tagged relaxation | +80–130 | No (8–58 left) |
| cli (6,118, **110**; includes non-test `cmd/agent-bus`) | attach hook (turn, journal field, handle fetch), tagged client entry point, journal field | +110–170 | **Possibly, by 0–60** |
| cli, if IC-06 is ruled in (option A, Claude) | rule-file writer, exact-instance selection | +70–91 more | **Yes** |
| api (2,125) | route for the tagged mint/redeem operation, if it is not in an existing route | +0–20 | Check against the measured size |

| a1 totals (D1 with handle, no resume) | Product | Tests/support |
|---|---:|---:|
| Without IC-06 | 250–410 | 365–525 |
| With IC-06 | 320–501 | 434–617 |

Tests and support cover the double, membership and tagged CLI tests, transport tests, vectors, runner and scan, the shipped-refuses test, and the refused-second-join and crosstalk vectors. Both totals are inside the C-008 thresholds. **Per the lead's condition, the cap overruns (transport, t3double, and probably cli) go to the lead with these numbers before tasks.** No tests are trimmed to fit.

### R2-D ruling: cap raises (lead 2026-12-04 21:28Z, under Kent's 12-01 measured-recalibration rule)

- **Raises are measured deltas at implementation, as in 4d.** Each raise equals the line count measured when the WP is approved, not the estimate. It lands in the same commit as the code that needs it, with the measured number in the commit message.
- **Ceilings.** Exceeding any of these goes to the lead first:

  | Component | Ceiling |
  |---|---|
  | transport | +90 |
  | t3double | +100 |
  | cli | +170. Up to +91 more only if Kent rules in dedicated instances (IC-06, option A). |
  | api | +20, only if the route is needed |
  | membership | stays inside its current cap |

- **Review check.** Each WP review checks that the added lines carry no duplication and no speculative generality.
- **Known limit (accepted).** The attach handle lives only in controller memory, so it adds no store field and no freeze row. A controller restart loses it, attach then fails visibly, and the operator re-launches. This goes in the operator docs.

### Confirmation-pass items (lead rulings 2026-12-04 21:29Z): D1 confirmed with the handle

Reviewer: Codex gpt-6.2-astra, read-only, at `50e6726`. It closed review finding 1's new reason and review finding 2, review finding 4, review finding 5, review finding 11 and review finding 12, and judged D1 with the handle acceptable. The lead ruled on the remaining items:

1. **FR-002 (review finding 3).** This is now a dated clarification in `spec.md`: the single-use, expiring challenge is the attach handle. Vectors:
   - a refused redemption leaves the handle usable;
   - a duplicate after success is refused;
   - an expired handle is refused;
   - renewal from a bound session gets a new vector **only if** no existing D66 vector already covers it.
2. **No proof in any durable result (secrecy must-cover).** The redemption's stored keyed result carries no proof (`internal/api/pipeline.go:380-384`, `retry.go:110,126-128`). The live reply delivers the proof once, and a replay returns the redacted result: the CLI, lacking the proof, fails visibly and the operator re-launches. A test checks that the stored receipt contains no proof, and the receipt store joins the canary channels.
3. **Restart recovery.** One test runs the existing `agent-bus seat pause --seat <seat> --release` on an unbound `starting` or `uncertain` hosted seat. If release refuses there, the driver reports back and does not add a path. The known-limit doc names the full command.

FR-009 (IC-06) stays parked with Kent. Tasks shape it as a gated WP that waits on his ruling.

## Implementation Concern Map

### IC-01 — Turn dispatch and run projection (transport and double)
- **Purpose**: Add `message.dispatch` through `orchestration.dispatchCommand` with possible-write semantics, and a typed run projection that carries `userMessageId` and state, to `hostedtransport`. Model both in `t3double` at v0.1.11 shapes, including `commandId` dedup, with no fault framework.
- **Relevant requirements**: FR-011 (turn and projection part), FR-001, FR-004
- **Affected surfaces**: `internal/hostedtransport/rpc.go`, `create.go` (decoding `Runs`, which is `struct{}` today), `t3double/double.go`, and the size caps in `internal/buildgate/gates_test.go`
- **Sequencing/depends-on**: none
- **Risks**: the size gates are at their caps. Today only `launchThread` has possible-write semantics.

### IC-02 — Turn identity in the journal
- **Purpose**: Persist the turn's `commandId` and `messageId` before dispatch, as an optional closed field on the v1 journal (expected D76).
- **Relevant requirements**: FR-006 (recording half)
- **Affected surfaces**: `internal/cli/seat_evidence.go`, `docs/design/slice-4-contracts/schemas/local/launch-dispatch-journal.schema.json`, the freeze row and its pins through the gate's update path
- **Sequencing/depends-on**: none
- **Risks**: both D63 forms and D74 must still reopen.

### IC-03 — Launch-bound readiness
- **Purpose**: Hosted challenge verification with an explicit expiry and atomic single consumption.
- **Relevant requirements**: FR-002
- **Affected surfaces**: `internal/membership/seat_evidence.go`, `seat_join.go`, `seat_start.go`
- **Sequencing/depends-on**: none
- **Risks**: the existing readiness path requires a bound session and an HMAC, and leaves the nonce reusable.

### IC-04 — Attach
- **Purpose**: Bind the reservation's one thread to the seat and one new launch, and send the challenge turn.
- **Relevant requirements**: FR-001, FR-003, FR-012
- **Affected surfaces**: `internal/cli/seat_attempt.go`, `internal/cli/hosted_create_integration.go`, `internal/membership/seat_join.go`
- **Sequencing/depends-on**: IC-01, IC-02, IC-03
- **Risks**: the tagged hook handles only `mode == "new"` today, and hosted join and evidence paths refuse. A tagged bootstrap path is needed while shipped admission stays closed and the isolation gate stays green.

### IC-05 — Resume (withdrawn from a1, moved to a2; R2-B)
- **Purpose**: Continue the same thread and title under a new launch with fresh readiness. Zero creates, no `freshContext`, and the old launch is refused.
- **Relevant requirements**: FR-004
- **Affected surfaces**: `internal/cli/seat_attempt.go`, `internal/membership/seat_start.go`
- **Sequencing/depends-on**: IC-04
- **Risks**: the conservative fence must not let a run that is not affirmatively terminal be resumed over.

### IC-06 — Bus-commands-only pre-allow (parked, OD-2)
- **Purpose**: Write each provider's exact bus-command rule into its dedicated instance configuration, and assert the exact set offline.
- **Relevant requirements**: FR-009
- **Affected surfaces**: decided after Kent's ruling. Under the lead's recommendation: Claude's `--settings` file for the dedicated instance (`research.md` R1), with nothing built for Codex.
- **Sequencing/depends-on**: OD-2
- **Risks**: the live effect is unproven at the pin for both providers.

### IC-07 — Origin binding
- **Purpose**: Refuse a target with a different origin and the same environment ID, within the process.
- **Relevant requirements**: FR-008
- **Affected surfaces**: `internal/hostedtransport/discovery.go`, `exchange.go`
- **Sequencing/depends-on**: none
- **Risks**: none beyond the documented reopen limit.

### IC-08 — Vectors, runner and capture scan
- **Purpose**: Compact a1 lifecycle vectors for both providers through the existing hosted action, with the closed-admission vectors unchanged, plus the shared capture scan.
- **Relevant requirements**: FR-010, FR-012, NFR-001, NFR-002, NFR-004, NFR-005
- **Affected surfaces**: `docs/design/slice-4-contracts/vectors/hosted.json`, `internal/contracttest/run/hosted.go`, `cmd/agent-bus/hosted_create_test.go`, the frozen-vector index
- **Sequencing/depends-on**: the ICs each vector proves
- **Risks**: the gate pass count must rise only by the new vectors.

## Sizing (C-008)

Calibrated Go lines from `research.md` R3 (product ×1.0–1.3, tests ×1.5–2.0):

| Concern | Product | Tests/support |
|---|---:|---:|
| IC-04 attach | 140–182 | 120–160 |
| IC-03 readiness | 80–104 | 90–120 |
| IC-05 resume | 60–78 | 69–92 |
| IC-07 origin | 40–52 | 45–60 |
| IC-06 pre-allow (option A, if ruled) | 70–91 | 69–92 |
| IC-02 journal field | 20–26 | 30–40 |
| IC-01 double, turn and projection | 0 | 75–100 |
| IC-08 runner and scan share | 0 | 27–36 |
| **a1 total (D1)** | **410–533** | **525–700** |

Non-Go work: about 44 lines of vector JSON for four controls, plus 15–30 lines of schema, freeze, pin, index and operator-doc changes. Both totals are well inside the C-008 thresholds (~900 product, ~1,200 tests). Under D2, a1 grows to 520–676 and 645–860, which is still inside them.

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-4e2a-hosted-lifecycle-01M919WP/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── tasks.md            # /spec-kitty.tasks, after the post-plan review
```

### Source Code (repository root)

```
internal/hostedtransport/          # dispatch, run projection, origin (IC-01, IC-07)
internal/hostedtransport/t3double/ # turn and projection shapes (IC-01)
internal/membership/               # readiness, launch binding (IC-03, IC-04, IC-05)
internal/cli/                      # attach, resume, journal field (IC-02, IC-04, IC-05)
internal/contracttest/run/         # hosted action (IC-08)
cmd/agent-bus/                     # tagged suite (IC-08)
docs/design/slice-4-contracts/     # vectors, journal schema, contract-tests prose
docs/design/slice-1-contracts/freeze.md
internal/buildgate/gates_test.go   # size caps
```

**Structure Decision**: the existing single Go module, with no new packages.

## Complexity Tracking

No charter violations.

## Kent's rulings (2026-12-05, relayed by the lead at 01:21Z)

- **Finalize: "1. B".** FR-004, FR-005, FR-007 and FR-013 moved out of the spec's functional table into the dated "Moved to slice 4e.2a2" appendix, with the text preserved. a2's spec re-declares them.
- **C-007 / OD-2: "2. A/C as recommended".**
  - Claude: option A. A dedicated instance whose `--settings` file allows the bus commands only; built in WP05 and vector-checked offline. IC-06 exact-instance selection is **in**, with a cli ceiling of +91.
  - Codex: option C. No carrier in a1; 4e.2b's live probe decides.
  - Exceptions, documented in WP04 T021: T3's `mcp__t3-code__*` tools on Claude; Codex subagent creation.
  - This supersedes OD-2's "parked" note and IC-06's "stays gated" line above.

## WP01 dispatch payload correction (lead ruling 2026-12-05 02:01Z)

The WP01 implementer stopped because the plan's T001 shape did not match the T3 pin. Verified at `59651c17`, `packages/contracts/src/orchestrationV2.ts`:
- `message.dispatch.dispatchMode` is a tagged union of objects (about line 3454), so the payload carries `{"type":"start_immediately"}`, not a string.
- `message.dispatch` spreads `OrchestrationV2CreationFields` (line 107), so `createdBy` (`user`, `agent` or `system`) and `creationSource` (`web`, `mobile`, `mcp`, `provider` or `server`) are required.
- `orchestration.dispatchCommand` decodes the full command union (about line 4564). 4d's create used the separate `launchThread` RPC, so it never sent these fields.

**Choosing the attribution.** The lead's rule: use the most honest attribution that T3 handles exactly like a user turn for visibility and approval prompts.

The pin branches on `createdBy` or `creationSource` 37 times in `apps/server/src` and `apps/web/src`, outside tests. The server treats non-user turns differently:
- `Orchestrator.ts:866` gives `createdBy === "user"` (or `mcp`) special handling.
- `:3435` and `:4596` mark any message with `createdBy !== "user"` as **unattended** when deciding about held runs.
- `:7852` lets only `user` with `web` or `mobile` release held queued runs.
- `:589` and `:7448-7542` add further `agent`, `mcp`, `server` and `provider` paths.

So `system` (and `mcp`) is **not** handled like a user turn. The choice is **`createdBy: "user"`, `creationSource: "web"`**, the web client's precedent (`apps/web/src/components/ChatView.logic.ts:473`).

Recorded for a2: under `:7852`, a `user`/`web` dispatch can release older held queued work. This is the effect the round-2 resume fence (review finding 5) already anticipates.

The double requires the same members. Still no `freshContext` and no `modelSelection`.

## T011 and the restart limit, corrected (lead ruling 2026-12-05 02:01Z, option a)

The WP02 implementer's stop was confirmed by the driver:
- `seat pause --release` only lifts the hold (`internal/membership/seats.go`) and keeps an unbound hosted reservation.
- A new start is then refused with `busy` before the deadline, and with `could_not_check` after it.

So the recovery given in "Confirmation-pass items" item 3 and in the R2-D known limit does not exist in a1. T011 now pins the refusal. WP04's docs state that a1 has no recovery and that 4e.2a2 adds the release of an unbound hosted reservation. a1 adds no release path: this is closeout work, a2 scope, and a1 is tagged-only with launch closed.


## Redemption and policy acknowledgement (lead ruling 2026-12-05 02:09Z, option a)

This supersedes R2-A's "bind in the join transaction" wording and WP02 T007's bind step. A new-mode `session.join` only creates an intent in `awaiting_acknowledgement`. The session is minted and the seat bound in `governance.acknowledge` (`internal/membership/acknowledge.go`, `mint` → `bindSeat`), which checks the policy digest. Governance is never bypassed.

- **Redemption, in one transaction.** The tagged join checks the handle (principal, launch, newest digest, `minted` state, not expired, and the anti-crosstalk thread), consumes it, mints the launch proof, and replaces the placeholder digest with the proof's SHA-256. It then continues the ordinary new-mode join. The proof is returned once, through the live projection only.
- **Binding** stays in the existing `governance.acknowledge`, unchanged. After redemption, a hosted launch looks like a terminal one, so the acknowledgement, D66 and D65 paths run as they do today.
- **Single use** rests on consuming the handle, and on delivering the proof only once, through the live projection. The proof never appears in a durable result or the receipt store.
- **Known limit (add to WP04 T021):** a crash between redemption and acknowledgement leaves a consumed handle with the proof already delivered. The agent acknowledges normally on retry, or the seat stays reserved; the recovery is 4e.2a2's release.
- **Mint seam:** a tagged `seat.report` form is acceptable if all of these hold:
  - it is build-tag gated like redemption (shipped binaries refuse it, covered by WP04's shipped-binary test);
  - it checks reservation ownership;
  - it stores no handle value durably (digest only, in memory);
  - it does not change the frozen `seat.report` schema for untagged builds. If it would, stop and report.

## Review-finding references reworded (lead ruling 2026-12-05 02:25Z)

Earlier sections cited plan-review findings as a bare hash followed by the finding number. Those are review-finding numbers, not GitHub issues. Because R2-A said the handle check "closes" finding 12, spec-kitty's issue-matrix gate classified it as an implementation target, which would have tied this mission to the unrelated GitHub issue 12 in kentonium3/agent-bus. They now read "review finding N". The meaning is unchanged.


## WP03 attach phase is opt-in at install time (lead rulings 2026-12-05 02:55Z and 03:14Z)

This supersedes T014's "attach in the tagged hook" wording wherever it implies that the attach runs on every hosted create.

- **Why.** Hosted create already exists only in `hostedintegration` builds. The hook file is tagged, and the untagged `hostedCreateHook` stays nil. So shipped binaries are unaffected either way. The 4d harness and its vectors drive a tagged CLI (the hosted-integration test binary) against an untagged candidate controller, which refuses the tagged mint by design. An always-on attach phase therefore broke 4d's own tests.
- **Shape.** The attach phase (mint through `seat.report`, then the `hosted_turn` journal write, then `Dispatch`) sits behind its own nil-by-default hook. It is installed only by a separate `cli.InstallHostedAttach(...)` call. Without it, hosted create behaves exactly as in 4d and sends no dispatch; a tagged test pins this.
- **Harness.** The 4d `TestMain`, the vector driver and the 4d expectation files stay unchanged, and the shipped Slice-4 vectors stay 78/78 on the untagged candidate. WP03's flow tests install the attach hook and use a separate `hostedintegration`-tagged candidate controller (`AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN`, built in `ci.yml`).
- **Entry point.** The agent's `agent-bus hosted attach CONVERSATION LAUNCH_ID` command (handle on stdin only) reaches the binary through a nil-by-default slot in `internal/cli/commands.go`, filled only by tagged code. Untagged builds have no such command; a test pins this.
- **Authorized out-of-map files:** `internal/cli/commands.go` (the slot only), `internal/cli/commands_test.go`, `cmd/agent-bus/hosted_attach_integration.go` (tagged routing) and `.github/workflows/ci.yml`.
- **Size.** The cli ceiling for WP03 is +180. WP03 may draw on WP05's share only up to the a1 total of +261, and WP05 gets the remainder.
- **For 4e.2b.** Its live harness needs the tagged controller plus `InstallHostedAttach`, unlike 4e.1's untagged one, and its runbook must say so.
