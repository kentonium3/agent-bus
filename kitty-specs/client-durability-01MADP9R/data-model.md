# Data model: Client durability follow-ups

No record or field is added to any stored file. The client starts to save the attempt state `discarded`, which the schema already has.

## Invariants

1. A recovery record is deleted only after the credential or secret file it protects is confirmed on disk.
2. After a finished command, a pending entry is dropped only when the deletion of its record is confirmed. Promotion is separate: it moves the secret and drops the entry in one save. *(Corrected 2026-12-22: an issued secret takes two saves. The file is confirmed first, then the entry is dropped.)*
3. A request that registers a new secret is sent only after its record is confirmed on disk.
4. A reply offers an attempt only if its record exists and isn't discarded.
5. A record marked `discarded` is never sent.
6. A record is visible only while its command holds the attempt lock, or after that command has ended.
7. `--secret-out` never resolves into the client's config or state folder, apart from the gaps in research R-4.

## Settlement of a finished command

| Step that fails | Record | Pending entry | Reply |
|---|---|---|---|
| Deleting the record | present | unchanged | `outcome_unknown` with the attempt |
| Confirming the deletion | absent | kept until a sweep confirms the deletion | the command's own result |
| Dropping the entry | absent | kept until the next sweep | the command's own result |

## Discard

| Step that fails | Record | Pending entry | Reply |
|---|---|---|---|
| Confirming the store | present, unchanged | unchanged | error; run it again |
| Marking the record | present, marked or not | unchanged | error; run it again |
| Cleaning the store | present, marked | may remain | error; run it again |
| Deleting the record | present, marked | dropped, or kept (see AD-10) | error; run it again |
| Confirming the deletion | absent; may reappear, marked | dropped, or kept (see AD-10) | `ok` |
