# Data model: Complete next-step commands

No stored record changes. No format step.

## Returned command

| Builder (in `internal/contract`) | Command |
|---|---|
| Begin work | `agent-bus work begin --conversation C --delivery D` |
| Finish work | `agent-bus work finish --conversation C --request M --outcome '<outcome>' --body-file -` |
| Reply | `agent-bus message reply --conversation C --reply-to '<message>' --body-file -` |
| Assign work | `agent-bus work assign --conversation C --assignee S --subject '<subject>' --body-file -`, with `'<assignee>'` when no single session is known |
| Send to a program | `agent-bus message send --conversation C --program P --kind K --body-file -` |
| Read messages | `agent-bus message read --conversation C` |
| Inspect instructions | `agent-bus governance inspect --conversation C` |
| Preview a removal | `agent-bus session remove --conversation C --session S --dry-run`; without `--conversation` for the operator |

**Invariants**

- Every required option is present, and every command for a session names its conversation.
- Placeholders are in single quotes.
- Every value is an id, a program id or a kind that has already passed its closed pattern or list, or a declared placeholder.
- No command contains `--discard`.

## Placeholder list

`<outcome>`, `<assignee>`, `<subject>`, `<message>`. One list, in the same file as the builders. The skill refers to it by meaning and doesn't repeat the values.

## Refusal data

`refusal_data` gains one optional member, `actor`, whose only value is `operator`. Only the CLI's `membership_changed` refusal on `--attempt` sets it. The server's own `membership_changed` refusal on a send is unchanged.

## Attempt

States and transitions are unchanged: `membership_changed` leaves the attempt in `pending_reconciliation`, and `--discard` still ends it. Enrolment no longer settles an attempt that belongs to an earlier session.
