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
10. [Observations](#observations)
11. [Messages](#messages)
12. [Work](#work)
13. [Roster](#roster)
14. [Stall alerts](#stall-alerts)
15. [Health](#health)
16. [CLI](#cli)
17. [Plain session launch (`agent-bus claude`)](#plain-session-launch-agent-bus-claude)
18. [The wake channel: agent-bus attach](#the-wake-channel-agent-bus-attach)
19. [Local operations](#local-operations)
20. [Stored records](#stored-records)
21. [Not in slice 1](#not-in-slice-1)

## The envelope in slice 1

Every CLI result under `--json` and every HTTP response body uses
`urn:agent-bus:contract:envelope:1`:

- `status`, `code`, `message` and `next_step.text` always equal the code's
  catalogue row, verbatim: a placeholder in the catalogue text, such as
  `<attempt>` or `<command>`, stays as written, and the filled-in form is
  `next_step.command`. `next_step` is null exactly for `ok` and `unchanged`.
  `next_step.command` is null unless this file names a command for that
  operation and code. On `prerequisite_missing` from a seat start and from
  `seat.add`, `data.path`, when present, names a terminal program that was
  found but not run because someone else can write along its path, and
  `next_step.command` is then the `agent-bus install configure` command that
  names that path as the terminal program, given only when group write is all
  that keeps the program untrusted, no launch account is configured and the
  command fits 300 characters (D131).
- `data` holds the operation's result on `ok` and `unchanged`. On a refusal or
  an uncertain result it is null unless this file names members.
- `warnings` carries warning codes from `catalogue.json` with their fixed
  messages. A warning never changes the status. A warning may also carry
  `command` (D107): one complete `agent-bus` command line of at most 300
  characters with no placeholder. It is present only when exactly one next
  command exists, and is never null or empty. Only `acknowledgement_stale`
  carries one. The same code may repeat in one reply, once per subject.
- `exclusions` is always empty in slice 1.
- `scope` is present on **every `ok` or `unchanged` result of a GET**,
  including the health reads: `origin` always; `project` and `session` as
  each read states. Writes carry no `scope`.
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
| `session.join` | `POST /v1/session/join` | base (or the own bearer of an `away`, `gone` or rule-retired session, [Join flow](#join-flow)) | yes | 200 |
| `governance.acknowledge` | `POST /v1/governance/acknowledge` | base (join intent) or session (own scope) | yes | 200 |
| `session.refresh` | `POST /v1/session/refresh` | session | yes | 200 |
| `session.leave` | `POST /v1/session/leave` | session | yes | 200 |
| `session.status` | `GET /v1/session/status` | session or operator | | 200 |
| `session.remove` | `POST /v1/session/remove` | session (grant `remove`) or operator | yes, except a dry run | 200 |
| `observation.report` | `POST /v1/observation/report` | session (grant `observe`) | by `observation_id` | 200 |
| `message.send` | `POST /v1/message/send` | session (grant `send`) | yes | 201 |
| `message.reply` | `POST /v1/message/reply` | session (grant `respond`) | yes | 201 |
| `message.read` | `GET /v1/message/read` | session | | 200 |
| `message.ack` | `POST /v1/message/ack` | session | yes | 200 |
| `message.plan` | `GET /v1/message/plan` | session | | 200 |
| `message.delivery` | `GET /v1/message/delivery` | session or operator | | 200 |
| `message.reconcile` | `POST /v1/message/reconcile` | session (grant `reconcile`) | yes | 200 |
| `work.assign` | `POST /v1/work/assign` | session (grant `assign`) | yes | 201 |
| `work.defer` | `POST /v1/work/defer` | session (grant `work`) | yes | 200 |
| `work.begin` | `POST /v1/work/begin` | session (grant `work`) | yes | 200 |
| `work.finish` | `POST /v1/work/finish` | session (grant `work`) | yes | 201 |
| `work.cancel` | `POST /v1/work/cancel` | session (grant `assign`; current requester or current lead) | yes | 200 |
| `work.read` | `GET /v1/work/read` | session | | 200 |
| `capacity.request` | `POST /v1/capacity/request` | session (grant `send`) | yes | 200 |
| `capacity.read` | `GET /v1/capacity/read` | session | | 200 |
| `commitment.create` | `POST /v1/commitment/create` | session or operator | yes | 201 |
| `commitment.read` | `GET /v1/commitment/read` | session or operator |  | 200 |
| `commitment.keep` | `POST /v1/commitment/keep` | session | yes | 200 |
| `commitment.withdraw` | `POST /v1/commitment/withdraw` | session or operator | yes | 200 |
| `commitment.pause` | `POST /v1/commitment/pause` | operator | yes | 200 |
| `commitment.resume` | `POST /v1/commitment/resume` | operator | yes | 200 |
| `wait.declare` | `POST /v1/wait/declare` | session or operator | yes | 201 |
| `wait.renew` | `POST /v1/wait/renew` | session or operator | yes | 200 |
| `wait.clear` | `POST /v1/wait/clear` | session or operator | yes | 200 |
| `event.report` | `POST /v1/event/report` | session | yes | 200 |
| `wait.list` | `GET /v1/wait/list` | session or operator |  | 200 |
| `project.roster` | `GET /v1/project/roster` | session (grant `roster`) or operator (requires `project`) | | 200 |
| `identity.renew` | `POST /v1/identity/renew` | base or session (own credential) | yes | 200 |
| `identity.list` | `GET /v1/identity/list` | operator |  | 200 |
| `governance.inspect` | `GET /v1/governance/inspect` | session (own scope) or operator |  | 200 |
| `governance.status` | `GET /v1/governance/status` | project member or operator |  | 200 |
| `program.configure` | `POST /v1/program/configure` | operator | yes | 200 |
| `program.status` | `GET /v1/program/status` | program member or operator |  | 200 |
| `program.read` | `GET /v1/program/read` | session | | 200 |
| `session.offer` | `POST /v1/session/offer` | operator or current lead of the target project | yes | 200 |
| `session.cancel` | `POST /v1/session/cancel` | base (own intent) | yes | 200 |
| `join.choices` | `GET /v1/join/choices` | base (or the session's own bearer, as `session.join`) | | 200 |
| `signal.issue` | `POST /v1/signal/issue` | operator | yes | 201 |
| `signal.revoke` | `POST /v1/signal/revoke` | operator | yes | 200 |
| `signal.emit` | `POST /v1/signal/emit` | producer, from the controller's own host only ([External signals](#external-signals-d128)) | no | 200 |
| `signal.status` | `GET /v1/signal/status` | operator |  | 200 |
| `project.limits` | `GET /v1/project/limits` | operator |  | 200 |

- **Bearers.** Five kinds, each an opaque secret the client generated and of
  which the server stores only the SHA-256: the **operator** bearer (written by
  `controller configure`), a **registration secret** (registered by its hash
  with `identity.issue`), a **base** bearer (one per agent, registered with
  `identity.register`) and a **session** bearer (one per session incarnation,
  registered with `session.join`), and a **producer** bearer (registered with
  `signal.issue`, accepted by `signal.emit` only,
  [External signals](#external-signals-d128)). A **session route** is one whose bearer
  kind includes `session`; `session.join` is not one (it takes the bearer
  of an `away`, `gone` or rule-retired session only as proof of continuity).
- **Grants** come from the session's role in the published policy: `send`,
  `respond`, `assign`, `roster`, `remove`, `work`, `observe`, `wake`,
  `reconcile`. The operator bearer holds the operator capability and no
  session grant. A **current lead** is a live,
  unexpired session in that project whose stored role is `lead` while
  `lead` is in the project's current published policy.
- **Media type.** Every POST carries `Content-Type: application/json`
  ([pipeline](#the-request-pipeline) step 1). The server never redirects.
  Every response carries the envelope and `Content-Type: application/json`,
  optionally with `charset=utf-8`.

On every authenticated route, the server checks lockout before verifying the
credential. It keys the counter by a bounded subject hash of the peer observed
on the accepted connection and the route's class, stable across fresh
connections and independent of the bearer and request headers. The class
comes from the accepted bearer kinds. The `operator` class accepts only
operator bearers, `agent` accepts base and/or session bearers, `shared`
accepts operator and at least one agent kind, `registration` accepts
only registration secrets, and `producer` accepts only producer bearers. `project.roster` belongs to the shared class.
The 15-minute counting window starts at the first counted failure. Five
counted authentication failures in that window lock the peer out of that
class for 15 minutes. Every credential presented to a locked class gets
the same opaque `busy` answer, with HTTP `Retry-After` equal to
`retry_after_seconds`. Other classes, other peers and unauthenticated
health reads are unaffected.

Missing, malformed and unknown credentials count. A known but unusable
credential is refused with the same opaque `unauthenticated` response and
does not count. Successful authentication with a bearer of an accepted kind
clears the class's counter even if a later check refuses the request. For
`session.join` with a session bearer, the `away`, `gone` or rule-retired
session must first be accepted as continuity proof. A bearer rejected by that check, including
one whose session is retired during the request, clears nothing. A valid
bearer that fails the kind check clears nothing. `session_expired` and
other refusals do not count.

A never-valid bearer from a misbehaving local agent can still lock its host
out of agent routes for 15 minutes, and out of shared routes if it fails there.
Operator-only routes stay open when those failures occur in other classes.
The read-view routes `controller.status` and POST `controller.snapshot`
write the counter after the read, so concurrent requests from one peer can
exceed five counted failures in a window.

## The request pipeline

Every request passes these checks in order; the first failure answers.

1. **Route, method and media type.** An unknown path is `not_found` (404) with operation
   `http.unresolved` and `data` null; the path is never echoed. A known path
   with another method is `method_not_allowed` (405) with an `Allow` header
   and the route's own operation. Then a POST whose `Content-Type` header
   is missing, or names a media type other than `application/json`, is
   `request_invalid` (400) with `data`
   `{"header": "Content-Type", "reason": "content_type"}`, before the size
   check, authentication and any decoding (OI-46). The media type compares
   case-insensitively; parameters are allowed, except a `charset` other than
   `utf-8`, which is the same refusal. A GET's `Content-Type` is not examined.
2. **Size.** A POST body over 262144 bytes, or a request target (path and
   query) over 8192 bytes, is `request_too_large` (413) with
   `data.limit_bytes` (262144 or 8192), before any decoding.
3. **Authentication and bearer kind.**
   - **3a. Bearer.** A missing, malformed, unknown or unusable bearer is
     `unauthenticated` (401, `WWW-Authenticate: Bearer`). The registration
     route gives the same refusal for any other kind of bearer. A registration
     secret authenticates while its key is active and unexpired, even when
     its registrations are used up.
   - **3b. Bearer kind (OI-27).** A valid bearer of a kind the route does not
     accept is `forbidden` (403) with `data.capability` naming the kind needed:
     `operator` (operator routes), `session` (session routes), `base`
     (base routes), or `producer` (`signal.emit`). A producer bearer is of
     the wrong kind on every other route. A session bearer is of the session kind whatever its
     session's state, so this check comes first.
     `governance.acknowledge` accepts a base bearer for a join intent or a
     live session bearer for its own scope. A session bearer on an
     operator-only route is `forbidden` in every session state.
     `session.join` accepts a session bearer only as proof of continuity
     from an `away` or `gone` session, or from a `retired` one
     ([Join flow](#join-flow), D109); the bearer of a live or `left`
     session there is `forbidden`, with `data.capability` `base`. A `retired`
     session's join is decided by the resume rule in [Sessions](#sessions):
     it either proceeds as a continuity join or is refused `not_member` with
     `data.reason` `session_retired`, before the join flow's conversation
     checks.
     This check runs before decoding, so a wrong kind with an invalid body
     is `forbidden`.
   - **3c. Session state, on session routes only.** A session route is one
     whose bearer kind in the Transport table includes `session` (`session
     or operator` and live-session acknowledgement included). There, a
     session bearer of a `gone` session is
     `session_expired` (401, `WWW-Authenticate: Bearer`, command
     `agent-bus session join --conversation <C>`, with the session's own
     conversation reference), and of a `left` session is `not_member` (403).
     An `away` session's first request before `held_until` returns it in
     place and proceeds ([Sessions](#sessions), D109). A `retired` session
     whose `session join` would resume answers `session_expired` with the
     same command. One whose resume would be refused answers `not_member`
     with `data.reason` `session_retired`, the answer its join gets too.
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
     (`type`) or out of range, pattern or enumeration (`format`). In the
     same pass, an item of an array whose schema requires unique items that
     equals an earlier item of that array (JSON equality) is reason
     `duplicate_item`, at the pointer of the second occurrence (for example
     `/to/1`), never by value.
   - combinations: on a `session.join` without `launch_id`, `project` without
     `role` or the reverse is the missing one, reason `missing`;
     `launch_proof` without `launch_id` is pointer `/launch_id`, reason
     `missing`; a `session.remove` with `dry_run` false and no
     `expected_effects_sha256` is pointer `/expected_effects_sha256`, reason
     `missing`, and one with `dry_run` true and that member is the same
     pointer, reason `not_allowed`. A well-formed `launch_id` is never a
     decoding error, with or without `project`, `role`, `from_intent` or
     `launch_proof`: it is refused at step 7.

   **GET** queries are read as an object of strings and follow the member
   rules (no `schema_version`): an unknown parameter is `unknown_member` at
   `""`; a parameter given twice is `duplicate_member` at `/<name>`; a GET
   with a body is `request_invalid`, pointer `""`, reason `not_allowed`.
5. **Idempotency-Key header.** Required on keyed writes: missing is
   `request_invalid` with `data` `{"header": "Idempotency-Key", "reason":
   "missing"}`; not matching `^[A-Za-z0-9_-]{16,128}$` is reason `format`. On a
   non-keyed write (`governance.plan`, a `session.remove` dry run,
   `observation.report`, `signal.emit`) its presence is reason `not_allowed`.
6. **Retry-key registry** ([Retry keys](#retry-keys)).
7. **The operation's own checks**, in the order each section lists. For
   `session.join` the order starts with two rules, ahead of every scope rule:
   a present `launch_id` (the seam for the deferred launch package) is
   `unsupported` (422), `data` `{"pointer": "/launch_id", "supported": []}`
   ([Join flow](#join-flow)); then hash uniqueness for a launch-free join
   ([Identity operations](#identity-operations)), before the scope rules.
   Decoding, Idempotency-Key checks and the retry-key registry (steps 4–6)
   precede these checks. A join carrying a launch id that reaches step 7
   receives `unsupported` before any scope rule (A10, FR-018).

## Retry keys

One registry serves every keyed write. A reservation is keyed by the caller's
**scope** and the key. Each scope is a JSON array:

| Caller | Scope array |
|---|---|
| Session bearer | `["session", <session id>]`: one membership. A rejoin with continuity keeps the session id, so its retries share the scope; any later session of the conversation, in this project or another, is a new scope and never sees an earlier session's reservation |
| Base bearer, or the bearer of an `away`, `gone` or rule-retired session on `session.join` (every continuity join) | `["base", <agent id>, <conversation ref of the request or of the intent>]` |
| Operator bearer | `["operator", <operator credential id>]` |
| Base or session bearer on `identity.renew` | `["credential", <credential id>]` |
| Registration secret | `["registration", <registration key id>]` |

**The intent** is the operation name and the request body after
normalization: optional members that are absent take their stated defaults
(`subject`, `work_ref`, `evidence`, `cursor`, `presence`, `from_intent` and
`expected_effects_sha256` absent mean null; `remove` absent means false;
`dry_run` and `capabilities_declared` are required, so they are never absent
(WP17 XV-25)), `launch_proof` is replaced by its SHA-256 (so no reservation stores
the secret), and `to`, `deliveries` and `capabilities_declared` are sorted for
intent comparison. Project send decoding refuses literal repeats in `to`
with `request_invalid`, reason `duplicate_item`. A program send stores the
original `to` entries, including repeats, and creates one delivery per
distinct recipient. Normalization sorts those entries and keeps repeats.
Two intents are the same when the RFC 8785 forms of `[<operation>, <normalized
body>]` are equal. A program-send retry may reorder `to` entries and must keep
the same entries with the same counts. Retrying `[B, B]` as `[B]` changes the
intent and returns `retry_key_reused` (D90, agent-bus#176).

- No reservation: the operation runs. If it ends `ok` or `unchanged`, the
  reservation is written in the same transaction with that result, so an
  `unchanged` result replays as `unchanged`.
- A reservation for another operation, or the same operation with another
  intent: `retry_key_reused` (422). The retry operation makes no changes.
- The same operation and intent, committed: the caller is authorized again
  under the current state (bearer, membership, grants). If that fails, the
  current refusal is returned and the saved result is not disclosed. Otherwise
  the original status code, envelope and HTTP status are returned with
  `replayed: true`, plus the current-state members the operation names
  (`work.begin` `current`; `session.refresh`, and a `session.join` result
  that carries a session, the project's current `expiry`, D103). A replay
  writes only the reservation's replay count and renews no lease, with one
  exception (D112, FR-012). A replayed `session.refresh`, or a replayed
  `session.join` whose result carries a session, renews that session's lease
  when the session is the caller's own: it is live, its lease deadline has not
  passed, it is at the incarnation the saved result names and it belongs to
  the caller's agent. Under a session bearer the session must be the caller.
  Under the agent's base bearer, a join renews only the session of the
  conversation it names, and only while that session's active credential is
  the bearer the join presented. A replayed launch-channel confirmation never
  renews. The renewal never moves a deadline earlier.
- Slice 1 has no in-progress reservations: a reservation is written only
  together with its committed result.
- `observation.report` uses its `observation_id` as the key, in the same
  registry and the session scope, instead of the header.

These write guarantees apply to the retry operation itself. Authentication
may commit a lockout-counter clear, which advances the store generation.

**What a refusal writes.** A refused or uncertain result writes no
reservation and leaves its retry key free. An uncertain result makes no
domain changes. A refusal transaction can commit
the request-time lease expiry and retirement transitions due under
[Expiry, rules and timing](#expiry-rules-and-timing), with their deadline
updates and any resulting claim stalls. Those transitions include the stall
alerts that their claim stalls raise under [Stall alerts](#stall-alerts).
A `choice_required` refusal from `session.join` can return an offer to
`available` if the slot filled. From `governance.acknowledge` it can also
return an intent to `available` on slot loss, move it to `choosing_workspace`
or `awaiting_approval` with its presented digest cleared, or save a
replacement digest in `awaiting_acknowledgement`. These intent transitions
create no session and consume no approval. It writes no other domain changes.

## Expiry, rules and timing

Expiry values come from the settings file ([Admin settings](#admin-settings-d112)),
never from a governance export. An intent with no project scope uses the
file's defaults; where the file states no value, the production defaults are session lease 90 s, heartbeat
30 s, retirement 7 days, join intent 1800 s and work not begun 900 s, with work inactivity 3600 s when its optional key is omitted. The
handover lease (default 300 s) and the launch join deadline (default 120 s)
are set in the settings file too; an export that states either is refused
`admin_setting_in_export`. Freshness uses the reporter's stated interval. Deadlines are
absolute server times.

| Rule name | Applies when | Effect |
|---|---|---|
| `session_lease` | an `idle` or `working` session's `lease_deadline` passes and no stop is confirmed | the session becomes `away` with `away_since` = `lease_deadline` and `away_episode` incremented, its lease deadline entry is replaced by its `away_hold` entry at `held_until` (`away_since` + the away hold), its `session_away` alert record is created, and every delivery it holds stays `leased`, all in the same transaction (D109) |
| `away_hold` | an `away` session's `held_until` passes | the session becomes `gone` at `held_until`, `retire_deadline` = `held_until` + retirement, its `away_hold` entry is replaced by its retirement entry, and every delivery it holds `leased` becomes `stalled` with its claim kept, all in the same transaction |
| `holder_gone` | (the name recorded on each delivery a departure stalls) | consumption `leased` to `stalled` |
| `retirement` | a `gone` session's `retire_deadline` passes | the session becomes `retired` with `retirement` = `{cause: "rule", at: retire_deadline}`; its bearer then answers `session_expired` while a resume would succeed and `not_member` otherwise ([Sessions](#sessions)) |
| `intent_deadline` | a non-terminal join intent's deadline passes | the intent becomes `expired` |
| Authentication lockout | 5 counted authentication failures in 15 minutes per server-observed peer and route class | lock that peer out of that class for 15 minutes. Successful authentication of an accepted kind resets the class's counter |

A hash is known when it has a credential-index entry or registration-key
record. Any index entry that does not resolve to a usable credential is known,
including a revoked, expired or renewed-away credential, a missing target,
an invalid session subject, or a credential hash on the registration route.
Revoked and expired registration keys are also known. A credential or key
whose epoch differs from `storage/meta.identity_epoch` is known, even on
a wrong-kind route or when a registration retry key names a successful
receipt. These presentations receive the same opaque HTTP 401
`unauthenticated` response with `WWW-Authenticate: Bearer`. They neither
increment nor clear the failure counter. An already locked peer and class
receive `busy` before lookup.
An active, unexpired registration key still authenticates after its uses are
spent, so a receipt can be replayed and an accepted authentication clears the
registration counter even if a fresh registration is refused.

- **Application.** The server applies each rule within 1 s after its deadline.
  Rules due at the same instant apply in the order `session_lease`,
  `away_hold`, `retirement`, `not_begun`, `delivery_stalled`, then
  `handover_uncertain` under D75; `away_hold` also sorts before
  `commitment_abandoned` (D109). Within each rule, order by subject ID.
  The order is independent of the deadline keys' byte order, which sorts rule
  names alphabetically. At authorization, including a held read's final check
  and a write's renewal, the server compares its time with the session's
  `lease_deadline`, `held_until` and `retire_deadline`. Authorization
  applies every due transition at its own effective time, through the same
  transition function as the sweep, before it judges the request (D109,
  superseding R-38 and N1). A passed lease makes the session `away` at
  `lease_deadline` with `last_change` by rule `session_lease`; nothing
  stalls and no stall alert is raised. A passed `held_until` makes it
  `gone` at `held_until` with `retire_deadline` equal to `held_until` plus
  retirement and `last_change` by rule `away_hold`. Its `away_hold` entry
  is replaced by its `retirement` entry, and every delivery it holds
  `leased` becomes `stalled` with `last_change` by rule `holder_gone` and
  its claim kept; stall alerts follow the Stall alerts rules. A passed
  retirement deadline is applied the same way. Then an `away` caller's
  first request returns it in place, a `gone` caller is refused with
  `session_expired`, and a `retired` caller gets the answer in
  [Sessions](#sessions). A held read's rescan or final check and a write's
  rollback re-authorization are internal rechecks: they never return an
  `away` session, and a held read that meets one ends with an empty page.
  Vectors leave at least 1 s of margin around the sweep window.
  The fault rehearsals `lx-expired-before-sweep` and `st-request-expiry`
  hold the sweep to test request-time expiry.
- **Catch-up and the restart floor.** Let R be the time of the server's startup
  transaction. The server reports ready and admits requests only after it
  commits. The transaction first applies rules other than `session_lease`
  whose deadlines passed while the server was stopped, in deadline order
  with the equal-deadline order above, using the missed deadline as the
  transition time. A session already `away` at shutdown keeps `away_since`:
  catch-up applies its `away_hold` and then its `retirement` when they came
  due while the server was stopped, in that order, before readiness, and
  raises no second `session_away` note. A session already `gone` at shutdown
  retires at catch-up if its retirement deadline passed. For every session still `idle` or
  `working` at startup, including one whose lease still has seconds left,
  the transaction sets `lease_deadline` to max(lease deadline, R + the
  larger of one session lease and 90 seconds) and replaces its
  `membership/deadlines` entry. Each
  session whose deadline moves records
  `{"by": "rule", "name": "session_lease_floor", "actor": null}` as its
  `last_change`. The stored deadline is the one effective deadline for the
  sweep, request-time expiry and `session.status`. No `session_lease`
  transition runs at catch-up, so no stored live session goes `away` before
  R + the larger of one session lease and 90 seconds. Only stored live rows get this floor; an `away` row
  keeps its `held_until` (D109, amending OI-61). A refresh
  during that window renews the lease (K-17, FR-005).
- **Lease renewal.** Every successful write authenticated by a session bearer
  (any keyed write except a replay, `observation.report` or `identity.renew`) sets
  `lease_deadline` to now plus the session lease, in the same transaction, and
  replaces the session's deadline entry. **A successful read authenticated by
  a session bearer renews that session the same way** (WP18 FR-01): the read
  keeps the stored `last_change` and is the session acting, so a conversation
  that only reads, such as a lead
  that assigns and then waits on `message read --wait`, stays live without a
  wake channel. The renewal is one small transaction at authorization; a held
  read renews again at its final authorization immediately before it
  answers, and since `wait_seconds` is at most 60 against a 90 s lease, a
  conversation that keeps re-issuing its long poll never lapses. A read that
  is refused renews nothing, and a read under the operator bearer or a base
  bearer renews no session. `observation.report` never renews: a status
  report is evidence about a session, not the session acting. `wake.self` is a
  pure read: it renews no live session and changes no live session's
  session or lease record (D94). As a session-authenticated request it is
  still an away session's first request, so it applies the away return and
  the lease that starts with it (D109).
- **Freshness.** A wake readiness observation is fresh while the server time
  is before its `received_at` plus three times its `interval_seconds`. No
  fresh observation reads as stale or unknown, never as `not_ready`.
- **Retry hints.** `retry_after_seconds` is the remaining time rounded up to a
  whole second, at least 1.

## Identity operations

**Trust boundary (K-16).** The OS account is the slice-1 trust boundary. Every conversation run
under one OS account shares that account's bearer store (its base bearer and every conversation's
session entries), so any of them can act as any other. Per-conversation approval and
acknowledgement are policy, recorded and enforced for conforming clients, not a security control
between conversations of one OS account.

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
role's. A machine binding on the registration key and a per-base grant ceiling
land with `identity configure` in slice 2; until then the OS account is the boundary.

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
agent that is `idle`, `working`, `away` or `gone` with `retirement` =
`{cause: "deliberate", at: now}`, revokes their bearers and stalls
every delivery they hold; an `away` session's claims stall at once, its
`away_hold` entry is removed and its `away` commitment pause clears. A
session already retired by rule has its `retirement.cause` set to
`deliberate`, so it can no longer resume (D109). `effects`: `credential`
(target the base credential
id, `applied`), then per session in session-id order `session_record`
(`applied`), `access` (`applied`), `addressed_mail` (`kept`), then that
session's `work_claim` entries. A rule-retired session whose cause changes
contributes its `session_record` (`applied`) entry only. An already revoked agent is `unchanged` with
`effects` `[]`.

**Hash uniqueness (OI-48).** `identity.issue`, `identity.register` and `session.join` each propose the
SHA-256 of a new secret. When that hash is already reserved (by a registration key,
a credential or a retired hash), the result is `state_conflict`,
`data` null, and the existing mappings stay in place.
It is checked after the retry-key registry and before any other rule of the operation (for
`session.join`, right after the `launch_id` rule). A pending intent's prospective hash is not a
credential (that case is OI-29). Acknowledgement rechecks its prospective
hash in the mint transaction.

**`identity.renew`** (keyed). A live base or session bearer replaces its own
hash with `bearer_sha256`. The server derives the target credential from
authentication and keeps its id, kind, grants, audience and validity rule.
It checks the predecessor's epoch and revocation (a stale-epoch predecessor returns the same opaque `unauthenticated` with `WWW-Authenticate: Bearer`, not counted toward lockout) and checks uniqueness against all credentials, including
revoked credentials, in the same transaction as the index swap and records
`renewed_at`. Renewal of a credential does not extend the session lease.
The previous bearer stays known to the bus: it authenticates nothing, does
not count toward lockout, and its hash cannot be issued again. To recover a lost
reply, replay with the pending new bearer and the original key and body.
The retry scope is the unchanged credential id. Before promoting the pending
bearer, the CLI checks the returned `kind` for both credential kinds. For a
base credential, it also requires a non-empty id equal to the stored base id.
For a session credential, it relies on bearer continuity. The reply is bound
to the session's current or pending bearer.

**`identity.list`** (operator read). Returns each credential's id, kind
(`base`, `session`, `operator` or `producer`),
subject, issue, expiry, revocation and renewal times, ordered by issue time
then id. The response omits secrets, hashes and registration keys.

## Governance and project operations

**Digests.** A governance export is version 3 (`schemas/inputs/governance-export-v3.schema.json`)
and states team rules only: its role entries are `{role, needs_approval,
instructions, grants}`, and it has no `expiry`, role `limit` or role
`capacity`, which are admin settings (D112). An export that states one of
them, or is of version 1 or 2, is refused `admin_setting_in_export` before the
shape check; `agent-bus governance convert` converts it. The stored export
version does not appear in a digest. The digest version is stated explicitly
instead: 1 for an export with no exceptions and no programs, otherwise 2.
In the version 1 form, a role's **policy** is
`{"schema_version": 1, "project": <id>, "role": <role entry>}`.
Its **digest** is the lowercase hex SHA-256 of that object's RFC 8785 form.
No timer, limit or capacity is part of any digest, so a change to the
settings file stales no acknowledgement and owes no notice (D95, D112). Live
sessions receive timers on the operational path: every `ok`
`session.refresh` and every continuity `session.join` carries the project's
current `expiry` (D103). The role policy presented for acknowledgement still
shows `expiry` beside the role entry, and its role entry shows the effective
`limit` and `capacity`; the digest beside it covers neither.
The **project digest** is the SHA-256
of the RFC 8785 form of `{"schema_version": 1, "project": <id>, "roles":
<role entries sorted by role>}`. Roles are listed by role
name everywhere. In the version 2 form, the hashed objects
for the project digest and each role digest use the same fields as their
respective version 1 forms, with `"schema_version": 2`. Each object also includes
`"exceptions": <exceptions as exported, including expired ones>` when that
array is non-empty and `"programs": <programs as exported>` when that array
is non-empty. Empty or absent arrays are omitted. No digest equals one
calculated before D112, because every role entry lost two members. An export's `programs`
entries contribute only to the published project digest and each published role
digest. Effective role policy excludes them, so they do not affect member standing or roster
eligibility. `governance.publish` never writes a program record. Use
`program.configure` to create a program or change the directives members see.
Exceptions are stored only in the published policy. An exception names its
scope (project, role or authenticated base), rule and `valid_until`.
Authorization and roster eligibility use effective grants after applying
active allow and deny exceptions. A live deny that applies removes its grant
even when a live allow of the same grant also applies, whatever their order
in the export. When an applicable exception expires, the effective digest
changes without a publish, and the effective grants may change too. A
base-scoped allow becomes inert after a restore until republication. A
base-scoped deny stays in force until expiry.
A session is stale when its acknowledged digest differs from its own effective
digest.

**`governance.plan`** (operator; not keyed; no effect). After decoding: two
role entries with the same `role` are `request_invalid`, pointer
`/export/roles/<i>/role` of the second, reason `format`. An invalid exception
date is `request_invalid` at `/export/exceptions/<i>/valid_until`, reason
`format`. The project must exist (`not_found`). Returns the project digest,
each role's digest and `expected_revision`, the project's current revision
(0 when none).

**`governance.publish`** (operator). Checks, in order: the duplicate-role
and exception-date rules from plan; project exists (`not_found`); the
recompiled project digest equals `approved_digest`, else `approval_stale`;
`expected_revision` equals the
current revision, else `state_conflict`. Applies the next revision and updates
the role records and current revision. Every committed republication, including
an identical one, evaluates the effective digest of each live session with a
project acknowledgement, including members of removed roles. The session receives
one `instruction_changed` system message when its effective digest differs from
both its acknowledged digest and the optional `notified_digest` on that
acknowledgement. For acknowledgements made with notice tracking, an absent
`notified_digest` means no digest has been notified since acknowledgement. A record
written before the field existed has unknown notice history. A session already
notified and still stale at upgrade may receive the same notice once more at the
first republication after reopening. Further identical republications suppress
that notice.
The message, `notified_digest` set to the effective digest, stale mark, and policy
commit in the same transaction.
A matching acknowledged digest clears the stale mark and leaves
`notified_digest` alone. Explicit acknowledgement clears `notified_digest`.
Gone sessions and sessions whose leases have lapsed are skipped. When a session
is live at a later republication, the same comparison applies. Exception expiry
alone sends no message. A different effective digest can qualify for a notice
at the next republication even if the session is already marked stale.
The subject is `Instructions changed`. The body is
`The instructions for project changed (digest <D>). Run "agent-bus governance
inspect --conversation <C>" to read them, then acknowledge the digest that
inspect shows.` on one line, with the effective digest and the recipient's
conversation reference filled in. It carries no acknowledge command (D111). The
[program notice](#program-messages) keeps its own text. Existing leases and
deliveries are kept.

**`project.configure`** (operator). `action: create` creates the project with
`enabled: true`. An existing project is `unchanged`.

`action: approve_intent` requires `project`, `intent`, and the expected
`role`. The intent must exist in the named project (`not_found`). If its
current role differs from the request, the operation refuses with
`state_conflict` before changing the intent or its approval. A missing
`role` is `request_invalid`.

An intent in `awaiting_approval` can receive a scoped approval. An intent
in `awaiting_acknowledgement` returns `unchanged` with the existing approval
only when the referenced approval ID matches an approved `intent` record
bound to that intent and scoped to the requested project and role. A mapped
fresh intent in `awaiting_acknowledgement` can receive a replacement if it
already has an approval reference or a bound intent approval row. Other
states and an ordinary acknowledgement wait without a prior approval
return `state_conflict`.

In one transaction, a new approval records the requested project and role,
removes all prior intent approvals bound to that intent, and updates the
intent's approval reference and current policy presentation in
`awaiting_acknowledgement`. Workspace mappings remain intact. A
role-bearing operator approve can replace a legacy or mismatched approval
directly, even before the agent's first contact. A duplicate delivery with
the same retry key replays the saved result.

Workspace approval is bound to the named intent and records a separate
`workspace_mapping` approval for the reference shown on that intent. A
mapping matches only the authenticated base, project and client-supplied
workspace reference.
Machine labels are self-declared. Moving out of workspace choice proceeds
to acknowledgement or to the separate per-intent approval, as the role
requires.

**`governance.inspect`** (session or operator read). Returns scoped effective
directives, grants and digest. A session reads its own scope. An operator
selects the project and role in the query. `scope` names the origin and
project, and the session when the caller is a session.

With optional `base`, the operator reads that base's effective role grants
and digest, including applicable exceptions. A known base is a stored
credential id of kind base, including revoked bases. An absent credential
id or an id of another kind returns `not_found`. A malformed id returns 400
`request_invalid` at `/base` with reason `format`. A session supplying
`base` receives 400 `request_invalid` at `/base` with reason `not_allowed`.
Without `base`, the operator reads the role's effective policy without a
base subject. For `scope=program:<id>`, the result carries the program digest
and directives alongside the base-effective role grants. The CLI accepts
`--base` for the operator read.

For a session caller, `data.acknowledge_command` (D107) is the finished
acknowledgement of what the reply just showed:
`agent-bus governance acknowledge --conversation <C> --scope <scope> --digest <digest>`,
at most 400 characters. `<scope>` is always written, `project` included, and
is the scope that was read. `<digest>` equals `data.digest`. The member is
present for every session caller, whether its standing is current or stale,
and absent from the operator's reply. The command grants nothing:
acknowledgement still refuses a digest that is no longer current and then
records nothing.

**`governance.status`** (project member or operator read). Returns the
published revision, the project digest and each session's project
acknowledgement standing. Sessions are ordered by role, then session id.
`scope` names the origin and project.

**`program.configure`** (keyed, operator). Creates or replaces a program
with its member projects and directives. The digest covers the program id,
the sorted project list and the directives. The configure export also accepts
an optional `role_filter` array of closed `{project, roles}` entries. Each
project must occur at most once and be in `projects`. Each list of roles
contains at least one unique role slug. Projects without an entry admit all
roles. The digest includes a nonempty filter with entries sorted by
project and role lists sorted. An empty or absent filter preserves the
unfiltered digest. The program projection includes the filter when
nonempty. Identical input returns
`unchanged`. A changed digest advances its revision and preserves existing
acknowledgement records. The configured record is authoritative for
`governance.inspect scope=program:<id>` and for program standing. An export's
`programs` entry does not create, configure or change a program.
The request has no `floors` member: a request that carries one, even an empty
one, is refused `admin_setting_in_export` with `members: ["/floors"]` before
the shape check (D112). Floors are set in the settings file. They bound
the two operator-facing commitment thresholds from below: a project in several
programs takes the highest floor of each kind. No program digest, record or
projection includes a floor, so setting one changes no revision and stales no
acknowledgement. The program digest input carries the explicit tag
`"format": 2`, so no program digest equals one calculated before D112.

**`program.status`** (program member or operator read). Returns the
program and the standing of its admitted sessions, ordered by project, role and
session id. Standing is `none` without an acknowledgement, `current` when
the acknowledged digest matches the current program digest, and `stale`
when the digests differ. `scope` carries the origin. A session whose project
was removed or whose role is filtered out gets `not_member` from
`program.status` and from `governance.inspect` for that program. The returned
program shows no floor.

**Session acknowledgements.** A session may acknowledge its own current
digest without an intent, defaulting to `project` scope. Program
acknowledgements use the separate scope `program:<id>`. A mismatched digest is
`state_conflict`. Its command is the read of the current instructions,
`agent-bus governance inspect --conversation <C>`, with `--scope program:<id>`
for a program scope. It never carries a digest: an agent is not handed a
digest for instructions it has not read. A session whose project was removed or whose role is
filtered out gets `forbidden` on both fresh and replayed program
acknowledgements.
An accepted session acknowledgement returns the scope, current digest,
`current` standing and acknowledgement time.

**Writes and project standing (D97, 2026-12-20).** Project acknowledgement is
advisory. `message.send`, `message.reply`, `work.assign`, `work.begin`,
`work.finish` and `work.defer`, fresh or replayed, check the effective grant
(`forbidden` with the grant named by `data.capability`) and never refuse on
stale project standing. Grants always come from the current policy, so a
stale session gains no authority. Standing compares the acknowledged digest
with the effective digest; notice deduplication uses `notified_digest`.
Program scope keeps a participant gate ([Program messages](#program-messages)),
which is the only remaining `acknowledgement_required` refusal on a message
write or read. That refusal carries this message and next step, and
`data.stale` lists `{session, role, scope}` for each stale party.

> The current instructions must be acknowledged before this operation.
>
> Inspect the current instructions with agent-bus governance inspect, then acknowledge them.

The message is fixed catalogue text and holds for send, reply and history
alike; the stale party is named only in `data.stale` (K-5 ruling,
2026-12-20).

**Reminder (D99, amended by D107).** Every successful session-authenticated
read by a session with a stale project or program acknowledgement carries one
`acknowledgement_stale` warning per stale scope: the project first, then
programs by ID. Each has the fixed catalogue text

> Some of your instructions changed. Run the command to read them, then acknowledge the digest it shows.

and a `command`, the exact inspect command for that scope and the caller's
conversation: `agent-bus governance inspect --conversation <C>` for the
project, and
`agent-bus governance inspect --conversation <C> --scope program:<P>` for a
program. No warning carries an acknowledge command. The inspect reply
supplies it (`governance.inspect`, above), so instructions are read before
they are acknowledged. A successful write carries the warnings only where its
operation's contract says so: `capacity.request`, the wait writes
(`wait.declare`, `wait.renew`, `wait.clear`, `event.report`) and the
commitment writes (`commitment.create`, `commitment.keep`,
`commitment.withdraw`), fresh or replayed. After any other write the reminder
arrives on the next read. `session.status` still names each stale scope in
`data.stale_acknowledgements`, each with the same command as its `next_step`.
The member is omitted when nothing is stale. A program scope the session never
acknowledged has standing `none`; it is not listed and gets no warning.
Reads, governance inspection and acknowledgement of the new digest remain
available. Assignment does not exclude a stale assignee: the roster lists it
as eligible with the informational note `acknowledgement_not_current`,
including when the wake-readiness override is set.

## Join flow

A join intent belongs to one agent (its base bearer) and one
`conversation_ref`. **Open slot**: a role whose `limit` exceeds the number of
its sessions that are `idle`, `working`, `away` or `gone`. A **conversation** is the
pair (agent, `conversation_ref`); its reference is minted locally by
`install configure` into the per-conversation configuration, or chosen by
the operator, and the server never mints one for an interactive join (F4).
**A conversation holds at most one live session** (`idle` or `working`), in
any scope. An `away` or `gone` session still holds its conversation, across
every project and role, until it leaves or is retired (D109). Two agents that use the same `conversation_ref` are two conversations.

**Choices.** Every join result lists numbered choices (`number` from 1), each
with a fixed `label`, a `command` (or null) and its `approver`. **A command is
executable verbatim:** an agent's command carries `--conversation <C>` (the
request's conversation reference) and a menu choice also `--from-intent
<intent id>` (the intent that issued the menu); only `--root` and `--json` are
left to the caller (WP17 D6-L-01).

| Situation | Choices |
|---|---|
| Menu | One choice per role with a free slot, projects by id then roles by name: label `Join <project> as <role>`, command `agent-bus session join --conversation <C> --project <project> --role <role> --from-intent <intent id>`, approver `agent`; then label `Wait to be assigned`, command null, approver `agent`. |
| Awaiting approval | 1: label `Operator approves this join`, command `agent-bus project configure --project <project> --approve-intent <intent id> --role <role>`, approver `operator`; 2: label `Wait for approval`, command null, approver `agent`. |
| Awaiting acknowledgement | 1: label `Acknowledge the presented instructions`, command `agent-bus governance acknowledge --conversation <C> --intent <intent id> --digest <role digest>`, approver `agent`. |
| Stale answer, newest awaiting acknowledgement | 1: label `Read the presented instructions`, command `agent-bus session join --conversation <C> --project <project> --role <role>`, approver `agent`; 2: label `Acknowledge the presented instructions`, command `agent-bus governance acknowledge --conversation <C> --intent <intent id> --digest <role digest>`, approver `agent`. |
| Offered | 1: label `Accept the offer`, command `agent-bus session join --conversation <C> --project <project> --role <role> --from-intent <intent id> --choice accept_offer`, approver `agent`; 2: label `Decline the offer`, the same command with `--choice decline_offer`, approver `agent`. Both name the offered project and role (D107). |

**The menu is computed on every return (D107).** Whenever a result or a
refusal returns a menu (the choices of an intent in state `available`), the
server works it out again in that transaction. A refusal that carries only
`data.intent`, such as the bearer-mismatch refusal in step 5, returns no
menu. The menu is computed on a new join, the pinned read (step 2), a refused
or outdated answer, a declined offer and a slot lost at acknowledgement (mint
guard 6). The choices saved on the intent are never shown. A slot that opens
appears on the next read of the same waiting intent, so the conversation can
take it without starting over, and a slot that closes is gone from the next
reply. The one exception is an identical keyed retry, which replays its
recorded reply as every write does. The next read uses a fresh key and is
current.

**Full roles (D107).** Beside every menu, `data.full_roles` lists each
published role whose holders (its `idle`, `working` or `gone` sessions) are
at or above its limit, ordered like the menu. Each entry is
`{project, role, limit, holders, message, command, approver}`:

- `message` is the fixed sentence
  `All slots for <role> in <project> are held (<holders> of <limit>). The limit is an admin setting.`
- `command` is `agent-bus session status --project <project>` and `approver`
  is `operator`. It lists every session of the project that has not left or
  retired, with its role. The holders are the entries with that role.
- No command that changes a limit is offered.

Every published role appears exactly once, as a choice or as a full role.
The list is present, possibly empty, on
every menu, in results and in refusal data alike, and absent in every other
state. It is optional on the wire: a client reads a missing list as empty, so
a new client accepts an older server's menu. Any registered agent sees every
full role, including in a project with no open role: names, limits and holder
counts only, and no session, message or instruction (lead ruling, 2026-12-21).

**`session.join`.** Checks and results, in order:

1. A `launch_id` is present (the seam for the deferred launch package):
   `unsupported`, `data` `{"pointer": "/launch_id", "supported": []}`,
   checked after decoding, Idempotency-Key checks and the retry-key registry
   ([pipeline](#the-request-pipeline) steps 4–6), with or without `project`,
   `role`, `from_intent` or `launch_proof`; nothing changes. For a launch-free
   join, hash uniqueness (OI-48) runs before the scope rules below.
2. With `from_intent` and no `choice`, a base bearer can read its own newest
   intent in `awaiting_acknowledgement` or `awaiting_approval`. The server
   compares the named ID with the newest of all the agent's intents for that
   conversation, including terminal records, and requires the intent's base
   credential ID and prospective `bearer_sha256` to match the caller and
   request. The intent must have `session: null` in storage. If a supplied
   `workspace_ref` differs from the intent's recorded reference, the result is
   `state_conflict` with the intent and choices. Otherwise the read re-evaluates
   the pending intent as in step 5 and returns HTTP 200 `ok` with the same
   intent ID, its current choices, the presented policy if awaiting
   acknowledgement, and `session: null`. This read cannot create or supersede
   an intent.

   Outside that case, existing menu and choice rules apply. A no-choice
   reference to an older intent returns `choice_required` with
   `data` `{"choices": <the newest intent's choices>, "intent": <its view>}`,
   and nothing is created or superseded, so an old menu never displaces a
   newer choice. The choices are the newest intent's as they are now. When it
   is a menu they come with `full_roles`, and when it is an offer they are
   built from its current project and role (D107). An unknown intent, another conversation's intent, or another
   base's intent read with a base bearer returns `not_found` with null data.
   When the newest intent is `awaiting_acknowledgement`, `data.choices` lists
   first the read choice: label `Read the presented instructions`, command
   `agent-bus session join --conversation <C> --project <project> --role <role>`
   (a join for that scope reevaluates the intent, step 5),
   approver `agent`; then the acknowledge choice, numbered 2. An agent is
   never asked to acknowledge a policy it was not shown.
3. The conversation already has a live session (any scope): `state_conflict`,
   with `next_step.command` set to `agent-bus session leave --conversation <C>`,
   using the request’s conversation reference. A request that carries a
   `retired` session's bearer is decided before this step, by the resume
   rule in [Sessions](#sessions): refused `not_member` with `data.reason`
   `session_retired`, or continued in step 4.
4. The conversation has an `away` or `gone` session of this agent, in any
   project or role, or the request carries a rule-retired session's bearer
   that may resume: **rejoin with continuity** is allowed only when the
   request is authenticated by that session's own bearer, which proves
   continuity. Omitted `project`, `role` and workspace are taken from the
   session. Every continuity join rotates the credential, increments
   `incarnation` and carries the project's current `expiry` in `data`
   (D103, D109). Every slice-1 session is
   native. A later migration may define its own rule for sessions imported
   without credential hashes. With the base bearer, the result is
   `state_conflict` because the session still holds the conversation and
   the bearer does not prove continuity. The holder rule (D109), judged by
   each session's effective state at the request time: a live or away
   session holds the agent's conversation in every project and role, so any
   other session's fresh join, continuity join and continuity
   acknowledgement there are refused, while a gone session blocks only a
   fresh join into its own project and role.
   - If the role was removed from the published policy, the result is
     `state_conflict` before the digest comparison.
   - If the role still exists, the session rejoins immediately whether or
     not its acknowledged project digest matches the current effective
     digest (D97, superseding the earlier acknowledgement wait). A stale
     acknowledgement stays stale and is reminded through
     `acknowledgement_stale`. The session returns to `idle` with `incarnation` + 1,
     `retire_deadline` null and the new bearer hash. The old bearer stops
     working. If the returning session is a [current lead](#transport),
     the same transaction publishes every undelivered open alert to it ([Stall alerts](#stall-alerts)). The result
     includes an intent in state `joined`, `choices` `[]`, `policy` null,
     the `session` and the project's current `expiry` (D103). Approval,
     workspace, role and credential checks still apply, and an initial
     enrolment still requires acknowledgement.
5. The conversation has a non-terminal intent for the same scope. If the
   request's `bearer_sha256` differs from the intent's prospective hash,
   the result is `state_conflict` with `data`
   `{"intent": <that intent's view>}`, and nothing changes. The CLI reuses its
   pending bearer, so a conforming CLI does not hit this. With a matching hash,
   a fresh read of a mapped intent awaiting acknowledgement for a fresh mint
   checks the current approval requirement, even if the digest is unchanged.
   If the current role requires approval and the intent lacks a matching
   scoped approval, the read saves `awaiting_approval` and clears
   `presented_digest`. It returns `ok` with the operator and wait choices
   and `policy: null`. If a mapped
   fresh intent is awaiting approval and the role no longer requires it,
   the read saves `awaiting_acknowledgement` and presents the current policy
   and digest. If the role was removed from the published policy, a read of
   an intent awaiting approval or acknowledgement returns `state_conflict`.
   To recover, start a new `session join` for the same conversation with a
   published role that has an open slot. In other cases the read returns the
   intent with its applicable choices and refreshes the policy presentation if
   it is awaiting acknowledgement and its digest has changed. The pending read, a premature
   acknowledgement and a stale menu answer all generate approval choices with
   the expected role when returning an intent awaiting approval.
6. Otherwise a new intent is created, and any other non-terminal intent of the
   conversation becomes `superseded`:
   - no `project` and `role`: state `available`, scope null, the menu;
   - `project` or `role` unknown, or the role has no open slot: `available`,
     scope null, the menu, and warning `scope_not_found`;
   - a scoped join first resolves the workspace. After mapping, the intent
     moves to `awaiting_approval` with its choices and `policy: null` if the role
     requires approval and there is no matching scoped approval. Otherwise
     it moves to `awaiting_acknowledgement` with its choice and
     `policy: {"digest": <role digest>, "policy": <role policy>}`. The same
     approval check follows explicit workspace selection, operator workspace
     approval and workspace resolution on offer acceptance.

`session` is null until continuity rejoin succeeds in case 4. The intent's
`deadline` is now plus the join intent expiry (the project's, or the default
when the scope is null).

**`governance.acknowledge` with an intent** (base bearer of the intent's agent;
another agent's or an unknown intent is `not_found`). For a continuity intent,
the answer contains only project standing (`current` with the acknowledged
digest), and the agent then rejoins to rotate the session bearer.

The mint guards, in order:

1. Intent state: `awaiting_approval` is `choice_required` with `data`
   `{"choices": <awaiting-approval choices>, "intent": <intent>}`; any state
   other than `awaiting_acknowledgement` is `state_conflict`.
2. `digest` equals the digest presented; otherwise `state_conflict`. Its
   command is the join read,
   `agent-bus session join --conversation <C> --project <project> --role <role>`.
   For a conversation started by a seat launch it is
   `agent-bus seat status --seat <S>`, here and on the `choice_required` of
   guard 4, because no command carries a launch proof.
3. For a fresh mint, an unmapped intent moves to `choosing_workspace`,
   clears its presented digest and returns `choice_required` with the
   workspace choices. For a mapped intent whose current role needs approval,
   the intent's approval reference must identify an `intent` record in
   state `approved` with the same bound intent, project and role. Legacy
   approvals carry neither project nor role and cannot satisfy this check.
   A valid acknowledgement on a missing, legacy or mismatched grant saves
   `awaiting_approval`, clears `presented_digest`, and returns
   `choice_required` with the operator and wait choices, even if the digest
   is unchanged. A scoped join read makes the same recovery transition.
4. At acknowledgement for mint or continuity rejoin, the server rechecks
   the effective digest. If it changed since presentation and no fresh-mint
   approval or workspace choice is required, the intent stays in
   `awaiting_acknowledgement` with the replacement digest and keeps its
   approvals. The `choice_required` refusal directs the caller to read the
   replacement policy before acknowledging it. Continuity checks the
   recorded and current digests along its existing session path and needs
   no new intent approval.
5. In the mint transaction, recheck the intent's prospective hash against
   the credential index, including revoked credentials. If it is taken,
   return `state_conflict` with `data` null before consuming approval or
   changing the intent or the existing mapping.
6. The role still has an open slot. Otherwise no session is minted, the
   intent returns to `available` with scope null, the result is
   `choice_required` with `data`
   `{"choices": <menu>, "intent": <intent>, "full_roles": <full roles>}`
   as they are now (D107), and the approval stays `approved`.

On success the session is minted: `state` and `presence` `idle`, incarnation
1, `lease_deadline` now plus the lease, `retire_deadline` null, `seat` null,
`last_notified_at` null. The acknowledgement is `current` for the digest.
The intent becomes `joined`. The mint transaction consumes only the
verified approval by ID (OI-31). When the current role needs no approval,
the policy allows the mint and any retained approval stays unconsumed.
Warning `wake_not_observed` is added:

> No wake readiness has been observed for this session yet. Check project.roster for wake readiness before assigning wake-dependent work.

`offered` and `choosing_workspace` are states of the join intent only. A
rejoin without a project reuses the pending unscoped intent.
An unscoped join whose `bearer_sha256` equals a pending scoped intent's prospective hash returns that intent instead of superseding it; a request with a different hash is unchanged.
A verified replacement join supersedes older pending intents for the same conversation
according to the menu rules above.

**Workspace choices.** A scoped join may include an opaque `workspace_ref`.
A matching approved mapping lets the join proceed. When the authenticated
base has no approved mapping for the project, the first supplied reference
records an approved mapping with `approved_by: "first_use"` in the join
transaction and the join proceeds. This rule also applies when a waiting
intent supplies a reference. Anyone holding a base bearer can bind that
base's first workspace in the project without operator review. The machine
label is never the binding.

When no reference is supplied, a scoped join continuing a pending unscoped
intent from the same authenticated base reuses that intent's recorded reference.
The CLI sends a `workspace_ref` on every first join, including new pinned
attach polls, and on an attach continuity join outside a seat. A launch or
seated join sends none, and `agent-bus session join` from a saved session
omits it unless `--workspace-ref` names one; if that session proves stale,
the first join that replaces it sends the default. By default, the CLI sends the unpadded base64url encoding of the SHA-256 of
the workspace root's real path. Use `--workspace-ref` to supply a reference
explicitly. The nearest ancestor containing `.git`
(including the current directory) is the workspace root by default. A linked
Git worktree uses its main worktree root, found through the linked worktree's
`commondir`. If the metadata is unreadable or ambiguous, the CLI uses the
linked worktree's own root. With no `.git` at any level, the CLI uses the real
current directory, so subdirectories have different references. An ancestor
`.git`, such as a home-directory repository, gives all directories below it
the same reference.

A fresh scoped join from a linked worktree whose only mapping uses its older
linked-worktree reference enters `choosing_workspace` for one-time approval.
A gone-session continuity join with the new, unmapped reference answers
`state_conflict` until that reference is approved. An existing main-root
mapping already suffices. A moved clone is a new workspace. Continuity
rejoin resolves a supplied reference again, including at acknowledgement.

If an approved mapping already exists for the base and project, an
unmatched reference enters `choosing_workspace`. A different reference
supersedes an intent already choosing for another reference and issues a
new intent id. An omitted reference always enters `choosing_workspace`,
including for an unmapped intent
carried over from a format-1 store. Such an intent cannot mint a session.
The choices are map this clone (operator approval), use the approved clone
(agent), and cancel. Choice commands fit the 400-character bound. Workspace
mappings are cleared on restore, so the first join after a restore is first use again.

**`session.offer`** (keyed, operator or current lead of the target project).
The caller selects a waiting intent using the opaque `selection` from the
target project's roster. A selection handle authorizes nothing by itself;
`session.offer` requires a [current lead](#transport) of the target
project or the operator.
The intent becomes `offered` and the
waiting agent's join displays choice 1 accept and choice 2 decline with
their commands. Each command names the offered project and role (the
`Offered` row under [Choices](#join-flow), D107), so a command kept from an
earlier offer cannot answer an offer for a different project or role: the server refuses an answer
whose project and role differ from the offer's. The CLI uses the pending bearer for the specified
conversation and intent when running either command. Acceptance continues
the join and reuses the intent's recorded workspace reference when the
request omits it. The recipient can accept an already-issued offer after its
issuer loses the lead role, provided the target role still exists and has an
open slot. Acceptance does not reauthorize the issuer. Declining returns the
same intent to `available`, with the menu and `full_roles` as they are now,
and keeps the workspace reference for resolution
against the next offered project. Offering or declining a different scope
keeps the earlier approval. A same-scope re-offer can use that approval
when the full approval match still holds. A lead of another project or any
non-lead session is `forbidden`.

**`session.cancel`** (keyed, base bearer). The agent may cancel any own
pending intent, including an offered one. The result is the intent in
`cancelled` with no session minted or membership ended. An absent or
unowned intent is `not_found`. A terminal intent is `state_conflict`.
A join reusing the cancelled intent's pending bearer, or an acknowledgement
of the cancelled intent, returns `state_conflict` with the cancelled
`data.intent` and the command `agent-bus session join --conversation <C>`.
The CLI drops the matching pending bearer and tells the agent to run the
join again. The next join starts a fresh intent. If attach hits this
conflict on its first join and drops the pending bearer, it starts a fresh
join once.
After a verified `session cancel` (D107), the CLI also clears the pending
entries that name the cancelled intent, under the bearer-store lock, and that
join's unfinished acknowledgements in the order below (D117). Newer entries,
another candidate's entries and another join's unfinished acknowledgement are
left alone. The menu entry that the join answered is normally gone by then
(agent-bus#291). If a lost reply left it, it stays: the next join with its
credential gets the cancelled conflict above once, which clears it. The
next enrolment is therefore not blocked by the cancelled scope. The
remembered enrolment request is handled as
[Requested scope](#requested-scope-d107) states.

An `expired` intent doesn't end its credential (D116). A later join may
reuse the bearer hash, and the bus creates a new intent for it. The bus
names an `expired` intent in a refusal only when it is the conversation's
newest intent. On a `state_conflict` or `choice_required` reply whose
`data.intent` is `expired`, the CLI drops only the pending entry of the
attempt that got the reply. In the conversation's other pending entries with
the same credential, it clears the intent if the entry already had that
intent when this command read the bearer store, before it sent the request.
A cleared entry keeps its credential and scope, so the next join reuses the
credential and gets a new intent; a cleared entry whose attempt record is
gone is removed at once. An entry that got its intent after that read, and
an acknowledgement's entry whose record remains (D117, below), stay as they are. So a late reply about an
expired join doesn't remove the credential of a newer join. This relies on
the order of the intents' creation times: if the bus's clock moves back to
before the expired intent was created, the CLI can still drop the newer
join's credential (agent-bus#170). Cancel that join, join
again and acknowledge the new join directly; until the clock catches up,
`enroll advance` keeps answering `restart`.

**When a join is over (D117).** The CLI treats a join as over only when the
bus says so in a complete reply: `data.intent` names the join as `cancelled`,
`expired` or `superseded`, or a reply that the bus didn't mark as `replayed`
names a different intent of the conversation in one of the five open states
(`offered`, `available`, `choosing_workspace`, `awaiting_approval`,
`awaiting_acknowledgement`). An agent never has two open joins in one
conversation, so an open join means that every other first join of the
conversation is over. A `joined` intent isn't over, a state that the CLI
doesn't know says nothing, and a reply marked as `replayed` never says which
join is open now. The CLI never concludes from its own clock that a join
expired. It reads these facts from the replies to `session.join`,
`session.cancel` and a base-bearer `governance.acknowledge`, and applies them
only to the attempt records and pending entries that were in the bearer store
when the command read it, before it sent the request.

An **unfinished acknowledgement** is the attempt record of a
`governance.acknowledge` that names a join intent, isn't settled or
`discarded`, has its own pending entry (the credential copy) and has no mark
of an earlier session. The marks are those of D111: the record's journal
scope names a session; the record has a continuity predecessor file; or a
pending join entry for its intent replaces a session, or the attempt record
of that entry's join names one. A file or a bearer store that can't be read
counts as a mark. The join's own pending entry may be gone. A record with a
mark stays the operator's: nothing below removes it, and the discard refusal
under [CLI](#cli) doesn't apply to it.

**Clean-up order (D117).** When a reply shows that a join is over, for a
cancelled and an expired join alike, the CLI works in this order:

1. Remove the join's unfinished acknowledgements, each with its copy: the
   record first, then the copy. For a record of another command, take that
   attempt's lock, tried once and never waited for. Under the lock, read the
   record again and check again that it is still an unfinished
   acknowledgement of that join, marks included. If the lock is busy or the
   check fails, the record and its copy stay.
2. After all of these records, update the conversation's other pending
   entries in one change of the bearer store, by the rules for `cancelled` and `expired` above. Every copy whose
   record remains stays.

**A dead credential (D117).** A refused `session.join` whose `data.intent` is
`cancelled` and whose `data` has no `choices` is the cancelled conflict above:
the bus refuses the credential that this join sent. An unfinished
acknowledgement whose copy holds that credential can then recover nothing, and
the next join would send the credential again. It goes in step 1 as well,
whatever join it names, if its copy was in the bearer store before the request
was sent. A refusal with `choices` names only the newest join and says nothing
about the credential. A session's credential never gets this refusal: the bus
answers it with a bare `state_conflict`.

A successful `session cancel` runs the same order for the join it names. It
finds the conversation and the credential from the entry or
the record that names the intent. If neither does, nothing is cleaned up here;
the next join with that credential gets the cancelled conflict above, which
cleans up. The bus gives the same bare `state_conflict` for an intent that has
joined, expired or been superseded. When this client has an entry or a record
for that intent, a first send that is refused in this way carries the command
`agent-bus enroll advance --conversation <C>`, which settles all three.
Otherwise it returns the refusal unchanged. A replayed cancel (`--attempt`)
that is refused names its own attempt, as every refused replay does: discard
that attempt and send the cancel again to get this command.

## Enrollment: agent-bus enroll advance

### Grammar

```text
agent-bus enroll advance --conversation C [--project P] [--role R] [--digest D] [--wait S] [--json]
```

- Operation id `enroll.advance`. Local orchestration over existing operations: `session.join` (through `Client.EnrollJoin`, the shared first-join writer), the pinned read, `governance.acknowledge` and `wake.status`. Its retry keys are internal and fresh per write. `--retry-key-file` and `--attempt` are not offered; resumption comes from the pending-join entry.
- `--wait S`: integer 0–30, default 0. Any other value → `usage_invalid`.
- `--role lead` is the only way to take the lead role (FR-011).
- `--digest` may be combined with `--project` and `--role` (D107): the acknowledgement command the bus hands back carries the requested project and role beside the digest.

### Requested scope (D107)

- **Requested scope.** Each of project and role is taken from its flag, else from the **remembered request** for `C`.
- **Remembered request.** One owner-only file per conversation, `$XDG_STATE_HOME/agent-bus/enroll-request/<C>.json` (`urn:agent-bus:contract:local.enroll-request:1`), holds the project and role the caller last named, or the worker default a first call chose. It holds no credential and is not part of `bearers.json`. It is read, written and removed under the bearer-store lock, and it survives a lost slot, a killed run, an expiry and a new process. Step 0 specifies when the requested scope is saved. Naming a different scope while no join is pending replaces it. Looking at an offer, or at a join in another scope, never replaces it. It is removed once a session exists for `C`, and on `session leave`.
- **Named default.** Only a first call for `C`, with no pending intent known and no remembered-request file, defaults a missing role to `worker` (agent-bus#186; kept by Kent's decision on agent-bus#292, relayed by the lead on 2026-12-22), and only while the project's lead is held or not published (D133, below). The first join on the wire stays unscoped. The default is saved as the remembered request before the scoped menu answer that selects an open worker slot, so every command handed back for that join says `--role worker`. When no worker slot is open no worker default is saved: a project the caller named is still saved, the result's `next_command` repeats only what the caller named (the bare command when it named nothing), and a later call falls under the fallback below and asks for the role.
- **A fresh run that names nothing asks for the project (D134).** A run with neither `--project` nor `--role`, no `--digest` and no remembered request for `C` never picks the project for the caller, also when only one project offers an open role. It stops at `project` with that project as a choice and `data.next_command` null, which is the result a run that finds several open projects already gets: code `ok`, boundary `project`, the menu, and no join. It is not `choice_required`. It selects no role and sends no menu answer, so the named default above does not act on that run. Unchanged: a command that names only a role; a remembered project or role; a `--digest` continuation; a retry; and a command that names only a project, with its worker default while the project's lead is held or not published (D107, D133).
- **Fallback.** Once a join has started for `C` (an intent is known, as after attach's first join, or the file exists) and on any `--digest` run, a missing role is never defaulted. At an unscoped menu the run stops at `role` (or at `project` when no project was named and none or several are open; a run that names nothing stops at `project` also when exactly one is open, D134) with `data.next_command` null, and the caller picks the `data.choices` entry for its authorized project, then the one for its authorized role. If no entry matches, the caller stops and asks the operator. A lost request costs one question. **D133** adds two cases. While the lead of the project is vacant, no call defaults a missing role to worker, a first call included: the run stops at `role` with `data.next_command` null. And a join that attach opened and that was never scoped (the worker shortcut below applies) gets the `--role worker` command as `data.next_command` when the project's lead is held or not published and `worker` is open; the run itself still sends no join. Since D134 this sentence applies only when a project is named on the run: a run that names nothing asks at `project` with `data.next_command` null, whether one or several projects are open. Every other started join keeps this fallback: no default, and `next_command` null.
- **Vacant lead and the worker shortcut (D133).** The lead of project `P` is **vacant** while the server's menu for this join holds a join choice for `P`'s `lead` role, which is the existing occupancy rule: the role is published and its holders are below its limit. The change is in `enroll advance` only. The server's join menu (`session.join`), its labels and the wake menu are unchanged. The **worker shortcut** is the bus naming `--role worker` for the caller on a command it hands back. It applies only to a fresh or demonstrably unscoped join. All of these must hold:
  - the run has no `--digest`;
  - no remembered-request file and no cancel marker exists for the conversation;
  - no project or role was ever named for it (`named_project` and `named_role` are empty), apart from a project named on this run;
  - a known intent, if there is one, is the unscoped menu that attach's first join opened.

  In every other case (a recovery, a digest retry, a remembered or conflicting scope) nothing is picked: the choices carry no added role and `next_command` is null, as the fallback says.
- **Every enrol command handed back keeps the requested scope:** `next_command`, the `project` and `role` choices, the acknowledgement command (the requested or remembered scope, then the digest: `agent-bus enroll advance --conversation C --project P --role R --digest D` after a selected first-call default, which saves both fields; otherwise only what the caller requested or the file remembered, so a project the run worked out as the only open one is not added to a role-only request), `restart` (which keeps `--wait` and drops the used digest) and the `outcome_unknown` rerun. At `project` and `role`, only choices for the requested project and role are listed; another role's command is never offered in place of the request.
- **Last named scope (project and role).** The file also records `named_project` and `named_role`, the project last given with `--project` and the role last given with `--role`, also when that call was refused for a pending join in another scope. A call that names only one of the two keeps the other. The cancel marker keeps both. A project or role that was never named matches any; a file written by an older client has only `named_role`. While either is set, the four paths below neither send nor complete a join in another project or role unless the command run names it; the paths the guard does not cover are listed under [Known limitations](#known-limitations-d107). The guard runs in four places: in `enroll advance`, after the scope this run names is recorded and before any kept acknowledgement is replayed, and again on the project and role a menu answer would select, before that answer is sent; where every acknowledgement of a pending join is prepared (`governance acknowledge --intent`, whichever surface printed the command, including attach's instructions notification and its acknowledge tool); at every replay of a kept acknowledgement, including its `--attempt` command and step 2 of `enroll advance`; and at attach's first join in a saved scope. The refusal is `state_conflict` with `next_step.command` null and two `data.choices`, both with approver `agent`:
  1. label `Enrol in <named project> as <named role>, the scope last named`, command `agent-bus enroll advance --conversation C --project <named project> --role <named role>`; a project or role that was never named is left out of both (`Enrol as <named role>, …` with `--role` alone, `Enrol in <named project>, …` with `--project` alone);
  2. label `Continue in <P> as <pending role>, the pending scope`, command `agent-bus enroll advance --conversation C --project <P> --role <pending role>`.

  Attach writes the two commands to stderr and its join is refused with `state_conflict`. A caller runs a choice only when both its project and its role are the ones it was authorized for, and otherwise asks the operator.
- **Cancel.** When a join that had a project and role is cancelled, by a verified `session cancel` or as seen in a reply, and the remembered request names no other project or role, a **marker** takes the request's place, also when no file existed: the same file with `project` and `role` null and `named_project` and `named_role` kept. A cancelled menu has no scope and changes nothing. A call that then names only a project saves that project in the marker's place; the file still exists, so the next call that names no role asks for one. To restart after a cancel, name the same `--role`.

### Algorithm (one run)

Every join uses the shared first-join writer `Client.EnrollJoin(ctx, C, scope, fromIntent)`, preserving attach's launch binding.

0. **Scope check (F-05, changed by D107).** Read `ReadConversation(C)` and work out the requested scope. No refusal below names a single command, and none sends or completes a join in another scope. The live-session check, the check against the locally recorded pending scope and the last-named-scope guard are local: they run before the pinned read and before any join. The scope check is then repeated on the reply.
   - **A live session in another scope:** `state_conflict` with `next_step.command` null and null `data`. No command changes a live session's role for the caller.
   - **A pending join in another scope** than the requested one: `state_conflict` with `next_step.command` null and `data.choices`, both with approver `agent`: 1, label `Continue the pending join of <P> as <R>`, command `agent-bus enroll advance --conversation C --project <P> --role <R>`; 2, only when the intent ID is known and the join is this client's (step 4), label `Cancel the pending join of <P> as <R>`, command `agent-bus session cancel --intent <J>`. Neither is done for the caller.
   - The same check runs on the scope of every non-terminal intent a reply returns, before that reply is passed on, so no success or refusal for a join in another scope reaches the caller. A `cancelled`, `expired` or `superseded` intent is not scope-checked: it reaches `restart`.
   - **Saving the request.** The requested scope is saved before the first request when no intent is known, or when nothing was remembered and the request does not conflict with the recorded scope. A request that would replace a remembered one while an intent is known is saved only after the pinned read, and only when the reply is not an offer, a scope conflict or a refusal that is passed on.
   - **An offer** (`offered`) is never accepted or declined for the caller, and never replaces the remembered request. The run refuses with `state_conflict` when the offered scope differs from the requested one, which takes precedence over the server's code; otherwise with the server's own code when its reply was a refusal; otherwise with `choice_required`. In each case it carries `next_step.command` null, and `data` `{"intent": <the intent as received>, "choices": [...]}`: 1, label `Accept the offer of <P> as <R>`; 2, label `Decline the offer of <P> as <R>`; each with the `session join … --choice` command built from the offered project and role. A first request is saved before this refusal, so declining keeps it.
   - **The join form (D134).** The join tools of attach ([slice-4a, the join form](../slice-4a-contracts/surfaces.md#the-join-form-d134)) run this command's own code with the project and role the operator accepted in the form. Only there, a pending offer for exactly that project and role is accepted with the pair, because the operator has just chosen it; the accept command is not handed to the model. A pending join or offer in another scope is never continued, cancelled or declined for the operator: the tool returns `join_choice_conflict` as operator work, with the existing cancel command for the operator. `enroll advance` itself is unchanged and still never accepts or declines an offer.
   - A pending unscoped (menu) entry matches any requested scope.
   - The last-named-scope guard ([Requested scope](#requested-scope-d107)) runs before the read, after the local pending-scope check. It compares the named project and role with the recorded pending scope, or with the requested scope when none is recorded or the recorded one may be an offer. At a menu (step 5) it runs again on the selected project and role, so a project the run worked out as the only open one is refused when another was last named, and no menu answer is sent.
   - **After the replays (D117).** A replay of step 2 can change the saved state, so the pending-scope check and the guard run again on the state that is read after it, before anything else is sent. A session that the replays saved in another scope is refused like a live session.
   - **A lost join in the requested scope (D117).** If the store holds an unanswered first `session.join` in the requested scope (no intent yet), that join can be the current one on the bus. Then neither the pending-scope check nor the guard refuses for the saved scope: the pinned read of step 4 decides, and the run follows the lost join or refuses with the choices for the join the bus returned. If no join has a saved intent, there is nothing to read, and the run sends the lost join in the requested scope again, never one in the saved scope. The guard then compares the lost join's own project and role. If several match, the newest counts. Without this, each of the two "continue" choices would be refused in favour of the other.
1. **Session present:** no join write. Read `wake.status --conversation C` and return `channel` or `ready`. When that read returns `ok` with a row for the saved session, the session is live, so no first join of the conversation is open (D117): the CLI removes every record left from first joins of the conversation, both unfinished acknowledgements and unanswered `session.join` records, with their pending entries. It removes only what was in the bearer store before the read was sent, and only if the same session is still saved. Both kinds of record go under their attempt lock, tried once, and only as the record is read under that lock ([Join flow](#join-flow)). A refusal removes nothing.
2. **Retained acknowledgement (F-01):** with no session entry, look in the attempt journal for an unsettled `governance.acknowledge` attempt whose `scope.conversation_ref` is `C`. Only a first-join acknowledgement qualifies (D111). One that belongs to an earlier session is skipped before the newest is chosen, and is left for the operator: its journal scope names a session, it has a continuity predecessor file (one that can't be read counts), or the pending join candidate for its intent replaces a session. One whose own pending entry (its credential copy) is gone is skipped too, and so is a `discarded` record; the pending join candidate for its intent may be gone (D117). If any exist, take the join that this client acknowledged last, which is the join of the newest record, and replay that join's records, newest first, before sending any join or new acknowledgement. A record of an older join is never replayed while a record of a newer join exists. Replay is the only path that can recover a committed acknowledgement, because the minted bearer hash refuses every later join (`checkJoinHash`). On `ok`, the replay settles the attempt, as in the attempt row "Re-run with `--attempt` and the server returns `ok`" of [`state-machines.md`](../state-machines.md), and the join's other records go with their copies; go to step 1. For a reply that isn't `ok`, first the facts in the reply decide what happens to the record, then its code decides whether the run goes on. The record goes, with its copy, only if the reply shows that the record's own join is over ([Join flow](#join-flow)): it names that join as over, or it isn't marked as `replayed` and names another open join. No refusal code removes the record (D117, which amends D114): the server can still run the original request later, so a refusal doesn't prove that it minted no session (agent-bus#272). After `choice_required` or `state_conflict` the run goes on to the join's next record, and reads the list again first, because the reply may have removed other records. After the last one, the run reads the conversation again and continues at step 3. There is one exception (D117): if one of these replies named the chosen join as over (`cancelled`, `expired` or `superseded`) and no pending entry of the conversation names a join at that read, the run ends at that reply, as it does after the pinned read of step 4: `restart` with that join in `data.intent` and the same `next_command`. It sends no join, because the first join of step 3 names no intent and could replace a join that another client has opened since. If a pending entry names a join, the run continues at step 4 with the pinned read. An entry of a lost join, which names none, doesn't change this: only a later run sends that join again. Every other reply to the replay that isn't `ok` keeps the attempt unless D117 settled the record, ends the run with that reply and sends no join. A reply carries an `--attempt` command only while the record exists. For `busy`, `interrupted` and `outcome_unknown`, `next_step.command` is the same `enroll advance` command; any other such reply, including `bus_unreachable` and `internal_error`, carries the replay's `--attempt` command. A code this client doesn't know is reported as `outcome_unknown`, and the attempt is kept. Only a check that fails before the replay is dispatched, for example `credential_missing`, carries its own command, if any; it keeps the attempt too. The attempt lock is held from the replay until the attempt is settled, so no other process replays it in between. A settlement that fails ends the run with that caller's error, even if the record was already unlinked. A caller that waited for that lock and finds that another caller has settled or discarded the attempt sends nothing: it stops with `busy`, and `next_step.command` is the same `enroll advance` command. A record that this run itself removed doesn't count. If the list, when it is read again, starts with a record that is newer than the chosen join's and names another join, the client went on to a newer join during the run: the run sends nothing more and stops with `busy` and the same `enroll advance` command. Older records that remain after the chosen join's are gone are passed over. **Scope (D107):** the replays run after step 0. When the pending join's scope conflicts with the request, step 0 refuses first, or, if the saved scope may be an offer or a lost join in the requested scope exists, no record is replayed and the read of step 4 decides; every record stays. Each replay also passes the last-named-scope guard itself: a record of a pending join in another project or role than the last named one is not replayed, the run ends with the guard's refusal and the attempt is kept for the "continue" choice. A record whose join has no pending entry left, and whose scope differs from the requested or the last named one, is passed over: there is no join to continue, the record stays, and a run that names its scope replays it.
3. **No pending entry:** send the **unscoped** first join `EnrollJoin(C, nil, "")`. This is the same request attach's first join sends. It is never scoped, even when `--project` and `--role` are both given (F-04). Under the bearer-store lock, `prepareSecret` reuses an existing unscoped entry's prospective bearer for `C`. So whichever of attach and `enroll advance` prepares second carries the same bearer hash, and the server returns the existing pending menu intent for that hash.
4. **Pending entry and its intent:** send the pinned read. **Pending entry with no intent** (lost reply): re-send `EnrollJoin` with the entry's scope, which reuses its bearer. **The pinned read is refused and names another open join `J`** of the conversation (D117, agent-bus#298): read the bearer store again and check once that `J` is ours, with a read that is pinned to `J`. It carries `choice: use_approved_clone` if `J` is `choosing_workspace`, and the credential of the first of these entries that exists: (i) an entry that names `J`; (ii) the entry of the newest unanswered first `session.join` of the conversation, which has no intent and no `replaces_session`, with the same scope as `J` (both without a scope counts as the same), because a lost join can have a new credential; an acknowledgement's copy is never used; (iii) the refused entry. For (ii) and (iii) the entry is found again by its attempt reference under the store lock; if it is gone by then, nothing is sent and the first refusal is returned. If no matching entry remains for (i) by then, the request goes out with a new credential, and the bus refuses it because it is pinned. The same check is sent when the refused read names the polled join itself in `choosing_workspace`. Every such request is pinned to `J` through `from_intent`, so it never starts a first join and never replaces another client's join. From a different clone, the workspace choice can replace this client's own join with a new intent, as the workspace step does. On `ok`, the entry takes the intent id that the reply returns and the run goes on with it. If the check is refused with `choice_required` or `state_conflict`, return the first refusal. Any other reply to the check that isn't `ok`, for example `busy` or `outcome_unknown`, ends the run as that reply. This happens once per run and counts towards the 5 requests of step 5, as do the automatic steps that follow it. The replays of step 2 don't count towards them. **Scope (D107):** a join `J` in another scope than the requested one is neither checked nor followed: the run refuses with the choices of step 0 for `J`, without the cancel choice unless the reply was `ok` or `J` is the join that was read, because `J` can be another client's. If it differs only from the last named scope, the guard's refusal is returned. If the read is refused with a `state_conflict` that names no join, and the saved join is in another scope than the requested one, the run refuses with the choices of step 0 for the saved join, because its acknowledgement was not replayed and it can have a session (D117).
5. Loop while the boundary is automatic (at most 5 requests per run):
   - **Menu (`available`):** choose the project: the requested project, else the only project offering an open role, else stop at `project`. A run that names neither a project nor a role, with no `--digest` and no remembered request, never takes the only open project: it stops at `project` (D134, [Requested scope](#requested-scope-d107)). Choose the role: the requested role; else, while the project's lead is vacant, none: stop at `role` with `next_command` null, also on a first call (D133); else `worker` on a first call only ([Requested scope](#requested-scope-d107)); else stop at `role`, with `next_command` the `--role worker` command when the worker shortcut applies and `worker` is open, and null otherwise. If that project and role is an open choice, answer the menu with `EnrollJoin(C, {P, R}, menuIntent)`. That answer reuses the menu entry's bearer through `from_intent`, and attach adopts the scoped candidate through its existing pinned-resume path. If it is not open, stop at `role` (or `project`) with the server's `full_roles`: no other role is joined. `next_command` repeats the requested scope; when a role was requested, running it again continues the join in the same conversation once a slot opens (D107). After a first call that named no role and found no open worker slot, a retry asks for the role. When the server sent `full_roles` and a named project or role is neither an open choice nor a full role, the result carries the warning `scope_not_found`. A menu of another join than this run's own can be another client's: the run never answers it (D117). When such a menu refuses this run's own menu answer, it is shown like any other menu, for the requested role only (D107); in every other case the refusal is returned as it is.
   - **Menu labels, order and commands (D133).** These are the `data.choices` of a run that stops at `project` or `role`. The server's join menu, its labels and the wake menu are unchanged. No command the menu hands back sends a join unless it names its role.
     - At `project`: one choice per open project, in the server's order, then the server's `Wait to be assigned`. A role the caller named is kept on every command, as before.

       | `P`'s lead | Label | Command |
       |---|---|---|
       | vacant | `P (lead vacant)` | `agent-bus enroll advance --conversation C --project P` |
       | held or not published, `worker` open, and the worker shortcut applies | `P` | `agent-bus enroll advance --conversation C --project P --role worker` |
       | anything else | `P` | `agent-bus enroll advance --conversation C --project P` |

     - At `role`, when no role was named:

       | `P`'s lead | Choices | Default |
       |---|---|---|
       | vacant | First `Lead P (vacant)`, command `agent-bus enroll advance --conversation C --project P --role lead`. Then every other open role of `P` in the server's order, with the server's label. Then `Wait to be assigned`. | None, also on a first call. `next_command` is null. |
       | held or not published, first call | As before D133: the open roles of `P` with the server's labels, then `Wait to be assigned` | Worker, named as `--role worker` (D107) |
       | held or not published, join opened by attach, and the worker shortcut applies | As before D133 | No join is sent. `next_command` is the `--role worker` command when `worker` is open. |
       | held or not published, any other started join | As before D133 | None. `next_command` is null (D107's fallback). |

     - Unchanged: a call that names a role; a project that publishes no lead; `full_roles`; every other boundary.
   - **`choosing_workspace`:** send one request with the current `workspace_ref`, `choice: use_approved_clone` and the join of the last `ok` reply in `from_intent`, with that join's credential (D117). It doesn't name the scope, so it can't start a join if another client's join has become current. If the state is unchanged, stop at `workspace`. If the bus refuses this request, the `workspace` poll of step 6 or the check of step 4 with `choice_required` and names the same join as `awaiting_approval` or `awaiting_acknowledgement`, the clone was approved in the meantime: send the pinned read of that join once more without the choice, and go on with its reply. This is one extra request, beyond the 5, in this case only. A refusal that names another join doesn't trigger this reread. A run that followed a join in step 4 doesn't send it, because the check carried the `workspace_ref`.
   - **`awaiting_acknowledgement` with `--digest D`:**
     - if D equals the presented digest, acknowledge (`intent`, `digest`; no nonce). On `ok`, go to step 1 (session).
     - if D never matched the digest this run's read presented, refuse with `acknowledgement_required` and show the current instructions. Nothing is sent.
     - **if the server refuses the acknowledgement with its committing `choice_required` (D matched the presentation, but the policy changed or the slot was lost after this run's read; F-06):** send one pinned reread. If it presents replacement instructions, return `acknowledgement_required` with the new instructions and digest, and do not acknowledge again in this run. If an unreserved join lost its slot, the reread returns the current menu and `full_roles`, and the run continues at the menu rule above. If the workspace is no longer mapped the reread returns `choosing_workspace`, and if approval is now required it returns `awaiting_approval`; the run continues from that state. A launch-bound join whose reserved seat has no slot is refused with `state_conflict` directly, with no reread, and that refusal is passed on.
6. If `--wait S` is above 0 and the boundary is `approval` or `workspace`: poll the request in R-01 at least 1 s apart until the deadline. Stop at the first change, refusal or `outcome_unknown`. Each poll names the join of the last `ok` reply in `from_intent`; at `workspace` it is the request of step 5 (D117).

**Convergence rule (D1, F-04).** Attach and `enroll advance` converge because the first join is always the same unscoped request, prepared under one lock with one reused bearer. Scope is chosen only by answering that one menu intent. Two scoped and unscoped first joins can therefore never mint different secrets. Both processes derive `workspace_ref` the same way from the workspace. A different workspace is the existing `choice_conflict`, not a second intent.

**Late unscoped join.** If attach's unscoped first join arrives after enrollment has answered the menu, a matching `bearer_sha256` returns that pending scoped intent instead of superseding it. A different hash keeps the existing path.

### Result (`--json`: exactly one JSON document on stdout)

| Code | When |
|---|---|
| `ok` | any boundary reached, including `ready` |
| `usage_invalid` | bad `C`, slug or digest form; `--wait` outside 0–30 |
| `acknowledgement_required` | `--digest` never matched the presented digest (local, nothing sent); or it matched, and the server refused the acknowledgement with `choice_required` because the policy changed after the read, and the one pinned reread presented replacement instructions. `data` carries the new boundary, nothing is acknowledged. A slot lost at acknowledgement is not this code. For an unreserved join the reread returns the current menu and `full_roles`, and the run follows the menu rule, normally `ok` at `role`; a workspace no longer mapped normally gives `ok` at `workspace`; a launch-bound join whose reserved seat has no slot gets the server's `state_conflict`, passed on |
| `state_conflict` | the requested scope differs from the conversation's session (no command and null `data`) or from its pending join (`data.choices`: continue, and cancel when the intent ID is known; no single command); the pending join is in another project or role than the last named one (`data.choices`: the two enrol commands; no single command); an offer for another scope than the requested one (`data.choices`: accept or decline). All are step 0 (D107), except that the guard's refusal also comes from step 2 when the kept acknowledgement it would replay is in another project or role, and from step 5 when the project and role a menu answer would select differ from the last named ones. Or the server refuses under the holder rule ([Join flow](#join-flow), step 4): a live or away session of the agent holds the conversation in any scope, a gone one only in the requested scope (passed through with its command), or the acknowledgement of a launch-bound join whose reserved seat has no slot (passed on; the intent stays `awaiting_acknowledgement`) |
| `choice_required` | the newest intent is an offer: `data` `{intent, choices}` with the accept and decline commands and no single command (step 0) |
| `outcome_unknown` | an inner write's outcome is unknown. `next_step.command` is the same `enroll advance` command (a rerun converges by I-1) |
| other bus or local refusals | passed through unchanged (`credential_missing`, `bus_unreachable`, `insecure_endpoint`, …) |

Success `data`:

```json
{
  "conversation_ref": "<C>",
  "boundary": "project | role | workspace | approval | acknowledgement | restart | channel | ready",
  "actor": "agent | operator | none",
  "intent": {"id": "j-…", "state": "…", "scope": {"project": "…", "role": "…"} },
  "session": "<session id> | null",
  "choices": [{"label": "…", "command": "<exact command>", "approver": "agent | operator"}],
  "waits": [{"message": "…"}],
  "full_roles": [{"project": "…", "role": "…", "limit": 0, "holders": 0, "message": "…", "command": "…", "approver": "operator"}],
  "instructions": {"project": "…", "role": "…", "digest": "<64 hex>", "quoted": "<instructions.Quote text>"},
  "next_command": "<exact next enroll advance command or null>",
  "waited_seconds": 0
}
```

- `instructions` appears only at `acknowledgement`. `quoted` uses `internal/wake/instructions.Quote`, the same rendering attach uses.
- At `project` and `role`, `choices[].command` holds `enroll advance` commands for the requested scope. Lead appears as a choice only while it is vacant, or as an explicit `--role lead` command (D133). The server's `Wait to be assigned` entry has no command (D107), so it is in `waits`, not in `choices` (D134).
- `full_roles` appears only at `project` and `role` (D107): the server's [full roles](#join-flow), limited to the requested project and role when they were given, and possibly empty. It is absent at every other boundary.
- **Status entries are not choices (D134).** In this projection only, an entry of the server's menu that has no command is a status entry: it moves from `choices` to `waits` as `{"message": <its label>}`, an object with no other member. `choices` then holds only entries with a command. `waits` is absent when there is none. The server's join menu, its labels, the wake menu's source and the supervisor's all-full detection are unchanged. The schema still accepts a null `command` in `choices`, so a result from a client older than D134 validates.
- `warnings` may carry `scope_not_found` at a menu, and at `channel` or `ready` the `acknowledgement_stale` warnings of the session's own status read, each passed on as received with its `command` (D107).
- At `approval` and `workspace`, `choices` repeats the server's operator commands verbatim, with `approver` `operator`.
- For a joined seat the recorded provider selects the boundary (D110). Codex returns `hand_polling`. Claude Code before its first prompt returns `awaiting_prompt`. Both return a null next command. Only a real channel prompt supplies a confirmation command.
- For `ok`, `next_step` is null and `data.next_command` is the agent's next `enroll advance` command, or null when none exists. Refusals, `outcome_unknown` and other envelope-allowed boundary codes retain `next_step.command`.
- Human output: one status line; each warning as `agent-bus: <code>: <message>` with its command, when present, on the next line; the quoted instructions when present; each choice as `<label>: <command>`; each `waits` entry as a status line, its message alone; each full role as `<message>: <command>`; and the next command. D134: no line carries an `(agent)` or `(operator)` tag. A command only the operator may run is followed by the line ``The operator runs this with `!`.`` A renderer that numbers choices, as the wake menu does, numbers only entries with a command; a status line is never numbered.

### Known limitations (D107)

Recorded under the lean rule after the WP03 and WP04 reviews (freeze row D107). G-1, an `--attempt` replay of a kept acknowledgement that skipped the guard of the last named scope, was fixed in the post-merge fix pass (2026-12-22): the replay now passes the guard. The whole-diff fix round (2026-12-22) made the guard compare the project as well as the role (D6-01) and made a project named alone after a cancel replace the marker (D6-02).

- **G-2.** A remembered-request file that is malformed, or written for another conversation, is refused by `enroll advance` but read as "no named scope" by attach's first-join check and by the acknowledgement check.
- **G-2r.** After a cancel marker, `session join --role` for another role is not recorded; an interrupted acknowledgement of that join is replayed by a later `enroll advance` without `--role`.
- **G-3.** Attach prints the two guard commands unnumbered. Choice 1's label reads as one step, but while a join in the other role is pending its command first returns the continue-or-cancel choices.
- **G-4.** The guard compares the last named scope with the locally recorded pending scope, not with the server's.
- **Lost file (A-3).** The guard reads the remembered-request file, so it does not act when the file is lost after the scope was named.
- **`session join`.** `session join --role` neither checks nor records the last named scope. Accepting an offer through `session join --choice accept_offer` does not update it, which costs one extra refusal, cleared by the continue command.
- **R3-3.** A cancel the agent did not run, once seen in a reply, clears a matching remembered request. **R3-4.** A request that names only a role is cleared by a cancelled join in that role in another project. In both, the marker is left and the next call that names no role asks.
- **Same-owner rewrite.** A rewrite of the file by its owning OS account is not detected; that account already controls the bearer store.
- **Failed marker write.** If writing the marker after a cancel fails, the cancelled scope stays readable and a later bare enrolment can select it.
- **Remaining guard bypasses (whole-diff review, agent-bus#307).**
  - **D6-03.** A first-join replay by `session join --attempt`, or by attach's retry, resends the saved selection without checking the last named scope.
  - **D6-04.** Two enrolment runs at once: a run that is already polling for its remembered scope can send its selection after another run has named a different scope.
  - **D6-05.** At attach's launch-bound first join the request is unscoped and the server fills in the reserved scope, so the guard has nothing to compare before the join starts.
  - **D6-06.** A late `session leave` or promotion reply clears the request file by conversation, so it can remove the file of a newer enrolment.
- **Cancel after a lost selection reply (D6-08).** When the reply to a menu selection is lost and the join it created is then cancelled, the restart command can keep polling the old menu.
- **Request file name (D6-11, agent-bus#307).** The file is named after the conversation reference. On Windows a reserved name or a colon (`CON`, `team:one`) fails, and on a volume that ignores case, references that differ only in case share one file.
- **Long retry command (D6-12).** With identifiers of the maximum length, a scoped retry command can exceed the envelope's 300-character limit for `next_step.command`.
- **Wake menu (W04-1).** A provider that stops reading stalls approval polling, as it already stalled menus: an approval can be missed before the intent expires.

### Secrets (FR-005, I-7)

No bearer, prospective secret, registration secret, launch proof or channel nonce appears on stdout or stderr. Digests and intent IDs aren't secrets.


## Join choices: agent-bus join choices (D134)

```text
agent-bus join choices [--json]
```

- **Operation.** `join.choices`, `GET /v1/join/choices`. Everyday class. It is internal: `agent-bus attach` calls it to build the operator's join form ([slice-4a, the join form](../slice-4a-contracts/surfaces.md#the-join-form-d134)), and no command the bus hands to an agent or an operator names it. It takes no option of its own. `agent-bus --help` lists it, because the default list holds every everyday and operator command by class.
- **Credential.** The agent credential, selected as for `session.join`: the base credential while the agent has no session.
- **Request.** No query member and no body ([`op.join.choices.request`](schemas/http/join.choices.request.schema.json)).
- **Result.** `data.pairs`, one item for every published role of every project the agent may see ([HTTP](schemas/http/join.choices.response.schema.json), [CLI](schemas/cli/join.choices.response.schema.json)):

  ```json
  {"pairs": [{"project": "…", "role": "…", "accepting": true}, {"project": "…", "role": "…", "accepting": false, "reason": "lead_taken | role_full | project_full | name_too_long | not_open"}]}
  ```

  `reason` is present exactly when `accepting` is false. `lead_taken`: the `lead` role has no free place. `role_full`: another role has no free place. `project_full`: the project is at its seat maximum; it comes before `lead_taken` and `role_full`. `name_too_long`: the calling agent's next name for the pair would be longer than 48 characters; it comes after the other three, because they say whether anyone can join. `not_open` is reserved; no policy state produces it yet. `project_full` and `name_too_long` are D135's, and amend D134.
- **Accepting.** The answer admission would give. It comes from the admission occupancy (`roleOccupancy` in `internal/membership/occupancy.go`): the role's holders and live reservations against its limit, with the reduced limit of a role that has active commitments. Since D135 it also covers the project's seat maximum and whether the calling agent's name would fit. It is not the join menu's holder count, so a role whose last place is reserved is not accepting.
- **Order.** Projects in the operator's project order. Within a project `lead` first, then the other roles in the server's order.
- **It writes nothing.** No join starts, no intent is created, changed or superseded, and no waiting-pool entry appears. The store revision and every intent are the same after the read as before it.
- **Codes.** `ok`; `busy` for a locked-out peer, as on every authenticated route; and the shared request and credential refusals in the schemas.

**Limits of the join form (D134).** The join form prevents accidents. It is not a security boundary. In normal use the operator, not the model, picks the project and role. A model with a shell could still run the join command (`agent-bus enroll advance --conversation C --project P --role R`) or drive the server itself, and a Claude Code `Elicitation` hook can answer a form with no form shown. No requirement claims otherwise.


## Agent names and the project seat maximum (D135)

- **Names.** A join from a session that commits without a launch (the join form, `enroll advance` or `session join` by command) creates an attended seat in the transaction that mints the session, and binds the session to it. The seat id is the agent's name, `<machine>-<project>-<role>-<N>`, and the join and acknowledgement replies, the roster and `session.status` report it as `session.seat`. The CLI `enroll.advance` result carries it as the optional `data.seat`.
- **Numbers.** N is one more than the highest number given for the project and role, skipping ids that exist, and is never given again. The same conversation keeps its name through away, a continuity rejoin and a resume inside the window. A new conversation gets the next number.
- **`seat_name_too_long`.** A join by command for an open pair whose name would be longer than 48 characters is refused `seat_name_too_long` (409, `data` null) and nothing joins. The acknowledgement that mints refuses the same way when the number gained a digit meanwhile. `join.choices` lists such a pair as `accepting: false` with `reason: "name_too_long"`. The join menu does not check the name.
- **Project seat maximum.** `projects.<P>.seat_maximum` in the admin settings (1 to 64; unset means no limit) bounds a project's holders and live reservations across all roles. Every admission that compares a role's room compares the project's too. A full project is refused as a full role is, with `reason: "project_full"` beside `limit`, `occupancy` and `source`, where `limit` is the project's maximum. `project_full` comes before a full role. A launch redeemed into a full project is `state_conflict` with `reason: "project_full"`, `seat` and the `seat status --seat` command, as for `role_full`. The join menu and `full_roles` use the admission occupancy, so `holders` counts live reservations too (amending D107).
- **Adoption** (amended 2026-12-27). The attended adoption of a named conversation (a seat `configure` with backend `attended` that records a joined session's conversation, in its project and role) succeeds, and the session keeps its join name. The adopted seat cannot launch (follow-up agent-bus#442). A conversation that an operator's seat only records (an adopted one) is the exception to **Names**: it joins with no name and no join seat, so `session.seat` is null, but it still counts toward the role limit and the project seat maximum.
- **Sessions from before D135** that had no seat stay unnamed: `session.seat` stays null for them. A session that was already seated keeps its seat (amended 2026-12-27).

## Project limits: agent-bus project limits (D135)

```text
agent-bus project limits [--json]
```

- **Operation.** `project.limits`, `GET /v1/project/limits`. Operator only: any other bearer is refused `forbidden` with `data.capability: "operator"`.
- **Request.** No query member and no body ([`op.project.limits.request`](schemas/http/project.limits.request.schema.json)).
- **Result.** `data.projects`, one item for each project ([HTTP](schemas/http/project.limits.response.schema.json), [CLI](schemas/cli/project.limits.response.schema.json)):

  ```json
  {"projects": [{"project": "…", "seat_maximum": {"value": 8, "source": "projects"}, "roles": [{"role": "…", "limit": 1, "source": "projects | built_in"}]}]}
  ```

  `seat_maximum.value` is null with `source: "built_in"` when the project has no maximum. A project with no published policy is listed with no roles.
- **It is a pure read.** It changes nothing, and there is no write surface: the values are set in the admin settings file and take effect at the next start.
- **Known limit.** The values are the configured ones. A role's limit is not shown reduced for active commitments.
- **Codes.** `ok`; `forbidden`; `busy` for a locked-out peer; and the shared request and credential refusals in the schemas.

## Sessions

A session's `state` is `idle` or `working` while live (equal to its
`presence`), then `away`, `gone`, `left` or `retired`. `presence` keeps its
last value afterwards. `last_notified_at` is the time of the session's latest wake
notification observation, or null. A session belongs to one assignee identity:
a later session of the same conversation (after it left or was retired) is a
different session and cannot act on the earlier session's claims or
obligations.

**Away** (D109). A session whose lease lapses without a confirmed stop is
`away`, not `gone`. It is neither live nor departed: it keeps its role's
slot, its conversation, its seat and every claim it holds `leased`, and the
roster excludes it. Its views carry `away: {since, held_until}`. `since` is
the lease deadline that lapsed. `held_until` is `since` plus the away hold, a
constant of 72 hours, which agent-bus#296 makes an admin setting. No flag,
policy member or tool changes it.
`held_until` is derived and never stored. The bus decides away, the hold's
end and the way back; a client only runs the command a reply gives it.

- **Return in place.** Before `held_until`, the session's first request with
  its own bearer on any session route returns it: `state` and `presence`
  become `idle`, then take any presence the request supplies; a lease starts;
  `returned_at` is set; the credential and `incarnation` are unchanged. This
  includes the reads `message.read`, `session.status` and `wake.self`, so a
  status-line request returns an away session. The return commits in its own
  step: a business refusal of the request rolls back only the request, and
  the session stays returned. An internal recheck never returns a session
  ([Expiry, rules and timing](#expiry-rules-and-timing)).
- **Return through `session join`.** A continuity join from an `away` session
  returns it too, rotates the credential and increments `incarnation`, as
  every continuity join does. Omitted `project`, `role` and workspace are
  taken from the session.
- **The hold's end.** At `held_until` the session becomes `gone` with the
  effects `gone` has always had: held claims stall, pending work raises
  `assignee_gone`, a bound seat becomes `uncertain`, and
  `retire_deadline` is `held_until` plus `retirement_seconds`. A request at
  exactly `held_until` gets the `gone` answer. A retirement window shorter
  than the hold changes nothing here: retirement still counts from
  `held_until`.
- **Other exits.** A confirmed stop, `session.remove`, revocation of the base
  credential and restore act on an `away` session at once, dated from that
  event and not from the old lease deadline.
- **Another session's request** never returns an away session. The roster,
  `work.assign` and a forced `work.cancel` judge the target's effective state
  at the request time without changing it.

**Resume** (D109). A `retired` session records `retirement: {cause, at}`.
`cause` is `rule` for stale-session retirement, where `at` is the
`retire_deadline` that passed, and `deliberate` for `session.remove`,
revocation and restore. A rule-retired session resumes through
`agent-bus session join --conversation <C>` with its own bearer when all of
these hold: the request time is at most `at` plus the resume window (a
constant of 7 days, inclusive, which agent-bus#296 makes an admin setting); its role's slot is free; and its conversation
is held by no other session of the same agent in any project or role. The
resume is a continuity join: the same session id, a rotated credential, an
incremented `incarnation`, `retirement` cleared, and the result carries the
project's current `expiry` (D103). Retirement releases no work, so the
resumed session keeps its stalled claims and pending assignments, and
continues a stalled claim through `work begin` with evidence. There is no
resume past the window and no operator approval that grants one.

| Caller's session | A session-route request | `session.join` with the session's own bearer |
|---|---|---|
| `gone`, or `retired` by rule and a resume would succeed | `session_expired`, `next_step.command` `agent-bus session join --conversation <C>` | the continuity join proceeds and rotates the credential |
| `retired` by rule and past the window, or its slot or conversation taken; or `retired` deliberately | `not_member`, `data.reason` `session_retired`, `next_step.command` `agent-bus enroll advance --conversation <C> --project <P> --role <R>` | the same refusal |
| `left` | `not_member`, `data` null, `next_step.command` null | `forbidden`, `data.capability` `base` (pipeline step 3b) |

The resume decision is one rule: a session-route request and a join by the
same session at the same time agree on whether the resume would succeed.

`<C>`, `<P>` and `<R>` are the session's own conversation reference, project
and role. When the old conversation is held by another live or away session,
`data` also
carries `fresh_conversation: true`: enrol in a new conversation. The command
text is the same; the member is the only signal. A revoked base credential
or a stale identity epoch fails authentication first, so those callers get
`unauthenticated` and the credential-recovery path, never `session_retired`.
On `not_member` with `session_retired`, the CLI removes exactly the stored
entry that received it ([CLI](#cli)), so the printed command enrols fresh.

**`session.refresh`.** Renews the lease; `presence`, when given, sets it.
The result carries the `session` and the project's current `expiry` (D103),
so a timer-only publication reaches a live session within one heartbeat and
needs no acknowledgement. The client updates its cached timers on any
difference.

**`session.leave`** (the session itself). In one transaction: the session
becomes `left`, its bearer is revoked, its mail is kept and every delivery it
holds `leased` becomes `stalled`. `effects`: `session_record` (`applied`),
`access` (`applied`), `addressed_mail` (`kept`), then its `work_claim`
entries.

**`session.status`** (a member of `project`, any role, or the operator). A
session of another project is `not_member`; an unknown project is
`not_found`. Returns the project's sessions ordered by role then session id,
optionally only `session`. `left` and `retired` sessions are listed only with
`include_departed=true`. `scope`: origin, project. The caller's own item
includes `readiness` with the same observation as `project.roster`, the
readiness authority. With no observation, the value and both timestamps are
null and `fresh` is false. Peer and operator-view items omit the member.
Peer readiness is available only through `project.roster` with the
`roster` grant. For a session caller with stale acknowledgements, `data`
also carries `stale_acknowledgements: [{scope, next_step}]` ordered project
first, then programs by id (D99). It is omitted otherwise and for the
operator.

**`session.remove`** (operator, or a session with grant `remove` in the same
project; an unknown session or one in another project is `not_found`).
`dry_run: true` changes nothing, carries no Idempotency-Key and returns the
preview plus `effects_sha256`, the SHA-256 of the RFC 8785 form of its
`effects`. **A removal is bound to its preview** (R-30, WP17 XV-18). The request
carries `expected_effects_sha256` when `dry_run` is false (required). A dry run
that carries it is `request_invalid`, reason `not_allowed`. After request
validation, the grant check and target lookup precede the digest comparison.
A session already retired with cause `deliberate` returns `unchanged` with
`effects` `[]` before the comparison. Removing a rule-retired session is an
effect, not `unchanged`: its `retirement.cause` becomes `deliberate`, so it
can no longer resume (D109). `session.status` with `include_departed=true`
shows `retirement` on a retired session's item to a reader allowed to list
it. An `away` session is removed at once, as a live one is. Otherwise, inside the removal transaction the server
recomputes the preview. A different digest returns `approval_stale` with
command `agent-bus session remove --session <id> --dry-run` and changes
nothing. For a session caller the command names its own conversation, so the
preview runs as that caller and not as the operator: `agent-bus session remove
--conversation <C> --session <id> --dry-run` (D111). A successful removal retires the session (record kept), revokes its
bearer, keeps its mail and moves every delivery it holds `leased` to
`stalled`, in one transaction. `effects`, in this order: `session_record`
(`will_apply`, then `applied`), `access` (`will_apply`, then `applied`),
`addressed_mail` (`will_keep`, then `kept`), then one `work_claim` per held
delivery in the order of their request messages' sequence (`will_apply`, then
`applied`). Targets are the session id, or the delivery id for `work_claim`.

**Rotation recovery** (R-05, R-35). When the stored session bearer for
conversation C answers `unauthenticated`, the CLI and a restarted
`agent-bus attach` look for a pending `session` entry for C whose
`replaces_session` matches that session. They first replay that entry's
attempt as `session join --attempt` does: try the retained request and retry
key with the stored session bearer, then retry once with the base bearer if
the first replay answers `unauthenticated`. The base-bearer replay can return
the saved `joined` result for the same session. On a verified `joined` result,
promote the pending bearer and settle the rotation attempt. A triggering
command that isn't a join then proceeds with the promoted bearer. A
triggering join isn't sent again: it returns the older rotation's receipt
unchanged and discards its own attempt, which the bus refused. It returns the
receipt even if that clean-up fails. If its own record couldn't be marked
`discarded`, one line on stderr gives the command `agent-bus session join
--attempt <attempt> --discard`. If there is no matching
pending entry or its replay is refused, a non-join command returns the
original `unauthenticated` and keeps the stored entry. An explicit join
can remove the stale entry and rejoin with the base bearer. Attach exits 2.

A fresh continuity rejoin on expiry whose only difference is a stale
acknowledgement returns `joined` with the session (D97); attach promotes the
pending bearer on that verified result and continues without exiting.
Attach also accepts a verified saved `awaiting_acknowledgement` continuity
reply with replacement policy and a null session from before D97. Attach
settles the saved receipt, keeps the stored session and pending bearer, and
continues with ordinary refresh and rejoin. It shows and sends nothing from
the receipt. A stale acknowledgement stays stale and the session gets the
ordinary reminder. Channel confirmation follows only the process-start
rule (D102).

## Observations

**`observation.report`** (session with grant `observe`). Keyed by
`observation_id` in the caller's scope: the same id with the same body replays
(`replayed: true`); with another body it is `retry_key_reused`. Two subjects:

- `wake_readiness`, value `ready` or `not_ready`: stored (`applied: true`)
  only if `observed_at` is later than the stored readiness observation's for
  the same session; otherwise kept only as its reservation (`applied: false`).
  `readiness` in the result is the stored readiness view after the report.
- `wake_notification`, value `notified`: the wake channel handed the provider
  a wake hint. Stored by the same rule; it sets the session's
  `last_notified_at`. `readiness` in the result is the current readiness view,
  or null.

## Messages

**Returned commands (D111).** A `next_step.command` named in this section
carries every required option. `<C>` is the caller's conversation reference,
and ids are the ones the refusal is about. A value that only the caller can
choose is one of five placeholders, always in single quotes: `'<outcome>'`,
`'<assignee>'`, `'<subject>'`, `'<message>'` and, since D135, `'<statement>'`
(the `--owner-seat` command of the `role_owner_ambiguous` refusal). The caller
replaces each with one quoted argument. A command never contains the caller's subject or body.

**Kinds in a project conversation.** `message send` takes `question`,
`progress` and `blocker`; `blocked` is accepted as `blocker` with warning
`kind_synonym`. `request` is refused `request_invalid` with `data`
`{"pointer": "/kind", "reason": "kind_not_allowed", "valid_kinds":
["question", "progress", "blocker"]}` and command `agent-bus work assign
--conversation <C> --assignee <S> --subject '<subject>' --body-file -` (`<S>`
is the addressed session when `to` is exactly one session id that names
another current session in the caller's project, and `'<assignee>'` otherwise);
`reply` and `response` the same with command `agent-bus message reply
--conversation <C> --reply-to '<message>' --body-file -`;
`note`, `proposal`, `decision`, `alert` and `instruction_changed` the same
with command null. A kind outside the request schema's list is a decoding
error: pointer `/kind`, reason `format`, no `valid_kinds`.

**`message.send`** (grant `send`). After the request pipeline's session
checks, `session` and `project` name the membership the sender expects. A
mismatch with the caller's current session or its project is `not_member`
(403) with `data` `{"reason": "membership_changed"}`. This check runs before the
kind rule and before any `to` entry is resolved. Nothing is written. A retry
carried into another session after a leave, removal or retirement is refused,
whether that session is in the same project or a different one. The CLI fills
both members from the conversation's current session entry, and its attempt
retains the body, so `--attempt` resends the original expectation. The CLI's own
membership binding ([CLI](#cli), attempts) refuses first. The server checks
the expected membership independently.

**Recipient scope:** every `to` entry (at most 32) resolves inside the sender's
own project only. Any session with `send`, lead or worker, may name explicit
sessions and role addresses alike, as the current system's default addressing
allows. Slice 1 leaves per-role addressing unrestricted. After the kind rule,
resolve each `to` entry in order:

- `role:operator` is reserved and never resolves to a project role, even one
  named `operator`. Slice 1 has no verified route to a human, so a send naming
  it is the explicit human handoff: `choice_required` (409) with `data`
  `{"pointer": "/to/<i>", "choices": [{"number": 1, "label": "Ask the operator directly; the bus has no verified route to a human in slice 1", "command": null, "approver": "operator"}]}`.
  Nothing is written. The pointer preserves the addressee.
- `role:<role>`: a role not in the policy is `recipient_unknown` with
  `data.pointer` `/to/<i>`; a role with no `idle` or `working` session other
  than the sender is `role_vacant`; otherwise it resolves to those sessions;
- a session id: the caller's own is `request_invalid` (pointer `/to/<i>`,
  reason `self_address`); one that does not exist, is in another project, or
  is `left` or `retired` is `recipient_unknown`; an `away` or `gone` session
  still receives.

One transaction commits the message (next store-wide sequence) and one
`pending`, `not_handed` delivery per resolved recipient, in `to` order with
role expansions by session id and duplicates removed. `data`: the message
(`to` as sent, kind canonical, `subject` null when absent, `reply_to`,
`outcome`, `work_ref`, `alert` null) and `deliveries` (`id`, `recipient`).
A send that recorded progress also carries `progress_recorded_for`:
`{request: <message id>}` when related progress from the assignee counted as
work activity on its begun request, or `{commitment: <cm- id>}` when a tagged
message was recorded as commitment progress. It is omitted otherwise, never
null; a replay returns the saved receipt.
Slice 1 provides no sent-history read. A sender that loses its local record
asks the recipient, which holds the delivery. Sent-history read is deferred
to a later slice (OI-55).

**`message.reply`** (grant `respond`). `reply_to` must name a message the
caller holds a delivery of, that is not a work request and not an alert; a
work request addressed to the caller is `reply_target_invalid` with command
`agent-bus work finish --conversation <C> --request <M> --outcome '<outcome>'
--body-file -`, naming that request.
Choosing between the two commands is the caller's responsibility (OI-54,
accepted). Other invalid targets are `reply_target_invalid` with command null.
The reply has kind `reply`, `to` `[<original sender's session>]`, `subject`
null, and one delivery. It closes nothing.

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
immediately before it answers**, after a notification and on a quiet
timeout alike. That check is an internal recheck and never returns an
`away` session: if the caller is `away` the read answers `ok` with empty
`items` and `more` false, renews nothing, and the caller's next request
returns it. If the session is `gone`, `left` or `retired` the read answers
with the current refusal (`session_expired` or `not_member`) and releases
nothing. `cursor` is the caller's cursor (0 until set). Reading changes no
delivery, cursor or message; it renews the reader's lease ([Lease
renewal](#expiry-rules-and-timing)). `scope`: origin, project, session.

**`message.ack`.** Every named delivery must be the caller's: an unknown or
another session's delivery is `not_found`, and nothing changes. A work request
is `state_conflict` with command `agent-bus work begin --conversation <C>
--delivery <D>`, naming the delivery that caused the refusal. Each `pending`
delivery becomes `acknowledged` (`applied`); an already acknowledged one is
`kept`. `cursor`, when given, raises the caller's cursor and never lowers it.
`unchanged` when nothing was applied and the cursor did not rise. `effects`
are `{kind: "delivery", target: <delivery id>, result}` in request order.

**`message.plan`.** `intent` maps to one kind and command: `assign_work`
`request` `agent-bus work assign`; `finish_work` `reply` `agent-bus work
finish`; `ask` `question` `agent-bus message send`; `report_progress`
`progress` `agent-bus message send`; `report_blocker` `blocker` `agent-bus
message send`; `reply_discussion` `reply` `agent-bus message reply`.
`data.scope_kind` is `project`. `assign_work` first requires a
[current lead](#transport) of the project. A caller without that
authority receives `forbidden` with `data.capability` `lead`.
Each intent also requires an effective grant (`assign` for `assign_work`,
`work` for `finish_work`, `send` for the three send intents, `respond` for
`reply_discussion`). A missing grant returns `forbidden` naming that grant.
Any other intent is `request_invalid` with
`data` `{"pointer": "/intent", "reason": "unknown_intent", "valid_intents":
[the six, in this order]}`. `scope`: origin, project, session.

**`message.delivery`.** The message's deliveries, in creation order. Visible
to the sender, to the operator, to sessions with grant `roster` **in the
message's own project** (all deliveries), and to a recipient (only its own).
Anyone else, or an unknown message, is `not_found`. A party (the sender, or
the recipient for its own delivery) gets the full `message` and the full
delivery, including `evidence`. For any visible delivery where the caller is
a nonparty, the delivery omits `evidence` and its notes
(`common#/$defs/delivery_detail`, nonparty branch). The operator and a roster
reader who is neither sender nor recipient get receipt metadata only,
including the message header (`common#/$defs/message_header`, which omits
`subject` and `body`). A party's departure (leave, removal, retirement or
`gone`) changes no visibility. A recipient still gets the full message of its
delivery at any consumption state. `scope`: origin, project.

**Request-related discussion.** `message.send` accepts optional
`relates_to: {request: <message id>}` only for `question`, `progress` or
`blocker`. Other kinds, including `request` and `note`, are `request_invalid`.
The parties are the assignee and the requester side: the requesting session
while current, otherwise the current successor lead. The caller must be a
party, and the bus resolves the recipient to exactly the other party. `to`
may be omitted, or name exactly that party; any other recipient list is
`request_invalid` with pointer `/to` and reason `relates_to_recipients`.
Unknown requests, another project's requests and nonparty callers uniformly
receive `not_found`, revealing no out-of-scope existence. Without a relation,
`to` remains required. Message read and stored-message projections retain
the relation. Related discussion never closes an obligation. Only related
`progress` from the assignee while leased counts as work activity; questions,
blockers, lead messages, heartbeats, reads and unrelated traffic do not.
Known limitation: while no requester side is current, assignee progress returns
`role_vacant` and does not reset the inactivity clock.

**Commitment progress.** `relates_to` may instead be `{commitment: <cm- id>}`
(exactly one member; `common#/$defs/relates_to`). The kind must be `question`,
`progress` or `blocker` (else `request_invalid`, pointer `/relates_to`, reason
`kind`), `program` stays refused (`/relates_to`, `program_address`), an
unknown commitment or one in another project is `not_found`, and a commitment
that is not active (kept or withdrawn) is `state_conflict`. Recipients:

| Case | `to` stored | Recipients |
|---|---|---|
| `to` named | as given | resolved by the ordinary rules |
| `to` omitted, a lead is live and the sender is not that lead | `["role:lead"]` | the live lead |
| `to` omitted, and the sender is the live lead or no lead is live | `[]` | none: recorded without delivery, `deliveries: []` |

Every accepted tagged message is progress for the commitment
(`last_progress_at`; unless paused, `clock_start` restarts and any episode
ends). Untagged messages never are. The work operations keep their surfaces
unchanged, but `work.assign`, `work.begin` (code `ok` only), `work.defer`,
`work.finish` and `work.cancel` (the cooperative request or the close) are
progress for every active commitment in the project whose `tracks` contains
the request's `work_ref` exactly (equality only; refs are never parsed).
Replays are never progress.

**Effect key and reconciliation.** Every delivery has a stable **effect
key**: the hex SHA-256 of the RFC 8785 form of `["handover", <delivery id>]`
(the literal keeps its name so keys stay stable across slices). Every external
effect made for the delivery (work the assignee submits to a destination)
carries this key as its idempotency key, and `work finish` accepts it
([Work](#work)). `external_effect` is null, or `unknown` once a forced cancel
withdrew the delivery without knowing whether its effect happened. The
delivery's `handover` member is a named seam: in slice 1 it is always
`not_handed` and `handover_epoch` stays 0. The handover facet is specified in
the [Slice 4 handover contracts](../slice-4-contracts/surfaces.md#handover).

**`message.reconcile`.** Checks: grant `reconcile` (else `forbidden`,
capability `reconcile`); the delivery exists (else `not_found`); the caller is
the delivery's recipient or a [current lead](#transport) of the message's
project (else `forbidden`, `data` null). Accepted evidence is recorded on the
delivery. D75 stages the `handover` facet for HTTP and CLI. The recipient or
a live current lead of the delivery's own project needs `reconcile` and
matching provider proof on execution and receipt replay. Operators and
runners have no independent delivery authority. Nonparty results omit
evidence and its notes, including on replay (R-36).

| Facet and outcome | Required state | Accepted evidence | Result |
|---|---|---|---|
| `handover`, `done` | `handover_uncertain` | Verified `provider_received` for the delivery's effect key | `handed` |
| `handover`, `safe_to_retry` | `handover_uncertain` | Verified `provider_rejected` for the key and disputed epoch, proving the dispatch can no longer take effect, or `provider_idempotent` proving enforcement under the key | `not_handed`, same effect key |
| `consumption`, `safe_to_retry` | `stalled`, obligation `open` | `holder_no_effect` only from the holder's conversation (its current session); `destination_absent` with the delivery's `effect_key`, or `destination_idempotent` with the `effect_key` **and** the destination's `reference` (its own record that it deduplicates under that key; a matching key alone is not enough, WP17 XV-16), from either caller | `pending`, same delivery id |

Evidence without the effect key where one is required (bare
`destination_idempotent` is never enough), with another key, or of the wrong
kind is `state_conflict` and changes nothing. Process exit and a missing
history entry are never evidence. Handover references resolve to trusted
provider records. Keyed handover replay returns the saved decision after
rechecking current authority and proof for the saved epoch. CLI recovery
may use only `--attempt`.

### Program messages

Use `message.send` with `program` to publish a `question`, `blocker`, `note`,
`proposal` or `decision`. The aliases `blocked` and `progress` publish
`blocker` and `note`, respectively, with a `kind_synonym` warning. Publish
a `reply` through `message reply`. A program send of kind `request` returns
`request_invalid` with `reason: kind_not_allowed`, the five allowed kinds
and `agent-bus work assign --conversation <C> --assignee '<assignee>'
--subject '<subject>' --body-file -` in `next_step.command`. Program messages create
and discharge no work obligations.

**Addresses.** Project sends require `to`, preserve the session-id and
`role:<role>` grammar, and refuse literal repeats with `duplicate_item`.
A project send naming `program:<id>` returns `request_invalid` with
`reason: program_address`. Its `next_step.command` depends on the send
(D111). With `relates_to` it is null, because a program send would show the
related message to the whole program. For a kind or alias that a program can
publish it is `agent-bus message send --conversation <C> --program <id>
--kind <K> --body-file -`, with the kind as sent and no other address. For
`request`, `reply` and `response` it is the wrong-kind command under
[Messages](#messages). Otherwise it is null. Other qualified entries in a project send return
`request_invalid` with `reason: format`.

Program sends accept session ids and only the qualified roles
`<project>:lead` and `<project>:worker`. An unqualified `role:<role>`
returns `request_invalid` with `reason: qualified_role_required`.
`program:<id>`, other qualified roles and malformed entries return
`request_invalid` with `reason: format`. These refusals identify the
entry as `/to/<index>`. An empty list or more than 32 entries is a format
refusal at `/to`. A self address is refused as `self_address`. Explicit
ineligible sessions and role addresses for projects outside the program
or roles absent from the policy or excluded by the filter return
`recipient_unknown`. A qualified role with no other eligible holder
returns `role_vacant`.

**Eligibility and snapshot (D98, 2026-12-20).** The program must exist. Two
predicates apply. An **admitted recipient** is idle or working, with a lease
deadline strictly after the current time, a project in the program and a role
it admits. Project standing and program acknowledgement do not matter. A
**participant** is an admitted recipient with an acknowledgement of the
current program digest. Admitted recipients are used for explicit targets,
role expansion, the program-wide snapshot, reply authors, delivery listing,
reading and acknowledgement, and program-change notices: a message addressed
to a seat is never hidden from it. The participant predicate governs only
the caller of program send, reply and history. Role expansion skips holders
that are not admitted. Expand entries in
input order and each role in session-id order, keeping the first occurrence
of each recipient. Store the original entries, including literal repeats.
If `to` is absent, take a session-id-ordered snapshot of every admitted
recipient except the sender and store `to: []`. A refusal anywhere in an
address list publishes nothing. The resolved deliveries and the retry
reservation commit in the same transaction as the message.

**Replies.** The persisted parent chooses the scope. Any eligible program
member can reply even if the parent was addressed to others. This is the
program exception to the M5 addressee rule. The reply goes only to the
author, who must still be an admitted recipient, and records the parent in
`reply_to`.
An unknown or unreadable parent, a caller's own message, an alert or an
ineligible author yields `reply_target_invalid`.

**Release.** The message conversation is `program:<id>`, which never
matches a project conversation, even when both ids are the same. Program
deliveries use each recipient's own inbox. A delivery stays hidden only
while its recipient is not an admitted recipient, and is released again once
it is.

| Operation on a program delivery | Rule |
|---|---|
| `message.read` | The recipient's inbox releases the item only while it is an admitted recipient. |
| `message.delivery` | A session must be the sender or a recipient and currently an admitted recipient. Otherwise the result is `not_found`. The sender sees all rows, a recipient sees its own row and the operator sees the header and every row. |
| `message.ack`, fresh or replayed | The recipient must currently be an admitted recipient for every program delivery in the batch. Otherwise the result is `not_found` and no change or saved effects are released. |
| `message.reconcile` | The `reconcile` grant is checked before the delivery lookup. A caller without the grant gets `forbidden` with `data.capability: reconcile`. A caller holding the grant gets `not_found` for a program delivery (D90, agent-bus#176). |
| Hosted handover claim and confirm | Program deliveries are never handed over. Claim, replayed claim and confirm refuse with `not_found` as specified in [Slice 4](../slice-4-contracts/surfaces.md#handover). They stay `not_handed` with empty evidence. |

**Retry and authority.** The retry scope is `["session", <sender session id>,
"program", <P>]` for sends and for replies whose persisted parent is in
program P. A matching request replays the original message and deliveries
only after access is rechecked. Fresh and replayed writes check the effective
grant first (`forbidden`), then program existence (`not_found`), project and
role admission (`not_member`) and current program acknowledgement
(`acknowledgement_required`). Project standing is not checked (D97). Fresh
sends resolve recipients after those checks. Fresh and held reads check
program existence, project and role admission and program acknowledgement
in that order.
The authority order above applies to sends and replays of accepted replies,
and a fresh reply to a parent in a program the caller cannot access returns
`reply_target_invalid`.
A missing or stale program acknowledgement returns `data.stale`
`[{"session": <caller>, "role": <caller's role>, "scope": "program:<P>"}]`
and the command
`agent-bus governance inspect --conversation <C> --scope program:<P>` with
the caller's conversation reference. A reply keeps target concealment for an
inaccessible parent, but the caller's own acknowledgement refusal is returned
unconcealed.

**History and listen.** `program.read` returns `{program, items, more, cursor}`.
Each item wraps one `message_view` as `{message}`. Messages are ordered by
store sequence, including messages addressed to other members. The cursor
is the last returned sequence or the supplied `after` for an empty page.
The default page limit is 50 and the maximum is 200. Reads leave inbox
state intact. With `wait_seconds` up to 60, an empty read can wait for new
messages. Every held snapshot rechecks access before releasing content.

**Program stale notice.** On a digest change, each live admitted recipient
holding a program acknowledgement for another digest, whatever its project
standing, receives one
`instruction_changed` system message in its project conversation. Its
body uses this exact text with the program, new digest and recipient's
conversation reference filled in:

```text
The instructions for program:<P> changed (digest <D>). Run "agent-bus governance inspect --conversation <C> --scope program:<P>" to read them, then acknowledge with "agent-bus governance acknowledge --conversation <C> --scope program:<P> --digest <D>".
```

## Work

**`work.assign`** (grant `assign`). The caller must be a
[current lead](#transport) of the project. Any other holder of `assign`
receives `forbidden` with `data.capability` `lead` before any assignee check.
The `assignee` must not be the caller's own session (`request_invalid`, pointer
`/assignee`, reason `self_address`) and must be a session in the project that
is not `left` or `retired` (else `recipient_unknown`, pointer `/assignee`).

**`allow_not_wake_ready`** (CLI `--allow-not-wake-ready`; F3): when true, the
eligibility rule ignores the wake-readiness reasons `wake_not_ready`,
`wake_stale` and `wake_unknown`, so a lead can assign a poll-only worker.
It waives nothing else: the lead check, the grant, the assignee's project and
state, `lease_expired`, `no_capacity` and `requirement_unmet` still apply, and
`data.reasons` lists only the reasons not waived.

Both authority checks are repeated inside the assignment transaction. The
eligibility rule ([Roster](#roster)) runs in the same transaction; an ineligible
assignee is `state_conflict` with `data.reasons`
and nothing is written. Otherwise one transaction commits the request (kind
`request`, `to` `[<assignee>]`, subject, body, `work_ref`), its delivery and an
`open` obligation `(request, assignee)` with the caller as requester.
`effects`: `message` (the request id), `delivery` (its id), `obligation`
(target `<request id>/<assignee session id>`), each `applied`.

The roster is a snapshot (`revision`, `observed_at`). A lead re-reads it before
assigning, and the assignment transaction rechecks the project, the grant,
the lead, the capacity and the readiness (unless waived), so a stale roster
never assigns an ineligible session.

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
supports the outcome: `completed` needs `recovered_result`. `failed` needs
`holder_no_effect`, `destination_absent` with the `effect_key`, or
`recovered_result` with the `effect_key` and the destination's failure
receipt as `reference` (R-11). `pending`, or `stalled` without such evidence,
is `state_conflict`. The CLI carries `--effect-key` and `--reference` with
`--evidence` (R-29). One transaction
commits the reply (kind `reply`, `reply_to` the request, `outcome`, `work_ref`
copied from the request, `to` `[<requester>]`, subject null, one delivery),
closes the obligation with the outcome and the reply id, acknowledges the
request's delivery and appends `evidence`, when given, to it. The session
becomes `idle` when it holds no other claim.

**A destination that does not deduplicate** (R-06). The effect key lets a
destination recognise a resubmission, but the bus cannot make it honour the
key. An assignee whose destination does not deduplicate never resubmits
after losing its claim: it finishes from what the destination recorded,
`completed` with `recovered_result`, or `failed` with `recovered_result` and
the destination's failure receipt. Claiming `destination_idempotent` for such
a destination is false evidence; the reconcile rule's demand for the
destination's own `reference` makes that claim checkable.

**`work.cancel`** (grant `assign`, still required but not sufficient). The request must belong to the caller's project (else
`not_found`). The caller must be the requesting session while current, or
that project's [current lead](#transport), including a successor lead.
Anyone else receives `forbidden`; a delegated `assign` grant alone is not
enough. The obligation must be `open` (else `state_conflict`).

With omitted `force` or `force: false`, a `pending` delivery is withdrawn and
its obligation cancelled immediately (D11/O4). This includes a begun delivery
returned to pending by `work defer`, whose holder declared no external effect
(PP-4). For `leased` or `stalled` work, one
transaction records `cancel_requested`, `cancel_requested_by`,
`cancel_requested_at` and optional `cancel_reason` (1–2000 characters), and
publishes an owner-composed `question` notice from the canceller to the
assignee only, with `relates_to: {request: <request id>}`. A left or retired
assignee gives `state_conflict`; use `--force`. The notice names
`work finish` and the `completed`, `failed` and `cancelled` outcomes. The
obligation stays `open`; the existing result adds
`data.cancellation_requested: true`. A second request with a new retry key
returns `unchanged` without changing the first request or sending another
notice; replay with the same key returns the original result without effects.

**With `force: true`:** allowed when the
delivery is pending and never begun, the assignee session is `away`, `gone`,
`left` or `retired` in its effective state at the request time, or the
delivery is `stalled`; otherwise `state_conflict`. A delivery still `leased`
by an away assignee is withdrawn like a stalled one (D10, O6, D109). The
cancel withdraws the named delivery only: it never returns, advances or
otherwise changes the assignee's session, whose lease record is unchanged.
One transaction closes the obligation as `cancelled` and withdraws the
delivery. `external_effect` is `unknown` if force closes ever-begun work,
otherwise null. Closing cancellation returns `effects`: `obligation`
(`<request>/<assignee>`), then `delivery`, each `applied`. The obligation
keeps its original requester and assignee. A withdrawn delivery can never
be begun, finished, reconciled or cancelled again (`state_conflict`).
Cancel and finish serialize: whichever terminal commits first wins.

**Cancelled finish.** `work.finish` accepts `completed`, `failed` or
`cancelled`. `cancelled` requires a recorded cancellation request, otherwise
`state_conflict` with `data.reason: cancel_not_requested`. Its holder and
stalled-recovery evidence guards are the same as `failed`. A cancellation
request still permits an honest `completed` or `failed` finish, and the
reported terminal outcome is the actual outcome.

**`work.defer`** (D5), keyed `POST /v1/work/defer` (HTTP 200). Request: `{schema_version, delivery,
no_external_effect: true}`. Only the holder of a currently `leased` delivery
at its current claim epoch may defer. A nonholder, nonleased or stalled
delivery is `state_conflict`; unknown delivery is `not_found`. A missing or
false declaration is `request_invalid`. One transaction returns the delivery
to `pending`, records `last_defer {at, by}`, resets `pending_since`, removes
the inactive deadline and arms a fresh not-begun deadline with the project
threshold captured at arming. It keeps the obligation open and capacity
reserved, clears the claim without resetting its epoch, and leaves the
session idle when it holds no other claim. Result: `ok` with
`data {delivery: <delivery id>, state: "pending"}`; keyed replay repeats no
effect. Work can then be begun again.

**Inspection.** These work-read inspection facts are descoped from slice 3 to a follow-up (#182); not implemented. The existing nonconsuming `work.read` projections add optional
`cancellation {requested_by, requested_at, reason?}`, `last_defer {at}`,
`stall {rule, since}` and, on an open obligation, the open `waits` on its
delivery (see **Request hold**). Stall is computed from messaging facts and membership
status, without reading manager alerts. Assignees and authorized leads,
including successor leads, use the existing work-read then message-read flow.

**Capacity proposals.** The keyed `POST /v1/capacity/request` (HTTP 200),
`capacity.request`, takes `{schema_version, role, proposed_capacity, reason}`
from a project member holding the `send` grant. The role
must exist in the caller's project policy (otherwise `request_invalid` at
`/role`), `proposed_capacity` is an integer 0–64 and `reason` has 1–2000
characters. A missing grant is `forbidden` and a departed session `not_member`.
A stale acknowledgement never refuses (D97): the request, its replay and the
read return `ok` with the `acknowledgement_stale` warning. The keyed write
returns `ok` with `data.proposal` containing `id` (`cp-` plus 26 lowercase
alphanumeric characters), `role`, `proposer` (session id), `proposed_capacity`,
`reason` and server time `at`. One live proposal is kept per (project, role,
proposer); a new proposal replaces it with a new ID. `capacity.read`
(`GET /v1/capacity/read`, HTTP 200) takes no query parameters and returns
`data {proposals, effective: [{role, capacity}]}` for the caller's project
only, proposals ordered by role then `at` and `effective` in policy order. Any
project member may read, including the current lead; a
proposal for a role no longer in the policy still reads, without an
`effective` entry. Neither operation takes a project: another project's
proposals cannot be named. Proposals are advisory only: neither operation
changes effective capacity, roster eligibility or assignments. Existing
configuration authority applies changes.

**Commitments.** The keyed `POST /v1/commitment/create` (HTTP 201),
`commitment.create`, takes `{schema_version, owner_role | owner_seat,
statement, tracks?, project?}`: exactly one owner (`request_invalid` at
`/owner_seat` `not_allowed` for both, at `/owner_role` `missing` for neither),
`statement` of 1–2000 characters and up to 32 unique `tracks` of 1–200
characters, compared for equality only. Checks run in this order, on replay
too: a departed session is `not_member`, then authority. A stale
acknowledgement never refuses (D97, amended 2026-12-21, agent-bus#250): create,
keep, withdraw and read, fresh or replayed, return `ok` with the
`acknowledgement_stale` warning. The project's current lead may
name any owner; any other member only its own seat or its own role, otherwise
`forbidden` with `capability: lead`, without saying whether the seat exists.
The operator must name `project` (`/project` `missing`; an unknown project is
`not_found`); a session naming it is `/project` `not_allowed`. An owner role
must be in the project's policy (`/owner_role` `unknown`). At creation the role's
limit, before any hold for commitments it already owns, must be 1 and the role
must have at most one holder, counting holders and not reservations, or the
request is refused `role_owner_ambiguous`
(409; see [Admin settings](#admin-settings-d112)); an owner seat must be configured for the
project (`/owner_seat` `unknown`, also for another project's seat). The result
is `data.commitment`, a `commitment_view`, the stored record without
`schema_version`: id `cm-` plus 26 lowercase alphanumeric characters, the
record metadata (`revision`, `generation`, `created_at`, `updated_at`,
`last_change`), `state: active`, ladder `stage: none`, `episode: 0`,
`clock_start` the creation time, `created_by` the creating session id or
`"operator"`, and `owner_session`, the owner's live session or null.
`commitment.read` (`GET /v1/commitment/read`, HTTP 200) takes optional
`commitment` and, for the operator only (required, refused for a session),
`project`, and returns `data.commitments`: the project's commitments ordered by
creation time then id, or the one named. Any member may
read; an id of another project is `not_found`. No record, view or log carries
bearer material: operator writes record `"operator"` in `created_by`, `end.by`,
`pause.source` and in the record's `last_change.actor`.

Every `commitment_view` of an active commitment also carries three derived
members, none of them stored (D108, declared-waits WP03). `waits` lists the ids
of the open waits that hold the commitment, in declaration order then id, and
is omitted when there are none. `next_stage` (`quiet`, `unresponsive` or
`abandoned`) and `next_due_at` give the one stage the ladder will enter next
and its deadline, computed by the same function the sweep uses from the
thresholds in force at the read; both are omitted when no stage is due (an
ended commitment, or `abandoned` with no hold). `ladder.due_at` is different:
it is the deadline that triggered the *current* stage. `commitment.read` adds
`actions` to each active commitment: the lifecycle operations the bus would
accept from the caller now, each as `{operation, command}` plus `needs` when
the caller must supply a value. `command` is an `agent-bus` command line
(1–300 characters) that leaves out each flag named in `needs` (`--evidence-ref`
for keep, `--reason` for withdraw and pause): run unchanged it fails the CLI's
required-flag check and sends nothing, so no placeholder can end a commitment.
An action without `needs` (resume) is complete as given. D111's rule for
returned commands (every required option, quoted placeholders) governs
`next_step.command`; an action's `command` follows this paragraph instead.
Keep is listed for the
owner, withdraw for the current lead or the operator, and pause or resume
(whichever applies) for the operator; the list is decided by the authorizers
the operations themselves run, and is omitted when it would be empty.

The four lifecycle writes are keyed, answer HTTP 200 with
`data.commitment` (a `commitment_view`) and take `commitment`, a `cm-` id. A
session finds only its own project's commitments (another project's id is
`not_found`); the operator names the commitment by its globally unique id and
takes no `project`. A replay re-runs membership and authority before
returning the saved result. `commitment.keep` (session) takes
`evidence_ref` (1–200 characters, required, compared for equality only): only
the owner may keep, the session holding the owner role or sitting in the owner
seat, otherwise `forbidden` with `capability: owner`. `commitment.withdraw`
(session or operator) takes `reason` (1–2000 characters): the project's
current lead or the operator, otherwise `forbidden` with `capability: lead`.
Both end an `active` commitment from any stage, paused or not: `state` becomes
`kept` or `withdrawn`, `end` is `{by, at, evidence_ref}` or `{by, at, reason}`
(`by` the session id, or `"operator"`), `pause` is null, and the ladder is never
evaluated again. A commitment that is not `active` is `state_conflict`.
`commitment.pause` (operator only; `reason`, 1–2000 characters) holds the
clock: `pause` becomes `{source: "operator", reason, since}`; a commitment
already paused by the operator answers `unchanged`, and one paused with
source `away` takes the operator's source and reason. `since` is the pause time, or the start of the
held spell when an open wait or an away pause already holds the commitment, so a pause never
moves the away limit. The bus itself sets
`{source: "away", reason, since}`, with a fixed `reason`, on an unpaused active commitment when its
owner's session goes away, and on a commitment created while its owner's
session is away; a vacant owner keeps the owner-unreachable ladder. The
owner's return clears only a pause whose source is `away` and then restarts
the ladder as `commitment.resume` does; an operator pause is left alone. At
`held_until` the `away` pause clears and the ladder proceeds as for a gone
owner (D109). `commitment.resume` (operator only) clears
`pause`, sets `ladder.clock_start` to the resume time and returns the ladder to
`stage: none` with every stage member cleared and `episode` kept; a commitment
that is not paused answers `unchanged`. It clears an `away` pause too, and
the bus does not pause that commitment again until the owner's next lapse.
While an open wait still holds the
commitment, resume clears `pause` and leaves the ladder as it is: resume never
ends a wait's hold. A session bearer on pause or resume is
`forbidden` with `capability: operator`. No commitment operation assigns,
reassigns, pauses or changes work, claims, seats or sessions.

**Waits.** `wait.declare` creates an open wait on an active commitment for
its owner, the project's current lead, or the operator. On a request, only
the holder of the begun delivery or the operator may declare. The subject
names the commitment or request. For a request, the bus resolves the holder’s
delivery and checks any supplied delivery against it. An operator declaration on
a request requires exactly one leased, open obligation. A subject or awaited
record in another project, or a project outside the caller's membership,
returns `not_found`. A retry rechecks the same authority.
For a saved declaration that is membership, the subject in the caller's
project, the owner or current lead for a commitment subject and the caller's
lease for a request subject, not the commitment's state or the awaited event:
an authorized retry after keep, withdraw or the awaited event's end returns
the saved receipt.

A new declaration that awaits a commitment that is no longer active, or a
request with no open obligation left, is `state_conflict`: the bus has already
recorded that end and applied it to the waits open at the time, so the wait
could only expire. A retry of a saved declaration is not checked for this.

When a subject or awaited commitment cannot be found or used, the refusal
points to `agent-bus commitment read --conversation C` for a member or
`agent-bus commitment read --project P` for the operator. For a request,
a member can inspect its assigned deliveries with
`agent-bus work read --conversation C --view assigned`. An awaited commitment
that has ended is named: the same `commitment read` command with
`--commitment ID`. An awaited request that has ended is shown where the caller
can see it: `agent-bus work read --conversation C --view requested` for its
requester and `--view assigned` for an assignee. A caller that is neither is
given the read of the subject it holds: `commitment read` with the subject's
`--commitment ID`, or the assigned view for a held request (no command for the
operator there). These commands use the caller's authorized scope: a
session's command always carries its `--conversation`.

The deadline must be in the future. A member may declare up to 86400 seconds
ahead, or 259200 for an awaited operator decision. The operator may extend
past either cap. A deadline outside the permitted range returns
`request_invalid` at `/deadline` with reason `deadline_too_far` and
`data.latest_deadline`, the latest allowed RFC 3339 timestamp. A deadline
that is not in the future never gets a command: the caller chooses a new time.
`waitMaxSeconds`, `waitOperatorMaxSeconds` and `waitRenewals` (one renewal)
are admin settings held as code defaults pending the agent-bus#252 config file.
The reason and awaited ref each occupy 1–512 bytes. External and operator
refs are opaque and compared exactly.

`wait.renew` and `wait.clear` accept the declarer’s seat, the commitment
owner or current lead, the delivery holder, or the operator. The wait must
be open: an ended wait is `state_conflict`, with the caller's history view
`agent-bus wait list --conversation C --state all` (`--project P` for the
operator). One session renewal is available across all waits for the same
project, subject and awaited event, including ended waits. After that,
`forbidden` with reason `renewal_limit` and `capability: operator` gives the
operator’s renewal command, `agent-bus wait renew --project P --wait ID
--deadline D`, with the deadline that was asked for, even one past the session
cap. That command names the operator's credential by design: it is a handoff.
While the budget remains, a session renewal to a future deadline past the cap,
refused with `deadline_too_far`, carries the complete command `agent-bus wait renew --conversation C --wait ID
--deadline D`, where D is `data.latest_deadline`.
A session renewal of an open wait to a future deadline at or before its
current one returns the wait unchanged and charges nothing: a renewal cannot
shorten a wait, and `wait.clear` ends one early.
The budget also binds `wait.declare`. A session's new declaration for the
same project, subject and awaited event with a deadline later than the latest
deadline already given to any of those waits, open or ended, is a renewal.
While the budget remains it is accepted and charged: the new wait starts with
`renewals: 1`. With the budget spent it gets the same `renewal_limit` refusal,
checked before the session cap, so the deadline asked for reaches the operator
even when it is past that cap.
Its command renews the open wait of that event with the latest deadline, to
the deadline asked for, and is null when none is open. The first declaration
for an event, and one with a deadline up to that latest one, are not charged.
Operator extensions and declarations do not consume the budget and are not
bound by it. Clearing records the actor
and optional reason. An operator can meet an operator-decision wait by
supplying `decision_ref`.

A member’s `event.report` meets each open external wait with the exact ref
in that member’s project. It returns the ref and the matching wait ids in
declaration order, breaking ties by id. An unmatched report returns an empty
`met` array. Keeping an awaited commitment or completing an awaited request
meets its waits. Withdrawing the commitment or failing or cancelling the
request fails its waits. Ending a subject clears its own waits.

**Commitment hold.** A commitment is held while it is paused or any open wait
names it as subject; the hold is derived at each check and nothing is stored
for it. The held spell starts at the earliest of `pause.since` and the open
waits' `spell_start`. An open wait whose deadline has passed is ended by the
sweep as `expired` with `end.by: "rule"` (internal rule `wait_expired`; it
writes no alert of its own, and at one instant it is applied after the
commitment rules, so an away-limit abandonment wins a tie). The same
transaction that ends a commitment's wait applies the end to the commitment:

| Wait ends as | Another hold remains | Last hold, stage `none` | Last hold, stage `quiet` or `unresponsive` |
|---|---|---|---|
| `met` | progress: clock restarted, episode closed, also under a pause (`pause` and its `since` stay, so the away limit does not move) | the same | the same |
| `cleared` | nothing | `clock_start` = the end time | `entered_at` = the end time |
| `expired`, `failed` | nothing | enters `quiet` at once: one owner prompt, one lead alert (`due_at` is the wait's deadline for `expired`, the end time for `failed`) | `entered_at` = the end time |

Nothing changes at stage `abandoned`.

A work step can both count as tracked progress for a commitment and end its
wait: a finish or a closing cancel of a request whose `work_ref` the
commitment tracks and which the commitment awaits. The tracked progress is
applied first and the wait's end second. After a failed finish or a cancel
the commitment therefore has `last_progress_at` at the step's time and, when
this ends the last hold, is at stage `quiet`, with the prompt and alert that
the failed wait raised.

**Request hold.** A begun request is held while any open wait names its
delivery; the hold is derived, as for a commitment. Declaring the wait removes
the delivery's `inactive` deadline in the same transaction, and while held no
activity arms it: related progress from the holder is still recorded, and its
receipt still carries `progress_recorded_for`. `work.read` lists the open
waits on each open obligation as `waits` (`id`, `awaited`, `deadline`,
`renewals`), in declaration order then id, omitted when there is none.

A wait on a request becomes terminal at once when it ends. The delivery's
`inactive` rule changes only if the request is still open and leased to the
wait's declarer (its seat, or its role when the wait recorded no seat; an
operator's wait needs only the lease):

| Wait ends as | Another wait still holds the delivery | Last hold |
|---|---|---|
| `met` | progress, as related progress from the holder: the end time becomes the last activity, any recorded stall is cleared and a new episode opens; no deadline is armed | the same, and the inactive window restarts at the end time |
| `cleared` | nothing | the inactive window restarts at the end time in the same episode; nothing is raised then. If that episode's stall was already raised, the window's end raises no second alert and `stall.since` keeps its original value |
| `expired`, `failed` | nothing | the `inactive` stall and alert are raised at once in a new episode (`since` and the alert time are the wait's deadline for `expired`, the end time for `failed`). The holder is sent its own copy of the alert, once, as well as the lead; a holder that is the live lead gets one. No new deadline is armed until the holder's next activity. If the holder is away (D109), nothing is raised and no deadline is armed (wording corrected 2026-12-23, lead ruling m-1vnk4tyquot33nf3wbspuf5hvx: `Raise` returns early for an away holder) |

Ordinary `inactive` alerts, raised by the window with no wait involved, still
go to the lead only.

When the holder gives the delivery back to `pending` (`work.defer`, or
reconciliation's `safe_to_retry`), the same transaction clears its open waits
with `end.by: "rule"` and raises nothing; beginning again arms `inactive` as
usual. Closing the request clears its waits the same way. A hold never
changes a claim, a consumption state or an obligation.

`wait.list` returns `data.items` ordered by declaration time, then id.
It defaults to open waits and accepts `state=all` and an awaited `kind`
filter. A member sees its project. An operator may omit `project` to list
across projects. Successful calls by a member with a stale acknowledgement
carry the `acknowledgement_stale` warning. Records and views contain no
bearer material. The declarer is a role with an optional seat or the literal
`"operator"`. Operator writes stamp `last_change.actor` as `"operator"`.

**Only `work finish` discharges**, apart from a cancel. A discussion reply,
a read, an acknowledgement, an external-effect submission or a finish of
another request never closes an obligation; an obligation never expires.

**`work.read`.** `view=requested`: obligations whose requester is the caller,
and, for a [current lead](#transport) of the project, also every
obligation of the project whose requester session is no longer live,
each with its original `requester`; `view=assigned`: whose assignee is the
caller's session. Ordered by request
sequence. `scope`: origin, project, session.

## Roster

**Eligibility** of a session for work, every reason that applies, in this
order:

| Reason | When |
|---|---|
| `lease_expired` | the session is `away` or `gone`. It is checked first, before any check that needs a live session |
| `wake_not_ready` | its readiness is fresh and `not_ready` |
| `wake_stale` | it has a readiness observation that is not fresh |
| `wake_unknown` | it has never reported readiness |
| `seat_paused` | reserved for the deferred slice-4 seats; never produced in slice 1 (a slice-1 session has `seat` null) |
| `no_capacity` | its role's `capacity` minus its `open` obligations is 0 or less |
| `requirement_unmet` | its role lacks the `work` grant, or a roster filter (`machine`, `provider`, `capability`) does not match its agent |

An eligible candidate may carry `notes`, informational codes that never
exclude it. `acknowledgement_not_current` marks a candidate whose project
acknowledgement is missing or stale for the effective policy (D97).

**`project.roster`** (session with grant `roster` or operator). Both forms
require `role` and return `not_found` when the project policy has no such role.
A session reads its own project. Supplying `project`, including its own
project, returns 400 `request_invalid` at `/project` with reason `not_allowed`.
A session's candidates are the project's sessions in that role that are
`idle`, `working`, `away` or `gone`, each judged in its effective state at
`observed_at`. An away candidate's `excluded` row also carries
`away: {since, held_until}`. `eligible` lists those with no reason, ordered by
open obligations (fewest first), then `idle_since` (earliest first; working
sessions after idle ones), then session id; `excluded` lists the others with
their reasons, by session id. `idle_since` is set when the presence becomes
`idle` (mint, a refresh from `working` to `idle`, the last claim released),
unchanged by an idle-to-idle refresh, and null while working. `available`
lists bare agents with an `available` join intent, one entry per agent (its
oldest such intent), by `waiting_since`, then agent id.
Each entry carries an opaque `selection` for use with `session.offer`.
`waiting_since` is the server time at which the intent last entered
`available`: its creation in that state, or its return to it when a mint guard
fails (OI-37). It restarts on every return. `revision` is the store generation and `observed_at` the server time. An empty `eligible` adds warning
`no_eligible_candidate`. `scope`: origin, project.
An eligible candidate carries `commitments`, the ids of the project's active
commitments (see **Commitments** under Work) its seat or role owns (by `created_at`, then id),
present only when non-empty. It is a fact: it never excludes a candidate,
changes its order or raises an alert.
An eligible candidate also carries `waits` (D108, declared-waits WP06), the ids
of the project's open waits (see **Declared waits** under Work) held for it or
declared by it, by declaration time, then id: a wait whose subject is a
commitment its seat or role owns, a wait whose subject is a request delivery
it holds the lease on, and a wait its seat declared. The member is omitted
when there are none, never null. It is a fact in the same sense as
`commitments`: no exclusion, no ordering, no alert, and never another
project's wait.
An `excluded` row carries `waits` by the same rule, omitted when empty: a
member with no capacity left is the one most likely to be waiting. Its
`reasons` and its place in the list do not change.

The operator supplies `project`. Omitting it returns 400 `request_invalid`
at `/project` with reason `missing`. The operator response data contains
`observed_at`, `revision`, `role` and `available`, plus `away` when the role
has away sessions: `[{session, since, held_until}]` by session id, and
omitted when there are none. Each waiting entry
includes `agent`, `waiting_since` and `selection`. The waiting list can be
empty, and the envelope's `warnings` and `exclusions` are always empty.
`scope` carries the origin and project.

`work.assign` applies the same rule in its own transaction ([Work](#work)).

## Stall alerts

The manager raises an alert as one message of kind `alert` from the system
sender (`{"kind": "system", "component": "manager"}`), `to` the project's
first [current lead](#transport) in storage-key order, with one delivery
and the `alert` event (`rule`, `delivery`, `request`, `episode`; a
`session_away` event has `session` and `away` in place of `delivery`). With no
current lead, the record is held undelivered (`manager/alerts` with
`message` null).

On a current lead's mint or continuity rejoin, the same transaction
delivers held alerts for episodes that are still open to that session.
At startup, catch-up runs first, then the session lease floor is applied,
then held open alerts are published to the first current lead.
Republishing `lead` alone leaves held alerts undelivered and can send
`instruction_changed` messages.

A signal message is an alert of rule `external_signal` with its own
recipients and wording ([External signals](#external-signals-d128)); the
rest of this section does not apply to it.

There is one alert per rule, delivery and episode. An episode ends when
the delivery leaves the condition. For `inactive` and `assignee_gone`, the
persisted positive `episode_seq` starts at 1 on assign or migration and is
never reset. Begin, defer, related progress from the assignee and assignee
return each increment it, and so does a lapse to `away` that ends an active
`inactive` stall on the holder's leased claim. Existing rules keep their episode values:
`not_begun = claim_epoch + 1`, `delivery_stalled = claim_epoch`.
Retained alerts publish only while their rule-specific episode remains open:
not-begun requires pending and a current assignee; delivery-stalled requires
stalled; inactive requires leased at the same episode_seq; assignee-gone
requires pending, a noncurrent assignee and the same episode_seq. A gone to
retired transition raises no second alert. Assignee return re-arms pending
not-begun detection and increments episode_seq.

| Rule | Condition | Subject and body |
|---|---|---|
| `not_begun` | a work delivery still `pending` the stall window after its request, while the assignee is live | `Work not begun` / `Assigned work has not been begun within the stall window.` |
| `delivery_stalled` | a work delivery becomes `stalled` | `Stalled delivery` / `A work delivery stalled because its holder lost live authority. Let the assignee resume or finish it, reconcile it, or cancel the work.` |
| `inactive` | leased work with no assignee-related progress for `stall_inactive_seconds` (optional, default 3600; range 1–31536000) | `Work inactive` / `Begun work has had no related activity within the stall window.` |
| `assignee_gone` | pending work with an open obligation whose assignee becomes gone, left or retired | `Assignee gone` / `Assigned work has not been begun and its assignee is no longer current.` |
| `session_away` | a session's lease lapses and it becomes `away` | `Session away` / `Session <S> (<role>, seat <seat or none>) went away at <T>; its claims are held until <T+hold>.`, then a line break and the inspection command |
| `seat_unready` | launch missed enrolment or a bound, unheld session exhausted its away hold | `Seat unready` / `The launch missed enrolment.` or `The session exhausted its absence hold.` |

`session_away` (D109) is informational and needs no action. Its record is
keyed by the session and its `away_episode`, so each lapse raises one note
and a restart raises no second one. The record stores its own subject
(`away`: project, role, seat, `since`, `held_until`). `<S>` is the session
id, `<T>` is `since` and `<T+hold>` is `held_until`. The text is past tense
because the note can be read after the session has returned. It is published
to the live lead at the lapse. With no live lead it is retained and published
on lead arrival, even when the session has already returned or the away
session was the lead itself; it closes only when its message commits. A
message has no `next_step`, so the inspection command is the last line of
the alert body, after one line break. It is rendered at publication, not at
the lapse, with the receiving lead's own conversation reference:
`agent-bus session status --project <P> --conversation <lead's C> --session <S> --include-departed`.
While a session is `away` no stall alert is raised for its work: at the
lapse its `not_begun` and `inactive` clocks stop, an active `inactive` stall
ends and open unpublished episodes close. A return re-arms both clocks from
the return time (`returned_at`) with a new episode. `delivery_stalled` and
`assignee_gone` follow at `held_until`. Lead absence opens once, at the
lapse, and is not reopened at `held_until`.

The settings file also accepts five optional commitment thresholds. The
default applies where the file states none.

| Member | Range | Default |
|---|---|---|
| `commitment_window_seconds` | 1–31536000 | 3600 |
| `commitment_unresponsive_windows` | 1–100 | 3 |
| `commitment_abandoned_seconds` | 1–31536000 | 86400 |
| `commitment_away_limit_seconds` | 1–31536000 | 259200 |
| `lead_absent_seconds` | 1–31536000 | 600 |

The effective `commitment_unresponsive_windows` and `lead_absent_seconds` are
the maximum of the project's value (or default) and the highest floor of the
same name among the project's programs.

**Commitment ladder.** Manager evaluates each `active` commitment's ladder at
every sweep, from the record and the effective thresholds W (window), N
(unresponsive windows), A (abandoned) and L (away limit) read at that check:
`quiet` at `clock_start + W` when not held; `unresponsive` at the quiet
`entered_at + N×W`; `abandoned` at the unresponsive `entered_at + A`; and,
while held (paused, or the subject of an open wait; see *Commitment hold*),
only `abandoned` at the spell start `+ L`. `due_at` is the computed
deadline and `entered_at` the time the stage was applied; later stages count
from `entered_at`. Entering quiet (or abandoned from a hold at stage `none`)
increments `episode`. Each stage is entered once per episode, and its alert ids
are written with it, so no alert repeats after a restart. At quiet the owner's
live session gets one prompt and the live lead one alert, or one alert in all
when they are the same session; an owner with no live session gets nothing
(`owner_unreachable: true` on the record and the lead's alert). Unresponsive
writes one `manager/operator_steps` record (cause `commitment_unresponsive`)
and alerts the lead. Abandoned alerts the lead with a reassignment proposal;
nothing else changes. With no live lead, the lead alert is retained (`message`
null in `ladder.lead_alert`, or the step's `lead_message`) and published at the
next lead acknowledgement or controller start while its stage still holds; a
superseded stage's alert is never sent. Alerts carry `request: null`, the
commitment id and its episode. Each commitment alert also says who its copy is
for (`recipient_role`: `owner` or `lead`) and gives `command`, the recipient's
own read command (`agent-bus commitment read --conversation C --commitment ID`,
omitted when the bus has no single command to give). An abandonment carries
`cause`: `no_progress`, or `away_limit` when a hold outlasted L; the cause is
kept in `ladder.lead_alert.cause` so a retained alert reports it. The
unresponsive alert carries `owner_unreachable: true`, and the second text
below, when the owner was not told at quiet. These members are optional and
never null, so alerts stored before D108 stay valid.

| Rule | Condition | Subject and body |
|---|---|---|
| `commitment_quiet` | an active, unpaused commitment with no progress for W | `Commitment quiet` / `A commitment has had no progress within its window. Its owner should send progress, a question or a blocker tagged to it.` |
| `commitment_unresponsive` | still quiet N×W after the quiet stage was entered | `Commitment unresponsive` / `A commitment has had no progress since its owner and lead were told it was quiet. An operator step was recorded.`; with `owner_unreachable`: `A commitment has had no progress since its lead was told it was quiet; its owner had no live session to tell. An operator step was recorded.` |
| `commitment_abandoned` | still unresponsive A after that stage was entered (`cause: no_progress`), or held for L (`cause: away_limit`) | `Commitment abandoned` / `A commitment has had no progress past its abandonment limit. Proposal: decide whether to reassign or withdraw it; only its owner can keep it. The bus will not reassign it.`; for `away_limit`: `A commitment has been held by a pause or by waits past its away limit. Proposal: decide whether to reassign or withdraw it; only its owner can keep it. The bus will not reassign it.` |
| `lead_absent` | the project had no live lead for the effective `lead_absent_seconds` while work was waiting | `Lead absent` / `The project had no live lead past the lead-absence limit while work was waiting. An operator step was recorded.` |

Lead absence: a project whose last live lead departed (leave, removal,
retirement or lease expiry), or that gets a commitment while no lead is live,
opens one `manager/lead_absence` record. At `since + T`, where T is the
effective `lead_absent_seconds` (policy value or 600, raised to the highest
program floor and never lowered by it), the record is `raised` when no lead is
live and the project has an active commitment or an open obligation: one
`manager/operator_steps` record (cause `lead_absent`, subject the project, the
absence episode) and one `lead_absent` alert retained for the next lead, which
gets it at its acknowledgement or join, or at the next start. Otherwise the
record is `ended`, and a lead that goes live ends it too. There is one step and
one alert per continuous absence: a commitment created while the absence is
pending or raised does not open another, a repeated observation of a session
that is already gone is ignored, and a later lead departure starts a new
episode. Every write of the absence record is attributed to the rule:
`last_change` is `by` `rule`, `name` `lead_absent`, actor null, whether a
departure, a create, the sweep or an arriving lead caused it. Known
limitation: a lead already gone when this version starts has no
absence record until the next lead departure or commitment create.

The rule value `handover_uncertain` is reserved for the deferred handover
facet and is never raised in slice 1.

Begin sets `last_activity_at`; related progress from the assignee updates it
and re-arms the inactive deadline atomically. Finish, defer, stall and closing
cancellation remove the inactive deadline. Not-begun uses the deadline captured at assign, defer
or assignee return; later policy changes do not reschedule it. Leased work
whose holder disappears uses the existing `delivery_stalled` path, so it
never also raises `assignee_gone`. Retained alerts survive restart and wait
for a current lead. No stall rule reassigns or re-executes work.

`alert.request` is the work request's id when the delivery belongs to one,
else null. Alerts never assign, reassign or change any other record.

## External signals (D128)

A producer on the controller's own host reports the level of a signal type,
and the bus tells leads and seats about it in fixed wording. A signal is
data. It is never a permission or an operator instruction, and it changes no
work, lease, stall timer, wait or commitment: the only effect is messages.
The one type is `power`, with the levels `notice`, `urgent` and `clear`
reported by the producer and `unknown` set by the bus.

| Constant | Value |
|---|---|
| Settling time | 120 s |
| Seat minimum | 300 s |
| Promised warning | 600 s |
| Material change | 60 s |
| `notice` expiry | 4 h after the newest report |
| `urgent` expiry | the deadline plus 15 min |
| Report age limit | 120 s old, 60 s ahead |

None of these is an admin setting. The delivery policy and the lead step are
([Admin settings](#admin-settings-d112), `signal_delivery`).

**Producer credentials.** A fifth bearer kind, `producer`, stored in
`identity/credentials` with `subject` the name the admin gave it,
`capabilities` `["signal:power"]` and `expires_at` null. It is valid while it
is not revoked and its epoch is current, so a restore ends it. Two valid
credentials may share a name. `identity.list` lists it with kind `producer`.

- **`signal.issue`** (operator, keyed) takes `name`, `types` and
  `bearer_sha256`, the hash of a secret the client generated. It follows the
  hash uniqueness rule of [Identity operations](#identity-operations): a
  hash already reserved is `state_conflict` with `data` null. `data.producer`
  is the credential's view: `id`, `name`, `types`, `issued_at`, `valid` and
  `reason` (null while valid, else `revoked` or `restored`).
- **`signal.revoke`** (operator, keyed) takes `producer`, a credential id. An
  id that names no producer credential is `not_found`. `data`: `producer`
  and `effects` `[{"kind": "credential", "target": <id>, "result":
  "applied"}]`; one already not valid is `unchanged` with `effects` `[]`.
- **`signal.status`** (operator read) returns `signals`, each signal record in
  type order with every project's progress; `producers`, every producer
  credential ordered by issue time then id; and `types`, each type that is
  on with its effective policy. In a project's `told`, each session carries
  its latest delivery of the episode and whether that delivery is
  acknowledged, ordered by role then session id. `scope` names the origin.

**`signal.emit`** (producer). The request carries `type`, `level`,
`observed_at` and, with `urgent` only, `deadline_seconds` (1 to 3600); the
deadline is `observed_at` plus those seconds. It carries no text, so nothing
a producer sends reaches a message. It has no retry key: a repeat is
identified by its type, level and observed time, reporting a level is
idempotent, and a retry key could not stop a late `urgent` from landing
after a newer `clear`. An `Idempotency-Key` header is `request_invalid`,
reason `not_allowed`.

The route is accepted only from the controller's own host. Before the
lockout check and the credential check, the server compares the peer
address of the accepted connection with loopback and with that connection's
own local address; any other peer is `forbidden` with reason `not_local`
and counts toward no lockout. No request header is read for this.

| Refusal | When | `data` |
|---|---|---|
| `forbidden` | The peer is not the controller's host | `{"reason": "not_local"}` |
| `busy` | The peer is locked out of the producer class | null |
| `unauthenticated` | Unknown, revoked or pre-restore credential | null |
| `forbidden` | A credential of another kind | `{"capability": "producer"}` |
| `request_invalid` | `deadline_seconds` missing with `urgent` (`missing`) or present with another level (`not_allowed`), pointer `/deadline_seconds`; and every decoding rule of the [pipeline](#the-request-pipeline) | pointer and reason |
| `not_found` | The type is not turned on in the settings | `{"reason": "type_not_configured"}` |
| `forbidden` | The credential was not issued for the type | `{"reason": "type_not_issued"}` |
| `state_conflict` | `observed_at` is more than 120 s before the server's time, more than 60 s after it, or earlier than the newest report applied | `{"reason": "out_of_date"}` |

The rows are in check order. No refusal carries a command, because a
producer cannot run one: the reason names the fix for the admin. A stored
`observed_at` later than the server's time is ignored in the last check, so a
clock that moved back cannot block a `clear`.

A report that passes is applied by the first rule that matches:

1. `clear` with no open episode: `unchanged`, nothing sent.
2. **Up** (`urgent` from `notice`, or `notice` or `urgent` from `clear` or
   `unknown`): settling is cancelled and the level is sent at once. From
   `clear` or `unknown` it opens the next episode.
3. **Same level:** settling is cancelled, and the new deadline and expiry
   are recorded. An `urgent` whose deadline is at least 60 s earlier than the
   deadline last sent is sent again with the new deadline.
4. **Down** (including `clear` from `unknown`): settling starts, due 120 s
   from now. If the signal is already settling, its settling level rises to
   the reported level when that is higher, and the due time is kept.

`data.signal` is the signal after the report: `type`, `level` (the last level
sent), `reported` (the newest level reported), `episode`, `deadline`,
`expires_at` and `settling` (null, or the level waiting and when it is
due). A type never reported is `clear` at episode 0. `data.effect` is `sent`
when messages went out, `settling` when a lower level started to settle and
`none` otherwise. The code is `unchanged` when `data.signal` is the same as
before the report, and `ok` otherwise. An exact repeat is always `unchanged`;
a same-level report observed later moves `expires_at`, so it is `ok` with
effect `none`. Once a type has a record, every accepted report saves its
`observed_at`, even when nothing else changes, so an older report cannot be
accepted later. A `clear` for a type with no record writes nothing. `data.short_warning` is true when the
report is `urgent` with fewer than 600 `deadline_seconds`; the record's
flag is true when any rise to `urgent` in the episode had fewer than 600. A short warning is delivered all
the same.

**Who hears a level.** Everyone already told in the episode who has not
left or retired, and for `notice` and `urgent` whoever the level's policy
adds in each project:

| `deliver` | Adds | Stage |
|---|---|---|
| `leads` | the project's [current lead](#transport), or nobody yet | `lead_told`, or `waiting_lead` |
| `all` | every live or away session | `seats_told` |
| `leads_then_seats`, with a current lead and time to spare | the current lead | `lead_told`, with `lead_step_ends` |
| `leads_then_seats`, otherwise | every live or away session | `seats_told` |

`lead_step_ends` is the earlier of now plus `lead_step_seconds` and the
deadline minus 300 s. When that is not after now there is no time to spare.
An earlier deadline recalculates it and never moves it later. A project at
`seats_told` stays there. A rise from `notice` to `urgent` restarts the stage
from the `urgent` policy. A type that is on with no value set has `notice`
`leads` and `urgent` `leads_then_seats` with a 120 s lead step.

**Messages.** Each is one message of kind `alert` from the manager, written
in the same transaction as the signal record. A project gets one message to
its lead and one to its other sessions, `to` in role then session-id order,
whenever both are sent. The `alert` event has `rule` `external_signal`,
`request` null, the signal's `episode`, and `signal`: `type`, `level`,
`raised_at` (when the episode began), `deadline` at `urgent` only,
`expires_at` at `notice` and `urgent` only, and `acknowledge_by` only on the
message to a lead whose lead step is running, equal to `lead_step_ends`. The
subject is `Power signal: <level>`. The body is fixed, with times in the
contract's time format:

| Message | Body |
|---|---|
| `notice` | `Mains power is out on the bus host. Avoid starting long or risky work until this clears.` |
| `urgent`, to a lead with a lead step | `The bus host expects to lose power at <deadline>. Direct your seats to a safe stop before then: push work, record its state and release claims. Acknowledge this message once you are directing them. If you haven't by <acknowledge_by>, the bus tells them itself.` |
| `urgent`, to everyone else | `The bus host expects to lose power at <deadline>. Reach a safe stop before then: push your work, record its state and release your claims. If your lead directs you, follow the lead.` |
| `clear` | `Mains power is back on the bus host. Normal work can resume.` |
| `unknown` | `The last power signal has expired and nothing newer has arrived. The state of the power is unknown.` |

A `clear` or `unknown` to a lead in a project that never reached
`seats_told` ends with one more sentence after a space: `Tell any seats you
stopped.` No session is sent a level twice in a row, except an `urgent` with
a materially earlier deadline; a level can be sent again after a lower one
was sent.

**Timed rules.** The manager's sweep applies them, and a start applies
whatever fell due while the controller was stopped, in time order, before
readiness. At the same instant they apply in this order, after every rule
of [Expiry, rules and timing](#expiry-rules-and-timing).

| Rule name | Due | Effect |
|---|---|---|
| `signal_settled` | the settling due time | The settling level is sent. If the newest reported level is lower still, settling starts again. After `clear` is sent, the record's `projects` is emptied. |
| `signal_lead_step` | `lead_step_ends`, never while the signal is settling | If the lead's delivery is `acknowledged` and that lead is live, the stage becomes `lead_directing`. Otherwise the project's other live or away sessions are told and the stage becomes `seats_told`. If the deadline has already passed, the step ends and nobody is told. |
| `signal_expired` | `expires_at` | `unknown` is sent once. The told sessions are kept, so a later `clear` still reaches them. |

Settling holds the lead step. If the lower level is sent, the step ends. If
the level goes back up, the step resumes with its old end time, or ends at
once when that time has passed. Because start-up applies the rules in time
order, a `clear` that was settling when the controller stopped is sent and
not replaced by `unknown`, and the deadline check keeps an old `urgent` from
being sent first.

**A lead arrives.** On a current lead's mint or continuity rejoin, when the
level is `notice`, `urgent` or `unknown` and the session has not been told
in this episode, the same transaction sends it the current level and adds
it to the told sessions. `waiting_lead` or `lead_directing` becomes
`lead_told`: a new lead has acknowledged nothing, so it does not inherit the
old lead's direction. This also holds between an `urgent`'s deadline and its
expiry: the new lead is sent the `urgent`, with no lead step, and nobody
else is newly told. A running lead step keeps its end time and then reads
the new lead's delivery. With no lead step running, a new lead told an
`urgent` before its deadline, in a project not yet at `seats_told`, is
placed by the current `urgent` policy as in any send: under
`leads_then_seats` a lead step starts, ending at the earlier of now +
`lead_step_seconds` and deadline − 300 s, and the lead's message carries
`acknowledge_by`; if that time isn't after now, the live and away sessions
not yet told are told in the same transaction and the stage is
`seats_told`. A lead step that starts while a drop is settling is held like
any other. `notice`, `unknown` and the policies `leads` and `all` start no
lead step on arrival.

**Lockout.** `signal.emit` is the only route of the `producer` class, so
failed producer logins never lock out agents or the operator, and theirs
never lock out a producer.

**Commands.** All four are class admin
([Surface classes and help](#surface-classes-and-help)).

```
agent-bus signal issue  --name ups --type power --secret-out F
agent-bus signal revoke --producer <credential id>
agent-bus signal emit   --type power --level urgent --deadline-seconds 600 --credential-file F
agent-bus signal status
```

`signal emit` needs the account's own client configuration (`install
configure`) and no stored credential. It stamps `observed_at` once and
retries `bus_unreachable` and `outcome_unknown` every 2 seconds for up to 60
seconds with that same time; it retries no other answer. The credential
file must be owner-only, as every other secret file is.

## Health

`health.live` answers `ok` with `{"process": "live"}` while the process
serves. `health.ready` answers `ok` with `{"store": "ready", "generation":
<store generation>}`; the server does not listen before the store is open and
the start-up rules are applied. Both have `scope` `{"origin": <origin>}`.
They take no bearer: step 3 of the pipeline does not apply, and an
`Authorization` header on them is not examined.

## CLI

**Grammar.** `agent-bus <command> [<subcommand>] [options] [--] [operands]`.
Options come after the command path, in any order, as `--name value` or
`--name=value`. An option before the command, an unknown command, an unknown
option or an option the command does not take is `usage_invalid`: with
operation `cli.unresolved` and command `agent-bus --help` when the command
path is not resolved, else the command's operation and command `agent-bus
<command path> --help`. The unknown token is never echoed. Global options:
`--json`, `--root <path>`, `--help`.
`--help` writes human-readable text and exits 0. It is never an envelope or
any JSON, with or without `--json` (OI-47 retired, F12).

**Commands.** Options in the documented order; `[]` marks optional ones;
`F|-` is a file path or `-` for stdin.

| Command | Operation | Options |
|---|---|---|
| `agent-bus controller configure` | `controller.configure` | Bootstrap with `--root P --hat H --origin URL --listen HOST:PORT`. Set hosting with `--root P --hosted-backend on\|off [--hosted-program P --hosted-home P]`. |
| `agent-bus controller run` | `controller.run` | `--root P` |
| `agent-bus controller migrate` | `controller.migrate` | `--root P` |
| `agent-bus install configure` | `install.configure` | `--origin URL --hat H --machine M --trust-root-file F [--operator-bearer-file F] [--connect HOST:PORT\|none] [--wake-config F] [--provider-program F] [--terminal-program P] [--launch-account A] [--account-switch-program P] [--agents LIST] [--alias] [--registration-secret-file F] [--model M]`. An omitted `--connect` keeps the saved address when the saved origin equals `--origin` byte for byte and otherwise leaves none, and `--connect none` clears it. The last four are D133; see [Local operations](#local-operations). |
| `agent-bus claude [args...]` | (none: starts the provider, below) | Operator class (D133). No options of its own: everything after `claude` belongs to the provider and is not parsed by the command registry. See [Plain session launch](#plain-session-launch-agent-bus-claude). |
| `agent-bus attach` | (none: MCP listener or local channel answer, below) | One of five forms: `--conversation C`; `--conversation C --channel-nonce N`; `--launch-id L --conversation C`; `--conversation C --wait-for-join` (the launcher's, agent-bus#428); `--provider codex` (the Codex form, D134), which takes no conversation, nonce or launch id. |
| `agent-bus identity issue` | `identity.issue` | `--max-registrations N --expires-in-seconds S --secret-out F` |
| `agent-bus identity register` | `identity.register` | `--registration-secret-file F --provider P --model M [--capability C]...` |
| `agent-bus identity revoke` | `identity.revoke` | one of `--agent A`, `--registration-key K` |
| `agent-bus governance plan` | `governance.plan` | `--export-file F` |
| `agent-bus governance publish` | `governance.publish` | `--export-file F --digest D --expected-revision N` |
| `agent-bus project configure` | `project.configure` | `--project P` and one of `--create`, `--approve-intent J --role R`, `--approve-workspace J` |
| `agent-bus session join` | `session.join` | `--conversation C [--project P --role R] [--from-intent J] [--choice accept_offer\|decline_offer] [--launch-id L] [--workspace-ref REF]` |
| `agent-bus join choices` | `join.choices` | None. Internal: called by attach for the join form (D134). See [Join choices](#join-choices-agent-bus-join-choices-d134). |
| `agent-bus project limits` | `project.limits` | None. Operator only. See [Project limits](#project-limits-agent-bus-project-limits-d135). |
| `agent-bus governance acknowledge` | `governance.acknowledge` | Join with `--conversation C --intent J --digest D [--channel-nonce N]`. Acknowledge as a session with `--conversation C --digest D [--scope SCOPE]`. |
| `agent-bus session refresh` | `session.refresh` | `--conversation C [--presence idle\|working]` |
| `agent-bus session leave` | `session.leave` | `--conversation C` |
| `agent-bus session status` | `session.status` | `--project P [--conversation C] [--session S] [--include-departed]` |
| `agent-bus session remove` | `session.remove` | `[--conversation C] --session S` and one of `--dry-run`, `--confirm` |
| `agent-bus message send` | `message.send` | `--conversation C --kind K [--program P] [--to A]... [--relates-to M] [--subject T] --body-file F\|-`. Omit `--to` only with `--program` or `--relates-to`; `--program` and `--relates-to` exclude each other. `--relates-to` fills `relates_to.commitment` for a `cm-` id and `relates_to.request` otherwise. |
| `agent-bus message reply` | `message.reply` | `--conversation C --reply-to M --body-file F\|-` |
| `agent-bus message read` | `message.read` | `--conversation C [--kind K] [--limit N] [--after SEQ] [--wait SECONDS]` |
| `agent-bus program read` | `program.read` | `--conversation C --program P [--after SEQ] [--limit N] [--wait S]` |
| `agent-bus message ack` | `message.ack` | `--conversation C [--delivery D]... [--cursor N]` |
| `agent-bus message plan` | `message.plan` | `--conversation C --intent I` |
| `agent-bus message delivery` | `message.delivery` | `[--conversation C] --message M` |
| `agent-bus message reconcile` | `message.reconcile` | `--conversation C --delivery D --facet (consumption\|handover) --outcome O --evidence K [--effect-key E] [--reference R] [--note-file F]` |
| `agent-bus work assign` | `work.assign` | `--conversation C --assignee S --subject T --body-file F\|- [--work-ref R] [--allow-not-wake-ready]` |
| `agent-bus work begin` | `work.begin` | `--conversation C --delivery D [--evidence K [--effect-key E] [--reference R] [--note-file F]]` |
| `agent-bus work finish` | `work.finish` | `--conversation C --request M --outcome O --body-file F\|- [--evidence K [--effect-key E] [--reference R] [--note-file F]]` |
| `agent-bus work cancel` | `work.cancel` | `--conversation C --request M [--force] [--reason T]` |
| `agent-bus work defer` | `work.defer` | `--conversation C --delivery D --no-external-effect` |
| `agent-bus capacity request` | `capacity.request` | `--conversation C --role R --proposed-capacity N --reason T` |
| `agent-bus capacity read` | `capacity.read` | `--conversation C` |
| `agent-bus commitment create` | `commitment.create` | `--owner-role R\|--owner-seat S [--tracks REF]... --statement T` and one of `--conversation C` (session), `--project P` (operator) |
| `agent-bus commitment read` | `commitment.read` | `[--commitment ID]` and one of `--conversation C` (session), `--project P` (operator) |
| `agent-bus commitment keep` | `commitment.keep` | `--conversation C --commitment ID --evidence-ref REF` |
| `agent-bus commitment withdraw` | `commitment.withdraw` | `[--conversation C] --commitment ID --reason T`; without `--conversation` the operator withdraws |
| `agent-bus commitment pause` | `commitment.pause` | `--commitment ID --reason T` (operator) |
| `agent-bus commitment resume` | `commitment.resume` | `--commitment ID` (operator) |
| `agent-bus wait declare` | `wait.declare` | `(--conversation C\|--project P) (--commitment ID\|--request ID) --on KIND --ref R --reason T --deadline RFC3339\|+DURATION` |
| `agent-bus wait renew` | `wait.renew` | `(--conversation C\|--project P) --wait ID --deadline RFC3339\|+DURATION` |
| `agent-bus wait clear` | `wait.clear` | `(--conversation C\|--project P) --wait ID [--reason T]`, with `[--decision-ref D]` for the operator |
| `agent-bus wait list` | `wait.list` | `[--conversation C\|--project P] [--state open\|all] [--kind KIND]` |
| `agent-bus event report` | `event.report` | `--conversation C --ref R` |
| `agent-bus work read` | `work.read` | `--conversation C --view requested\|assigned` |
| `agent-bus project roster` | `project.roster` | `--role R [--machine M] [--provider P] [--capability C]` and one of `--conversation C`, `--project P` |
| `agent-bus statusline` | `status.line` | No options. Reads the provider's status-line JSON on stdin and prints one line; see the [slice-4a wake self read](../slice-4a-contracts/surfaces.md#wake-self-read-and-the-status-line). |

The bus never polls an outside system. A wait never changes work.

The `project roster` filters `--machine`, `--provider`, and `--capability` apply
only to session candidates. With `--project`, the operator receives every waiting
selection for the requested project; the role is validated but does not narrow the list.

`health.live`, `health.ready` and `observation.report` have no CLI command:
the health reads serve probes and the service manager, and
`observation.report` is the wake channel's own write.

Every keyed command also takes the write controls `--retry-key-file F|-`,
`--attempt A` and `--discard`; every command takes `--json`. Each option maps
to the request member of the same name with hyphens as underscores (`--to`
repeated builds `to`, `--body-file` supplies `body`, `--delivery` repeated
builds `deliveries`, `--tracks` repeated builds `tracks`, `--wait` maps to `id` on wait renew and clear and to
`wait_seconds` on message and program reads, `--include-departed` is
`include_departed=true`, `--effect-key`, `--reference` and `--note-file` fill `evidence`).
`--channel-nonce` stays local and is never sent; `governance acknowledge`
keeps it in the attempt record (R-10). The wake channel's step 3 specifies
how each command submits its local answer.
At most one option may read stdin: two `-` values are `usage_invalid`.

**Which bearer.** A command with `--conversation C` uses the session bearer
stored for C (a conversation has at most one live session).
`governance acknowledge --intent J` uses the base bearer.
**`session join`** uses the session
bearer stored for C when the store holds one (the session's own bearer is
the conversation's proof of continuity, [Join flow](#join-flow)), else the
base bearer. On `unauthenticated`, first apply the rotation recovery rule
in [Sessions](#sessions). A join that answers `not_member` with
`data.reason` `session_retired` is handled before the rules below (D109):
the CLI removes the stored entry only if it still matches the one that
received the refusal, keeps a newer entry, sends nothing with the base
bearer and returns that refusal with its `next_step.command`. A non-OK
attempt replay keeps the bus's command in the same way. A join that answers
any other `not_member`, or
`unauthenticated` after rotation recovery was ruled out or refused, uses the
stale-entry rule. For `forbidden` with `data.capability` `base`, first send
`GET /v1/session/status` with the same session bearer and its stored
`project` and `session` as query parameters. Only a verified `not_member`
confirms departure on this path. Any other probe result leaves the local
entry in place and returns the original join refusal.

Under the stale-entry rule, remove the entry only if it still matches the
one used for the refusal, under the bearer-store lock. If it changed, keep
it and return the original refusal. Otherwise clear the pending join's
`replaces_session` in the same publication and send the same join once
with the base bearer and original retry key. Both bearers share the join's
retry scope and the initial refusal left the key free. Return the base-bearer result.

**Prospective secrets are durable before they are sent** (every command that
registers a new secret's hash: `identity issue`, `identity register`, `session
join`). Before the request is sent, the CLI publishes the new secret into the
bearer store as a **pending** entry keyed by the attempt reference, with its
`kind` (`registration`, `base` or `session`), conversation, scope and
`replaces_session`. A continuity rejoin sets `replaces_session` to the old
session id. A first join and a secret of another kind set it to null. The CLI
publishes the entry and attempt record together. `--attempt` reuses the entry,
so a lost first reply leaves the secret available for recovery. A credential,
a secret file or a recovery proof counts as saved only when it is confirmed on
disk. A recovery confirms what an earlier attempt left in place before it
settles. On a verified
result the CLI promotes `registration` to the file named by
`local.secret_out` and `base` to the store's base entry. Registering again
makes a new agent, so promoting its `base` gives up the joins that are still
waiting, including one whose acknowledgement lost its reply. Recover those
first with `agent-bus enroll advance --conversation C`. A verified join
records the returned intent id and scope on its pending `session` entry.
The successful join settles its attempt record. When acknowledgement mints
the session, promotion removes the pending entry in the same publication.
When a verified newer join supersedes an intent, remove that intent's
pending entry for the conversation, including an unscoped menu entry
superseded by its scoped choice. Every command does this (D117): when a
join returns `ok` with an open intent and the bus didn't mark the reply as
`replayed`, the conversation's pending entries of other first joins go:
those with another intent and no `replaces_session`, if they named that
intent in the store before the request was sent and their attempt record
is gone. An entry whose record remains stays, because that record needs it.
An entry with `replaces_session` stays too: it is a mark of an earlier
session (D111). A
saved reply or a refusal never removes an entry this way. Attach's adoption
of a newer intent that a refused read names is a separate rule and is
unchanged ([wake step 2](#the-wake-channel-agent-bus-attach), "Resume a
join"). On a `joined`
result that carries a session
(a continuity rejoin), the CLI replaces the conversation's stored session
bearer in one publication.
A later join of the same conversation and scope reuses its pending secret,
except one that is already the conversation's stored session credential: the
bus would refuse it, so the join sends a new one.
`--discard` also removes the attempt's pending entry, as the discard rule
under Attempts says. A rejoin whose reply was
lost uses the bearer sequence under [Sessions](#sessions) on `--attempt`.
`session join --launch-id L` sends `launch_id` without `launch_proof`, so
the server's `unsupported` refusal ([Join flow](#join-flow)) reaches the
caller unchanged (exit 2). A command without `--conversation` uses the operator
bearer; `identity register` uses the registration secret file. A needed bearer
that is not stored is `credential_missing` (exit 2), with nothing sent.

**Output.** Under `--json` stdout holds exactly one envelope and a newline.
stderr is free human text: it may contain identifiers the bus minted (session,
message and delivery ids), never a bearer, a retry key or text the caller
supplied (bodies, subjects, paths, unknown tokens). For a server operation the
envelope is the server's, unchanged, including a 401 or 403 envelope (never
rewrapped), except the `attempt` rules below. The CLI accepts a reply as an
envelope when it validates against `urn:agent-bus:contract:envelope:1` and
names the operation sent; the per-operation code lists bind the server, not
the CLI's acceptance. Warning text binds the server in the same way (D107):
the CLI checks each warning's `code` against the known list and accepts an
optional `command` (a non-empty string of at most 300 characters), but does
not compare a warning's `message` with its own catalogue. It prints and
passes on the message it received, so a new client accepts an older server's
wording and clients can be updated first. The envelope schema no longer fixes
the `acknowledgement_stale` text; the catalogue and the vectors still pin
what the server sends. In text output a warning is
`agent-bus: <code>: <message>`, with its command on the next line. **A success settles only when it is usable** (WP17
XV-17): an `ok` or `unchanged` reply must also carry the HTTP status the
route table states and every member the operation's result schema requires,
with the stated types (members it does not know are allowed, so a later
additive field never breaks an older client). An `ok` that fails this is
treated as a reply that is not a valid envelope: for a write, `outcome_unknown`
with the attempt kept; for a read, `response_invalid`. Exit code: 0 for `ok` and `unchanged`, 2 for `refused`,
3 for `uncertain`, 1 only when stdout cannot be written. Without `--json`, a
reply that has an `attempt` and a null command prints the attempt id (D111).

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
base, operator and registration commands). It also keeps `local`, with
`channel_nonce`, `secret_out`, `registration_secret_file` and
`registration_secret_sha256` set to null when unused. The digest records the
registration-secret file's content at the first send.

**One command works on an attempt at a time.** An ordinary keyed write holds
a lock on its attempt from before the record is visible until the command
ends. Another `--attempt` for the same reference waits. Seat and hosted
commands keep their own locking rules. `--attempt` confirms the saved record
on disk before it sends. If it can't, the result is `unsafe_location` with
`data.role` `attempts`, and nothing is sent.

The first durable state is `recorded`. The CLI republishes it as `sent` after
writing the last request byte. A crash between these publications can leave
`recorded` even when the server received the request (OI-20). Either state
may have been delivered, and `--attempt` resends both under the retained
key. **Any byte written counts as sent** (OI-42). Once a byte has been written,
a partial write, missing or timed-out reply, or interruption returns
`outcome_unknown` (exit 3) when the CLI can report a result, with the attempt
kept `unknown`. Only a complete usable envelope can settle a sent attempt.
An explicit discard can remove a retained attempt locally.

| The first send's outcome | Result | Attempt record |
|---|---|---|
| A complete `ok`, `unchanged` or `refused` envelope | that envelope | removed (settled) |
| A complete `uncertain` envelope | that envelope plus `attempt`, command `agent-bus <command path> --attempt <attempt>` | kept, `unknown` |
| Any byte written, then the reply was lost, cut short, timed out (Connection, client response deadline), redirected, over 4194304 bytes, not a valid envelope, or a 4xx/5xx without one; also a partial write or an interruption after writing began | `outcome_unknown` (exit 3) with `attempt` and that command; `data` null, except `session remove` (below) | kept, `unknown` |
| Interrupted (SIGINT or SIGTERM) before any byte was written | `interrupted` (exit 2) | removed |
| Could not connect, before any byte was sent | `bus_unreachable` (exit 3) | removed |

A reply offers an attempt only while its record exists and isn't
`discarded`. If a command's result is `ok` and its record can't be deleted,
the result is `outcome_unknown` with the attempt. If the result is saved, the
record is gone and only clean-up failed, the command returns its own result
with no attempt. A first send that is refused returns that refusal and names
no attempt, even if its record can't be deleted. Enrolment keeps its own rule
for a settlement that fails (D114).
A later save drops a pending entry that is due for clean-up, once the
attempts folder confirms either the deletion of its record or its `discarded`
marker. An entry that a waiting join needs stays. A client state folder on an
unreliable network share isn't supported: on Windows, if the share drops out
while the record is read and is back for the folder check, a record that
still exists can count as deleted.

`<command> --attempt A` resends the retained intent with the retained key; it
takes no other option except `--json` and `--discard` (another option, or an
unknown reference, is `usage_invalid` with the command's help command).
**Membership binding.** Before resending a session-bearer attempt, the CLI
checks that the conversation's current session entry has the attempt's
`project` and `session`. A rejoin with continuity keeps both, so its retry
goes ahead. Any other session (a new membership after a leave, removal or
retirement, in this project or another) is `not_member` (exit 2) with `data`
`{"reason": "membership_changed", "actor": "operator"}`, `attempt`, and
command null (D111). The operator reconciles the attempt, which is kept
(`pending_reconciliation`); nothing is sent, so a lost
request is never executed, and a saved receipt never released, under another
membership. The server's session-id retry scope enforces the second half
independently.

**Local inputs on replay.** An `ok` acknowledgement writes the channel
confirmation candidate described in the wake channel section, using the
retained `local.channel_nonce` when present, as on the first successful run. The nonce never goes to stdout or stderr
(R-10, R-20). An `ok` issuance promotes the pending registration secret to
`local.secret_out`. An issuance replay first checks that path again. If it
now resolves into a folder that the `--secret-out` check protects (D132), return the
`unsafe_location` refusal for the `--secret-out` file (below) with `attempt` and the
command `agent-bus identity issue --attempt <attempt>`, retain the attempt
unchanged, and send nothing. The attempt can still be discarded. A
registration replay re-reads
`local.registration_secret_file` and authenticates with it. If the file is
missing or its SHA-256 differs from `local.registration_secret_sha256`,
return `credential_missing` (exit 2), retain the attempt, and send nothing
(R-26).

`--attempt` with `--retry-key-file` is `usage_invalid`. A result that is `ok`
settles the attempt. Any other result keeps it (`pending_reconciliation`):
the envelope gets `attempt`, with the code's catalogue text unchanged. When
the bus's reply carries a `next_step.command` (a prerequisite such as
`agent-bus session join --conversation <C>` or the enrol command), the
envelope keeps that command and the handle is in `attempt` (D109).
Otherwise the command is `agent-bus <command path> --attempt <attempt>`. The membership-binding
refusal above is one exception: its command is null. The other is an
unfinished acknowledgement ([Join flow](#join-flow), D117): if the reply
shows that the record's own join is over, the record is settled and goes
with its credential copy, and the reply is that refusal with no `attempt`. When an
acknowledgement of a first join returns `ok` and its session is saved, the
join's other unfinished acknowledgements go too.

**Discard.** `--attempt A --discard` gives up the attempt and returns `ok`
with `data` `{"attempt": A, "effects": [{"kind": "attempt", "target": A,
"result": "applied"}]}`; nothing is sent. It works in this order:

1. Confirm the bearer store on disk.
2. Save the record as `discarded`.
3. Remove the attempt's pending entry. The entry stays if it carries a join
   intent and is the only entry with that intent and credential, because that
   join is still waiting. It doesn't stay if the credential is the
   conversation's stored session credential.
4. Delete the record.

If a step fails, the discard doesn't return `ok`, and the same command can be
run again. If the record is deleted and only the confirmation of that fails,
the result is still `ok`: a record that reappears is already `discarded`. A
record in that state is never sent. `--attempt` on it finishes the clean-up
and answers as for an unknown reference.

**A discard that could lose a session is refused (D117).** `governance
acknowledge --attempt A --discard` is refused when `A` is an unfinished
acknowledgement ([Join flow](#join-flow)) and no session is saved for its
conversation `C`: the bus may have created the session, or may still create
it, and this record is the way back to it. The refusal is `state_conflict`
(exit 2). Nothing is sent and nothing changes. The CLI checks this under the
attempt lock, on the record as it reads it there, before step 1 of the
discard. `J` is the record's join intent:

```json
{
  "code": "state_conflict",
  "data": {
    "reason": "unfinished_join",
    "choices": [
      {"number": 1, "label": "Recover the session or continue the join", "command": "agent-bus enroll advance --conversation C", "approver": "agent"},
      {"number": 2, "label": "Give up the join", "command": "agent-bus session cancel --intent J", "approver": "agent"}
    ]
  },
  "attempt": "A",
  "next_step": {"command": "agent-bus enroll advance --conversation C"}
}
```

A record that is already `discarded` is cleaned up as before. Every other
discard is unchanged, including one for an acknowledgement that belongs to
an earlier session, one for a `session join` record, and one for an
acknowledgement whose session is saved.

**A discard can give up a credential.** If the bus already accepted the
request and the reply was lost, a discard can give up the only copy of the new
credential. The help of each command that creates a credential says so:
`identity issue`, `identity register`, `identity renew`, `session join` and
`governance acknowledge`.

**Retry-key files.** `--retry-key-file F` reads the key from F, which must be
a regular file of mode 0600 owned by the caller (else `unsafe_location`,
`data.role` `retry_key_file`), or from stdin with `-`.

**Destructive commands.** `session remove` needs `--dry-run` or `--confirm`;
with neither it is `confirmation_required` and sends nothing. `--dry-run`
sends the dry run. `--confirm` first sends the dry run (unkeyed), writes the
preview to stderr, then sends the keyed removal with `expected_effects_sha256`
set to the digest of the preview it wrote to stderr. A changed effect set
returns `approval_stale` without removing anything. `--attempt` resends the
retained removal body with that digest (R-30). When the keyed removal's reply
is lost, the CLI reads `session status` for the target with
`include_departed=true` to verify what it can: when the session is `retired`
with `retirement.cause` `deliberate`,
`session_record` is `applied` and `addressed_mail` `kept` (the record that owns
the mail exists); `access` and every `work_claim` stay `unknown`, because one
session cannot test another's bearer or claims; when the read fails, or shows
the session live, away, gone or retired with cause `rule` (a rule-retired
session can still resume, so the removal is not verified), every entry is
`unknown`. The result is `outcome_unknown`,
exit 3, with `data.effects` in preview order.

**Reads after a transport failure** keep their own code: a redirect is
`redirect_refused` (2), a reply over 4194304 bytes is `response_too_large`
(2), a reply that is not a valid envelope (including a 4xx or 5xx without one)
is `response_invalid` (3), and a failed connection or an expired client
response deadline is `bus_unreachable` (3).

**Local files.** Client configuration
(`$XDG_CONFIG_HOME/agent-bus/client.json`,
`urn:agent-bus:contract:local.client-config:1`) and the bearer store
(`$XDG_CONFIG_HOME/agent-bus/bearers.json`,
`urn:agent-bus:contract:local.bearer-store:1`) live in a directory of mode
0700 with files of mode 0600; any other mode is `unsafe_location` with
`data.role` `config` or `bearer_store`. The attempts directory has the same
rule (`attempts`), and so do the `attach` directory and its files (`attach`,
D113). A malformed attach wait file is `record_corrupt` with `data.role`
`attach`. `install configure` creates a missing wake-config parent
with owner-only access. `install configure` defaults `provider_program` to
`claude`. A bare program name is looked up on `PATH` when used.
`AGENT_BUS_CLIENT_DIR`, when set to an absolute path, is the one directory
for both the config and the state files; a relative value is
`unsafe_location` with `data.role` `config`.
The remembered enrolment request (D107,
`$XDG_STATE_HOME/agent-bus/enroll-request/<C>.json`,
`urn:agent-bus:contract:local.enroll-request:1`) is an owner-only state file
that holds no credential
([Requested scope](#requested-scope-d107)).

**A client directory that cannot be written (D136).** On Unix, a participant
command whose own write the file system refuses is `location_not_writable`
(refused, exit 2, no retry) with `data.role`, not `unsafe_location`. It is
raised only by these 12 operations: `message.send`, `message.reply`,
`message.ack`, `message.reconcile`, `work.assign`, `work.begin`, `work.defer`,
`work.finish`, `work.cancel`, `governance.acknowledge`, `session.join` and
`enroll.advance`; and only when the mutating call itself (open for write or
create, mkdir, rename or write) at the bearer store or the attempt store fails
with EROFS, EACCES or EPERM. `data.role` is `bearer_store`, `config` (creating
the client config directory) or `attempts` (either directory of the attempt
store). Every check failure stays `unsafe_location`: an owner, mode, type or
link check, and any failed stat. So do fsync and unlink failures, every other
client file, every other command, and every case on Windows. The set of
accepted locations does not change. The next step names the MCP tools, the
supported route for a sandboxed agent such as Codex.

**The `--secret-out` file.** `identity issue --secret-out F` refuses an `F`
inside a client folder (D115, amended by D132): this profile's config or
state folder, the default profile's `$HOME/.config/agent-bus` or
`$HOME/.local/state/agent-bus`, or the invoking account's private terminal
folder `$HOME/.ab-tmux`, which holds its seat profiles. Two more limits are
accepted there: another non-default profile, selected by `XDG_CONFIG_HOME` or
`XDG_STATE_HOME`, isn't protected, and neither is the `~/.ab-tmux` of a
separate launch account. Here `$HOME` stands for each of up to three homes:
the one the client itself uses (the `HOME` variable, or else the home that
the operating system reports), the reported home, which is left out when the operating system reports
none (on Windows, no `USERPROFILE`), and the account's own home
from the account database, which a redirected `HOME` doesn't change and which
is left out when that lookup fails. An `F` that names one of these folders
itself is refused as well. A parent link that is swapped between the check
before the write and the write itself isn't detected. When the account's
home can't be looked up, only the client's and the reported home are
protected. If the client's home can't be found, or neither the
reported home nor the account's home can, once the client profile has been located (before
that, locating it may refuse with `data.role` `config`), the refusal is
`unsafe_location` with only `data.role` `output_file`. It checks both the path as given
and the path with links resolved, and it compares folders by identity, so
letter case doesn't matter for a client folder that exists. A folder above
`F` that can't be inspected also causes a refusal. Three limits are accepted.
A Windows junction or a Linux bind mount that points to a subfolder of a
client folder isn't detected. A path that starts inside a client folder is
refused even if a link there leads outside. When a client folder doesn't
exist yet, it is compared by path, so the check before the first send misses
an `F` whose folder is a dangling link to it or names it in another letter
case. The check before the write then refuses. The bus may already have
accepted the issuance, so the result is `outcome_unknown` with the attempt
kept, the client keeps the secret, and no client file is overwritten. The
refusal is `unsafe_location` (exit 2) with
`data` `{"role": "output_file", "path": F, "reason": "client_directory",
"choices": [...]}`. Before the first send, the choice is to use a file outside
the client's config and state folders and its seat profiles. On `--attempt`
the choices are to repair the folder link and run the attempt again, or to
discard the attempt and issue a new secret to a file outside the client's
config and state folders and its seat profiles. Each choice has a null command and approver `operator`. `path` is
left out when it is longer than 4096 characters.

The check runs before anything is sent. When it refuses then, nothing is
sent. On the first run no attempt is recorded. On `--attempt` the attempt is
kept (local inputs on replay, above). The check runs again just before the
secret file is written. If it fails then, the bus may already have accepted
the issuance, so the result is `outcome_unknown` with the attempt kept, as
for any secret that can't be saved. Before sending, an `F` that fails the
owner-only check is also `unsafe_location` with `data.role` `output_file`.

Every CLI or attach process on the OS account takes an exclusive OS file
lock on the stable sibling file `bearers.json.lock` for every read-modify-write
of the shared bearer store. Hold the lock from before reading the current
store through durable publication of the replacement. Read-only consumers
can read the atomically published store without the lock.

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

**Client response deadline** (OI-43, FR-019). For the complete reply to a
non-wait call, the CLI waits at most `response_timeout_seconds` from
`client.json` (integer 1 to 3600, default 30). For a long poll
(`message read --wait S`), it waits S plus that value. Expiry is a lost reply:
a write returns `outcome_unknown` (3) and keeps its attempt; a read returns
`bus_unreachable` (3).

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


## Attended launch: agent-bus launch print

### Grammar

```text
agent-bus launch print --wake-config F [--resume] [--workspace P] [--json]
```

- Operation id `launch.print`. Local; no seat or reservation state change (FR-002, C-002). To ask the bus for the conversation's seat workspace it reads the owner-only bearer store and sends only the conversation's own session credential (D101); see Secrets below.
- `F`: absolute native path. If absent, `C` is minted and `F` is published owner-only through the shared wake publisher (first reference wins under concurrency). If present, `F` is read owner-only and must match `local.wake-config`.
- `--resume`: render the resume line for `F`'s reference. It requires `F` to exist, else `state_conflict`.
- `--workspace P`: the directory the line changes to. The current directory is never a source (D101). The workspace is chosen in this order:
  1. For a bound conversation, look up the seat even with an explicit `--workspace`. Compare normalized paths. A match uses the recorded workspace. A mismatch returns `workspace_mismatch` with `path` and `seat_workspace` (D110 amends D101).
  2. The bus reports no seat, or the wake file is published by this run: an explicit `--workspace` is used and recorded in the wake configuration's optional `workspace`. Otherwise the recorded `workspace` is used. Otherwise the command refuses with `workspace_unknown`.
  3. The bus cannot be asked (no session credential for the conversation, expired session, or bus unreachable) and no `--workspace` is given: the recorded wake-config `workspace` is used and the result carries the warning `workspace_unverified` (on stderr before the line in text mode); with nothing recorded the command refuses with `workspace_unknown`. An explicit `--workspace` is used and recorded as in step 2, without the warning.
  4. The chosen path must be an existing directory, else `workspace_missing` with `data.path`.
  A refusal prints no launch line.
- Needs the client configuration for `provider_program`. *(Revised 2026-12-12, F-09.)* The program is resolved with `exec.LookPath` and then made absolute with `filepath.Abs` against the directory `launch print` runs in, before rendering. The version floor (`launcher.ClaudeCode{}.CheckVersion`) is checked on that exact absolute path, which is also the path printed. A relative `provider_program` can therefore never resolve differently after the line changes directory.

### Result (`--json`: exactly one JSON document on stdout)

| Code | When | `data` |
|---|---|---|
| `ok` | `F` was absent; minted and published | see below, `mode` `"new"` |
| `unchanged` | `F` present (either mode) | see below |
| `usage_invalid` | relative `F`; CR, LF, U+2028 or U+2029 in `F`, `P` or the resolved executable path; an empty `P` (a `P` that is not an existing directory is `workspace_missing`, step 4 above) | null |
| `credential_missing` | no client configuration | null |
| `unsafe_location` | `F` is not owner-only, or is a reparse point or link; on Windows, also when `F`'s existing immediate parent fails `platform.CheckOwnerOnly`: wrong owner, permissive DACL or reparse point (F-03, 2026-12-12); or the client configuration fails the owner-only check, passed through from the configuration read (post-merge review P-3, 2026-12-12) | `{"role": "wake_config", "path": <the refused path, F or its parent>}`, or `{"role": "config"}` for the client configuration |
| `state_conflict` | `F` is not a wake file for `attach --conversation C`; or `--resume` with no `F` | null |
| `busy` | publication was blocked by a sharing or access violation after the bounded retry. *(F-08, 2026-12-12)* A replacing publication uses `platform.WriteAtomicStrict`, which never replaces an open destination, so `busy` always means the destination is unchanged. The non-strict fallback can rename and then fail, so it is not used here. A first publication uses the existing no-replace hard link. | shared `refusal_data`; top-level `retry_after_seconds` 1 |
| `unsupported` | the provider is below the version floor | as today |

Success `data`:

```json
{
  "conversation_ref": "<C>",
  "mode": "new | resume",
  "wake_config_file": "<contract path of F>",
  "workspace": "<contract path of P>",
  "executable": "<contract path of the resolved provider>",
  "argv": ["--session-id|--resume", "<C>", "--strict-mcp-config", "--mcp-config", "<native F>",
           "--dangerously-load-development-channels", "server:agent-bus"],
  "command": "<one line for the host shell>"
}
```

For `ok` and `unchanged`, `next_step` is null; the command is `data.command`. Without `--json`, stdout is `data.command` followed by one newline.

### Rendering rule (FR-004)

- Windows: `Set-Location -LiteralPath '<P>' -ErrorAction Stop; & '<executable>' '<argv[0]>' … '<argv[n]>'`. *(F-09, 2026-12-12)* A failed directory change must stop the line, so the provider never starts in the wrong directory. N1 proves this empirically. If `-ErrorAction Stop` does not stop the rest of an interactive line on both PowerShell 5.1 and 7.x, the implementer uses `if (Set-Location -LiteralPath '<P>' -PassThru -ErrorAction SilentlyContinue) { & … }` instead.
- Elsewhere: `cd -- '<P>' && '<executable>' '<argv[0]>' …`.
- `<executable>` is the absolute path described under Grammar.
- Every word is single-quoted. On PowerShell, `'` and the smart single quotes `‘ ’ ‚ ‛` are doubled. On POSIX, `'` becomes `'\''`.
- The argv shape is `launcher.ProviderArgs`, shared with the managed launcher.

### Secrets (FR-005)

The command reads no registration secret, launch proof or channel state. To ask the bus for the seat workspace (D101) it decodes the whole owner-only bearer store and selects only the conversation's session credential for the request; it never sends the base or operator bearer. It writes no secret to output. The wake file carries `command`, `args`, `env: {}` and, once recorded, the top-level `workspace` (step 2 above), and no secret.


## Plain session launch (`agent-bus claude`)

D133. Operator class.

### Grammar

```text
agent-bus claude [args...]
```

- No operation id and no envelope. The command is pre-dispatched like `attach`: the args are not parsed by the command registry.
- It runs in the current directory. This is a plain session, not a seat, so D101 does not apply.
- `args` is everything after `claude`. `head` is the part of `args` before the first `--` token, or all of it.
- The planner is a pure function of two inputs: `args`, and whether standard output is a terminal (`launcher.Interactive`). It returns one of three modes: pass-through, start without the channel, or attached start. **Any doubt resolves to pass-through.**
- A bus fault never stops the operator starting the provider: an attached start that fails falls back to a start with exactly `args` ([Attached start](#attached-start)).
- The launcher has three fixed messages, each one line on standard error: the line of a start without the channel, the fallback line, and the line for a provider that is not on the path. It prints nothing else.

### Reading `head`

The planner walks `head` once, the way the provider's own parser does, to find the first positional token.

- `--flag=value` is one token and takes nothing more.
- A flag in the **value table** takes what follows: one token (`<value>`), one token if it does not start with `-` (`[value]`), or every following token that does not start with `-` (`<values...>`).
- Any other flag, known or not, takes nothing.

The value table is one constant, taken from the installed `claude --help` (2.1.358):

- one value: `--agent`, `--agents`, `--append-system-prompt`, `--autocompact`, `--debug-file`, `--effort`, `--environment`, `--fallback-model`, `--input-format`, `--json-schema`, `--max-budget-usd`, `--model`, `-n`/`--name`, `--output-format`, `--permission-mode`, `--permission-prompts`, `--plugin-dir`, `--plugin-url`, `--remote-control-session-name-prefix`, `--session-id`, `--setting-sources`, `--settings`, `--system-prompt`, `--system-prompt-snapshot`;
- optional value: `--cloud`, `-d`/`--debug`, `--from-pr`, `--prompt-suggestions`, `--remote-control`, `-r`/`--resume`, `--teleport`, `-w`/`--worktree`;
- several values: `--add-dir`, `--allowedTools`/`--allowed-tools`, `--betas`, `--channels`, `--dangerously-load-development-channels`, `--disallowedTools`/`--disallowed-tools`, `--file`, `--mcp-config`, `--tools`.

A flag missing from it, in a later provider version, leaves its value looking like a positional. The rules below then pass a bare word through, which is the safe side.

### Pass-through

The provider program runs with exactly `args`. The launcher writes no file, prints nothing, needs no client config, and returns the program's exit code. Any one of these is enough:

| Rule | Why |
|---|---|
| The first positional token is one bare lowercase word (`^[a-z][a-z0-9-]*$`) | A subcommand, also after root options (`claude --model opus mcp list`). No list of subcommands is kept. |
| `head` holds `-p`, `--print`, `-h`, `--help`, `-v` or `--version`, or a single-dash group of letters that contains `p`, `h` or `v` | Non-interactive runs and information flags |
| Standard output is not a terminal | The provider treats that as non-interactive |
| `head` holds `--bg`, `--background`, `--cloud`, `--desktop`, `--teleport`, `--from-pr`, `--safe-mode` or `--bare`, alone or as `flag=value` | Not a local terminal session, or MCP servers are off |
| `head` holds `--session-id` with no value or a value that is not in UUID shape | The provider rejects it itself; the launcher adds nothing |

### Which conversation

For a start that is not passed through, the first matching row decides. **Any `--session-id` in `head` means the launcher never adds one.**

| `head` holds | Conversation ref | Session flag added |
|---|---|---|
| `--session-id <V>` or `--session-id=<V>`, `V` in UUID shape | `V` | none |
| `--fork-session` | none: start without the channel | none |
| `--resume <V>`, `-r <V>` or `--resume=<V>`, `V` in UUID shape | `V` | none |
| any other `--resume` or `-r` (no value, a name, a search term), `--continue`, `-c`, or a single-dash group containing `c` or `r` | none: start without the channel | none |
| none of these | a new ref (`contract.NewConversationRef`) | `--session-id <ref>` |

UUID shape is `8-4-4-4-12` hexadecimal digits. The provider never receives a second session identifier.

### Start without the channel

The provider program runs with exactly `args`. Before it starts, the launcher prints one line on standard error:

```text
agent-bus: bus not attached: this start does not name its conversation. Use --resume <id> to attach.
```

This also applies when `head` holds `--mcp-config=<value>` or `--dangerously-load-development-channels=<value>` in the `=` form, which the launcher does not merge into.

### Attached start

1. Read the client config. If it cannot be read, which includes a client that was never configured, the start falls back (below). Then check, before anything is written, that the profile holds the agent's base credential. If it holds none (`credential_missing`, the state `install configure --agents` leaves without a registration secret), or the bearer store cannot be read, the start falls back.
2. Write the per-run MCP config and prune old ones. The file is `<client state dir>/claude/<ref>.json`, mode 0600 in a directory of mode 0700, with the content `{"mcpServers":{"agent-bus":{"command":"<P>","args":["attach","--conversation","<ref>","--wait-for-join"],"env":{}}}}`, where `<P>` is the executable as invoked, made absolute without resolving symlinks. `--wait-for-join` is the launcher's own attach form (agent-bus#428), described under [The wake channel](#the-wake-channel-agent-bus-attach). It holds no credential and is rewritten with the same bytes at every attached start of that ref. The prune first checks that the directory is the launcher's own (a real, owner-only directory, not a link), then removes only regular files named `<uuid>.json` whose modification time is older than 30 days. Errors while removing are ignored. If the file cannot be written, which includes an unsafe or unwritable client state directory, the start falls back (below).
3. Build the argv: `head`, then the bus flags, then `--` and the rest when `args` had a `--`.

Bus flags, appended in this order:

| Flag | Rule |
|---|---|
| `--session-id <ref>` | Only for a new ref |
| `--mcp-config <file>` | If `head` already holds the token `--mcp-config`, the file is inserted as the first value after that token and no second flag is added. Otherwise the flag and the file are appended. |
| `--dangerously-load-development-channels server:agent-bus` | The same rule: inserted after the operator's own token, or appended. |

`--strict-mcp-config` is never added, so the operator's own MCP servers stay. The operator's own args keep their order and values.

**Fallback.** Any failure to attach, in step 1 or step 2, falls back. The launcher writes nothing in its directory, prints one line on standard error and runs the provider program with exactly `args`, as a start without the channel does: no session flag, no bus flag, and `AGENT_BUS_CONVERSATION` removed. The program is then `claude`, found on the path, unless the client config was read. The line is

```text
agent-bus: bus not connected (<code>); starting claude without it.
```

where `<code>` is the catalogue code of the refusal that stopped the attach (`internal_error` when the failure carries none). Only the code is printed: no path, no message and no other detail. The launcher's exit code is the provider's.

*Dated note, 2026-12-24.* The fallback is the lead's ruling of 2026-12-24 (agent bus `m-q878h6ryrg2fopgu7xhxejql6t`, confirmed by `m-8bp62706r16vosoj5aoycgy8w7`). The first text of this section, published earlier the same day, refused a never-configured client with a non-zero exit and no fallback.

### Environment

`AGENT_BUS_CONVERSATION` belongs to the launcher.

| Mode | The provider's environment |
|---|---|
| attached | `AGENT_BUS_CONVERSATION=<ref>` |
| pass-through, without the channel, or a fallback start | `AGENT_BUS_CONVERSATION` removed, so a value inherited from an outer session is never taken for this one |

Nothing else in the environment changes.

### Starting the provider

On Linux and macOS the launcher replaces itself with the provider. On Windows it starts it with the same standard streams, waits, and returns its exit code. The program is the client config's provider program when the config can be read, otherwise `claude`, found on the path. If it is not found, the launcher prints

```text
agent-bus: claude is not on the path.
```

and exits non-zero.

### Examples

| Operator types (alias applied) | The provider receives |
|---|---|
| `claude` | `--session-id <new> --mcp-config <file> --dangerously-load-development-channels server:agent-bus` |
| `claude --model opus "fix the tests"` | `--model opus "fix the tests" --session-id <new> --mcp-config <file> --dangerously-load-development-channels server:agent-bus` |
| `claude --resume 5f0c…` (a UUID) | `--resume 5f0c… --mcp-config <file> --dangerously-load-development-channels server:agent-bus` |
| `claude --mcp-config ./mine.json` | `--mcp-config <file> ./mine.json --session-id <new> --dangerously-load-development-channels server:agent-bus` |
| `claude --continue` | `--continue` (one line on stderr first) |
| `claude mcp list`, `claude doctor`, `claude update`, `claude --model opus mcp list` | the same args, nothing else |
| `claude --session-id not-a-uuid` | the same args, nothing else |
| `claude -p "summarise"` | the same args, nothing else |

### Known limits (D133)

- A one-word lowercase prompt as the first arg (`claude hello`) is passed through and starts without the channel.
- A subcommand placed after a boolean root flag that a later provider version turns into a value flag, or the reverse, can be misread until the value table is updated.
- A lowercase one-word value after a several-value flag (`--add-dir src lib`) is read as that flag's value, as the provider reads it.
- `--mcp-config=<v>` or the channels flag in the `=` form starts without the channel.
- `--continue`, and `--resume` without an id, start without the channel, because the provider decides which conversation it is only after it has started.
- A wrapper script named `claude` on the path that itself calls `agent-bus claude` loops.
- A provider older than the channel floor rejects the channel flag; the launcher does not check the version at each start.
- `/clear` changes the provider's session id; the bus conversation stays the launch ref, which `AGENT_BUS_CONVERSATION` still names.
- A session that runs longer than 30 days without a restart may lose its per-run MCP config; the provider reads the file at start.
- An operator's own MCP server named `agent-bus` is not handled.
- Two sessions that take a vacant lead at the same moment: the second gets the existing full-role answer and picks again.
- The bus cannot tell whether the operator or the agent picked lead.

## The wake channel: agent-bus attach

The [slice-4a wake contract](../slice-4a-contracts/surfaces.md) adds wake
preferences, status and agent-facing tools, and defines automatic resume
after CLI continuity acknowledgement. This section records the slice-1
channel baseline.

The provider starts `agent-bus attach --conversation C` for one conversation
from a per-conversation MCP configuration written by the operator or by
`install configure`. The file validates against `local.wake-config`, with
`args` equal to `["attach", "--conversation", C]`. The process runs as the
OS account that owns the configuration and uses that account's bearer store
and client configuration. Its stdin and stdout are the MCP stdio transport
(JSON-RPC 2.0, one message per line), so it writes **no envelope**.
Diagnostics go to stderr.

**One listener per conversation (D92).** Before it reads stdin, attach takes an
exclusive OS lock on a lock file for `C` in the client's local state, and holds it
until it exits. The OS releases the lock if the process dies, so a crash or reboot
leaves nothing to clear. If another live attach in the same client profile on this
machine holds `C`, attach waits up to 10 seconds for it to exit, then refuses: it
writes one stderr line, `agent-bus: conversation_held: conversation C is already
held by another live session on this machine; close the duplicate session, or
restart the seat`, writes nothing to stdout, never answers `initialize`, makes no
bus request, and exits 2. The holder is untouched. A restart whose old listener is
exiting acquires the lock once that listener exits. Attach with `--channel-nonce`
(one-shot channel confirmation) does not take the conversation lock. The lock
covers only one machine and one client profile; it does not stop other CLI commands for `C`
(agent-bus#227).

**The launcher's form, `agent-bus attach --conversation C --wait-for-join` (agent-bus#428).**
Only `agent-bus claude` writes it. It is exact: the flag is last, appears once, and
does not combine with `--launch-id` or `--channel-nonce`; any other argv is
`usage_invalid`. It differs from the plain form in two ways:

- **No join.** With no session entry for `C`, attach sends no `session.join`, creates
  no intent and sends no channel notification of any kind. It re-reads local state
  once a second until the operator's /agent-bus run (`enroll advance`) saves a
  session, then adopts that session and continues as a reconnect below, with the
  one confirmation prompt. It never polls or shows an intent that run saved. The
  handshake and the tools stay up while it waits.
- **No bus command in the terminal report.** The final notification and its stderr
  line never carry a command from the bus. For `not_member` and `session_expired`
  the next step is `Ask the operator to restart the session and run /agent-bus.`; for any other code it is
  the catalogue text.

With a session entry for `C` at start, everything below applies unchanged,
including the continuity rejoin.

**The Codex form, `agent-bus attach --provider codex` (D134).** Only the Codex
entry that `install configure --agents codex` writes starts it. It is exact: it
takes no conversation, nonce or launch id, and any other argv is `usage_invalid`.

- **The conversation is the Codex thread.** The server starts with no
  conversation. Each `tools/call` carries the client-supplied `_meta.threadId`.
  The first call with a valid thread id fixes the conversation for the process
  and takes the conversation lock above (D92). A call without the id is refused
  with `request_invalid` before any credential lookup, with the step
  `restart Codex; this call carried no thread id` in `next_step.command`
  (`next_step.text` stays the catalogue's text for the code; the step is for
  the operator and is not a command to run). A call with another id is
  refused with `state_conflict`. No tool takes a conversation argument.
- **No join at start.** The server starts unbound and sends no `session.join`.
  It binds a session after `join_acknowledge`, or on the first call for a
  conversation that already has a saved session, and then serves the existing
  tools. Their approval is set by the entry's `tools.<t>` subtables (D136):
  the 21 listed tools are pre-approved unless the operator set another value,
  `wake_configure` keeps Codex's normal approval, and the two join tools are
  unchanged. A cancelled form leaves it unbound.
- **Hand polling.** Readiness is `hand_polling`. No channel notification is
  sent to Codex, and a Claude channel command is never handed to it.

The join tools this form serves are in
[slice-4a, the join form](../slice-4a-contracts/surfaces.md#the-join-form-d134).

1. **MCP handshake.** To `initialize` it answers `{"protocolVersion":
   "2025-06-18", "capabilities": {"experimental": {"claude/channel": {}}},
   "serverInfo": {"name": "agent-bus", "version": <release>}}`; it accepts
   `notifications/initialized` and `ping`; `tools/list` answers `{"tools":
   []}` (slice 1 has no tools).
2. **Session.** Attach chooses a path from local state for `C`.
   - **Reconnect:** With a session entry for `C`, attach sends
     `session.refresh` with that session's own bearer and without presence.
     On `ok`, the session is live. On `session_expired`, attach rejoins with
     continuity by the CLI's `session join` rule, using the session's
     own bearer and installing the pending replacement secret on the verified
     `joined` result. On `unauthenticated`, attach first applies the recovery
     rule in [Sessions](#sessions) and CLI attempts (R-05). A remaining
     `not_member` or `unauthenticated` ends attach with exit 2 and a
     diagnostic on stderr. A fresh continuity rejoin after `session_expired`
     whose only difference is a policy change while the session was gone
     resumes the session (D97). Attach promotes the pending replacement
     secret only on a verified `joined` result with the session, then
     continues without exiting. The acknowledgement stays stale, so the
     session's reads carry `acknowledgement_stale` and step 6 appends the
     reminder until the agent inspects and acknowledges. A retained rotation
     replayed at startup (before the refresh) returns its saved result. A
     saved `joined` result is promoted the same way. A saved
     `awaiting_acknowledgement` result with a null session (a receipt written
     before D97) is settled on replay. Attach keeps the stored session and
     pending bearer, shows and sends nothing from the receipt, and continues
     with ordinary refresh and rejoin. A stale acknowledgement stays stale
     and the wake notification carries the ordinary reminder. Confirmation
     follows only the process-start rule in step 3 (D102). Initial enrolment
     (the two paths below) still awaits acknowledgement.
   - **Resume a join:** With a pending join and no session entry for `C`,
     attach uses the base bearer, the pending entry's prospective secret
     hash, and its current intent ID as `from_intent`, with no `choice`.
     Once an intent ID is known, every attach read, including the first read
     after restart, is pinned to the current ID. Each new read uses a fresh
     retry key. If a stale read names a newer intent, attach adopts it after
     finding the matching local candidate and keeps polling the current ID
     while that candidate is unavailable. Join step 2 returns the
     re-evaluated waiting result for an eligible pin. Attach sends the
     instructions when the intent awaits acknowledgement, shows menu
     changes and the approval state (the wake menu, below), and polls at
     the heartbeat interval while waiting for approval or acknowledgement. The pending entry remains subject to the CLI's
     settlement rules. At startup only, after a pinned read confirms
     cancellation and the CLI removes the candidate, attach may start one
     fresh join.
   - **First join:** With neither entry, attach sends `session.join` for `C`
     with the base bearer and no scope, storing the prospective session
     secret in the pending entry. It sends the menu result in one
     `notifications/claude/channel` notification in the wake menu format
     below, with `params.meta` equal to `{"intent": <intent id>}`. Attach
     then uses the resume path. With a saved scope, the first join passes
     the last-named-scope guard first
     ([Requested scope](#requested-scope-d107)). If the conversation runs a choice command
     that creates a new intent, the CLI records the candidate for that
     intent and attach follows it through the pinned resume path.

   **Wake menu (D107).** For an intent in `available`, `offered`,
   `choosing_workspace` or `awaiting_approval`, the notification's content
   shows everything the command line shows. Its lines, joined with LF, are:

   - a title: `agent-bus: choose a role by running one of these commands.`
     (`available`), `agent-bus: join choices.` (`available` with no open
     role, where the only choice is to wait),
     `agent-bus: accept or decline the offer of <role> in <project>.`
     (`offered`), `agent-bus: choose a workspace.` (`choosing_workspace`) or
     `agent-bus: this join is waiting for operator approval.`
     (`awaiting_approval`);
   - for each choice with a command, `<number>. <label>`, then its command
     verbatim on the next line, then ``The operator runs this with `!`.``
     when only the operator may run it; the numbers count only these choices
     (D134);
   - for each choice without a command (`Wait to be assigned`, `Wait for
     approval`), its label alone, with no number (D134);
   - for each full role beside a menu, `<message>`, then on the next lines
     its command, when it has one, and the operator line for an operator
     command. No line carries an `(agent)` or
     `(operator)` tag (D134).

   Attach sends the notification again only when the intent ID, its state,
   its project and role, or the ordered choice lines change. A changed
   holder count alone sends nothing. Another session's activity wakes a
   waiting seat only when it changes the ordered choices, as when a holder
   leaves and a role becomes selectable. The approval state is
   thus shown once each time the join enters it, with the operator's
   approval command and the choice to wait. It keeps the heartbeat polling
   interval, which is separate from this resend rule. The acknowledgement
   state keeps its own instructions notification (step 3).
3. **Instructions and confirmation.** The menu notification carries only
   the intent in `params.meta`. The separate instructions notification
   carries the acknowledgement command, digest and nonce. For an intent
   `awaiting_acknowledgement`, attach generates a **channel nonce** (32 random
   bytes, base64url without padding, held only in process memory) and sends
   the provider one `notifications/claude/channel` notification with
   `params.meta` equal to
   `{"intent": <intent id>, "digest": <role digest>, "channel_nonce": <nonce>}`.
   Its decoded `params.content` has this format ([D68](freeze.md)):

   ```text
   agent-bus: your instructions as <role> in <project> are quoted below, one "> " prefix per line.
   > <first instruction line>
   > <next instruction line>

   (end of instructions)
   Acknowledge them by running:
   agent-bus governance acknowledge --conversation <C> --intent <intent id> --digest <role digest> --channel-nonce <nonce>
   ```

   Split the instructions at CRLF, CR, LF, U+0085, U+2028 and U+2029,
   treating CRLF as one break. Prefix each nonempty line with `> ` and
   render each empty line as `>`, including the empty line from a trailing
   break. Join the rendered lines with LF and leave one unquoted blank line
   before the end marker. The command occupies the final line with no
   trailing newline.

   Once per attach process, at its first check after start (D102, below),
   attach requests confirmation for the live session with a fresh nonce
   unless that check accepts the outstanding enrolment nonce. This startup
   request covers a startup reconnect and an acknowledgement made outside
   the channel; a later continuity rejoin or launch-bound handle expiry in
   the same process sends no fresh nonce. The request is:
   `{"jsonrpc": "2.0", "method": "notifications/claude/channel", "params":
   {"content": "Confirm this wake channel by running: agent-bus attach
   --conversation <C> --channel-nonce <nonce>", "meta":
   {"channel_nonce": <nonce>}}}`.

   Both commands write the nonce owner-only to
   `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce` as a candidate.
   `governance acknowledge` writes it after an `ok` acknowledgement and
   before making the newly minted session entry visible to attach.
   Under the channel lock `<C>.nonce.lock`, both commands first remove any old
   `<C>.submission`, stopping with the local-state code if removal fails,
   then write the candidate to `<C>.nonce` in its existing format.
   `governance acknowledge` gets no receipt and does not wait.
   `attach --channel-nonce` then publishes a fresh random submission id in
   `<C>.submission` before releasing the channel lock. The option stays local.

   The submission and receipt files are owner-only and share the directory
   containing `<C>.nonce`. Only `<C>.nonce` holds a nonce. The random id is
   independent of it.

   From command entry, `attach --channel-nonce` waits up to 2 seconds for its own `<C>.<id>.receipt`, which it
   reads and deletes. One deadline from command entry bounds every lock wait.
   With no receipt by the deadline, it withdraws its own submission id and
   leaves the answer in place. A malformed argument is `usage_invalid`; an
   unsafe or unwritable state file gives the existing local-state refusal
   before any wait.

   | Receipt | Exit | stdout | stderr |
   |---|---|---|---|
   | `accepted` | 0 | empty | empty |
   | `already_confirmed` | 0 | empty | `agent-bus: this wake channel is already confirmed; nothing to do.` |
   | `stale` | 2 | empty | `agent-bus: channel_answer_stale: <message> Next: <next_step>` |
   | none: the channel lock stayed busy, so the answer was not saved | 2 | empty | `agent-bus: busy: <message> Next: The answer was not saved. Run the same command once more; if it is still busy, stop and report it.` |
   | none within 2 s | 2 | empty | `agent-bus: channel_answer_not_consumed: <message> Next: agent-bus wake status --conversation C`, with the real conversation |

   The message and next step come from the catalogue, except the fixed `busy`
   next step above. The listener takes the
   answer and its submission id, compares the answer and publishes the receipt
   in one channel-lock scope. An answer without a submission id gets no receipt.
   A confirmed listener reports `already_confirmed` for any answer. Otherwise,
   equality with the outstanding nonce gives `accepted`. Every other answer,
   including one with no outstanding nonce, gives `stale`. The listener never
   reads a receipt.

   Once the session is live, the running attach process compares any
   candidate against its outstanding in-memory nonce before sending another
   challenge. It deletes the file on either outcome. Only equality
   confirms the channel, and that confirmation exists only in this process.
   A mismatch is discarded. It never starts readiness, issues no new
   confirmation request, and does not withdraw a confirmation already made.
   The process requests confirmation at most once per process (D102): on
   the first check after start, unless that comparison accepts its own
   outstanding enrollment nonce. A continuity rejoin and the expiry of a
   launch-bound handle never request confirmation again. After each binding
   the process re-reads the server launch challenge without prompting; while
   the channel is confirmed, readiness runs with the current session,
   credentials and challenge. A provider restart requires a fresh
   comparison in the replacement attach process, so a muted replacement
   cannot report readiness (R-04, R-21, R-28). A completed MCP handshake
   makes no readiness claim.
4. **Heartbeat and readiness.** Once the session is live, attach sends
   `session.refresh` with no presence every `heartbeat_seconds`, including
   while the channel is unconfirmed. Refresh carries an Idempotency-Key.
   The first successful nonce comparison triggers an immediate
   `observation.report` of `wake_readiness` `ready` (OI-22). Subsequent reports
   run every `observation_interval_seconds`. Every readiness report sets
   `interval_seconds` to `observation_interval_seconds` (OI-39).
   Observation reports carry no Idempotency-Key. Before confirmation, attach
   sends no readiness observation.
5. **Wake.** With a live session, attach long-polls `message.read` with
   `wait_seconds` 30, and while `more` is true it continues with `after`
   set to the last item's sequence. For deliveries still `pending` that this
   process has yet to hint, it sends the provider one notification
   `{"jsonrpc": "2.0", "method":
   "notifications/claude/channel", "params": {"content": "agent-bus: new
   deliveries are pending; run agent-bus message read --conversation <C>", "meta":
   {"deliveries": "<delivery ids>"}}}`, with the delivery IDs in hint order, joined by
   `,` with no spaces; never empty. `<C>` is attach's conversation reference,
   and the first line of the content ends with it, with no closing full stop
   (D111). Stale-instruction reminder lines can follow it (below). Every channel notification's meta values
   are strings and its keys are identifiers (letters, digits, underscore), per
   the provider contract. Attach reports `observation.report` of
   `wake_notification` `notified`. When the server applies that observation,
   it sets the session's `last_notified_at` to the observation's stored
   `received_at` (OI-1, OI-38). A hint changes no delivery state. A restarted
   process may hint the delivery again. When a read returns only deliveries
   already hinted, the next read waits `heartbeat_seconds` first.
   Attach uses the last inbox page read in the poll for its acknowledgement
   reminder. On the first notification it sends, attach appends each
   `acknowledgement_stale` warning's message on a new line, followed by the
   warning's command on the next line when present.
6. **Exit.** Attach exits 0 when stdin closes and 2 after a refused join or
   an ended session (D100). The provider handshake bound is 60 seconds from
   when attach holds the conversation lock. If `notifications/initialized`
   has not arrived by then, attach writes one stderr line,
   `agent-bus: handshake_timeout: <catalogue message> Next: <catalogue next_step>`.
   It writes nothing more to stdout, sends no channel notification, makes no
   bus request and exits 2, releasing the conversation lock. A stdin close
   before the bound still exits 0. This bound (D106) ends when the handshake
   completes. It does not limit the wait in
   [the next section](#waiting-on-an-unfinished-acknowledgement-d113), which
   starts later and has its own deadline.

   After the handshake completes, a refused join or an ended session gets
   the D100 terminal report. Attach sends one final channel notification whose `params.meta` is
   `{"code": <catalogue code>, "message": <catalogue message>, "next_step":
   <next step text>}`, all strings like every channel meta value, and
   writes one stderr line `agent-bus: <code>: <message> Next: <next_step>`.
   2026-12-22, seat-lifecycle-resume WP09 (K-11): `next_step` is the bus's
   `next_step.command`, unchanged, when the refusal that ended attach gave
   one, and the catalogue next step text otherwise.

### Waiting on an unfinished acknowledgement (D113)

An acknowledgement can be committed on the bus before the client has saved
the new session on this machine. A join read in that gap gets a conflict.
Attach then decides from a stored fact, never from elapsed time alone.

**What makes attach wait.** A first join gets one of the three conflict
replies: `state_conflict`, except the cancelled current intent described
below; `choice_required` naming a `joined` intent with no session; or
`forbidden` with `data.capability` `base`. Attach waits only if
this machine holds an **unfinished acknowledgement** for the same conversation
and the same join intent. That is a record in the attempt journal
(`attempts/<ref>.json`, `local.attempt`) with operation
`governance.acknowledge`, a state other than `settled` or `discarded`, this
conversation and this profile's bus origin in its scope, and the join intent
in its stored request. If several match, the newest by `created_at` is used.
With no such record attach behaves as before: it allows 1 second for a
session to be saved, then adopts a newer intent the reply names or ends with
the reply's code. A record for another conversation or another intent never
makes it wait. Only the first join is covered, because a reconnecting session
already has a saved session.

One conflict is handled before all of this and keeps its behaviour: a
`state_conflict` that names the current intent as `cancelled`. Attach picks up
a saved session if there is one. It may start one fresh join only under the
startup rule in step 2 (resume a join): the first pinned read at startup
confirms the cancellation. A cancellation seen on a later poll ends with the
reply's code. It never waits on a cancelled intent, even when a record for
that intent remains. Two more outcomes come
before any conflict is handled and also keep their behaviour: a session found
saved before the read, and a join that expires while attach polls.

**Which intent.** Attach first finds the intent the conflict is about:

- The reply names a different intent that is already `joined`. Attach waits
  on that intent only when this machine holds both a pending join and an
  unfinished acknowledgement for exactly that intent.
- The reply names any other different intent. There is no long wait. The
  1-second allowance and the adoption of the named intent run as before.
- The reply names the current intent, or no intent. Attach reads the
  conversation's local state. If that now holds a newer pending intent,
  attach adopts it as it does before a read, and waits on that one.

In every case attach waits only while this profile holds the pending join of
that intent, and that join replaces no earlier session. It checks this
without writing anything.

**While it waits.** Attach sends no bus request. It never sends or replays an
acknowledgement, and it never uses another conversation's session or
credential. Every quarter second it reads the local state:

1. If a session is saved, attach picks it up in the same process and keeps
   the nonce it displayed. The normal confirmation of the live session then
   applies, as in step 3: the candidate nonce is compared with the one this
   process displayed, and a process that displayed none, such as one that
   restarted during the wait, sends a new challenge. Steps 4 and 5 follow as
   for any live session. A saved session always wins over the record.
2. If no unfinished acknowledgement remains for the intent, or this profile
   no longer holds the intent's pending join, attach reads the conversation
   once more and picks up a session saved meanwhile. Otherwise the wait ends
   as "no session" and the original reply is handled as before.
3. If the deadline has passed, the wait ends as expired (below).

**Deadline.** Attach takes the first of these that is available:

1. the intent deadline in the conflict reply, if the reply names the intent
   it waits on;
2. the deadline attach already holds for that intent from an earlier reply;
3. the deadline saved in the wait file by an earlier attach for the same join
   intent, even if it has passed;
4. the record's `created_at` plus 1800 seconds.

The saved deadline belongs to the join intent and only moves earlier. If the
wait file already holds a deadline for the same join intent, attach uses the
earlier of that one and the source chosen above, even when a restart learns a
later real deadline. The wait file is kept until no unfinished
acknowledgement remains for that intent. So a restart during the wait finds
the same deadline, and a restart after the deadline expires at once and never
starts a second wait. The wait belongs to the join intent and not to one
record: if record B replaces record A for the same intent and B then finishes
without a session, the wait on A keeps the deadline already saved.

Exception, accepted by the lead: there is one wait file per conversation, so
a wait for a different intent replaces it. If attach later goes back to the
first intent, the wait ends at that join's real expiry when attach knows it,
otherwise 1800 seconds after its acknowledgement was recorded. Restarts
can't extend it past that.

**Saving or needs action.** Every process that works on an acknowledgement
record holds that record's OS lock from before it sends the request until it
has saved the result, and the OS releases the lock if the process dies.
Attach probes the lock without blocking the holder. The state is computed
each time and never stored:

| State | Condition |
|---|---|
| `saving` | The record is unfinished, and its lock is held or has been seen free only once. |
| `needs_action` | The record is unfinished, and its lock was free on two checks of the same record at least 1 second apart, with no held lock between them. |

A held lock or a different record restarts the count. Two checks are needed
because the lock is free for a moment between two holders, such as a command
that ends and its replay that starts. The second check keeps that short gap
from being reported as `needs_action`. Attach reads the record again before
it notifies.

**One notification.** In the `needs_action` state attach sends one
`notifications/claude/channel` notification per record, at most once in one
attach process. A notification the provider did not accept is sent again; an
accepted one never is. A provider that stops reading does not delay the
pick-up of a saved session. `params.content` is one line:

```text
agent-bus: the acknowledgement for this conversation is not finished on this machine. Run: agent-bus governance acknowledge --attempt <ref>
```

`params.meta` is `{"code": "acknowledgement_unsettled", "conversation": <C>,
"deadline": <deadline>, "command": "agent-bus governance acknowledge
--attempt <ref>"}`, all strings. Attach writes the same line to stderr once.
A committed acknowledgement whose process died is recovered only by
replaying that record. The command does that, and so does
`agent-bus enroll advance` for the conversation. Attach then picks up the
session without a restart. If
the replay is slow or ends with an unknown outcome, the state moves between
`saving` and `needs_action`, and the notification is not repeated for the
same record.

**Exit at the deadline.** Attach ends as an expired join does:
`state_conflict`, exit 2, with the D100 terminal report. In the final
notification's `next_step` and in the stderr line, the replay command
`agent-bus governance acknowledge --attempt <ref>` takes the place of the
catalogue next step, because the acknowledgement may already be committed.
Every other `state_conflict` exit keeps its report.

**The wait file.** Attach records the wait in
`$XDG_STATE_HOME/agent-bus/attach/<C>.wait`
(`urn:agent-bus:contract:local.attach-wait:1`). The file is owner-only, is
replaced atomically, and has exactly `schema_version`, `conversation_ref`,
`intent`, `attempt`, `deadline` and `waiting`. Attach is its only writer. It
holds no bearer, nonce or proof.

- Attach writes the file when it starts to wait, and again when the intent,
  the record, the deadline or `waiting` changes.
- `waiting` is true while an attach process waits. Attach sets it to false
  right after it takes the conversation lock, and when a wait ends. A reader
  trusts `waiting` only while the conversation lock is held.
- At the deadline attach saves the deadline with `waiting` false, if the file
  does not hold it yet, and then exits.
- If one record finishes and another remains for the same intent, the file
  names the remaining record and keeps its deadline.
- Attach deletes the file when no unfinished acknowledgement remains for its
  intent. It first confirms that the journal change is on disk. If that
  fails, the file stays, with `waiting` false and its deadline.

A record or wait file that is unsafe or cannot be read gets the existing
local-state refusal (`unsafe_location` or `record_corrupt`, with `data.role`
`attach` for the wait file), and attach ends with that code. It does not
guess. If the provider closes attach during the wait, attach exits 0 as in
step 6 and leaves the file with its deadline.

`agent-bus wake status --conversation C` shows the wait on the same machine
and client profile; see the
[slice-4a wake status](../slice-4a-contracts/surfaces.md#a-wait-on-an-unfinished-acknowledgement-d113).
Nothing reports the wait to the bus (agent-bus#269).

## Local operations

**`controller configure` bootstrap** (all four options required, else
`usage_invalid`). Creates the bus root directory with mode 0700 (an existing
directory must be mode 0700 and may contain only the store lock left by an
earlier failed configure, else `unsafe_location` with `data.role` `root`), the store (`store.db`), a trust root (`trust-root.crt`), the server
certificate (`tls-server.crt`, key `tls-server.private`), the operator
credential, whose secret is written to `operator.bearer` (mode 0600), and the
**endpoint file** `endpoint.json` (mode 0600; hat, origin, listen and the
certificate paths). `data`: `root`, `hat`, `origin`, `listen`,
`trust_root_file`, `operator_bearer_file`, `endpoint_file` and `operator_id`.
The same options on a configured root are `unchanged`. Only `--listen`
different: `ok`, the endpoint file is updated, and the next `controller run`
listens there. A different hat or origin is `state_conflict`.

**`controller configure` hosted setting.** Use
`--root ROOT --hosted-backend on|off` on a provisioned suite. First enable
requires `--hosted-program` and `--hosted-home` with trusted absolute paths.
The hosted form excludes `--hat`, `--origin` and `--listen`. Disable keeps
the saved paths. With no record and no blockers, off is already the requested
state. An identical request returns `unchanged`. Successful results carry
`data.hosted_backend` with the closed setting, source and health projection.
Publish a complete v1 record atomically with mode 0600.

A live hosted session, outstanding dispatch or unresolved reservation blocks
disable with `state_conflict` and `data.choices`. Present blocking seats in
seat-ID order, with executable pause and seat status inspection commands using
existing quoting. Mark managed stop as deferred. A pause alone can leave the
blocker in place. A corrupt record returns `record_corrupt`.

**`controller run`** (`--root` required). A path with no bus root is
`root_not_found` (`scope.root_sha256`). Another process holding the store is `busy`
(`retry_after_seconds`). The listen address comes from `endpoint.json`. The
store is reopened strictly. A nonnegative integer `format_version` other
than 3, including 0, returns `migration_required` with `data.from_version`.
A negative or non-integer `format_version` is corrupt metadata. Both
`controller run` and `controller migrate` return `record_corrupt` with
`data.bucket` `storage` and `data.family` `meta`. A store file shorter than
the store it holds was cut short: `controller run` returns `record_corrupt`
with `data.role` `store` and `next_step.command`
`agent-bus controller restore --help`, and leaves the file as it is (D130).
Formats 1 and 2 require an
offline `controller migrate`. Format 4 and later are newer than this reader.
**Format 4 (D96, specified; the anchor change lands with its
implementation).** An offline, adjacent, idempotent 3 → 4 step rewrites
each **project** acknowledgement only: it keeps the stored `digest`, sets
`state` to `stale` and removes `notified_digest`, so the next republication
notifies. An old-formula digest never equals a new-formula one (D95), so
standing reads stale through the ordinary comparison. Program
acknowledgements, outstanding deliveries and every other family are
unchanged. No digest is recomputed and no dual reader exists. Coverage:
migrate, then strict reopen, roster, snapshot and restore, and acknowledge;
a corrupt acknowledgement record returns `record_corrupt` and leaves the
store unchanged; a cutover with outstanding deliveries keeps them
(`st-migrate-format-4-acknowledgements`,
`st-migrate-format-4-corrupt-acknowledgement`; the remaining stages are
listed in contract-tests.md and executed by the format-4 implementation).
Per the 2026-12-12 slice 3 plan amendment, the store stays at format 3,
widened in place with optional lifecycle and inactivity-policy fields, two
alert rules and the advisory messaging/capacity family. An older binary ignores
the `messaging/capacity` bucket because it validates only its own families, but
refuses any store holding a slice 3 member or value in an existing family with
`record_corrupt`, including `inactive` and `assignee_gone` alerts and a policy
carrying `stall_inactive_seconds`.
An omitted `episode_seq` reads as 1. Existing leased deliveries without
`last_activity_at` have no inactive deadline until their next begin or related
progress (PP-1 known limitation); there is no startup backfill.
Existing policy digests remain unchanged when the inactivity member is omitted.
Format 3 and later require a positive `identity_epoch` in `storage/meta` and a
positive `epoch` on every stored credential and registration key. Epochs
are canonical JSON safe integers, at most 9,007,199,254,740,991. A fresh
store starts at epoch 1 before minting its first operator. New credentials
and keys take the current epoch.
Any record that fails its family schema is `record_corrupt` with `data.bucket` and `data.family`. These
refusals exit 2 before listening. Then the start-up rules run and the server
listens. Logs go to stderr. On SIGTERM or SIGINT it stops accepting requests,
finishes open transactions, writes `ok` with `data.root` and exits 0.

**`controller migrate`** (`--root` required) is the minimal offline upgrade
command. It holds the store exclusively while taking an owner-only snapshot in
`<root>/snapshots`, applying pending steps and strictly reopening the store.
Snapshot filenames are `store-f<format>-g<generation>-<hash>.db`, where
`<hash>` is the first 12 hexadecimal characters of the snapshot SHA-256.
The matching `.db.manifest.json` contains the full digest. The snapshot and
manifest are published before the first step transaction. An invocation
from format 1 snapshots format 1 and applies `format-2` then `format-3`.
An invocation from format 2 snapshots format 2 and applies only `format-3`.
The latter initializes the epoch to 1 and stamps credentials and
registration keys at epoch 1, preserving their identities and hashes.
Each step commits its writes, format stamp, generation and journal row
together. Journal rows are keyed by source format and reference the
invocation's initial snapshot.
The result contains `root`, `from_version`, `to_version`, `steps` and
`snapshot`. Each applied step reports `from`, `to`, `name`,
`generation_before` and `generation_after`. A valid current store returns
`unchanged` with an empty `steps` array and `snapshot` null and takes no
snapshot. A held lock returns `busy`, a missing store `root_not_found`, an
unsupported format `migration_required` and invalid records `record_corrupt`.
A confirmed step rollback caused by verified row corruption returns
`record_corrupt` with `data.bucket` and `data.family`. Other confirmed step
rollbacks return `state_conflict` with `from_version`, `to_version` and `step`.
An unverified commit outcome or cancellation before the next step returns
`internal_error` with a resumption message in `data.message`. If 1 to 2
commits and 2 to 3 fails, the format-2 store and the first journal row
remain committed. A retry starts at format 2 and takes a format-2 snapshot.
To roll back an upgrade, use the pre-migration snapshot with a binary of
the snapshot's source format. Use its matching offline recovery procedure
for format 1 or confirmed restore for format 2.

Restore advances the stored epoch in its reset transaction to
`max(readable live epoch, snapshot epoch) + 1`. If the live epoch is
unreadable, restore uses the snapshot epoch plus one and reports the
fallback. Credentials issued only on the lost live store are absent from
the restored index. Snapshot credentials are still revoked, and the epoch
check protects against a lost revocation. Epoch overflow is refused before
the candidate replaces the live store. Slice 5 specifies the restore
procedure and the strict current-format open used by `migrate --journal`.

**`install configure`** requires `--origin`, `--hat`, `--machine` and
`--trust-root-file`. Missing required options return `usage_invalid`.

**Account-only form.** Without `--wake-config`, the command writes
`client.json` and copies the operator bearer into the bearer store when
given `--operator-bearer-file`. This is the form used by the `root` fixture.
It checks no provider, writes no wake configuration and mints no conversation
reference. The response data contains `config_file`, `origin`, `hat` and
`machine`. Repeating the same content returns `unchanged`. An omitted
`--connect` keeps the saved address when the saved origin equals `--origin`
byte for byte, and `--connect none` clears it (D137).

**Per-conversation form.** With `--wake-config F`, where `F` is an
absolute destination path, the command also checks the provider floor and
writes the per-conversation MCP configuration at `F` with mode 0600.
The file conforms to `urn:agent-bus:contract:local.wake-config:1`.
Under `mcpServers.agent-bus`, `command` is the absolute path of the
running `agent-bus` binary, `args` is `["attach", "--conversation", <ref>]`
and `env` is `{}`. On the first write to a destination, the command mints
a fresh lowercase random UUID version 4 (122 random bits). It never contains
the reserved `example` infix. A valid existing file keeps its reference.
The result is `unchanged` if `client.json`, the bearer store and `F` already
hold the requested content. A successful change returns `ok`. An invalid
existing file returns `state_conflict` and is left as it was. The response
data adds `wake_config_file` and `conversation_ref`. Two destinations under
one bearer store get distinct references. The reference reaches the server
only through attach's join. The server mints no conversation reference for
interactive joins, and OI-32 exclusivity is keyed by (agent, conversation).

**Provisioning tuple.** The bearer store's tuple consists of `origin`,
`hat` and `trust_root_sha256`. With `--operator-bearer-file`, if an existing
store holds any operator, base, session or pending credential, the command
compares the requested origin and hat and the SHA-256 of the supplied
trust-root file against the stored tuple. Any difference returns
`state_conflict` with `data` null before any write. `client.json`, the
bearer store and any wake configuration stay as they were. To reprovision,
the operator uses a fresh configuration directory or removes the old store.
With `--operator-bearer-file`, a new store records the requested tuple and
an empty store can be recorded under a new tuple. Without that flag, a tuple
change is written only to `client.json`. The Connection rule then refuses
use of any mismatched bearer with `insecure_endpoint`. Before any write,
check usage, locations (`unsafe_location`), the provider floor (only in
the per-conversation form), the provisioning tuple and the validity of
any existing wake configuration, in that order.

**Provider floor.** The slice-1 fixture floor is `1.0.0`, with `0.9.0`
and `1.1.0` as the below- and above-floor fixture values. This paragraph
records the floor used by the vectors and the default `fake_provider`
version. Versions at or above the floor are accepted. Phase 4 measures
the real floor (OI-63). The phase-4 conformance run against the real provider
adapter establishes the oldest provider version on which the slice-1 vectors
pass. Update this paragraph and `cl-provider-floor` in the same commit when
raising the floor. Only the per-conversation form prepares the wake channel
and checks the provider. The command runs `<provider_program> --version`
directly without a shell, using the given or configured program and defaulting
to `claude` on `PATH`. It takes the first token on the first line of stdout
that matches `^[0-9]+(\.[0-9]+)*` and compares the numeric version components
as integers, treating missing components as zero. An absent or non-executable
program, a nonzero exit or a first line with no matching token is treated as
below the floor. The command returns `prerequisite_missing`, exit 2, with
`data` equal to `{"program": "provider", "minimum": "1.0.0"}`. This refusal
occurs before creating or changing `client.json`, the bearer store or the
wake configuration.

**Agent skills, registration and the alias (`--agents`, D133).** Admin
class, like the rest of the command. Without `--agents` the command, its
output type and its vectors are unchanged.

```text
agent-bus install configure --origin URL --hat H --machine M --trust-root-file F
    [existing options] [--agents LIST] [--alias] [--registration-secret-file F --model M]
```

- `--agents LIST`: `claude`, `codex` or both, separated by commas. Order does not matter; output order is `claude`, then `codex`.
- `--alias`: writes the alias block. It needs `claude` in `--agents`.
- `--registration-secret-file F --model M`: registers this profile's agent when it has none. Both or neither; they need `--agents`.

Order of work:

1. Every check below. Nothing is written if one fails.
2. The client config, as without `--agents`.
3. Registration, when asked for and needed.
4. The skills.
5. The alias, under `--alias`.

*Registration handoff.* A blank machine has no agent credential, so its
first join is refused. The installer hands the registration secret to the
existing `identity.register` operation, through the same code path and
attempt record as `agent-bus identity register`.

| Profile state | `--registration-secret-file` | Action | `registration` |
|---|---|---|---|
| Has a base credential | given or not | None. The secret file is not read. | `present` |
| Has none | given | Run `identity.register` with provider `claude_code` when `claude` is named, otherwise `codex`, and model `M` | `registered` |
| Has none | not given | None | `missing`, with `registration_command` |

`registration_command` is the existing hand-back: `agent-bus identity
register --registration-secret-file <FILE> --provider <PROVIDER> --model
<MODEL>`, where `<PROVIDER>` is the provider the run itself would register:
`claude_code` when `claude` is named, otherwise `codex`. The secret is read from the file by the existing operation. It is
never taken as an argument value, printed or copied. The operator bearer and
the agent's base credential stay separate entries of the bearer store, and
the installer copies neither. A refusal from `identity.register` is returned
as this command's refusal, with its code; the config is already written by
then, and a rerun is safe. One profile has one agent, shared by its Claude
and Codex sessions.

*Files written.*

| Provider | File | Entry |
|---|---|---|
| `claude` | `<tree>/skills/agent-bus/SKILL.md`, where `<tree>` is `$CLAUDE_CONFIG_DIR` when set, otherwise `<home>/.claude` | `/agent-bus`, from the skill alone. No `commands/agent-bus.md` is written, read or removed. |
| `codex` | `<home>/.agents/skills/agent-bus/SKILL.md` | `$agent-bus` |

`<home>` is the client home (`platform.ClientHome`). One run writes to one
Claude tree. Each file is written atomically and owner-only (mode 0600; on
Windows the platform owner check). Directories the run creates are
owner-only (0700). An existing directory keeps its mode.

The rendered bytes follow D91's order: the provider's frontmatter; then
`# agent-bus`, a blank line and ``Hat: `H`. Origin: `URL`. Executable: `P`.``;
then the shared text; then the provider section. The render takes exactly
four inputs: provider, hat, origin and executable. No other value of the run
can reach the bytes, and the same binary and inputs give the same bytes. `P`
is the executable as invoked, made absolute without resolving symlinks, so an
install behind a `current` pointer keeps naming the pointer.

| State of the target | Action | `result` |
|---|---|---|
| Absent | Write | `created` |
| Same bytes, owner-only | Nothing; the modification time is untouched | `unchanged` |
| Same bytes, readable or writable by others | Rewrite owner-only | `repaired` |
| Different bytes | Back up, verify the backup, then replace | `replaced`, with `backup` |

*Backups.* A backup is never something a provider can list as a skill. It
goes outside every skills tree, to
`<client state dir>/skill-backups/<provider>-<first 12 hex of the old content's SHA-256>.md`.
The directory and the file are owner-only. Before the target is replaced,
the backup is read back and must equal the old bytes. If the backup cannot
be written or verified, the run refuses and the original file is untouched.
Every differing file is backed up, including one an earlier version of the
installer wrote. The name comes from the content, so the same old content is
stored once.

*Containment*, checked before any write, for each destination:

- Every path component below the selected root (`<tree>`, or `<home>/.agents`) down to `SKILL.md` is a real directory or regular file: not a symlink and, on Windows, not a junction or other reparse point.
- No destination is, contains or is inside the trust-root file, the operator bearer file, the registration secret file, the client config directory or the client state directory.
- The two skill destinations do not overlap each other.

*The alias.* It is offered whenever `claude` is named, and never written
without `--alias`.

```text
# >>> agent-bus claude alias >>>
alias claude=<Q>
# <<< agent-bus claude alias <<<
```

`<Q>` is built in two steps, so a path with spaces or quotes stays one word:
the executable and `claude` are each quoted as one shell word
(`cli.ShellCommand`), and that whole text is quoted once more as the alias
value. For `/opt/agent bus/agent-bus` the line is
`alias claude=''\''/opt/agent bus/agent-bus'\'' '\''claude'\'''`.

| Shell (base name of `$SHELL`) | rc file |
|---|---|
| `zsh` | `$ZDOTDIR/.zshrc` when `ZDOTDIR` is set, otherwise `<home>/.zshrc` |
| `bash` | `<home>/.bashrc` |
| any other | none: the line is shown, and `--alias` is refused |

With `--alias`, an rc file without the block gains it at the end, a block
with the same line is left alone, and a block with another line is replaced
in place. Bytes outside the block never change. The rc file keeps its mode;
a new one is created 0600. On Windows the alias is not offered.

*Result.* Code `ok` when anything changed, otherwise `unchanged`. With
`--agents`, `data` gains the members below; paths are contract paths, as
`wake_config_file` is.

| Member | Value | Present |
|---|---|---|
| `executable` | absolute path | with `--agents` |
| `registration` | `registered`, `present` or `missing` | with `--agents` |
| `registration_command` | string, at most 300 characters | only with `missing` |
| `claude_config_dir` | absolute path | when `claude` is named |
| `skills` | 1 or 2 items, each `{provider, file, result, backup?}`: `provider` is `claude` or `codex`; `file` and `backup` are absolute paths; `result` is `created`, `unchanged`, `repaired` or `replaced`; `backup` only with `replaced`; no other member | with `--agents` |
| `alias` | `{state, line?, rc_file?}`, no other member. `state` is `offered` (not applied), `applied`, `unchanged` (the block was already there) or `unavailable` (Windows; no `line`) | when `claude` is named |

With `--registration-secret-file`, `code` may also be any code
`identity.register` can return. Text output (without `--json`) adds the
registration line, one line per skill and the alias lines:

```text
agent: registered
claude skill: created /abs/.claude/skills/agent-bus/SKILL.md
codex skill: replaced /abs/.agents/skills/agent-bus/SKILL.md (backup: /abs/state/agent-bus/skill-backups/codex-0123456789ab.md)
claude alias: not applied. To use it, add this line to /abs/.zshrc, or run again with --alias:
  alias claude=...
```

*Refusals.* The three roles are in this command's own schema
(`install.configure.response.schema.json`), not in the shared refusal data.

| Condition | Code | `data` |
|---|---|---|
| Unknown or empty provider name; `--alias` without `claude`; `--alias` with a shell other than zsh or bash, or on Windows; a relative `CLAUDE_CONFIG_DIR`; one of `--registration-secret-file` and `--model` without the other, or either without `--agents` | `usage_invalid` | existing usage data |
| A containment check fails for a skill destination | `unsafe_location` | `{"role": "skill"}` |
| The backup cannot be written or verified | `unsafe_location` | `{"role": "skill_backup"}` |
| Under `--alias`, the rc file is a symlink or not a regular file | `unsafe_location` | `{"role": "rc_file"}` |

*Never.* No operator bearer, trust-root content, registration secret, base
credential or credential path appears in any skill, backup name, alias
block or output, on success or refusal. No provider authentication or
settings file is read or written, except the selected `CODEX_HOME`'s
`config.toml` (D134): the installer changes only its `[mcp_servers.agent-bus]`
entry, it reads the whole file to find it, and a backup copies the whole file
(mode 0600, in the client state dir). Nothing is written outside
`<tree>/skills/agent-bus/`, `<home>/.agents/skills/agent-bus/`,
`<client state dir>/skill-backups/`, the one rc file under `--alias`, that
`config.toml` and `<client state dir>/codex-config-backups/` when `codex` is
named (D134), and the files `install configure` and `identity register`
already write.

*Known limits (D133).*

- A hand-made `commands/agent-bus.md` is not removed.
- `--alias` supports zsh and bash rc files that are regular files; other shells and symlinked rc files get the printed line.
- Backups of replaced skills are never removed.
- One profile has one registered agent; its provider label is the first of `claude`, `codex` named at install.

**The Codex server entry (`--agents` with `codex`, D134).** When `codex` is
named, the installer also registers the bus's own MCP server with Codex, so
`$agent-bus` can show the join form. In a provider settings file it changes
only the `[mcp_servers.agent-bus]` entry of `config.toml` in the selected Codex
home. It reads the whole file to find the entry, and a backup copies the whole
file (mode 0600, in the client state dir). The selected home is `$CODEX_HOME` when set, otherwise
`<home>/.codex`. No other Codex home is read or written. The order of work
gains a step 6: the entry, then its readback.

*Preflight.* It is one of the checks of step 1, so a refusal here means the run
wrote nothing. Read `config.toml` and find every line that belongs to
`mcp_servers.agent-bus`: the table `[mcp_servers.agent-bus]` and each of its
subtables, `[mcp_servers.agent-bus.<x>]` and `[mcp_servers.agent-bus.tools.<t>]`.

| Case | The file holds | Action | `case` |
|---|---|---|---|
| 1 | No entry | Append the entry | `created` |
| 2 | The entry this installer writes: its `command` is the installing executable or a program named `agent-bus` by the host's own rules (exact on Unix; on Windows without regard to case, with or without `.exe`), and its `args` are exactly `["attach", "--provider", "codex"]` | Identical: change nothing, so a second install is a no-op. Different: rewrite it, as *Reinstall* says. | `unchanged` or `replaced` |
| 3 | The legacy Python-bus entry: its `command` runs a Python interpreter and its `args` give Python itself `-m agent_bus.cli` (before any argument that is not a Python option), and later `mcp` | Replace the whole entry; of its subtables only the present `tools.<t>` ones are kept, as *Reinstall* says (D136). A legacy entry with approval policy that cannot be kept is refused instead, as *Reinstall* says | `replaced_legacy` |
| 4 | Anything else, including another program with the same arguments, and an inline-table or dotted-key definition of the entry | Refuse; nothing changes | none |

*The entry.*

| Key | Value |
|---|---|
| `command` | The executable, as `data.executable` |
| `args` | `["attach", "--provider", "codex"]` |
| `env` | Only the variables the install itself resolved its profile through: `AGENT_BUS_CLIENT_DIR` when it resolved through that; otherwise `XDG_CONFIG_HOME` and `XDG_STATE_HOME` as resolved, and only those that are set; otherwise none, since `HOME` passes through. So the server opens the config and state directories the install used. These are directories, never a token path. |
| `tool_timeout_sec` | `900` |
| `approval_mode` in `[mcp_servers.agent-bus.tools.<t>]`, for each of the 23 listed tools whose subtable is absent | `"approve"`. The 23 are the two join tools, `join_form` and `join_acknowledge`, and the 21 everyday tools that D136 lists. Nothing is written for `wake_configure`, which keeps Codex's normal approval. The list is in [freeze row D136](freeze.md). |

*Reinstall.* When the installer rewrites its own entry, it rewrites only
`command`, `args`, `env` and `tool_timeout_sec`. An `approval_mode` already in
one of the entry's `tools.*` subtables stays as the operator left it. An entry
that is otherwise the installer's but has a key the installer does not write is
refused as `unsupported_form`. A `tools.<t>` subtable that is present keeps its
value, for any tool name and any value; one with no `approval_mode` stays
bare, so that tool still prompts. A listed tool whose subtable is absent is
appended with `"approve"`, in list order, after the ones present. The legacy
entry (case 3) is replaced whole, but its present `tools.<t>` subtables are
kept in the same way. A legacy entry is refused as `unsupported_form`, before
any write, when it has a `default_tools_approval_mode`, a tool value written
as a dotted key or an inline table, a key other than `approval_mode` in a
`tools.<t>` subtable, a table below one, or an `enabled`, `enabled_tools` or
`disabled_tools` key: the rewrite would drop that setting and write
`"approve"`. Comments and blank lines inside a rewritten entry are
dropped and its spacing is normalised; the backup keeps the old text (D136).

*Backup.* Before any write that changes an existing `config.toml`, the
installer copies the whole file to `<client state dir>/codex-config-backups/config.toml.<UTC stamp>`,
mode 0600. The directory is owner-only and is never a link. A backup is never
replaced: when the name is taken, `-<n>` is added to it. That is the cases `replaced` and `replaced_legacy`. `created` and
`unchanged` make no backup. `backup` is present in the result, and in a
refusal after the write, whenever a backup was made.

*Write.* Atomic: a temporary file, then a rename. The file keeps its mode. Every
byte outside the entry is preserved.

*Readback.* With `codex` on `PATH`, `codex mcp get agent-bus --json` must show
the command and args: `readback` is `verified`. `readback` is `could_not_check`
when the readback shows nothing to compare: there is no `codex` on `PATH`, the
`codex` run fails, or its reply shows no command. The install stands, and
`could_not_check` is never reported as `verified`. A readback that shows
another command or args is refused, below.

*Result.* `data.codex_config` is `{file, case, backup?, readback}`, with no
other member: `file` is the `config.toml`, `case` is one closed value from the
table, `backup` is present with `replaced` and `replaced_legacy`, and `readback` is
`verified` or `could_not_check` (`mismatch` is the refusal). There is no
separate `replaced_legacy` boolean: the value of `case` says it. Text output
adds one line that names the case, the file, the backup when there is one, and
the readback. No output, in text or JSON, on success or refusal, shows a value
of the entry that was there before: no env value, path or token path.

*Refusals.* In this command's own schema, like the roles above.

| Condition | Code | `data` | State |
|---|---|---|---|
| The entry is neither the installer's nor the legacy one | `unsafe_location` | `{"role": "codex_config", "reason": "foreign_entry"}` | Nothing changed |
| The entry is an inline-table or dotted-key definition, or the installer's own with a key the installer does not write | `unsafe_location` | `{"role": "codex_config", "reason": "unsupported_form"}` | Nothing changed |
| `config.toml` is a link (for example one managed by dotfiles) or cannot be read; a table or key of the entry is given twice; a name in the entry is written with an escape or as a quoted string that is not a bare key (another server's quoted names are left alone); a line has four or more quotes in a row; the backup cannot be made; the file or its mode changed during the install; or the write failed | `unsafe_location` | `{"role": "codex_config", "reason": "unsupported_form"}` | `config.toml` may or may not have changed: a failed write can have reached the rename (below). The text output names these causes, says to check the file, and names the backup when the refusal has one. A re-run is safe. |
| The readback shows another command or args | `unsafe_location` | `{"role": "codex_config", "reason": "readback_mismatch"}`, and `backup` when this run made one | Found after the write, so the file holds the new entry. When the run changed an existing file, `backup` always names the copy from before the write, so the operator can restore it. After `created` there was no file before and there is no backup. |

*Known limits (D134).*

- A credential input (`--operator-bearer-file`, `--registration-secret-file`, `--trust-root-file`) that names the Codex `config.toml` itself is not refused as an overlap.
- A refusal can follow a committed write: a readback mismatch, or an error syncing the directory after the rename. The file then holds the new entry. Recovery is the named backup; after `created` on a file that existed, it is removing the appended entry.
- An editor that saves `config.toml` between the installer's last compare and its rename loses that save.

## Stored records

D84 and D85 widen format 3 in place. `messaging/messages` accepts
`program:<id>` conversations and program-mode addresses, and
`governance/programs` accepts an optional `role_filter`. Existing
unfiltered programs retain their digests. An older binary refuses the
store with `record_corrupt` once widened records are written. For recovery,
take a `controller snapshot` with the older binary before the first
candidate write. Its database and manifest are the input to
`controller restore`.

**File.** `<root>/store.db` is a bbolt database. Controller and offline store
openers coordinate through the stable owner-only `<root>/store.lock` file.

**Buckets.** One top-level bucket per owner (`storage`, `identity`,
`governance`, `membership`, `messaging`, `manager`, `status`), and inside it
one nested bucket per family, named as in the schema file
`schemas/store/<bucket>-<family>.schema.json`.
Only explicitly additive families outside the frozen format-3 list (currently
`messaging/capacity`, `manager/commitments`, `manager/operator_steps`,
`manager/lead_absence`, `manager/signals` and `manager/waits`) may be absent and read as empty until their first write.
A missing non-additive family bucket is `record_corrupt` with its owner and family.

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
8-byte big-endian unsigned. The first part of a `membership/deadlines` or
`messaging/deadlines` key is the subject record's deadline at capture, as
integer Unix milliseconds. For `session_lease` this is the session's
`lease_deadline`. For `away_hold` this is its `held_until`, written at the
lapse and removed on any exit from `away`. For `retirement` this is its
`retire_deadline`. Vectors
assert the exact key part with `unix_ms:` (OI-5).

| Family | Key parts | Record `id` |
|---|---|---|
| `storage/meta` | `meta` | `meta` |
| `storage/migrations` | sequence | sequence as text |
| `storage/retry_keys` | hex SHA-256 of the RFC 8785 form of `[<scope array>, <key>]` | the same hex |
| `identity/credentials` | credential id | credential id |
| `identity/credential_by_hash` | hash | index with a `target` credential id. Renewal keeps the previous hash under the reserved retired marker `c-retiredcredentialmarker000`, which resolves to no credential |
| `identity/registration_keys` | registration key id | same |
| `identity/lockouts` | server-observed peer and route-class subject hash | counter with `failures`, `window_start` and `until` |
| `governance/projects` | project | project |
| `governance/roles` | project, role | `<project>/<role>` |
| `governance/policies` | project, revision | `<project>/<revision>` |
| `governance/policy_current` | project | (index: `target` revision) |
| `governance/approvals` | approval id | same |
| `governance/programs` | program id | same |
| `membership/agents` | agent id | same |
| `membership/join_intents` | intent id | same |
| `membership/sessions` | session id | same |
| `membership/session_by_conversation` | agent id, conversation ref, project, role | (index: `target` session id) |
| `membership/acknowledgements` | session id, scope (`project` or `program:<id>`) | `<session id>/<scope>` |
| `membership/seats` | seat id | same |
| `membership/deadlines` | deadline, rule name, subject id | (index) |
| `messaging/messages` | sequence | message id |
| `messaging/message_ids` | message id | (index: `target` sequence) |
| `messaging/deliveries` | delivery id | same |
| `messaging/inbox` | recipient session id, sequence, delivery id | (index; present while consumption is not terminal) |
| `messaging/cursors` | session id | same |
| `messaging/obligations` | request id, assignee session id | `<request>/<assignee>` |
| `messaging/deadlines` | deadline, rule name, subject id | (index) |
| `manager/alerts` | rule, delivery id, episode; for `session_away`: rule, session id, `away_episode` | `<rule>/<delivery>/<episode>`; `session_away/<session>/<away_episode>` |
| `manager/alerts` (seat) | rule, seat, launch id, cause | `seat_unready/<seat>/<launch_id>/<cause>` |
| `manager/commitments` | project, commitment id | commitment id (`cm-`) |
| `manager/operator_steps` | project, step id | step id (`os-`) |
| `manager/lead_absence` | project | project |
| `manager/signals` | signal type | signal type |
| `manager/waits` | project, wait id | wait id (`wt-`) |
| `status/observations` | source, subject | `<source>/<subject>`; source is a session id (`wake_readiness`, `wake_notification`) or `seat:<seat id>` (`seat_report`) |
| `status/counters` | name | same; reserved for slice 5, slice 1 writes none |

**Retry-key reservation records** keep `operation`, `intent_sha256`, `owner`,
`state` (`committed` or `in_progress`), `result` (`status`, `code`,
`http_status` and the original `data`), `committed_at` (the time the
reservation was first written, also for an in-progress one) and `replays`. The
raw key is never stored.

**Content hashes.** An observation's `content_sha256` is the SHA-256 of the
RFC 8785 form of the request body that produced it (for a seat-report observation,
the report body).

**Field rules.** A delivery's `claim` is set by `work begin` and kept while
it is `stalled`. The `handover`, `handover_lease` and `handover_epoch`
members remain `not_handed`, null and 0 in slice 1. They reserve the seam
for the deferred handover facet. `external_effect` is set only by a forced
cancel. The `membership/seats` family, `seat_report` observations and
the sessions' `seat` member are the named seam for slice 4. Slice 1 writes
no seat record and `seat` stays null. Every lease renewal and restart floor
replaces the session's `membership/deadlines` entry in the same transaction,
so exactly one `session_lease` entry exists per live session, and exactly
one `away_hold` entry per `away` session.

**Message intent.** A message's `intent_sha256` is the digest of the keyed
write that created it, equal to the digest in its retry-key reservation. A
message created by a rule, such as a stall alert with `last_change.by`
equal to `rule`, carries null (OI-51).

## Not in slice 1

The original Slice 1 baseline deferred programs and program
acknowledgements. This package includes their contracts and the D84–D85
program messaging amendments.

Other behavior built in later slices includes policy republication and
stale acknowledgements (`acknowledgement_required`); workspace mapping in the join flow (a seat's
workspace is its only approved workspace in slice 1); `session offer` and
`session cancel`;
authentication lockouts; the
hosted-seat backend and the Codex adapter (`unsupported`); MCP tools on the
wake channel; streaming reads; store migrations, snapshots and restore.

Headless launch (seats, the external handover facet, the launching command and the terminal backend) is specified in the deferred slice-4 package, [`../slice-4-contracts/`](../slice-4-contracts/README.md).

## Seat entry contract (D110)

The format-5 to format-6 migration takes a format-5 snapshot. Each old seat gets
`autostart: false`, `role_approval: null` and `operator_profile: null`.
The stored conversation survives. Format 6 requires all three fields on strict
reopen. The `format6` definition in the seat record schema pins this requirement.
The shared root still accepts the current store. Restore the snapshot before a
format-6 write. After the first write, fix forward.

A version-2 governance export may include `repos`. A hand-written file can use
its own source name and revision. Each repo occurs once. Publish and inspect
order entries by repo. Each entry has a repo-relative instructions path and
may have a charter path. A parent path segment is invalid. Repos enter the
project approval digest. A repo-only change preserves the role and effective
acknowledgement digests and emits zero instruction-change notices. Expiry
stays in the approval digest.

Only an operator records role approval. Governance rechecks the seat, current
project and role, reserved conversation and launch before issuing a normal
intent-bound grant. Its top-level `approved_by` equals `role_approval.by`.
Its `basis` records the seat, launch id and approval time. Acknowledgement
consumes the ordinary grant. A fresh conversation after retirement needs its
own grant. The old identity cannot resume past the window.

The seat alert has five fields: rule, seat, launch_id, cause and since. Deliver
one alert to the project lead per seat, launch and cause. A late launch has
cause `join_deadline`. A bound session leaving the away hold for gone or rule
retirement has cause `absence_exhausted`. Requested, away and paused controls
produce zero alerts. Delivery, commitment and project alerts keep their own
subjects and clocks.

## Admin settings (D112)

Timers, commitment thresholds, program floors, role limits and role capacities
are set in one file, `<bus root>/admin-settings.json`
(`schemas/local/admin-settings.schema.json`). The bus administrator edits it.
The controller validates it once at start and serves every reader from that
value, so a change takes effect at the next start. Presented timers, limits
and capacities keep their shapes: a join view still shows the effective
`limit` and `capacity`, and `governance.acknowledge`, `session.refresh` and
`session.join` do not change shape. The away hold (72 hours) and the resume
window (7 days) are constants, not settings.

The optional group `signal_delivery` turns signal types on and sets who hears
each level ([External signals](#external-signals-d128)). It is keyed by type,
and `power` is the only type: `"power": {}` turns it on with the built-in
policy. A level entry, `notice` or `urgent`, requires `deliver`: `leads` or
`all`, and for `urgent` also `leads_then_seats`, which `notice` cannot use
because it has no deadline to work back from. `lead_step_seconds` (30 to
300) is allowed only in `urgent` beside `deliver` `leads_then_seats`. The
file stays at version 1.

### Surface classes and help

Every command is in one of three classes.

| Class | Who runs it | Examples |
|---|---|---|
| everyday | An agent session, with its own bearer | `session join`, `message send`, `work begin` |
| operator | The operator, with the operator bearer or locally | `governance plan`, `governance publish`, `governance convert`, `program configure`, `controller status` |
| admin | The bus administrator, locally on the controller's machine | `controller settings check`, `controller settings init` |

There are two help lists. `agent-bus --help` lists the everyday and operator
commands. `agent-bus --help admin` lists the admin commands, which
`agent-bus --help` no longer shows, and also `controller status`: it is an
operator command and is on both lists. Catalogue text for the codes below names
no admin command and no setting, because every caller reads it; the exact
command is in `next_step.command`.

### New commands

All three run on the controller's machine and take no bearer from the
caller. `controller settings check` and `governance convert` make no HTTP
call. `controller settings init` makes one only when the file is absent and a
running controller holds the store. It then asks that controller for its
store format with `controller.status`, using the caller's client profile when
that is this bus's operator, or else the root's own credential. If it gets no
answer it refuses `busy` and names the command that stops the controller and
runs `settings init` again.

| Command | Class | Result `data` |
|---|---|---|
| `agent-bus controller settings check --root <R>` | admin | `valid`, `failures[]`, `projects[]` with each value and its `source` (`built_in`, `defaults`, `projects` or `program_floors`), `warnings[]`, `store_checks`: `checked`, or `unchecked` while the controller holds the store, and `signal_delivery[]`, absent when no signal type is on: for each level of each type that is on, `deliver` and, under `leads_then_seats`, `lead_step_seconds`, each with its `value`, its `source` (`built_in` or `signal_delivery`) and the `pointer` of the member that set it |
| `agent-bus controller settings init --root <R>` | admin | `path`, `sha256`. Creates the complete defaults only when the file is absent |
| `agent-bus governance convert --export-file <F> --out <G> [--root <R>]` | operator | `dropped[]` pointers, `out`, `comparison`: `checked` or `unchecked`, `differs[]` |

The first two are in the slice-5 package; `governance convert` is here
(`schemas/cli/governance.convert.response.schema.json`).

### Changed results

| Surface | Change |
|---|---|
| `controller.status` | Gains `admin_settings {path, sha256, schema_version}`, `admin_settings_unmatched[]`, `admin_settings_constrained[]`, `combination_warnings[]`, `short_lease[] {project, seconds, reason}` and `default_limit_roles[]` |
| `controller migrate` | Gains `admin_settings {path, sha256, superseded[]}`. A rerun on a cut-over store refuses `admin_settings_missing` or `admin_settings_invalid` with the start's repair command |
| `controller snapshot` and the manifest | Gain `admin_settings {sha256, size}` |
| `controller start` | Refuses `migration_required`, with the migrate command, for a store below format 7. Validates the file before any path that stops a running controller |
| `controller restore` | Resumes a pending restore without a new confirmation, and refuses another snapshot while one is pending (`state_conflict` with `pending: "restore"`). The confirmation digest binds the source snapshot, its settings digest if any, and the live store and settings, with absence stated. `backup` is absent when there was no live store |
| A refusal because a role is full | Gains `limit`, `occupancy` and `source: "admin_settings"`, always the three together. They are required where the outcome shows a full role: a `governance.acknowledge` that returns its intent to the `available` menu, and a seat `choice_required` whose only choice is to wait. A `session.offer` for a full role is a `state_conflict` with the three; an offer of an intent that is no longer available keeps null data. A `governance.acknowledge` for a seat launch that finds no room is a `state_conflict` with the three, and the seat keeps the launch. A repository choice and a stale restart pin carry none. Exception: the resume of a rule-retired session keeps `not_member` with reason `session_retired` and no comparison, on `session.join` and on the slice-4 seat start |
| A seat launch redeemed when the role is full, normally after its deadline (`session.join`) | `state_conflict` with `reason: "role_full"`, `seat`, the three members above and the command `agent-bus seat status --seat <S>`, where `<S>` is `data.seat`. A role that has left the policy counts as full, so `occupancy` can be 0. Nothing changes, so the same launch can be redeemed once a slot is free. No other operation sends this reason |
| A redeemed hosted launch that reads its join again (`session.join`) | The launch may join again with the proof its redemption returned and `from_intent`, without an attach handle. The reply is the same pending intent as it is now and no proof. It carries the current policy while the intent awaits acknowledgement; while it awaits approval, `policy` is null. It is a read: it can't create an intent or widen one, binds no seat, replaces no credential and is not compared with the role limit. The acknowledgement of what it shows is compared when it mints a new session. `from_intent` must name the conversation's pending intent of this launch, with the same bearer hash and, for a new conversation, the same base; a resume is read by the session being resumed. A proof alone is still refused `state_conflict`: with pointer `/attach_handle` and reason `missing`, or as `role_full` when a new conversation finds no room |

A session that already holds a role keeps it when the limit is lowered; only
an admission that adds a holder is compared with the limit. While a role owns
active or paused commitments, new admissions to it are held at 1 whatever the
file states. Raising the limit does not invalidate those commitments:
`commitment.create` tests the limit only when a commitment is created.

`controller.status` carries the six new members whenever the store is at
format 7 or later, and `admin_settings.schema_version` is 1. `controller
migrate` carries `admin_settings` on every run or rerun to format 7, and the
snapshot manifest carries it from format 7 and never before.

### The migration to format 7

The 6 to 7 step changes no value in force. Before it, in the same run and
under the same root lock, the migration writes every value the store holds
into the settings file, complete, with the hat of the store.

- Nothing read the file before the cutover, so the migration's file wins. An
  identical owner-only file is adopted. Any other file is moved to
  `admin-settings.superseded-<sha12>.json`, or to the next free `-<n>` name.
  No copy is ever replaced or deleted, not even one equal to an earlier copy.
  A run that was interrupted can be repeated.
- Just before the store commits format 7, the migration checks that the file is
  still owner-only and still holds what it published. If not, it refuses
  `state_conflict` with the step and the `path` of the file, and the store stays
  at format 6. The refusal carries the command to run again,
  `agent-bus controller migrate --root <R>`, which moves the changed file aside
  and publishes the derived one. Anything at `path` that is not a regular file,
  such as a directory or a link, must be moved aside first: until then the
  command refuses `admin_settings_invalid`. An editor takes no lock: an edit in
  the instant between that check and the commit is not detected.
- The step then removes the moved members from the stored roles, policies and
  programs. An acknowledgement that was current moves to the new digest of the
  same rules. One that was not current keeps its digest and stays stale. No
  acknowledgement is asked for again because of the cutover.
- A session reply that carries `expiry` can now show an optional timer it left
  out before, because the file states every timer. It shows the value that was
  already in force.
- Its row in `storage/migrations` records the digest of the published file in
  `admin_settings_sha256`. No other row has the member.
- Every row of the format-6 store is checked first, and so is every date the
  step reads. A row that does not decode, or that holds an impossible date the
  step would read, is refused `record_corrupt` before the file is written or
  moved. Each refusal the catalogue describes keeps its own code.

### Refusals

A returned `controller settings init`, `controller settings check`,
`controller migrate` or `controller restore` command names the bus root by its
absolute path, so it runs from any folder. No symlink is resolved for that.

| Code | Sent by | `data` | `next_step.command` |
|---|---|---|---|
| `admin_settings_invalid` | `controller run`, `controller start`, a restart, `controller settings check`, `controller migrate` on a cut-over store, `install apply` before it stops a controller | `failures[]`, each `{pointer, reason, data?}`, every failure in one answer, never an empty list | `agent-bus controller settings check --root <R>`, to run after editing the listed members. For `unsafe_mode`, the exact command for the OS that narrows the file's mode; on Linux and macOS, when another account owns the file, that command first gives the file to the account that runs it (`sudo chown <uid> <file> && chmod 600 <file>`). The command names the file by its absolute path, so it works from any folder. When `controller settings check` finds no file (`unreadable`), `agent-bus controller settings init --root <R>` |
| `admin_settings_missing` | `controller run`, `controller start`, `controller migrate`, `install apply` before it stops a controller, on a cut-over root | `path` | `agent-bus controller settings init --root <R>` |
| `admin_setting_in_export` | `governance.plan`, `governance.publish`, `program.configure` | `members[]`; `required_version: 3` for an export and never for `program.configure` | For an export the CLI adds the convert command from `--export-file`. An `--attempt` retry has no file name and gets the command without a path |
| `role_owner_ambiguous` | `commitment.create` | `limit_not_one {limit}` and `occupancy_above_one {holders[]}`: at least one, each present when that condition fails | When a holder has a known seat: `agent-bus commitment create --project <P> --owner-seat <seat> --statement '<statement>'` for an operator, and `agent-bus commitment create --conversation <C> --owner-seat <seat> --statement '<statement>'` for a session, where `<C>` is the caller's own conversation, also when the caller holds another role. The seat is the caller's own when it holds the role on a seat, else that of the first holder with a seat. The command runs once `<statement>` is replaced with the caller's text; the placeholder is in single quotes, as in D111. Null when no holder has a known seat, or when a session's conversation is not known |
| `state_conflict` | `controller run`, `controller start`, `controller settings init`, `controller migrate` and `controller compact` while a restore is unfinished; `controller restore` when it names another snapshot | `pending: "restore"`, on these operations and this code only | The restore command, snapshot name included |

- `controller migrate` also refuses `state_conflict` when the settings file
  changed while it ran, with `from_version`, `to_version`, `step` and `path`
  instead of `pending`; see the migration above. A command longer than 300
  characters is whole in `data.command`.
- Start refusals exit 2. The first two codes are local. Only
  `admin_setting_in_export` and `role_owner_ambiguous` are sent by the server.
- A start checks in this order: an unfinished restore, then a store below
  format 7 (`migration_required`), then the file. A missing file is therefore
  reported only for a cut-over root with no restore pending.
- `role_owner_ambiguous` goes to an everyday caller, so it never says where a
  limit is set. Its next step says in words what clears each condition: the
  bus administrator allows one holder for the role, or the role drops to one
  holder.
- `data.command`, the whole command when `next_step.command` cannot hold it
  (more than 300 characters, as with a long root), exists only on the local
  controller commands and on the CLI's own answer for a refused export or,
  on `governance publish`, for a stale approval (the plan command). No
  HTTP refusal carries it. The CLI quotes each path in these commands for the
  shell of the operating system it runs on: PowerShell on Windows, a POSIX
  shell elsewhere. A pending restore always names its restore command
  in one of the two places.
- `controller settings init` on a root that already has the file is a
  `state_conflict` of its own: no `pending`, and `data` is null or the file's
  `path`.
- A `combination_warning` from `controller settings check` always lists the
  `pointers` of the settings that caused it; `project` is absent for the
  bus-wide defaults.
- `admin_setting_in_export` is decided before the shape check. For an export,
  `members` lists `/export/expiry` first, then each role's `limit` and
  `capacity` in role order; it is empty when only the export version is old.
  For `program.configure` it is `["/floors"]`.
- A failure `reason` is one of `unreadable`, `unsafe_mode`, `syntax`,
  `duplicate_member`, `case_folded_member`, `unknown_member`,
  `missing_member`, `wrong_type`, `out_of_bounds`, `version_unsupported`,
  `hat_mismatch` and `invalid_id`.

### Fixture value

A fixture or a vector may carry `admin_settings`: the `defaults`, `projects`
and `program_floors` members of the file. The runner starts from the base
value below, lays each value over it member by member from the root fixture to
the vector, adds `schema_version` and the root's `hat`, and writes the file
once for each bus root, before the candidate's first start of that root. The
vector's own value is therefore in force from the first start. The runner
never restarts a controller to apply a value: a restart gives every live
session the restart floor of its lease, which would hide the lapse that a
vector such as `lead-absent` waits for. Where a vector's value changes what
the shared setup presents, setup expects the value in force: the runner
replaces the limit, capacity and timers in each presented policy of setup
with the effective ones, and nothing else. That replacement is switched on by
the package that makes the controller serve the file; until then the
candidate presents what the fixture exports state, and setup holds as
written. A restart never rewrites the file, so a vector changes a setting
midway by writing the file and restarting. The `write_file` action with `absent: true` and no content
removes a file, which is how a vector shows a root without one. A root handed to an older store format or binary gets no
file, and one the runner wrote there is removed. The hosted reopen vectors
start a genuine older binary first, so their root has no runner-written file
from its first start and through the migration, which derives it.

The base value is the base timer set (`session_lease_seconds` 6,
`heartbeat_seconds` 2, `observation_interval_seconds` 2,
`handover_lease_seconds` 4, `join_intent_seconds` 120, `launch_join_seconds`
4, `retirement_seconds` 12, `stall_not_begun_seconds` 8) as `defaults`, and
for `example-project` the worker limit 3 and capacity 2. Every other role has
limit 1 and capacity 0.

Fixture exports are version 3 and state none of these values. The one
exception is the `format4-project` fixture, whose export is sent to the
format-4 binary and is as that binary reads it.
