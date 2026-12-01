# Mission Specification: Republication notice episodes (R1-23)

**Mission Branch**: minted at create, landing on `fix/notice-episodes` (cut from `main` at 1f523809), then one PR to `main`
**Created**: 2026-12-01
**Status**: Draft
**Input**: The lead's request of 2026-12-01 01:45Z (S3 from worker B's handover), the lead's rulings of 2026-11-30 19:36Z (R1-23: option (b), one notice per staleness) and 19:44Z (Q1: an episode ends when the effective digest equals the acknowledged digest again), and the governance post-plan review findings carried in the handover.

## Intent Summary (confirmed)

Brief-intake mode: the rulings and the handover are the brief. The operator is not asked in session, by standing rule.

- **Primary actor:** the bus operator, who republishes project policy; the agent sessions that must acknowledge changed instructions.
- **Trigger:** a committed governance republication, including an identical one.
- **Outcome:**
  - Every live session whose acknowledged digest differs from its effective digest is marked stale and receives exactly ONE `instruction_changed` notice per staleness episode.
  - An episode ends when the effective digest equals the acknowledged digest again: the session re-acknowledged, or the policy returned to the acknowledged digest.
  - A later change then starts a new episode with a new notice. So A, B, A, C notifies at B and at C.
- **Invariant:** standing comes from the effective digest; notice delivery is deduplicated by the persisted stale mark. A notice and its mark are written in the same transaction. At each publication a session is notified when its mark is newly set, OR when its outgoing (pre-publish) effective digest equalled its acknowledgement, because that episode ended between publications (for example an exception expired). Expiry itself owes no notice.
- **Boundary:** gated writes keep their order. A missing grant answers `forbidden` first; otherwise a stale session answers `acknowledgement_required`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An identical republication reaches a missed session (Priority: P1)

**Acceptance Scenarios**:
1. **Given** a live session that acknowledged A, whose applicable exception then expired (so its effective digest changed without any publish), **When** the operator republishes the identical policy, **Then** the session is marked stale and receives exactly one notice.
2. **Given** the same state, **When** the identical policy is republished a second time with a fresh key, **Then** there is no second notice.
3. **Given** a session whose lease lapsed at the first publication of B (so it was skipped then), **When** it recovers and an identical B is republished, **Then** it receives one notice.

### User Story 2 - Episodes end and restart (Priority: P1)

**Acceptance Scenarios**:
1. **Given** a session that acknowledged A, **When** the policy goes to B, then back to A, then to C, **Then** it is notified at B and at C, and not at the return to A.
2. **Given** a stale session that re-acknowledges, **When** the policy changes again, **Then** it gets a new notice.

### User Story 3 - Removed roles and restored bases stay consistent (Priority: P2)

**Acceptance Scenarios**:
1. **Given** a session whose role was removed, **When** the policy is republished repeatedly, **Then** its removed-role digest is consistent across publications, and it is notified once.
2. **Given** an identical republication after a restore that reactivates a base-scoped allow, **When** the base's effective digest changes, **Then** the session is notified. A retained base deny with an unchanged effective digest produces no notice.

### Edge Cases

- A session that is gone or lease-lapsed at publication isn't notified then. Its stored standing stays derived from digests, and it is notified at the next committed republication while live, if still stale AND this episode has not already been notified.
- Gone-session continuity at an equal digest ends the episode (the mark is reconciled), so a later change notifies again.
- A republication that changes nothing for a session (its effective digest equals its acknowledgement) produces no notice and clears any stale episode.
- Key reuse and rollback of a publication don't double-notify.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Evaluate every republication | As an operator, I want every committed republication (revision > 0), including an identical one, to compare each live session's acknowledged digest with its effective digest. The identical-publication shortcut is removed; the restore-generation handling in EffectivePolicy is kept. | High | Open | [build] | no — the expired-exception vector misses the notice today |
| FR-002 | One notice per episode | As an operator, I want a session notified only when its stale mark is newly set, in the same transaction as the notice; an already-stale session gets no second notice. | High | Open | [build] | no — gov-republish-key-reuse expects two notices today |
| FR-003 | Episode end | As an operator, I want the stale mark cleared when a session's effective digest equals its acknowledged digest again (re-acknowledged, or the policy returned), so a later change notifies again. | High | Open | [build] | no — the A, B, A, C vector |
| FR-004 | Removed-role digest | As an operator, I want the removed-role digest consistent across repeated publications, so a session without a role is compared, not skipped. | Medium | Open | [build] | no — the repeated-removal test |
| FR-005 | Contract text | As a reader, I want surfaces.md (the governance publication and gated-write paragraphs) to state one notice per staleness episode and its end. The stale mark only deduplicates notices; standing and the write gate compare digests, so a granted write can answer `acknowledgement_required` right after an expiry even when the mark reads current. | Medium | Open | [build] | no |
| FR-006 | Frozen vector amendment | As a maintainer, I want gov-republish-key-reuse amended to one notice without an acknowledgement in between, keeping its key-reuse, revision and rollback assertions, with a freeze row and a narrow exception. | High | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size | governance and membership stay within their gates (governance 1,600, membership 3,200); report the measured numbers. | Maintainability | High | Open |
| NFR-002 | No regression | Every slice-1 and slice-5 vector passes with `--require-zero-gaps` (with --secondary-bin); `go test ./...` passes; gofmt is clean. | Reliability | High | Open |
| NFR-003 | 3-OS CI | Green on Linux, macOS and Windows. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Rulings | R1-23 (b), and Q1: an episode ends when the effective digest equals the acknowledged digest again. | Business | High | Open |
| C-002 | Public repo | No secrets, tokens, token paths, tailnet names or IPs. | Regulatory | High | Open |
| C-003 | Freeze row | The next free row at merge. | Technical | High | Open |

## Success Criteria *(mandatory)*

- **SC-001**: In the expired-exception scenario, an identical republication twice produces exactly 1 notice — [build] · no-op passable: no
- **SC-002**: A, B, A, C produces exactly 2 notices (at B and C) — [build] · no-op passable: no
- **SC-003**: 0 previously passing vectors fail, other than the amended frozen vector — [ratchet] · no-op passable: yes

## Assumptions

- Derived standing (S1) already reads the digests; this mission changes notice delivery and the persisted mark's lifecycle, not standing derivation.

## Post-merge amendment (2026-12-01, lead ruling (a), 02:42Z)

The post-merge review found that inferring episodes at publication misses notices across two expiries, and across a lease lapse. The lead replaced the Q1 episode mechanism (C-001; the Invariant above; FR-002 and FR-003 as worded): a live session is notified at a committed republication when its effective digest differs from both its acknowledged digest and its optional `notified_digest`, which is then set in the same transaction. A changed stale digest notifies again. Freeze row D39 (renumbered from D38 at integration, after #67 took D38) and `surfaces.md` state the rule. The text above is kept as history.
