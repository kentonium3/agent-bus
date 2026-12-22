# Contract deltas: Seat entry point

Each surface below gets its schema, catalogue entry, vectors and freeze row before or with its code (charter P2, C-004).

This version was revised on 2026-12-21 after post-plan review round 1, note 16 (research.md R-16).

**Freeze row.** The lead allocated **D110** to mission C (m-weobkpq0tay6nipltudgz3r4uq). The C-n sections below are parts of that one row, not separate rows. When merging main, append D110 at the end of the freeze table even if a higher number is already there, and never renumber (m-u1mkefw36gbj31hntjam38i5dl). Ask the lead for another number if one row turns out to be too little. The rows are listed here as C-1 to C-15.

**Every row also updates:**
- catalogue delegation, the embedded and golden schemas, the frozen vector ids and fields;
- the slice-4b content pins (`internal/contracttest/gates/slice4b_pins_test.go:19`);
- the buildgate size caps per package.

## Codes (catalogue)

| Code | Owner | HTTP | Meaning and next step |
|---|---|---|---|
| `workspace_mismatch` | install (`launch print`) | CLI-only | The workspace given differs from the seat's recorded workspace. `data.path`, `data.seat_workspace`. Next: run from the seat's workspace, or drop `--workspace`. |
| `workspace_exists` | install (`seat add`) | CLI-only | The target directory exists and isn't this seat's. `data.path`. Next: pass `--workspace` to use it on purpose, or remove it. |
| `repo_unknown` | install (`seat add`) | CLI-only | The project lists no repos and no `--workspace` was given, or `--repo` names a repo the project doesn't list. Next: publish the project's repos, or pass `--workspace`. |

**Changed code.** `credential_missing` on an operator operation gains `data.profile`, the profile searched, and `data.seat_operator_profile` where a seat is named. Its next step is the exact rendered command.

**Reused codes:**
- `choice_required`: several repos and no `--repo`, with numbered choices.
- `unsupported`: `terminal` backend, autostart or auto-clone where not supported. The next step names #254, or `--workspace`.
- `state_conflict`: a `seat add` re-run with different inputs (names the checkpoint); a pinned command whose launch or epoch moved; a seat bound elsewhere.
- `forbidden`: a session running an operator choice. This is the existing behaviour of `project.configure`.

## C-1 Seat record and store format 6

- `docs/design/slice-1-contracts/schemas/store/membership-seats.schema.json`:
  - adds `autostart`, `role_approval`, `operator_profile`;
  - `conversation_ref` may be set before binding.
- `docs/design/slice-1-contracts/schemas/common.schema.json`:
  - the `backend` enum (`:135`) adds `attended`;
  - `seat_view` and `reservation_view` (`reservation_view` at `:1198`, `seat_view` at `:1249`) gain `phase`, `session_state` and the new fields, with their nullability.
- Store format 6 step vectors:
  - migrate 5 to 6;
  - strict reopen;
  - seat status;
  - snapshot restore to format 5;
  - a corrupt seat record gives `record_corrupt`.
- Freeze row: format 6, its fields and defaults.

## C-2 `seat.configure` request and CLI

- New members: `autostart`, `role_approval` (a flag; the server stamps `by` and `at`), `operator_profile`, `conversation_ref`. Operator authority, as today.
- Vectors cover each of the following:
  - `autostart` with a non-terminal backend is refused with `usage_invalid`;
  - `conversation_ref` can't be changed on a bound seat (`state_conflict`);
  - a project or role change clears `role_approval`.

## C-3 Attended backend and unified start

