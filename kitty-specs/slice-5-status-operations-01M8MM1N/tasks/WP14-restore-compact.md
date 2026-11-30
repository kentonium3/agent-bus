---
work_package_id: WP14
title: 'install: controller restore (identity epoch reset) and controller compact; snapshot_read in the seam package'
dependencies:
- WP06
- WP07
requirement_refs:
- FR-009
- FR-010
- FR-011
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 58258735e1a34d2df999b5903460377a50342034
created_at: '2026-11-29T23:24:04.916988+00:00'
subtasks:
- T061
- T062
- T063
- T064
- T065
- T066
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/restore.go
- internal/install/restore_test.go
- internal/install/compact.go
- internal/install/compact_test.go
- internal/storage/migrate/snapshot_read.go
- internal/storage/migrate/snapshot_read_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/restore.go
- internal/install/restore_test.go
- internal/install/compact.go
- internal/install/compact_test.go
- internal/storage/migrate/snapshot_read.go
- internal/storage/migrate/snapshot_read_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP14: install: controller restore (identity epoch reset) and controller compact; snapshot_read in the seam package

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the two offline maintenance commands that run with the server stopped and the root lock held:
`controller restore` (activates a verified snapshot as an identity epoch reset, safely and re-runnably) and
`controller compact` (rewrites the store compactly without changing any record), plus the snapshot locator
`SnapshotFiles`/`ReadManifest` in a new file of the migrate seam package.

## Context

**Security floor (lead rulings 20:56Z, 21:21Z).** Fix-forward accepts DATA loss on restore, never a SECURITY
regression. After a restore no pre-restore bearer (base, session, operator) and no registration key works,
a revocation made after the snapshot still holds (because everything is revoked), all open work is stalled
by rule `restore` and never offered again (principle 9.5), and a fresh operator credential is minted whose
secret is written ONLY to `<root>/operator.bearer` (owner-only), never printed. The reset itself is
`api.Reset` (WP13), passed in by `cmd/agent-bus` (WP16); this WP tests against a FAKE reset.

**The merged seam (8df45d9f) you build on** (do not edit any of these files):

- `internal/storage/lock.go`: `func LockRoot(root string) (func() error, error)`; non-blocking; when held it
  returns `storage.ErrServerRunning`, which unwraps to a `*contract.Refusal` with code `busy` and
  `RetryAfter` 1. Every store opener takes it first; the server holds it while running.
- `internal/storage/migrate/snapshot.go`: `type Manifest struct { FormatVersion int; Generation, LastSequence uint64;
  SHA256, TakenAt, Hat, Origin string }` with json tags `format_version`, `generation`, `last_sequence`,
  `sha256`, `taken_at`, `hat`, `origin`. Snapshot files are named INLINE:
  `fmt.Sprintf("store-f%d-g%d-%s.db", meta.FormatVersion, meta.Generation, manifest.SHA256[:12])` and the
  manifest is `name + ".manifest.json"`. A manifest exists only for a complete snapshot (A2). There is no
  exported constant for either literal (open point OP-8).
- `storage.CurrentFormat` is 1 on main (slice 2 raises it); compare against the constant, never a number.
- `platform`: `OpenOwnerRoot(name) (*os.Root, error)` (owner-only verified root), `OpenOwnerOnly(path)`,
  `CheckOwnerOnly(path)`, `CreateOwnerOnly(path)` (exclusive create, owner-only), `WriteAtomic(path, data,
  perm)` (temp + fsync + durable replace), `OpenPublicationDir(path)` and `(*PublicationDir).Publish`,
  `OpenOwnerFile`, `Sync`, `Verify`.

**From your dependencies:**

- WP07 `internal/storage/{snapshotfile,digest,store}.go`:
  ```go
  func OpenPinned(path string, families []Family, opts Options) (*Store, string, error)
      // strict open of the named FILE, returning the sha256 hex of the same bytes it opened; it does NOT
      // take the root lock: the caller already holds storage.LockRoot (OP-7)
  func (s *Store) CompactTo(path string) error        // bbolt.Compact into a new owner-only file
  func (tx *Tx) ContentDigest() (string, error)       // digest of every record and index, not page layout
  ```
- WP06 owns `internal/buildgate/gates_test.go` and adds the edge `internal/install -> internal/storage/migrate`
  that this WP needs (to call `migrate.Families()`-free code: `ReadManifest`, `SnapshotFiles`, `Manifest`).

