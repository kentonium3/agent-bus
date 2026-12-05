# Data model: Slice 4e.2a1

Scope: a1 only (spec scope amendment, 2026-12-04 21:16Z). The field names below are plan-level. The schemas in `docs/design/` and their freeze rows are authoritative once written.

## Launch binding (membership, in memory and seat state)

| Field | Meaning | Rule |
|---|---|---|
| launch id | One launch of a hosted seat | New on attach and on every resume. Only the newest launch is current. |
| reservation, conversation, thread | The reservation's one T3 thread | The thread must equal the 4d create result for this reservation. |
| state | `current` or `superseded` | Resume supersedes the previous launch. A superseded launch can never become ready. |

## Readiness challenge (membership)

| Field | Meaning | Rule |
|---|---|---|
| nonce | Random value sent in the attach or resume turn | Single use. Never a bearer and never derived from one. |
| launch id | The launch it was minted for | Must equal the current launch when presented. |
| expires at | TTL deadline | Expired means refused. |
| state | `minted`, `consumed` or `expired` | `minted → consumed` is atomic and happens once. A concurrent duplicate loses. |

## Journal turn identity (CLI, launch-dispatch journal; new superseding row, expected D76)

An optional, closed object on the v1 D63 journal, alongside D74's `hosted_create`.

| Field | Meaning | Rule |
|---|---|---|
| command_id | T3 `commandId` for the turn | Fresh random value per turn, written before dispatch. T3 deduplicates by it durably (`research.md` R5). |
| message_id | T3 `messageId` for the turn | Written before dispatch. a2 matches it to `run.userMessageId`. |

Both D63 forms and the D74 form must reopen unchanged.

## Run (transport, decoded from the thread projection)

| Field | Meaning |
|---|---|
| run id | T3 run identity |
| user message id | `run.userMessageId`: the message that started the run |
| state | The run's projected state. a1 only distinguishes terminal from not terminal, for the resume fence. |

## Hosted target (transport)

The discovered environment keeps both its **origin** and its **environment ID**. Within one process, a target with a matching ID but a different origin is refused before any credential or write. The binding does not survive a reopen (the known limit, OD-5).

## Revision after the post-plan review, round 2 (2026-12-04, lead 21:26Z)

This revision supersedes the "Readiness challenge" table above, and the resume rows of "Launch binding".

### Attach handle (controller, in memory only)

| Field | Meaning | Rule |
|---|---|---|
| handle digest | SHA-256 of the random handle sent in the turn | The turn carries only the raw handle. It is never the launch proof, never the D66 readiness challenge, and never a bearer. |
| launch id | The reserved hosted launch | Redemption must name it. |
| expires at | The launch's join deadline | Checked at redemption, whatever the seat's state after the sweep. |
| state | `minted`, `redeemed` or `expired` | `minted → redeemed` happens once, in the transaction that also mints the launch proof, stores its digest, binds the session and returns the raw proof to the redeeming CLI only. A restart loses the handle: attach fails, and the operator re-launches. |

The **launch proof** is minted at redemption and lives only in the redeeming CLI's owner-only local launch state. The controller keeps its digest on the launch, replacing the hosted placeholder. The **D66 readiness challenge** is unchanged and reaches the bound session only.

Resume and its launch supersession move to a2 (spec amendment, 2026-12-04 21:26Z).
