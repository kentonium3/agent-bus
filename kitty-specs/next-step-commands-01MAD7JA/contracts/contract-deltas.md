# Contract deltas: Complete next-step commands

All of these are recorded in one freeze row, **D111**.

| # | Where | Change |
|---|---|---|
| K-1 | slice-1 `surfaces.md`, Messages | `message.send` wrong kind, `message.reply` to a work request, and `message.ack` of a work request name the full commands |
| K-2 | slice-1 `surfaces.md`, Addresses | The program-address refusal names the full program send. With `relates_to` the command is null; a kind that a program can't publish gets its wrong-kind command, or null. The program send of kind `request` names the full assignment command |
| K-3 | slice-1 `surfaces.md`, Membership binding; `contract-standard.md`, replay rules and vector case 1 | `membership_changed` on `--attempt`: null command, `data.actor` `operator`, `attempt` present, attempt kept. "Offers only `--discard`" is removed. `--discard` is still a deliberate local operation |
| K-4 | `schemas/common.schema.json`, `refusal_data` | Optional `actor`, enum `["operator"]` |
| K-5 | slice-1 `surfaces.md`, governance publish | The project notice body becomes: `The instructions for project changed (digest <D>). Run "agent-bus governance inspect --conversation <C>" to read them, then acknowledge the digest that inspect shows.` The program notice is unchanged |
| K-6 | slice-4a `surfaces.md`, wake hint and `reply_to_bus` | The hint and the local refusal name the full commands. The hint ends with the command and has no closing full stop, because a conversation reference may itself end in one *(2026-12-21)* |
| K-8 | slice-1 `surfaces.md`, enrolment step 2 | Only a first-join acknowledgement is replayed and settled. One that belongs to an earlier session (a journal session or a continuity predecessor) is left for the operator |
| K-9 | slice-1 `surfaces.md`, `session.remove` | After `approval_stale`, a session caller's command includes its `--conversation` |
| K-10 | slice-1 `surfaces.md`, CLI output and wake step 5; `state-machines.md`, attempt and work rows | The plain-text output prints the attempt id when there is no command. The wake hint and the work commands are the full forms. The `membership_changed` replay is the exception to "every result renders `--attempt`" |
| K-7 | Vectors | `messaging`, `program-messaging`, `governance-republish`, `cli`, `session`, and slice-4a `wake-notify`. Frozen vectors change only in the named fields, through a recorded gate exception |

Not changed: catalogue codes and text, HTTP statuses, the order of refusals, store schemas, the `session_expired` command (mission B) and warnings (D6 foundations).
