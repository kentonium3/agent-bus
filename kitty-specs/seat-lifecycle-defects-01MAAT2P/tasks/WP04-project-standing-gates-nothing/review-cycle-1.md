---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command: spec-kitty agent tasks move-task WP04 --to approved --mission seat-lifecycle-defects-01MAAT2P --agent codex:gpt-6.2-astra:reviewer-renata
reviewed_at: '2026-12-21T03:19:11Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

Approved by codex:gpt-6.2-astra:reviewer-renata: approval:WP04

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Round 1: APPROVE. Implementer: Claude Opus 5.5 sub-agent.

**APPROVE** — WP04 round 1, commit `36e8d3bd`. I found no write or replay path where removing project acknowledgement also removed a grant, role, lease, or membership check.

| Check | Result |
|---|---|
| Authority | All six writes load grants from current effective policy on each request. Fresh calls and identical retries return `forbidden` after grant revocation or expiry of an allow exception. `work.defer` replay goes through the common grant check. Assignment still requires the current lead, and initial enrolment still requires acknowledgement of the current digest before minting a session. `internal/api/pipeline.go:304`, `:364` · `internal/api/retry.go:105` · `internal/messaging/work.go:62` · `internal/membership/acknowledge.go:93`, `:129`, `:162` |
| Program scope | Lane D alone refuses program send, reply, history, and saved send/reply receipts when the caller’s **program** acknowledgement is stale. The directive-digest check is independent of `requireStanding`. WP05 retains that check when combined with WP04. Lane D still has the old recipient eligibility check, which WP05 replaces. `internal/messaging/program_access.go:54`, `:87` · `internal/messaging/messages.go:332`, `:547`, `:607` · `internal/messaging/program_read.go:31` |
| Replay | A project-stale caller’s identical repeat returns the saved receipt with `replayed: true`. A changed body under the same key returns `retry_key_reused`. D96 explicitly requires an identical `work.defer` retry after cancellation to return the historical `pending` result. It does not reopen the work. `internal/api/retry.go:69`, `:108`, `:120` · `docs/design/slice-1-contracts/freeze.md:343` |
| Roster | A stale but otherwise eligible candidate gets one `acknowledgement_not_current` note. Current candidates omit `notes`, satisfying `minItems: 1` when present. Genuine exclusions remain effective. Eligible candidates retain their ordering by open work, idle time, then session ID. `internal/roster/eligibility.go:82` · `internal/roster/roster.go:51`, `:112`, `:165` · `docs/design/slice-1-contracts/schemas/common.schema.json:1414` |
| Test deletions | The three deleted gate tests pinned the old acknowledgement refusal, its precedence and side effects, or the requirement to wire the old gate. The deleted program row pinned the project-acknowledgement refusal. Grant, lease, membership, and program-acknowledgement negatives remain. `internal/messaging/program_access_test.go:63`, `:108`, `:111` · `internal/api/pipeline_test.go:523` · `internal/api/retry_test.go:289` |
| WP01 vector | `gov-stale-work-finish` assigns `example-work-ref` at step 0. The finish handler copies `target.WorkRef` into the reply, exactly as the contract specifies. The corrected expectation is right. `docs/design/slice-1-contracts/vectors/governance-republish.json:4963`, `:5419` · `internal/messaging/work.go:327` · `docs/design/slice-1-contracts/surfaces.md:1434` |

This was a read-only source review. I inspected the WP04/WP05 combination in source. The reported Go and vector results are the implementer’s evidence.

Follow-up: requireStanding is a no-op until WP05 removes its callers; delete it after consolidation.
