# Implementation Plan: Attach resumes reliably via a pinned read of the caller's own waiting intent

**Branch**: `kitty/mission-attach-pinned-read-01M8QGPS` → target `fix/attach-pinned-read` → PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)
**Input**: agent-bus #62; lead ruling 2026-12-01 00:39Z (option A, three conditions). Built on S2 (#63, `fix/approval-scope` 5fb9e04); line numbers below are from that branch and are re-checked after the main merge (C-003). Reference only (not merged): S2 commits `ef12cb0`, `1394d28` and the focused review `~/agent-bus-work/da71c6be/p1fix/s2/focused-review.md`.

## Summary

The server answers a pinned read with no choice, of the caller's own newest waiting intent, with the re-evaluated pending-join result. Attach pins every read once an intent id is known (following local id changes, and at startup). Real-server HTTP tests prove the running-attach behaviour.

## Technical Context

**Language/Version**: Go 1.27.4, standard library.
**Primary Dependencies**: none added.
**Storage**: none changed.
**Testing**: `go test ./...` (including new real-server HTTP tests in `internal/api`), vet (3 OS), gofmt, hygiene, contract validate, managed vectorgates `--select all-ci --require-zero-gaps` (slice-1, slice-5), `TestSizeGate`.
**Target Platform**: Linux, macOS, Windows.
**Project Type**: single Go module.
**Performance Goals**: at most one pinned read per waiting attach per heartbeat (NFR-003).
**Constraints**: C-001..C-004; no new route; membership gate set by the lead from the measured size.
**Scale/Scope**: 2 WPs.

## Charter Check

| Rule | How met |
|---|---|
| P2 Contracts first | The pinned-read rule, a freeze row and vectors (positive and negative) land in the same PR. |
| P4 Explicit state machines | No new states; the read is side-effect free except S2's existing re-evaluation transitions. |
| P6 Honest results | Attach no longer reports stale state while the server has moved. |
| P11 Least privilege | Only the caller's own newest intent gets the richer answer; others keep today's answer (FR-002). |
| Lean rule | No new route (option B rejected); client-only guards rejected (S2 attempts). |

No violation.

## Engineering Alignment (ruled)

1. **Server (membership `join.go` `join`)**: before `checkMenuAnswer`, when `body.FromIntent != ""`, `body.Choice == ""`, the named intent is the caller's newest intent (base principal: its base matches, as the existing check enforces; the pending bearer hash matches `body.BearerSHA256`), and its state is `awaiting_acknowledgement` or `awaiting_approval`: return `s.pendingJoinResult(c, newest)` (S2's re-evaluation runs there). Never call `newJoin` on this path. All other pinned reads (other caller, non-newest intent, any other state, a choice present) keep today's path unchanged. A scope that is absent on the intent (slot loss) is not in a waiting state, so it keeps today's menu answer.
2. **Wake (`supervisor.go`)**:
   - `pollIntent` is set whenever an intent id is known: from local state at startup (`state.Intent`), from every reply that names the intent, and updated when local state shows a new intent id (P3).
   - In every state, once `pollIntent` is set, the read is `pollJoin(pollIntent)`; `AttachJoin(scope)` is used only when no intent id is known (a fresh join).
   - A pinned read answering `ok` with `awaiting_acknowledgement` and a policy presents instructions once per (intent id, digest) and keeps the nonce when unchanged; `awaiting_approval` waits; `available`, `offered`, `choosing_workspace` show the menu once per change; `joined` and `cancelled` as today.
   - Read cadence: heartbeat while waiting for approval or acknowledgement, the existing one-second poll for menus.
   - Remove the S2 `menuReply` re-entry into a scoped join (the `pollIntent = ""` after a waiting menu reply).
3. **Tests**:
   - Real-server HTTP tests in `internal/api` (C-001): (a) re-evaluation demotes a waiting intent; the operator approves with the role; a pinned read returns the policy; acknowledgement mints; (b) a waiting intent's approval requirement drops; a pinned read returns `awaiting_acknowledgement` with the policy; (c) slot loss then pinned reads return the menu and create no intent; a same-scope offer is accepted on the original id and reuses the grant; (d) a pinned read of another base's intent and of a non-newest intent keep today's answers. These drive the wire (a running attach end-to-end where the harness allows; otherwise the exact request sequence attach sends).
   - Wake tests whose fakes mirror the real server's answers for every state used (checked against (a)-(d)): running attach through approval; requirement drop; slot loss; role selection (new local intent id followed); restart with a stored intent and stale scope (first read pinned); a recorder asserting no unpinned join once an intent id is known.
   - Each positive test fails on the base (revert-tested).
4. **Contract**: slice-1 `surfaces.md` (the pinned read for one's own newest waiting intent; attach pins reads once an intent is known); freeze row (next free at integration); vectors: pinned read after approval returns the policy; pinned read after the requirement drops; slot loss pinned read keeps the menu and creates no intent; negative: another caller's intent and a non-newest intent keep today's answer. New ids pinned first; pending-snapshot updates only for store-bearing vectors.

## Work package design

| WP | Scope | Depends on | Lane |
|---|---|---|---|
| WP01 | Server pinned read (alignment 1), real-server HTTP tests (3a-3d), contract text, freeze row, vectors (alignment 4). | none | a |
| WP02 | Wake pinning (alignment 2) and wake tests (3, wake part). | WP01 | a |

## Size budget

Estimated after the post-plan review (lead rule); the lead sets the membership gate from the measurement.

## Implementation Concern Map

### IC-01 — Server pinned read
- **Purpose**: P1, P4.
- **Relevant requirements**: FR-001, FR-002, FR-005, FR-006.
- **Affected surfaces**: `internal/membership/join.go`, `internal/api` tests, slice-1 contract.
- **Sequencing/depends-on**: none.
- **Risks**: membership size; ownership check strength.

### IC-02 — Attach pinning
- **Purpose**: P1, P2, P3.
- **Relevant requirements**: FR-003, FR-004.
- **Affected surfaces**: `internal/wake/supervisor.go`, wake tests.
- **Sequencing/depends-on**: IC-01.
- **Risks**: fake fidelity (mitigated by the HTTP tests and by checking fakes against them).

## Risks

- Previous attach fixes opened new holes; the HTTP tests and the no-unpinned-join recorder are the guard.
