# Quickstart: verifying seat resume and the away state

Revised 2026-12-21 after post-plan review rounds 1 and 2. Each risk has **one** owning check (R-14 finding 23). Vectors are named in contracts/contract-deltas.md.

## Automated

Run each on the candidate built with `-tags contractclock`, with `vectorgate --logical-time` for vectors and `go test ./...` for Go. Vectors cross 72 h and 7 days with inline logical schedules (research.md R-10).

| # | Risk | Owning check | Layer | Requirement |
|---|---|---|---|---|
| 1 | A lapse stalls work or raises a work alarm | `work-away-no-alarm` (leased plus pending; alarms only after `held_until`) | vector | FR-001, FR-004 |
| 2 | The lapse isn't away, or isn't visible | `lx-away` | vector | FR-001, FR-009 |
| 3 | A read doesn't resume | `lx-away-return-read` | vector | FR-003 |
| 4 | A pure read (`wake.self`) can't resume | `lx-away-return-pure-read` | vector | FR-003 |
| 5 | A write doesn't resume, or wake re-prompts | `lx-away-return-write`; the WP09 wake supervisor return test | vector, Go | FR-003, FR-011 |
| 6 | A poll rescan, quiet timeout or rollback re-auth resumes | `msg-held-read` (extended, including a quiet timeout); a pipeline Go test for rollback re-auth | vector, Go | FR-003 |
| 6a | A business refusal drops the return, or an overdue live row is misjudged | `lx-away-business-refusal`, `lx-away-overdue-pure-read` | vector | FR-003, FR-004 |
| 7 | A call at the hold's end is judged inconsistently | `lx-away-hold-boundary` | vector | FR-004, NFR-005 |
| 8 | A restart shortens or extends the hold, or sends a second note | `lx-away-restart` (downtime crossing the hold and retirement) | vector | NFR-005 |
| 9 | The away note is lost or duplicated | the K-5 vectors | vector | FR-002 |
| 10 | Commitments: wrong pause, an operator pause lost, a tie at 72 h | `commitment-away` | vector | FR-008 |
| 11 | An away join breaks settlement | `join-resume-away`; lost reply owned by the existing `rec-rejoin-rotation-lost` | CLI vector | FR-005 |
| 11a | The widened join admits the wrong authority | `join-resume-wrong-session`, `join-resume-revoked-base`; stale epoch in the issuer tests | vector, Go | FR-005, P11 |
| 11b | Acknowledgement continuity admits what the join refuses | the WP08 membership test: deliberate, past-window and slot-taken sessions refused through the shared decision, nothing rotated | Go | FR-007, P11 |
| 12 | The printed join command fails from an ordinary profile or another directory | `join-resume-gone-cli` | CLI vector | FR-013 |
| 13 | A rule-retired session doesn't resume within the window | `join-resume-retired-window` | vector | FR-006 |
| 14 | Past the window: a wrong refusal, a loop on the stale binding, or the wrong project | `join-resume-retired-past-window` (`session_retired`, `--project`, binding cleared, heartbeat-first start) | CLI vector | FR-006 (A-1, A-6) |
| 15 | A resume takes a filled slot or a taken conversation | `join-resume-slot-taken`, `join-resume-conversation-taken` | vector | A-2 |
| 16 | A removed session resumes | `join-resume-after-removal` | vector | FR-007 |
| 17 | The lead can't act on an away session at once | `work-force-cancel-away`, `ses-remove` (away variant) | vector | FR-010 |
| 18 | A returned command doesn't parse, or a replay hides it | a Go grammar test over every command this mission returns; a CLI test that a non-OK attempt replay keeps the prerequisite command | Go | FR-013 |
| 19 | Wake drops the bus's command | wake supervisor tests: an attach refusal, plus a running heartbeat failure | Go | FR-012 |
| 20 | The migration loses data or can't roll back | the K-2 vectors, including the format-4 reopen of the pre-upgrade snapshot | migration vector | NFR-004 |
| 21 | Roster, assignment or cancel misjudge an away target | a roster vector with one seated away candidate (lead, and the operator CLI with one away and one live peer), plus an assignment to an overdue stored-live target | vector | FR-009, FR-010 |
| 22 | The skill text carries a rule | `TestAgentInstructionCommandsParse` plus its no-rule assertion (WP10) | Go | FR-014 |
| 23 | A window becomes configurable | the WP04 constants test: no CLI flag, MCP schema or policy type names `AwayHold` or `ResumeWindow` | Go | NFR-001 |

## Manual

**M-1, the lid-close acceptance (NFR-002, SC-001).** Run it on a MacBook seat against an isolated scratch bus (its own root, hat and port; never the live root). The scratch controller and the observing lead run on another machine and stay awake throughout. Only the MacBook seat sleeps:
1. Assign the seat a work request and let it begin (claim leased).
2. Close the lid for between 8 and 72 hours.
3. Open it.
4. Expect:
   - the seat resumes with no rejoin, and `wake status` shows `fresh=true`; no prompt is expected, and the pass criterion is at most one confirm prompt (NFR-002);
   - `work read` shows the claim still `leased` by the same session id;
   - the lead's inbox has exactly one `session_away` note and no stall alarm.
5. Record the client and server builds and the timestamps.

The lead or the operator runs it after the final PR's CI is green. It is recorded in the PR body.
