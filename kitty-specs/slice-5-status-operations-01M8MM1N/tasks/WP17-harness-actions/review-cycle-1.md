---
affected_files: []
cycle_number: 1
mission_slug: slice-5-status-operations-01M8MM1N
reproduction_command:
reviewed_at: '2026-11-29T23:27:27Z'
reviewer_agent: claude
wp_id: WP17
---

# WP17 review round 1 - REJECT (Claude Sonnet, 2026-11-29)

1. BLOCKER (workflow rule 2, unsanctioned out-of-map edits): internal/governance/shapes_test.go, internal/identity/shapes_test.go and internal/storage/families_test.go were edited in 895a0b4 with no sanction (rulings 23:07Z/23:08Z cover load/base.go, a minimal Load hunk, package.json, copy deletion, validate/coverage.go and shapetest only). Slice 2 is changing the governance and identity store schemas, so these files are a likely merge conflict.
   Fix: revert those three files exactly to cbd2396. Make shapetest keep working for a temp schema-only package with no package.json (the old tests build a temp dir with schemas/ and vectors/examples.json, no fixtures/ dir, no catalogue): use the base loader only when the package declares a base (package.json present), and otherwise keep the previous direct schema loading/compile path (walkJSON/compile + visitInstances over vectors/*.json). Then the three tests pass unchanged.

Checked and OK (no action): build, vet, tests for contract/contracttest/governance/identity/storage all pass; Load hunk is a rename (loadLocal) plus a small new Load; slice-5 package.json declares base and explicit extends_schemas (vector:1 only; base.go rejects other ids); base_test.go covers inherited redeclarations and slice-1-without-base. Re-verify after the fix: slice-1 and slice-5 validate 0 errors, deleted files exactly the copies, run/slice5.go matches surfaces.md incl. sha256_12, ago: uses the harness clock, no product code changed.
NOTE: frozen HTML vector can't express the bearer and bus-root exclusions its note mentions.