- `seat.start` and `agent-bus start --seat S` work for `backend: attended`. The CLI response schema adds the attended dispatch outcome. The dispatch journal schema (slice 4 local) adds the attended target, with no tmux socket.
- `start --new` uses a never-joined `conversation_ref`.
- `start --new` for an approval role succeeds when the seat carries `role_approval`. Governance `IssueSeatGrant` writes an ordinary grant with `basis`; the grant store schema gains `basis`.
- `start --seat S` with no mode decides it (new, resume, fresh past the window, `already_running`, refusal; lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4). `--new` on a joined conversation refuses `state_conflict`. A configured or reserved conversation can't be recorded on a second seat (`state_conflict`).
- Attended `start --json` refuses `usage_invalid` before reservation; with no interactive terminal it refuses `unsupported`, reason `terminal_required`. Both happen before any reservation.
- Attended adoption of a live session refuses `session_live` (new catalogue code; next step: close the provider and rerun once the session is away).
- Vectors:
  - an attended start with the fake provider reaches `ready` with no workspace or approval boundary;
  - when the provider exits, the seat goes back to `vacant` through absent evidence;
  - an approval role with `role_approval` succeeds;
  - an approval role without it is refused as today (positive control);
  - duplicate conversation across seats, and concurrent reservation, are refused;
  - an attended exit takes the explicit-stop path even with a current lease;
  - a reused process id, or a different boot id, reads as absent; a failed probe reads as unknown;
  - the recorded conversation is used.
- Freeze row.

## C-4 Launch pins

- `session.stop`, `seat.start` (resume) and `seat restart` accept optional `launch_id` and `hold_epoch`, and refuse `state_conflict` on mismatch.
- Vectors: a pinned stop after a newer launch is refused; the current pin succeeds.
- Freeze row.

## C-5 `seat add` (new CLI, local orchestration)

- New schemas:
  - `docs/design/slice-4-contracts/schemas/cli/seat.add.response.schema.json`: `data.seat`, `data.workspace`, `data.backend`, `data.autostart`, `data.launch_line`, `data.conversation`;
  - local schemas for the provisioning checkpoint and the workspace marker.
- Refusals: `workspace_exists`, `repo_unknown`, `choice_required`, `credential_missing`, `unsupported`, `state_conflict`, `usage_invalid`.
- CLI vectors with a local Git fixture:
  - a fresh add;
  - an identical re-run, which resumes;
  - a re-run with changed inputs (`state_conflict`);
  - an interrupted clone, which resumes from the staging directory;
  - `--workspace`;
  - several repos;
  - no repos;
  - a foreign directory;
  - a separate launch account (`unsupported`);
  - `--conversation` adoption;
  - a non-default operator profile, rendered in the launch line.
- Freeze row.

## C-6 Operator-profile rendering

- The rule: given a seat's `operator_profile` and the target shell (POSIX or PowerShell), the rendered prefix is exact. Questions carry `runs_on`, `shell` and the prefixed command; remote lists add the local form.
- A golden vector set.
- Freeze row.

## C-7 `launch print` `workspace_mismatch` (#238)

- `docs/design/slice-1-contracts/schemas/cli/launch.print.response.schema.json`: the refusal enum adds `workspace_mismatch`.
- Vectors in `vectors/cli-local.json`: a seated conversation with a different `--workspace` (refused); the same `--workspace` (ok, positive control).
- A seat-slice vector.
- Freeze row amending D101.

## C-8 Repos in project policy

- `schemas/inputs/governance-export-v2.schema.json`: optional `repos` (closed entries).
- The stored policy schema and the `governance inspect` response gain `repos`.
- Digest vectors: a repo-only republish changes the project digest, leaves the role and effective acknowledgement digests unchanged, and sends no `instruction_changed` notice.
- A vector for a hand-written export file with no spec-kitty provenance.
- Freeze row.

## C-9 Repo pointers at attach

- The slice-4a instructions notification appends the repo pointers after the quoted instructions.
- A notification-stream vector.

## C-10 `seat questions` (new read: HTTP and CLI)

- An HTTP route and CLI envelope schema: `questions: [{id, seat, kind, prompt, choices[{number,label,command,approver,navigation}], since}]`.
- The operator may read any seat; a session may read only its own seat.
- Vectors:
  - one per kind;
  - a session reading another seat's questions is refused with `forbidden`;
  - the stable id holds across reads;
  - operator commands are rendered with the profile and pinned with launch and epoch.
- Freeze row.

## C-11 Questions in wake notifications

- Slice-4a notification text: pending-join choices before enrolment, from the `choice_required` data; seat questions after enrolment. Operator choices carry the rendered command and the "run with `!`" line.
- Notification-stream vectors for both cases.

