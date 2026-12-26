# Contract: MCP tools `join_form` and `join_acknowledge`

Both are added to `docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json` and to the embedded descriptors (`internal/wake/tools.go`), making 24 tools. Each descriptor carries `name`, `title`, `description`, `operation`, `inputSchema`, `outputSchema` and `annotations`, as the loader requires (PR-10).

| Field | `join_form` | `join_acknowledge` |
| --- | --- | --- |
| operation | `join.form` (local to attach) | `join.acknowledge` (local to attach) |
| input | `{}` (no properties, `additionalProperties: false`) | `{digest: string}` (required) |
| output | the standard envelope. Success: `data` holds the enrol data for the accepted pair, with `data.next_command` or the `join_acknowledge` step; on `join_not_accepting`, `data.pairs` instead. Refusal: `next_step.command` or `next_step.text`. | the standard envelope with the enrol data (boundary `channel`, `hand_polling` or `ready`) |
| annotations | `readOnlyHint: false`, `destructiveHint: false`, `idempotentHint: false`, `openWorldHint: false` | the same |
| bound? | available before binding. Exempt from the unbound `not_member` rule. | the same |

Descriptions (frozen text):
- `join_form`: "Shows the operator a form to choose this session's project and role, then joins the chosen pair. Call it only when the operator invokes agent-bus. The operator answers the form; you cannot. Relay the result."
- `join_acknowledge`: "Acknowledges the instructions join_form presented, after you have read them. Pass the digest the join_form result names."

Identity:
- Claude: the conversation is the launcher's fixed conversation.
- Codex (`attach --provider codex`): the client's `_meta.threadId` on each call. A call with it missing gets `request_invalid` (next step: "restart Codex; this call carried no thread id"). One with a different id gets `state_conflict`.

## Attach grammar

`attach --provider codex` is added as a fifth form in `attachArgs` and in the `attach` row of `internal/cli/commands.go`. It takes no conversation, nonce or launch id.

## HTTP and CLI operation `join.choices`

- `GET /v1/join/choices`, agent credential, read-only.
- The CLI operation `join.choices`, internal: called by attach, with no operator-facing command. Whether to list it in help is decided in WP01.
- Result `data.pairs[]`: `{project, role, accepting, reason?}`, where `reason` is one of `lead_taken`, `role_full` or `not_open`, ordered as in D1.
- It writes nothing.
