# Data Model: Attach survives a slow acknowledgement

## Unfinished acknowledgement (exists, not changed)

`attempts/<ref>.json`. Fields used:

| Field | Use |
|---|---|
| `operation` | must be `governance.acknowledge` |
| `state` | not `settled` and not `discarded` |
| `scope.origin`, `scope.conversation_ref` | must match this `attach` |
| `intent.body.intent` | must be the effective pinned intent |
| `created_at` | picks the newest; base of the fallback deadline |

## Wait file (new)

`attach/<C>.wait`, owner-only, written atomically by `attach` only.

| Field | Type | Meaning |
|---|---|---|
| `schema_version` | 1 | |
| `conversation_ref` | conversation reference | must match the file name |
| `intent` | join intent reference | the join this wait and its deadline belong to; not a secret (added 2026-12-22, lead's ruling) |
| `attempt` | attempt reference | the unfinished acknowledgement `attach` is waiting on now |
| `deadline` | time | when `attach` stops waiting |
| `waiting` | boolean | an `attach` is waiting now; trusted only while the conversation lock is held |

It does not store saving or needs action, because that could be out of date.

## Wait states (computed)

| State | Condition |
|---|---|
| none | no wait file, `waiting` false, `attach` lock free, deadline passed, record finished, session saved, or the join belongs to another profile |
| `needs_action` | record unfinished, and its attempt lock was seen free on two checks of this same record at least 1 second apart, with no held lock between them |
| `saving` | record unfinished, in every other case: the lock is held, or this record has been seen free only once |

`attach` requires two free checks of the same record, at least 1 second apart, before it notifies. A held lock or a different record restarts the count. `wake status` does the same, then repeats every condition before it answers `needs_action`. One shared function makes this decision for both.

```mermaid
stateDiagram-v2
  [*] --> saving: conflict, record found
  saving --> needs_action: lock free twice
  needs_action --> saving: replay takes the lock
  saving --> [*]: session saved, no unfinished record left for the intent, or deadline
  needs_action --> [*]: session saved, no unfinished record left for the intent, or deadline
```

## Invariants

- A saved session always wins over the record.
- The deadline for a join intent only moves earlier once it is saved, including when the wait moves from one record to another. Exception: a wait for a different intent replaces the file (spec, Limits).
- The wait file exists until no unfinished acknowledgement remains for its intent; `attach` sets `waiting` to false right after taking the conversation lock.
- `attach` never writes to the journal and never sends an acknowledgement.
- At most one notification per record in one `attach` process.
