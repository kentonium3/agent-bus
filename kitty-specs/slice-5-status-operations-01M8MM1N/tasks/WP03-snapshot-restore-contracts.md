---
work_package_id: WP03
title: 'Contracts: snapshot, restore, compact and migrate-report schemas and vectors'
dependencies:
- WP01
requirement_refs:
- FR-008
- FR-009
- FR-010
- FR-011
- FR-015
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: bf9a1bd0290c6b57d0c5545c6f9fd2dd80811af5
created_at: '2026-11-29T22:31:23.609176+00:00'
subtasks:
- T012
- T013
- T014
- T015
- T016
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-5-contracts/
create_intent:
- docs/design/slice-5-contracts/schemas/http/controller.snapshot.request.schema.json
- docs/design/slice-5-contracts/schemas/http/controller.snapshot.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.snapshot.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.restore.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.compact.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.migrate.response.schema.json
- docs/design/slice-5-contracts/schemas/local/snapshot-manifest.schema.json
- docs/design/slice-5-contracts/vectors/snapshot.json
- docs/design/slice-5-contracts/vectors/restore.json
- docs/design/slice-5-contracts/vectors/compact.json
- docs/design/slice-5-contracts/vectors/migrate-report.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-5-contracts/schemas/http/controller.snapshot.request.schema.json
- docs/design/slice-5-contracts/schemas/http/controller.snapshot.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.snapshot.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.restore.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.compact.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.migrate.response.schema.json
- docs/design/slice-5-contracts/schemas/local/snapshot-manifest.schema.json
- docs/design/slice-5-contracts/vectors/snapshot.json
- docs/design/slice-5-contracts/vectors/restore.json
- docs/design/slice-5-contracts/vectors/compact.json
- docs/design/slice-5-contracts/vectors/migrate-report.json
role: implementer
tags: []
tracker_refs: []
---

# WP03: Contracts: snapshot, restore, compact and migrate-report schemas and vectors

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Write the slice-5 schemas and vectors for `controller.snapshot`, the snapshot manifest, `controller
restore`, `controller compact` and the extended `controller migrate`, realizing exactly the
`vectors/{snapshot,restore,compact,migrate-report}.json` ids that WP01 froze in
`docs/design/slice-5-contracts/contract-tests.md`.

## Context

WP01 created `docs/design/slice-5-contracts/` with `surfaces.md` (sections snapshot, restore, compact,
`controller migrate`, the post-restore runbook) and the index. They are normative; read them first and
change neither. Product WPs implement against your schemas: WP13 serves `controller.snapshot`; WP14
implements restore and compact; WP15 the migrate extension; WP16 the CLI result shapes; WP18 runs the
rehearsals.

**Online snapshot** (`POST /v1/controller/snapshot`, operator bearer, unkeyed, body `{"schema_version": 1}`
only): authorized in a short read transaction, then the seam's `SnapshotStore` copies outside any write
transaction; generation unchanged; `ok` data = the manifest plus the snapshot basename. The manifest is the
seam's exported `migrate.Manifest`, json members exactly `format_version` (integer), `generation`,
`last_sequence` (integers ≥ 0), `sha256` (64 lowercase hex), `taken_at` (RFC 3339 UTC), `hat`, `origin`
(strings); the file is `<root>/snapshots/store-f<format>-g<generation>-<sha256[:12]>.db` with
`<name>.manifest.json` beside it, published only after the database (a manifest exists only for a complete
snapshot). A repeat with identical bytes returns the existing manifest. The snapshots directory unsafe →
`state_conflict` (409) with `role` `snapshot_directory`.

**Restore** (CLI `agent-bus controller restore --root P --snapshot NAME [--confirm DIGEST]`, local, server
stopped, holding `storage.LockRoot` throughout). It is an identity epoch reset: every base, session and
operator credential and every registration key is revoked; every non-terminal session is retired; every open
obligation's delivery is stalled by rule `restore` (alerts kept for the next lead; never re-offered); a fresh
operator credential is minted and its secret written only to `<root>/operator.bearer` (owner-only), never
printed; the result names only the file. Refusals (plan.md table): server running `busy`
(`retry_after_seconds`); name not a plain basename, or absent, `not_found` (name never echoed); snapshot or
directory not owner-only `unsafe_location` `role` `snapshot`; manifest missing or invalid `record_corrupt`
`role` `snapshot_manifest`; decoded store's hash, format, generation, last sequence, hat or origin differs
from the manifest `record_corrupt` `role` `snapshot` + `member`; manifest hat or origin differs from the
root's endpoint `state_conflict` `member` `hat`|`origin`; snapshot format differs from the binary's
`migration_required` `from_version`; no `--confirm` `confirmation_required` with `expected_digest` = lowercase hex
SHA-256 of the UTF-8 JSON array `["<manifest sha256>","<live store.db sha256>"]` (no spaces), computed under the held lock. Every refusal leaves `store.db` byte-for-byte unchanged. A
crash leaves the old or the new store; re-running the same restore completes it.

