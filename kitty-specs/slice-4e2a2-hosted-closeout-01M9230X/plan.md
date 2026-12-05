# Implementation Plan: Slice 4e.2a2 hosted stop, closeout, release and resume (launch stays closed)

**Branch**: `kitty/mission-slice-4e2a2-hosted-closeout-01M9230X` → `feat/slice-4e2a2-hosted-closeout` | **Date**: 2026-12-05 | **Spec**: `kitty-specs/slice-4e2a2-hosted-closeout-01M9230X/spec.md`
**Input**: the mission spec, its plan-time amendments dated 2026-12-05, and the lead's relays of Kent's rulings (2026-12-05 14:18Z, 14:19Z, 14:20Z).

Driver: Claude Opus 5.5 (office4). spec-kitty build `538f41cfc` (see the spec's mission record). The design was drafted offline against a1 at PR #155 head `a77c8a1`, then checked against merged `main` `7c2539bb`: the a1 code it cites is unchanged, and the size counts below are measured on the mission branch after the refresh.

## Summary

a2 adds no new seat command. Two existing surfaces already release a launch when the evidence is `process: absent` plus `dispatch: completed|abandoned` (`internal/membership/seat_evidence.go`, `releaseLaunch`):
- **`session stop --seat`** (op `session.stop`; CLI `sendStop`, controller `stopSeat`);
- the reconcile inside **`seat status --seat`** (CLI `reconcileSeat`, reached from `internal/cli/render.go`; controller `reportSeat`).

For hosted seats both are hard-closed today: the controller at `seat_evidence.go:48`, and the CLI through `hostedClosed()`. `observeLaunch` returns `unknown` for hosted seats.

a2 adds:
- one tagged CLI hook that turns the exact T3 projection into that evidence;
- one tagged controller hook that opens the evidence path for hosted seats;
- the lost-handle release, record pruning, the two-homes claim, and resume with its fences.

Each behaviour has one owning layer:
- **T3 evidence (CLI):** read from the T3 projection.
- **Release decision (membership):** made from durable state.
- **Shapes (transport and double):** the T3 request and reply shapes.

Every new code path is in `hostedintegration`-tagged files, so shipped builds compile none of it (FR-010, NFR-006). The two optional storage fields are the only untagged change, and an untagged build never writes them.

## Decisions

| # | Decision | Status |
|---|---|---|
| PD-1 | How resume is reached (spec "Open for plan" item 3) | **Release first**, then `start --resume`. No new tagged transition off a bound seat, and no reseeding (C-011). |
| PD-2 | Operator output beyond `uncertain` (spec "Open for plan" item 2) | **None needed.** The report is the existing `could_not_check` result of `reconcileSeat` plus the seat's `uncertain` status. The one new typed refusal is the paused-work refusal (PD-4), which reuses `state_conflict`. |
| PD-3 | Freeze label (spec "Open for plan" item 1) | **D77**, confirmed free on 2026-12-05 (D76 is the highest row in `internal/contracttest/gates/testdata/freeze-rows.txt`). Reconfirm at the freeze commit. |
| PD-4 | Queue unhold on resume | **Ruled by Kent: A-prime, plain** (lead relay 2026-12-05 14:18Z). Refuse before dispatch when any queued item is paused. Never release paused work. The same-instant pause race is a documented known limit, not a test. The 4e.2b runbook gains a live check. |
| PD-5 | Post-dispatch own-run check | **Kept** (lead condition 2026-12-05 14:19Z). It is owned and tested in a2, behind the arm/abandon gate (lead 14:20Z). |
| PD-6 | Membership size | No pre-trim. If the measured count exceeds 5,119, the cap rises by the measured delta in the same commit (lead 14:20Z, Kent 12-01 rule). |

## Technical Context

**Language/Version**: Go 1.27.4 (local toolchain, `GOTOOLCHAIN=local GOPROXY=off GOWORK=off`)
**Primary Dependencies**: standard library and `coder/websocket` (already a transport dependency). No new dependencies, so no supply-chain controls are triggered.
**Storage**: store format 3 reservation record, extended additively with two optional fields (D77); the per-launch dispatch journal (D63, D74, D76), unchanged in schema
**Testing**: focused Go tests in each owning package, plus the tagged `hostedintegration` suite in `cmd/agent-bus` and `internal/contracttest/run` against `internal/hostedtransport/t3double`. Every WP verification and the pre-PR check run the full untagged `go test ./...`, the full tagged `./...` set and the slice vectorgate (lead 2026-12-05 05:28Z).
**Target Platform**: linux and darwin. Windows keeps refusing hosted seats, unchanged.
**Project Type**: single Go module (`github.com/kentonium3/agent-bus`)
**Performance Goals**: none new. Every wait is bounded by the operation's existing deadline (NFR-002).
**Constraints**:
- Offline only (NFR-003).
- Launch stays closed (C-001, FR-010).
- Freeze rows are add-only (C-002).
- T3 is pinned at `59651c17` (C-004).
- The cli, transport and double size gates have no headroom. Caps rise by measured deltas in the commit that needs them (C-009).

**Scale/Scope**: product about 288–393 lines (membership at ×1.5), test and support about 700–960, both inside C-008. No split.

## Charter Check

- **P1 Deterministic core:** pass. The controller decides release from durable state. The CLI reports only what the exact projection shows.
- **P2 Contracts first:** pass. Each behaviour has a vector or a focused test. The two reservation fields get a superseding freeze row (D77).
- **P3 One writer:** pass. Membership owns release, pruning, the claim and the arm/abandon gate. The CLI owns the journal and the evidence. The transport owns T3 I/O.
- **P4 Explicit state machines:** pass. A hosted stop or closeout ends in exactly one of release or `uncertain`. A resume handle is unarmed, armed or abandoned.
- **P5 Idempotent:** pass. The interrupt carries a fresh `commandId`, the claim is set-if-empty, and arm and abandon are each one-shot on a handle.
- **Review rule:** pass. Codex gpt-6.2-sol implements. Claude Sonnet does the post-plan review, the WP reviews and the final judgment, so the reviewer is a different vendor and model.
- **Lean rule:** pass. One row, two fields, no new command.
- **Public-repo hygiene:** pass. No secrets, hosts or tailnet values.

## Per-requirement design

### FR-005 stop, and FR-011 double (stop half)

**CLI hook** `hostedEvidence(ctx, journal, interrupt bool) (dispatch, process)` (tagged, `internal/cli`):
1. Discover the environment through the same origin binding. When `journal.Hosted.Environment != env.ID()`, the result is `unknown`.
2. When `interrupt` is set, send `run.interrupt {commandId: fresh, threadId, runId}` for the exact run found by `RunFor(journal.HostedTurn.Message)`. `holdQueue` is omitted: T3 holds the queue only when it is `true`. Never use `thread.stop`, because it can pick another run (C-007).
3. Poll `Lookup` with an explicit bound: at most N reads inside the stop's existing deadline (NFR-002).
4. If the run is still non-terminal at the bound, send one `orchestration.forceStopThread {threadId, runId}` and poll once more. `killed`, `released`, `releasing`, `shared` and the `superseded` error are never evidence: only the projection counts (C-007).
5. **Affirmative:** `RunFor` finds a unique run, it is `Terminal()`, its ID is non-empty (deferred a1 item #14), and the projection has no non-terminal run. That maps to `process: absent`, with `dispatch: completed` when the run status is `completed` and `abandoned` otherwise.
6. **Anything else** maps to `process: unknown` and `dispatch: unknown`. The controller keeps the seat `uncertain`, and deliveries are retained.

**Wiring:**
- `observeLaunch` gets a hosted branch that calls the hook when it is installed, with `interrupt` true for `session stop`.
- `sendStop` and `reconcileSeat` stop refusing on `hostedClosed()` when the hook is installed.

**Transport (tagged)** adds:
- `Interrupt(ctx, c, threadID, runID)`, returning `{sequence}` only;
- `ForceStop(ctx, c, threadID, runID)`, returning the outcome and treating `superseded` as a typed error;
- `RunFor` refusing an empty `run.ID` (#14);
- `Projection.NonTerminal() []Run`;
- `Run.QueueHeld` (T3 `queueHeld`, an optional boolean on the run shape at the pin).

**Double:**
- `run.interrupt` moves the exact run to `interrupted`, or to a fault-chosen status.
- `forceStopThread` returns a configured outcome and can leave the run non-terminal.
- It returns `superseded` when `runId` is not the latest run.
- It can seed a held queued run (`queueHeld: true`).
- There is no fault framework: the existing `fault(stage)` hook selects outcomes.

### FR-006 closeout

Closeout is the same hook with `interrupt=false`, reached through `seat status --seat`. It applies C-005 exactly. A miss, mismatch, duplicate, queued or waiting run, or pruned row gives `unknown`, so the seat stays `uncertain`.

**Database continuity** (C-006) means the same `environment_id` as the journal **and** the exact journaled run found by its unique message ID. Finding that run is the continuity proof. When it isn't found, the result is `unknown`, which errs in the safe direction. No separate database fingerprint is needed.

### FR-014 release and FR-015 pruning

**Controller hook** `hostedEvidenceOpen(r) bool` (tagged, `internal/membership`) replaces the hard-close at `seat_evidence.go:48` in tagged builds. Release happens in two cases:
1. **Evidence release.** A redeemed launch uses the existing rule: `absent` plus `completed|abandoned` leads to `releaseLaunch`.
2. **Lost-handle release.** A `stop` on a hosted seat releases with whatever evidence arrives when `BoundSession == nil` **and** the durable `Reservation.Proof == hostedPlaceholderDigest`. The never-redeemed fact comes from the durable reservation, not from the in-memory maps.

Every other hosted stop without affirmative evidence leaves the seat `uncertain`. That is the refusal row.

**Atomicity.** Redemption and release are both controller transactions on the same seat record:
- If release commits first, `r.Reservation` is nil and redemption refuses with `state_conflict`.
- If redemption commits first, the proof is no longer the placeholder, so case 2 no longer applies.

This covers the edge case "release racing a late readiness answer".

**Pruning (FR-015).** An `OnCommitted` callback in `releaseLaunch` (tagged hook) deletes `attachHandles[launch.ID]` and `redeemedProofDigests[launch.Proof]` and touches no other launch. Closeout reaches release through the same path, so it prunes the same records.

**Recovery text.** a1's attach output points to `seat pause --release`. a2 changes it to `agent-bus session stop --seat <seat>`. `pause --release` stays a hold-lift only.

### FR-007 two-homes guard (D77)

**The claim** is an additive optional format-3 reservation field, `hosted_create_claim`: the sha256 of the home's journaled `hosted_create.command_id`.
- Each CLI home makes its own journal with a random command ID.
- The same home retrying reads the same journal, so it sends the same claim.
- No new home identity is needed.

**How it is set.** The CLI sends it on a tagged `seat.report` extension before `Launch`. The controller sets it if it is empty, accepts it if it matches, and otherwise refuses with `state_conflict`. Home B therefore refuses with zero creates. A reservation that predates the field has none and reopens unchanged.

### FR-004 resume, and FR-016 fences

**Reaching resume (PD-1).** Release first, then `start --resume`.
- `startSeat` already requires `vacant`, and `resumeSeat` already finds the gone session and its joined intent.
- The membership hosted branch in `seat_start.go` already hands off to `c.HostedStartSeat`.

**Predecessor lookup, with no scan.** The joined intent that `resumeSeat` finds carries `LaunchID`, the predecessor launch. It is persisted as the second D77 field, `predecessor_launch_id`, on the new reservation. A reply-only projection would lose it on receipt replay, because a1's `Scratch` reply runs only on first execution. The CLI opens `launches/<predecessor>.journal` in its own home. A resume from another home finds no journal and refuses with `state_conflict` (known limit 3).

**CLI hook branch for `mode == "resume"`** (`seat_attempt.go` handles only `new` today):
1. **Pre-dispatch fence.**
   - The predecessor journal holds both `hosted_create` and `hosted_turn`, and the environment matches.
   - Positive closeout evidence holds for the predecessor's message: a unique terminal match. An empty projection, a cut-off projection or a missing ID refuses with zero turns.
   - **Paused work (PD-4).** If any queued run on the thread has `queueHeld`, resume refuses with zero turns. The refusal is `state_conflict` with `data.reason = "t3_paused_work"`, `data.paused` listing the held runs' user-message IDs, and a next step telling the operator to release or cancel them in T3 and then resume. It reuses an existing code, so the refusal catalogue is unchanged. Resume never releases paused work and has no flag to do so.
   - Any other non-terminal run (running, or queued and not held) refuses as uncertain, as in closeout.
2. **New launch journal.** Copy the predecessor's `hosted_create` with no `Launch` call, mint the handle through a1's `seat.report`, then journal a new `hosted_turn`.
3. **Single dispatch,** with no fresh context.
4. **Post-dispatch own-run check (PD-5).** Poll `Lookup` with an explicit bound. It passes only when a unique run carries the new journaled message ID as its `userMessageId` and is `starting` or `running`. Otherwise nothing is delivered and the seat becomes `uncertain`. A run that has already finished goes to reconcile. a1 has no equivalent, because `dispatchHostedAttach` returns straight after `Dispatch`, so this is new a2 code.
5. **Arm/abandon gate (security-relevant).** A resume handle is minted **unarmed**, and `redeemAttach` refuses an unarmed handle. `hosted attach` retries that refusal within a bound (NFR-002). After step 4 the CLI sends one tagged `seat.report` carrying the outcome:
   - **arm:** the handle becomes redeemable;
   - **abandon:** the controller deletes the handle and sets the seat `uncertain`.

   If the CLI dies first, the handle stays unarmed and the join deadline sets `uncertain`. Without this gate, the agent could redeem and open delivery before the check ran.

**Resume redemption** (membership): `redeemAttach` accepts `launch.Mode == "resume"` when the principal is the gone session (checked through `resumeSeat`), then continues into `rejoin`. `hosted attach` joins with the home's retained session bearer. Each resume mints its own handle, and a1's existing checks refuse the old launch's proof and binding.

**Two successive resumes.** The second resume's predecessor is the first resume's launch, whose journal holds the resume turn. The vectors cover two resumes for both providers.

### Deferred a1 items folded in

- **#7:** on the attach retry path (`Launch`, then `Lookup`, then `Dispatch`), use the `Lookup` projection instead of discarding it. Refuse with `state_conflict` when the thread already has non-terminal work that isn't ours.
- **#10:** on a replayed `ok` for a settled hosted start, settle the local hosted attempt and return the committed receipt instead of `state_conflict`. No second dispatch.
- **#14:** in transport, above.
- **#154** (role instructions shown before the acknowledgement) is owned by 4e.2b. a2 records the pointer only.

### FR-013 harness hardening

The five 4e.1 items, plus two skips. Each skip states its reason and is taken only when the provisioned inputs are absent, so a provisioned failure still fails CI:
- `TestHostedProviderSequence`, when the provisioned executables are absent;
- the `hc-hosted-pairing-restore` and `hc-hosted-create-closed-control` subtests of `TestHostedCreateVector`, when the vectorgate's provisioned inputs are absent.

All are test-only and touch no product line.

### FR-010 and NFR-006

The shipped refusal tests are extended so that `session stop`, the `seat status` reconcile and `start --resume` on a hosted seat stay refused in untagged builds. Every existing closed-admission and create vector stays byte-unchanged.

## Freeze

- One superseding row at **D77** (PD-3), holding the two additive optional format-3 reservation fields `hosted_create_claim` and `predecessor_launch_id`.
- Store format 3 carries forward, and legacy records reopen without error.
- No journal schema change: D74's `hosted_create` and D76's `hosted_turn` are reused.
- Pins are regenerated through the gate's own update path.
- **Count check:** whenever vectors, IDs or rows are added, grep for hard-coded counts and ID lists (the a1 lesson from `TestHostedVectorsManagedPreflight`).

## Sizing

Measured on the mission branch after the refresh (`internal/buildgate/gates_test.go`, 2026-12-05):

| Owner | Now / cap | Raw estimate | With margin | Cap needed (C-009) |
|---|---:|---:|---:|---|
| Transport | 635 / 635 | +40–55 | — | 675–690 |
| CLI | 6,240 / 6,240 | +143–200 | — | 6,383–6,440, raised by the measured delta |
| Membership | 4,978 / 5,119 | +70–92 | ×1.5 = +105–138 | 5,083–5,116: fits, with 3 lines of room at the top. PD-6 applies if it measures over |
| T3 double (support) | 465 / 465 | +80–110 | — | 545–575 |
| Storage | 3,333 / 3,350 | two optional fields | — | expected to fit in the 17 lines of room |

**Against C-008:** product, with membership at ×1.5, is about 288–393 against about 900. Test and support, including the double and FR-013's 105–140, is about 700–960 against about 1,200. **No split.** Past estimates ran 2–4× low before review notes were folded in, so the sizes are recounted after the post-plan review.

**CLI lines:** evidence hook and wiring 60–80; claim 10–15; resume branch with both fences 50–68; #7 and #10 13–22; resume join, arm/abandon report and bounded retry 10–15.

**Membership lines:** evidence gate and lost-handle release 15–20; pruning 6–8; claim field and op 20–25; resume redemption 12–15; predecessor field 8–12; arm/abandon gate 9–12.

## Known limits (added to the slice's known-limits list)

1. **Same-instant pause race (PD-4).** Work paused in T3 between the last read and the resume dispatch can be unheld by the `user`/`web` turn. The own-run check still passes, because the started run is ours. Documented, not tested. The 4e.2b runbook adds a live check that work released in T3 runs cleanly in a thread the bus has stopped.
2. **A lost-handle release does not end a T3 attach run.** That run can no longer join. When the thread exists, the CLI sends a best-effort interrupt first, but the evidence is never required.
3. **Resume from another CLI home is refused,** because the predecessor journal lives only in the launching home.
4. **Force-stop has no receipt and no fence** (C-007, kentonium3/agent-bus#119). Only the projection counts as evidence.
5. **A lost mint reply loses the handle**, because a1's `Scratch` reply runs only on first execution. The lost-handle release (FR-014 case 2) recovers the seat.

## Risks (lean rule)

1. **Likely: estimates run low.** Recount after the post-plan review.
2. **Plausible: the `queueHeld` shape.** T3 carries it as an optional boolean on the run (`packages/contracts/src/orchestrationV2.ts:778` at the pin). Transport and the double must carry it exactly.
3. **Plausible: arm/abandon ordering.** An abandon could race an arm, or an unarmed handle could be redeemed. Flagged for the post-plan review.

## Post-plan review brief (lead 2026-12-05 14:20Z)

- Name the **arm/abandon gate** as the new security-relevant step. Questions:
  - Can an unarmed resume handle be redeemed?
  - Can an abandon race an arm?
  - Does abandon always leave the seat `uncertain` with nothing delivered?
- Reviewers: Claude Sonnet (paula-patterns, debugger-debbie). Implementation is Codex, so the review is cross-provider. Name the models and the date in the review record.

## Post-plan review amendments (round 1, 2026-12-05)

Reviewers: paula-patterns and debugger-debbie, both Claude Sonnet 5.5 (`claude-sonnet-5-5`), 2026-12-05, read-only. Implementation is Codex gpt-6.2-sol, so the review is cross-provider. The driver (Claude Opus 5.5) spot-checked R1-1 in `internal/membership/hosted_attach_integration.go` and `seats.go`, and R1-2 in the T3 source at the pin. These are additions; the sections above stand unless an item here says otherwise. Under the lean rule, items ranked likely, plus security and data-loss items, are folded. The others are recorded.

**Arm/abandon gate: answers to the brief's three questions.**
1. *Can an unarmed resume handle be redeemed?* Not if both join paths stay closed. The handle path refuses in `redeemAttach` (R1-3). The proof path (`joinLaunch` with no handle) stays closed because a resume launch carries the placeholder proof and `hostedLaunchClosed()` holds for it. A vector pins both.
2. *Can an abandon race an arm?* In the controller, the first to commit wins, and the other refuses. Arm then abandon leaves the seat armed, which is correct because arm is sent only after the own-run check passes. Abandon then arm leaves the seat `uncertain`. The CLI resolves either refusal by reading `seat status` (R1-5).
3. *Does abandon always leave the seat uncertain with nothing delivered?* Yes for bus deliveries. It cannot recall the T3 turn, which has already been dispatched. R1-8 rewords this and adds a best-effort interrupt.

**Folded (likely, security or data loss):**
- **R1-1, likely (both reviewers): "opened" must be durable.** `hostedAttachOpened` reads the in-memory `redeemedProofDigests`, so after a controller restart a redeemed hosted seat reads as closed. Stop and reconcile would then hit the hard close and return `state_conflict` instead of `uncertain`. `hostedEvidenceOpen(r)` and resume redemption therefore decide from durable state: `Backend == "hosted" && Reservation != nil`, and either `Reservation.Proof != hostedPlaceholderDigest` (redeemed, case 1) or the lost-handle case (case 2). They never read the maps. Add a restart vector that clears both maps, then runs stop, reconcile and resume redemption.
- **R1-2, likely (debbie): no interrupt over queued work.** Without `holdQueue`, T3 starts the next queued run after the interrupt. That is an unintended T3 write, and closeout could then never pass. So the hook reads the projection first: if any queued run exists other than the exact run, it skips the interrupt and the result is `unknown`, which leaves the seat `uncertain`. `holdQueue` stays omitted, because holding the queue would create the paused work that PD-4 refuses. Add a double vector for "queued work present at stop".
- **R1-3, security (both): arm and abandon preconditions.** Both go through a tagged `seat.report` step that checks, as mint does:
  - `launch.Launcher == c.Principal.CredentialID`;
  - the launch ID and the epoch;
  - seat `starting`, `BoundSession == nil` and the placeholder proof.

  Abandon decides from that durable state, so it works after a restart with empty maps. Arm also requires the handle entry to be present. The armed flag is fail-closed: the field is `armed bool`, true only on a new-mode mint and after arm. There is no inverse "unarmed" field. The new steps use one explicit tagged discriminator field (`hosted_step`: `claim`, `arm`, `abandon`) instead of another presence-based branch (paula). a1's mint shape is unchanged.
- **R1-4, likely (debbie): unarmed is a distinct, retryable refusal.** `redeemAttach` refuses an unarmed handle with `busy` and `retry_after`, not `state_conflict`. `hosted attach` retries with a fresh retry key per attempt, inside a bound that ends before the join deadline. Add a vector where the agent races ahead of arm.
- **R1-5, likely (both): the CLI settles arm and abandon from `seat status`.** On a `state_conflict` from arm or abandon, or on a replayed arm `ok`, the CLI reads `seat status` and reports what it shows. Resume reports success only when `seat status` shows ready.
- **R1-6, security (paula): only the launcher may release on evidence.** For hosted seats, `applySeatEvidence` honours `absent` only when `Principal.CredentialID == Reservation.Launcher`. This makes the Summary's "release decided from durable state" exact: case 1 trusts the launching CLI's evidence, and case 2 trusts no report.
- **R1-7, likely (debbie): bad journals give `unknown`.** A missing, unreadable or corrupt journal, or one with a nil `Hosted`, maps to `unknown` with no dereference. One test for each. This is also the path a second home takes.
- **R1-8 (both): abandon wording and interrupt.** "Nothing delivered" means no bus delivery. On abandon, the CLI sends a best-effort interrupt of the resume run by its exact run ID, only when no other queued run exists (R1-2). Known limit 2 also covers this run.
- **R1-9, likely (paula): `observeLaunch` gets the journal.** Its signature changes at its call sites so that the hook gets the full journal. The sizes below count this.

**Recorded, not folded (plausible or rare):**
- **R1-10 (both): stop after a crash.** Re-running the hook after a crash between the interrupt and the report is safe. Terminal status is monotonic, an interrupt of a terminal run is a no-op, and force-stop is sent only when the run is still non-terminal, with its `runId` (the `superseded` fence). No new marker. A test covers a crash between interrupt and report.
- **R1-11 (paula's likely 1, ranked as a known limit): an agent that holds the operator bearer can send arm itself.** The gate orders an honest agent. It does not defend against a same-UID process that holds the home credential, which is inside the C-003/D73 boundary and tracked on kentonium3/agent-bus#119. An `arm_token` would not move that boundary, so it is not adopted. This is added as known limit 6.
- **R1-12: `predecessor_launch_id` is a lookup hint.** Membership decides nothing from it. The CLI still checks the journal's seat and environment.
- **R1-13: lost-handle release works from any home,** including a home with no journal. It needs no `thread_id`. Stated here, plus a vector for claim stranding: home A claims and crashes before `Launch`, then stop recovers through case 2.
- **R1-14: stop and reconcile wait on the launch lock** held by create. WP03 states that wait's bound (NFR-002).
- **R1-15: two-resume chain.** WP04 confirms that `rejoin` sets the joined intent's `LaunchID` to the resume launch.
- **R1-16: handles for launches that end `uncertain` without a release** stay in memory until process exit. This is a note: such handles have expired and cannot be redeemed.
- **R1-17: the transport and double boundary** were reviewed by debbie only (paula did not open them).

**Known limit 6 (added):** the arm/abandon gate orders an honest agent's join after the own-run check. A same-UID process holding the operator bearer can arm a handle itself (C-003, D73, kentonium3/agent-bus#119).

**Recount after round 1** (raw deltas added to the Sizing table's estimates):

| Owner | Round-1 delta | New raw total | With margin | Cap needed |
|---|---:|---:|---:|---|
| CLI | +20–33 (R1-2, R1-4, R1-5, R1-7, R1-8, R1-9) | +163–233 | — | 6,403–6,473 |
| Membership | +12–19 (R1-1, R1-3, R1-4, R1-6) | +82–111 | ×1.5 = +123–167 | 5,101–5,145: **may exceed 5,119**, so PD-6 applies (cap raised by the measured delta in the same commit) |
| Transport | 0 | +40–55 | — | 675–690 |
| Double | +10–15 (queued at stop, arm race) | +90–125 | — | 555–590 |

Product is now about 326–455 and test and support about 800–1,080, both still inside C-008. No split.

## Post-plan review round 2 (confirmation, 2026-12-05)

Reviewer: reviewer-renata (worker B), Claude Sonnet 5.5 (`claude-sonnet-5-5`), 2026-12-05, read-only, at plan `547f3866`. Verdict: **CONFIRM WITH NOTES, no blockers.** R1-1, R1-2, R1-3, R1-6 and known limit 6 are confirmed. The lead accepted known limit 6 at 16:20Z (charter section 4; it follows from Kent's same-UID option (2) of 2026-12-03 and D73). The notes are added here as plan wording and vectors:

- **R2-1 (corrects R1-3 and the brief answer to question 2).** Abandon decides only from durable state, and the armed flag is not durable. So abandon after arm **succeeds** while the seat is still `starting`, unbound and on the placeholder proof: the handle is deleted and the seat becomes `uncertain`. Abandon is refused only once the handle has been redeemed. Abandon must not check an in-memory armed flag, because that would break after a restart. Arm after abandon is still refused, because the seat is no longer `starting`. The honest CLI never sends both.
- **R2-2.** `seat.report` dispatches on `hosted_step` before the existing `thread_id == ""` fall-through to `reportSeat`. The shape check rejects `hosted_step` together with `thread_id`, and rejects any unknown `hosted_step` value.
- **R2-3.** The R1-6 launcher check applies only to the case-1 evidence branch (`seat_evidence.go`). The case-2 lost-handle release stays off it. Vector: a case-2 stop from a non-launcher credential, or from another home (R1-13), still releases.
- **R2-4.** Pin with one assertion or vector that no hosted launch is created with a non-placeholder proof (the `HostedStartSeat` path), so that `Proof != placeholder` means redeemed.
- **R2-5 (known limit 2, extended).** The projection can change between the queue read and the interrupt (R1-2). An abandoned seat (uncertain, placeholder proof, unbound) is case-2 releasable while its T3 turn may still be running.

## Implementation-time ruling (2026-12-05 16:35Z): predecessor writer

During WP02, Codex (gpt-6.2-sol) stopped at a stop point: with launch closed, no tagged path creates a hosted reservation. `internal/membership/seat_start.go` hands a hosted start to `c.HostedStartSeat`, and `internal/api/longpoll.go` then refuses it with `could_not_check`. a1's tagged tests seed hosted reservations directly. So the "Predecessor lookup" text above, which has a hosted `start --resume` store `predecessor_launch_id`, has no writer in this slice.

**Lead ruling (a), charter section 4.** This is a design choice inside the approved slice, following a1's seeding pattern; admission stays closed (C-001, C-011).
- WP02 adds the optional D77 field `predecessor_launch_id` and **one** `hostedintegration`-tagged helper that derives the predecessor from `resumeSeat`'s joined intent (`LaunchID`). Tagged tests seed the resume reservation through that helper, as a1 seeds new-mode reservations.
- The helper must not compile into the shipped binary. WP05's shipped ratchet or isolation gate proves it if that is free.
- Writing the field when a hosted reservation is really created is a **4e.2b obligation**. It is recorded as a WP05 known-limit line, in the 4e.2b note in `docs/design/slice-4-contracts/README.md`, and sent to worker B for the 4e.2b runbook.
- WP04's CLI resume still reads the field from the reservation.

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-4e2a2-hosted-closeout-01M9230X/
├── spec.md          # with plan-time amendments dated 2026-12-05
├── plan.md          # this file
├── research.md      # Phase 0
├── data-model.md    # Phase 1
├── quickstart.md    # Phase 1
└── tasks.md         # /spec-kitty.tasks, not created here
```

No `contracts/` directory: the contract surfaces live in the frozen design tree (see `meta.json` `contracts_rationale`).

### Source Code (repository root)

```
internal/hostedtransport/          # Interrupt, ForceStop, RunFor guard, NonTerminal, QueueHeld (tagged files)
internal/hostedtransport/t3double/ # interrupt, force-stop, superseded, held queued runs
internal/membership/               # evidence gate, lost-handle release, pruning, claim, resume redemption, arm/abandon (tagged)
internal/cli/                      # evidence hook, stop/reconcile wiring, claim, resume branch, #7, #10 (tagged)
internal/storage/                  # two optional format-3 reservation fields
internal/contracttest/             # vectors, D77 pins, shipped-refusal ratchet, secret scans
cmd/agent-bus/                     # tagged hostedintegration suite, FR-013 harness items
docs/design/                       # D77 row, vectors, known limits
```

**Structure Decision**: single Go module, existing packages only. New behaviour goes in `hostedintegration`-tagged files beside the code it extends.

## Complexity Tracking

No charter violations.

## Implementation Concern Map

> Concerns are not work packages. `/spec-kitty.tasks` turns them into WPs.

### IC-01 — Transport and double stop shapes

- **Purpose**: give the CLI the exact-run interrupt, force-stop and projection reads it needs, and model them offline.
- **Relevant requirements**: FR-005, FR-011, FR-012, FR-016 (`QueueHeld`), C-004, C-007
- **Affected surfaces**: `internal/hostedtransport/`, `internal/hostedtransport/t3double/`
- **Sequencing/depends-on**: none
- **Risks**: the transport and double caps rise by measured deltas.

### IC-02 — Membership release, pruning, claim and the resume gate

- **Purpose**: make every release decision from durable state, and gate resume handles on the own-run check.
- **Relevant requirements**: FR-004, FR-007, FR-014, FR-015, FR-016, C-011
- **Affected surfaces**: `internal/membership/` (tagged files), `internal/storage/` (two fields)
- **Sequencing/depends-on**: none
- **Risks**: the membership cap is tight (PD-6). The arm/abandon gate is security-relevant.

### IC-03 — CLI stop, closeout and release

- **Purpose**: turn the exact projection into evidence, wire stop and reconcile, set the claim before create, and fold in a1 items #7 and #10.
- **Relevant requirements**: FR-005, FR-006, FR-007, FR-014, NFR-002
- **Affected surfaces**: `internal/cli/` (tagged files)
- **Sequencing/depends-on**: IC-01, IC-02
- **Risks**: the CLI cap rises by the measured delta.

### IC-04 — CLI resume

- **Purpose**: resume on the same thread behind the pre-dispatch fence and the post-dispatch own-run check.
- **Relevant requirements**: FR-004, FR-016, FR-012
- **Affected surfaces**: `internal/cli/` (tagged files)
- **Sequencing/depends-on**: IC-03
- **Risks**: both fences and two successive resumes, for both providers.

### IC-05 — Vectors, freeze row and ratchet

- **Purpose**: pin the lifecycle in vectors, add D77, keep shipped builds closed, and scan every new channel for secrets.
- **Relevant requirements**: FR-010, NFR-001, NFR-005, NFR-006, SC-001 to SC-004, SC-006, SC-007
- **Affected surfaces**: `internal/contracttest/`, `docs/design/`
- **Sequencing/depends-on**: IC-03, IC-04
- **Risks**: hard-coded counts and ID lists.

### IC-06 — Live-harness offline hardening

- **Purpose**: land the five 4e.1 items and the two provisioned-input skips.
- **Relevant requirements**: FR-013, SC-005
- **Affected surfaces**: `cmd/agent-bus/` tests, `internal/contracttest/run/` tests
- **Sequencing/depends-on**: none (parallel)
- **Risks**: test-only; no product lines.