**Layering.** install may import `internal/storage`, `internal/storage/migrate` (after WP06),
`internal/identity`, `internal/cli`, `internal/platform`, `internal/contract`; it may NOT import
`internal/api`. So install declares its own reset parameter type, as ALIASES of unnamed structs written
field for field exactly as WP13's `api.ResetInput`/`api.ResetResult`, so `api.Reset` is assignable to it and
`cmd/agent-bus` (which may not import `internal/storage`) passes `api.Reset` with no adapter:

```go
type ResetInput = struct {
    Origin, Hat string
    Clock       platform.Clock
}
type ResetResult = struct {
    Credentials, RegistrationKeys, Sessions, StalledWork, Alerts int
    OperatorID, OperatorSecret                                    string
}
func ControllerRestore(families []storage.Family, reset func(*storage.Store, ResetInput) (ResetResult, error)) cli.Handler
func ControllerCompact(families []storage.Family) cli.Handler
```

`cli.Handler` is `func(ctx context.Context, opts map[string]string, stdin io.Reader) (contract.Result, error)`
(see `internal/install/controller.go`'s `ControllerConfigure` for the house style, `unsafeLocation(role)`,
`readOwnerFile`, `decodeMachine`, and the `endpoint` type whose `Hat` and `Origin` are the root's identity).

**CLI shapes** (rows added by WP16): `controller restore --root P --snapshot NAME [--confirm DIGEST] [--json]`
and `controller compact --root P [--json]`. Result data must validate against WP03's
`docs/design/slice-5-contracts/schemas/cli/controller.{restore,compact}.response.schema.json`; read those
schemas and `vectors/{restore,compact}.json` before coding and follow them where this prompt is silent.

**Refusal table** (plan.md "The refusal and result types"; existing codes only):

| Case | Code | Data |
|---|---|---|
| Server running (restore, compact) | `busy` | `retry_after_seconds` (from `ErrServerRunning`) |
| Snapshot name not a plain basename, or absent | `not_found` | none (the name is never echoed) |
| Snapshot or snapshots directory not owner-only | `unsafe_location` | `role` `snapshot` |
| Manifest missing or invalid | `record_corrupt` | `role` `snapshot_manifest` |
| Hash, format, generation, last sequence, hat or origin of the decoded store differs from the manifest | `record_corrupt` | `role` `snapshot`, `member` |
| Manifest hat or origin differs from the root's endpoint | `state_conflict` | `member` `hat` or `origin` |
| Snapshot format differs from the binary's | `migration_required` | `from_version` |
| Restore without `--confirm <digest>` (or a wrong digest) | `confirmation_required` | `expected_digest` |
| Compaction output's content digest differs | `internal_error` (nothing replaced) | none |

Every refusal leaves `<root>/store.db` byte-for-byte unchanged.

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- `internal/storage/migrate/snapshot_read.go` is a NEW file in the seam package (lead ruling 21:37Z). Never
  edit `snapshot.go`, `migrate.go`, `step.go`, `families.go` or any other seam file. If you find a seam
  constant or helper must be EXPORTED, STOP and report (worker A owns the seam; the lead asks for a
  one-line follow-up).
- The new operator secret is never printed, logged, returned in `Data`, or written anywhere but
  `operator.bearer.next` and then `operator.bearer`. The result names only the file.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane from
`lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane instead,
spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP14 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T061: `SnapshotFiles` and `ReadManifest` (new seam-package file)

**Purpose**: locate a snapshot and its manifest without duplicating the format elsewhere.

**Steps**:
1. Create `internal/storage/migrate/snapshot_read.go`:
   ```go
   // SnapshotFiles returns the basenames Snapshot publishes for m.
   func SnapshotFiles(m Manifest) (db, manifest string)
   // ReadManifest opens dir as an owner-only root and strictly decodes the manifest of the
   // snapshot whose database basename is name. A database without its manifest is refused.
   func ReadManifest(dir, name string) (Manifest, error)
   ```
2. `SnapshotFiles` repeats the seam's literals exactly: `fmt.Sprintf("store-f%d-g%d-%s.db",
   m.FormatVersion, m.Generation, m.SHA256[:12])` and `db + ".manifest.json"`. Guard `len(m.SHA256) < 12`
   (return empty names). Add a comment pointing at OP-8 (the literals live inline in `snapshot.go`).
3. `ReadManifest`: refuse a `name` that is not a plain basename (`filepath.Base(name) != name`, `.`/`..`,
   path separators, empty) with a sentinel the caller maps to `not_found`; open `dir` with
   `platform.OpenOwnerRoot` (a directory that is not owner-only maps to `unsafe_location`); require the
   database file and `name + ".manifest.json"` both to exist and be owner-only regular files (no symlink);
   decode the manifest with `json.Decoder.DisallowUnknownFields` into `Manifest`, refusing trailing data,
   an empty `taken_at`, a `sha256` that is not 64 lowercase hex, and a manifest whose `SnapshotFiles(m)`
   database name differs from `name`. Export typed errors (or sentinel vars) so install can map each case:
   `ErrSnapshotName`, `ErrSnapshotMissing`, `ErrManifestInvalid`, `ErrSnapshotUnsafe` (names are yours; keep
   them in this file).
4. Do not open the store; do not create directories (never call `OpenPublicationDir` here: it creates the
   directory).

**Files**: `snapshot_read.go` (~40 non-test lines; it counts under storage, which has room).

**Validation** (`snapshot_read_test.go`): the OP-8 drift test: create a store, take a real
`Snapshot(root, dest)`, and assert `SnapshotFiles(manifest)` names exactly the two files `Snapshot`
published (list the directory); `ReadManifest(dest, db)` round-trips the manifest; a missing manifest, a
manifest with an unknown member, a renamed database, a symlinked manifest and a `0644` manifest are each
refused with their error.

### Subtask T062: Restore validation, before anything changes

**Purpose**: refuse every unsafe or mismatched snapshot with `store.db` untouched.

**Steps**:
1. `restore.go`: `ControllerRestore(families, reset)` returns a handler. Validate `--root` (as
   `ControllerConfigure` does: absolute, `physicalRoot`) and require `--snapshot`.
2. Take `storage.LockRoot(root)` FIRST and hold it until the handler returns (`defer unlock()`); a held lock
   maps to the `busy` refusal (return `storage.ErrServerRunning`'s refusal; its `RetryAfter` gives
   `retry_after_seconds`).
3. Read the root's endpoint (`endpoint.json`, via the same `readOwnerFile` + `decodeMachine` path as
   `reconfigure`) for `Hat` and `Origin`.
4. `migrate.ReadManifest(filepath.Join(root, "snapshots"), name)`; map its errors per the table
   (`not_found` with NO data and without echoing the name; `unsafe_location` `role` `snapshot`;
   `record_corrupt` `role` `snapshot_manifest`).
5. Cross-check the manifest against the root: `manifest.Hat != ep.Hat` or `manifest.Origin != ep.Origin` is
   `state_conflict` with `member` `hat` or `origin`; `manifest.FormatVersion != storage.CurrentFormat` is
   `migration_required` with `from_version` (restoring an older format is slice 5b).
   **Binding check order** (plan.md "Restore check order"): (a) name → `not_found`; (b) owner-only →
   `unsafe_location`; (c) `ReadManifest` → `record_corrupt` `snapshot_manifest`; (d) manifest hat/origin vs
   root → `state_conflict`; (e) manifest format vs binary → `migration_required`; (f) pin and hash the
   candidate vs `manifest.sha256` → `record_corrupt` `snapshot` `sha256`; (g) strict open of the candidate
   and decoded format, generation, last sequence, hat, origin vs the manifest → `record_corrupt` `snapshot`
   `member`; (h) `--confirm`. So an edited manifest `format_version` answers `migration_required` (e), an
   edited manifest hat/origin answers `state_conflict` (d), and only generation/last_sequence edits (and a
   consistent foreign snapshot, unit tests only) reach (g).
6. Compute the confirmation digest under the held lock: `live` = sha256 hex of `<root>/store.db`'s bytes;
   `expected_digest` = lowercase hex SHA-256 of the UTF-8 JSON array `["<manifest.sha256>","<live>"]`
   (if WP03's restore schema or vectors define the digest differently, follow WP03 and note it). Without
   `--confirm`, or with a different value, refuse `confirmation_required` with `data.expected_digest`.

**Files**: `restore.go` (validation part ~70 lines).

**Validation**: in T065.

### Subtask T063: Restore publication, crash-safe and re-runnable

**Purpose**: activate the candidate with either the old or the new `store.db` present at every instant.

**Steps** (all under the held lock; plan "Restore publication"):
1. **Backup.** Copy `store.db` to a unique owner-only `store.db.replaced-<generation>-<utc time>` (generation
   from the live store's meta read through a read-only `OpenPinned` of `store.db`, closed before the copy;
   time as `contract.FormatTime` with `:` replaced if needed for Windows file names) with exclusive create
   (`platform.CreateOwnerOnly`); fsync the file and the root directory. Never rename the live file away.
2. **Candidate.** Remove any stale `store.db.candidate` (owner-only check first). Copy
   `snapshots/<name>` to an owner-only `store.db.candidate`, hashing the bytes as they are copied; the hash
   must equal `manifest.sha256`, else `record_corrupt` `role` `snapshot` `member` `sha256`.
3. **Pin.** `storage.OpenPinned(candidate, families, opts)`: its returned sha256 must equal the copy's hash
   (the same bytes were opened); then in a read transaction compare `Meta().FormatVersion`, `Generation`,
   `Hat`, `BusOrigin` and the last message sequence with the manifest; each mismatch is `record_corrupt`
   `role` `snapshot` with `member` = the manifest member name (`format_version`, `generation`,
   `last_sequence`, `hat`, `origin`). On any refusal remove the candidate; `store.db` is unchanged.
4. **Reset.** `reset(candidateStore, ResetInput{Origin: ep.Origin, Hat: ep.Hat, Clock: platform.SystemClock{}})`;
   close the store. A reset error removes the candidate and is returned.
5. **Reopen.** Strictly reopen the candidate (`OpenPinned` again, then close) to prove it decodes.
6. **Operator secret.** Write `OperatorSecret` to `operator.bearer.next` with `platform.WriteAtomic(path,
   []byte(secret+"\n"), 0600)` (match the format `controller configure` writes for `operator.bearer`; read
   `configureRoot` and use the same encoding).
7. **Replace.** Atomically replace `store.db` with `store.db.candidate`, fsync the directory; then atomically
   replace `operator.bearer` with `operator.bearer.next`. At the base the only exported durable-replace
   primitive is `platform.WriteAtomic(path, data, perm)` (sibling temp, fsync, then the platform's
   `replaceFile`, which carries the Windows replace-while-read fix); `controller configure` already writes
   `operator.bearer` with it as `bearer + "\n"`. Use it: `WriteAtomic(<root>/store.db, <verified candidate
   bytes>, 0600)` re-hashing the bytes you pass against the pinned hash, then `WriteAtomic(<root>/operator.bearer,
   <.next bytes>, 0600)`, then remove the `.candidate` and `.next` files. Do not hand-roll a rename on
   Windows; if `WriteAtomic` cannot serve (for example a size limit you measure), STOP and report (do not
   edit platform).
8. **Re-run.** A crash at any step leaves `store.db` either the old or the new store. Re-running the same
   restore completes it: it needs no bearer, removes stale `.candidate`/`.next` files, and (because the live
   hash changed after step 7) answers `confirmation_required` with a NEW digest that the operator confirms.
   A crash between the two replaces leaves a working new store whose operator file is stale; the re-run
   mints a fresh operator and publishes it.
9. Result `ok` with the data WP03's schema defines: the counts from `ResetResult`, the backup basename, the
   snapshot basename, `operator_bearer_file` = the constant `operator.bearer` (WP03), and NEVER the
   secret.

**Files**: `restore.go` (publication ~110 lines).

**Validation**: in T065 and T066.

### Subtask T064: `controller compact`

**Purpose**: the store file never shrinks on its own; compaction rewrites it with no record changed.

**Steps**:
1. `compact.go`: `ControllerCompact(families)`; root validation as restore; `storage.LockRoot(root)` held
   throughout (`busy` when held).
2. `OpenPinned(store.db)`; read its `ContentDigest()` and generation; `CompactTo(store.db.next)` (remove a
   stale `.next` first); close the source.
3. Strictly reopen `store.db.next` with `OpenPinned`; its `ContentDigest()` must equal the live digest and
   its generation must be unchanged; otherwise remove `.next` and return `internal_error` (nothing replaced).
4. Back up `store.db` as in T063 step 1; atomically replace `store.db` with `store.db.next`; fsync the dir.
5. Result `ok` with the data WP03's `controller.compact.response` defines: `{root, bytes_before,
   bytes_after, digest, generation, backup}`. Writes no record.

**Files**: `compact.go` (~60).

**Validation** (`compact_test.go`): a store with freed pages (write then delete many messages through
`stoppedstore` in the test, or through the component APIs) compacts to a strictly smaller file with an
equal content digest and generation; `busy` while `LockRoot` is held by another opener; a forced digest
mismatch (test hook) leaves `store.db` byte-for-byte unchanged and returns `internal_error`.

### Subtask T065: Refusal and mismatch tests

**Purpose**: prove each refusal leaves the store untouched.

**Steps** (`restore_test.go`; build fixtures with `controller configure` on a temp root, add data, take a
real `migrate.Snapshot`, then stop):
1. Hash `store.db` before each case; after each refusal the hash, size and mode are unchanged and no
   `.candidate`/`.next` file remains.
2. One test per row of the refusal table: lock held (`busy`, `retry_after_seconds` 1); `../x`, `a/b`, empty
   and an unknown name (`not_found`, data null, name not in the output); snapshots dir `0755` and snapshot
   file `0644` (`unsafe_location` `snapshot`); missing manifest and a manifest with an unknown member
   (`record_corrupt` `snapshot_manifest`); one flipped byte in the database (`record_corrupt` `snapshot`
   `sha256`); a manifest edited to each of another `generation` and `last_sequence` (and the file renamed
   to match) giving the member-specific `record_corrupt` (g); a manifest edited to another
   `format_version` giving `migration_required` (e); a store copied from ANOTHER root whose manifest is
   consistent with it but whose hat/origin was then edited to this root's (decoded `hat`/`origin` member,
   g); a snapshot of ANOTHER root with a different
   hat, and with a different origin (`state_conflict` `hat`/`origin`); a manifest at `CurrentFormat+1`
   (`migration_required`); no `--confirm` and a wrong `--confirm` (`confirmation_required`,
   `expected_digest` equal to the formula).
3. Use a fake reset that records whether it was called; it must not be called for any refusal.

**Validation**: `go test ./internal/install/...`.

### Subtask T066: Publication, interrupt, race and secrecy tests

**Purpose**: prove crash safety, the lock, and that the secret never leaves its file.

**Steps**:
1. Happy path with a fake reset that writes a marker record in the candidate (through the store it is given)
   and returns a known secret: after restore `store.db` is the candidate (marker present), a backup exists
   with the old bytes, `operator.bearer` holds the secret owner-only, and the handler's result, its JSON
   rendering and anything written to stdout/stderr do NOT contain the secret.
2. Interrupt at each publication step (inject a failure hook after steps 1 to 7 through an unexported
   package variable in `restore.go`): after each, `store.db` is either the old bytes or the full new store,
   and re-running the same restore (with the digest the re-run asks for) completes it; no stale temporary
   file survives the completed run.
3. Race: a goroutine holding `storage.LockRoot` (as a starting server would) makes restore and compact
   answer `busy` at once; and a restore holding the lock makes a concurrent `storage.Open` of the root fail
   with `ErrServerRunning`.
4. Backups are unique: two restores in the same second create two distinct backup files (exclusive create
   with a disambiguating suffix if needed), never overwriting one.
5. Windows: the tests run on all three CI OSes; skip only POSIX mode assertions on Windows, as the existing
   install tests do.

**Validation**: `go test ./internal/install/... ./internal/storage/migrate/...` on Linux; CI covers macOS and
Windows.

## Acceptance

Each command runs with only this WP's dependencies (WP06, WP07 and their predecessors) merged; `api.Reset` is
not needed (fake reset), and the install-to-migrate import edge is WP06's:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test ./internal/install/... ./internal/storage/migrate/...
GOTOOLCHAIN=go1.27.4 go test -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

No acceptance step needs a WP outside `dependencies`. install stays far under 5,200; storage (with
`snapshot_read.go`, about 40 lines) stays under 2,600.

## Definition of Done

- `SnapshotFiles`/`ReadManifest` exist in the new file, pinned by the drift test; no seam file edited.
- Restore takes and holds `LockRoot`, refuses every table row with `store.db` unchanged, publishes in the
  seven steps, is re-runnable after a crash at any step, and never prints the secret.
- Compact keeps records and generation, shrinks a file with freed pages, refuses on a digest mismatch.
- The reset parameter types are the exact aliases shared with WP13.
- Gates green. Each subtask is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Windows replace semantics**: a rename over an open file differs on Windows; use the platform's replace
  path and the existing Windows sharing fix; STOP if no exported primitive fits.
- **Lock vs bbolt's own flock**: `OpenPinned` does not take the root lock; bbolt's file lock remains the
  second line. Never open `store.db` through `storage.Open` while holding `LockRoot` (it would refuse).
- **Seam literal drift (OP-8)**: the drift test is the guard; report if the seam ever exports the format.
- **Confirmation digest definition**: WP03's contract is authoritative; keep the formula in one function.
- **Secret leakage via errors**: never wrap the secret or the bearer file content into an error.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling). This WP ALSO gets one Codex gpt-6.2-astra review (lead
ruling 21:21Z), after the Sonnet review.

- The lock is taken first and held to the end in both commands; `busy` is immediate.
- No path in the refusal table can alter `store.db`; the candidate is hashed, pinned and cross-checked on
  the SAME bytes it activates.
- The publication order keeps a valid `store.db` at every instant; the re-run path works after each step.
- The secret appears only in `operator.bearer.next` and `operator.bearer`, never in output, logs or errors.
- `snapshot_read.go` is the only file touched in the seam package; the literals match `snapshot.go`.
- The reset types are aliases identical to WP13's.
