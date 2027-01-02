# Data model: store, migration and cutover

> **Partly history.** The store engine, the transactions and the retry keys still work as described here. The record table does not: the store is at format 9 and has more record families. [Record ownership](../architecture.md#record-ownership) lists them, and the schemas are in `slice-1-contracts/schemas/store/`. Some of its sections open with "Superseded by fix forward". That note covers only its own section, which describes a move from an older system that was planned and then dropped.

**Status:** design for Kent's approval, part of the target design package.
Nothing here is adopted until Kent approves it.
**Date:** 2026-11-28; round 2 the same day (see [Round 2 dispositions](#round-2-dispositions)).
**Author:** Claude Opus 5.5 (architect role).
**Inputs:** the [target design](target-design.md), whose hand-off section sets
twelve storage requirements; the [state machines](state-machines.md), whose
end-to-end delivery table this document makes durable; the
[contract standard](contract-standard.md); the [research brief](research-brief.md),
areas 1 (delivery) and 5 (schemas); the program charter, section 9 (cited as
"9.3" for principle 3) and section 10; and the surface inventory and record
schemas of the current system at the evidence baseline. The inventory, the
per-record migration table and the machine-specific cutover steps stay in the
private repository and are described here by capability.

## Contents

1. [Summary](#summary)
2. [Scope and the lean rule](#scope-and-the-lean-rule)
3. [Storage engine](#storage-engine)
4. [Store layout](#store-layout)
5. [Transactions and epochs](#transactions-and-epochs)
6. [Retry keys and content hashes](#retry-keys-and-content-hashes)
7. [The delivery table made durable](#the-delivery-table-made-durable)
8. [Store-level vectors](#store-level-vectors)
9. [Durability, backup and inspection](#durability-backup-and-inspection)
10. [One-time migration](#one-time-migration)
11. [Cutover](#cutover)
12. [Rollback](#rollback)
13. [Rehearsals and the evidence split](#rehearsals-and-the-evidence-split)
14. [Reconciliation with the target design (M12)](#reconciliation-with-the-target-design-m12)
15. [Decisions](#decisions)
16. [Hand-off to the slice plan and contracts](#hand-off-to-the-slice-plan-and-contracts)
17. [Round 2 dispositions](#round-2-dispositions)

## Summary

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

- **Engine.** The store is one `go.etcd.io/bbolt` file per bus root, opened by
  the server alone. bbolt gives ACID transactions with one writer at a time,
  in pure Go with no cgo, so it meets the twelve requirements with one
  third-party module. The provisional choice in the target design is
  confirmed.
- **Layout.** One top-level bucket per owning component. Code receives a
  handle to its own bucket only, so one writer per record (9.3) holds by
  construction. A transaction may write records of several owners, but each
  record is written by its owner's code. Values are RFC 8785 canonical JSON,
  so a record's content hash is the SHA-256 of its stored bytes. Every
  committed write transaction advances one store-wide **generation**, and
  every record stores the generation of its last write.
- **Keyed writes.** One retry-key registry for the whole store, keyed by
  caller and key, compares the operation and the full intent for every
  owner. A key can never be reused for a different operation.
- **Delivery table.** Every row of the end-to-end table has a record and
  field that makes it durable, one writer, and a stored intent hash. Store
  vectors pin lost response, filtered read, restart, changed-content key
  reuse, cross-operation key reuse, a stale observation, a begin just before
  lease expiry, a handover retry and a client crash after commit.
- **Durability** reaches past the database file: every file the design
  publishes (the local attempt, snapshots, manifests, the ownership journal)
  is flushed, published by atomic replace, and its directory flushed, before
  anything depends on it. A send leaves the machine only after its attempt
  is durable.
- **Migration.** A one-time import copies the current system's bus records
  into a fresh store in one transaction. It keeps message, acknowledgement,
  obligation, cursor and session identifiers verbatim. All 187 file records (184 at the evidence baseline)
  in the inventory are mapped: 24 are imported, 1 is drained at quiescence,
  6 are regenerated, 31 are converted or regenerated on each machine, 120 are
  retired and 5 are inputs or provider data, not bus data. Two bus record
  sets that the inventory missed are added from the record schemas, and one
  that must never leave the rollback archive (the onboarding credential
  cache) is named. Each rule for phase 6 is stated as a testable rule with a
  named rehearsal case or negative control.
- **Cutover** is one ownership flip per hat, with each machine joining in turn
  on Kent's go. A journal with explicit states keeps the two systems from
  ever owning the hat's state at the same time.
- **Rollback** stays possible after the new system has accepted writes,
  through a bounded reverse export with identifiers the old readers accept.
  Every record changed since the import is either exported or listed, and the
  hat stays fenced until each listed effect is resolved. The end of the
  rollback window is Kent's decision.
- **Size (M12), changed.** The steady-state high end rises from 30,400 to
  **30,500**, which is **96 lines over** the 30,404 budget; the central and
  low estimates still fit. The full-target high end rises from 32,600 to
  **33,500**. The size result is Kent's decision. The single SC-004 table
  (full and steady-state high ends, budget and deltas, with and without the
  hosted-backend switch) is the target design's
  [Result and disposition](target-design.md#result-and-disposition) (WP18).

## Scope and the lean rule

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

- **Sized for the thin slice and its seams** (charter section 5). Slice 1
  runs on its own bus root and hat beside the current system and needs no
  migration. It builds the storage component and the record families its
  commands use. The other families are designed here and built with their
  slices.
- **Phase 6 gets rules, not tooling.** The importer, verification, reverse
  export and cutover journal are cutover-phase work (charter section 2, phase
  6), with their own mission and rehearsals. This document states each rule
  precisely enough to test, and names the rehearsal case or negative control
  that tests it. It does not design those tools in depth.
- **spec-kitty owns mission state** (C-005, section 10). No record family
  stores work package state, lanes, claims, verdicts or consolidation. A work
  request may carry an external work reference, stored as an opaque string and
  never interpreted. The import carries the current system's work
  dispositions, which are bus records about a reply owed, not mission state.
- **Charter principles are fixed inputs.** This document needs no amendment;
  see [Decisions](#decisions).

## Storage engine

### Options

| Option | Fit to the twelve requirements | Cost |
|---|---|---|
| **A. bbolt** (B+tree in one memory-mapped file, one writer, many readers) | All twelve. A file lock refuses a second opener (1). Read-write transactions are serialised and atomic (2). Each bucket has a monotonic sequence (3). Commit writes and flushes before returning (4). An online, consistent copy is taken inside a read transaction (7). Pure Go on Linux, macOS and Windows (9). | One module. Writes are serialised, which is far above slice volume (12). |
| B. Standard library only: an append-only log with periodic snapshots | All twelve once written. | About 1,500 more lines (log framing, recovery scan, compaction, snapshot), all of it new code to get right. |
| C. Embedded SQL through a pure-Go SQLite translation | All twelve. | A large transitive module set, against requirement 11 and 9.12. |
| D. Embedded SQL through cgo | Fails requirement 9 (no cgo) and complicates one static binary per OS and architecture (9.13). | |
| E. A log-structured key-value engine | All twelve. | Several modules and background compaction tuned for volumes far above the slice's. |

### Decision

**A, bbolt.** It is the smallest dependency that meets every requirement, and
the only way to meet them without writing a storage engine. Principle 9.12
asks for a justification for every module. This one replaces about 1,500 lines
of new crash-recovery code with a widely used library whose transaction model
matches the design's one-writer server exactly.

**Rules that come with the engine.**

- **Never hold a transaction across a wait or network I/O.** A held read
  transaction blocks the file from growing. The long poll reads in a short
  read transaction, waits on an in-process notification outside any
  transaction, then reads again.
- **One process opens the file for writing.** The server opens it with a
  short lock timeout. A second opener, including a second server, is refused
  at start with `busy` and a diagnostic. The CLI never opens the store.
  Snapshots go through the running server. The one exception is the
  transitional verification mode of cutover (checkpoint C5), which opens the
  file read-only while no server runs.
- **Default flush settings only.** Options that skip the flush on commit are
  never set.
- **Linked modules stay at two.** The binary links bbolt and
  `golang.org/x/sys`, which the target design already needs. The slice checks
  the built binary's module list (`go version -m`) against this table. bbolt's
  own test-only requirements appear in the module graph but are not linked.

## Store layout

### The file

- One store file, `store.db`, in the bus root. The root directory and the file
  are owner-only (the platform component's permission rule).
- Snapshots go to `snapshots/` in the same root, created owner-only before
  any byte is written. Each snapshot has a manifest (format version,
  generation, last sequence, SHA-256, time taken).
- Nothing else in the bus root is bus state. The cutover journal is a machine
  file of the transitional `cutover` component, not a store record.

### Buckets and ownership

The storage component opens one top-level bucket per owner and gives each
component a handle to its own bucket only. A component that needs another
owner's records calls that owner's interface inside the same transaction.

| Bucket | Owner | Slice 1 |
|---|---|---|
| `storage` | `storage` | yes |
| `identity` | `identity` | yes |
| `governance` | `governance` | yes |
| `membership` | `membership` | yes |
| `messaging` | `messaging` | yes |
| `manager` | `manager` | yes (`manager/alerts`: stall detection is in slice 1; WP18 FR-07) |
| `status` | `status` | yes (wake readiness and heartbeats) |

### Common record fields

Every stored value is a JSON object in RFC 8785 canonical form, decoded
strictly on read (contract standard, decoding). Every record carries:

| Field | Meaning |
|---|---|
| `schema_version` | Integer. A record of the store's own version with an unknown member is `record_corrupt`; another version goes through its migration. |
| `id` | The record's identifier, also its key or part of it. |
| `revision` | Incremented by the owner on every write. A conditional write names the revision it read. |
| `generation` | The store generation of the transaction that last wrote this record. Lets anyone list every record changed since a given generation. |
| `created_at`, `updated_at` | Server time. Never a writer's clock. |
| `last_change` | The command or rule that made the last write, and the actor: for example `{"by": "rule", "name": "session_lease"}`. Every expiry is visible as a rule (9.7). |
| `legacy` | Only on imported records: the source record set, the source identity (for example session, channel and request for a work disposition) and the SHA-256 of the source bytes. Never a raw legacy retry key. |

### Keys

Identifiers are UTF-8 strings. Sequences and generations are 8-byte
big-endian integers, so a key scan returns them in order. Composite keys join
their parts with a zero byte. Every index is written in the same transaction
as its record, by the same owner.

### Record families

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

Schema files for the slice-1 families are authored with the slice contracts,
one per family, at `slice-1-contracts/schemas/store/<bucket>-<family>.schema.json`.
The table gives each family's key and its fields beyond the common ones.
Families marked *import* exist only on an imported store.

| Bucket / family | Key | Fields | Slice 1 |
|---|---|---|---|
| `storage/meta` | constant | `format_version`, `generation` (store-wide, advanced by every committed write transaction), `hat`, `bus_origin`, `import` (absent unless imported: source manifest hash, import time, import identifier, **import generation**) | yes |
| `storage/migrations` | sequence | `from_version`, `to_version`, `snapshot`, `generation_before`, `generation_after`, `started_at`, `finished_at`, `result` | yes |
| `storage/retry_keys` | scope hash, see [Retry keys](#retry-keys-and-content-hashes) | `operation`, `intent_sha256`, `owner`, `state`, `result`, `committed_at`, `replays` | yes |
| `identity/credentials` | credential id | `kind` (`base`, `session`, `operator`), `subject`, `hash` (SHA-256 of the secret), `capabilities`, `audience` (origin and hat), `issued_at`, `expires_at`, `revoked_at`, `imported` | yes |
| `identity/credential_by_hash` | hash | credential id (index) | yes |
| `identity/registration_keys` | key id | `secret_hash`, `status` (`active`, `revoked`), `expires_at`, `max_registrations`, `uses` (consumed slots, reserved before the agent is created), `scope` | yes |
| `identity/lockouts` | peer and route-class subject hash | `failures`, `window_start`, `until` | yes |
| `governance/programs`, `governance/projects` | program or project id | registry fields, `enabled`, `designated_lead` | yes (one project) |
| `governance/roles` | project id, role | `limit`, `capacity`, `needs_approval` | yes |
| `governance/policies` | scope, revision | `digest`, `policy` (instructions, grants, limits, exceptions), `provenance` | yes |
| `governance/policy_current` | scope | current revision (index) | yes |
| `governance/approvals` | approval id | `kind` (workspace mapping, lead intent, lead handover, policy publication), `bound_to` (join intent, named successor or digest), `approved_by`, `approved_at`, `state` | yes |
| `membership/agents` | agent id | `machine`, `provider`, `model`, `capabilities_declared`, `base_credential` | yes |
| `membership/join_intents` | intent id | `state`, `principal` (agent and base credential id), `conversation_ref`, `hat`, `origin`, `scope` (chosen project and role), `presented_digest`, `approval`, `choices`, `deadline` | yes |
| `membership/sessions` | session id | `agent`, `conversation_ref`, `project`, `role`, `state`, `restriction` (none, or `handed_over`: read-only, never a lead), `presence`, `lease_deadline`, `retire_deadline`, `incarnation` | yes |
| `membership/session_by_conversation` | agent, conversation ref | session id (index; one session per conversation and scope) | yes |
| `membership/acknowledgements` | session id, scope (`project` or a program id) | `digest`, `state` (`current`, `stale`), `acknowledged_at` | yes |
| `membership/seats` | seat id | `state`, `hold`, `hold_epoch`, `reservation` (launch id, launcher principal, mode, conversation ref, `reserved_at`, dispatch state), `bound_session`, `binding` (backend thread or conversation, kept until the backend confirms release), `routing` (model, alternates, fallback rule), `join_deadline` | yes (routing later) |
| `membership/deadlines` | deadline, kind, subject | empty (index for rule sweeps) | yes |
| `messaging/messages` | sequence | `id`, `conversation`, `kind`, `sender` (agent and session), `recipients`, `subject`, `body`, `reply_to`, `work_ref`, `intent_sha256` | yes |
| `messaging/message_ids` | message id | sequence (index; unique store-wide) | yes |
| `messaging/deliveries` | delivery id | `message` (id and sequence), `recipient`, `consumption`, `handover`, `effect_key` (stable provider idempotency key), `claim` (holder session, `claim_epoch`), `handover_lease` (holder, `handover_epoch`, deadline), `disposition`, `evidence` | yes |
| `messaging/inbox` | recipient session, sequence, delivery id | empty (index of non-terminal deliveries; removed when consumption becomes terminal) | yes |
| `messaging/cursors` | session id | `sequence` | yes |
| `messaging/legacy_cursors` | channel, source cursor owner | `last_seen_id`, `position` (the source rule's result), `session` | import |
| `messaging/obligations` | request message id, assignee session | `state`, `requester`, `delivery`, `cancel_requested`, `outcome`, `reply`, `recovered_answer` (an imported, unpublished answer kept as evidence) | yes |
| `messaging/deadlines` | deadline, kind, subject | empty (handover leases) | yes |
| `messaging/capacity` | proposal id | proposal fields | later |
| `manager/alerts` | rule, subject, episode | `raised_at`, `message` | later |
| `status/observations` | source, subject | `observation_id`, `observed_at`, `interval`, `value`, `content_sha256` | yes |
| `status/counters` | name | `value` | no (slice 5) |

**Obligation key.** A work request has one assignee in the new system, so the
key is (request, assignee) for one row. The second part exists because an
imported request may name several exact recipients; each gets its own
obligation. This refines the state machines' one-obligation-per-request
wording without changing any transition.

**Identifiers.** The new system mints identifiers as a one-letter family
prefix, a hyphen and 26 lowercase base-32 characters, for example
`m-example-placeholder`. None begins with a digit or with a prefix the
current system uses, so none can collide with an imported identifier. The
reverse export writes old-format identifiers through a durable mapping
([Rollback](#what-the-reverse-export-writes)).

## Transactions and epochs

### Transactions

Each write command is one read-write transaction. The storage component's
write wrapper advances `storage/meta.generation` once in every committed
write transaction, stamps every record it writes with that generation, and
handles the retry-key reservation for keyed writes. Authority checks read
`identity`, `membership` and `governance` through their interfaces in the same
transaction, so nothing is checked against a state that has already changed.
The server answers only after the commit returns (requirement 4).

| Transaction | Records written, all in one commit | Owners |
|---|---|---|
| **Send** (`message send`, `message reply`, `work assign`) | Next `messaging` sequence; the message and its id index; one delivery (with its `effect_key`) and inbox entry per resolved recipient session; for `work assign`, the obligation after `roster` revalidates the assignee; the retry-key reservation | `messaging`; `storage` (reservation) |
| **Acknowledge** (`message ack`) | Each named delivery to `acknowledged` and out of the inbox; the cursor raised to the given sequence, never lowered; the reservation | `messaging` |
| **Begin** (`work begin`) | The delivery to `leased` with a new `claim_epoch`; **the session's presence to `working`, its `lease_deadline` renewed and its `membership/deadlines` entry replaced**; the reservation | `messaging`; `membership` |
| **Finish** (`work finish`) | The reply message with its sequence, id index and delivery to the requester; the obligation closed with its outcome; the request's delivery to `acknowledged`; session presence and lease renewed with its deadline entry replaced; the reservation | `messaging`; `membership` |
| **Session refresh** | `presence`, `lease_deadline` and its deadline entry replaced; the reservation | `membership` |
| **Defer, cancel, reconcile** | The delivery and, for cancel, the obligation, with the disposition or evidence; the reservation | `messaging` |
| **Handover claim and confirm** | The handover facet, with a new `handover_epoch` on claim and its deadline index; the reservation | `messaging` |
| **Observation report** | The observation, only if it is newer than the stored one for its source and subject (below); the reservation keyed by its observation id | `status` |
| **Join** | The session, its conversation index, the acknowledgement, the session credential hash; the join intent closed; the reservation | `membership`; `identity` |
| **Seat start** | The reservation of the launch (launch id, mode) and the join deadline, committed **before** dispatch; the retry-key reservation in state `in_progress`. The dispatch result is a later transaction that completes it | `membership` |
| **Rule sweep** | One transaction per subject whose deadline has passed: a session to `gone` and every claim it holds to `stalled` (D6); a handover to `handover_uncertain` (H3); a seat to `uncertain`; an intent to `expired`; a session to `retired`. Each records the rule's name | `membership`; `messaging` |

**Every renewal replaces its deadline entry.** Any write that renews a
session lease (refresh, begin, finish, a read under the session's bearer, any
other authenticated activity the session machine lists) deletes the old `membership/deadlines` entry and writes
the new one in the same transaction. A sweep therefore never sees a deadline
the session has already renewed. This applies the session machine's existing
rule ("lease renewed" on activity); it changes no state-machine rule.

Reads (`message read`, every status read) change no message, delivery, inbox
entry or cursor. A successful read by a live session renews that session's
lease as above (V-b). A read that arrives after a deadline has passed renews
nothing: it is judged under the authorization-time expiry rule
([slice-1 surfaces, expiry](slice-1-contracts/surfaces.md#expiry-rules-and-timing)),
which may store the due expiry transition. A filter
is applied to the inbox scan; it never changes a record.

**Rule sweeps run on start and on a timer.** On start, the server applies
every rule whose stored deadline has passed while it was down, before it
reports ready. Deadlines are absolute server times (requirement 5), so a
restart neither extends nor shortens them.

### Epochs and the provider effect key

An epoch is a counter, stored on its record, that tells a current actor from a
late one. Each is incremented only by the record's owner, in the transaction
that starts the new period.

| Counter | Record | Advanced when | Guards against |
|---|---|---|---|
| `generation` | `storage/meta`, and stamped on each record written | Every committed write transaction | A rollback or restore that would undo any committed write, not only messages: revocations, acknowledgements, policy publications, rejoins ([gates](#durability-backup-and-inspection)). |
| `claim_epoch` | Delivery | `work begin` leases it (D3, D7) | A replay of an old begin re-leasing a delivery that stalled or was requeued since. A replay returns the historical result and the current state; it never repeats the transition. |
| `handover_epoch` | Delivery | A handover claim (H1) | A late confirmation. A confirmation names the epoch of its claim; one naming an older epoch than the delivery's current one gets `lease_not_held` and changes nothing. |
| `hold_epoch` | Seat | Every `seat pause` and every release | A late `seat report` overriding a newer pause or release (refused, `state_conflict`; the observation is kept). |
| `incarnation` | Session | Each rejoin from `gone` | Activity signed with an earlier incarnation's secret, which `identity` no longer accepts. |
| `revision` | Every record | Every write | Lost updates in conditional writes, such as `governance publish` with an expected revision. |

**The provider effect key is stable; the epoch is not part of it.** Each
delivery has one `effect_key`, fixed when the delivery is created: the
SHA-256 of `["handover", delivery id]`. Every handover claim of that delivery,
first or retried, passes the same effect key to the provider as its
idempotency key. The handover epoch only fences confirmations inside the bus.
So when a provider accepted the epoch-2 handover and its confirmation was
lost, the epoch-3 retry that the retry evidence rule allows (idempotency
enforced at the destination) carries the same key, and the provider discards
it. The state machines' "handover id as the provider's idempotency key" is
read as this effect key; WP17 made that wording explicit in both documents.

The send attempt's own state (recorded, sent, settled, unknown,
`pending_reconciliation`, discarded) lives in the CLI's local attempt record
on the sender's machine (state machines, message and send attempt). The store
holds only the server side: the reservation and the effect it committed.

## Retry keys and content hashes

**One registry for every keyed write.** `storage/retry_keys` holds one
reservation per caller scope and key, for every operation of every owner.
`storage` writes the reservation inside the owner's transaction through its
write wrapper; the owner supplies only the operation, the intent and, after
applying the effect, the result. This replaces the target design's rule that
each owner keeps its own retry-key records, because separate registries cannot
detect a key reused across owners (a send key replayed as a `session
refresh`, say). WP17 applied the change to the target design.

| Field | Meaning |
|---|---|
| key | SHA-256 over the RFC 8785 form of `[scope, retry key]`. The scope is the caller's membership: the session for a session bearer, the registered agent and its conversation for a base bearer (D-07), or for `agent-bus start` the launcher's principal and the seat. The raw key is never stored or printed. |
| `operation` | The catalogue operation name. |
| `intent_sha256` | SHA-256 over the RFC 8785 form of `[operation, intent]`, where the intent is the operation's full intent fields with defaults applied and recipient lists sorted (research brief, area 5, item 6). |
| `owner` | The component whose effect the key committed. |
| `state` | `committed`, or `in_progress` for a multi-step write whose first step is committed (a seat start awaiting dispatch). |
| `result` | The status, code and the identifiers of every record the effect created or changed, and the sequence, if any. Enough to rebuild the original envelope. |
| `committed_at` | Server time of the first commit. |
| `replays` | Count of replays answered, for inspection. |

**On every keyed write**, inside the transaction, before any effect:

1. No reservation: apply the effect and write the reservation with the
   result.
2. A reservation with a different `operation`: refuse with
   `retry_key_reused`, write nothing.
3. Same operation, different `intent_sha256`: refuse with `retry_key_reused`,
   write nothing.
4. Same operation and intent, `state: committed`: re-authorize the caller,
   then return the original result with `replayed: true` and the current
   state. Write only the replay count.
5. Same operation and intent, `state: in_progress`: `busy` with a retry hint.

A send is one transaction, so a second request with the same key waits for the
first commit and is then a replay.

**Observations.** `observation.report` is keyed by its observation id, which
the reporter mints. The reservation holds the observation's content hash. An
observation is applied only if its `observed_at` is later than the stored
observation's for the same source and subject. An older one is accepted as a
replay or recorded as superseded and never overwrites the newer value. A
delayed retry of an old report therefore cannot replace a fresher one.

**Retention.** A reservation lives as long as the record it created. The
slice deletes nothing (requirement 12), so no replay can outlive its key.

**Content hashes.** A record's content hash is the SHA-256 of its stored
canonical bytes. The reconciliation and the snapshot manifest use these
hashes. The intent hash is separate, because it covers what the caller asked
for, not what the store holds.

## The delivery table made durable

For each row of the state machines' end-to-end table (B1): the store record
and field that makes the step durable, the single writer, and the stored hash
that detects a reused key with changed content.

| Row | Durable record and field | Writer | Key and stored hash |
|---|---|---|---|
| E1 | The sender's local attempt record (key, intent fingerprint, full intent, attempt reference), **durably published before the request is sent** ([durability](#durability-backup-and-inspection)) | `cli` (machine file) | The local record holds the key; the server sees it only at E3 |
| E2 | Nothing written on refusal | none | A refused first send leaves no reservation, so the key may be used again with a different intent |
| E3 | `messaging/messages` (new sequence), `message_ids`, one `deliveries` record per recipient with `consumption: pending`, `handover: not_handed` and its `effect_key`, `inbox` entries, `obligations` with `state: open` for a work request | `messaging` | `storage/retry_keys`: operation, `intent_sha256`, result naming the message id and sequence |
| E4 | No store write. The local attempt becomes `settled` | `cli` | |
| E5 | `status/observations` (notification observation) with its `observation_id` and content hash, applied only if newer. No delivery field changes | `status` | Reservation keyed by the observation id |
| E6 | `deliveries.handover` to `handing` with `handover_lease` and a new `handover_epoch` (H1), then `handed` (H2). The provider receives the delivery's stable `effect_key` | `messaging` | Reservations for the claim and the confirmation |
| E7 | Nothing written | none | Reads carry no key |
| E8 | `deliveries.consumption` to `acknowledged`; `inbox` entry removed; `cursors.sequence` raised if given | `messaging` | Reservation; intent over the sorted delivery ids and the cursor value |
| E9 | `deliveries.consumption` to `leased`, `claim` with holder and new `claim_epoch`; session `presence`, `lease_deadline` and its deadline entry, same transaction | `messaging`; `membership` | Reservation; intent is the delivery id |
| E10 | As E3 for each progress, question or blocker message | `messaging` | As E3 |
| E11 | Reply message (E3 records), `obligations.state` closed with `outcome` and `reply`, request delivery `acknowledged`, session lease renewed, one transaction | `messaging`; `membership` | Reservation; intent covers the request id, outcome and reply body |
| E12 | `membership/sessions.state` to `gone` by rule; each held `deliveries.consumption` to `stalled` (D6), same transaction per session | `membership`; `messaging` | Rule transitions carry no key; `last_change` names the rule |
| E13 | `deliveries.handover` to `handover_uncertain` by rule (H3) | `messaging` | Rule; `last_change` names the handover lease rule |
| E14 | `deliveries.handover` (H4, H5) or `consumption` back to `pending` (D9), with `evidence`. A retry after H5 claims again with the same `effect_key` | `messaging` | Reservation; intent covers the delivery id, outcome and evidence |

## Store-level vectors

Each vector gives the records before, the operation and the records after.
Records are abbreviated to the fields that matter. Identifiers are
placeholders. The slice contracts turn these into persisted-record vectors
(WP14), and the cutover rehearsals reuse the first six on imported data.

### V-a1 Lost response to a send

- **Before.** No reservation for the key. Recipient session `s-w` is live.
  Store generation 100.
- **Operation.** The sender sends kind `note` to `s-w` with key K. The commit
  succeeds; the reply is lost before reaching the CLI. The CLI re-runs with
  `--attempt`, resending the same intent.
- **After the first commit.** Generation 101. Message `m-1` at sequence 41;
  delivery `d-1` (`m-1`, `s-w`, `pending`, `not_handed`); inbox entry (`s-w`,
  41, `d-1`); reservation (scope hash of K, operation `message.send`,
  `intent_sha256` H1, result `ok` naming `m-1` and 41).
- **After the replay.** Generation 102, which records only the replay count.
  No sequence 42, no second delivery. The replay returns `ok` with
  `replayed: true`, message `m-1`, sequence 41.

### V-a2 Lost response, then a replay that is not `ok`

- **Before.** As after V-a1's first commit. Then the sender's session is
  removed, so `membership/sessions.state` for the sender is `retired`.
- **Operation.** The replay with key K and intent H1.
- **After.** No record changes, not even `replays`. The replay is refused
  with `not_member` and the same attempt reference. The CLI keeps the attempt
  `pending_reconciliation` (rule (b)). After access is restored and a further
  replay returns `ok`, `replays` is 1 and the result names `m-1`.

### V-b Filtered read leaves earlier messages deliverable

- **Before.** Message `m-10` (kind `progress`, sequence 10) and `m-11` (kind
  `question`, sequence 11), both to `s-w`. Deliveries `d-10` and `d-11`, both
  `pending`. Inbox entries for both. `messaging/cursors` for `s-w` is 9.
- **Operation.** `s-w` reads with the kind filter `question`, then
  acknowledges `d-11` with cursor 11.
- **After the read.** No message, delivery, inbox entry or cursor changed. The
  read renewed `s-w`'s lease (WP18 FR-01): one write transaction that sets the
  session's `lease_deadline` and replaces its `membership/deadlines` entry, so
  the generation advanced by one.
- **After the acknowledgement.** `d-11` is `acknowledged` and out of the
  inbox; the cursor is 11; `d-10` is still `pending` and still in the inbox,
  although its sequence is behind the cursor. An unfiltered read returns
  `d-10`.

### V-c1 Server restart mid-delivery

- **Before.** At server time T: delivery `d-20` is `leased` by session `s-w`
  with `claim_epoch` 3; session `s-w` has `lease_deadline` T+90s; delivery
  `d-21` is `handing` with `handover_epoch` 2 and deadline T+5m. A send with
  key K2 is in flight and has not committed.
- **Operation.** The server stops at T+1s and restarts at T+10m. No
  heartbeat arrived meanwhile.
- **After.** Nothing from the uncommitted send exists: no message, no
  reservation for K2. Before reporting ready, the rule sweep sets `s-w` to
  `gone` (rule `session_lease`) and `d-20` to `stalled` in the same
  transaction (D6, rule `holder_gone`), and sets `d-21` to
  `handover_uncertain` (H3, rule `handover_lease`). Every other committed
  record is unchanged. The sender's replay of K2 commits once, as a first
  commit. This is the table's uncertain state for case C1 and C2.

### V-c2 Restart between seat reservation and dispatch

- **Before.** Seat `seat-1` is `vacant`, `hold_epoch` 4.
- **Operation.** `agent-bus start` commits the launch reservation (launch id
  `l-1`, `starting`, join deadline T+120s) with its retry-key reservation
  `in_progress`, then the server stops before the dispatch result is recorded.
  It restarts at T+5m.
- **After.** The rule sweep sets `seat-1` to `uncertain`, keeping `l-1`. A
  replay of the same start returns `busy` (`own_reservation: true`): the
  reserving key's reservation is still `in_progress`. A new `start` with a
  fresh key returns `could_not_check` and mints no launch id. The reservation
  settles only when the seat leaves `starting` and `uncertain`: a successful
  start only after the join and fresh readiness are verified. Only the
  backend's two confirmations release the seat (seat machine, rule 1).

### V-d Retry key reused with changed content

- **Before.** As after V-a1's first commit: reservation for K with operation
  `message.send` and `intent_sha256` H1, naming `m-1`.
- **Operation.** A send with key K and a different body, so its intent hash
  is H2.
- **After.** No record changes. The send is refused with `retry_key_reused`,
  HTTP 422, exit 2. `m-1` and its reservation are not overwritten.

### V-e Retry key reused for another operation

- **Before.** As after V-a1's first commit.
- **Operation.** The same caller sends `session refresh` with key K.
- **After.** No record changes: the session's `lease_deadline` and deadline
  entry are as before. The refresh is refused with `retry_key_reused`, because
  the reservation's operation is `message.send`.

### V-f Delayed observation retry

- **Before.** `status/observations` for (wake channel of `s-w`, readiness)
  holds observation `o-2`, `observed_at` T+30s, value `ready`.
- **Operation.** A delayed first delivery of observation `o-1`, `observed_at`
  T, value `not_ready`, then a replay of `o-2`.
- **After.** The stored value is still `o-2`, `ready`. `o-1` is recorded as
  superseded and returns `ok` with no change to readiness; the `o-2` replay
  returns `replayed: true`.

### V-g Begin just before lease expiry

- **Before.** Session `s-w`, `idle`, `lease_deadline` T+2s, deadline entry
  (T+2s, `session_lease`, `s-w`). Delivery `d-30` `pending`, obligation open.
  The lease length is 90 seconds.
- **Operation.** `work begin` on `d-30` at T+1s; the sweep runs at T+3s.
- **After the begin.** `d-30` is `leased`, `claim_epoch` 1; `s-w` is
  `working` with `lease_deadline` T+91s; the old deadline entry is gone and
  (T+91s, `session_lease`, `s-w`) exists. All in one transaction.
- **After the sweep.** Nothing changes. `d-30` stays `leased`.

### V-i Handover retried under the same effect key

- **Before.** Delivery `d-40`, `effect_key` E40, `handing` with
  `handover_epoch` 2. The provider accepted the handover carrying E40; the
  confirmation was lost.
- **Operation.** The lease ends (H3, `handover_uncertain`). The recipient
  reconciles with `safe_to_retry`, citing idempotency enforced at the
  provider (H5). The wake channel claims again (epoch 3) and hands over with
  E40. Then the lost epoch-2 confirmation arrives late.
- **After.** The second handover carries E40, the same key, so the provider
  discards it and reports the original accepted. `d-40` is `handed` after the
  epoch-3 confirmation. The late epoch-2 confirmation gets `lease_not_held`
  and changes nothing.

### V-j Client crash after the server commit

- **Before.** The sender's CLI has written attempt A (key K, full intent) and
  completed the durable publication (file flushed, renamed, directory
  flushed).
- **Operation.** The request is sent; the server commits `m-1` (as V-a1);
  the client machine loses power before the reply arrives. After reboot the
  sender runs `--attempt A`.
- **After.** The attempt file is present with K. The replay returns `m-1`,
  `replayed: true`. The negative control: if the CLI is changed to send before
  the directory flush, the rehearsal's forced power loss can leave no attempt
  file, and that build must fail the vector.

### V-h Hold epoch

- **Before.** Seat `seat-2` is `ready`, `hold` false, `hold_epoch` 6.
- **Operation.** `seat pause` (epoch 7, `paused`), then release (epoch 8,
  `ready`), then a `seat report` of `stopped` carrying epoch 7.
- **After.** `seat-2` is `ready` with epoch 8. The report is kept as an
  observation in `status/observations` and refused with `state_conflict`.

## Durability, backup and inspection

- **Durable before `ok` (requirement 4).** bbolt writes and flushes the file
  on commit. On macOS an ordinary flush may stop at the drive cache. The
  slice confirms what the engine issues on each platform. If it is not a full
  flush on macOS, `storage` issues the platform's full flush before
  answering. An unverified commit returns `internal_error`, which the CLI
  treats as an uncertain first send (rule 2 of the state machines' round 3).
- **Durable publication of every other file.** The `platform` component has
  one operation for publishing a file, used for every file this design relies
  on after a crash. It writes a temporary file in the destination directory
  with owner-only permissions set at creation, flushes it, renames it over
  the destination, then flushes the directory. On Windows it flushes the file
  handle and renames with write-through, which is the platform equivalent of
  the directory flush. It applies to:
  - **the local attempt record.** The CLI sends a keyed request only after
    the attempt is durably published (V-j);
  - **snapshots and their manifests.** A manifest is published only after its
    snapshot is durable, and names the snapshot's hash;
  - **the cutover journal.** An ownership step is written only after every
    file it depends on (the snapshot, the manifest, the verification report)
    is durable.
- **Strict reopen (requirement 6).** On start, `storage` checks the format
  version and decodes every record strictly before the server reports ready.
  At slice volume this takes well under a second. A corrupt record keeps the
  server not ready with `record_corrupt` and names the bucket and key.
- **Snapshots (requirement 7).** `controller snapshot` asks the running server
  for an online copy taken inside one read transaction, published durably to
  `snapshots/`, with its manifest. A snapshot is also taken automatically
  before every store migration and at each cutover checkpoint that changes
  state.
- **Restore.** `controller restore` runs only with the server stopped. It
  checks the snapshot's hash, format version, hat and bus origin against the
  destination, decodes it strictly, then replaces the store file by durable
  publication, keeping the replaced file beside it.
- **Store migrations (requirement 7).** Every persisted change ships with a
  migration (9.15). The server refuses to serve a store of an older format
  with `migration_required` until `controller migrate` runs. That command
  snapshots, applies each step in its own transaction, writes the migration
  journal with the generation before and after, and raises the format
  version. A store of a newer format than the binary is refused the same way,
  with the next step `install rollback`.
- **Rolling back a binary across a store migration.** `install rollback`
  restores the pre-migration snapshot only while the store's generation still
  equals the migration's `generation_after`, so no write of any kind has been
  committed since. After that, recovery is a forward fix. Listed for Kent
  with [the rollback decisions](#decisions-for-kent).
- **Inspection (requirement 10, 9.7).** Every family has a read through the
  API (target design, command catalogue). Nothing else reads the store file
  except the transitional verification mode (C5). To inspect a snapshot,
  restore it to a scratch bus root and start a server there.

## One-time migration

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

The migration runs once per hat at cutover. The transitional `cutover`
component reads a verified snapshot of the current system's bus root and
writes a fresh store in a new bus root. It never writes to the source. Records
written by the current system are read only by this importer and its tests;
this is not an ongoing compatibility promise (9.15).

Each rule below is followed by the rehearsal case or negative control that
tests it, written as **[F-n]** for the fixture rehearsal's cases and
**[T-n]** for the two-machine rehearsal's
([Rehearsals](#rehearsals-and-the-evidence-split)).

### Mapping every file record

The surface inventory records 187 file surfaces at the re-baseline source (184
at the evidence baseline). Each is assigned to exactly one group below. The
per-record table, with every inventory identifier and its evidence, is in the
private cutover notes. Its row count equals the inventory's file-record count
(187), and the group counts below sum to 187.

**Re-baseline (WP17).** The three added file surfaces all come from the
per-suite hosted-backend switch. Its feature record (one per suite: enabled,
the backend's home and program path, revision, who changed it) is machine-local
configuration: L1, converted into `install`'s local configuration, the
backend setting of `controller configure`. The switch also reads two existing
record sets under new surface ids: the seat roster (P2, to refuse disable
while live seats exist) and the controller configuration (L1). Disable keeps
rosters, the delivery ledger and threads, so it adds no migration rule of its
own. An invalid feature record is imported as nothing: C0 refuses until the
operator repairs or rewrites it, because an unreadable record is never read as
off.

| Group | Current record set | Target | Records |
|---|---|---|---|
| M1 | Channel message files and project discussion message files | `messaging/messages`, with deliveries derived by the rules below. Import | 2 |
| M2 | Channel read cursors | `messaging/legacy_cursors`, and the session cursor derived from them. Import | 1 |
| M3 | Program discussion files (messages, per-target receipts, program acknowledgements) | `messaging/messages` and `deliveries`; `membership/acknowledgements` for program scopes. Import | 2 |
| M4 | The seat delivery ledger (handover attempts to hosted seats) | `messaging/deliveries`, handover facet. Import | 2 |
| S1 | Session records, including their project acknowledgement and lifecycle | `membership/sessions` and `membership/acknowledgements` for the project scope. Import | 1 |
| S2 | The agent registry | `membership/agents` and `identity/credentials` (base credential hashes only; the retired manager principal excluded). Import | 3 |
| S3 | Self-registration key records | `identity/registration_keys`, with status, expiry, quota and consumed uses. Import | 2 |
| P1 | Program catalogue, project directory, default sources, project communication policy (including per-base overrides), project proposals | `governance` programs, projects, roles, approvals and published policies with scoped exceptions. Import | 8 |
| P2 | The seat roster and the seat activity table (operator-chosen models, alternates and fallback rules) | `membership/seats` with state, hold, binding and routing. Import | 3 |
| J1 | In-flight join preparations | Drained at quiescence; not imported | 1 |
| O1 | Component heartbeats, wake and manager health, host facts | `status/observations`, regenerated by the new components' first reports | 6 |
| L1 | Machine-local participant, account and controller configuration, and the per-suite hosted-backend feature record | Converted on each machine into the CLI's local credential store and `install`'s local configuration; the old file is left untouched until the rollback window closes | 22 |
| L2 | Python install, update and installer artefacts, release packages and the observer's static files | Retired: replaced by `install`'s pointer, release directory and journal. Removed by `cutover remove`, shared ones only after their last consumer | 59 |
| L3 | Provider settings and wake channel configuration files | Regenerated as `install`'s provider assets; old entries removed by `cutover remove` | 9 |
| R1 | Wake receiver state, the Codex queue prototype and the two wake experiments | Retired, after their attempt journals are reconciled (below). Vestige list, wake rows | 30 |
| R2 | Local session-id and context discovery files, and the self-restart record | Retired: restart and rejoin need nothing looked up locally | 6 |
| R3 | Python-only protocol files, the upgrade service's state, the lead handover record, the manager's and the dashboard's own credentials, and one placeholder path that is not a file | Retired: vestige list, whole-module and non-package-runtime rows. The lead handover must be resolved before C2 (below) | 25 |
| X1 | Governance source files (role pack, charter, exceptions) | Not bus data: the governance source seam's input, re-published with `governance plan` and `publish` | 4 |
| N1 | Provider-owned conversation files read for discovery | Not bus data: observed by the provider adapter | 1 |
| **Total** | | 24 imported, 1 drained, 6 regenerated, 31 converted or regenerated per machine, 120 retired, 5 not bus data | **187** |

**Record sets the inventory missed.** The inventory's extractor recorded file
names built by formatting, and missed those built by concatenation or nested
directories. The record schemas and a source read cover them:

| Record set | Schema | Target |
|---|---|---|
| Work dispositions (one per session, channel and request) | `schemas/projects/work.schema.json` | `messaging/obligations` and the request delivery's consumption |
| The bus root's hat marker (a versioned JSON object) | none | `storage/meta.hat`; the import refuses a root whose marker differs from the target hat |
| The onboarding credential cache (recoverable session bearers, in plaintext) | none | **Never imported.** Kept only in the owner-only rollback archive, deleted with it when the window closes |

**Cross-check against the schemas.** Every one of the 44 record schemas of the
current system at the evidence baseline, and the hosted-backend feature
record's schema added at the re-baseline source (L1), maps to a group: apply (3) to R3; install (7) to L2; manager
heartbeat to O1; seat activity to P2; messages to M1 and M3; the operator
snapshot is a read projection, retired with the Python dashboard (R3);
participant (7) to L1; project connections to J1; default sources, directory,
policy, programs catalogue and proposals to P1; program discussion to M3;
work to the work-disposition set above; seat deliveries to M4; seat roster to
P2; agent to S2; session and membership to S1; wake (10) to R1.

### Rules per record set

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

**Messages (M1, M3).**

- Each message keeps its identifier verbatim and its source bytes' SHA-256 in
  `legacy`.
- Sequences follow each source's own order. Channels: the writer-timestamp
  delivery key with its tie-breaks. Project discussions: creation time, then
  identifier, as the current reader sorts. **Program discussions: the stored
  array order**, which is the order the current reader paginates, never a
  re-sort. Order is promised only within a conversation. [F-7]
- Channels become read-only legacy conversations; their routes are not
  rebuilt (keep-pending item, legacy channel cursor and routes).
- **Raw legacy retry keys are stripped.** A project or program message's
  retry key, and the copy inside its stored intent, are replaced by the
  SHA-256 of the key. The new CLI never resends a key minted by the current
  system, so nothing needs the raw value. [F-11]

**Deliveries.** The rule: a delivery is imported as `pending` wherever the
current system's records cannot establish that the recipient consumed the
message. A message is history with no delivery only when the source proves
consumption.

- **Per-recipient drain markers.** At C1 every session runs a final read of
  its conversations and then sends one `drained` status message from the
  current client. Its commit time is that recipient's **drain position**. The
  operator records the list of sessions that posted one. [F-6, T-6]
- **Channel messages.** For each source cursor separately, the importer
  applies the current system's own cursor rule, including its missing-anchor
  rule: an anchor found positions by its key; a missing anchor with an
  embedded time stamp positions by that instant; any other missing anchor
  means "deliver everything". Messages after the position and addressed to
  the cursor's owner are `pending` for that owner's imported session. Behind
  the position: history. [F-7]
- **Project and program discussion messages.** The current system keeps no
  consumption record for these, and a program receipt of `notified` proves
  only that a wake hint was issued. So: a message to a recipient that posted a
  drain marker is history if committed before the marker, `pending` if
  after. For a recipient with no marker, every message to it is `pending`:
  nothing proves it read them, and a session writing later proves nothing
  either. The cost is a noisy first read for a session that skipped its
  marker, never a lost message. A receipt of `notified` never makes a
  message history. [F-6]
- **Work requests** follow the obligation rule below, whatever any cursor,
  receipt or marker says.
- **Seat ledger entries (M4)** set the handover facet. `sent`: `handed`.
  `held`: `not_handed`. `failed` with the ledger's own "no thread" reason (the
  send was never attempted): `not_handed`. **Every other `failed`**:
  `handover_uncertain`, because the old bridge records any adapter error as
  `failed`, a lost response included. `attempting`, `uncertain` and
  `routed_review`: `handover_uncertain`. Each imported delivery's
  `effect_key` is computed by the new rule; the old ledger's delivery id is
  kept in `legacy`. [F-1]
- **Wake attempt journals (R1)** are reconciled before they are retired. An
  attempt still open in a Claude wake journal is a hint and needs nothing: its
  delivery is already `pending` by the rules above. An open attempt in the
  Codex queue prototype may have started a turn: its delivery is imported
  `handover_uncertain` with the attempt recorded as evidence. [F-1]

**Obligations (work dispositions with their requests and replies).** The
importer reconciles three sources together for every request addressed to
exact recipients: the request message, any reply the current system counts
as completing it (its own completion rule, with the reply's exact identifier
and content), and the work disposition keyed by (session, channel, request).
Each (request, exact recipient) pair becomes one obligation; a broadcast
request has none, as the current reader lists none.

| Reply present | Disposition | Obligation | Request delivery |
|---|---|---|---|
| yes | any, or none | `completed`, linked to the reply's identifier; any stored answer that differs from the reply is kept in `recovered_answer` and listed | `acknowledged` |
| no | none, and the current reader lists the request as outstanding for that recipient | `open` | `pending`: queued work that was never begun |
| no | `claimed` | `open` | `stalled` (the holder is imported `gone`, D6) |
| no | `publishing` or `uncertain` | `open`; the stored answer (subject and body) kept as `recovered_answer`, so the worker can finish with it (D8) | `stalled` |
| no | `reported` | none: **the import stops** for the operator, because the disposition names an answer the snapshot lacks | |

The disposition's source identity is kept in `legacy`. **Check:** for every
imported session, the set of `open` obligations with a `pending` or `stalled`
request delivery equals what the frozen current system's own work read
returns for that session on the snapshot, plus its unreported dispositions.
[F-5, with negative controls: a request with no disposition file; a reply
committed while its disposition still says `claimed`; an `uncertain`
disposition holding the only copy of an answer; a request to two exact
recipients.]

**Sessions (S1).** Each session keeps its identifier and its conversation
reference, and is imported as `gone`. Its `lease_deadline` is the import time
and its `retire_deadline` is the import time plus the retirement window (7
days). A revoked session is imported as `retired`. A session in the old
`handed_over` lifecycle is imported with `restriction: handed_over`: it can
rejoin read-only and can never be a lead. No session credential hash is
imported, so no old session secret works. A rejoin with authenticated
continuity (the same base credential and the same conversation reference)
returns the same session to `idle` with a new secret. [F-8] This import rule is
the only rejoin without the session's own bearer: a native `gone` session
rejoins only when authenticated by its own session bearer (state machines,
join flow), so the bearer rule is scoped to native sessions.

**Lead handovers (R3).** An approved, uncompleted lead handover reserves the
lead seat for a named successor. Quiescence requires every handover to be
completed or withdrawn by the operator before C2; the C2 check refuses to
fence while one is approved. The completed handover's effect survives in the
outgoing session's restriction. [F-8, negative control: an approved handover
present at C2 stops the cutover.]

**Acknowledgements (S1, M3).** Each keeps its key (session and scope) and
the old digest in `legacy`, and is imported as `stale`, because the target's
policy digest covers the whole scoped policy and differs from the old one.
Every session acknowledges again on rejoin. That is the safe reading of 9.6:
no acknowledgement is claimed for a policy the agent never saw.

**Cursors (M2).** Each source cursor is kept separately in
`messaging/legacy_cursors` under its own (channel, owner) key, with its
position computed by the source rule, so two cursors of one session never
collapse. Deliveries are derived from each source cursor first (above). The
new session cursor is then set to the lowest sequence that every one of that
session's source cursors has passed, or to zero when any of them means
"deliver everything". A cursor owned by a base name with no session stays in
`legacy_cursors` only. [F-7]

**Agents and credentials (S2, S3).**

- Agent identifiers are kept. The base credential hash is imported when the
  old hash is SHA-256 of the secret, which is the target's own rule, and is
  bound to the new origin and hat, so a machine keeps its existing credential.
- **The retired manager principal is excluded.** The current controller
  creates a hat-wide `manager` agent for its manager process; the new manager
  runs in-process and needs no credential, so that agent and its hash are not
  imported. The dashboard's own credential is not imported either. [F-10]
- Old implicit capabilities become explicit scoped grants, each listed in the
  reconciliation report for the operator to confirm (keep-pending item,
  unscoped token bridge and implicit capabilities). The unscoped deployment
  bridge is not imported.
- **Registration keys** keep their secret hash, status (`active` or
  `revoked`), expiry, maximum registrations and **consumed uses**: the
  current system reserves a use before it creates the agent, so the stored
  count, not the list of agents, is the truth. [F-10]
- **Check:** every old credential the current system would refuse is refused
  by the new server (`unauthenticated` for the manager's and any revoked
  credential; the key refusals for revoked, expired and exhausted keys). [F-10]

**Governance (P1).**

- Programs, projects, roles and approvals keep their identifiers.
- Policies are recompiled: the operator runs `governance plan` and `publish`
  from the spec-kitty export (X1). **Per-base overrides** in the old
  communication policy, such as a grant switched off for one base, are not in
  the export; they are imported as named exceptions scoped to that base, so
  the published policy keeps them.
- **Check before any agent launches (C7 gate):** for every imported session,
  the effective grants the new system computes equal the grants the frozen
  current system computes on the snapshot. [F-9, negative control: a base
  with a local denial stays denied.]

**Seats (P2).**

- A roster seat that the current system shows as never started, stopped or
  unavailable, with no bound or pending binding, is imported `vacant`.
- A seat that is starting, running, idle or stopping, or that has a bound or
  pending binding, is imported `uncertain` with its binding kept. It reaches
  `vacant` only on the backend's two confirmations (seat machine).
- A paused seat, or any seat of a paused project, is imported with its hold
  set, whatever its state.
- The activity table's model choices, alternates and fallback rules are
  imported into each seat's `routing`; the C7 gate compares them with the
  snapshot before a seat is launched. [F-9]

**Join intents (J1).** Not imported. Quiescence requires none in progress,
or cancels them; a conversation joins again through the new flow, whose
intent record now carries the principal, conversation, hat, origin, chosen
scope and presented digest, so an approval bound to it can be enforced after
a restart.

### Identifier preservation

| Identifier | Preserved as | Check |
|---|---|---|
| Message | `messaging/messages.id` and its index, verbatim | Every source id resolves to exactly one imported message |
| Acknowledgement | `membership/acknowledgements` key (session, scope), with the old digest | One per source acknowledgement |
| Obligation | `messaging/obligations` key (request id, assignee); the disposition's (session, channel, request) in `legacy` | One per (request, exact recipient) pair the rule above yields |
| Cursor | `messaging/legacy_cursors` key (channel, owner), with the old last-seen id | One per source cursor |
| Session | `membership/sessions.id`, verbatim, with its conversation reference | One per source session record |
| Agent | `membership/agents.id`, verbatim | One per registry record, less the excluded manager principal |

### Reconciliation

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

The importer is not trusted to check itself. `cutover verify` derives the
**expected logical records** independently: in the rehearsals, by running the
frozen current system's own read functions on the snapshot (its message
reads, cursor rule, work read, program read and effective grants), and in the
live cutover by the same derivation code that the rehearsals have validated.
It then compares the expected records with what the new store actually holds,
field by field: identifiers, bodies, subjects, kinds, senders, recipients,
references, sequence order within each conversation, delivery states,
obligations and grants. Any failure stops the cutover at C5.

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| Id | Invariant |
|---|---|
| I1 | **Counts.** For every record set: source records = imported records + records excluded with a listed reason. The only allowed exclusions are uncommitted temporary files, join intents (J1), the manager and dashboard principals, base-name cursors (kept only as legacy cursors) and the onboarding credential cache. An invalid source record stops the import; nothing is skipped silently. |
| I2 | **Content.** Each imported record's logical content equals the expected record derived from the source, compared field by field, not through the hash the importer stored. The `legacy` hash must also equal the SHA-256 of the source bytes. |
| I3 | **Unique identifiers.** No two imported messages share an identifier. A minted-form identifier appears in an import only when the export mapping of a previous rollback names it. |
| I4 | **Order.** Within each conversation, sequences follow the source order defined above. |
| I5 | **Deliveries.** Every expected (message, recipient) delivery exists with the expected consumption and handover state, and no other exists; deliveries are matched by message and recipient, not by delivery id. Each open obligation has exactly one non-terminal request delivery. |
| I6 | **No secrets.** No session credential hash, no onboarding credential, no raw legacy retry key and no plaintext secret is in the new store. The report shows counts, never values. |
| I7 | **No mission state.** No imported field interprets a work reference. |
| I8 | **Complete export** (after a rollback). Every record whose `generation` is later than the import generation is either written by the reverse export or listed as not exported with its reason. The restored root, read with the frozen current system's own readers, yields the expected records for every exported one. |

**Negative controls** (each must make verification fail): a truncated body
in one imported message, with the importer's stored hash left correct [F-12a];
two pending deliveries of one recipient swapped [F-12b]; one message written
after cutover left out of the export [F-12c].

## Cutover

Cutover is cutover-phase work: one hat at a time, each machine on Kent's go
(charter section 2, phase 6, and section 4). This section gives the rules; the
private cutover notes give the machine order and commands.

### Ownership and the journal

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

The cutover journal on the server machine is a durably published file owned
by `cutover`. Its state says who may write the hat's state. Only `cutover`
changes it, and each change is written only after the files it depends on
are durable.

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| Journal state | Who may write | The new server may start | The current system may start |
|---|---|---|---|
| `current` | The current system | no | yes |
| `fenced` | Nobody (the current system is stopped and its root read-only) | no | no |
| `verified` | Nobody; an import has passed C5 | yes, once; starting moves the journal to `new` | no |
| `new` | The new system | yes: every normal restart, including after a crash | no |
| `rolling_back` | Nobody (the new server is stopped; the reverse export is in progress) | **no**: the rollback fence | no |
| `restored` | Nobody; the restored root is activated and checked | no | yes, once; starting moves the journal to `current` |

```mermaid
stateDiagram-v2
    [*] --> current : before cutover
    current --> fenced : C2
    fenced --> verified : C5 passes
    fenced --> current : rollback before C6
    verified --> new : the new server starts (C6)
    verified --> fenced : verification withdrawn
    new --> rolling_back : rollback begins
    rolling_back --> restored : restored root activated and checked
    restored --> current : the current system starts
    new --> [*] : rollback window closed by Kent
```

The start checks belong to the transitional `cutover` component and are
deleted with it. [T-14, negative controls: the new server refuses to start in
`fenced` and `rolling_back`; it restarts normally in `new` after a forced
kill.]

### Quiescence

1. **Announce the freeze** (C1). Leads stop assigning. Workers finish their
   work or defer it. The operator pauses the hat's seats, and completes or
   withdraws any approved lead handover.
2. **Drain.** Each session reads its conversations and posts its `drained`
   marker. Join preparations finish or are cancelled.
3. **Stop and fence the current system** (C2). Stop its server, manager,
   wake receivers, observer and upgrade service for the hat, on every
   machine. Then remove write permission from the bus root. That is the fence:
   a writer that was missed fails instead of writing. The C2 check refuses to
   proceed while a lead handover is approved or a join preparation is open.
4. **Verify quiescence.** No process of the current system has the root open,
   no file in the root changed after the fence, and any temporary file left by
   an interrupted write is listed. The current system writes by atomic
   replace, so a temporary file was never committed.
5. **In-flight work is carried, not lost.** Every interval is covered: a
   message accepted after a recipient's drain marker is `pending` by the
   delivery rule, and work follows the obligation rule. A discussion reply
   that failed against the stopped server is reported to its sender as a
   failure by the old client; the sender reads the conversation in the new
   system, where every committed message keeps its identifier, and sends
   again if its message is missing. Each machine's conversion step (C7) lists
   any send the old client left unconfirmed. [T-6: a reply accepted between a
   worker's final read and C2 is pending for it after cutover.]

### Shared-hat cutover (M8)

A hat has one bus server and clients on several machines. The design keeps
the charter's "one machine at a time":

- **The single writer.** The hat's server machine runs the only writer, before
  and after the flip. Client machines own no bus state, only their local
  files.
- **The flip is per hat; machines join in turn.** The server flip (C6) moves
  the hat's state to the new system. Each client machine then flips its own
  pointer (C7) on Kent's go. Until it does, its agents are offline: the old
  server is stopped and the old client cannot reach the new one. Nothing is
  written while a machine waits, so nothing is lost.
- **Fencing old clients.** The new server listens on a new origin for the
  hat. It serves only its versioned routes, with strict decoding, so an old
  client that reaches it gets `not_found` or `request_invalid` and writes
  nothing. Imported credentials are bound to the new origin. [T-8]
- **Fencing old wake channels.** Old wake receivers on every machine are
  stopped at C2 and their launch entries are disabled at C7. Until then, any
  that were missed poll the stopped server and fail. New wake channels start
  only in conversations launched after the machine's flip, and are configured
  per conversation (D-10).
- **No mixed-version traffic.** Each agent talks to exactly one system: the
  current one before C2, or the new one after its machine's C7. There are no
  compatibility routes and no dual readers (9.15).
- **Shared machine assets.** The current system's two hats can share one
  machine-wide runtime and pointer. Cleaning up one hat never removes an
  asset another hat's controller or clients still use (below).

### Checkpoints

Each checkpoint records its result in the journal. A failure at any
checkpoint takes its rollback action and stops for Kent.

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| Checkpoint | Action and check | Rollback action |
|---|---|---|
| C0 Pre-flight | The new binary is installed but inactive on every machine of the hat; both rehearsals have passed; Kent gives the go | None needed; nothing changed |
| C1 Freeze | Announce, pause seats, resolve lead handovers, stop assignment, drain with markers | Release the seats and announce resume |
| C2 Fence | Stop the current system's processes for the hat; remove write permission from the root; verify quiescence; journal `fenced` | Restore write permission and restart the stopped processes; journal `current` |
| C3 Snapshot | Copy the fenced root into an owner-only directory, created owner-only before any byte is written, with a manifest of every file's SHA-256, both durably published; verify the copy against the manifest | As C2. The snapshot is kept as evidence and as the rollback archive |
| C4 Import | `controller migrate` with the snapshot as source writes a new owner-only bus root in one transaction: all or nothing. The import generation is recorded | Delete the new root; as C2 |
| C5 Verify | `cutover verify` opens the new store **read-only, with no server running**, derives the expected records independently and checks I1-I7; the report is durably published; journal `verified` | Keep the report; delete the new root; as C2 |
| C6 Start | Start the new server on the new root and origin; journal `new`; health ready; `governance publish` from the export | Stop the new server. If the generation still equals the import generation, journal `fenced` and as C2. Otherwise, as the reverse export procedure: policy publication is already a write |
| C7 Machines | Each machine in turn, after the grants and routing gates pass: switch the pointer, convert local files (L1, L3), launch its agents, rejoin, acknowledge, read | Per machine: `install rollback` to the old pointer; its old local files were never changed. If the hat must go back, use the full rollback |
| C8 First agent write | A lead's message, a worker's acknowledgement, then a work assign, begin and finish | The reverse export procedure |
| C9 Window | Daily: `cutover verify` lists every record changed since the import generation and whether it is exportable | The reverse export procedure, until Kent closes the window |

## Rollback

### The rule for writes after cutover

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

**The path is chosen by the generation, not by any message count.** If the
store's generation still equals the import generation, nothing was committed
after the import and rollback is the plain C2 rollback. Any later generation
means some write was committed (a policy publication, a rejoin, an
acknowledgement, a revocation or a message), and rollback goes through the
reverse export, within a rollback window that Kent closes. [F-13, negative
control: an interval whose only write is a credential revocation must take
the reverse export path, and the revocation must be listed and applied.]

**Why not a point of no return at the first write.** With a point of no return
at the first write, any rollback after it would lose every message and work
outcome written since. That is data loss, and it would leave the charter's
"cutover has a tested rollback" (9.15) true only until the first agent writes.
The reverse export is bounded to the records whose loss would lose work or
weaken security, and is deleted with `cutover`.

### What the reverse export writes

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

**Identifiers the old readers accept, through a durable mapping.** The current
system checks identifier shapes: a project discussion message's identifier is
derived from its project, sender session and retry key; a project work answer
must carry such an identifier; a channel work answer must carry the exact
deterministic answer identifier for its session, channel and request. The
reverse export therefore writes each record under the identifier the old
system's own rule would give it, using the new record's identifier as the
retry key where one is needed. Every pair of identifiers (new, old) goes into
an export map, durably published in the owner-only rollback archive. A later
re-import reads the map and restores the new identifiers, which is the only
case I3 admits a minted-form identifier. **Check:** after the export, the
frozen current system's own `work status` and `work finish` accept every
exported disposition, and a re-import of the restored root reproduces the new
identifiers. [F-15, T-15]

| New-system record changed since the import | Written back as | Notes |
|---|---|---|
| Message in an imported project or program conversation | A discussion message under its old-rule identifier | Mapped |
| `work assign` request | A project request message under its old-rule identifier | Mapped |
| `work begin` | A work disposition `claimed` | |
| `work finish` with a reply | The reply under the answer identifier the old rule requires, and a disposition `reported` naming it | Mapped |
| Recipient that is a session created after cutover | Rewritten to the imported session of the same agent and conversation reference, which the old reader matches exactly | With no such session, the message is listed and the hat stays fenced until the operator resolves it [T-16] |
| Handover facet `handed` or `handover_uncertain` on a seat delivery | A seat ledger entry `sent` or `uncertain` under the old ledger's deterministic delivery id, so the old bridge never sends it again | [T-16] |
| Cancelled obligation, or any other effect the old system cannot represent | **Not written.** Listed as `requires_operator_action`; the hat stays fenced until each is resolved so that the frozen old system refuses to begin the cancelled request | [T-16: old-client `work begin` on a cancelled request is refused before unfence] |
| Registration key uses and status | The key record's `uses` and `status`, both directions consistent | |
| Credential revocation or session removal | **Not written automatically.** Listed; the rollback waits until the operator has applied each one with the current system's own command | A missed revocation would re-enable a credential, so it blocks the unfence |
| Delivery consumption, cursors | Not written | The old system re-derives what is unread; messages may reappear, none is lost (at least once) |
| New sessions and acknowledgements, seat holds, stall alerts, observations | Not written; listed | Agents rejoin the old system as before |

### Procedure

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

1. **Fence the new system.** Stop the new server; journal `rolling_back`;
   client machines' new CLIs fail to reach it.
2. **Snapshot the new store** into the rollback archive and keep it read-only
   for the whole window.
3. **Restore and export into staging.** `cutover restore` checks that the C3
   snapshot's hat marker and origin match the controller being restored,
   then builds a new root in an owner-only staging directory beside the
   controller's real bus path: the C3 snapshot, checked against its manifest,
   plus the reverse export. The onboarding credential cache is restored only
   from the archive and only into this root.
4. **Reconcile** with I8, using the old system's own readers on the staging
   root.
5. **Activate at the real path.** Rename the fenced original away (kept as
   evidence), rename the staging root to the controller's real bus path, and
   flush the parent directory. Then read one message written after cutover
   through the old client at that path. Journal `restored` only after that
   read succeeds. [F-14]
6. **Resolve listed items** (revocations, cancellations, unbound recipients)
   with the old system's commands while it is still fenced.
7. **Unfence.** Restore write permission; start the old system's processes;
   journal `current`; each machine runs `install rollback` to its old pointer.

A later cutover starts again from C0, importing the restored root and reading
the export map. Because exported records kept a mapped identifier, the round
trip loses no message (I3, I8).

### Ending the rollback window

The window ends only by Kent's decision; this design proposes the
conditions. Proposed: no earlier than 7 days after the hat's last machine has
moved, with every daily `cutover verify` clean and no open rollback trigger.
After Kent closes it, `cutover remove` deletes the old system's artefacts for
that hat (L1-L3 and the retired groups, per the keep-pending conditions) and
the rollback archive, including the onboarding credential cache.

**Shared assets keep their last consumer.** An artefact used by both hats or
by the whole machine (the shared runtime, its pointer, the machine-wide
install) is removed only when the last hat that uses it on that machine has
closed its window. **Check:** after the first hat's cleanup, the other hat's
controller restarts and a fresh old-client command runs on every machine.
[T-17]

The `cutover` component is deleted once the last hat's window has closed
(9.16). From then on, recovery is a forward fix from the new system's own
snapshots.

### Phase-6 cutover requirements register

WP17 (A2, Claude Opus 5.5, 2026-11-28), on the lead's WP13 ruling. This register is **mandatory input to the
cutover mission**. It carries every residual of the WP13 round-2 review (Codex `gpt-6.2-astra`, effort max,
2026-11-28, at commit `d6e9507c`) verbatim and numbered. The cutover mission closes each item before its
rehearsals are accepted. Items tagged **MUST-PASS rehearsal acceptance** are acceptance criteria of the
fixture and two-machine rehearsals, not notes: a rehearsal that does not demonstrate them fails.

Line references in each item are to this document as reviewed at `d6e9507c`; later edits move them.
Current-system evidence and machine-specific steps for an item are in the local cutover notes
(section 8), under the same CR number.

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| CR | Tag | WP13 round-2 source | Requirement |
|---|---|---|---|
| CR-1 | **MUST-PASS rehearsal acceptance** | new blocker 2 | **Security ordering: `restored` only after revocations and cancellations are durable; C2 abort ordering.** **The journal permits Python startup before security repairs finish.** `restored` authorizes a start, yet the procedure publishes it before applying listed revocations and cancellations. An interrupted recovery can therefore admit the old bearer or cancelled request. The C2 abort has the converse ordering problem: it directs Python to restart while `fenced` still forbids it. Publish start permission after the correct root and required restrictions are durable, then start Python. Cites: `data-model.md:884`, `data-model.md:973`, `data-model.md:1050`. |
| CR-2 | **MUST-PASS rehearsal acceptance** | finding 5 | **Open-queue double count of a completed claim.** F-5 correctly closes a request whose reply committed while its disposition stayed `claimed`. The verification formula then adds all unreported dispositions to the expected open queue, including that same claim. Add only dispositions **without a completing reply**. Cites: `data-model.md:729`, `data-model.md:735`. |
| CR-3 | **MUST-PASS rehearsal acceptance** | finding 6 | **Read-then-`drained` gap.** The `notified` rule is fixed. The recipient still reads first and posts `drained` second. A reply committed between those operations is unread, yet its timestamp puts it in history. Use the position actually observed by the read, or keep that interval pending. Put the reply specifically in this gap in T-6. Cites: `data-model.md:683`, `data-model.md:696`, `data-model.md:1129`. |
| CR-4 | **MUST-PASS rehearsal acceptance** | finding 16 | **`handing` deliveries at rollback.** Recipient rewriting, cancellation fencing and confirmed handovers have rules. Rollback can also stop Go while a delivery is `handing`, after provider acceptance and before confirmation or lease expiry. The export table omits that state. Record it as `uncertain` in the old ledger or keep it fenced. Run T-16’s bridge poll in that interval. Cites: `data-model.md:390`, `data-model.md:1026`, `data-model.md:1133`. |
| CR-5 | **MUST-PASS rehearsal acceptance** | finding 15 | **Export refuses an occupied answer id.** The durable mapping and F-15 cover Python identifier shapes, `work status`, `work finish` and reimport. The remaining gap is an occupied export destination. If a mapped answer ID already names different C3 content, overwriting it leaves one ID for I3 to count. Require the exporter to refuse that conflict before writing, as Python’s own finish does. Cites: `data-model.md:856`, `data-model.md:1009`. Current-system evidence: local notes. |
| CR-6 | **MUST-PASS rehearsal acceptance** | finding 14 | **Rollback activation with no message written.** C5 can verify offline, and Go can restart in `new`. Activation at the real Python path always requires reading a post-cutover message. F-13 contains only a revocation, so its rollback cannot finish. When no message was written, verify the changed state at the active path, such as the old credential’s denial. Cites: `data-model.md:976`, `data-model.md:1047`, `data-model.md:1105`. |
| CR-7 | requirement | finding 1 | **R1 wake journals: a saved Claude reply; a Codex `queued` entry is handed.** The native path is sound. E3 commits the delivery with one stable provider key. In V-i, the provider accepts E40 at epoch 2, E13 records uncertainty after confirmation is lost, and E14 permits an evidenced retry. Epoch 3 sends E40 again. The provider deduplicates it, and the late epoch-2 confirmation gets `lease_not_held`. The importer also correctly treats a Python adapter failure as uncertain unless the send demonstrably never started. The remaining loss is in R1. A Claude wake journal can hold the only copy of an outbound reply, saved **before** `program-send`. A Codex journal can already say `queued`, proving provider acceptance. F-1 covers an open Codex attempt but misses both cases. Preserve or reconcile the saved reply, and import `queued` as handed while tracking consumption separately. Cites: `data-model.md:511`, `data-model.md:705`. Current-system evidence: local notes. |
| CR-8 | requirement | finding 8 | **The outgoing lead's original 24-hour read expiry.** C2 protects the successor reservation, and the join intent retains its approval inputs. The outgoing lead’s read access still expands. Python revokes it on the first read 24 hours after handover. WP13 gives the imported session a fresh seven-day retirement deadline and permits read-only rejoin. Preserve the original expiry and add an already-expired outgoing lead to F-8. Cites: `data-model.md:219`, `data-model.md:744`. Current-system evidence: local notes. |
| CR-9 | requirement | finding 9 | **Pausing and stopping holds; C1 rollback releases only holds the freeze introduced.** Routing, per-base denials and backend bindings are covered. Python also holds delivery while a project is `pausing` or its seat is `stopping`. WP13 sets the hold for `paused` only. A successful probe can therefore return the stopping seat to `ready`. F-9 should assert the hold as well as the binding. C1 rollback must also release only holds the freeze introduced. Cites: `data-model.md:814`, `data-model.md:972`. Current-system evidence: local notes. |
| CR-10 | requirement | finding 10 | **Exported scope, expiry and quota restrictions.** F-10 covers the excluded manager, revoked keys and spent slots on import. The reverse-export rule writes only `uses` and `status`. A scope, expiry or quota tightened during the window can revert to its C3 value. Preserve those restrictions on return, or explicitly freeze them for the window, and check denial with the old credential after rollback. Cites: `data-model.md:210`, `data-model.md:1028`, `data-model.md:1102`. |
| CR-11 | requirement | finding 11 | **Bind the source origin to the C3 archive manifest.** Owner-only creation, archive handling and retry-key stripping are specified. C3 copies `<suite>/bus`, whose `.hat` contains no origin. Restore reads `controller.json` from the destination suite. That cannot distinguish two archives with the same hat and different origins. Bind the source origin to the C3 manifest and have F-11 reject the wrong archive before restoring bearers. Cites: none in this document. Current-system evidence: local notes. |
| CR-12 | requirement | finding 12 | **Inbox-pointer verification and I8 exclusions.** I2 catches a truncated body. For F-12b, exchange the inbox delivery pointers for two pending messages to one recipient. I5 still sees both expected `(message, recipient, state)` tuples, but acknowledging one ID can consume the other message. Verify the reference from each inbox entry to its exact delivery and message. I8 must also reject an exportable message labeled as an exclusion. Cites: `data-model.md:228`, `data-model.md:858`, `data-model.md:861`. |
| CR-13 | requirement | new blocker 3 | **C5 compares grant inputs; C7 compares effective grants.** **C5 can reject a valid migration before its policy exists.** C5 compares Python’s effective grants with the new store. C6 first publishes the target policy that supplies those grants. Compare imported grant inputs and exceptions at C5, then compare effective grants at the existing C7 gate before any launch. Cites: `data-model.md:842`. Current-system evidence: local notes. |
| CR-14 | requirement | note | **V-i: the stale epoch-2 confirmation arrives while epoch 3 is `handing`.** In V-i, deliver the stale epoch-2 confirmation while epoch 3 is still `handing`. That distinguishes an epoch check from a terminal-state check. Cites: `data-model.md:518`. |
| CR-15 | resolved (A1) | new blocker 1 | **V-c2 restarted launch returning `busy` indefinitely.** **A restarted launch can return `busy` indefinitely.** V-c2 now instructs a same-key replay to return `busy` after the seat has already become `uncertain`. WP12 requires `could_not_check` once the dispatch outcome is unknown. Return `busy` only while dispatch is demonstrably outstanding, and settle a successful start only after join and fresh readiness are verified. **Resolved before this register:** WP17 A1 commit `31a1539b` (the reserving key replays `busy` only while its reservation is in progress; a fresh key gets `could_not_check` once the dispatch outcome is unknown; a start settles only after join plus fresh readiness). Cites: `data-model.md:468`, `state-machines.md:190`. |
| CR-16 | decision (Kent, via WP19) | verification note | **Steady-state size high end (M12).** **M12 is honestly reported.** The full-target high is 33,500 lines. Removing 3,000 transitional lines leaves 30,500, **96 over** the 30,404 budget. The document identifies the permanent increases of 60 storage lines and 40 platform lines, takes no credit for speculative savings, and leaves the estimate for Kent’s decision. Cites: `data-model.md:1161`. |
| CR-17 | **MUST-PASS rehearsal acceptance** | WP17 ARCH-11 (round 1, Codex `gpt-6.2-astra`/max) | **A snapshot restore must never undo a credential revocation.** Restore applies the store-generation guard before it replaces an active hat's store: a snapshot whose generation is older than the live store's is refused for activation. Older snapshots may be opened read-only in an isolated root for inspection; activating one over newer state requires an explicit reconciliation step that re-applies every later revocation. Refusal test: snapshot, revoke one credential (the only intervening write), stop, restore: refused, and the revoked bearer still fails. |
| CR-18 | **MUST-PASS rehearsal acceptance** | WP17 ARCH-13, XV-22 | **An imported session keeps conversation-level proof of identity.** A machine's base credential plus a visible conversation reference is never enough to reclaim an imported session (its addressed mail, claims or lead authority). The first rejoin of an imported session redeems a single-use handoff bound to that session, hat and origin, issued from the verified old session's credential or by an explicit operator rebind to a named successor. Rehearsal F-8 adds: a sibling conversation on the same base is denied; a second redemption of the handoff is denied; the genuine recovery succeeds. |
| CR-19 | **MUST-PASS rehearsal acceptance** | WP17 ARCH-14 | **An imported uncertain handover keeps its original deduplication key.** Import preserves the verified original provider and idempotency key of a handover the Python provider may already have accepted. Where the original key cannot be established, the handover stays `handover_uncertain` and is never retried under a fresh Go effect key until the destination's own record shows the original outcome. Rehearsal F-1 is extended through the attempted retry: the destination applies the effect once. |
| CR-20 | **MUST-PASS rehearsal acceptance** | WP17 XV-23 | **The cutover route preserves end-to-end TLS to the Go server.** The new server is reached by a direct private-network listener or a TCP passthrough that does not terminate TLS, so the client verifies the Go server's own certificate under its pinned private trust root. An HTTPS-terminating proxy mapping in front of the new port is not a valid route. Gate C7 on a remote authenticated round trip from a client machine with the provisioned pin, before any agent launch. Machine-specific steps are in the local cutover notes. |

## Rehearsals and the evidence split

Both rehearsals are cutover-phase work. The spike defines them and names their
cases; it runs neither. Both use a hat value the frozen release supports,
inside isolated roots, units, credentials and ports, and write the hat marker
as the versioned JSON object the frozen release validates.

### Fixture rehearsal (one machine, isolated)

A generated bus root in the current system's format, built from the 44 record
schemas, then snapshot, import, verify, start, scripted writes (one of each
transaction), rollback, reconcile, re-import, reconcile. Its named cases:

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| Case | Fixture content | Pass |
|---|---|---|
| F-1 | Seat ledger `failed` with a lost-response error and with the no-thread reason; an open Codex queue attempt | The first and the queue attempt import `handover_uncertain`; the no-thread one `not_handed` |
| F-5 | A request with no disposition; a reply committed while its disposition says `claimed`; an `uncertain` disposition holding the only answer; a request to two exact recipients; a `reported` disposition whose answer is missing | Pending; completed; open with `recovered_answer`; two obligations; the import stops |
| F-6 | A program message with a `notified` receipt and no later drain marker; a project message after a recipient's drain marker | Both `pending` |
| F-7 | Two cursors of one session in two channels; a cursor whose anchor was pruned, with and without a time stamp; a program discussion whose stored order puts a reply after a later-timed message | Both cursors kept; positions per the source rule; program order preserved |
| F-8 | A `handed_over` session; an approved handover | Restricted session; the C2 check refuses |
| F-9 | A paused seat; a stopping hosted seat with a bound thread; an activity table with alternates; a per-base denial | Hold kept; `uncertain` with binding; routing equal; denial kept |
| F-10 | The manager principal; a revoked key; an exhausted key with uses reserved but no agent created | Old manager credential `unauthenticated`; key refusals as in the old system |
| F-11 | Project messages with retry keys; an onboarding credential | Hashed keys only; the credential absent from the store and present only in the archive |
| F-12a, b, c | The three negative controls | Verification fails each time |
| F-13 | An interval after import with only a revocation | Reverse export path taken; revocation listed and applied |
| F-14 | A forced kill of the new server in `new`; a start attempt in `rolling_back` | Normal restart; start refused |
| F-15 | Exported work finishes for channel and project requests | Frozen old `work status` and `work finish` accept them; re-import restores new identifiers |
| V-a1 to V-d | As the store vectors, on imported records | As stated |

### Two-machine rehearsal (M8)

- **Setup.** Two machines of different operating systems: machine A runs the
  rehearsal's server and a lead; machine B runs a worker. Isolated roots,
  units, credentials and ports, never the live ones. The current system is
  the frozen release, installed in its own prefix.
- **Traffic before cutover.** The lead assigns two requests to the worker;
  the worker begins one and leaves its reply in flight when the freeze starts;
  discussion messages both ways; a wake receiver running on each machine.
- **Steps.** C0 to C6 on A; C7 on B, then on A; the first agent write (C8):
  the worker finishes the in-flight request with its recovered result (D8),
  the lead sends a message, the worker acknowledges it, the lead assigns and
  cancels one request and assigns another that the worker finishes; a
  hosted-seat delivery is handed over. Then the rollback procedure in full,
  including one revocation. Then both machines on the old system again.
- **Named cases.**

| Case | Check |
|---|---|
| T-6 | A reply accepted after the worker's final read and before C2 is pending for the worker after cutover |
| T-8 | An old client pointed at the new origin writes nothing |
| T-14 | The journal shows one owner, or nobody, at every moment; the new server restarts normally after a kill and refuses to start during the rollback |
| T-15 | After rollback, the old client's `work status` shows the finished request as reported under the required answer identifier |
| T-16 | After rollback and before unfence: the old client's read shows the lead's message to the rejoined worker; old `work begin` on the cancelled request is refused; the old seat bridge's poll does not resend the handed-over delivery |
| T-17 | After the first hat's cleanup (simulated with a second rehearsal hat sharing the runtime), the other controller restarts and a fresh old-client command runs |
| All | I1-I8 hold; every record written after cutover is exported or listed; the unfence waited for the listed revocation |

### What the spike shows and what the cutover phase tests

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| Claim | The spike shows | The cutover phase tests |
|---|---|---|
| The engine meets the twelve requirements | The requirement-by-requirement argument above | The slice's contract tests on Linux, macOS and Windows, including the flush check, durable publication and the second-opener refusal |
| Every current file record is handled | The 187-row table with group counts that sum to 187, the 45-schema cross-check and the three missed sets | The fixture rehearsal's import reports on real-format data |
| The delivery table is durable | Each row's record, writer and stored hash; the store vectors | The vectors as persisted-record contract tests, and on imported data |
| Identifiers are preserved | The preservation table, I2-I3 and the export map | F-15, T-15 and I1-I8 in both rehearsals |
| The two systems never both own state | The journal states and their start checks | T-14 and F-14 |
| Rollback works after any write | The generation gate, the reverse export rule and procedure | F-13, T-15, T-16 |
| Live cutover is safe | Nothing; it is not claimed | Each live hat and machine, on Kent's go |

## Reconciliation with the target design (M12)

The target design asked the store design to confirm or change the engine, the
module list and the size estimate before the slice plan starts.

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| Item | Target design | This design | Result |
|---|---|---|---|
| Engine | bbolt, provisional | bbolt | **Unchanged**, now decided |
| Third-party modules in the binary | Two: the storage engine and `golang.org/x/sys` | The same two | **Unchanged**. The slice confirms the linked list from the built binary |
| Test-only modules | `testscript`, a JSON Schema validator | Unchanged | **Unchanged** |
| Locking | One writer process per root | bbolt's file lock with a short timeout; one write transaction at a time inside the server | **Unchanged** (requirement 1) |
| Binary packaging | One static binary per OS and architecture | Pure Go, no cgo | **Unchanged** |
| `storage` estimate | 700-1,100 with a one-module engine | 700-1,160: adds the store generation and the shared retry-key registry wrapper | **Changed**, +60 at the high end |
| `platform` estimate | 600-1,100 | 600-1,140: durable publication with directory flush on three platforms | **Changed**, +40 at the high end |
| `cutover` estimate | 1,200-2,200 | 1,600-3,000: reverse export, identifier map, ledger and recipient rewriting, journal states, read-only verification, independent derivation | **Changed**, +800 at the high end, transitional only |
| Full-target high end | 32,600 with bbolt | **33,500** | Up 900 |
| Steady-state high end (after `cutover` is deleted) | 30,400 against 30,404 | **30,500** against 30,404 | **Changed: misses by 96 lines** |

**Stated plainly.** The store design now changes the steady-state estimate on
which the target design's proposed disposition rested. The round 2 fixes add
about 100 lines of permanent code: the generation counter, one retry-key
registry for all owners, and durable file publication with a directory flush.
They move the steady-state high end from 4 lines under the budget to 96
lines over it. The central and low estimates still fit. One saving is not
counted: with one registry, the four owners that each handled their own retry
keys no longer need to, which may offset some of the increase; the first
slices' measured sizes will settle it (target design, disposition item 3). If
Kent prefers a point of no return at the first write, the cutover band drops
back towards the target design's figure, but the steady-state figure does
not change. The size result, and whether SC-004 is measured at steady state,
are Kent's decisions (target design, disposition items 1 and 2).

## Decisions

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

| Id | Decision | Alternatives | Principle |
|---|---|---|---|
| DM-01 | bbolt as the storage engine | Standard-library log; SQLite (pure Go or cgo); an LSM engine | 9.12, 9.13 |
| DM-02 | One top-level bucket per owner; components get only their own bucket | One shared keyspace with naming conventions | 9.3 |
| DM-03 | Canonical JSON values; content hash = SHA-256 of stored bytes | A binary encoding with a separate hash rule | 9.2, 9.7 |
| DM-04 | One retry-key registry, owned by `storage`, for every keyed write; operation and full intent compared; reservations kept as long as their effect | A registry per owner (cannot detect cross-owner reuse); an expiring result cache | 9.5, 9.3 |
| DM-05 | Epochs for claim, handover, hold and session incarnation; a stable provider effect key per delivery | Timestamps; an effect key per claim (a retry would execute twice) | 9.4, 9.5 |
| DM-06 | A store-wide generation advanced by every committed write and stamped on every record | Sequence-based "no writes" checks | 9.5, 9.7 |
| DM-07 | Rule sweeps applied on start before ready, and on a timer; every lease renewal replaces its deadline entry | Applied lazily on read | 9.7, section 10 leases |
| DM-08 | Durable publication (flush, atomic rename, directory flush) for every file relied on after a crash; send only after the attempt is durable | Flush of the file alone | 9.5 |
| DM-09 | Import into a fresh root in one transaction; never write the source | In-place conversion | 9.15 |
| DM-10 | Identifiers kept verbatim on import; old-rule identifiers on export through a durable map | Rewriting identifiers with a mapping table on import | R-13 |
| DM-11 | Imported sessions `gone`, acknowledgements `stale`, no session secrets; base credential hashes kept and bound to the new origin; the manager principal excluded | Re-provision every machine; import live sessions | 9.11, 9.6 |
| DM-12 | Deliveries `pending` wherever consumption cannot be established, using per-recipient drain markers | Everything pending; read-by-default for discussions | 9.5, section 10 no lost messages |
| DM-13 | One ownership flip per hat, machines joining in turn on Kent's go, governed by a journal with explicit start rules | Compatibility routes for mixed versions | 9.15, charter section 2 |
| DM-14 | Reverse export within a window Kent closes, chosen by generation; unrepresentable effects keep the hat fenced until resolved | A point of no return at the first write; a full reverse export of every record | 9.15, 9.16 |

### Decisions for Kent

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

1. **The end of each rollback window.** Proposed above: at least 7 days after
   the hat's last machine moved, every daily verify clean, no open trigger.
2. **Reverse export versus a point of no return at the first write.**
   Recommended: reverse export (DM-14).
3. **Rolling back a binary across a store migration** is refused once the
   generation has moved past the migration; recovery is then a forward fix.
4. **The size result**: 33,500 at the full-target high end, 30,500 at steady
   state against 30,404 (M12), a 96-line miss at the high end.

**Amendment proposals.** None. The design meets 9.3, 9.5, 9.7, 9.12, 9.15 and
9.16 as written. One reading is stated for Kent rather than proposed as an
amendment: under the charter's "one machine at a time", a shared hat's server
flip takes the hat's unflipped client machines offline until each one moves.

**Changes to WP12 rules, for WP17** (WP12's files were not edited here; WP17 applied all four to the target design and the state machines on 2026-11-28):

1. The target design's record ownership says each owner keeps the retry-key
   records of its own writes. This design moves them to one registry owned by
   `storage` (DM-04), with each record naming the effect's owner.
2. The state machines' "handover id as the provider's idempotency key" is
   made explicit as the delivery's stable effect key, distinct from the
   per-claim handover epoch (DM-05).
3. The obligation is keyed by (request, assignee), so an imported request to
   several exact recipients keeps one obligation each. No transition changes.
4. The join intent carries principal, conversation, hat, origin, chosen scope
   and presented digest.

## Hand-off to the slice plan and contracts

Superseded by fix forward (program charter §9 item 15, 2026-11-28); removed in phase 6.

For WP14:

- **Store schemas.** Author the slice-1 families of the record table as
  `slice-1-contracts/schemas/store/<bucket>-<family>.schema.json`, with the
  common fields (including `generation`) and the strict reopen rule.
- **Persisted-record vectors.** V-a1, V-a2, V-b, V-c1, V-c2, V-d, V-e, V-f,
  V-g, V-h, V-i and V-j, each with its before and after records; they sit
  beside the end-to-end table's vectors (cases A1 to G) and cite them.
- **Reopen vectors.** An unknown member at the store's own version gives
  `record_corrupt`; an older format gives `migration_required`; a second
  opener is refused with `busy`.
- **A platform vector** for durable publication: a forced kill between the
  rename and the directory flush leaves either the old or the new file,
  never a partial one, and the CLI has not sent.
- **Codes used.** `record_corrupt`, `migration_required`, `busy`,
  `retry_key_reused`, `lease_not_held`, `state_conflict`, `not_member`. No new
  catalogue code is requested here.
- **Out of slice 1.** The importer, verification, reverse export, the cutover
  journal and its start checks, `messaging/legacy_cursors`, and the
  `manager` families.

## Round 2 dispositions

The round 1 review (Codex `gpt-6.2-astra`, effort max, read-only, 2026-11-28)
rejected the document with 17 blockers and 1 note. The orchestrator ruled all
17 blocking: findings 1-4 fixed fully as slice-1 store design with vectors;
findings 5-17 each fixed as a testable rule with a named rehearsal case or
negative control; note 18 folded in.

| Finding | Disposition | Where |
|---|---|---|
| 1 A handover retry could execute twice | Fixed: a stable `effect_key` per delivery across claims; the epoch fences confirmations only; old `failed` imports as uncertain unless the send was never attempted; wake journals reconciled before retirement | [Epochs](#epochs-and-the-provider-effect-key); V-i; delivery rules; F-1 |
| 2 No single retry-key lookup; E5 lost the observation id | Fixed: one `storage` registry comparing operation and full intent; observations keyed by id with their hash, never overwriting a newer one | [Retry keys](#retry-keys-and-content-hashes); V-e, V-f; E5 |
| 3 E9 could stall work just granted | Fixed: begin, finish and every renewal replace the deadline entry in the same transaction | [Transactions](#transactions); V-g; E9 |
| 4 The crash guarantee stopped at the database file | Fixed: durable publication for the attempt, snapshots, manifests and journal; send only after the attempt is durable | [Durability](#durability-backup-and-inspection); V-j; E1 |
| 5 Queued work dropped, completed work reopened | Fixed: requests, replies and dispositions reconciled together; source identity kept; one obligation per exact recipient; checked against the old work read | Obligation rule; F-5 |
| 6 Unread messages suppressed | Fixed: pending wherever consumption is unproven; per-recipient drain markers; `notified` never means read | Delivery rules; F-6, T-6 |
| 7 Cursor collisions; program order | Fixed: each source cursor kept; old missing-anchor rule; stored program order | Cursor and message rules; F-7 |
| 8 Lead handover retired while live | Fixed: handovers resolved before C2, checked; `handed_over` restriction imported; join intent fields | Sessions and handovers; F-8 |
| 9 Seat holds and operator policy lost | Fixed: holds, bindings and routing imported; per-base denials as exceptions; grants and routing gates before launch | Governance and seat rules; F-9 |
| 10 Imported hashes could restore denied authority | Fixed: key status, expiry, quota and consumed uses imported and exported; manager principal excluded; denial checks | Credentials rule; F-10 |
| 11 Backups held plaintext bearers | Fixed: owner-only snapshot, staging and restored roots created before writing; the credential cache only in the archive; hat and origin checked before restore; raw retry keys stripped | Missed sets; restore procedure; F-11 |
| 12 Invariants could certify a lossy conversion | Fixed: independent derivation of expected records; field-by-field comparison; generation-based export completeness; three negative controls | [Reconciliation](#reconciliation); F-12 |
| 13 Sequence could not prove "no writes" | Fixed: the store generation gates both rollback paths; C6 publication counts as a write | Generation; rollback rule; F-13 |
| 14 C5 could not run; no normal restart | Fixed: read-only verification mode; journal states that allow restart in `new` and refuse it during rollback; activation at the real path with a post-cutover read | [Ownership](#ownership-and-the-journal); procedure step 5; F-14, T-14 |
| 15 Exported identifiers failed the old readers | Fixed: old-rule identifiers through a durable export map; re-import restores the new ones; old `work status` and `finish` checked | Export rule; F-15, T-15 |
| 16 Retained ids did not suppress re-execution | Fixed: seat ledger outcomes and recipient bindings exported; unrepresentable effects keep the hat fenced | Export table; T-16 |
| 17 One hat's cleanup could break the other | Fixed: shared assets kept until their last consumer, with a check | [Ending the window](#ending-the-rollback-window); T-17 |
| Note 18 Unsupported rehearsal hat value | Folded in: a supported hat value and the versioned marker | Rehearsals; cutover notes |

The size estimate moved: steady-state high 30,400 to 30,500, full-target high
32,600 to 33,500 ([M12](#reconciliation-with-the-target-design-m12)).
