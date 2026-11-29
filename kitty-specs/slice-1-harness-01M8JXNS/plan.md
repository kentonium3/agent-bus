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
`lx-expired-before-sweep`, `st-request-expiry`) and stay pending (spec, Assumptions).

The approach: first make harness actions pluggable (an action registry that both the
executor and the preflight read), so each harness part lands in its own files and lifts
its own pending reasons without touching the others. Then build the parts in parallel,
each with a negative self-test and its own synthetic test package; separately land the
C17, C15 and N-note contract work; finally an integration WP runs the whole frozen
package against the test-tree stub server and proves SC-001.

## Technical Context

**Language/Version**: Go (version from `go.mod`), standard library first.
**Primary Dependencies**: standard library; `go.etcd.io/bbolt` only indirectly, through
mission A's `internal/storage/stoppedstore` (and its `internal/storage/keylayout` codec).
No new module (NFR-005).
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
**Scale/Scope**: 213 vectors, 7 harness parts, under 2,500 new non-test lines (NFR-004).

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
   `internal/storage/stoppedstore`, owned and landed by worker B in its own PR into
   `main`; its key codec lives in `internal/storage/keylayout`. This mission codes against
   a local interface in `internal/contracttest` with an in-memory fake until that package
   is on `main`, and never edits either package. **Dependency:** the real adapter
   (WP06's `run/storeseam_bbolt.go`) needs worker B's PR merged; if it is not merged when
   WP06 is implemented, WP06 ships the interface, the fake and the store steps, and WP10
   adds the adapter. The harness keeps: `where`/`key_parts` matching (null = any part,
   matched by the harness itself; never pass null or `""` to `EncodeKey`), `unix_ms:`
   substitution, schema checks on `Raw`, RFC 8785 canonicalisation of a `store_write`
   `record` (`raw_text` passed through verbatim), the record comparison rules, and waiting
   for the server process to exit after `server_stop` before `Open`.
4. **C17 success status source.** The semantic check reads each operation's `ok` status
   from the Transport table in `surfaces.md` (the one normative source today), so no new
   contract field is needed. A test pins the parsed table to the 28 HTTP request schemas.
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
`harness.go`, `preflight.go` or `run.go`. Any other change needed in a file another WP
owns goes to that WP as a change request, or waits for WP10.

### WP table

| WP | Title | Scope (one line) | Owned files | Depends on | Reqs |
|---|---|---|---|---|---|
| WP01 | Harness action registry | Replace the harness `switch` and the preflight's hard-coded prefix list with one registry (action name to handler plus `supported(mode, goos)`), and route `store`/`store_write` step kinds through it; behaviour-preserving, existing tests green, plus a test that an unregistered action is pending and a registered one is not. | `run/registry.go` (new), `run/harness.go`, `run/preflight.go`, `run/run.go`, `run/preflight_test.go`, `run/registry_test.go` (new) | none | FR-008 |
| WP02 | Fault-injecting relay | TLS relay presenting the root's server certificate; all six modes with `match`/`times`; request counting with `relay_reset_count`/`relay_assert`; `signal` with `on: relay_reply`; negative self-test (a CLI that reports success after `drop_reply` fails the vector; a wrong count fails). | `run/relay.go` (new), `run/relay_test.go` (new), `run/target.go` (relay start only), `run/cli.go` (relay-reply signal), `run/testdata/relaypkg/` (new) | WP01 | FR-001, FR-002, FR-009 |
| WP03 | CONNECT proxy | `proxy_start` (binds the URL) and `proxy_assert` (connection count); negative self-test. | `run/proxy.go` (new), `run/proxy_test.go` (new), `run/testdata/proxypkg/` (new) | WP01 | FR-003, FR-009 |
| WP04 | Fake provider program and attach lifecycle | The fake provider program (version report, login probe for `logged_out`, `--mcp-config`, MCP `initialize` and `notifications/initialized`, channel modes, notification recording, retained-nonce and confirmation-file checks from the freeze harness limits), started from the contract-test executable through a hidden entry; `fake_provider`, `fake_provider_assert` (most recent provider, N3), `attach_restart`; `write_cli_state` `programs`; negative self-test (missing menu command fails; assert against the second of two providers). | `internal/contracttest/fakeprovider/` (new), `run/provider.go` (new), `run/provider_test.go` (new), `run/files.go` (programs only), `cmd/contract-test/main.go` (hidden entry), `run/testdata/providerpkg/` (new) | WP01 | FR-004, FR-009, FR-016 (behaviour) |
| WP05 | Provider double | In-process double: dedup by effect key, `dedup: false`, `result: failed` with a failure receipt, per-key counts; `provider_handover`, `provider_assert`; negative self-test (a duplicate answered `accepted` fails). | `run/double.go` (new), `run/double_test.go` (new), `run/testdata/doublepkg/` (new) | WP01 | FR-005, FR-009 |
| WP06 | Stopped-store access | `store` (`where`, `key_parts` with null = any, `count`, body-rule comparison in key order, family-schema check) and `store_write` (`record` as RFC 8785, `raw_text` verbatim, `schema_valid`) through a local `storeAccess` interface; wait for server exit before open; an in-memory fake for tests; the bbolt adapter over `stoppedstore` when it is on `main`; negative self-test (wrong count, wrong value, schema-invalid record each fail). | `run/store.go` (new), `run/storeseam.go` (new), `run/storeseam_bbolt.go` (new, when the seam is on `main`), `run/store_test.go` (new), `run/testdata/storepkg/` (new) | WP01; worker B's seam PR for the adapter only | FR-006, FR-009 |
| WP07 | C17 envelope and catalogue checks | `replayed` const `true`; `retry_after_seconds` allowed only when `code` is `busy`; semantic check of each operation's single `ok` HTTP status from the Transport table; seeded-defect tests; fix and list any exposed vector (contract changes, reasons, told to the lead). | `docs/design/slice-1-contracts/schemas/envelope.schema.json`, `internal/contracttest/validate/semantic.go`, `internal/contracttest/validate/transport.go` (new), `internal/contracttest/validate/validate_test.go`, any vector file a fix needs (except `cli-join.json`, see WP08) | none | FR-011, FR-012, FR-013 |
| WP08 | C15 frozen ids and notes N2, N3, N5 | Committed frozen id list (213) and a gates test that fails on any difference, with a temp-copy test removing a vector and its row together; README text for N2 and N3; OI-57 retirement reason and the `cli-join` note (N5); the freeze.md C17 row marked resolved by this mission. | `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (new), `internal/contracttest/gates/frozen_ids_test.go` (new), `docs/design/slice-1-contracts/README.md`, `docs/design/slice-1-contracts/freeze.md`, `docs/design/slice-1-contracts/vectors/cli-join.json` (note text only) | none | FR-014, FR-015, FR-016 (text), FR-017 |
| WP09 | Stub server, HTTP client and heartbeat self-tests | Test-only stub target (TLS, `controller configure`/`run`, health, a handful of `http-common` and `session` vectors) under `testdata`; check the HTTP client and heartbeats against the README and close gaps; negative self-tests (a wrong status fails; a stopped heartbeat lets a lease expire and the vector fails). | `run/testdata/stubtarget/` (new), `run/stub_test.go` (new), `run/http.go`, `run/heartbeat.go`, `run/http_selftest_test.go` (new) | WP01 | FR-007, FR-009, FR-010 |
| WP10 | Integration and conformance count | Managed run of the whole frozen package against the stub: assert zero harness-pending CI vectors and exactly the 4 `ci: false` pending (SC-001); cover the 4 two-part vectors (`attach-wrong-nonce`, `attach-readiness-timing`, `attach-last-notified`: provider and store; `rec-attach-rotation-lost`: provider and relay); child-process leak check (NFR-003); `run/doc.go` update; the bbolt adapter if WP06 could not add it; measured line counts (NFR-004). | `run/conformance_test.go` (new), `run/leak_selftest_test.go` (new), `run/doc.go`, `run/storeseam_bbolt.go` (only if WP06 deferred it) | WP02, WP03, WP04, WP05, WP06, WP09 | FR-008, SC-001, NFR-003, NFR-004 |

### Waves

- **Wave 1 (parallel):** WP01, WP07, WP08.
- **Wave 2 (parallel, after WP01):** WP02, WP03, WP04, WP05, WP06, WP09.
- **Wave 3:** WP10.

WP03 and WP05 are small; they stay separate WPs so each review covers one part.

### Per-WP gate

`go vet ./...`, `go test ./...`, offline validation of both packages, the hygiene check,
and the WP's negative self-test shown failing against a wrong target (its output quoted in
the WP's review evidence). Contract changes (WP07, WP08) are listed with a reason each.

### Running against mission A's binary

After merge and once mission A's binary exists, the runner runs on the Linux test machine
against it; pass, fail and pending counts, with a reason for each pending vector, go to
worker B and the lead (SC-006). This is a hand-in step, not a WP.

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
- **Risks**: the largest part (MCP framing, child processes); leaked processes (NFR-003).

### IC-04 — Stopped-store access

- **Purpose**: `store` and `store_write` steps over the agreed seam.
- **Relevant requirements**: FR-006
- **Affected surfaces**: `run/store.go`, `run/storeseam*.go`
- **Sequencing/depends-on**: IC-01; worker B's seam PR for the real adapter
- **Risks**: the seam lands late; mitigated by the local interface and fake.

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
- **Risks**: the stub growing into a second product; capped at a handful of vectors.

## Risks

| Risk | Handling |
|---|---|
| Worker B's seam PR is late | WP06 uses the fake; the adapter moves to WP10; the store vectors' preflight lifts with the part, and the stub run reports them as `failed`, not `pending`. |
| C17 exposes a frozen vector | Fix in WP07 with a reason; tell the lead (C-003). The pre-scan found none. |
| Count discrepancy with the brief (2 vs 4 `ci: false`) | Reported to the lead; the plan targets the 4. |
| Flaky timing in relay and attach tests | Event-driven waits; the per-WP gate runs the self-tests 3 times. |
| Lean rule | Parts implement only the modes and arguments the frozen vectors use. |
