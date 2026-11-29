---
work_package_id: WP17
title: 'contract-test harness actions for slice 5: counter wait, aged store_write, snapshot and file inspection, log capture'
dependencies:
- WP04
requirement_refs:
- FR-006
- FR-007
- FR-013
- SC-002
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 9bf343eb79448a968d9f25f5563ed2a3e4635eba
created_at: '2026-11-29T23:10:43.633037+00:00'
subtasks:
- T075
- T076
- T077
- T078
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/slice5.go
- internal/contracttest/run/slice5_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/slice5.go
- internal/contracttest/run/slice5_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP17: contract-test harness actions for slice 5: counter wait, aged store_write, snapshot and file inspection, log capture

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Teach the contract-test runner (`internal/contracttest/run`) the harness actions the slice-5 vectors use, in
one new file, so that every slice-5 CI vector can run against a built binary with zero harness gaps.

## Context

- The slice-5 contract package is `docs/design/slice-5-contracts/` (WP01 to WP04). WP01 extended that
  package's OWN copy of `schemas/vector.schema.json` with the new harness step kinds; WP02 to WP04 wrote
  vectors that use them. **The action names and argument members frozen in
  `docs/design/slice-5-contracts/schemas/vector.schema.json` (and described in that package's README and
  `contract-tests.md`) are authoritative.** The plan's working names are below; use WP01's names if they differ.
- The runner already has an init-time extension point, so this WP needs no edit to any existing file:
  - `internal/contracttest/run/registry.go`: `type handlerFunc func(ctx context.Context, x *executor, step model.Step, original []byte, pointer string) error`;
    `type registration struct { name string; handler handlerFunc; supported func(step model.Step, mode Mode, goos string) string }`;
    `func register(entry registration)` ("Extensions register during package initialization, before any run
    starts"); `managedOnly` and `nonWindows` support functions; `defaultReason` maps an unregistered key to
    `"harness:<key>"` (a harness gap).
  - Precedents: `internal/contracttest/run/proxy.go` and `provider.go` register in `init()`:
    `register(registration{"fake_provider", withProviderArgs(handleFakeProvider), managedOnly})`.
  - `withProviderArgs[T any](handle func(context.Context, *executor, T) error) handlerFunc` (provider.go)
    decodes `step.Harness.Args` strictly (`DisallowUnknownFields`) into `T`. Use it.
  - `runHarness` (harness.go) dispatches `step.Harness.Action` through `x.actionRegistry().lookup(...)`.
- Useful existing executor capabilities (read the code for exact signatures):
  - `x.stopServer()`, `x.startServer(ctx)`, `x.waitReady(ctx, nil)` (harness.go, server.go);
  - the server's captured stderr: `x.server.stderr.snapshot()` under `x.serverMu` (server.go,
    `assertServerLog`);
  - `x.sendHTTP(ctx, step.HTTP, query, omitContentType)` for HTTP requests; variables via `x.vars`,
    `x.bind(name, value)`, `x.vars.texts(names)`;
  - `x.readFile(path, into)` and the root path helpers in env.go/files.go;
  - `x.clock.stamp(offset)` (used by `set_time`): a timestamp at the harness clock plus an offset;
  - `x.withStore(ctx, write bool, fn func(storeHandle) error)` and `handleStoreWrite` (store.go): writes a
    canonical record through the stopped-store access, schema-checked against
    `urn:agent-bus:contract:store.<bucket>.<family>:1`.
  - `x.schemas(id, raw)` validates bytes against a package schema with the test-only validator.
- **Frozen by WP01 (exact names and args; implement exactly these, nothing else):** in the slice-5 copy of
  `vector.schema.json`, `$defs/harness_step/properties/harness/properties/action/enum` gains
  `counter_wait` (args `counter` string, `at_least` integer ≥ 0, `timeout_seconds` number),
  `snapshot_inspect` (args `snapshot` variable, `expect_manifest` object, `into` string),
  `file_inspect` (args `path_var`, `expect` with `exists` boolean, `owner_only` boolean,
  `size_less_than_var` string, `sha256_var` string) and `log_capture` (args `into` string,
  `validate_schema` const `urn:agent-bus:contract:local.log-line:1`, `forbid_markers` array, optional
  `events_in_order` array), `file_mutate` (server stopped; root-relative paths only; `op` one of `copy`,
  `delete`, `rename`, `flip_byte`, `set_json_member`, `chmod`; args `path`/`path_var`, `to`, `offset`,
  `pointer`, `value`, `mode`; `chmod` POSIX-only with supported reason `os:windows`; refuse any path that
  escapes the root); and
  `$defs/store_write_step` `subst` gains the source form `ago:<seconds>` (the RFC 3339 UTC time now minus
  `<seconds>`), used to seed aged `committed_at` / `received_at`. Read the merged schema first; if its
  names or args differ from this list, the schema wins.
