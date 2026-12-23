# Quickstart: Seat entry point

How to check the mission end to end. "Automated" rows each need an owning test or vector in the mission's tasks. "Manual" rows are run once by the lead on a real machine before the PR leaves draft. This version was revised on 2026-12-21 after post-plan review rounds 1 and 2.

## Automated

| # | Check | Requirement |
|---|---|---|
| 1 | `seat add` on a scratch bus, with a local Git fixture repo listed in the project, gives a `vacant` seat with all its fields, the clone with its marker, and one launch line `agent-bus start --seat S`. An identical re-run resumes from the checkpoint and returns the same seat and line. A changed re-run gets `state_conflict`. | FR-001, NFR-001, SC-001 |
| 2 | An interrupted clone is deleted from the owned staging directory and re-cloned. A failed clone leaves the seat requested with no workspace approved. A concurrent second `seat add` for the same seat waits on the lock. | FR-001 |
| 3 | `seat add --workspace <existing>`: no clone, and that workspace is recorded. Two repos and no `--repo`: `choice_required` with 2 numbered choices. No repos: `repo_unknown`. A foreign directory: `workspace_exists`. A separate launch account: `unsupported`, with next step `--workspace`. | FR-001 |
| 4 | Attended backend with the fake provider: `start --seat S` reaches `starting`, then `ready`, with no workspace or approval boundary and no pasted prompt. When the provider exits, the seat goes back to `vacant`. | FR-002, FR-003, SC-002 |
| 5 | Terminal backend with the fake provider: the same with tmux dispatch. The recorded conversation is used. | FR-002 |
| 6 | Approval role: a seat with `role_approval` starts and joins with no approval stop, and its intent carries an ordinary grant issued by governance with a seat `basis`. Without it, the seat is refused as today (positive control). | FR-003 |
| 7 | Consent: the fake provider's screen is confirmed once and the seat reaches `ready`. No screen: no keys sent. A stale screen in scrollback: no keys sent. | FR-007 |
| 8 | `seat list` and the status page show requested, launched and enrolled for three seats, with session state and an exact reach line per backend. `--all` includes a retired seat. | FR-004, FR-010, SC-005 |
| 9 | `seat_unready`: a launch past its join deadline alerts once. A session leaving mission B's away hold alerts once. A `vacant`, an `away` and a paused seat never alert. | FR-005, NFR-002 |
| 10 | `seat questions` gives one question per source kind, with exact commands rendered with the seat's operator profile and pinned with launch and epoch. A session credential running an operator choice gets `forbidden`. A pinned stop after a newer launch gets `state_conflict`. | FR-009, C-005 |
| 11 | Wake notifications: a pending approval before enrolment and a seat question after it both carry the choices, the rendered operator command and the "run with `!`" line. | FR-009 |
| 12 | `credential_missing` on an operator command names the searched profile and the seat's recorded profile, with the exact rendered next step. | FR-009 (#225 step 8) |
| 13 | `autostart enable` renders systemd (`Type=oneshot`, `RemainAfterExit=yes`, `KillMode=process`) and launchd (`RunAtLoad`, `AbandonProcessGroup`) units of kind `autostart`. Controller units are unchanged. Windows: `unsupported`, naming #254. | FR-006 |
| 14 | `autostart run` follows the AD-6 condition table, one fixture per row: held, never joined, away, process alive, process absent, removed. Amended 2026-12-22 (m-0tu18oufish3f7eoh9t8wz3bvm): "process absent" with a live or unknown bound session leaves the seat with no stop; a fixture with the session live and the socket gone gets no stop, and a boot-id change still releases. | FR-006 |
| 15 | `launch print --workspace <other>` for a seated conversation: `workspace_mismatch`. The same path: ok. | FR-011 |
| 16 | A hand-written export with `repos` and no spec-kitty provenance publishes. `governance inspect` returns the list. The attach instructions notification carries the pointers. A repo-only republish changes no acknowledgement digest and sends no notice. | FR-012 |
| 17 | `seat add --conversation C` gives an attended seat with that conversation. Its first `start --seat S --resume` binds the same session id. | FR-013 |
| 18 | Store 5 → 6: migrate, strict reopen, seat status, snapshot restore to format 5. A corrupt seat gives `record_corrupt`. | C-004 (P15) |
| 19 | Skill text says questions arrive in notifications and agents never run operator choices. The removed hand steps are absent. | FR-014 |
| 20 | (After mission B) `seat restart` within the window keeps the same session id. Past it, no question appears: the restart enrols fresh, with a new conversation on the same seat, and says the old identity could not resume. A removed session does the same. | FR-008, SC-004 |
| 22 | `start --seat S` with no mode: a never-joined seat starts new, an away session resumes, a live process gives `already_running`. A duplicate conversation and `--new` on a joined conversation are refused. | FR-001, FR-013 |
| 23 | Channel boundary: a Codex seat gets the polls-by-hand boundary; a Claude seat before its first prompt gets `awaiting_prompt` with no command. | FR-014 |
| 24 | Attended `start --json` and attended start with no terminal are both refused before any reservation. A provider that outlives a killed launcher is still probed alive. | FR-002 |
| 25 | Provisioning interrupted just before and just after the rename resumes from the checkpoint with no `workspace_exists`. | FR-001 |
| 21 | Size: buildgate within the plan's per-component estimate plus 20% (research.md R-15, revised) | NFR-003 |

## Manual (lead, before the PR leaves draft)

| # | Check | Requirement |
|---|---|---|
| M1 | On a Linux machine with lingering on: `seat add` for one autostart worker and one requested-only seat, then `autostart enable`, then reboot. The autostart seat reaches enrolled with no operator action, and 0 alerts name the requested seat. `seat list` from another machine shows both. The tmux seat survives the runner's exit, `systemctl --user stop` of the unit, `autostart disable`, and a rerun that leaves it alone. | NFR-002, SC-003, SC-006 |
| M2 | On Windows: `seat add` gives an attended seat and one launch line. Running it in PowerShell reaches enrolled with nothing pasted and no approval stop. Closing the provider returns the seat to requested. | FR-002, FR-003, SC-002 |
| M4 | On macOS: `autostart enable`, then log out and back in. The autostart seat comes up and survives the runner's exit, `launchctl bootout` of the agent, `autostart disable`, and a rerun that leaves it alone. | FR-006 |
| M3 | Run by the lead at acceptance, before the mission PR (lead ruling, 2026-12-21, m-zazey8ilgr720tl5ycu23xpvtg), on Office4. Uses a throwaway conversation, the candidate binary built from the mission branch, a private tmux server (`tmux -S <scratch>/tmux.sock`) and a test controller root under scratch; never the live bus. Start a terminal-backend seat whose provider is the installed Claude Code with the dev channel. Expected: the dev-channels screen ("I am using this for local development", option 1 selected) is confirmed with one Enter; the launch journal records consent `confirmed`; the seat reaches `ready`. Control: a second seat with no consent screen records `not_seen` and receives no keys. The exact commands are filled in when WP08 lands. If the screen or keys differ, FR-007 is recorded as deferred. | FR-007 |
