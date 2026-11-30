---
work_package_id: WP16
title: 'cli and cmd wiring: rows, result shapes, handler slots, Reset wiring, migrate wrapper (cli budget 3,700)'
dependencies:
- WP13
- WP14
- WP15
requirement_refs:
- FR-002
- FR-008
- FR-009
- FR-011
- FR-015
- NFR-001
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 3de7999e0a0fc966b29a666cf708e67d3e027dd5
created_at: '2026-11-30T00:55:42.839696+00:00'
subtasks:
- T070
- T071
- T072
- T073
- T074
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/commands.go
- internal/cli/client.go
- internal/cli/render.go
- internal/cli/commands_test.go
- internal/cli/render_test.go
- internal/cli/grammar_test.go
- cmd/agent-bus/dispatch.go
- cmd/agent-bus/dispatch_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP16: cli and cmd wiring: rows, result shapes, handler slots, Reset wiring, migrate wrapper (cli budget 3,700)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Make the slice-5 operator commands reachable from the `agent-bus` CLI: four new command rows
(`controller status`, `controller snapshot`, `controller restore`, `controller compact`), the extended
`controller migrate` flags, strict recursive result shapes for the two HTTP results, and the
`cmd/agent-bus` wiring of WP13's `api.Reset`, WP14's restore and compact handlers and WP15's migrate
wrapper, all inside the shared cli size gate of 3,700 lines.

## Context

- The cli component in `internal/buildgate/gates_test.go` is `{"cli", 3700, []string{"internal/cli", "cmd/agent-bus"}}`:
  non-test `.go` lines under `internal/cli` and `cmd/agent-bus` together. At main 8df45d9f it measured
  **3,655**. cli is a budget **shared with the slice-2 mission**, which may spend some of the room before you
  claim. Lead ruling D-3: plan against 3,700; nobody raises the gate.
