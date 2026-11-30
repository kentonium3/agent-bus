---
work_package_id: WP01
title: 'Contract foundation: slice-5 package, surfaces, test index, copied schemas, package-aware shapetest, freeze section and CR text'
dependencies: []
requirement_refs:
- FR-001
- C-002
- C-003
- C-004
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 402db3a2fceb26c954fa1c65926bb42a7aacdb84
created_at: '2026-11-29T22:17:15.030648+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
- T007
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-5-contracts/
create_intent:
- docs/design/slice-5-contracts/README.md
- docs/design/slice-5-contracts/catalogue.json
- docs/design/slice-5-contracts/surfaces.md
- docs/design/slice-5-contracts/contract-tests.md
- docs/design/slice-5-contracts/schemas/common.schema.json
- docs/design/slice-5-contracts/schemas/envelope.schema.json
- docs/design/slice-5-contracts/schemas/events/alert.schema.json
- docs/design/slice-5-contracts/schemas/http/governance.acknowledge.request.schema.json
- docs/design/slice-5-contracts/schemas/http/governance.plan.request.schema.json
- docs/design/slice-5-contracts/schemas/http/governance.publish.request.schema.json
- docs/design/slice-5-contracts/schemas/http/identity.issue.request.schema.json
- docs/design/slice-5-contracts/schemas/http/identity.register.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.ack.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.delivery.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.read.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.reconcile.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.send.request.schema.json
- docs/design/slice-5-contracts/schemas/http/observation.report.request.schema.json
- docs/design/slice-5-contracts/schemas/http/project.configure.request.schema.json
- docs/design/slice-5-contracts/schemas/http/project.roster.request.schema.json
- docs/design/slice-5-contracts/schemas/http/session.join.request.schema.json
- docs/design/slice-5-contracts/schemas/http/session.status.request.schema.json
- docs/design/slice-5-contracts/schemas/http/work.assign.request.schema.json
- docs/design/slice-5-contracts/schemas/http/work.begin.request.schema.json
- docs/design/slice-5-contracts/schemas/http/work.finish.request.schema.json
- docs/design/slice-5-contracts/schemas/http/work.read.request.schema.json
- docs/design/slice-5-contracts/schemas/inputs/governance-export.schema.json
- docs/design/slice-5-contracts/schemas/store/identity-credentials.schema.json
- docs/design/slice-5-contracts/schemas/store/identity-registration_keys.schema.json
- docs/design/slice-5-contracts/schemas/store/manager-alerts.schema.json
- docs/design/slice-5-contracts/schemas/store/membership-sessions.schema.json
- docs/design/slice-5-contracts/schemas/store/messaging-deliveries.schema.json
- docs/design/slice-5-contracts/schemas/store/messaging-obligations.schema.json
- docs/design/slice-5-contracts/schemas/store/status-counters.schema.json
- docs/design/slice-5-contracts/schemas/store/status-observations.schema.json
- docs/design/slice-5-contracts/schemas/store/storage-meta.schema.json
- docs/design/slice-5-contracts/schemas/store/storage-migrations.schema.json
- docs/design/slice-5-contracts/schemas/store/storage-retry_keys.schema.json
- docs/design/slice-5-contracts/schemas/vector.schema.json
- docs/design/slice-5-contracts/vectors/fixtures/project.json
- docs/design/slice-5-contracts/vectors/fixtures/root.json
- docs/design/slice-5-contracts/vectors/fixtures/team.json
- docs/design/slice-5-contracts/vectors/fixtures/team_cli.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-5-contracts/README.md
- docs/design/slice-5-contracts/catalogue.json
- docs/design/slice-5-contracts/surfaces.md
- docs/design/slice-5-contracts/contract-tests.md
- docs/design/slice-5-contracts/schemas/common.schema.json
- docs/design/slice-5-contracts/schemas/envelope.schema.json
- docs/design/slice-5-contracts/schemas/events/alert.schema.json
- docs/design/slice-5-contracts/schemas/http/governance.acknowledge.request.schema.json
- docs/design/slice-5-contracts/schemas/http/governance.plan.request.schema.json
- docs/design/slice-5-contracts/schemas/http/governance.publish.request.schema.json
- docs/design/slice-5-contracts/schemas/http/identity.issue.request.schema.json
- docs/design/slice-5-contracts/schemas/http/identity.register.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.ack.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.delivery.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.read.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.reconcile.request.schema.json
- docs/design/slice-5-contracts/schemas/http/message.send.request.schema.json
- docs/design/slice-5-contracts/schemas/http/observation.report.request.schema.json
- docs/design/slice-5-contracts/schemas/http/project.configure.request.schema.json
- docs/design/slice-5-contracts/schemas/http/project.roster.request.schema.json
- docs/design/slice-5-contracts/schemas/http/session.join.request.schema.json
- docs/design/slice-5-contracts/schemas/http/session.status.request.schema.json
- docs/design/slice-5-contracts/schemas/http/work.assign.request.schema.json
- docs/design/slice-5-contracts/schemas/http/work.begin.request.schema.json
- docs/design/slice-5-contracts/schemas/http/work.finish.request.schema.json
- docs/design/slice-5-contracts/schemas/http/work.read.request.schema.json
- docs/design/slice-5-contracts/schemas/inputs/governance-export.schema.json
- docs/design/slice-5-contracts/schemas/store/identity-credentials.schema.json
- docs/design/slice-5-contracts/schemas/store/identity-registration_keys.schema.json
- docs/design/slice-5-contracts/schemas/store/manager-alerts.schema.json
- docs/design/slice-5-contracts/schemas/store/membership-sessions.schema.json
- docs/design/slice-5-contracts/schemas/store/messaging-deliveries.schema.json
- docs/design/slice-5-contracts/schemas/store/messaging-obligations.schema.json
- docs/design/slice-5-contracts/schemas/store/status-counters.schema.json
- docs/design/slice-5-contracts/schemas/store/status-observations.schema.json
- docs/design/slice-5-contracts/schemas/store/storage-meta.schema.json
- docs/design/slice-5-contracts/schemas/store/storage-migrations.schema.json
- docs/design/slice-5-contracts/schemas/store/storage-retry_keys.schema.json
- docs/design/slice-5-contracts/schemas/vector.schema.json
- docs/design/slice-5-contracts/vectors/fixtures/project.json
- docs/design/slice-5-contracts/vectors/fixtures/root.json
- docs/design/slice-5-contracts/vectors/fixtures/team.json
- docs/design/slice-5-contracts/vectors/fixtures/team_cli.json
- internal/contract/shapetest/shapetest.go
- internal/contract/shapetest/shapetest_test.go
- docs/design/slice-1-contracts/freeze.md
- docs/design/target-design.md
- docs/design/state-machines.md
- docs/design/contract-standard.md
role: implementer
tags: []
tracker_refs: []
---

