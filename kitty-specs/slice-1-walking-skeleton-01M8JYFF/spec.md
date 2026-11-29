# Mission Specification: Slice 1 walking skeleton

**Mission Branch**: `kitty/mission-slice-1-walking-skeleton-01M8JYFF` (consolidates into `feat/slice-1-walking-skeleton`, then a PR into `main`)
**Created**: 2026-11-29
**Status**: Draft
**Input**: The phase-4 mission input for `slice-1-walking-skeleton` (mission A), sections 1 to 8, including
the lead's rulings of 2026-11-29 (the sweep-timing seam; no fake terminal in slice 1).

## Intent Summary

- **Primary actor.** The operator who runs a bus on its own root and hat, and the two agent
  conversations it serves: one lead and one worker. The contract-test runner, pointed at the built
  binary, is the acceptance actor.
- **Trigger.** The slice-1 contract package `docs/design/slice-1-contracts/` is frozen (214 vectors
  with CR-5, 213 at freeze; Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved); 37 catalogue codes plus 5 warning codes, 125 schema files; corrected 2026-11-29 from 144,
  post-plan round 1 #17). Nothing implements it yet: `agent-bus` is a
  placeholder that prints a version.
- **Outcome.** One binary, `agent-bus`, that serves the 28 slice-1 server operations of the
  Transport table over HTTPS from one embedded store, implements the local operations
  (`controller.configure`, `controller.run`, `install.configure`) and the wake channel
  `agent-bus attach`, answers unresolved input (`cli.unresolved`, `http.unresolved`), and exposes
  every CLI command of the package. The slice plan's historical count of 41 is 28 HTTP
  operations, 4 local paths (`controller.configure`, `controller.run`, `install.configure` and
  `attach`), 2 unresolved-input operations and 7 operations deferred to slice 4 (`seat.*`,
  `wake.handover_*`; K-01). The deferred operations have no slice-1 route or command: their paths
  stay unresolved, and `unsupported` is answered at the documented seams (a `launch_id` on a join,
  a non-slice-1 adapter). (Corrected 2026-11-29, post-plan round 1 #17.) Every
  CI vector passes through the contract-test runner pointed at the binary.
- **Invariant.** The binary behaves exactly as the frozen package says. Every result is the one
  envelope with a catalogue code and its fixed next step. One writer owns each record. No surface
  stores or interprets mission state: a work reference is an opaque string (C-005 of the slice
  plan).
- **Boundary.** Launch-free (K-01): `attach`, not `start` or `launch-child`. No slice-4 vectors, no
  seats, no handover facet, no fake terminal. The contract package and the runner
  (`cmd/contract-test`, `internal/contracttest`, owned by the parallel harness mission) are inputs,
  not outputs.

## Discovery record

The operator's mission input answers every discovery question. Decision Moment
`01M8JYJXXKKJZS163BEE1CYBST` (`specify.intent.confirm`) records the confirmation.

| Question | Answer (from the mission input) |
|---|---|
| What is built? | The slice-1 walking skeleton in Go: one binary serving the frozen slice-1 contract (section 1). |
| Who uses it, and how is it accepted? | An operator with a lead and a worker; accepted by the contract-test runner against the binary on Linux and by an operator-run live check (sections 1, 4). |
| Which components? | `contract`, `platform`, `storage`, `identity`, `governance`, `membership`, `messaging`, `roster`, `manager`, `status` (slice-1 part), `api`, `cli`, `wake` (as `attach`) and `install` as far as the three local operations need. `launcher` is absent apart from seam interfaces (section 3). |
| Which seams, and which implementations? | Provider adapter: Claude Code. Lifecycle backend: terminal, only as far as `attach` needs. Governance source: the spec-kitty charter JSON export. Credential issuer: the bus token store. Storage engine: bbolt. Every other adapter answers `unsupported` (section 3). |
| Which third-party modules? | bbolt and `golang.org/x/sys` only, in the binary. No JSON Schema engine in the binary (section 3, criterion 3). |
| What are the done criteria? | The six criteria of section 4, carried below as FR, NFR and SC rows. |
| Which review notes does this mission own? | N1, N4 and N6 from the freeze review notes (section 5). |
| How is the work shaped? | Interfaces frozen first, then components in dependency order, then one integration WP; Codex implements, Claude Sonnet reviews, at most 2 rounds (section 6). |
| What is out of scope? | The headless launch, seats and handover (slice 4); slices 2, 3, 5 and 6; cutover; the harness mission's packages (section 7). |
| Lead rulings | The rule sweep's timing sits behind a scheduler-and-clock seam that a later `rule_sweep_hold` fault hook can hold; the hook is not built. No fake terminal in slice 1 (section 8). |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - An operator runs a bus on its own root (Priority: P1)

The operator configures a fresh bus root with `agent-bus controller configure`, starts it with
`agent-bus controller run`, and provisions a client account with `agent-bus install configure`.
The bus listens on its own port with its own trust root, beside any other bus on the machine.

**Why this priority**: Every other story needs a running bus.

**Independent Test**: The `root` fixture and the `cli-local` and `store-reopen` vectors pass
against the binary.

**Acceptance Scenarios**:

1. **Given** an empty directory, **When** the operator runs `controller configure` with root, hat,
   origin and listen address, **Then** the root, store, trust root, server certificate, operator
   bearer and endpoint file exist with owner-only modes, and the same command again is `unchanged`.
2. **Given** a running bus, **When** a second `controller run` starts on the same root, **Then** it
   is refused with `busy` and a retry hint before listening.
3. **Given** a store whose format version is not 1, or a record that fails its family schema,
   **When** `controller run` starts, **Then** it refuses with `migration_required` or
   `record_corrupt` and does not listen.

### User Story 2 - A lead and a worker join, send and read (Priority: P1)

A lead joins with operator approval and a worker joins by acknowledging its role's instructions.
They send, read, acknowledge and reply to messages; nothing is lost when a reply is lost or a
process is killed after sending.

**Why this priority**: Join, send and read are the slice-1 minimum.

**Independent Test**: The `join`, `identity`, `messaging`, `cli` and `cli-recovery` vectors pass.

**Acceptance Scenarios**:

1. **Given** a published policy, **When** a worker joins and acknowledges the presented digest,
   **Then** a session is minted `idle` with warning `wake_not_observed`.
2. **Given** a lost reply to a send, **When** the CLI resends with `--attempt`, **Then** the server
   replays the original result with `replayed: true` and exactly one message exists.
3. **Given** a retry key reused with a different body, **When** it is sent, **Then** the result is
   `retry_key_reused` and nothing changes.

### User Story 3 - Work is assigned, begun and finished, and stalls are seen (Priority: P1)

The lead reads the roster, assigns work to an eligible worker, and the worker begins and finishes
it. When the worker's lease lapses the claim stalls and the lead gets an alert; a forced cancel
withdraws stalled work.

**Why this priority**: Obligations, stall detection and the roster are core semantics 3, 4 and 5.

**Independent Test**: The `work`, `roster`, `lease-expiry`, `departures` and `session` vectors pass.

**Acceptance Scenarios**:

1. **Given** an eligible worker, **When** the lead assigns work, **Then** one delivery and one open
   obligation exist; `work finish` closes the obligation and delivers the reply.
2. **Given** a worker holding a claim whose lease passes, **When** the rule applies, **Then** the
   session is `gone`, the delivery `stalled` with its claim kept, and the lead receives one
   `delivery_stalled` alert.
3. **Given** a server restart, **When** it becomes ready, **Then** no session goes `gone` before
   ready plus one session lease, and a refresh in that window keeps the session live.

### User Story 4 - An attached conversation is woken (Priority: P2)

The provider starts `agent-bus attach --conversation C` from the per-conversation configuration
that `install configure` wrote. Attach joins, presents instructions, certifies the channel by a
nonce, keeps the session alive and hints pending deliveries.

**Why this priority**: Attach is slice 1's only wake path; its vectors depend on the harness
mission's fake provider, so acceptance may lag the other stories.

**Independent Test**: The `cli-attach` vectors pass once the harness's fake provider lands; until
then they report `pending` with a harness reason.

**Acceptance Scenarios**:

1. **Given** a first start with no local state, **When** attach starts, **Then** it sends one menu
   notification with the choice commands verbatim.
2. **Given** a wrong nonce in the confirmation file, **When** attach compares it, **Then** no
   readiness is reported and a fresh confirmation request is sent.
3. **Given** a pending delivery not yet hinted, **When** attach reads it, **Then** it sends one wake
   notification and reports `wake_notification` `notified`.

### User Story 5 - The skeleton stays small and clean (Priority: P2)

A maintainer runs one check that measures each component's production lines against its high
estimate, one that lists the binary's linked modules, and one that checks the import graph.

**Why this priority**: The size gate is the program's operative size control (target design,
disposition item 3).

