# Data Model: Attach survives a slow acknowledgement

## Unfinished acknowledgement (exists, one new field)

`attempts/<ref>.json`. Fields used:

| Field | Use |
|---|---|
| `operation` | must be `governance.acknowledge` |
| `state` | not `settled` and not `discarded` |
| `scope.origin`, `scope.conversation_ref` | must match this `attach` |
| `intent.body.intent` | must be the effective pinned intent |
| `last_refusal` (new, optional) | must be absent; set by a final refusal, cleared before any new send |
| `created_at` | picks the newest; base of the fallback deadline |

## Wait file (new)

`attach/<C>.wait`, owner-only, written atomically by `attach` only.

| Field | Type | Meaning |
|---|---|---|
| `schema_version` | 1 | |
| `conversation_ref` | conversation reference | must match the file name |
| `attempt` | attempt reference | the unfinished acknowledgement |
| `deadline` | time | when `attach` stops waiting |
| `waiting` | boolean | an `attach` is waiting now; trusted only while the conversation lock is held |

It does not store saving or needs action, because that could be out of date.

## Wait states (computed)

| State | Condition |
|---|---|
| none | no wait file, `waiting` false, `attach` lock free, deadline passed, record finished, session saved, or the join belongs to another profile |
| `saving` | record unfinished, attempt lock held |
| `needs_action` | record unfinished, attempt lock free |

`attach` requires two free checks at least 1 second apart before it notifies. `wake status` does the same, then repeats every condition before it answers `needs_action`.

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
- The deadline for a record never moves later once it is saved.
- The wait file exists until its record is finished; `attach` sets `waiting` to false right after taking the conversation lock.
- A record that is being sent, or whose latest send has no final reply, never carries `last_refusal`.
- `attach` never writes to the journal and never sends an acknowledgement.
- At most one notification per record in one `attach` process.
