# Implementation Plan: Slice 1 contract-test harness

**Branch**: `feat/slice-1-harness` | **Date**: 2026-11-29 | **Spec**: [spec.md](spec.md)
**Input**: Mission specification from `kitty-specs/slice-1-harness-01M8JXNS/spec.md`

## Summary

The contract-test runner (`cmd/contract-test`, `internal/contracttest`) already loads and
validates the frozen slice-1 package and runs HTTP, CLI and simple harness steps against a
managed or external target. Measured on `main` (d78849d) with the runner's own preflight,
54 vectors are pending even with a managed target:

| Pending reason (first blocker) | Vectors |
|---|---|
| `harness:relay` (modes) | 20 |
| `harness:relay_reset_count` | 4 (one is `ci: false`) |
| `harness:fake_provider` | 12 |
| `store` (`store` or `store_write` step) | 12 |
| `harness:provider_handover` | 2 |
| `harness:proxy_start` | 1 |
| `harness:rule_sweep_hold` | 2 (both `ci: false`) |
| `harness:fault_injector` | 1 (`ci: false`) |

50 are CI vectors; 4 are `ci: false` (`rh-power-loss`, `rh-durable-publication`,
`lx-expired-before-sweep`, `st-request-expiry`) and stay pending (spec, Assumptions);
their rehearsal actions are tracked as agent-bus#8.

The approach: first make harness actions pluggable (an action registry that both the
executor and the preflight read), so each harness part lands in its own files and lifts
its own pending reasons without touching the others. Then build the parts in parallel,
each with a negative self-test and its own synthetic test package; separately land the
C17, C15 and N-note contract work; finally an integration WP runs the whole frozen
package against the test-tree stub server and proves SC-001.

## Technical Context

