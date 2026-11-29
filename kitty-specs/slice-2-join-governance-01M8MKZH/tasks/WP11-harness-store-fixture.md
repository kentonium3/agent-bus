---
work_package_id: WP11
title: 'Harness: load the pinned slice-1 store fixture (N2-5)'
dependencies: []
requirement_refs:
- FR-021
- C-003
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: e4ec8457ba2adbabffbeb17e6717883d2f2090fc
created_at: '2026-11-29T22:06:14.594998+00:00'
subtasks:
- T053
- T054
- T055
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/storefixture.go
- internal/contracttest/run/storefixture_test.go
execution_mode: code_change
owned_files:
- internal/contracttest/run/registry.go
- internal/contracttest/run/run.go
- internal/contracttest/run/storefixture.go
- internal/contracttest/run/storefixture_test.go
- internal/contracttest/run/testdata/storefixture/**
- docs/design/slice-1-contracts/schemas/vector.schema.json
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP11 - Harness: load the pinned slice-1 store fixture (N2-5)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Add one managed-only harness action, `load_store_fixture`, that copies a named, binary
slice-1 store database from the contract package's `vectors/fixtures/` directory into a
stopped vector root as `store.db`, and only if the file's SHA-256 equals the vector's stated
value. Register it, add its name to the vector schema's harness action enum, and test it.

## Context

**Why.** Slice 2's migrate vectors (plan.md item 13, FR-021) drive `controller migrate`
black-box. The R1-3 fixture is a real `store.db` written by the pinned slice-1 binary. The
managed runner cannot load a binary db today: `write_file` takes text `content`, and
`store_write` writes records, not a file image (D18, N2-5). Without this action the
migrate vectors cannot start from a genuine format-1 store.

**What depends on it.** WP01 (the whole contract package) depends on WP11: `validate` must
accept vectors that use the action, so the enum entry must exist first. WP01 owns the
README harness-table row and the vectors and the fixture file itself; WP10 runs them in the
managed run. Wave 1: WP11 has no dependency and runs beside WP07.

**Decisions that bind this WP (plan.md).**

- **D18** (`load_store_fixture`, new from the round-2 fold): the harness action enum in
  `docs/design/slice-1-contracts/schemas/vector.schema.json` gains it (this WP); the README
  harness table gains its row (WP01, not this WP).
- **C-003** (its own WP, before WP01) and the plan's "Harness" alignment item 16: copy a
  named fixture database from the contract package into the stopped root's `store.db`,
  refusing unless its SHA-256 equals the vector's stated value.
- **P2** (contracts first): this WP and then WP01 land the harness action before any
  implementation WP of those surfaces.

**Folded review criterion for this WP (N2-5, harness criterion).** A `load_store_fixture`
harness action copies a named fixture database into the stopped root's `store.db`, refusing
(vector fails, nothing copied) unless the file's SHA-256 equals the vector's stated value;
reads stay confined to the contract package's fixture directory; its own tests cover the
match, a mismatch and a path outside the directory; `go test ./...` passes alone.

**Test dependency.** "What each WP's tests need": WP11 needs the base only (`main`
8df45d9f). Its tests ship their own tiny db under `testdata/` and must not depend on any
WP01 file (the real slice-1 fixture does not exist yet).

**Action contract (from the dispatch).**

- args: `fixture` (name relative to the contract package's `vectors/fixtures/` directory),
  `sha256` (expected lowercase hex digest).
- target: the vector's root, i.e. the `root` variable the store actions already use.
- refuses unless (a) the server is stopped, (b) the source path is confined to the fixtures
  directory, (c) the SHA-256 of the file's bytes matches.
- copies to `<root>/store.db` with owner-only mode (0600); on mismatch nothing is copied and
  the vector fails.

**Existing code to mirror (base 8df45d9f; confirm line anchors at WP start).**

- `internal/contracttest/run/registry.go`: `builtinRegistry()` holds the registration table
  (about lines 74-107). Rows look like
  `{"server_stop", withHarnessArgs(handleServerStop), managedOnly}`. `managedOnly` returns
  `"managed-only"` in `External` mode. `register()` is the extension hook used by
  `store.go`'s `init()`; this WP puts its row in the table, as the task states.
- `internal/contracttest/run/harness.go`: `harnessArgs` (a struct of the common argument
  names; it has no `Fixture` or `SHA256` field), `withHarnessArgs`, and `handleServerStop`
  (about lines 75-91).
- `internal/contracttest/run/files.go`: `(*executor).workspacePath` (confinement idiom:
  `filepath.IsLocal`, absolute paths made relative to `x.tmp`), `workspaceWrite`
  (`x.workspace` is an `*os.Root`, mode and `Chmod` on the opened file).
- `internal/contracttest/run/store.go`: `withStore` shows the stopped-server check (locks
  `x.serverMu`, reads `x.server`, treats `<-x.server.done` as stopped, else
  `errors.New("server is running")`), and `storeRoot` shows the root confinement check
  (`EvalSymlinks` of `x.tmp` and of `x.vars.storedString("root")`, then `filepath.IsLocal`
  of the relative path). `storeRoot` itself cannot be reused: it requires an existing,
  non-empty `store.db` (`errNoStore`), the opposite of this action.
- `internal/contracttest/run/preflight.go` resolves the registration's `supported` function
  per step in `preflightWith`; `managedOnly` therefore marks a vector using the action as
  pending in external mode with no further work.

**Package root (resolved at planning).** The executor does not know the contract package's
directory: `runVector` receives `pkg *model.Package` (`pkg.Root`, set by `load.Load`), but the
`executor` struct literal in `runVector` (`run.go`, about lines 118-121) carries no package
path. `run.go` is therefore an owned file of this WP: add a `pkgRoot string` field to
`executor`, set from `pkg.Root` in `runVector`, and change nothing else in `run.go`. Do not
reach the package root by any other route (no process cwd guessing, no environment variable,
no vector-supplied absolute path).

## Owned files

- `internal/contracttest/run/registry.go`
- `internal/contracttest/run/run.go` (the `pkgRoot` field only)
- `internal/contracttest/run/storefixture.go` (new)
- `internal/contracttest/run/storefixture_test.go` (new)
- `internal/contracttest/run/testdata/storefixture/**` (new)
- `docs/design/slice-1-contracts/schemas/vector.schema.json`

Sanctioned out-of-map edits: none. Out of bounds (STOP and ask if needed): `registry_test.go` (WP01's),
`harness.go`, `README.md` harness table (WP01's row), `vectors/**` and any real fixture
database (WP01), `docs/design/contract-standard.md`, `target-design.md`.

## Branch Strategy

Planning base `feat/slice-2-join-governance`; final merge target
`feat/slice-2-join-governance`. Execution worktrees are allocated per computed lane from
`lanes.json`; never move the mission branch by hand; never rebase a lane (on "rebase before
review", merge the mission branch into the lane, spec-kitty#7927).

Run the implement command with:

`spec-kitty agent action implement WP11 --agent codex --mission slice-2-join-governance-01M8MKZH`

### Subtask T053: Implement the `load_store_fixture` harness action

**Purpose.** The handler and its helpers, in a new file `storefixture.go`, so the action
copies a checksummed fixture into a stopped root and nothing else.

**Steps.**

1. Resolve the package-root question first (see "Known gap" in Context). Once sanctioned,
   add the `pkgRoot` field and its assignment as the orchestrator directs, and nothing more
   in `run.go`.
2. Create `internal/contracttest/run/storefixture.go` in `package run`. Define the argument
   type locally (do not edit `harness.go`'s `harnessArgs`):
   `type storeFixtureArgs struct { Fixture string; SHA256 string \`json:"sha256"\` }`.
   Decode `step.Harness.Args` with `json.Unmarshal` and refuse unknown or missing members
   with a fixed text such as `errors.New("invalid store fixture arguments")` (use
   `json.Decoder.DisallowUnknownFields`; both members are required and non-empty). The
   expected digest must be 64 lowercase hex characters (`hex.DecodeString` then length 32,
   and reject upper case so a vector cannot state it two ways).
3. Handler signature, matching `handlerFunc`:
   `func handleLoadStoreFixture(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error`.
   Do not include the variable value or any path in error text beyond the fixture name given
   in the vector (error text is redacted through `x.vars.redact`, but keep it short anyway).
4. Stopped-server check, mirroring `withStore`: lock `x.serverMu` for the whole copy (this
   keeps `server_start` from racing the check and the write); if `x.server != nil` and its
   `done` channel is not closed, return `errors.New("server is running")`. Note `x.server`
   is nil when no server was started in this vector, which counts as stopped.
5. Target root: take `x.vars.storedString("root")`, `filepath.EvalSymlinks` it and
   `x.tmp`, and require `filepath.Rel(tmp, root)` to be `filepath.IsLocal`. Reuse the
   exact error text `"store root is outside the vector workspace"`. The root must exist and
   be a directory (`os.Stat`); do not create it.
6. Source confinement: reject `fixture` unless `filepath.IsLocal(fixture)` and it is a plain
   relative path (no empty name; refuse backslashes on every OS so a vector means one
   thing on all three CI systems). Then open the directory with
   `os.OpenRoot(filepath.Join(x.pkgRoot, "vectors", "fixtures"))` and open the file through
   that `*os.Root` (`root.Open(fixture)`), which also refuses symlink escapes. Refuse if the
   opened file is not a regular file (`Stat().Mode().IsRegular()`). Cap the read (for
   example `io.LimitReader` at 64 MiB plus one byte, refusing larger) so a hostile fixture
   cannot exhaust memory; state the cap as a named constant.
7. Read the bytes, compute `sha256.Sum256`, compare with the expected digest using
   `subtle.ConstantTimeCompare` on the hex text (or `bytes.Equal` on the raw digest; either
   is fine, the digest is public). On mismatch return an error naming the fixture and both
   digests' first 12 hex characters, and return **before** any write. This is the
   "nothing copied on mismatch" property.
8. Copy: write the verified bytes (the same slice that was hashed, not a second read of the
   file, so a swap between hash and copy cannot matter) to a temporary file created in the
   target root with mode 0600 (`os.OpenFile(..., os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)`,
   then `Chmod(0600)` on the opened file, as `workspaceWrite` does, because the umask can
   only tighten, never loosen), `Sync` it, close it, then `os.Rename` it over
   `<root>/store.db`. Remove the temporary file on any failure. Decide, and state in a
   comment, what happens when `<root>/store.db` already exists: the plan says "copies to
   `<root>/store.db`", so replace it atomically (the vector asked for this fixture); do not
   merge. Confirm at WP start that nothing in `store.go` caches an open handle across the
   replacement (`withStore` opens and closes per call).
9. Return nil on success. Do not bind any variable and do not start or stop the server.

**Files.** `internal/contracttest/run/storefixture.go` (new). `run.go` only as sanctioned.

**Validation.**

- `go build ./internal/contracttest/run/` and `go vet ./internal/contracttest/run/` pass.
- File is gofmt-clean; a package comment is not needed (the package has `doc.go`).
- A manual read-through confirms there is no path from `fixture` or the digest text into
  any file operation before the SHA-256 comparison succeeds (the only pre-check read is
  from the confined `*os.Root`).

### Subtask T054: Register the action and add it to the vector schema enum

**Purpose.** Make the runner dispatch the action, mark it managed-only like `server_stop`,
and make `validate` accept vectors that use it.

**Steps.**

1. In `internal/contracttest/run/registry.go`, add one row to the slice in
   `builtinRegistry()`, beside the server and file rows:
   `{"load_store_fixture", withHarnessArgs(handleLoadStoreFixture), managedOnly},`
   The handler takes `(ctx, x, step, original, pointer)`, so register it as a plain
   `handlerFunc` (no `withHarnessArgs`, because `harnessArgs` has no fixture members and the
   handler decodes its own arguments); that is also how `background` is registered
   (`handleGroup`). Use the form that compiles against the signature in T053 and note which
   one in the commit message.
2. Do not edit any other part of `registry.go`, and do not touch `registry_test.go` (WP01's
   file). **If any existing registry test enumerates the actions exhaustively and fails
   after the new row, STOP and ask the orchestrator.** `TestFrozenPendingSnapshot` is built
   from the built-in registry and a frozen-id list; confirm at WP start by running
   `go test ./internal/contracttest/run/ -run 'Registry|Pending|Snapshot' -count=1`
   before and after the row.
3. In `docs/design/slice-1-contracts/schemas/vector.schema.json`, add `"load_store_fixture"`
   to the harness step's `action` enum (`harness_step` at about line 453; the `enum` array
   at about lines 469-506). Put it after `"server_stop"` or at the end of the array; keep
   two-space indentation and the file's existing formatting. Change nothing else in the
   enum or in the file's other sections.
4. Optional, only if it stays small: add an `allOf` `if/then` block (the file already has
   one per action, for example `relay_assert`, at about line 512) that pins `args` for
   `load_store_fixture` to `{fixture: string (non-empty), sha256: string pattern
   ^[0-9a-f]{64}$}`, both required, `additionalProperties: false`. If added, copy the shape
   of the neighbouring blocks exactly. This is a schema-contract change, so keep it to the
   two members above. If unsure, leave it out and say so in the review notes.
5. Re-run offline validate to prove existing vectors and the schema still agree:
   `go run ./cmd/contract-test validate docs/design/slice-1-contracts`.

**Files.** `internal/contracttest/run/registry.go`;
`docs/design/slice-1-contracts/schemas/vector.schema.json`.

**Validation.**

- `go test ./internal/contracttest/...` passes with the registry row present.
- Offline validate passes (216 vectors unchanged; no vector uses the action yet).
- `git diff --stat` for this subtask shows only the two files above (plus `run.go` if
  sanctioned).
- Do **not** edit the README harness table; that row is WP01's.

### Subtask T055: Tests and the tiny testdata fixture

**Purpose.** Prove the match, the mismatch, the path escape and the running-server cases in
`storefixture_test.go`, with a tiny committed db, needing nothing but the base.

**Steps.**

1. Create the testdata tree to mirror a contract package, so the package root is
   `testdata/storefixture` and the fixture lives at
   `testdata/storefixture/vectors/fixtures/tiny.db`. Generate the db once with a throwaway
   `go run` or test helper using `go.etcd.io/bbolt` (already a module dependency, used in
   `store_test.go`): one bucket, one key, well under 64 KiB. Commit the binary file. Do not
   generate it at test time: the test pins its SHA-256 as a constant, and a `go test` run
   must not rewrite it (bbolt files are not byte-reproducible across runs).
   No second committed file is needed: for the escape cases create any outside file in
   `t.TempDir()` at test time.
   Check `.gitattributes` or `.gitignore` do not treat `*.db` as ignored or text
   (`git check-ignore -v` on the path); if they do, STOP and ask (those files are not owned).
2. Write `internal/contracttest/run/storefixture_test.go` in `package run`. Build the
   executor with the existing helper `workspaceExecutor(t, dir)` (in `harness_test.go`; use
   it, do not edit that file), create `root := filepath.Join(dir, "root")` with mode 0700,
   seed `x.vars.seed(map[string]match.Value{"root": {V: root}})` as `storeExecutor` does,
   and set the package root field to the absolute testdata directory.
3. Drive the action through the real dispatch rather than calling the handler directly, so
   the registry and argument decoding are exercised: build the step as JSON
   (`{"harness":{"action":"load_store_fixture","args":{"fixture":"tiny.db","sha256":"<hex>"}}}`),
   unmarshal into `model.Step`, and call `x.runHarness(ctx, step, raw, "/steps/0")`. Copy
   the `registryVector` / `runRegistryVectors` idea from `registry_test.go` only by reading
   it; do not edit that file.
4. Cases (table-driven where it helps, each a named subtest):
   - **match**: digest equals the file's. Assert `<root>/store.db` exists, equals the
     fixture bytes, is a regular file, and on non-Windows has mode `0600` (skip the mode
     assertion on Windows, as `files.go` does for modes). Assert no stray temporary files
     remain in the root (`os.ReadDir` shows only `store.db`).
   - **match replaces an existing store.db**: write a different `store.db` first; after the
     action it equals the fixture bytes.
   - **mismatch**: a digest that differs by one character. Assert the error mentions a
     mismatch, the root contains no `store.db`, and (variant) a pre-existing `store.db` is
     byte-for-byte unchanged. Also assert the vector-level result is a failure by running
     one vector through `runWithRegistry`/`runRegistryVectors` against the built-in
     registry and checking `Report.Failed == 1` (mirror how `registry_test.go` runs a
     vector with `External`/`Managed` mode; confirm the right mode at WP start).
   - **path escaping the fixtures directory**: `../tiny.db`, `../../outside`, an absolute
     path, a name with a backslash, an empty name, and a symlink inside `vectors/fixtures`
     pointing at a file outside it (created in `t.TempDir()`; skip with `t.Skip` when
     `os.Symlink` is unavailable, as `harness_test.go` does for Windows). Every case fails,
     and the root is untouched. To keep the committed testdata free of symlinks, build the
     symlink case in a temp package root copied from the testdata file.
   - **server running**: set `x.server` to a `&serverProcess{done: make(chan struct{})}`
     (not closed) and expect `"server is running"`, nothing copied; then close `done` and
     expect success (stopped). Confirm the `serverProcess` fields at WP start
     (`server.go` about lines 15-30).
   - **root outside the workspace**: seed `root` as another `t.TempDir()`; expect
     `"store root is outside the vector workspace"`.
   - **invalid arguments**: unknown member, missing `sha256`, uppercase or short digest.
5. Managed-only: with a one-line test through `defaultRegistry()` and `preflightWith`
   (read its signature in `preflight.go` first), assert a vector using the action is
   `pending` with reason `managed-only` in `External` mode and not pending in `Managed`.
   Do not enumerate the registry.
6. Log the expected failure texts with `t.Logf("Expected failure: %s", err)` as the
   existing store tests do, so a reader of `-v` output can tell designed failures from real
   ones.

**Files.** `internal/contracttest/run/storefixture_test.go` (new);
`internal/contracttest/run/testdata/storefixture/vectors/fixtures/tiny.db` (new).

**Validation.**

- `go test -count=1 -v -run LoadStoreFixture ./internal/contracttest/run/` passes and shows
  each subtest.
- Sabotage check, then revert: temporarily make the handler skip the digest comparison and
  see the mismatch test fail; temporarily drop the `IsLocal` check and see the escape tests
  fail. Do not commit the sabotage.
- `go test ./...` passes with only this WP applied (no WP01 file needed).
- The test file reads no file outside `testdata/storefixture` and temporary directories.

## Acceptance commands

Run from the lane worktree root:

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go run ./cmd/hygiene          # before push
go test -count=1 -v -run LoadStoreFixture ./internal/contracttest/run/   # WP-specific
```

`gofmt -l .` must print nothing. `go run ./cmd/hygiene` must pass (public-repo hygiene:
placeholders only; no secrets, tokens, tailnet names or IPs in code, tests or testdata).

## Size budget

WP11 adds roughly 90 to 130 non-test `.go` lines in `internal/contracttest/run`. That
package is a test-support component outside the product size table in plan.md "Size budget"
(the table lists api, storage, identity, governance, membership, messaging, roster, wake, cli
and contract; "other components: unchanged, 0"). Confirm at WP start that
`TestSizeGate` does not count `internal/contracttest/**` against a gate; if it does, run it
and stop and report to the orchestrator before passing any gate. Product total is 16,449 of
a 30,000 cap and `cli` is a shared budget: this WP must not touch `internal/cli`.

## Definition of Done

- `load_store_fixture` exists in `internal/contracttest/run/storefixture.go`, registered in
  `registry.go` as managed-only, and in the vector schema's harness action enum.
- It refuses, with nothing copied, when the server is running, when the fixture name
  escapes `vectors/fixtures/`, when the file is not regular or is oversize, when the digest
  argument is malformed, and when the SHA-256 differs; on success `<root>/store.db` holds
  exactly the verified bytes with owner-only mode.
- `storefixture_test.go` covers match, mismatch (root untouched), path escape, and server
  running, and the sabotage check in T055 was done.
- The `run.go` question was answered by the orchestrator before T053 and any edit followed
  that answer; no other un-owned file changed; `registry_test.go` and the README are
  untouched.
- All acceptance commands pass with this WP alone.
- Each subtask recorded with
  `spec-kitty agent tasks mark-status T053 --status done` (likewise T054, T055); this is
  event-sourced, not a checkbox. Commit with `spec-kitty agent safe-commit` (or the
  runbook's commit command), each path as a separate argument and scoped to the owned
  files, never `git add -A`.
- WP moves to review through the workflow commands only; do not edit lane or status files
  by hand.

## Risks

| Risk | Handling |
|---|---|
| The executor has no package root; `run.go` is not owned | STOP at T053 and ask the orchestrator; nothing else is acceptable. |
| An existing registry test enumerates actions and fails on the new row | STOP and ask; `registry_test.go` is WP01's file. |
| TOCTOU between hashing and copying | Copy the exact bytes that were hashed, not a second read; confined `*os.Root` open. |
| Symlink or `..` escape from the fixtures directory | `filepath.IsLocal` plus `os.Root` open; tested, including a symlink. |
| Windows and POSIX differ (backslash names, file modes, rename over an existing file) | Reject backslashes everywhere; skip mode assertions on Windows; rename-over-existing is supported by `os.Rename` on Windows for files, confirm in CI (three-OS matrix). |
| Binary db committed under `testdata` ignored or normalised by git attributes | Check with `git check-ignore` and `git check-attr`; STOP if the repo config interferes. |
| Hostile or huge fixture | Size cap on the read; digest fixed before any write. |
| The real slice-1 fixture is WP01's and does not exist yet | WP11 tests use their own `tiny.db`; nothing here may reference `vectors/fixtures/` of the real package. |

## Reviewer Guidance

The Claude Sonnet per-WP reviewer must check:

1. **Confinement.** The fixture is read only through an `*os.Root` on
   `<pkgRoot>/vectors/fixtures`; `..`, absolute, backslash, empty and symlink escapes fail;
   the target is only `<root>/store.db` under `x.tmp`, never a vector-supplied path.
2. **Order of operations.** Hash is compared before any write; the written bytes are the
   hashed bytes; mismatch leaves the root (and any existing `store.db`) untouched; the
   temporary file is removed on failure and mode is 0600 after `Chmod`.
3. **Stopped server.** Checked under `x.serverMu` the same way `withStore` does; a nil
   `x.server` counts as stopped.
4. **Registration.** One row in `builtinRegistry()`, `managedOnly`; no other registry
   change; `registry_test.go` and the README are untouched; the schema diff is the enum
   entry (and the optional args block, if present, matches its neighbours).
5. **Tests.** The four required cases exist and fail without the guard they test (ask for
   the sabotage evidence); tests need only the base (no WP01 file, no real fixture);
   `go test ./...` and offline validate pass with WP11 alone.
6. **Scope.** The `run.go` edit, if any, is exactly the orchestrator-sanctioned field and
   assignment; no other un-owned file changed; no new Go module; no secrets or tailnet
   names; no edit to `contract-standard.md` or `target-design.md`.
