# Mission Specification: Slice 1 contract-test harness

**Mission Branch**: `feat/slice-1-harness`
**Created**: 2026-11-29
**Status**: Draft
**Input**: Phase-4 brief, mission B (`slice-1-harness`), scope set by the lead; agent-bus#4 (C17); agent-bus#6 (C15, N2, N3, N5).

## Intent Summary

- **Primary actor:** the phase-4 implementer of the `agent-bus` binary (mission A) and the
  lead, who need to know which slice-1 behaviour the binary actually meets.
- **Trigger:** today the contract-test runner reports 54 of the 213 slice-1 vectors as
  `pending` even with a managed target, because the harness parts those vectors need do
  not exist (the relay's fault modes, the proxy, the fake provider program, the provider
  double, and stopped-store access).
- **Outcome:** with this mission merged, every CI vector (`ci` absent or true) is executed
  against a target and reports `passed` or `failed`; only the four `ci: false` rehearsal
  vectors may still report `pending`. Each harness part proves it can fail. The validator
  rejects the three envelope defects of agent-bus#4, and a deleted vector is caught even
  when its index row is deleted with it (C15).
- **Invariant:** a harness part may never turn a broken target into a pass. Every part
  has a negative self-test that runs the part against a deliberately wrong target and
  sees `failed`.
- **Boundary:** the harness is test tooling. It lives in `cmd/contract-test` and
  `internal/contracttest`. The only product-side code it uses is the stopped-store
  reader that mission A owns; this mission never edits a product package.

Decisions recorded during specify (Decision Moments, all resolved from the inputs):
`pending_target`, `fake_terminal`, `store_reader` (see Assumptions).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Every CI vector runs against a target (Priority: P1)

The implementer points the runner at a built binary (managed mode) and gets a pass or
fail for every CI vector, with no `pending` result caused by a missing harness part.

**Why this priority**: it is the mission's outcome; without it slice 1 cannot claim
conformance for its security, recovery, attach and store behaviour.

**Independent Test**: run the runner in managed mode against the test-tree stub server
and count results whose reason starts with `harness:` or equals `store`: zero for CI
vectors.

**Acceptance Scenarios**:

1. **Given** the frozen package and a managed target, **When** the runner runs all
   vectors, **Then** none of the 50 CI vectors pending today reports `pending`.
2. **Given** the same run, **When** a `ci: false` vector is reached, **Then** it reports
   `pending` with a reason naming the rehearsal action it needs.
3. **Given** the stub server, **When** the handful of vectors it implements run,
   **Then** they pass, and each other vector fails with a reason (not `pending`).

### User Story 2 - Each harness part can fail (Priority: P1)

A reviewer can see, per harness part, a test where the part runs against a target that
violates the vector and the runner reports `failed`.

**Why this priority**: the freeze found seven false greens; a harness that cannot fail
proves nothing.

**Independent Test**: each part's negative self-test runs under the normal test suite.

**Acceptance Scenarios**:

1. **Given** a relay armed with `drop_reply`, **When** the CLI under test reports
   success although its reply was lost, **Then** the vector fails.
2. **Given** a store step expecting one record, **When** the stopped store holds two or
   a different value, **Then** the vector fails.
3. **Given** a provider assertion for a menu command, **When** the target never sends
   it, **Then** the vector fails.

### User Story 3 - The validator enforces the envelope literals (Priority: P2)

A contract author who writes `replayed: false`, puts `retry_after_seconds` on a
non-`busy` envelope, or expects the wrong success status for an operation gets a
validation error.

**Why this priority**: agent-bus#4, deferred from the freeze; the product must not be
graded against vectors that allow forbidden envelopes.

**Independent Test**: offline validation of the frozen package exits 0; on a copy
seeded with each defect it reports one finding per defect.

**Acceptance Scenarios**:

1. **Given** an expected envelope with `replayed: false`, **When** validated, **Then** a
   finding is reported.
2. **Given** `retry_after_seconds` on an envelope whose code is not `busy`, **When**
   validated, **Then** a finding is reported.
