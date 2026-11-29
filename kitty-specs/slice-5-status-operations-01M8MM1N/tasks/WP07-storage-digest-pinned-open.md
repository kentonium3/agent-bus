---
work_package_id: WP07
title: 'storage: strict-reopen time, content digest, pinned open under a held lock, compaction copy'
dependencies:
- WP04
- WP06
requirement_refs:
- FR-009
- FR-011
- FR-016
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: e8a369f88912ed609042cf015cefc8021147149c
created_at: '2026-11-29T23:17:15.353770+00:00'
subtasks:
- T029
- T030
- T031
- T032
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/storage/
create_intent:
- internal/storage/reopentime_test.go
- internal/storage/digest.go
- internal/storage/digest_test.go
- internal/storage/snapshotfile.go
- internal/storage/snapshotfile_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/storage/store.go
- internal/storage/reopentime_test.go
- internal/storage/digest.go
- internal/storage/digest_test.go
- internal/storage/snapshotfile.go
- internal/storage/snapshotfile_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP07: storage: strict-reopen time, content digest, pinned open under a held lock, compaction copy

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Add the storage primitives that restore, compaction and the OI-56 measurement need: the measured duration
of the last strict `Open`, a content digest of every registered record and index, a strict open of a named
file that does NOT take the root lock (the caller already holds it) and returns the SHA-256 of exactly the
bytes it opened, and a compacting copy to a new file.

## Context

- Consumers (frozen for them): WP12 reports `ReopenTime()` in the status store section; WP18 measures OI-56
  with it (50 sessions, 5,000 messages, 500 obligations, 100 observations; the complete `storage.Open` on the
  stopped store under 1 s on Linux CI); WP14 (`controller restore`, `controller compact`) uses `OpenPinned`,
  `ContentDigest` and `CompactTo` while holding `storage.LockRoot(root)`.
