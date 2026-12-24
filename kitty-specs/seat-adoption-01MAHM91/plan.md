# Implementation Plan: Adopt an existing session into a seat (vertical slice 3)

**Branch**: `feat/seat-adoption` (working branch `kitty/mission-seat-adoption-01MAHM91`) | **Date**: 2026-12-23 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/seat-adoption-01MAHM91/spec.md`, including its 2026-12-23 FR-006 amendment.

## Summary

Adoption is one command: `agent-bus seat add --project P --role R --conversation C --workspace W --provider-exited`. It makes a hand-started session a terminal seat with the same session id. Its usable credential moves into the seat's launch profile, and nothing secret is ever returned, journaled, replayed or printed.

The credential step reuses renewal's client-side staging. The client generates the replacement, stages it in the seat profile and sends only its digest. The server swaps the session's credential in one transaction (research R-2).

What is genuinely new:
- a second request header that carries the session's current bearer as proof of possession;
- a `seat.adopt` operation;
- a pending-adoption mark on the seat;
- store format 8.

A live session is recorded and left running, and its credential step runs at the first start after it stops.

**The credential design goes to Kent for a decision before the build (C-003).** It is research R-2: one recommended option, R, with alternatives A1 to A3. Next to it is a scope decision: whether C-003 covers the adopted session's bearers only (recommended) or also slice 1's launch-protocol secrets (research R-2, added 2026-12-23 after post-plan round 1, finding 3).

(analyze fold, 2026-12-24) **Decided.** Kent decided both on 2026-12-23 (relayed by the lead, m-xy0l1ytzegceei1memz5pmxgc7): credential design R, with the narrow C-003 scope. Launch-protocol hardening is parked in kentonium3/agent-bus#352. See "Engineering Alignment" below.

**Post-plan round 1** (Codex gpt-6.2-astra high, 2026-12-23: REQUEST CHANGES, 10 blockers and 2 notes) is folded in below and in research R-2 to R-7, each change marked with its finding. **Post-plan round 2** (same reviewer, REQUEST CHANGES) is folded per lead ruling m-9c75jzbbidsnefsw6atbafnrty: items 1–5 and 7 and the round-1 threads marked PARTLY, each marked "after post-plan round 2"; item 6 is a known limit (KL-7).

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12). `tmux` runs as an external program, as today. No new modules, so no supply-chain review is needed (DIRECTIVE_051).
**Storage**:
- The bus store (bbolt, `internal/storage`): the seat record gains `pending_adoption` (store format 8, built on #252's format 7).
- Local files:
  - the seat launch profile's `bearers.json`, which gains the pending kind `adoption`;
  - the seat's `provision.json`, which gains the adoption recipe;
  - `<seat dir>/adoption-source.sha256`.
  - Both local schemas change under D122: `slice-1-contracts/schemas/local/bearer-store.schema.json` and `slice-4-contracts/schemas/local/seat-provision.schema.json` (revised 2026-12-23, finding 10).
**Testing**:
- `go test ./...`, untagged and with `-tags hostedintegration,contractclock`.
- Contract vectors, schemas, catalogue and freeze row D122: a new terminal vectors file, `docs/design/slice-4-contracts/vectors/seat-adoption.json`.
- CI-faithful vectorgate runs, plus CI's Go test steps.
- The NFR-001 secret scan, for the source bearer, the replacement and the bearer after the first launch-bound join rotates it (revised 2026-12-23, finding 3).
- A live acceptance on a scratch bus on Office4 (quickstart.md).
**Target Platform**: the `agent-bus` CLI and server on Linux, terminal backend (C-001)
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: no hot paths change. Adoption is one request plus at most two local file writes.
**Constraints**:
- contracts first (C-004);
- the security property, C-003;
- the review bar: fix only what normal operation can reach, or what is destructive.
**Scale/Scope**: about 925 non-test Go lines and 1,930 test lines (revised 2026-12-23 after post-plan round 2; 780 and 1,700 after round 1, finding 12; 540 and 1,200 first), across `internal/api`, `internal/membership`, `internal/storage/migrate`, `internal/cli` and `internal/install` (research R-7). (Re-checked 2026-12-24 against slice 2 as built, PR #376. The changes net out, so the totals stay as they are.)

**Base and order.** This plan is written against main 0e6b638b. The build waits for three things (C-002):
- slice 2 (`seat-restart-01MAGJTN`) on main, which provides the resume decision and the launch-bound join first;
- #252 on main, which provides store format 7;
- a free join-code slot.

The branch is rebased onto main when they land (lead ruling m-1sey3ugtvul93g8jz8fxf5ydg3).

**Format number provisional (revised 2026-12-24 against slice 2 as built, PR #376; lead ruling m-yx340ybl69mlptj1qt4co2ehx8).** Mission #354 (signals) may also need a store format. Whichever of the two merges first takes 8, and the other takes 9. Every "format 8" in this plan and its contracts is provisional on that ruling. The number lives only in `storage.CurrentFormat` and the pins listed in data-model.md, "Where the format number appears" (format.go, the frozen-shape slot and step, the step test, `storage-meta.schema.json`, D122). Integration can then change 8 to 9 without touching anything else.

**New base (revised 2026-12-24 against slice 2 as built, PR #376).** The plan is re-checked against PR #376 (main d72f2455, which includes #252, plus slice 2). PR #376 is now on main as b00198d5, with the same content. Store `CurrentFormat` there is 7 (`internal/storage/format.go:11`). Citations to code that moved are re-cited against PR #376 in research.md, each with the marker. What slice 2 actually built, and where this plan relied on it:
- **The seat's session is found in one place**, `seatOwnSession` (`membership/seat_join.go:77-86`). `resumeSeat` (`:24-73`), `joinLaunch`'s resume principal check (`:231-245`) and the fresh start's fence `freshFence` (`membership/seats.go:376-394`) all call it. Adoption's selection hook therefore goes there, not into `resumeSeat` alone (AD-3).
- **The server decides the restart path.** `restartSeat` (`seat_join.go:95-122`) returns B's refusal, `fresh` (`not_member`, `data.disposition: "fresh"`) or `recover` (`unauthenticated`, `data.disposition: "recover"`), and the CLI only follows it (`cli/start_decision.go:366-409`). The CLI computes no window (slice 2 deleted `resumeWindow`). So "Departure first" (R-4) is a server ordering inside `restartSeat`, not a CLI routing step (AD-4).
- **A seat session that left is not fresh in D121.** `freshEligible` (`seat_join.go:130-159`) covers removed, past the window and revoked; a left session gets plain `not_member` with null data (`seat.start.response.schema.json`, description of the `not_member` branch). This plan's "left → fresh" for a marked session (round 2, item 5) therefore extends D121 for marked seats only. See "Needs a lead ruling" below.
- **Launch-bound join first, as built**: attach sends the launch-bound join first whenever it has a launch id and a stored session (`wake/supervisor.go:140-147`), and falls back to a refresh only on the live-session refusal (`:166-173`). Adoption's first start relies on exactly that. The hand provider's own attach has no launch id and is unchanged.
- **`expected_conversation`, as built**, requires the seat to record that conversation **and** its session to be fresh-eligible, in the writing transaction (`seats.go:304-308, 376-394`; reasons `conversation_changed` and `not_fresh_eligible`). Our `if_conversation` (unset or equal) stays a separate member; its refusal reuses reason `conversation_changed`.
- **`session.stop`** still applies only to a seat with a launch (`seat_evidence.go:82`); `release: "restart"` is the CLI auto-stop's only. An adopted seat has no launch before its first start, so nothing changes for adoption.
- **The launch account check**: slice 2 added `ChildInput.Agents` and the `identity` failure (`cli/launch_child.go:61-66`, `cli/seat.go:181-182`). Adoption reuses it to refuse, before staging, a seat whose launch account doesn't hold the source session's agent (slice 2's KL-3), instead of failing at first start.
- **Format 7 is a row rewrite plus the admin settings file** (`storage/migrate/step7.go`, `settings.go:22`), not a widening, and every snapshot from format 7 on carries the settings file. Format 8 stays a widening of format 7 (data-model.md).

**Needs a lead ruling (revised 2026-12-24 against slice 2 as built, PR #376).** The decided "Departure first" (round 2, item 5) sends a marked session that **left** to `fresh`. Slice 2's frozen D121 answers a seat session that left with plain `not_member` and no disposition. Keeping the decision costs about 3 lines (a marked-seat-only clause in `freshEligible`) and a D122 amendment of the `seat.start` response description. Aligning with D121 instead would leave a `seat`-marked seat whose session left with no way out, because removal is refused while the mark is `seat` (AD-3). The plan keeps the decision as written until the lead rules.

(analyze fold, 2026-12-24) **Ruled.** On 2026-12-24 (lead ruling m-ca2lecsvexxvf86hi0odusjpbg), the lead kept departure first for adopt-marked seats only, as a D122 amendment of D121. A marked session that left goes to `fresh`. An unmarked seat session that left still gets D121's plain `not_member`. WP01 records the amendment in `freeze.md`, and WP05 owns the code and its two tests (`marked-left-fresh`, `unmarked-left-not-member`).

(analyze fold, 2026-12-24) The spec's assumption that adoption's first start goes through slice 2's path "unchanged" (spec.md, Assumptions) is superseded by that ruling and by WP05's widening for marked seats only: `seatOwnSession` returns the marked session, `resumeSeat` waives the launch id for it, and `freshEligible` gains the left clause.

**Implementation host**: Office4, with Go 1.27.4, tmux, and a live Claude Code for acceptance.

## Engineering Alignment (decisions)

The lead confirmed these on 2026-12-23:
- the requirement set (m-0d3xlko14z159qsld7jmn83sn3);
- freeze row D122;
- store format 8, leaving the attended vector parked, and the FR-006 amendment (m-1sey3ugtvul93g8jz8fxf5ydg3).

The credential design (AD-2) was pending Kent's decision. Kent decided 2026-12-23 (relayed by the lead, m-xy0l1ytzegceei1memz5pmxgc7): R, with the narrow C-003 scope; launch-protocol hardening is parked in kentonium3/agent-bus#352.

- **AD-1 Command.** The adoption command is `seat add --project P --role R --conversation C --workspace W [--provider-exited]`.
  - `--workspace` is required with `--conversation`, and `--repo` is not allowed with it.
  - `start --seat S [--provider-exited]` finishes a pending adoption.
  - The existing attended adoption (agent-bus#330) is unchanged (C-005).
- **AD-2 Credential handover, option R (research R-2; Kent decided 2026-12-23: R).**
  - **What happens:** the CLI pins its attempt reference from the retry key, reconciles any staged candidate first, reads the source entry into memory only, saves a source proof, validates the seat profile, stages the replacement there, and records the intent with the digest only. It then sends `seat.adopt` (revised 2026-12-23 after post-plan round 1, findings 2 and 6):
    - the operator bearer in `Authorization`;
    - the session's current bearer in `Agent-Bus-Session-Authorization`;
    - only `bearer_sha256` in the body.
  - **On the server**, in one transaction, it:
    1. authenticates both credentials before any receipt is served: exactly one second header, resolving to a session-kind credential whose agent and session match the body; failure counters clear only after both pass (revised 2026-12-23, finding 8);
    2. checks ownership and the seat;
    3. creates or validates the seat, with its workspace and approval, and writes the pending mark; no `seat.configure` precedes it (revised 2026-12-23, finding 5);
    4. calls `ReplaceSession` with the digest, if the exit proof holds.
  - **The reply and receipt** carry no secret. The reply echoes seat, session and a candidate tag derived from the digest (finding 1).
  - **After the reply,** the CLI screens it for every known bearer and hash first (finding 8). Only a verified `moved` for the expected seat, session and candidate promotes the staged entry to `sessions[]` and then compare-deletes the source entry. A verified `unchanged` or a definite refusal drops only the candidate; anything inconclusive keeps it (revised 2026-12-23, finding 1).
  - **A lost reply** is reconciled by presenting the staged bearer first, then the source one. A replayed `unchanged` under the source bearer confirms that bearer still works. Nothing is minted again.
  - (revised 2026-12-23 after post-plan round 2, item 1) A `401` is disambiguated by an operator-only `seat status` read. Automatic recovery is receipt-only for a flagged body: the source bearer is presented for a move only after the operator declares `--provider-exited` again, and only while the source entry still matches the saved predecessor. A committed move recovers with the candidate alone.
  - (item 3) The server builds the seat in memory and finishes every eligibility check before its first write. A dropped candidate restores a seat profile that did not exist before.
  - **Why a second header:**
    - the pipeline accepts exactly one `Authorization` header (`api/pipeline.go:259-265`);
    - the client attempt journal stores whole request bodies (`cli/attempts.go:41-45, 486-495`), so a bearer in the body would be journaled;
    - headers reach no journal and no receipt digest.
    
    A digest is never accepted as proof, because SHA-256(bearer) is the server's lookup key (round-2 finding 4).
- **AD-3 Pending adoption mark (research R-3).**
  - The seat record gains `pending_adoption {session, credential: source|seat, recorded_at}`. It is separate from `session.seat`.
  - Wake, readiness, seat holds and ordinary rejoin don't read it, so a live hand provider is undisturbed. Only the conversation hold reads it, to refuse competing fresh joins on C (finding 4).
  - The first launch-bound join's `bindSeat` consumes it.
  - (added 2026-12-23 after post-plan round 2, item 5) A marked session that left, was deliberately removed, or can no longer resume goes to slice 2's `fresh` before the source guard and the flag are considered. A rule-retired session that can still resume keeps the guard.
  - (revised 2026-12-23 after post-plan round 1, finding 4) It is monotonic: `seat` never returns to `source`, a repeat for the same session is idempotent, and nothing rotates twice. While it exists, the seat's C, scope and session are pinned: `seat.configure` cannot replace C, slice 2's `fresh` and competing fresh joins are refused, and the hand provider's continuity rejoin keeps working while `source`. Removal clears it while `source` and is refused while `seat`, naming `start --seat S`.
  - Slice 2's `resumeSeat` also selects the marked session once its credential is `seat`, waiving the launch-id intent requirement for that session only.
  - (revised 2026-12-24 against slice 2 as built, PR #376) The selection lives in `seatOwnSession` (`membership/seat_join.go:77-86`), which also returns the marked session, in either credential state. That one change reaches `resumeSeat`, `joinLaunch`'s resume principal check (`:231-245`) and `freshFence` (`seats.go:376-394`). The launch-id waiver is in `resumeSeat`'s intent loop (`:53-55`). Resume while `source` is refused by the guard in `restartSeat` (AD-4). The mark is consumed in `bindSeat` (`seat_join.go:352-356`), which the launch-bound rejoin reaches through `join.go:589-592`. Slice 2's invariant "a seat resumes only the session whose `seat` is that seat" is widened for the marked session only.
  - (revised 2026-12-24 against slice 2 as built, PR #376) A fresh start on a marked seat whose session has departed goes through slice 2's `freshStart` (`cli/start_decision.go:266-284`). Its `seat.configure` carries `expected_conversation`, and the mark is cleared in that configure, after `freshFence` passes.
  - It is store format 8: shape widening only, no row rewrite.
- **AD-4 Exit proof first (research R-4; FR-006 amendment).**
  - A hand session's credential step always needs `--provider-exited`.
  - Without the flag, the seat is recorded with the adoption pending and the reply names the flag.
  - For a live session the flag refuses `session_live`. The provider keeps running, and `start --seat S` refuses `session_live` until it stops.
  - The flag is accepted only while the mark's credential is `source` and there's no reservation, so it can never bypass a launch fence or a live lease.
  - (revised 2026-12-24 against slice 2 as built, PR #376) **Where the start guard sits.** A live session is already refused `session_live` twice: by the CLI's live-adoption branch (`cli/start_decision.go:72-74, 174-176`) and by `seat.start` itself (`membership/seat_start.go:91-101`). For a session that isn't live, the `source` guard sits in `restartSeat` (`seat_join.go:95-122`) **after** B's refusals and the `fresh`/`recover` switch, so departure answers first. It refuses `could_not_check` with `data.reason: "provider_exit_unconfirmed"` and the command `agent-bus start --seat S --provider-exited`. At `start` with a `source` mark, the CLI first sends a check-only `seat.start` (the `askDisposition` pattern, `cli/seat_attempt.go:407-420`, which reserves nothing and records no attempt). It follows a `fresh` or `recover` answer through `refusedResume` as slice 2 does. Only on the guard's refusal, and only with `--provider-exited`, does it send the deferred `seat.adopt` (`retry_keys[1]`) and then the ordinary start.
- **AD-5 Ownership and workspace (research R-5).**
  - The server checks that:
    - the subject's session and agent match the body;
    - the conversation is C, with the seat's project and role;
    - machine and provider match;
    - the session is unseated, not left, and resumable;
    - the seat is terminal and vacant, with no reservation and no bound session;
    - the workspace reference matches the session's newest joined intent.
  - Every refusal uses an existing catalogued code with its next step. `workspace_mismatch` gains HTTP 409, the client admits it, and its next step is the exact corrected command (revised 2026-12-23, finding 9).
  - (revised 2026-12-24 against slice 2 as built, PR #376) `seat add --conversation` also refuses, before staging, when the seat's launch account doesn't hold the source session's agent. It reuses slice 2's launch-account identity check (`ChildInput.Agents`, `cli/launch_child.go:61-66`) with the source base's agent. Otherwise the first start's resume preflight (`launch_child.go:148-159`) would refuse a seat whose credential had already moved.
- **AD-6 Checkpoint and resume (research R-6).**
  - `provision.json` pins the adoption mode, session, conversation and flag, and never holds a bearer, a bearer's digest or the source proof. A legacy checkpoint without `mode` is a new-seat recipe (finding 10).
  - The adoption steps are `resolved → adopted → promoted → approved` (revised 2026-12-23 after post-plan round 1, finding 5; was `resolved → requested → workspace_ready → adopted → promoted → approved`). Wake configuration is published only after acceptance. A definite refusal of the first `seat.adopt` removes the checkpoint and adoption-owned staging, so the corrected command starts clean.
  - `retry_keys[0]` is `seat add`'s `seat.adopt`, `retry_keys[1]` the deferred move's at `start`, each with an attempt reference derived from its key (finding 2).
  - (revised 2026-12-23 after post-plan round 2, items 2 and 4) Recovery enters from the pinned attempt and the checkpoint even with no pending entry, and covers the three interruption states in research R-2 step 0. The bearer-free outcome is checkpointed before cleanup, and adoption discard goes through the provision lock. The deferred move requires an existing `source` mark and rechecks the workspace reference in its swap transaction.
  - Every resumed `seat add`, new or adoption, re-reads the seat before its final write, and refuses `state_conflict` on a different recorded conversation (FR-009). The final write also checks "unset or equal" in its own transaction: `seat.configure` gains `if_conversation`, and `seat.adopt` checks it itself (revised 2026-12-23, finding 7).
- **AD-7 Documentation (FR-010).**
  - `seat add` help and the guide describe adoption.
  - `surfaces.md:446-449`, which says adoption uses attended, and `:414-416` are corrected.
  - (revised 2026-12-24 against slice 2 as built, PR #376) In PR #376 those are `surfaces.md:521-525` and `:414-416`. The two "adoption is deferred (agent-bus#338)" sentences slice 2 added (`:517` and `:584-586`) are replaced too.

```mermaid
sequenceDiagram
    participant CLI as seat add / start (CLI)
    participant Src as default profile bearers.json
    participant Seat as seat profile bearers.json
    participant Srv as bus server (seat.adopt)
    Note over CLI: provision lock, then the pinned attempt lock
    CLI->>Seat: reconcile a staged candidate first, if any
    CLI->>Src: lock, read session entry for C (bearer in memory only), unlock
    CLI->>CLI: save source proof (digest of entry JSON)
    CLI->>Seat: lock, validate tuple/operator/base agent/no entry for C, stage pending {kind: adoption, bearer'}, fsync, unlock
    CLI->>CLI: record attempt intent (body holds sha256(bearer') only)
    CLI->>Srv: Authorization: operator · Session-Authorization: old bearer · body: sha256(bearer')
    Srv->>Srv: both credentials authenticate before any receipt; one transaction: ownership + seat checks, create seat, mark, ReplaceSession if --provider-exited
    Srv-->>CLI: {seat, adoption: {session, moved | unchanged, reason, candidate}} (no secret; receipt replays the same)
    CLI->>CLI: screen the raw reply for every known bearer and hash
    CLI->>Seat: verified moved: promote to sessions[] (base installed if absent); verified unchanged or definite refusal: drop the candidate; else keep it
    CLI->>Src: after a verified moved only: compare-delete C's entry if unchanged since read
```

## Directive 6 split by flow

| Flow | Deterministic: the bus owns it | Judgment: who owns it |
|---|---|---|
| Adopt | Ownership and seat checks, the pending mark, the credential swap with the digest, each refusal with its next step (AD-2 to AD-5) | The operator chooses which session to adopt, and declares that its provider has exited |
| First start | The deferred credential step and slice 2's resume (AD-3, AD-4) | The operator decides when to start |

## Charter Check

*GATE: passes.*

| Principle | How this plan complies |
|-----------|------------------------|
| P1 Deterministic core | The server decides ownership, exit proof and the swap in one transaction. The CLI follows the reply. |
| P2 Contracts first | [contracts/contract-deltas.md](contracts/contract-deltas.md) lists every changed surface, schema, code, vector and the D122 coverage before code. |
| P3 One writer | Seats and the mark are written by membership, and credentials by identity (through `ReplaceSession`). The CLI writes only its local profiles and the checkpoint. |
| P4 State machines | The mark has two states, `source → seat`, monotonic, consumed by `bindSeat`. Session states are unchanged. |
| P5 Idempotent | `seat.adopt` is keyed and idempotent. A replay is secret-free and session-checked, and a lost reply reconciles without minting. |
| P6 Honest results | Every refusal is catalogued with a next step. `adoption.credential` and `reason` say exactly what happened. |
| P7 Nothing hidden | `seat.status` shows the adoption. |
| P11 Least privilege | The operator authorizes; possession is proven by the session's real bearer. After the step, only the seat profile holds a usable credential (C-003). |
| P12 Few dependencies | Standard library only. |
| P15 Fix forward | Format 8 is a widening step on the existing migration path. |
| Review rule | The post-plan review is Codex gpt-6.2-astra at high, with a named security lens. The build is by a different model from its reviewer. |
| Lean rule | KL-1 to KL-7 are one-line known limits. (revised 2026-12-24 against slice 2 as built, PR #376: KL-8 to KL-11 too.) |

## Implementation Concern Map

### IC-01 — Contracts for adoption (D122)
- **Purpose**: write every changed schema, code context, vector and the freeze row before code (C-004).
- **Relevant requirements**: FR-001 to FR-010
- **Affected surfaces**:
  - `docs/design/slice-4-contracts/` (schemas for `seat.adopt`, `seat.add`, `seat.start`, `seat.status`, `seat.configure`'s `if_conversation`; the local `seat-provision` schema; `surfaces.md`; the new `vectors/seat-adoption.json`);
  - `docs/design/slice-1-contracts/schemas/local/bearer-store.schema.json` (pending kind `adoption`) and the catalogue's `workspace_mismatch` HTTP status (revised 2026-12-23, findings 9 and 10);
  - the envelope's `workspace_mismatch` text, `refusal_data.workspace_ref`, the stored seat schema, the slice-5 log-line schema and the controller-status change names (added 2026-12-23 after post-plan round 2, item 7 and PARTLY 9);
  - `docs/design/slice-1-contracts/freeze.md` (D122);
  - the catalogue and the contract standard's authentication section, for the second header.
- **Sequencing/depends-on**: none
- **Risks**: the vectors' first-start steps need slice 2's runner support.

### IC-02 — Second credential on a request
- **Purpose**: let one operation authenticate the operator and a session subject, with no journal or receipt-digest exposure.
- **Relevant requirements**: FR-002, FR-005, NFR-001
- **Affected surfaces**: `internal/contract/intent.go`, `internal/api/intake.go`, `internal/api/pipeline.go`, `internal/api/op`, `internal/cli/transport.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: the subject lookup must not go through the session gate, which would bring an away session back. Both credentials must pass before `findRetry` can serve a receipt (finding 8).

### IC-03 — `seat.adopt` and the pending mark
- **Purpose**: the server side of adoption in one transaction, with seat creation, the mark, its pinning across every writer, and its consumption; plus `seat.configure`'s `if_conversation` (revised 2026-12-23, findings 4, 5 and 7).
- **Relevant requirements**: FR-001 to FR-007
- **Affected surfaces**: `internal/membership/seats.go`, `seat_join.go`, `seat_start.go`, `shapes.go`, `api.go`; `internal/storage/migrate` (format 8); `internal/storage/format.go`
- **Sequencing/depends-on**: IC-01, IC-02; slice 2's `resumeSeat` and #252's format 7 on main
- **Risks**: the format number follows #252. The `resumeSeat` hook depends on slice 2's shape.
- (revised 2026-12-24 against slice 2 as built, PR #376) Both dependencies are in PR #376. The hook is in `seatOwnSession`, the `source` guard is in `restartSeat` after its `fresh`/`recover` switch, and the mark is cleared in `bindSeat` and in a fenced fresh `seat.configure` (AD-3, AD-4). The departure ordering is checked against `freshEligible`; the left clause depends on the ruling above.

### IC-04 — Client adoption flow
- **Purpose**: pin the attempt, reconcile first, read the source entry, save the source proof, validate the seat profile, stage, send, screen, reconcile, promote on a verified `moved` only, and compare-delete, with the bearer kept out of every record. Also the deferred move at `start` with its own key and attempt (revised 2026-12-23, findings 1, 2, 6 and 8).
- **Relevant requirements**: FR-002, FR-005, FR-007, NFR-001, NFR-002
- **Affected surfaces**: `internal/cli/secrets.go`, `renew.go`, `bearers.go`, `launch_child.go`, `start_decision.go`, `seat_attempt.go`
- **Sequencing/depends-on**: IC-02, IC-03
- **Risks**: the pending-entry sweep and `initializeProfile` must keep kind `adoption`. Fault injection is needed at each step.
- (revised 2026-12-24 against slice 2 as built, PR #376) At `start` with a `source` mark, the CLI asks the server first with a check-only `seat.start` (`seat_attempt.go:407-420`) and follows `fresh`/`recover` through `refusedResume` (`start_decision.go:366-409`). It doesn't route departure itself. `initializeProfile` is now at `launch_child.go:161-181`.

### IC-05 — `seat add --conversation` and the FR-009 re-read
- **Purpose**: the command, its recipe and checkpoint steps, the workspace checks, the initial-refusal release, wake after acceptance, and the resume re-read plus `if_conversation` for every `seat add`.
- **Relevant requirements**: FR-001, FR-003, FR-008, FR-009
- **Affected surfaces**: `internal/install/seatadd.go`, `internal/cli/seat_add.go`, `internal/cli/join.go` (`workspaceReference`)
- **Sequencing/depends-on**: IC-04
- **Risks**: none beyond the recipe comparison.

### IC-06 — Docs, the secret scan and acceptance
- **Purpose**: help and guide text, the NFR-001 scan across every output, and the live Office4 acceptance.
- **Relevant requirements**: FR-010, NFR-001 to NFR-003, SC-001 to SC-003
- **Affected surfaces**: `internal/cli/help.go`, `docs/collaboration.md`, the test helpers for the scan, quickstart.md
- **Sequencing/depends-on**: IC-01 to IC-05
- **Risks**: the scan must cover the CLI attempt files at publication (settlement removes them, `cli/attempts.go:195-197`) and the server journal, not just the replies, and the post-join bearer as well as the two adoption bearers. Before first start, credentials are checked without an authenticated probe that could revive an away session (`membership/sessions.go:246-250`): a test helper checks each copy with `Authenticator.Lookup` in a read transaction.

## Known limits

- **KL-1** (revised 2026-12-23 after post-plan round 1, finding 4) While the mark is `seat`, removing the seat is refused until its first start, because the seat profile holds the only usable credential. If the marked session leaves or is removed first, the credential protects nothing, removal clears the mark, and the conversation needs a fresh start.
- **KL-2** A rollback from format 8 restores the pre-migration snapshot, which drops marks made since.
- **KL-3** An older client can't read a seat profile mid-adoption, because of the pending kind `adoption`.
- **KL-4** A failed subject lookup during reconciliation adds one lockout count, as `replayRenewal` does.
- **KL-5** A hand join that recorded no workspace reference is accepted with the existing `workspace_unverified` warning.
- **KL-6** `workspace_mismatch`'s next step names the session's workspace path only when the current directory matches its reference; otherwise it keeps a `--workspace` placeholder, because the bus stores only the reference (finding 9).
- **KL-7** (added 2026-12-23 after post-plan round 2, item 6; lead ruling m-9c75jzbbidsnefsw6atbafnrty, not fixed) A client upgraded between a legacy add's final `seat.configure` and its reply resends key 1 with `if_conversation`, and gets `retry_key_reused` if the old write committed (`internal/api/retry.go:64`).
- **KL-8** (fold-check, 2026-12-23) A lost reply followed by the hand session leaving reconciles first and reports `credential_missing` instead of reaching `fresh`. `attempt discard` clears it.
- **KL-9** (fold-check, 2026-12-23) Restoring an absent seat profile removes its directory under a lock file that lives inside it. That's fine on Linux (C-001), and may need rework for Windows.
- **KL-10** (revised 2026-12-24 against slice 2 as built, PR #376) After a fresh start on an adopted seat, the new launch's `seat.start` reply omits `disposition: "fresh"`, because `newStartDisposition` (`membership/seat_start.go:199-205`) looks only for sessions whose `seat` is S, and the hand session never had one. `identity_resumed: false` is still printed by `freshStart`.
- **KL-11** (revised 2026-12-24 against slice 2 as built, PR #376) A marked session whose agent's base is revoked would get slice 2's `fresh` or `recover` (`seat_join.go:130-149`) while it hasn't departed. The mark's pin refuses that with `state_conflict` (`seat status --seat S`), so the operator re-registers and adds a new seat. It needs a deliberate revocation, so it isn't normal operation.

## Project Structure

### Documentation (this mission)

```
kitty-specs/seat-adoption-01MAHM91/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/contract-deltas.md
└── checklists/requirements.md
```

### Source Code (repository root)

```
internal/
├── api/          # second-credential header, subject resolution (IC-02)
├── contract/     # header name (IC-02)
├── membership/   # seat.adopt, pending mark, resumeSeat selection (IC-03)
├── storage/      # format 8 (IC-03)
├── cli/          # adoption flow, staging, reconcile, start, help (IC-04, IC-06)
└── install/      # seat add --conversation, FR-009 re-read (IC-05)
docs/design/slice-4-contracts/   # schemas, surfaces, vectors (IC-01)
docs/design/slice-1-contracts/freeze.md   # D122 (IC-01)
```

**Structure Decision**: the existing single Go module. No new package.
