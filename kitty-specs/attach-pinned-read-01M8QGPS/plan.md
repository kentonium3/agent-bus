# Implementation Plan: Attach resumes reliably via a pinned read of the caller's own waiting intent

**Branch**: `kitty/mission-attach-pinned-read-01M8QGPS` → target `fix/attach-pinned-read` → PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)
**Input**: agent-bus #62; lead ruling 2026-12-01 00:39Z (option A, three conditions). Built on S2 (#63, `fix/approval-scope` 5fb9e04); line numbers below are from that branch and are re-checked after the main merge (C-003). Reference only (not merged): S2 commits `ef12cb0`, `1394d28` and the focused review `~/agent-bus-work/da71c6be/p1fix/s2/focused-review.md`.

## Summary

The server answers a pinned read with no choice, of the caller's own newest waiting intent, with the re-evaluated pending-join result. Attach pins every read once an intent id is known, adopting the newer intent the server names, and at startup. Three WPs; WP03 proves the running-attach behaviour against the real server over test TLS.

## Technical Context

**Language/Version**: Go 1.27.4, standard library.
**Primary Dependencies**: none added.
**Storage**: none changed.
**Testing**: `go test ./...` (including new real-server HTTP tests in `internal/api`), vet (3 OS), gofmt, hygiene, contract validate, managed vectorgates `--select all-ci --require-zero-gaps` (slice-1, slice-5), `TestSizeGate`.
**Target Platform**: Linux, macOS, Windows.
**Project Type**: single Go module.
**Performance Goals**: at most one pinned read per waiting attach per heartbeat (NFR-003).
**Constraints**: C-001..C-004; no new route; membership gate set by the lead from the measured size.
**Scale/Scope**: 3 WPs.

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

