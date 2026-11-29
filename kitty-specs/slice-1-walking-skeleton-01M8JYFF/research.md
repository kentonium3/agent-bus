# Research: Slice 1 walking skeleton

Each decision has the choice, the reason and the alternative considered. Inputs:
`docs/design/slice-1-contracts/` (frozen), `docs/design/target-design.md`,
`docs/design/data-model.md`, the mission input and the lead's rulings of 2026-11-29.

## D-01 Strict decoding: hand-written shape tables, held to the schemas by a test

- **Decision.** One strict decoder in `contract` over Go shape literals written by each owner,
  for requests, GET queries, stored records and machine files. A test-only helper compares every
  shape with its JSON Schema on the vectors' bodies and on systematic mutations.
- **Rationale.** Criterion 3 forbids linking a JSON Schema engine. The pipeline's decoding rules
  (reason codes, pointers, schema order for `missing`, document order for `type`) are bespoke and
  need custom code anyway. The conformance test catches drift without linking the engine.
- **Alternatives.** (a) Generate shapes from the 144 schemas with a build-time tool: no drift, but
  a generator plus generated tables would exceed the 200-500 line generated-code allowance and
  still need the bespoke error ordering. (b) A small JSON Schema subset interpreter over the
  embedded schemas: a schema engine in all but name, larger than the shapes, and against the
  intent of criterion 3.

## D-02 RFC 8785, integer-only

- **Decision.** `contract.Canonical` supports null, booleans, strings, integers, arrays and
  objects, with UTF-16 code-unit key order. A non-integer number is an error.
- **Rationale.** No slice-1 schema outside the vector format uses a non-integer number; the
  ES6 number formatting is the bulk of a full implementation.
- **Alternative.** Full RFC 8785 number serialisation: about 150 more lines for no slice-1 input.

## D-03 Request transaction and the commit rule

- **Decision.** One bbolt write transaction per request covers authentication to the operation.
  A refusal rolls back unless it is one of the refusals the contract lets write, which set
  `Refusal.Commit`.
- **Rationale.** Authorization must see the same state the effect writes against (data model,
  Transactions), and request-time expiry must commit with its refusal. Default rollback makes a
  stray partial write on a refusal impossible.
- **Alternative.** Commit every refusal and rely on check-before-write discipline: one missed
  ordering would leak a partial write that no vector may catch.

## D-04 N1: request-time stall alert in the same transaction

- **Decision.** A request-time `session_lease` transition raises its `delivery_stalled` alerts
  in the refused request's transaction, through the same transition function the sweep uses.
- **Rationale.** surfaces.md requires the request to store "the same whole `session_lease`
  transition as the sweep" and says "Stall alerts follow the Stall alerts rules"; one code path,
  no window in which a stalled delivery has no alert, and departures already raise in their own
  transaction. "It writes no other domain changes" is read as excluding changes beyond the
  transition and its consequences.
- **Confirmed by the lead, 2026-11-29**, with one shared transition function. Round 1 #9 adds
  that publication runs at the end of the transaction and resolves the lead at the transition
  time (D-16).
- **Alternative.** Defer the alert to the next sweep (within 1 s): a literal reading of "no other
  domain changes", but it needs a second trigger (a scan or a `delivery_stalled` deadline entry)
  and leaves a window. CI vectors pass either way; the rehearsal `lx-expired-before-sweep` holds the
  sweep and so will observe the choice. CR-2 proposes a clarifying sentence; not needed to build.

## D-05 N4: owner-only lock file

- **Decision.** `bearers.json.lock` is created by `platform.CreateOwnerOnly`: mode 0600 on POSIX,
  a protected DACL granting only the current user on Windows; an existing lock file with another
  mode is `unsafe_location`, role `bearer_store`.
- **Rationale.** It sits in the owner-only configuration directory and follows that directory's
  file rule; the lock carries no secret, but a group-writable lock would let another account
  block or race the store.
- **Alternative.** Leave the mode to the umask: unspecified behaviour across hosts.

## D-06 N6: stderr guidance, frozen envelope

- **Decision.** When a join fails because the conversation's session is still live (the
  `forbidden`/`base` path after the status probe, or `state_conflict` at join step 3), the CLI
  adds one stderr line naming the live session id and the `session leave` command. stdout keeps
  the frozen envelope.
- **Rationale.** The envelope's next step must be the catalogue text and `next_step.command` is
  null unless surfaces.md names one; `join-one-live-session` asserts null. stderr is free human
  text that may carry bus-minted ids. This fixes the misleading guidance with no contract change.
- **Alternative.** A next-step command on the envelope (`agent-bus session leave --conversation
  <C>`): clearer for agents that read only JSON, but a surfaces.md and vector change (CR-1).
