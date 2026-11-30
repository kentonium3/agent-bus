# Mission Specification: Lockout key and renewal hardening

**Mission Branch**: `kitty/mission-lockout-key-01M8PPBS` (target `fix/lockout-key`, then one PR to `main`)
**Created**: 2026-11-30
**Status**: Draft
**Input**: agent-bus #32 (slice-2 follow-up "lockout and identity"): J-5, R1-16, R1-18, R1-19, J-10. Lead rulings 2026-11-30 16:58Z and 17:01Z (Kent may override); Kent in session: one agent locking every other authenticated session on the same machine out "is not tenable".

## Intent Summary

The bus refuses a peer for 15 minutes after five failed credential presentations in 15 minutes, to stop online guessing. Today the counter is keyed by the peer address alone and counts presentations of credentials the bus already knows (expired, renewed-away). On one host, every agent and the operator share that address, so one agent retrying its pre-renewal bearer locks every local client, the operator included, out of every authenticated route.

This mission keeps guess protection and removes that failure:

- **Known credentials are not guesses.** A presented bearer whose hash the bus knows, in any state (revoked, expired, renewed-away; a registration key in any non-active state), is refused with the same opaque `unauthenticated` answer and never counts.
- **Route classes.** The counter is keyed by the peer and the route's class: `operator` (routes accepting only the operator bearer), `agent` (routes accepting only base and/or session bearers), `shared` (routes accepting the operator bearer and at least one agent kind) and `registration`. Failures in one class never lock another class.
- **A successful authentication's reset sticks.** When a presented bearer is valid and of a kind the route accepts, the route class's counter is cleared and the clear persists even if the request is then refused (invalid query, missing grant, conflict). A valid bearer of a kind the route does not accept clears nothing, so a valid agent cannot reset the operator class.
- **Renewal hardening ride-alongs.** The CLI verifies a renewal reply by its exact member names (R1-18), never forwards a reply that echoes a credential hash or the retry key in any JSON form (R1-19), and the read-renewal path fails closed instead of silently falling back to a writing renewal (J-10).

Primary actor: the operator and the agents on one host. Trigger: an agent presents a stale or bad bearer repeatedly. Outcome: the operator's operator-only routes, and other classes, stay open; a guesser still gets at most five tries per class per 15 minutes. Invariant: an unknown bearer always counts; a known one never does; a locked class answers `busy` to every credential, valid or not, until the lock expires.

Known limit, accepted by the lead and documented in the contract: a never-valid bearer from a buggy local agent can still lock that host out of agent routes, and out of shared routes if it fails there, for 15 minutes; never out of operator-only routes. Closing it needs a bearer format with a public credential id: follow-up agent-bus #44, not built here.

```mermaid
flowchart LR
  R[request on route] --> C{route class locked for this peer?}
  C -- yes --> B[busy + Retry-After]
  C -- no --> L{bearer lookup}
  L -- unknown / missing / malformed --> F[count failure in route class; unauthenticated]
  L -- known but unusable --> U[unauthenticated; no count]
  L -- valid, kind accepted by route --> K[clear route class counter, persists] --> P[continue pipeline]
  L -- valid, kind not accepted --> X[forbidden; counter unchanged]
```

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A stale agent cannot lock the operator out (Priority: P1)

An agent on the operator's host renews its credential, then a stale copy of the agent keeps retrying the old bearer. The operator keeps working.

**Why this priority**: This is J-5, the reason for the mission; it happens in ordinary single-host use.

**Independent Test**: Present a renewed-away bearer six times on an agent route from one peer, then a valid operator bearer on an operator-only route from the same peer.

**Acceptance Scenarios**:

