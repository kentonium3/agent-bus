---
affected_files: []
cycle_number: 2
mission_slug: slice-4b-seats-01M8TFHR
reproduction_command:
reviewed_at: '2026-12-02T12:45:02Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer
wp_id: WP04
---

REJECT

**BLOCKERS**

- **Likely when another clone is already mapped.** Seated attach can fail to revive after lease expiry. Its ordinary rejoin always sends the current clone’s `workspace_ref`, which D25 correctly rejects if unmapped. The passing API test deletes that field, a request the real client cannot produce. Omit the reference on authenticated seated reconnect and exercise that path through `AttachRejoin`. `internal/cli/join.go:121`, `internal/wake/supervisor.go:129`, `internal/api/seat_lifecycle_test.go:577`
- **Plausible · False readiness after reopen.** A pre-change format-3 reservation can retain a fresh `ready` observation accepted under the old nonce rule. Settlement checks for a stored challenge, but seat status, roster, and assignment still trust that observation until it expires. Apply the challenge check to those consumers and test reopening a bound seat with fresh legacy evidence. `internal/membership/seat_start.go:184`, `internal/membership/seats.go:110`, `internal/roster/eligibility.go:33`

**NOTES**

- **Plausible.** A failed challenge fetch can leave attach heartbeating indefinitely without another confirmation attempt. The failure returns an empty nonce, which cannot trigger the expiry check. Propagate the refusal or schedule a retry. `internal/wake/confirm.go:51`, `internal/wake/supervisor.go:647`