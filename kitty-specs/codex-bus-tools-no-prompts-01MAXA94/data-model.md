# Data model: Codex uses the bus tools without per-command approval

No store record, wire record or migration changes. Three local entities.

## Pre-approval list (installer data, `internal/install/codexconfig.go`)

| Field | Value |
|---|---|
| approved | ordered list of 23 tool names: `join_form`, `join_acknowledge`, then the 21 everyday tools in descriptor order |
| held | `["wake_configure"]` (Kent, 2026-12-27); the installer writes nothing for a held tool |

Invariants (NFR-001, tested):
- `approved` and `held` are disjoint.
- `approved ∪ held` equals the 24 tool names served (`properties.tools.const[*].name` in the
  frozen slice-4a `mcp-tools.schema.json`).
- Moving a name between the lists is the whole change for a new ruling.

## Codex server entry (`[mcp_servers.agent-bus]` in the selected `config.toml`, D134)

| Part | Written by the installer | Kept from the file |
|---|---|---|
| `command`, `args`, `tool_timeout_sec` | always rewritten | never |
| `[...env]` | only the resolved profile variables | never |
| `[...tools.<t>]` present in the file | its value is never changed | the value is kept: with or without `approval_mode`, any value, any tool name (served, held or unknown); on `replaced` and `replaced_legacy` comments and blank lines inside the entry are dropped and spacing is normalised, and the backup keeps the old text (post-plan r1 note 9) |
| `[...tools.<t>]` absent, `t` in `approved` | appended with `approval_mode = "approve"`, in list order, after the present ones | — |
| `[...tools.<t>]` absent, `t` held | nothing | — |
| any other key or subtable (for example `default_tools_approval_mode`) | — | the run is refused `unsafe_location`, role `codex_config`, reason `unsupported_form`, before any write (R2-6, unchanged) |

Cases (unchanged names, D134): `created` (no entry), `unchanged` (bytes equal, no backup),
`replaced` (our entry, different bytes, backup first), `replaced_legacy` (Python entry replaced
whole, backup first; its present `tools.<t>` subtables are kept as for `replaced`, post-plan r1
fold 4), refusals `foreign_entry` and `unsupported_form` before any write.

Transition of an upgraded install: pre-mission entry (2 approve values) -> `replaced` with backup
-> 23 approve values plus every operator value -> next run `unchanged`.

## Refusal `location_not_writable` (client-local, `internal/cli`)

| Field | Value |
|---|---|
| code | `location_not_writable` (catalogue code 87) |
| status, exit, http, retry, owner | `refused`, 2, none, false, `cli` |
| data | `{"role": <role>}`: one of the reachable leaf roles `bearer_store`, `config` (the client config directory create, `bearers.go:110`) or `attempts`; the classifying directory variant reports `attempts` for both attempt-store directories (`attempts` and `attempt-locks`, which `newReference` names today, `attempts.go:150-151`) (post-plan r2 N6, 2026-12-28; the earlier list named `attach`, `channel`, `policy` and the enrol request role, which never raise it) |
| raised when | on Unix, under a `Local` marked for a participant operation (`message.send`, `message.reply`, `message.ack`, `message.reconcile`, `work.assign`, `work.begin`, `work.defer`, `work.finish`, `work.cancel`, `governance.acknowledge`, `session.join`, `enroll.advance`), the mutating call (open for write or create, mkdir, rename, write) at the bearer store (its config-directory create included) or the attempt store fails with errno EROFS, EACCES or EPERM (post-plan r1 folds 2 and 5; `WriteConfig`, earlier "the client config write", cut by post-plan r2 N3, 2026-12-28) |
| never raised when | an ownership, mode, type or link check fails (those wrap `os.ErrPermission`, not an errno, and stay `unsafe_location`); a `Stat` or `Lstat` fails; fsync or unlink fails; the write is `WriteConfig` (post-plan r2 N3) or to an attach, enrol-request, policy or channel file; the `Local` is not marked (seat, launcher, status line, Claude, hosted, install, the MCP servers, `wake.configure`); or on Windows (unchanged, known limit) |
