# Contract delta: `message.activity` and the observer binding (FR-005, tranche 2)

Status: planned for **tranche 2**, which must land before 2027-01-05. It is not on the 2026-12-17
path. It lands contracts first, red on the binary. Its freeze row is numbered after `main`'s last
row when the tranche-2 PR merges. Paths under `docs/design/` are abbreviated `s1/`
(slice-1-contracts) and `s5/` (slice-5-contracts).

Revised 2026-12-12 for the lead's rulings and the Codex post-plan findings 1 to 3. The rulings:
- Q1: a server rule keeps observers out of programs;
- Q3: activity counts all of the owner's project sends;
- the observer is bound to an identity, a project and named owners;
- an operation allowlist applies;
- nudges are limited to approved recipients and one kind.

## Observer binding (governance export, schema version 2 only)

The observer is a project role with the reserved name `observer`. Its role entry carries one new
member:

```json
{
  "role": "observer", "limit": 1, "capacity": 1, "needs_approval": true,
  "instructions": "…", "grants": ["observe-activity", "send"],
  "observer": {"agent": "<agent_id>", "owners": ["<session_id>", "…"]}
}
```

`governance.plan` and `governance.publish` refuse a violation with `request_invalid` and the
pointer:
- the grant `observe-activity` and the member `observer` appear only on the role named `observer`;
- the role `observer` has exactly the grants `observe-activity` and `send`, `limit: 1`,
  `needs_approval: true` and the `observer` member;
- `observer.agent` is an `agent_id`, and `observer.owners` holds 0 to 16 unique `session_id` values;
- a schema-version-1 export may not define a role named `observer`;
- no exception may name `observe-activity` in its rule or have scope `role:observer`. Exceptions
  can neither grant nor revoke observation.

The binding has three parts.
- **Identity:** observation and nudges need the caller's `Principal.AgentID` to equal
  `observer.agent`. Another agent holding the role gets only the allowlist below, and `forbidden`
  from both operations.
- **Project:** the binding lives in that project's policy, and the caller's session fixes the
  project.
- **Owners:** only the named session ids. There is no role-wide approval.

**Rebind and revocation are replacement.**
- A new export replaces `owners` as a whole. A removed owner is refused from the next call on.
- `owners: []` revokes every owner. Removing the role revokes the observer.
- The publish changes only the observer role's digest (`internal/governance/digest.go:10-26`), so
  only the observer re-acknowledges.

**Legacy digests:** exports without an `observer` role keep byte-identical digests. A digest test
pins this.

**Store:** `governance/roles` and `governance/policies` are widened in place at format 3 by the
optional member. The frozen format-3 overrides go in `internal/storage/migrate/frozen.go`. An
older binary refuses a written widened record. Recovery is a snapshot taken before the first write
(D85 wording). The store is fresh at cutover, so no existing role is named `observer`.

## Program exclusion (lead ruling Q1, in the single predicate)

`admission.Admits` returns false for the role `observer`, whatever the program's projects and role
filter are. Every program path therefore excludes observers with no configuration: inspect,
acknowledge, status, send, read, recipient expansion, the program-wide snapshot and inbox release.
The runbook still adds a `role_filter` that excludes `observer` on any program listing a watched
project, as defence in depth.

## Observer operation allowlist (server-side)

The allowlist runs in the API pipeline after authentication and request decoding, before the grant
check. A session principal whose grants include `observe-activity` may call only these
operations:

| Operation | Limit |
|---|---|
| `message.activity` | as below |
| `message.send` | the nudge rule below |
| `governance.inspect`, `governance.acknowledge` | project scope only |
| `session.refresh`, `session.leave`, `session.join` (rejoin), `identity.renew` | its own session |

Every other operation is refused with `forbidden` and `data` null, before its handler runs. This
covers:
- `governance.status` and `session.status`, which list project session ids (verified:
  `internal/governance/inspect.go:103-113`, `internal/membership/sessions.go:310-331`);
- `project.roster`, `message.read`, `work.*`, `program.*` and `wake.*`;
- `governance.inspect` or `governance.acknowledge` with any `program:` scope, whether the program
  exists or not. So known and unknown programs get the same envelope.

**Nudge rule.** The `message.send` handler checks the observer principal:
- `kind` must be `question`;
- `to` must be exactly one session id listed in `observer.owners`;
- no `program`.

Any other send gets `forbidden` with `data` null. Subject and body are free text.

## Operation

| Item | Value |
|---|---|
| Name | `message.activity` |
| Owner | messaging |
| HTTP | `GET`, route from the existing operation-name rule; query parameters only |
| Bearer | session only |
| Grant | `observe-activity` (a new grant enum value, also added to the refusal-data `capability` enum) |
| Policy | `readPolicy`: no retry key, no lease renewal; `PureRead` |
| CLI | `agent-bus message activity --conversation <C> --owner <S-ID> [--since <T> --subject-prefix <X>] --json` |
| CLI grammar | `define("message.activity", get, sessionBearer, 200, false, "conversation:C owner:S [since:T] [subject-prefix:X]", "")` |

## Request (query)