1. **Given** a session credential renewed once, **When** its previous bearer is presented six times from one peer, **Then** each answer is `unauthenticated` and the peer is not locked in any class.
2. **Given** an expired base or session credential, **When** it is presented six times, **Then** each answer is `unauthenticated` and nothing is locked.
3. **Given** five unknown bearers presented on agent routes from one peer, **When** the operator presents a valid operator bearer on an operator-only route from the same peer, **Then** the request is admitted.
4. **Given** five unknown bearers presented on a shared route from one peer, **When** a valid operator bearer is presented on an operator-only route from the same peer, **Then** it is admitted (lead's added vector).

### User Story 2 - Guess protection still holds per class (Priority: P1)

A peer sending random bearers is still stopped.

**Why this priority**: The lockout's purpose must not regress.

**Independent Test**: Five unknown bearers on one class's routes lock every route of that class, for any credential, with the same opaque `busy`.

**Acceptance Scenarios**:

1. **Given** five unknown bearers on operator-only routes, **When** any bearer, including the valid operator bearer, is presented on any operator-only route from that peer, **Then** the answer is `busy` with `Retry-After` equal to `retry_after_seconds`.
2. **Given** a locked class, **When** the lock's 15 minutes pass, **Then** the peer is admitted again in that class.
3. **Given** a missing, malformed or unknown Authorization, **When** presented, **Then** it counts in the route's class.

### User Story 3 - Valid traffic keeps the counter clear (Priority: P2)

On a shared host, a successful authentication clears its class's counter even when the request itself is then refused.

**Why this priority**: R1-16; without it a valid but refused request leaves stray failures to accumulate.

**Independent Test**: Four unknown bearers, then a valid bearer of an accepted kind with an invalid query (refused), then one unknown bearer: the class is not locked.

**Acceptance Scenarios**:

1. **Given** four failures in a class, **When** a valid bearer of an accepted kind makes a request that is then refused, **Then** the counter is cleared and a fifth failure does not lock.
2. **Given** four failures on operator-only routes, **When** a valid session bearer is presented on an operator-only route (forbidden by kind), **Then** the counter is unchanged and one more failure locks the operator class.

### User Story 4 - Renewal reply handling is strict (Priority: P2)

The CLI accepts a renewal reply only when its exact members match, and never prints a reply that echoes a credential hash or the retry key.

**Why this priority**: R1-18 and R1-19: security hardening against a malformed or hostile server reply.

**Independent Test**: CLI tests feed replies with case-variant members, an echoed bearer hash and a numeric echoed retry key.

**Acceptance Scenarios**:

1. **Given** a renewal reply whose canonical `credential.id`/`kind` match but which also carries case-variant members naming another identity, **When** the CLI verifies it, **Then** it reads only the exact canonical members, for both renewal kinds.
2. **Given** a renewal reply carrying the submitted `bearer_sha256` value (or any known bearer's hash) in an extra member, **When** the CLI would print it, **Then** it refuses with `response_invalid` and prints no hash.
3. **Given** an all-digit retry key echoed as a JSON number, **When** the CLI would print the reply, **Then** it refuses and prints no key.

### User Story 5 - Read renewal fails closed (Priority: P3)

**Acceptance Scenarios**:

1. **Given** a session gate without the read-renewal capability, **When** a read renewal is attempted, **Then** the request fails with an internal error and no write-renewal happens.

### Edge Cases

- A credential renewed several times: every previous bearer stays known and never counts; each renewal adds one retired index entry (retention is a slice-5 follow-up, noted in #32).
- A renewed-away hash can never be issued again (it stays taken).
- A revoked credential with retired hashes: all its hashes answer `unauthenticated`, none count.
- Restore and strict reopen of a store holding several index entries per credential succeed, and the retired bearer still does not count afterwards.
- A consumed or expired registration key presented again: known, no count.
- An active lockout stored under the pre-mission peer-only key at upgrade: it no longer matches any class key, so it lapses at upgrade; stale records are inert and are removed by the existing reset path.
- Unauthenticated health reads stay unaffected.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Counter keyed by peer and route class | As the operator, I want authentication failures counted per peer and per route class (`operator`, `agent`, `shared`, `registration`, derived only from the route's accepted-bearer set), so failures in one class never lock another class. | High | Open | [build] | no — vectors lock the agent class and the shared class and then admit a valid operator bearer on an operator-only route from the same peer |
| FR-002 | Per-class lock answers every credential | As the bus, I want a locked class to answer every presentation on its routes, valid or not, with the same opaque `busy` and `Retry-After` equal to `retry_after_seconds`, checked before the credential is verified. | High | Open | [ratchet] | no — the all-routes vector, restated per class, expects `busy` for the valid operator bearer |
| FR-003 | Known hashes never count | As an agent with a stale credential, I want a presented bearer whose hash the bus knows (revoked, expired, renewed-away credential; a registration key in any non-active or expired state) to be refused with the same opaque `unauthenticated` and never counted. | High | Open | [build] | no — vectors present expired and renewed-away bearers six times and then expect admission of a valid bearer in the same class |
| FR-004 | Renewal keeps the previous hash as retired | As the operator, I want `identity.renew` to keep the previous bearer's hash known (bound to the same credential), so the old bearer authenticates nothing, never counts, and its hash cannot be issued again. | High | Open | [build] | no — a vector renews, presents the old bearer (unauthenticated, not counted) and re-issues the old hash (`state_conflict`) |
| FR-005 | Stores with retired hashes stay valid | As the operator, I want a store holding several hash index entries per credential to pass strict reopen, the integrity checks, restore and migration, with the retired bearer still uncounted afterwards. | High | Open | [build] | no — a vector restores a store with a renewed credential and presents the retired bearer |
| FR-006 | A successful authentication's reset persists | As the operator, I want a valid bearer of a kind the route accepts to clear that route class's counter durably, even when the request is then refused; a valid bearer of a kind the route does not accept clears nothing (R1-16). | High | Open | [build] | no — four failures, a valid-but-refused request, one failure: not locked; and a forbidden-by-kind presentation leaves the count |
| FR-007 | Unknown, missing and malformed still count | As the bus, I want a missing, malformed or unknown Authorization to count in the route's class as today. | High | Open | [ratchet] | no — the existing classification test, restated per class, locks after five |
| FR-008 | Contract states the new rule and its limit | As a reader of the contract, I want the slice-1 surfaces lockout paragraph, the limits row and the lockout store row to state the per-class key, the known-hash exemption and the persisted reset, plus the known limit sentence, with a freeze row recording the change. | High | Open | [build] | no — the frozen-text and freeze gates fail until the text and row exist |
| FR-009 | Renewal reply read by exact members | As an agent, I want the CLI to verify a renewal reply using only the exact canonical member names, for both renewal kinds (R1-18). | Medium | Open | [build] | no — a test with conflicting case variants fails on the current decoder |
| FR-010 | Renewal output never echoes hashes or the key | As an agent, I want the CLI to refuse to forward a renewal reply that contains a known bearer, a known bearer's hash, or the retry key in any JSON value or key, string or number (R1-19). | Medium | Open | [build] | no — tests with an echoed hash and a numeric key fail today |
| FR-011 | Read renewal fails closed | As the bus, I want a read renewal without the read-renewal capability to fail, never to fall back to a writing renewal (J-10). | Low | Open | [build] | no — a test with a gate lacking the capability expects an error and no change |
| FR-012 | Vectors cover the new behaviour | As the lead, I want slice-1 vectors for: lock per class (all routes of a class); a locked agent class leaving operator-only open; the lead's shared-route vector; expired and renewed-away bearers not counting; the retired-hash re-issue refusal; the persisted reset; and a restore/reopen store with retired hashes; with contract-tests rows and frozen ids. | High | Open | [build] | no — the vectorgate reports a gap until each exists |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Guess budget | At most 5 counted failures per class per peer per 15 minutes; at most 20 counted failures per peer per 15 minutes across all four classes. | Security | High | Open |
| NFR-002 | Opaque answers | A presented credential's state (unknown, revoked, expired, renewed-away) is never distinguishable from the answer: all are `unauthenticated` with an identical body; `busy` is identical for every credential. | Security | High | Open |
| NFR-003 | No storage format change | No new store format version, record family, key-layout part or schema change; the lockout record keeps format version 1 and one string key part. | Compatibility | High | Open |
| NFR-004 | Size gates | api stays at or under 1,650 lines, cli at or under 4,000, identity at or under 1,700, contract at or under 1,100; any overage is reported to the lead with the number, never squeezed. | Maintainability | High | Open |
| NFR-005 | Gates green | `go test ./...`, vet on linux, macOS and windows, hygiene, and the managed vectorgate with zero gaps all pass; the PR's 3-OS CI is green. | Quality | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Bearer format unchanged | No change to the bearer wire format; the id.secret format is follow-up #44. | Technical | High | Open |
| C-002 | Lock checked before lookup | The lock check stays before credential verification, keyed only by data available before lookup (peer, route). | Security | High | Open |
| C-003 | Contract changes recorded | Every change to frozen slice-1 text, vectors or ids goes through a freeze.md row; vector ids are added, not renamed. | Process | High | Open |
| C-004 | Overlap with R2-4 | Worker B's R2-4 mission edits slice-1 surfaces.md, freeze.md and contract-tests.md in other sections; whichever PR merges second merges main and resolves. | Process | Medium | Open |
| C-005 | Public-repo hygiene | No secrets, tokens, token paths, host names or addresses in code, tests, docs or commits. | Security | High | Open |
| C-006 | Agent safety | Codex implements in a workspace-write sandbox limited to the git dirs and runs no Spec Kitty command; no tests touch the live bus, controller, systemd or the live runtime. | Process | High | Open |

### Key Entities

- **Route class**: one of `operator`, `agent`, `shared`, `registration`, derived from a route's accepted-bearer set.
- **Lockout counter**: per (peer, route class): failures, window start, until.
- **Retired hash**: a previous bearer hash kept bound to its credential after renewal; known, never valid.

## Domain Language

| Canonical term | Meaning | Avoid |
|---|---|---|
| route class | the lockout scope derived from a route's accepted bearer kinds | "credential class" (it is not derived from the bearer) |
| known hash | a bearer hash the bus has a record for, in any state | "valid" (a known hash may be unusable) |
| retired hash | a renewed-away bearer hash | "old token" |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: On one host, six retries of a renewed-away or expired credential lock nobody out; the operator's next request succeeds — [build] · no-op passable: no
- **SC-002**: Agent failures (agent or shared routes) never prevent the operator from using operator-only routes — [build] · no-op passable: no
- **SC-003**: A peer guessing with unknown credentials is stopped after 5 tries per class, 20 in total, per 15 minutes — [ratchet] · no-op passable: no
- **SC-004**: Renewal output never contains a credential hash or the retry key, for any reply shape tested — [build] · no-op passable: no

## Assumptions

- Retired hash entries grow by one per renewal; slice-5 retention expires them later (noted in #32, non-blocking).
- Lockouts stored under the pre-mission key lapse at upgrade; this is acceptable (a lock lasts at most 15 minutes anyway).
- The existing reset path (`clearLockouts`) also removes inert pre-mission lockout records.