- **Argument names:** where the descriptions below use other names (`min`, `smaller_than`,
  `not_contains_vars`, an `events` member, `mode` for an inspection), the frozen names above win:
  `at_least`, `size_less_than_var`, `forbid_markers`, `events_in_order`. Implement `file_mutate` as a fifth
  action (one more subtask-sized piece inside T077), with a unit test per `op` and a test that a path
  escaping the root is refused.
- What the slice-5 vectors need (plan.md "Retention rules", spec US3 and US5, the restore/compact/snapshot
  vectors):
  1. **Counter wait** (`counter_wait`): poll `GET /v1/controller/status` with the operator
     bearer bound by the fixture until `counters[<name>] >= <min>` or a timeout (default 30 s, max 120 s),
     polling every 250 ms. Retention vectors wait on `retention.<rule>`; the first retention pass runs 5 s
     after ready, then every 600 s.
  2. **Aged store_write**: seed records with timestamps on both sides of a rule's age with 60 s margins. The
     existing `set_time` (`offset_seconds`, negative allowed) binds a stamp and `store_write` writes a record
     whose `committed_at`/`received_at` members use that binding through `subst`. WP01 froze the `ago:<seconds>`
     subst source for `store_write`: implement it (resolve against the harness clock, RFC 3339 UTC).
  3. **Snapshot and file inspection** (`snapshot_inspect`, `file_inspect`): with the server
     stopped or running as the schema states, list `<root>/snapshots/`, bind the newest snapshot's basename
     and its manifest members (`format_version`, `generation`, `last_sequence`, `sha256`, `taken_at`, `hat`,
     `origin`) into variables; check a file's existence, owner-only mode (POSIX `0600` for files, `0700` for
     dirs; on Windows, skip the mode member with a supported-reason `os:windows` unless the schema says
     otherwise), size, and SHA-256; compare a file's size with a bound earlier size (`smaller_than`).
  4. **Log capture** (`log_capture`): take the captured server stderr, split it into
     lines, and check that EVERY non-empty line is one JSON object valid against
     `urn:agent-bus:contract:local.log-line:1` (`x.schemas`), optionally that at least N lines carry a given
     `event` (for example `request`, `retention_run`, `rule_applied`), and that no line contains any of the
     bound secret variables (reuse `x.vars.texts` and the `StderrNotContains` matcher, as `server_log_assert`
     does).
- Values: no host, IP, path or secret appears in a vector or a report; paths are relative to the bus root.

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- No sanctioned out-of-map edit: registration uses `register` from `init()` in `slice5.go`. If an action
  genuinely cannot be implemented without changing an existing `run/*.go` file (for example an unexported
  field you cannot reach), STOP and report which file and why; do not edit it.
- Never edit `docs/design/slice-5-contracts/**` (WP01-WP04 own it). If a frozen action's shape is
  unimplementable, STOP and report.
- `internal/contracttest` is test tooling: it must never be imported by the product binary
  (`TestImportGraph` forbids it); keep it that way.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane: on "Rebase before review", merge the mission branch into the lane
