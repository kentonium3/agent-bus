# Research: Go status line

## R-1 Lease renewal on reads
- **Decision**: a new `PureRead` GET operation, `wake.self`.
- **Rationale**: a GET under a session bearer renews the lease at authorization (internal/api/pipeline.go:94 and :305). `op.Policy.Renew` applies only to POSTs (pipeline.go:378-381). `Op.PureRead` skips renewal and keeps the transaction read-only (op.go:100). `seat.status` is the precedent (membership/seats.go:50). The frozen rule is in slice-1 surfaces.md:402-412.
- **Alternatives considered**:
  - An operator-bearer `wake.status --session`: seats hold no operator bearer.
  - A no-renew flag on `wake.status`: it changes a frozen operation.
  - Local state only: it cannot show presence or readiness, and it shows a dead seat as joined.

## R-2 Claude Code status-line cadence (official docs, fetched 2026-12-20)
- **Decision**: recommend no `refreshInterval`. State the load as about one request per assistant message per joined seat, debounced at 300 ms, plus occasional runs on rate-limit or cache-expiry events even when idle (corrected 2026-12-20, post-plan round 2).
- **Rationale**: Claude Code runs the command once at session start or resume. After that it runs on events (a new assistant message, `/compact`, a permission-mode change, a vim-mode toggle, a settings change, rate-limit or cache expiry), debounced at 300 ms. `refreshInterval` is optional with a minimum of 1 s. A new trigger cancels the run in flight, and output is shown only on exit 0. Sources: code.claude.com/docs/en/statusline and /sessions.
- **Alternatives considered**: a periodic refresh. Rejected by default because it adds load, although an operator may still set one; the load rises by 1/N per second.

## R-3 Conversation mapping
- **Decision**: Claude's `session_id` is the conversation ref.
- **Rationale**: launched sessions pass the conversation as `--session-id` (internal/launcher/child.go:284-291; `agent-bus start` and `launch print`). The docs say `session_id` is "stable for the lifetime of a session and unique per session". Resume keeps it; fork and `/branch` give a new id.
- **Alternatives considered**: matching on `transcript_path` or `cwd`. Rejected: both are ambiguous and add nothing for launched sessions.

## R-4 Bounded network time
- **Decision**: one `callTarget` with a 2 s target timeout and no rotation retry. `RootReady` is the precedent (internal/cli/ready.go:24).
- **Rationale**: the generic path uses the configured timeout (default 30 s), and `callWithRotation` may retry on `unauthenticated`, which doubles the time. A dial failure maps to `bus_unreachable` (transport.go:185-205). Context cancellation maps to `interrupted`, which the line also shows as "bus unreachable".
- **Alternatives considered**: a context deadline only. Rejected, because it surfaces as `interrupted` and leaves dial and read deadlines at 30 s.

## R-5 Expired lease in a read-only transaction
- **Decision**: verify with a test that `wake.self` past the deadline returns `session_expired` without writing, and that the sweep still lapses the session at the original deadline.
- **Rationale**: the gate commits the lease transition when it finds a passed lease on a writable transaction. It checks `tx.Writable()` (membership/sessions.go:205-226), and `seat.status` already runs this path as a `PureRead`.
- **Alternatives considered**: none. If the test fails, the gate gets a read-only branch, which is in scope for IC-01.

## Post-plan review correction (2026-12-20)
- **R-4 revised**: use both. A child `context.WithTimeout(2 s)` bounds the whole call, and the 2 s target timeout bounds each phase. `RootReady` does both (ready.go:24-29). With the target timeout alone, a handshake finishing near 2 s followed by a silent server takes about 3.9 s (Sonnet trace of transport.go). Context cancellation surfaces as `interrupted` before the write and `bus_unreachable` after it; both render as "bus unreachable".
- **R-5 confirmed**: the Sonnet experiment on `seat.status`, a session-bearer PureRead, returned 401 `session_expired` past the deadline with the store generation unchanged.
- **R-6 write boundary**: request-wide authentication bookkeeping (pipeline.go:155) and telemetry (observe.go:14) apply to every request, this one included. The no-write rule covers session, lease and client-visible state (lead's brief, scoped 2026-12-20).
- **R-7 unknown-bearer back-off** (lead, 2026-12-20): after a store reset, each run with an unknown bearer counts toward the loopback lockout. A local 5-minute back-off after the first `unauthenticated` reply limits the status line to one failure, so it cannot bring the lockout of the wake listener or a manual rejoin forward. The marker is keyed by session ID, so a rejoin clears it. Alternatives considered: no back-off was rejected, because it could cause the lockout. Backing off on `session_expired` or `not_member` was rejected too: a known bearer is exempt from lockout, and those answers are still honest.
