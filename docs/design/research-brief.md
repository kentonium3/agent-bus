# Research brief: established practice for the control suite design

> **History.** This is the research done before the design, on 2026-11-28. It is kept for its sources and its reasons. It does not describe the current system.

**Status:** input to the contract standard and the target design. Not a decision
record: the target design decides, and Kent approves it.
**Date:** 2026-11-28. Every source below was accessed on this date.
**Author:** Claude Opus 5.5 (researcher role).
**Second opinion:** Codex `gpt-6.2-astra` at reasoning effort `max`, read-only,
2026-11-28, one run covering all six areas. Its points and their dispositions
are in the "Second opinion record" at the end.
**Revision:** round 2, 2026-11-28, after the WP approval review (Codex
`gpt-6.2-astra`, `max`, read-only) rejected round 1. See "Round 2
dispositions".

This brief checks the six riskiest design areas of the agent bus control suite
against established public practice, so the design rests on more than the
project's own history. For each area it gives the practice, the options, one
recommendation, the architecture principle the recommendation serves, and where
the current system stands.

Principle numbers refer to section 9 of the program charter ("9.5" is principle
5). "Section 10" is the charter's design rules. Recommendations are sized for
the thin slice (one server and store, join, send, read, one lead and one
worker, on its own bus root beside the current system) and its named seams,
not for every future possibility. A finding that would change a principle is
written as an **amendment proposal candidate** for Kent, never adopted here.

## Summary

| # | Area | Recommendation | Principle | Confidence |
|---|---|---|---|---|
| 1 | Message delivery semantics | One store-wide sequence; a retry key on every write, committed with its effect; per-recipient deliveries claimed by lease and acknowledged explicitly, independent of the history cursor, so reading never consumes; automatic redelivery only for idempotent handling, reconciliation for the rest | 9.5, 9.4 | High |
| 2 | Agent protocols | One side-effect-free cursor read, served first as an HTTP long poll; a small obligation state machine informed by the A2A and MCP task models; authorised discharge; cooperative cancellation; MCP only as a provider-adapter surface | 9.9, 9.8, 9.4, sec. 10 provider seam | Medium-high |
| 3 | Process supervision and lifecycle | The OS service manager supervises the one binary; exit codes separate permanent refusal from transient failure; liveness, readiness and seat presence through the API; seat start records a launch identity before dispatch and refuses a second launch while ownership is unknown | 9.10, 9.13, 9.14, 9.3 | High |
| 4 | CLI contracts | One envelope; exit code derived from status only (0 ok, 2 refused, 3 uncertain), 1 only when no envelope could be written; JSON on stdout only under `--json`; a closed refusal catalogue with next steps; one documented grammar | 9.6, sec. 10 contract standard | High |
| 5 | Schema-first APIs | JSON Schema 2020-12 with versions in `$id` and records; strict decoding (no unknown, duplicate or case-folded members); black-box scripts against the built binary; RFC 8785 for structured fingerprints; a migration for every persisted change | 9.2, 9.15 | High |
| 6 | Credentials over a private network | Capability-scoped bearer tokens bound to one bus origin, stored hashed, client-generated for joins; authorisation per actor and resource; no redirects; TLS with hostname verification under a trust root the install pins; sender constraints left to a later seam implementation | 9.11, sec. 10 credential seam | Medium-high |

## Method

- **Sources.** Specifications and primary documentation from the publisher of
  the practice: IETF RFCs and drafts, WHATWG, The Open Group, the protocol
  projects' own specifications, and vendor reference manuals for their own
  systems. Each area cites at least two independent publishers. Blogs and
  marketing pages are not used.
- **Current position.** Checked against the current Python system at the
  mission's evidence baseline. The 2026-11-08 architecture review predates that
  baseline and several of its findings have since been fixed, so a point taken
  from the review without a fresh check is marked "(review)"; the mission's
  refreshed review re-checks those. The system is described by capability
  only; code citations live in the local, non-exported part of this design
  package.
- **Lean rule.** Each recommendation states what the thin slice builds and what
  stays a named seam with no implementation yet (9.10).

---

## Area 1: Message delivery semantics

**Question.** How does the bus guarantee that a retry or a restart never loses
or doubles work (9.5), with message, delivery and obligation states enforced in
one place (9.4)?

### Established practice

- **At-least-once delivery with a lease.** A consumer that receives a message
  holds it invisibly for a visibility timeout and must delete (acknowledge) it.
  If it does not, the message becomes visible again and is redelivered, so a
  crash never loses it. The same documentation is explicit that at-least-once
  delivery can still deliver twice, and recommends a heartbeat that extends the
  lease for long work and a dead-letter queue after repeated failures [S1].
- **Deduplication by producer key.** A producer-supplied deduplication id makes
  a resend inside a fixed window (five minutes in [S2]) an accepted no-op: it is
  acknowledged but not delivered again [S2].
- **Idempotency keys for HTTP writes.** The IETF draft standardises an
  `Idempotency-Key` request header. A resource that keeps a fingerprint of the
  request answers a reuse of the key with a different payload with 422, and a
  retry that arrives while the original is still in flight with 409. Expiry is
  left to each resource, which should publish its policy [S3].
- **Ordering is per key, not global.** Messages that share an ordering key are
  delivered in publish order; different keys have no order. A redelivery
  replays every later message of that key too, even acknowledged ones [S4].
- **Transactional outbox.** When a service must update its database and publish
  a message atomically, it writes the message to an outbox in the same
  transaction and a relay publishes it later. The relay can publish twice, so
  consumers must be idempotent, typically by remembering processed message ids
  [S5].

### Options

| Option | Gains | Costs |
|---|---|---|
| A. Read-advances-cursor (read is the acknowledgement) | Simple; one cursor per reader | A crash between read and handling loses the message; a filtered read consumes what it skipped |
| B. Lease plus explicit acknowledgement per recipient | No loss on crash; "delivered" and "handled" are distinct, inspectable states | A delivery record per recipient; a lease timer; duplicates must be tolerated |
| C. Exactly-once by distributed transaction | No duplicates | Not achievable end to end with an external agent as consumer; heavy |
| D. Outbox with a separate relay | Atomic with business writes in a separate system | A relay process; only pays off when the notification target is outside the store |

### Recommendation

Adopt **B**, with the store as the single writer of message, delivery and
obligation state:

1. **One store-wide sequence.** The store stamps each accepted message with a
   monotonic sequence that is unique across the whole store, so a reader's
   cursor is unambiguous even when its inbox spans several conversations.
   Ordering is promised only within a conversation, as in [S4]. Writer clocks
   never decide order.
2. **A retry key on every write, committed with its effect.** The caller
   supplies the key and the CLI keeps it in a local attempt record until the
   outcome is known (Area 4 explains why the key is never printed). In one
   storage transaction the store commits the key (scoped to the caller), a
   fingerprint of the request's intent, the sequence, the message, its
   deliveries, any obligation, and the result. The message record keeps its
   key for as long as the message exists, so no separate result cache can
   expire under a retry.
   - Same key, same fingerprint: the caller is re-authorised, then gets the
     original result marked as a duplicate, exit 0.
   - Same key, different fingerprint: refusal `retry_key_reused` (the 422 case
     of [S3]).
   - Same key while the first attempt is still running: `busy` with a retry
     hint (the 409 case of [S3]).
