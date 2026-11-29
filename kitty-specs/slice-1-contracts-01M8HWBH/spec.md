# Mission Specification: Slice 1 contract freeze

**Mission Branch**: `kitty/mission-slice-1-contracts-01M8HWBH` (consolidates into `feat/slice-1-contracts`)
**Created**: 2026-11-28
**Status**: Draft
**Input**: The phase-3 mission input for `slice-1-contracts`, plus the lead's rulings on forks F1 to F12.

## Intent Summary

- **Primary actor.** The phase-4 implementer of the slice-1 server and CLI. They build against the
  contract package and need it fixed and machine-checkable. The test author who runs the vectors is a
  secondary actor.
- **Trigger.** The approved design leaves 17 MUST-CLOSE review residuals, 11 phase-3-open residuals and 33
  open slice-1 contract items. It also still carries the headless-launch path (seats, handover,
  `agent-bus start`, `launch-child`), which owner decision K-01 moved out of slice 1.
- **Outcome.** `docs/design/slice-1-contracts/` is **frozen**: all 61 tracked ids are closed or retired,
  each with a recorded one-line disposition. The headless-launch surface moves to
  `docs/design/slice-4-contracts/`. A Go black-box contract-test runner validates both packages. It also
  runs the slice-1 vectors against a given server URL and CLI binary, and with no server present it
  reports them as `pending`.
- **Invariant.** No vector, schema or surface section in the slice-1 package may reference an operation
  or command that lives in the slice-4 package. The freeze table has exactly one row per tracked id, and
  none of them is `open`.
- **Boundary.** This mission writes contracts and a test runner. It builds no server, no store and no
  launch path. `docs/design/` in this repository becomes the single source of truth for the design
  package (fork F11).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A frozen, validated slice-1 package (Priority: P1)

The phase-4 implementer opens `docs/design/slice-1-contracts/`, runs one command, and gets a clean
validation result. They can rely on the freeze table to see that nothing is still open.

**Why this priority**: Phase 4 cannot start against a moving contract. Freezing the package is the
mission's purpose.

**Independent Test**: Run `go run ./cmd/contract-test validate docs/design/slice-1-contracts`. It exits 0,
and the freeze-table check reports 61 rows, all `closed` or `retired`.

**Acceptance Scenarios**:

1. **Given** the merged package, **When** validation runs, **Then** it exits 0 and prints the schema,
   file, vector, step and instance counts.
2. **Given** `freeze.md`, **When** the freeze script compares its ids with the id list in this spec,
   **Then** the two sets are equal and no row is `open`.
3. **Given** the package, **When** the scope-gate scripts run, **Then** they find no `seat.*` or
   `wake.handover_*` operation, no `agent-bus start` or `launch-child` command, no `rolling_back` or
   reverse export, and no regex counted repeat over 1000.

### User Story 2 - Launch-free attach is fully specified (Priority: P1)

An implementer reads the wake-channel section and the attach vectors. From them they can build
`agent-bus attach` as an MCP server that the provider starts from a per-conversation configuration. It
joins with the conversation's own bearer, keeps the session alive, wakes the conversation, and reports
readiness only once the channel is certified by a nonce.

**Why this priority**: Attach is the only wake path left in slice 1 after the K-01 narrowing.

**Independent Test**: The rewritten attach vectors validate and reference no slice-4 operation. A
wrong-nonce vector asserts that the conversation is not ready.

**Acceptance Scenarios**:

1. **Given** a per-conversation MCP configuration written by `install configure`, **When** the provider
   starts attach, **Then** attach joins and sends its first readiness report only after the nonce
   comparison succeeds.
2. **Given** a wrong nonce in the confirmation file, **When** attach checks it, **Then** no readiness is
   reported and no confirmation is persisted.
3. **Given** a provider older than the floor, **When** `install configure` runs, **Then** it refuses with
   `prerequisite_missing`, `data.program` set to `provider`, and `data.minimum` set.

### User Story 3 - Headless launch is parked in a slice-4 package (Priority: P2)

A future slice-4 author finds the seat, handover, `start` and `launch-child` contracts intact in
`docs/design/slice-4-contracts/`, in the same layout. CI validates the package as deferred, so a failure
there is reported as a warning and does not fail the build.

**Why this priority**: Slice 4 must keep its work, and slice 1 must not carry it.

