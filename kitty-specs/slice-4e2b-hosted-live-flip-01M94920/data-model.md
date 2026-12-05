# Data model · Slice 4e.2b

## Admission policy (per provider)

| Build | claude_code | codex |
|---|---|---|
| shipped, before WP06 | closed | closed |
| shipped, after WP06 (Claude Code green live run, Kent's go) | open | closed |
| shipped, after WP07 (Kent's carrier decision) | open | open |
| tagged (`hostedintegration`) | open | open (tests and live harness only) |

Windows refuses hosted launch in every build (FR-009).

## Reservation view (public, D78)

`reservation_view` gains the optional `predecessor_launch_id`. It is written at real reservation creation for a hosted `start --resume`, from the joined intent's `LaunchID`. It is absent on new starts. Legacy records read without it.

## CLI home hosted config (PD-4, local only)

| Field | Set by | Used by |
|---|---|---|
| T3 environment pairing (bearer, origin) | `hosted pair` | every hosted call |
| ~~`t3_project`~~ (superseded 2026-12-05 by P5) | — | the T3 project is resolved at first contact as the one whose `workspaceRoot` equals the seat's approved workspace |
| model per provider | `hosted pair --model <provider>=<model>` | hosted create (`ModelSelection.Model`) |

This config is not bus state. It lives per CLI home, like the pairing itself.

## Release and join rules after the flip (FR-002)

| Seat | Evidence or request | Result |
|---|---|---|
| hosted, redeemed | `absent` + `completed|abandoned` from the launcher | released |
| hosted, redeemed | the same evidence from another credential | refused, seat unchanged |
| hosted, unbound, placeholder proof | any operator stop | released (case 2) |
| hosted launch | join without an attach handle | refused |
| hosted launch | join with a valid handle | redeemed |
