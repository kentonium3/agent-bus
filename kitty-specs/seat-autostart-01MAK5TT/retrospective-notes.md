# Seat autostart: retrospective notes

These notes sit beside the generated `retrospective.yaml`, which has no way to record a human finding. Recorded 2026-12-24 at the lead's direction (ruling m-xowozv9o1owh4a91oyz20y0583).

## Planning lesson: lanes sharing a budget table should depend on each other

Every work package changed the exact size-budget table in `internal/buildgate/gates_test.go`. WP04 was planned as an independent lane, lane-d, beside the chain lane-a → lane-b → lane-c → lane-e. Consolidation merges each lane separately, in the order a, d, b, c, e. So every lane after lane-d was refused as stale on that one file.

- **Cost:** four reopen-and-incorporate rounds (WP04, WP02, WP03, WP05) and five consolidate runs, each followed by a narrow merge-only review.
- **Second failure:** a hand merge made before the WP05 claim, which the claim's own self-heal error had asked for, left the table's final content authored by no work package. Consolidation then refused with "belongs to NO approved WP". The fix was a comment-only edit inside WP05 (open-kitty/spec-kitty#8511 route).
- **For next time:** when lanes will touch a shared exact table, such as size budgets or a command catalogue, make the lanes depend on each other in `tasks.md`, or give the table to a single work package. Upstream references: open-kitty/spec-kitty#7880 (stale-lane cascade) and open-kitty/spec-kitty#8511 (un-attributable content).

## Other process notes

- **WP04 `--force` count:** the generated record counts 3 forced moves on WP04. Two are the forced rewinds in the REVIEW_NOT_INDEPENDENT registry workaround, where WP04 was first claimed with a bare `--agent claude`; the issue is filed as open-kitty/spec-kitty#8513. Every approval was unforced.
- **Identity:** pass the full `--agent tool:model:profile` on every claim and on every first `for_review`.
- **Reviewer models:**
  - Fable 5.2 built the work packages.
  - Opus 5.5 reviewed each one.
  - Sonnet 5.5 reviewed the merge-only rounds, whose merges Opus made, so no model reviewed its own work.
  - Codex was used for the post-plan review and the post-merge review.