**Independent Test**: `contract-test validate --deferred docs/design/slice-4-contracts` reports exactly 41
vectors plus the `seated` fixture, and exits 0 even when it finds errors, which it prints as warnings.

**Acceptance Scenarios**:

1. **Given** the slice-4 package, **When** it is validated with `--deferred`, **Then** it reports 41
   vectors and exits 0. Any errors are printed as warnings.

### User Story 4 - The runner runs vectors black-box (Priority: P2)

A test author points the runner at a server URL and a CLI binary. The runner executes the HTTP and CLI
steps and applies the README's matching rules. Anything it cannot run yet it reports as `pending` with a
reason, never as passed.

**Why this priority**: The runner becomes phase 4's acceptance harness. In phase 3 it must prove its own
correctness against a fake server.

**Independent Test**: The runner self-tests pass on Linux, macOS and Windows against an in-process fake
server and a tiny vector set under `testdata/`.

**Acceptance Scenarios**:

1. **Given** no server, **When** `contract-test run` runs on the slice-1 package, **Then** every vector
   reports `pending`, none reports passed, and the exit code is 0.
2. **Given** a vector that uses a fake-provider, fake-terminal, relay or fault-injector action, **When**
   it runs, **Then** it reports `pending: harness:<action>`.
3. **Given** each ported negative control, **When** validation runs on it, **Then** it fails with that
   control's message.

### Edge Cases

- A vector id is missing from `contract-tests.md`, or appears there twice. The index check fails and names
  the id.
- A `$ref` is unresolved or remote. Validation fails, because retrieval is disabled.
- A wave-2 WP needs a change in another WP's section. It writes a change request in its own freeze
  fragment, and the final WP applies it.
- A WP changes a shared `common.schema.json` `$def` that it was not assigned. This breaks the
  shared-file rule (C-004), and review rejects the WP.
- A session-lease sweep runs right after a restart. It is deferred by one lease (FR-005), so no session is
  marked `gone` before ready + lease.
- `abs_path` semantics are POSIX-only, while the self-tests run on Windows. The self-test fixtures must
  not depend on `abs_path`.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Move headless launch to slice 4 | As the slice-1 implementer, I want the 7 operations `seat.configure/start/report/pause/status` and `wake.handover_claim/confirm` (14 HTTP and 5 CLI schemas), the 41 vectors (`seat` 7, `seat-ready` 9, `store-seat` 1, `handover` 5, `cli-start` 16, `store` 2: `st-c2` and `st-i`, `join` 1: `join-launch-wrong-principal`), the `seated` fixture, the surfaces sections Seats, Handover and Terminal backend, the `agent-bus start` and `launch-child` text, the README launch prerequisites and their `contract-tests.md` sections moved to `docs/design/slice-4-contracts/` in the same layout. The seat and handover store schemas stay in slice 1 as the named seam. | High | Open | [build] | no — SC-002 counts 41 in slice 4, and SC-006 finds zero slice-4 names in slice 1 |