# WP01: Contract foundation: slice-5 package, surfaces, test index, copied schemas, package-aware shapetest, freeze section and CR text

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Create the new contract package `docs/design/slice-5-contracts/` with its README, catalogue subset,
surface text (including the Transport table the validator reads), the full slice-5 test index, the shared
schema snapshots and fixtures it needs, and the slice-5 copy of the vector schema extended with the new
harness step kinds. Make `internal/contract/shapetest` package-aware, and record slice 5's contract changes
(freeze block, CR text, amendment rows). This WP freezes every slice-5 vector id; WP02 to WP04 write the
schemas and vectors that realize them and never change `surfaces.md` or `contract-tests.md`.

## Context

Slice 5 (status and operations) adds operator surfaces on top of the store-migration seam that slice 2
merged into `main` at 8df45d9f (kentonium3/agent-bus#23). Charter 9.2: contracts before code, so this WP
and WP02 to WP04 precede every product WP. The store format does not change (slice 5b owns format 3).

**Why a new package.** The slice-1 package (`docs/design/slice-1-contracts/`) is frozen and is being edited
in place by slice 2. The loader (`internal/contracttest/load/load.go`) requires the package's own
`catalogue.json`, `contract-tests.md`, `schemas/**/*.schema.json` (each with a unique `$id`) and
`vectors/*.json` plus `vectors/fixtures/*.json`. The validator (`internal/contracttest/validate`) reads the
package's own `surfaces.md` Transport table (columns `Operation`, `Route`, `ok status`; backticks stripped;
route cell `GET|POST /path`; status a 3-digit integer; a duplicate route is a finding). Precedent: the
slice-4 package `docs/design/slice-4-contracts/` copies shared schemas and fixtures the same way.