- The migrate seam (kentonium3/agent-bus#23) already wired `controller migrate`:
  - `internal/cli/commands.go` row: `define("controller.migrate", "", noBearer, 0, false, "root:P", "")`.
  - `internal/cli/render.go`: `LocalHandlers(configure func() Handler, run func(context.Context, string) error, install Handler, migrate func(context.Context, string) (contract.Result, error)) Handlers`
    with a 3-line `"controller.migrate"` closure that calls `migrate(ctx, opts["root"])`.
  - `cmd/agent-bus/dispatch.go` passes `api.Migrate` as the fourth argument.
  - The seam added two frozen vectors for `controller.migrate` in `docs/design/slice-1-contracts/vectors/cli-local.json`
    and a schema `schemas/cli/controller.migrate.response.schema.json`. **These must still pass unchanged.**
- What your dependencies give you (read their merged code before writing; the names below are the plan's,
  correct them against the real code):
  - WP13 (`internal/api/reset.go`): `type ResetInput = struct { Origin, Hat string; Clock platform.Clock }` and
    `type ResetResult = struct { Credentials, RegistrationKeys, Sessions, StalledWork, Alerts int; OperatorID, OperatorSecret string }`
    (ALIASES of unnamed structs, field for field identical to WP14's install declarations),
    `func Reset(store *storage.Store, in ResetInput) (ResetResult, error)`. Also the HTTP routes
    `GET /v1/controller/status` and `POST /v1/controller/snapshot` (operator bearer; snapshot unkeyed).
  - WP14 (`internal/install/restore.go`, `compact.go`): `ControllerRestore(families []storage.Family, reset func(*storage.Store, ResetInput) (ResetResult, error)) cli.Handler`
    and `ControllerCompact(families []storage.Family) cli.Handler`. install cannot import api, so install
    declares the same two aliases of unnamed structs; the func types are therefore identical and
    `api.Reset` passes directly, with no adapter and without `cmd/agent-bus` naming `internal/storage`.
  - WP15 (`internal/install/migratereport.go`): `ControllerMigrate(run func(context.Context, string) (contract.Result, error)) cli.Handler`,
    which handles `--plan` and `--journal` and otherwise delegates to `run` (the seam's `api.Migrate`).
- Import graph (`TestImportGraph`): `cmd/agent-bus` may import only `internal/api`, `internal/cli`,
  `internal/install`, `internal/wake`. It may **not** import `internal/storage`. So the restore adapter in
  `dispatch.go` must name only api and install types. `internal/cli` may import only `internal/core`,
  `internal/contract`, `internal/platform`, `internal/launcher`.
- The response contracts (WP02, WP03) are in `docs/design/slice-5-contracts/schemas/`:
  `cli/controller.status.response.schema.json`, `http/controller.status.response.schema.json`,
  `cli/controller.snapshot.response.schema.json`, `http/controller.snapshot.response.schema.json`,
  `local/snapshot-manifest.schema.json`, `cli/controller.restore.response.schema.json`,
  `cli/controller.compact.response.schema.json`, `cli/controller.migrate.response.schema.json`
  (a slice-5 superset of the seam's). Read them; the result shapes you write mirror their REQUIRED members.
- Result shapes: `internal/cli/client.go` holds `var resultShapes = map[string][]*contract.Shape{...}` and
  `validResult(operation, data)`; an HTTP reply whose `data` fails every shape is `response_invalid`. Helpers
  `open(...)`, `required(name, shape)`, `nullable(...)`, `object(...)`, `array(...)`, `str` exist there.

### Exact cli budget (plan.md "Size gate per component"; 38 lines)

| File | Change | Lines |
|---|---|---|
| `internal/cli/commands.go` | four new `define` rows (`controller.status`, `controller.snapshot`, `controller.restore`, `controller.compact`); the `controller.migrate` row's specs gain `[plan] [journal]` in place | +4 |
| `internal/cli/render.go` | `LocalHandlers` gains `restore` and `compact` Handler parameters on its existing signature line and two map entries (+2); the migrate slot becomes a Handler, so its 3-line closure becomes one entry (−2) | 0 |
| `internal/cli/client.go` | recursive required-member result shapes: `controller.status` (+24), `controller.snapshot` with its nested manifest (+8) | +32 |
| `cmd/agent-bus/dispatch.go` | two new `LocalHandlers` arguments (`install.ControllerRestore(api.Families(), api.Reset)`, `install.ControllerCompact(api.Families())`); the migrate argument wrapped as `install.ControllerMigrate(api.Migrate)` in place | +2 |
| **Total** | 3,655 + 38 | **3,693** |

**Stop rule (verbatim from the plan; binding).** WP16 recounts cli at its claim (slice 2 may have spent some
of the shared room). If its change would take cli over 3,700 at any point, WP16 STOPS and reports the count to
the lead; it does not shorten unrelated code, move code to another component to dodge the gate, or edit the
budget row. The lead decides (nobody creeps the gate). No budget row is edited in slice 5.

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- This WP sanctions NO out-of-map edit. In particular: do not edit `internal/buildgate/gates_test.go`
  (budget rows or edges), `internal/api/*`, `internal/install/*`, or any contract file.
- If WP14's exported install API cannot be adapted in `dispatch.go` without importing `internal/storage`,
  STOP and report; do not add an import edge.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane: on "Rebase before review", merge the mission branch into the lane
instead (spec-kitty/spec-kitty#7927). Never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP16 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T070: Recount cli, then add the command rows

**Purpose**: Establish the real starting count, then add the four rows and the migrate flags.

**Steps**:
1. Before editing anything, run
   `GOTOOLCHAIN=go1.27.4 go test -count=1 -v -run TestSizeGate ./internal/buildgate` and record the cli line
   (component `cli`). Compute `start + 38`. If that exceeds 3,700, STOP now and report `start`, the planned
   38 and the projected total to the lead. Do not begin T071.
2. In `internal/cli/commands.go`, in `var commands = []command{...}` next to the existing controller rows,
   add one `define` line each (keep the file's alphabetical order of operations):
   - `controller.status`: HTTP `GET`, operator bearer, okStatus 200, unkeyed, specs
     `[family:F] [after:ID] [limit:N]`. Use the existing bearer-kind constant for operator rows (read the
     identity/governance operator rows for the exact name) and the existing kind letters for the flags
     (check `define`'s spec parsing: `name:KIND`, `[optional]`). `define` adds `[root:P]` itself for HTTP rows.
   - `controller.snapshot`: HTTP `POST`, operator bearer, okStatus 200 (or the status the WP03 schema and
     WP13's route state; read `internal/api/routes.go`), **unkeyed** (`keyed false`), specs `""`.
   - `controller.restore`: local (method `""`, `noBearer`), specs `root:P snapshot:NAME [confirm:DIGEST]`
     (use existing kind letters; NAME/DIGEST may map to an existing string kind).
   - `controller.compact`: local, `noBearer`, specs `root:P`.
3. Edit the `controller.migrate` row's specs in place to `root:P [plan] [journal]` (+0 lines). If the
   grammar has a one-of mechanism (`oneOf` argument), use `"plan journal"` there only if WP15's handler
   expects mutual exclusion; otherwise leave `oneOf` `""`.
4. Make sure the HTTP routes generated by `define` (`"/v1/" + replacer(operation)`) equal WP13's routes
   (`/v1/controller/status`, `/v1/controller/snapshot`).

**Files**: `internal/cli/commands.go` (+4 lines).

**Validation**:
- `internal/cli/commands_test.go`: extend the expected command/flag list (it lists
  `"controller.migrate root"` etc.) with the four rows and the new migrate flags.
- `internal/cli/grammar_test.go`: add cases: `controller restore --json` without `--root` and `--snapshot`
  is `usage_invalid`; `controller status --limit 101` is refused as the grammar states (or by the server, see
  T071) ; `controller migrate --root R --plan --json` parses.

### Subtask T071: Recursive result shapes for controller.status and controller.snapshot

**Purpose**: A reply from the server whose `data` lacks a required member must be `response_invalid`
(the strict-decoding rule without a JSON Schema engine, criterion 3).

**Steps**:
1. Read `docs/design/slice-5-contracts/schemas/http/controller.status.response.schema.json` and list every
   REQUIRED member, recursively: the sections server, store, components (each heartbeat view: component,
   state, at, interval), counters, families (name, owner, kind, records, read), retention (each rule: name,
   age, last_run nullable, deleted), migrations, and stalled-pending groups (session, count, oldest). Use the
   schema's exact member names; the list above is the plan's outline.
2. Add `"controller.status": {open(required(...), ...)}` to `resultShapes`, using `nullable(...)` where the
   schema allows null and `array(object(...))` for lists. Budget: 24 lines. Do not model optional members.
3. Read `http/controller.snapshot.response.schema.json` and `local/snapshot-manifest.schema.json`; add
   `"controller.snapshot": {open(required("manifest", object(required("format_version", ...), required("generation", ...),
   required("last_sequence", ...), required("sha256", str), required("taken_at", str), required("hat", str),
   required("origin", str))), ...)}` plus any other required top-level member. Budget: 8 lines.
4. Use the existing number shape for integer members (find the helper used for `generation` or counts
   elsewhere in `client.go`); do not add new helper functions unless the budget allows.

**Files**: `internal/cli/client.go` (+32 lines).

**Validation** (tests in `internal/cli/render_test.go` or a new case in the existing client tests in your
owned test files):
- A `controller.snapshot` reply whose manifest lacks `sha256` is `response_invalid` (plan acceptance).
- A `controller.status` reply missing `components` is `response_invalid`; a reply with an extra unknown
  member is accepted (open shapes).
- A complete reply copied from a WP02 or WP03 vector body validates.

### Subtask T072: LocalHandlers slots for restore, compact and the migrate Handler

**Purpose**: Route the local commands to install's handlers.

**Steps**:
1. Change `LocalHandlers` in `internal/cli/render.go` to
   `LocalHandlers(configure func() Handler, run func(context.Context, string) error, install, migrate, restore, compact Handler) Handlers`
   keeping it on the existing signature line (+0). The migrate parameter changes from
   `func(context.Context, string) (contract.Result, error)` to `Handler`.
2. Replace the 3-line `"controller.migrate"` closure with `"controller.migrate": migrate,` (−2) and add
   `"controller.restore": restore,` and `"controller.compact": compact,` (+2). Net 0.
3. Keep the `controller.configure` and `controller.run` entries unchanged.
4. Update every caller in your owned test files: `internal/cli/render_test.go` (the seam's migrate test
   around the `controller migrate --root example --json` case now passes a Handler that returns the same
   result) and `cmd/agent-bus/dispatch_test.go` (`cli.LocalHandlers(nil, runner, nil, nil)` gains two `nil`s).

**Files**: `internal/cli/render.go` (0 net), `internal/cli/render_test.go`, `cmd/agent-bus/dispatch_test.go`.

**Validation**: `go test ./internal/cli/... ./cmd/agent-bus/...`; the seam's migrate render test still
asserts `"operation":"controller.migrate"` and its exit code.

### Subtask T073: cmd/agent-bus wiring and the api.Reset adapter

**Purpose**: Wire the real components; this WP is the first to call the real `api.Reset`.

**Steps**:
1. In `cmd/agent-bus/dispatch.go` `init()`, change the fourth argument to
   `install.ControllerMigrate(api.Migrate),` (+0) and add two arguments (+2):
   - restore: `install.ControllerRestore(api.Families(), api.Reset),`
   - compact: `install.ControllerCompact(api.Families()),`
2. `api.Reset` passes directly because WP13 and WP14 declare `ResetInput` and `ResetResult` as identical
   aliases of unnamed structs. Add a compile-time check in `dispatch_test.go` (test code may name any type):
   `var _ = install.ControllerRestore(api.Families(), api.Reset)` already proves assignability by building;
   also assert in the test that `reflect.TypeOf(api.ResetInput{}) == reflect.TypeOf(install.ResetInput{})`.
   If the merged WP13/WP14 types are not identical, STOP and report (do not add an adapter that names
   `*storage.Store`, and do not add `internal/storage` to `cmd/agent-bus`'s allowed edges).
3. Keep `dispatch(...)` unchanged.

**Files**: `cmd/agent-bus/dispatch.go` (+2 lines), `cmd/agent-bus/dispatch_test.go`.

**Validation**:
- `go test -run TestImportGraph ./internal/buildgate` passes (no new edge for `cmd/agent-bus`).
- `dispatch_test.go`: `controller restore --json` without flags exits 2 (usage) and never calls the handler;
  `controller compact --root example` reaches the compact handler (use a test-local LocalHandlers with fakes).

### Subtask T074: Size recount, gates and contract regression

**Purpose**: Prove the budget, the import graph and the seam's frozen migrate vectors.

**Steps**:
1. Run the size gate and record the final cli count. It must be ≤ 3,700. The plan expects 3,693 from a
   3,655 start; report the actual start, the actual delta per file and the final count in the WP's
   completion note. If the actual delta per file differs from the table above, explain why in one line each.
2. Build the binary (`go build -o "$tmp/agent-bus" ./cmd/agent-bus` into a temp dir outside the repo) and run
   the slice-1 vector gate for the seam's migrate vectors:
   `go run ./internal/buildgate/vectorgate --bin "$tmp/agent-bus" --select all-ci --require-zero-gaps docs/design/slice-1-contracts`
   (the full slice-1 gate; Linux). It must pass with 0 failures and 0 gaps.
3. Run the slice-5 vectors that exercise the CLI rows (status, snapshot, restore, compact, migrate-report)
   if WP17's harness actions are not needed for them; otherwise note that WP18 runs them.

**Files**: none new.

**Validation**: the commands in Acceptance.

## Acceptance

All runnable with only WP13, WP14, WP15 (and their predecessors) merged; no step needs a WP outside
`dependencies`:

```sh
export GOTOOLCHAIN=go1.27.4
go build ./...
go vet ./...
go test ./internal/cli/... ./cmd/agent-bus/...
go test -count=1 -v -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate   # cli <= 3,700
tmp=$(mktemp -d); go build -o "$tmp/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin "$tmp/agent-bus" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
```

- A snapshot result missing a nested `sha256` is `response_invalid` (unit test).
- The seam's `controller.migrate` vectors still pass.
- cli ≤ 3,700; stop and report if not.

## Definition of Done

- The four rows and the migrate flags exist and their grammar tests pass.
- `controller.status` and `controller.snapshot` replies are checked by recursive required-member shapes.
- `LocalHandlers` routes restore, compact and migrate to Handlers; all callers updated.
- `cmd/agent-bus` wires `api.Reset`, restore, compact and `install.ControllerMigrate(api.Migrate)` without
  importing `internal/storage`.
- `TestSizeGate` passes with cli ≤ 3,700; the starting count, per-file delta and final count are reported.
- The full slice-1 vector gate passes against a fresh build.
- Each subtask recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Shared budget exhausted by slice 2** before the claim: T070 step 1 stops before any edit.
- **Shape drift from the schemas**: copy member names from the slice-5 schemas, not from the plan outline.
- **Adapter needs a storage import**: stop and report; the fix belongs in WP14's exported API.
- **The seam's migrate vectors regress** when the migrate slot becomes a Handler: WP15's handler must return
  the seam's result unchanged when neither `--plan` nor `--journal` is given; T074 runs the frozen gate.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Re-run the size gate yourself; compare the cli count with the reported start and the table (38 lines).
  Any shortening of unrelated code or any budget-row edit is a blocker.
- Check `cmd/agent-bus/dispatch.go` imports: only api, cli, install (and stdlib).
- Check each result shape against the schema's `required` lists, recursively, including the nested manifest.
- Check the four rows' method, bearer kind, keyed flag and okStatus against WP13's routes and the WP02/WP03
  schemas; `controller.snapshot` is unkeyed.
- Confirm the slice-1 vector gate run (0 failures, 0 gaps) is in the completion note.
