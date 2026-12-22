# Data Model: attach-bounds-01MAD1TY

There is no server or store data. Everything is client-side: a constant and three kinds of local file.

## Provider handshake bound

| Field | Value |
|---|---|
| Value | 60 seconds, fixed (C-001) |
| Starts | when attach holds the conversation lock (D92) |
| Stops | on the first `notifications/initialized`, a stdin close, or exit |
| On expiry | stderr `agent-bus: handshake_timeout: <message> Next: <next_step>`, exit 2, no bus request, no channel notification |

## Channel answer files

All live in `$XDG_STATE_HOME/agent-bus/channel/`, mode 0600, and every access holds `<C>.nonce.lock`.

| File | Content | Written by | Removed by |
|---|---|---|---|
| `<C>.nonce` (existing, format unchanged) | the answer handle | `attach --channel-nonce`; `governance acknowledge` | the listener, when it takes the answer |
| `<C>.submission` (new) | a random submission id | `attach --channel-nonce`, together with the nonce | the listener with the nonce; `governance acknowledge` when it writes its answer; the submitting writer at its deadline, if the id is still its own |
| `<C>.<id>.receipt` (new) | `accepted`, `stale` or `already_confirmed` | the listener, in the same lock scope as the take and compare | the submitting writer, when it reads it |

**Invariants**
- Only `<C>.nonce` holds a handle. The id is random and not derived from it (NFR-003).
- A writer reads only the receipt named by its own id.
- The listener never reads receipts. Confirmation needs the outstanding handle, compared in process memory.
- **Write order.** An answer writer removes the old submission id before it changes the nonce, and publishes its own id only after the nonce is in place. An id on disk therefore always belongs to the nonce beside it, even if a writer dies part-way.
- A malformed receipt reads as absent.
- A writer killed before it finishes, or unable to take the lock at its deadline, can leave one receipt behind; this is accepted.

## Answer outcome (as seen by the writer)

```mermaid
stateDiagram-v2
    [*] --> Submitted: write nonce and submission id
    Submitted --> Accepted: own receipt = accepted
    Submitted --> Stale: own receipt = stale
    Submitted --> AlreadyConfirmed: own receipt = already_confirmed
    Submitted --> NotConsumed: 2 s pass, no own receipt; id withdrawn
    Accepted --> [*]: exit 0, silent
    AlreadyConfirmed --> [*]: exit 0, one stderr note
    Stale --> [*]: exit 2, channel_answer_stale
    NotConsumed --> [*]: exit 2, channel_answer_not_consumed
```

## Listener states

| Listener state | Answer | Receipt | Effect |
|---|---|---|---|
| none running, joining, in a continuity rejoin, or reading the server launch challenge | any | none, so not consumed | the answer stays on disk; a later check may take it |
| first check, no outstanding handle yet | any | `stale` | discarded; the process then sends its one prompt (D102) |
| unconfirmed, handle H | H | `accepted` | confirmed; readiness starts once the binding allows it |
| unconfirmed, handle H | other than H | `stale` | discarded; no prompt, no readiness (D93/D102) |
| confirmed | any | `already_confirmed` | ignored; confirmation kept |

Server-challenge acquisition, local confirmation and readiness reporting stay separate steps. A receipt speaks only for local confirmation.
