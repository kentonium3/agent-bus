---
affected_files: []
cycle_number: 1
mission_slug: commitments-01MAB60T
reproduction_command:
reviewed_at: '2026-12-21T05:14:54Z'
reviewer_agent: codex
wp_id: WP01
---

# WP01 review feedback, cycle 1 (Codex gpt-6.1-sol, 2026-12-21, read-only)

## Blocking
1. (plausible) T006 requires `program.status` to be read as both member AND operator while floors are present. docs/design/slice-1-contracts/vectors/program.json (~:1790) reads it only as `worker`. Add an operator `program.status` step while floors are set, asserting both floor values and the configured digest, with a risk note. Re-run the program-floors vector and the slice-1 all-ci vectorgate; update frozen pins only if the tool requires it.

## Non-blocking (document, don't build; C-006)
2. (rare) Stored floors don't enforce non-emptiness: internal/governance/shapes.go:96 and internal/storage/migrate/frozen.go:110 accept `{}`; only the configure request refuses it. A hand-corrupted record with `floors: {}` would pass reopen validation but project schema-invalid status. Add a one-sentence known-limitation note (in the D95 freeze clause or data-model notes, wherever the mission keeps such notes) instead of new validation.

Everything else passed: T001–T005, T007, the cap deltas (contract +12, storage +3, governance +11) and the out-of-map edits (api.go, tools.go) are justified.
