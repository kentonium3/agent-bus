# Contract changes: Client durability follow-ups

All in `docs/design/slice-1-contracts/`, recorded as freeze row D115.

## `surfaces.md`

- **Attempts, prospective secrets**: a credential, secret file or proof counts as saved only when it is confirmed on disk. A recovery confirms what an earlier attempt left in place before it settles, and confirms its record before it sends.
- **Attempts, `--secret-out`**: a path inside the client's config or state folder, with links and letter case resolved, is `unsafe_location` (exit 2) with `data` `{"role": "output_file", "path": P, "reason": "client_directory"}`. Nothing is sent. On the first run no attempt is recorded. On `--attempt` the attempt is kept, and the reply has its reference and command.
- **Attempts, settlement**: a reply offers an attempt only while its record exists. If only clean-up fails, the command returns its own result and a later save finishes the clean-up.
- **Next-step text**: with reason `client_directory`, the text is the one in plan AD-7 instead of the catalogue text.

## `schemas/common.schema.json`

- `refusal_data.reason` gains `client_directory`. `role` already has `output_file`, and `path` exists.
- The client's current `role: "secret_out"` isn't in the schema. It becomes `output_file`.

## Unchanged

The catalogue, the attempt and store schemas, the HTTP surface, and every existing vector.