3. **Given** an `ok` HTTP step for `message.send` expecting 200, **When** validated,
   **Then** a finding is reported, because that operation's success status is 201.

### User Story 4 - A removed vector cannot pass silently (Priority: P2)

A reviewer who deletes a vector and its `contract-tests.md` row in one edit sees a test
fail.

**Why this priority**: C15 from agent-bus#6.

**Independent Test**: remove one vector and its row in a temporary copy; the frozen-id
test fails naming the id.

**Acceptance Scenarios**:

1. **Given** the committed frozen id list, **When** the package matches it, **Then** the
   test passes.
2. **Given** a vector and its row removed together, **When** the test runs, **Then** it
   fails naming the missing id.
3. **Given** a new vector added with its row, **When** the test runs, **Then** it fails
   until the id is added to the list (additions are deliberate too).

### User Story 5 - The freeze notes are closed (Priority: P3)

The README and vector notes N2, N3 and N5 from agent-bus#6 are fixed or documented.

**Independent Test**: each note maps to a change in the package or a documented
disposition, listed in the PR.

**Acceptance Scenarios**:

1. **Given** N2, **When** the README is read, **Then** it says the OI-44 exemption
   applies only to the variable named `menu.choice`.
2. **Given** N3, **When** `fake_provider_assert` is read, **Then** the README states which
   provider instance it checks when a vector started more than one.
3. **Given** N5, **When** the freeze table and vector notes are read, **Then** OI-57 has a
   specific retirement reason, and no vector note mentions a removed precheck.

### Edge Cases

- A vector needing two harness parts (the fake provider with stopped-store access, or
  the fake provider with the relay) stays pending until both parts exist; the final
  integration check runs root-based copies of these four vectors against the stub and
  shows each reaches its second part.
