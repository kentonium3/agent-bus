# Decision Moment `01M8SBJ5SZ2J4MAV11CEFPH1DS`

- **Mission:** `slice-6b-service-01M8SBHG`
- **Origin flow:** `specify`
- **Slot key:** `specify.service.backends`
- **Input key:** `service_backends`
- **Status:** `resolved`
- **Created:** `2026-12-01T17:48:40.639617+00:00`
- **Resolved:** `2026-12-01T17:48:42.025396+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

Which service manager runs the controller on each OS, and with what restart policy?

## Options

_(none)_

## Final answer

Lead rulings E2 and E6 (binding): Linux systemd --user (Restart=on-failure, RestartSec=5, RestartPreventExitStatus=2, a StartLimit rate limit, UMask=0077, daemon-reload after writing); macOS a launchd LaunchAgent (KeepAlive SuccessfulExit=false, ThrottleInterval as the rate limit); Windows a per-user Scheduled Task from task XML (LogonTrigger for the current user, run only when logged on, no stored password, no admin, RestartOnFailure with interval and count), never a Windows service. One unit per bus root, named agent-bus-controller-<sha12 of the bus root>, running <install-root>/current/agent-bus controller run --root <bus> without PATH or daemonizing, owner-only umask or equivalent; tests use a test-only prefix.

## Rationale

_(none)_

## Change log

- `2026-12-01T17:48:40.639617+00:00` - opened
- `2026-12-01T17:48:42.025396+00:00` - resolved (final_answer="Lead rulings E2 and E6 (binding): Linux systemd --user (Restart=on-failure, RestartSec=5, RestartPreventExitStatus=2, a StartLimit rate limit, UMask=0077, daemon-reload after writing); macOS a launchd LaunchAgent (KeepAlive SuccessfulExit=false, ThrottleInterval as the rate limit); Windows a per-user Scheduled Task from task XML (LogonTrigger for the current user, run only when logged on, no stored password, no admin, RestartOnFailure with interval and count), never a Windows service. One unit per bus root, named agent-bus-controller-<sha12 of the bus root>, running <install-root>/current/agent-bus controller run --root <bus> without PATH or daemonizing, owner-only umask or equivalent; tests use a test-only prefix.")
