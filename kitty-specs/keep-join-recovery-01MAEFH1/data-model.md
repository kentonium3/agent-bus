# Data model: Keep what recovers a committed join

No stored format changes. All state below exists today.

## Entities

| Entity | Where | Fields that matter here |
|---|---|---|
| Unfinished acknowledgement (the record) | attempt journal | conversation, origin, join intent, digest, key, state |
| Credential copy | credential store, pending entry under the record's reference | credential, conversation, role; no intent |
| Join entry | credential store, pending entry under a join's reference | credential, conversation, role, intent, `replaces_session` |
| Saved session | credential store | conversation, session, credential |

## Recognizing a first join's unfinished acknowledgement

All of these hold:

1. The record is a `governance.acknowledge` that names a join intent and isn't settled or discarded.
2. Its journal scope names no session, and there is no proof file of an earlier session.
3. Its own credential copy exists.
4. If a join entry for the same intent exists, that entry carries no mark of an earlier session (the D111 marks).

Today, point 3 is "a join entry for the intent exists".

## Invariants

| ID | Rule |
|---|---|
| I-1 | A record and its copy are removed together: the record first, then the copy. A stop in between leaves a copy that the next clean-up removes. |
| I-2 | A record goes only when its session is saved, the conversation has a live session, its join is over, its own first send was refused, or it is discarded under the rule below. |
| I-3 | A fact from a reply applies only to records and entries that were in the store before the request was sent. |
| I-4 | A reply that the bus marks as `replayed` never says which join is open now. |
| I-5 | Another command's record is removed only while holding its lock. The lock is tried once and never waited for. |

## The record's life

```mermaid
stateDiagram-v2
  [*] --> kept: acknowledgement recorded
  kept --> removed: session saved
  kept --> removed: join over
  kept --> removed: first send refused
  kept --> kept: replay refused, no reply, or bus unreachable
  kept --> kept: discard refused (session not saved)
  kept --> removed: discard (session saved)
  removed --> [*]
```
