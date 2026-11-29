---
work_package_id: WP06
title: Stopped-store access
dependencies:
- WP01
requirement_refs:
- FR-006
- FR-009
- C-002
- NFR-005
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 6a8a097cff31b14274079fbade6e6d07779c6d52
created_at: '2026-11-29T07:08:45.473784+00:00'
subtasks:
- T027
- T028
- T029
- T030
- T031
- T032
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/store.go
- internal/contracttest/run/storeseam.go
- internal/contracttest/run/storeseam_bbolt.go
- internal/contracttest/run/store_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/store.go
- internal/contracttest/run/storeseam.go
- internal/contracttest/run/storeseam_bbolt.go
- internal/contracttest/run/store_test.go
- internal/contracttest/run/testdata/storepkg/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP06 - Stopped-store access

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make the `store` and `store_write` step kinds run in a managed vector run, reading and
writing the stopped server's `<root>/store.db` only through the agreed store-reader seam
(`internal/storage/stoppedstore`), behind a small local `storeAccess` interface. Prove the
real adapter on a real bbolt file, with a negative self-test for every way a store step can
be wrong (count, value, schema, key).

## Context

- Today `run/preflight.go` reports every `store` and `store_write` step as pending with
  reason `store` (see `pendingSteps`), and `run/run.go` `runStep` has no case for them
  (`unsupported step`). 36 `store` steps and 3 `store_write` steps across the frozen
  package (`store.json`, `store-reopen.json`, `join-approval-kept-on-slot-failure`,
  `attach-wrong-nonce`, `attach-readiness-timing`, `attach-last-notified`) are blocked
  on this part. SC-001 counts zero harness-pending CI vectors, so this WP is on the
  critical path for WP10.
- The seam is owned by mission A (worker B) and already merged to `main` at 94392db. Read
  `kitty-specs/slice-1-harness-01M8JXNS/contracts/store-reader-seam.md` in full before
  writing code; it restates the exported API (`Open`, `Scan`, `Put`, `KeyLayout`,
  `EncodeKey`, `DecodeKey`, `ErrServerRunning`, `ErrNoStore`, `ErrReadOnly`) and lists
  exactly what the harness keeps for itself. Source:
  `internal/storage/stoppedstore/stoppedstore.go`, `internal/storage/keylayout/keylayout.go`.
  This mission never edits either package (C-001); the seam is consumed, not changed.
- Plan decisions (plan.md, Technical Context item 3 and the WP06 row): one local
  interface, one real adapter (`run/storeseam_bbolt.go`), an in-memory fake for unit tests
  only, and the real adapter proven on a real store file. Post-plan item 2 ("store
  preflight can lift with only the fake") was kept as a false-green blocker, which is why
  the real-file self-tests below are mandatory; item 13 (key part types, raw records)
  is why vector key parts are normalised by `KeyLayout` and raw writes are proven byte
  for byte.
- Contract text that governs behaviour, in `docs/design/slice-1-contracts/README.md`:
  "Running a step" (`store`, `store_write`, `unix_ms:` substitution, ~lines 143-172),
  "Matching an expectation" -> "Body comparison" and "Store steps" (~lines 186-211),
  "Store access" in the harness parts table (~line 85), and offline rule 5 (~line 281).
  Stored record format: `surfaces.md`, section "Stored records" (~line 1367). Family
  schemas: `docs/design/slice-1-contracts/schemas/store/<bucket>-<family>.schema.json`
  with `$id` `urn:agent-bus:contract:store.<bucket>.<family>:1`.
- Dependency: WP01 provides the step-aware registry (`name`, `handler`,
  `supported(step, mode, goos)`), the routing of `store`/`store_write` step kinds through
  it, `x.state(key, init)` and `x.cleanup(fn)`. WP06 registers from `store.go`'s own
  `init` and never edits `harness.go`, `preflight.go`, `run.go`, `env.go`,
  `preflight_test.go` or `selftest_test.go`. If WP01's hook does not let a step kind (as
  opposed to a harness action) register, stop and raise a change request to WP01.
