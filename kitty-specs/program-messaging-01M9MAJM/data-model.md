# Data model: Program messaging parity

No new store family and no format step. Existing format-3 records are widened in place, as D51, D66 and D77 did (research R-j). Owners follow P3: governance owns programs, membership owns sessions and acknowledgements, messaging owns messages, deliveries, inbox and release decisions, and storage owns retry reservations.

## Entities

### Program (`governance/programs`, owner governance)
| Field | Type | Change |
|---|---|---|
| `id` | program id `^[a-z0-9][a-z0-9-]{0,63}$` | — |
| `projects` | sorted unique slugs, ≥1 | — |
| `directives` | text[] | — |
| `role_filter` | optional `[{project: slug, roles: [slug,…] (≥1, unique)}]`, sorted by project, roles sorted | **new, optional** |
| `digest` | sha256 of canonical `{program, projects, directives[, role_filter]}` | the input gains `role_filter` only when it is present |
| `revision` | integer | — |

Invariants:
- Each `role_filter[].project` is in `projects`, and each project appears at most once.
- A project with no entry admits all roles.
- A filter change changes the digest, so the revision increments and acknowledgements go stale.
- No filter means the same digest as before this mission (NFR-005).

### Program access (derived, not stored; decided by messaging)
`access(session, P)` holds only if all of these do:
- the program exists;
- the session is live;
- its project is in `P.projects`;
- its role passes the filter;
- its project acknowledgement is current (the existing `Standing.Current`);
- its `program:P` acknowledgement digest equals `P.digest`;
- for send and reply, the effective grant is `send` or `respond`.

Refusals are checked in that order:
- unknown program: `not_found`;
- outside the program or filtered out: `not_member`;
- project acknowledgement stale: `acknowledgement_required`;
- program acknowledgement stale or none: `acknowledgement_required` with `data.scope = "program:P"` and the command `agent-bus governance inspect --scope program:P`;
- missing grant: `forbidden` (existing `checkGrant`).

*Eligible member* means access holds for read, without the grant check.

### Program message (`messaging/messages`, owner messaging)
| Field | Program value |
|---|---|
| `conversation` | `program:<P>` (pattern widened; research R-a) |
| `kind` | `question`, `blocker`, `note`, `proposal`, `decision` (send); `reply` (via `message reply`). `blocked`→`blocker` and `progress`→`note` with `kind_synonym` |
| `sender` | session sender (agent, session, role), as today |
| `to` | original entries: `s-…` or `<project>:<role>`; `[]` for program-wide. Items pattern widened |
| `recipients` | resolved unique eligible sessions, fixed at send |
| `reply_to` | parent id for `reply`; the parent must be in the same program |
| `intent_sha256` | `IntentSHA256(operation, body)`; the body includes `program` |
| `subject`, `outcome`, `work_ref`, `alert` | `subject` optional; others always null |

Invariants:
- Never `request` or `alert`, so no obligation is created or discharged.
- `program:` conversations never match any project check.
- The history order is the store-wide `sequence`.

### Program delivery (`messaging/deliveries` and `messaging/inbox`, owner messaging)
These are unchanged records, one per recipient. Consumption runs `pending → acknowledged` through `message ack`. The handover facet stays `not_handed` unless hosted dispatch claims it. A wake notification changes no delivery state (slice-1 surfaces, wake step 5).

**Release rule:** `message.read` returns a program delivery only while `access(recipient, P)` holds. `message.delivery` shows a program message to its sender (all recipients), each recipient (own row) and the operator. There is no roster branch, because `caller.Project == "program:P"` is never true.

### Retry reservation (`storage/retry_keys`, owner storage)
- **Scope:** program send uses `["session", sid, "program", P]`. Project send and every reply keep `["session", sid]`.
- **Key:** client-supplied, or the deterministic `reply_to_bus` key (research R-i).
- **Commit:** the reservation commits in the send transaction, as today.

### Program acknowledgement (`membership/acknowledgements`, scope `program:P`, owner membership)
The record is unchanged. `governance acknowledge --scope program:P` refuses a role-filtered session with `forbidden`, as for a project outside the program today (`standing.go:168-173`). `program.status` lists only sessions that pass the filter.

### Wake event (attach process memory, not stored)
`{decision_id: "program:P:m-…", delivery: "d-…"}`, plus a content string with the data framing and the message view. The channel keeps a map from emitted `decision_id` to message id for the life of the process, for `reply_to_bus`.

## State transitions

```
send (program)  : [access(sender,P) ∧ addresses resolve] → message + N deliveries(pending) + inbox + reservation   (one tx)
                : [any entry refused] → refusal, nothing written
read  (program) : [access] → page;  [¬access at any snapshot, incl. held] → refusal, no content
inbox (session) : program item visible ⇔ access(recipient,P) now
ack             : delivery pending → acknowledged (unchanged rule, no access check: reveals nothing)
reply (program) : [access(caller,P) ∧ parent in P ∧ author ≠ caller ∧ author eligible] → reply to author (one tx)
replay          : [saved receipt ∧ project standing ∧ access(caller,P)] → saved result;  else live refusal
reconfigure P   : digest changes ⇒ program acks stale ⇒ access false until re-ack; pending deliveries stay pending
```

## Atomicity boundary

One write transaction covers `program send` and `message reply` on a program parent. It holds the access check, address resolution, sequence, message, id index, every delivery and inbox entry, and the retry reservation. This is the existing Send transaction (`data-model.md` "Transactions"), with no new step. A forced failure leaves nothing behind (NFR-003, already proven for project sends by the transaction wrapper). The plan adds no test of its own for it and cites the existing storage transaction tests.

## Migration (P15, NFR-005)

The change is an in-place format-3 widening with no step:
- `messaging/messages.conversation` admits `program:<id>`;
- `messaging/messages.to[]` admits `<project>:<role>`;
- `governance/programs` gains the optional `role_filter`.

Live shapes (`messages.go:26,31,50`, `governance/shapes.go:88-90,168-170`), `internal/storage/migrate/frozen.go` (format-3 definitions) and the slice-1 store schemas change together.

**Upgrade:** a `98388b5` store reopens with all records valid. **Downgrade:** after the first program message or filter is written, a `98388b5` binary refuses the store when it opens it, as the D51 note says. Recovery is a restore from snapshot, as the D51 note says.