| FR-002 | Rewrite the affected vectors | As the slice-1 implementer, I want the 9 vectors that touched the launch path rewritten to stand without it: the five attach vectors `start-wake-hint`, `start-attach-restart`, `start-attach-restart-expired`, `start-channel-unconfirmed` and `start-ack-out-of-band`; `st-c1` with no handover steps; `work-reconcile-destination`, keeping its two job submissions and its one-effect assertion; and (fork F2) `join-launch-and-scope` and `join-unknown-launch`. | High | Open | [build] | no — the vectors must validate and reference no slice-4 operation |
| FR-003 | Launch-free attach | As the slice-1 implementer, I want `agent-bus attach` specified as follows. The provider starts it from a per-conversation MCP configuration, written by the operator or by `install configure`, whose arguments validate against `local.wake-config` with no `--launch-id`. It joins, or rejoins with continuity, using the conversation's own bearer. It sends `session.refresh` every `heartbeat_seconds`, plus the readiness observation. It sends the wake hint for pending deliveries that are not held. It reports readiness only after the nonce comparison succeeds. | High | Open | [build] | no — the attach vectors include a wrong-nonce negative case |
| FR-004 | OS account is the trust boundary | As an operator, I want the surfaces to state that the OS account is the slice-1 trust boundary. Two conversations under one OS account share a bearer store, and per-conversation approval and acknowledgement are policy, not a security control (K-16; OI-60, R-01, R-24). | High | Open | [build] | no — a script greps Transport or Identity for the stated rule, and it is absent today |
| FR-005 | Deferred lease sweep after ready | As an operator, I want the `session_lease` sweep deferred by one session lease after the server is ready. A vector stops the server for longer than the lease and restarts it. One effective deadline governs both the sweep and request-time expiry: for every session not yet `gone` when the server starts (whether its lease ran out during the downtime or is still running), the deadline is max(lease deadline, ready + one session lease), so a refresh inside that window renews it. The vector asserts that no session is `gone` and no stall alert is raised before ready + lease, that one session refreshing in the window stays live, and that another, unrefreshed, is `gone` after it. `st-c1` is rewritten to match (K-17; OI-61). | High | Open | [build] | no — the vector's before-deadline assertion fails on the current rule |
| FR-006 | Cancel while pending (O4) | As a lead, I want to `work cancel` a `pending` (un-begun) request, so that the delivery becomes `withdrawn` with no external-effect question. The work.cancel schemas admit it. There are two vectors: the happy path, and `state_conflict` once the request has begun (K-18; OI-62). | High | Open | [build] | no — the happy-path vector fails against the current work.cancel schema |
| FR-007 | Provider version floor and wake readiness | As an operator, I want the minimum provider version to be a floor, not a pin. `install configure` refuses an older provider with `prerequisite_missing`, `data.program` `provider` and `data.minimum` set, and has a vector. The floor is the oldest version the vectors pass on, and the surfaces name where it is recorded. A poll-only worker is not wake-ready, and `work assign` refuses it unless the lead passes an explicit override flag. The flag waives only the wake-readiness reason and never the project, grant or capacity checks (vectors for both). Readiness counts only after nonce confirmation (K-19; OI-63; fork F3). | High | Open | [build] | no — the old-provider vector and the override vector each fail on the current text |
| FR-008 | Fix forward in the package | As the slice-1 implementer, I want `docs/design/slice-1-contracts/` to contain no reverse-export or `rolling_back` reference, enforced by the scope-gate script. Scope is that directory only (fork F9). | Medium | Open | [ratchet] | yes — zero hits already, so the paired positive control is the SC-006 script reporting a hit on a seeded fixture |
| FR-009 | Every tracked id frozen | As the lead, I want each of the 61 ids in the Freeze Id List closed or retired as its plan disposition states. Each closure that changes behaviour has a vector or schema change that would fail on the old text (fork F10: retired with reason counts as frozen). | High | Open | [build] | no — SC-001 compares the ids and rejects any `open` row |
| FR-010 | Public freeze table | As the lead, I want `docs/design/slice-1-contracts/freeze.md` to hold, for each id, only the id, the status, a one-line disposition and the package location. It holds no evidence links or private references (fork F8). | High | Open | [build] | no — the file does not exist today |
| FR-011 | Runner: validate | As a test author, I want `contract-test validate <pkg>` to load the catalogue, schemas, fixtures and vectors. It implements the Python validator's eight checks with retrieval disabled, plus the index check (every vector id appears in exactly one `contract-tests.md` row). It prints schema, file, vector, step and instance counts, exits 1 on any error, and with `--deferred` prints errors as warnings and exits 0 (fork F1). | High | Open | [build] | no — the negative controls (FR-012) must fail |
| FR-012 | Runner: negative controls | As a test author, I want the negative controls ported to Go: an unresolved `$ref`, a remote `$ref`, a wrong status, a variable used before it is defined, a duplicate id, and an id missing from or repeated in the index. Each fails with its message. | High | Open | [build] | no — each control asserts a specific failure |
| FR-013 | Runner: run | As a test author, I want `contract-test run` to take exactly one target: `--cli PATH` (managed: the runner starts a fresh server per vector from that binary) or `--server URL` (external: an already-running bus; vectors whose fixtures start a server are `pending: managed-only`). Giving both is a usage error (exit 2), and giving neither makes every vector `pending: no-target`. The runner executes the HTTP and CLI steps, plus the simple harness actions (server start and stop, wait, file actions, set_time, heartbeat, background and schedule). It applies the matching rules `ignore`, `bind`, `vars`, `templates` and `differs`. For a fake-provider, fake-terminal, relay or fault-injector action, a vector reports `pending` with a reason (fork F6). The self-tests use an in-process fake server and a vector set under `testdata/`. | High | Open | [build] | no — a self-test vector with a wrong expected body must fail |
| FR-014 | Bounded `abs_path` pattern | As a maintainer, I want `common.schema.json` `abs_path` to use `maxLength: 4096` and a pattern with no counted repeat that keeps the meaning "no line terminators", and `internal/schemacheck` to drop its `compilePattern` special case. | Medium | Open | [build] | no — SC-006 greps for counted repeats over 1000 and for the shim |
| FR-015 | Go runner in docs and CI | As a maintainer, I want the README "Offline validation" section to name the Go runner and no private tooling path, and CI to run `contract-test validate` on both packages (slice 4 as deferred). | Medium | Open | [build] | no — the CI step is absent today |
| FR-016 | Mark superseded rollback passages | As a reader of the design, I want this one line at the top of each reverse-export or `rolling_back` passage in `docs/design/data-model.md` and `docs/design/slice-plan.md`: "Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6." The passages themselves stay (lead ruling on F9). | Medium | Open | [build] | no — a script checks that every hit line sits in a passage that starts with the note |
| FR-017 | Conversation reference minted locally | As an operator, I want `install configure` to take a per-conversation configuration destination, mint a random conversation reference on first write, and reuse it when repeated against the same destination (`unchanged`), so a repeat never replaces a conversation's identity. Two destinations under one bearer store get distinct references. The server mints none for interactive joins (fork F4). OI-32 exclusivity is keyed by (agent, conversation). | High | Open | [build] | no — an `install configure` vector asserts the reference in the written configuration |
| FR-018 | Non-null launch id refused | As the slice-1 implementer, I want `session.join` to keep `launch_id` as a seam and refuse a non-null value as `unsupported`, checked before proof and scope rules, so the code is reachable. `unsupported` is added to the join response schema, and the vectors cover a non-null id alone and with scope (fork F2). | Medium | Open | [build] | no — the rewritten `join-unknown-launch` vector asserts `unsupported` |
| FR-019 | Client response deadline; help is text only | As a CLI user, I want a stated client response deadline: `client.json` `response_timeout_seconds`, default 30, for non-wait calls, and wait plus a margin for long polls (OI-43). `--help` is text only and never JSON, which retires OI-47 (fork F12). | Medium | Open | [build] | no — the client-config schema must admit the new field, and a vector exercises the deadline |
| FR-020 | R-16 recorded as closed externally | As the lead, I want the freeze table to record R-16 as closed outside this repository. Its fix is in a private audit document (fork F7). OI-57 is recorded as retired, because it is not a contract item. | Low | Open | [build] | no — SC-001 requires the row |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Three-OS CI | `go vet ./...` and `go test ./...`, including the runner self-tests and negative controls, pass on all 3 CI operating systems (Linux, macOS, Windows): 3 of 3 green on the mission PR. | Portability | High | Open |
| NFR-002 | Hygiene | `go run ./cmd/hygiene` with the private pattern list reports 0 hits on the whole tree, `kitty-specs/` included, before every push and in CI. | Security | High | Open |
| NFR-003 | No server implementation | 0 new packages implementing the server, store or launch path. New Go code is limited to `cmd/contract-test`, `internal/contracttest/**` and `internal/schemacheck`. | Scope | High | Open |
| NFR-004 | Offline validation | `contract-test validate` makes 0 network requests (retrieval disabled) and finishes on the slice-1 package in under 30 s on a CI runner. | Reliability | Medium | Open |
| NFR-005 | Few dependencies | 0 new third-party Go modules beyond `github.com/santhosh-tekuri/jsonschema/v6`, unless the plan justifies one. | Maintainability | Medium | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Public repository | No host, machine or private-network names, IPs, personal paths, account names, emails, session ids, secrets or token paths in any file, issue or PR text. Register evidence and review links stay private. | Regulatory | High | Open |
| C-002 | Out of scope | No server or store implementation (phase 4), no slice-4 launch path, and no cutover or import (phase 6). | Business | High | Open |
| C-003 | Single source of truth | `docs/design/` in this repository is the authoritative design package from this mission on (fork F11). | Technical | High | Open |
| C-004 | Shared-file rule | Only the groundwork WP writes `catalogue.json`, `vector.schema.json` and the cross-cutting `common.schema.json` `$defs`. `surfaces.md`, `contract-tests.md` and `README.md` use exclusive section ownership, and cross-section changes go through change requests that the final WP applies (fork F5). | Technical | High | Open |
| C-005 | Lean rule | A review finding blocks only if it is likely in normal use, or could lose or corrupt data, leak a secret or break security. At most 2 review rounds per checkpoint. | Business | High | Open |
| C-006 | Review independence | The package's freeze judgment review is done by a model that did not write most of it. | Business | High | Open |

