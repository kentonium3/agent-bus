# Data Model: Attach survives a slow acknowledgement

## Unfinished acknowledgement (exists, not changed)

`attempts/<ref>.json`. Fields used:

| Field | Use |
|---|---|
| `operation` | must be `governance.acknowledge` |
| `state` | not `settled` and not `discarded` |
| `scope.origin`, `scope.conversation_ref` | must match this `attach` |
| `scope.session` | must be empty (a first join) |
| `intent.body.intent` | must be the pinned join intent |
| `created_at` | picks the newest; base of the fallback deadline |

## Wait file (new)

`attach/<C>.wait`, owner-only, written atomically by `attach` only.

| Field | Type | Meaning |
|---|---|---|
| `schema_version` | 1 | |
| `conversation_ref` | conversation reference | must match the file name |
| `attempt` | attempt reference | the unfinished acknowledgement |
| `deadline` | time | when `attach` stops waiting |

It holds no state field, because a stored state could be out of date.

## Wait states (computed)

| State | Condition |
|---|---|
| none | no wait file, or `attach` lock free, or deadline passed, or record finished |
| `saving` | record unfinished, attempt lock held |
| `needs_action` | record unfinished, attempt lock free |

`attach` requires two free checks at least 1 second apart before it notifies. `wake status` probes the same way before it answers `needs_action`.

```mermaid
stateDiagram-v2
  [*] --> saving: conflict, record found
  saving --> needs_action: lock free twice
  needs_action --> saving: replay takes the lock
  saving --> [*]: session saved, record finished, or deadline
  needs_action --> [*]: session saved, record finished, or deadline
```

## Invariants

- A saved session always wins over the record.
- `attach` never writes to the journal and never sends an acknowledgement.
- At most one notification per record in one `attach` process.
