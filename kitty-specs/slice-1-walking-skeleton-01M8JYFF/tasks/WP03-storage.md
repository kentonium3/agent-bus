---
work_package_id: WP03
title: 'Storage: engine seam, bbolt, create, strict reopen, transactions, scans, retry registry'
dependencies:
- WP02
requirement_refs:
- FR-004
- FR-014
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: d4e1276d191da9d946564f07fefa5565c06daf90
created_at: '2026-11-29T09:13:48.440588+00:00'
subtasks:
- T017
- T018
- T019
- T020
- T021
- T022
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/engine.go
- internal/storage/engine_test.go
- internal/storage/bolt.go
- internal/storage/bolt_test.go
- internal/storage/store.go
- internal/storage/store_test.go
- internal/storage/families.go
- internal/storage/families_test.go
- internal/storage/tx.go
- internal/storage/tx_test.go
- internal/storage/records.go
- internal/storage/records_test.go
- internal/storage/scan.go
- internal/storage/scan_test.go
- internal/storage/retry.go
- internal/storage/retry_test.go
- internal/storage/hooks.go
- internal/storage/hooks_test.go
- internal/storage/reopen_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/storage/engine.go
- internal/storage/engine_test.go
- internal/storage/bolt.go
- internal/storage/bolt_test.go
- internal/storage/store.go
- internal/storage/store_test.go
- internal/storage/families.go
- internal/storage/families_test.go
- internal/storage/tx.go
- internal/storage/tx_test.go
- internal/storage/records.go
- internal/storage/records_test.go
- internal/storage/scan.go
- internal/storage/scan_test.go
- internal/storage/retry.go
- internal/storage/retry_test.go
- internal/storage/hooks.go
- internal/storage/hooks_test.go
- internal/storage/reopen_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - Storage: engine seam, bbolt, create, strict reopen, transactions, scans, retry registry

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Implement the `internal/storage` package behind the API that WP01 froze in
`internal/storage/api.go`: the storage engine seam over bbolt, `Create` (generation 1),
strict `Open`, write and read transactions with owner-bound handles, record and index writes
with the common fields, boundary-aware scans, the store generation, the retry-key registry and
the `OnCommitting` hook. Delete `internal/storage/stub_wp03.go` when every method it held is real.

## Context

**Why this WP exists.** Every server component (WP04 to WP10) and provisioning (WP13) writes
through this package. After WP03 merges, WP04 to WP10 run in parallel against it (plan,
"Proposed work-package split", Parallelism). FR-004 (one retry-key registry) and FR-014 (strict
reopen: `migration_required`, `record_corrupt`, `busy`) are the requirements it serves; the plan
concern is IC-02 ("Store": transactions, common fields, generation, retry registry, strict
reopen; risks: bbolt lock behaviour on Windows CI, strict reopen of every record at start).

**Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
I-15); treat its `api.go` files as frozen. Gate items that bind this WP: **I-1** (`storage.Create(root, meta,
families, first func(*Store, *Tx) error)`; `PutRecord` and `PutIndex(key, target any)` with nil,
string and unsigned-integer targets), **I-2** (`Scan` with 0..n-1 prefix parts and
`ScanTo(upper)`), **I-3** (`Store.Owner` once per owner), **I-9** (`Tx.OnCommitting`). WP02 is
merged: `contract.Decode` and the shapes DSL, `contract.Canonical` (RFC 8785, integer-only) and
`internal/platform` (owner-only create and check, Clock) are real and you consume them.

**Stub convention** (plan, "Stub convention"). WP01 wrote `internal/storage/api.go` (exported
types, interfaces, constructors; frozen) and `internal/storage/stub_wp03.go` holding exactly the
methods this WP implements, each returning `contract.ErrNotBuilt`. You delete `stub_wp03.go` (the
sanctioned out-of-plan edit, see Owned files) and add your own files, so every intermediate
state compiles. **A change to `api.go` (or to any
file another WP owns) is an interface amendment: STOP and report to the orchestrator, who
approves and records it in this WP. Never edit it unilaterally.** Read `api.go` and
`stub_wp03.go` first: the exact Go names, parameter types and doc comments there override any
naming used informally in this prompt. Where this prompt and `api.go` disagree on behaviour (not
naming), stop and report.

**Import rule** (plan, "Inter-component interfaces"): `storage -> contract, platform, keylayout`
only (plus the standard library and bbolt). `TestImportGraph` in `internal/buildgate` enforces
it. Tests may additionally import `internal/contract/shapetest` (test tooling).

