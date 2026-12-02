# Decision Moment `01M8SBJH48E0CP0CPBCPYJXQ5G`

- **Mission:** `slice-6b-service-01M8SBHG`
- **Origin flow:** `specify`
- **Slot key:** `specify.linux.linger`
- **Input key:** `linger`
- **Status:** `resolved`
- **Created:** `2026-12-01T17:48:52.232690+00:00`
- **Resolved:** `2026-12-01T17:48:53.880257+00:00`
- **Opened by:** `cli`
- **Other answer:** `false`

## Question

How does install treat systemd user lingering?

## Options

_(none)_

## Final answer

Lead ruling E3 (binding): on Linux, install status reports whether linger is enabled for the user, with the exact command loginctl enable-linger <user>. Install never enables linger itself.

## Rationale

_(none)_

## Change log

- `2026-12-01T17:48:52.232690+00:00` - opened
- `2026-12-01T17:48:53.880257+00:00` - resolved (final_answer="Lead ruling E3 (binding): on Linux, install status reports whether linger is enabled for the user, with the exact command loginctl enable-linger <user>. Install never enables linger itself.")
