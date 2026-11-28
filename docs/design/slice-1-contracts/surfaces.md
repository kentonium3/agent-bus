# Slice-1 surfaces

**Version:** 1, round 2. **Date:** 2026-11-28. Part of the
[slice-1 contract package](README.md).

This file states what every slice-1 operation does: its route, who may call
it, the order of its checks, every result it can return, and its CLI form. The
schemas define the shapes; this file defines the behaviour. Where a rule says
"refused with X", the envelope is X's catalogue row from
[catalogue.json](catalogue.json): its status, fixed message, fixed next-step
text and HTTP status, with `data` and `next_step.command` as stated here.

## Contents

1. [The envelope in slice 1](#the-envelope-in-slice-1)
2. [Transport](#transport)
3. [The request pipeline](#the-request-pipeline)
4. [Retry keys](#retry-keys)
5. [Expiry, rules and timing](#expiry-rules-and-timing)
6. [Identity operations](#identity-operations)
7. [Governance and project operations](#governance-and-project-operations)
8. [Join flow](#join-flow)
9. [Sessions](#sessions)
10. [Seats](#seats)
11. [Observations](#observations)
12. [Messages](#messages)
13. [Handover](#handover)
14. [Work](#work)
15. [Roster](#roster)
16. [Stall alerts](#stall-alerts)
17. [Health](#health)
18. [CLI](#cli)
19. [The wake channel: agent-bus attach](#the-wake-channel-agent-bus-attach)
20. [Terminal backend](#terminal-backend)
21. [Local operations](#local-operations)
22. [Stored records](#stored-records)
23. [Not in slice 1](#not-in-slice-1)

## The envelope in slice 1

Every CLI result under `--json` and every HTTP response body uses
`urn:agent-bus:contract:envelope:1`:

- `status`, `code`, `message` and `next_step.text` always equal the code's
  catalogue row, verbatim: a placeholder in the catalogue text, such as
  `<attempt>` or `<command>`, stays as written, and the filled-in form is
  `next_step.command`. `next_step` is null exactly for `ok` and `unchanged`.
  `next_step.command` is null unless this file names a command for that
  operation and code.
- `data` holds the operation's result on `ok` and `unchanged`. On a refusal or
  an uncertain result it is null unless this file names members.
- `warnings` carries warning codes from `catalogue.json` with their fixed
  messages. A warning never changes the status.
- `exclusions` is always empty in slice 1.
- `scope` is present on **every `ok` or `unchanged` result of a GET**,
  including the health reads: `origin` always; `project` and `session` or
  `seat` as each read states. Writes carry no `scope`.
- `replayed: true` is present only on a replayed result; otherwise absent.
- `retry_after_seconds` is present exactly with `busy`. Over HTTP the
  `Retry-After` header carries the same integer.
- `attempt` is added only by the CLI ([CLI](#cli)).
- **Effects** (the contract standard's two forms, WP17 XV-19). These writes
  list their changes in `data.effects`, each `{kind, target, result}`:
  `session.remove` (which has a preview), `session.leave`, `identity.revoke`,
  `work.assign`, `work.cancel`, and `message.ack` (per delivery). Every other
  write reports by typed members and has no `effects`: `work.finish` returns
  the `reply`, the closed `obligation` and the acknowledged `delivery`;
  `message.send` and `message.reply` the message and its deliveries;
  `work.begin` the delivery and session; a write that changes one record
  returns that record.
- Arrays are ordered as each operation states.
- **Times** are UTC RFC 3339 with exactly three fractional digits and `Z`
  (for example `2026-01-01T12:00:00.000Z`).
- **Events.** Slice 1 has no separate event stream. A system event (a stall
  alert) is a message of kind `alert` whose `alert` member holds the event
  (`urn:agent-bus:contract:event.alert:1`); it is read with `message read`,
  inside that read's envelope. The event object itself is not an envelope.

## Transport

- **HTTPS only**, HTTP/1.1, TLS 1.2 or later. The server presents its
  certificate, issued by the bus root's own trust root for the origin's host
  name. Clients trust only that root and verify the host name.
- **Routes.** Reads are `GET /v1/<noun>/<verb>`, writes `POST
  /v1/<noun>/<verb>`, with underscores in the verb written as hyphens.

| Operation | Route | Bearer kind | Keyed | `ok` status |
|---|---|---|---|---|
| `health.live` | `GET /v1/health/live` | none | | 200 |
| `health.ready` | `GET /v1/health/ready` | none | | 200 |
| `identity.issue` | `POST /v1/identity/issue` | operator | yes | 201 |
| `identity.register` | `POST /v1/identity/register` | registration secret | yes | 201 |
| `identity.revoke` | `POST /v1/identity/revoke` | operator | yes | 200 |
| `governance.plan` | `POST /v1/governance/plan` | operator | no | 200 |
| `governance.publish` | `POST /v1/governance/publish` | operator | yes | 200 |
| `project.configure` | `POST /v1/project/configure` | operator | yes | 200 |
| `session.join` | `POST /v1/session/join` | base (or a `gone` session's own bearer, [Join flow](#join-flow)) | yes | 200 |
| `governance.acknowledge` | `POST /v1/governance/acknowledge` | base | yes | 200 |
| `session.refresh` | `POST /v1/session/refresh` | session | yes | 200 |
| `session.leave` | `POST /v1/session/leave` | session | yes | 200 |
| `session.status` | `GET /v1/session/status` | session or operator | | 200 |
| `session.remove` | `POST /v1/session/remove` | session (grant `remove`) or operator | yes, except a dry run | 200 |
| `seat.configure` | `POST /v1/seat/configure` | operator | yes | 200 |
| `seat.start` | `POST /v1/seat/start` | operator | yes | 200 |
| `seat.report` | `POST /v1/seat/report` | operator | yes | 200 |
| `seat.pause` | `POST /v1/seat/pause` | operator | yes | 200 |
| `seat.status` | `GET /v1/seat/status` | session (grant `roster`) or operator | | 200 |
| `observation.report` | `POST /v1/observation/report` | session (grant `observe`) | by `observation_id` | 200 |
| `message.send` | `POST /v1/message/send` | session (grant `send`) | yes | 201 |
| `message.reply` | `POST /v1/message/reply` | session (grant `respond`) | yes | 201 |
| `message.read` | `GET /v1/message/read` | session | | 200 |
| `message.ack` | `POST /v1/message/ack` | session | yes | 200 |
| `message.plan` | `GET /v1/message/plan` | session | | 200 |
| `message.delivery` | `GET /v1/message/delivery` | session or operator | | 200 |
| `message.reconcile` | `POST /v1/message/reconcile` | session (grant `reconcile`) | yes | 200 |
| `wake.handover_claim` | `POST /v1/wake/handover-claim` | session (grant `wake`) | yes | 200 |
| `wake.handover_confirm` | `POST /v1/wake/handover-confirm` | session | yes | 200 |
| `work.assign` | `POST /v1/work/assign` | session (grant `assign`) | yes | 201 |
| `work.begin` | `POST /v1/work/begin` | session (grant `work`) | yes | 200 |
| `work.finish` | `POST /v1/work/finish` | session (grant `work`) | yes | 201 |
| `work.cancel` | `POST /v1/work/cancel` | session (grant `assign`) | yes | 200 |
| `work.read` | `GET /v1/work/read` | session | | 200 |
| `project.roster` | `GET /v1/project/roster` | session (grant `roster`) | | 200 |

- **Bearers.** Four kinds, each an opaque secret the client generated and of
  which the server stores only the SHA-256: the **operator** bearer (written by
  `controller configure`), a **registration secret** (registered by its hash
  with `identity.issue`), a **base** bearer (one per agent, registered with
  `identity.register`) and a **session** bearer (one per session incarnation,
  registered with `session.join`).
- **Launch proof.** `agent-bus start` also generates a **launch proof**, a
  secret of the same form (32 random bytes, base64url without padding),
  sends only its SHA-256 (`launch_proof_sha256` on `seat.start`) and hands the
  secret only to the launched child: over the account switch's stdin into an
  owner-only file of the launch account ([CLI](#cli), `agent-bus start`). The reservation stores the hash; no view, replay or read ever
  returns it. A join that redeems a launch must present the secret
  ([Join flow](#join-flow)). Seeing the launch id and the minted conversation
  reference (any roster reader can) is never enough to bind the seat.
- **Grants** come from the session's role in the published policy: `send`,
  `respond`, `assign`, `roster`, `remove`, `work`, `observe`, `wake`,
  `reconcile`. The operator bearer holds the operator capability and no
  session grant. **"The lead of a project"** is the project's live session in
  the role named `lead` in the published policy. Holding `assign`, or any
  other grant, does not make a session the lead.
- **The server never redirects.** Every response carries the envelope and
  `Content-Type: application/json`.

## The request pipeline

Every request passes these checks in order; the first failure answers.

1. **Route.** An unknown path is `not_found` (404) with operation
   `http.unresolved` and `data` null; the path is never echoed. A known path
   with another method is `method_not_allowed` (405) with an `Allow` header
   and the route's own operation.
2. **Size.** A POST body over 262144 bytes, or a request target (path and
   query) over 8192 bytes, is `request_too_large` (413) with
   `data.limit_bytes` (262144 or 8192), before any decoding.
3. **Authentication and bearer kind.**
   - A missing, malformed, unknown or wrong bearer is `unauthenticated` (401,
     `WWW-Authenticate: Bearer`), whatever the cause. A bearer of a revoked
     base credential and a bearer of an earlier session incarnation are
     unknown.
   - A session bearer of a `gone` session is `session_expired` (401,
     `WWW-Authenticate: Bearer`, command `agent-bus session join`) on every
     route except `session.join`, where it proves continuity
     ([Join flow](#join-flow)). A session bearer of a `left` or `retired`
     session is `not_member` (403).
   - The registration route accepts only registration secrets: any other
     bearer there is unknown, so `unauthenticated`. A registration secret
     authenticates while its key is active and unexpired, even when its
     registrations are used up.
   - A valid bearer of a kind the route does not accept is `forbidden` (403)
     with `data.capability` naming the kind needed: `operator` (operator
     routes), `session` (session routes), `base` (`session.join`,
     `governance.acknowledge`). This check runs before decoding, so a wrong
     kind with an invalid body is `forbidden`.
4. **Decoding** (POST bodies), strictly:
   - not JSON, or more than one document: `request_invalid`, pointer `""`,
     reason `not_json`;
   - a duplicate member at any level: pointer of the containing object,
     reason `duplicate_member`;
   - then `schema_version`: missing (`missing`) or not an integer (`type`) is
     `request_invalid` with pointer `/schema_version`; an integer other than 1
     is `version_unsupported` (400);
   - then members: a name equal to a schema member's only when case is ignored
     is reason `case_folded`; any other unknown member is `unknown_member`;
     both are reported at the containing object's pointer, never by name;
     then the first missing required member in schema order (`missing`, its
     pointer); then the first member in document order with the wrong type
     (`type`) or out of range, pattern or enumeration (`format`);
   - combinations: `launch_id` together with `project` or `role` is pointer
     `/launch_id`, reason `not_allowed`; `project` without `role` or the
     reverse is the missing one, reason `missing`; a `seat.report` with
     neither `dispatch` nor `process` is pointer `/dispatch`, reason
     `missing`.

   **GET** queries are read as an object of strings and follow the member
   rules (no `schema_version`): an unknown parameter is `unknown_member` at
   `""`; a parameter given twice is `duplicate_member` at `/<name>`; a GET
   with a body is `request_invalid`, pointer `""`, reason `not_allowed`.
5. **Idempotency-Key header.** Required on keyed writes: missing is
   `request_invalid` with `data` `{"header": "Idempotency-Key", "reason":
   "missing"}`; not matching `^[A-Za-z0-9_-]{16,128}$` is reason `format`. On a
   non-keyed write (`governance.plan`, a `session.remove` dry run,
   `observation.report`) its presence is reason `not_allowed`.
6. **Retry-key registry** ([Retry keys](#retry-keys)).
7. **The operation's own checks**, in the order each section lists.

## Retry keys

One registry serves every keyed write. A reservation is keyed by the caller's
**scope** and the key. Each scope is a JSON array:

| Caller | Scope array |
|---|---|
| Session bearer | `["session", <session id>]`: one membership. A rejoin with continuity keeps the session id, so its retries share the scope; any later session of the conversation, in this project or another, is a new scope and never sees an earlier session's reservation |
| Base bearer, or a gone session's bearer on `session.join` | `["base", <agent id>, <conversation ref of the request or of the intent>]` |
| Operator bearer | `["operator", <operator credential id>]`; for `seat.start`, `["launcher", <operator credential id>, <seat id>]` |
| Registration secret | `["registration", <registration key id>]` |

**The intent** is the operation name and the request body after
normalization: optional members that are absent take their stated defaults
(`subject`, `work_ref`, `evidence`, `cursor`, `presence`, `from_intent` and
`expected_effects_sha256` absent mean null; `remove` absent means false;
`dry_run` and `capabilities_declared` are required, so they are never absent
(WP17 XV-25)), `launch_proof` is replaced by its SHA-256 (so no reservation stores
the secret), and the sets `to`, `deliveries` and `capabilities_declared` are sorted.
Two intents are the same when the RFC 8785 forms of `[<operation>, <normalized
body>]` are equal, so a reordered recipient list is the same intent.

- No reservation: the operation runs. If it ends `ok` or `unchanged`, the
  reservation is written in the same transaction with that result, so an
  `unchanged` result replays as `unchanged`.
- A reservation for another operation, or the same operation with another
  intent: `retry_key_reused` (422); nothing changes.
- The same operation and intent, committed: the caller is authorized again
  under the current state (bearer, membership, grants). If that fails, the
  current refusal is returned and the saved result is not disclosed. Otherwise
  the original status code, envelope and HTTP status are returned with
  `replayed: true`, plus the current-state members the operation names
  (`seat.start` `current`, `work.begin` `current`). A replay writes only the
  reservation's replay count; it renews no lease.
- The same operation and intent, in progress: only `seat.start` has
  in-progress reservations ([Seats](#seats)).
- `observation.report` uses its `observation_id` as the key, in the same
  registry and the session scope, instead of the header.

**What a refusal writes.** A refused or uncertain result writes no
reservation and no domain change, with exactly two exceptions, both recorded
in the same transaction as the refusal: a `governance.acknowledge` refused
with `choice_required` because the slot filled returns its intent to
`available`; a `seat.report` refused with `state_conflict` is kept as a
seat-report observation (`applied: false`). The key stays free after either.

## Expiry, rules and timing

Expiry values come from the project's published policy (`expiry` in the
governance export). An intent with no project scope, and anything before a
policy exists, uses the production defaults: session lease 90 s, heartbeat
30 s, retirement 7 days, handover lease 300 s, join intent 1800 s, launch join
deadline 120 s, work not begun 900 s; freshness uses the reporter's stated
interval. Deadlines are absolute server times.

| Rule name | Applies when | Effect |
|---|---|---|
| `session_lease` | an `idle` or `working` session's `lease_deadline` passes | the session becomes `gone`, `retire_deadline` = `lease_deadline` + retirement; every delivery it holds `leased` becomes `stalled` in the same transaction; a bound seat becomes `uncertain` |
| `holder_gone` | (the name recorded on each delivery a departure stalls) | consumption `leased` to `stalled` |
| `retirement` | a `gone` session's `retire_deadline` passes | the session becomes `retired`; its bearer then answers `not_member` |
| `handover_lease` | a `handing` delivery's handover lease deadline passes | handover becomes `handover_uncertain` |
| `join_deadline` | a `starting` seat's `join_deadline` passes | the seat becomes `uncertain`; the reservation is kept |
| `intent_deadline` | a non-terminal join intent's deadline passes | the intent becomes `expired` |

- **Application.** The server applies each rule within 1 s after its
  deadline. **Authority never outlives its deadline** (WP17 XV-15): when a
  request is authorized (including a held read's final check before it
  answers, and the lease renewal of a write), the session's `lease_deadline`
  and `retire_deadline` and any handover lease it relies on are compared with
  the server's time. A deadline that has passed counts as applied: the request
  is judged as if the rule had run (`session_expired` for a passed lease), and
  the due transition is stored in that request's transaction, so a session can
  never renew a lease that has already ended. Other rules' effects (stalls,
  seat states) follow the sweep. Vectors never depend on the 1 s window; every
  wait leaves at least 1 s of margin, and the fault rehearsal
  `lx-expired-before-sweep` holds the sweep to test the comparison.
- **Catch-up.** Before it reports ready after a start, the server applies every
  rule whose deadline passed while it was stopped, in deadline order, using the
  missed deadline as the transition time. A session that missed its lease and
  then its retirement window is `retired` on the first ready read.
- **Lease renewal.** Every successful write authenticated by a session bearer
  (any keyed write except a replay; not `observation.report`) sets
  `lease_deadline` to now plus the session lease, in the same transaction, and
  replaces the session's deadline entry. **A successful read authenticated by
  a session bearer renews that session the same way** (WP18 FR-01): the read
  is the session acting, so a conversation that only reads, such as a lead
  that assigns and then waits on `message read --wait`, stays live without a
  wake channel. The renewal is one small transaction at authorization; a held
  read renews again at its final authorization immediately before it
  answers, and since `wait_seconds` is at most 60 against a 90 s lease, a
  conversation that keeps re-issuing its long poll never lapses. A read that
  is refused renews nothing, and a read under the operator bearer or a base
  bearer renews no session. `observation.report` never renews: a status
  report is evidence about a session, not the session acting.
- **Freshness.** A wake readiness observation is fresh while the server time
  is before its `received_at` plus three times its `interval_seconds`. No
  fresh observation reads as stale or unknown, never as `not_ready`.
- **Retry hints.** `retry_after_seconds` is the remaining time rounded up to a
  whole second, at least 1.

## Identity operations

**`identity.issue`** (operator). Creates a registration key: `status`
`active`, `uses` 0, `expires_at` now plus `expires_in_seconds`, stored by
`bearer_sha256`.

**`identity.register`** (registration secret). After the retry-key registry:
if the key's `uses` already equals `max_registrations`, the result is
`unauthenticated` (the same opaque 401 as a wrong secret). Otherwise creates
the agent and its base credential (hash `bearer_sha256`, audience the bus
origin and hat) and increments `uses`. A registered agent with no session is a
**bare agent**. In slice 1 the agent's `machine` is the label it declares, and
a base credential has no grant ceiling of its own: a session's grants are its
role's. A seat's redemption is bound by the child-private launch proof, with
the declared machine as a second check ([Join flow](#join-flow)); an
operator-issued machine binding on the key and a per-base grant ceiling come
with `identity configure` in a later slice (open item, WP17 XV-03).

**`identity.revoke`** (operator) takes exactly one of `agent` and
`registration_key` (both, or neither, is `request_invalid`).

- **`registration_key`** (an unknown key is `not_found`): the key becomes
  `revoked` in one transaction; from then on its secret is `unauthenticated`
  on every request, so no further registration succeeds and no replay of a
  registration it made releases its saved result. Agents it already
  registered keep their base credentials (revoke each by `agent`). `data`:
  `registration` (the key's view) and `effects` `[{"kind":
  "registration_key", "target": <key id>, "result": "applied"}]`; an already
  revoked key is `unchanged` with `effects` `[]`.
- **`agent`** (an unknown agent is `not_found`). Revokes the
agent's base credential and, in one transaction, retires every session of the
agent that is `idle`, `working` or `gone`, revokes their bearers and stalls
every delivery they hold. `effects`: `credential` (target the base credential
id, `applied`), then per session in session-id order `session_record`
(`applied`), `access` (`applied`), `addressed_mail` (`kept`), then that
session's `work_claim` entries. An already revoked agent is `unchanged` with
`effects` `[]`.

## Governance and project operations

**Digests.** A role's **policy** is `{"schema_version": 1, "project": <id>,
"role": <role entry>, "expiry": <expiry>}`; its **digest** is the lowercase hex
SHA-256 of that object's RFC 8785 form. The **project digest** is the SHA-256
of the RFC 8785 form of `{"schema_version": 1, "project": <id>, "roles":
<role entries sorted by role>, "expiry": <expiry>}`. Roles are listed by role
name everywhere.

**`governance.plan`** (operator; not keyed; no effect). After decoding: two
role entries with the same `role` are `request_invalid`, pointer
`/export/roles/<i>/role` of the second, reason `format`; the project must
exist (`not_found`). Returns the project digest, each role's digest and
`expected_revision`, the project's current revision (0 when none).

**`governance.publish`** (operator). Checks, in order: the duplicate-role
rule; project exists (`not_found`); the recompiled project digest equals
`approved_digest`, else `approval_stale`; `expected_revision` equals the
current revision, else `state_conflict`; the project has no published
revision yet, else `unsupported` with `data.supported`
`["first_publication"]`. Applies revision 1 and the role records.

**`project.configure`** (operator). `action: create`: creates the project
(`enabled: true`); an existing project is `unchanged`. `action:
approve_intent`: the intent must exist in that project (`not_found`); if it is
`awaiting_approval` it gets an approval bound to it and moves to
`awaiting_acknowledgement`; if it already has an approval and is
`awaiting_acknowledgement` the result is `unchanged` with the same approval;
any other state is `state_conflict`.

## Join flow

A join intent belongs to one agent (its base bearer) and one
`conversation_ref`. **Open slot**: a role whose `limit` exceeds the number of
its sessions that are `idle`, `working` or `gone`. **A conversation holds at
most one live session** (`idle` or `working`), in any scope.

**Choices.** Every join result lists numbered choices (`number` from 1), each
with a fixed `label`, a `command` (or null) and its `approver`. **A command is
executable verbatim:** an agent's command carries `--conversation <C>` (the
request's conversation reference) and a menu choice also `--from-intent
<intent id>` (the intent that issued the menu); only `--root` and `--json` are
left to the caller (WP17 D6-L-01).

| Situation | Choices |
|---|---|
| Menu | One per open slot, projects by id then roles by name: label `Join <project> as <role>`, command `agent-bus session join --conversation <C> --project <project> --role <role> --from-intent <intent id>`, approver `agent`; then label `Wait to be assigned`, command null, approver `agent`. |
| Awaiting approval | 1: label `Operator approves this join`, command `agent-bus project configure --project <project> --approve-intent <intent id>`, approver `operator`; 2: label `Wait for approval`, command null, approver `agent`. |
| Awaiting acknowledgement | 1: label `Acknowledge the presented instructions`, command `agent-bus governance acknowledge --conversation <C> --intent <intent id> --digest <role digest>`, approver `agent`. |

**`session.join`.** Checks and results, in order:

1. With `launch_id` (which requires `launch_proof`): no reservation has that
   launch id: `not_found`. The reservation is already bound to a session or
   to another conversation, the seat is not `starting` or `uncertain`,
   `conversation_ref` differs from the conversation reference minted for the
   launch, the SHA-256 of `launch_proof` differs from the reservation's
   `launch_proof_sha256`, or the caller's agent is not registered with the
   seat's `machine`: `state_conflict`, the same for each cause, and nothing
   changes. Both bindings are required: the proof is private to the launched
   child, and the machine ties the redemption to the principal the operator
   configured for the seat. Otherwise the intent's scope is the seat's
   project and role.
2. With `from_intent` (a menu answer; never with `launch_id`, which is
   `request_invalid`, pointer `/from_intent`, reason `not_allowed`): when it is
   not the conversation's newest intent, or that intent is no longer
   `available`, the answer is stale. The result is `choice_required` with
   `data` `{"choices": <the newest intent's choices>, "intent": <its view>}`,
   and nothing is created or superseded, so an old menu never displaces a
   newer choice. An unknown or another conversation's intent is `not_found`.
3. The conversation already has a live session (any scope): `state_conflict`.
4. The conversation has a `gone` session for that scope: **rejoin with
   continuity** is allowed only when the request is authenticated by that gone
   session's own bearer (every slice-1 session is native; sessions a later
   migration imports without credential hashes follow its own rule) (the conversation's proof that it is the same
   conversation). Then the session returns to `idle` with `incarnation` + 1,
   `retire_deadline` null and the new bearer hash; the old bearer stops
   working. In the lead role the same transaction publishes every undelivered
   open alert to it ([Stall alerts](#stall-alerts)). Result: an intent in state `joined`, `choices` `[]`, `policy` null,
   and the `session`. With the base bearer instead, the result is
   `state_conflict`: continuity is not proven, and the conversation's gone
   session still holds that scope.
5. The conversation has a non-terminal intent for the same scope: that intent
   is returned in its current state with its choices and policy (the request's
   `bearer_sha256` must equal the intent's; the CLI reuses its pending bearer).
6. Otherwise a new intent is created, and any other non-terminal intent of the
   conversation becomes `superseded`:
   - no `project` and `role`: state `available`, scope null, the menu;
   - `project` or `role` unknown, or the role has no open slot: `available`,
     scope null, the menu, and warning `scope_not_found`;
   - the role `needs_approval`: `awaiting_approval` with its choices, policy
     null;
   - otherwise `awaiting_acknowledgement` with its choice and `policy`:
     `{"digest": <role digest>, "policy": <role policy>}`.

`session` is null except in case 4. The intent's `deadline` is now plus the
join intent expiry (the project's, or the default when the scope is null).

**`governance.acknowledge`** (base bearer of the intent's agent; another
agent's or an unknown intent is `not_found`). The mint guards, in order:

1. Intent state: `awaiting_approval` is `choice_required` with `data`
   `{"choices": <awaiting-approval choices>, "intent": <intent>}`; any state
   other than `awaiting_acknowledgement` is `state_conflict`.
2. `digest` equals the digest presented; otherwise `state_conflict`.
3. A role that needs approval has an approval bound to this intent (consumed
   now).
4. The role still has an open slot. Otherwise no session is minted, the
   intent returns to `available` with scope null, and the result is
   `choice_required` with `data` `{"choices": <menu>, "intent": <intent>}`.
5. **Launch authority, rechecked in the mint transaction** (an intent that
   carries a launch id; WP17 ARCH-05, XV-10): the seat's current reservation
   has exactly that launch id and the intent's conversation reference, is not
   bound, and the seat is `starting` or `uncertain`. Otherwise
   `state_conflict`: nothing is minted, the intent becomes `expired`, and a
   replacement launch's reservation is left exactly as it was. The join's
   checks are never relied on alone, since a reservation can be released and
   replaced between join and acknowledgement.

On success the session is minted: `state` and `presence` `idle`, incarnation
1, `lease_deadline` now plus the lease, `retire_deadline` null, `seat` the
seat id when the intent carries a launch id, `last_notified_at` null. The
acknowledgement is `current` for the digest. The intent becomes `joined`.
Warning `wake_not_observed` is added when the intent carries no launch id. A
launch-id mint binds the seat's `bound_session` and leaves the seat
`starting` ([Seats](#seats)).

## Sessions

A session's `state` is `idle` or `working` while live (equal to its
`presence`), then `gone`, `left` or `retired`. `presence` keeps its last value
afterwards. `last_notified_at` is the time of the session's latest wake
notification observation, or null. A session belongs to one assignee identity:
a later session of the same conversation (after it left or was retired) is a
different session and cannot act on the earlier session's claims or
obligations.

**`session.refresh`.** Renews the lease; `presence`, when given, sets it.

**`session.leave`** (the session itself). In one transaction: the session
becomes `left`, its bearer is revoked, its mail is kept and every delivery it
holds `leased` becomes `stalled`. `effects`: `session_record` (`applied`),
`access` (`applied`), `addressed_mail` (`kept`), then its `work_claim`
entries.

**`session.status`** (a member of `project`, any role, or the operator). A
session of another project is `not_member`; an unknown project is
`not_found`. Returns the project's sessions ordered by role then session id,
optionally only `session`. `left` and `retired` sessions are listed only with
`include_departed=true`. `scope`: origin, project.

**`session.remove`** (operator, or a session with grant `remove` in the same
project; an unknown session or one in another project is `not_found`).
`dry_run: true` changes nothing, carries no Idempotency-Key and returns the
preview plus `effects_sha256`, the SHA-256 of the RFC 8785 form of its
`effects`. **A removal is bound to its preview** (WP17 XV-18): a real removal
may carry `expected_effects_sha256` (never with a dry run: `request_invalid`,
reason `not_allowed`); inside the removal transaction the server recomputes
the preview, and a different digest is `approval_stale` with command
`agent-bus session remove --session <id> --dry-run`, and nothing changes. A real removal retires the session (record kept), revokes its
bearer, keeps its mail and moves every delivery it holds `leased` to
`stalled`, in one transaction. `effects`, in this order: `session_record`
(`will_apply`, then `applied`), `access` (`will_apply`, then `applied`),
`addressed_mail` (`will_keep`, then `kept`), then one `work_claim` per held
delivery in the order of their request messages' sequence (`will_apply`, then
`applied`). Targets are the session id, or the delivery id for `work_claim`.
An already retired session is `unchanged` with `effects` `[]`.

## Seats

A seat has a `state` (`vacant`, `starting`, `ready`, `paused`, `uncertain`,
`retired`), an operator **hold** (a boolean separate from the state), a **hold
epoch** (starts at 0) and a `workspace`: the absolute path of the working
directory the operator approved for its launches (null until approved). A
reservation holds the launch id, the **conversation reference the server mints
for the launch** (a lowercase UUID, passed to the provider as the new
conversation's identity), the `launch_proof_sha256` the start carried (never
shown), mode, `reserved_at`, `join_deadline` and the last
reported `dispatch` (`outstanding` until reported) and `process` (`unknown`
until reported). `readiness` in the seat view is the bound session's latest
readiness observation, or null.

**`seat.configure`** (operator). Checks: project and role exist in the
published policy (`not_found`); `backend` is `terminal`, else `unsupported`
with `data.supported` `["terminal"]`; `provider` is `claude_code`, else
`unsupported` with `["claude_code"]`. A new seat is created `vacant`; giving
`workspace` approves it. The same configuration again is `unchanged`. **The
first workspace:** on a `vacant` seat whose `workspace` is null, the same
configuration plus `workspace` sets it (`ok`); this is how the operator answers
the start's workspace choice. Any other difference is `state_conflict`,
including a different workspace once one is approved. `remove: true` retires a `vacant` seat;
any other state is `state_conflict`; an unknown seat is `not_found`.

**`seat.start`** (operator; `mode: resume` is `unsupported` with
`data.supported` `["new"]`; an unknown or retired seat is `not_found`). The
request carries `launch_proof_sha256`, which a reservation stores. The
retry-key scope is the operator and the seat.

**The reserving key.** While the reservation it created is in progress (the
seat is `starting` or `uncertain` under that launch), replaying it is `busy`
with `data` `{"seat": <id>, "launch": <reservation view>, "own_reservation":
true}`, whatever the seat state. It never mints another launch. The key is committed when the seat
leaves `starting` and `uncertain`, so a successful start settles only after the
join under the launch id and fresh `ready` readiness are both verified; a committed key replays `ok`,
`replayed: true`, with the original `seat` and `launch` and `current` the
seat's view now, plus warning `seat_state_changed` when the current state
differs from the original's.

**A fresh key**, by the seat's state:

| State | Result |
|---|---|
| `vacant`, no hold, `workspace` null | `choice_required`, `data` `{"seat": <id>, "choices": [{1, "Operator approves a workspace for this seat: run the command with the approved absolute directory", "agent-bus seat configure --seat <id> --project <project> --role <role> --machine <machine> --backend terminal --provider claude_code --workspace <workspace>", operator}, {2, "Wait", null, agent}]}`; every value is the seat's own except the placeholder `<workspace>`, which the operator fills |
| `vacant`, no hold, the role needs approval per conversation | `choice_required`, `data` `{"seat": <id>, "choices": [{1, "Join interactively; this role needs operator approval per conversation", "agent-bus session join --project <project> --role <role>", agent}, {2, "Wait", null, agent}]}` |
| `vacant`, no hold, the role has no open slot | `choice_required`, choices `[{1, "Wait", null, agent}]` |
| `vacant`, no hold, otherwise | **Reserve:** a new launch id and conversation reference; `dispatch` `outstanding`, `process` `unknown`, `join_deadline` now plus the launch join deadline; state `starting`. `ok` with `data` `{"seat", "launch", "current": null}`. The key is **in progress**. |
| `vacant` or `paused` with the hold set | `operator_stopped`, `data` `{"seat": <id>}`, command `agent-bus seat pause --seat <id> --release` |
| `starting` | `busy`, `data` `{"seat": <id>, "launch": <reservation view>, "own_reservation": false}`: the launch belongs to another start |
| `uncertain` | `could_not_check` (503), `data` `{"seat": <id>}`, command `agent-bus seat status --seat <id>` |
| `ready` | Verified now: the bound session is live, its readiness is fresh and `ready`, no hold: `unchanged` with `data` `{"seat", "launch": <current reservation>, "current": null}`. Fresh and `not_ready`: `channel_not_ready`, `data` `{"seat": <id>}`. No fresh readiness, or the session not live: `could_not_check` as above. |

The `busy` hint is the seconds until `join_deadline`.

**`seat.report`** (operator; unknown seat `not_found`). A `hold_epoch` other
than the current one, or a `launch_id` other than the current reservation's,
is `state_conflict`: the report is recorded as a seat-report observation
(`applied: false`) and nothing else changes. Otherwise the reported facts
replace the reservation's `dispatch` and `process`, the report is recorded
(`applied: true`), and:

- **release:** when **one report** says both `process` `absent` and
  `dispatch` `completed` or `abandoned` (the probe ran after the dispatch
  ended), and the seat is `starting` or `uncertain` or its bound session is
  not live, the seat becomes `vacant`: reservation, `bound_session` and
  readiness cleared; hold, hold epoch, workspace and `conversation_ref` kept.
  An absence reported earlier, or in a report without a dispatch end, never
  counts;
- **recover:** an `uncertain` seat whose report says `process` `alive`, with a
  live bound session and fresh `ready` readiness, becomes `ready` (or `paused`
  with the hold);
- otherwise the state is unchanged.

**Other seat transitions.** A `starting` seat with a live bound session and
fresh `ready` readiness becomes `ready` (or `paused` with the hold). A `ready`
or `paused` seat whose bound session becomes `gone`, `left` or `retired`
becomes `uncertain`, hold kept. `join_deadline` makes a `starting` seat
`uncertain`.

**`seat.pause`** (operator; unknown seat `not_found`). Every fresh command is a
new instruction: it sets (`release: false`) or clears (`release: true`) the
hold and **increments the hold epoch**, even when the hold already had that
value. A `ready` seat becomes `paused` when the hold is set; a `paused` seat
becomes `ready` when it is cleared; a seat in any other state (`starting`,
`uncertain`, `vacant`) keeps its state either way, so releasing the hold of an
`uncertain` seat leaves it `uncertain`, and its later recovery makes it
`ready`. A `starting` seat whose hold is set becomes `paused`, not `ready`,
when its join and readiness are verified. A new launch never inherits a hold:
a held `vacant` seat refuses `start` with `operator_stopped`.
Only a same-key replay returns the earlier result without a new epoch.

**`seat.status`** (operator, a session with grant `roster` in the seat's
project, or the seat's own bound session for its own seat, which the wake
channel uses to read the hold). A pure read. `scope`: origin, seat.

## Observations

**`observation.report`** (session with grant `observe`). Keyed by
`observation_id` in the caller's scope: the same id with the same body replays
(`replayed: true`); with another body it is `retry_key_reused`. Two subjects:

- `wake_readiness`, value `ready` or `not_ready`: stored (`applied: true`)
  only if `observed_at` is later than the stored readiness observation's for
  the same session; otherwise kept only as its reservation (`applied: false`).
  `readiness` in the result is the stored readiness view after the report. A
  stored `ready` observation can make the reporter's seat `ready`.
- `wake_notification`, value `notified`: the wake channel handed the provider
  a wake hint. Stored by the same rule; it sets the session's
  `last_notified_at`. `readiness` in the result is the current readiness view,
  or null.

## Messages

**Kinds in a project conversation.** `message send` takes `question`,
`progress` and `blocker`; `blocked` is accepted as `blocker` with warning
`kind_synonym`. `request` is refused `request_invalid` with `data`
`{"pointer": "/kind", "reason": "kind_not_allowed", "valid_kinds":
["question", "progress", "blocker"]}` and command `agent-bus work assign`;
`reply` and `response` the same with command `agent-bus message reply`;
`note`, `proposal`, `decision`, `alert` and `instruction_changed` the same
with command null. A kind outside the request schema's list is a decoding
error: pointer `/kind`, reason `format`, no `valid_kinds`.

**`message.send`** (grant `send`). **Recipient scope:** every `to` entry (at
most 32) resolves inside the sender's own project only, and any session with
`send`, lead or worker, may name explicit sessions and role addresses alike,
as the current system's default addressing allows; per-role addressing
restrictions are not in slice 1. The kind rule, then each `to` entry in
order:

- `role:<role>`: a role not in the policy is `recipient_unknown` with
  `data.pointer` `/to/<i>`; a role with no `idle` or `working` session other
  than the sender is `role_vacant`; otherwise it resolves to those sessions;
- a session id: the caller's own is `request_invalid` (pointer `/to/<i>`,
  reason `self_address`); one that does not exist, is in another project, or
  is `left` or `retired` is `recipient_unknown`; a `gone` session still
  receives.

One transaction commits the message (next store-wide sequence) and one
`pending`, `not_handed` delivery per resolved recipient, in `to` order with
role expansions by session id and duplicates removed. `data`: the message
(`to` as sent, kind canonical, `subject` null when absent, `reply_to`,
`outcome`, `work_ref`, `alert` null) and `deliveries` (`id`, `recipient`).

**`message.reply`** (grant `respond`). `reply_to` must name a message the
caller holds a delivery of, that is not a work request and not an alert; a
work request is `reply_target_invalid` with command `agent-bus work finish`;
anything else is `reply_target_invalid` with command null. The reply has kind
`reply`, `to` `[<original sender's session>]`, `subject` null, and one
delivery. It closes nothing.

**`message.read`.** Returns the caller's inbox: its deliveries whose
consumption is `pending`, `leased` or `stalled`, ordered by sequence, each with
the message; `kind` filters; `limit` (default 50, at most 200) caps the items
and `more` says whether more matched. **Paging** (WP17 ARCH-10): `after`, a
message sequence, returns only deliveries whose message sequence is greater;
a caller continues with the last item's sequence while `more` is true. It is a
page token only: nothing is consumed or acknowledged, so a later delivery is
reachable while earlier ones stay pending. With `wait_seconds` (0 to 60) and nothing
matching, the read waits and answers as soon as a match arrives; an idle wait
ends with `ok` and empty `items`. **A held read is authorized again
immediately before it answers**: if the session is no longer live it answers
with the current refusal (`session_expired` or `not_member`) and releases
nothing. `cursor` is the caller's cursor (0 until set). Reading changes no
delivery, cursor or message; it renews the reader's lease ([Lease
renewal](#expiry-rules-and-timing)). `scope`: origin, project, session.

**`message.ack`.** Every named delivery must be the caller's: an unknown or
another session's delivery is `not_found`, and nothing changes. A work request
is `state_conflict` with command `agent-bus work begin`. Each `pending`
delivery becomes `acknowledged` (`applied`); an already acknowledged one is
`kept`. `cursor`, when given, raises the caller's cursor and never lowers it.
`unchanged` when nothing was applied and the cursor did not rise. `effects`
are in request order.

**`message.plan`.** `intent` maps to one kind and command: `assign_work`
`request` `agent-bus work assign`; `finish_work` `reply` `agent-bus work
finish`; `ask` `question` `agent-bus message send`; `report_progress`
`progress` `agent-bus message send`; `report_blocker` `blocker` `agent-bus
message send`; `reply_discussion` `reply` `agent-bus message reply`.
`data.scope_kind` is `project`. **The plan names only a command the caller
may run:** `assign_work` from a session that is not the project's lead is
`forbidden` with `data.capability` `lead`, and an intent whose command needs a
grant the caller's role lacks (`work` for `finish_work`, `send` for the three
send intents, `respond` for `reply_discussion`) is `forbidden` naming that
grant. Any other intent is `request_invalid` with
`data` `{"pointer": "/intent", "reason": "unknown_intent", "valid_intents":
[the six, in this order]}`. `scope`: origin, project, session.

**`message.delivery`.** The message's deliveries, in creation order. Visible
to the sender, to the operator, to sessions with grant `roster` **in the
message's own project** (all deliveries), and to a recipient (only its own).
Anyone else, or an unknown message, is `not_found`. **Content goes only to the
parties:** the sender and a recipient get the full `message`; the operator and
a roster reader that is neither sender nor recipient get the message header
(`common#/$defs/message_header`: the message without `subject` and `body`),
so delivery metadata never discloses another pair's content. `scope`: origin,
project.

## Handover

A delivery has a second facet, **handover** (`not_handed`, `handing`,
`handed`, `handover_uncertain`), and a stable **effect key**: the hex SHA-256
of the RFC 8785 form of `["handover", <delivery id>]`. Every external effect
made for the delivery (a provider handover, or work the assignee submits to a
destination) carries this key as its idempotency key. A handover never changes
consumption. `external_effect` is null, or `unknown` once a forced cancel
withdrew the delivery without knowing whether its effect happened.

**`wake.handover_claim`.** Checks: the caller is the delivery's recipient
(else `not_found`); grant `wake` (else `forbidden` capability `wake`); the
caller's seat holds an operator hold: `operator_stopped` with `data.seat`;
consumption `acknowledged` or `withdrawn`, or handover `handed` or
`handover_uncertain`: `state_conflict`; handover `handing` with its lease
unexpired: `busy` with the lease's remaining seconds. Otherwise: `handing`,
`handover_epoch` + 1, lease deadline now plus the handover lease, holder the
caller. `data`: the delivery, the lease (`epoch`, `deadline`) and the
`effect_key`.

**`wake.handover_confirm`.** The caller must be the recipient (else
`not_found`). An epoch other than the current one, a handover not `handing`,
or a caller that is not the lease holder is `lease_not_held`. Otherwise
`handed`, lease cleared.

**`message.reconcile`.** Checks: grant `reconcile` (else `forbidden`,
capability `reconcile`); the delivery exists (else `not_found`); the caller is
the delivery's recipient or the lead of the delivery's own project (else
`forbidden`, `data` null). Accepted evidence is recorded on the delivery.

| Facet and outcome | Required state | Accepted evidence | Result |
|---|---|---|---|
| `handover`, `done` | `handover_uncertain` | `provider_received` with the delivery's `effect_key` | `handed` |
| `handover`, `safe_to_retry` | `handover_uncertain` | `provider_rejected` or `provider_idempotent`, each with the delivery's `effect_key` | `not_handed`; the next claim hands over under the same key |
| `consumption`, `safe_to_retry` | `stalled`, obligation `open` | `holder_no_effect` only from the holder's conversation (its current session); `destination_absent` with the delivery's `effect_key`, or `destination_idempotent` with the `effect_key` **and** the destination's `reference` (its own record that it deduplicates under that key; a matching key alone is not enough, WP17 XV-16), from either caller | `pending`, same delivery id |

Evidence without the effect key where one is required (bare
`provider_idempotent` or `destination_idempotent` is never enough), with
another key, or of the wrong kind is `state_conflict` and changes nothing. Process exit and a
missing history entry are never evidence.

## Work

**`work.assign`** (grant `assign`). **The caller must be the project's lead**
(the live session in the role `lead`); any other holder of `assign` is
`forbidden` with `data.capability` `lead`, before any assignee check. The
`assignee` must not be the caller's own session (`request_invalid`, pointer
`/assignee`, reason `self_address`) and must be a session in the project that
is not `left` or `retired` (else `recipient_unknown`, pointer `/assignee`).
Both authority checks are repeated inside the assignment transaction. The eligibility rule ([Roster](#roster)) runs in the same
transaction; an ineligible assignee is `state_conflict` with `data.reasons`
and nothing is written. Otherwise one transaction commits the request (kind
`request`, `to` `[<assignee>]`, subject, body, `work_ref`), its delivery and an
`open` obligation `(request, assignee)` with the caller as requester.
`effects`: `message` (the request id), `delivery` (its id), `obligation`
(target `<request id>/<assignee session id>`), each `applied`.

**`work.begin`** (grant `work`). The delivery must be the caller's session's
(else `not_found`) and a work request with an `open` obligation (else
`state_conflict`). `pending` becomes `leased` with `claim_epoch` + 1; `leased`
by the caller is `unchanged`; `stalled` becomes `leased` with `claim_epoch` + 1
when the caller is the holder's own session after a rejoin with continuity;
`acknowledged` or `withdrawn` is `state_conflict`. **Resuming a stalled
claim needs `evidence`** that another submission is safe: `holder_no_effect`
(from the holder's conversation), `destination_absent` with the delivery's
`effect_key`, or `destination_idempotent` with the `effect_key` and the
destination's `reference`; it is appended to the delivery. Without it, or with
another kind, the result is `state_conflict` and the delivery stays `stalled`
(WP17 ARCH-07). The session becomes
`working`. `data`: the delivery, the session and `current`: null, except on a
replay, where it is `{"consumption", "claim_epoch", "holder"}` of the delivery
now, next to the historical receipt.

**`work.finish`** (grant `work`). `request` must name a work request assigned
to the caller's session (else `not_found`); its obligation must be `open`
(else `state_conflict`). The delivery must be `leased` by the caller, or
`stalled` with the caller as the holder's session and `evidence` that
supports the outcome: `completed` needs `recovered_result`; `failed` needs
`holder_no_effect` or `destination_absent` with the `effect_key` (WP17
XV-16). `pending`, or `stalled` without such evidence, is `state_conflict`. One transaction
commits the reply (kind `reply`, `reply_to` the request, `outcome`, `work_ref`
copied from the request, `to` `[<requester>]`, subject null, one delivery),
closes the obligation with the outcome and the reply id, acknowledges the
request's delivery and appends `evidence`, when given, to it. The session
becomes `idle` when it holds no other claim.

**`work.cancel`** (grant `assign`; slice 1 supports only `force: true`). The
request must be one the caller requested, **or the caller must be the
project's current lead** (a successor lead disposes of work its departed
predecessor requested); anyone else is `not_found`. Its obligation must be
`open` (else `state_conflict`). Allowed only when the assignee session is
`gone`, `left` or `retired`, or the delivery is `stalled`; otherwise
`state_conflict`. In one transaction: the obligation becomes `cancelled`, the
delivery `withdrawn`, and `external_effect` `unknown` when the delivery had
been begun (else null). `effects`: `obligation` (`<request>/<assignee>`), then
`delivery`, each `applied`. The obligation keeps its original `requester`
and assignee, whoever cancels. A withdrawn delivery can never be begun,
finished, reconciled or cancelled again (`state_conflict`).

**Only `work finish` discharges**, apart from a forced cancel. A discussion
reply, a read, an acknowledgement, a handover or a finish of another request
never closes an obligation; an obligation never expires.

**`work.read`.** `view=requested`: obligations whose requester is the caller,
and, for the project's current lead, also every obligation of the project
whose requester session is no longer live (work a departed lead requested),
each with its original `requester`; `view=assigned`: whose assignee is the
caller's session. Ordered by request
sequence. `scope`: origin, project, session.

## Roster

**Eligibility** of a session for work, every reason that applies, in this
order:

| Reason | When |
|---|---|
| `lease_expired` | the session is `gone` |
| `wake_not_ready` | its readiness is fresh and `not_ready` |
| `wake_stale` | it has a readiness observation that is not fresh |
| `wake_unknown` | it has never reported readiness |
| `seat_paused` | it is bound to a seat whose hold is set |
| `no_capacity` | its role's `capacity` minus its `open` obligations is 0 or less |
| `requirement_unmet` | its role lacks the `work` grant, or a roster filter (`machine`, `provider`, `capability`) does not match its agent |

**`project.roster`** (grant `roster`; `role` not in the policy is
`not_found`). Candidates are the project's sessions in that role that are
`idle`, `working` or `gone`. `eligible` lists those with no reason, ordered by
open obligations (fewest first), then `idle_since` (earliest first; working
sessions after idle ones), then session id; `excluded` lists the others with
their reasons, by session id. `idle_since` is set when the presence becomes
`idle` (mint, a refresh from `working` to `idle`, the last claim released),
unchanged by an idle-to-idle refresh, and null while working. `available`
lists bare agents with an `available` join intent, one entry per agent (its
oldest such intent), by `waiting_since`, then agent id. `revision` is the store
generation and `observed_at` the server time. An empty `eligible` adds warning
`no_eligible_candidate`. `scope`: origin, project.

## Stall alerts

The manager raises an alert as one message of kind `alert` from the system
sender (`{"kind": "system", "component": "manager"}`), `to` the project's
**lead** (the live session in the role `lead`), one delivery, with the `alert`
event (`rule`, `delivery`, `request`, `episode`). Holding `assign` does not
make a session a recipient. **No live lead:** the alert record is kept
undelivered (`manager/alerts` with `message` null); when a session is minted in
the lead role, **or a `gone` session in the lead role rejoins with
continuity** (WP18 FR-01; closes WP17 ARCH-09, D6-L-20, XV-33), every
undelivered alert whose episode is still open is published to it in that
transaction, so an episode is never consumed with zero recipients and a lead
returning from a lapse sees what was raised while it was away. One alert per rule
and delivery per episode; an episode ends when the delivery leaves the
condition, and the next episode's number is the previous one plus 1.

| Rule | Condition | Subject and body |
|---|---|---|
| `not_begun` | a work delivery still `pending` the stall window after its request, while the assignee is live | `Work not begun` / `Assigned work has not been begun within the stall window.` |
| `delivery_stalled` | a work delivery becomes `stalled` | `Stalled delivery` / `A work delivery stalled because its holder lost live authority. Let the assignee resume or finish it, reconcile it, or cancel the work.` |
| `handover_uncertain` | a delivery's handover becomes `handover_uncertain` | `Uncertain handover` / `A provider handover was not confirmed before its lease ended. Reconcile it with evidence.` |

`alert.request` is the work request's id when the delivery belongs to one,
else null. Alerts never assign, reassign or change any other record.

## Health

`health.live` answers `ok` with `{"process": "live"}` while the process
serves. `health.ready` answers `ok` with `{"store": "ready", "generation":
<store generation>}`; the server does not listen before the store is open and
the start-up rules are applied. Both have `scope` `{"origin": <origin>}`.

## CLI

**Grammar.** `agent-bus <command> [<subcommand>] [options] [--] [operands]`.
Options come after the command path, in any order, as `--name value` or
`--name=value`. An option before the command, an unknown command, an unknown
option or an option the command does not take is `usage_invalid`: with
operation `cli.unresolved` and command `agent-bus --help` when the command
path is not resolved, else the command's operation and command `agent-bus
<command path> --help`. The unknown token is never echoed. Global options:
`--json`, `--root <path>`, `--help`.

**Commands.** Options in the documented order; `[]` marks optional ones;
`F|-` is a file path or `-` for stdin.

| Command | Operation | Options |
|---|---|---|
| `agent-bus controller configure` | `controller.configure` | `--root P --hat H --origin URL --listen HOST:PORT` |
| `agent-bus controller run` | `controller.run` | `--root P` |
| `agent-bus install configure` | `install.configure` | `--origin URL --hat H --machine M --trust-root-file F [--operator-bearer-file F] [--connect HOST:PORT] [--terminal-program F] [--provider-program F] [--launch-account U] [--account-switch-program F]` |
| `agent-bus attach` | (none: the MCP stdio server, [below](#the-wake-channel-agent-bus-attach)) | `--launch-id L --conversation C` |
| `agent-bus identity issue` | `identity.issue` | `--max-registrations N --expires-in-seconds S --secret-out F` |
| `agent-bus identity register` | `identity.register` | `--registration-secret-file F --provider P --model M [--capability C]...` |
| `agent-bus identity revoke` | `identity.revoke` | one of `--agent A`, `--registration-key K` |
| `agent-bus governance plan` | `governance.plan` | `--export-file F` |
| `agent-bus governance publish` | `governance.publish` | `--export-file F --digest D --expected-revision N` |
| `agent-bus project configure` | `project.configure` | `--project P` and one of `--create`, `--approve-intent J` |
| `agent-bus session join` | `session.join` | `--conversation C [--project P --role R [--from-intent J]] [--launch-id L]` |
| `agent-bus governance acknowledge` | `governance.acknowledge` | `--conversation C --intent J --digest D [--channel-nonce N]` |
| `agent-bus session refresh` | `session.refresh` | `--conversation C [--presence idle\|working]` |
| `agent-bus session leave` | `session.leave` | `--conversation C` |
| `agent-bus session status` | `session.status` | `--project P [--conversation C] [--session S] [--include-departed]` |
| `agent-bus session remove` | `session.remove` | `[--conversation C] --session S` and one of `--dry-run`, `--confirm` |
| `agent-bus seat configure` | `seat.configure` | `--seat S --project P --role R --machine M --backend B --provider V [--workspace W] [--remove]` |
| `agent-bus start` | `seat.start` | `--seat S` and one of `--new`, `--resume` |
| `agent-bus seat report` | `seat.report` | `--seat S --launch-id L --hold-epoch N [--dispatch D] [--process P]` |
| `agent-bus seat pause` | `seat.pause` | `--seat S [--release]` |
| `agent-bus seat status` | `seat.status` | `--seat S [--conversation C]` |
| `agent-bus message send` | `message.send` | `--conversation C --kind K --to A [--to A]... [--subject T] --body-file F\|-` |
| `agent-bus message reply` | `message.reply` | `--conversation C --reply-to M --body-file F\|-` |
| `agent-bus message read` | `message.read` | `--conversation C [--kind K] [--limit N] [--after SEQ] [--wait SECONDS]` |
| `agent-bus message ack` | `message.ack` | `--conversation C [--delivery D]... [--cursor N]` |
| `agent-bus message plan` | `message.plan` | `--conversation C --intent I` |
| `agent-bus message delivery` | `message.delivery` | `[--conversation C] --message M` |
| `agent-bus message reconcile` | `message.reconcile` | `--conversation C --delivery D --facet F --outcome O --evidence K [--effect-key E] [--reference R] [--note-file F]` |
| `agent-bus work assign` | `work.assign` | `--conversation C --assignee S --subject T --body-file F\|- [--work-ref R]` |
| `agent-bus work begin` | `work.begin` | `--conversation C --delivery D [--evidence K [--effect-key E] [--reference R] [--note-file F]]` |
| `agent-bus work finish` | `work.finish` | `--conversation C --request M --outcome O --body-file F\|- [--evidence K]` |
| `agent-bus work cancel` | `work.cancel` | `--conversation C --request M --force` |
| `agent-bus work read` | `work.read` | `--conversation C --view requested\|assigned` |
| `agent-bus project roster` | `project.roster` | `--conversation C --role R [--machine M] [--provider P] [--capability C]` |

`health.live`, `health.ready`, `observation.report`, `wake.handover_claim`
and `wake.handover_confirm` have no CLI command: the health reads serve probes
and the service manager, and the others are the wake channel's own writes.

Every keyed command also takes the write controls `--retry-key-file F|-`,
`--attempt A` and `--discard`; every command takes `--json`. Each option maps
to the request member of the same name with hyphens as underscores (`--to`
repeated builds `to`, `--body-file` supplies `body`, `--delivery` repeated
builds `deliveries`, `--wait` is `wait_seconds`, `--include-departed` is
`include_departed=true`, `--effect-key`, `--reference` and `--note-file` fill `evidence`;
`--channel-nonce` is the one local option, never sent; see the wake channel).
At most one option may read stdin: two `-` values are `usage_invalid`.

**Which bearer.** A command with `--conversation C` uses the session bearer
stored for C (a conversation has at most one live session), or, for
`governance acknowledge`, the base bearer. **`session join`** uses the session
bearer stored for C when the store holds one (the gone session's own bearer is
the conversation's proof of continuity, [Join flow](#join-flow)), else the
base bearer. When the stored session bearer answers `not_member` or
`unauthenticated` (that session left, was retired, or its bearer was already
rotated), the CLI removes that stale session entry and sends the same join
once with the base bearer, under the same retry key (both bearers share the
join's retry scope, and the first answer wrote nothing); the result is that
second answer.

**Prospective secrets are durable before they are sent** (every command that
registers a new secret's hash: `identity issue`, `identity register`, `session
join`). Before the request is sent, the CLI publishes the new secret into the
bearer store as a **pending** entry keyed by the attempt reference, with its
`kind` (`registration`, `base` or `session`), conversation and scope, by the
same durable publication as the attempt record. `--attempt` reuses that entry,
so a lost first reply never leaves a committed hash whose secret is lost. On a
verified result the entry is promoted in one publication: `registration` to the
`--secret-out` file; `base` to the store's base entry; `session` gets the
intent id and stays pending until `governance acknowledge` mints the session,
or, for a `joined` result that carries a `session` (a rejoin with continuity),
replaces the conversation's session entry at once, and the old secret is
dropped. A later `session join` of the same conversation and scope reuses the
pending secret. `--discard` also removes the attempt's pending entry. A rejoin
whose reply was lost: `--attempt` is sent first with the stored old session
bearer and, if that answers `unauthenticated` (the rotation committed and
replaced it), once more with the base bearer, whose replay returns the saved
`joined` result; the CLI then promotes the pending secret.
`session join --launch-id` also reads the launch proof from the file that
`AGENT_BUS_LAUNCH_PROOF_FILE` names (the launched child inherits that variable
from the terminal backend; the path is not secret, the file is owner-only),
and sends it as `launch_proof`; without the variable or the file it is
`credential_missing` and nothing is sent. A command without `--conversation`
uses the operator bearer; `identity register` uses
the registration secret file. A needed bearer that is not stored is
`credential_missing` (exit 2), with nothing sent.

**Output.** Under `--json` stdout holds exactly one envelope and a newline.
stderr is free human text: it may contain identifiers the bus minted (session,
message and delivery ids), never a bearer, a retry key or text the caller
supplied (bodies, subjects, paths, unknown tokens). For a server operation the
envelope is the server's, unchanged, including a 401 or 403 envelope (never
rewrapped), except the `attempt` rules below. The CLI accepts a reply as an
envelope when it validates against `urn:agent-bus:contract:envelope:1` and
names the operation sent; the per-operation code lists bind the server, not
the CLI's acceptance. **A success settles only when it is usable** (WP17
XV-17): an `ok` or `unchanged` reply must also carry the HTTP status the
route table states and every member the operation's result schema requires,
with the stated types (members it does not know are allowed, so a later
additive field never breaks an older client). An `ok` that fails this is
treated as a reply that is not a valid envelope: for a write, `outcome_unknown`
with the attempt kept; for a read, `response_invalid`. Exit code: 0 for `ok` and `unchanged`, 2 for `refused`,
3 for `uncertain`, 1 only when stdout cannot be written.

**Attempts** (every keyed command). Before sending, the CLI writes an attempt
record (`urn:agent-bus:contract:local.attempt:1`) to
`$XDG_STATE_HOME/agent-bus/attempts/<attempt>.json` by durable publication:
write a temporary file in that directory (mode 0600), flush it, rename it into
place, flush the directory. Only then is the request sent. The record holds the
attempt reference (10 lowercase letters and digits), the retry key (32 random
bytes, base64url, unless `--retry-key-file` supplied one), the full intent
(method, path and body, including a body read from stdin) and `intent_sha256`,
the SHA-256 of the RFC 8785 form of `[<operation>, <normalized body>]`, the
same value the server computes, and the `scope` it was made under: origin,
conversation reference and, for a session-bearer command, the `project` and
`session` of the conversation's session entry at that moment (both null for
base, operator and registration commands). Its `state` is `recorded` when first written,
`sent` once the request's last byte is written (republished durably), then
`unknown` or `pending_reconciliation` as below; the file is removed when the
attempt settles or is discarded.

| The first send's outcome | Result | Attempt record |
|---|---|---|
| A complete `ok`, `unchanged` or `refused` envelope | that envelope | removed (settled) |
| A complete `uncertain` envelope | that envelope plus `attempt`, command `agent-bus <command path> --attempt <attempt>` | kept, `unknown` |
| Sent, then the reply was lost, timed out, redirected, over 4194304 bytes, not a valid envelope, or a 4xx/5xx without one | `outcome_unknown` (exit 3) with `attempt` and that command; `data` null, except `session remove` (below) | kept, `unknown` |
| Interrupted (SIGINT or SIGTERM) before any byte was sent | `interrupted` (exit 2) | removed |
| Could not connect, before any byte was sent | `bus_unreachable` (exit 3) | removed |

`<command> --attempt A` resends the retained intent with the retained key; it
takes no other option except `--json` and `--discard` (another option, or an
unknown reference, is `usage_invalid` with the command's help command).
**Membership binding.** Before resending a session-bearer attempt, the CLI
checks that the conversation's current session entry has the attempt's
`project` and `session`. A rejoin with continuity keeps both, so its retry
goes ahead. Any other session (a new membership after a leave, removal or
retirement, in this project or another) is `not_member` (exit 2) with `data`
`{"reason": "membership_changed"}`, `attempt`, and command `agent-bus
<command path> --attempt <attempt> --discard`; nothing is sent, so a lost
request is never executed, and a saved receipt never released, under another
membership. The server's session-id retry scope enforces the second half
independently.
`--attempt` with `--retry-key-file` is `usage_invalid`. A result that is `ok`
settles the attempt. Any other result keeps it (`pending_reconciliation`):
the envelope gets `attempt` and command `agent-bus <command path> --attempt
<attempt>`, with the code's catalogue text unchanged. `--attempt A --discard`
removes the record and returns `ok` with `data` `{"attempt": A, "effects":
[{"kind": "attempt", "target": A, "result": "applied"}]}`; nothing is sent.

**Retry-key files.** `--retry-key-file F` reads the key from F, which must be
a regular file of mode 0600 owned by the caller (else `unsafe_location`,
`data.role` `retry_key_file`), or from stdin with `-`.

**Destructive commands.** `session remove` needs `--dry-run` or `--confirm`;
with neither it is `confirmation_required` and sends nothing. `--dry-run`
sends the dry run. `--confirm` first sends the dry run (unkeyed), writes the
preview to stderr, then sends the keyed removal with `expected_effects_sha256`
set to the preview's digest, so it removes exactly what was previewed or
nothing (`approval_stale`). When the keyed removal's reply
is lost, the CLI reads `session status` for the target with
`include_departed=true` to verify what it can: when the session is `retired`,
`session_record` is `applied` and `addressed_mail` `kept` (the record that owns
the mail exists); `access` and every `work_claim` stay `unknown`, because one
session cannot test another's bearer or claims; when the read fails or shows
the session live, every entry is `unknown`. The result is `outcome_unknown`,
exit 3, with `data.effects` in preview order.

**Reads after a transport failure** keep their own code: a redirect is
`redirect_refused` (2), a reply over 4194304 bytes is `response_too_large`
(2), a reply that is not a valid envelope (including a 4xx or 5xx without one)
is `response_invalid` (3), a failed connection is `bus_unreachable` (3).

**Local files.** Client configuration
(`$XDG_CONFIG_HOME/agent-bus/client.json`,
`urn:agent-bus:contract:local.client-config:1`) and the bearer store
(`$XDG_CONFIG_HOME/agent-bus/bearers.json`,
`urn:agent-bus:contract:local.bearer-store:1`) live in a directory of mode
0700 with files of mode 0600; any other mode is `unsafe_location` with
`data.role` `config` or `bearer_store`. The attempts directory has the same
rule (`attempts`). `install configure` writes `terminal_program` `tmux` and
`provider_program` `claude` when not given, `account_switch_program` `sudo`
and `launch_account` null; a bare name is looked up on `PATH` when used.

**Connection.** The CLI dials `connect` (or the origin's host and port when
`connect` is null) and verifies TLS against `trust_root_file` only, with the
origin's host name. A failure is `insecure_endpoint` (2) and no HTTP request is
sent. **A bearer stays bound to where it was provisioned:** the bearer store
records the `origin`, `hat` and `trust_root_sha256` (the SHA-256 of the
trust-root file) its credentials were provisioned under, and before any
request that carries a stored bearer the CLI checks that the client
configuration's origin, hat and trust-root file still match them. Any
difference is `insecure_endpoint` (2) before dialing, so a configuration
change, such as a new trust root at the same host name, never offers an
existing bearer to another receiver; re-provisioning is the operator's. **Proxy settings are ignored**: `HTTPS_PROXY`, `HTTP_PROXY`, `ALL_PROXY`
(any case) and system proxy configuration never route a request.

**`--root P`** on a client command reads the connection from the bus root's
endpoint file `P/endpoint.json` (`urn:agent-bus:contract:local.endpoint:1`):
origin, trust root, and `listen` as the address to dial. It never opens the
store. A path with no endpoint file is `root_not_found` (2) with
`scope.root_sha256`, the SHA-256 of the path as given: an unverified path is
never echoed, so a secret pasted there is never printed (WP17 XV-21). **The bearer stays bound to where it was provisioned:** before
sending, the CLI checks that the endpoint file's `origin` equals the bearer
store's `origin` and the client configuration's, its `hat` equals the client
configuration's `hat`, and its trust root file has the same SHA-256 as the
configured `trust_root_file`. Any difference is `insecure_endpoint` (2) and no
request is sent, so `--root` selects only how to reach the bus the credential
belongs to, never which bus receives it.

**`agent-bus start`.** **The credential boundary** (WP17 ARCH-01, XV-02):
slice 1 supports one Linux launch path. The launched provider runs as the
configured **launch account**, a separate OS account on the seat's machine
whose own `$XDG_CONFIG_HOME` holds only that agent's client configuration and
bearer store (its base credential; its sessions once joined). The launcher's
account, which holds the operator bearer, never shares a bearer store, a
process environment or a file with the child: the launcher reaches the launch
account only through `account_switch_program` (`sudo -n -u <launch_account>
--`, which must not prompt), and hands the launch proof over that program's
stdin.

**Host prerequisites** (WP18 FR-02). A headless start works only on a seat
machine that already has all four of these. Creating them changes OS accounts
and privilege rules, so it is a host decision for the program owner, never a
step `agent-bus` takes:

- **P1, a launch account:** a second OS account on the seat's machine,
  `<launch_account>`, distinct from the operator's account, with its own home
  and `$XDG_CONFIG_HOME`, and the `agent-bus` binary on its `PATH`;
- **P2, a non-prompting account switch:** a rule for the default
  `account_switch_program` (a sudoers rule for `sudo`) that lets the
  operator's account run, as `<launch_account>` and without a password,
  **one command only: `<absolute path of agent-bus> launch-child`** (WP18
  round 2). Every launch-account action goes through it, so the rule never
  names the terminal or provider program: `launch-child` (dispatch),
  `launch-child --check` (the pre-reservation check), `launch-child --probe
  --launch-id <id>` (the `has-session` probe), `launch-child --attach
  --launch-id <id>` (attaches the operator's terminal to that launch's
  terminal session, the only way to reach the provider's channel consent
  prompt) and `launch-child --sign-in` (runs the provider interactively as
  the launch account so the operator can sign it in, P3). `--attach` and
  `--sign-in` are interactive and refuse to run without a terminal on stdin;
  `--attach` accepts only a launch id whose session the launch account
  owns;
- **P3, a provider login for the launch account:** the provider keeps its
  authentication under the launch account's own home, which the operator's
  login does not cover, so the provider must have been signed in once as
  `<launch_account>`;
- **P4, a usable workspace:** the seat's `workspace` is a directory that
  `<launch_account>` can enter, read and write.

The launch account's client configuration names its terminal and provider
programs. The start checks every prerequisite before it reserves anything
(steps 1 and 2), and each missing one is refused with its own catalogued code,
so a missing login never surfaces later as a misleading consent choice at the
join deadline.

1. `launch_account` must be set and differ from the invoking account, else
   `unsafe_location` with `data` `{"role": "launch_account"}`, and nothing is
   sent. The `account_switch_program` must exist and be executable, else
   `prerequisite_missing` with `data` `{"program": "account_switch",
   "minimum": null}`, and nothing is sent.
2. **Pre-reservation check.** Read `seat.status` for the seat (unkeyed).
   - **A failed lookup is a `seat.start` result** (WP18 round 2): a refusal
     (`not_found`, `forbidden`, `session_expired` and the rest) or a
     transport failure is written with `operation` `seat.start` and the read's
     own `status`, `code`, `message`, `data` and `next_step`, so the result
     always validates as a `start` result; nothing is sent after it.
   - **Nothing to probe:** when the seat view shows the start cannot reserve
     (`workspace` null, `hold` set, or a state other than `vacant`), the
     check is skipped and `seat.start` is sent at once (step 3), so its own
     refusal is returned unchanged: the workspace `choice_required` with the
     executable `seat configure` command, `operator_stopped`, `busy` or
     `could_not_check` ([Seats](#seats)). A null workspace is never probed.
   - Otherwise run, through the account switch, `<account_switch_program> -n
     -u <launch_account> -- <absolute path of agent-bus> launch-child --check
     --workspace <workspace>`. `launch-child --check` (internal, no envelope)
     runs as the launch account, reserves and writes nothing, and prints one
     line of JSON, `{"missing": null | "terminal" | "provider" |
     "probe" | "provider_login" | "workspace"}`, the first missing item in
     that order: its own `terminal_program` and `provider_program` exist and
     are executable; **the probe works**: it runs the terminal program's
     `has-session -t ab-check-<random>` exactly as `launch-child --probe`
     would, and an exit other than 1 (no such session) is `probe`; the
     provider adapter's **login probe** reports the account signed in (a
     fixed, non-interactive provider command owned by the adapter; its exact
     form is pinned with the provider version, open item OI-59); the
     workspace is a directory the account can enter, read and write. Because
     the dispatch, the probe, the attach and the sign-in all run through the
     same `launch-child` rule, a switch that runs `--check` also permits the
     later probe. The CLI maps the result, and nothing is reserved:
   - an account switch that fails, prompts, or prints no such line (P1 or
     P2 missing): `prerequisite_missing`, `data` `{"program":
     "account_switch", "minimum": null}`;
   - `terminal` or `provider`: `prerequisite_missing`, `data` `{"program":
     "terminal" | "provider", "minimum": null}` (slice 1 checks presence
     only);
   - `probe`: `prerequisite_missing`, `data` `{"program": "terminal",
     "minimum": null}` (the terminal program is present but cannot answer
     its probe as the launch account);
   - `provider_login` (P3): `choice_required` (WP18 round 2), `data` `{"seat":
     <id>, "choices": [{1, "Operator signs the provider in as the launch
     account, in a terminal, then retries the start",
     "<account_switch_program> -u <launch_account> -- <absolute path of
     agent-bus> launch-child --sign-in", operator}, {2, "Wait", null,
     agent}]}`: the recovery is an operator action, so it gets the code whose
     catalogued next step runs a numbered command, not the install text;
   - `workspace` (P4): `unsafe_location`, `data` `{"role": "workspace",
     "path": <workspace>}`. **The two codes stay distinct on purpose**: an
     unusable workspace is a path to repair (`unsafe_location`, "Repair or
     move data.path"), a missing login is an operator decision
     (`choice_required`), and a missing program is an install
     (`prerequisite_missing`).

   The check runs on a first run only; `--attempt` after a reservation goes
   straight to the dispatch fence.
3. Generate the launch proof and publish it durably, like the attempt
   record, to the launcher's own `$XDG_STATE_HOME/agent-bus/launches/<attempt>.proof`
   (mode 0600, in a directory under the attempts directory's rule); `--attempt`
   reuses the same file, and it is removed when the attempt settles or is
   discarded. Send `seat.start` (keyed) with the proof's SHA-256. Any result other than a reservation, or `busy`
   for this attempt's own reservation (below), is written out as is.
4. Republish the attempt record durably with `dispatch` `{"launch_id": <id>,
   "state": "dispatching"}` **before** dispatching, then dispatch through the
   account switch: `<account_switch_program> -n -u <launch_account> --
   <absolute path of agent-bus> launch-child --launch-id <id> --conversation
   <ref> --workspace <workspace> --title <title>`, writing the launch proof to
   its stdin and closing it. `launch-child` (internal, no envelope) runs as the
   launch account: it publishes the proof durably to that account's own
   `$XDG_STATE_HOME/agent-bus/launches/<launch id>.proof` (mode 0600), writes
   the wake configuration file there (owner-only,
   `urn:agent-bus:contract:local.wake-config:1`), runs the launch account's
   `terminal_program` `new-session` ([Terminal backend](#terminal-backend))
   and exits with its exit code. The attempt is republished with `state`
   `dispatched` once it exits. A launch is dispatched at most
   once per attempt, and only by the attempt whose key reserved it.
5. When `new-session` exits, run the probe and send one `seat.report` with
   `dispatch` `completed` (exit 0) or `abandoned` (otherwise) and that
   probe's `process`, with the seat's current hold epoch.
6. Poll `seat.status` each second. When the seat is `ready`, write `ok` with
   `data` `{"seat": <seat view>, "launch": <its reservation>, "current":
   null}`. When it becomes `uncertain` or `vacant` instead, write
   `could_not_check` with `data.seat` and command `agent-bus seat status
   --seat <id>`; when `paused`, `operator_stopped` as in [Seats](#seats).
   **A provider waiting for a human** (WP17 D6-L-13): when the seat became
   `uncertain` at its join deadline with `dispatch` `completed`, `process`
   `alive` and no join at all under the launch id (the provider is at its
   development-channel consent prompt, which the bus never answers), write
   `choice_required` with `data` `{"seat": <id>, "choices": [{1, "Operator
   answers the provider's channel consent prompt in the launched terminal",
   "<account_switch_program> -u <launch_account> -- <absolute path of
   agent-bus> launch-child --attach --launch-id <launch id>", operator}, {2, "Wait", null, agent}]}`. Slice 1 therefore
   claims an **attended** launch: a start from SSH or a scheduler with nobody
   at the terminal ends with this choice, never with a silent wait or a
   readiness claim.

**The dispatch fence** (WP17 XV-10). Immediately before any dispatch (step 4,
first run or retry), the CLI reads `seat.status` and dispatches only when the
seat is `starting` under this attempt's launch id with no hold and the hold
epoch the reservation was made under. A hold, or a changed epoch, is
`operator_stopped` (exit 2) with command `agent-bus seat pause --seat <id>
--release` and the attempt kept; another launch, another state or a failed
read is `could_not_check`; neither dispatches.

`agent-bus start --attempt A` after a lost reply: the CLI dispatches only when
the replay is `busy` with `own_reservation: true` (this attempt's key reserved
the launch) **and** the attempt record has no `dispatch`, and the fence
passes. Then it dispatches
now (step 4) and continues, and the final `ok` carries `replayed: true`. With
`dispatch` present (`dispatching` or `dispatched`) it never dispatches again
and only polls (step 6): a dispatch that may have run is never repeated. With
`own_reservation: false` the launch belongs to another start: the CLI writes
the `busy` envelope with `attempt` (exit 2) and dispatches nothing, whatever
its own record says.

## The wake channel: agent-bus attach

`agent-bus attach --launch-id L --conversation C` is started by the provider
for one conversation, from the wake configuration the launcher wrote. Its
stdin and stdout are the MCP stdio transport (JSON-RPC 2.0, one message per
line), so it writes **no envelope**; diagnostics go to stderr. It runs as the
launch account and uses that account's own bearer store and client
configuration, never the launcher's.

1. **MCP handshake.** To `initialize` it answers `{"protocolVersion":
   "2025-06-18", "capabilities": {"experimental": {"claude/channel": {}}},
   "serverInfo": {"name": "agent-bus", "version": <release>}}`; it accepts
   `notifications/initialized` and `ping`; `tools/list` answers `{"tools":
   []}` (slice 1 has no tools).
2. **Launch, reconnect or rejoin** (WP17 ARCH-03, XV-12), chosen by local
   state for `C`, because a provider may restart attach alone at any time and
   the launch proof is deleted once the start succeeds:
   - **Reconnect:** the bearer store holds a session entry for `C`. Attach
     sends `session.refresh` (no presence) with it. `ok`: the session is
     live; attach skips the join and the instructions, and continues at step 3
     when the channel confirmation file for its launch holds a nonce (written
     at the first acknowledgement), else it reports no readiness, as for an
     unconfirmed channel. `session_expired`: **rejoin** with continuity, by
     the CLI's `session join` rule (the gone session's own bearer, the new
     secret pending first, installed on the verified `joined` result), then
     step 3 under the same confirmation. `not_member` or `unauthenticated`:
     the session ended; attach exits 2 and never redeems the launch again.
   - **Resume a first join:** no session entry, but a pending session secret
     for `C` (the first join was sent but not acknowledged): it re-sends that
     join under its retained attempt and continues with the notification
     below.
   - **First launch:** neither. It sends `session.join` with the launch id,
     conversation `C` and
   the launch proof read from the file `AGENT_BUS_LAUNCH_PROOF_FILE` names
   (base bearer), storing the prospective secret as a pending entry. It then
   generates a **channel nonce** (32 random bytes, base64url, held only in
   memory) and sends the provider one channel notification that carries
   everything the conversation needs, so it runs nothing it was not given:
   `{"jsonrpc": "2.0", "method": "notifications/claude/channel", "params":
   {"content": "agent-bus: your instructions as <role> in <project>
   follow. <the role's instructions, verbatim> Acknowledge them by running:
   agent-bus governance acknowledge --conversation <C> --intent <intent id>
   --digest <role digest> --channel-nonce <nonce>", "meta": {"intent":
   <intent id>, "digest": <role digest>, "channel_nonce": <nonce>}}}`. The
   conversation runs that command. `--channel-nonce` is local to the CLI and
   never sent: after an `ok` acknowledgement it writes the nonce, owner-only,
   to `$XDG_STATE_HOME/agent-bus/channel/<launch id>.confirm`. The attach
   process waits until the bearer store holds the session entry for `C`
   **and** that file holds its nonce. **That pair is the channel's
   confirmation**: the nonce exists only in the delivered notification, so an
   acknowledgement made any other way (an ordinary `governance acknowledge`
   while the channel drops notifications) mints the session but never
   certifies the channel (WP17 ARCH-04, XV-11). Until it
   arrives the attach process reports no readiness at all; a completed MCP
   handshake is never a readiness claim. A conversation whose channel was not
   enabled or not consented never acknowledges, the seat reaches its join
   deadline in `starting` and becomes `uncertain`, and `agent-bus start` ends
   `could_not_check`.
3. **Heartbeat** (only after step 2 confirmed the channel). Every `heartbeat_seconds` it sends `session.refresh` with no
   presence (keyed; the only heartbeat call with an Idempotency-Key) and
   `observation.report` of `wake_readiness` `ready` (no Idempotency-Key), with
   `interval_seconds` equal to `heartbeat_seconds`.
4. **Wake.** It long-polls `message.read` with `wait_seconds` 30, and while
   `more` is true it continues with `after` set to the last item's sequence, so
   a backlog of already-hinted deliveries never hides a newer one (WP17
   ARCH-10). When a read returns pending deliveries not yet hinted by this
   process, it first reads
   `seat.status` for its session's seat (when the session has one). **When the
   seat holds an operator hold, or that read fails, it sends nothing and
   reports nothing**: the deliveries stay `pending` and un-hinted, and the
   first read after the hold is released hints them. Otherwise it sends the
   provider one notification `{"jsonrpc": "2.0", "method":
   "notifications/claude/channel", "params": {"content": "agent-bus: new
   deliveries are pending; run agent-bus message read.", "meta":
   {"deliveries": [<delivery ids>]}}}` and reports `observation.report` of
   `wake_notification` `notified`. A hint changes no delivery; a restarted
   process may hint again. When a read returns only deliveries already hinted,
   or the hold suppressed the hint, the next read waits `heartbeat_seconds`
   first, so pending mail never turns the long poll into a busy loop.
5. It exits 0 when stdin closes, and 2 after a refused join (stderr says why).

## Terminal backend

The terminal lifecycle backend runs the launch account's configured
`terminal_program` (tmux compatible), always as the launch account and only
from `launch-child` (a dispatch; `--probe` through the account switch,
`<account_switch_program> -n -u <launch_account> -- <absolute path of
agent-bus> launch-child --probe --launch-id <id>`; `--attach` for the
operator), so the tmux server and every process in it belong to that account
and the switch rule names one command:

- **Dispatch:** `new-session -d -s ab-<launch id> -c <workspace> -n
  "<project> <role> @<machine> · <seat>" -e AGENT_BUS_LAUNCH_ID=<launch id> -e
  AGENT_BUS_ORIGIN=<origin> -e AGENT_BUS_LAUNCH_PROOF_FILE=<launch proof
  file> -- <provider_program> --session-id <conversation
  ref> --mcp-config <wake configuration file>
  --dangerously-load-development-channels server:agent-bus`. The last option
  is the provider's **channel enablement** for this conversation only: it lets
  the provider deliver the `agent-bus` server's channel notifications as turns.
  The provider then asks for the operator's **consent** in the terminal (its
  development-channel confirmation); the bus never answers that prompt. The
  provider gets no prompt argument: its first instructions arrive through the
  channel ([below](#the-wake-channel-agent-bus-attach)). Exit 0 means the
  dispatch completed; any other exit means abandoned.
- **Probe:** `has-session -t ab-<launch id>`, run by `launch-child --probe`,
  which exits with its code: exit 0 is `alive`, 1 is `absent`, anything else
  `unknown`. **A denied probe is `unknown`** (WP18 round 2): when the account
  switch refuses, prompts or fails to start `launch-child`, the process
  fact is `unknown`, never `absent`, so a denial can never release a
  reservation.
- **Attach (operator):** `launch-child --attach --launch-id <id>` runs
  `attach -t ab-<id>` as the launch account, for the consent prompt only.
- The wake configuration file is `{"mcpServers": {"agent-bus": {"command":
  <absolute path of agent-bus>, "args": ["attach", "--launch-id", <launch id>,
  "--conversation", <conversation ref>], "env": {}}}}`. The wake channel is
  attached to this conversation only, never through user-level settings.

## Local operations

**`controller configure`** (all four options required, else
`usage_invalid`). Creates the bus root directory with mode 0700 (an existing
directory must be empty and mode 0700, else `unsafe_location`, `data.role`
`root`), the store (`store.db`), a trust root (`trust-root.crt`), the server
certificate (`tls-server.crt`, key `tls-server.private`), the operator
credential, whose secret is written to `operator.bearer` (mode 0600), and the
**endpoint file** `endpoint.json` (mode 0600; hat, origin, listen and the
certificate paths). `data`: `root`, `hat`, `origin`, `listen`,
`trust_root_file`, `operator_bearer_file`, `endpoint_file` and `operator_id`.
The same options on a configured root are `unchanged`. Only `--listen`
different: `ok`, the endpoint file is updated, and the next `controller run`
listens there. A different hat or origin is `state_conflict`.

**`controller run`** (`--root` required). A path with no bus root is
`root_not_found` (`scope.root_sha256`). Another process holding the store is `busy`
(`retry_after_seconds`). The listen address comes from `endpoint.json`. The
store is reopened strictly: the meta record's `format_version` other than 1 is
`migration_required` with `data.from_version`; any record that fails its
family schema is `record_corrupt` with `data.bucket` and `data.family`. These
refusals exit 2 before listening. Then the start-up rules run and the server
listens. Logs go to stderr. On SIGTERM or SIGINT it stops accepting requests,
finishes open transactions, writes `ok` with `data.root` and exits 0.

**`install configure`** (`--origin`, `--hat`, `--machine`, `--trust-root-file`
required, else `usage_invalid`). Writes `client.json`; with
`--operator-bearer-file` copies that secret into the bearer store. A new
bearer store records the configuration's origin, hat and trust-root SHA-256;
an existing store keeps the values its credentials were provisioned under
(see Connection). The same content again is `unchanged`.

## Stored records

**File.** `<root>/store.db`, a bbolt database opened by the server alone.

**Buckets.** One top-level bucket per owner (`storage`, `identity`,
`governance`, `membership`, `messaging`, `manager`, `status`), and inside it
one nested bucket per family, named as in the schema file
`schemas/store/<bucket>-<family>.schema.json`.

**Values** are RFC 8785 canonical JSON objects. Records carry `schema_version`
1, `id`, `revision` (1 on create, + 1 on every write), `generation` (the store
generation of the transaction that last wrote it), `created_at`, `updated_at`
and `last_change`: `by` `command` with the operation name and the actor, or
`by` `rule` with the rule's name and actor null. The actor is the acting
session id; for a base-bearer write the base credential id; for the operator
its credential id; for a registration the registration key id. Index families
hold `{"schema_version": 1}` or `{"schema_version": 1, "target": <value>}`.

**Generation.** `storage/meta.generation` is advanced once by every committed
write transaction; every record written in it carries that value. A replay
writes only its reservation, in a transaction of its own.

**Keys.** Parts are joined with one zero byte; strings are UTF-8; integers are
8-byte big-endian unsigned; deadlines are Unix milliseconds.

| Family | Key parts | Record `id` |
|---|---|---|
| `storage/meta` | `meta` | `meta` |
| `storage/migrations` | sequence | sequence as text |
| `storage/retry_keys` | hex SHA-256 of the RFC 8785 form of `[<scope array>, <key>]` | the same hex |
| `identity/credentials` | credential id | credential id |
| `identity/credential_by_hash` | hash | (index: `target` credential id) |
| `identity/registration_keys` | registration key id | same |
| `governance/projects` | project | project |
| `governance/roles` | project, role | `<project>/<role>` |
| `governance/policies` | project, revision | `<project>/<revision>` |
| `governance/policy_current` | project | (index: `target` revision) |
| `governance/approvals` | approval id | same |
| `membership/agents` | agent id | same |
| `membership/join_intents` | intent id | same |
| `membership/sessions` | session id | same |
| `membership/session_by_conversation` | agent id, conversation ref, project, role | (index: `target` session id) |
| `membership/acknowledgements` | session id, `project` | `<session id>/project` |
| `membership/seats` | seat id | same |
| `membership/deadlines` | deadline, rule name, subject id | (index) |
| `messaging/messages` | sequence | message id |
| `messaging/message_ids` | message id | (index: `target` sequence) |
| `messaging/deliveries` | delivery id | same |
| `messaging/inbox` | recipient session id, sequence, delivery id | (index; present while consumption is not terminal) |
| `messaging/cursors` | session id | same |
| `messaging/obligations` | request id, assignee session id | `<request>/<assignee>` |
| `messaging/deadlines` | deadline, rule name, subject id | (index) |
| `manager/alerts` | rule, delivery id, episode | `<rule>/<delivery>/<episode>` |
| `status/observations` | source, subject | `<source>/<subject>`; source is a session id (`wake_readiness`, `wake_notification`) or `seat:<seat id>` (`seat_report`) |
| `status/counters` | name | same |

**Retry-key reservation records** keep `operation`, `intent_sha256`, `owner`,
`state` (`committed` or `in_progress`), `result` (`status`, `code`,
`http_status` and the original `data`), `committed_at` (the time the
reservation was first written, also for an in-progress one) and `replays`. The
raw key is never stored.

**Content hashes.** An observation's `content_sha256` is the SHA-256 of the
RFC 8785 form of the request body that produced it (for a seat report, the
`seat.report` body).

**Field rules.** A delivery's `claim` is set by `work begin` and kept while it
is `stalled`; its `handover_lease` is set by a claim and null again once the
handover is confirmed or the lease ends; `external_effect` is set only by a
forced cancel. A seat's `conversation_ref` is set when a session binds through
the launch and kept after the seat becomes `vacant`. Every lease renewal
replaces the session's `membership/deadlines` entry in the same transaction,
so exactly one `session_lease` entry exists per live session.

## Not in slice 1

Built in later slices and not reachable in slice 1: programs and program
acknowledgements; policy republication and stale acknowledgements
(`acknowledgement_required`); workspace mapping in the join flow (a seat's
workspace is its only approved workspace in slice 1); `session offer` and
`session cancel`; cooperative `work cancel` and `work defer`; `seat.start`
with `mode: resume`; authentication lockouts; the inactivity stall rule; the
hosted-seat backend and the Codex adapter (`unsupported`); MCP tools on the
wake channel; streaming reads; store migrations, snapshots and restore.