**The store transaction model** (plan, "Store transaction model over bbolt"; quoted, this is the
spec for this WP):

- **Create.** "`storage.Create(root, meta, families, first func(s *Store, tx *Tx) error)` gives
  the callback the new store, so it can take owner handles (`s.Owner("identity")`) and write
  through the owner's own code. It creates the file owner-only, every owner bucket and family
  bucket, and runs one write transaction that is the store's **generation 1**: `storage/meta`
  (`format_version` 1, `generation` 1, hat, origin) and whatever `first` writes (`controller
  configure` passes the operator credential and its hash index). Test: configure -> close ->
  strict reopen with real bbolt succeeds and reports generation 1 on `health.ready`."
- **Open.** "`storage.Open(root, families, opts)` opens `store.db` with a 1 s bbolt lock timeout;
  a timeout is `busy` (`retry_after_seconds` 1). In one read transaction it checks
  `storage/meta.format_version` (other than 1 is `migration_required`, `data.from_version`), then
  decodes every record of every registered family with its owner's shape (`record_corrupt`,
  `data.bucket`, `data.family`)."
- **Transactions.** "`Store.Update(fn func(*Tx) error) error` and `Store.View`. One write
  transaction at a time (bbolt). Owners reach their bucket only through the owner-bound handle
  (`owned.In(tx)`)." `Tx` exposes no bucket by name (plan, "Owner-bound store handles").
- **Records and indexes are different writes.** "`Family` is declared as `Record` or `Index`.
  `PutRecord(key, rec)` stamps the common fields: `generation`, `revision` (previous + 1, or 1),
  `created_at` (kept), `updated_at` (`Tx.Now`), `last_change` from `Tx.Change`.
  `PutIndex(key, target any)` (target nil, a string, or an unsigned integer written as a JSON
  integer: `policy_current` holds a revision and `message_ids` a sequence) writes exactly
  `{"schema_version": 1}` or `{"schema_version": 1, "target": <value>}`. Values are marshalled
  with `contract.Canonical`."
- **Generation.** "The first write or delete in an `Update` advances `storage/meta.generation`
  once; a transaction that writes nothing advances nothing. A replay writes only its
  reservation's `replays` in the retry request's own transaction."
- **Keys and scans.** "`Get`/`Put`/`Delete` take full keys through `keylayout.Encode`.
  `Scan(prefix []any, fn)` takes **0**..n-1 parts (an empty prefix scans the whole family) and
  `ScanTo(upper []any, fn)` iterates in key order from the start of the family up to and
  including an upper bound on the leading parts (the sweeper reads `deadlines` up to
  `unix_ms(now)` without knowing exact deadlines). Prefixes are encoded the same part encoding
  plus the trailing zero separator, so a string prefix `a` never matches `ab`. keylayout is
  unchanged (it is on `main`)."
