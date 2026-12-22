# Data model: Client durability follow-ups

No record, field or state is added to any stored file.

## Invariants

1. A recovery record is deleted only after the credential or secret file it protects is confirmed on disk.
2. A pending entry is dropped only after the deletion of its record is confirmed. The one exception is promotion, which moves the secret and drops the entry in one save.
3. A request that registers a new secret is sent only after its record is confirmed on disk.
4. A reply offers an attempt only if its record exists.
5. `--secret-out` never resolves into the client's config or state folder.

## Settlement

| Step that fails | Record | Pending entry | Reply after a successful command | Reply to a discard |
|---|---|---|---|---|
| Clearing the intent (discard only) | present | unchanged | not applicable | error; run it again |
| Deleting the record | present | unchanged | `outcome_unknown` with the attempt | error; run it again |
| Confirming the deletion | absent | kept until a sweep confirms the deletion | the command's own result | `ok` |
| Dropping the entry | absent | kept until the next sweep | the command's own result | `ok` |

If the deletion wasn't confirmed, a power loss can bring the record back. Its secret is still there, so it can be recovered or discarded as usual.
