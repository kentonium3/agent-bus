# Data model: Lockout key and renewal hardening

## identity/lockouts (format version 1, unchanged shape)
- Key: one string part = hex sha256 of `<peer subject hash> + "/" + <route class>` (was: the peer subject hash).
- Record: `schema_version`, `failures` (0..5), `window_start`, `until` (nullable). Unchanged.
- Transitions: failure in window → failures+1; 5th → until = now+15m; locked → `busy` for every presentation on the class's routes until `until`; accepted-kind success with failures stored and not locked → record deleted (durable even if the request is refused).

## Route class (derived, not stored)
| Route accepted bearers | Class |
|---|---|
| Operator only | operator |
| Base and/or Session only | agent |
| Operator plus Base or Session | shared |
| Registration only | registration |

## identity/credential_by_hash (schema unchanged)
- Before: one entry per credential (its current hash).
- After: the current hash points at the credential; each predecessor hash (renewed away after this release) points at the fixed marker `c-retiredcredentialmarker000`, which resolves to no credential. Any index hit that does not resolve to a usable credential is known, never valid, never counted.

## Peer subject hash (unchanged)
- hex sha256 of the peer address (IPv4, or IPv6 masked to /64), as computed in `internal/api/lockout.go`.