**The coverage trap (read before T001).** `internal/contracttest/validate/coverage.go` (check 7) applies to
EVERY response schema in the package whose `allOf` clauses carry an `operation` const and a `code` enum:
every code it lists needs a vector for THAT operation (shared-layer codes `request_invalid`,
`request_too_large`, `version_unsupported`, `method_not_allowed`, `unauthenticated`, `forbidden`,
`retry_key_reused`, `session_expired`, `not_member` need one vector anywhere; `internal_error` needs a CLI
step asserting it; a CLI schema's server codes are covered by the HTTP vector of that operation). Every
`catalogue.json` code must appear in at least one step (fixture steps count). Fixture steps never count for
per-operation coverage. So a borrowed slice-1 response schema copied into this package (for example
`op.session.join.response:1`) would demand slice-5 vectors for every `session.join` code, and the full gate
(WP04) could never exit 0. The rule for this package therefore is:

- Copy request schemas, store schemas, `common`, `envelope`, `vector`, `events/alert`, `inputs/governance-export`
  verbatim (they carry no operation-code enum).
- Do **not** copy borrowed **response** schemas (`schemas/cli/*.response.schema.json` or
  `schemas/http/*.response.schema.json` of slice-1 operations); `owned_files` already excludes them (trimmed
  at tasks time). If validation shows you need any other copied file, STOP and report rather than adding it.
- In the four copied fixtures, and in every slice-5 vector step that calls a borrowed (slice-1) operation, the
  step's `expect.schema` is `urn:agent-bus:contract:envelope:1` (the envelope has no operation const, so
  check 7 skips it; `expect_fields` still requires `schema` and `body`). This is the ONLY change from a
  verbatim fixture copy. Record it in the README.
- Before finishing, run full `validate` once and confirm no check-7 finding names a copied file.

**Codes.** Slice 5 uses existing catalogue codes only (plan.md "The refusal and result types"):
`busy`, `not_found`, `unsafe_location`, `state_conflict`, `record_corrupt`, `migration_required`,
`confirmation_required`, `internal_error`, plus `ok`, `unchanged`, `unauthenticated`, `forbidden`,
`request_invalid` and the shared-layer codes the slice-5 response schemas list, and `usage_invalid` /
`response_invalid` on the CLI where used. The catalogue subset holds exactly the codes slice-5 operations
list, each entry copied verbatim from `docs/design/slice-1-contracts/catalogue.json` (same members:
`code`, `status`, `exit`, `http`, `retry`, `message`, `next_step`, `owner`), plus the `warnings` the
package's vectors assert. A new code would be a NEW entry; slice 5 needs none, and an existing entry is
never changed.

**Slice-5 surfaces** (fixed by plan.md and contracts/slice-5-surfaces.md in the mission dir):

