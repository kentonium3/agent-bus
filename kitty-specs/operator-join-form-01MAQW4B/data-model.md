# Data model: Operator join form

There is no new stored state. These are in-memory and wire shapes.

## JoinChoiceSet (built per call from `enroll advance` data)

- `pairs[]`: `{project, role, accepting: bool, reason?: "lead_taken" | "role_full" | "not_open"}`, in roster order, with lead before worker within a project.
- The source is the read-only `join.choices` operation, which writes nothing.

## Form request (`elicitation/create`)

- `message`: "Choose the project and role for this session." When anything is not accepting, a second paragraph follows: "Not accepting more agents: P · lead (taken), Q · worker (full)."
- `requestedSchema`: `{type: object, required: [scope], properties: {scope: {type: string, title: "Project and role", oneOf: [{const: "<project>/<role>", title: "<project> · <role>[ (vacant)]"}]}}}`
  - Note (2026-12-26): no form title carries ` (vacant)` (orchestrator ruling, WP05). Correction from the post-merge Codex review (F6): a lead is listed while it accepts another holder, so with a lead limit above 1 a lead that has a holder can still be listed; the slice-4a `surfaces.md` text says so.
- `const` is opaque to the operator. The server maps it back, and an unknown value is refused (`join_choice_invalid`).

## Form answer to outcome

| Client answer | Outcome code | Joins? |
| --- | --- | --- |
| no form capability declared | `join_form_unavailable` | no |
| `cancel`, or a tool-call cancel | `join_cancelled` | no |
| `decline` | `join_declined` | no |
| `accept` with a known pair | the scoped `enroll advance` result, mapped as in D3 | yes, if ok |
| the accepted pair filled meanwhile, or another scope conflicts | `join_choice_stale` | no |
| a second form while one is open | `join_form_busy` | no |
| `accept` with an unknown value | `join_choice_invalid` | no |
| nothing accepting | `join_not_accepting` (no form shown) | no |
| conversation already has a session | `join_already_joined` (no form shown) | no |

## Pending outbound request (mcpPeer)

- `id` (string `"bus-<n>"`), a reply channel, and a done flag. It is removed on a reply, on a tool-context end, or on `notifications/cancelled` for the parent call.

## Codex server binding

- `attach --provider codex` starts unbound, with no conversation.
- The first call carrying `_meta.threadId` T fixes T for the process and takes the conversation hold.
- A missing id gets `request_invalid`; a different id later gets `state_conflict`.
- The server binds the saved session after `join_acknowledge`, or at once if T already has a session.

## Accepted pair (per server process)

- `{project, role, intent_id, digest_presented}`. It is set when the scoped advance returns the acknowledgement boundary, and `join_acknowledge` checks all four (R2-3a). If the policy is re-presented on the same intent, the new digest is returned and the record is updated.

## Enroll response change

- `data.waits[]`: `{message}`. These are command-less status entries, moved out of `data.choices`.
- `data.choices[]` now holds only entries with a command.
