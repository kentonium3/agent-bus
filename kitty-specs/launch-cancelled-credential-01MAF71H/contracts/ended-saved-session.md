# Contract text: a saved session that has ended

Added 2026-12-22 (lead ruling `m-mrayhjd9jkqoks6z9a7m5ivhpo`, agent-bus#305). WP01 puts this text in `docs/design/slice-1-contracts/`. WP02 builds the behaviour.

## surfaces.md, "Enrollment", step 1

Replace the last sentence of step 1, "A refusal removes nothing.", with:

> A refusal removes nothing. If the read gets `not_member`, the CLI repeats it once, bound to the saved session's credential, bus, hat and trust root, and tries no other credential. If the bus answers that read with `not_member` too, the saved session has left or is retired and can't resume (D119). Then, if the conversation has an unfinished acknowledgement that qualifies for step 2, the run replays the records of step 2 while the session is still saved. A replay that returns another session puts it in the place of the saved one, in one change of the bearer store, if the saved session and the store are still those of the read. A replay that returns the saved session itself settles its record and changes nothing else. If no replay returns another session, the run ends and sends no join: with the reply's result where step 2 ends a run, else with the `not_member`. If `--project` or `--role` differs from the scope of the join to recover, the run ends with `state_conflict` and the command without the scope, and nothing is sent. This happens once per run, for the session that was saved when the run started. No other reply lets a saved session be replaced here: with `session_expired` it can still resume, and with `unauthenticated` its credential may only have been replaced.

## surfaces.md, `session.leave`

Add at the end:

> A session that has already left or is retired is refused with `not_member`, and the CLI keeps the saved session. If the conversation has an unfinished acknowledgement as in step 1 of [Enrollment](#enrollment-agent-bus-enroll-advance), the CLI adds the next command `agent-bus enroll advance --conversation <C>`, which tries to recover the newer join (D119). A replay with `--attempt` and a refusal by the CLI itself keep their own next command.

## freeze.md, row D119

The links follow the form of the neighbouring rows.

> **D119** | A saved session that has ended doesn't block a newer join (agent-bus#305). `enroll advance` replaces the conversation's saved session only after the bus's `not_member` to the read that this session's own credential made, and only by another session that the replay of an unfinished first-join acknowledgement returns, in one store change. The refusal of `session leave` names `enroll advance` in the same case. | Enrollment step 1 and `session.leave` in `surfaces.md`. Amends D117: its known limit on a retired saved session ends here. | No schema or vector change. Not changed: the server, the stored formats, `session join`'s own removal of a saved session, and D117's rule for a discard, which stays allowed while a session is saved. Known limits: a session that has lapsed but isn't retired isn't replaced, because it can still resume; a refused `session join` can still name `session leave` when no session is saved. Resuming a retired conversation is agent-bus#231.
