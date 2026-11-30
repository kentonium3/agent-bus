---
affected_files: []
cycle_number: 1
mission_slug: slice-2-join-governance-01M8MKZH
reproduction_command: spec-kitty agent tasks move-task WP08 --to approved --mission slice-2-join-governance-01M8MKZH --agent claude:sonnet:reviewer
reviewed_at: '2026-11-30T00:51:33Z'
reviewer_agent: claude:sonnet:reviewer
wp_id: WP08
---

Approved by claude:sonnet:reviewer: approval:WP08

## Addendum 2026-11-30 (orchestrator, per lead ruling discussion-2679d985, 00:57Z): known interim red

Approved with one known interim red, accepted by the lead: in WP08's lane, `internal/e2e` `TestFirstIntegratedPath` fails (`message.send` returns `internal_error`), because WP08's new `Standing` and `Selections` dependencies are not wired until WP09 edits `internal/api/wire.go`. WP08 fails CLOSED when `Standing` is nil, which is intended; failing open would skip the acknowledgement gate. The test passes on the pre-WP08 base.

Closed by WP09 (depends on WP08). Its criteria: wire `SetStanding`, `roster.Deps.Standing` and `Selections`, with `TestFirstIntegratedPath` green; check standing BEFORE the saved-result callback `replayBegin`, with a test proving a receipt replay cannot bypass the gate. The closing gate is consolidation's full-suite run on the merged mission.