instead (spec-kitty/spec-kitty#7927). Never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP17 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T075: Inventory the frozen kinds and register them

**Purpose**: Match the runner exactly to what WP01 froze.

**Steps**:
1. Read `docs/design/slice-5-contracts/schemas/vector.schema.json`: the `harness.action` enum and every
   `if/then` block that fixes an action's `args`. Diff it against `docs/design/slice-1-contracts/schemas/vector.schema.json`
   to get the slice-5-only kinds and argument members.
2. Grep the slice-5 vectors (`docs/design/slice-5-contracts/vectors/*.json`) for each new action and note
   the argument values they use (timeouts, names, paths).
3. Create `internal/contracttest/run/slice5.go` with an `init()` that calls `register(...)` once per new
   action, each with `withProviderArgs[<argsType>](<handler>)` and a `supported` function: `managedOnly`
   for actions that need the managed server (counter wait, log validation), `nil` otherwise, and an
   `os:windows` reason only where a member genuinely cannot be checked on Windows.
4. Define one strict args struct per action with JSON tags equal to the schema's member names.

**Files**: `internal/contracttest/run/slice5.go` (new; about 40 lines for this part).

**Validation**: `slice5_test.go`: a table test that, for every slice-5-only action in the schema enum, the
default registry has a registration (`defaultRegistry().lookup(name)` succeeds) — so a kind added to the
schema without a handler fails here, not as a silent harness gap.

### Subtask T076: Counter wait and aged seeding

**Purpose**: Let retention and counter vectors wait on real server progress, and seed aged records.

**Steps**:
1. Counter wait handler: build a `GET /v1/controller/status` request with the operator bearer variable named
   in the args (or the fixture's operator binding), send it through the executor's HTTP path, decode
   `data.counters`, and return nil once the named counter is `>= min`. Poll every 250 ms; fail with a
   value-free error ("counter_wait: counter did not reach its minimum in time") at the timeout. Respect
   `ctx` cancellation. Never print the bearer or the response body in an error.
2. Bind the observed value to `into` when the schema has such a member.
3. Aged seeding: implement only what T075 found (see Context item 2). If you add code, the timestamps come
   from `x.clock.stamp(offset)` so the harness clock offset stays the single source.

**Files**: `slice5.go` (about 60 lines).

**Validation** (`slice5_test.go`, using the package's existing test doubles; read `http_test.go`,
`harness_test.go` and `double.go` for the patterns):
- an `httptest` server whose counter rises on the third poll: the handler returns nil after 3 polls;
- a counter that never rises: the handler fails at a short test timeout with the value-free message;
- an unknown args member is refused (`invalid counter_wait arguments`).

### Subtask T077: Snapshot and file inspection

**Purpose**: Let snapshot, restore and compact vectors check files the product wrote.

**Steps**:
1. Resolve paths relative to the vector's bus root only; refuse an absolute path or one with `..` (reuse
   the existing path checks in files.go if present).
2. Snapshot inspect: list `snapshots/` (owner-only directory), pick the entry the args select (newest by the
   manifest's `generation` then `taken_at`, or by an exact bound name), read `<name>.manifest.json`, decode it
   strictly into the seven manifest members, and bind each requested member into variables.
3. File inspect: `exists` (bool), `mode` (`owner-only`), `size` (bind or compare `smaller_than` a bound
   variable), `sha256` (bind or compare). On Windows, report the mode check as `os:windows` only if the
   schema marks it so; otherwise use the platform's owner-only rule the product uses
   (`internal/platform` owner checks; you may import `internal/platform` from test tooling).
4. Errors are value-free (no path or content in messages beyond the relative name).

**Files**: `slice5.go` (about 70 lines).

**Validation**: `slice5_test.go` with a temp root: a fabricated `snapshots/store-f1-g3-<12 hex>.db` and its
manifest bind the right members; a group-readable file fails the owner-only check on POSIX; `smaller_than`
passes for a shrunk file and fails for an equal one; an absolute or `..` path is refused.

### Subtask T078: Server log validation and the gap check

**Purpose**: Prove every log line is schema-valid and secret-free (FR-007), and that slice 5 has zero gaps.

**Steps**:
1. Log handler: snapshot the captured stderr under `x.serverMu` (as `assertServerLog` does), split on `\n`,
   skip a trailing empty line, and validate each line with `x.schemas("urn:agent-bus:contract:local.log-line:1", line)`.
   Fail with the 1-based line number only, never the line text.
2. Optional `events` member: for each `{event, min}` require at least `min` lines with that `event`.
3. Secret check: the `not_contains_vars` member (or the schema's name) uses `x.vars.texts` and
   `match.StderrNotContains`, exactly as `server_log_assert`.
4. Gap check: run the preflight over the slice-5 package and assert no CI vector reports a `harness:` reason
   (read `preflight.go` for the function that computes pending reasons; call it from the test).

**Files**: `slice5.go` (about 50 lines); `slice5_test.go` (all tests, about 250 lines).

**Validation**:
- a captured stderr of two valid lines passes; one with a non-JSON line fails with its line number; one
  containing a bound secret fails;
- `go test ./internal/contracttest/...` passes;
- the preflight test shows zero `harness:` reasons for slice-5 CI vectors.

## Acceptance

Runnable with only WP04 (and its predecessors WP01-WP03) merged; no step needs a WP outside `dependencies`
(the product binary is not needed: every test uses doubles or temp roots):

```sh
export GOTOOLCHAIN=go1.27.4
go build ./...
go vet ./...
go test ./internal/contracttest/...
go test -count=1 -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

## Definition of Done

- Every slice-5-only harness kind in the slice-5 `vector.schema.json` is registered from `slice5.go`'s
  `init()`, with strict arguments; a registry test fails if one is missing.
- Counter wait, snapshot/file inspection and log validation behave as above with value-free errors.
- No existing `run/*.go` file is edited.
- The preflight reports no harness gap for slice-5 CI vectors.
- Each subtask recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Name drift from WP01's schema**: T075 reads the schema first; the registry test pins it.
- **Unreachable executor internals** forcing an edit of an existing file: stop and report (it would be a
  sanctioned edit only after the lead agrees).
- **Flaky polling on slow CI runners**: 250 ms polling with a bounded timeout from the vector; never a fixed
  sleep.
- **Leaking a secret through an error message**: all errors are value-free; a test checks one case.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Diff `slice5.go`'s registered names and argument tags against the slice-5 `vector.schema.json`.
- Confirm no existing `internal/contracttest/run/*.go` file changed.
- Check that no error message, log or test output includes a bearer, a request value or an absolute path.
- Check that the counter wait uses the operator bearer through the normal HTTP path and respects `ctx`.
