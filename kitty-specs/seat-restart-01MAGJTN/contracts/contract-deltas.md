# Contract deltas: Seat restart and adoption (revised after post-plan round 1)

Every changed surface, with its contract artifacts (charter P2, C-004). Freeze row D121 is allocated to this mission by the lead (m-owu6rqkhok1y6aye9a1hitnn0i, 2026-12-23) and covers the restart surfaces CD-1 to CD-7. Schema paths are under `docs/design/slice-4-contracts/` unless named otherwise.

## Restart (IC-01; ships first)

| ID | Surface | Change | Artifacts |
|---|---|---|---|
| CD-1 | `start --seat` decision (CLI) | The auto-stop also covers a bound session that is idle or working, when two probes read absent, the dispatch is completed and the pins match (AD-2). Live → `already_running`; unknown → `could_not_check`, unchanged. The CLI follows the server's `disposition` and no longer computes the window (AD-6). | `entry-restart` case `killed-lease-live` (asserts the same delivery still leased); existing `cli-start.json` vectors unchanged |
| CD-2 | `session.stop` release (server) | With absent evidence: apply due transitions, make a live session away through `lapse`, leave away, gone and retired as they are, and keep the fences. The seat goes vacant and keeps its conversation and `session.seat` (AD-3). | `entry-restart` `killed-lease-live`; a slice-1 lease vector asserting away, not gone, with claims held |
| CD-3 | `seat.start` reply (server, HTTP and CLI) | Gains `disposition` ∈ {`resume`, `fresh`, `recover`} with the exact next step. B's refusals pass through: `not_member` + `session_retired`, and `unauthenticated` for a revoked base (AD-6, AD-7). | `schemas/http/seat.start.response.schema.json` and `schemas/cli/seat.start.response.schema.json` add `disposition` and `not_member`; catalogue next steps; `entry-restart` cases `away`, `within-window`, `past-window`, `removed`, `revoked`, `stale-pins` |
| CD-4 | `seat.configure` `expected_conversation` | Optional request field. When present, the server refuses `state_conflict` unless the seat still records that conversation, in the same transaction (AD-7). | `seat.configure` request schema; `entry-restart` `fresh-no-overwrite` |
| CD-5 | Attach on a resume launch (wake) | With `--launch-id` on a resume launch, the launch-bound `session.join` is sent before any other authenticated call (AD-5). An ordinary reconnect is unchanged. | slice-1 `cli-attach.json` vector `attach-resume-launch-first`; existing `attach-restart-expired` unchanged |
| CD-6 | `entry-mode` | Un-parked. The removed case is split into confirmed removal (`fresh`) and unknown history (refuse with a next step). | vector edit; delete the exemption in `gates/move_test.go` |
| CD-7 | Runner | `TestSeatRestartUsesMissionB` is added. `entry-restart` is set to `ci: true`, with its attended-adoption case moved to a parked vector under agent-bus#338. | `internal/contracttest/run/seat_entry.go`; gates |

## Adoption: deferred to agent-bus#338

CD-8 to CD-12 (as of round 1) are removed from D121's scope (lead ruling m-kb1rtrgku9000s60w5rmab65w9, 2026-12-23). The `entry-live-adoption` vector stays parked, and the attended-adoption case moved out of `entry-restart` is parked with it, under agent-bus#338. Freeze row D121 covers CD-1 to CD-7 only.

## Amendments, 2026-12-23 (lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis fe03f994)

- CD-2: the away release applies only to a `session.stop` that carries `release: "restart"` (a new optional request member, frozen under D121). A stop without it is unchanged (U1).
- CD-3: `disposition` is on every OK `seat.start` reply (`resume` or `fresh`), and as `refusal_data.disposition` on the fresh-eligible resume refusal (`fresh`) and the revoked-base refusal (`recover`). No other refusal carries it. The new reasons are in the slice-1 `common.schema.json` reason enum (I1, U2).