**Independent Test**: The size, module and import-graph checks run in CI and fail on a seeded
violation.

**Acceptance Scenarios**:

1. **Given** the built binary, **When** the module check runs, **Then** the only linked third-party
   modules are bbolt and `golang.org/x/sys`.
2. **Given** a component over its high estimate, **When** the size gate runs, **Then** it fails and
   names the component.

### Edge Cases

- A request reaches a `seat.*` or `wake.handover_*` path, or names a Codex or hosted adapter: it is
  refused `unsupported`.
- A request-time expiry stalls a claim inside a refused request (N1): the stall alert is decided in
  the plan and documented in the PR.
- A conversation runs `session join` while its session is still live (N6): the user is told why, and
  the frozen envelope is unchanged.
- Two CLI or attach processes of one OS account write the bearer store at once: the lock file
  `bearers.json.lock` serialises them, and it is owner-only (N4).
- The server is stopped longer than a lease and restarted: the restart floor applies.
- A vector needs a harness action the runner does not yet implement: it reports `pending` with that
  reason, never passed.

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Server operations | As an agent, I want the 28 slice-1 server operations of the Transport table served over HTTPS with the routes, bearer kinds, keyed flags and `ok` statuses stated there. | High | Open | [build] | no — every HTTP vector fails against the placeholder binary |
| FR-002 | Request pipeline | As a client, I want every request checked in the pipeline order of surfaces.md (route, method and media type; size; bearer and kind; session state; strict decoding; Idempotency-Key; retry-key registry; the operation's own checks), the first failure answering. | High | Open | [build] | no — the `http-common` vectors assert each step's code |
| FR-003 | One envelope | As a client, I want every HTTP body and every CLI `--json` result to be the one envelope with the catalogue row's status, message and next-step text verbatim, and `data`, `warnings`, `scope` and `replayed` as surfaces.md states. | High | Open | [build] | no — every vector matches whole bodies |
| FR-004 | Retry keys | As a client, I want one retry-key registry for every keyed write, scoped as surfaces.md states, comparing operation and normalized intent, replaying committed results with `replayed: true` and refusing reuse with `retry_key_reused`. | High | Open | [build] | no — `msg-replay`, `msg-key-changed`, `msg-key-other-op`, `st-d`, `st-e` |
| FR-005 | Expiry, rules and restart floor | As an operator, I want the rules `session_lease`, `retirement`, `intent_deadline`, `not_begun` and `delivery_stalled` applied within 1 s of their deadlines in the stated order, at authorization time as well as by sweep, and the restart floor max(lease deadline, R + one lease) applied in the startup transaction. The sweep's scheduler and clock sit behind an interface a later fault hook can hold (lead ruling). | High | Open | [build] | no — `lease-expiry` and `lx-restart-floor*` vectors |
| FR-006 | Identity | As an operator, I want registration keys issued, agents registered with base credentials, revocation by agent or key, and hash uniqueness across every credential kind. | High | Open | [build] | no — `identity` vectors |
| FR-007 | Governance and project | As an operator, I want `governance.plan`, `governance.publish` (first publication only) and `project.configure` (create, approve intent) over the spec-kitty charter JSON export, with role and project digests as stated. | High | Open | [build] | no — `governance` and `project` vectors |
| FR-008 | Join flow and sessions | As an agent, I want the join flow (menu, approval, acknowledgement, mint guards, rejoin with continuity, one live session per conversation) and the session operations (refresh, leave, status, remove with a preview-bound digest) as surfaces.md states. | High | Open | [build] | no — `join`, `session`, `departures` vectors |
| FR-009 | Messaging and work | As an agent, I want send, reply, read (with wait), ack, plan, delivery, reconcile, and work assign, begin, finish, cancel (pending, or forced) and read, with deliveries, obligations, inbox and cursors as surfaces.md states. | High | Open | [build] | no — `messaging` and `work` vectors |
| FR-010 | Roster | As a lead, I want `project.roster` and `work.assign` revalidation to apply the one eligibility rule with its reasons in the stated order, including the explicit wake-readiness override. | High | Open | [build] | no — `roster` vectors |
| FR-011 | Stall alerts | As a lead, I want `not_begun` and `delivery_stalled` alerts raised once per episode to the project's live lead, kept undelivered when there is none, and published when a lead is minted or rejoins. | High | Open | [build] | no — `work-not-begun-alert`, `work-successor-lead`, `work-lead-rejoin-alert` |
| FR-012 | Observations and health | As the wake channel, I want `observation.report` for `wake_readiness` and `wake_notification` applied only when newer, and `health.live` and `health.ready` answering without a bearer. | High | Open | [build] | no — `observation` vectors |
| FR-013 | CLI | As a user, I want the CLI grammar, every command of the CLI table, bearer selection, prospective secrets, attempts, retry-key files, destructive-command confirmation, connection and bearer binding, the client response deadline, `--root` and exit codes as surfaces.md states. | High | Open | [build] | no — `cli`, `cli-join`, `cli-recovery` vectors |
| FR-014 | Local operations | As an operator, I want `controller configure`, `controller run` (strict reopen: `migration_required`, `record_corrupt`, `busy`) and `install configure` (account-only and per-conversation forms, provider floor, provisioning tuple). | High | Open | [build] | no — `cli-local`, `store-reopen` vectors |
| FR-015 | Wake channel | As a provider, I want `agent-bus attach` as an MCP stdio server: handshake, the three session paths, instructions and nonce confirmation, heartbeat and readiness, wake hints, exit codes. | High | Open | [build] | no — `cli-attach` vectors (pending until the harness's fake provider lands) and attach unit tests |
| FR-016 | Seams and unsupported paths | As a maintainer, I want the five seams (provider adapter, lifecycle backend, governance source, credential issuer, storage engine) as interfaces with one slice-1 implementation each; any other adapter, and a `launch_id` on a join, answers `unsupported`; deferred `seat.*` and `wake.handover_*` operations have no route and stay unresolved (amended 2026-11-29, round 1 #17). | Medium | Open | [build] | no — unit tests assert `unsupported` for a non-Claude provider and a join with `launch_id`, and `not_found` for a seat path |
| FR-017 | N1 decision | As a maintainer, I want the request-time stall alert decision implemented and documented in the PR. | Medium | Open | [build] | no — a unit test asserts the alert record after a refused request that stalled a claim |
| FR-018 | N4 lock mode | As an operator, I want `bearers.json.lock` created owner-only (0600 on POSIX; the platform owner-only rule on Windows), and the rule documented. | Medium | Open | [build] | no — a unit test checks the created lock file's mode |
| FR-019 | N6 live-session join | As a user, I want a `session join` made while the conversation's session is still live to tell me why it was refused and how to proceed. Amended 2026-11-29 (lead took CR-1): the step-3 `state_conflict` carries the next-step command `agent-bus session leave --conversation <C>`, and the CLI's stderr line is kept for the session-bearer `forbidden` path when status confirms the exact stored session is live. | Medium | Open | [build] | no — the updated `join-one-live-session` vector asserts the command; a CLI unit test asserts the stderr line only for a confirmed live session |
| FR-020 | Mission state stays opaque | As the program, I want no slice-1 surface to store or interpret mission state: `work_ref` is stored and returned as an opaque string. | High | Open | [ratchet] | yes — paired positive control: a unit test round-trips an arbitrary `work_ref` byte-for-byte |
| FR-021 | Live-check runbook | As the orchestrator, I want a generic runbook script that, on a given bus root, hat and free port, configures a bus, joins a lead and a worker, sends and reads, and touches no other root, port or file. | Medium | Open | [build] | no — the script exists and its dry run lists the steps |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Size gate | Each component's production lines (non-test `.go` files, raw lines) are at or below its high estimate: install 5,200; wake 1,900; membership 3,200; cli 3,200; messaging 3,200; identity 1,700; api 1,500; governance 1,600; manager 700; status 1,600; contract 1,100; roster 500; storage 1,160 (keylayout counted here); platform 1,140; launcher seams 2,300. A script gates it in CI and records the measured lines. | Maintainability | High | Open |
| NFR-002 | Linked modules | `go version -m` on the built binary lists exactly two third-party modules: `go.etcd.io/bbolt` and `golang.org/x/sys`. A CI check enforces it. | Maintainability | High | Open |
| NFR-003 | Three-OS CI | gofmt, `go vet ./...` and `go test ./...` pass on Linux, macOS and Windows CI: 3 of 3 green on the mission PR. | Portability | High | Open |
| NFR-004 | Hygiene | The repository hygiene check reports 0 blocking hits on the whole tree, `kitty-specs/` included. | Security | High | Open |
| NFR-005 | No network in tests | 0 tests reach beyond loopback. | Reliability | High | Open |
| NFR-006 | Vector pass rate | With a managed target on Linux, 100% of CI vectors whose harness actions the runner implements pass; every other CI vector is `pending` with a named harness reason, and the report gives pass, fail and pending counts. | Reliability | High | Open |
| NFR-007 | Import graph | `cmd/agent-bus` imports neither `internal/storage/stoppedstore`, `internal/contracttest` nor `jsonschema`; components import only along the target-design dependency arrows. A test enforces it. | Maintainability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Public repository | No machine, host or account names, private repo names, personal paths, emails, session ids, IPs or secrets in any file, WP or PR text. | Regulatory | High | Open |
| C-002 | Frozen contracts | `docs/design/` is not edited. A needed schema, catalogue or vector change is a numbered change request, and the mission stops for the lead's approval. Approved changes (CR-1 and CR-2, 2026-11-29) are applied by one named WP and recorded in a new freeze.md section. Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved): CR-5, CR-6 and CR-7 are also taken and recorded in that section. | Technical | High | Open |
| C-003 | Out of scope | No headless launch, seats, handover or fake terminal; no slices 2, 3, 5, 6; no cutover; no edits to `cmd/contract-test` or `internal/contracttest`. | Business | High | Open |
| C-004 | Toolchain | Go via `GOTOOLCHAIN=go1.27.4`. | Technical | High | Open |
| C-005 | Lean rule | Working code first; size for the thin slice and its seams. A review finding blocks only if likely in normal use, or if it could lose or corrupt data, leak a secret or break security. At most 2 review rounds per WP. | Business | High | Open |
| C-006 | One owner per package | Each WP owns its package files only; cross-package contracts are frozen by WP01. | Technical | High | Open |
| C-007 | Environment | No test or script prints the process environment. | Security | High | Open |

### Key Entities

- **Envelope**: the one result shape; code, message and next step from the catalogue.
- **Stored record**: an RFC 8785 JSON object in one owner's bucket, with the common fields.
- **Retry-key reservation**: one per (scope, key), holding operation, intent digest and result.
- **Session**: a conversation's membership, with lease and retirement deadlines.
- **Delivery and obligation**: a message's per-recipient consumption state; a work request's
  open duty to answer.
- **Stall alert**: a manager record and, when a lead is live, a message of kind `alert`.
- **Attempt record and bearer store**: the CLI's local, owner-only machine files.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Offline validation of the package exits 0. — [ratchet] · no-op passable: yes (paired
  positive control: the runner's existing negative controls fail)
- **SC-002**: Against the built binary on Linux, every one of the 210 CI vectors (Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved); 209 before CR-5) either passes or is
  `pending` with a named harness reason; 0 fail. Once the harness mission merges, 0 are pending, and
  the 4 `ci: false` vectors pass in a rehearsal run. — [build] · no-op passable: no
- **SC-003**: The built binary links exactly 2 third-party modules, checked in CI. — [build] ·
  no-op passable: no
- **SC-004**: 15 of 15 gated components are at or below their high estimates, with the measured
  lines recorded in the PR. — [build] · no-op passable: no
- **SC-005**: The live check joins one lead and one worker, sends and reads one message, and leaves
  every other bus's root, port and files unchanged. — [build] · no-op passable: no
- **SC-006**: 0 slice-1 code paths parse or branch on a work reference's content. — [ratchet] ·
  no-op passable: yes (paired positive control: FR-020's round-trip test)
- **SC-007**: CI is green on 3 of 3 operating systems for the mission PR. — [build] · no-op
  passable: no

## Assumptions

- The package holds 214 vectors (213 at freeze plus CR-5's `id-register-other-bearer`), of which 4 are `ci: false` (`lx-expired-before-sweep`,
  `st-request-expiry`, `rh-power-loss`, `rh-durable-publication`), so 210 run in CI. Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved). The mission
  input's "2 rehearsal vectors" counts only the rehearsal suite; the lead's ruling names the 4.
- The slice plan's 35 server operations include 7 deferred to slice 4; 28 are served (41 surfaces in
  all with the 4 local paths and 2 unresolved operations).
- Contract changes CR-1 (three join vectors) and CR-2 were taken by the lead on 2026-11-29 and
  are applied by this mission; CR-3 option (a) and CR-4 were approved the same day as recorded
  notes (plan.md, "Contract changes"). CR-5 (a new registration-route vector) awaited the lead. Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved): CR-5 is taken (`id-register-other-bearer` in `vectors/identity.json`); CR-6 raises the choice `command` maxLength from 300 to 400; CR-7 changes the `rec-rejoin-rotation-lost` step 6 actor from `worker3` to `worker`. All three are recorded in the freeze.md Phase-4 section.
- The harness mission lands the fake provider, relay, proxy and stopped-store actions; until then
  the affected vectors are reported `pending`, not failed.
- `internal/storage/keylayout` is on `main` and counts under `storage`; `stoppedstore` is test
  tooling counted apart.
- The live check is run by the orchestrator, not by a WP; the mission delivers its runbook only.
- `start-launch-boundary` moved to slice 4 with the headless launch; the live check needs no
  launch account.