3. **Reading never consumes; delivery is a separate claim.** The history read is
   side-effect-free and takes a cursor. Work is taken by a keyed *claim* write
   that leases the caller's pending deliveries, independent of any history
   cursor: a delivery whose lease expires is eligible again even if the reader's
   cursor has moved past it. Delivery states are `pending → leased →
   acknowledged`, plus `stalled`, the dead-letter state of [S1]. The claim says
   whether handling the delivery is idempotent (bus-only effects, such as a
   reply sent under its retry key) or may have an external effect.
   - Idempotent: on lease expiry the delivery returns to `pending`
     automatically, and becomes `stalled` after a bounded number of expiries.
   - External, or not declared: on lease expiry it goes straight to `stalled`,
     because the external attempt may already have happened. It stays
     inspectable until the worker or the lead records a reconciliation.
     `done` (the external effect happened) is terminal: the delivery is
     acknowledged and is never claimable again. Only `safe_to_retry` (the
     effect did not happen) returns it to `pending`.

   Only the authorised recipient holding the current lease can acknowledge.
   Filters narrow what a read returns and never change state.
4. **Obligations are records.** A request that expects a reply creates an
   obligation owned by the store. Discharge rules are in Area 2. Stall detection
   reads lease and obligation deadlines, so it is a rule, not a scan of prose.
5. **No relay in the slice.** With one embedded store as the only writer, the
   message and its deliveries commit together. Wake does not need an outbox:
   after a restart it rescans pending deliveries, which are the durable record
   of what still has to be notified. Wake notifications are hints and may repeat.
   A `stalled` delivery reconciled as `safe_to_retry` returns to `pending`
   under its original id; one reconciled as `done` stays acknowledged.

**Limit of the guarantee.** The bus can promise one committed bus effect per
intent. It cannot promise that a worker's external action (a provider call, a
file change) happens once: a worker can act and crash before acknowledging.
The bus therefore never replays such a delivery on its own; it is `stalled`
until reconciled, so the action is neither repeated silently nor lost. See
amendment candidate AC-2.

**Slice size.** Sequence, retry keys, claim with lease and acknowledgement,
obligations, `stalled` with recorded reconciliation, wake rescan. **Deferred.** Per-stream
retention policy, priority, cross-conversation ordering, any relay or separate
dead-letter service.

**Principle served.** 9.5 (idempotent, at-least-once) directly; 9.4, because
message, delivery and obligation each get one state machine enforced in the
store; 9.7, because `stalled` and lease deadlines are readable through the API.

### Current position

- Legacy channel messages are immutable files whose id the writer generates.
  Replaying the same stored message is refused as a conflict, so a retry looks
  like a collision; re-running the CLI send allocates a new id and can
  duplicate the message.
- Project discussion messages already carry a retry key: an identical retry
  returns the original publication, and a changed intent under the same key is
  refused. This is the model to generalise.
- Channel delivery order comes from writer timestamps; a writer whose clock lags
  a reader's cursor can post behind it, and the message is never seen.
- A consuming channel read that returns messages advances the reader's cursor
  over everything it covered, so a filtered read skips what the filter excluded
  for good; an empty result leaves the cursor alone. Reading is the
  acknowledgement, so a crash after the read loses the message.
- At the provider edge, behaviour differs by wake path. The seat bridge and
  the schema-7 program wake mark attempts left by a crash as uncertain and
  never resend them. Legacy program wake and project wake keep an attempt as
  `attempted` and suppress repeat delivery. The Codex adapter stops on a prior
  unresolved attempt and asks for manual reconciliation. Each path is
  at-most-once, and none records a reconciliation outcome in the bus.

### Sources

- [S1] Amazon Web Services, *Amazon SQS visibility timeout*.
  <https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html>
- [S2] Amazon Web Services, *Using the message deduplication ID in Amazon SQS*.
  <https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/using-messagededuplicationid-property.html>
- [S3] IETF HTTPAPI Working Group, *The Idempotency-Key HTTP Header Field*,
  draft-ietf-httpapi-idempotency-key-header-09.
  <https://datatracker.ietf.org/doc/draft-ietf-httpapi-idempotency-key-header/>
- [S4] Google Cloud, *Order messages* (Pub/Sub ordering keys).
  <https://docs.cloud.google.com/pubsub/docs/ordering>
- [S5] C. Richardson, *Pattern: Transactional outbox*, microservices.io.
  <https://microservices.io/patterns/data/transactional-outbox.html>

---

## Area 2: Agent protocols

**Question.** What do current agent and tool protocols teach about tasks,
replies, cancellation and push versus pull, so that every client (CLI, UI,
agent skill) uses the documented API (9.9) and the provider adapter seam
(section 10) has the right shape?

### Established practice

- **MCP, revision 2026-07-28.** Requests are stateless and self-contained; each
  carries its protocol version and capabilities. Servers do not initiate
  JSON-RPC requests; servers may still send notifications. The standard
  transports are stdio and Streamable HTTP, on which a reply is either a JSON
  object or a request-scoped SSE stream. Cancellation is a notification on
  stdio and closing the response stream on HTTP [S6].
- **MCP Tasks extension.** A long-running request may return a durable task
  handle instead of a result. The client polls `tasks/get`; states are
  `working`, `input_required`, `completed`, `failed`, `cancelled`, the last
  three terminal. Cancellation is cooperative: the server may still finish
  with a non-cancelled terminal state. Clients persist task ids so they can
  resume after a crash [S7].
- **A2A, version 1.0.0.** Tasks move through `SUBMITTED`, `WORKING`,
  `INPUT_REQUIRED`, `AUTH_REQUIRED`, and the terminal `COMPLETED`, `FAILED`,
  `CANCELED`, `REJECTED`. The operations are send, streaming send, subscribe,
  get and cancel, plus push-notification configuration. Cancel success "is not
  guaranteed" [S8].
- **Server-sent events.** An event stream carries an `id` per event; a client
  that reconnects sends the last id in `Last-Event-ID`, and the server's
  `retry` field sets the reconnection delay [S9].
- **Long polling.** The server holds a request until data is available or a
  timeout passes. RFC 6202 records the known costs: header overhead per
  message, latency of a new request after each response, and intermediaries
  that close idle connections [S10].

### Options

| Option | Gains | Costs |
|---|---|---|
| A. Long poll on a cursor | Works through every proxy and CLI; stateless server; one request shape | One request per batch; held connections |
| B. SSE on a cursor | Push latency; built-in resume via `Last-Event-ID` | A long-lived stream per client; harder from a plain CLI |
| C. Adopt MCP or A2A as the bus's own wire protocol | Off-the-shelf clients | Ties the core to fast-moving external specs; both model tool calls or agent tasks, not a multi-party message bus with obligations |
| D. Native bus API, with MCP as one adapter surface | The core stays the documented API; MCP clients still get tools | An adapter to maintain per provider |

### Recommendation

