# Contract text: a cancelled join's credential at seat launch (D118)

This is the text for `docs/design/slice-1-contracts/`. It adds to D117 and doesn't restate it.

## `surfaces.md`, Join flow, `session.cancel`

After "A join reusing the cancelled intent's pending bearer, or an acknowledgement of the cancelled intent, returns `state_conflict` with the cancelled `data.intent` and the command `agent-bus session join --conversation <C>`.", add:

> A join with a `launch_id` follows the same rule (D118), whether it names a `from_intent` or not, and is refused before an attach handle is used. While a launch waits for its join in the conversation, the command is different. For a terminal seat it is `agent-bus attach --launch-id <L> --conversation <C>`, with the waiting launch: the seat's provider runs it as its agent-bus MCP server, so restart that connection. For a hosted seat there is no command: the same `hosted attach` can be run again while its handle is valid, and after that the operator starts a new launch.
>
> The bus doesn't refuse a bearer in this way while an open intent of the conversation has it: that intent goes on. A join that would open another intent with it, or that polls the cancelled intent, is refused with a bare `state_conflict`. The bus never names a cancelled intent for a session's credential.

Replace "If attach hits this conflict on its first join and drops the pending bearer, it starts a fresh join once." with:

> If attach has no saved session, hits this conflict on its first join, and no pending bearer of the conversation is left, it starts a fresh join once, whether or not it had saved the intent's ID. If it ends on this conflict, its terminal report gives the refusal's command as the next step. With a saved session, attach ends on this conflict with the same report; its next start joins with a new bearer.

## `freeze.md`, row D118

> D118 | 2026-12-22, launch-cancelled-credential (agent-bus#304): a launch join refuses a cancelled intent's credential as an ordinary join does, with the cancelled `data.intent`. An acknowledgement of a cancelled intent gets this refusal also after its launch was released or replaced. While a launch waits for its join in the conversation, the refusal of a join or an acknowledgement gives `agent-bus attach --launch-id <L> --conversation <C>` for a terminal seat and no command for a hosted seat. An open intent of the conversation with the same credential goes on, and no other intent opens with it: before this change a launch could open an intent with a cancelled credential, and the client deletes a credential that is refused in this way (D117). Without a saved session, attach's one fresh join after this refusal no longer needs a saved intent ID, and its terminal report gives the refusal's command. | Join flow (`session.cancel`). | No schema, vector, catalogue or store change. Not changed: the refusal of an ordinary join when no launch waits and no open intent has the credential, the client's rule for dropping a credential (D117), and attach with a saved session, which ends on this refusal. The rule covers one conversation and agent, as before.
