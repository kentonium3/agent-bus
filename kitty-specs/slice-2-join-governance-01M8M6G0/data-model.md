# Data model: Slice 2 join and governance complete

Record changes for store format 2. Owners are single writers (P3). Field lists follow the
data model's record families; WP01 turns them into closed store schemas.

| Family | Owner | Change | Key | Fields (new or changed) |
|---|---|---|---|---|
| `storage/meta` | storage | changed | `meta` | `format_version` 2 |
| `storage/migrations` | storage | first real rows | sequence | `from_version` 1, `to_version` 2, `snapshot`, `generation_before`, `generation_after`, `started_at`, `finished_at`, `result` |
| `membership/join_intents` | membership | changed | intent id | `state` adds `offered`, `choosing_workspace`, `cancelled`; `offer` (by, project, role); `workspace` (reference, approval id) |
| `membership/acknowledgements` | membership | changed | (session id, scope) | scope `project` or a program id; `state` `current` or `stale`; `digest` |
| `governance/approvals` | governance | changed | approval id | `kind` adds `workspace_mapping` |
| `governance/policies` | governance | revisions after 1 | (project, revision) | unchanged shape; digest includes exceptions |
| `governance/programs` | governance | new | program id | `projects`, `directives`, `digest`, `revision`, `enabled` |
| `governance/exceptions` | governance | new | (scope, name) | `scope` (project, role or base), `rule`, `valid_until` |
| `identity/lockouts` | identity | new | subject hash | `failures`, `window_start`, `until` |
| `identity/credentials` | identity | changed | credential id | `renewed_at`; hash replaced on renewal (old hash index removed) |

## State transitions

Join intent (state machines, Join flow): `available → offered` (offer), `offered →
choosing_workspace` (accept), `offered → available` (decline), `available →
choosing_workspace` (scope chosen), `choosing_workspace → awaiting_approval` (map this clone,
or the role needs approval), `choosing_workspace → awaiting_acknowledgement` (approved
clone), any non-terminal `→ cancelled` (`session cancel`), plus the slice-1 transitions.

Acknowledgement: `current → stale` (publish of a changed digest for its scope), `stale →
current` (acknowledge the current digest).

## Invariants

- A session's gated write needs a `current` project acknowledgement for the scope's current
  digest.
- A workspace approval is bound to exactly one intent and consumed by its mint.
- A lockout is checked before verification and keyed by the presented credential's hash, so
  it cannot tell a known credential from an unknown one.
- Migration writes the journal row and the format in the same transaction; the snapshot is
  complete before that transaction starts.

## Externally visible events

- `instruction_changed` system message to each affected live session at republication
  (body: scope, new digest, the inspect command).
