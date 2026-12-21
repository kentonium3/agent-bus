# Contract deltas: Seat entry point

Each surface below gets its schema, catalogue entry, vectors and freeze row before or with its code (charter P2, C-004).

**Freeze rows.** Numbering follows main at implementation time. After PR #251, main ends at D103, and mission B takes the next rows. The rows are listed here as C-1 to C-13.

## Codes (catalogue)

| Code | Owner | HTTP | Meaning and next step |
|---|---|---|---|
| `workspace_mismatch` | install (`launch print`); membership (attended join) | 409 (join); CLI-only for `launch print` | The workspace given differs from the seat's recorded workspace. `data.path`, `data.seat_workspace`. Next: run from the seat's workspace, or drop `--workspace`. |
| `workspace_exists` | install (`seat add`) | CLI-only | The target directory exists and is not this seat's. `data.path`. Next: pass `--workspace` to use it on purpose, or remove it. |
| `repo_unknown` | install (`seat add`) | CLI-only | The project lists no repos and no `--workspace` was given, or `--repo` names a repo the project doesn't list. Next: publish the project's repos, or pass `--workspace`. |

Reused codes:
- `choice_required`: several repos and no `--repo`, with numbered choices.
- `unsupported`: autostart or managed mode on Windows; the next step names #254.
- `state_conflict`: a late answer to a question; a seat bound elsewhere.
- `forbidden`: a session answering an operator choice. This is the existing behaviour of `project.configure`.

## C-1 Seat record and store format 6

- `docs/design/slice-4-contracts/schemas/store/seat.schema.json` (or its current name): adds `launch_mode`, `base`, `workspace_ref` and `autostart`; `conversation_ref` is writable before binding; reservation `mode` gains `attended`.
- Store format 6 step vectors: migrate 5 to 6, strict reopen, seat status, snapshot restore to format 5, and a corrupt seat record giving `record_corrupt`.
- Freeze row: format 6, its fields and defaults.

## C-2 `seat.configure` request and CLI

- New members: `launch_mode`, `base`, `workspace_ref`, `autostart`, `conversation_ref`.
- Operator authority, as today.
- Vectors cover each of the following:
  - an attended seat without `base` is refused with `usage_invalid`;
  - `conversation_ref` cannot be changed on a bound seat (`state_conflict`).

## C-3 `seat.status` and the menu read gain `phase`; `seat list`

- `seat.status` response: `phase`, and `session_state` (the bound session's state, including mission B's `away`).
- Menu read (`GET /v1/seat/status?menu=true`): the same members plus `questions` (a count) and `reach`.
- New CLI `seat list` (operator) over the menu read. Vectors: one seat in each phase.
- Freeze row.

## C-4 Attended join binding

- `session.join` (slice 1): an ordinary join that matches an attended seat goes straight to the acknowledgement boundary, with project and role from the seat. A different `workspace_ref` gives `workspace_mismatch`.
- Vectors:
  - matched join, no workspace choice;
  - a wrong base gets the ordinary path, not a bind (positive control: the seat stays `vacant`);
  - workspace mismatch;
  - seat bound to another live session (`state_conflict`);
  - attended deadline gives `uncertain`;
  - readiness gives `ready`.
- Freeze row naming the security property (plan AD-3).

## C-5 `seat add` (new CLI, local orchestration)

- `docs/design/slice-4-contracts/schemas/cli/seat.add.response.schema.json`: `data.seat`, `data.workspace`, `data.launch_mode`, `data.autostart`, `data.launch_line`, `data.conversation`.
- Refusals: `workspace_exists`, `repo_unknown`, `choice_required`, `credential_missing`, `unsupported`, `usage_invalid`.
- CLI vectors with a local Git fixture:
  - a fresh add;
  - re-run idempotency;
  - `--workspace`;
  - several repos;
  - no repos;
  - a foreign directory;
  - `--conversation` adoption.
- Freeze row.

## C-6 `launch print` `workspace_mismatch` (#238)

- `docs/design/slice-1-contracts/schemas/cli/launch.print.response.schema.json`: the refusal enum adds `workspace_mismatch`.
- Vectors in `vectors/cli-local.json`: a seated conversation with a different `--workspace` (refused); the same `--workspace` (ok, positive control).
- A seat-slice vector.
- Freeze row amending D101.

## C-7 Repos in project policy

- `schemas/inputs/governance-export-v2.schema.json`: optional `repos` (closed entries).
- The stored policy schema and the `governance inspect` response gain `repos`.
- Digest vectors: a repo-only republish changes the project digest and leaves the role and effective acknowledgement digests unchanged, with no `instruction_changed` notice.
- A vector for a hand-written export file with no spec-kitty provenance.
- Freeze row.

## C-8 `seat questions` (new read)

- Operator read for any seat; a session may read its own seat's questions.
- Schema: `questions: [{id, seat, kind, prompt, choices[{number,label,command,approver}], since}]`.
- Vectors: one per kind; a session reading another seat's questions is refused with `forbidden`; the stable id holds across reads.
- Freeze row.

## C-9 Questions in wake notifications

- Slice 4a notification text: the seat's pending questions are appended, and operator choices carry the "run with `!`" line.
- A vector on the attach notification stream.

## C-10 `seat_unready` alert

- A manager alert rule in the alert catalogue. It fires once per launch on the move from `starting` to `uncertain` on the join deadline.
- Vectors:
  - a late launch alerts once;
  - a `vacant` seat never alerts (no-op control);
  - an `uncertain` seat whose session lapsed does not alert.
- Freeze row.

## C-11 Service kind `autostart`, `autostart enable/disable/run`

- `docs/design/slice-6-contracts/schemas/local/service-unit.schema.json`: `kind`; the name pattern allows `autostart`.
- CLI schemas for `autostart enable`, `autostart disable` and `autostart run`.
- Vectors:
  - systemd and launchd rendering for the autostart kind;
  - controller units unchanged (ratchet);
  - Windows `unsupported`;
  - `run` starts never-joined seats with new and lapsed seats with restart, and leaves enrolled seats alone.
- Freeze row.

## C-12 Consent confirmation

- Dispatch journal (slice 4 local schema): `consent: confirmed | not_seen`.
- Fake provider vectors: `consent_pending` cleared by the launcher; no screen means no keys sent.

## C-13 `seat restart`, widened `start --resume` (after mission B)

- `seat restart` CLI schema.
- `start --resume` guard text in surfaces.md.
- Vectors:
  - restart within the window: same session id;
  - past the window: an `approval` question, then `project configure --approve-intent` completes it;
  - removed session: a new conversation on the same seat.
- Freeze row.
- Mission B's entry-point name and codes are taken from B's frozen contract.

## Unchanged (ratchets)

- Managed launch join and launch proof.
- The approval digest's coverage of `expiry`.
- Existing controller service units.
- `enroll advance` for unseated conversations.
