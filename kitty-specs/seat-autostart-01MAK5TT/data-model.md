# Data Model: Seat autostart

No store change (C-001).

## Seat (existing, format 6)

Used fields: `seat`, `machine`, `backend` (only `terminal` may autostart), `autostart` (bool), `state`, `hold`, `conversation`, bound session with `session_state` and `session_retirement`. Written only by the server through `seat configure`.

## Service unit record (local file, frozen `local/service-unit` schema)

| Field | Controller | Autostart |
|---|---|---|
| `kind` | absent (means controller) | `"autostart"` |
| `name` | `<prefix>controller-<sha12(bus root)>` | `<prefix>autostart-<sha12(profile)>` |
| `manager` | systemd, launchd, taskscheduler | systemd, launchd |
| `argv` | absent | `[exe, "autostart", "run"]` |
| `environment` | absent | `{XDG_CONFIG_HOME, XDG_STATE_HOME}` |

Invariant: a controller record with `argv` or `environment` is corrupt; listing controllers skips autostart records.

## Launch journal (existing, local)

`dispatch_end` (outstanding | completed), `target`, `pid`, `process_start`, `boot_id`, plus `consent` (`confirmed` | `not_seen`), returned by the launch child in `ChildResult` and accepted by the strict journal decoder.

## Autostart result (frozen `cli.autostart.run.response:1`)

`data.seats[]`: `{seat, action: leave|new|resume, reason, identity_resumed}`; reason ∈ held, never_joined, session_resumable, resume_window_expired, process_alive, completed_dispatch_absent, evidence_unknown, session_removed_or_revoked.

## Per-seat transitions

```mermaid
stateDiagram-v2
  [*] --> held: hold true
  held --> [*]: leave
  [*] --> vacant
  vacant --> new: never joined / past window (fresh conversation)
  vacant --> resume: resumable session
  vacant --> leave_q: deliberately removed or revoked (nothing recorded)
  [*] --> active: starting/ready/uncertain
  active --> leave: process alive
  active --> stop: earlier boot, or completed and absent (restart release)
  stop --> vacant: reread seat
  active --> leave_q: evidence unknown, or unserved session state on this boot
```
