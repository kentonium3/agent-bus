---
affected_files: []
cycle_number: 2
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T11:22:42Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP05
---

# WP05 review round 2: one last test-only fix

Reviewer: Codex (gpt-6.2-astra, high effort), on 9126f428. No product defect; the lead's four points hold; the late "sent" write is a test race only. Ruling (lead, 2026-12-22, m-fbexej3c3qd5i8sdgn9k2754g8): fix the five items below, checked by the orchestrator with no third Codex round. The whole-diff review covers the final fix. Full report with line numbers: /tmp/claude-1000/s/684577636742/scratchpad/revwp05b-out.md

## Fix, nothing else

1. **Cancelled poll can still reach the server** (item 6, cancellation). After passing a before-handler gate, check `r.Context().Err()` and drop the request before the handler runs. `attach_acceptance_test.go:187,321`
2. **Role selection can run out of reads** (item 6). Count the eight reads from the recorded selection request, not from a count taken before it is sent. Still check that every read before it is pinned to A or is the first unpinned one. `attach_acceptance_test.go:1227-1265`
3. **Client timeout** (item 6). Thirty seconds can run out across several slow steps. Raise it well above the sum of the waits a gate can be held for, for example 120 seconds. `attach_wait_acceptance_test.go:87`
4. **Journal reads on Windows** ("Late sent write", last paragraph). Read mutable journal and store files with `platform.ReadFile`, including in the secret scan. `attach_wait_acceptance_test.go:176,569,624`
5. **Failure messages that print unchecked values** (item 1). In the `end()` callbacks, the held-poll mismatch and the shared MCP error, check for secrets first or leave the raw value out. Keep planted and removed secrets known to the scan for the fixture's lifetime. `attach_wait_acceptance_test.go:169,654,723,1040,1084,1760`; `attach_acceptance_test.go:728`

## Left as they are, agreed by the lead

Each can only miss a product bug, and only if the machine pauses at the same moment. None can fail wrongly.

- Item 3: the one-second pick-up check logs, and doesn't fail, when the machine was too slow to measure it.
- Item 4: the uncertain-replay test could miss a repeated notice if attach never saw the lock held.
- Item 7: a bus request in the last few milliseconds before the save isn't counted. WP04's tests check for zero requests in virtual time.
