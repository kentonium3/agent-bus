# Target design: the agent-bus control suite

> **History.** This is the design that Agent Bus was built from, approved on 2026-11-28. Read it for the reasons behind the design, not for what runs today: use [architecture](../architecture.md) for that, and see [how the design and the code differ](README.md#where-the-code-differs-from-the-target-design). Some of its sections open with "Superseded by fix forward". That note covers only its own section, which describes a move from an older system that was planned and then dropped.

**Status:** design for Kent's approval. This is the program's one planned gate
(charter section 2). Nothing here is adopted until Kent approves it.
**Date:** 2026-11-28; round 2 the same day (see [Round 2 dispositions](#round-2-dispositions)).
**Author:** Claude Opus 5.5 (architect role).
**Inputs:** the [research brief](research-brief.md) and the
[contract standard](contract-standard.md), which this design builds on; the
program charter, section 9 (principles, cited as "9.3" for principle 3) and
section 10 (design rules); the refreshed architecture review, the surface
inventory, the Directive 6 audit, the Directive 7 vestige list and the roadmap
requirements of this design package, which stay in the private repository and
are described here by capability.
**Companion:** [state machines](state-machines.md), which gives the session,
seat, message, delivery, obligation and join machines and the end-to-end
delivery table.

## Contents

1. [Summary](#summary)
2. [Scope and the lean rule](#scope-and-the-lean-rule)
3. [Level 1: context](#level-1-context)
4. [Level 2: containers](#level-2-containers)
5. [Level 3: components](#level-3-components)
6. [Record ownership](#record-ownership)
7. [Seams](#seams)
8. [Core semantics built in the slice](#core-semantics-built-in-the-slice)
9. [Join and launch](#join-and-launch)
10. [Command catalogue](#command-catalogue)
11. [Capability join by surface id](#capability-join-by-surface-id)
12. [Keep-pending items](#keep-pending-items)
13. [Principle traceability](#principle-traceability)
14. [Amendment proposals](#amendment-proposals)
15. [Third-party Go modules](#third-party-go-modules)
16. [Size estimate and reconciliation](#size-estimate-and-reconciliation)
17. [Hand-off to the store design and the slice plan](#hand-off-to-the-store-design-and-the-slice-plan)
18. [Decisions](#decisions)
19. [Round 2 dispositions](#round-2-dispositions)
20. [Round 3 (scoped, lead ruling)](#round-3-scoped-lead-ruling)

## Summary

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

The target is one Go binary per OS and architecture, run in three roles: a
**bus server** per hat, supervised by the OS service manager; a short-lived
**CLI**; and a **wake channel** that the provider launches once per agent
conversation. The server holds every durable bus record in one embedded store,
and each record has exactly one owning component. Machines keep only their
credential, their install and in-flight write attempts; restart and rejoin need
nothing looked up locally.

Thirteen product components, two shared libraries and one transitional
component replace 117 Python modules, the Node wake channel, the two Go
services and the deploy installers. The design keeps one way to do each job:
the 89 commands proposed by the Directive 6 audit become 76 target commands:
68 kept, 21 merged or renamed into 6 new names and existing ones, and 2 new
commands, plus 2 internal entry points and 3 internal writes used by the wake
channel.

Delivery is at least once with explicit acknowledgement. Reading never
consumes; a handover to a provider never consumes; a delivery that may have had
an effect outside the bus stalls for reconciliation and is retried only with
evidence. Work requests open obligations that only the assignee's guarded
`work finish` reply discharges.

The size decision figures (WP18 FR-06, FR-07) are the high end with the
store design's engine, **33,500 for the full target and 30,500 at steady
state** (after the transitional cutover importer is deleted), against the
SC-004 budget of 30,404: **96 lines over at steady state**, 296 with the
hosted-backend switch. The revised low (19,750) and central (26,625)
estimates, which apply the reconciled component bands, fit. The earlier 19,350
and 26,725 are historical. The single table, its assumptions and the proposed
disposition are in
[Result and disposition](#result-and-disposition).

## Scope and the lean rule

- **Sized for the thin slice and its seams** (charter section 5). The slice is
  one server and store, join, send, read, one lead and one worker, on its own
  bus root and hat beside the current system (charter section 2). Every
  component below is designed in full, but each seam has only the
  implementation the slice needs (9.10).
- **spec-kitty owns mission state** (section 10). The bus carries assignment,
  wake, replies and acknowledgements. No component stores work package state,
  lanes, claims, verdicts or consolidation. A work request may carry an
  external work package reference, which the bus stores as an opaque string.
- **Charter principles are fixed inputs.** Where the design needs a change, it
  is written as an [amendment proposal](#amendment-proposals) for Kent.

## Level 1: context

```mermaid
flowchart LR
    operator([Operator])
    lead([Lead agent])
    worker([Worker agent])
    subgraph suite [agent-bus control suite]
        bus[agent-bus]
    end
    providers[Provider CLIs: Claude, Codex]
    sk[spec-kitty: mission state and charter content]
    backends[Lifecycle backends: terminal multiplexer, hosted seats]
    osm[OS service manager]
    repo[Public source repository: releases and CI]
    browser[Browser]
    operator -->|approves, configures, starts| bus
    operator -->|reads status pages| browser
    browser -->|read API| bus
    lead -->|assigns, reads roster, discusses| bus
    worker -->|joins, begins and finishes work| bus
    bus -->|launches and wakes conversations| providers
    providers -->|run| lead
    providers -->|run| worker
    bus -->|starts and probes sessions| backends
    bus -->|reads compiled charter export| sk
    lead -->|records mission transitions| sk
    osm -->|supervises the server| bus
    bus -->|fetches verified releases| repo
```

| Actor or system | Relation to the bus |
|---|---|
| Operator | The human who approves join decisions that need approval, configures projects and governance, starts agents, installs and updates releases, and reads status. Decision rights follow charter section 4. |
| Lead agent | A provider conversation joined as a project lead: reads the roster, assigns work, discusses, receives results and stall alerts. |
| Worker agent | A provider conversation joined as a worker: begins and finishes assigned work, discusses, reports progress. |
| Provider CLIs | Claude Code (slice 1) and Codex (seam only). They run the conversations, launch the wake channel per conversation and accept wake hints. |
| spec-kitty | Owns mission state and charter content. The bus reads its compiled charter export as a governance source and never writes mission state. |
| Lifecycle backends | A terminal multiplexer (slice 1) and hosted seats (seam only) start, probe and stop agent sessions. |
| OS service manager | Supervises the bus server; the binary never daemonizes itself (research brief area 3). |
| Public source repository | Publishes the verified release artefacts and runs CI on Linux, macOS and Windows. |
| Browser | Renders the server's plain status pages, which use only the documented read API (9.9). |

## Level 2: containers

```mermaid
flowchart TB
    subgraph server_machine [Server machine, one suite per hat]
        server[Bus server role: agent-bus controller run]
        store[(Bus store: one embedded database per bus root)]
        server -->|single process writes| store
    end
    subgraph agent_machine [Agent machine]
        cli[CLI role: agent-bus command]
        wake[Wake channel role: agent-bus attach, one per conversation]
        files[(Machine files: credential, install pointer and releases, attempt records)]
        cli --> files
        wake --> files
    end
    provider[Provider CLI]
    browser[Browser]
    cli -->|HTTPS, envelope| server
    wake -->|HTTPS long poll, claim, acknowledge| server
    provider -->|launches over stdio| wake
    browser -->|HTTPS, read API pages| server
```

| Container | Runs as | Holds | Talks to |
|---|---|---|---|
| **Bus server** | `agent-bus controller run`, under the OS service manager (one native unit; the slice exercises one platform's manager). Foreground, no daemonizing; exit codes carry restart intent (research brief area 3, item 2). | Nothing outside the store. | The store (only writer); every client over HTTPS with the one envelope. |
| **Bus store** | One embedded transactional database file under the bus root, opened by the server process alone. | Every durable bus record (see [Record ownership](#record-ownership)). | The server process only. |
| **CLI** | `agent-bus <command>`, short-lived, on any machine with a credential for the bus. | Nothing in memory between runs. | The server over HTTPS; local machine files; the OS service manager for local service commands. |
| **Wake channel** | `agent-bus attach`, started by the provider for one conversation only (an MCP stdio server for Claude Code). Never loaded for every session through user settings. | Nothing durable. | The server (long poll, claim, acknowledge, heartbeat); the provider over stdio. |
| **Machine files** | Owner-only files on each machine. | The base and session credentials, the install pointer with its releases, the update journal, and the CLI's in-flight write attempts. | The CLI and the wake channel. |

The same binary contains all three roles (9.13), so client and server always
move together and a version mismatch is `version_unsupported`, never a
compatibility window (9.15).

## Level 3: components

```mermaid
flowchart TB
    subgraph server [Bus server]
        api[api]
        identity[identity]
        governance[governance]
        membership[membership]
        messaging[messaging]
        roster[roster]
        manager[manager]
        status[status]
        storage[storage]
    end
    subgraph client [CLI]
        cli[cli]
        launcher[launcher]
        install[install]
        cutover[cutover, transitional]
    end
    subgraph attach [Wake channel]
        wake[wake]
    end
    libs[shared libraries: contract, platform]
    cli --> api
    launcher --> api
    wake --> api
    api --> identity
    api --> governance
    api --> membership
    api --> messaging
    api --> roster
    api --> status
    messaging --> roster
    roster --> messaging
    roster --> membership
    roster --> status
    manager --> messaging
    manager --> membership
    membership --> identity
    membership --> governance
    identity --> storage
    governance --> storage
    membership --> storage
    messaging --> storage
    manager --> storage
    status --> storage
```

Every component is linked into the same binary; the diagram groups them by the
role that runs them. `contract` and `platform` are libraries used by all.
`roster` and `messaging` depend on each other inside one transaction:
`messaging` calls `roster` at publish, and `roster` reads `messaging`'s open
obligations for capacity. `manager` reads session liveness from `membership`.
`roster` reads `messaging` and `membership` only through their read
interfaces, inside the caller's transaction, and owns no records (WP18
FR-12).

| Component | Container | Responsibility (one sentence) | Owned state (single writer) |
|---|---|---|---|
| `api` | Server | Serves every server operation over HTTPS with strict decoding, size limits, authentication and the one envelope. | None |
| `storage` | Server | Gives the other server components ACID transactions over one embedded store file, with strict record decoding and explicit migrations. | Store format version and migration journal, the store-wide generation counter, and the one retry-key registry for every keyed write |
| `identity` | Server | Issues, verifies, rotates and revokes credentials and checks capabilities per actor and resource. | Base credentials, session credentials (hashes only), capability grants, revocations, issuance policy, lockout counters |
| `governance` | Server | Compiles the governance source into effective, digested scoped policy (instructions, grants, limits, exceptions), and holds the project and program registry. | Programs, projects, roles and roster slots, approvals (workspace mappings, lead intents, policy publications), policy revisions with digests, named exceptions |
| `membership` | Server | Runs the join flow and owns who is present where: agents, sessions with their leases, acknowledgements and seats. | Agent registrations, join intents, sessions, project and program acknowledgements, seats with launch reservations |
| `messaging` | Server | Commits messages with their deliveries and obligations, and enforces the delivery and obligation machines. | Messages and the store-wide sequence, deliveries (consumption and handover, each with its stable effect key), read cursors, obligations keyed by (request, assignee), capacity proposals |
| `roster` | Server | Applies the one assignment eligibility rule, for the lead's roster read and for revalidation at publish. | None |
| `manager` | Server | Detects stalled work by rule and escalates it to the lead as an alert. | Stall alert records |
| `status` | Server | Ingests health and presence observations, keeps counters, and renders the status pages from the read API. | Observations, counters |
| `cli` | CLI | Parses the one grammar, sends requests, renders the envelope and exit code, and keeps the attempt and credential stores. | Local attempt records, local credential store |
| `launcher` | CLI | Starts, resumes and stops agent conversations through the lifecycle backend and provider adapter seams. | None (launch reservations live in `membership`) |
| `install` | CLI | Installs, updates and rolls back the one binary behind one pointer and manages the server's service unit. | Install pointer, release directory, update journal, service unit files, local bus configuration, provider assets |
| `wake` | Wake channel | Waits on the documented read for its conversation's deliveries and hands them to the provider as wake hints or confirmed handovers. | None |
| `contract` | Library | Defines the envelope, the catalogue registry loaded from one source file, the strict decoder and RFC 8785 canonical JSON. | None |
| `platform` | Library | Gives one implementation of atomic file replace, owner-only permissions, locks and process probes for Linux, macOS and Windows. | None |
| `cutover` | CLI, transitional | Imports the current system's records and receivers at cutover and manages legacy artefacts until the last machine has moved. | Cutover journal |

**Binding the contract standard's provisional owner names.** The catalogue's
owner column used six provisional names. They bind as follows.

| Provisional owner | Target component |
|---|---|
| `cli` | `cli` |
| `api` | `api` |
| `store` | `messaging` for `retry_key_reused`, `recipient_unknown`, `lease_not_held`, `reply_target_invalid`; `membership` for `session_expired`, `not_member`, `role_vacant`; `storage` for `record_corrupt`, `migration_required` |
| `credentials` | `identity` |
| `install` | `install` |
| `lifecycle` | `membership` for `operator_stopped` (an operator hold on a seat); `wake` for `channel_not_ready` |

### Component: api

- **Responsibility:** serves every server operation over HTTPS with strict
  decoding, size limits, authentication and the one envelope.
- **Owned state:** none. Every request is handled by the owning component.
- **Interfaces:** one route per server operation, derived by rule: reads are
  `GET /v1/<noun>/<verb>`, writes are `POST /v1/<noun>/<verb>`. Health:
  `GET /v1/health/live` and `GET /v1/health/ready`. Status pages under `/`.
  The long poll is `message read` with a wait; SSE is a later framing of the
  same read (research brief area 2).
- **Seams:** calls the credential issuer for every request.
- **Rules:** TLS under the install's pinned trust root; no redirects; size
  limits before decoding; request bodies decoded strictly (no unknown,
  duplicate or case-folded members); 401 and 403 kept distinct and
  authentication failure opaque; a held long poll rechecks authorization before
  releasing data; panics recovered into `internal_error`.
- **Principles:** 9.2, 9.6, 9.9, 9.11, 9.14.
- **Replaces:** the current HTTP server and its five-plus error shapes, the
  release routes (the server can serve its own installed release directory
  read-only as one release source), and the server entry point.

### Component: storage

- **Responsibility:** gives the other server components ACID transactions over
  one embedded store file, with strict record decoding and explicit migrations.
- **Owned state:** the store format version and the migration journal; the
  store-wide **generation** counter, advanced by every committed write and
  stamped on each record written (rollback and restore compare it); and the
  **one retry-key registry** for every keyed write of every owner. It
  writes no domain record of its own; a transaction may contain records of
  several owners, each written by its owner's code. The registry's
  reservation is written through `storage`'s write wrapper inside the owner's
  transaction, compares the operation and the full canonical intent, and
  names the effect's owner (data model, DM-04 and DM-06).
- **Interfaces:** in-process transactions; `controller migrate`,
  `controller snapshot`, `controller restore`.
- **Seams:** the storage engine (an internal interface, chosen by the store
  design; see [hand-off](#hand-off-to-the-store-design-and-the-slice-plan)).
- **Principles:** 9.3, 9.5, 9.15.
- **Replaces:** the per-domain file layouts, the four lock helpers and the
  separate serializers of the current system.

### Component: identity

- **Responsibility:** issues, verifies, rotates and revokes credentials and
  checks capabilities per actor and resource.
- **Owned state:** base credentials, session credentials (hashes only),
  capability grants, revocations, issuance policy, lockout counters.
- **Interfaces:** `identity register`, `identity issue`, `identity renew`,
  `identity revoke`, `identity list`, `identity configure`; the in-process
  authenticate and authorize calls used by `api`.
- **Seams:** implements the credential issuer seam with the bus's own token
  store.
- **Rules:** opaque random bearer tokens stored as hashes and compared in
  constant time; each bound to one bus origin and hat; a session credential
  holds at most its base's capabilities and ends with the session; the client
  generates the session secret and registers only its hash, so a join is
  retryable with no recoverable secret on the server; revoking a base
  credential retires every session derived from it at once; a wrong
  registration secret is `unauthenticated`, end to end (rule (d)); a bearer
  travels only on a direct TLS connection to its bus origin (see `cli`).
- **Principles:** 9.11, 9.3, 9.5.
- **Replaces:** the current identity, credential, hat and registration
  modules, including the onboarding handover that persisted a recoverable
  session secret.

### Component: governance

- **Responsibility:** compiles the governance source into effective, digested
  instructions and grants, and holds the project and program registry.
- **Owned state:** programs, projects, roles and roster slots (role, limit,
  capacity per member, whether the role needs approval per conversation),
  approvals (workspace mappings, lead intents bound to a join intent, policy
  publications bound to a policy digest), policy revisions with their digests,
  named exceptions with their validity.
- **Interfaces:** `governance plan`, `governance publish`, `governance
  inspect`, `governance status`, `project configure` (which also records the
  operator's approvals of workspace mappings and lead intents, each bound to
  one join intent), `project status`, `program configure`; in-process
  effective-policy lookups. The operator's approval of a policy is
  `governance publish` run with the operator credential and the planned
  digest.
- **Seams:** implements the governance source seam: a program default plus
  project exceptions, compiled from spec-kitty's charter export.
- **Rules:** one **policy digest** per scope (program, or project and role):
  SHA-256 over the RFC 8785 form of the whole effective scoped policy, that is
  instructions, grants, limits and applicable exceptions together. `governance
  plan` returns that digest; the operator approves exactly that digest;
  `governance publish` recompiles and, in one transaction, verifies that the
  recompiled digest equals the approved one and that the expected revision is
  current, or refuses with `approval_stale` and applies nothing. So a grant or
  limit cannot widen between plan and publish while the instruction text stays
  the same. Agents acknowledge the same digest, so any policy change, including
  a grant change, marks affected acknowledgements stale (session machine).
- **Principles:** 9.1, 9.3, 9.10, section 10 governance seam and boundary.
- **Replaces:** the role pack compiler, the project registry and the role pack
  rollout tooling.

### Component: membership

- **Responsibility:** runs the join flow and owns who is present where:
  agents, sessions with their leases, acknowledgements and seats.
- **Owned state:** agent registrations (bare agents with machine, provider,
  model and declared capabilities), join intents with their choices (each
  bound to its principal, conversation, hat, origin, chosen scope and the
  digest presented), sessions
  with leases and presence, project acknowledgements (conversation, hat,
  project, role, policy digest), program acknowledgements (conversation,
  program, program digest), seats with their launch reservations (launcher
  principal, launch id, resume or new) and conversation references for resume.
- **Interfaces:** `session join`, `session offer`, `session cancel`, `session
  refresh`, `session leave`, `session remove`, `session status`, `governance
  acknowledge`, `seat configure`, `seat pause`, `seat report`, `seat status`,
  `wake configure`, `program status`, and the server side of `agent-bus start`
  (launch choices and the seat reservation).
- **Seams:** caller of the governance source (instructions and digest) and the
  credential issuer (session credentials).
- **State machines:** session, seat, join flow.
- **Principles:** 9.3, 9.4, 9.5, 9.7, section 10 leases and stale-session
  expiry.
- **Replaces:** sessions, enrollment, onboarding, participation, handover and
  the seat operations of the current system.

### Component: messaging

- **Responsibility:** commits messages with their deliveries and obligations,
  and enforces the delivery and obligation machines.
- **Owned state:** messages and the store-wide sequence, deliveries, each
  session's read cursor, obligations keyed by (request, assignee), capacity
  proposals. Its writes' retry-key reservations live in `storage`'s registry.
- **Interfaces:** `message send`, `message reply`, `message read` (with an
  optional bounded wait), `message ack`, `message delivery`, `message plan`,
  `message reconcile`, `work assign`, `work begin`, `work finish`, `work
  defer`, `work cancel`, `work read`, `capacity request`; the handover claim
  and confirmation writes used by the wake channel (`wake.handover_claim`,
  `wake.handover_confirm`).
- **Seams:** none; it calls `roster` at publish time and `membership` and
  `governance` for authority, inside the same transaction.
- **State machines:** message, delivery, obligation; the end-to-end delivery
  table.
- **Principles:** 9.3, 9.4, 9.5, 9.6, 9.7, section 10 no lost messages,
  obligations, unified kinds.
- **Replaces:** the generic channel store, program and project conversations,
  addressing, the reply guard, work dispositions, proposals and the seat
  delivery ledger.

### Component: roster

- **Responsibility:** applies the one assignment eligibility rule, for the
  lead's roster read and for revalidation at publish.
- **Owned state:** none. It is a pure projection over `membership`,
  `messaging` and `status`.
- **Interfaces:** `project roster` (assignable workers, and separately the
  available agents that are on no project yet); the in-process eligibility
  check that `work assign` runs in its transaction and that `agent-bus start`
  runs before returning `unchanged`.
- **Principles:** 9.1, 9.3, 9.8, section 10 lead roster.
- **Replaces:** the seat roster and the private operator projection used for
  assignment.

### Component: manager

- **Responsibility:** detects stalled work by rule and escalates it to the
  lead as an alert.
- **Owned state:** stall alert records (rule, obligation or delivery, episode),
  so an alert is raised once per episode.
- **Interfaces:** none agent-facing. It sends `alert` messages through
  `messaging` as the system sender. It never transitions mission state, never
  assigns or reassigns, and never changes another component's records.
- **Principles:** 9.1, 9.7, section 10 stall detection.
- **Replaces:** the current manager. The manager relay is not rebuilt (see
  [keep-pending items](#keep-pending-items)).

### Component: status

- **Responsibility:** ingests health and presence observations, keeps
  counters, and renders the status pages from the read API.
- **Owned state:** observations (component heartbeats with their stated
  interval, wake channel presence and readiness, provider readiness, install
  reports with release identity) and counters.
- **Interfaces:** `controller status`, `wake status`; the observation write
  `observation.report`; the status pages (server-rendered, plain, served from the binary,
  using only documented read routes).
- **Rules:** every fact carries its source, scope and observation time;
  staleness is computed once from the stated interval; an unreachable source
  is `unknown`, never false (9.6).
- **Principles:** 9.7, 9.9, 9.14, section 10 API first.
- **Replaces:** the observation adapter, the operator view, the Python
  dashboard and the Go observer service.

### Component: cli

- **Responsibility:** parses the one grammar, sends requests, renders the
  envelope and exit code, and keeps the attempt and credential stores.
- **Owned state:** local attempt records (key, intent fingerprint, attempt
  reference and the full intent, including a body read from stdin) until
  settled or discarded; the local credential store (owner-only, the OS
  protection on Windows).
- **Interfaces:** every agent-facing command in the
  [catalogue](#command-catalogue). The command table is data loaded from the
  catalogue source, so help, grammar and the operation names cannot drift.
- **Rules:** the contract standard whole: one envelope, exit from status, one
  JSON document on stdout under `--json`, no echo of secrets or request
  values, the post-send rule for lost replies, an attempt settled only by a
  verified outcome (rule (b)), and pass-through of server 401 and 403
  envelopes without rewrapping (rule (d)).
- **Credential transport:** the HTTP transport that carries a bearer has proxy
  selection disabled: it ignores `HTTPS_PROXY`, `HTTP_PROXY`, `ALL_PROXY` and
  any system proxy setting, and always connects directly to the provisioned
  origin, then verifies the pinned root and the hostname before sending the
  credential. Selecting a bus root's endpoint (`--root`) changes only the
  address dialled: the endpoint's origin, hat and trust root must match the
  ones the credential was provisioned with, or nothing is sent. A contract vector sets a proxy variable to a listening test
  proxy and asserts that the proxy receives no connection and the request
  reaches the bus directly.
- **Principles:** 9.6, 9.8, 9.11, section 10 contract standard.
- **Replaces:** the main CLI and its per-family front ends, the client HTTP
  transports, the local context resolution and the Windows credential helper.

### Component: launcher

- **Responsibility:** starts, resumes and stops agent conversations through
  the lifecycle backend and provider adapter seams.
- **Owned state:** none. The launch reservation is in `membership`; process
  and terminal evidence belongs to the backend.
- **Interfaces:** `agent-bus start`, `session stop`, `review run`.
- **Seams:** caller of the lifecycle backend (terminal in slice 1; hosted seats
  later) and the provider adapter (Claude Code in slice 1; Codex later).
- **Rules:** always sets the descriptive title, `<project> <role> @<machine> ·
  <name>`, from current membership on launch and on resume; passes the wake
  channel to the launched conversation only, never through user-level
  settings.
- **Principles:** 9.1, 9.10, section 10 lifecycle seam.
- **Replaces:** the restart command, self-restart, the seat launch text, the
  managed wake launcher, conversation discovery and the hosted-seat adapter.

### Component: install

- **Responsibility:** installs, updates and rolls back the one binary behind
  one pointer and manages the server's service unit.
- **Owned state:** the install pointer, the release directory, the update
  journal, the service unit files, the local bus configuration (origin, trust
  root, hat) and the provider assets (the agent skill and the per-conversation
  wake channel configuration).
- **Interfaces:** `install plan`, `install apply`, `install status`, `install
  verify`, `install rollback`, `install repair`, `install remove`, `install
  configure`, `controller configure`, `controller start`, `controller stop`,
  `endpoint move`.
- **Rules:** a release is one verified artefact per OS and architecture;
  install, update and rollback are file operations behind one pointer (a
  symbolic link, a junction on Windows); every step is journalled after its
  check; the four failed-update results of the contract standard; a machine
  update carries the suites registered on it; a lifecycle backend other than
  the terminal is turned on per suite with `controller configure` and is
  `disabled` until then (see Seams).
- **Principles:** 9.13, 9.6, 9.15, 9.16.
- **Replaces:** the managed install, update, release source, apply, flip,
  pointer and package modules; machine apply, registry and references; the Go
  upgrade service and its choice and probe binaries; the deploy installers;
  the per-suite hosted-backend feature switch and record (re-baseline).

### Component: wake

- **Responsibility:** waits on the documented read for its conversation's
  deliveries and hands them to the provider as wake hints or confirmed
  handovers.
- **Owned state:** none. Deliveries, claims and presence are server records,
  so a restarted wake channel resumes from the server: it reconnects with the
  conversation's stored session bearer, rejoins with continuity after a lease
  expiry, and redeems a launch only on first start (WP17 ARCH-03, XV-12).
- **Interfaces:** `agent-bus attach` (provider-launched); MCP tools that expose
  bus operations and return the one envelope, with the error flag set exactly
  when the status is not `ok`; the heartbeat that renews the session lease.
- **Seams:** caller of the provider adapter for wake and handover.
- **Rules:** a wake hint is idempotent, may repeat and records only an
  observation; a handover that can start a turn is claimed with
  `wake.handover_claim` first and confirmed with `wake.handover_confirm` after
  the provider accepts it, passing the delivery's stable **effect key** (the
  same for every claim of that delivery; the per-claim handover epoch only
  fences confirmations inside the bus) as the provider's idempotency key
  where the provider enforces one; an unconfirmed handover
  becomes `handover_uncertain`, never consumes the delivery and leaves the
  session live (state machines, delivery and R4); nothing is notified or
  handed over for a paused seat or for program content the conversation has
  not acknowledged.
- **Principles:** 9.5, 9.9, 9.10, section 10 no lost messages.
- **Replaces:** the Node channel, the Python wake bridge, the wake root,
  enable, holder and status modules, the MCP server and the seat bridge.

### Component: contract

- **Responsibility:** defines the envelope, the catalogue registry loaded from
  one source file, the strict decoder and RFC 8785 canonical JSON.
- **Owned state:** none.
- **Principles:** 9.2, 9.6.
- **Replaces:** the wake and update result vocabularies, the canonical JSON
  module and output framing.

### Component: platform

- **Responsibility:** gives one implementation of atomic file replace,
  owner-only permissions, locks and process probes for Linux, macOS and
  Windows.
- **Owned state:** none.
- **Principles:** 9.11, 9.13.
- **Replaces:** the duplicated lock helpers, Windows replace retries and
  permission checks spread across the current modules.

### Component: cutover

- **Responsibility:** imports the current system's records and receivers at
  cutover and manages legacy artefacts until the last machine has moved.
- **Owned state:** the cutover journal.
- **Interfaces:** `controller migrate` with an explicit source (the import),
  `cutover inspect`, `cutover snapshot`, `cutover verify`, `cutover restore`,
  `cutover remove`.
- **Principles:** 9.15, 9.16. Transitional (Directive 7): its owner is the
  program lead and it is deleted after the last machine's cutover closes its
  rollback window. **Removal date** (9.16; WP18 FR-11): the planned end of
  the phase-6 cutover mission, fixed when phase 6 is scheduled, with the
  condition above as the trigger. A calendar date is not given now because
  both ends are Kent's decisions (the go for each machine's cutover and the
  close of its rollback window); stating the date as "phase-6 end, triggered
  by the last window's close" is a reading of 9.16 recorded for Kent, as the
  data model records its reading of "one machine at a time". If Kent rejects
  the reading, the phase-6 mission states a calendar date when it is
  planned.
- **Replaces:** wake receiver adoption, and the cleanup runbooks' manual
  legacy steps.

## Record ownership

Every persisted record has exactly one owner (9.3). Everything else reads it
through the owner's interface. A write's retry-key reservation is written in
the same transaction as the record it creates, into the one registry that
`storage` owns, and names the record's owner: separate registries per owner
could not detect a key reused across owners (data model, DM-04).

| Record | Owner | Where |
|---|---|---|
| Store format version, migration journal, generation counter, retry-key registry | `storage` | Store |
| Base credential, session credential (hashes), capability grant, revocation, issuance policy, lockout counter | `identity` | Store |
| Program, project, role and roster slot, workspace approval, policy revision and digest, named exception | `governance` | Store |
| Agent registration, join intent, session, acknowledgement, seat and launch reservation | `membership` | Store |
| Message, sequence, delivery (with its effect key), read cursor, obligation (keyed by request and assignee), capacity proposal | `messaging` | Store |
| Stall alert record | `manager` | Store |
| Observation, counter | `status` | Store |
| Attempt record, local credential store | `cli` | Machine files |
| Install pointer, release directory, update journal, service unit, local configuration, provider assets | `install` | Machine files |
| Cutover journal | `cutover` | Machine files, transitional |

Two things are deliberately not records. Read projections (the roster, status
pages) are computed from their owners. Provider and backend evidence (a
terminal session, a provider conversation) belongs to the provider or backend
and is only observed.

## Seams

Each seam is an interface from day one with only the implementations the slice
needs (9.10). Failure results use the contract standard's catalogue (M7).

**Slice 1 supports one pair: the Claude Code provider adapter with the terminal
lifecycle backend** (a detached terminal multiplexer session), on Linux under
its user service manager. Codex and hosted seats are named interfaces with no
implementation; asking for them returns `unsupported`.

**A backend that is built but turned off is `disabled`, not `unsupported`**
(re-baseline, WP17). The Python freeze point adds a per-suite switch for the
hosted-seat backend (`controller enable-t3`, `controller disable-t3`, and a
versioned per-suite feature record). In the target that switch is a backend
setting of `controller configure`, owned by `install`, which the `launcher`
reads before it calls the backend. Turning it on checks the backend's program
and home (`prerequisite_missing`). Turning it off refuses while live seats of
that backend exist (`state_conflict`, naming the seats and their pause
commands), keeps rosters, delivery records and threads, and reports a seat that
went live during the switch as a warning. A switch interrupted part-way is
`update_incomplete` with the resume command. An unreadable or invalid feature
record is never read as off (`could_not_check`, `record_corrupt`). **A valid
record is trusted only when it is safe** (WP17 XV-24): the record names the
backend's executable, so one not owned by the caller, or writable by group or
others, is `unsafe_location` before any backend or provider call, and the path
in it is never used. Slice 1 has no such setting: the hosted backend stays
`unsupported`, as above.

| Seam | Caller | Authority | Inputs | Outputs | Failure result |
|---|---|---|---|---|---|
| **Lifecycle backend** (terminal; hosted seats later; slice 1 launches the provider as a separate launch account through a non-prompting account switch, so the child never shares the launcher's operator bearer, WP17 ARCH-01. **Host prerequisites** (WP18 FR-02): a launch account on the seat machine; a passwordless switch rule naming one command, `agent-bus launch-child`, whose modes cover the dispatch, the pre-reservation check, the terminal probe (a denied probe is `unknown`), the operator's attach to the consent prompt and the provider sign-in; a provider login for that account; a workspace it can enter, read and write. `start` checks all four before reserving and refuses each with a catalogued code; creating them is a host decision for the program owner, never a product step) | `launcher`, for `agent-bus start`, `session stop` and seat probes | `membership` owns the seat and its launch reservation, keyed in the launcher's principal and seat. The backend owns only process or hosted-thread evidence. The reservation is released only when the backend confirms both that no process for the launch id exists and that the dispatch completed or was abandoned. | Launch id, approved workspace, provider command from the adapter, title, environment naming the bus and the launch id | A backend handle findable by launch id; probe result: process `alive`, `absent` or `unknown`, and dispatch `outstanding`, `completed` or `abandoned`; stop result. Capability report, including `standing_seat_visibility` for hosted seats: a scoped visibility policy for standing project and program roster threads that keeps the provider default for mission-spawned seats and preserves unrelated settings; slice 1 returns `unsupported` for it | `unsupported` (pair or capability not supported), `prerequisite_missing` (multiplexer absent), `busy` (launch outstanding), `could_not_check` (probe cannot answer, seat `uncertain`), `outcome_unknown` (dispatch sent, answer lost), `operator_stopped` (seat paused) |
| **Provider adapter** (Claude Code; Codex later) | `launcher` (launch and resume), `wake` (conversation discovery, wake, handover), `install` (provider assets) | The provider supplies launch, wake and compatibility facts. The bus keeps delivery and release authority; provider permissions never become bus authority. | Resume or new, conversation reference for resume, title, wake channel configuration and the provider's channel enablement for this conversation only (the operator consents in the provider's own prompt; the channel counts as confirmed only once the conversation acknowledges instructions that reached it through the channel); a delivery summary or a message to hand over, with the delivery's stable effect key as the provider idempotency key where the provider enforces one | Launch specification (the conversation reference is the one the server minted and the launcher passed in; nothing is discovered); wake result `handed` or `not_supported`; handover result `accepted`, `rejected` or `unknown`, and on reconciliation whether the original handover can still take effect; asset status | `unsupported`, `channel_not_ready`, `prerequisite_missing`, `could_not_check`; an `unknown` handover leaves the delivery's handover `handover_uncertain` (state machines, H3). A configured wake channel alone is never a readiness claim. |
| **Governance source** (spec-kitty charter export with a program default and project exceptions) | `governance` (plan and publish); through it `membership` (policy at join), `roster` and `messaging` (grants) | spec-kitty owns charter content and all mission state. The bus owns compiled revisions, approvals and acknowledgement records. | The owner's JSON export with its revision and provenance, submitted by the operator's CLI with `governance plan`; the program default; project exceptions | Effective scoped policy (instructions, grants, limits, exceptions) with provenance and one policy digest | Invalid export: `request_invalid`, HTTP 400, with `data.pointer`. Export unreadable on the operator's machine: `could_not_check`, exit 3, client side with nothing sent. `approval_required` and `approval_stale`, HTTP 409. `state_conflict`, HTTP 409, when the expected revision differs. `not_found`, HTTP 404 |
| **Credential issuer** (the bus token store; hosted issuers and sender-constrained tokens later) | `api` on every request; `identity` commands; `membership` at join | The issuer owns the credential lifecycle. Operator approval and suite grants govern delegation. A bearer travels only on a direct connection to its provisioned origin: proxy selection is disabled for that transport. | Presented bearer (hashed on arrival), the bus origin and hat as audience, requested capabilities; for issuance, the subject and approval | A verified principal (agent, capabilities, validity) or an issuance receipt that contains no secret | `unauthenticated` (opaque, whatever the cause, including a wrong registration secret), `session_expired`, `forbidden`, `insecure_endpoint` (client side, before any credential is sent), `credential_missing`, `busy` (lockout, same for known and unknown credentials) |
| **Storage engine** (internal; chosen by the store design) | `storage` | `storage` alone opens the file. | Transactions over owner records | Committed or rolled back | `record_corrupt`, `migration_required`, `internal_error` when commit is unverified |

**Roadmap boundaries.** Every seam and capability the roadmap requirements
name appears here. Join, membership and authorization are `membership`,
`identity` and `governance`. The read API and event stream are `api`,
`messaging` (`message read`) and `status`. Messages, obligations and delivery
are `messaging`, with `manager` for stalls. The release and host boundary is
`install` and `platform`, with the lifecycle and provider seams isolating host
specifics. Requirements placed *later* stay later: planner consumption of the
capability export, second-clone claims (owned by spec-kitty), external
observability consumers, extended human decision relay, outage history,
fleet upgrade views, cross-hat management pages, hosted suites, online accounts
and a broker between suites.

## Core semantics built in the slice

The charter's section 10 list, each with where it lives.

- **Leases (`working`, `idle`, `gone`).** One session lease per conversation,
  renewed by activity (any successful write or read under the session's own
  bearer, so a lead that only reads stays live; WP18 FR-01) and by the wake
  channel's heartbeat; `gone` by rule at the deadline (session machine).
- **No lost messages.** The send transaction commits the message and every
  delivery together; reading never consumes; filters never change state;
  deliveries survive any restart; an external handover that may have happened
  becomes uncertain instead of disappearing or repeating, and is retried only
  with evidence (end-to-end table, rules R1, R2
  and R4).
- **Obligations discharged.** Only the assignee's `work finish` naming the
  request closes it, by publishing the canonical `reply` atomically with the
  close (R3).
- **Stall detection.** `manager` rules over delivery and obligation deadlines:
  a work request not begun 15 minutes after assignment while the assignee is
  live; begun work with no activity from the assignee for 60 minutes; any
  `stalled` delivery or uncertain handover; open obligations of a `gone` or `retired` assignee. Each
  raises one `alert` to the lead per episode. Escalation never assigns,
  reassigns or touches mission state.
- **Stale-session expiry.** `gone` for 7 days gives `retired` by rule, keeping
  history; the same expiry rule governs observation freshness, so a departed
  dispatcher is never shown idle.

### Lead roster and assignment rule (M6)

`project roster` returns, for an authorized current lead and one project, the
observation time and revision, the eligible candidates and the excluded ones
with typed reasons. It also returns, in a separate member, the **available
agents**: bare agents on no project that are waiting to be assigned, with
machine, provider, model, declared capabilities and how long they have waited.
They are not assignable; the lead or operator brings one in with `session
offer`, and it becomes assignable only after it has joined. A candidate is **eligible** when all of these hold:

1. a current session in the project with the requested role, `idle` or
   `working`, whose lease deadline is in the future by server time;
2. an acknowledgement current for the project's effective digest;
3. for wake-dependent work (the default for every work request): a fresh,
   positive wake readiness observation from the session's own wake channel,
   and, when the session is bound to a seat, that seat not `paused`. Presence
   or a heartbeat alone is not readiness, because a paused seat keeps both
   current while it holds delivery;
4. available capacity: the role's configured concurrent limit minus open
   obligations assigned to it, greater than zero;
5. any explicit requirement the lead names that the bus can verify (machine,
   platform, provider, declared capability).

**Freshness** is checked against the server clock at read time; a stale or
unknown fact excludes the candidate with that reason, because presence is
evidence, not proof of a provider turn. **No eligible candidate** is still
`ok`: an empty eligible list, the exclusions, and a next step to refresh,
recruit or defer. A roster that could not be computed is `uncertain`, never an
empty `ok`. **The lead's judgment** is choosing among eligible candidates and
setting scope, priority and fit; the bus orders candidates by a stable
tie-break (least open work, then longest idle, then session id) and never
chooses. **Revalidation at publish:** `work assign` reruns the same rule in the
transaction that commits the request; if the chosen worker is no longer
eligible it is refused with `state_conflict` and the exclusions, and nothing is
published or substituted; a pause between the roster read and `work assign`
gives the exclusion reason `seat_paused` (state machines, case G). The same
readiness check runs before a repeated `agent-bus start` may return
`unchanged`. **Expiry removes live authority only:** a `gone` or
`retired` session drops out of eligibility, while its identity, authorship,
replies and open obligations are kept for the lead's explicit disposition.

### Unified message kinds (M5)

One vocabulary for projects and programs, in one table in the code; the CLI,
MCP tools, the skill and the documentation are generated from or tested
against it. Authority stays in grants and addressing rules, not in kind lists.
`message plan` returns the one valid kind and owning command for a declared
scope and intent, or a refusal that lists the valid kinds and names the right
command.

| Kind | Scope | Authorized sender | Recipient form | Correlation | Obligation effect | Command |
|---|---|---|---|---|---|---|
| `request` | Project only | Current project lead; the manager is limited to `request` and `alert` | One explicit eligible worker session, never self, never a program address | New id | Opens one obligation and reserves capacity | `work assign` |
| `question`, `progress`, `blocker` | Project or program | Current acknowledged member with the send grant | Project: up to 32 entries, each an explicit session or a role address (`role:<role>`) resolved only within the sender's own project, for a lead and a worker alike (the current system's default addressing); per-role restrictions such as the current worker-to-worker opt-out are a later slice; program: omitted (eligible members) or up to 32 addresses | Optional relation to a request, which limits delivery to its two parties | None | `message send` |
| `reply` to a work request | Project | The assignee's current session (or the same conversation with continuity after a restart) | The requesting lead, derived by the owner | `reply_to` is the exact request id; carries the outcome `completed`, `failed` or `cancelled` | Closes exactly that obligation, in the same transaction | `work finish` only; `message reply` naming a request is refused with `reply_target_invalid`. Only the request's recipient gets a next step, the full `agent-bus work finish` command for that request; any other caller gets none (see [`message.reply`](slice-1-contracts/surfaces.md#messages)) |
| `reply` to a discussion message | Project or program | An addressee of the original, with the respond grant | The original's author, derived by the owner; in a program, per the thread's policy | `reply_to` is the exact original message id | None: obligations stay open | `message reply` |
| `note`, `proposal`, `decision` | Program | Current acknowledged participant with the send grant | As for `question` in a program | Optional relation; a decision keeps its author | None | `message send` |
| `alert` | Project | `manager` (system sender) | The project lead | The stalled obligation or delivery id | None | none (system) |
| `instruction_changed` | Project or program | `governance` (system sender) | Sessions whose instructions changed | The new digest | None; marks their acknowledgement stale | none (system) |

There is one `reply` kind with `reply_to`, as the roadmap's unified-kinds
requirement asks. The server sees whether the parent is a work request; only
the guarded `work finish` may publish a reply to one, so a discussion reply can
never close work by accident.

Wake effect: `request`, `question`, `blocker`, `reply`, `alert` and
`instruction_changed` wake the recipient; `progress` and `note` wake only where
the recipient's wake preference asks for them (on by default for a lead's view
of its workers' progress). Unambiguous synonyms are accepted with a warning:
`blocked` is `blocker`, `response` is `reply`, and `progress` sent to a program
is `note`. A request to a program address is refused with `request_invalid`,
listing the valid kinds. Stored history of the current system is mapped onto
this vocabulary by the cutover import, preserving each message's original
meaning.

## Join and launch

The join flow and launch decisions follow Kent's direction of 2026-11-28 and
are specified as state machines in [state machines](state-machines.md#join-flow).
In summary:

- **Bare agent.** A conversation registers first as a bare agent on its
  machine's base credential: visible with machine, provider, model and
  capabilities, on no project and no channel.
- **The controller drives.** Every decision is a numbered list of choices,
  each with its exact command and who must approve it: projects with open
  slots and roles plus "wait to be assigned"; then, where needed, the
  workspace (map this clone with operator approval, use the approved clone,
  or cancel); then the role's instructions to acknowledge. The agent relays
  and runs the chosen command.
- **Thin local state.** The controller holds binding, role, instructions and
  acknowledgement state. The machine keeps its base credential and install
  (plus in-flight write attempts, which never gate a restart). Restart and
  rejoin need nothing looked up locally.
- **Parameters skip menus.** Valid `--project` and `--role` go straight to the
  remaining decision. Bad or ambiguous parameters fall back to the numbered
  menu, never to a bare refusal.
- **Resume or new.** `agent-bus start` offers the prior conversation for that
  project, role and machine (its provider conversation reference and last
  activity) or a fresh one. The hand-assembled restart commands that name a
  provider session id by hand are retired (Directive 7).
- **`agent-bus start --project P --role R`** launches Claude Code (Codex
  later) with the wake channel attached from the first turn, joins, offers
  resume or new, works non-interactively (a lead, the controller, a scheduler
  or an SSH session can start an agent in a detached terminal), always sets the
  descriptive title, and reports success only once readiness is verified.
  **Slice 1 claims an attended launch only** (WP18 FR-07): the provider's
  channel consent prompt needs an operator at the terminal, so an unattended
  start ends with `choice_required`; unattended launch is claimed in slice 4,
  for a path verified to need no consent prompt.
- **Explicit per-conversation acknowledgement,** bound to the conversation,
  hat, project, role and policy digest (M4), plus a separate program
  acknowledgement for each program; distinct from operator approval; reused
  after a restart or resume only with authenticated continuity and an
  unchanged digest. A native `gone` session's rejoin is authenticated by that
  session's own bearer (the base bearer alone is refused); imported sessions,
  which arrive without session credential hashes, follow the data model's
  import rule instead.
- **Headless launch binding.** `start` reserves the seat under the launcher's
  own principal before any conversation exists. The server mints the launched
  conversation's reference and the launcher passes it to the provider. The
  launched conversation binds to the reservation by launch id only with a
  launch proof private to that child and under the seat machine's principal
  (state machines, launch binding), then acknowledges for itself.
- **Mint guards.** The transaction that mints a session re-verifies the
  digest, every approval bound to this conversation's intent (the lead role
  needs one by default) and the slot's availability, on every path including
  non-interactive starts.
- **Rejected:** loading the wake channel for every Claude session through
  user-level settings, a standing change to every session on the machine.
  The wake channel is attached per launched conversation only.

## Command catalogue

Grammar and envelope follow the contract standard: `agent-bus <command>
[<subcommand>] [options] [--] [operands]`, options after the command in any
order, documented in one canonical order, one envelope, exit from status. Every
command returns the envelope with `operation` set to the dotted name in the
table. Server operations have exactly one route by the rule in
[api](#component-api); `local` means the command acts on machine files or the
OS service manager and has no route. "Slice 1" marks what the walking skeleton
needs; the slice plan confirms it.

### Entry points and internal writes (not agent-facing)

| Command or caller | Operation | Route | Component | Grant | Slice 1 |
|---|---|---|---|---|---|
| `agent-bus controller run` | `controller.run` | none (the server process, started by its unit) | `api` | none | yes |
| `agent-bus attach` | `wake.attach` | none (started by the provider over stdio) | `wake` | none | yes |
| The wake channel | `wake.handover_claim` | `POST /v1/wake/handover-claim` (keyed) | `messaging` | `wake` on the recipient session's credential, for that session's deliveries only | yes (contract and vectors; first exercised by an external-handover adapter) |
| The wake channel | `wake.handover_confirm` | `POST /v1/wake/handover-confirm` (keyed) | `messaging` | Same, and holding the handover lease | yes (as above) |
| The wake channel; server components in-process | `observation.report` | `POST /v1/observation/report` (keyed by observation id) | `status` | `observe` on a session credential, for its own conversation's wake readiness and presence only; server components report in-process without a route | yes |

The wake channel's heartbeat is `session refresh`.

### Commands

| Command | Operation | Route | Component | Slice 1 | Origin |
|---|---|---|---|---|---|
| `agent-bus capacity request` | `capacity.request` | POST | `messaging` | | D6 |
| `agent-bus controller configure` | `controller.configure` | local | `install` | yes | D6; slice 1 for bootstrap (slice plan; WP18 FR-07) |
| `agent-bus controller migrate` | `controller.migrate` | local, service stopped | `storage` (schema); `cutover` (import) | | D6; absorbs `wake adopt` |
| `agent-bus controller restore` | `controller.restore` | local, service stopped | `storage` | | D6 |
| `agent-bus controller snapshot` | `controller.snapshot` | POST (operator) | `storage` | | D6 |
| `agent-bus controller start` | `controller.start` | local | `install` | | D6; absorbs `observer start`; not slice 1 (slice plan, lean rule; WP18 FR-07) |
| `agent-bus controller status` | `controller.status` | GET | `status` | | D6; absorbs `observer status`, `observer inspect`; not slice 1 (slice plan, lean rule; WP18 FR-07) |
| `agent-bus controller stop` | `controller.stop` | local | `install` | | D6; absorbs `observer stop` |
| `agent-bus cutover inspect` | `cutover.inspect` | local | `cutover` | | renamed `migration inspect` |
| `agent-bus cutover remove` | `cutover.remove` | local | `cutover` | | renamed `migration remove` |
| `agent-bus cutover restore` | `cutover.restore` | local | `cutover` | | renamed `migration restore` |
| `agent-bus cutover snapshot` | `cutover.snapshot` | local | `cutover` | | renamed `migration snapshot` |
| `agent-bus cutover verify` | `cutover.verify` | local | `cutover` | | renamed `migration verify` |
| `agent-bus endpoint move` | `endpoint.move` | local | `install` | | D6 |
| `agent-bus evidence check` | `evidence.check` | local | `cli` | | D6 |
| `agent-bus evidence collect` | `evidence.collect` | local | `cli` | | D6 |
| `agent-bus evidence report` | `evidence.report` | local | `cli` | | D6 |
| `agent-bus evidence verify` | `evidence.verify` | local | `cli` | | D6 |
| `agent-bus governance acknowledge` | `governance.acknowledge` | POST | `membership` | yes | D6 |
| `agent-bus governance inspect` | `governance.inspect` | GET | `governance` | | D6; absorbs `message capabilities`; slice 2 (WP17 D6-L-14) |
| `agent-bus governance plan` | `governance.plan` | POST (no effect) | `governance` | yes | D6 |
| `agent-bus governance publish` | `governance.publish` | POST | `governance` | yes | D6 |
| `agent-bus governance status` | `governance.status` | GET | `governance` | | D6 |
| `agent-bus identity configure` | `identity.configure` | POST | `identity` | | D6 |
| `agent-bus identity issue` | `identity.issue` | POST | `identity` | yes | D6 |
| `agent-bus identity list` | `identity.list` | GET | `identity` | | D6 |
| `agent-bus identity register` | `identity.register` | POST | `identity` | yes | D6 |
| `agent-bus identity renew` | `identity.renew` | POST | `identity` | | D6 |
| `agent-bus identity revoke` | `identity.revoke` | POST | `identity` | yes | D6 |
| `agent-bus install apply` | `install.apply` | local | `install` | | D6; slice 6 (WP17 D6-L-14) |
| `agent-bus install configure` | `install.configure` | local | `install` | yes | D6; slice 1 for bootstrap (slice plan; WP18 FR-07) |
| `agent-bus install plan` | `install.plan` | local | `install` | | D6 |
| `agent-bus install remove` | `install.remove` | local | `install` | | D6; absorbs `observer remove` |
| `agent-bus install repair` | `install.repair` | local | `install` | | D6; absorbs `identity protect` |
| `agent-bus install rollback` | `install.rollback` | local | `install` | | D6 |
| `agent-bus install status` | `install.status` | local | `install` | | D6; absorbs `install reconcile`; not slice 1 (slice plan, lean rule; WP18 FR-07) |
| `agent-bus install verify` | `install.verify` | local | `install` | | D6 |
| `agent-bus message ack` | `message.ack` | POST | `messaging` | yes | renamed `message checkpoint` |
| `agent-bus message delivery` | `message.delivery` | GET | `messaging` | yes | D6 |
| `agent-bus message plan` | `message.plan` | GET | `messaging` | yes | D6 |
| `agent-bus message read` | `message.read` | GET (bounded wait) | `messaging` | yes | D6; absorbs `message listen` |
| `agent-bus message reconcile` | `message.reconcile` | POST | `messaging` | yes | D6, redefined; absorbs `work reconcile` |
| `agent-bus message reply` | `message.reply` | POST | `messaging` | yes | D6; discussion replies only |
| `agent-bus message send` | `message.send` | POST | `messaging` | yes | D6; absorbs `diagnostic report`, `decision request` |
| `agent-bus pilot close` | `pilot.close` | local | `cli` | | D6 |
| `agent-bus pilot prepare` | `pilot.prepare` | local | `cli` | | D6 |
| `agent-bus pilot record` | `pilot.record` | local | `cli` | | D6 |
| `agent-bus pilot start` | `pilot.start` | local | `cli` | | D6 |
| `agent-bus pilot verify` | `pilot.verify` | local | `cli` | | D6 |
| `agent-bus program configure` | `program.configure` | POST | `governance` | | D6 |
| `agent-bus program status` | `program.status` | GET | `membership` | | D6 |
| `agent-bus project configure` | `project.configure` | POST | `governance` | yes | D6 |
| `agent-bus project roster` | `project.roster` | GET | `roster` | yes | D6 |
| `agent-bus project status` | `project.status` | GET | `governance` | | D6 |
| `agent-bus review run` | `review.run` | local | `launcher` | | D6 |
| `agent-bus seat configure` | `seat.configure` | POST | `membership` | yes | D6 |
| `agent-bus seat pause` | `seat.pause` | POST | `membership` | yes | D6; sets or releases the operator hold, incrementing its epoch |
| `agent-bus seat report` | `seat.report` | POST | `membership` | yes | D6; slice 1 (slice plan; WP18 round 2); carries the hold epoch it answers, and an older epoch never overrides the hold |
| `agent-bus seat status` | `seat.status` | GET | `membership` | yes | D6 |
| `agent-bus session cancel` | `session.cancel` | POST | `membership` | | D6; not slice 1 (slice plan, lean rule; WP18 FR-07) |
| `agent-bus session join` | `session.join` | POST | `membership` | yes | D6 |
| `agent-bus session leave` | `session.leave` | POST | `membership` | yes | D6 |
| `agent-bus session offer` | `session.offer` | POST | `membership` | | new: offer a project and role to an available agent; not slice 1 (slice plan, lean rule; WP18 FR-07) |
| `agent-bus session refresh` | `session.refresh` | POST | `membership` | yes | D6 |
| `agent-bus session remove` | `session.remove` | POST | `membership` | yes | D6 |
| `agent-bus session status` | `session.status` | GET | `membership` | yes | D6 |
| `agent-bus session stop` | `session.stop` | local, then POST | `launcher` | | D6 |
| `agent-bus start` | `seat.start` | local, then POST | `launcher` (server side `membership`) | yes | D6 |
| `agent-bus wake configure` | `wake.configure` | POST | `membership` | | D6 |
| `agent-bus wake status` | `wake.status` | GET | `status` | | D6; not slice 1 (slice plan, lean rule; WP18 FR-07) |
| `agent-bus work assign` | `work.assign` | POST | `messaging` | yes | D6 |
| `agent-bus work begin` | `work.begin` | POST | `messaging` | yes | D6 |
| `agent-bus work cancel` | `work.cancel` | POST | `messaging` | yes (forced only) | new: the lead's cooperative cancel, in slice 3; slice 1 has the forced cancel only (WP18 FR-07) |
| `agent-bus work defer` | `work.defer` | POST | `messaging` | | D6; not slice 1 (slice plan, lean rule; WP18 FR-07) |
| `agent-bus work finish` | `work.finish` | POST | `messaging` | yes | D6; publishes the canonical `reply` to the request |
| `agent-bus work read` | `work.read` | GET | `messaging` | yes | D6; absorbs `work replies` |

### Renames and merges (principle 9.8 check)

The Directive 6 audit proposed 89 commands. Checked against "one way to do
each thing", 21 collapse into others. Each D6 row that cited a removed name now
maps to the target named here.

| D6 command | Target | Why |
|---|---|---|
| `message listen` | `message read` with `--wait` | One read with a cursor; the long poll is a framing of it, not a second read (research brief area 2). |
| `message checkpoint` | `message ack` | The write acknowledges named deliveries and optionally advances the cursor; the name says so. |
| `message reconcile` (publication by retry key) | the original command with `--attempt` | The contract standard's single path for a lost reply. The name `message reconcile` is kept for stalled deliveries. |
| `work reconcile` | `message reconcile` | A work request is a message with a delivery; one reconciliation path for every stalled delivery. A lost `work begin` or `work finish` reply is not a delivery state: it is recovered by re-running that original command with `--attempt` (WP17 D6-L-08). |
| `work replies` | `work read` | The lead's view of its own requests includes their results, also from departed members: `work read` names each reply's id, and `message delivery` returns the full reply to the lead, its recipient, after it was acknowledged and after the worker left (WP17 D6-L-07). |
| `message capabilities` | `governance inspect` | Effective grants are governance output; one read of them. |
| `diagnostic report` | `message send` with kind `blocker` | Relaying a diagnosis through the authorized route is a send. |
| `decision request` | `message send` with kind `question` to the operator role | A decision request is a question; the extended human relay is later. |
| `observer start`, `observer stop`, `observer configure` | `controller start`, `controller stop`, `controller configure` | The observer is not a separate service; status is part of the server. |
| `observer status`, `observer inspect` | `controller status` | One status read for the suite. |
| `observer remove` | `install remove` | Removing an owned deployment is an install operation. |
| `migration inspect`, `migration snapshot`, `migration verify`, `migration restore`, `migration remove` | `cutover inspect`, `cutover snapshot`, `cutover verify`, `cutover restore`, `cutover remove` | Separates legacy cutover tooling (transitional) from `controller migrate`, the store's own migrations. |
| `wake adopt` | `controller migrate` (import) | Receivers and their delivery history are imported with the rest of the current system's records. |
| `identity protect` | `install repair` | One repair command for every protected path. |
| `install reconcile` | `install status` | Status shows an unfinished operation with its resume command; re-running the identical command resumes it (contract standard). |

The remaining checks found distinct jobs, not collisions: `message send` (non-
work) against `work assign` (work), with `message plan` naming the right one and
each refusing the other's kind; `session leave` (self), `session remove`
(authorized retirement of another) and `session cancel` (an unminted intent);
`session stop` (provider instance) against `seat pause` (delivery hold);
`identity register` (self-registration) against `identity issue` (issuer
grant); and the per-noun `status` and `configure` reads and writes, each on its
own record. `agent-bus start` (an agent) and `controller start` (the server
service) are different nouns; help text names both. The `evidence` and `pilot`
families stay client-only, hold no bus records and add no second workflow
front door; they are later and are the subject of the Directive 6 amendment
proposals for workflow owners.

## Capability join by surface id

The surface inventory gives every current surface an id (kind, owning
component, name). The join between that inventory and this catalogue runs in
both directions after the re-baseline (M11):

1. **Inventory to target.** Every inventory surface maps to exactly one target
   operation, to a keep-pending item, or to a vestige row. A surface with
   neither is a vanished capability and fails the join.
2. **Target to inventory.** Every target operation lists the inventory surface
   ids it replaces, or `new`. An operation listing none is either new
   behaviour (named) or a mistake.
3. **Codes.** Every target refusal code used in a public vector resolves to the
   contract standard's catalogue; the requested additions below land there
   first.

The family-level mapping that the join refines:

| Current surface family | Target |
|---|---|
| `onboard`, `enroll`, `participate`, legacy `join` and their MCP tools, onboarding connection routes | `session join`, `session cancel`, `governance acknowledge` |
| `register`, `accounts`, `agents`, `credentials` | `identity register`, `identity issue`, `identity list`, `identity renew`, `identity revoke` |
| `sessions` commands and session routes | `session status`, `session leave`, `session remove`, `session refresh` |
| `project` and `projects` commands, project instruction routes | `project configure`, `project status`, `governance inspect` |
| `program` commands and program routes | `message send`, `message reply`, `message read`, `program status`, `governance acknowledge` |
| Project discussion and work routes, including begin, finish and replies | `message send`, `message reply`, `message read`, `work assign`, `work begin`, `work finish`, `work read` |
| Channel `send`, `poll`, `watch`, `claim`, `claims`, `release`, `init` and the cursor routes | Not rebuilt; see keep-pending items |
| `seats` commands, seat report route | `seat configure`, `seat status`, `seat pause`, `seat report`, `agent-bus start` |
| `restart`, the wake launch commands | `agent-bus start`, `session stop` |
| `statusline` | `agent-bus statusline`, reading the caller's own standing through the non-renewing `wake.self` (operator ruling 2026-12-18, agent-bus#223) |
| `wake` commands, the wake event routes, the MCP channel and its tools | `agent-bus attach`, `wake configure`, `wake status` |
| `update`, `release`, `setup`, the upgrade service, choice and probe binaries, the deploy installers, the release routes | `install` family, `controller configure`, `controller start`, `controller stop` |
| The per-suite hosted-backend switch (`controller enable-t3`, `controller disable-t3`) and its feature record (re-baseline) | `controller configure` (a backend setting; it lands with hosted seats, after slice 1), `controller status` |
| Dashboard and observer routes and pages | `controller status` and the status pages |
| `serve`, the server and controller entry points, `manager` | `agent-bus controller run` |
| `migrate`, `relay-test` | Not rebuilt; see vestige and keep-pending items |

**Requested catalogue additions** (contract standard change rule; each lands
with its registry entry, message, next step, owner and vectors before use):

| Code | Status, exit, HTTP | Owner | Next step |
|---|---|---|---|
| `choice_required` | refused, 2, 409 | `membership` | Re-run with one of the commands in `data.choices`. |
| `acknowledgement_required` | refused, 2, 409 | `membership` | Inspect the current instructions, then acknowledge them with `agent-bus governance acknowledge`. |

## Keep-pending items

The vestige list records 27 items as *keep pending evidence*. For each one the
target decision is the same: **not rebuilt in Go; the Python artefact is
retained until the named migration closes**, then removed by its owner under
Directive 7. The 22 *rebuild* items are the components above, and the 10 *do
not rebuild* items include the four whole modules recorded as vestiges in the
module ledger.

| Item | Python retained until | Owner |
|---|---|---|
| Hand-launched wake receiver adoption | Every remaining hand-launched receiver is adopted or stopped, and the cutover import has taken its receipts | `cutover` |
| Fixed-interpreter wake canary and its launch documents | Each known launcher is adopted or stopped and its references verified | `wake` |
| Older wake configuration schemas, pinned senders, compatibility reads | Each receiver's format is verified and its delivery history translated | `wake` |
| One-shot experimental wake launcher and its files | Its launchers are confirmed stopped and attempts reconciled | program lead |
| One-reply mailbox experiment and its endpoint-move branch | Any mailbox server is stopped and replies reconciled | program lead |
| Codex queue wake prototype | The Codex provider adapter is accepted and its queue state reconciled | `wake` |
| Legacy channel cursor and init routes and the old cursor files | Codex project-first parity is verified and cursor positions translated | `messaging` |
| Channel-only CLI commands and the six legacy MCP tools | Named clients have moved to project-first and generated configs are validated | `cli` |
| Unscoped deployment-token bridge, implicit legacy capabilities, unmarked hat roots | Actual grants are verified and migrated as explicit scoped authority | `identity` |
| Git-to-wheel builds, virtual environments, in-place installs, legacy markers | Each machine's binary install and rollback migration is verified | `install` |
| Manager relay and its test command | The operator confirms no relay is configured or needed | `manager` |
| Retired roots and launch references from the cleanup runbooks | Each machine's launches are repointed and each path's removal approved | `install` |
| Python package bootstrap script | Install consumers are identified and the binary bootstrap verified | `install` |
| Legacy client installer and its conversion and adoption entry points | Bootstrap, adopt and resume uses are reconciled on each machine | `install` |
| Controller install shell wrapper | The binary's controller install and rendered unit are verified | `install` |
| Node wake channel and its poll recovery | Native wake channel delivery, bounded reads and reconciliation pass with the permanent adapter | `wake` |
| Go observer service | Read API, access and snapshot parity are verified with its consumers | `status` |
| Go upgrade service, choice and probe binaries | Each binary's use is resolved and offers, runs and journals reconciled | `install` |
| Observer's Python collector process protocol | The collector reads the versioned API instead | `status` |
| Upgrade service's staged Python client launch | The staged launch is replaced by a verified binary binding | `install` |
| Experimental provider stop hook | Hook settings are checked during provider migration | program lead |
| Installer surfaces with unknown consumers | Deployment references are checked against the binary installer | `install` |
| Observer surfaces with unknown consumers | Observer consumers are checked against the read API | `status` |
| Upgrade service surfaces with unknown consumers | Launch configurations and caller receipts are checked | `install` |
| Python install and update surfaces with unknown consumers | Executable references, open operations and rollback readers are checked | `install` |
| Wake surfaces with unknown consumers | Generated launches, markers and provider processes are checked | `wake` |
| Main CLI and MCP surfaces with unknown consumers | Installed callers, role packs, units and rendered launch text are checked | `cli` |

The four install and update refusals that the vestige list marks *rebuild as
install and update results* are produced by `install` with the contract
standard's codes; the refusal mapping assigns them.

## Principle traceability

| Principle | Satisfied by |
|---|---|
| 9.1 Deterministic core, judgment at the edge | Every Directive 6 step that is mechanical maps to a catalogue command; join choices, the roster rule, `message plan` and stall detection are commands, and judgment stays with lead and operator. Gaps owned by other systems are the audit's amendment proposals A1 and A2, carried to the approval summary. |
| 9.2 Contracts first | `contract` holds the envelope and registry; every operation has a schema and black-box vectors before code (slice contracts). |
| 9.3 One writer per piece of state | [Record ownership](#record-ownership); `storage` writes no domain record; projections hold no records. |
| 9.4 Explicit state machines | [State machines](state-machines.md): six machines, each enforced by one component. |
| 9.5 Idempotent, at-least-once | Retry keys on every write committed with their effect; deliveries with leases and explicit acknowledgement; end-to-end table. Limit stated in AP-1. |
| 9.6 Honest results | The contract standard whole, including rules (a) to (d); presence and status report observation times and `unknown`. |
| 9.7 Nothing hidden | All bus records readable through the read API; every expiry a rule with a stated value. Machine-local state: see AP-3. |
| 9.8 Deep modules, small surfaces | 13 product components; 21 command merges; one read, one acknowledgement, one reconciliation path. |
| 9.9 API first | Status pages, the wake channel's MCP tools and the skill all use documented routes; no private reads. |
| 9.10 Seams named, not speculated | Four seams plus the storage engine, each with one slice implementation. Slice 1's handover writes precede their first adapter: proposed as AP-4 (WP18 FR-03). |
| 9.11 Least privilege | Capability-scoped, origin-bound, hashed credentials; client-generated join secrets; no echo; pinned trust root (AP-2). |
| 9.12 Local first, few dependencies | No cloud dependency; [third-party modules](#third-party-go-modules) limited and justified. |
| 9.13 One binary per OS and architecture | Three roles in one binary; `install` behind one pointer. |
| 9.14 Observable by default | Per-component heartbeat, health and counters in `status`; structured logs. |
| 9.15 Velocity over compatibility | No dual readers; every persisted change has a migration; the cutover import is one-time. |
| 9.16 Deletion is progress | Module ledger complete; keep-pending items each with owner and trigger; `cutover` deleted after the last machine, removal date read as the phase-6 end (WP18 FR-11, [cutover](#component-cutover)); [size reconciliation](#size-estimate-and-reconciliation). |

## Amendment proposals

None is adopted by this design. Each states what happens if Kent rejects it. AP-4 was added by WP18.

### AP-1: state the limit of "never loses or doubles work" (9.5)

- **Current text:** "Every write carries a retry key. Delivery is at least
  once, with deduplication, so a retry or a restart never loses or doubles
  work."
- **Proposed change:** add "The bus guarantees one committed bus effect per
  intent. Work outside the bus is either idempotent on the worker's side or
  ends in an inspectable stalled delivery for reconciliation."
- **Reason:** a worker or provider can act and crash before acknowledging. The
  design stalls such a delivery instead of replaying it (state machines, R4),
  but no bus can make an external action happen exactly once. Carried from
  the research brief's candidate AC-2.
- **Consequence if rejected:** the guarantee goes back to Kent for revision,
  because the design cannot meet an exactly-once reading of 9.5 for external
  effects. Kent then chooses between restricting bus-tracked work to handlers
  that are idempotent on the worker's side (with stalled work refused instead
  of reconciled), or accepting the stalled-and-reconciled behaviour as an
  explicit exception recorded against 9.5. Until he chooses, the slice keeps
  the stall behaviour and records every reconciliation.

### AP-2: keep machine names out of public certificates (9.11)

- **Current text:** "TLS runs over the tailnet."
- **Proposed change:** "TLS runs over the tailnet. No machine-identifying name
  appears in a publicly logged certificate."
- **Reason:** publicly trusted certificates enter public Certificate
  Transparency logs; the design pins an install-provisioned trust root
  instead. Carried from the research brief's candidate AC-1.
- **Consequence if rejected:** the design still pins its own root; the charter
  stays silent, and a later change could adopt public certificates without
  breaking a stated rule.

### AP-3: scope "all state is inspectable through the read API" (9.7)

- **Current text:** "All state is inspectable through the read API."
- **Proposed change:** add "Machine-local state (credentials, the install and
  in-flight write attempts) is inspectable through local read commands and is
  reported to the bus as observations; secrets are never readable."
- **Reason:** thin local state is deliberately kept off the server, and a
  credential can never be readable through any API.
- **Consequence if rejected:** the scope of the read API goes back to Kent.
  Read literally, 9.7 then requires install state and pending write attempts
  to be readable through the bus API, so `install` and `cli` would report
  them to `status` as observations and the slice would carry those reads; the
  credential store stays unreadable in every case, which would need an
  explicit exception to the literal text.

### AP-4: slice-1 handover writes before their first adapter (9.10)

Recorded by WP18 (final Opus review FR-03). It is a proposal for a departure
the design currently makes, not a change already adopted.

- **Current text:** "Seams named, not speculated. Lifecycle backends,
  provider adapters, governance sources and credential issuers are
  interfaces from day one. Each has only the implementations the current
  slice needs."
- **Proposed change:** add "A seam's contract may be specified and tested in
  an earlier slice than its first adapter when it changes a record that slice
  already freezes, so that record's state space is settled once."
- **Reason:** slice 1 builds `wake.handover_claim` and
  `wake.handover_confirm`, the H1 to H5 handover facet, its effect-key
  reconciliation and a provider double, although its one provider (Claude
  Code) uses idempotent wake hints only. The facet lives on the delivery
  record that slice 1 freezes, and testing it there keeps a later adapter
  from reopening the delivery machine.
- **Consequence if rejected:** the two handover routes, the `handover` suite
  (5 vectors), the handover store vector `st-i` and the handover steps of
  `st-c1` and `work-reconcile-destination` move to slice 4 with the Codex and
  hosted adapters. The handover facet stays in the schemas and the state
  machines as the named seam, every slice-1 delivery stays `not_handed`, and
  slice 1 has 39 operations instead of 41. This is also part of the slice-1
  narrowing option framed for Kent in the approval summary.

The Directive 6 audit's proposals A1 (workflow and repository owners) and A2
(platform and provider owners) against 9.1 go to the approval summary as
written there; this design's catalogue does not depend on their outcome.

### Slice-5 amendments

| Change request | Change | Reason | State |
|---|---|---|---|
| CR-S5-1 | Storage requirement 1 allows the server or one offline maintenance command holding `LockRoot` to open the store. | Restore, compact, migrate and configure need exclusive stopped-store access. | Approved |
| CR-S5-2 | Status heartbeats are process state. | Persisting beats would advance the store generation on every interval. | Approved |
| CR-S5-3 | Credential journal. | The identity epoch reset supersedes the journal proposal. | Withdrawn |
| CR-S5-4 | Restore retires every non-terminal session and stalls open work by rule `restore`. The command catalogue adds `controller compact`. | Preserve open work for reconciliation and revoke prior authority under the restore safety floor. | Approved |
| CR-S5-5 | The `controller run` stderr stream carries structured log lines. | Operators and automation can inspect request outcomes and rule application without request content. | Approved |
| CR-S5-6 | Snapshot basenames include a content-hash prefix. | Different bytes at a reused generation need distinct snapshot names. | Approved, in the migration seam |
| CR-S5-7 | Add a stored identity epoch member to `storage/meta`. | A persisted epoch requires a format change. | Approved for 5b |

## Third-party Go modules

Principle 9.12 prefers the standard library and requires a justification for
every other module. The production binary is planned with at most two.

| Module | In the binary | Justification |
|---|---|---|
| A storage engine: provisionally `go.etcd.io/bbolt` | yes | ACID single-writer transactions in one file, pure Go with no cgo (so one static binary per OS and architecture), small and stable. The store design decides; the standard-library alternative is an append-only log with snapshots, at about 1,500 more lines (see size). |
| `golang.org/x/sys` | yes | Maintained by the Go project. Needed for Windows security descriptors and junctions, Windows service integration and Unix file locking, which the standard library does not expose; required for owner-only protection (9.11) on Windows. |
| The Go project's script-test engine, published as `testscript` | tests only | Black-box contract tests against the built binary (research brief area 5). |
| A JSON Schema 2020-12 validator, named by the slice contracts | tests only | Validates vectors and envelopes; never linked into the binary. |

Deliberately not used: an MCP SDK (the wake channel needs a small JSON-RPC over
stdio, written once in `wake`); a YAML parser (the governance source is read
through the owner's JSON export; if a needed source is only available as YAML,
that one module is justified then); an HTTP router or CLI framework (both are
tables loaded from the catalogue); an RFC 8785 library (small, with the
existing vectors).

## Size estimate and reconciliation

**Denominator.** The Python package is 117 modules and 60,808 raw lines at the
evidence baseline. That is the spec's SC-004 denominator and it stays fixed.
At the re-baseline source (the Python freeze point) the package is 118 modules
and 61,572 raw lines (+1 module, +764 lines, almost all the per-suite
hosted-backend switch); the table below stays at the evidence baseline. SC-004 passes when the high end of the full target,
including what replaces the Go, Node and deploy runtimes and any generated
code, is at most 30,404 raw lines of Go production code (tests excluded).

**Module ledger.** Every one of the 117 modules has a decision in the module
ledger: 4 are vestiges (1,095 lines, the deletion budget's whole-module part)
and 113 map to a component. At the re-baseline source the ledger has 118
modules: the added feature-switch module (289 lines) maps to `install`, so
`install` replaces 38 modules and 25,829 Python lines there, and 114 modules
map to a component. The ledger check passes at the re-baseline source with no
undecided module.

**Re-baseline effect on the estimate.** The added Python is the switch and its
record; the hosted-seat backend it gates is already in `launcher`'s high end.
The target switch is a backend setting with three refusals and a resumable
partial result, about 100-200 Go lines in `install`, and it lands with hosted
seats, after slice 1. It is not added to the totals below, which describe the
designed scope. When hosted seats are scheduled, it adds up to 200 lines to
the steady-state high end (see the store design's M12 reconciliation).

### Per-component estimate

The basis is what each component replaces, in raw lines, and what the target
drops. Go is assumed about as long as Python for equal logic; the savings come
from scope that is not rebuilt.

| Component | Replaces (raw lines) | Dropped by the design | Go estimate, low-high |
|---|---|---|---|
| `install` | 37 modules, 25,125 Python; the Go upgrade service, 7,446; deploy installers, 1,587 | Virtual environments, wheels, Git builds, npm staging, in-place layouts, the Python staging protocol, URL-keyed endpoint migration, a separate upgrade service | 3,200-5,200 |
| `wake` | 15 modules, 7,539 Python; Node channel, 316 | Local ledgers and locks (deliveries are server records), four receiver formats, two health shapes, experiments | 1,100-1,900 |
| `membership` | 10 modules, 6,897 | Local bindings, recoverable handover secret, duplicate join paths; round 2 adds program acknowledgements, launch binding and mint guards | 2,000-3,200 |
| `cli` | 13 modules, 3,744 | Per-family front ends and two transports; round 2 adds full-intent attempt retention and discard | 2,050-3,200 |
| `messaging` | 9 modules, 3,586 | Three message shapes, the channel vocabulary, read-as-acknowledge; round 2 swaps idempotent claim leases for the handover facet, about even | 2,000-3,200 |
| `identity` | 5 modules, 2,883 | Legacy capability defaults, the unscoped token bridge | 1,000-1,700 |
| `launcher` | 9 modules, 2,342 | Hand-assembled restart, fixed-interpreter launch; the high end includes the hosted-seat backend and Codex adapter | 1,300-2,300 |
| `api` | 1 module, 1,749 | Five error shapes, per-route decoding | 900-1,500 |
| `governance` | 2 modules, 1,701; role pack rollout tools, 338 | YAML parsing (JSON export) | 900-1,600 |
| `manager` | 2 modules, 1,608 | The relay (not rebuilt) | 350-700 |
| `status` | 4 modules, 926; the Go observer, 1,158 | A second dashboard, the Python collector protocol | 900-1,600 |
| `contract` | 4 modules, 747 | Three local result vocabularies | 700-1,100 |
| `roster` | 1 module, 222 | | 250-500 |
| `storage` | none directly (record files and locks inside the modules above) | | 700-2,600 (one-module engine at the low end; standard library only at the high end) |
| `platform` | none directly (duplicated helpers inside the modules above) | Four lock helpers, copied Windows retries | 600-1,100 |
| `cutover` (transitional) | 1 module, 644 | Deleted after the last machine's cutover | 1,200-2,200 |
| Generated code | | The catalogue is embedded data; only constants are generated | 200-500 |
| **Total** | 60,808 Python (113 mapped modules plus 1,095 vestige lines); 10,845 other runtime lines | | **19,350-34,100** (central 26,725) |

### Additional responsibilities

Every runtime outside the Python package has a target or a retirement.

| Runtime | Target | Share of that component's estimate |
|---|---|---|
| Node wake channel and its poll recovery | `wake` (MCP stdio wake channel in the binary) | 300-500 |
| Go observer service | `status` | 500-900 |
| Go upgrade service, choice and probe binaries | `install` | 1,500-2,500 |
| Deploy installers (bootstrap, client installer, controller wrapper) | `install` (`install apply` from a downloaded binary) | 200-400 |
| Role pack rollout tools | `governance` (`governance plan` and `publish`) | 150-300 |
| Generated production code | `contract` | 200-500 |
| Experimental provider stop hook | Retired; keep-pending until hook settings are checked | 0 |
| Excluded tests, offline tools and research probes | Not production runtimes | 0 |

### Result and disposition

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

**SC-004 decision figures** (WP18 FR-06, FR-07; the only size table the
approval summary quotes). The per-component total above, 34,100, is the
standard-library store engine's high end; the store design chose bbolt and
reconciled the estimate (data model M12, register CR-16): 34,100 − 2,600 +
1,160 (`storage`) + 40 (`platform`) + 800 (`cutover`) = 33,500.

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| Scope | Full target, high | Steady state, high (cutover importer deleted) | SC-004 budget | Delta, full target | Delta, steady state |
|---|---|---|---|---|---|
| Designed scope, bbolt | 33,500 | 30,500 | 30,404 | +3,096 | **+96** |
| With the hosted-backend switch, when scheduled | 33,700 | 30,700 | 30,404 | +3,296 | +296 |

- **What the figures assume.** The high end assumes Go is about as long as
  Python for equal logic. Go is usually longer (explicit error handling), and
  several components gain behaviour while their estimate shrinks, so the
  risk is skewed upward: the measured size may land above the high end. The
  96-line comparison is far smaller than the band's own uncertainty and is
  not, on its own, a meaningful pass or miss.
- **The real control** (the final Opus review's point, adopted): disposition
  item 3 below, gating each component at its high estimate in its slice and
  recalibrating every later estimate from slice 1's measured sizes, is the
  operative size control. Slice 1's done criterion 4 records those sizes.

The history of the figure follows.

- **The high end misses SC-004 by 3,696 lines** (34,100 against 30,404). The
  low end (19,350) and the central estimate (26,725) fit; these are historical
  figures, revised to 19,750 and 26,625 by the reconciled bands. Round 2 added 300
  lines at the high end and 150 at the low end.
- **Causes**, in order of size: the storage engine band (1,500 between a
  one-module engine and a standard-library engine); the transitional cutover
  importer (2,200 at the high end), which is production code only until the
  last machine has moved; and install and update breadth across three
  platforms (a 2,000 band).
- **Disposition proposed for Kent** (for the approval summary):
  1. The store design chooses the storage engine (M12). With the one-module
     engine, the high end is 32,600, and the steady state after the cutover
     importer is deleted is 30,400: inside the budget by 4 lines, which is no
     real margin. **Superseded for the decision (WP17 ARCH-17, XV-28):** the
     data model's reconciled figures (see the SC-004 decision figures above: full target 33,500, steady state 30,500,
     96 over the 30,404 ceiling; register CR-16), plus the hosted-backend
     switch's 200-line high estimate, give 33,700 at cutover and 30,700 at
     steady state (3,296 and 296 over). Kent decides on those figures; any
     move from full-target to steady-state measurement is his explicit
     approval, never a design default.
  2. Count the cutover importer against the deletion budget as transitional
     code with an owner and a removal date (9.16), and measure SC-004 at
     steady state.
  3. Gate each component at its high estimate in its slice, and recalibrate
     the estimates from the first slices' measured sizes. **This is the
     operative control** (WP18 FR-06), not the 96-line comparison.
  4. If Kent keeps SC-004 literal with a standard-library store, the miss
     stands and is accepted or the scope is amended; the design does not fit
     the budget by omitting components.

## Hand-off to the store design and the slice plan

### Storage requirement for the store design

The store design (WP13) records the storage choice, reconciled with the module
list and the size estimate above, before the slice plan starts (M12). The
requirement:

1. **One writer process per bus root.** Only the server opens the store; a
   second opener is refused, and the CLI never opens it while the service runs
   (snapshot goes through the server).
   CR-S5-1 allows one offline maintenance command holding `LockRoot` to open the store with the server stopped.
2. **ACID transactions spanning owners.** The send transaction writes the
   message, its sequence, every delivery, any obligation and the retry-key
   record together; join writes a session, an acknowledgement and a session
   credential together; seat start commits the launch reservation before
   dispatch.
3. **A store-wide monotonic sequence** assigned at commit, never from a
   writer's clock.
4. **Durable before `ok`.** A commit is flushed to stable storage before the
   server answers; an unverified commit is `internal_error`.
5. **Absolute deadlines** stored with leases and expiries, so a restart neither
   extends nor shortens them.
6. **Strict reopen.** Every record carries `schema_version`; a record of the
   store's own version with an unknown member is `record_corrupt`; another
   version goes through its migration (contract standard, decoding).
7. **Explicit migrations** for every persisted change, with a migration
   journal, a consistent online snapshot, and a rollback rehearsal with
   outstanding deliveries intact.
8. **Identifier preservation** for the one-time import: message,
   acknowledgement, obligation, cursor and session ids of the current system.
9. **Pure Go, no cgo,** one file per bus root, on Linux, macOS and Windows.
10. **Inspectable** through the read API (9.7): every record family has a read.
11. **No cloud or metered dependency,** and at most one third-party module.
12. **Slice volume:** thousands of messages and tens of sessions per root; no
    retention or compaction in the slice; retention is a later explicit rule.

### For the slice plan and contracts (WP14)

- Vectors cite the end-to-end table's rows and cases A1 to G, including case
  F (assign, handover, begin, finish), case G (a pause between roster read and
  assignment), the late-dispatch seat vector and the strengthened filtered
  read (case B).
- A transport vector sets a proxy variable to a listening test proxy and
  asserts that no request reaches it.
- A seat vector pauses a ready seat, releases it, then delivers a `stopped`
  report carrying the pause's hold epoch, and asserts the report is refused and
  the seat stays `ready` (the late-report race seen in the current system).
  `seat pause` is in slice 1 so case G and this vector use the documented
  command.
- Vectors cover rules (a) to (d) as the contract standard's required vectors
  1, 5, 6 and 7.
- The two requested codes enter the catalogue before any vector uses them.
- Slice 1 uses the Claude Code adapter with the terminal backend; the seams'
  other implementations return `unsupported`.

## Decisions

| Id | Decision | Alternatives | Principle |
|---|---|---|---|
| D-01 | One binary in three roles: server, CLI, per-conversation wake channel | Separate binaries per role; a per-machine wake daemon | 9.13, 9.8 |
| D-02 | Every durable bus record in one embedded store opened by the server alone; the engine is chosen by the store design | Per-domain files (the current system); a networked database | 9.3, 9.12 |
| D-03 | Thirteen product components, two libraries, one transitional component, each record with one owner | A store component owning every record; one component per current module family | 9.3, 9.8 |
| D-04 | Deliveries are independent of the history cursor; reads never consume; acknowledgement names delivery ids | Read advances the cursor (the current system) | 9.5, 9.4 |
| D-05 | An unconfirmed external handover or a work claim whose holder lost live authority stalls; a retry needs `safe_to_retry` with evidence about the original effect, or idempotency enforced at the effect's destination, never process exit alone; requeue and execution need an open obligation | Automatic redelivery; at-most-once | 9.5, 9.6 |
| D-06 | Only `work finish` by the assignee discharges an obligation, by publishing the canonical correlated `reply`; a handover never consumes a delivery | Any reply naming the request; handover as acknowledgement | 9.4 |
| D-07 | Retry keys are scoped to the caller's membership (the session; the registered agent and its conversation for a base bearer), not to a session credential, so a replay after a rejoin with continuity finds the original, and a later membership of the conversation, in any project, never replays or re-executes it (WP17 XV-01, ARCH-02). Exception: `agent-bus start` keys are scoped to the launcher's principal and the seat, because a headless `start --new` runs before any conversation exists | Scope by session credential | 9.5 |
| D-08 | Slice 1 supports Claude Code with the terminal backend on one platform | Codex first; hosted seats first | 9.10 |
| D-09 | Project and program acknowledgements are per conversation, reused only with authenticated continuity and an unchanged digest; approval binds the whole scoped policy | Reuse across conversations of one base | 9.6 |
| D-10 | The wake channel is attached per launched conversation; loading it for every session through user settings is rejected | User-level settings for every session | 9.11 |
| D-11 | One kind vocabulary with one `reply` kind; `work assign` and `work finish` are the guarded work commands | Separate project and program vocabularies | 9.8 |
| D-12 | One assignment eligibility rule, applied at read and revalidated at publish | Lead reasoning over raw session records | 9.1 |
| D-13 | 21 Directive 6 commands merged or renamed; 2 commands added | Keeping all 89 | 9.8 |
| D-14 | Governance source read through the owner's JSON export; no YAML parser | Parse role packs and charters directly | 9.12 |
| D-15 | The 27 keep-pending items are not rebuilt; Python is retained until each named migration | Rebuild compatibility in Go | 9.15, 9.16 |
| D-16 | SC-004 high-end miss disposed as proposed above | Fit by omitting components | SC-004, 9.16 |

## Round 2 dispositions

The approval review of round 1 (Codex `gpt-6.2-astra`, effort max, read-only,
2026-11-28) rejected the design with 13 blockers and 4 notes; the orchestrator
ruled all 13 blocking. Each fix was traced through the state machines before
and after; the state machines' own round 2 section names the row or case.

| Finding | Disposition | Where |
|---|---|---|
| 1 A confirmed handover stranded the assignment | Fixed: handover is a separate facet of a delivery and never consumes it | State machines, delivery; case F; [messaging](#component-messaging) |
| 2 Stalled work could be stranded, or revived after a forced cancel | Fixed: resume by the same conversation or finish with recovered result and evidence; requeue and execution need an open obligation; forced cancel withdraws | State machines, D7 to D10; case C3 |
| 3 Missing history was enough to retry | Fixed: the retry evidence rule | State machines, delivery; [provider adapter seam](#seams) |
| 4 A late dispatch could put two agents on a seat; E12 ended a healthy session | Fixed: a reservation is released only on confirmed process absence and dispatch end; a gone session leaves the seat `uncertain`; a handover lease end leaves the session live | State machines, seat; E13; [lifecycle seam](#seams) |
| 5 Unresolved replays could settle an attempt | Fixed: only `ok` settles an attempt that went unknown; the full intent is kept; explicit discard | State machines, attempt; [cli](#component-cli); contract standard, retry keys |
| 6 A headless start had no conversation identity | Fixed: reservation keyed in the launcher's scope; launch-id binding with the server-minted conversation reference and a child-private launch proof; continuity before reuse | State machines, seat and join flow; [join and launch](#join-and-launch) |
| 7 A lead could be minted without approval | Fixed: mint guards for digest, intent-bound approval and slot availability on every path | State machines, join flow |
| 8 No program acknowledgement gate | Fixed: per-conversation program acknowledgements gating history, send and wake, rechecked on held reads | State machines, session; [membership](#component-membership) |
| 9 Approval did not bind grants and limits | Fixed: one policy digest over the whole scoped policy, verified at publish | [governance](#component-governance) |
| 10 `result` contradicted the unified reply | Fixed: one `reply` kind; `work finish` publishes the canonical correlated reply | [Unified message kinds](#unified-message-kinds-m5); state machines, obligation |
| 11 Wake-dependent work could go to a paused seat | Fixed: fresh positive wake readiness and an unpaused seat, rechecked at publish and before `unchanged` | [Assignment rule](#lead-roster-and-assignment-rule-m6); case G |
| 12 Slice 1 lacked the wake channel's writes and the available-agent view | Fixed: `wake.handover_claim`, `wake.handover_confirm` and `observation.report` with routes, grants and owners; available agents as a separate roster member; `session offer` in slice 1 (later moved out of slice 1 by the slice plan's lean-rule pass; WP18 FR-07) | [Command catalogue](#command-catalogue) |
| 13 A proxy could receive the bearer | Fixed: proxy selection disabled on the credential transport, with a vector | [cli](#component-cli); [credential issuer seam](#seams) |
| Note 14 Governance failures had no HTTP status | Folded in: `request_invalid` 400 for an invalid export, client-side `could_not_check` for an unreadable one | [Governance source seam](#seams) |
| Note 15 Weak filtered-read vector | Folded in | State machines, case B |
| Note 16 Standing-seat visibility | Folded in: `standing_seat_visibility`, `unsupported` in slice 1 | [Lifecycle seam](#seams) |
| Note 17 Rejecting AP-1 or AP-3 had no consequence | Folded in: each now returns a stated guarantee or scope to Kent | [Amendment proposals](#amendment-proposals) |

The size estimate moved from 19,200-33,800 to 19,350-34,100.

## Round 3 (scoped, lead ruling)

The lead authorised one scoped round after the round 2 review, limited to ten
rules. This document changed only where those rules reach it; the state
machines' own Round 3 section lists every rule and traces rules 1, 4, 5 and 6.

| Rule | Change here |
|---|---|
| 3 Launcher-and-seat retry-key scope for headless `start --new` | [D-07](#decisions) |
| 4 Process exit never authorizes re-execution | [D-05](#decisions) |
| 6 Operator hold survives expiry and rejoin; hold epochs; `seat pause` in slice 1 | [Command catalogue](#command-catalogue) (`seat pause`, `seat report`); WP14 vector in the [hand-off](#for-the-slice-plan-and-contracts-wp14) |

Rules 1, 2, 5 and 7 to 10 change only the state machines and the contract
standard. The size estimate does not move.