**Language/Version**: Go (version from `go.mod`), standard library first.
**Primary Dependencies**: standard library; `go.etcd.io/bbolt` (already in `go.mod` since
worker B's store reader merged to `main` at 94392db), reached in production code only
through `internal/storage/stoppedstore` and its `internal/storage/keylayout` codec. Test
code may use bbolt directly to create a store file. No new module (NFR-005).
**Storage**: the target's `<root>/store.db` (bbolt), read and written only while the
server is stopped, only through the store-reader seam.
**Testing**: `go test ./...` (colocated `_test.go`), `go vet ./...`, offline
`go run ./cmd/contract-test validate docs/design/slice-1-contracts`, plus managed runs of
`contract-test run --cli <binary>` against the test-tree stub. CI on Linux, macOS and
Windows (existing workflows).
**Target Platform**: Linux is the conformance platform for slice 1. macOS and Windows must
build and pass unit tests; platform limits keep their `os:windows` pending reason.
**Project Type**: single Go module.
**Performance Goals**: suite under 5 minutes; harness self-tests add at most 90 s (NFR-001).
**Constraints**: no product-package edits (C-001); stub never ships (C-004); no secret in
any report (NFR-002); no leaked child processes (NFR-003); public-repo hygiene (C-005).
**Scale/Scope**: 213 vectors, 7 harness parts, 11 WPs, under 2,500 new non-test lines (NFR-004).

## Charter Check

| Charter rule | How this plan meets it |
|---|---|
| P2 Contracts first | The harness implements the frozen README; C17 tightens the contract only through recorded contract changes (C-003). |
| P3 One writer per piece of state | The harness never opens the store while the server runs; the store package owns the format, the harness only uses the seam. |
| P6 Honest results | `pending` stays distinct from `failed`; every part has a negative self-test (FR-009) so a pass means something. |
| P8 Deep modules, small surfaces | One registry interface for harness actions; one seam to the store. |
| P11 Least privilege, secrets | Existing redaction is extended to every new part (NFR-002). |
| P12 Few dependencies | No new module (NFR-005). |
| Public-repo hygiene | Placeholders only; hygiene check before every push. |
| Review rule and lean rule | Per-WP review by the other vendor at the implementer's tier or higher; findings are blockers only if likely in normal use or a data, secret or security failure; two rounds per checkpoint. |

No violations. Gate passes; re-checked after Phase 1 (unchanged).

## Engineering Alignment (inputs applied)

1. **Pending target.** All CI vectors; the 4 `ci: false` stay pending (spec Assumptions).
2. **No fake terminal.** No slice-1 vector needs one; the terminal backend is slice 4.
3. **Store-reader seam** (agreed with worker B, amended 2026-11-29; see
   [contracts/store-reader-seam.md](contracts/store-reader-seam.md)). Package
   `internal/storage/stoppedstore`, owned by worker B and merged to `main` (94392db);
   its key codec, including `PartKind`, lives in `internal/storage/keylayout`. This
   mission never edits either package. WP06 builds the real bbolt adapter
   (`run/storeseam_bbolt.go`) directly, behind a local interface in
   `internal/contracttest/run`; an in-memory fake behind the same interface serves unit
   tests only, and the real adapter is proven against a real store file (see WP06). The
   harness keeps: `where`/`key_parts` matching (null = any part,
   matched by the harness itself; never pass null or `""` to `EncodeKey`), `unix_ms:`
   substitution, schema checks on `Raw`, RFC 8785 canonicalisation of a `store_write`
   `record` (`raw_text` passed through verbatim), the record comparison rules, and waiting
   for the server process to exit after `server_stop` before `Open`. Vector key parts
   are normalised by `keylayout.Layout` before comparison: a `PartUint64` part from the
   vector (a `json.Number` from `unix_ms:` or a JSON integer) is converted to `uint64`
   and compared with the `uint64` that `Scan` returns. The store root must resolve
   inside the vector workspace; anything else fails the step.
4. **C17 success status source.** The semantic check reads each operation's `ok` status
   from the Transport table in the `surfaces.md` of the package under validation (the one
   normative source today), so no new contract field is needed. The status rule applies
   only to HTTP steps whose expected `code` is `"ok"`. A package without a Transport table
   gets no status check; the slice-1 test pins the parsed table to all 28 HTTP routes (a
   missing slice-1 mapping fails that test), the deferred package's own table covers its
   moved routes, and the synthetic validator package gets a small table of its own.
5. **N3** is fixed by documentation: `fake_provider_assert` checks the provider started by
   the most recent `fake_provider` action, which is exactly the order
   `cl-install-conversation` uses. No vector change.
6. **C15 list location.** The frozen id list is test data of the `gates` package
   (`internal/contracttest/gates/testdata/frozen-vector-ids.txt`), not a new contract
   file, so adding it is not a contract change.

## Project Structure

### Documentation (this mission)

```
kitty-specs/slice-1-harness-01M8JXNS/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   └── store-reader-seam.md
├── checklists/requirements.md
└── tasks.md              # /spec-kitty.tasks output, not created here
```

### Source Code (repository root)

```
cmd/contract-test/              # CLI; main.go gains the fake-provider entry (WP04)
internal/contracttest/
├── run/                        # executor, preflight and harness parts
│   ├── registry.go             # WP01: action registry read by executor and preflight
│   ├── relay.go                # WP02
│   ├── proxy.go                # WP03
│   ├── provider.go             # WP04: fake_provider actions, attach_restart
│   ├── double.go               # WP05: provider double
│   ├── store.go, storeseam.go  # WP06: store steps and the seam interface
│   └── testdata/               # stubtarget/ (WP09) and one synthetic package per part
├── fakeprovider/               # WP04: the fake provider program (MCP on stdio)
├── validate/                   # WP07: C17 checks
└── gates/                      # WP08: C15 frozen id test
docs/design/slice-1-contracts/  # WP07 (envelope schema, vector fixes), WP08 (README, freeze.md, one vector note)
```

**Structure Decision**: everything stays in the two runner trees, plus contract-package
documents. Product packages are read through the seam only.

## Work package split (input for /spec-kitty.tasks)

### Shared-file rule

Each file has exactly one owning WP. Harness parts add **new** files and register their
actions in their own file's `init` through WP01's registry; nobody but WP01 edits
`harness.go`, `preflight.go`, `run.go`, `env.go` or the runner's existing self-test
files. Any other change needed in a file another WP owns goes to that WP as a change
request, or waits for WP10.

### What WP01 hands to wave 2

So the parts can land in parallel without editing WP01's files, WP01 provides:

- **Step-aware registry.** A registration is `name`, `handler` and
  `supported(step, mode, goos) -> pending reason or ""`, where `step` is the decoded
  step (kind, action, args, CLI `signal`). This keeps today's distinctions: plain
  `write_cli_state` versus its `programs` form, a timed CLI signal versus
  `on: relay_reply`, and file operations with an explicit `mode` on Windows. `store` and
  `store_write` step kinds and the CLI `relay_reply` signal are routed through the same
  registry. Preflight keeps fixture order, then vector order, then nested-step order
  (`background`, `schedule`, `on_launch`).
- **Per-vector state and teardown.** `x.state(key, init)` returns one per-vector value per
  key (listeners, counters, provider instances, child processes), and `x.cleanup(fn)`
  registers a teardown that runs in reverse order when the vector ends, on success,
  failure and cancellation, before the workspace is removed.
- **Waited bindings.** A part may declare a variable as future (`x.vars.promise(name)`)
  and fulfil it later; a substitution naming it waits up to a bounded time (10 s) and then
  fails with a value-free reason. A part may bind a value as secret regardless of its name.
- **Test fixtures that stay pending.** The existing tests that assume relay or store stay
  pending (`preflight_test.go`, `selftest_test.go` `TestPendingHasNoSideEffects`,
  `cmd/contract-test/run_test.go` `TestRunPendingWithTarget`, `run/testdata/pkg`) are
  changed to use a rehearsal action (`rule_sweep_hold`), so they stay true after the parts
  land. Each part's WP adds its own preflight case.

### WP table

| WP | Title | Scope (one line) | Owned files | Depends on | Reqs |
|---|---|---|---|---|---|
| WP01 | Harness action registry | The step-aware registry, per-vector state and teardown, waited and secret bindings, and the pending-test rewrite above; behaviour-preserving (the frozen package's 54 pending reasons unchanged, by a table test), plus tests that an unregistered action is pending, a registered one is not, and a cleanup runs on cancellation. | `run/registry.go` (new), `run/harness.go`, `run/preflight.go`, `run/run.go`, `run/env.go`, `run/preflight_test.go`, `run/registry_test.go` (new), `run/selftest_test.go`, `run/testdata/pkg/`, `cmd/contract-test/run_test.go` | none | FR-008 |
| WP02 | Fault-injecting relay | TLS relay on the listener already bound at setup, loading the bus root's server certificate and key on its first handshake (the root fixture creates them after setup) and verifying the upstream against the trust root and the fixture origin; with no rule armed, and always in external mode, it stays a pass-through, and the relay modes report `managed-only` in external mode. All six modes with `match`/`times`; `partial_write` decodes the request head to match, then counts `after_bytes` from the first body byte and forwards nothing. Request counting with `relay_reset_count`/`relay_assert`; `signal` with `on: relay_reply`. Part errors carry no request or reply bytes. Self-tests in pairs: a positive control where the upstream server records the commit and the client sees EOF without the reply (`drop_reply`), and the upstream count is 0 for the first `partial_write` attempt and 1 after the replay; then the negative cases (a CLI that reports success after a real `drop_reply` fails; a wrong count fails). | `run/relay.go` (new), `run/relay_test.go` (new), `run/target.go` (relay start only), `run/cli.go` (relay-reply signal), `run/testdata/relaypkg/` (new) | WP01 | FR-001, FR-002, FR-009 |
| WP03 | CONNECT proxy | `proxy_start` (binds the URL) and `proxy_assert` (connection count). Positive control: a real CONNECT through the proxy is observed and `proxy_assert` with 1 passes; then `proxy_assert` with 2 fails. | `run/proxy.go` (new), `run/proxy_test.go` (new), `run/testdata/proxypkg/` (new) | WP01 | FR-003, FR-009 |
| WP04 | Fake provider program and attach lifecycle | The fake provider program (version report, login probe for `logged_out`, `--mcp-config`, MCP `initialize` and `notifications/initialized`, channel modes, notification recording), started from the contract-test executable through a hidden entry. It records three events per instance: configuration read, handshake done, notification received. `fake_provider` returns at handshake; `<into>.conv` is bound at configuration and `<into>.intent`/`digest`/`nonce` are promised and bound when the instructions notification arrives (bounded wait, WP01). The nonce is bound secret. Before launching attach, it checks that the configured `command` is the same file as the `--cli` binary under test, and runs that binary directly with the actor's isolated environment; a different executable fails the step. `fake_provider_assert` (most recent provider, N3) checks menu metadata and the acknowledgement command against the recorded notification; `attach_restart`; `write_cli_state` `programs`. Retained-nonce and confirmation-file checks (freeze limits): `read_attempt` gains optional `channel_nonce` (compare with `local.channel_nonce`), and a new `channel_candidate_assert` (`actor`, `conversation`, `nonce`) checks the owner-only candidate file after the replay; both added to `rec-ack-nonce-lost` as recorded contract changes. Self-tests: missing menu command fails; assert against the second of two providers; a different `command` executable fails; wrong nonce and missing candidate file each fail; a sentinel nonce never appears in text or JSON reports, including on a failure before binding. Provider self-tests build the real contract-test binary in `TestMain` and inject it as the launcher. | `internal/contracttest/fakeprovider/` (new), `run/provider.go` (new), `run/provider_test.go` (new), `run/files.go` (programs and `read_attempt` nonce only), `cmd/contract-test/main.go` (hidden entry), `run/testdata/providerpkg/` (new), `docs/design/slice-1-contracts/schemas/vector.schema.json` (the two argument changes), `docs/design/slice-1-contracts/vectors/cli-recovery.json` (`rec-ack-nonce-lost` only) | WP01 | FR-004, FR-009, FR-016 (behaviour), NFR-002 |
| WP05 | Provider double | In-process double: dedup by effect key, `dedup: false`, `result: failed` with a failure receipt, per-key counts; `provider_handover`, `provider_assert`. Self-tests: two handovers of one key with `dedup` on give one effect and `accepted` then a duplicate answer, and with `dedup: false` give two effects; a duplicate answered `accepted` fails. | `run/double.go` (new), `run/double_test.go` (new), `run/testdata/doublepkg/` (new) | WP01 | FR-005, FR-009 |
| WP06 | Stopped-store access | `store` (`where`, `key_parts` with null = any and numeric parts normalised by `KeyLayout`, `count`, body-rule comparison in key order, family-schema check) and `store_write` (`record` as RFC 8785, `raw_text` verbatim and never schema-checked, `schema_valid`) through a local `storeAccess` interface, with the real bbolt adapter over `stoppedstore` and an in-memory fake for unit tests; wait for server exit before open; the store root must be inside the vector workspace. Self-tests against a real store file created with bbolt in the workspace: write, close, reopen read-only, read back; a `raw_text` write survives byte for byte through reopen; an exact `unix_ms:` deadline key matches and the adjacent millisecond does not; wrong count, wrong value and schema-invalid record each fail at the store step. | `run/store.go` (new), `run/storeseam.go` (new), `run/storeseam_bbolt.go` (new), `run/store_test.go` (new), `run/testdata/storepkg/` (new) | WP01 | FR-006, FR-009 |
| WP07 | C17 envelope and catalogue checks | `replayed` const `true`; `retry_after_seconds` allowed only when `code` is `busy`; semantic check of each operation's single `ok` HTTP status from the Transport table of the package under validation, applied only to HTTP `code == "ok"`; slice-1 test pins all 28 routes; small Transport table added to the synthetic validator package; seeded-defect tests; fix and list any exposed vector (contract changes, reasons, told to the lead). | `docs/design/slice-1-contracts/schemas/envelope.schema.json`, `internal/contracttest/validate/semantic.go`, `internal/contracttest/validate/transport.go` (new), `internal/contracttest/validate/validate_test.go`, `internal/contracttest/validate/testdata/base/` (Transport table), any vector file a fix needs (except `cli-join.json` and `cli-recovery.json`) | none | FR-011, FR-012, FR-013 |
| WP08 | C15 frozen ids and notes N2, N3, N5 | Committed frozen id list (213) and a gates test that fails on any difference, with two temp-copy controls: a vector and its row removed together, and a same-count rename that must name both ids; README text for N2 and N3 and the README rows for WP04's `read_attempt` `channel_nonce` and `channel_candidate_assert`; the `cli-join` note (N5); OI-57: a source-confirmed specific retirement reason, or an explicit recorded deferral if no source confirms one; the freeze.md C17 row marked resolved only after WP07 has merged. | `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (new), `internal/contracttest/gates/frozen_ids_test.go` (new), `docs/design/slice-1-contracts/README.md`, `docs/design/slice-1-contracts/freeze.md`, `docs/design/slice-1-contracts/vectors/cli-join.json` (note text only) | WP07 (C17 row only) | FR-014, FR-015, FR-016 (text), FR-017 |
| WP09 | Stub server, HTTP client and heartbeat self-tests | Test-only stub target under `testdata` (TLS, `controller configure`/`run`, health, `install configure` account-only form, a bbolt `store.db` under the root). It must pass, by id, the `root` fixture and the root-based frozen vectors `cl-install-tuple` and `cl-run` (a swap to another `cli-local` vector is recorded with its reason). Check the HTTP client and heartbeats against the README and close gaps. Self-tests in pairs: a heartbeat keeps a lease live past its expiry until `heartbeat_stop`, then the lease expires and the vector fails; a right status passes and a wrong status fails. | `run/testdata/stubtarget/` (new), `run/stub_test.go` (new), `run/http.go`, `run/heartbeat.go`, `run/http_selftest_test.go` (new) | WP01 | FR-007, FR-009, FR-010 |
| WP10 | Integration and conformance count | Managed run of the whole frozen package against the stub, graded by id and outcome from the JSON report: zero harness-pending CI vectors, exactly the 4 `ci: false` pending (Linux; other hosts check only that no CI vector is harness-pending), and the WP09 pass set passed. Four synthetic root-based copies of the two-part vectors (`attach-wrong-nonce`, `attach-readiness-timing`, `attach-last-notified`: provider and store; `rec-attach-rotation-lost`: provider and relay) each pass against the stub, and a control for each fails at its second part's step pointer. A managed store vector against the stub: `server_stop`, `store_write`, `store`, `server_start`, `server_stop`, `store` (reopen) passes, and a wrong value fails at the store step. Leak check (NFR-003): provider and attach processes are seen to start and are gone within 5 s, on a passing and on a failing vector. Redaction check across parts on text and JSON reports. `run/doc.go` update; measured line counts (NFR-004). | `run/conformance_test.go` (new), `run/leak_selftest_test.go` (new), `run/redact_selftest_test.go` (new), `run/testdata/twopartpkg/` (new), `run/testdata/stubtarget/attach.go` (new: the minimal `attach` the synthetic vectors need), `run/doc.go` | WP02, WP03, WP04, WP05, WP06, WP09 | FR-008, SC-001, NFR-002, NFR-003, NFR-004 |
| WP11 | Shared bearer-store concurrency check | The freeze's phase-4 limit: one synthetic vector package where two `background` groups run continuity rejoins for one actor in two conversations sharing one bearer store, then `join_background`, then an authenticated read with each conversation's replacement bearer. Graded against mission A's binary at the SC-006 hand-in (frozen `team_cli` chain). Self-test against the stub on a root-setup copy: the stub records that the two processes overlapped and passes; a stub mode that writes the bearer store without its lock (lost update) fails at the second authentication. | `run/testdata/bearerpkg/` (new), `run/bearer_selftest_test.go` (new), `run/testdata/stubtarget/bearers.go` (new) | WP01, WP09 | freeze limit; FR-009 |

### Waves

- **Wave 1 (parallel):** WP01, WP07; then WP08 (its C17 row waits for WP07; the rest of
  WP08 can be written in parallel and lands after WP07).
- **Wave 2 (parallel, after WP01):** WP02, WP03, WP04, WP05, WP06, WP09. WP08 writes the
  README rows for WP04's two new arguments from this plan's text; the mission does not
  merge until both have landed.
- **Wave 3:** WP10 and WP11 (parallel).

WP03 and WP05 are small; they stay separate WPs so each review covers one part.

### Per-WP gate

`go vet ./...`, `go test ./...`, offline validation of both packages, the hygiene check,
and the WP's negative self-test shown failing against a wrong target (its output quoted in
the WP's review evidence). Contract changes (WP07, WP08) are listed with a reason each.

### Running against mission A's binary

After merge and once mission A's binary exists, the runner runs on the Linux test machine
against it; pass, fail and pending counts, with a reason for each pending vector, go to
worker B and the lead (SC-006), together with WP11's bearer-store concurrency package run
against the same binary. This is a hand-in step, not a WP.

## Implementation Concern Map

### IC-01 — Pluggable harness actions

- **Purpose**: let each harness part register its actions and lift its own pending
  reasons without shared edits.
- **Relevant requirements**: FR-008
- **Affected surfaces**: `internal/contracttest/run/` executor and preflight
- **Sequencing/depends-on**: none
- **Risks**: behaviour drift in the refactor; guarded by the existing run tests and a
  preflight table test over the frozen package (the same 54 reasons before any part lands).

### IC-02 — Network fault and proxy parts

- **Purpose**: relay fault modes, counts, relay-triggered signals and the CONNECT proxy.
- **Relevant requirements**: FR-001, FR-002, FR-003
- **Affected surfaces**: `run/relay.go`, `run/proxy.go`, `run/target.go`, `run/cli.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: timing flakiness in `hold_reply` and `relay_reply` signals; use events, not sleeps.

### IC-03 — Provider side

- **Purpose**: the fake provider program, attach lifecycle and the provider double.
- **Relevant requirements**: FR-004, FR-005, FR-016
- **Affected surfaces**: `internal/contracttest/fakeprovider/`, `run/provider.go`, `run/double.go`, `cmd/contract-test/main.go`
- **Sequencing/depends-on**: IC-01
- **Risks**: the largest part (MCP framing, child processes); leaked processes (NFR-003);
  event ordering (menu before instructions, nonce used in the next step), handled by the
  three recorded events and waited bindings; launching a program other than the binary
  under test, refused before launch.

### IC-04 — Stopped-store access

- **Purpose**: `store` and `store_write` steps over the agreed seam.
- **Relevant requirements**: FR-006
- **Affected surfaces**: `run/store.go`, `run/storeseam*.go`
- **Sequencing/depends-on**: IC-01 (worker B's seam is on `main`)
- **Risks**: a fake hiding a real-store difference (key part types, raw bytes); closed by
  self-tests on a real store file and WP10's managed store vector.

### IC-05 — Contract tightening and freeze notes

- **Purpose**: C17, C15, N2, N3, N5.
- **Relevant requirements**: FR-011 to FR-017
- **Affected surfaces**: envelope schema, `validate/`, `gates/`, README, freeze.md, `cli-join.json`
- **Sequencing/depends-on**: none
- **Risks**: a frozen vector exposed by C17; handled as a recorded contract change.

### IC-06 — Stub target and conformance proof

- **Purpose**: exercise the harness before the product exists and prove SC-001.
- **Relevant requirements**: FR-007, FR-010, SC-001
- **Affected surfaces**: `run/testdata/stubtarget/`, `run/conformance_test.go`
- **Sequencing/depends-on**: IC-01 to IC-04
- **Risks**: the stub growing into a second product; capped at the `root` fixture, two
  named `cli-local` vectors, and the minimal `attach` and bearer-store behaviour the
  synthetic two-part and concurrency vectors need.

## Risks

| Risk | Handling |
|---|---|
| Worker B's seam | Merged to `main` (94392db); WP06 builds the real adapter and proves it on a real store file; WP10's managed store vector proves stop, write, read and reopen end to end. |
| C17 exposes a frozen vector | Fix in WP07 with a reason; tell the lead (C-003). The pre-scan found none. |
| Count discrepancy with the brief (2 vs 4 `ci: false`) | Reported to the lead; the plan targets the 4. |
| Flaky timing in relay and attach tests | Event-driven waits; the per-WP gate runs the self-tests 3 times. |
| Lean rule | Parts implement only the modes and arguments the frozen vectors use. |
| Suite time (NFR-001) | The 209 CI vectors hold 317 s of top-level `wait` steps when all pass; the 5-minute budget applies to `go test ./...` (the stub fails most vectors in setup), not to a run against the real binary. |

## Post-plan review disposition (2026-11-29)

Reviewer: Codex, model gpt-6.2-astra, reasoning max, 2026-11-29 (14 blockers, 3 notes).
Each finding was checked against the cited code and vectors before folding, and graded
by the charter lean rule. For this mission a false green (a part or check that can pass
without exercising what it claims) counts as likely in normal use.

| # | Finding | Disposition | Change or reason |
|---|---|---|---|
| 1 | Stub can fail in `team` setup and still satisfy the conformance count | Kept blocker (false green) | WP09 stub pinned to pass `root`, `cl-install-tuple`, `cl-run` by id; WP10 grades by id and adds four root-based two-part copies, each with a control failing at its second part. |
| 2 | Store preflight can lift with only the fake | Kept blocker (false green) | Seam merged (94392db); WP06 builds the real adapter and tests it on a real store file; WP10 adds a managed stop, write, read, reopen vector with a wrong-value control. |
| 3 | `supported(mode, goos)` too coarse; existing tests pin relay/store as pending | Kept blocker (breaks in normal use) | WP01 registry is step-aware with fixture and nested order kept; WP01 rewrites the pending-test cases to a rehearsal action and owns those test files. |
| 4 | No home for per-vector part state and teardown | Kept blocker (leaks, shared-file conflicts) | WP01 provides `x.state` and `x.cleanup` (reverse order, also on cancellation); WP10 observes provider and attach exit within 5 s on pass and fail. |
| 5 | Relay starts before the root fixture creates the server key; external callers lack it | Kept blocker (every relay vector fails) | WP02 loads the certificate on first handshake, verifies upstream, stays pass-through with no rule armed and in external mode; relay modes are `managed-only` externally. |
| 6 | `partial_write` byte boundary versus request matching | Downgraded to note | The vector's replay expectation already tells forward from not-forwarded; the plan sets the boundary (count from the first body byte) and WP02 adds an upstream-count control. |
| 7 | Negative self-tests pass with a broken part | Kept blocker (false green) | Paired positive controls in WP02 (commit then EOF), WP03 (real CONNECT), WP05 (two handovers per dedup setting), WP09 (lease held until heartbeat stop). |
| 8 | Provider event ordering deadlocks or races | Kept blocker (normal use) | WP04 records configuration, handshake and notification events; `fake_provider` returns at handshake; notification bindings are promised and waited for (WP01). |
| 9 | Wake `command` not checked against the binary under test | Kept blocker (false green, security) | WP04 checks the command is the same file as `--cli` before launch, runs it directly in the actor's environment, and a different executable fails. |
| 10 | Retained-nonce and confirmation-file checks have no step | Kept blocker (false green on a freeze limit) | WP04 adds `read_attempt` `channel_nonce` and `channel_candidate_assert` to `rec-ack-nonce-lost` (recorded contract change); WP08 writes the README rows; wrong-value and missing-file controls. |
| 11 | Notification nonce not classified secret; pre-binding errors may carry raw output | Kept blocker (secret leak) | WP04 binds the nonce secret at capture; part errors are value-free; WP10 sentinel test on text and JSON reports, including a failure before binding; NFR-002 names the channel nonce. |
| 12 | Shared bearer-store concurrency check unowned | Kept blocker (data loss) | New WP11: synthetic overlapping-rejoin package, graded against mission A's binary at hand-in; stub self-test with an overlap check and a lost-update control. |
| 13 | Key part types differ between real store and vectors; raw records must survive | Kept blocker (store vectors fail in normal use) | WP06 normalises vector parts by `KeyLayout`, tests an exact deadline and the adjacent millisecond, and proves `raw_text` writes survive byte for byte through reopen. |
| 14 | Global 28-route table breaks other packages; silent skip keeps the false green | Kept blocker (breaks callers, false green) | WP07 loads the table from the package under validation, applies it only to HTTP `code == "ok"`, pins all 28 slice-1 routes in a test, and gives the synthetic package a small table. |
| 15 | `os.Executable()` is the test binary; platform pending differs | Note | Document: provider self-tests build and inject the contract-test binary; the exact four-pending assertion runs on Linux only (WP04, WP10). |
| 16 | Delete-with-row trips a count check; OI-57 reason unsourced; C17 row before WP07 | Note | WP08 adds a same-count rename control, records a sourced OI-57 reason or an explicit deferral, and marks C17 resolved only after WP07. |
| 17 | Managed run exits 1 by design; 317 s of waits | Note | Document in quickstart: build the stub, grade the JSON by id and outcome; the 5-minute budget applies to the test suite, not the real-target run. |

No finding was rejected. Out of scope as before: no fake terminal; `rule_sweep_hold`,
`fault_injector`, `reboot_client` and `attempt_files_assert` are not built, and the four
`ci: false` vectors stay pending (agent-bus#8).

### Post-plan round 2 (lead ruling 2026-11-29)

Reviewer: Codex, model gpt-6.2-astra, reasoning max, 2026-11-29 (round 2 of 2; verdict
Revise: 8 round-1 items still open, 4 new findings). The review cap is reached, so there is
no round 3. Lead ruling: every still-open and new finding becomes an acceptance criterion
on the owning WP, because each is a false-green path, except the two items marked note.

| Item | Round-2 finding | Lands as | Where |
|---|---|---|---|
| 1 | Rotation copy reaches incarnation 2 even if the reply gets through | Criterion | WP10: the copy requires evidence that the restarted attach's join committed upstream and its reply was dropped; a control where the reply gets through fails |
| 2 | WP10 reads back only the runner's own writes | Criterion | WP09 seeds a known record in the stub's `store.db` and reports it on each start; WP10 reads it after stop, updates it, and the restarted stub reports the update; wrong-value control fails |
| 6 | `partial_write` passes if the relay drains the body | Criterion | WP02: paced client; the relay closes at `after_bytes` while the rest is withheld; a draining relay fails |
| 8 | `consent_pending` never handshakes | Criterion | WP04: return on configuration read in that mode, immediately for mode-only setup; instruction text validated on receipt before the nonce promise is released |
| 9 | Identity check misses `consent_pending` configurations | Criterion | WP04: identity checked at each accepted configuration and on `attach_restart`; wrong-command control in pending mode |
| 10 | Candidate written in the uncertain attempt satisfies the check | Criterion | WP04: `channel_candidate_assert` checks absence before replay, then nonce and owner-only mode after; control CLI that skips the replay write fails |
| 12 | Only the stub proves rejoin overlap | Criterion | WP11: the package requires observed overlap in the mission-A run (serialised control fails) and authenticates each rotated session from a fresh CLI process with the same actor home |
| 13 | Migration literals are already canonical | Criterion | WP06: noncanonical `raw_text` control, reopened bytes equal the original input |
| 15 | `cl-run` expects `os:windows` on Windows | Criterion in WP09 (the stub self-test runs `cl-run` in Windows CI); note in WP04 and WP10 | Slice 1 supports Linux only |
| New | Report coverage: `root` has no row; omitted CI vectors can be missed | Criterion | WP10 (all 213 ids exactly once, 209 CI graded, 4 named rehearsals pending on Linux, `root` inferred from named passes); WP09 (graded ids appear once, `root` inferred) |
| New | Relay counter stuck at zero passes | Criterion | WP02: several unarmed requests over one managed TLS connection, exact count after reset |
| New | Global double counter; failure receipt never bound | Criterion | WP05: two interleaved keys with per-key counts; the failure receipt is consumed by a later step |
| New | `store.db` symlink can redirect a write | Note | WP06: the harness opens stores only under temp roots it created; WP06 refuses a root outside the harness temp area |
| 3 (closed) | Remark: keep the 54-reason snapshot to the pre-extension registry | Note | WP01 |

Coordination rules added at tasks (lead, 2026-11-29): only the four approved contract
changes may touch `docs/design/slice-1-contracts` (vector schema arguments with README
rows; C17 schema and status check, with no vector fix - a WP that finds one stops and
reports; our freeze.md rows and the `Phase-4 contract changes (slice-1-harness)` section;
README N2/N3 and the `cli-join.json` N5 note). WP04 therefore no longer edits
`rec-ack-nonce-lost` in `cli-recovery.json`, and WP07 owns no vector file; wiring the two
new steps into `rec-ack-nonce-lost` needs a separate lead approval. WP10 records the
cross-mission re-run of `validate` and the C15 test by whichever mission merges second.

Amendment (2026-11-29, after finalize): lead approval, 2026-11-29 - "rec-ack-nonce-lost
change approved: they only tighten what the vector checks". WP04 again owns
`vectors/cli-recovery.json` for `rec-ack-nonce-lost` only and wires `read_attempt`
`channel_nonce` and the two `channel_candidate_assert` steps (absent before the replay,
nonce and owner-only after it) into that vector; WP08 records the approval in its
freeze.md section. This supersedes the sentence above saying WP04 no longer edits it.

Rulings (orchestrator, 2026-11-29) on the analysis findings:

- D1 (review tier): resolved by the phase-4 brief, which names Claude Sonnet as the per-WP
  reviewer for Codex standard-tier implementation; charter section 5 places Claude Sonnet
  and Codex standard tier at the same (medium) tier. No lead question needed.
- U2 (frozen-id update owner): assigned by agreement between the two missions on the bus
  (2026-11-29). Whichever mission merges second adds any new frozen vector id (mission A
  adds `id-register-other-bearer`, lead-approved CR-5) to
  `internal/contracttest/gates/testdata/frozen-vector-ids.txt` and updates the freeze.md
  count. Mission B code never hard-codes 213 or 209; counts come from the list.
- E1 (self-test time): note only. WP10 measures the whole self-test budget; WP02, WP03,
  WP04, WP09 and WP11 build their test binaries once per package (TestMain or `sync.Once`).
- I2: spec.md FR-013 and the C17 edge case carry a dated amendment sentence.
- U1, I3, I4, U3, I5: accepted as low; no change.
