# Data Model: Seat restart

There is no new record, no new stored field and no store format step. Adoption is deferred to agent-bus#338 (lead ruling m-kb1rtrgku9000s60w5rmab65w9, 2026-12-23).

New request and response fields:
- `seat.start` gains `disposition`;
- `seat.configure` gains `expected_conversation`.

This mission changes which transitions use the existing fields.

## Seat (membership, existing)

| Field | Used for |
|---|---|
| `conversation_ref` | Restart resumes on this conversation. A fresh start replaces it with a new one, only if it still equals `expected_conversation` and the old session is still fresh-eligible (AD-7). |
| `backend` | `terminal`. |
| `bound_session` | Cleared by the restart release (seat vacant), and set again by the launch-bound rejoin. |
| `state` | `ready` → (restart release) `vacant` → `starting` → `ready`. No new states. |

## Session (membership, existing)

| Field | Used for |
|---|---|
| `state` | Live, away, gone or retired. The restart release makes a live session away, never gone, and removes its stored lease deadline key (AD-3). B's `resumeDecision` decides on the server (AD-6). |
| `seat` | A seat resumes only the session whose `seat` is that seat, on its recorded conversation. |
| `retirement.cause` | `rule` resumes within 7 days. `deliberate` gives `fresh`. A revoked base gives `recover` (AD-7). |
| `incarnation`, credential | B's rejoin raises the incarnation and replaces the credential. |

## Local profile file (CLI, existing layout)

| File | Change |
|---|---|
| Seat launch profile `bearers.json` | Each restart's rejoin rotates the session entry. After re-registration, a `fresh` start re-initializes the profile on the new base and drops the old entries (AD-7). |

## Transitions

```mermaid
stateDiagram-v2
    ready --> vacant : start --seat, two absent probes (release: live session made away, claims held)
    vacant --> starting : disposition resume (B allows) or fresh
    starting --> ready : launch-bound join (new reservation only)
    note right of vacant : conversation_ref and session.seat kept
```

Invariant: a seat resumes only the session whose `seat` is that seat, on its recorded conversation, and only when B's `resumeDecision` allows it.

Invariant: a restart never stalls a claim. The released session stays away, under B's claim hold, until the rejoin.
