# Slice plan

> **History.** All the slices planned here are built. The [roadmap](../roadmap.md) says what is planned now. Some of its sections open with "Superseded by fix forward". That note covers only its own section, which describes a move from an older system that was planned and then dropped.

**Status:** design for Kent's approval, part of the target design package.
**Date:** 2026-11-28; round 2 the same day (see [Round 2](#round-2-changes)).
**Author:** Claude Opus 5.5 (architect role).
**Inputs:** the [target design](target-design.md) and its
[state machines](state-machines.md), the [contract standard](contract-standard.md),
the [data model](data-model.md), the [research brief](research-brief.md), and
the program charter, sections 2 (phases), 5 (model routing and the lean rule),
9 (principles) and 10 (design rules). The roadmap requirements of this design
package stay in the private repository and are named here by capability.
**Companion:** the [slice-1 contract package](slice-1-contracts/README.md),
which holds slice 1's schemas, vectors and black-box test index.

The plan sequences the rebuild as vertical slices. Slice 1 is the walking
skeleton of charter section 2, phase 4. Later slices grow it to parity in
dependency order (phase 5); cutover is its own phase (phase 6). Only slice 1
is specified to contract level. Later slices are plan level under the lean
rule: each names its schema families here and writes the schemas and vectors
in its own mission, before its implementation (9.2).

## Design change for the phase-3 contracts mission

Approved 2026-11-28 (the slice-1 narrowing; Kent's decision, relayed by the
lead). The phase-3 contracts mission applies it to the slice-1 contracts. This
design package does not redesign them, and the spike's reviews are not re-run
for it.

- **Slice 1 drops the headless launch path.** The `seat.configure`,
  `seat.start`, `seat.report`, `seat.pause` and `seat.status` operations, the
  `wake.handover_claim` and `wake.handover_confirm` operations, `agent-bus
  start` and `launch-child` move to slice 4, with about 41 of the 214
  vectors. Seven vectors are rewritten. `work-reconcile-destination` keeps its
  two job submissions and its one-effect assertion.
- **Slice 1 gets a launch-free attach.** The provider starts `agent-bus attach`
  from a per-conversation MCP configuration that the operator or `install
  configure` writes. It joins with the conversation's own bearer, supplies the
  heartbeat and wake hint, and certifies the channel with its nonce.
- The seat and handover records stay in the schemas and state machines as the
  named lifecycle seam. Where this plan, the contract package or the target
  design still place those operations in slice 1, this note governs.

## Contents

0. [Design change for the phase-3 contracts mission](#design-change-for-the-phase-3-contracts-mission)
1. [The fixed slice-1 minimum](#the-fixed-slice-1-minimum)
2. [Sequence](#sequence)
3. [Slice 1: walking skeleton](#slice-1-walking-skeleton)
4. [Design vectors carried into slice 1](#design-vectors-carried-into-slice-1)
5. [Later slices](#later-slices)
6. [Changes to the design inputs](#changes-to-the-design-inputs)
7. [Charter conformance](#charter-conformance)
8. [For the approval summary](#for-the-approval-summary)
9. [Round 2 changes](#round-2-changes)

## The fixed slice-1 minimum

Charter sections 2 and 10 fix slice 1's minimum; this plan does not choose it.
Every element maps to the public operations that exercise it and the vectors
that prove it. Vector ids are in `slice-1-contracts/vectors/<file>.json`.

| Element of the minimum | Operations | Vector files: vector ids |
|---|---|---|
| **One lead** | `session.join`, `project.configure` (approve intent), `governance.acknowledge`, `project.roster`, `work.assign` | fixture `team` (lead joins through operator approval); `join`: `join-approval-gate`; `roster`: `roster-eligible` |
| **One worker** | `session.join`, `governance.acknowledge`, `work.begin`, `work.finish`, `agent-bus start` with `agent-bus attach` | fixture `team`; `join`: `join-replay`; `work`: `work-happy`; `cli-start`: `start-happy` |
| **Own root and hat, beside the current system** | `controller.configure`, `controller.run`, `install.configure` | fixture `root` (a fresh bus root, hat `example-hat`); `cli-local`: `cl-configure`, `cl-run`; `cli`: `cli-root-read` |
| **Join** | `identity.issue`, `identity.register`, `session.join`, `project.configure`, `governance.acknowledge` | `join`: all twelve vectors; `identity`: `id-register-replay`, `id-wrong-secret`; `lease-expiry`: `lx-rejoin` |
| **Send** | `message.send`, `message.reply`, `work.assign` | `messaging`: `msg-send-read-ack`, `msg-role`, `msg-replay`, `msg-reorder`; `cli`: `cli-send-any-order` |
| **Read** | `message.read`, `message.ack`, `message.delivery`, `work.read` | `messaging`: `msg-send-read-ack`, `msg-filtered-read`, `msg-wait-empty`, `msg-limit`, `msg-held-read` |
| **1. Leases** (`working`, `idle`, `gone`) | `session.refresh`, `work.begin`, `session.status`, rule `session_lease` | `session`: `ses-refresh`; `lease-expiry`: `lx-gone`, `lx-rejoin`, `lx-begin-before-expiry`; `store`: `st-g`, `st-e` |
| **2. No lost messages** | `message.send`, `message.read`, `message.ack`, retry keys, attempts, the wake hint | `messaging`: `msg-filtered-read`, `msg-replay`, `msg-key-changed`, `msg-held-read`; `cli`: `cli-lost-reply`, `cli-restart-in-flight`, `cli-kill-after-send`; `cli-start`: `start-wake-hint`; `store`: `st-a1`, `st-a2`, `st-b`, `st-c1` |
| **3. Obligations discharged** | `work.assign`, `work.begin`, `work.finish`, `work.cancel` (forced), `work.read`, `message.reply` (refused for work) | `work`: `work-happy`, `work-two-open`, `work-stalled-resume`, `work-force-cancel`; `messaging`: `msg-reply-work`; `cli`: `cli-lost-finish` |
| **4. Stall detection** | manager rules `not_begun`, `delivery_stalled`, `handover_uncertain`; `message.read` of alerts | `work`: `work-not-begun-alert`, `work-stalled-resume`, `work-remove-holder`; `handover`: `ho-uncertain` |
| **5. Lead roster** | `project.roster`, `work.assign` (revalidation), `seat.pause` | `roster`: `roster-eligible`, `roster-available`, `roster-requirement`; `work`: `work-assign-not-ready`, `work-capacity`; `seat-ready`: `sr-case-g` |
| **6. Unified message kinds** | `message.send`, `message.reply`, `message.plan`, `work.finish` | `messaging`: `msg-kind-request`, `msg-kind-reply`, `msg-kind-program`, `msg-synonym`, `msg-plan`, `msg-reply`, `msg-reply-work`; `http-common`: `hc-unknown-kind` |
| **7. Stale-session expiry** | rules `session_lease` and `retirement`; observation freshness; `session.leave`, `identity.revoke`; `session.status` | `lease-expiry`: `lx-retired`, `lx-wake-stale`, `lx-gone`; `departures`: `dep-leave`, `dep-revoke` |

"Beside the current system" has one part no vector can show: the slice runs on
the program's own bus root and hat on a machine where the current system also
runs, and neither touches the other's root, port or files. That is done
criterion 5 below, checked on the program's own root and hat (which the
charter's standing approval covers), not a contract vector.

## Sequence

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| Slice | Goal | Depends on | Vehicle | Model (charter section 5) |
|---|---|---|---|---|
| **1** | Walking skeleton: one server and store, join, send, read, one lead and one worker, the seven core semantics, on its own root and hat | the approved design | full spec-kitty mission | Codex for implementation and tests; Claude Opus for the lead's design judgment and the final mission review; per-WP review cross-vendor |
| **2** | Join and governance complete: workspace mapping in the join flow, offers, intent cancel, policy republication, programs, lockouts | 1 | full spec-kitty mission | as slice 1 |
| **3** | Work lifecycle complete: cooperative cancel, defer, capacity proposals, related messages, the remaining stall rules | 1 | full spec-kitty mission | as slice 1 |
| **4** | Lifecycle and wake: the wake channel's MCP tools, resume, stop, review runs, hosted seats and the Codex adapter | 1, 2 | full spec-kitty mission | as slice 1 |
| **5** | Status and operations: status pages, controller status, counters, structured logs, store snapshots, restore and migrations, credential renewal | 1 | full spec-kitty mission | as slice 1 |
| **6** | Install, update and rollback on Linux, macOS and Windows | 1, 5 | full spec-kitty mission | as slice 1 |
| **7** | Cutover (charter phase 6): import, verification, reverse export, journal, rehearsals | 1 to 6 | its own spec-kitty mission, with Kent's go per machine | as slice 1; Kent decides each machine |

Slices 2, 3 and 5 depend only on slice 1 and can run in either order; the lead
orders the queue (charter section 4). **Binding (WP17 ARCH-12):** whichever of
them first changes a persisted format (a stored join state, an
acknowledgement scope, a new family) ships the minimal offline migrator and
the pre-migration snapshot with it, and every later persisted change ships a
versioned upgrade fixture that carries pending work across the upgrade.
Acceptance: a store written by the previous slice's release, holding a pending
delivery and an open obligation, upgrades and the delivery is still pending and
the obligation still open; a refused upgrade leaves the snapshot restorable. Each slice is new behaviour across
several seams, so each is a full mission (charter decision rule D-2).

## Slice 1: walking skeleton

**Goal.** The thinnest end-to-end path through every core semantic: an operator
configures a fresh bus root; a lead (with operator approval) and a worker
join; a seat-launched worker comes up with its per-conversation wake channel;
the lead reads the roster and assigns work; the worker begins and finishes
it; messages are sent, read, acknowledged and replied to, and a pending one
wakes the attached conversation; leases expire to `gone` and `retired`;
sessions leave and credentials are revoked with their claims stalled; a
forced cancel withdraws stalled work; stalls raise alerts; a paused seat's
hold survives a late report. It runs on its own bus root and hat beside the
current system.

**Surfaces.** 41 operations ([surfaces](slice-1-contracts/surfaces.md)):

- 35 server operations over HTTPS: `health.live`, `health.ready`,
  `identity.issue`, `identity.register`, `identity.revoke`,
  `governance.plan`, `governance.publish`, `project.configure`,
  `session.join`, `governance.acknowledge`, `session.refresh`,
  `session.leave`, `session.status`, `session.remove`, `seat.configure`,
  `seat.start`, `seat.report`, `seat.pause`, `seat.status`,
  `observation.report`, `message.send`, `message.reply`, `message.read`,
  `message.ack`, `message.plan`, `message.delivery`, `message.reconcile`,
  `wake.handover_claim`, `wake.handover_confirm`, `work.assign`,
  `work.begin`, `work.finish`, `work.cancel` (forced only), `work.read`,
  `project.roster`;
- 4 local: `controller.configure`, `controller.run`, `install.configure`,
  and the wake channel `agent-bus attach` (an MCP stdio process with no
  envelope);
- 2 for unresolved input: `cli.unresolved`, `http.unresolved`.

Each server operation except the health reads, `observation.report` and the
two handover writes is also a CLI command; `agent-bus start` is the CLI form of
`seat.start` through the terminal backend.

**Schemas.** 144 JSON Schema 2020-12 documents, version 1: the envelope and
shared definitions; a request and a response schema per server operation; a
CLI result schema per CLI command and local operation; the HTTP error body;
the alert event; the governance export; 28 stored-record families; 5 machine
files (client configuration, bearer store, attempt record, endpoint file, wake
configuration); and the vector format.

**Vectors.** 214 vectors in 22 suites over 5 fixtures (counted from the files, WP18 round 2). Every code a slice-1
surface can emit (40 catalogue codes and 5 warning codes) has at least one
vector, refusals with their catalogue code and next step.

**Contract tests.** One black-box test per vector, listed in
[contract-tests.md](slice-1-contracts/contract-tests.md): the test runs the
built binary in temporary homes through the harness the README defines (an
HTTP client, a fault-injecting relay, heartbeats, a proxy, fake terminal and
provider programs, a provider double, and read and write access to the
stopped store), and checks exit codes, stdout envelopes, HTTP statuses and
headers, MCP notifications and stored records. Two rehearsal vectors
(`ci: false`) need a file-system fault injector and run with the rehearsals.

**Done criteria.**

1. The offline validation of the package exits 0 (metaschema, `$ref`s,
   instances, catalogue, coverage, variables).
2. Every CI vector passes against the built binary on Linux, the slice's one
   supported platform pair; the rehearsal vectors pass in a rehearsal run.
3. The two linked third-party modules are bbolt and `golang.org/x/sys`,
   confirmed from the built binary's module list.
4. The production code of the slice's components is at or below their high
   estimates in the target design, and its measured size is recorded to
   recalibrate the later slices.
5. A live check on the program's own bus root and hat, beside the running
   current system on the same machine, joins a lead and a worker, sends and
   reads, and leaves the current system's root, ports and files untouched.
   When slice 1 keeps the headless launch, the live check also repeats
   `start-launch-boundary` with a real launch account (WP18 XV-30): the
   launched worker joins under the launch account's own user id, and that
   account's attempts to read the operator's bearer store and client
   configuration are denied by the operating system. The harness's fake
   account switch proves the protocol within one user id; only this check
   proves the OS boundary.
6. No surface of slice 1 stores or interprets mission state (C-005): a work
   reference is an opaque string.

**Dependencies.** The approved target design. Nothing in the current system.

**Host prerequisites for the headless launch** (WP18 FR-02). `agent-bus start`
needs, on the seat machine: (P1) a launch account, `<launch_account>`, distinct
from the operator's; (P2) a non-prompting account switch, for `sudo` a rule
naming one command, `agent-bus launch-child`, as that account, through which
the dispatch, the check, the terminal probe, the operator's attach to the
consent prompt and the provider sign-in all run;
(P3) a provider login for the launch account; (P4) a seat workspace that
account can enter, read and write. The start checks all four before it
reserves anything ([surfaces](slice-1-contracts/surfaces.md#cli), `agent-bus
start`). Creating them changes OS accounts and privilege rules: a host-state
decision for the program owner, asked for in the approval package. Done
criterion 5 cannot run a headless start without it; if slice 1 is narrowed to
a launch-free attach, the prerequisites move with the headless launch.

**Vehicle.** A full spec-kitty mission in the new repository (charter D-2).

**Model.** Charter section 5: Codex implements and writes tests, with
cross-vendor per-WP review; Claude Opus holds the design judgment and the
final mission review.

## Design vectors carried into slice 1

| Asked for | Vector files: vector ids |
|---|---|
| End-to-end rows E1 to E14 | E1 `cli-kill-after-send`, `cli-lost-reply`; E2 `msg-recipient-unknown`; E3 `msg-send-read-ack`, `st-a1`; E4 `cli-lost-reply`; E5 `start-wake-hint`, `obs-older`; E6 `ho-case-f`; E7, E8 `msg-send-read-ack`; E9 `work-happy`, `lx-begin-before-expiry`; E10, E11 `work-happy`; E12 `lx-gone`, `work-stalled-resume`; E13 `ho-uncertain`; E14 `ho-uncertain`, `work-reconcile` |
| Cases A1 to G | A1 `cli-lost-reply`, `msg-replay`; A2 `cli-replay-not-ok`, `st-a2`; A3 `cli-lost-finish`; B `msg-filtered-read`, `st-b`; C1 `cli-restart-in-flight`, `st-c1`; C2 `ho-uncertain`, `ho-retry-same-key`, `st-c1`; C3 `work-stalled-resume`, `work-stalled-finish`, `work-force-cancel`; D `msg-key-changed`, `st-d`; E `seat-overlap`, `seat-late-dispatch`, `start-overlap`, `st-c2`; F `ho-case-f`; G `sr-case-g` |
| Contract standard required vectors 1 to 7 | 1 `cli-replay-not-ok`; 2 `ses-remove`, `cli-remove-confirm`; 3 `cli-unknown-command`, `hc-unknown-route`; 4 `cli-unusable-reply`, `cli-lost-reply`; 5 `cli-remove-unknown-effect`; 6 `start-overlap`, `start-attempt`, `seat-overlap`, `sr-unchanged`; 7 `id-wrong-secret`, `cli-register-wrong` |
| Rules (a) to (d) | (a) `cli-remove-unknown-effect`; (b) `cli-replay-not-ok`, `cli-first-uncertain`, `cli-discard`, `cli-lost-begin`; (c) `start-overlap`, `seat-overlap`, `sr-unchanged`, `sr-hold-epoch`, `sr-negative-wake`; (d) `id-wrong-secret`, `cli-register-wrong` |
| The hold-epoch vector | `sr-hold-epoch`, `st-h` |
| The late-dispatch seat vector | `seat-late-dispatch` |
| The proxy vector | `cli-proxy` |
| State machines round 3, rules 1 to 10 | 1 `seat-late-dispatch`; 2 `cli-first-uncertain`; 3 `seat-overlap`, `st-c2`; 4 `work-reconcile`, `work-reconcile-destination`; 5 `work-remove-holder`, `dep-leave`, `dep-revoke`; 6 `sr-hold-epoch`, `sr-release-uncertain`; 7 `ho-reconcile-scope`; 8 fixture `seated` (a mint leaves the seat `starting`); 9 `sr-negative-wake`, `sr-stale-wake`; 10 `sr-unchanged`, `start-attempt` |
| Store vectors V-a1 to V-j | V-a1 `st-a1`; V-a2 `st-a2`, `cli-replay-not-ok`; V-b `st-b`; V-c1 `st-c1`, `cli-restart-in-flight`; V-c2 `st-c2`, `seat-late-dispatch`; V-d `st-d`; V-e `st-e`, `msg-key-other-op`; V-f `st-f`, `obs-older`; V-g `st-g`; V-h `st-h`, `sr-hold-epoch`; V-i `st-i`, `ho-retry-same-key`; V-j `cli-kill-after-send`, `rh-power-loss` |
| Reopen vectors | `record_corrupt` `st-corrupt`; `migration_required` `st-older-format`, `st-newer-format`; second opener `busy` `cl-run` |
| The durable-publication platform vector | `rh-durable-publication` |

## Later slices

Plan level. Each slice's own mission writes its schemas and vectors first,
under the contract standard's change rule. **Superseded vectors** are slice-1
vectors that pin a slice-1 limit; the slice that lifts the limit replaces each
with a positive vector, and every other slice-1 vector must still pass.

### Slice 2: join and governance complete

- **Surfaces:** workspace mapping in the join flow (`choosing_workspace`, map
  this clone, use the approved clone); `session offer`, `session cancel`;
  `governance inspect`, `governance status`, republication with
  `instruction_changed` and stale acknowledgements; programs (`program
  configure`, `program status`) and program acknowledgements; authentication
  lockouts; `identity renew`, `identity list`.
- **Schema families:** request and response schemas for each new operation;
  join intent states `offered` and `choosing_workspace`; the program record
  and program acknowledgement records (`governance/programs`,
  `membership/acknowledgements` with a program scope); `governance/exceptions`;
  `identity/lockouts`; the `acknowledgement_required` code with its vectors;
  the `instruction_changed` system message body.
- **Supersedes:** `governance/gov-publish-second` (a second publish becomes a
  positive republication vector); the `scope_not_found` menu fallback stays.
- **Done:** every new code has vectors; every slice-1 vector except the
  superseded ones still passes.
- **Binding requirements (WP17 review):**
  - **XV-27.** Republication supersedes `governance/gov-publish-key-reuse`'s
    `unsupported` expectation; its key-reuse check stays. Acceptance: the same
    key with another export is still `retry_key_reused`, and a second publish
    with a fresh key is a positive republication.
  - **D6-L-10, human escalation.** A question for a human approval principal is
    never resolved to an ordinary project role (`role:operator` can be vacant
    or held by an agent). Until a verified operator route exists, `decision
    request` returns an explicit human handoff (`choice_required` with the
    operator as approver and the addressee preserved). Acceptance: with no
    verified route, the request returns the handoff, not `role_vacant`; with a
    session in a role named `operator`, the question still does not go to it.

### Slice 3: work lifecycle complete

- **Surfaces:** cooperative `work cancel` (`force: false`) and `work defer`,
  `capacity request`, relations that limit delivery to a request's two
  parties, the inactivity and gone-assignee stall rules.
- **Schema families:** `work.cancel` request with `force` optional;
  `work.defer`; `capacity.request` and `messaging/capacity`; the `relates_to`
  member of `message.send`; alert rules `inactive` and `assignee_gone`.
- **Supersedes:** none (slice 1 refuses `force: false` by schema, which
  becomes a positive vector).
- **Done:** every obligation and delivery transition of the state machines
  (O3 to O5, D5, D11) has a vector.
- **Binding requirements (WP17 review):**
  - **D6-L-09.** Parking a review before any reviewer takes it (R6-05,
    D6-1372) belongs to the workflow owner (A1), not to `work defer`, which
    only a delivery holder can use. The implementer/reviewer model comparison
    (R6-04) stays with that owner unless `evidence check` gains a contract over
    supplied evidence. Acceptance: with no reviewer available the lead's park
    request is answered by the owner's command; `work defer` from a session
    holding no delivery is `state_conflict`.

### Slice 4: lifecycle and wake

- **Surfaces:** the wake channel's MCP tools; `wake configure`, `wake status`;
  `agent-bus start --resume`; `session stop`; `review run`; the hosted-seat
  backend and the Codex adapter behind the existing seams, including
  standing-seat visibility; the hosted backend's per-suite setting in
  `controller configure` (off is `disabled`, refused while its seats are live,
  resumable after a partial switch) and its state in `controller status`
  (re-baseline, WP17).
- **Schema families:** MCP tool input and output schemas (each returning the
  envelope); `wake.status` and `wake.configure`; `session.stop`; the hosted
  backend's capability report and per-suite setting; the Codex adapter's queue
  handover result.
- **Supersedes:** `seat/seat-report-guards` step with `mode: resume`
  (`unsupported`); `seat/seat-configure` steps with `backend: hosted` and
  `provider: codex` (`unsupported`).
- **Done:** each seam has its second implementation; slice 1's attach
  vectors still pass.
- **Binding requirements (WP17 review):**
  - **XV-24, record ownership.** A per-suite feature record that is valid but
    not owned by the caller, or writable by group or others, is
    `unsafe_location` with zero backend and provider calls. Acceptance: a
    vector writes such a record naming a stand-in executable and asserts the
    refusal and that the stand-in never ran (the frozen Python test at the
    re-baseline asserts the same).
  - **D6-L-12, hosted-backend disable.** Disable succeeds exactly when no
    seat of that backend has a live session or an outstanding dispatch;
    pausing alone does not satisfy it. The refusal returns the ordered seat
    actions that do (pause, then `session stop`, per seat). Acceptance: the
    refusal, executing the returned actions, then a successful disable; and
    `controller status` reports the backend setting, its record source and the
    record's health read (R6-13).
  - **D6-L-13, launch from `start`.** `agent-bus start --project P --role R`
    offers the numbered project/role menu, an invalid or ambiguous parameter
    falls back to that menu, and the descriptive title is checked on resume as
    well as on a new launch. Unattended launch is claimed only for a path
    verified to need no consent prompt. Acceptance: one vector each.

### Slice 5: status and operations

- **Surfaces:** `controller status`, the status pages (plain, server-rendered,
  read API only), per-component heartbeats and counters, structured logs,
  `controller snapshot`, `controller restore`, `controller migrate` (the first
  store migration, format 2).
- **Schema families:** `controller.status`; the snapshot manifest;
  `storage/migrations` records with real rows; store format 2 schemas for every
  family the migration changes; the log line schema.
- **Supersedes:** `store-reopen/st-newer-format` and `st-older-format` gain a
  positive migration path (the refusals stay for formats the binary cannot
  migrate).
- **Done:** every record family has a read (9.7); a migration has positive and
  negative vectors and a rollback rehearsal with outstanding deliveries.
- **Delivery split (recorded 2026-11-30).** Slice 5 is delivered in two parts.
  **5a** (mission `slice-5-status-operations`) delivers the status, logs,
  counters, retention, snapshot, restore and compact surfaces, and the
  `controller migrate` framework with its `--plan` and `--journal` reports.
  The first store migration, format 2, is delivered by slice 2's format-2
  step instead. **5b** (a later mission) holds what needs a real step on top
  of format 2: the format-3 step and its schemas, the real positive and
  negative migration vectors, the superseding of `st-newer-format` and
  `st-older-format`, and the migration half of the rollback rehearsal with
  outstanding deliveries. 5a's restore rehearsal covers outstanding work
  (stalled, never re-offered). A stored restore epoch (CR-S5-7) is also 5b.
- **Binding requirement (WP18 FR-09, retention).** Slice 5 owns retention:
  expiry of settled reservations, replay receipts and superseded observations
  as stated rules with values (9.7), and compaction or snapshot-and-rewrite
  of the store file, which never shrinks on its own. Acceptance: a vector
  that a retention rule deletes only records past their stated age and that
  strict reopen still decodes every remaining record; a measured reopen time
  at the population slice 1's load test recorded (OI-56). Slice 1 deletes
  nothing and slice 7 imports history on top, so this lands before slice 7.

### Slice 6: install, update and rollback

- **Surfaces:** the `install` family, `controller start`, `controller stop`,
  `endpoint move`; the service unit on each platform.
- **Schema families:** `install.plan`, `install.apply`, `install.status`,
  `install.verify`, `install.rollback`, `install.repair`, `install.remove`;
  the install pointer and update journal records; the release manifest.
- **Supersedes:** none.
- **Done:** the contract tests pass on Linux, macOS and Windows.
- **Binding requirements (WP17 review):**
  - **D6-L-11.** Registering an approved suite for machine updates belongs to
    the install owner, not to `evidence collect`. Acceptance: after
    registration the next `install plan` includes the suite, and its data is
    not moved.
  - **D6-L-15.** `install plan` returns numbered release and scope choices,
    each with its approver and exact command; `install status` returns the
    original resume command for an interrupted operation (not `install
    repair`). Acceptance: a stale approval and an interrupted apply, each with
    its vector.
  - **XV-27, FR-009 rollback.** A concrete rollback scenario: update with a
    pending delivery and an open obligation, fail the new release's health
    check, roll back; the delivery is still pending and the obligation open.

### Slice 7: cutover (phase 6)

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

- **Surfaces:** `controller migrate` with an explicit source (the one-time
  import), `cutover inspect`, `snapshot`, `verify`, `restore`, `remove`.
- **Schema families:** the import source manifest, the identifier map, the
  cutover journal, the reverse export, the `legacy` member on imported records,
  `messaging/legacy_cursors`.
- **Supersedes:** none.
- **Done:** per machine, on Kent's go, with the cutover requirements register
  that the consolidation of this design records; the transitional `cutover`
  component is deleted after the last rollback window closes (9.16).

## Changes to the design inputs

Slice 1's contracts settle these points. None changes a charter principle.
They are recorded here for the consolidation of the design package.

1. **Catalogue additions** (contract standard change rule): `choice_required`
   (refused, exit 2, 409; message "A decision is needed before this can go
   ahead; no session or launch was created.") with its vectors, so the
   catalogue has 59 codes; `could_not_check` gets HTTP 503 for the server's own
   seat checks. `acknowledgement_required` stays requested for slice 2.
2. **Slice-1 membership under the lean rule.** Moved to later slices because
   the fixed minimum does not need them: `controller start`, `controller
   status`, `governance inspect`, `install apply`, `install status`, `session
   cancel`, `session offer`, `wake status`, cooperative `work cancel`, `work
   defer`, the wake channel's MCP tools, workspace mapping in the join flow.
   In slice 1: `agent-bus attach` (minimal), `session leave`, `identity
   revoke` and forced `work cancel`; `controller configure`, `install
   configure` and the health reads for bootstrap.
3. **Stall detection is in slice 1**, so `manager/alerts` is a slice-1 family.
4. **Store field names** keep public vectors free of secret-shaped keys:
   `hash` (the data model's `secret_hash`), `base` (its `base_credential`).
   Seat reports and wake notifications are `status/observations` records of
   subjects `seat_report` and `wake_notification`.
5. **Seat start replay (V-c2 against the state machines).** The data model's
   V-c2 gives `busy` to the original key and `could_not_check` to a fresh key
   after a restart; the state machines say a replay of a `starting` or
   `uncertain` start gets that state's result. Slice 1 follows V-c2: the
   reserving key is `busy` while its reservation is in progress, whatever the
   seat state, and a fresh key gets the state's result. This narrows the
   state machines' replay sentence; the state machines now carry the narrowed
   rule (seat machine, replay paragraph), so no edit remains (WP18 FR-07).
6. **Continuity proof.** A rejoin from `gone` is authenticated by the gone
   session's own bearer, which proves the same conversation; the base bearer
   alone cannot recover a gone session. A launched conversation's reference is
   minted by the server at reservation and passed to the provider, so only
   that conversation can bind to the launch.
7. **Workspace.** A seat carries one operator-approved workspace; a start
   without one, or for a role that needs approval per conversation, is
   `choice_required`.
8. **Readings stated as rules.** Every fresh `seat pause` advances the hold
   epoch; releasing a hold while the seat is `uncertain` clears the hold only;
   a roster with no eligible candidate is `ok` with a warning; a removed or
   retired session's bearer answers `not_member`, a `gone` one
   `session_expired`; a wrong bearer kind is `forbidden`; catalogue next-step
   text is carried verbatim and the filled command is `next_step.command`;
   effects are listed for writes that change several records; times carry
   exactly three fractional digits; the endpoint file, not the store, tells a
   local client where the server listens.

## Charter conformance

- Slice 1 meets the fixed minimum element by element ([table](#the-fixed-slice-1-minimum)).
- 9.2: every slice-1 surface has its schema, its vectors and a black-box test
  description before any implementation; later slices write theirs first.
- 9.10: each seam has one slice-1 implementation (Claude Code with the terminal
  backend); the others answer `unsupported` with vectors.
- Section 5: sized for the thin slice and its seams; later slices are plan
  level.
- Section 10: spec-kitty owns mission state; no slice stores it.

This plan departs from no charter principle and proposes no amendment of its own; slice 1's handover writes before their first adapter are the target design's AP-4 (9.10; WP18 FR-03).

## For the approval summary

- Slice 1 is larger than the charter's one-sentence phase 4 suggests, because
  the fixed minimum's seven semantics need seats, the wake channel, handover,
  departures and the manager. Its sizing under the lean rule is for the
  approval summary to confirm.
- Three slice-1 behaviours are proved only by rehearsal or live check: the
  power-loss and durable-publication vectors, and the beside-the-current-system
  done criterion.

## Round 2 changes

Round 1 was reviewed on 2026-11-28 by Codex `gpt-6.2-astra` at effort max
(read-only): an approval review with 14 blockers and 2 notes, and a blind
derivation from the package alone with 45 questions. Every finding was fixed in
the package; the local derivation record maps each question to its change.

| Finding | Change |
|---|---|
| 1 Attach deferred | `agent-bus attach` in slice 1 with its MCP handshake, heartbeat and wake hint; `start-wake-hint`; only the refresh carries an Idempotency-Key |
| 2 Launch and rejoin authority | Continuity proof by the gone session's bearer; launch conversation minted and checked; seat workspace; `choice_required` starts |
| 3 Leave, revoke, forced cancel | `session.leave`, `identity.revoke`, forced `work.cancel` with `external_effect` `unknown`; `departures`, `work-force-cancel` |
| 4 Resource-scoped authorization | `respond` enforced; delivery visibility scoped to the project; held reads reauthorized; `msg-reply-no-respond`, `msg-delivery-other-project`, `msg-held-read` |
| 5 Reconciliation and a second effect | Scoped caller (`forbidden`); evidence carries the delivery's effect key; provider double counts one effect; `ho-reconcile-scope`, `ho-retry-same-key`, `work-reconcile-destination` |
| 6 Late dispatch and vector 6 | Release only on one report with both facts; `start-overlap` and `start-attempt` through the terminal seam count one backend session |
| 7 Hold epoch | Every fresh pause or release advances the epoch; `sr-hold-epoch` |
| 8 V-c2 | Reserving key `busy`, fresh key `could_not_check`; reconciled in [Changes](#changes-to-the-design-inputs) item 5 |
| 9 Normalization and begin replay | WP13 normalization; `msg-reorder`; `work.begin` `current`; `cli-lost-begin` |
| 10 Vector 5 | Relay matches the keyed write; `applied`, `unknown`, `kept` |
| 11 Persisted V-a2, V-e, V-b | `st-a2`, `st-e`, `st-b` with heartbeats stopped |
| 12 `--root` discovery | `endpoint.json`; `cli-root-read`; listen-only reconfiguration |
| 13 Scope and effects | `scope` on every successful read; `work.assign` `effects` |
| 14 Later slices | Schema families and superseded vectors per slice; slice 2 done criterion |
| Notes 15, 16 | `choice_required` message; validator committed with its command and version recorded |
