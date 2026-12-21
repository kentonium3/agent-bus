---
affected_files: []
cycle_number: 1
mission_slug: seat-lifecycle-defects-01MAAT2P
reproduction_command:
reviewed_at: '2026-12-21T05:00:02Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP07
---

Reviewer: Codex gpt-6.2-astra (high), cross-vendor, 2026-12-20. Round 1 of 2: REJECT. B2 and D101 otherwise pass.

**REJECT** — WP07 round 1, commit `7faea44e`. The heartbeat and rejoin paths adopt the new timers, but replacing the poll worker changes delivery behavior within the same live binding.

1. **Likely — a timer publish repeats a pending program message.** The replacement poller starts with an empty `presented` map. If a program delivery is still pending after the provider saw it, the next poll sends the full event again. Every timer change can repeat it without any race or rejoin. Preserve the record of presented deliveries for the lifetime of the binding. [supervisor.go:739] · [poller.go:62] · [notify.go:54] · [one-event-per-delivery contract]
2. **Plausible — a timer publish can permanently lose a project wake’s `wake_notification` observation.** After the provider receives the hint, the supervisor marks the delivery as hinted. Timer replacement can then cancel the observation before the server records it. The next poll sees the pending delivery and filters out its ID. The provider already received this wake, but `last_notified_at` can remain stale indefinitely until another eligible wake occurs. Let an already-emitted hint finish reporting across a timer change. [notify.go:60] · [poller.go:94] · [poller.go:165] · [supervisor.go:733]

**B2 otherwise checks out.** Successful fresh and replayed replies use the same expiry handling. Startup refresh, adopted-session refresh, continuity rejoin, and the next heartbeat of a continuously live seat pick up the new values. The cache reads `data.expiry`. Equal timer values leave the workers running. The red evidence at `500aefdd` shows the old heartbeat firing at 6 seconds where the corrected test expects 9, and the first post-rejoin heartbeat arriving after 56 ms where the new cadence calls for about 300 ms. The corrected test also checks exact readiness times. Its `message.read` fake only waits for cancellation, so both delivery failures above escape it. [timers.go:144] · [supervisor.go:157] · [policycache.go:94] · [supervisor_test.go:1092]

**AD-9 and D101 pass static review.** A binding that ends before the first prompt is sent can defer that first prompt to the next binding. This is **rare and consistent with D101**. Deadlines and rejoins preserve an outstanding handle. Launch-bound sessions discard the enrolment nonce, reread the private challenge per binding, and use the current challenge when the original handle is answered. The launch test removed the superseded D93 expiry/re-prompt segment and retained the privacy, wrong-answer, authenticated-readiness, and consumed-handle replay checks. `TestContinuity` correctly dropped its fresh-prompt expectation. [supervisor.go:194] · [supervisor.go:672] · [launch_attach_test.go:160]

**T033 and scope pass.** Fresh `joined` continuity resumes immediately. The slice-1 attach prose delegates automatic resume to slice 4a, which retains the CLI acknowledgement wait for a replayed pre-D96 receipt. Both WP06 fixture files match byte-for-byte. All four WP08-owned files are untouched. [Slice-1 attach prose] · [slice-4a continuity contract]

This was a read-only review. I inspected the saved red output and did not rerun `go test`. Real-server readiness verification remains a post-consolidation check.

Orchestrator disposition: fix both. A timer change must keep the poll worker's per-binding state (the presented-delivery record and hinted IDs), and an already-emitted hint must finish its observation report. Prefer updating the interval of the running poller over replacing it. An out-of-map edit of WP08's poller.go is sanctioned (WP08 has not started and builds on WP07). Tests must use a message.read fake that returns a pending delivery across a timer change.