1. **Server (membership `join.go` `join`; post-plan B1)**: the richer answer applies only when ALL hold: `body.FromIntent != ""` and `body.Choice == ""`; the principal is a **base** whose credential id equals the named intent's base; the intent's `Session == nil` (not a continuity intent); `BearerSHA256` equals the intent's prospective hash; the named id is the **exact newest** intent across all of that agent's records for the conversation (terminal ones included); the state is `awaiting_acknowledgement` or `awaiting_approval`; and, if `body.WorkspaceRef` is supplied and differs from the intent's recorded reference, the existing `choiceConflict` refusal is kept (never display or mint against another clone's mapping). Then return `s.pendingJoinResult(c, newest)` (it refreshes the effective policy and digest, rechecks the grant and regenerates the role-qualified choices; both waiting results are HTTP 200 `ok`). Never call `newJoin` on this path. Every other pinned read keeps today's path: another base (`not_found`, no data), an older id (the newest intent's choices without policy), an own-newest pin with a different hash, a session principal, a choice present, `available`/`offered`/`choosing_workspace`.
2. **Wake (`supervisor.go`) and CLI support (post-plan B2, notes)**:
   - Once an intent id is known, every attach read is `pollJoin(id)` with a fresh retry key per heartbeat (a retained transport attempt reuses its own body and key); `AttachJoin(scope)` only when no intent id is known, and before each fresh retry of an initially unpinned request wake re-checks local intent and session (another CLI may have published B during backoff).
   - **Pin handoff (B2, round 2): the server's newest intent is authoritative.** The CLI's pending entries cannot order A and B (preparation appends, success updates in place, a concurrent poll can append a later copy of A). So wake never infers precedence from the local list. A pinned read of A whose answer names a newer intent B (`choice_required` or `state_conflict` carrying B's intent view) makes wake look up B's **exact** local candidate by conversation, intent id and predecessor (CLI helper); once found, wake adopts B and never re-pins an older id for the rest of the run. Until B's candidate exists locally, wake keeps polling A pinned (no scoped fallback). At restart, wake pins the id from local state; if that is A, the server's answer names B and the same adoption runs, so restart self-corrects without any local ordering. Existing stores holding both A and B work the same way. A verified superseded candidate is retired per the frozen contract (surfaces ~1318); candidates referenced by unresolved attempts are kept. Tests check both id and hash (a selection can reuse A's prospective bearer). The two-poll test is kept, and a new ordering test holds the selection's **response after the server commits B**, lets an A poll see B before the CLI records it, releases the response, and asserts every later attach read stays on B, including after restart with the older entry present.
   - Authentication: with no local session, the Authorization header is the base bearer and the body carries the pending bearer's hash (recovered by conversation, intent id and predecessor), which works at startup with a persisted candidate and a stale scope (P2).
   - Presentation: `ok` + `awaiting_acknowledgement` with policy presents once per (intent id, digest), keeping the nonce when unchanged; `awaiting_approval` waits at heartbeat cadence; menus once per change at the one-second cadence; `cancelled`: the frozen one-time fresh join after a **startup** poll confirms cancellation and the CLI removed the candidate is kept and marked in the recorder; a stored session takes precedence over a pending intent (continuity and `continuityWait` unchanged).
   - Concurrent mint: on `state_conflict`, `forbidden/base`, or `choice_required` carrying a `joined` intent view and no session (acknowledgement removed B's candidate between bearer selection and lookup) from a poll racing a mint, reconcile against the durable local session (retry the local read until the CLI publishes or a bound passes), retain the matching nonce, and keep local mint detection independent of the network heartbeat.
   - Remove the S2 `menuReply` re-entry into a scoped join.
3. **Tests (post-plan B3)**:
   - **Acceptance (after WP02)**: in `internal/api`, serve the wired real handler over test TLS and drive `wake.Main` through MCP with an isolated real CLI (`internal/wake/attach.go` entry). Record the actual pins; wait through repeated heartbeats; acknowledge with the single displayed nonce; observe mint and readiness. Fixture: advance the clock between creating A and B; give the test role `observe` and require the server to accept `wake_readiness=ready` for the minted session after acknowledgement with the single displayed nonce. Cases: (a) B1: re-evaluation demotes, operator approves with the role, attach presents once, mint; (b) FR-008: the requirement drops while attach waits pinned (S2 already handled the unpinned case, so require repeated attach reads pinned to the original id with fresh keys across republication, not just the mint), attach presents once, mint; (c) start attach before the slot loss; the refused acknowledgement returns the original intent to the menu while local scope is stale; attach displays that menu and the offer; the offer is accepted on the original id and the original grant is consumed; no new intent; (d) role selection hands the pin to B; (e) restart with a stored intent and a NONEMPTY stale project and role: first read pinned (the base only pins when the project is empty). Revert server and wake independently; each case fails on at least one revert.
   - **Server unit and vectors (WP01)**: own-newest waiting read returns the pending result; negatives: a base bearer on a continuity intent, a gone-session bearer on a fresh intent, another base with the same conversation text and the target's correct hash (`not_found`, no data), an older id (newest's choices, no policy), an own-newest pin with a different unused hash (old choice response), a continuity intent, a changed-clone `workspace_ref` (`choiceConflict`). Advance the fixture clock between creations.
   - **Wake unit**: fakes mirror the real server for every state used (checked against the acceptance cases); a recorder that distinguishes attach reads from the agent's own role-selection command and asserts no unpinned attach read once an intent id is known.
4. **Contract (post-plan B4)**: slice-1 `surfaces.md` (the pinned read for one's own newest waiting intent; attach pinning; the resume rule ~630, ~1524); freeze row (next free); the three S2 HTTP twins that read the caller's own newest waiting id and expect `409 choice_required` change: `join-approval-required-read-http` step 4, `join-approval-required-ack-http` step 4, `prj-approve-stale-role-http` step 13 now expect `200 ok` with the approval choices and null policy/session; to keep their evidence that the transition persisted, each asserts the stored record's state and cleared `presented_digest` (the public view omits it) before that read (or keeps a separate non-mutating observation); narrow frozen-field exceptions; `TestRefreshStoredApprovalChoices/stale menu` updated. New vectors: own-newest waiting read after approval (policy); after the requirement drops; slot loss pinned read keeps the menu and creates no intent; the negatives above. Genuine stale-id vectors `join-stale-choice` and `join-stale-awaiting-ack` already pin the older-id behaviour.

## Work package design

| WP | Scope | Depends on | Lane |
|---|---|---|---|
| WP01 | Server pinned read (alignment 1), server unit tests and negatives, contract text, freeze row, the three changed S2 twin steps with exact exceptions, new vectors (alignment 4). | none | a |
| WP02 | Wake pinning, pin handoff, concurrent-mint reconciliation, CLI newest-candidate support (alignment 2), wake unit tests. | WP01 | a |
| WP03 | Acceptance tests in `internal/api` driving a real running attach over test TLS (alignment 3, acceptance), with independent server and wake revert evidence. | WP02 | a |

## Size budget

After the post-plan review (lead rule); the lead sets the gates from the measurement:

| Component | Now (main 7e40c52) | Estimate | Projected / gate |
|---|---|---|---|
| membership | 3,165 | +10 to +25 | 3,175-3,190 / 3,250 (lead 00:52Z) |
| wake | 979 | +25 to +60 | / 1,900 |
| cli | 4,153 | +10 to +30 (exact-candidate lookup; no durable sequencing needed after round 2) | 4,163-4,183 / 4,250 (lead 00:52Z) |
| contract | 1,117 | +0 Go | / 1,150 |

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

## Post-plan review disposition

### Round 1 (Codex gpt-6.2-astra, max, read-only, 2026-12-01): NOT READY
Report: `~/agent-bus-work/da71c6be/p1fix/p62/postplan-r1.md`. Option A kept.
- B1 (server shortcut bypassed ownership, continuity and workspace checks): alignment 1.
- B2 (pin handoff on role selection): alignment 2.
- B3 (recorder HTTP tests cannot observe attach): alignment 3, WP03 drives a real attach over test TLS.
- B4 (three S2 twins change; persistence evidence): alignment 4.
- Notes (server behaviour, negatives, startup and retries, cancellation and continuity, concurrent mint): folded.

### Round 2 (Codex gpt-6.2-astra, max, read-only; the last): NOT READY, B1/B3/B4 closed
Report: `~/agent-bus-work/da71c6be/p1fix/p62/postplan-r2.md`.
- B2 (local entries cannot order A and B): the server's newest intent is authoritative; adopt B by exact candidate lookup when the server names it; never re-pin older; restart self-corrects (alignment 2), with the response-after-commit ordering test.
- Notes folded: per-case base failures for WP03, fixture (clock, `observe` role, readiness), the third concurrent-mint outcome, the two principal-direction negatives, `presented_digest` from the stored record, WP count, gates (lead 00:52Z: cli 4,250, membership 3,250; rows land in the first WP that would cross, plus the freeze recalibration line).
