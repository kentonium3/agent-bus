# Data Model: Seat list and seat questions

There is no new record, no new stored field and no store format step (C-001, NFR-002). The membership record families stay at four: `seats`, `join_intents`, `sessions` and `deadlines`. Everything below is either derived on each read or a request member.

Revised 2026-12-24 after the post-plan review (research R-14).

New wire members:
- `seat.questions` (route and CLI command), whose shapes are already in the slice-4 schemas;
- `seat.status` query `all`, which is already in the request schema; the server now accepts it;
- `seat.configure` request member `replace_unknown_history` (new, D126);
- the CLI commands `seat list [--all]` and `seat attach --seat S`, whose CLI schemas exist;
- `questions` and `reach` on **operator** `seat.status` and menu reads.

## Seat question (derived, never stored)

| Field | Source |
|---|---|
| `id` | the intent id; `<seat>:<launch_id>` for a seat condition; `<seat>:<retired session id>` for D126 |
| `seat` | the seat id |
| `kind` | `approval`, `workspace`, `late_launch` or `session_lost` (research R-2) |
| `prompt` | Fixed text per kind. `late_launch` says the cause is unknown. The D126 `session_lost` says that the recorded conversation is replaced and the old one is not resumed. A CLI on the seat's machine appends the journal's evidence to `late_launch`. |
| `choices` | at least one (below) |
| `since` | `approval`/`workspace`: the intent's `created_at`. `late_launch`: `join_deadline`. `session_lost`: the bound session's `lease_deadline`, or `retirement.at` for a deliberate retirement while live. D126: the session's `updated_at`. |

**Invariants**
- An intent appears only if its launch matches the seat's reservation, or it is `inConversation` with the agent of the seat's own session (F5).
- `late_launch` needs a missed deadline while unbound. `session_lost` needs a bound session whose effective state is gone or retired (F6). Late launch wins.
- id and `since` are unchanged while the source is unchanged, including from gone to rule-retired.
- A seat with nothing pending has `[]`. A failed scan is an error, never `[]` (F10).

## Choice (derived)

| Field | Rule |
|---|---|
| `number` | the source number, or 1.. for a seat condition |
| `label`, `command` | the source label, or a fixed one; the full line, prefixed for an operator choice |
| `runs_on`, `shell`, `profile_prefix` | the seat's machine; `posix`, or `powershell` for an attended seat with a Windows workspace; the recorded operator prefix for an operator choice, empty otherwise |
| `approver` | `operator`, or `seat` (an intent's `agent`) |
| `navigation` | true only for `seat attach` |
| `local` | added by a remote CLI only for a portable choice (`project configure --approve-intent`, `--approve-workspace`). It is never added to `start`, `session stop` or `attach` (F4). |

## Status, menu and list members (operator reads only)

| Field | Rule |
|---|---|
| `phase`, `session_state` | as today |
| `questions` | the length of the seat's questions read. The menu computes it from one intent index per read (F10). |
| `reach` | Terminal with a live launch: `seat attach` on the machine. Attended and alive: label with a null command. Otherwise: plain start. Hosted: an explicit `null`. |

Session reads of `seat.status`, and configure or start results, don't carry `questions` or `reach` (F9).

## seat.configure `replace_unknown_history` (new request member, D126)

This is an exclusive branch: when the member is `true`, only these rules decide (F2).

| Check, in the writing transaction | Refusal |
|---|---|
| Present only with `expected_conversation` | `request_invalid`, pointer `/replace_unknown_history` |
| The principal is the operator | `forbidden`, capability `operator` (also enforced by the op's bearer mask) |
| The seat still records `expected_conversation` | `state_conflict`, reason `conversation_changed` |
| The seat is vacant and not held (F4) | `state_conflict` `not_fresh_eligible` / `operator_stopped` with the release command |
| Its own session is `retired` with no `retirement` | `state_conflict` `not_fresh_eligible` |
| That session's agent base is not revoked (F3) | `state_conflict` `not_fresh_eligible`, next step `agent-bus start --seat S` (D121 then decides fresh or recover) |
| No session holding the old conversation is live anywhere (F2) | `state_conflict` `not_fresh_eligible` |

It is sent only after an explicit, typed `start --seat S --new`, captured at the CLI entry and consumed once (F1). The CLI first checks the machine, the hold and the `--check` prerequisites (F4). It is never sent by `refusedResume`, by a menu-selected seat, by `freshStart`'s internal start, by attempt recovery or by autostart.

## Transitions

There are no new states. The D126 path reuses D121's fresh transitions.

```mermaid
stateDiagram-v2
    vacant_unknown: vacant, session retired, no cause
    vacant_unknown --> vacant_unknown : plain start --seat S (state_conflict, seat questions; no write)
    vacant_unknown --> vacant_unknown : typed --new refused (machine, hold, prerequisites, revoked, live holder; no write)
    vacant_unknown --> vacant_fresh : typed start --seat S --new (configure replace_unknown_history)
    vacant_fresh --> starting : start --new on the fresh conversation
    starting --> ready : launch-bound join (enrolled)
```

The old session stays retired and keeps its records. It is never resumed.
