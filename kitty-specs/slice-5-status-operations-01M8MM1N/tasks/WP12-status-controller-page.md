---
work_package_id: WP12
title: 'status: controller.status result and the status page renderer'
dependencies:
- WP08
- WP11
requirement_refs:
- FR-002
- FR-003
- FR-004
- FR-017
- NFR-004
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 9d3b2b456a2dbb151c553d53c7240a32d3a8b424
created_at: '2026-11-29T23:37:53.578470+00:00'
subtasks:
- T050
- T051
- T052
- T053
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/status/
create_intent:
- internal/status/controller.go
- internal/status/controller_test.go
- internal/status/page.go
- internal/status/page_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/status/controller.go
- internal/status/controller_test.go
- internal/status/page.go
- internal/status/page_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP12: status: controller.status result and the status page renderer

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Implement `Service.Status`, the one read behind `controller.status` and the status page, so that it reports
the server, the store, each component's heartbeat, the counters, every registered family through a read,
the retention rules, the migration journal and the stalled-pending sessions, writes nothing, exposes no
secret, body or path, and matches the slice-5 schema; and implement `RenderPage`, the plain server-rendered
HTML view of the same result.

## Context

- **FR-002**: `controller.status` (GET `/v1/controller/status`, operator bearer) returns the sections the
  schema `docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json` defines (WP02;
  the CLI form is `schemas/cli/controller.status.response.schema.json`). That schema is authoritative for
  member names, nesting, nullability and enums: read it first and make `StatusData`'s JSON match it exactly.
  The sections (spec User Story 1): server (version, start time, readiness); store (store format, binary
  format, generation, file size, last strict-reopen time, migration journal); components (each heartbeat
  with interval and freshness); counters; families (owner, record count, the read that exposes it);
  retention (each rule with its age, last run and deletions); sessions with pending deliveries past the
  threshold (FR-017); and the session summary.
- **FR-003 / principle 9.7 (every family has a read)**: every registered family appears exactly once with
  owner, kind, record count and its read. Record families are also readable as common-field metadata paged by
  id (`StatusQuery{Family, After, Limit}`, `Limit` 1 to 100). Index families are counted, never listed;
  `storage/retry_keys` (ids are registry hashes) is counted, never listed. No hash,
  raw key or value is ever exposed (R1-11, R13).
- **FR-004**: the page (`GET /`, operator bearer; WP13 routes it and does the 401/403 before rendering) is
  plain HTML rendered from the same `StatusData` the JSON route returns.