Adopt **A now, B later as a framing of the same read, and D**:

1. **One read with a cursor.** The read takes the store-wide sequence from
   Area 1 as its cursor and returns the envelope, with an empty list and the
   unchanged cursor when a wait completes idle. The slice serves it as a bounded
   long poll. A wait cut short by the network is retried from the same cursor
   and is never reported as an idle success [S10]. SSE, when the UI needs it, is
   a second framing of the *same* read with the sequence as the event `id`, so
   `Last-Event-ID` resumes where a long poll would [S9]. That is one way to read
   (9.8); taking work remains the Area 1 claim.
2. **A small obligation state machine.** The models in [S7] and [S8] agree on
   an open state, cooperative cancellation and terminal `completed`, `failed`
   and `cancelled`. The slice uses `open` and those three terminals and nothing
   else; `input_required` (both models) and `rejected` (A2A only) wait until a
   slice exercises them. An open obligation says only that a reply is owed, not
   that work has started. The bus carries assignment, replies and
   acknowledgements; it never models mission or work package state, which
   spec-kitty owns (section 10 boundary).
3. **Authorised discharge.** A reply discharges an obligation only if it names
   that obligation explicitly (by its request or obligation id), comes from the
   obligation's assignee, in the same conversation, with a kind that
   qualifies. A reply that names no obligation, or another one, discharges
   nothing. With two open requests to one worker in one conversation, replying
   to one leaves the other open; the contract carries that vector. The reply
   and the transition commit together. Terminal states are
   final: a cancel and a completion are serialised, so a late cancel cannot
   erase a completed reply. Closing a long poll ends only the wait.
4. **Cancellation is cooperative and visible.** A cancel is a request that the
   recipient acknowledges; the obligation may still end in another terminal
   state, and status reports what happened, never what was asked (9.6).
5. **MCP is an adapter, not the core.** The provider adapter exposes bus
   operations as MCP tools that return the one envelope, with MCP's error flag
   set exactly when the status is not `ok`. A provider that supports it may
   receive a one-way MCP notification as a wake hint, but the documented read
   stays the durable source; MCP servers no longer initiate requests [S6], so
   nothing may depend on server push.

**Slice size.** The long-poll read, the obligation states above, one provider
adapter per provider the slice runs. **Deferred.** SSE framing, A2A
interoperability, push-notification webhooks, `input_required`.

**Principle served.** 9.9 (API first: CLI, UI and skills all use the one read);
9.8 (one read operation); 9.4 (obligation transitions enforced in one place);
the section 10 provider seam, kept narrow.

### Current position

- Reads are an HTTP long poll with a server-side wait cap; the server may return
  early. Channel polls clamp an over-long wait, while program event polls
  refuse it.
- A project reply must name the discussion it answers and repeat its request
  id, or it is refused; this is the explicit reference recommended above.
- An idle `--json` channel read prints an empty JSON array: machine-readable,
  but a bare array with no envelope and no cursor.
- The live wake path for one provider already pushes a one-way MCP notification
  to the session, with the bus read as the source of truth.
- Messages use separate shapes for channel, project and program conversations
  (review). No SSE stream exists.

### Sources

- [S6] Model Context Protocol, *Specification*, revision 2026-07-28: overview and
  transports. <https://modelcontextprotocol.io/specification/2026-07-28> and
  <https://modelcontextprotocol.io/specification/2026-07-28/basic/transports>
- [S7] Model Context Protocol, *Tasks* extension. The extension has no
  revision-specific page; this is the text read on 2026-11-28.
  <https://modelcontextprotocol.io/extensions/tasks/overview>
- [S8] A2A Protocol, *Specification*, version 1.0.0.
  <https://a2a-protocol.org/v1.0.0/specification/>
- [S9] WHATWG, *HTML Living Standard*, section "Server-sent events".
  <https://html.spec.whatwg.org/multipage/server-sent-events.html>
- [S10] IETF, RFC 6202, *Known Issues and Best Practices for the Use of Long
  Polling and Streaming in Bidirectional HTTP*.
  <https://www.rfc-editor.org/rfc/rfc6202>

---

## Area 3: Process supervision and lifecycle

**Question.** How should the bus server, controller components and agent seats
be started, kept alive and observed, with lifecycle backends as a named seam
(9.10), one binary per platform (9.13) and health readable through the API
(9.14)?

### Established practice

- **Supervision trees.** A supervisor restarts failed children by a strategy
  (`one_for_one`, `one_for_all`, `rest_for_one`) and gives up when more than a
  set number of restarts happen inside a period, so a crash loop escalates
  instead of spinning. Children are `permanent`, `transient` (restart only on
  abnormal exit) or `temporary` [S11].
- **systemd.** `Restart=on-failure` is recommended for long-running services;
  `RestartSec` sets the delay; `RestartPreventExitStatus` lists exit codes that
  must not restart; `Type=notify` marks readiness only when the service says so;
  `WatchdogSec` kills and restarts a service that stops sending keep-alives;
  restarts are rate-limited [S12].
- **launchd.** `KeepAlive` keeps a job running. A job must not daemonize itself
  (no fork-and-exit), or launchd reads it as dead and may refuse to respawn it.
  Agents run per user while that user is logged in; daemons run system-wide
  [S13].
- **Windows Service Control Manager.** Failure actions (restart, run a command,
  reboot) are configured per failure count, with a reset period after which the
  count returns to zero [S14].
- **Probes.** Liveness decides restart, readiness decides whether to send work,
  and a startup probe holds the others off until start-up is done. A failed
  readiness check removes the target from service without restarting it [S15].
- **Terminal multiplexers.** `tmux new-session -d` creates a detached session;
  the tmux server keeps sessions running after clients detach;
  `remain-on-exit` keeps a pane after its command exits [S16].

The service managers differ: systemd suppresses restart per exit code [S12],
while launchd and the Windows service manager express restart policy in other
terms [S13], [S14]. A cross-platform design must not assume the systemd feature
everywhere.

### Options

| Option | Gains | Costs |
|---|---|---|
| A. OS service manager supervises the binary | Native on each platform; restart, rate limit and logs come free | A unit format per platform, with different restart controls |
| B. In-binary supervisor tree for components | One behaviour on every OS | Re-implements what the OS already does; the supervisor itself still needs the OS |
| C. Agent seats as detached multiplexer sessions | Non-interactive start; survives client disconnect; inspectable by a human | Unix multiplexer only; Windows needs another backend |
| D. Agent seats as OS services | Fully supervised | Interactive provider CLIs are not services; wrong shape for a seat |

### Recommendation

Adopt **A for long-running components and C behind the lifecycle seam for
seats**:

1. **The OS supervises; the binary does not daemonize.** The installer writes
   the native unit for the platform, pointing at the one binary behind the
   install pointer (9.13). The binary runs in the foreground [S13] and reports
   readiness where the platform supports it [S12]. The slice exercises one
   service manager; the others are generated later.
