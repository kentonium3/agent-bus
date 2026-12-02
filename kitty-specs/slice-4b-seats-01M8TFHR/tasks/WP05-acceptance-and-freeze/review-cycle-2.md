---
affected_files: []
cycle_number: 2
mission_slug: slice-4b-seats-01M8TFHR
reproduction_command:
reviewed_at: '2026-12-02T15:05:07Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer
wp_id: WP05
---

FR-005	fail	manual_inspection	sr-unchanged, sr-negative-wake and sr-stale-wake cover readable evidence. internal/membership/seats.go:111 propagates readiness read errors. CLI start exits on the GET at internal/cli/seat_attempt.go:148 before the could_not_check branch at internal/membership/seat_start.go:179.
FR-006	fail	manual_inspection	start-attempt and accept-waiting-cli-stop constrain owner replay. sr-unchanged replays immediately. internal/membership/seat_start.go:236 returns historical data and current=null when state, epoch and launch ID match, even after a negative readiness update at internal/status/observations.go:206.
FR-013	fail	manual_inspection	start-workspace-unset misses concurrent approval. internal/cli/seat_attempt.go:162 skips preflight, internal/membership/seat_start.go:112 reserves, and internal/cli/seat_attempt.go:252 refuses dispatch. Native evidence does not establish the tmux 3.2 floor at internal/launcher/backend.go:26.
