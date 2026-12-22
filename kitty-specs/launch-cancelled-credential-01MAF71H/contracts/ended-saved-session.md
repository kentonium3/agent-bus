# Contract text: a saved session that has ended

Added 2026-12-22 (lead ruling `m-mrayhjd9jkqoks6z9a7m5ivhpo`, agent-bus#305). WP01 puts this text in `docs/design/slice-1-contracts/`. WP02 builds the behaviour.

## surfaces.md, "Enrollment", step 1

Replace the last sentence, "A refusal removes nothing.", with:

> A refusal removes nothing, with one exception (D119). If the bus answers the read with `not_member`, the saved session has left or is retired, and it can't resume. If the conversation then has an unfinished acknowledgement that qualifies for step 2 and whose credential isn't the saved session's, the CLI removes the saved session and the run goes on with step 2. It removes the session only if the whole saved entry and the store's bus, hat and trust root are still what they were before the read was sent. If they aren't, the run stops with `busy`, and `next_step.command` is the same `enroll advance` command. Without such an acknowledgement, the run ends with the refusal, as before. No other reply removes a saved session: with `session_expired` it can still resume, and with `unauthenticated` its credential may only have been replaced.

## surfaces.md, `session.leave`

Add at the end:

> A session that has already left or is retired is refused with `not_member`, and the CLI keeps the saved session. If the conversation has an unfinished acknowledgement as in step 1 of [Enrollment](#enrollment-agent-bus-enroll-advance), the CLI adds the next command `agent-bus enroll advance --conversation <C>`, which removes the saved session and recovers the newer one (D119).

## freeze.md, row D119

The links follow the form of the neighbouring rows.

> **D119** | A saved session that has ended doesn't block a newer join (agent-bus#305). `enroll advance` removes the conversation's saved session only on the bus's `not_member` to the read that this session's own credential made, and only if the conversation has an unfinished acknowledgement of another first join. It then recovers that join. The refusal of `session leave` names `enroll advance` in the same case. | Enrollment step 1 and `session.leave` in `surfaces.md`. Amends D117: its known limit on a retired saved session ends here. | No schema or vector change. Not changed: the server, the stored formats, `session join`'s own removal of a saved session, and D117's rule for a discard, which stays allowed while a session is saved. Known limits: a session that has lapsed but isn't retired isn't replaced, because it can still resume; a refused `session join` can still name `session leave` when no session is saved. Resuming a retired conversation is agent-bus#231.