| Operation | Route / form | Bearer kind | Keyed | `ok` status |
|---|---|---|---|---|
| `controller.status` | `GET /v1/controller/status` (query `family`, `after`, `limit` 1..100) | operator | no | 200 |
| status page | `GET /` (HTML; not an envelope; not in the Transport table) | operator | no | 200 |
| `controller.snapshot` | `POST /v1/controller/snapshot` (body `schema_version` only) | operator | no (unkeyed) | 200 |
| `controller.restore` | CLI `controller restore --root P --snapshot NAME [--confirm DIGEST]`, local | none | no | exit 0 |
| `controller.compact` | CLI `controller compact --root P`, local | none | no | exit 0 |
| `controller.migrate` | CLI `controller migrate --root P [--plan] [--journal]`, local (extends the seam's command) | none | no | exit 0 |
| log line | one JSON object per line on `controller run` stderr (CR-S5-5) | n/a | n/a | n/a |

Refusals (verbatim from plan.md): server running for restore/compact `busy` (`retry_after_seconds`);
snapshot name not a plain basename or absent `not_found` (never echoed); snapshot or snapshots dir not
owner-only (CLI) `unsafe_location` `role` `snapshot`; snapshots dir unsafe (HTTP) `state_conflict` (409)
`role` `snapshot_directory`; manifest missing/invalid `record_corrupt` `role` `snapshot_manifest`; decoded
store's hash, format, generation, last sequence, hat or origin differs from the manifest `record_corrupt`
`role` `snapshot` + `member`; manifest hat/origin differs from the root `state_conflict` `member` `hat` or
`origin`; snapshot format differs from the binary's `migration_required` `from_version`; restore without
`--confirm` `confirmation_required` `expected_digest` = SHA-256 of [snapshot sha256, live `store.db` sha256];
compaction digest mismatch `internal_error` (nothing replaced). Slice-5 schemas define their own
refusal-data object, a superset of `common#refusal_data` (whose `role` enum is frozen), so no frozen schema
changes.

**Retention rules** (FR-012/FR-013): `superseded_observation` (an ended session's observation and its exact
receipt, `received_at` + 7 days), `replay_receipt` (an `observation.report` receipt of a non-stored
observation of an ended session, `committed_at` + 24 h), `settled_reservation` (an ended session's
`session.refresh` receipt, `committed_at` + 7 days); first pass 5 s after ready, then every 600 s; counters
`retention.<rule>`. Counters: `server.starts`, `requests.<status>` (`ok`, `refused`, `uncertain`),
`codes.<code>`, `retention.<rule>`, `snapshots.taken`, `beats.<component>.failures`. Heartbeat components
`api`, `sweeper`, `maintenance`; states `fresh`, `failing`, `stale`, `unknown`. Stalled pending (item 7 of
kentonium3/agent-bus#12): consumption `pending` > 300 s, recipient `idle` or `working`.

**Merged seam facts (8df45d9f)** you re-check in T007: `storage.LockRoot(root string) (func() error, error)`
(non-blocking, `storage.ErrServerRunning` = `busy` with retry 1); `migrate.Step{From, To int; Name string;
Apply func(*storage.Tx) error}`; `Register(Step) error`; `Steps() []Step`; `Validate() error`;
`ReadFormat(root) (int, error)`; `Manifest{FormatVersion int; Generation, LastSequence uint64; SHA256,
TakenAt, Hat, Origin string}` with json tags `format_version`, `generation`, `last_sequence`, `sha256`,
`taken_at`, `hat`, `origin`; `Snapshot(root, dest)`; `SnapshotStore(*storage.Store, dest)`;
`Migrate`/`MigrateContext(ctx, root, target, snapshotDest) (Result, error)`; `Result{from_version,
to_version, steps[], snapshot}`; `AppliedStep{from, to, name, generation_before, generation_after}`;
`migrate.Families()`; the handler `api.Migrate(ctx, root)` in `internal/api/migrate.go`; snapshot names
`store-f<format>-g<generation>-<sha256[:12]>.db` + `.manifest.json`; `storage.CurrentFormat = 1`.

Depends on: nothing. Everything else in the mission depends on this WP.

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.

**Shared contract files (lead rulings 21:38Z and 21:39Z; binding).**
- APPENDS are concurrent with slice 2. Slice 5 adds only its OWN rows and its OWN sections (here: the
  "Phase-5 contract changes (slice-5)" block in `freeze.md`, new sections in the design docs), never touching
  slice 2's.
- IN-PLACE edits of existing shared text are OWNED and need a bus announcement first. Do NOT edit
  `docs/design/slice-1-contracts/schemas/common.schema.json`, `envelope.schema.json`, any existing
  catalogue entry, or existing `surfaces.md` wording. Your copies in `slice-5-contracts/` are read-only
  snapshots as at 8df45d9f (the fixture `expect.schema` change above is the one stated adaptation of the
  copy, never of the original). If you find you need an in-place edit, STOP and report.
- Slice 2's announced in-place edits, which you must NOT touch: (1) common.schema.json intent states, choices,
  ack scope, the readiness item def; (2) envelope.schema.json `acknowledgement_required` and the
  `wake_not_observed` warning text const; (3) the code enums of 10 existing response schemas; (4) surfaces.md
  wording for kentonium3/agent-bus#12 items 1 to 6, the Join and Sessions sections, and the storage-meta format 2
  text; (5) `session.status` ok expectations in 21 frozen vectors; (6) `wake_not_observed` literals in 27 frozen
  vectors and `vectors/fixtures/team.json`; (7) the workspace ref in the frozen team join fixtures; (8) the
  catalogue entry text of `wake_not_observed`. New slice-5 text is always a new section.
- `docs/design/state-machines.md`: edit ONLY the Session and Delivery machine sections (the CR-S5-4
  restore transition). Nothing in the "Join flow" (join-intent) section, which slice 2 edits.
- `docs/design/contract-standard.md` (CR-S5-5) and `docs/design/target-design.md` (the CR-S5-1 line plus
  amendment-list appends) are slice 5's alone.
- Slice-1 `surfaces.md`, `contract-tests.md`, `catalogue.json`, `README.md` and the frozen-id list are NOT
  edited by this WP (the frozen-id list and its test belong to WP04).

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP01 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T001: Package skeleton, catalogue subset, schema snapshots and fixtures

**Purpose**: Create the package the loader accepts, with exactly the shared files slice 5 needs.

**Steps**:
1. Create `docs/design/slice-5-contracts/README.md`, modelled on `docs/design/slice-4-contracts/README.md`:
   status line ("contract package for slice 5, status and operations; validated in CI without
   `--deferred`"), a Contents list, a Layout table (`catalogue.json`, `surfaces.md`, `contract-tests.md`,
   `schemas/`, `vectors/`, `vectors/fixtures/`) with counts (fill the vector counts with the frozen-id total
   from T003; WP02 to WP04 do not edit the README, so state counts as "N vectors in M suites" from your index),
   the harness and matching rules by reference to the slice-1 README sections, and a "Snapshots" section
   stating: every file under `schemas/` that is not a slice-5 operation schema is a verbatim copy of the
   slice-1 file at 8df45d9f; borrowed response schemas are not copied (the coverage rule); fixtures are
   copies whose borrowed-operation steps name `urn:agent-bus:contract:envelope:1`; the second mission to
   merge reconciles these snapshots with slice 2's in-place edits.
2. Create `docs/design/slice-5-contracts/catalogue.json` with the slice-1 top-level shape
   (`schema_version`, `title`, `source`, `codes`, `warnings`); `codes` = the verbatim slice-1 entries for the
   codes listed in Context, in slice-1 order; `warnings` = only warnings the slice-5 vectors assert (likely
   none; then `[]` if the loader allows an empty list, else copy the minimum the loader needs and cover it).
3. Copy verbatim from `docs/design/slice-1-contracts/` every non-response schema in `owned_files`
   (`schemas/common.schema.json`, `envelope.schema.json`, `vector.schema.json` (T004 edits this copy),
   `events/alert.schema.json`, `inputs/governance-export.schema.json`, every `schemas/http/*.request.schema.json`
   listed, every `schemas/store/*.schema.json` listed) and the four fixtures
   `vectors/fixtures/{project,root,team,team_cli}.json`. Use `cp` and then `cmp` each against its original.
4. In the four fixture copies only, set `expect.schema` to `urn:agent-bus:contract:envelope:1` on every step
   whose current value names a borrowed response schema (today: `cli.controller.configure.response:1`,
   `cli.install.configure.response:1`, `op.governance.{acknowledge,plan,publish}.response:1`,
   `op.health.ready.response:1`, `op.identity.{issue,register}.response:1`, `op.observation.report.response:1`,
   `op.project.configure.response:1`, `op.session.join.response:1`). Change nothing else.
5. Do not create the borrowed response-schema paths listed in `owned_files` (`schemas/cli/*.response...` and
   `schemas/http/*.response...` of slice-1 operations). List them in your WP report.

**Files**: README (~80 lines), catalogue.json (~15 entries), ~35 copied schemas, 4 fixtures.

**Validation**: `go run ./cmd/contract-test validate --deferred docs/design/slice-5-contracts` loads with no
`load` finding; `cmp` confirms each copied schema is byte-identical to its slice-1 original.

### Subtask T002: surfaces.md (all slice-5 surface text, Transport table)

**Purpose**: The normative text every later WP implements.

**Steps**:
1. Create `docs/design/slice-5-contracts/surfaces.md` with sections: The envelope in slice 5 (by reference
   to slice-1, unchanged); Transport (a table with header `| Operation | Route | Bearer kind | Keyed | `ok` status |`
   holding exactly two rows: `controller.status` `GET /v1/controller/status` operator no 200, and
   `controller.snapshot` `POST /v1/controller/snapshot` operator no 200; the status page `GET /` is described in
   prose BELOW the table, never as a table row, because the validator parses every row of a table with
   those columns); the request pipeline (unchanged order; `controller.snapshot` is an `Outside` operation:
   authorized in a short read transaction, then the copy runs outside any write transaction; generation
   unchanged); `controller.status` (sections server, store, components, counters, families, retention,
   migrations, sessions, stalled_pending; query `family`, `after`, `limit` 1 to 100; index families and
   `storage/retry_keys` counted, never listed; no path, hash, raw key, value or body ever; query refusals:
   unknown family `not_found`, malformed query or a listing of an index family or `storage/retry_keys`
   `request_invalid`); a "Family reads" table: one row per registered family (every family that
   `migrate.Families()` registers at 8df45d9f) naming its read, either the domain operation that exposes it
   (for example `message.read`, `work.read`, `session.status`) or `controller.status` (the metadata read by
   `--family`, or, for index families and `storage/retry_keys`, the count only), which is the value of
   `families[].read`; the status page
   (401 opaque with `WWW-Authenticate` for an invalid bearer, 403 `forbidden` `capability` `operator` for a
   valid other kind, both before rendering; success is plain HTML from the same result); heartbeats and
   counters (names, states, three-interval staleness, intervals api 30 s, sweeper 250 ms, maintenance 30 s;
   the carry file `<root>/counters.carry.json`, batch id, marker row `carry.<batch>`); structured logs
   (`local.log-line:1`, events, registered value sets, never a secret, key, request value or path; CR-S5-5);
   retention (the three rules and timing above, protected receipts, "ended" = `left` or `retired`); snapshot,
   restore (the identity epoch reset: every base, session and operator credential and every registration key
   revoked; every non-terminal session retired; every open obligation's delivery stalled by rule `restore`
   with alerts kept for the next lead; a fresh operator credential written only to `operator.bearer`; the
   publication steps and re-run rule; the refusal table above), compact (`bbolt.Compact`, equal content
   digest, strictly smaller with freed pages, backup, atomic replace, writes no record), `controller migrate`
   (`--plan` lists pending steps and changes nothing, `unchanged` when none; the run reports each step with
   generations, as the seam already does; `--journal` returns the `storage/migrations` rows without the
   snapshot path); the post-restore runbook (copy from the mission quickstart); stalled pending deliveries
   (item 7); OI-56 (population 50 sessions, 5,000 messages, 500 obligations, 100 observations; strict reopen
   under 1 s on Linux CI).
2. Every section is NEW text. Do not reword or restate-with-changes any slice-1 passage; cite it by link.

**Files**: `docs/design/slice-5-contracts/surfaces.md` (~350 lines).

**Validation**: `validate --deferred` shows no check-6 (Transport) finding.

### Subtask T003: contract-tests.md (every slice-5 vector id, frozen here)

**Purpose**: Freeze the full id list so WP02 to WP04 realize it exactly.

**Steps**:
1. Create `docs/design/slice-5-contracts/contract-tests.md` in the slice-1 index format: per vector file a
   heading, a line `File `vectors/<f>.json`, surface `<http|cli|store|rehearsal>`, setup `<fixture>`.` and a
   table `| Vector | What the test asserts | Codes asserted | Cites |`. Add an "Owner WP" sentence per file.
2. Files and owners: `vectors/status.json` and `vectors/logs.json` (WP02); `vectors/snapshot.json`,
   `vectors/restore.json`, `vectors/compact.json`, `vectors/migrate-report.json` (WP03);
   `vectors/retention.json` (WP04).
3. Ids (prefixes: `stat-` status and page, `log-` logs, `snap-` snapshot, `rs-` restore, `cmp-` compact,
   `mig-` migrate report, `ret-` retention). Cover at minimum: status ok with every section and every family
   once; metadata page two of `messaging/messages`; an index family listing refused; `unauthenticated` and
   `forbidden`; `request_invalid` for `limit` 0 and 101; page 401 / 403 / HTML; heartbeat `unknown` before
   observation; stalled pending listed at > 300 s and absent below; counters after one ok and one refused
   request; carry applied after a graceful restart; every log line valid and secret-free for start, ready,
   request ok, request refused, early refusal, shutdown; snapshot ok with unchanged generation, repeat with
   the same bytes, `state_conflict` `snapshot_directory`; restore `busy`, `not_found`, `unsafe_location`,
   manifest missing `record_corrupt`, changed byte, each manifest member mismatch, hat and origin
   `state_conflict`, `migration_required`, `confirmation_required`, `rs-operator-after-restore`, old bearers
   refused, post-snapshot revocation still refused, outstanding assignment stalled not offered, replayed
   pre-restore attempt creates nothing; compact `busy`, ok strictly smaller and digest equal; migrate
   `--plan` `unchanged`, `--journal` rows; retention: each rule deletes only past-age records with survivors
   on both sides, idle run writes nothing, strict reopen afterwards, the 24 h same-body and changed-body
   replay of a live session. Every code each slice-5 response schema lists has a row (coverage rule).
4. Mark fault-only vectors `ci: false` in the text where they need the fault injector.
5. Record the total count; T001's README uses it.

**Files**: `docs/design/slice-5-contracts/contract-tests.md` (~180 lines).

**Validation**: the index parses (`validate --deferred` lists only "vector ... has no row"/"names unknown
vector" findings of the missing-vector kind, never a format finding).

### Subtask T004: Slice-5 vector schema step kinds for WP17's harness

**Purpose**: Let vectors express the new harness actions.

**Steps**:
1. Edit ONLY `docs/design/slice-5-contracts/schemas/vector.schema.json` (your copy; never the slice-1 file).
   Keep its `$id` `urn:agent-bus:contract:vector:1`; change its `title` to name slice 5.
2. In `$defs/harness_step/properties/harness/properties/action/enum` add: `counter_wait` (args `counter`
   string, `at_least` integer ≥ 0, `timeout_seconds` number), `snapshot_inspect` (args `snapshot` variable,
   `expect_manifest` object, `into` string), `file_inspect` (args `path_var`, `expect` with `exists`
   boolean, `owner_only` boolean, `size_less_than_var` string, `sha256_var` string), `log_capture` (args
   `into` string, `validate_schema` const `urn:agent-bus:contract:local.log-line:1`,
   `forbid_markers` array, optional `events_in_order` array of event names that must appear in that
   order), and `file_mutate` (server stopped; paths relative to the bus root, never absolute; args `op`
   one of `copy`, `delete`, `rename`, `flip_byte`, `set_json_member`, `chmod`; `path` (or `path_var`),
   `to` for copy and rename, `offset` integer for flip_byte, `pointer` (JSON pointer) and `value` for
   set_json_member, `mode` (octal string) for chmod, which is POSIX-only and carries the supported reason
   `os:windows` on Windows). `file_mutate` realizes the restore refusal vectors (a flipped database byte, a
   deleted manifest, an edited manifest member with its file renamed, a manifest edited to another hat,
   origin or format, an unsafe mode) without a fault injector. `server_start`, `server_stop`, `wait_ready`, `read_file`, `set_time` already
   exist; reuse them. Add `allOf` if/then clauses for each new action's args, in the style of `relay_assert`.
3. In `$defs/store_write_step`, extend the `subst` description and pattern docs with a new source form
   `ago:<seconds>` meaning "the RFC 3339 UTC time now minus <seconds>", used to seed aged `committed_at` /
   `received_at` values. Do not change the slice-1 behaviour of existing forms.
4. Document each addition in surfaces.md (T002) under a "Harness actions (slice 5)" section, naming WP17 as
   the implementer.

**Files**: one edited copied schema (+~60 JSON lines).

**Validation**: `validate --deferred` reports no check against `vector.schema.json` itself (metaschema ok).

### Subtask T005: Package-aware shapetest

**Purpose**: Product WPs compare decoder shapes against slice-5 schemas as well as slice-1 ones.

**Steps**:
1. In `internal/contract/shapetest/shapetest.go`, `contractsDir()` returns `docs/design/slice-1-contracts`.
   Add `func AssertMatchesIn(t testing.TB, pkg string, shape *contract.Shape, schemaID string)` where `pkg`
   is a package directory name under `docs/design` (`"slice-1-contracts"`, `"slice-5-contracts"`), and make
   `AssertMatches` call it with `"slice-1-contracts"` so every existing caller is unchanged.
2. Load the schemas of the named package only (a package's `$id`s are unique within it, not across).
3. Reject a `pkg` containing a path separator or `..`.
4. Tests in `shapetest_test.go`: an existing slice-1 assertion still passes through `AssertMatches`; a
   slice-5 assertion (use a schema you created in T001, e.g. the copied `store.status.counters:1`) passes
   through `AssertMatchesIn`; a bad package name fails.

**Files**: `shapetest.go` (+~25 lines; excluded from the size gate), `shapetest_test.go` (+~40).

**Validation**: `go test ./internal/contract/shapetest/...`.

### Subtask T006: Freeze block, amendment rows, state-machine and stream CR text

**Purpose**: Record slice 5's contract changes where reviewers look for them.

**Steps**:
1. Append to `docs/design/slice-1-contracts/freeze.md` a new final section `## Phase-5 contract changes
   (slice-5)`: slice 5 adds the package `docs/design/slice-5-contracts/` and changes no slice-1 file; lists
   CR-S5-1 to CR-S5-7 with state (from plan.md "Contract changes and amendments"); records the seam check of
   T007; states that slice 5 supersedes no frozen vector. Append only; do not edit the "migrate seam"
   section or any earlier one.
2. In `docs/design/target-design.md` "Amendment proposals", append rows CR-S5-1 (storage requirement 1: the
   store file is opened by the server or one offline maintenance command holding `LockRoot`), CR-S5-2
   (status: heartbeats are process state), CR-S5-3 (withdrawn: credential journal, replaced by the epoch
   reset), CR-S5-4 (restore retires every session and stalls all open work by rule `restore`;
   `controller compact` added), CR-S5-5 (`controller run` stderr carries the log stream), CR-S5-6 (content-hash
   snapshot names, in the seam), CR-S5-7 (proposed for 5b: a stored identity epoch member), each with reason
   and state; plus the one CR-S5-1 line in storage requirement 1. Nothing else.
3. In `docs/design/state-machines.md`, in the `## Session` section only, add the restore transition (every
   non-terminal session → `retired` by rule `restore`, held claims stalled as for `identity.revoke`); in the
   `## Delivery` section only, add the restore stall (`pending` → `leased` (assignee, claim_epoch+1) →
   `stalled` (`holder_gone`); `leased` → `stalled`; rule `restore`; never re-offered). Do not touch `## Join
   flow` or any other section.
4. In `docs/design/contract-standard.md` `## Streams`, add the CR-S5-5 exception: `controller run`'s stderr
   carries the server's structured log stream (one `local.log-line:1` object per line).

**Files**: four docs, appends only (~80 lines total).

**Validation**: `go test ./internal/contracttest/gates/...` still passes (freeze, links, fragments tests).

### Subtask T007: Seam re-check and the deferred validate

**Purpose**: Prove the package is well-formed and the seam matches what the plan assumes.

**Steps**:
1. Compare every signature listed in Context against `internal/storage/lock.go`,
   `internal/storage/migrate/{step,migrate,snapshot,families}.go` and `internal/api/migrate.go`. Record
   "matches" or each difference in the freeze block. If a difference changes a later WP's interface, STOP and
   report instead of adapting.
2. Run `go run ./cmd/contract-test validate --deferred docs/design/slice-5-contracts`: the only findings
   allowed are missing-vector ones (index rows without vectors, uncovered codes whose vectors WP02 to WP04
   write). Fix every other finding.
3. Run `go run ./cmd/contract-test validate docs/design/slice-1-contracts`: exits 0 (unchanged).

**Validation**: both commands as stated.

## Acceptance

Runnable with no other WP merged (this WP has no dependencies):

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --deferred docs/design/slice-5-contracts   # only missing-vector findings
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-1-contracts              # exits 0
GOTOOLCHAIN=go1.27.4 go test ./internal/contract/shapetest/... ./internal/contracttest/gates/...
GOTOOLCHAIN=go1.27.4 go test -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

No acceptance step needs a WP that is not in `dependencies`.

## Definition of Done

- The package loads; every copied schema is byte-identical to its slice-1 original; no borrowed response
  schema is in the package; fixture copies differ from the originals only in borrowed `expect.schema` values.
- `surfaces.md` holds all slice-5 text, with a Transport table of exactly the two slice-5 routes.
- `contract-tests.md` freezes every slice-5 vector id, with an owner WP per file.
- The slice-5 vector schema has the new actions and the `ago:` subst source.
- `shapetest` is package-aware; existing callers unchanged.
- Freeze block, amendment rows, Session/Delivery transitions and the Streams exception are appended.
- Per-subtask completion recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Coverage trap** (Context): copying a borrowed response schema makes WP04's gate impossible. Mitigated by
  the no-response-copies rule and the final check.
- **Stale snapshots**: slice 2 edits `common.schema.json`, the envelope and `team.json` in place. The copies
  freeze 8df45d9f; the README states that the second merger reconciles.
- **Transport parse**: a markdown table elsewhere in `surfaces.md` with the same three headers is parsed as
  Transport; use different headers for other tables.
- **Id drift**: WP02 to WP04 may not add or rename ids; get the list complete here.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- `cmp` every copied schema against slice-1; check no borrowed response schema exists in the package.
- Confirm no slice-1 file changed except the appended freeze section, and no edit in
  `state-machines.md` outside Session and Delivery, none in `target-design.md` outside the amendment rows and
  the CR-S5-1 line.
- Check the index covers every code each slice-5 response schema will list, and every id needed by
  spec scenarios US1 to US5.
- Check the README states the snapshot and reconciliation rule.
