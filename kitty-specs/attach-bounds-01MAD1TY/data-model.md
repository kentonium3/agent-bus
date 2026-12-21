# Data Model: attach-bounds-01MAD1TY

There is no server or store data. Both entities are client-side: a constant and two local files.

## Provider handshake bound

| Field | Value |
|---|---|
| Value | 60 seconds, fixed (C-001) |
| Starts | when attach holds the conversation lock (D92) |
| Stops | on the first `notifications/initialized`, a stdin close, or exit |
| On expiry | stderr `agent-bus: handshake_timeout: <message> Next: <next_step>`, exit 2, no bus request, no channel notification |

## Channel answer file (existing)

- **Path**: `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce`, mode 0600, serialized by `<C>.nonce.lock`.
- **Content**: one line, the answer handle (43 base64url characters).
- **Writers**:
  - `attach --channel-nonce`, changed: it also removes `<C>.result` under the same lock before writing.
  - `governance acknowledge --channel-nonce`, unchanged apart from that same clearing.
- **Taker**: the listener's `check`, which reads the file and deletes it (D93).

## Channel answer result (new)

- **Path**: `$XDG_STATE_HOME/agent-bus/channel/<C>.result`, mode 0600, serialized by the same `<C>.nonce.lock`.
- **Content**: one line, `<outcome> <fingerprint>\n`.
  - `outcome` ∈ {`accepted`, `stale`, `already_confirmed`}.
  - `fingerprint` is the lowercase hex SHA-256 of the answer handle's bytes, 64 characters.
- **Writer**: the listener only, right after it takes an answer.
- **Remover**: an answer writer, before it writes a new answer.
- **Reader**: `attach --channel-nonce`, polling for up to 2 s.
- **Invariants**:
  - It never contains a handle or a launch challenge (NFR-003).
  - A writer acts on a result only when the fingerprint equals `sha256(its own answer)`.
  - A malformed result is treated as absent, so it reads as not consumed.

## Answer outcome (state as seen by the writer)

```mermaid
stateDiagram-v2
    [*] --> Written: write answer (old result removed)
    Written --> Accepted: result(accepted, own fingerprint)
    Written --> Stale: result(stale, own fingerprint)
    Written --> AlreadyConfirmed: result(already_confirmed, own fingerprint)
    Written --> NotConsumed: 2 s pass with no own-fingerprint result
    Accepted --> [*]: exit 0, silent
    AlreadyConfirmed --> [*]: exit 0, one stderr note
    Stale --> [*]: exit 2, channel_answer_stale
    NotConsumed --> [*]: exit 2, channel_not_ready
```

## Listener comparison (unchanged rules; new return value)

| Listener state | Answer | Outcome recorded | Effect |
|---|---|---|---|
| unconfirmed, handle H | H | `accepted` | confirmed; readiness starts (unchanged) |
| unconfirmed, handle H | ≠ H | `stale` | discarded; no prompt, no readiness (D93/D102, unchanged) |
| confirmed | any | `already_confirmed` | ignored; confirmation kept (unchanged) |