- **OP-7, closed at mission create:** the merged seam (kentonium3/agent-bus#23) has no way to open a store
  file while the root lock is already held: `storage.Open`, `storage.Create`, `storage.OpenBolt` and
  `storage.WithMigrationStore` each take `lockRoot` themselves, and `LockRoot` is non-blocking, so a second
  acquisition by the same process answers `ErrServerRunning` (`busy`). `OpenPinned` is that missing form.
  bbolt's own file lock (taken by `bbolt.Open`) stays as the second line of defence.
- Real code (read it first): `store.go` (`Open`: `newStore`, `lockRoot(root, opts.ReadOnly)`,
  `openLockedBolt`, `s.validate(ordered, CurrentFormat)`); `bolt.go` (`openBolt(path, timeout, openFile,
  readOnly)` wraps `bbolt.Open` and maps `bbolt.ErrTimeout` to `ErrServerRunning`; `Bolt{db, unlock}`;
  `Bolt.Close` calls `unlock` only when non-nil); `families.go` (`newStore`, `ownerNames`); `format.go`
  (`CurrentFormat`, `FormatRequired`); `migration.go` (`Store.WithSnapshot`, which uses `tx.WriteTo`).
- **Correction to the plan:** `Store` is declared in `internal/storage/api.go`. WP06 (your dependency) adds
  the field `reopenTime time.Duration` to `Store` so this WP needs no edit of `api.go`. If WP06 merged
  without that field, STOP and report.
- Content digest definition (equal across a compaction, R1-5): SHA-256 over, for every registered family in
  `Name` order, the family name, then every key/value pair in key order, each item length-prefixed
  (8-byte big-endian length then bytes). `storage/meta` is a registered family, so the generation is part of
  the digest; a compaction keeps it, a write changes it. Unregistered buckets are not part of the digest.
- Size: storage is at 2,022 of 2,600 before slice 5; WP06 adds ~150. Budget for this WP: about 90 non-test
  lines (store.go ~6, digest.go ~30, snapshotfile.go ~55).

Frozen interfaces (plan.md "storage (WP06, WP07)"):

```go
func (s *Store) ReopenTime() time.Duration                          // store.go
func (tx *Tx) ContentDigest() (string, error)                       // digest.go, hex sha256
func OpenPinned(path string, families []Family, opts Options) (*Store, string, error) // snapshotfile.go
func (s *Store) CompactTo(path string) error                        // snapshotfile.go
```

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- Never edit a seam file (`lock.go`, `migration.go`, `format.go`, `bolt.go`, `internal/storage/migrate/*`).
  `store.go` changes are limited to timing `Open`; its behaviour, lock order and error results are unchanged.
- `OpenPinned` must never be reachable without the root lock in product code: its doc comment says the
  caller holds `storage.LockRoot` on the file's root; only `internal/install` (WP14) calls it.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP07 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T029: ReopenTime in store.go

**Purpose**: OI-56 (FR-016, NFR-005): a measured strict-reopen time.

**Steps**:
1. In `Open`, take `start := time.Now()` before `newStore` and, after `s.validate` succeeds, set
   `s.reopenTime = time.Since(start)` (monotonic clock). That times the complete open: family registration,
   lock, bbolt open and the strict decode of every record (`validateFamilies`).
2. `func (s *Store) ReopenTime() time.Duration { return s.reopenTime }`. A store from `Create` reports 0.
3. Nothing else in `Open` changes (same error paths, same lock order).

**Files**: `internal/storage/store.go` (~6 lines), `internal/storage/reopentime_test.go` (new).

**Validation** (`reopentime_test.go`): `Create`, close, `Open` → `ReopenTime() > 0`; a failed `Open`
(format mismatch) returns its refusal unchanged; `Create`'s store reports 0. The OI-56 population test
itself is WP18's (`internal/e2e/reopen_test.go`); do not add it here.

### Subtask T030: ContentDigest

**Purpose**: compaction's equality check (FR-011) and restore's cross-checks.

**Steps**:
1. `digest.go`: `func (tx *Tx) ContentDigest() (string, error)`: iterate `tx.store.Registered()` (WP06) or
   the families map sorted by name; for each family split owner/family and `tx.engine.Scan(owner, family,
   nil, ...)`, feeding the length-prefixed name, keys and values into one `sha256` hash; return lowercase hex.
2. Works in a read transaction; writes nothing.
3. Document the definition in a comment exactly as in Context.

**Files**: `internal/storage/digest.go` (new, ~30 lines), `internal/storage/digest_test.go` (new).

**Validation**: two stores created with identical contents and the same fixed clock and meta give equal
digests; one extra record changes it; deleting it again still differs (generation moved); a read tx digest
leaves the generation unchanged.

### Subtask T031: OpenPinned and CompactTo

**Purpose**: restore pins one candidate file and opens exactly those bytes (R1-3); compaction rewrites
without freed pages (R4).

**Steps**:
1. `OpenPinned(path, families, opts)`:
   - `newStore(families)`; open with `openBolt(path, openTimeout, opener, opts.ReadOnly)` and NO lock
     (`Bolt.unlock` stays nil, so `Close` releases nothing it did not take).
   - The `opener` wraps `opts.OpenFile` (default `os.OpenFile`): it opens the file, hashes its whole
     content with `ReadAt` from offset 0 into `sha256` (without moving the descriptor's offset), records the
     hex digest, and returns that same `*os.File` to bbolt. So the hash is of the same open file bbolt maps,
     not of a second open of the path.
   - Set `s.clock = opts.Clock`; strictly validate with `s.validate(ordered, CurrentFormat)` (format refusal
     `FormatRequired`, `record_corrupt` refusal on any bad record); on failure close and return the error.
   - Time it into `s.reopenTime` as in T029.
   - Return the store and the hex digest.
2. `CompactTo(path)`:
   - `dst` must not exist: create it with `platform.CreateOwnerOnly(path)` (exclusive, owner-only), close
     it, then `bbolt.Open(path, 0600, nil)`; on any error remove the partial file.
   - `bbolt.Compact(dst, s.engine.(*Bolt).db, 0)`; then `dst.Sync()` and `dst.Close()`. Return any error
     (removing `path` on failure). The live store is not written.
   - If the engine is not a `*Bolt`, return an error.
3. Doc comments: `OpenPinned` "opens path without the root lock; the caller must hold storage.LockRoot for
   the root that contains path"; `CompactTo` "copies every bucket into a new owner-only file; the caller
   checks the copy's ContentDigest before publishing it".

**Files**: `internal/storage/snapshotfile.go` (new, ~55 lines), `internal/storage/snapshotfile_test.go` (new).

**Validation**: T032.

### Subtask T032: Tests for pinning and compaction

**Purpose**: prove the acceptance stated in the plan: "pinned hash equals opened bytes; compact of a file
with freed pages strictly smaller, digest equal".

**Steps** (`snapshotfile_test.go`, using the existing test helpers in `helpers_test.go`):
1. **Pinned hash**: create a store at `root`, close it, copy `store.db` to `root/store.db.candidate`;
   `unlock, _ := storage.LockRoot(root)` (held for the test); `OpenPinned(candidate, families, Options{})`
   succeeds while the lock is held; the returned hash equals `sha256` of the file read independently; the
   store's `ContentDigest` equals the original's.
2. **Lock behaviour unchanged**: with the lock held, `storage.Open(root, …)` still answers
   `ErrServerRunning`; `OpenPinned` does not release or take the lock (after closing the pinned store, a
   second `LockRoot` still fails until `unlock()`).
3. **Strictness**: a candidate whose `storage/meta` format is not `CurrentFormat` returns `FormatRequired`;
   a candidate with one record corrupted (write raw invalid JSON into a family via the engine in a test)
   returns the `record_corrupt` refusal; neither leaves an open handle (the file can be removed afterwards
   on Windows).
4. **Compaction**: write ~2,000 records of ~1 KB into a test family in batches, delete them all, write a
   handful of survivors; close and reopen; `CompactTo(root/store.db.next)`; the new file is strictly smaller
   than `store.db`; `OpenPinned` on it gives an equal `ContentDigest` and an equal `Meta().Generation`;
   `CompactTo` onto an existing path fails and leaves that file untouched.
5. **Owner-only**: on POSIX the compacted file's mode is 0600 (skip the mode check on Windows; the
   platform owner-only rule applies there).

**Files**: `internal/storage/snapshotfile_test.go` (~150 lines), `internal/storage/digest_test.go` (~60 lines).

**Validation**: `GOTOOLCHAIN=go1.27.4 go test -count=1 ./internal/storage/ -run 'Pinned|Compact|Digest|Reopen'`.

## Acceptance

Each command needs only this WP's declared dependencies (WP04 and WP06) plus `main`:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test -count=1 ./internal/storage/...
GOTOOLCHAIN=go1.27.4 go test -count=1 -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

No acceptance step needs a WP that is not in `dependencies`. storage must stay ≤ 2,600 (expected ~2,262
after WP06 and this WP).

## Definition of Done

- `ReopenTime`, `ContentDigest`, `OpenPinned`, `CompactTo` exist with the frozen signatures.
- `OpenPinned` takes no lock, hashes the same descriptor bbolt opens, and opens strictly.
- Compaction of a file with freed pages is strictly smaller with an equal digest and generation.
- `Open`'s behaviour is unchanged apart from recording its duration; no seam file changed.
- Each of T029 to T032 recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Windows file sharing**: an open descriptor blocks rename/remove. Mitigation: every error path closes the
  bbolt handle; test 3 removes the file afterwards.
- **bbolt OpenFile hook flags**: `openBolt` strips `O_CREATE`; the hashing opener must pass flags through
  and must not change the file offset (use `ReadAt`).
- **Digest scope**: hashing unregistered buckets would make digests depend on leftovers. Mitigation:
  registered families only, documented.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Verify the hash is computed from the descriptor handed to bbolt, not from a separate read of the path.
- Verify `OpenPinned` never calls `lockRoot`/`LockRoot` and its `Close` releases nothing.
- Verify `Open`'s diff is timing only.
- Verify the compaction test really creates freed pages (size before > size after) and checks the digest.
