# Contract: showing the wait

Recorded under freeze row D113. The normative text goes into `docs/design/slice-4a-contracts/` (the `wake status` response) and `docs/design/slice-1-contracts/` (the code, `attach` and the wait file).

## `agent-bus wake status --conversation C`

New local answer, given only where the command would otherwise refuse with `credential_missing` because the conversation has no saved session. Nothing is sent to the bus.

Code `acknowledgement_unsettled`: refused, exit 2, retry true, no HTTP mapping.

```json
{
  "schema_version": 1,
  "operation": "wake.status",
  "status": "refused",
  "code": "acknowledgement_unsettled",
  "message": "The acknowledgement for this conversation is not finished on this machine.",
  "data": {
    "conversation_ref": "C",
    "state": "needs_action",
    "deadline": "2026-12-21T23:30:00.000Z"
  },
  "next_step": {
    "text": "Run the command if one is given. Otherwise wait. attach continues by itself.",
    "command": "agent-bus governance acknowledge --attempt REF"
  },
  "warnings": [],
  "exclusions": []
}
```

With `"state": "saving"`, `next_step.command` is null. The text is the same, because the catalogue has one text per code.

**Changed (lead, 2026-12-22, reply to m-zq9trttjixg0ilcvc9cjw7j30q):** `saving` always carries a command too, `agent-bus wake status --conversation <C>`, because every answer must give the next command to run (Directive 6). This replaces the null command above. If the wait file changes at all during the second check, the answer is `saving`.

## Channel notification

Sent once per unfinished acknowledgement, only in the "needs action" state.

- Content: `agent-bus: the acknowledgement for this conversation is not finished on this machine. Run: agent-bus governance acknowledge --attempt REF`
- `meta`: `code` (`acknowledgement_unsettled`), `conversation`, `deadline`, `command`. All are strings.

The same text goes to stderr.

## Exit at the deadline

The deadline is the join intent's expiry when `attach` knows it, and otherwise 1800 seconds after the acknowledgement was recorded. A deadline already saved for the same join intent only moves earlier.

Code `state_conflict`, exit 2, as today. The terminal channel report and the diagnostic name the replay command.