## C-12 `seat list`, `seat attach` and phase

- `seat.status` and the menu read (`GET /v1/seat/status?menu=true`): `phase`, `session_state`, `questions` (a count) and `reach` (an exact command).
- New CLI commands:
  - `seat list [--all]` (operator) over the menu read; `--all` includes retired seats (`internal/membership/seats.go:288` excludes them today);
  - `seat attach --seat S`, a local wrapper over `launch-child --attach`.
- Vectors: one seat in each phase, a retired seat with `--all`, a reach line per backend.
- Freeze row.

## C-13 `seat_unready` alert

- `docs/design/slice-1-contracts/schemas/events/alert.schema.json`: a seat branch `{rule, seat, launch_id, cause, since}` added to main's conditional contract, alongside the delivery, commitment and project branches. The alert store shape and the alert catalogue are updated to match.
- Vectors:
  - a late launch alerts once (`join_deadline`);
  - a session leaving mission B's away hold alerts once (`absence_exhausted`);
  - a `vacant` seat never alerts (no-op control);
  - an `away` session doesn't alert;
  - a paused seat doesn't alert.
- Freeze row.

## C-14 Service kind `autostart`, `autostart enable/disable/run`

- `docs/design/slice-6-contracts/schemas/local/service-unit.schema.json`:
  - `kind`;
  - the name pattern allows `autostart`;
  - kind-dependent argv and environment (the profile is selected by XDG variables, not `--root`).
- CLI schemas for `autostart enable`, `autostart disable` and `autostart run`; the run result lists the action per seat.
- Vectors:
  - systemd rendering with `Type=oneshot`, `RemainAfterExit=yes` and `KillMode=process`;
  - launchd rendering with `RunAtLoad` and `AbandonProcessGroup`;
  - controller units unchanged (ratchet);
  - a linger check on Linux;
  - Windows `unsupported`;
  - `run` follows the AD-6 condition table, with one case per row, including quick reboot with a current lease, a missing journal and a launcher crash;
  - `run` waits for a late endpoint;
  - a held seat in `starting` is left alone;
  - after a reboot, a never-joined launch restarts new and a joined one resumes (reread after the stop);
  - a seat whose session is past the 7-day window gets a fresh conversation and starts new, and the run result says the old identity could not resume (lead ruling, 2026-12-21, m-c00eexuuotr8wjaisbe6fwogl4).
- Native survival checks on Linux and macOS: a dispatched seat keeps running after the runner exits, after the unit is stopped and after `autostart disable`; a rerun leaves live seats alone.
- Freeze row.

## C-15 Consent confirmation

- The dispatch journal gains `consent: confirmed | not_seen`.
- The fake provider gains a mode that prints the consent screen and waits for the pinned keys. Vectors:
  - the screen is confirmed;
  - no screen means no keys sent;
  - a stale screen in scrollback, not the visible pane, means no keys sent.

## C-17 Channel boundary (FR-014; #255 finding 11)

- The predicate: the provider recorded on the join (`codex` polls by hand, `claude_code` uses the channel). Readiness never decides it.

- The `enroll advance` and attach responses gain a boundary for seats that poll by hand, and `awaiting_prompt` with a null command. The `<from the prompt>` placeholder command is removed.
- Vectors: a Codex seat after joining; a Claude seat before its first prompt.
- Freeze row.

## C-16 `seat restart` and widened `resumeSeat` (after mission B)

- The `seat restart` CLI schema.
- The `start --resume` guard text in surfaces.md.
- Vectors:
  - restart within the window keeps the same session id;
  - past the window: no question; a fresh conversation on the same seat and a new start (seam change 2026-12-21);
  - a removed session gets a new conversation on the same seat;
  - an adopted seat binds at its first resume.
- Freeze row.
- Mission B's entry-point name and codes are taken from B's frozen contract.

## Unchanged (ratchets)

- Terminal-backend launch, join and launch proof.
- The approval digest's coverage of `expiry`.
- Existing controller service units.
- `enroll advance` for unseated conversations.
- Join-intent choices for unseated joins.