- **Amended 2026-11-29.** The lead took CR-1 (and CR-2). The envelope now carries the command at
  join step 3; the stderr line remains only for the session-bearer `forbidden` path and is
  printed only when status confirms the exact stored session is live (post-plan round 1 #21).

## D-07 Interfaces in the consumer, wired in `api`

- **Decision.** Cross-component calls go through interfaces declared in the calling package, with
  view types holding only the fields the caller reads; `api/wire.go` connects owners to consumers
  and asserts satisfaction at compile time. WP01 writes all of them as stubs.
- **Rationale.** Lets component WPs run in parallel against fakes, keeps the import graph on the
  target-design arrows, and prevents cycles (membership needs messaging's stall effect, messaging
  needs roster, roster reads membership).
- **Alternative.** A shared `core` types package: one place to look, but it becomes a dependency
  magnet and has no size gate of its own.

## D-08 Operation descriptors owned by components, generic pipeline in `api`

- **Decision.** Each component exports `Ops() []op.Op`; `api` applies steps 1-6, the grant check,
  the reservation, renewal and the long poll generically.
- **Rationale.** The retry registry, renewal and replay rules are identical across operations;
  writing them once keeps `api` near its estimate and the components free of HTTP.
- **Alternative.** `api` writes one adapter per operation calling plain service methods: 28
  adapters in one WP, and the component semantics split across two packages.

## D-09 Sweep: a 250 ms ticker behind `manager.Scheduler`

- **Decision.** The sweeper collects due entries from the two deadline indices every tick and
  applies each in its own transaction, at its deadline, in the equal-deadline order; the startup
  catch-up and restart floor run in one transaction before listening.
- **Rationale.** "Within 1 s" with no deadline bookkeeping in memory; the lead's ruling asks for
  the timing behind a seam a later `rule_sweep_hold` hook can hold.
- **Alternative.** A timer set to the next deadline and reset on every write: tighter but needs
  every writer to poke the sweeper.

## D-10 `intent_deadline` and `delivery_stalled` in the rule order

- **Decision.** `delivery_stalled` is raised immediately at the stall (D-04), so it never waits
  in an index; `intent_deadline` applies after the four ordered rules at an equal deadline.
- **Rationale.** OI-36 orders four rules; intents interact with none of them at one instant.
- **Alternative.** Index `delivery_stalled` as a deadline entry: needed only for the deferred
  reading of N1.

## D-11 Catalogue embedded as a checked copy

- **Decision.** `internal/contract/catalogue.json` is a copy; a test asserts byte equality with
  the frozen file and that the code constants match it.
- **Rationale.** `go:embed` cannot reach outside the package directory; `docs/design/` is not
  edited.
- **Alternative.** Generate Go constants and text from the file: more machinery for 42 rows.

## D-12 Launcher seams in `internal/launcher`, terminal backend unsupported

- **Decision.** `launcher` holds only the provider adapter (Claude Code) and lifecycle backend
  interfaces; the terminal backend answers `unsupported` to every call in slice 1.
- **Rationale.** Attach launches nothing and the lead ruled no fake terminal; the seam must exist
  (principle 10) but nothing calls a backend.
- **Alternative.** Build the terminal backend now: slice-4 work with no slice-1 caller.

## D-13 Not built in slice 1

The platform process probe (no slice-1 caller; deferral confirmed by the lead 2026-11-29), store migrations, snapshots and restore, counters
and status pages, seats, the handover facet and the `rule_sweep_hold` hook. Each has its seam or
reserved record and lands with its slice.

## D-14 Vector counts

214 vectors (213 at freeze plus CR-5), 4 with `ci: false` (`lx-expired-before-sweep`, `st-request-expiry`,
`rh-power-loss`, `rh-durable-publication`), so 210 in CI. Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved). The mission input's "2 rehearsal
vectors" names only the rehearsal suite.

## D-15 Dependencies (DIRECTIVE_051)

No module is added, upgraded or removed. bbolt v1.4.3 is already required on `main`;
`golang.org/x/sys` moves from indirect to direct at its current version. The module gate checks
the built binary. No adversarial-squad pass is needed for a dependency decision, because none is
made.

## Post-plan review round 1 additions (2026-11-29)

### D-16 Alert publication at the end of the transaction, lead resolved at the transition time

- **Decision.** `manager` records an alert when a delivery stalls and publishes it from a
  `Tx.OnCommitting` hook, choosing the lead with `LiveLeadAt(project, at)` (live and
  `lease_deadline > at`); the sweeper applies all entries of one deadline instant in one
  transaction in the frozen order.
- **Rationale.** Round 1 #9: per-subject publication could consume an alert on a lead whose own
  lease expires at the same instant. This keeps N1's single transaction.
- **Alternative.** Per-subject transactions with a re-check of lead deadlines only: still
  order-dependent within an instant.

### D-17 Shared interface types in the leaf `internal/core`

