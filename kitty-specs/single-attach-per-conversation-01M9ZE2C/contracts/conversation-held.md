# Contract: `conversation_held`

**Surface**: `agent-bus attach --conversation <C>` (and `--launch-id L --conversation C`). This is a stdio MCP server, not a JSON envelope.

## Refusal
- **When**: another live attach in the same client profile holds conversation C, and it is still held after a wait of at most 10 seconds.
- **Behaviour**:
  - No MCP message is written to stdout.
  - Exactly one line is written to stderr:
    `agent-bus: conversation_held: conversation <C> is already held by another live session on this machine; close the duplicate session, or restart the seat`
  - The process exits 2.
  - No bus request is made.

## Catalogue entry (`docs/design/slice-1-contracts/catalogue.json`)
```json
{"code": "conversation_held", "status": "refused", "exit": 2, "http": [], "retry": false,
 "message": "Another live session on this machine already holds this conversation's listener.",
 "next_step": "Close the duplicate session, or restart the seat.", "owner": "lifecycle"}
```
(Follow the existing local-only codes' form for `http` if an empty list is not allowed.)

## Vector `attach-duplicate-refused` (`vectors/cli-attach.json`)
1. Set up worker3 as in `attach-restart`, and start the fake provider, which starts the holder attach.
2. A declarative attach step (schema extended, post-plan F-2) for worker3 runs a second `agent-bus attach --conversation <w3.conv>` under the same profile while the holder is live. It expects exit 2, empty stdout (no initialize reply), a stderr line beginning with `agent-bus: conversation_held:` (this is how coverage counts the code), and no bus request from the duplicate.
3. Lead sends worker3 a message. `fake_provider_assert` checks that `notification_deliveries_include` holds that delivery, so the holder still gets wakes. Its session status is unchanged.