**Compact** (CLI `controller compact --root P`, local, server stopped, holding `LockRoot`): `bbolt.Compact`
to `store.db.next`, strict reopen, content digest equal to the live store's, unique backup
`store.db.replaced-<generation>-<utc time>`, atomic replace; writes no record; with freed pages the file is
strictly smaller. Server running `busy`; digest mismatch `internal_error` (nothing replaced).

**Migrate extension.** The seam (8df45d9f) already ships `controller migrate --root P` with the frozen
slice-1 schema `urn:agent-bus:contract:cli.controller.migrate.response:1` (data `root`, `from_version`,
`to_version`, `steps[]` of `{from, to, name, generation_before, generation_after}`, `snapshot` nullable) and
the frozen vectors `cl-migrate-busy` and `cl-migrate-current`. Slice 5 adds `--plan` (pending steps, no
change; `unchanged` when none) and `--journal` (the `storage/migrations` rows as views `{sequence,
from_version, to_version, generation_before, generation_after, started_at, finished_at|null, result}`,
never the snapshot path). Your slice-5 schema is a superset: the seam's run output must still validate
against it unchanged. Give it a new version id in this package,
`urn:agent-bus:contract:cli.controller.migrate.response:2`, unless contract-standard.md "Versioning" says
otherwise (check; if it does, follow it and say why in the schema `description`). Never edit the slice-1
schema.

**Coverage rule** (check 7): every code your response schemas list needs a vector for that operation
(shared-layer codes once anywhere; `internal_error` needs a CLI step asserting it, via the relay pattern of
slice-1 `cli-first-uncertain`, or a local fault vector marked `ci: false` if the index says so). Steps that
call borrowed slice-1 operations (identity.issue, identity.revoke, work.assign, work.finish, message.read,
session.join, ...) name `urn:agent-bus:contract:envelope:1` as their `expect.schema`; their request schemas
were copied by WP01.

Depends on: WP01.

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.

