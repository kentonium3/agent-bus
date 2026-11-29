---
work_package_id: WP15
title: 'install: controller migrate --plan and --journal wrapping the seam handler'
dependencies:
- WP06
requirement_refs:
- FR-015
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: c8d2b8d46129af404452b8629b8fc014f5130e13
created_at: '2026-11-29T23:17:38.178068+00:00'
subtasks:
- T067
- T068
- T069
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent:
- internal/install/migratereport.go
- internal/install/migratereport_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/migratereport.go
- internal/install/migratereport_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP15: install: controller migrate --plan and --journal wrapping the seam handler

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Extend the ONE `controller migrate` command (lead ruling 20:35Z) with `--plan` (the pending steps from the
store's format to the binary's, changing nothing) and `--journal` (the `storage/migrations` rows, projected
without the snapshot path), by wrapping the seam's existing handler from install. The run path stays the
seam's.

## Context

**The merged seam (8df45d9f).** The handler is NOT in install: it is `api.Migrate` in
`internal/api/migrate.go`:

```go
func Migrate(ctx context.Context, root string) (contract.Result, error)
// runs migrate.MigrateContext(ctx, root, storage.CurrentFormat, <root>/snapshots); code ok, or unchanged
// when no step ran; Data = {root, from_version, to_version, steps[], snapshot}
```

`cmd/agent-bus/dispatch.go` passes it to `cli.LocalHandlers` as `func(ctx, root)`. Its result already
reports every applied step with `from`, `to`, `name`, `generation_before`, `generation_after`
(`migrate.AppliedStep`), so the "step report with generations" of FR-015 exists; this WP adds only `--plan`
and `--journal` (plan.md "Seam reconciliation", rows S-1 to S-3). The approved one-time edit of the seam's
handler is NOT used: do not edit `internal/api/migrate.go` or any file in `internal/storage/migrate/`.

Seam API you call (package `internal/storage/migrate`):

```go
func ReadFormat(root string) (int, error)   // read-only probe; shared root lock; never creates or migrates
func Steps() []Step                         // registered steps in format order
type Step struct { From, To int; Name string; Apply func(*storage.Tx) error }
func Register(step Step) error              // used by tests; returns *RegistryError on a bad step
func Families() []storage.Family            // the full product family set
```

From WP06 (`internal/storage/migrations.go`, merged before this WP):

```go
type MigrationView struct { Sequence uint64; FromVersion, ToVersion int; GenerationBefore,
    GenerationAfter uint64; StartedAt string; FinishedAt *string; Result string } // = the response schema's row
func (tx *Tx) Migrations() ([]MigrationView, error)
```

WP06 also adds the import edge `internal/install -> internal/storage/migrate` to `TestImportGraph`.

**What you build:**

```go
// ControllerMigrate wraps the seam's handler (passed in by cmd/agent-bus, WP16).
func ControllerMigrate(run func(context.Context, string) (contract.Result, error)) cli.Handler
```

- no flag: `return run(ctx, opts["root"])` unchanged (the seam's frozen `controller.migrate` vectors in
  `docs/design/slice-1-contracts/vectors/cli-local.json` must still pass byte for byte);
- `--plan`: read the store's format with `migrate.ReadFormat(root)`; list the steps from that format to
  `storage.CurrentFormat` (`Steps()[format-1 : CurrentFormat-1]`); code `unchanged` with an empty `pending`
  array when none are pending, else `ok`; writes nothing; refuses as `ReadFormat` refuses (a store newer
  than the binary, `migration_required`; a held lock, `busy`; a missing root, `root_not_found`, as the seam
  maps it);
- `--journal`: open the stopped store read-only with a shared lock, `storage.Open(root, migrate.Families(),
  storage.Options{ReadOnly: true, OpenFile: platform.VerifiedDatabase(rootHandle)})`, read
  `tx.Migrations()` in a `View`, close; code `ok`; the rows are the public view (no `snapshot` path).
- `--plan` and `--journal` together: `usage_invalid` (or as WP03's schema says; WP16's grammar row may make
  them one-of).

