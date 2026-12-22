# Contract changes: Client durability follow-ups

All in `docs/design/slice-1-contracts/`, recorded as freeze row D115.

## `surfaces.md`

- **Attempts, prospective secrets**: a credential, secret file or proof counts as saved only when it is confirmed on disk. A recovery confirms what an earlier attempt left in place before it settles, and confirms its record before it sends.
- **Attempts, `--secret-out`**: a path inside the client's config or state folder, with links and letter case resolved, is `unsafe_location` (exit 2) with `data` `role` `output_file`, `path`, `reason` `client_directory` and `choices` that name an allowed place (plan AD-7). Nothing is sent. On the first run no attempt is recorded. On `--attempt` the attempt is kept, and the reply has its reference and command.
- **Attempts, settlement**: a reply offers an attempt only while its record exists. If only clean-up fails, the command returns its own result and a later save drops the pending entry.
- **Attempts, discard**: `--discard` confirms the credential store, saves the record as `discarded`, removes its pending entry and deletes the record. An entry stays if it carries a join intent and is the only place its credential is kept, because that join is still waiting. *(Corrected 2026-12-22, WP04 review: it stays if it is the only entry with that intent and credential, unless the credential is the conversation's stored session credential.)* If the bus already accepted the request, a discard can give up the only copy of the new credential, and the help of each command that creates one says so. A record in that state is never sent. After a failure the same command can be run again.
- **Attempts, locking**: an ordinary keyed write holds the attempt lock from before its record is visible until it ends, and another `--attempt` waits. Seat and hosted commands keep their own rules.

- **Attempts, recovered join**: a join that recovers an older rotation returns that receipt even if its own clean-up fails.

## `schemas/common.schema.json`

- `refusal_data.reason` gains `client_directory`. `role` already has `output_file`, and `path` exists.
- `choices` already exists and is used unchanged.
- The client's current `role: "secret_out"` isn't in the schema. It becomes `output_file`.

## Unchanged

The catalogue, the envelope schema and its next-step texts, the attempt and store schemas, the HTTP surface, and every existing vector.

## `../state-machines.md`

- `recorded` and `sent` can also move to `discarded`, as the code allows today. `discarded` is saved before the record is deleted.
