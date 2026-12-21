# Quickstart: Seat entry point

How to check the mission end to end. "Automated" rows each need an owning test or vector in the mission's tasks. "Manual" rows are run once by the lead on a real machine before the PR leaves draft.

## Automated

| # | Check | Requirement |
|---|---|---|
| 1 | `seat add` on a scratch bus with a local Git fixture repo listed in the project: a `vacant` seat with all new fields; the clone has the marker; one launch line; a re-run returns the same seat and line | FR-001, NFR-001, SC-001 |
| 2 | `seat add --workspace <existing>`: no clone; that workspace recorded | FR-001 |
| 3 | `seat add` with two repos and no `--repo`: `choice_required` with 2 numbered choices; with none: `repo_unknown`; a foreign directory: `workspace_exists` | FR-001 |
| 4 | Attended seat: attach with the recorded conversation and pinned base reaches `starting` with no workspace or role choice, then `ready` after acknowledgement and confirmation; the fake provider received no pasted prompt | FR-002, FR-003, SC-002 |
| 5 | Attended seat, wrong base: the ordinary path, and the seat stays `vacant` (positive control); a different workspace: `workspace_mismatch` | FR-003, C-005 |
| 6 | Managed seat with the fake provider in `consent_pending`: the launcher confirms the consent screen and the seat reaches `ready`; no screen means no keys sent | FR-002, FR-007 |
| 7 | `seat list` and the status page show requested, launched and enrolled for three seats, with session state and a reach line | FR-004, FR-010, SC-005 |
| 8 | A launch past its join deadline: one `seat_unready` alert to the lead; a `vacant` seat: none; a seat whose session lapsed: none | FR-005, NFR-002 |
| 9 | `seat questions`: one question per source kind with exact commands; a session credential running an operator choice gets `forbidden`; a second answer gets `state_conflict` | FR-009, C-005 |
| 10 | Wake notification of a seat with a pending operator question carries the choices and the "run with `!`" line | FR-009 |
| 11 | `autostart enable` renders systemd and launchd units of kind `autostart`; controller units unchanged; Windows: `unsupported` naming #254 | FR-006 |
| 12 | `autostart run` with two autostart seats (one never joined, one lapsed) and one enrolled: starts the first with new, restarts the second, leaves the third | FR-006 |
| 13 | `launch print --workspace <other>` for a seated conversation: `workspace_mismatch`; the same path: ok | FR-011 |
| 14 | A hand-written export with `repos` and no spec-kitty provenance publishes; `governance inspect` returns the list; a repo-only republish changes no acknowledgement digest and sends no notice | FR-012 |
| 15 | `seat add --conversation C` for a live unseated session: the seat is `ready` with the same session id | FR-013 |
| 16 | Store 5 → 6: migrate, strict reopen, seat status, snapshot restore to format 5; a corrupt seat gives `record_corrupt` | C-004 (P15) |
| 17 | Skill text: questions arrive in notifications and agents never run operator choices; the removed hand steps are absent | FR-014 |
| 18 | (After mission B) `seat restart` within the window: same session id; past it: an `approval` question whose operator command completes it; a removed session: a new conversation on the same seat | FR-008, SC-004 |
| 19 | Size: buildgate within the plan's per-component estimate plus 20% | NFR-003 |

## Manual (lead, before the PR leaves draft)

| # | Check | Requirement |
|---|---|---|
| M1 | On a Linux machine: `seat add` for one autostart worker and one requested-only seat; `autostart enable`; reboot. The autostart seat reaches enrolled with no operator action, 0 alerts name the requested seat, and `seat list` from another machine shows both. | NFR-002, SC-003, SC-006 |
| M2 | On Windows: `seat add` gives an attended seat and one launch line; running it reaches enrolled with nothing pasted and no approval stop. | FR-002, FR-003, SC-002 |
| M3 | The consent screen text and keys pinned in AD-7 match the installed Claude Code version. | FR-007 |