- Downstream: WP10 runs a managed store vector against the WP09 stub (stop, read, write,
  start, stub check, stop, reopen) and three two-part vectors (provider plus store). It
  relies on this WP's real adapter and step pointers in failure reasons.

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick
  a base branch.
- Implementation command:
  `spec-kitty agent action implement WP06 --agent codex --mission slice-1-harness-01M8JXNS`

## Standing rules for this WP

- Paths are Windows-safe: build them with `path/filepath` (`filepath.Join`), never hard-code `/` or `\` separators in file-system paths.
- Every test path comes from `t.TempDir()`; no test writes outside its temp dir or reads the developer's home.
- No network beyond loopback (`127.0.0.1` / `localhost` listeners only); no DNS lookups of real hosts.
- Never print, log or dump the process environment (no `os.Environ()` in output, reports or test logs).
- Nothing committed contains a secret, token, token path, tailnet name or IP address other than loopback; docs and tests use placeholders such as `bus.example.test`.
- Generic wording in code, comments, docs and test names (no personal, host or organisation names).
- Stay inside `owned_files`. A small, justified out-of-map edit is allowed only with a one-line rationale in the commit; edits to a file another WP owns go to that WP as a change request.
- Contract package (`docs/design/slice-1-contracts`): the only lead-approved changes for this mission (2026-11-29) are (1) `schemas/vector.schema.json`: `read_attempt` gains `channel_nonce` and a new `channel_candidate_assert` action, with README rows (WP04 schema, WP08 README); (2) C17: `schemas/envelope.schema.json` tightening plus the one-success-status semantic check (WP07); no vector fix is expected - if implementation finds a frozen vector the stricter check rejects, the WP STOPS and reports it to the lead instead of editing the vector; (3) `freeze.md`: this mission's own rows (C15, C17, N2, N3, N5) and notes in its own new section headed `Phase-4 contract changes (slice-1-harness)`, including the OI-57 reason (WP08); (4) README N2/N3 text and the `vectors/cli-join.json` N5 note text only (WP08). Any other edit under `docs/design/slice-1-contracts` is out of bounds for every WP.
- `freeze.md` is shared with the parallel product mission (slice-1-walking-skeleton). Never touch its section `Phase-4 contract changes (slice-1-walking-skeleton)`. Mission A has approved changes to `vectors/join.json` (join-one-live-session) and `surfaces.md`; no WP in this mission edits those files.
- Lean rule: implement only the modes and arguments the frozen vectors use; production (non-test) harness code for the whole mission stays under 2,500 lines (NFR-004).
- Implementer: Codex (`codex:gpt-6.2-sol:implementer`). Reviewer: Claude Sonnet.

WP06-specific additions: no edit to anything under `internal/storage/**` (C-001); no new
module in `go.mod` (NFR-005 - bbolt is already required through the seam); WP06's
non-test code should stay around 350 lines.

### Subtask T027: Local `storeAccess` interface and in-memory fake

**Purpose**: one narrow seam between the step logic and the store, so step logic is
unit-testable and the real adapter is the only production implementation.

**Steps**:
1. Create `internal/contracttest/run/storeseam.go` with an unexported interface, for
   example:
   ```go
   type storeAccess interface {
       layout(bucket, family string) ([]keylayout.PartKind, error)
       open(root string, write bool) (storeHandle, error)
   }
   type storeHandle interface {
       scan(bucket, family string) ([]storedRecord, error)
       put(bucket, family string, key []any, value []byte) error
       close() error
   }
   type storedRecord struct { key []any; raw []byte } // key parts are string or uint64
   ```
   Keep the shape; names may differ. Map seam errors to local sentinels
   (`errStoreRunning`, `errNoStore`, `errUnknownFamily`) so `store.go` never imports
   `stoppedstore` directly.
2. Add a per-vector accessor in `storeseam.go`:
   `func (x *executor) storeAccess() storeAccess` returning
   `x.state("store.access", func() any { return bboltStore{} })`. Tests inject a fake or a
   wrapping adapter by calling `x.state("store.access", ...)` first (first init wins), so
   no package-level mutable variable and no production toggle is needed.
3. Write the in-memory fake in `internal/contracttest/run/store_test.go` only (it never
   ships): a map keyed by bucket/family holding records sorted by encoded key, which
   records every `put` call and panics (test failure) if a key part is `nil` or `""`.
4. Do not put scanning, matching or canonicalising logic in the seam; the seam is I/O only.

**Files**: `internal/contracttest/run/storeseam.go` (new), `internal/contracttest/run/store_test.go` (fake).

**Validation**: `go vet ./internal/contracttest/run/` passes; `grep -n stoppedstore
internal/contracttest/run/*.go` shows the import only in `storeseam_bbolt.go`.

### Subtask T028: Real bbolt adapter over `stoppedstore`

**Purpose**: the only production path to `store.db`.

**Steps**:
1. Create `internal/contracttest/run/storeseam_bbolt.go` with `type bboltStore struct{}`
   implementing `storeAccess`:
   - `layout` -> `stoppedstore.KeyLayout`.
   - `open(root, write)` -> `stoppedstore.Open(root, stoppedstore.ReadOnly|ReadWrite)`.
   - `scan` -> `(*Store).Scan`, copying `Record.Key`/`Record.Raw` into `storedRecord`.
   - `put` -> `(*Store).Put`; `close` -> `(*Store).Close`.
2. Translate sentinels with `errors.Is`: `stoppedstore.ErrServerRunning` ->
   `errStoreRunning`, `ErrNoStore` -> `errNoStore`, `ErrUnknownFamily` ->
   `errUnknownFamily`. Any other error is wrapped without value bytes (the seam already
   names only bucket, family and key; do not add record bytes).
3. Import only `internal/storage/stoppedstore` and `internal/storage/keylayout` (for
   `PartKind`). Do not import `go.etcd.io/bbolt` in non-test code.

**Files**: `internal/contracttest/run/storeseam_bbolt.go` (new).

**Validation**: T032 real-file tests exercise every method of `bboltStore`; `go mod tidy`
leaves `go.mod` and `go.sum` unchanged.

### Subtask T029: The `store` step

**Purpose**: implement README "Store steps" exactly.

**Steps**:
1. Create `internal/contracttest/run/store.go`. In its `init`, register (under WP01's fixed registry key `store`) the `store` step
   kind with WP01's registry: `supported` returns `"managed-only"` in `External` mode (the
   store root is not harness-owned there) and `""` otherwise (no `os:windows`: bbolt
   locks work on Windows). The handler receives the substituted `model.StoreStep`
   (`internal/contracttest/model/model.go`, `StoreStep`, `StoreRecord`).
2. Run the T031 guards, then `open(root, false)` and `defer close`. The root is
   `x.vars.storedString("root")`.
3. `scan(bucket, family)`. An unknown family is a step failure naming bucket and family.
4. Key filter: read `layout(bucket, family)`. If `len(key_parts) > 0` and its length
   differs from the layout, fail ("key_parts length does not match the family layout").
   For each part: JSON `null` matches any part and is never encoded or passed anywhere;
   a `PartUint64` part is decoded with `json.Number` (a JSON integer, or the integer that
   `unix_ms:` substitutes) and converted to `uint64` (negative, fractional or > uint64
   fails the step); a `PartString` part is decoded as a JSON string and compared with
   `==`. Never call `EncodeKey` with `nil` or `""`; the harness compares decoded parts
   itself.
5. `where` filter: decode each record's `raw` with `match.Decode`, and for each
   `where` entry take `match.Get(doc, pointer)` and compare with the decoded entry value
   using `match.Equal`. A missing pointer means "does not match" (not an error).
6. Count: exactly `count` records must remain; otherwise fail with
   `expected <count> records, found <n>` (counts only, no values).
7. Compare in key order (the order `scan` returns): for record `i`, build a
   `match.Expectation{Schema, Body, Bind, Vars, Templates, Differs, Ignore}` from
   `records[i]` and call `match.MatchBody(exp, raw, &x.vars, match.Options{ValidateSchema:
   x.schemas, NotMinted: notMinted})`; commit `result.Bound` the way `runStep` commits
   HTTP/CLI binds. Route errors through `matcherError` so reasons stay value-free.
8. Family-schema check: every MATCHED record's `raw` must validate against
   `urn:agent-bus:contract:store.<bucket>.<family>:1` via `x.schemas`, even when the
   step's `records[i].schema` is omitted. A schema failure reports the schema id and
   instance pointer only (as `newSchemaCheck` already does).
9. Every failure returned by the handler is prefixed by the runner with the step pointer
   (e.g. `/vectors/0/steps/3`), so a reviewer can see which store step failed.

**Files**: `internal/contracttest/run/store.go` (new).

**Validation**: T032 tests for null parts, exact deadline key, where, wrong count, wrong
value and schema-invalid record.

### Subtask T030: The `store_write` step

**Purpose**: write records the server will read on its next start.

**Steps**:
1. In `store.go`'s `init`, register (under WP01's fixed registry key `store_write`) the `store_write` step kind with the same
   `supported` rule as `store`.
2. Exactly one of `record` and `raw_text` must be present; otherwise fail the step.
3. Key: convert each `key` part by the family layout exactly as in T029 step 4, except
   that `null` is refused (a write needs a full key).
4. `record`: canonicalise with RFC 8785 (JCS) in `store.go`: object members sorted by
   UTF-16 code units of the member name; no whitespace; strings escaped per RFC 8785
   (only `"`, `\`, and control characters U+0000-U+001F; `\b \t \n \f \r` short forms,
   others as `\u00xx` lowercase hex; no HTML escaping, U+2028/U+2029 written raw - so
   do NOT use `encoding/json` string output); integers written as plain decimal. Lean
   rule: the frozen vectors' `store_write` records hold no non-integer numbers, so a
   fractional or exponent number fails the step with a value-free reason rather than
   implementing the ES6 float algorithm. Decode with `json.Decoder.UseNumber`.
5. `schema_valid`: when absent or `true`, the canonical `record` must validate against
   the family schema before writing (a failure fails the step, nothing written); when
   `false`, write without checking (the offline validator, rule 5, already proves it
   fails its schema).
6. `raw_text`: write the bytes of the string exactly as given - no parse, no
   canonicalisation, no schema check, whatever `schema_valid` says (the older- and
   newer-format vectors write records the current schema rejects).
7. Run the T031 guards, `open(root, true)`, `put`, `close`; return a `close` error as a
   step failure.

**Files**: `internal/contracttest/run/store.go`.

**Validation**: T032 canonical-record test, the noncanonical `raw_text` byte-for-byte
test and its canonicalising-wrapper control.

### Subtask T031: Server-stopped and workspace guards

**Purpose**: the harness never opens the store while the server runs, never hangs on a
held lock, and never touches a file outside the vector workspace.

**Steps**:
1. Server exit: if the executor's managed server process is still running (its `done`
   channel in `run/server.go` not closed), fail the step with `server is running` without
   opening the store. `server_stop` (`stopServerLocked`) already waits for `done`; read the
   state under `x.serverMu` and do not edit `server.go` (if a helper is missing, add it in
   `store.go`).
2. Held lock: `errStoreRunning` from `open` is retried at most a small bounded number of
   times (total wait no more than 2 s, each attempt already bounded at 250 ms by the
   seam), then the step fails with `store lock is held`. Never loop unbounded; honour
   `ctx` cancellation between attempts.
3. `errNoStore` fails with `store.db is missing or empty` (the seam never creates it).
4. Confinement: the root must be inside the vector workspace `x.tmp`. Resolve both with
   `filepath.EvalSymlinks` and require `filepath.Rel(tmpReal, rootReal)` to be
   `filepath.IsLocal`; a root that is, or passes through, a symlink to outside fails
   with `store root is outside the vector workspace` BEFORE `open` is called.
5. Also `os.Lstat(filepath.Join(root, "store.db"))`: refuse a `store.db` that is a
   symlink or not a regular file, before `open` (see Notes: `stoppedstore.Open` follows
   the final path).
6. Serialise guards and open/close per vector with a mutex held in `x.state`, so a
   `background` group cannot open the store concurrently with another store step.

**Files**: `internal/contracttest/run/store.go`.

**Validation**: T032 server-running, held-lock, outside-root and symlink tests.

### Subtask T032: `testdata/storepkg` and self-tests on a real store file

**Purpose**: prove the real adapter and every negative case (FR-009), with failure
reasons pointing at the store step.

**Steps**:
1. Create `internal/contracttest/run/testdata/storepkg/`, mirroring the layout of
   `run/testdata/pkg` (`catalogue.json`, `contract-tests.md`, `schemas/`, `vectors/`):
   copies of the store schemas the vectors use (at least `storage-meta`,
   `membership-deadlines`, `governance-projects`, plus whatever they `$ref`, e.g.
   `common.schema.json`) and synthetic vectors with no fixture, one per test case below.
   `load.Load("testdata/storepkg")` must return zero findings. Values are placeholders
   (`example-project`, `bus.example.test`).
2. In `store_test.go`, a helper creates `<dir>/root/store.db` with `go.etcd.io/bbolt`
   directly (test code may) in `t.TempDir()`, seeds records with keys encoded by
   `stoppedstore.EncodeKey`, and closes the file. Build the executor with the existing
   `workspaceExecutor(t, dir)` (harness_test.go), seed `root` to `filepath.Join(dir,
   "root")`, set `x.schemas = newSchemaCheck(pkg)`, and run a vector's steps through
   `x.runSteps` so errors carry step pointers.
3. Write the tests listed in the acceptance criteria. Each negative test asserts both
   that it fails and that the reason starts with the pointer of the store step, and each
   is paired with a positive control that passes on the same file.
4. Run the timing-sensitive tests (held lock, server running) with `-count=3`.

**Files**: `internal/contracttest/run/store_test.go` (new), `internal/contracttest/run/testdata/storepkg/**` (new).

**Validation**: `go test ./internal/contracttest/run/ -run 'Store' -count=3` passes.

## Acceptance criteria

- **AC-1** `TestStorePreflight`: for a step list holding one `store` and one `store_write`
  step, `Preflight` returns not-pending (`""`, false) in `Managed` mode on `linux` and on
  `windows`, and returns reason `managed-only` in `External` mode. The test lives in
  `store_test.go` (not WP01's `preflight_test.go`).
- **AC-2** `TestStoreFrozenNotPending`: `Preflight` over every vector of the frozen package
  (`docs/design/slice-1-contracts`) in `Managed` mode on `linux` never returns reason
  `store` (0 vectors with reason `store`). WP01's 54-reason snapshot stays green because
  it is built from WP01's built-ins only.
- **AC-3** `TestStoreRoundTripRealFile`: on a bbolt file created in `t.TempDir()`, a
  vector `store_write` (record under `governance/projects` key `example-project`), then a
  `store` step with `count: 1` and the same body, passes; between the two steps the
  file is closed and reopened read-only (the test asserts the bbolt file is not held open
  by opening it with bbolt from the test between steps).
- **AC-4** `TestStoreWriteRecordCanonical`: a `record` written with members in
  non-sorted order and a string holding `<`, `&` and a control character is stored as
  exactly the expected RFC 8785 bytes (byte-for-byte comparison with a literal in the
  test); a record holding a fractional number fails the `store_write` step and nothing is
  written (scan count 0).
- **AC-5** `TestStoreWriteRawTextVerbatim` (post-plan round 2, lead ruling 2026-11-29:
  item 13): a NONCANONICAL `raw_text` (extra whitespace, non-sorted member names, e.g.
  `{ "id" : "meta",  "format_version": 0 }` plus a trailing newline) under
  `storage/meta` key `meta` is written, the file closed and reopened read-only, and the
  stored bytes equal the original input byte for byte. Control: the same vector run with a
  test wrapper `storeAccess` that canonicalises the value before `put` makes the
  byte-for-byte check FAIL. (The two frozen migration literals in
  `vectors/store-reopen.json` ~lines 109 and 171 are already canonical and cannot prove
  this.)
- **AC-6** `TestStoreWriteSchemaValid`: a `raw_text` the family schema rejects is written
  (step passes, no schema check); a `record` that fails its family schema with
  `schema_valid` absent fails the `store_write` step and writes nothing; the same record
  with `schema_valid: false` is written.
- **AC-7** `TestStoreDeadlineKeyExact`: a `membership/deadlines` record seeded with key
  `[<ms>, "session_lease", "s-example..."]`, where `<ms>` is `unix_ms:` of a bound RFC 3339
  variable, is matched by a `store` step with `key_parts` `[unix_ms:var, "session_lease",
  null]` and `count: 1` (passes); a step whose substituted first part is `<ms>+1` with
  `count: 1` fails at that step with `expected 1 records, found 0`, and with `count: 0`
  passes.
- **AC-8** `TestStoreNullKeyPart`: on the in-memory fake (T027), a `store` step whose
  `key_parts` contain `null` matches records with any value in that part, and the fake
  observes no call carrying `nil` or `""` as a key part (0 such calls).
- **AC-9** `TestStoreWrongCount`: on the real file with two records in the family, a
  `store` step with `count: 1` fails, and the reason starts with that step's pointer;
  `count: 2` passes.
- **AC-10** `TestStoreWrongValue`: a `store` step whose expected body differs from the
  stored record in one member fails at that step's pointer; the correct body passes. The
  reason does not contain the stored or expected member value (sentinel string asserted
  absent).
- **AC-11** `TestStoreSchemaInvalidRecord`: a record seeded directly with bbolt that fails
  its family schema (e.g. an extra member) makes a `store` step that matches it fail at
  that step's pointer with a reason naming `urn:agent-bus:contract:store.<bucket>.<family>:1`,
  even when the step's expected body would otherwise match (the step uses `ignore` for the
  extra member).
- **AC-12** `TestStoreWhere`: with three records in a family, a `where` entry on a JSON
  pointer selects exactly the records whose decoded value equals the entry (count asserted
  exactly), and records are compared in key order (a vector listing them out of key order
  fails).
- **AC-13** `TestStoreRefusesRunningServer`: with a held bbolt lock (the test holds a
  read-write bbolt handle on the file), a `store` step fails with `store lock is held`
  within 5 s (measured) and does not hang; with the executor reporting a live managed
  server (a started child whose `done` is open), the step fails with `server is running`
  and the store is not opened. Run 3 times (`-count=3`) without flake.
- **AC-14** `TestStoreRootConfinement`: a `root` variable pointing outside `x.tmp`, a
  `root` that is a symlink to an outside directory holding a valid `store.db`, and a
  `root` reached through `../` each make both `store` and `store_write` fail with `store
  root is outside the vector workspace`; after the attempts the outside `store.db` holds
  exactly its original record (read back with bbolt in the test). Skipped on Windows only
  for the symlink cases if symlinks are unavailable, as `TestHarnessWorkspaceConfinement`
  does.
- **AC-15** `TestStoreMissingStore`: a root with no `store.db`, and one with a zero-length
  `store.db`, both fail the `store` step with `store.db is missing or empty`, and neither
  file is created or grown (size asserted).
- **AC-16** Code checks for the reviewer: `stoppedstore` is imported only by
  `run/storeseam_bbolt.go`; `go.etcd.io/bbolt` appears only in `_test.go` files under
  `internal/contracttest/run`; the in-memory fake is in `store_test.go`; `git diff
  --stat` shows no file under `internal/storage/` and no change to `go.mod`/`go.sum`.

## Notes

- **store.db symlink confinement** (post-plan round 2, lead ruling 2026-11-29: item
  R2-new WP06 - NOTE, not a criterion): the harness only opens stores under temp roots it
  created itself (`root` is seeded by `setupTarget` in `run/target.go` as
  `filepath.Join(x.tmp, "root")`), and WP06 must refuse a root outside the harness temp
  area (T031 step 4, AC-14). `stoppedstore.Open` follows the final `store.db` path
  (`internal/storage/stoppedstore/stoppedstore.go` ~line 72), so T031 step 5 also refuses
  a `store.db` that is a symlink; the existing confinement pattern to follow is
  `TestHarnessWorkspaceConfinement` (`run/harness_test.go` ~line 227). A test for the
  `store.db` symlink case is welcome but is not an acceptance criterion.
- Coordination with WP01: if the registry routes `store`/`store_write` differently from
  what this prompt assumes (for example a step-kind registration with another signature),
  follow WP01's merged API; if it cannot express a step kind at all, raise a change
  request to WP01 rather than editing `run.go` or `preflight.go`.
- Coordination with WP09/WP10: WP09's stub writes a real bbolt `store.db` under the root;
  WP10's managed store vector exercises this WP's adapter end to end. Keep failure
  reasons stable (`server is running`, `store lock is held`, `store.db is missing or
  empty`, `store root is outside the vector workspace`, `expected N records, found M`)
  so WP10's controls can assert them.
- External mode reports store steps `managed-only`. In practice every frozen store vector
  begins with `server_stop`, which is already `managed-only` in external mode, so this
  changes no external-mode pending reason.

## Definition of Done

- `go vet ./...` passes.
- `go test ./...` passes.
- Offline validation of both packages passes:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and the deferred
  package if present).
- `go run ./cmd/hygiene` passes.
- The negative self-tests (AC-9, AC-10, AC-11 and the AC-5 control) are shown failing
  against a wrong target, with their output quoted in the review evidence.
- Timing-involved self-tests run 3 times for flakiness:
  `go test ./internal/contracttest/run/ -run 'Store' -count=3`.
- All acceptance criteria above are met.
- Subtask completion recorded with
  `spec-kitty agent tasks mark-status <Txxx> --status done` for T027-T032
  (event-sourced, no checkboxes).

## Risks

- **Fake hides a real-store difference** (key part types, raw bytes): closed by running
  AC-3, AC-5, AC-7, AC-9 to AC-15 on a real bbolt file; only AC-8 uses the fake.
- **Number handling**: `json.Number` versus `uint64` versus `float64` mismatches make
  deadline keys silently not match. AC-7's adjacent-millisecond control catches a loose
  comparison and a dropped key filter.
- **Canonicalisation drift**: using `encoding/json` output produces HTML escapes and
  escaped U+2028, which is not RFC 8785; AC-4 pins exact bytes.
- **Lock waits**: an unbounded retry on `ErrServerRunning` would hang a whole run; AC-13
  bounds it.
- **Confinement bypass via symlink**: AC-14 and the Notes item.
- **Line budget**: keep the canonicaliser minimal (integers only, per the lean rule).

## Reviewer Guidance

- Reviewer: Claude Sonnet. Lean rule: a finding is a blocker only if it is likely in normal
  use, or is a data, secret or security failure; a false green counts as likely in normal
  use. Two review rounds per checkpoint.
- Check first for false greens: does each negative test actually reach the store step and
  fail there (reason starts with the step pointer), and does its positive twin pass on the
  same file? Does AC-5's canonicalising control really fail? Does AC-7's `+1` control fail?
- Check that `null` key parts are matched by the harness and never reach `EncodeKey`, and
  that `uint64` parts are compared as `uint64`, not as strings or floats.
- Check that `raw_text` bypasses parsing and schema checks, and that `record` writes are
  schema-checked unless `schema_valid: false`.
- Check confinement happens before `open`, and that no error message carries record bytes.
- Check scope: no edits outside `owned_files`, nothing under `internal/storage/`, no new
  module, no edit to WP01's files.
