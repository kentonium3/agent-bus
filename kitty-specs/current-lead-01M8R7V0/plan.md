# Implementation Plan: One current-lead predicate for every lead-only path

**Branch**: `kitty/mission-current-lead-01M8R7V0` → target `fix/current-lead` → PR to `main` | **Date**: 2026-12-01 | **Spec**: [spec.md](spec.md)
**Input**: agent-bus #50, with the lead ruling of 07:24Z. The base is main 5cde97b. Main is merged in again after #72, before tasks.

## Summary

Membership gains `CurrentLead(tx, sessionID, project, at) (bool, error)`. It is true only when the session is live, unexpired and stored as `lead` in that project, and `Policies.Role(project, "lead")` reports the role as published. Every lead-only path calls it:

- `offer.go`: the R2-5 inline check is replaced by the predicate.
- `LiveLeadAt`: selects the first live, unexpired, stored-lead session only while `lead` is published.
- The messaging sites, through their `Members` dependency. Messaging does not consult `Policy` for this, so the rule lives in one place.

## Technical Context

**Language/Version**: Go 1.27.4. **Dependencies**: none added. **Storage**: unchanged (read-only checks).
**Testing**: `go test ./...`, vet on 3 OS, gofmt, hygiene, validate for slices 1 and 5, both managed vectorgates with `--secondary-bin`, TestSizeGate, and `TestFreezeRows` with `-update-freeze-rows` for the new row.
**Constraints**: C-001..C-003. **Scale/Scope**: about 2 WPs.

## Charter Check

| Rule | How met |
|---|---|
| P3 One writer / owner | Membership owns the predicate. Messaging and manager call it through their existing interfaces. |
| P11 Least privilege | A removed role grants no lead authority anywhere. |
| P2 Contracts first | The surfaces text, the freeze row and the vectors land with the code. |

No violations.

## Engineering Alignment (ruled)

1. **The predicate**, in `internal/membership`. It is one function, and `offerCaller` delegates to it. The refusal data stays `{"capability": "lead"}`.
2. **`LiveLeadAt`** (`presence.go:160`) applies the published-role check once per call. If `lead` is not published, it returns no lead. Selection among multiple stored leads keeps today's order.
3. **Messaging sites**, listed with what the plan review must establish:
   - `obligations.go:67`, the `view=requested` current-lead branch. It is ungated, so it uses the predicate. A removed lead sees only its own requests.
   - `plan.go:42`, `message.plan` with `assign_work`. Is it gated? It uses the predicate.
   - `work.go:64` (work.assign, grant `assign`), `work.go:402` (work.cancel's current-lead branch, grant `assign`) and `reconcile.go:51` (grant `reconcile`). The pipeline grant check (`api/pipeline.go:284,307`) reads `SessionGate.Grants`, which is `membership/sessions.go:214`. That returns `[]` when `sessionPolicy` is not ok. **Proof needed**: does `sessionPolicy` return not-ok for a stored role that is no longer published? If yes, these sites are already refused by the grant check. They still switch to the predicate (one implementation, C-001), and a Go test per site proves the removed-lead refusal. No vector is needed (lead ruling).
   - `membership/acknowledge.go:215`, the redelivery trigger on lead arrival. Arrival requires a published role, so the plan review confirms it either uses the predicate or is unreachable for a removed role.
4. **Messaging's interface**: `Members` gains `CurrentLead(tx, sessionID, project, at)`, and the api wiring adapts it. The fakes in `messaging/helpers_test.go` implement it.
5. **Single-implementation guard**: a Go test (in buildgate or the gates package) that fails if a production `.go` file outside membership's predicate compares a role to the literal `"lead"`. The explicitly listed allowances are the predicate itself, and the join and mint paths, which choose a role rather than check lead authority.
6. **Contract**:
   - surfaces.md defines "current lead" once (live, unexpired, stored role `lead`, `lead` published) and points each lead-only path at it.
   - The alert section says held alerts deliver on the next lead mint or continuity rejoin; republishing `lead` alone delivers nothing (ruling (a)).
   - A freeze row: the next free number after #72 (D42 if #72 takes D41), with the pins regenerated.
7. **Vectors**, HTTP-only, run in all-ci:
   - a removed lead and `work.read?view=requested` with a departed requester's obligation, which is hidden;
   - the same fixture with `lead` republished, where it is visible again with no rejoin;
   - an alert raised after `lead` is removed: held, with no message to the old lead. Then a new lead mint delivers it.
   Grant-gated sites get Go tests only.

## Work package design

| WP | Scope | Lane |
|---|---|---|
| WP01 | The predicate, the `offer.go` delegation, `LiveLeadAt`, the alert vectors and the acknowledge-trigger check | a |
| WP02 | The messaging sites, the `Members` interface plus the api wiring, the requested-view vectors, the single-implementation guard, and the surfaces and freeze text | b, depends on WP01 |

## Size budget

Estimated after the post-plan review. Baselines on main 5cde97b: membership 3,306/3,350 (44 lines of headroom, which is the risk), messaging (measure it), api 1,690/1,750.

## Implementation Concern Map

### IC-01 — Predicate and alert routing
- **Purpose**: FR-001, FR-003, FR-005, FR-006.
- **Relevant requirements**: FR-001, FR-003, FR-005, FR-006.
- **Affected surfaces**: `internal/membership` (offer.go, presence.go, acknowledge.go), manager vectors.
- **Sequencing/depends-on**: none.
- **Risks**: the membership size gate (44 lines of headroom).

### IC-02 — Messaging sites and guard
- **Purpose**: FR-002, FR-004.
- **Relevant requirements**: FR-002, FR-004.
- **Affected surfaces**: `internal/messaging`, `internal/api/wire.go`, a gates test, the contract docs.
- **Sequencing/depends-on**: IC-01.
- **Risks**: the grant-path proof for sites 3-5, and the guard's allowance list.