- **Retry-key registry.** "`Tx.Reservation(scope []any, key string)` and `Tx.Reserve(scope, key,
  Reservation{Operation, IntentSHA256, Owner, Result{Status, Code, HTTPStatus, Data}})`, the
  frozen receipt shape. The record key is the hex SHA-256 of the RFC 8785 form of `[scope,
  key]`; the raw key is never stored. `state` is always `committed` in slice 1."
- **Time.** "`Tx.Now` is sampled by `api` immediately after the write transaction is acquired, so
  a request that waited for the writer never stamps an earlier time."
- **Engine seam.** "`storage` talks to bbolt only through `Engine`/`EngineTx` in `bolt.go`."
- **Rule from the store design.** "No transaction is held across a wait or network I/O."

**`OnCommitting`** (plan, "Expiry, rule sweeps and the restart floor"): "`Tx.OnCommitting(fn)`,
a storage hook run once, last, before commit, on request paths". manager (WP09) queues the
deferred stall-alert publication on it; by N1 that publication must also happen inside a
*refused* request's transaction when the refusal commits (`session_expired`/`not_member` from
`SessionGate.Authorize`, `choice_required` from acknowledge mint guard 5; the only refusals that
set `Refusal.Commit`, plan "The refusal and result types").

**Contract sources** (frozen; read, never edit):
`docs/design/slice-1-contracts/surfaces.md` "Stored records" (buckets, values, common fields,
generation, key encoding, the family/key/id table, retry-key reservation records), "Retry keys"
(scopes, intents, "What a refusal writes"), "Local operations" (`controller run`: `busy`,
`migration_required`, `record_corrupt`), "Health" (`health.ready` reports the generation);
`schemas/store/storage-meta.schema.json`, `storage-retry_keys.schema.json`,
`storage-migrations.schema.json` (the three families `storage` owns) and the index schemas
(`*-deadlines`, `messaging-inbox`, `identity-credential_by_hash`,
`membership-session_by_conversation`, `messaging-message_ids`, `governance-policy_current`);
vectors `vectors/store-reopen.json` (`st-corrupt`, `st-older-format`, `st-newer-format`) and
`vectors/cli-local.json` `cl-run` (second opener `busy`).

**Layout the harness depends on.** `internal/storage/stoppedstore` (on `main`, read-only) opens
the server's stopped store and reads/writes it as: one top-level bucket per owner, one nested
bucket per family, keys from `keylayout.Encode`, values verbatim. Your layout must be exactly
that, or every `store_write`/`store` vector step breaks.

## Owned files

Exactly the frontmatter's `owned_files`, all new, all in `internal/storage/`:

- `engine.go` (seam interfaces, if `api.go` does not already declare them), `engine_test.go`;
- `bolt.go` (the **only** file that imports `go.etcd.io/bbolt`), `bolt_test.go`;
- `store.go` (Create, Open, Owner), `store_test.go`;
- `families.go` (the three storage-owned family shapes, family registration), `families_test.go`;
- `tx.go` (Update, View, Tx, generation), `tx_test.go`;
- `records.go` (PutRecord, PutIndex, Get, Put, Delete), `records_test.go`;
- `scan.go`, `scan_test.go`;
- `retry.go`, `retry_test.go`;
- `hooks.go` (OnCommitting), `hooks_test.go`;
- `reopen_test.go` (the end-to-end store tests of T022).

**Sanctioned out-of-plan deletion** (spec-kitty may print ACTIVE_WP_SCOPE_VIOLATION; record it in
the hand-off): delete `internal/storage/stub_wp03.go`, which WP01 created. No other edit to a WP01
file is sanctioned; a change to `api.go` is an interface amendment: STOP and report.

**Extra files.** A file not listed above in `internal/storage/` is a small out-of-map edit: add it
only if needed, and record it in the hand-off with a one-line rationale.

**Read but do not edit:** `internal/storage/api.go`, `internal/storage/helpers_test.go`,
`internal/storage/keylayout/*` (on `main`, unchanged by this mission; counted under storage),
`internal/storage/stoppedstore/*` (harness tooling, never imported by the binary),
`internal/contract/*`, `internal/platform/*`, `internal/core/*`, `internal/buildgate/*`,
`go.mod`, `go.sum`, everything under `docs/design/`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP03-specific additions:

- This WP changes nothing under `docs/design/`.
- No new module and no `go.mod`/`go.sum` edit (DIRECTIVE_051; `TestLinkedModules` requires the
  `dep` lines to be exactly `go.etcd.io/bbolt` and `golang.org/x/sys`).
- Tests use `t.TempDir()` roots only; never a real bus root.

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`.
- Mission branch: `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base
  branch by hand.
- Implementation command (run by the orchestrator, not by you; you run no spec-kitty commands):
  `spec-kitty agent action implement WP03 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`

### Subtask T017: Engine/EngineTx seam and bolt.go

**Purpose.** The storage engine is one of the five named seams (spec FR-016; plan "Seams":
"Storage engine | `storage.Engine` / `EngineTx` | `storage.Bolt` | none"). Everything else in the
package talks to the engine through the interface, so bbolt is imported in exactly one file.

**Steps.**

1. Read the `Engine`/`EngineTx` declarations WP01 froze (in `api.go`, or in `stub_wp03.go` if
   WP01 put the seam there; if it is in the stub, move the declarations into your `engine.go`
   unchanged). Implement them; do not widen them. If the frozen seam lacks an operation you need
   (for example a nested-bucket cursor seek), that is an interface amendment: stop and report.
2. In `bolt.go`, implement `Bolt` over `go.etcd.io/bbolt` v1.4.3: open with
   `bolt.Options{Timeout: time.Second}` (the 1 s lock timeout), read-write mode for the server;
   nested buckets `tx.Bucket([]byte(owner)).Bucket([]byte(family))`, as
   `stoppedstore.Scan`/`Put` read them; cursors in key order (`Seek`, `Next`); `Put`, `Get`,
   `Delete`; `Begin(writable)`, `Commit`, `Rollback`, `Close`.
3. Map `bolt.ErrTimeout` to the `busy` refusal: `contract.Refuse(<busy code>)` with
   `RetryAfter: 1` and `Data` nil (the `cl-run` vector expects `"data": null`,
   `"retry_after_seconds": 1`). Use the code constant from `internal/contract/codes.go`.
4. Copy every value returned from bbolt before the transaction ends (bbolt memory is only valid
   inside the transaction). `stoppedstore` does the same with `bytes.Clone`.
5. Create the file owner-only before bbolt opens it on `Create` (see T018): use the platform
   helper frozen in `internal/platform/api.go` (`CreateOwnerOnly`, 0600 on POSIX, owner-only
   DACL on Windows) and pass bbolt file mode 0600. On `Open`, check the existing file with the
   platform owner-only check if `api.go`'s `Open` documents it; otherwise do not invent a new
   refusal.

**Files.** `engine.go`, `bolt.go`, `bolt_test.go`.

**Validation.**

- `grep -l 'go.etcd.io/bbolt' internal/storage/*.go` lists only `bolt.go` (tests excepted).
- `bolt_test.go`: put/get/delete/cursor order over nested buckets; a value read inside a
  transaction is still intact after it ends.

**Edge cases.** Windows CI: bbolt uses `LockFileEx`; the second-opener test (T022) must pass on
all three OSes. Do not depend on POSIX `flock` semantics in test assertions beyond "the second
open times out".

### Subtask T018: Create and Open (strict reopen)

**Purpose.** `controller configure` (WP13) creates the store in one transaction that is
generation 1; `controller run` (WP10) reopens it strictly before listening (FR-014; vectors
`st-corrupt`, `st-older-format`, `st-newer-format`, `cl-run`).

**Steps.**

1. `Create(root, meta, families, first)` per the frozen signature:
   1. `path := filepath.Join(root, "store.db")`. If the file already exists, return an error
      and never truncate it (provisioning decides `unchanged`/`state_conflict` before calling
      Create).
   2. Create the file owner-only (T017 step 5), open the engine.
   3. In **one** write transaction: create every owner top-level bucket (`storage`, `identity`,
      `governance`, `membership`, `messaging`, `manager`, `status`) and every family bucket of
      `families` plus the three storage families (`meta`, `migrations`, `retry_keys`); write
      `storage/meta` key `["meta"]` with `schema_version` 1, `id` `"meta"`, `revision` 1,
      `generation` 1, `created_at` and `updated_at` `Tx.Now`, `last_change` from `Tx.Change`,
      `format_version` 1, `hat`, `bus_origin` (the schema's member name; the plan says
      "origin"); then call `first(s, tx)` so the callback can call `s.Owner(...)` and write.
      Everything written in this transaction carries `generation` 1; generation does not
      advance again inside it.
   4. If `first` returns an error, roll back, close, and remove the file you created, so a
      failed configure leaves no half-made store.
2. `Open(root, families, opts)`:
   1. Open with the 1 s lock timeout; timeout -> `busy` (T017 step 3).
   2. In one **read** transaction, read `storage/meta` raw and extract `format_version`
      **before** applying the meta shape: `st-older-format` writes `format_version` 0 and
      `st-newer-format` writes 2, both of which the strict meta shape (`const 1`) would reject
      as `record_corrupt`. Any value other than the integer 1 -> `migration_required` with
      `Data` `{"from_version": <int>}`. A missing meta record, or a meta value that is not JSON
      or has no integer `format_version`, -> `record_corrupt` with `{"bucket": "storage",
      "family": "meta"}`.
   3. Then, for every registered family (the caller's `families` plus the three storage
      families), in a fixed order (the order `families` gives, storage first), iterate every
      key/value: decode the key with `keylayout.Decode(bucket, family, raw)` and the value with
      WP02's strict decoder against the family's shape, in the stored-record reporting mode the
      plan describes ("the same decoder, with `Report` returning a `record_corrupt` ... instead
      of `request_invalid`"; use the decoder API as WP02 delivered it). The first failure ->
      `record_corrupt` with `Data` `{"bucket": <owner>, "family": <family>}` (exactly these two
      members; `st-corrupt` expects `{"bucket": "governance", "family": "projects"}`). Stop at
      the first failure.
   4. Close the engine before returning any refusal, so the lock is released.
   5. Return `*Store` with the generation readable for `health.ready` (through whichever
      accessor `api.go` froze).
3. Family registration: reject (error) a family whose bucket is not one of the seven owners, a
   duplicate (bucket, family), or a family with no layout in `keylayout` (`keylayout.Layout`
   returns `ErrUnknownFamily`). These are programming errors at wiring time.
4. Storage-owned shapes: write Go shape literals for `storage/meta`, `storage/migrations` and
   `storage/retry_keys` (WP02's DSL) and register them as `Record` families. Hold each to its
   schema with `shapetest.AssertMatches(t, shape, "urn:agent-bus:contract:store.storage.meta:1")`
   (and `...storage.migrations:1`, `...storage.retry_keys:1`) in a test.

**Files.** `store.go`, `families.go`, `store_test.go`, `families_test.go`.

**Validation.**

- Create -> Close -> Open succeeds; generation is 1; the meta record decodes with the meta shape.
- The file mode is 0600 on POSIX (`os.Stat(...).Mode().Perm()`), owner-only on Windows through
  the platform check.
- Table test mirroring the three `store-reopen` vectors: write the vector's raw bytes with the
  engine directly (or with `stoppedstore` in a test, which is allowed: it is test tooling) and
  assert the exact code and `Data`.
- `first` returning an error leaves no `store.db`.

**Edge cases.** `format_version` given as `1.0` or `"1"` is not the integer 1:
`migration_required` only when it is an integer other than 1; a non-integer is `record_corrupt`
for `storage/meta`. Empty family buckets are fine. A bucket present in the file but not
registered is not decoded (only registered families are checked).

### Subtask T019: Update/View, Tx, Owner handles, PutRecord, PutIndex, generation

**Purpose.** The write path every component uses, with the common fields and the store
generation stamped in one place (plan, "Records and indexes are different writes"; "Generation").

**Steps.**

1. `Store.Owner(name)` returns the owner-bound handle; a second call with the same name panics;
   an unknown owner name panics. `Owned.In(tx)` gives access to that owner's bucket only:
   operations on a family not registered under that owner return an error. `Tx` itself exposes
   no bucket by name.
2. `Store.Update(fn)`: begin the engine write transaction; `Tx.Now` is set by `api` right after
   acquisition (plan, "Time"), through the mechanism `api.go` froze. A `PutRecord`, `Reserve` or
   generation advance with a zero `Tx.Now`, or a `PutRecord` with no `Tx.Change` set, returns an
   error instead of writing an invalid record.
3. Commit rule at the storage boundary: `Update` commits when `fn` returns nil. It also commits,
   and then returns the same error, when `fn` returns an error that `errors.As` to
   `*contract.Refusal` with `Commit` true (the plan's commit rule; N1 needs the committed
   refusal's writes and its `OnCommitting` publication). Any other error rolls back. If
   `api.go` freezes a different mechanism for committing refusals, follow `api.go`.
4. `Store.View(fn)`: read transaction; every write method returns an error in it; generation is
   never touched.
5. Generation: on the first `Put`/`PutRecord`/`PutIndex`/`Reserve`/replay-count write, or the
   first `Delete` that removes an existing key, in an `Update`: read `storage/meta`, set
   `generation` to previous + 1 and rewrite meta with the same common-field stamping as
   `PutRecord` (revision + 1, `updated_at` `Tx.Now`, `last_change` from `Tx.Change`, its own
   `generation` the new value). Later writes in the same transaction reuse that value. A
   `Delete` of an absent key writes nothing and advances nothing. A transaction that writes
   nothing (including a removal preview) leaves meta untouched.
6. `PutRecord(key, rec)`: read the previous value at the key; `revision` = previous + 1 or 1;
   `created_at` = previous value's or `Tx.Now`; `updated_at` = `Tx.Now`; `generation` = the
   transaction's generation; `last_change` = `Tx.Change` (`{"by": "command"|"rule", "name": ...,
   "actor": <string or null>}`); `schema_version` 1. The owner supplies `id` and its own members
   (surfaces.md "Stored records" table gives each family's `id` form). Overlay the common fields
   on the owner's members so the caller cannot override them, then marshal with
   `contract.Canonical`. Refuse (error) a `PutRecord` on an `Index` family and a `PutIndex` on a
   `Record` family.
7. `PutIndex(key, target)`: `target` nil -> exactly `{"schema_version":1}`; a string ->
   `{"schema_version":1,"target":"<s>"}`; an unsigned integer (any Go unsigned type, or a
   non-negative int) -> `{"schema_version":1,"target":<n>}` as a JSON integer, never a string
   and never a float form. Any other target type is an error. Bytes are the canonical form, so
   `{"schema_version":1,"target":41}` byte-for-byte.
8. Time fields use the contract's time format (WP01's `internal/contract/time.go`).

**Files.** `tx.go`, `records.go`, `tx_test.go`, `records_test.go`.

**Validation.**

- Two writes in one `Update` advance generation by exactly 1; both records carry it.
- A `View`, and an `Update` that only reads, leave generation unchanged.
- `PutRecord` twice: `revision` 1 then 2, `created_at` kept, `updated_at` moved to the second
  `Tx.Now`.
- `PutIndex` bytes equal exactly `{"schema_version":1}`, `{"schema_version":1,"target":"c-1"}`
  and `{"schema_version":1,"target":41}`.
- An `Update` whose `fn` returns a plain error, or a `*Refusal` without `Commit`, writes nothing
  (generation unchanged on reopen); one returning a `Committing` refusal persists its writes and
  returns the refusal.
- `Store.Owner("identity")` twice panics; `Owned.In(tx)` cannot reach another owner's family.

**Edge cases.** A record whose previous stored value cannot be decoded (should not happen after
strict reopen) returns an error rather than resetting `revision` to 1.

### Subtask T020: Get/Put/Delete with keylayout keys; Scan and ScanTo

**Purpose.** Full-key access and the two ordered scans the sweeper, the restart floor and the
inbox reads need (plan, "Keys and scans"; gate item I-2).

**Steps.**

1. `Get`/`Put`/`Delete` take full typed keys and encode them with `keylayout.Encode(bucket,
   family, key)`; a wrong part count or type is an error.
2. keylayout has no prefix encoder and must not be changed. Write a small partial encoder in
   storage that uses `keylayout.Layout(bucket, family)` for the part kinds and the same rules
   (string: non-empty valid UTF-8 without NUL; uint64: 8-byte big-endian; accept the same Go
   integer types as `keylayout.Encode`), joining parts with one zero byte and appending the
   trailing zero separator after the last prefix part.
3. `Scan(prefix, fn)`: `len(prefix)` from 0 to n-1 (n = the family's part count); n or more is an
   error (use `Get`). An empty prefix iterates the whole family. Seek to the encoded prefix and
   stop at the first key that does not start with it. Decode each key with `keylayout.Decode`
   and pass the typed parts and the value to `fn`.
4. `ScanTo(upper, fn)`: iterate from the first key of the family, in key order, while the key's
   **encoded leading `len(upper)` parts** compare `<=` the encoded `upper` (inclusive bound).
   Compare the decoded leading parts re-encoded (or an exactly delimited byte slice), never a
   raw byte prefix of `len(encoded upper)`: for a string part, key part `ab` with upper `a`
   would otherwise match. `len(upper)` from 1 to n.
5. `fn` returning an error stops the scan and returns that error. Writing to the scanned family
   from inside `fn` is not supported by bbolt cursors: document that callers collect first, then
   write (the sweeper and floor do this), and return an error if a write to the same family is
   attempted mid-scan, if `api.go` documents that; otherwise document it in a comment.

**Files.** `scan.go`, `scan_test.go`.

**Validation (boundary tests per composite family, real temp stores).**

- `governance/roles` (string, string): prefix `["a"]` returns `a/x` but not `ab/x`.
- `governance/policies` (string, uint64) and `messaging/inbox` (string, uint64, string):
  prefix `["s-a"]` excludes `s-ab`; uint parts order numerically (2 before 10).
- `membership/session_by_conversation` (4 strings): prefixes of 1, 2 and 3 parts.
- `membership/deadlines` and `messaging/deadlines` (uint64, string, string): `ScanTo([t])`
  includes every entry at exactly `t`, excludes `t+1`; catch-up across several distinct
  deadlines returns them in deadline order.
- `manager/alerts` (string, string, uint64), `messaging/obligations`, `status/observations`,
  `membership/acknowledgements`: one boundary case each.
- Empty prefix over a sessions-like family with several records returns all of them (the
  restart floor over several sessions).
- Prefix with n parts, and `ScanTo` with zero parts, are errors.

### Subtask T021: Retry-key registry

**Purpose.** One registry for every keyed write and `observation.report` (FR-004; surfaces.md
"Retry keys"; vectors `msg-replay`, `msg-key-changed`, `msg-key-other-op`, `st-d`, `st-e` exercise
it end to end through `api`, WP10). Storage owns the record; `api` decides when to call it.

**Steps.**

1. Record key and `id`: `hex(sha256(contract.Canonical([]any{scope, key})))`, lowercase, 64
   characters, stored in `storage/retry_keys` under key `[<hex>]`. The raw key appears nowhere in
   the store, in errors or in logs.
2. `Tx.Reservation(scope, key)`: return the saved reservation (operation, intent digest, owner,
   state, result, committed_at, replays) or "none", per the frozen return signature.
3. `Tx.Reserve(scope, key, Reservation{...})`: write a `Record` with the common fields and
   `operation`, `intent_sha256`, `owner`, `state` `"committed"`, `result` `{"status", "code",
   "http_status", "data"}` (`data` an object or null; the schema allows nothing else),
   `committed_at` `Tx.Now`, `replays` 0. Reserving a key that already exists is an error (never
   overwrite a receipt). `owner` must be one of the schema's enum (`identity`, `governance`,
   `membership`, `messaging`, `status`); anything else is an error.
4. Replay count: the frozen replay method in `stub_wp03.go` (for example an increment on the
   reservation) rewrites the record with `replays` + 1 through `PutRecord` stamping, so it
   advances the generation once in the retry request's own transaction and writes nothing else
   (data-model: "After the replay. Generation 102, which records only the replay count"). If
   `stub_wp03.go` holds no such method, stop and report (interface amendment).
5. The scope is a JSON array of strings as surfaces.md tabulates (`["session", id]`, `["base",
   agent, conversation]`, `["operator", cred]`, `["registration", key id]`); storage hashes
   whatever `api` passes and does not interpret it.

**Files.** `retry.go`, `retry_test.go`.

**Validation.**

- The record key equals the SHA-256 hex of the RFC 8785 bytes of `[["session","s-1"],"k"]`
  computed independently in the test; a different scope with the same key is a different record.
- A store dump (iterate every bucket in the test) contains no occurrence of the raw key bytes.
- Reserve -> reopen -> Reservation returns identical fields; the stored record passes the
  `storage/retry_keys` shape (strict reopen).
- A replay increment advances generation by one and changes only that record.
- A rolled-back `Update` leaves no reservation (a refusal writes no reservation).

### Subtask T022: OnCommitting hook and the end-to-end store tests

**Purpose.** The deferred-publication hook for stall alerts (gate item I-9) and the WP's
acceptance tests over real bbolt.

**Steps.**

1. `Tx.OnCommitting(fn)`: register a function to run inside the write transaction after the
   `Update` body has returned a committing result (nil, or a committing refusal), last and once
   per registration, in registration order, before the engine commit. A hook may write (alert
   messages); its writes follow the normal generation rule. A hook registered while hooks run
   is also run (FIFO). A hook error rolls the whole transaction back and `Update` returns it.
   Hooks never run on rollback and never in `View` (registering in `View` is an error).
2. Tests (all with real temp bbolt stores):
   - create -> close -> reopen: generation 1, meta decodes, `first`'s records present;
   - reopen after a "first publish" and a "first send": write indexes with unsigned targets
     (`governance/policy_current`, target revision 1; `messaging/message_ids`, target sequence
     41, both JSON integers) and with a string target (`identity/credential_by_hash`, target a
     credential id), close, strict reopen succeeds. Use test-local shapes mirroring those
     schemas and hold them to the schemas with `shapetest.AssertMatches`, rather than importing
     the owner packages;
   - second opener `busy`: with one `Store` open, `Open` on the same root returns the `busy`
     refusal with `RetryAfter` 1 after about 1 s (bound the assertion loosely, for example
     between 0.9 s and 5 s);
   - generation unchanged by a read-only transaction and by an `Update` that only reads;
   - hook order: two hooks run in order, after the body, exactly once; a failing hook rolls back
     the body's writes; a committing refusal runs the hooks and persists.

**Files.** `hooks.go`, `hooks_test.go`, `reopen_test.go`.

**Validation.** `GOTOOLCHAIN=go1.27.4 go test ./internal/storage/...` passes on Linux; nothing
in the tests is OS-specific except the POSIX mode assertion, guarded by `runtime.GOOS`.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
# WP03's own (plan row: create -> close -> reopen; generation once per write tx;
# index records exactly as frozen; prefix boundary; second opener busy)
go test ./internal/storage/...
go test -v -run TestSizeGate ./internal/buildgate
test ! -e internal/storage/stub_wp03.go
```

## Size budget

Plan row: **720 + keylayout 182 = 900 / 1,160** (storage gate; `internal/storage` and
`keylayout` counted together, `stoppedstore` excluded). storage is one of the tight components
(78% expected) and is measured at the end of this WP. Measure with:

```sh
GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate
```

Rule (plan, "Size gate per component"): a WP whose package passes 90% of its gate stops and
reports before adding more. 90% of 1,160 is 1,044 lines including keylayout's 182, so stop and
report if your non-test storage files exceed about 862 lines. Lines counted are raw lines of
non-test `.go` files, so keep comments purposeful.

## Definition of Done

- T017: `Engine`/`EngineTx` implemented by `Bolt`; `bolt.go` is the only non-test file importing
  bbolt; lock timeout 1 s maps to `busy` (`RetryAfter` 1, `Data` nil).
- T018: `Create` writes generation 1 (meta plus `first`) in one transaction, owner-only file, all
  buckets; `Open` refuses `migration_required` (`from_version`) before shape checks and
  `record_corrupt` (`bucket`, `family`) on the first bad key or value; the three storage shapes
  pass `shapetest.AssertMatches`.
- T019: `Owner` once per owner; `Update`/`View`; commit on nil or committing refusal only;
  `PutRecord` common fields; `PutIndex` exact bytes for nil, string, unsigned targets; generation
  advanced exactly once per writing transaction, never by a read-only one.
- T020: full-key access via `keylayout.Encode`; `Scan` 0..n-1 parts and inclusive `ScanTo`,
  boundary-tested on every composite family listed above.
- T021: reservation records keyed by the SHA-256 hex of RFC 8785 `[scope, key]`, raw key never
  stored, `state` `committed`, replay count increments alone.
- T022: `OnCommitting` runs once, last, before commit; reopen, busy, typed-target and
  read-only-generation tests pass.
- `stub_wp03.go` deleted and recorded in the hand-off; `api.go` and `helpers_test.go` untouched; all acceptance commands pass;
  measured storage size reported in the hand-in.
- Per-subtask completion is recorded by the orchestrator with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

- **Frozen API mismatch.** `api.go` may name or shape something differently from this prompt.
  Mitigation: `api.go` wins on naming; on behaviour conflicts or a missing method, stop and
  report (interface amendment) rather than editing it.
- **Meta shape applied before the version check** would turn `st-older-format`/`st-newer-format`
  into `record_corrupt`. Mitigation: raw `format_version` extraction first (T018 step 2.2) and
  the vector-mirroring table test.
- **Prefix false matches** (`a` vs `ab`) and **ScanTo byte-prefix comparison** errors.
  Mitigation: trailing separator and part-delimited comparison; per-family boundary tests.
- **Generation drift** (advanced twice, or by a no-op delete or a read-only transaction) breaks
  `health.ready` vectors and the restore guard. Mitigation: one flag per transaction; tests.
- **Committing refusals lost**: if `Update` rolls back every error, N1 alerts and request-time
  expiry vanish. Mitigation: T019 step 3 and its test.
- **Windows lock behaviour** (IC-02 risk). Mitigation: the busy test asserts only the outcome and
  a loose time bound.
- **Size**: storage is tight. Mitigation: no generic abstractions beyond the seam; measure early.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it
is likely in normal use, or could lose or corrupt data, leak a secret or break security.

Check:

1. `api.go` and `helpers_test.go` unchanged (`git diff` on them is empty); `stub_wp03.go` gone;
   no file touched outside the owned files, except that sanctioned deletion and any extra file
   recorded with a rationale; keylayout and stoppedstore untouched.
2. Only `bolt.go` imports bbolt; imports stay within `contract`, `platform`, `keylayout`
   (`TestImportGraph` passes).
3. Bucket layout matches `stoppedstore` (owner bucket, nested family bucket, keylayout keys).
4. `Open` checks `format_version` before any shape decode, returns `Data` exactly
   `{"from_version": n}` / `{"bucket", "family"}` / nil for busy, and closes the engine on refusal.
5. Generation: once per writing transaction, 1 at `Create`, unchanged for read-only work; meta
   rewritten with consistent common fields.
6. `PutIndex` bytes exactly as the index schemas allow; unsigned targets as JSON integers.
7. Retry records: hex SHA-256 of canonical `[scope, key]`; raw key absent; `state` committed;
   reserve never overwrites.
8. Commit only on nil or `Refusal.Commit`; hooks run once, last, and not on rollback.
9. Scan boundary tests exist for each composite family and `ScanTo` is inclusive.
10. Size within budget; the measured table is in the hand-in.
