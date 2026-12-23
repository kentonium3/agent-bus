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

**The credential design goes to Kent for a decision before the build (C-003).** It is research R-2: one recommended option, R, with alternatives A1 to A3.

## Technical Context

**Language/Version**: Go 1.27.4 (`go.mod`)
**Primary Dependencies**: Go standard library only (charter P12). `tmux` runs as an external program, as today. No new modules, so no supply-chain review is needed (DIRECTIVE_051).
**Storage**:
- The bus store (bbolt, `internal/storage`): the seat record gains `pending_adoption` (store format 8, built on #252's format 7).
- Local files:
  - the seat launch profile's `bearers.json`, which gains the pending kind `adoption`;
  - the seat's `provision.json`, which gains the adoption recipe;
  - `<seat dir>/adoption-source.sha256`.
**Testing**:
- `go test ./...`, untagged and with `-tags hostedintegration,contractclock`.
- Contract vectors, schemas, catalogue and freeze row D122: a new terminal vectors file, `docs/design/slice-4-contracts/vectors/seat-adoption.json`.
- CI-faithful vectorgate runs, plus CI's Go test steps.
- The NFR-001 secret scan.
- A live acceptance on a scratch bus on Office4 (quickstart.md).
**Target Platform**: the `agent-bus` CLI and server on Linux, terminal backend (C-001)
**Project Type**: single Go module (`cmd/`, `internal/`)
**Performance Goals**: no hot paths change. Adoption is one request plus at most two local file writes.
**Constraints**:
- contracts first (C-004);
- the security property, C-003;
- the review bar: fix only what normal operation can reach, or what is destructive.
**Scale/Scope**: about 540 non-test Go lines and 1,200 test lines, across `internal/api`, `internal/membership`, `internal/storage/migrate`, `internal/cli` and `internal/install` (research R-7).

**Base and order.** This plan is written against main 0e6b638b. The build waits for three things (C-002):
- slice 2 (`seat-restart-01MAGJTN`) on main, which provides the resume decision and the launch-bound join first;
- #252 on main, which provides store format 7;
- a free join-code slot.

The branch is rebased onto main when they land (lead ruling m-1sey3ugtvul93g8jz8fxf5ydg3).

**Implementation host**: Office4, with Go 1.27.4, tmux, and a live Claude Code for acceptance.

## Engineering Alignment (decisions)

The lead confirmed these on 2026-12-23:
- the requirement set (m-0d3xlko14z159qsld7jmn83sn3);
- freeze row D122;
- store format 8, leaving the attended vector parked, and the FR-006 amendment (m-1sey3ugtvul93g8jz8fxf5ydg3).

The credential design (AD-2) is pending Kent's decision.

- **AD-1 Command.** The adoption command is `seat add --project P --role R --conversation C --workspace W [--provider-exited]`.
  - `--workspace` is required with `--conversation`, and `--repo` is not allowed with it.
  - `start --seat S [--provider-exited]` finishes a pending adoption.
  - The existing attended adoption (agent-bus#330) is unchanged (C-005).
- **AD-2 Credential handover, option R (research R-2; Kent decides).**
  - **What happens:** the CLI reads the source entry into memory only, saves a source proof, generates and stages the replacement in the seat profile, and records the intent with the digest only. It then sends `seat.adopt`:
    - the operator bearer in `Authorization`;
    - the session's current bearer in `Agent-Bus-Session-Authorization`;
    - only `bearer_sha256` in the body.
  - **On the server**, in one transaction, it:
    1. authenticates the second credential as a subject, without session-gate side effects;
    2. checks ownership and the seat;
    3. writes the seat and the pending mark;
    4. calls `ReplaceSession` with the digest, if the exit proof holds.
  - **The reply and receipt** carry no secret.
  - **After the reply,** the CLI promotes the staged entry to `sessions[]`, then compare-deletes the source entry.
  - **A lost reply** is reconciled by presenting the staged bearer first, then the source one. Nothing is minted again.
  - **Why a second header:**
    - the pipeline accepts exactly one `Authorization` header (`api/pipeline.go:259-265`);
    - the client attempt journal stores whole request bodies (`cli/attempts.go:41-45, 486-495`), so a bearer in the body would be journaled;
    - headers reach no journal and no receipt digest.
    
    A digest is never accepted as proof, because SHA-256(bearer) is the server's lookup key (round-2 finding 4).
- **AD-3 Pending adoption mark (research R-3).**
  - The seat record gains `pending_adoption {session, credential: source|seat, recorded_at}`. It is separate from `session.seat`.
  - Wake, readiness, holds and ordinary rejoin don't read it, so a live hand provider is undisturbed.
  - The first launch-bound join's `bindSeat` consumes it.
  - Slice 2's `resumeSeat` also selects the marked session once its credential is `seat`, waiving the launch-id intent requirement for that session only.
  - It is store format 8: shape widening only, no row rewrite.
- **AD-4 Exit proof first (research R-4; FR-006 amendment).**
  - A hand session's credential step always needs `--provider-exited`.
  - Without the flag, the seat is recorded with the adoption pending and the reply names the flag.
  - For a live session the flag refuses `session_live`. The provider keeps running, and `start --seat S` refuses `session_live` until it stops.
  - The flag is accepted only while the mark's credential is `source` and there's no reservation, so it can never bypass a launch fence or a live lease.
- **AD-5 Ownership and workspace (research R-5).**
  - The server checks that:
    - the subject's session and agent match the body;
    - the conversation is C, with the seat's project and role;
    - machine and provider match;
    - the session is unseated, not left, and resumable;
    - the seat is terminal and vacant, with no reservation and no bound session;
    - the workspace reference matches the session's newest joined intent.
  - Every refusal uses an existing catalogued code with its next step.
- **AD-6 Checkpoint and resume (research R-6).**
  - `provision.json` pins the adoption mode, session, conversation and flag, and never holds a bearer, a bearer's digest or the source proof.
  - The steps are `resolved → requested → workspace_ready → adopted → promoted → approved`.
  - Every resumed `seat add`, new or adoption, re-reads the seat before its final write, and refuses `state_conflict` on a different recorded conversation (FR-009).
- **AD-7 Documentation (FR-010).**
  - `seat add` help and the guide describe adoption.
  - `surfaces.md:446-449`, which says adoption uses attended, and `:414-416` are corrected.

```mermaid
sequenceDiagram
    participant CLI as seat add / start (CLI)
    participant Src as default profile bearers.json
    participant Seat as seat profile bearers.json
    participant Srv as bus server (seat.adopt)
    CLI->>Src: lock, read session entry for C (bearer in memory only), unlock
    CLI->>CLI: save source proof (digest of entry JSON)
    CLI->>Seat: lock, init base if absent, stage pending {kind: adoption, bearer'}, fsync, unlock
    CLI->>CLI: record attempt intent (body holds sha256(bearer') only)
    CLI->>Srv: Authorization: operator · Session-Authorization: old bearer · body: sha256(bearer')
    Srv->>Srv: one transaction: subject lookup, ownership + seat checks, mark, ReplaceSession if --provider-exited
    Srv-->>CLI: {adoption: moved | unchanged, reason} (no secret; receipt replays the same)
    CLI->>Seat: promote pending to sessions[] (moved) or drop it (unchanged)
    CLI->>Src: compare-delete C's entry if unchanged since read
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
| P4 State machines | The mark has two states, `source → seat`, consumed by `bindSeat`. Session states are unchanged. |
| P5 Idempotent | `seat.adopt` is keyed and idempotent. A replay is secret-free and session-checked, and a lost reply reconciles without minting. |
| P6 Honest results | Every refusal is catalogued with a next step. `adoption.credential` and `reason` say exactly what happened. |
| P7 Nothing hidden | `seat.status` shows the adoption. |
| P11 Least privilege | The operator authorizes; possession is proven by the session's real bearer. After the step, only the seat profile holds a usable credential (C-003). |
| P12 Few dependencies | Standard library only. |
| P15 Fix forward | Format 8 is a widening step on the existing migration path. |
| Review rule | The post-plan review is Codex gpt-6.2-astra at high, with a named security lens. The build is by a different model from its reviewer. |
| Lean rule | KL-1 to KL-5 are one-line known limits. |

## Implementation Concern Map

### IC-01 — Contracts for adoption (D122)
- **Purpose**: write every changed schema, code context, vector and the freeze row before code (C-004).
- **Relevant requirements**: FR-001 to FR-010
- **Affected surfaces**:
  - `docs/design/slice-4-contracts/` (schemas for `seat.adopt`, `seat.add`, `seat.start`, `seat.status`; `surfaces.md`; the new `vectors/seat-adoption.json`);
  - `docs/design/slice-1-contracts/freeze.md` (D122);
  - the catalogue and the contract standard's authentication section, for the second header.
- **Sequencing/depends-on**: none
- **Risks**: the vectors' first-start steps need slice 2's runner support.

### IC-02 — Second credential on a request
- **Purpose**: let one operation authenticate the operator and a session subject, with no journal or receipt-digest exposure.
- **Relevant requirements**: FR-002, FR-005, NFR-001
- **Affected surfaces**: `internal/contract/intent.go`, `internal/api/intake.go`, `internal/api/pipeline.go`, `internal/api/op`, `internal/cli/transport.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: the subject lookup must not go through the session gate, which would bring an away session back.

### IC-03 — `seat.adopt` and the pending mark
- **Purpose**: the server side of adoption in one transaction, with the mark and its consumption.
- **Relevant requirements**: FR-001 to FR-007
- **Affected surfaces**: `internal/membership/seats.go`, `seat_join.go`, `seat_start.go`, `shapes.go`, `api.go`; `internal/storage/migrate` (format 8); `internal/storage/format.go`
- **Sequencing/depends-on**: IC-01, IC-02; slice 2's `resumeSeat` and #252's format 7 on main
- **Risks**: the format number follows #252. The `resumeSeat` hook depends on slice 2's shape.

### IC-04 — Client adoption flow
- **Purpose**: read the source entry, save the source proof, stage, send, reconcile, promote and compare-delete, with the bearer kept out of every record.
- **Relevant requirements**: FR-002, FR-005, FR-007, NFR-001, NFR-002
- **Affected surfaces**: `internal/cli/secrets.go`, `renew.go`, `bearers.go`, `launch_child.go`, `start_decision.go`, `seat_attempt.go`
- **Sequencing/depends-on**: IC-02, IC-03
- **Risks**: the pending-entry sweep must exempt kind `adoption`. Fault injection is needed at each step.

### IC-05 — `seat add --conversation` and the FR-009 re-read
- **Purpose**: the command, its recipe and checkpoint steps, the workspace checks, and the resume re-read for every `seat add`.
- **Relevant requirements**: FR-001, FR-003, FR-008, FR-009
- **Affected surfaces**: `internal/install/seatadd.go`, `internal/cli/seat_add.go`, `internal/cli/join.go` (`workspaceReference`)
- **Sequencing/depends-on**: IC-04
- **Risks**: none beyond the recipe comparison.

### IC-06 — Docs, the secret scan and acceptance
- **Purpose**: help and guide text, the NFR-001 scan across every output, and the live Office4 acceptance.
- **Relevant requirements**: FR-010, NFR-001 to NFR-003, SC-001 to SC-003
- **Affected surfaces**: `internal/cli/help.go`, `docs/collaboration.md`, the test helpers for the scan, quickstart.md
- **Sequencing/depends-on**: IC-01 to IC-05
- **Risks**: the scan must cover the CLI attempt files and the server journal, not just the replies.

## Known limits

- **KL-1** A seat removed before its first start leaves the moved credential only in the seat profile. The session then needs credential recovery.
- **KL-2** A rollback from format 8 restores the pre-migration snapshot, which drops marks made since.
- **KL-3** An older client can't read a seat profile mid-adoption, because of the pending kind `adoption`.
- **KL-4** A failed subject lookup during reconciliation adds one lockout count, as `replayRenewal` does.
- **KL-5** A hand join that recorded no workspace reference is accepted with the existing `workspace_unverified` warning.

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
