---
work_package_id: WP01
title: Harness action registry
dependencies: []
requirement_refs:
- FR-008
- C-001
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 4c965af679c926435cb9fe49b09cd20444432e56
created_at: '2026-11-29T06:59:20.415365+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/registry.go
- internal/contracttest/run/registry_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/registry.go
- internal/contracttest/run/registry_test.go
- internal/contracttest/run/harness.go
- internal/contracttest/run/preflight.go
- internal/contracttest/run/run.go
- internal/contracttest/run/env.go
- internal/contracttest/run/preflight_test.go
- internal/contracttest/run/selftest_test.go
- internal/contracttest/run/testdata/pkg/**
- cmd/contract-test/run_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Harness action registry

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Replace the hard-coded harness `switch` in `internal/contracttest/run/harness.go` and the
hard-coded prefix list in `internal/contracttest/run/preflight.go` with one step-aware action
registry that both the executor and the preflight read. Add the three shared facilities every
wave-2 harness part needs (per-vector state and reverse-order teardown, waited bindings, secret
bindings), and move the tests that assume "relay" or "store" stay pending onto the rehearsal
action `rule_sweep_hold`. The refactor is behaviour-preserving: the frozen package's 54 pending
reasons are unchanged.

## Context

- **Why.** Six harness parts (WP02 relay, WP03 proxy, WP04 fake provider, WP05 provider double,
  WP06 store, WP09 stub support) would otherwise all edit `harness.go` and `preflight.go`
  (research.md R-02). With the registry each part adds its own new file and registers its
  actions from that file's `init`, lifting its own pending reasons without touching WP01's files
  (plan.md "Shared-file rule").
- **What depends on it.** WP02, WP03, WP04, WP05, WP06 and WP09 all depend on WP01; WP10 and
  WP11 depend on it transitively. Nobody but WP01 edits `harness.go`, `preflight.go`, `run.go`,
  `env.go` or the runner's existing self-test files (`preflight_test.go`, `selftest_test.go`,
  `cmd/contract-test/run_test.go`, `run/testdata/pkg/`).
- **What WP01 hands to wave 2** (plan.md, section of the same name):
  - a step-aware registry: a registration is `name`, `handler` and
    `supported(step, mode, goos) -> pending reason or ""`, where `step` is the decoded step
    (kind, action, args, CLI `signal`). `store` and `store_write` step kinds and the CLI
    `on: relay_reply` signal are routed through the same registry;
  - per-vector state `x.state(key, init)` and teardown `x.cleanup(fn)`;
  - waited bindings `x.vars.promise(name)` and secret bindings regardless of name;
  - pending-assuming tests rewritten to a rehearsal action, so they stay true after the parts
    land. Each later part adds its own preflight case in its own test file.
- **Measured baseline** (research.md R-01, plan.md Summary, `main` at d78849d): in managed mode
  on Linux the runner's own `Preflight` reports 54 vectors pending:
  `harness:relay` 20, `harness:relay_reset_count` 4, `harness:fake_provider` 12, `store` 12,
  `harness:provider_handover` 2, `harness:proxy_start` 1, `harness:rule_sweep_hold` 2,
  `harness:fault_injector` 1.
- **Current code to read first.** `run/preflight.go` (`Preflight`, `pendingSteps`,
  `fixtureChain`), `run/harness.go` (`runHarness`, `startBackground`, `joinBackground`,
  `bind`), `run/run.go` (`Run`, `runVector`, `executor`, `runSteps`, `runStep`), `run/env.go`
  (`variables`, `Lookup`, `commit`, `commitLocked`, `redact`, `seed`), `run/cli.go`
  (`signalArgs`, the `args.On != ""` refusal), `model/model.go` (`Step`, `Kind`).
- **Out of scope.** `rule_sweep_hold`, `fault_injector`, `reboot_client` and
  `attempt_files_assert` are not built by this mission (agent-bus#8); that is why they are safe
  rehearsal actions for tests that must stay pending. WP01 does not edit `run/cli.go` (WP02
  owns it); it only makes the preflight route the `relay_reply` signal through the registry.
- **Requirements.** FR-008 (pending only for rehearsals: the registry is the mechanism by which
  each part lifts its reason). C-001 (all code in `cmd/contract-test` and
  `internal/contracttest`; no product package edit).

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick a
  base branch.
- Implementation command:
  `spec-kitty agent action implement WP01 --agent codex --mission slice-1-harness-01M8JXNS`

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

WP01 touches no file under `docs/design/slice-1-contracts`.

### Subtask T001: Registry type and extension hook

**Purpose.** One place that says, for every step a vector can contain, whether the harness can
run it in this mode on this OS and, if so, how.

**Steps.**

1. Before changing any code, capture the baseline (needed by T006): on the unmodified branch
   base, run the current `Preflight` over every vector of `docs/design/slice-1-contracts`
   in `Managed` mode with `goos` `"linux"` and record `id -> reason` for each pending vector.
   A throwaway test or `go run` scratch program outside the repo is fine; do not commit the
   scratch program. Keep its output for the review evidence. It must show 54 entries.
2. Create `internal/contracttest/run/registry.go` with:
   - `type registration struct { name string; handler handlerFunc; supported func(step model.Step, mode Mode, goos string) string }`
     (a nil `supported` means "always supported"). Exported or unexported is your choice;
     wave-2 parts live in package `run`, so unexported is enough.
   - `type handlerFunc func(ctx context.Context, x *executor, step model.Step, original []byte, pointer string) error`.
   - `type registry struct { byName map[string]registration }` with `lookup(key string) (registration, bool)`.
   - Registry keys: a harness action is keyed by its action name (`server_start`,
     `background`, ...). Non-action entries use fixed keys: `store` and `store_write` for the
     two step kinds, `cli:relay_reply` for the CLI signal `on: relay_reply`, and
     `write_cli_state:programs` for the `programs` form of `write_cli_state`. Declare these
     keys as named constants so wave-2 parts register exactly the same strings.
   - A default-reason function used when a key is not registered:
     harness action `<name>` -> `harness:<name>`; `store` / `store_write` -> `store`;
     `cli:relay_reply` -> `harness:relay`; `write_cli_state:programs` -> `harness:fake_provider`.
     These are exactly today's strings; the T006 snapshot proves it.
3. Built-ins: a function `builtinRegistry() *registry` that returns a fresh registry holding
   only WP01's built-in actions (every action `runHarness` handles today: `server_start`,
   `server_stop`, `server_restart_after`, `wait_ready`, `server_log_assert`, `wait`,
   `set_time`, `read_file`, `write_file`, `make_dir`, `loosen_config_dir`, `set_cli_connect`,
   `replace_trust_root`, `write_cli_state`, `read_attempt`, `stderr_assert`, `heartbeat`,
   `heartbeat_stop`, `join_background`, `background`, `schedule`). Each built-in's `supported`
   carries today's rule from `pendingSteps`:
   - server actions: `managed-only` in `External` mode;
   - `write_file`, `make_dir`: `os:windows` on Windows when `args.mode` is present;
   - `write_cli_state`: when `args.programs` is present, the answer is the answer for key
     `write_cli_state:programs` (registered -> its `supported`; unregistered ->
     `harness:fake_provider`); otherwise supported;
   - `loosen_config_dir`: `os:windows` on Windows;
   - `background`, `schedule`: the reason of the first pending nested step (recursion through
     the same registry, see T002).
4. Extension hook: `func register(r registration)` appends to a package-level extension list.
   Wave-2 parts call it from their own file's `init`. `defaultRegistry()` returns
   `builtinRegistry()` plus every extension. Registering a name twice, or registering a
   built-in name, panics at init with a message naming the key (two parts claiming one key is a
   programming error, not a runtime condition).
5. Keep the registry small: no reflection, no plugin loading, no options struct. Aim for well
   under 200 non-test lines in `registry.go`.

**Files.** `internal/contracttest/run/registry.go` (new).

**Validation.** `go vet ./...`; `go build ./...`; the T006 tests
`TestRegistryDefaultReasons` and `TestRegistryDuplicatePanics`.

### Subtask T002: Executor and preflight read the registry

**Purpose.** Both sides consult the same table, so a registered action is never pending and
never "unknown" at execution, and an unregistered action is always pending.

**Steps.**

1. `run/preflight.go`: keep the exported signature
   `Preflight(chain []*model.Fixture, v *model.Vector, mode Mode, goos string) (string, bool)`;
   it now delegates to an unexported `preflightWith(reg *registry, chain, v, mode, goos)`
   using `defaultRegistry()`. Keep `NoTarget -> "no-target"` first, then fixture order (the
   chain as `fixtureChain` returns it), then vector order, then nested-step order inside
   `background` and `schedule`. `on_launch` stays unregistered (default reason
   `harness:on_launch`); if a later part registers it, its `supported` is responsible for its
   nested steps.
2. Per step kind in `pendingSteps` (rename freely):
   - `harness`: look up `step.Harness.Action`; unregistered -> default reason; registered ->
     its `supported(step, mode, goos)`.
   - `store`, `store_write`: look up the kind key; unregistered -> `store`.
   - `cli`: decode `signal` as today (`signalArgs`). With `on` empty and a signal present:
     `os:windows` on Windows (today's timed-signal rule, kept built-in). With `on` set: look up
     `cli:<on>`; for `relay_reply` unregistered -> `harness:relay`; any other unregistered `on`
     value -> `harness:<on>`.
   - `http` and steps without a sub-object: supported, as today.
3. `run/harness.go`: `runHarness` dispatches through `x.reg.lookup(step.Action)` and calls the
   handler; the old `switch` bodies move into built-in handler functions (same behaviour, same
   error strings). An unregistered action reaching execution (only possible when the caller
   skipped preflight, e.g. unit tests calling `runHarness` directly) still returns
   `unknown harness action`. Keep `background`/`schedule` argument validation and the
   `original` pointer handling exactly as today.
4. `run/run.go`: add `reg *registry` to `executor`; `runVector` sets it from the registry
   `Run` uses. `runStep` routes `step.Store` and `step.StoreWrite` to the handler registered
   under `store` / `store_write` (after substitution, like the other kinds); unregistered ->
   `unsupported step` (unreachable after preflight). Give `Run` an unexported sibling
   `runWithRegistry(ctx, pkg, opts, reg)` so tests can run with a test-only registry; `Run`
   calls it with `defaultRegistry()`. Do not add a registry field to the exported `Options`.
5. The CLI `relay_reply` signal: WP01 only routes the preflight decision. Execution lives in
   `run/cli.go`, which WP02 owns; WP02 will look up `cli:relay_reply` there. Do not edit
   `cli.go`. Write the key's contract (what WP02's handler receives) as a comment beside the
   constant in `registry.go`.
6. Behaviour must not drift: every existing test in `internal/contracttest/...` and
   `cmd/contract-test` passes unchanged except the cases T005 rewrites on purpose.

**Files.** `run/preflight.go`, `run/harness.go`, `run/run.go`.

**Validation.** `go test ./internal/contracttest/... ./cmd/contract-test/...` green;
`TestFrozenPendingSnapshot` (T006) green.

### Subtask T003: Per-vector state and reverse-order cleanup

**Purpose.** Wave-2 parts hold listeners, counters, provider instances and child processes per
vector, and must release them no matter how the vector ends (NFR-003 is proven in WP10 on top of
this).

**Steps.**

1. In `run/run.go` (or `registry.go`), add to `executor`:
   - `func (x *executor) state(key string, init func() any) any`: returns the one value stored
     under `key` for this vector, calling `init` exactly once on first use. Safe for concurrent
     use from background groups (mutex).
   - `func (x *executor) cleanup(fn func() error)`: registers a teardown.
2. In `runVector`, run all registered cleanups exactly once, in reverse registration order:
   - after the vector's steps and background groups have ended (`x.background.Wait()` and
     `x.stopHeartbeats()` already done), on success, failure and cancellation;
   - also on every early return after the executor exists (for example `setupTarget` failing);
   - before the workspace is closed and removed (`workspace.Close`, `os.RemoveAll(tmp)`), so a
     cleanup can still see files under `x.tmp`.
   Pick the `defer` placement that guarantees this ordering and say in a short comment why it
   is placed there (defers run last-in-first-out, and today `RemoveAll` is deferred first).
3. A cleanup error on an otherwise passing vector turns it `failed` with a value-free reason
   (`part cleanup failed`, passed through `x.vars.redact`). A cleanup error never hides an
   earlier step failure. A cleanup that panics is not your concern; do not add recover.
4. Every cleanup runs even when an earlier cleanup returned an error.
5. Cancellation: when the parent `ctx` is cancelled mid-step, the step fails with
   `execution canceled`, background groups end, and the cleanups still run before the
   workspace goes.

**Files.** `run/run.go` (and `run/registry.go` if you keep the helpers there).

**Validation.** `TestCleanupReverseOrder`, `TestCleanupRunsOnFailure`,
`TestCleanupRunsOnCancellation`, `TestCleanupErrorFailsPassingVector` (T006).

### Subtask T004: Waited bindings and secret bindings

**Purpose.** WP04 binds `<into>.intent`, `digest` and `nonce` only when the provider's
instructions notification arrives, possibly after the next step has started substituting
them; and the channel nonce is secret although its name may not match `match.IsSecretName`.

**Steps.**

1. In `run/env.go`, add `func (v *variables) promise(name string)`: marks `name` as future.
   A `Lookup` of a promised, not yet bound name blocks (without holding `v.mu`) until:
   - the name is committed (via `commit`, `commitLocked`, `commitSession` or `bindSecret`):
     return the value;
   - the promise is failed via `func (v *variables) fail(name, reason string)`: return an error
     carrying only `reason` (value-free; WP04 uses this for malformed instructions, R2-8);
   - the bound elapses: return `errors.New("variable not bound in time")`;
   - the vector is cancelled: return `errors.New("execution canceled")`.
2. The bound is 10 s. Hold it in a field on `variables` (for example `wait time.Duration`,
   set to `promiseWait = 10 * time.Second` by `seed`) so tests can shorten it; the constant
   itself stays 10 s and a test asserts that.
3. Cancellation: give `variables` the vector's done channel (set where `seed` is called, or a
   small setter called from `runVector`), and select on it while waiting.
4. A promised name is never minted: the promise check comes before the
   `match.IsSecretName` and `o.` minting branches in `Lookup`. Without this a promised secret
   name would silently get a random value, a false green.
5. Add `func (v *variables) bindSecret(name string, value any)` (and an executor helper
   `x.bindSecret`) that commits the value with `Secret: true` regardless of its name; `redact`
   then replaces it in every error, as it does for name-classified secrets.
6. Promising a name that is already bound is a no-op; binding a name that was never promised
   works as today.
7. Errors from `Lookup` reach the report through `matcherError`; check that the waited-binding
   errors keep their value-free text and do not carry the name's eventual value.

**Files.** `run/env.go`.

**Validation.** `TestPromiseResolvesAfterLookupStarts`, `TestPromiseTimesOut`,
`TestPromiseFailIsValueFree`, `TestPromiseCancelled`, `TestPromisedSecretNameNotMinted`,
`TestBindSecretRedacted` (T006).

### Subtask T005: Rewrite pending-assuming tests to the rehearsal action

**Purpose.** Several existing tests assert that relay, store, proxy or fake-provider steps are
pending. Each wave-2 part lifts one of those reasons, so the tests would break in another WP's
files. Move them to `rule_sweep_hold`, which this mission never builds.

**Steps.**

1. `run/testdata/pkg/vectors/managed.json`:
   - `static-pending`: replace the nested `{"action":"relay","args":{"mode":"partial_write"}}`
     inside the `background` group with `{"action":"rule_sweep_hold","args":{"hold":true}}`
     (the argument shape the frozen vectors use, e.g. `vectors/store.json` ~line 3711).
     It still proves nested-step order and that the first CLI step never ran.
   - `store-pending`: replace `{"store_write":{}}` with a top-level
     `{"harness":{"action":"rule_sweep_hold","args":{"hold":true}}}` and rename the vector id
     and title to `rehearsal-pending`. Keep the package at 14 vectors so
     `TestRunNoTarget` (`pending=14 total=14`) and `TestPendingHasNoSideEffects`
     (`report.Total != 14`) stay as they are.
2. `run/selftest_test.go` `TestPendingHasNoSideEffects`: `Only` becomes
   `static-pending`, `rehearsal-pending`; both expected reasons become
   `harness:rule_sweep_hold`. The marker-file check stays.
3. `cmd/contract-test/run_test.go` `TestRunPendingWithTarget`: `--only rehearsal-pending`; keep
   both the `--cli` and `--server https://bus.example.test:8443` subtests and the
   `Pending == 1 && Failed == 0` check; also assert the single result's reason is
   `harness:rule_sweep_hold`.
4. `run/preflight_test.go` `TestPreflight`: cases that exist to test order or nesting use
   rehearsal actions (`rule_sweep_hold`, `reboot_client`, `fault_injector`) instead of
   `relay`, `proxy_start`, `store`, `store_write`. Cases that exist to test a reason class
   (`store write` -> `store`, `relay signal` -> `harness:relay`, `programs` ->
   `harness:fake_provider`) move to `TestRegistryDefaultReasons` in `registry_test.go`, which
   calls `preflightWith(builtinRegistry(), ...)` so they stay true after wave 2. The case
   `unknown fails at execution` becomes `unknown is pending` expecting `harness:unknown`
   (the vector schema's action enum already rejects unknown actions at validation, so this is
   not a loss of honesty). Keep `no target first`, `signal windows`, `signal linux`,
   `file mode`, `managed only`, `launch`.
5. Check nothing else in the repo asserts a relay/store/proxy/provider pending reason:
   `grep -rn 'harness:relay\|"store"\|harness:proxy\|harness:fake_provider\|harness:provider' internal cmd`
   and list in the review evidence every hit and why it is safe.

**Files.** `run/testdata/pkg/vectors/managed.json`, `run/selftest_test.go`,
`run/preflight_test.go`, `cmd/contract-test/run_test.go`.

**Validation.** `go test ./internal/contracttest/run/ ./cmd/contract-test/` green; no remaining
test in WP01's files asserts a reason that a wave-2 part will lift, except through
`builtinRegistry()`.

### Subtask T006: Tests for the registry and the shared facilities

**Purpose.** Prove the refactor preserved behaviour and that the new facilities do what wave 2
will rely on.

**Steps.** Put these in `internal/contracttest/run/registry_test.go` (new):

1. `TestFrozenPendingSnapshot`: load `docs/design/slice-1-contracts` with `load.Load`
   (path built with `filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts")`),
   and for every vector of every suite compute the setup (`suite.Setup`, overridden by
   `v.Setup`), `fixtureChain`, then `preflightWith(builtinRegistry(), chain, v, Managed, "linux")`.
   Compare with an inline table `map[string]string` (vector id -> reason) of exactly the 54
   entries captured in T001 step 1. Fail on any missing, extra or changed entry, naming the id.
   Also assert the reason histogram equals the plan's table (20, 4, 12, 12, 2, 1, 2, 1).
   **Scoping (R2-3):** the snapshot uses `builtinRegistry()`, never `defaultRegistry()`, so
   it stays true after wave-2 parts register their actions from `init`; a comment above the
   test says so.
2. `TestDefaultRegistryLiftsRegistered`: a test-only registry built from `builtinRegistry()`
   plus a registration for `rule_sweep_hold` (via a test helper that adds to a given registry,
   not via the package-level `register`, so the default registry is not polluted). A vector
   whose only harness step is `rule_sweep_hold` is pending `harness:rule_sweep_hold` under
   `builtinRegistry()` and not pending under the test registry; the test registry's handler
   runs when the vector is executed with `runWithRegistry`.
3. `TestUnregisteredActionPending`: `{"harness":{"action":"not_registered"}}` in a fixture,
   in a vector and nested in `background` each give `harness:not_registered`.
4. `TestRegistryDefaultReasons`: under `builtinRegistry()`: `store` -> `store`,
   `store_write` -> `store`, CLI signal `on: relay_reply` -> `harness:relay` (also on Windows),
   `write_cli_state` with `programs` -> `harness:fake_provider`, plain `write_cli_state` -> "".
   Then register test entries for each key in a test registry and assert each becomes "" (or
   the test entry's own reason).
5. `TestRegistryDuplicatePanics`: adding the same key twice to one registry, and adding a
   built-in name, each panic with a message containing the key.
6. Cleanup tests, each driven through `runWithRegistry` over a small in-memory
   `model.Package` (or a synthetic vector file under `t.TempDir()`) and a managed target that
   needs no server (use the existing `fakeCLI` from `selftest_test.go` only if needed):
   - `TestCleanupReverseOrder`: a test action registers cleanups 1, 2, 3; observed order 3, 2, 1.
   - `TestCleanupRunsOnFailure`: a later step fails; every cleanup ran once.
   - `TestCleanupRunsOnCancellation`: a test action blocks on `ctx.Done()`; the test cancels the
     parent context; the vector reports `failed` with `execution canceled`; every cleanup ran
     once, and each cleanup observed that a file it created under `x.tmp` still existed (proves
     "before workspace removal"); after `Run` returns the workspace is gone.
   - `TestCleanupErrorFailsPassingVector`: a cleanup returning an error turns a passing vector
     `failed` with reason `part cleanup failed`; with an earlier step failure the step's reason
     is kept.
   - `TestStateOncePerVector`: `x.state("k", init)` from two steps and a background group
     calls `init` once and returns the same value; a second vector gets a fresh value.
7. Binding tests (shorten `wait` to about 200 ms in the test, never sleep-poll in a loop):
   - `TestPromiseResolvesAfterLookupStarts`: start `Lookup` in a goroutine, then `commit`;
     the lookup returns the committed value.
   - `TestPromiseTimesOut`: no commit; error text is exactly `variable not bound in time`.
   - `TestPromiseFailIsValueFree`: `fail(name, "instructions malformed")`; the error is that
     reason and does not contain a sentinel value later committed under the name.
   - `TestPromiseCancelled`: closing the done channel returns `execution canceled` well before
     the bound.
   - `TestPromisedSecretNameNotMinted`: promise a name for which `match.IsSecretName` is true;
     `Lookup` waits and times out instead of minting a random value.
   - `TestPromiseWaitIsTenSeconds`: the package constant equals `10 * time.Second`.
   - `TestBindSecretRedacted`: `bindSecret("plain.value", sentinel)`; an error message
     containing the sentinel passes through `redact` as `<secret>`; the same through a full
     vector run shows the sentinel absent from the `VectorResult.Reason`.
8. Run the timing-sensitive tests 3 times:
   `go test -count=3 -run 'Cleanup|Promise|State' ./internal/contracttest/run/`.

**Files.** `internal/contracttest/run/registry_test.go` (new).

**Validation.** All of the above pass; the negative self-test (see Definition of Done) is shown
failing.

## Acceptance criteria

- AC-1: `TestFrozenPendingSnapshot` loads the frozen package, runs
  `preflightWith(builtinRegistry(), ..., Managed, "linux")` on every vector and matches the
  inline 54-entry table exactly (id and reason); the histogram is `harness:relay` 20,
  `harness:relay_reset_count` 4, `harness:fake_provider` 12, `store` 12,
  `harness:provider_handover` 2, `harness:proxy_start` 1, `harness:rule_sweep_hold` 2,
  `harness:fault_injector` 1. Outcome: `passed`. The review evidence quotes the T001 step 1
  baseline output from the pre-refactor code, which equals the table.
- AC-2: Negative control for AC-1: changing one table entry (or one built-in `supported` rule,
  for example dropping the `programs` check) makes `TestFrozenPendingSnapshot` fail naming
  the affected id. Output quoted in review evidence, change reverted.
- AC-3 (post-plan round 2, lead ruling 2026-11-29: item 3, closed-item remark): the snapshot
  is scoped to the pre-extension registry: it calls `builtinRegistry()`, not
  `defaultRegistry()` or `Preflight`, and a code comment above the test states why. A reviewer
  can check that registering any extra action through `register` from a test file's `init`
  leaves `TestFrozenPendingSnapshot` green.
- AC-4: `TestUnregisteredActionPending`: an unregistered harness action in a fixture, a vector
  and nested inside `background` each yield pending reason `harness:not_registered`.
- AC-5: `TestDefaultRegistryLiftsRegistered`: `rule_sweep_hold` is pending
  `harness:rule_sweep_hold` under `builtinRegistry()`, not pending under a registry that
  registers it, and that registration's handler is executed by `runWithRegistry` (observed
  call count 1).
- AC-6: `TestRegistryDefaultReasons`: unregistered `store` and `store_write` -> `store`;
  CLI `on: relay_reply` -> `harness:relay`; `write_cli_state` with `programs` ->
  `harness:fake_provider`; each becomes not pending once its key is registered in a test
  registry.
- AC-7: `TestRegistryDuplicatePanics`: duplicate key and built-in override each panic with a
  message containing the key.
- AC-8: `TestPreflight` keeps fixture-then-vector-then-nested order using rehearsal actions:
  a fixture `rule_sweep_hold` and a vector `reboot_client` give `harness:rule_sweep_hold`;
  `no target first`, `signal windows` (`os:windows`), `signal linux` (""), `file mode`
  (`os:windows`), `managed only` (`managed-only`), `launch` (`harness:on_launch`) unchanged;
  `unknown is pending` gives `harness:unknown`.
- AC-9: `TestPendingHasNoSideEffects` reports `static-pending` and `rehearsal-pending` both
  `pending` with reason `harness:rule_sweep_hold`, and the marker file is absent;
  no-target run still totals 14.
- AC-10: `TestRunPendingWithTarget` (`--cli` and `--server` subtests) with
  `--only rehearsal-pending` exits 1 with `Pending == 1`, `Failed == 0`, reason
  `harness:rule_sweep_hold`. `TestRunNoTarget` still prints
  `passed=0 failed=0 pending=14 total=14`; `TestFrozenRunMatchesIndex` unchanged and green.
- AC-11: `TestCleanupReverseOrder` observes order 3, 2, 1; `TestCleanupRunsOnFailure` sees
  each cleanup run exactly once after a failing step.
- AC-12: `TestCleanupRunsOnCancellation`: parent context cancelled mid-step -> outcome `failed`
  with reason `execution canceled`; every cleanup ran exactly once; each saw its file under the
  workspace still present; after `Run` returns the workspace directory does not exist.
- AC-13: `TestCleanupErrorFailsPassingVector`: cleanup error on a passing vector -> `failed`,
  reason `part cleanup failed`; with an earlier failing step, that step's reason is reported.
- AC-14: `TestStateOncePerVector`: `init` called once per vector across steps and a background
  group; a second vector gets a fresh value.
- AC-15: `TestPromiseResolvesAfterLookupStarts` returns the committed value;
  `TestPromiseTimesOut` returns exactly `variable not bound in time`;
  `TestPromiseCancelled` returns `execution canceled` before the bound;
  `TestPromiseWaitIsTenSeconds` asserts the 10 s constant.
- AC-16: `TestPromiseFailIsValueFree`: the error equals the given reason and contains no
  sentinel value; `TestPromisedSecretNameNotMinted`: a promised secret-classified name times
  out instead of being minted.
- AC-17: `TestBindSecretRedacted`: a sentinel bound with `bindSecret` under a non-secret name
  is replaced by `<secret>` by `redact` and is absent from the `VectorResult.Reason` of a
  failing vector run.
- AC-18: Existing tests in `internal/contracttest/...` and `cmd/contract-test` pass without
  edits other than the T005 rewrites (reviewer checks `git diff --stat` touches only
  `owned_files`).
- AC-19: `runHarness` has no hard-coded action `switch` and `pendingSteps` has no hard-coded
  prefix list; both read the registry. `run/cli.go` is not modified.
- AC-20: Timing-sensitive tests pass 3 times in a row
  (`go test -count=3 -run 'Cleanup|Promise|State' ./internal/contracttest/run/`), output
  quoted in review evidence.

## Notes

- (post-plan round 2, lead ruling 2026-11-29: item 3, closed-item remark) The 54-reason
  snapshot must survive wave 2. It does so because it is built from `builtinRegistry()`, a
  fresh registry with only WP01's built-ins; parts register into the package-level extension
  list, which only `defaultRegistry()` reads. Tests that need an extra action build their own
  registry and never call `register` from a test `init`.
- Coordination for wave 2: each part registers from its own file's `init` with
  `register(registration{...})` and adds its own preflight case in its own test file. WP02
  registers `relay`, `relay_reset_count`, `relay_assert` and `cli:relay_reply` (and reads
  that key in `run/cli.go`); WP04 registers `fake_provider`, `fake_provider_assert`,
  `attach_restart`, `channel_candidate_assert` and `write_cli_state:programs`; WP06
  registers `store` and `store_write`; WP03 `proxy_start`, `proxy_assert`; WP05
  `provider_handover`, `provider_assert`. If a part needs a change in WP01's files after WP01
  has merged, it raises a change request; it does not edit them.
- WP04 relies on `promise`, `fail` and `bindSecret` (R2-8 needs the value-free failure path;
  R2-11 the secret nonce). WP02, WP03, WP04 rely on `state` and `cleanup`; WP10 proves
  process exit within 5 s on top of `cleanup` (NFR-003).
- `defaultRegistry()` may be computed once (after all `init`s have run) and cached; either
  way it must not be mutated by tests.

## Definition of Done

- `go vet ./...` clean.
- `go test ./...` green.
- Offline validation of both packages exits 0:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and
  `go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`.
- `go run ./cmd/hygiene` clean.
- Negative self-test shown failing against a wrong target: AC-2 (a deliberately wrong snapshot
  entry or built-in rule) with the failing output quoted in the review evidence, then reverted.
- Timing-sensitive self-tests run 3 times (AC-20), output quoted.
- All acceptance criteria AC-1 to AC-20 met.
- Every subtask recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`
  (T001 to T006; event-sourced, no checkboxes).

## Risks

- **Behaviour drift in the refactor.** Mitigated by the snapshot test generated from the
  pre-refactor code (AC-1) and the unchanged existing tests (AC-18).
- **Snapshot generated from the new code instead of the old.** That would make AC-1 a
  tautology. The review evidence must show the baseline captured before the first code change.
- **Cleanup ordering vs workspace removal.** `runVector` already stacks several defers;
  a wrong placement runs cleanups after `RemoveAll`. AC-12 checks the file is still present.
- **Deadlock in waited bindings.** Waiting while holding `variables.mu` would block every
  other binding. Release the lock while waiting; AC-15 exercises a concurrent commit.
- **Silent minting of a promised secret.** Covered by AC-16.
- **Registry growing into a framework.** Keep it a map and three functions; the lean rule
  caps the mission at 2,500 non-test lines.

## Reviewer Guidance

- Reviewer is Claude Sonnet. Lean rule: a finding is a blocker only if it is likely in normal
  use or is a data, secret or security failure. For this mission a false green (a test or
  check that can pass without exercising what it claims) counts as likely in normal use.
  Two review rounds per checkpoint.
- Check first: that the 54-entry table came from the pre-refactor code (evidence quoted), that
  it is evaluated with `builtinRegistry()` only, and that the histogram matches plan.md.
- Check the preflight and executor read the same registry (no second list of action names).
- Check the cleanup `defer` placement against `os.RemoveAll(tmp)` and `workspace.Close()`
  and that cancellation is really exercised (parent context cancelled, not a step error).
- Check `Lookup` waits without holding the mutex, checks promises before minting, and that no
  waited-binding error carries a value.
- Check `git diff --stat` stays inside `owned_files` and `run/cli.go` is untouched.
- Not blockers: naming of unexported identifiers, whether helpers live in `registry.go` or
  `run.go`, table formatting.
