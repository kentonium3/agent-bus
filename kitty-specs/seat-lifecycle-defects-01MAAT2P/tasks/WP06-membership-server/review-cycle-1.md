---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T03:30:22Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP06
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Round 1 of 2: REJECT. B2 on fresh requests passes.

**REJECT** — WP06 round 1, commit `1d09c6fc`. Fresh heartbeats and continuity rejoins satisfy B2. Successful retries can still return obsolete timers.

1. **Plausible — a lost-response retry returns the previous expiry.** If a heartbeat commits, its reply is lost, and timers change before the retry, the API returns the expiry saved in the receipt. Continuity-join recovery takes the same path. A pre-WP06 refresh receipt has no `expiry` at all, so the upgraded CLI rejects it as `response_invalid`. Return current project expiry on successful replay while preserving the saved session, incarnation, and lease deadline. [pipeline.go:369] · [retry.go:110] · [client.go:271]

2. **Plausible — the test deletion removes a credential-boundary assertion.** `TestPinnedReadKeepsContinuityBoundaries` no longer runs its “base on continuity intent” case. A waiting continuity intent persisted before D96 can still exist. If the `newest.Session == nil` guard regresses, a base-bearer pin can receive the fresh-intent policy response, and the remaining test stays green. Keep that negative case with a seeded pre-upgrade intent. The production guard is present. [pinned_read_test.go:263] · [join.go:172]

3. **Rare — a missing policy produces schema-invalid success.** When `Policies.Current` returns `found=false, err=nil`, refresh returns `ok` with only `session`. The existing membership fixture exercises this branch and checks the renewed lease. The required response schema also requires `expiry`. [sessions.go:296] · [sessions_test.go:286]

**B2 on fresh requests passed static review.** Both paths read the current governance revision for the authenticated session’s project. The owning test changes heartbeat and observation from `0/0` to `9/11` without acknowledgement and compares the full expiry on each response. The red log records both assertions failing independently. [policies.go:25] · [continuity_stale_test.go:138]

I found no new runtime bypass of the applicable approval, role, workspace, or bearer checks. Rejoin preserves a mismatched acknowledgement digest as stale. Status ordering and omission, read-only warning placement, fixed catalogue text, and notice deduplication match D98. The schema changes, seat-join response, regenerated pins, and measured cap increases also check out. `membership.Service.Current` remains a lean-audit note only.

I did not run `go test` in the read-only sandbox.

Orchestrator disposition: fix 1 (successful replay of session.refresh and the continuity join carries the CURRENT project expiry, keeping the saved session, incarnation and lease deadline; a pre-WP06 receipt with no expiry must not yield response_invalid), subject to the contract check; fix 2 (restore the base-bearer negative with a seeded pre-D96 continuity intent). Item 3 (rare): known limitation, not fixed.
