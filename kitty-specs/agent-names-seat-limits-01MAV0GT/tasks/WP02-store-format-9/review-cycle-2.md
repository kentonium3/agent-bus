---
affected_files: []
cycle_number: 2
mission_slug: agent-names-seat-limits-01MAV0GT
reproduction_command:
reviewed_at: '2026-12-27T09:18:18Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP02
---

# WP02: reopened after gate G1 (2026-12-27)

G1 (the format-9 vectorgate on c92b1892, slice 5 in full and slice 1 as 8 namespace shards) found 13 frozen migration vectors that still expect format 8 as the newest format. Lead ruling m-cjz7xtvu4aelukce9sq40l5wd6 approves **class N** in D135, applied by the amendment script with per-class counts and a `-check` reproduction, as for classes A to M.

## Failing vectors (G1 output)
- `docs/design/slice-1-contracts/vectors/store-migrate.json`: st-migrate-slice1 (step 2, steps 7 vs 8), st-migrate-format-2 (step 2, 6 vs 7), st-migrate-format-4-acknowledgements (step 7, 5 vs 6), st-migrate-format-5 (step 11, 4 vs 5), st-migrate-format-5-rollback (step 8, 4 vs 5), st-migrate-legacy-approval (step 4, 6 vs 7), st-migrate-scoped-approval (step 8, 6 vs 7), st-migrate-corrupt-identity-rollback (step 18, 6 vs 7).
- `docs/design/slice-5-contracts/vectors/migrate-report.json`: mig-plan-format-1 (step 5, 7 vs 8), mig-plan-format-2 (step 5, 6 vs 7), mig-journal-applied (step 3, 6 vs 7).
- `docs/design/slice-1-contracts/vectors/store-reopen.json`: st-newer-format-3 (step 5, a string differs, len 18 vs 14), st-format-4-binary-refuses-format-5 (step 1, store record member `format_version` differs).

## What to do
1. Add class N to `internal/contracttest/amendd135/`. For each of those sites:
   - append the `format-9` step object (from 8, to 9, name `format-9`, with generations following the step before it);
   - raise `to_version` from 8 to 9;
   - shift the generations that follow in the same vector by one, where a later step asserts them;
   - handle the two store-reopen sites as their failures show.
   Follow how the external-signals mission amended these vectors for format 8 (commit 462ef1a2).
2. Running `-check` from the base 20294c06 must reproduce the whole vector diff, classes A to N. Every byte of difference from c92b1892 must be class N. Print the class N count.
3. D135: add class N with its counts. In `frozen_fields_test.go`, add the class N allowance, following the existing format-step helpers (`applyFrozenCurrentFormat` and its neighbours). Regenerate any pin that moves through its update flag only.
4. Run, and pass: contract-test validate for slices 1 and 5; the gates package; and the real-binary vectorgate for exactly those 13 vectors (`contract-test run --only <ids>` with the candidate built from your tree, or the G1 script). Also run one untagged `go test ./...`.
5. Nothing else in those 13 vectors may move.

The re-review covers only this delta and checks that nothing else in the 13 vectors changed.
