# Data model: Slice 2 join and governance complete

Record changes for store format 2. Owners are single writers (P3). Every existing family keeps
record `schema_version` 1 (enums widened in place, fenced by format 2). WP01 turns these into
closed store schemas.

| Family | Owner | Change | Key | Fields (new or changed) |
|---|---|---|---|---|
| `storage/meta` | storage | changed | `meta` | `format_version` 2 |
| `storage/migrations` | storage (seam PR) | rows written by the seam's migrator | sequence | defined by the seam PR; slice 2's step adds one row |
| `membership/join_intents` | membership | changed | intent id | `state` adds `offered`, `choosing_workspace` (`cancelled` exists); `offer` (by, project, role); `workspace` (reference, mapping id) |
| `membership/acknowledgements` | membership | changed | (session id, scope key) | scope key `project` or `program:<id>` (disjoint, R1-15); `state` `current` or `stale` (exists); `digest` |
| `governance/approvals` | governance | changed | approval id | `kind` adds `workspace_mapping` (per-intent mint approval) |
| `governance/workspace_mappings` | governance | new or folded into approvals (WP01 decides, no new family unless needed) | (base or machine, project, workspace reference) | `approved_by`, `approved_at` (R1-10) |
| `governance/policies` | governance | revisions after 1 | (project, revision) | unchanged shape; digest includes exceptions; version-1 exports keep their digest (R1-6) |
| `governance/programs` | governance | new | program id | `projects`, `directives`, `digest`, `revision` |
| `governance/exceptions` | governance | new | (scope, name) | `scope` (project, role or base), `rule`, `valid_until` |
| `identity/lockouts` | identity | new | pre-authentication subject | `failures`, `window_start`, `until` (R1-7) |
| `identity/credentials` | identity | changed | credential id | `renewed_at`; hash replaced on renewal after a uniqueness check (R1-8) |

## State transitions

Join intent: `available → offered` (offer), `offered → choosing_workspace` (accept, when the
workspace is not mapped), `offered → available` (decline), `available → choosing_workspace`
(scope chosen, workspace not mapped), `choosing_workspace → awaiting_approval` (map this clone,
or the role needs approval), `choosing_workspace → awaiting_acknowledgement` (approved clone),
any non-terminal `→ cancelled` (`session cancel`), plus the slice-1 transitions. Mint and
continuity rejoin recheck the effective digest; on a mismatch the intent keeps its approvals
and returns to `awaiting_acknowledgement` with the replacement policy (R1-12).

Acknowledgement: `current → stale` (publish of a changed digest for its scope, or a program
change), `stale → current` (acknowledge the current digest, bound to the authenticated session
and its scope). A missing program row reads `none`.

## Invariants

- A gated write commits only if the session's acknowledgement for the effective digest is
  current in the write's own transaction; a saved receipt is released only after the same
  check (R1-13).
- A workspace mapping matches only the same base or machine, project and reference; an omitted
  reference never matches (R1-10).
- A lockout is keyed by the pre-authentication subject and checked before verification (R1-7).
- A renewal never leaves two credentials with one hash (R1-8).
- A migration step and its journal row commit in one transaction (seam).

## Externally visible events

- `instruction_changed` system message to each affected live session at republication
  (body: scope, new digest, the inspect command).