**Shared contract files (lead rulings 21:38Z; binding).** Slice 5 adds only its OWN rows and sections. Do
NOT edit `common.schema.json` or `envelope.schema.json` (originals or WP01's copies), any catalogue entry,
`surfaces.md`, `contract-tests.md`, or the slice-1 `controller.migrate` schema and vectors. The frozen
`common#refusal_data` `role` enum lacks the snapshot roles, so your schemas define their own refusal-data
superset, referencing common definitions read-only. Slice 2 is editing in place: common.schema.json (intent
states, choices, ack scope, readiness item), the envelope (`acknowledgement_required`, the
`wake_not_observed` const), ten response schemas' code enums, surfaces.md wording for
kentonium3/agent-bus#12 items 1 to 6 and the Join, Sessions and storage-meta format 2 text, 21 frozen
`session.status` expectations, 27 `wake_not_observed` literals and `team.json`, and the `wake_not_observed`
catalogue text; never touch any of them. A new catalogue code, an in-place edit, or a needed id missing from
WP01's index is a STOP and report.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP03 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T012: Snapshot HTTP, CLI and manifest schemas

**Purpose**: The online snapshot and manifest contracts.

**Steps**:
1. `schemas/http/controller.snapshot.request.schema.json` (`$id`
   `urn:agent-bus:contract:op.controller.snapshot.request:1`): `{schema_version: 1}` only,
   `additionalProperties: false`.
2. `schemas/http/controller.snapshot.response.schema.json` (`$id` `...op.controller.snapshot.response:1`):
   envelope `allOf`, `operation` const, `code` enum (`ok` plus the refusals the index asserts, plus the
   shared-layer codes your vectors cover), `ok` data `{snapshot: <basename pattern store-f\d+-g\d+-[0-9a-f]{12}\.db>,
   manifest: {$ref local.snapshot-manifest:1}}`, refusal data with `role` `snapshot_directory`.
3. `schemas/cli/controller.snapshot.response.schema.json` (`$id` `...cli.controller.snapshot.response:1`):
   pass-through of the server result plus client-side codes.
4. `schemas/local/snapshot-manifest.schema.json` (`$id` `urn:agent-bus:contract:local.snapshot-manifest:1`):
   exactly the seven members, all required, `additionalProperties: false`, `sha256` pattern
   `^[0-9a-f]{64}$`.

**Files**: four schemas (~220 JSON lines).

**Validation**: `validate --deferred --files <paths>` no finding.

### Subtask T013: Restore, compact and migrate CLI schemas

**Purpose**: The local maintenance command contracts.

**Steps**:
1. `schemas/cli/controller.restore.response.schema.json` (`$id` `...cli.controller.restore.response:1`):
   codes `ok`, `busy`, `not_found`, `unsafe_location`, `record_corrupt`, `state_conflict`,
   `migration_required`, `confirmation_required`, `usage_invalid` (as the CLI grammar answers), each with its
   data from the Context table; `ok` data = `{root, snapshot, credentials_revoked, registration_keys_revoked,
   sessions_retired, work_stalled, alerts, operator_bearer_file: "operator.bearer", backup}` where `backup`
   is a basename and nothing carries the secret; `confirmation_required` data `{expected_digest}` 64 hex.
2. `schemas/cli/controller.compact.response.schema.json` (`$id` `...cli.controller.compact.response:1`):
   `ok` data `{root, bytes_before, bytes_after, digest, generation, backup}` (digest = content digest hex;
   generation unchanged by compaction), refusals
   `busy`, `internal_error`, `usage_invalid`.
3. `schemas/cli/controller.migrate.response.schema.json` (slice-5 copy; id as in Context): the seam's `ok`
   and `unchanged` data unchanged, plus a `plan` form (`{root, from_version, to_version, pending: [{from,
   to, name}]}`) and a `journal` form (`{root, rows: [journal view]}`), with `oneOf` by form; the seam's
   refusal codes kept.
4. Copy the seam's exact codes from the slice-1 `cli/controller.migrate.response.schema.json`; do not drop
   one.

**Files**: three schemas (~350 JSON lines).

**Validation**: as T012. Also check the slice-1 vectors `cl-migrate-busy` and `cl-migrate-current`
expected bodies validate against your schema: extract them to a temporary directory outside the
repository and validate them there with the test-only validator; add nothing to the package.

### Subtask T014: vectors/snapshot.json

**Purpose**: Realize every `snap-*` id.

**Steps**:
1. `suite` `snapshot`, `surface` `http`, setup `team`.
2. ok: POST with the operator bearer; `snapshot_inspect` the published file and manifest; read status (or the
   store meta through a `store` step) before and after to show the generation unchanged.
3. Repeat with no write in between: same manifest returned; `snapshots.taken` counter (`counter_wait`).
4. `unauthenticated`, `forbidden` (session bearer), `request_invalid` (an extra member), and the
   `state_conflict` `snapshot_directory` case (harness makes `snapshots/` group-writable, `write_file` /
   `make_dir` as slice-1 does; mark `ci: false` if it needs a fault injector on a platform).

**Files**: `vectors/snapshot.json` (~350 JSON lines).

**Validation**: `validate --deferred --files vectors/snapshot.json docs/design/slice-5-contracts` no finding.

### Subtask T015: vectors/restore.json

**Purpose**: Realize every `rs-*` id, including `rs-operator-after-restore`.

**Steps**:
1. `suite` `restore`, `surface` `cli` (or `rehearsal` per the index), setup `team`.
2. Refusals, each followed by a `file_inspect` asserting `store.db`'s sha256 is unchanged: `busy` (server
   running); `not_found` (a name with `/` and an absent name; assert the name is not echoed);
   `unsafe_location` (`file_mutate` `chmod`, POSIX); manifest removed (`file_mutate` `delete`;
   `record_corrupt` `snapshot_manifest`); one changed byte in the database (`file_mutate` `flip_byte`;
   `record_corrupt` `snapshot` `member` `sha256`); a manifest edited to another `generation` and to another
   `last_sequence` (`set_json_member`, then `rename` to match; `record_corrupt` `member`); a manifest edited
   to another hat or origin (`state_conflict` `member` `hat`/`origin`); a manifest edited to another
   `format_version` (`migration_required` `from_version`); no `--confirm` (`confirmation_required` with
   `expected_digest` bound to a variable). The binding check order (plan.md "Restore check order")
   decides each expected code. A consistent snapshot of a foreign store is covered by WP14 unit tests,
   not a vector.
