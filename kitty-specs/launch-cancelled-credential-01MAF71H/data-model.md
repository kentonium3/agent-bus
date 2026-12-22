# Data model: Refuse a cancelled join's credential at seat launch

Nothing stored changes. The rule reads existing fields of a join intent: its state, credential hash, base identity and conversation.

## Which answer a launch join gets for its credential

The first row that matches decides.

| The credential's hash belongs to | Answer | Named in `data.intent` |
|---|---|---|
| a session or another live credential | `state_conflict` | nothing |
| a join that a restore cancelled | `state_conflict` | nothing |
| an open join of the conversation, and the request continues it | the join goes on, with the existing checks | that join, on `ok` |
| an open join and a cancelled join of the conversation, and the request does anything else: it polls the cancelled join or would open another join | `state_conflict`; the open join is unchanged | nothing |
| a cancelled join of the conversation, opened with the caller's base, or any if the caller is a session | `state_conflict` | the cancelled join; the one in `from_intent` first |
| a cancelled join of the conversation, opened with another base | `state_conflict` | nothing |
| anything else, including an expired join | the join goes on, with the existing checks | the new join, on `ok` |

## Invariants

- A refusal that names a cancelled join means that no open join of the conversation has that credential.
- A refusal that names a cancelled join is never sent for a session's credential.
- No join opens with the credential of a cancelled join of the same conversation and agent.
- A refused join opens and changes nothing, and leaves a hosted seat's attach handle valid.

## The saved session at the start of `enroll advance` (agent-bus#305)

*(Amended 2026-12-22, lead ruling `m-mrayhjd9jkqoks6z9a7m5ivhpo`.)*

| The bus's answer to the saved session's own read | Unfinished acknowledgement of a first join | The saved session | The run |
|---|---|---|---|
| `ok` | any | stays | as today: other first joins' records go (D117) |
| `session_expired`, `unauthenticated`, or any other refusal except `not_member` | any | stays | ends with the refusal, as today |
| no answer, or an answer that the client made itself | any | stays | ends, as today |
| `not_member` | none | stays | ends with the refusal, as today |
| `not_member` | yes, and its replay returns another session | replaced by that session in one store change, if the entry and the store are still those of the read | reports the new session |
| `not_member` | yes, and its replay returns the saved session itself | stays; the record is settled | ends with `not_member` |
| `not_member` | yes, and its replay is refused, or has no usable reply | stays | ends; no join is sent |
