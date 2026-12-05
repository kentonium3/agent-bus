---
affected_files: []
cycle_number: 1
mission_slug: slice-4e2a-hosted-lifecycle-01M919WP
reproduction_command:
reviewed_at: '2026-12-05T04:11:44Z'
reviewer_agent: claude:claude-sonnet-5-5:reviewer-renata
wp_id: WP04
---

WP04 review round 1 (Claude Sonnet 5.5, reviewer-renata): APPROVE WITH NOTES. A small pass was ruled by the lead on 2026-12-05 at 04:11Z.
1. Coverage map, D66 cells: add a challenge-absent assertion on the status body in TestSeatLifecycleReopensAndFences (internal/api/seat_lifecycle_test.go, authorized out-of-map). Mark the snapshot and evidence cells "—" unless that test reads them. The map must never claim more than its tests check.
2. Drop RequestLog() from the cli attach scan (it holds counters only). The map cell becomes "counters only".
3. T019: assert exact refusal reasons. Add a discriminating control: the same confirm and readiness against the tagged controller on a COPY of the store. If the tagged result is the same refusal, add known-limit 14: T019's confirm and readiness checks prove refusal, not that it comes from the build; the unknown_member mint and redeem checks are the discriminating ones.
4. Known-limit 15: the seeded reservation shape may drift from the product's.
5. Isolation gate: fail if internal/cli or internal/membership is never listed.
6. Known-limit 16: the blocked-reply deadline test has no lower bound.
Lean cuts: one plant emitter per stream instead of 4x8; plant once per secret, not on every assertHostedAttachFiles call.
