# Contract text: a cancelled join's credential at seat launch (D118)

This is the text for `docs/design/slice-1-contracts/`. It adds to D117 and doesn't restate it.

## `surfaces.md`, Join flow, `session.cancel`

After "A join reusing the cancelled intent's pending bearer, or an acknowledgement of the cancelled intent, returns `state_conflict` with the cancelled `data.intent` and the command `agent-bus session join --conversation <C>`.", add:

> A join with a `launch_id` follows the same rule (D118), whether it names a `from_intent` or not, and is refused before an attach handle is used. On a terminal seat its command is `agent-bus attach --launch-id <L> --conversation <C>`, with the launch that the request named; it works in the seat's own environment, where the launch proof is saved. On a hosted seat it has no command: the operator starts a new launch. The bus doesn't refuse a bearer in this way while an open intent of the conversation has it, and it never names a cancelled intent for a session's credential.

Replace "If attach hits this conflict on its first join and drops the pending bearer, it starts a fresh join once." with:

> If attach hits this conflict on its first join and no pending bearer of the conversation is left, it starts a fresh join once, whether or not it had saved the intent's ID. If it ends on this conflict, its terminal report gives the refusal's command as the next step.

## `freeze.md`, row D118

> D118 | 2026-12-22, launch-cancelled-credential (agent-bus#304): a launch join refuses a cancelled intent's credential as an ordinary join does, with the cancelled `data.intent`. A terminal seat gets the command `agent-bus attach --launch-id <L> --conversation <C>`; a hosted seat gets none. Neither kind of join refuses a credential in this way while an open intent of the conversation has it: before this change a launch could open an intent with a cancelled credential, and the client deletes a credential that is refused in this way (D117). Attach's one fresh join after this refusal no longer needs a saved intent ID, and its terminal report gives the refusal's command. | Join flow (`session.cancel`). | No schema, vector, catalogue or store change. Not changed: the refusal of an ordinary join, and the client's rule for dropping a credential (D117).
