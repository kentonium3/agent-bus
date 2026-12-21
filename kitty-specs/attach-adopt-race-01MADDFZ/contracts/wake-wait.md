# Contract: showing the wait

Recorded under freeze row D113. The normative text goes into `docs/design/slice-1-contracts/`.

## `agent-bus wake status --conversation C`

New local answer, given only where the command would otherwise refuse with `credential_missing`. Nothing is sent to the bus.

Code `acknowledgement_unsettled`: refused, exit 2, retry true, no HTTP mapping.

```json
{
  "schema_version": 1,
  "operation": "wake.status",
  "status": "refused",
  "code": "acknowledgement_unsettled",
  "message": "The acknowledgement for this conversation is not saved on this machine yet.",
  "data": {
    "conversation_ref": "C",
    "state": "needs_action",
    "deadline": "2026-12-21T23:30:00.000Z"
  },
  "next_step": {
    "text": "Run the command to finish saving the acknowledgement. attach continues by itself.",
    "command": "agent-bus governance acknowledge --attempt REF"
  },
  "warnings": [],
  "exclusions": []
}
```

With `"state": "saving"`, `next_step.command` is null and the text says to wait and check again.

## Channel notification

Sent once per unfinished acknowledgement, only in the "needs action" state.

- Content: `agent-bus: the acknowledgement was sent, but its session is not saved on this machine. Run: agent-bus governance acknowledge --attempt REF`
- `meta`: `code` (`acknowledgement_unsettled`), `conversation`, `deadline`, `command`. All are strings.

The same text goes to stderr.

## Exit at the deadline

Code `state_conflict`, exit 2, as today. The diagnostic names the replay command.