| Member | Shape | Required |
|---|---|---|
| `owner` | `session_id` | yes |
| `since` | `time` | together with `subject_prefix` |
| `subject_prefix` | `subject_text` | together with `since` |

There is no `project` member; the session fixes the project. The pairing rule is a shape check, so
a broken pair is `request_invalid` at decode.

## Response `data` (closed objects)

```json
{
  "owner": "<session_id>",
  "latest": {"at": "<time>", "kind": "<kind>"},
  "match": {"since": "<time>", "matched": true, "at": "<time>"}
}
```

- The envelope `scope` is the caller's `{project, session}`.
- `latest` is `null` when the owner has sent nothing in the project.
- `match` is present only when `since` and `subject_prefix` were given. Its `at` is null when
  `matched` is false.
- **Never present:** a body or excerpt, a subject, recipients, a message id, a sequence, a delivery
  state or any program activity.

## Semantics (lead ruling Q3)

- **What counts:** every message the owner sent within the project. That includes directed and
  broadcast sends, replies, and the messages that work commands write. All of them are stored with
  `conversation` equal to the project slug (the publish path in `internal/messaging/messages.go`;
  `obligations.go:85` relies on it). Program messages, stored as `conversation = program:<id>`,
  do not count.
- **`latest`:** the newest counted message. Its `at` is the record's `created_at`.
- **`match`:** the earliest counted message with `created_at >= since` whose trimmed subject starts
  with the trimmed prefix, ignoring case. A body containing the prefix never matches.
- **Cost:** one forward scan of `messaging/messages` per call. There is no index.

## Check order (as the pipeline runs: decode at `internal/api/pipeline.go:98-110`, grant at `:364`)

| # | Step | Result on failure |
|---|---|---|
| 1 | Authentication and lockout | the shared refusals |
| 2 | Query decode, including the `since`/`subject_prefix` pairing | `request_invalid` |
| 3 | Observer allowlist (observer principals only) | `forbidden`, `data` null |
| 4 | Grant `observe-activity` (any other session principal) | `forbidden`, `data.capability = "observe-activity"` |
| 5 | Project standing is current | `acknowledgement_required` |
| 6 | `Principal.AgentID == observer.agent`; then `owner` is in `observer.owners` and is a session of the caller's project | `forbidden`, `data` null |
| — | Owner in scope, no project messages | `ok`, `latest: null` |

Step 6 returns a **byte-identical envelope** for an unknown owner, a foreign owner, an unapproved
owner and an agent that is not bound.

Step 2 reveals only request syntax. Step 4 reaches only sessions that are not observers, and it
reveals nothing about owners. No new catalogue codes.

## Other contract edits

- `s1/surfaces.md`: a `message.activity` section; the observer binding, allowlist and nudge rule;
  the program exclusion; the grant table row.
- `s1/schemas/common.schema.json`: the grant enum, the refusal-data `capability` enum and the
  `role_entry` member `observer`.
- The slice-5 operation enums gain `message.activity` (D87 precedent), and the slice-4b pins are
  regenerated.
- `identity-lockout-class-agent` gains a `message.activity` lockout step (a freeze delta).

## Vectors (slice 1) on one fixture

Fixture `s1/vectors/fixtures/observer_team.json`:
- project P with a `lead`, two `worker` sessions (W1 named as an owner, W2 not) and an `observer`
  bound to agent A with owners `[lead, W1]`;
- project Q with a `worker`;
- program R listing P and Q, **with no role filter**.

| Vector | Covers | Positive control on the same fixture |
|---|---|---|
| `msg-activity-observe` | the lead's time and kind, with an exact closed body; W1 is silent, so `latest: null`; a broadcast and a directed send both count; a program send by the lead does not | — (this is the approved half) |
| `msg-activity-match` | the first match time; a body holding the prefix does not match (NFR-003); a match before `since` is ignored | the owner's on-time subject matches |
| `msg-activity-scope-refused` | an unknown session id, the Q worker and W2 (same role as W1, not named) get byte-identical `forbidden` envelopes; a P worker without the grant gets `forbidden` with the capability | `msg-activity-observe` succeeds first |
| `msg-activity-rebind` | a publish replaces owners `[lead, W1]` with `[lead, W2]`: W1 is now refused and W2 allowed; the observer re-acknowledges | the lead stays allowed across the publish |
| `msg-activity-allowlist` | the observer gets the identical `forbidden` null on `governance.status`, `session.status`, `project.roster`, `message.read`, `work.read`, `program.status`, `program.read`, and on `governance.inspect` and `governance.acknowledge` with `program:R` and with an unknown program | the observer's project-scope inspect, acknowledge and `session.refresh` succeed |
| `msg-activity-nudge` | a `note` to the lead, a `question` to W2, a `question` to `role:lead` and a program send each get `forbidden` null | a `question` to the lead succeeds |
| `identity-lockout-class-agent` (amended) | the new route is locked out | the existing steps |

Go unit rows:
- an `admission` table row: role `observer` is never admitted, even with no filter;
- an `activity_test.go` row: another agent holding the observer role is refused;
- a governance validation table for the export rules;
- a digest test that pins legacy v1 and v2 digests.

The NFR-001 secret scan runs over every vector output.
