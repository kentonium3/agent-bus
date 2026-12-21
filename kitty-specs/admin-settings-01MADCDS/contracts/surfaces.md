# Surfaces: Admin settings file and admin role

IC-01 turns these into schemas and vectors. Shapes not listed are unchanged.

## New commands (local, no bearer, no HTTP)

| Command | Class | Result data |
|---|---|---|
| `agent-bus controller settings check --root <R>` | admin | `valid`, `failures[]`, `projects[]` with each value and its source, `warnings[]`, `store_checks`: `checked` or `unchecked` |
| `agent-bus controller settings init --root <R>` | admin | `path`, `sha256` |
| `agent-bus governance convert --export-file <F> --out <G> [--root <R>]` | operator | `dropped[]` pointers, `out`, `comparison`: `checked` or `unchecked`, `differs[]` |

`agent-bus --help admin` lists the admin commands. `agent-bus --help` no longer does.

## Changed results

| Surface | Change |
|---|---|
| `controller.status` | Gains `admin_settings {path, sha256, schema_version}`, `admin_settings_unmatched[]`, `admin_settings_constrained[]`, `combination_warnings[]`, `short_lease[] {project, seconds, reason}`, `default_limit_roles[]` |
| `controller migrate` | Gains `admin_settings {path, sha256, superseded[]}` |
| `controller snapshot`, manifest | Gains `admin_settings {sha256, size}` |
| `controller start`, when it would stop a running controller | May refuse `admin_settings_invalid` before stopping anything |
| `install apply` | Carries the migration's own refusal and its `superseded[]` |
| `controller restore` | Resumes a pending restore without a new confirmation; refuses another snapshot while one is pending; asks for a new confirmation if its stage is damaged |
| Over-limit refusals | Gain `limit`, `occupancy`, `source: "admin_settings"`. Exception: a rule-retired resume keeps mission B's `not_member` / `session_retired` |
| Redeeming a seat launch when the role is full | `state_conflict` gains `reason: "role_full"`, `seat`, and the command `agent-bus seat status --seat <S>` |
| `program.status`, `program.configure` | Lose `floors` |
| Session join view | Keeps the effective `limit` and `capacity` |
| `governance.acknowledge`, `session.refresh`, `session.join` | No shape change |

## Refusals

| Code | Sent by | Data | Command |
|---|---|---|---|
| `admin_settings_invalid` | start, restart, `settings check` | `failures[]` | `controller settings check --root <R>`; after editing the listed members; for `unsafe_mode`, the OS repair command |
| `admin_settings_missing` | start | `path` | `controller settings init --root <R>` |
| `admin_setting_in_export` | plan, publish, `program.configure` | `members[]`, `required_version` for exports | The CLI adds the convert command for exports. An `--attempt` retry has no file name, so it gets the command without a path |
| `role_owner_ambiguous` | `commitment.create` | `limit_not_one`, `occupancy_above_one` | `--owner-seat` form when the holder has a known seat |
| `state_conflict` (existing) | start, `settings init`, migrate, compact, while a restore is unfinished | `pending: "restore"` | The restore command |

- Start refusals exit 2.
- The first two codes are local. Only the third and fourth join the CLI's accepted server codes.
- Catalogue text for these codes names no admin command or setting.