- Two CLI processes for one actor rejoin concurrently through one shared bearer store
  (the freeze's phase-4 limit): both replacement bearers must persist and work.
- The server is still exiting when a `store` step runs: the harness waits for the
  process to exit before opening the store; a held lock is reported as a failure, never
  retried forever.
- A heartbeat round fails while the server is restarting: failures are ignored, per the
  README.
- External mode (`--server`) cannot stop the server: `store`, `store_write` and the
  server lifecycle actions report `managed-only`.
- Windows: timed signals and file modes keep their existing `os:windows` pending reason;
  slice 1's one supported platform is Linux.
- A stricter C17 check exposes a frozen vector: the vector is fixed as a recorded
  contract change, with its reason, reported to the lead.
  Amended 2026-11-29 (lead ruling): an exposed vector is not edited by WP07; WP07 stops and reports it to the lead, who approves any vector change first.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Fault-injecting relay | As the implementer, I want the relay to support every mode the README lists (`drop_reply`, `respond`, `forward_then_respond`, `hold_then_drop`, `hold_reply`, `partial_write`), matching on method, path and optional key presence for the next `times` requests, so the relay vectors run. | High | Open | [build] | no — the relay self-test asserts a dropped reply fails a vector that expects delivery |
| FR-002 | Relay counting and relay-triggered signals | As the implementer, I want `relay_reset_count`, `relay_assert` and the CLI `signal` with `on: relay_reply` so the count and interruption vectors run. | High | Open | [build] | no — a wrong expected count must fail |
| FR-003 | CONNECT proxy | As the implementer, I want `proxy_start` and `proxy_assert` so `cli-proxy` runs. | High | Open | [build] | no — asserting 1 connection when none was made fails |
| FR-004 | Fake provider program | As the implementer, I want the fake provider program with version reporting, the `consented`, `declined` and `consent_pending` channel modes, the `logged_out` login probe, MCP startup on stdio, notification recording, `fake_provider_assert` and `attach_restart`, so the attach and provider vectors run. | High | Open | [build] | no — a missing menu command or wrong `args` list fails the assertion |
| FR-005 | Provider double | As the implementer, I want `provider_handover` and `provider_assert` with `dedup`, `result: failed` receipts and per-key effect counts, so `work-reconcile-destination` and `work-destination-no-dedup` run. | High | Open | [build] | no — a duplicate answered as accepted fails |
| FR-006 | Stopped-store access | As the implementer, I want `store` and `store_write` steps to read and write the stopped server's store through the store-reader seam, with `where`, `key_parts`, `count`, record comparison and family-schema checks, so the store vectors run. | High | Open | [build] | no — a wrong record count or value fails |
| FR-007 | HTTP client and heartbeats complete | As the implementer, I want the existing HTTP client and heartbeat loops checked against the README and any gap closed, each with a negative self-test. | Medium | Open | [ratchet] | no — paired with a self-test where a wrong status or a stopped heartbeat fails |
| FR-008 | Pending only for rehearsals | As the lead, I want the preflight to stop reporting a harness reason for any part built here, so that only `ci: false` vectors and platform or mode limits stay pending. | High | Open | [build] | no — SC-001 counts zero harness-pending CI vectors |
| FR-009 | Negative self-test per part | As a reviewer, I want each harness part (HTTP client, relay, heartbeats, proxy, fake provider, provider double, store access) to have a test that runs it against a wrong target and sees `failed`. | High | Open | [build] | no — each test asserts a `failed` outcome |
| FR-010 | Stub server in the test tree | As the implementer, I want a stub target, built only from test code and never shipped, that answers a handful of vectors so the harness can be exercised before the product binary exists. | High | Open | [build] | no — its vectors must pass and a deliberately broken stub answer must fail |
| FR-011 | Envelope literals (C17) | As a contract author, I want the envelope schema to accept only the literal `replayed: true` (or the member absent) and `retry_after_seconds` only on `busy`, so forbidden envelopes fail validation. | High | Open | [build] | no — seeded defects must each produce a finding |
| FR-012 | One success status per operation (C17) | As a contract author, I want the catalogue's semantic check to require each operation's single `ok` HTTP status from the Transport table, so 200 and 201 are not interchangeable. | High | Open | [build] | no — a seeded wrong status produces a finding |
| FR-013 | Vector fixes recorded (C17) | As the lead, I want every frozen vector the stricter checks expose fixed, each listed with its reason as a contract change. | High | Open | [build] | yes — if none is exposed the list is empty; paired with the FR-011 and FR-012 seeded-defect tests. Amended 2026-11-29 (lead ruling): an exposed vector is not edited by WP07; WP07 stops and reports it to the lead, who approves any vector change first. |
| FR-014 | Frozen vector id list (C15) | As a reviewer, I want a committed list of the frozen vector ids and a test that fails when the package's ids differ from it, including a vector and its index row removed together. | High | Open | [build] | no — removing a vector in a temp copy fails the test |
| FR-015 | Note N2 | As a test author, I want the README to say the OI-44 exemption applies only to the variable `menu.choice`. | Low | Open | [build] | no — text check |
| FR-016 | Note N3 | As a test author, I want the README to state that `fake_provider_assert` checks the provider started by the most recent `fake_provider` action, matching `cl-install-conversation`'s order. | Low | Open | [build] | no — the fake provider self-test asserts against the second of two providers |
| FR-017 | Note N5 | As a reviewer, I want OI-57's retirement reason made specific and the `cli-join` launch-id note's stale precheck wording removed. | Low | Open | [build] | no — text check |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Suite time | The full test suite stays under 5 minutes on a Linux CI runner; the harness self-tests add at most 90 s. | Performance | Medium | Open |
| NFR-002 | No secret in output | Runner reports, failure reasons and self-test logs never contain a bearer, proof, retry key or channel nonce value, including on a failure before the value is bound; the existing redaction tests stay green and cover each new part. | Security | High | Open |
| NFR-003 | No leaked processes | After a vector ends, no fake provider, attach, proxy or relay work outlives it; a self-test checks that started child processes are gone within 5 s. | Reliability | High | Open |
| NFR-004 | Lean size | New harness production code (non-test) stays under 2,500 lines in total, measured and recorded in the PR. Amended 2026-11-29 (lead ruling): measured 2,896 lines (2,576 at consolidation plus 320 from the two post-merge review rounds, all false-green guards); accepted, because this is test tooling with no design gate. Compress only if running against the product binary shows code that isn't earning its place. | Maintainability | Medium | Open |
| NFR-005 | Few dependencies | No new third-party module beyond what the store reader brings (bbolt, through mission A's package). | Maintainability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Package boundary | Code lives in `cmd/contract-test` and `internal/contracttest`; no edit to any product package under `internal/`, including the store-reader and key-layout packages. | Technical | High | Open |
| C-002 | Store-reader seam | Store access uses the agreed `internal/storage/stoppedstore` package (on `main` since 94392db) through a real adapter behind a local interface; a fake behind the same interface serves unit tests only. | Technical | High | Open |
| C-003 | Frozen contract | Any change to a schema, the catalogue or a vector is a contract change: recorded with its reason in the PR and told to the lead on the bus. | Business | High | Open |
| C-004 | Stub never ships | The stub server is test code only (a `testdata` program or test file); the product binary never imports it. | Technical | High | Open |
| C-005 | Public hygiene | No secrets, tokens, token paths, tailnet names or IP addresses; docs and tests use placeholders such as `bus.example.test`. | Regulatory | High | Open |
| C-006 | Out of scope | Product behaviour, slices 2 to 6, the Python repository, the rehearsal fault injector (`rule_sweep_hold`, `fault_injector`, `reboot_client`, `attempt_files_assert`) and a fake terminal program. | Business | High | Open |

### Key Entities

- **Harness part**: one README harness component (HTTP client, relay, heartbeats, proxy,
  fake provider program, provider double, store access) with its actions and its
  negative self-test.
- **Pending reason**: the preflight's label for a vector that cannot run (`harness:<action>`,
  `store`, `managed-only`, `os:windows`, `no-target`).
- **Stub server**: a test-only target answering a fixed set of vectors.
- **Frozen id list**: the committed list of the 213 slice-1 vector ids.
- **Store reader**: mission A's stopped-store package, the one shared seam.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a managed run, 0 of the CI vectors report `pending` for a harness reason; at most the 4 `ci: false` vectors report `pending`. — [build] · no-op passable: no
- **SC-002**: Each of the 7 harness parts has at least one negative self-test that reports `failed` against a wrong target. — [build] · no-op passable: no
- **SC-003**: Offline validation of the frozen package exits 0, and each of the 3 seeded C17 defects produces exactly one finding. — [build] · no-op passable: no
- **SC-004**: Removing any one vector and its index row together makes the frozen-id test fail in 1 run. — [build] · no-op passable: no
- **SC-005**: N2, N3 and N5 each have a recorded fix or disposition in the PR (3 of 3). — [build] · no-op passable: no
- **SC-006**: Against mission A's binary, the run's pass, fail and pending counts are reported with a reason for each pending vector. — [build] · no-op passable: no

## Assumptions

- **Pending target (`pending_target`).** The brief names two rehearsal vectors; the
  package has four `ci: false` vectors (`rh-power-loss`, `rh-durable-publication`,
  `lx-expired-before-sweep`, `st-request-expiry`). The two extra ones need
  `rule_sweep_hold`, a server-side fault injector, so they stay pending (tracked as
  agent-bus#8). Reported to the lead as a count discrepancy.
- **No fake terminal (`fake_terminal`).** No slice-1 vector uses a terminal action; the
  terminal backend is slice 4. The fake provider covers both `fake` and `logged_out`
  program modes.
- **Store reader (`store_reader`).** The interface is agreed with worker B (see plan)
  and merged to `main` (94392db). The store-access part uses it through a real adapter;
  a fake behind the same local interface serves unit tests only.
- **HTTP client and heartbeats** already exist from the contracts mission; here they are
  checked against the README and given negative self-tests, not rebuilt.
- A C17 pre-scan of the frozen vectors found no `replayed: false`, no
  `retry_after_seconds` outside `busy`, and no wrong `ok` status, so FR-013 may end with
  an empty list.
- Running against mission A's binary (SC-006) happens on the Linux test machine once that
  binary exists; it does not block this mission's merge.