### Key Entities

- **Contract package**: a directory with `README.md`, `surfaces.md`, `contract-tests.md`,
  `catalogue.json`, `schemas/` and `vectors/`. There are two: slice 1 (active) and slice 4 (deferred).
- **Vector**: a black-box test case with an id, cites, a setup fixture and ordered steps (`http`, `cli`,
  `harness`, `store`, `store_write`) carrying expectations.
- **Freeze row**: id, status (`closed` or `retired`), a one-line disposition and the package location.
- **Freeze fragment**: `freeze/WPnn.md` (superseded by plan amendment A14, 2026-11-28: `fragments/<WP>-*`). It holds one WP's freeze rows and its change requests, and the
  final WP merges the fragments into `freeze.md`.
- **Runner result**: per vector, `passed`, `failed` (with the step and a reason) or `pending` (with a
  reason).

### Freeze Id List (61)

- **MUST-CLOSE (17):** R-01, R-02, R-05, R-06, R-08, R-11, R-19, R-21, R-24, R-25, R-26, R-28, R-29, R-30,
  R-32, R-33, R-36.
- **Phase-3 open (11):** R-04, R-10, R-13, R-15, R-16, R-17, R-20, R-31, R-35, R-38, R-40.
- **Open slice-1 items (33):** OI-1, OI-5, OI-19, OI-20, OI-22, OI-27, OI-29, OI-31, OI-32, OI-36, OI-37,
  OI-38, OI-39, OI-42, OI-43, OI-44, OI-45, OI-46, OI-47, OI-48, OI-50, OI-51, OI-52, OI-53, OI-54,
  OI-55, OI-56, OI-57, OI-58, OI-60, OI-61, OI-62, OI-63.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: The freeze table has exactly 61 rows, one per id in the Freeze Id List, and 0 rows are
  `open`. A script compares the sets. — [build] · no-op passable: no
