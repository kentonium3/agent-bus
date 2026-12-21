# Quickstart: verifying seat resume and the away state

## Automated

Run each on the candidate built with `-tags contractclock`, with `vectorgate --logical-time` for vectors and `go test ./...` for Go.

| # | Check | Owning vector or test | Requirement |
|---|---|---|---|
| 1 | A lapse makes the session `away`. Its claim stays leased. There is no `delivery_stalled` or `assignee_gone` alarm, and exactly one `session_away` note goes to the lead | `lx-away`, `work-away-no-alarm` | FR-001, FR-002 |
| 2 | The same fixture past the hold shows `gone` with both alarms (positive control) | `lx-away-hold-end`, `work-away-no-alarm` second half | FR-004 |
| 3 | A read by the away session's own bearer resumes it: same id, claim leased, no second note | `lx-away-return-read` | FR-003 |
| 4 | A write (the heartbeat) resumes it the same way | `lx-away-return-write` | FR-003, FR-011 |
| 5 | A restart while away keeps the hold's end and sends no second note | `lx-away-restart` | NFR-005 |
| 6 | Away pauses the owner's commitment with source `away`. Return clears it. An operator pause is untouched | `commitment-away` | FR-008 |
| 7 | A gone session resumes through `session join`, with the same id. Stalled claims stay held and continue through `work begin` with evidence | `join-resume-away`, the existing `work-stalled-resume` | FR-005 |
| 8 | A rule-retired session resumes within 7 days with the same id | `join-resume-retired-window` | FR-006 |
| 9 | Past 7 days: `choice_required`, then operator approval, then resumed with the same id | `join-resume-retired-approval` | FR-006 |
| 10 | A deliberately removed session is refused `not_member`, with a fresh-join command | `join-resume-deliberate-refused`; same fixture as 8 for the positive control | FR-007 |
| 11 | Forced cancel and `session remove` work on an away session at once | `work-force-cancel-away`, `ses-remove` (away variant) | FR-010 |
| 12 | `session status`, the roster and the session view show `away` with since and held-until | `lx-away` steps | FR-009 |
| 13 | The `session_expired` next step is the full join command. Every command the mission returns parses against the CLI grammar | `msg-expired`; a Go grammar test over the catalogue and the returned commands | FR-013 |
| 14 | A terminal attach report carries the reply's exact command on the channel and on stderr | a wake supervisor test, the fake-server variant of `TestAttachTerminalReport` | FR-012 |
| 15 | Migration 4→5: backfill, strict reopen, snapshot restore. An older binary refuses with `migration_required` | `st-migrate-format-5`, `st-migrate-format-5-older-binary` | NFR-004 |
| 16 | Skill text has one line each for away and resume, and no rule | the skill golden test | FR-014 |

## Manual

**M-1, the lid-close acceptance (NFR-002, SC-001).** Run it on a MacBook seat on an isolated scratch bus (its own root, hat and loopback port; never the live root):
1. Assign the seat a work request and let it begin (claim leased).
2. Close the lid for at least 8 hours.
3. Open it.
4. Expect:
   - at most one confirm prompt, and `wake status` `fresh=true` after answering it;
   - `work read` shows the claim still `leased` by the same session id;
   - the lead's inbox has exactly one `session_away` note and no stall alarm.
5. Record the client and server builds and the timestamps.

The lead or the operator runs it after the final PR's CI is green. It is recorded in the PR body.
