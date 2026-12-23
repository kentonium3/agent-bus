# Research: Directive 6 foundations

All findings were read in the code at `6f20c2c5` on 2026-12-21.

## R-01 Optional or required warning command

- **Decision**: optional string, omitted when there is none, at most 300 characters.
- **Rationale**: `warnings` items are closed objects, so an older client rejects a warning that has the new field, whatever its form. An optional field lets a new client read an old server's warnings, so clients can be updated first. A required field would break both orders.
- **Alternatives considered**: a required nullable member, as in `next_step`; an argv array, which no other command field uses.

## R-02 What the stale warning's command is

- **Decision**: inspect, not acknowledge. The inspect reply supplies the acknowledge command.
- **Rationale**: a warning that carried the acknowledge command would let an agent accept instructions it had not read (lead ruling, 2026-12-21).
- **Alternatives considered**: the acknowledge command on the warning.

## R-03 Command lengths

- Longest inspect command: about 252 characters (conversation 128, program ID 64). It fits 300.
- Longest acknowledge command: about 331 characters. It does not fit 300, so it uses the 400 that `choice.command` already has.
- Real conversation references are UUIDs, so typical commands are well under both.

## R-04 No command raises a role limit

- **Decision**: name the holders and say that the limit is an admin setting.
- **Rationale**: `project configure` has no limit option. Limits come from `governance publish`, which needs an export file, a digest and a revision that the bus cannot supply. The lead ruled that no command changing it is offered (see #252).

## R-05 Where a stored menu is returned today

- `pendingJoinResult` returns the stored choices for any state other than approval and acknowledgement (`internal/membership/join.go:368`).
- `staleChoices` returns the stored choices for an open intent (`internal/membership/choices.go:80`), and `choiceConflict` uses it.
- **Decision**: compute in all of them (AD-7). Keep writing the stored field, because removing it would need a store format change for no benefit.

## R-06 How the requested role is lost

- `next_command` is always the unscoped command (`internal/cli/enroll.go:118`, `:175`). On the next run no role is given, so `enrollMenu` picks `worker` (`:363`) and answers the menu. This was reproduced for the Directive 6 review.

## R-07 Wake menu repeats

- The listener already sends the menu only when its text changes (`internal/wake/supervisor.go:505-509`). With holder counts in the text, an over-full role would trigger repeats, so the comparison uses the choices only (AD-10).

## R-08 Who may see that a role is full

- Today any registered agent that has not joined sees every project and role that has an open slot (`internal/membership/choices.go:48`). It cannot see a project in which every role is full.
- Listing every full role would newly show such an agent those projects' names, roles, limits and holder counts. It shows no session, message or instruction.
- **Decision** (lead, m-1k84zo09uot8limebjwiay88b7, 2026-12-21): allow it, with names, limits and holder counts only. Agents are registered by the operator, and the menu already shows most projects. Hiding a completely full project would recreate the reported fault, an empty menu with no reason.
- **Alternative considered**: list full roles only in projects that also have an open role. A completely full project would then answer only "not available".

## Notes (lean rule)

- A role with limit 0 is always full: the message says "0 of 0". No special case.
- A program directive that changes between two pages of one poll: the reminder uses the last page. The next poll corrects it.
- A role withdrawn from the published policy: the inspect command returns `not_found`. The agent asks the operator, as today.
- A conversation reference that starts with `--` can be misread by the parser. Real references are UUIDs. Not handled.
- Managed seat start and seated rejoin have their own wait menu and count reservations. Out of scope (C-003); interactive enrolment counts sessions only (`internal/membership/acknowledge.go:153-160`).
- An identical retried join replays the menu saved with that request. The enrol command and the listener use a fresh key for each read, so neither sees it.
- Many published roles make a long `full_roles` list. Real projects have two roles each; the existing response size limit applies.

## Review record

**Post-plan review, round 1 (2026-12-21).** Reviewer: Codex gpt-6.2-astra, max effort, read-only, at `6fbf784c`. Plan author: Claude Opus 5.5. 10 blockers and 6 notes. The author checked them against the code.

| ID | Disposition |
|---|---|
| B1 | Accepted. AD-8, requested scope. |
| B2 | Accepted, and the frozen-rule change approved by the lead. AD-8, conflicting scope; AD-10, the offer names its role. |
| B3 | Settled by the lead: allowed. R-08. |
| B4 | Not a blocker: managed seats are out of scope. Reservations do not affect interactive enrolment. Noted above. |
| B5 | Accepted as a correction, not a blocker. AD-6: the list is per project and shows roles. |
| B6 | Accepted in part. `full_roles` is optional on the wire. Replay of an identical keyed request stays as it is, because the next read is current. |
| B7 | Accepted. AD-10 shows the approval state. |
| B8 | Accepted for `enroll advance`. Not for `launch print`, which the operator runs. |
| B9 | Accepted, and approved by the lead. AD-1: the client no longer compares warning text. |
| B10 | Accepted. K-13. |
| N1 | Accepted. AD-8. |
| N2, N3 | Accepted. K-7, K-14. |
| N4 | Accepted. Tests run the returned command strings through the real command line and change capacity between reads. |
| N5, N6 | One-line notes above. |

**Round 2, limited to the changed decisions (2026-12-21).** Same reviewer and settings, at `66b916bb`. 5 blockers and 5 notes. This was the last round the charter allows, so no reviewer has checked these folds. The lead accepted them on 2026-12-21 (m-jyqzheprj4vzigwygz17vf1mrc), including the separate file, which must be owner-only and removed on leave or cancel. The reviews of WP02 and WP03 must check them by name.

| ID | Disposition |
|---|---|
| R2-1 | Accepted, with a different store: a separate file, because `bearers.json` is shared and closed. AD-8. |
| R2-2, R2-3, R2-4 | Accepted. AD-8. |
| R2-5 | Accepted. AD-1: keep the received message, and stop fixing the stale text in the envelope schema. |
| R2-6 | Accepted. The state condition goes at envelope level, not first inside `data`. |
| R2-7 | Accepted as wording and three separate tests. |
| R2-8 | Accepted. AD-8, unpublished request. |
| R2-9 | Accepted. AD-10. |
| R2-10 | Accepted. K-10, K-13. |
