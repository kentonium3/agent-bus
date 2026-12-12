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
- Needs the client configuration for `provider_program`. *(Revised 2026-12-12, F-09.)* The program is resolved with `exec.LookPath` and then made absolute with `filepath.Abs` against the directory `launch print` runs in, before rendering. The version floor (`launcher.ClaudeCode{}.CheckVersion`) is checked on that exact absolute path, which is also the path printed. A relative `provider_program` can therefore never resolve differently after the line changes directory.

## Result (`--json`: exactly one JSON document on stdout)

| Code | When | `data` |
|---|---|---|
| `ok` | `F` was absent; minted and published | see below, `mode` `"new"` |
| `unchanged` | `F` present (either mode) | see below |
| `usage_invalid` | relative `F`; CR, LF, U+2028 or U+2029 in `F`, `P` or the resolved executable path; `P` not a directory | null |
| `credential_missing` | no client configuration | null |
| `unsafe_location` | `F` is not owner-only, or is a reparse point or link; on Windows, also when `F`'s existing immediate parent fails `platform.CheckOwnerOnly`: wrong owner, permissive DACL or reparse point (F-03, 2026-12-12) | `{"role": "wake_config", "path": <the refused path, F or its parent>}` |
| `state_conflict` | `F` is not a wake file for `attach --conversation C`; or `--resume` with no `F` | null |
| `busy` | publication was blocked by a sharing or access violation after the bounded retry. *(F-08, 2026-12-12)* A replacing publication uses `platform.WriteAtomicStrict`, which never replaces an open destination, so `busy` always means the destination is unchanged. The non-strict fallback can rename and then fail, so it is not used here. A first publication uses the existing no-replace hard link. | `retry_after_seconds` 1 |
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

- Windows: `Set-Location -LiteralPath '<P>' -ErrorAction Stop; & '<executable>' '<argv[0]>' … '<argv[n]>'`. *(F-09, 2026-12-12)* A failed directory change must stop the line, so the provider never starts in the wrong directory. N1 proves this empirically. If `-ErrorAction Stop` does not stop the rest of an interactive line on both PowerShell 5.1 and 7.x, the implementer uses `if (Set-Location -LiteralPath '<P>' -PassThru -ErrorAction SilentlyContinue) { & … }` instead.
- Elsewhere: `cd -- '<P>' && '<executable>' '<argv[0]>' …`.
- `<executable>` is the absolute path described under Grammar.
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


## Correction 2026-12-12 (WP01 implementation finding; orchestrator ruling, reported to the lead)

The frozen envelope (`docs/design/slice-1-contracts/schemas/envelope.schema.json`, the `code: ok` branch) requires `next_step: null` on `ok`, and the same holds for `unchanged`. Wherever this contract puts a command in `next_step.command` on an `ok` or `unchanged` result, that command goes in `data` instead: `data.command` for `launch print`, and `data.next_command` for `enroll advance`. `next_step` stays null on those results. Non-ok results (refusals, `outcome_unknown`, and boundary codes the envelope allows a next step on) keep `next_step.command` as written. The frozen envelope is not amended.


## Correction 2026-12-12 (WP01 review cycle 1, finding R1-2)

On a `busy` refusal, `retry_after_seconds` goes in the top-level envelope field, where `contract.Refusal.RetryAfter` already puts it. `data` uses the shared `refusal_data` shape and does not repeat it.