2. **Exit codes carry restart intent, narrowly.** Only a permanent start-up
   refusal (invalid configuration, a missing or revoked credential that cannot
   heal itself) exits with the refused code, which the unit marks
   do-not-restart where the platform allows. A transient failure (lock
   contention, a dependency not yet reachable, a credential mid-rotation) exits
   as uncertain and is restarted with a delay and a rate limit [S11], [S12],
   [S14]. A deliberate stop exits 0. A provider outage never stops the store.
3. **No supervisor tree inside the binary in the slice.** Components share one
   process; a fatal component error exits the process and the OS restarts it,
   which is `one_for_all` delegated to the OS [S11]. Revisit only if a component
   needs an independent restart.
4. **Health and presence through the API.** Each component publishes liveness
   and readiness (store open, able to serve), a heartbeat with its stated
   interval and a few counters [S15]. Seat presence (`working`, `idle`, `gone`,
   section 10) is derived from authenticated session activity and lease
   expiry, never from a process or terminal being alive, and is reported with
   the time of the last observation. A reader that cannot reach the health
   endpoint reports `unknown`, not unhealthy (9.6). Staleness is computed once,
   from the stated interval.
5. **Seat start keyed by a launch identity.** `start` for a project and role
   first reserves the seat identity (bus, hat, project, role) in the store, the
   one owner of that record (9.3), and records a fresh launch id in the
   reservation *before* dispatch. The backend is given that id in a form it can
   find again (for the terminal backend, the detached session's name [S16]).
   A later `start` resolves ownership from the store and the backend:
   - a live backend session carrying the recorded launch id is adopted;
   - while a dispatch under the recorded launch id is still outstanding, a
     second `start` (even with a different retry key) keeps that launch id and
     gets `busy`, or `uncertain` if the dispatch's fate is unknown; it never
     mints a new launch id;
   - no session, and the backend can say for certain that the recorded launch
     can no longer create one (its dispatch has finished or been abandoned),
     means a new launch under a new launch id;
   - if the backend cannot answer, the result is `uncertain` and no second
     launch happens until ownership is established.

   A contract vector holds start A's dispatch, issues start B, releases A, and
   asserts exactly one backend session for the seat.

   A title is only a label, never proof of identity. The seat is reported
   ready only after the launched agent completes an authenticated join. The slice has one terminal backend; a hosted-seat backend
   (T3) is a named interface with no implementation (9.10).

**Slice size.** One native unit, the exit-code rule, liveness, readiness and
seat presence, the reserved-identity start, one terminal backend.
**Deferred.** Units for the other platforms, watchdog keep-alives, the
hosted-seat backend, per-component restart.

**Principle served.** 9.10 (lifecycle backend is a seam, one implementation);
9.13 (one binary behind one pointer, units are plain files); 9.14 (health and
counters through the API); 9.3 (the store alone owns seat identity).

### Current position

- The controller installs the suite as systemd user units with
  `Restart=on-failure`, a five-second delay and exit status 2 excluded from
  restart, and has a managed install with a machine-wide upgrade that stops,
  moves and starts the suite.
- A self-restart helper relaunches a seat in a multiplexer pane or a Windows
  terminal tab; whether a non-interactive start joins an existing session or
  launches a new one is an open design question.
- Wake health has two writers with different shapes and several freshness
  clocks, and controller health is computed in two places (review).

### Sources

- [S11] Erlang/OTP, *Supervisor Behaviour*.
  <https://www.erlang.org/doc/system/sup_princ.html>
- [S12] systemd project, *systemd.service* manual.
  <https://www.freedesktop.org/software/systemd/man/latest/systemd.service.html>
- [S13] Apple, *Creating Launch Daemons and Agents*.
  <https://developer.apple.com/library/archive/documentation/MacOSX/Conceptual/BPSystemStartup/Chapters/CreatingLaunchdJobs.html>
- [S14] Microsoft, *SERVICE_FAILURE_ACTIONSA structure*.
  <https://learn.microsoft.com/en-us/windows/win32/api/winsvc/ns-winsvc-service_failure_actionsa>
- [S15] Kubernetes, *Liveness, Readiness, and Startup Probes*.
  <https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/>
- [S16] OpenBSD, *tmux(1)* manual.
  <https://man.openbsd.org/tmux.1>

---

## Area 4: CLI contracts

**Question.** What conventions give honest, machine-readable results (9.6) and
one contract standard (section 10): one envelope, exit 0 for success, JSON on
stdout only under `--json`, catalogued refusals with next steps, consistent
flag order?

### Established practice

- **POSIX utility syntax.** Options precede operands (guideline 9); the first
  `--` ends options (guideline 10); the order of different options should not
  matter (guideline 11). Where global options go relative to a subcommand is
  left to the application [S17].
- **sysexits.** Defines codes such as 64 (usage), 69 (unavailable), 75
  (temporary failure) and 78 (configuration). Its own manual now calls the
  interface deprecated, not portable, and notes that the right value is often
  ambiguous [S18].
- **Widely used CLIs.** The GitHub CLI uses a small table: 0 success, 1 general
  failure, 2 interrupted, 4 authentication required, with per-command
  additions [S19].
- **Command-line guidelines.** Primary output on stdout, logs and errors on
  stderr; JSON when `--json` is passed; zero on success and non-zero on
  failure; when the user did something wrong and the intent is guessable,
  suggest the fix [S20].
- **HTTP problem details.** A stable `type` identifies the problem class;
  `title` does not change between occurrences; `detail` is for humans and must
  not be parsed; clients ignore unknown extension members [S21].
- **HTTP semantics.** A redirect can be a normal answer to a successful write
  (303 See Other after a POST), and 401 (no valid credentials) is distinct from
  403 (credentials valid, action not allowed) [S22].

### Options

| Option | Gains | Costs |
|---|---|---|
| A. Rich exit table (sysexits-style) | Shell scripts branch on cause | Ambiguous mapping [S18]; drifts across command families |
| B. Small exit table derived from a status, plus a code in the envelope | Scripts branch on three outcomes; agents read the code | Needs `--json` for the cause |
| C. RFC 9457 bodies for HTTP, a separate envelope for the CLI | Standard HTTP shape | Two result shapes, against "one envelope" |
| D. One envelope for CLI and HTTP bodies, borrowing RFC 9457's rules | One parser for every client | Not the registered problem media type |

### Recommendation

Adopt **B and D**:

1. **One envelope everywhere**: schema version, operation, a closed status
   (`ok`, `refused`, `uncertain`), a code from the catalogue, data, a next step
   and warnings. HTTP bodies carry the same envelope. One table maps each
   catalogue code to its status, CLI exit and HTTP status, so 401 and 403 stay
   distinct codes [S22]. From [S21], adopt the rules, not the media type: the
   code is the stable identifier and the message is for humans and never
   parsed. Unknown members are ignored by clients reading responses, so the
   server can add fields; requests and reopened records follow Area 5.
2. **Exit codes come from the status alone**: `0` ok (including ok with
   exclusions, or a verified duplicate retry that replays the original result),
   `2` refused (including usage errors), `3` uncertain. An internal fault the
   binary catches is `uncertain` with code `internal_error`, exit 3, because
   its outcome is unverified. `1` is reserved for the case where no envelope
   could be written at all. The Go runtime exits 2 on an unrecovered panic,
   which would read as "refused", so the binary recovers panics at its top
   level. This follows the small-table practice of [S19] and avoids the
   ambiguity [S18] warns about.
3. **Lost replies are uncertain.** A write whose reply is lost, or that is
   answered with any redirect (the client never follows redirects, Area 6), has
   an unknown disposition: status `uncertain`, exit 3. The next step names a
   local attempt reference, a short id for the CLI's own record of the attempt,
   never the retry key. Re-running with that reference makes the CLI resend
   the retained key, so the Area 1 retry settles the outcome. A redirect on a
   read is a refusal.
4. **Streams**: under `--json`, stdout carries exactly one envelope and nothing
   else, including when idle; without it, stdout is the human rendering;
   diagnostics and progress always go to stderr [S20].
5. **Refusal catalogue**: snake_case codes in one registry shared by server and
   client, each with a fixed message, whether a retry can help, and a next step
   that is an exact command where one exists [S20]. The slice's catalogue holds
   only the codes the slice can emit. No message, warning, parser error or
   suggested command echoes request values or credentials (9.11); a contract
   test passes a synthetic secret marker in a malformed argument, in a
   simulated upstream error, and as the retry key of a write whose reply is
   lost, and asserts that neither output stream contains it.
6. **Grammar**: one documented grammar, `agent-bus <command> [options]
   [--] [operands]`, with every option accepted in any order after the command,
   per POSIX guidelines 9-11 [S17]. "Consistent order" is a documentation rule:
   help, examples and rendered instruction text use one canonical option order
   (scope options such as project and role, then operation options, then
   `--json`). A test passes a payload that begins with `-` after `--`.

**Slice size.** The envelope, the mapping table, the exit function, the
catalogue for slice codes, the stream rule, the secret-marker test.
**Deferred.** Human rendering beyond plain text.

**Principle served.** 9.6 (honest results) and the section 10 contract standard,
point by point; 9.11 for the no-echo rule.

### Current position

- The wake and update result envelopes already use exits 0, 2 and 3 for ok,
  refused and uncertain; they are the model to generalise.
- Elsewhere about twelve client output shapes exist (review), the server
  produces at least six distinct error body shapes, registration maps
  `uncertain` to exit 1, and reason and next step live in different places per
  envelope.
- Setup still reports a local file-system error as `refused`, a permanent
  exit 2 for a recoverable fault; onboarding now classifies it as `uncertain`.

### Sources

- [S17] The Open Group, *Base Definitions, chapter 12: Utility Conventions*
  (POSIX.1-2024). <https://pubs.opengroup.org/onlinepubs/9799919799/basedefs/V1_chap12.html>
- [S18] FreeBSD Project, *sysexits(3)* manual.
  <https://man.freebsd.org/cgi/man.cgi?query=sysexits>
- [S19] GitHub, *gh help exit-codes*.
  <https://cli.github.com/manual/gh_help_exit-codes>
- [S20] *Command Line Interface Guidelines*. <https://clig.dev/>
- [S21] IETF, RFC 9457, *Problem Details for HTTP APIs*.
  <https://www.rfc-editor.org/rfc/rfc9457>
- [S22] IETF, RFC 9110, *HTTP Semantics*, sections 15.4.4 (303), 15.5.2 (401)
  and 15.5.4 (403). <https://www.rfc-editor.org/rfc/rfc9110>

---

## Area 5: Schema-first APIs

**Question.** How do we give every surface a versioned schema and a black-box
contract test before an implementation (9.2) while carrying no backward
compatibility burden (9.15)?

### Established practice

- **JSON Schema 2020-12.** `$schema` names the dialect and `$id` gives each
  schema resource its canonical URI; a dialect is a set of vocabularies listed
  by its meta-schema [S23].
- **Black-box script tests.** The Go command's own script tests run each
  script, a text archive, in a fresh temporary work directory; `exec` runs a
  program, a `!` prefix means the command must fail, `stdout` and `stderr`
  match patterns in the captured output, and `cmp` compares files [S24]. The
  same engine is published for other projects as `testscript`.
- **Consumer-driven contracts.** Pact generates contracts from consumer tests
  and checks only what consumers use. It is contract by example, not a full
  description of the interface, and needs the consumers' tests as input [S25].
- **Schema evolution discipline.** Protocol Buffers never reuse a removed field
  number, reserve removed names, and treat a changed field number as breaking
  unless every reader and writer moves together [S26].
- **Canonical JSON.** RFC 8785 defines a deterministic serialisation for
  hashing and signing JSON [S27].
- **Decoder behaviour.** Go's standard JSON decoder matches object keys to
  struct fields case-insensitively (preferring an exact match) and permits
  duplicate names; its `DisallowUnknownFields` option rejects only keys that
  match no field [S28].

### Options

| Option | Gains | Costs |
|---|---|---|
| A. JSON Schema per surface, golden script tests against the built binary | Language-neutral; tests the real artefact on each OS | Schemas and scripts to keep in step |
| B. Consumer-driven contracts | Tests only what is used | Consumers are our own clients in the same repository; adds a framework |
| C. An IDL (OpenAPI or Protocol Buffers) generating code | Generated types | A code generator and runtime dependency; covers HTTP or records, not the CLI |
| D. Compatibility windows and dual readers | Mixed versions interoperate | Exactly the burden 9.15 rejects |

### Recommendation

Adopt **A, with an explicit migration in place of D**:

1. **Schemas.** JSON Schema 2020-12 for every request, envelope, event and
   persisted record. Each schema's `$id` carries its version, and each record
   carries an integer `schema_version`. One unknown-member rule per direction,
   so each vector has one expected result:
   - requests: closed, an unknown member is a refusal;
   - responses and events: clients ignore unknown members;
   - reopened records: a record of the store's own version with an unknown
     member is refused as corrupt; a record of another version goes through
     its migration.
2. **Strict decoding.** For requests and reopened records, the decoder rejects
   unknown members, duplicate members and members that match a field only by
   case, before schema validation can lose that information [S28]. Required
   fields are checked explicitly. Clients decoding responses and events still
   reject duplicate and case-folded members but accept unknown ones, as item 1
   specifies.
3. **Vectors before code.** Positive and negative vectors are written with the
   schemas, before the implementation (9.2). They are exercised against the CLI,
   the HTTP endpoint, the event read, and persisted records on reopen, not only
   through requests the CLI happens to generate.
4. **Black-box tests.** Contract tests run the built binary in a temporary home
   with scripts in the `testscript` style [S24]: input, expected exit code,
   expected stdout envelope validated against its schema, expected stderr
   pattern. Refusal vectors cover every catalogued code the slice can return.
   The same scripts run on Linux, macOS and Windows in CI.
5. **A migration for every persisted change.** Any change to persisted data,
   including a changed default that leaves old records valid, ships with an
   explicit migration (9.15). A rollback rehearsal with outstanding deliveries
   intact runs at cutover, and for any migration that can affect outstanding
   deliveries. A record written by the current system is read
   only by the one-time cutover migration and its tests; it is not an ongoing
   compatibility promise, and the slice, which runs on its own bus root, does
   not need it. From [S26], keep one cheap rule: a removed field name is never
   reused with a new meaning.
6. **Canonical JSON for structured fingerprints only.** The retry-key
   fingerprint and scope hashes use RFC 8785 [S27] over a defined set of intent
   fields with defaults applied and recipient lists sorted, so "the same
   intent" is a rule, not a serialiser accident. For `send` the minimum set is
   the destination (conversation and sorted recipients), the kind, the body
   and the reply reference (request or obligation id, or none); the sender
   comes from the credential and the retry key scopes the record, so neither
   is hashed. The existing vector inputs are reused, with fresh RFC 8785
   expectations for the Unicode-ordering and large-integer cases. Credential
   and artefact bytes are hashed directly.
7. **Dependencies.** A schema validator is needed by the tests, not by the
   binary. Keep it a test-only dependency and justify it in the module policy
   (9.12).

**Slice size.** Schemas and vectors for join, send, read, claim and acknowledge,
the envelope and the slice's records; strict decoding; the script runner.
**Deferred.** The cutover fixture corpus (cutover phase), generated
documentation, OpenAPI publication.

**Principle served.** 9.2 (contracts first) and 9.15 (velocity over
compatibility).

### Current position

- Versioned JSON Schemas already exist for ten record families (messages,
  sessions, projects, participant, wake, manager, operator, install, apply,
  seats), with a test that pins the exact inventory. The new design can reuse
  the ones that match slice records and spend its effort on the uncovered
  surfaces: the CLI envelope, the HTTP bodies and the event read.
- A canonical JSON module with golden byte and hash vectors exists, including
  large-integer and Unicode-ordering cases, with migration boundaries for
  values written by older code; those vectors carry over to the change of
  algorithm.
- The upgrade service's integration suite already runs a compiled executable
  against wire requests and checks the responses. A black-box contract corpus
  for the whole bus, which the charter requires, does not exist.

### Sources

- [S23] JSON Schema, *JSON Schema: A Media Type for Describing JSON Documents*,
  draft 2020-12. <https://json-schema.org/draft/2020-12/json-schema-core>
- [S24] Go project, *cmd/go script tests* README.
  <https://go.googlesource.com/go/+/refs/heads/master/src/cmd/go/testdata/script/README>
- [S25] Pact Foundation, *Introduction to Pact*. <https://docs.pact.io/>
- [S26] Google, *Protocol Buffers Language Guide (proto 3)*, "Updating a Message
  Type". <https://protobuf.dev/programming-guides/proto3/>
- [S27] IETF, RFC 8785, *JSON Canonicalization Scheme (JCS)*.
  <https://www.rfc-editor.org/rfc/rfc8785>
- [S28] Go project, *encoding/json* package documentation, `Unmarshal` and
  `Decoder.DisallowUnknownFields`. <https://pkg.go.dev/encoding/json>

---

## Area 6: Credentials over a private network

**Question.** How should credentials carry only the capabilities their holder
needs, never appear in output, logs or messages, and travel over TLS on a
private overlay network (9.11), with credential issuers as a seam (section 10)?

### Established practice

- **OAuth security best current practice.** Access tokens should be limited to
  the minimum privileges the use case needs and to specific resources and
  actions; audience-restricted to one resource server, which must refuse tokens
  not meant for it; and, where possible, sender-constrained by mutual TLS or
  DPoP so a leaked token cannot be replayed [S29].
- **Bearer tokens.** Any party holding a bearer token can use it, so it must be
  protected in storage and in transit, sent only over TLS to a verified server,
  and kept out of URLs [S30].
- **Redirects.** Go's HTTP client drops `Authorization` and `Cookie` when it
  follows a redirect to a host that is not the same domain or a subdomain of it,
  and lets a caller stop following redirects entirely [S31]. curl likewise does
  not pass these headers to other origins on redirect [S32].
- **Secrets management.** Rotate automatically and in phases (accept the old
  secret while issuing the new); prefer short-lived, dynamically issued
  credentials that are revoked when no longer needed; never log secrets [S33].
- **TLS on an encrypted overlay.** A WireGuard-based overlay already encrypts
  traffic, but clients and browsers still expect TLS. Publicly trusted
  certificates for overlay names are recorded in public Certificate
  Transparency logs, which exposes machine names [S34].

### Options

| Option | Gains | Costs |
|---|---|---|
| A. Opaque bearer tokens, stored hashed, capability-scoped | Simple; standard library only; revocable by deleting a record | Replayable if leaked |
| B. Signed self-contained tokens | Verify without a lookup | Key management; revocation needs a list; no gain for one server |
| C. Sender-constrained tokens (mutual TLS, DPoP) | Leaked tokens are useless | Key material per client and proof checks on every request; more than the slice needs |
| D. Publicly trusted certificates for TLS | Trusted everywhere with no setup | Machine names in public logs [S34] |
| E. A trust root the install pins | No public exposure; no external dependency | Install must provision the root and renew leaves |

### Recommendation

Adopt **A with E, and name C as a later implementation of the credential
seam**:

1. **Tokens.** Opaque random bearer tokens, stored only as a hash and compared
   in constant time. Each carries a closed set of capabilities and is bound to
   one bus, which refuses tokens for any other audience [S29]. A session token
   holds at most its base credential's capabilities and expires with the
   session lease.
2. **Join without a recoverable secret.** A join must be retryable (Area 1)
   without the server keeping a secret it can hand back. The client generates
   the session secret, saves it in owner-only storage before it calls join, and
   registers only its hash under its authorised base credential; a retry of the
   join returns a receipt that contains no secret.
3. **Authorisation per actor and resource.** A capability says what kind of
   action is allowed; each request is also checked against who the caller is,
   which conversation or delivery it touches, and whether the parent grant is
   still current [S29]. A held long poll rechecks before it releases data.
4. **Rotation and revocation.** Base credentials rotate with an overlap window,
   the new token accepted alongside the old until the old expires [S33].
   Explicit revocation is immediate and also invalidates every session derived
   from the revoked credential, overlap or not.
5. **No credential reaches the wrong server.** The credential is bound to the
   provisioned HTTPS origin of its bus. Before it sends authorisation [S30],
   the client requires both checks: the chain ends at the pinned trust root,
   and standard hostname verification matches the certificate to the
   provisioned origin's name [S35]. A certificate for another name, even one
   issued under the pinned root, fails before the bearer token is sent; the
   contract carries that vector. The client never follows redirects (a
   redirect is handled as Area 4 describes), which is stricter than the Go
   default [S31].
6. **Secrets stay out of every output.** Tokens never appear in envelopes,
   logs, messages or error text; the secret-marker test in Area 4 checks it
   [S30], [S33].
7. **TLS.** The bus serves TLS on the private overlay with a leaf certificate
   under a trust root that the install provisions and pins; leaves renew
   beneath it. No machine-identifying name goes into a publicly logged
   certificate [S34]. See amendment candidate AC-1.
8. **The seam.** The credential issuer is an interface. The slice has one
   issuer, the bus's own token store. Hosted suites, accounts and
   sender-constrained tokens are later implementations; sender constraints
   also need proof checks on every request, so they touch the request pipeline
   as well as the issuer [S29].

**Slice size.** Token hashing, capabilities, audience and origin binding,
client-generated join secrets, per-resource checks, session expiry, immediate
revocation, the no-redirect client, TLS with a pinned root.
**Deferred.** Sender-constrained tokens, external issuers, automated rotation
schedules, automated certificate issuance.

**Principle served.** 9.11 (least privilege, no secrets in output, TLS on the
private network) and the section 10 credential seam; 9.5 for the retryable
join.

### Current position

- Authentication records store tokens only as SHA-256 hashes, with a closed
  capability vocabulary; sessions hold exactly their base's capabilities.
- Exception: project onboarding also persists the minted session credential
  and returns it when a handover is retried, so a recoverable secret exists
  outside the authentication records. Item 2 above removes the need for it.
- Self-registration already generates its token on the client and sends only
  the hash.
- Redirect refusal is in place on the client paths that once followed
  redirects and forwarded the bearer header, with regression tests that a
  redirect to another origin (another port on the same host) never contacts
  its target.
- Remote clients reach the server through the overlay network's HTTPS front.
- Some server error texts echo request values (review).

### Sources

- [S29] IETF, RFC 9700, *Best Current Practice for OAuth 2.0 Security*,
  sections 2.2.1, 2.3 and 4.10. <https://www.rfc-editor.org/rfc/rfc9700>
- [S30] IETF, RFC 6750, *The OAuth 2.0 Authorization Framework: Bearer Token
  Usage*, section 5. <https://www.rfc-editor.org/rfc/rfc6750>
- [S31] Go project, *net/http* package documentation, type `Client`.
  <https://pkg.go.dev/net/http#Client>
- [S32] curl project, *curl man page*, options `--header` and `--location`.
  <https://curl.se/docs/manpage.html>
- [S33] OWASP, *Secrets Management Cheat Sheet*.
  <https://cheatsheetseries.owasp.org/cheatsheets/Secrets_Management_Cheat_Sheet.html>
- [S34] Tailscale, *Enabling HTTPS*.
  <https://tailscale.com/kb/1153/enabling-https>
- [S35] IETF, RFC 9525, *Service Identity in TLS*.
  <https://www.rfc-editor.org/rfc/rfc9525>

---

## Amendment proposal candidates

These are candidates for Kent. None is adopted by this brief, and each
recommendation above already works within the current text of its principle.

### AC-1: keep machine names out of public certificates (9.11)

- **Principle:** 9.11, Least privilege.
- **Current text:** "TLS runs over the tailnet."
- **Proposed change:** "TLS runs over the tailnet. No machine-identifying name
  appears in a publicly logged certificate."
- **Reason:** publicly trusted certificates for overlay names enter public
  Certificate Transparency logs [S34], which publishes the machine names that
  the public-repository hygiene rule (charter section 3) keeps out of the
  repository. Section 3 governs the repository, not certificates.
- **Consequence if rejected:** the design still recommends a pinned trust root;
  the charter stays silent on certificates, and a later change could adopt
  public certificates without breaking a stated rule.

### AC-2: state the limit of "never loses or doubles work" (9.5)

- **Principle:** 9.5, Idempotent, at-least-once.
- **Current text:** "Every write carries a retry key. Delivery is at least
  once, with deduplication, so a retry or a restart never loses or doubles
  work."
- **Proposed change:** add: "The bus guarantees one committed bus effect per
  intent. Work outside the bus is either idempotent on the worker's side or
  ends in an inspectable `uncertain` outcome for reconciliation."
- **Reason:** a worker can perform an external action and crash before
  acknowledging. The recommended design does not redeliver such work on its
  own: it stalls it until someone reconciles it as `done` or `safe_to_retry`.
  Still, no bus design can make that action happen exactly once (Area 1, [S1],
  [S5]).
- **Consequence if rejected:** the principle reads as an end-to-end
  exactly-once promise that the design cannot verify, and status would claim
  more than was checked, against 9.6.

## Second opinion record

- **Model:** Codex `gpt-6.2-astra`, reasoning effort `max`, sandbox read-only,
  no network; instructed to edit no file and run no spec-kitty or git write
  command.
- **Date:** 2026-11-28.
- **Input:** the first draft of this brief, the charter, and the current
  system's checkout, which it was free to read.
- **Question:** per area, what practice, source or option is missing or
  misrepresented; whether the recommendation is sound for the thin slice, with
  failure modes marked BLOCK (likely in normal use, or loses data or a secret)
  or NOTE; whether the principle is right or silently departed from; what to
  cut.
- **Verdict:** "revise before deriving the contracts", with three ordinary
  events needing a determinate answer: a committed send whose reply is lost, a
  delivery lease that expires behind a cursor, and a join whose credential
  response never arrives. All three are now answered (A1.1, A1.2, A6.1).
- **Result:** 25 points, 16 BLOCK and 9 NOTE. 24 adopted, 1 adopted in part,
  none rejected. Every factual correction about the current system was checked
  against the evidence baseline before it was adopted.

| Id | Kind | Point (condensed) | Disposition |
|---|---|---|---|
| A1.1 | BLOCK | A lease that expires behind the history cursor is never redelivered | Adopted: claim is a keyed write independent of the cursor; only the lease holder acknowledges (Area 1, item 3) |
| A1.2 | BLOCK | A lost send reply is safe only if key, sequence, message, deliveries, obligation and result commit together; re-authorise on replay; survive cache expiry. The draft mis-stated the current project send | Adopted: one transaction, key kept on the message record, re-authorisation (item 2); current position corrected after checking the baseline |
| A1.3 | BLOCK | External effects can still happen twice; 9.5 may promise more than the bus can verify | Adopted as amendment candidate AC-2 and the "limit of the guarantee" paragraph |
| A1.4 | NOTE | An outbox gap exists for notifications even with one store; cut relay and dead-letter service | Adopted: wake rescans pending deliveries; requeue of `stalled` (after reconciliation since round 2); no relay (item 5) |
| A2.1 | BLOCK | Per-stream sequences make a cursor ambiguous across an inbox | Adopted: one store-wide sequence (Area 1, item 1; Area 2, item 1) |
| A2.2 | BLOCK | A bare reply reference lets the wrong participant discharge; a late cancel can erase completion | Adopted: authorised discharge, atomic, terminal states final, cancel serialised (Area 2, item 3) |
| A2.3 | NOTE | `rejected` is A2A only; open is not "working"; keep only exercised states; MCP notification already used | Adopted: states cut to `open` plus three terminals; MCP notification kept as an optional hint; current position updated |
| A2.4 | NOTE | Interrupted waits must not look like idle success; the baseline idle read prints `[]` | Adopted (item 1); current position corrected after checking the baseline |
| A3.1 | BLOCK | A terminal title proves nothing; a retry can start a second worker | Adopted: reserved seat identity in the store, recorded backend handle, ready only after authenticated join; 9.3 added |
| A3.2 | BLOCK | Treating every refusal as do-not-restart leaves the service down after transient faults | Adopted: only permanent start-up refusal suppresses restart; transient is uncertain and restarted; provider outage never stops the store |
| A3.3 | BLOCK | Open store and live terminal do not prove a worker can take work | Adopted: presence from authenticated activity and lease expiry, with observation time; unreachable is `unknown` |
| A3.4 | NOTE | Restart controls differ by platform; exercise one service manager; current controller has a managed install | Adopted: one native unit in the slice; cross-platform caveat added; current position corrected |
| A4.1 | BLOCK | Exit 1 has no envelope status; a lost reply needs a defined mapping | Adopted: exit from status only, internal fault is `uncertain`/3, exit 1 only without an envelope, panic recovery (Go exits 2 on panic) |
| A4.2 | BLOCK | A 303 after a successful POST makes a refused redirect an unknown write outcome; keep 401 and 403 distinct | Adopted: redirect on a write is `uncertain`, on a read `refused`; one code mapping table; RFC 9110 added as [S22] |
| A4.3 | BLOCK | Parser errors, stderr, warnings and suggestions can leak secrets | Adopted: no-echo rule over all outputs and a synthetic secret-marker test |
| A4.4 | NOTE | POSIX leaves global flag placement to the application; test a `-` payload; catalogue only slice codes | Adopted (Area 4, items 5 and 6) |
| A5.1 | BLOCK | The standard decoder misses duplicates, case-folded matches and missing fields; vectors must hit every surface | Adopted: strict decoding with [S28]; vectors before code against CLI, HTTP, event read and reopened records |
| A5.2 | BLOCK | 9.15 requires a migration for every persisted change, not only breaking ones; current-system migration belongs to cutover | Adopted (item 5); fixture corpus deferred to cutover |
| A5.3 | NOTE | Canonical bytes are not "same intent"; define the fields; hash raw bytes directly; reuse existing vectors | Adopted (item 6); current position updated |
| A5.4 | NOTE | Neither Pact nor Protocol Buffers displace the script runner; schemas already exist for many record families | Adopted: reuse existing schemas where they match; current position corrected |
| A6.1 | BLOCK | Replaying a join result needs a recoverable secret | Adopted: client-generated secret saved before join, hash registered, receipt on retry, following the self-registration precedent |
| A6.2 | BLOCK | A wrong first endpoint gets the bearer before any audience check | Adopted: credential bound to the provisioned origin; certificate verified against the pinned root before authorisation is sent |
| A6.3 | BLOCK | Capabilities alone do not say whose message may be read or acknowledged; revocation during overlap | Adopted: per-actor and per-resource checks, recheck before a held poll releases, immediate revocation of derived sessions |
| A6.4 | NOTE | Sender constraints need proof checks per request, not just a new issuer | Adopted (Area 6, item 8) |
| A6.5 | NOTE | AC-1 over-reaches: it drops the word tailnet and mandates one trust mechanism | Adopted in part: AC-1 narrowed to "no machine-identifying name in a publicly logged certificate", keeping the current wording. Kept as a candidate rather than dropped, because section 3 governs the repository, not certificates |

## Round 2 dispositions

The WP approval review (Codex `gpt-6.2-astra`, `max`, read-only, 2026-11-28)
rejected round 1. Under the charter section 5 lean rule the orchestrator ruled
findings 1-5 and 7 blocking and 6 and 8-11 notes. Each fix below was checked
against the evidence baseline by the author before it was written.

| Finding | Kind | Disposition |
|---|---|---|
| 1. Lease expiry replays an external action | BLOCK | Fixed: automatic return to `pending` only for idempotent handling; an external or undeclared delivery goes to `stalled` and needs a recorded reconciliation (Area 1, item 3; limit paragraph). Current position corrected for the three wake paths |
| 2. A reply can discharge the wrong one of two open requests | BLOCK | Fixed: a reply must name its request or obligation; replying to one of two leaves the other open, as a contract vector (Area 2, item 3). Current position notes the existing project correlation check |
| 3. A launch can succeed before its handle is saved, allowing a second worker | BLOCK | Fixed: a launch id is recorded before dispatch and given to the backend; unknown ownership is `uncertain` and blocks a second launch (Area 3, item 5) |
| 4. Recovery step echoes the retry key | BLOCK | Fixed: the next step names a local attempt reference, never the key; the secret-marker test covers the key on the lost-reply path (Area 4, items 3 and 5) |
| 5. A wrong-name certificate under the pinned root is accepted | BLOCK | Fixed: hostname verification against the provisioned origin as well as the pinned root, before the bearer is sent, as a contract vector; RFC 9525 added as [S35] (Area 6, item 5) |
| 6. S24 carries a GitHub owner name | NOTE | Fixed: S24 now cites the Go command's own script-test README |
| 7. Hash-only claim hides the onboarding handover secret; stale counts | BLOCK | Fixed: hash-only scoped to authentication records with the handover exception stated (Area 6); "at least six" server error shapes (Area 4); the upgrade integration suite's compiled-binary tests recorded (Area 5) |
| 8. Conflicting unknown-member rules | NOTE | Fixed: one rule per direction for requests, responses and reopened records (Area 5, item 1; Area 4, item 1) |
| 9. Intent fields for `send` unnamed | NOTE | Fixed: minimum set named, with vector reuse (Area 5, item 6) |
| 10. Citations point at `latest` | NOTE | Fixed for MCP and A2A; the Tasks extension has no revision page, which [S7] now says |
| 11. Rollback rehearsal for every change | NOTE | Fixed: explicit migration for every change; rehearsal at cutover and for migrations that can affect outstanding deliveries (Area 5, item 5) |

The review's other baseline corrections were folded in as well: channel and
program wait caps differ, CLI re-sends duplicate, and the redirect regression
uses a different port on the same host.

### Round 3 (scoped, lead ruling)

The round 2 approval review (Codex `gpt-6.2-astra`, `max`, read-only,
2026-11-28) resolved five of the six round 1 blockers and found one new one.
The lead authorised one targeted round, limited to the items below.

| Item | Disposition |
|---|---|
| Reconciliation requeued a delivery confirmed `done` | Fixed: `done` is terminal; only `safe_to_retry` returns a delivery to `pending` (Area 1, items 3 and 5); AC-2's reason aligned |
| Overlapping starts could launch two workers | Fixed: an outstanding dispatch keeps its launch id, and a second `start` gets `busy` or `uncertain` until the first can no longer create a session; contract vector added (Area 3, item 5) |
| Blanket unknown-member rejection | Fixed: strict decoding applies the unknown-member rule to requests and reopened records only (Area 5, item 2) |
| Cursor advancement wording | Fixed: only a nonempty consuming poll advances the cursor (Area 1, current position) |
| Crash recovery wording | Fixed: `uncertain` recovery is the seat bridge and schema-7 program wake; legacy program wake keeps `attempted`; the Codex adapter directs manual reconciliation (Area 1, current position) |

## Use by later documents

- The contract standard takes Area 4 whole and the schema and decoding rules of
  Area 5.
- The target design takes Areas 1, 2, 3 and 6 for its state machines, read and
  claim paths, lifecycle seam and credential seam, and cites the source ids
  above for each principal decision.
- The state machines document takes the delivery, obligation and seat states
  of Areas 1, 2 and 3.
