---
affected_files: []
cycle_number: 1
mission_slug: slice-4b-seats-01M8TFHR
reproduction_command:
reviewed_at: '2026-12-02T11:46:45Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer
wp_id: WP04
---

REJECT

**BLOCKERS**

- **Likely · Readiness false green.** The server verifies the MAC against the nonce supplied by the reporter. It has no independent evidence that the channel issued or echoed that nonce. The API test demonstrates the failure directly: it chooses a constant nonce, posts the report without a channel exchange, and observes a `ready` seat. Bind settlement to independently verified challenge state for the current launch and session. The fixed-nonce case must leave the owner receipt `busy`. `internal/membership/seat_evidence.go:215`, `internal/api/seat_lifecycle_test.go:673`, `internal/api/seat_lifecycle_test.go:691`
- **Likely · Continuity guard bypass.** Ordinary rejoin skips workspace validation whenever the gone session retains its seat. A caller can submit an unmapped `workspace_ref` and revive under unchanged policy. Validate every supplied reference as frozen in D25. A reconnect that needs no workspace lookup can omit the reference. `internal/membership/join.go:440`, `docs/design/slice-1-contracts/freeze.md:266`

**NOTES**

- **Plausible · In-flight wake race.** Assignment checks the hold inside the write that creates the delivery. Wake checks it after reading preferences, but the MCP writer can block after that check. A pause can therefore commit before the hint reaches stdout. The existing test covers a pause before the hold read returns. `internal/roster/eligibility.go:69`, `internal/messaging/work.go:88`, `internal/wake/poller.go:88`, `internal/wake/mcp.go:76`
- **Plausible · Replay contract conflict.** A recovering `--attempt` that waits through settlement replaces the historical seat with the current seat and removes `seat_state_changed`. The frozen `start-attempt` vector expects that rendering, while the frozen prose requires the historical result and current view. The lead should resolve which representation callers can rely on. `internal/cli/seat_attempt.go:343`, `docs/design/slice-4-contracts/vectors/cli-start.json:2079`, `docs/design/slice-4-contracts/surfaces.md:51`
- The vector edits are justified by the GET method and request-target limit, resolved CLI help, original keyed request body, and frozen approval command. The readiness false green is independently demonstrated by the API fixture. `docs/design/slice-4-contracts/vectors/seat-pipeline.json:619`, `docs/design/slice-4-contracts/vectors/seat-ready.json:347`, `docs/design/slice-4-contracts/vectors/seat.json:669`
- Static review found explicit private-socket selection for dispatch and control, with no operator authority added to child arguments or the session by this diff. Reviewed `fbe6453..58608a80`. Test results are the orchestrator’s r3 evidence. `internal/launcher/backend.go:105`, `internal/launcher/child.go:120`

**REDUCTIONS**

- **Plausible · Fixture drift.** The continuity fixture rebuilds the production profile title, hash input, and directory name. Share the path derivation so a launcher naming change cannot silently provision the wrong fixture profile. `internal/contracttest/run/terminal.go:621`