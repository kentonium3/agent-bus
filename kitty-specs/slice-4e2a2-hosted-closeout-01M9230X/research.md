# Research · Slice 4e.2a2

Phase 0 for the plan. Driver: Claude Opus 5.5 (office4), 2026-12-05. Sources: the a1 code on `main` `7c2539bb`, the 4e.2 attach audit of T3 at `59651c17`, and the lead's relays of Kent's rulings. No new external research was commissioned: every unknown resolved from the pinned T3 source or the merged a1 code.

## R1 · Database continuity (C-006)

- **Decision:** continuity means the same `environment_id` as the journal **and** the exact journaled run found by its unique `userMessageId`.
- **Rationale:** finding the exact run is the proof that the receipt store and the projection are the same database. A miss errs to `uncertain`, never to release.
- **Alternatives considered:** a separate database fingerprint. Rejected: T3 exposes none at the pin, and the miss case is already safe.

## R2 · Never-redeemed state across a controller restart

- **Decision:** read it from the durable reservation (`BoundSession == nil` and `Reservation.Proof == hostedPlaceholderDigest`), not from the in-memory attach maps.
- **Rationale:** the in-memory maps are empty after a restart, which is exactly the case a1 documents as needing a2's release.
- **Alternatives considered:** persist the handle. Rejected: it widens the secret surface and needs a new row.

## R3 · How resume is reached (spec "Open for plan" item 3)

- **Decision:** release first, then `start --resume`.
- **Rationale:** `startSeat` already requires `vacant` and `resumeSeat` already finds the gone session and its joined intent, so no new transition off a bound seat is needed (C-011).
- **Alternatives considered:** a tagged transition off the bound seat. Rejected: a second path to the same state, with its own fence.

## R4 · Predecessor launch identity

- **Decision:** persist `predecessor_launch_id` on the new reservation (D77).
- **Rationale:** a1's `Scratch` reply projection runs only on first execution (`internal/membership/hosted_attach_integration.go`), so a reply-only field is lost on receipt replay.
- **Alternatives considered:** carry it only in the start reply. Rejected for that reason.

## R5 · T3 stop shapes at `59651c17`

- `run.interrupt` (dispatchCommand): `{type, commandId, threadId, runId, reason?, holdQueue?}` (`packages/contracts/src/orchestrationV2.ts:3504-3511`). The queue is held only when `holdQueue === true`, so the bus omits it.
- `orchestration.forceStopThread`: input `{threadId, runId?}`; result `{outcome: killed|released|releasing|shared, sharedWithThreadIds}`; error reason `superseded` when a newer run started (`orchestrationV2.ts:4331-4360`). Not deduplicated.
- Run shape: `queueHeld` is an optional boolean (`orchestrationV2.ts:778`). Terminal states: `completed`, `interrupted`, `failed`, `cancelled`, `rolled_back` (matching a1's `Terminal()`).
- `thread.stop` can pick another run and is never used (C-007).

## R6 · Queue unhold on resume (PD-4)

- **Decision:** Kent's ruling A-prime, plain (lead relay 2026-12-05 14:18Z). Refuse before dispatch on any held queued run, with `state_conflict`, `data.reason = "t3_paused_work"` and `data.paused`.
- **Rationale:** a `user`/`web` dispatch clears `queueHeld` on queued runs (audit, `Orchestrator.ts:7847-7871`), so a resume could start someone else's work.
- **Alternatives considered:** A (two-sided fence plus arm-after-check), B (a non-unholding source) and C (document only). Superseded by the ruling. The post-dispatch own-run check stays (lead 14:19Z).

## R7 · Size recount after the refresh

- **Decision:** the counts measured on the mission branch after the refresh equal the draft's baseline: membership 4,978/5,119, cli 6,240/6,240, transport 635/635, double 465/465, storage 3,333/3,350.
- **Rationale:** a1's code did not change between PR #155 head `a77c8a1` and its merge at `7c2539bb`; the only Go changes in between are the Windows service log (#88).
