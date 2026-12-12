# Contract draft: `agent-bus launch print` (v1)

Status: planning draft. Under charter P2, the first work package publishes this as:
- `docs/design/slice-1-contracts/schemas/cli/launch.print.response.schema.json` (`urn:agent-bus:contract:cli.launch.print.response:1`);
- a `surfaces.md` section next to "The wake channel: agent-bus attach";
- vectors in `vectors/cli-local.json`;
- a `freeze.md` change-log entry.

All of these land before the implementation.

## Grammar

```text
agent-bus launch print --wake-config F [--resume] [--workspace P] [--json]
```

- Operation id `launch.print`. Local; no bearer, no bus request, no seat or reservation state (FR-002, C-002).
- `F`: absolute native path. If absent, `C` is minted and `F` is published owner-only through the shared wake publisher (first reference wins under concurrency). If present, `F` is read owner-only and must match `local.wake-config`.
- `--resume`: render the resume line for `F`'s reference. It requires `F` to exist, else `state_conflict`.
- `--workspace P`: the directory the line changes to. Defaults to the current directory. Must be an existing directory.
- Needs the client configuration for `provider_program`, and checks the provider version floor (`launcher.ClaudeCode{}.CheckVersion`) as `install configure --wake-config` does.

## Result (`--json`: exactly one JSON document on stdout)

| Code | When | `data` |
|---|---|---|
| `ok` | `F` was absent; minted and published | see below, `mode` `"new"` |
| `unchanged` | `F` present (either mode) | see below |
| `usage_invalid` | relative `F`; CR, LF, U+2028 or U+2029 in `F` or `P`; `P` not a directory | null |
| `credential_missing` | no client configuration | null |
| `unsafe_location` | `F` or its parent is not owner-only, or is a reparse point or link | `{"role": "wake_config", "path": F}` |
| `state_conflict` | `F` is not a wake file for `attach --conversation C`; or `--resume` with no `F` | null |
| `busy` | publication was blocked by a sharing violation after the bounded retry | `retry_after_seconds` 1 |
| `unsupported` | the provider is below the version floor | as today |

Success `data`:

```json
{
  "conversation_ref": "<C>",
  "mode": "new | resume",
  "wake_config_file": "<contract path of F>",
  "workspace": "<contract path of P>",
  "executable": "<contract path of the resolved provider>",
  "argv": ["--session-id|--resume", "<C>", "--strict-mcp-config", "--mcp-config", "<native F>",
           "--dangerously-load-development-channels", "server:agent-bus"],
  "command": "<one line for the host shell>"
}
```

`next_step.command` is `data.command` when it is 300 characters or fewer (the existing `nextStepCommand` rule). Without `--json`, stdout is `data.command` followed by one newline.

## Rendering rule (FR-004)

- Windows: `Set-Location -LiteralPath '<P>'; & '<executable>' '<argv[0]>' … '<argv[n]>'`.
- Elsewhere: `cd -- '<P>' && '<executable>' '<argv[0]>' …`.
- Every word is single-quoted. On PowerShell, `'` and the smart single quotes `‘ ’ ‚ ‛` are doubled. On POSIX, `'` becomes `'\''`.
- The argv shape is `launcher.ProviderArgs`, shared with the managed launcher.

## Secrets (FR-005)

The command reads no bearer store, registration secret, launch proof or channel state, and writes none of them to output. The wake file carries `command`, `args` and `env: {}` only.

## Black-box cases (vectors)

| Vector id | Asserts |
|---|---|
| `cl-launch-new` | absent `F` → `ok`, `mode` `new`, `argv[0]` `--session-id`, `argv[1]` equals `F`'s reference, and the schema validates |
| `cl-launch-resume` | rerun with `--resume` → `unchanged`, `argv[0..1]` = `--resume C` with the same `C` |
| `cl-launch-unsafe` | a group-readable `F` (POSIX fixture) → `unsafe_location`, `data.role` `wake_config`, stdout is one JSON document |
