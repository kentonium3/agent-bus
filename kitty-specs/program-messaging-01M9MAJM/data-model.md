# Data model: Program messaging parity

No new store family and no format step. Existing format-3 records are widened in place, as D51, D66 and D77 did (research R-k). Owners follow P3: governance owns programs, membership owns sessions and acknowledgements, messaging owns messages, deliveries, inbox and release decisions, and storage owns retry reservations.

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

### Eligibility and access (derived, not stored; decided by messaging)
`eligible(session, P, now)` — the one predicate for every recipient path (explicit entry, `<project>:<role>` expansion, program-wide snapshot, reply author) and for read access (research R-e):
- the program exists;
- the session's state is `idle` or `working` and its `lease_deadline` is after `now`;
- its project is in `P.projects` and its role passes `P.role_filter`;
- its project acknowledgement is current (`Standing.Current`);
- its `program:P` acknowledgement digest equals `P.digest`.

`access(caller, P)` is `eligible` for the authorized caller (whose lease `Authorize` already checked) plus, for send and reply, the effective grant `send` or `respond`. Refusals, checked in this order:
- unknown program: `not_found`;
- project outside the program or role filtered: `not_member`;
- project acknowledgement stale: `acknowledgement_required` (unchanged);
- program acknowledgement stale or none: `acknowledgement_required`, data `null`, command `agent-bus governance inspect --conversation <C> --scope program:<P>`;
- missing grant: `forbidden` (existing `checkGrant`).

Expansion order: entries in input order; each role expansion and the snapshot sorted by session id; first occurrence wins.

### Program message (`messaging/messages`, owner messaging)
| Field | Program value |
|---|---|
| `conversation` | `program:<P>` (pattern widened; research R-a) |
| `kind` | `question`, `blocker`, `note`, `proposal`, `decision` (send); `reply` (via `message reply`). `blocked`→`blocker` and `progress`→`note` with `kind_synonym` |
| `sender` | session sender (agent, session, role), as today |
| `to` | original entries as sent (`s-…` or `<project>:<role>`, literal repeats kept); `[]` for program-wide. Items pattern widened (research R-d) |
| `recipients` | resolved unique eligible sessions, fixed at send, in expansion order |
| `reply_to` | parent id for `reply`; the parent must be in the same program |
| `intent_sha256` | `IntentSHA256(operation, body)`; the body includes `program` |
| `subject`, `outcome`, `work_ref`, `alert` | `subject` optional; others always null |

Invariants:
- Never `request` or `alert`, so no obligation is created or discharged.
- `program:` conversations never match any project check.
- The history order is the store-wide `sequence`.

### Program delivery (`messaging/deliveries` and `messaging/inbox`, owner messaging)
Unchanged records, one per recipient. Consumption runs `pending → acknowledged` through `message ack`. The handover facet stays `not_handed` for life and `evidence` stays `[]`: program deliveries are excluded from hosted handover and reconcile. A wake notification changes no delivery state.

| Operation on a program delivery | Rule |
|---|---|
| `message.read` (recipient inbox) | item returned only while `eligible(recipient, P)`; hidden items stay `pending` |
| `message.delivery` | session caller must be the sender or a recipient **and** currently eligible for P, else `not_found`; no roster branch; operator: header and all rows |
| `message.ack` | recipient must be currently eligible for P, else `not_found` with no change |
| `wake.handover_claim`, its replay, `wake.handover_confirm` | `not_found` for every caller |
| `message.reconcile` | `not_found` for every caller |

### Retry reservation (`storage/retry_keys`, owner storage)
- **Scope:** program send `["session", sid, "program", P]`; reply whose persisted parent is in `program:P`: the same; project send and project reply keep `["session", sid]`.
- **Key:** client-supplied, or the deterministic `reply_to_bus` key (research R-j).
- **Commit:** the reservation commits in the send transaction, as today. Replay rechecks caller access for program messages.

### Program acknowledgement (`membership/acknowledgements`, scope `program:P`, owner membership)
The record is unchanged. A role-filtered session gets `forbidden` from `governance acknowledge --scope program:P` and `not_member` from `governance inspect --scope program:P` and `program status`. `program.status` lists only admitted sessions.

### Stale notice (`instruction_changed`, owner governance → messaging)
On a digest change, one content-free `instruction_changed` system message in the session's own project conversation for each session that held a `program:P` acknowledgement and is still eligible apart from it (research R-l). Body names the scope `program:P` and the new digest only.

### Wake event (attach process memory, not stored)
Content line plus message view, `meta {decision_id: "program:P:m-…", delivery: "d-…"}` (research R-i). The channel keeps `decision_id → {message id, output signal}` for the live binding; an id is replyable only after its notification line was written (research R-j).

## State transitions

```
send (program)  : [access(sender,P) ∧ entries resolve] → message + N deliveries(pending) + inbox + reservation   (one tx)
                : [any entry refused] → refusal, nothing written
read  (program) : [access] → page;  [¬access at any snapshot, incl. held] → refusal, no content
inbox (session) : program item visible ⇔ eligible(recipient,P) now
ack             : [eligible(recipient,P)] pending → acknowledged;  else not_found, unchanged
delivery view   : [party ∧ eligible(party,P)] → view;  operator → header + rows;  else not_found
handover/reconcile : program delivery → not_found (excluded)
reply (program) : [access(caller,P) ∧ parent in P ∧ author ≠ caller ∧ eligible(author,P)] → reply to author (one tx)
replay          : [saved receipt ∧ project standing ∧ access(caller,P)] → saved result;  else live refusal
reconfigure P   : digest changes ⇒ program acks stale ⇒ notice to still-admitted holders ⇒ access false until re-ack; pending deliveries stay pending
```

## Atomicity boundary

One write transaction covers a program send and a reply on a program parent: the access check, address resolution, sequence, message, id index, every delivery and inbox entry, and the retry reservation. This is the existing Send transaction with no new step. **Owning check (NFR-003):** `TestProgramSendRollback` in `internal/api` forces a failure after the real `message.send` handler has written a multi-recipient program message (the `renew_test.go:310` technique), then asserts no message, `message_ids` entry, delivery, inbox entry or `["session", sid, "program", P]` reservation remains, and that a retry with the same key then succeeds.

## Migration (P15, NFR-005)

In-place format-3 widening with no step, confined to the format-3 overrides:
- `messaging/messages.conversation` admits `program:<id>`;
- `messaging/messages.to[]` admits the R-d union pattern;
- `governance/programs` gains the optional `role_filter`.

Live shapes, `internal/storage/migrate/frozen.go` (format-3 overrides) and the slice-1 store schemas change together in one commit per family.

**Upgrade:** a `98388b5` store reopens with all records valid; proven by the baseline upgrade run (research R-k). **Downgrade:** after the first program message or filter is written, a `98388b5` binary refuses the store with `record_corrupt`. Recovery is a restore of a snapshot taken **before** the first candidate write; every later write is lost and identity resets as the restore rules say.