- **Decision.** Types used in cross-package interface signatures live in `internal/core`
  (standard library and `contract` only); D-07's consumer-declared interfaces stay.
- **Rationale.** Round 1 #2: consumer-declared view types made manager and messaging import each
  other to satisfy each other's interfaces. A leaf makes cycles impossible; it is counted under
  `contract` (about 120 lines).
- **Alternative.** Adapter shims in `wire.go` translating between per-consumer types: no shared
  package, but duplicate structs and conversion code in every direction.

### D-18 A raw TLS client in the CLI

- **Decision.** The CLI writes the serialised request over its own TLS connection and reads the
  reply with `http.ReadResponse`.
- **Rationale.** Round 1 #12: the outcome table depends on whether zero, some or all request bytes
  were written, and `http.Transport` may retransmit requests carrying an `Idempotency-Key` header
  on a reused connection. Owning the write gives exact evidence and no hidden retry or proxy.
- **Alternative.** `http.Transport` with a counting connection, keep-alives off and `GetBody`
  nil: workable, but the evidence is indirect and depends on transport internals.

### D-19 Vector acceptance by reason class

- **Decision.** `vectorgate` selects the 210 CI ids (209 before CR-5; Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved)), runs the runner with `--json --only`, and
  treats `pending` with a reason of the freeze.md "Harness limits" classes (`store`,
  `harness:<action>`) as a harness gap reported apart; any other pending or a failure is a product
  failure.
- **Rationale.** Round 1 #16: the bare runner fails any managed pending, and the harness mission
  is still landing actions. Reason classes come from the runner itself, so the gap set shrinks as
  the harness grows and no list can go stale.
- **Alternative.** A committed expected-pending list: drifts as soon as the harness mission merges.
- **Amended 2026-11-29 (round 2 new blocker 5).** Reason classes alone accept a valid reason on
  the wrong vector (`pending: store` on `hc-method`). The gate compares exact (id, reason) pairs
  with the runner's static `run.Preflight` for each vector, which still shrinks with the harness.

### D-20 `last_notified_at` projected; `idle_since` interim in memory (CR-4)

- **Decision.** `last_notified_at` is read from the accepted `wake_notification` observation's
  `received_at`. `idle_since` is kept in memory, seeded at startup from idle sessions'
  `updated_at`, pending CR-4.
- **Rationale.** Round 1 #10: the frozen session record has neither member; writing one makes the
  record fail strict reopen. Every vector ignores `idle_since`.
- **Alternative.** Derive `idle_since` from delivery records: no durable trace exists for a
  working-to-idle refresh.
- **Accepted by the lead 2026-11-29 (CR-4)** for slice 1; a read just after a restart shows
  `idle_since` reset to the seeded value; recorded in the PR and in freeze.md.

### D-21 Attach timing cache (CR-3)

- **Decision.** The CLI caches the verified role policy's `expiry` per conversation under
  `$XDG_STATE_HOME/agent-bus/policy/`; attach reads it on reconnect, defaulting to production
  values.
- **Rationale.** Round 1 #13: a replacement attach process has no other source; refresh returns
  no policy and a continuity join returns `policy: null`.
- **Alternative.** Contract-side: `expiry` in the `session.refresh` result (a schema change);
  offered to the lead in CR-3.
- **Approved 2026-11-29 (CR-3 option (a)),** with a logged fallback to the state-machines.md timer
  values when the cache is missing or unreadable; follow-up issue #10 for a server-side source.

## Post-plan review round 2 additions (2026-11-29)

### D-22 Per-request operation policy

- **Decision.** `op.Op.Policy(body, principal)` returns the header rule, key source and renewal
  rule after decoding.
- **Rationale.** Round 2: a `session.remove` dry run and a confirmed removal share one route but
  differ in all three; fixed per-route fields let a preview reach the registry.
- **Alternative.** Two descriptors for one route chosen by a pre-decode peek: breaks the
  pipeline order (decoding is step 4).

### D-23 Departure keeps the session credential current

- **Decision.** Only a continuity rejoin sets `revoked_at` on the old session credential; leave,
  removal and revocation by agent end access through the session state, so the departed
  session's current bearer resolves to the session kind and answers `forbidden` or `not_member`.
- **Rationale.** `hc-bearer-kind-left` and `dep-revoke` require exactly those codes, while a
  superseded incarnation must be opaque `unauthenticated` (`lx-rejoin`).
- **Alternative.** A credential state enum: not in the frozen `identity/credentials` schema.

### D-24 WP08 after WP07

- **Decision.** WP08 depends on WP07 and calls its frozen internal `publish` helper.
- **Rationale.** `work.assign` and `work.finish` publish messages and deliveries; a second
  writer would break one-writer-per-record.
- **Alternative.** Move the helper to WP01: it is messaging's core and too large for a freeze WP.
