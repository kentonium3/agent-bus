---
work_package_id: WP02
title: 'Contracts: status, status page, counters, carry file and log line schemas and vectors'
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-017
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: bfc93b89c4be633874649bd01843759d49a0269c
created_at: '2026-11-29T22:30:54.024650+00:00'
subtasks:
- T008
- T009
- T010
- T011
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-5-contracts/
create_intent:
- docs/design/slice-5-contracts/schemas/http/controller.status.request.schema.json
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- docs/design/slice-5-contracts/schemas/local/counters-carry.schema.json
- docs/design/slice-5-contracts/vectors/status.json
- docs/design/slice-5-contracts/vectors/logs.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-5-contracts/schemas/http/controller.status.request.schema.json
- docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/cli/controller.status.response.schema.json
- docs/design/slice-5-contracts/schemas/local/log-line.schema.json
- docs/design/slice-5-contracts/schemas/local/counters-carry.schema.json
- docs/design/slice-5-contracts/vectors/status.json
- docs/design/slice-5-contracts/vectors/logs.json
role: implementer
tags: []
tracker_refs: []
---

# WP02: Contracts: status, status page, counters, carry file and log line schemas and vectors

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Write the slice-5 schemas and vectors for `controller.status`, the status page, heartbeats, counters, the
counters carry file and the structured log line, realizing exactly the `vectors/status.json` and
`vectors/logs.json` ids that WP01 froze in `docs/design/slice-5-contracts/contract-tests.md`.

## Context

WP01 created the package `docs/design/slice-5-contracts/` (README, catalogue subset, `surfaces.md` with the
Transport table, `contract-tests.md` with every vector id, shared schema snapshots, fixtures, and the
slice-5 vector schema with the new harness actions `counter_wait`, `snapshot_inspect`, `file_inspect`,
`log_capture` and the `ago:<seconds>` subst source). Read `surfaces.md` (sections controller.status, the
status page, heartbeats and counters, structured logs, stalled pending deliveries) and the index rows for
your two files before writing anything: they are normative. You change neither file.

Product WPs implement against your schemas: WP08 declares `StatusData` from the status response schema;
WP12 renders it; WP13 serves the routes; WP16 builds CLI result shapes; WP05 emits log lines that must
validate against `local.log-line:1`; WP11 writes the carry file.

**What the schemas must say** (plan.md, spec FR-002 to FR-007, FR-017):