3. Success: re-run with `--confirm <expected_digest>`; `ok`; then: the old operator bearer and a worker's old
   session and base bearers are refused (`unauthenticated`/as surfaces.md states); a registration key issued
   before the snapshot fails to register; a revocation made after the snapshot still holds;
   `rs-operator-after-restore`: read the new `operator.bearer` (`read_file` into a variable) and issue a
   registration key with it (`identity.issue` `ok`); the bearer secret never appears in any CLI stdout or
   stderr (`stderr_assert`/`forbid_markers`).
4. Work: a snapshot holding an untouched outstanding assignment; after restore the same delivery id, effect
   key and single obligation exist (`store` steps), the delivery is `stalled` by rule `restore`, a fresh
   worker session is not offered it, and the next lead session receives the `delivery_stalled` alert.
5. A pre-restore attempt replayed after re-registration creates no work (refused, no new obligation).

**Files**: `vectors/restore.json` (~1,000 JSON lines).

**Validation**: as T014 for `vectors/restore.json`.

### Subtask T016: vectors/compact.json and vectors/migrate-report.json

**Purpose**: Realize every `cmp-*` and `mig-*` id.

**Steps**:
1. `vectors/compact.json` (`suite` `compact`, `surface` `cli`, setup `team`): `busy` with the server
   running; ok after stop on a store with freed pages (seed and delete records through the server first),
   asserting `bytes_after < bytes_before`, equal digest, backup present (`file_inspect`), and strict reopen
   by starting the server and reading status.
2. `vectors/migrate-report.json` (`suite` `migrate-report`, `surface` `cli`, setup `root`): `--plan` on a
   current store `unchanged` with empty `pending`; `--journal` on a store with no applied step returns
   `rows: []`; any `busy` case the index lists. Vectors that need a real step are slice 5b; the synthetic
   step lives in WP15's unit tests, not here.

**Files**: two vector files (~400 JSON lines total).

**Validation**: as T014 for both files.

## Acceptance

Runnable with only WP01 merged:

```sh
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --deferred \
  --files schemas/http/controller.snapshot.request.schema.json,schemas/http/controller.snapshot.response.schema.json,schemas/cli/controller.snapshot.response.schema.json,schemas/cli/controller.restore.response.schema.json,schemas/cli/controller.compact.response.schema.json,schemas/cli/controller.migrate.response.schema.json,schemas/local/snapshot-manifest.schema.json,vectors/snapshot.json,vectors/restore.json,vectors/compact.json,vectors/migrate-report.json \
  docs/design/slice-5-contracts        # no finding in these files
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-1-contracts   # exits 0
GOTOOLCHAIN=go1.27.4 go test ./internal/contracttest/gates/...
```

No acceptance step needs a WP that is not in `dependencies`. The full package gate is WP04's.

## Definition of Done

- Seven schemas and four vector files exist; every `snap-*`, `rs-*`, `cmp-*`, `mig-*` id of the index has
  exactly one vector and no other id is present.
- Every listed code is covered (check 7 clean for these schemas in a full validate).
- The seam's frozen migrate outputs validate against the slice-5 migrate schema.
- No result carries a bearer secret, a path other than the stated basenames and the `root` the operator
  passed (echoed as slice-1 local results do), or a hash other than the manifest/confirm/content digests.
- Per-subtask completion recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- The restore vectors are long; keep each vector to one behaviour so a failure names its cause.
- A borrowed operation's step naming its slice-1 response schema fails ("no local schema"): use the
  envelope id.
- Windows owner-only semantics differ: mark platform-specific permission vectors per the slice-1 pattern.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Each refusal vector asserts `store.db` is unchanged.
- `rs-operator-after-restore` exists and asserts the secret never reaches stdout/stderr.
- The migrate schema is a strict superset of the seam's; the slice-1 schema and vectors are untouched.
- Ids match the index exactly.