- **FR-017 (kentonium3/agent-bus#12 item 7, option b)**: the stalled-pending section lists, per live
  (`idle` or `working`) session, the count of deliveries `pending` for more than 300 s and the oldest
  pending time, with no message content. Data comes from `Deps.Pending(tx, now - 300 s)`.
- **NFR-004**: status reads write 0 records (the generation never moves) and complete within 1 s at the OI-56
  population (50 sessions, 5,000 messages, 500 obligations, 100 observations; WP18 measures it). One read
  transaction, one pass per family.
- **9.11 secrets**: no field, page or test output carries a bearer, hash, retry key, message body or a
  filesystem path. `Deps.Root` is for the carry file only and never appears in the result.

### Inputs (exact names; read the merged code)

- WP08 (`internal/status/api.go`, `types.go`): `Deps{Sessions func(*storage.Tx) (SessionCounts, error);
  Ended ...; Pending func(tx *storage.Tx, before time.Time) ([]PendingGroup, error); Migrations
  func(*storage.Tx) ([]storage.MigrationView, error); Logger; Server ServerInfo; Root string}`,
  `SessionCounts{Idle, Working, Gone, Left, Retired}`, `PendingGroup{Session, Project, Role; Count; Oldest}`,
  `BeatView`, `RetentionView`, `StatusQuery{Family, After string; Limit int}`, `StatusData` (sections per
  WP02's schema) and the `Service` state fields. **This WP may not edit api.go or types.go.**
  The store section needs the store file size (`storage.Store.FileBytes`, WP06) and the last strict-reopen
  time (`storage.Store.ReopenTime`, WP07). Those are `*storage.Store` methods, and status holds only an
  `Owned` handle, so they must reach `Status` through `Deps` (or `ServerInfo`) as values or functions WP13
  fills. Use whatever WP08 declared for them. If WP08 declared nothing for file size and reopen time, STOP
  and report (the orchestrator amends WP08); do not add fields.
- WP11 (`heartbeats.go`, `counters.go`, `retention.go`): `s.Beats(now)`, the pending-counter state,
  `RetentionRules` and the retention views. Counter values shown = the stored `status/counters` row plus the
  not-yet-flushed in-memory delta, read under WP11's mutex; rows named `carry.*` are bookkeeping and are
  excluded.
- WP06 (`internal/storage/inspect.go`): `type FamilyStat struct{ Name, Owner string; Kind FamilyKind;
  Records int; LastGeneration uint64 }`; `type MetaPage struct{ Items []RecordMeta; Next string }`;
  `func (tx *Tx) FamilyStats() ([]FamilyStat, error)`; `func (tx *Tx) InspectRecords(family, afterID string,
  limit int) (MetaPage, error)` (refused for index families and `storage/retry_keys`); retry keys are counted by
  `Records` like any family (no per-operation breakdown).
- `storage.CurrentFormat` (binary format), `tx.Meta()` (`FormatVersion`, `Generation`, `Hat`, `BusOrigin`),
  `tx.Generation()`.
- The family-to-read mapping: the slice-5 `surfaces.md` (WP01, `docs/design/slice-5-contracts/surfaces.md`)
  names the read for each family (a domain operation such as `message.read`, or the metadata read
  `controller.status --family`). Implement it as one static map in controller.go and test that every
  registered family has an entry.

### Interfaces this WP implements (plan, exact)

```go
func (s *Service) Status(tx *storage.Tx, now time.Time, q StatusQuery) (StatusData, error)
func RenderPage(w io.Writer, data StatusData) error
```

Refusals from `Status` (returned as `*contract.Refusal`, existing catalogue codes only; the exact codes and
`data` are those WP02's status vectors assert, read `docs/design/slice-5-contracts/vectors/status.json`):
an unknown family, an index family, `storage/retry_keys` with a listing request, or `Limit` outside 1 to 100.
Strict decoding of the query itself is WP13's (shape), not this WP's.

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- No sanctioned out-of-map edits. The page uses only the standard library (`html/template`); no script, no
  external asset, no inline event handler.
- Tests may use the test-only JSON Schema validator (`github.com/santhosh-tekuri/jsonschema/v6`, as
  `internal/schemacheck` does) in `_test.go` files only; the product code never imports it (NFR-002).

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.
Implementation command (run by the orchestrator, not the implementer):
`spec-kitty agent action implement WP12 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T050: `Status`: server, store, components, counters, retention, migrations, sessions

**Purpose**: assemble every non-family section from one read transaction.

**Steps**:
1. `internal/status/controller.go`. `Status` must be callable inside `store.View`; it never writes, never
   registers commit hooks, never calls `FlushCounters`.
2. Server: from `Deps.Server` (version, start time, ready).
3. Store: `meta, _ := tx.Meta()`; store format `meta.FormatVersion`; binary format
   `storage.CurrentFormat`; generation `tx.Generation()`; file size and last reopen time from the Deps
   inputs above; migrations from `Deps.Migrations(tx)` (already projected without the snapshot path; pass
   through unchanged, empty list when there are none).
4. Components: `s.Beats(now)`; a never-observed component's `at` renders as JSON `null` (per schema), state
   `unknown`.
5. Counters: every stored `status/counters` row except `carry.*`, plus pending deltas, as the schema's shape
   (map or list, per schema), sorted by name.
6. Retention: one entry per `RetentionRules` item, with `age_seconds` (or the schema's member), last run
   (null before the first run) and deletions.
7. Sessions summary: `Deps.Sessions(tx)` including `left`.
8. Stalled pending: `Deps.Pending(tx, now.Add(-300*time.Second))` mapped to the schema; times in the
   catalogue time format (`contract.FormatTime`).

**Files**: `controller.go` (~170 lines with T051).

**Validation**: T053.

### Subtask T051: `Status`: families and the metadata read

**Purpose**: principle 9.7 for every registered family, with no hash, key or value exposed.

**Steps**:
1. `tx.FamilyStats()` gives every registered family; for each emit name, owner, kind (`record`/`index`),
   record count and the read (static map). Each family appears exactly once, in the order FamilyStats
   returns (registration order) or sorted by name, whichever the schema/vectors expect.
2. `storage/retry_keys`: counted by `records` like any family, never listed (no per-operation breakdown).
3. When `q.Family != ""`: validate `1 <= q.Limit <= 100` (a zero `Limit` means the schema's default, or is a
   refusal; follow WP02's vectors); refuse an index family and `storage/retry_keys`; otherwise
   `tx.InspectRecords(q.Family, q.After, q.Limit)` and return its `Items` as common-field metadata only
   (`id`, `revision`, `generation`, `created_at`, `updated_at`, `last_change`) with `next` (null when done).
   Never return a record body.
4. Refusals (WP02's contract): unknown family `not_found` (no data); malformed query (`Limit` outside
   1 to 100, `After` without `Family`) `request_invalid`; a listing of an index family or
   `storage/retry_keys` `request_invalid` with data `member` `family`.

**Files**: in `controller.go`.

**Validation**: T053 (page two of `messaging/messages`; index family refused; retry_keys refused for listing
but counted; every family present once with a read).

### Subtask T052: `RenderPage`

**Purpose**: the plain server-rendered status page.

**Steps**:
1. `internal/status/page.go`: one `html/template` parsed once (package var via `template.Must`), rendering
   `StatusData`: a title, then one `<section>` per result section with a heading and a table. No `<script>`,
   no `style` attribute or external link; a small inline `<style>` block is allowed but not required.
2. Values are escaped by `html/template`; times are shown in the same string form as the JSON; `null`
   values render as an em dash or "unknown" (state `unknown` is shown as text, never as healthy).
3. The page shows exactly the data the JSON result has; it computes nothing new (no extra store access).
4. `RenderPage` returns the template error; the caller (WP13) writes `text/html; charset=utf-8`.

**Files**: `page.go` (~70 lines; template text counts).

**Validation**: T053 (sections present; escaping; no secret/path).

### Subtask T053: tests

**Purpose**: prove the result against the schema and the secrecy rules, with faked Deps.

**Steps**:
1. `internal/status/controller_test.go`: build a store through the existing `helpers_test.go` pattern with
   the status families plus a few synthetic record and index families, including one named
   `messaging/messages` and one `storage/retry_keys`-like case as storage registers it (do NOT import
   `internal/storage/migrate` or another component: `migrate` imports `status`, so that is an import cycle),
   and fake `Deps` (sessions, pending groups, migrations, file size, reopen time).
   Seed a message with a recognizable body, a receipt, a counter row and a `carry.x` row.
2. Run `Status` inside `store.View`: assert the generation is unchanged after the call (and the store's
   generation is unchanged after a second `Status`); marshal the result and validate it against WP02's
   response schema `data` member with the test-only validator (load the schema files from
   `docs/design/slice-5-contracts/schemas` relative to the module root).
3. Families: every registered family appears exactly once with a non-empty read; index families have counts
   and no listing; a listing request for an index family and for `storage/retry_keys` is refused with the
   WP02 code; a `Limit` of 101 is refused; page one and page two of `messaging/messages` with `Limit 1`
   return different ids and a correct `next`.
4. Secrecy: the marshalled JSON contains no seeded body, no 64-hex hash, no retry key, no bearer, and not
   the test root path (search for the `t.TempDir()` string); `carry.x` does not appear in counters.
5. Components: before any beat all three are `unknown` with null `at`; after `Beat`s they show `fresh` and
   `failing` as WP11 computes.
6. `internal/status/page_test.go`: `RenderPage` on a populated `StatusData` contains each section heading;
   a value containing `<script>` (put it in a fake pending group's project) is escaped; output contains no
   `<script` tag; same secrecy checks as step 4.

**Files**: two `_test.go` files (~250 lines).

**Validation**: `GOTOOLCHAIN=go1.27.4 go test -race ./internal/status/...`.

## Acceptance

Run with only WP08 and WP11 (and what they contain: WP04, WP05, WP06, main) merged:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test -race ./internal/status/...
GOTOOLCHAIN=go1.27.4 go test -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

No acceptance step needs WP13 or later (HTTP routing, 401/403 and the CLI are WP13/WP16; the 1 s timing at
the OI-56 population is measured by WP18). Size: status ~990 after this WP (gate 1,600).

## Definition of Done

- `Status` and `RenderPage` exist with the exact signatures; `StatusData` JSON validates against WP02's
  schema.
- Every registered family appears exactly once with a read; metadata paging works; index families and
  retry keys are counted, never listed.
- Status writes nothing; no secret, body, hash, key or path in JSON or HTML.
- Tests above pass; buildgate tests pass.
- Each subtask recorded with `spec-kitty agent tasks mark-status T050 T051 T052 T053 --status done`.

## Risks

- **Schema drift**: build `StatusData` from WP02's schema, not from this prompt's prose; a mismatch fails the
  status vectors later (WP18).
- **Missing Deps inputs for file size and reopen time**: STOP and report, do not work around (WP07 is not a
  dependency of this WP, so its `Store` methods cannot be called here).
- **Cost at population**: one pass per family; never decode record bodies for counting beyond what
  FamilyStats already does.
- **Accidental write**: never call anything that registers a commit hook from `Status`.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- JSON matches WP02's schema member for member (names, null handling, enums).
- 9.7: every registered family once, with a read; paging limits 1 to 100; index and retry_keys never listed.
- No write in `Status` (generation unchanged in tests); no secret, body, hash or path in output.
- Page renders only the same data, escaped, without scripts.
- No edits to api.go/types.go; nothing outside owned files.