- `controller.status` (`GET /v1/controller/status`, operator bearer, no body; query `family`, `after`,
  `limit` integer 1 to 100, all optional; `after` and `limit` only with `family`). Data sections:
  `server` (version, started_at, ready), `store` (format, binary_format, generation, file_bytes,
  last_reopen_ms), `migrations` (TOP-LEVEL section, as spec FR-002 lists it: array of journal views
  `{sequence, from_version, to_version, generation_before, generation_after, started_at, finished_at
  (nullable), result}`, never a snapshot path), `sessions` (`{idle, working, gone, left, retired}`
  non-negative integers, from membership's summary),
  `components` (array of `{component: api|sweeper|maintenance, at (nullable), interval_ms, state:
  fresh|failing|stale|unknown, code (nullable)}`), `counters` (object name → non-negative integer; names
  `server.starts`, `requests.ok|refused|uncertain`, `codes.<code>`, `retention.<rule>`, `snapshots.taken`,
  `beats.<component>.failures`), `families` (array, every registered family exactly once: `{name, owner,
  kind: record|index, records, read}`, where `read` is the string surfaces.md's "Family reads" table gives
  (an operation name such as `message.read`, or `controller.status` for the metadata read or count only);
  `storage/retry_keys` and index families are counted by `records` like any family and never listed),
  `retention` (array `{rule, age_seconds, last_run (nullable),
  deleted}` for `superseded_observation` 604800, `replay_receipt` 86400, `settled_reservation` 604800),
  `stalled_pending` (array `{session, project, role, count, oldest}`, no message content), and when `family`
  is given, `records` (`{items: [common-field metadata], next (nullable)}`). Nothing in the result may hold a
  filesystem path, a hash, a raw key, a value or a body.
- Query refusals (existing codes): an unknown `family` is `not_found` (no data); a malformed query
  (`limit` outside 1 to 100, `after` or `limit` without `family`, an unknown member) is `request_invalid`;
  a listing request for an index family or `storage/retry_keys` is `request_invalid` with data
  `member` `family`. WP12 implements exactly these.
- Refusals use existing codes only. The status response schema defines its own refusal-data object (a
  superset of `common#refusal_data`, referenced read-only) and never edits `common.schema.json`.
- `cli.controller.status.response` mirrors the HTTP result (the CLI passes the server envelope through) plus
  client-side codes the CLI can add.
- `local.log-line:1`: one object per line with, in this member order, `schema_version` 1, `at` (the common
  time format), `level` (`info`, `warn`, `error`), `component` (`api`, `sweeper`, `maintenance`, `storage`,
  `status`), `event` (registered: `start`, `ready`, `request`, `rule_applied`, `retention_run`,
  `snapshot`, `beat_failed`, `transport_error`, `request_panic`, `shutdown`), optional `operation`,
  `status`, `code`, `rule`, `duration_ms`, `count`, `generation`; `additionalProperties: false`; string
  fields enum- or pattern-bound so no free text (and so no secret, key, request value or path) can appear.
  Every string enum (component, event, operation, code, rule) also admits the replacement token
  `unregistered`, which the logger (WP05) writes in place of any value outside its registered set; a line
  carrying it still validates. This schema is the authority for WP05's member names and WP05/WP11/WP13's
  event names.
- `local.counters-carry:1`: `{schema_version: 1, batch: <random id pattern>, counts: {name: integer ≥ 1}}`.

**Coverage rule** (`internal/contracttest/validate/coverage.go`, check 7): every code your response schemas
list needs a vector for that operation (shared-layer codes need one vector anywhere in the package;
`internal_error` needs a CLI step asserting it, as slice-1's `cli-first-uncertain` does with the relay).
List exactly the codes the operation can answer, and write a vector for each. Steps that call borrowed
slice-1 operations (for example `message.send` to seed pending deliveries) name
`urn:agent-bus:contract:envelope:1` as their `expect.schema`; their request schemas were copied by WP01.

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
NOT edit `common.schema.json` or `envelope.schema.json` (neither the slice-1 originals nor WP01's copies),
any catalogue entry, `surfaces.md` or `contract-tests.md`. New shared definitions go in your own slice-5
schemas; reference common definitions read-only. Slice 2 is editing in place: common.schema.json (intent
states, choices, ack scope, readiness item), the envelope (`acknowledgement_required`, the
`wake_not_observed` const), ten response schemas' code enums, surfaces.md wording for
kentonium3/agent-bus#12 items 1 to 6 and the Join, Sessions and storage-meta format 2 text, 21 frozen
`session.status` expectations, 27 `wake_not_observed` literals and `team.json`, and the `wake_not_observed`
catalogue text; never touch any of them. If you need a new catalogue code or an in-place edit, STOP and
report; a needed id that is not in WP01's index is also a STOP (WP01 owns the index).

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP02 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T008: controller.status HTTP and CLI schemas

**Purpose**: The status result contract.

**Steps**:
1. Create `schemas/http/controller.status.request.schema.json` (`$id`
   `urn:agent-bus:contract:op.controller.status.request:1`): the GET query object with optional `family`
   (string, pattern of a `<bucket>/<family>` name), `after` (string), `limit` (integer 1..100);
   `additionalProperties: false`; a dependency rule that `after` and `limit` require `family`.
2. Create `schemas/http/controller.status.response.schema.json` (`$id`
   `urn:agent-bus:contract:op.controller.status.response:1`) in the slice-1 response-schema style (`allOf`
   with the envelope reference, `operation` const `controller.status`, a `code` enum, and a `data` definition
   per code): `ok` → the data sections above; refusals → `null` data or the slice-5 refusal-data object.
   Use `$defs` for each section so WP12 and WP16 can map them.
3. Create `schemas/cli/controller.status.response.schema.json` (`$id`
   `urn:agent-bus:contract:cli.controller.status.response:1`) following an existing slice-1 CLI schema that
   passes a server result through (e.g. the shape of slice-1 `cli/session.status.response`): the same `ok`
   data plus the client-side codes.
4. Every string member that could carry free text gets an enum or a pattern.

**Files**: three schemas (~300 JSON lines total).

**Validation**: `go run ./cmd/contract-test validate --deferred --files <each path> docs/design/slice-5-contracts`
shows no metaschema or reference finding.

### Subtask T009: log-line and counters-carry schemas

**Purpose**: The two local file/stream formats.

**Steps**:
1. Create `schemas/local/log-line.schema.json` (`$id` `urn:agent-bus:contract:local.log-line:1`) as in
   Context. `at` uses the common time format definition (read-only `$ref`). `operation` matches the
   operation-name pattern of the envelope; `code` is an enum of the catalogue codes; `rule` an enum of the
   rule names (every rule in `internal/core/due.go`: `session_lease`, `retirement`, `intent_deadline`,
   `not_begun`, `delivery_stalled`, `session_lease_floor`, `holder_gone`; plus `restore` and the three
   retention rules) plus `unregistered`; numeric fields integers ≥ 0.
2. Create `schemas/local/counters-carry.schema.json` (`$id` `urn:agent-bus:contract:local.counters-carry:1`).
3. Document in each schema's `description` that the product writes these files/lines and never reads a log
   line back.

**Files**: two schemas (~120 JSON lines).

**Validation**: as T008.

### Subtask T010: vectors/status.json

**Purpose**: Realize every `stat-*` id of the index.

**Steps**:
1. Create `vectors/status.json` (`schema_version` 1, `suite` `status`, `surface` `http`, setup `team` unless
   the index row says otherwise). One vector per index row, ids exactly as frozen.
2. HTTP steps call `GET /v1/controller/status` with `auth.bearer` the operator; `expect.schema`
   `urn:agent-bus:contract:op.controller.status.response:1`; use `ignore` for volatile members (times,
   generation, file_bytes, last_reopen_ms) and `bind`/`vars` the way slice-1 vectors do.
3. Required behaviours (each at least one vector, per the index): ok with every section and every registered
   family exactly once; `family=messaging/messages&limit=1` then the `after` page; an index family listing
   refused with the code the index names; `limit` 0 and 101 `request_invalid`; no bearer and a session bearer
   (`unauthenticated`, `forbidden` with `capability` `operator`); the page `GET /` with an invalid bearer (401,
   `WWW-Authenticate`), a session bearer (403) and the operator (200, HTML: assert the content type and a
   body marker; no envelope schema); a component never observed reads `unknown`; a delivery pending > 300 s
   to an `idle` session is listed (seed age with `store_write` and `ago:`; harness `server_stop`/`start`
   around it), one pending 299 s is not; counters after one ok and one refused request (`counter_wait`);
   counts carried across a graceful restart (`server_stop`, `file_inspect` on `counters.carry.json`,
   `server_start`, read status).
4. Mark vectors needing a fault injector `ci: false`.
5. Write a CLI vector for any client-side code your CLI schema lists, and for `internal_error` if you listed
   it (relay pattern of slice-1 `cli-first-uncertain`).

**Files**: `vectors/status.json` (~900 JSON lines).

**Validation**: `validate --deferred --files docs/design/slice-5-contracts/vectors/status.json` (path relative
to the package as the loader records it: `vectors/status.json`) shows no finding.

### Subtask T011: vectors/logs.json

**Purpose**: Realize every `log-*` id.

**Steps**:
1. Create `vectors/logs.json` (`suite` `logs`, `surface` `rehearsal` or `cli` per the index).
2. Use `log_capture` with `validate_schema` `urn:agent-bus:contract:local.log-line:1` and `forbid_markers`
   (the bearer secrets, a retry key, a request value, the root path variable) around: server start and
   ready, one ok request, one refused request, one early refusal (malformed JSON), and shutdown.
3. Assert the expected `event` values appear in order with `log_capture`'s `events_in_order` argument.

**Files**: `vectors/logs.json` (~250 JSON lines).

**Validation**: as T010 for `vectors/logs.json`.

## Acceptance

Runnable with only WP01 merged:

```sh
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate --deferred \
  --files schemas/http/controller.status.request.schema.json,schemas/http/controller.status.response.schema.json,schemas/cli/controller.status.response.schema.json,schemas/local/log-line.schema.json,schemas/local/counters-carry.schema.json,vectors/status.json,vectors/logs.json \
  docs/design/slice-5-contracts        # no finding in these files
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-1-contracts   # exits 0
GOTOOLCHAIN=go1.27.4 go test ./internal/contracttest/gates/...
```

(Check how the loader records file names, `pkg.Files`, and pass `--files` in that form.) No acceptance step
needs a WP that is not in `dependencies`. The full package gate is WP04's.

## Definition of Done

- Five schemas and two vector files exist; every `stat-*` and `log-*` id of the index has exactly one vector
  and no other id exists in these files.
- Every code the three response schemas list is covered by a vector (check 7 reports nothing for them in a
  full validate, apart from findings that belong to WP03/WP04 files).
- No result member can carry a path, hash, raw key, value or body.
- Per-subtask completion recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- Free-text members leak secrets: bind every string to an enum or a pattern.
- A borrowed operation's step naming its slice-1 response schema fails ("no local schema"); use the
  envelope id.
- Aged pending deliveries: the server must be stopped for `store_write`; sequence stop, write, start.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Ids match the index exactly; one vector per row.
- Coverage: list each response schema's codes and find its vector.
- No edits outside the seven owned files; nothing in common/envelope/catalogue changed.
- The page vectors check 401/403 before rendering and never validate HTML against an envelope.
