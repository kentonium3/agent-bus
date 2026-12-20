# Data model: Go status line

No stored data changes. Two read models:

## Status-line input (stdin, Claude Code)
- `session_id` (string). It must match the conversation-ref grammar `^[A-Za-z0-9._:-]{1,128}$`. All other fields are ignored.
- The input is capped at 64 KiB. Over the cap, malformed, or an invalid id: treated as "not joined".

## wake.self result (HTTP, session bearer, PureRead)
- `presence` (`idle` or `working`). A success already means the session is live; the gate refuses departed or expired callers.
- `readiness`: `{value, observed_at, received_at, fresh}` or null, the same as in `wake.status`.
- Scope: `{origin, project}`.
- Invariant: it reads only the caller's session record and readiness, and never writes or renews.

## Line states
| Local record | Remote outcome | Line |
|---|---|---|
| none | not called | `agent-bus: not joined` |
| pending join, no session | not called | `agent-bus: joining <project>` or `agent-bus: joining` |
| session | OK, readiness ready and fresh | `agent-bus: <project> <role> · <presence> · wake ready` |
| session | OK, otherwise | `agent-bus: <project> <role> · <presence> · wake not ready` |
| session | `session_expired`, `not_member`, `unauthenticated` | `agent-bus: <project> <role> · not live` |
| session | any other outcome, timeout, or tuple mismatch (nothing sent) | `agent-bus: <project> <role> · bus unreachable` |

## Unknown-bearer back-off marker (local, FR-010)
- `<state>/statusline/<conversation>` holds the session ID and the time of the first `unauthenticated` reply, written atomically with mode 0600. While it is younger than 5 minutes and names the same session ID as the local entry, the line is `not live` and no request is sent. A different session ID or an expired marker clears it. It holds no bearer and no secret.
- **Amended 2026-12-20 (mission review, lead ruling m-selr6f2s8cu4yitcwbd31ckf3q):** the marker also holds `bearer_sha256`, the SHA-256 digest of the refused bearer (the digest the bus stores; it cannot authenticate). A marker whose session ID or bearer digest differs from the local entry is cleared, so a renewal or rejoin is checked on the next run. Runs for one conversation take turns on `<state>/statusline-lock/<conversation>.lock`; a run whose 2 s budget is spent sends nothing and does not wait for it.
