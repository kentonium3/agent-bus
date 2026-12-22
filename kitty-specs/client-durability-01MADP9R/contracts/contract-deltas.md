# Contract changes: Client durability follow-ups

All in `docs/design/slice-1-contracts/`, recorded as freeze row D115.

## `surfaces.md`

- **Attempts, prospective secrets**: a credential, secret file or proof counts as saved only when it is confirmed on disk. A recovery confirms what an earlier attempt left in place before it settles, and confirms its record before it sends.
- **Attempts, `--secret-out`**: a path inside the client's config or state folder, with links and letter case resolved, is `unsafe_location` (exit 2) with `data` `role` `output_file`, `path`, `reason` `client_directory` and `choices` that name an allowed place (plan AD-7). Nothing is sent. On the first run no attempt is recorded. On `--attempt` the attempt is kept, and the reply has its reference and command.
- **Attempts, settlement**: a reply offers an attempt only while its record exists. If only clean-up fails, the command returns its own result and a later save finishes the clean-up.
- **Attempts, discard**: `--discard` first saves the record as `discarded`, then removes its pending entry, then deletes the record. A record in that state is never sent. After a failure the same command can be run again.
- **Attempts, locking**: a command holds the attempt lock from before its record is visible until it ends. Another `--attempt` waits.

## `schemas/common.schema.json`

- `refusal_data.reason` gains `client_directory`. `role` already has `output_file`, and `path` exists.
- `choices` already exists and is used unchanged.
- The client's current `role: "secret_out"` isn't in the schema. It becomes `output_file`.

## Unchanged

The catalogue, the envelope schema and its next-step texts, the attempt and store schemas, the HTTP surface, and every existing vector.

## `../state-machines.md`

- `recorded` and `sent` can also move to `discarded`, as the code allows today. `discarded` is saved before the record is deleted.