Result data must validate against WP03's
`docs/design/slice-5-contracts/schemas/cli/controller.migrate.response.schema.json` (a superset of the
seam's slice-1 schema) and its `vectors/migrate-report.json`; read both before coding and follow them where
this prompt is silent (member names for the plan and journal forms). Never put a filesystem path in the
plan or journal data except the `root` member the seam already returns.

**Testing constraint at the base (important).** `storage.CurrentFormat` is 1 on main and the exported
`Migrate` refuses `target > CurrentFormat`, so no test outside the seam package can APPLY a synthetic step,
and registering a production step with `migrate.Register` makes `migrate.Validate()` fail for the rest of
that test binary (the chain length must equal `CurrentFormat-1`). Therefore:
- put the pure planning logic in an unexported function that takes the binary format and the step list as
  parameters, e.g. `planSteps(format, binary int, steps []migrate.Step) ([]plannedStep, error)`, and test it
  with a synthetic step list and `binary = 2`; the exported path calls it with `storage.CurrentFormat` and
  `migrate.Steps()`;
- also register ONE synthetic step `{From: 1, To: 2, Name: "synthetic"}` with `migrate.Register` in a
  dedicated test (in this package's test binary only) to prove `ControllerMigrate --plan` reads the real
  registry; with `CurrentFormat` 1 that plan is still `unchanged`, which is the correct answer for this
  binary and is what the test asserts;
- for the run path, pass a fake `run` that returns a `contract.Result` with two `AppliedStep`s and assert
  it is returned unchanged;
- for the journal, seed `storage/migrations` rows into a stopped test store with
  `internal/storage/stoppedstore` in `ReadWrite` mode (tests may import it; product code may not), using
  the stored row shape of `store.storage.migrations:1` (`id`, `from_version`, `to_version`, `snapshot`,
  `generation_before`, `generation_after`, `started_at`, `finished_at`, `result`, plus the common record
  fields), and assert the journal returns the projected rows without `snapshot`.
Record in the PR note that the end-to-end "synthetic step applied by the real command" case needs a binary
whose `CurrentFormat` is at least 2 (slice 5b, after slice 2's format 2 lands).

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- No edit of `internal/api/migrate.go`, `internal/cli/*`, `cmd/agent-bus/*` or any seam file. The CLI row
  (`[plan] [journal]`) and the dispatch wiring `install.ControllerMigrate(api.Migrate)` are WP16's.
- The migrate journal is read, never written, by product code here; the store is never opened writable.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane from
`lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane instead,
spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP15 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T067: `ControllerMigrate` and the run pass-through

**Purpose**: one handler for all three forms of `controller migrate`.

**Steps**:
1. Create `internal/install/migratereport.go` with `ControllerMigrate(run)` returning a `cli.Handler`
   (`func(ctx context.Context, opts map[string]string, stdin io.Reader) (contract.Result, error)`).
2. Flags arrive in `opts` as non-empty strings when set (as `discard`, `dry-run` and `confirm` do in
   `internal/cli/attempts.go`): `opts["plan"] != ""`, `opts["journal"] != ""`.
3. Neither flag: `return run(ctx, opts["root"])` with no change to its result or error.
4. Both flags: refuse `usage_invalid` unless WP03's schema specifies otherwise.
5. Validate `--root` as the seam does (empty is `usage_invalid`); resolve it with `filepath.Abs`.

**Files**: `migratereport.go` (~25 of the ~120 lines).

**Validation**: a fake `run` records its call; with no flag the result and error are returned unchanged
(compare `contract.Envelope("controller.migrate", result)` bytes before and after).

### Subtask T068: `--plan`

**Purpose**: show what a migration would do without doing it.

**Steps**:
1. `format, err := migrate.ReadFormat(root)`; map errors exactly as `api.Migrate` maps `MigrateContext`'s
   (read `internal/api/migrate.go`: `fs.ErrNotExist` without a refusal becomes `root_not_found`; refusals
   pass through, including `busy` from the shared lock and `migration_required` from `FormatRequired`).
2. `planSteps(format, storage.CurrentFormat, migrate.Steps())`: refuse `migration_required` when
   `format > binary` or `format < 1`; return the steps with `From >= format` and `To <= binary`, in order,
   each as `{from, to, name}`; refuse an internal error if the chain is not contiguous (the seam's
   `Validate` guarantees it in production).
3. Result: `{root, from_version: format, to_version: binary, pending: [{from, to, name}]}` (WP03's plan
   form; WP03's schema is the authority for every member) with code `unchanged` when empty, `ok`
   otherwise.
4. Write nothing: `ReadFormat` is read-only; assert the store's bytes are unchanged.

**Files**: `migratereport.go` (~45).

**Validation** (`migratereport_test.go`): `planSteps` with a synthetic two-step list and `binary` 3 from
format 1 lists both; from 2 lists one; from 3 lists none (`unchanged`); from 4 is `migration_required`; a
real configured root at the binary's format gives `unchanged` with no steps and an unchanged `store.db`
hash; a held `storage.LockRoot` exclusive lock gives `busy`; a missing root gives `root_not_found`; the
registry test registers one synthetic step and still reads `unchanged` for this binary (see Context).

### Subtask T069: `--journal`

**Purpose**: every record family has a read (principle 9.7): `storage/migrations` through the command.

**Steps**:
1. Open the root owner-only (`platform.OpenOwnerRoot`), then `storage.Open(root, migrate.Families(),
   storage.Options{ReadOnly: true, OpenFile: platform.VerifiedDatabase(rootHandle)})` (shared lock; a
   running server answers `busy` via `ErrServerRunning`); `View` and `tx.Migrations()`; close.
2. Result: `{root, rows: [...]}` (WP03's journal form), each row the `MigrationView`
   projection (`sequence`, `from_version`, `to_version`, `generation_before`, `generation_after`,
   `started_at`, `finished_at` (nullable), `result`), never the `snapshot` path; code `ok` (an empty journal
   is `ok` with an empty array, unless the schema says `unchanged`).
3. Never open the store writable; never take the exclusive lock.

**Files**: `migratereport.go` (~45).

**Validation**: a freshly configured root returns an empty journal; a stopped store seeded (through
`stoppedstore` `ReadWrite` in the test) with two rows returns both in sequence order with no `snapshot`
member and with `finished_at` null for a row stored with `null`; each returned row validates against the
row definition in WP03's `controller.migrate.response` schema (use the test-only validator as other
packages' contract tests do); a held exclusive lock answers `busy`.

## Acceptance

Each command runs with only this WP's dependency (WP06, and its predecessors) merged; no WP16 wiring and no
real format-2 step are needed:

```sh
GOTOOLCHAIN=go1.27.4 go build ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go test ./internal/install/...
GOTOOLCHAIN=go1.27.4 go test -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

No acceptance step needs a WP outside `dependencies`. install stays far under 5,200 (budget ~120 lines).

## Definition of Done

- `ControllerMigrate` passes the run form through unchanged and adds `--plan` and `--journal` as above.
- Plan writes nothing; journal opens read-only with a shared lock; no path except `root` in either.
- Tests cover the plan arithmetic with synthetic steps, the real registry, the journal projection, the lock
  and the missing root. The limitation on applying a synthetic step at `CurrentFormat` 1 is noted.
- Gates green. Each subtask is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Registry poisoning**: `migrate.Register` is process-global; register the synthetic step in one test
  only and never call `migrate.Validate` or `api.Run` in this package's tests after it.
- **Schema drift with the seam's frozen schema**: the run form must stay byte-identical; the plan and
  journal forms live only in the slice-5 schema.
- **Lock mode**: `ReadFormat` and the read-only open take the SHARED root lock; they coexist with each other
  but not with a running server; that is the intended `busy`.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- The run form is the seam's handler untouched; no seam or api file edited.
- `--plan` and `--journal` never write and never take the exclusive lock.
- The journal never exposes the snapshot path; rows match WP03's schema.
- Tests do not depend on WP16 or on a format-2 binary.