- **SC-002**: The slice-4 package holds exactly 41 vectors plus the `seated` fixture. The slice-1 package
  holds the 173 that remain plus every new vector, and each new vector is named in a freeze row or an FR.
  Both counts are printed by validation. — [build] · no-op passable: no
- **SC-003**: Validation of the slice-1 package exits 0 with 0 errors. The slice-4 package validates as
  deferred. — [build] · no-op passable: no
- **SC-004**: Running the slice-1 package with no server reports 100% of vectors as `pending`, 0 as
  passed, and exits 0. — [build] · no-op passable: no
- **SC-005**: The runner self-tests pass on 3 of 3 operating systems, and the hygiene check passes in CI
  (its Linux job) and before every push. — [build] · no-op passable: no
- **SC-006**: The scope-gate scripts find 0 matches in the slice-1 package for `seat.*` or
  `wake.handover_*` operations, `agent-bus start` or `launch-child`, `rolling_back` or reverse export, or
  a regex counted repeat over 1000. The `compilePattern` shim is gone, and each superseded passage in
  `data-model.md` and `slice-plan.md` starts with the FR-016 note. — [build] · no-op passable: no
- **SC-007**: One judgment review of the whole package at the freeze, finished in at most 2 rounds. —
  [build] · no-op passable: no

## Assumptions

- The vector counts were checked against the bootstrap tree: 214 vectors in 22 suites, which is 173 + 41.
- The 17 + 11 + 33 split follows the current register counts. A stale "19 / 17" line in the private
  register is not authoritative.
- R-35 is tagged phase-3 open, but its remainder inherits the MUST-CLOSE gate.
- Until the Go validator lands, wave-2 work packages may check their work with the existing Python
  validator, run against this tree.
