---
affected_files: []
cycle_number: 5
mission_slug: seat-entry-point-01MACZKV
reproduction_command:
reviewed_at: '2026-12-22T20:27:07Z'
reviewer_agent: claude:claude-sonnet-5-5:reviewer-renata
wp_id: WP05
---

# WP05 reopened — CI-faithful regression (lead ruling m-hyvm4zi38ahwpsn4q97898n8az, 2026-12-22)
hc-hosted-create-closed-control (slice 4, vectors/hosted.json) fails from 317dba71 onward and passes at WP05's base 5f17c7a7 (CI-faithful, 3 of 3 runs). Only the CLI --new subtests fail (codex clock-cli-new and release-cli-new). `agent-bus start --seat fixture-seat --new` on a closed hosted seat returns state_conflict (next step `agent-bus start --seat fixture-seat`) instead of could_not_check. CLI --resume and the HTTP new/resume steps pass.
Fix: Fable builds it, with this CLI step as the failing-first repro. reviewer-renata on Sonnet 5.5 confirms (budget fallback).
