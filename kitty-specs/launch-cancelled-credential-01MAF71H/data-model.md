# Data model: Refuse a cancelled join's credential at seat launch

Nothing stored changes. The rule reads existing fields of a join intent: its state, credential hash, base identity and conversation.

## Which answer a launch join gets for its credential

The first row that matches decides.

| The credential's hash belongs to | Answer | Named in `data.intent` |
|---|---|---|
| a session or another live credential | `state_conflict` | nothing |
| a join that a restore cancelled | `state_conflict` | nothing |
| an open join of the conversation | the join goes on, with the existing checks | that join, on `ok` |
| a cancelled join of the conversation, opened with the caller's base, or any if the caller is a session | `state_conflict` | the cancelled join |
| anything else, including an expired join | the join goes on, with the existing checks | the new join, on `ok` |

## Invariants

- A refusal that names a cancelled join means that no open join of the conversation has that credential.
- A refusal that names a cancelled join is never sent for a session's credential.
- A refused join opens nothing, and leaves a hosted seat's attach handle valid.
