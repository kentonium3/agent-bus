---
affected_files: []
cycle_number: 3
mission_slug: agent-names-seat-limits-01MAV0GT
reproduction_command:
reviewed_at: '2026-12-27T09:28:59Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP02
---

# WP02: class N must also cover slice 6 (2026-12-27, orchestrator)

Class N in cd199783 is correct for the 13 slice-1 and slice-5 vectors. It misses slice 6. G1 never ran slice 6: its vectorgate drives the user service manager, so it runs only in CI. When the format-8 mission landed (462ef1a2), it amended 13 slice-6 vector files (about 440 lines: `store_format`, `target_format`, the migrate step list and `store_stamp` expectations). Format 9 needs the same.

## Sites at cd199783 (literal 8 in docs/design/slice-6-contracts/vectors/)
- `"store_format": 8` 295, `"target_format": 8` 89, `"format": 8` 39, and the single `binary_format`, `to_version`, `to`, `generation` and `value` sites;
- 12 files: install-apply, install-failures, install-machine, install-plan, install-register, install-remove, install-rollback, install-service, install-status and others; list them from `git show 462ef1a2 --stat -- docs/design/slice-6-contracts/`;
- install-apply.json's `controller migrate` step: `to_version` 8, six steps ending `format-8`. Append `format-9`, and keep its ignore pattern for generations.

## What to do
1. Extend class N in amendd135 to slice 6. Use the 462ef1a2 diff as the map: every site it raised from 7 to 8 that means "the current store format" is raised to 9. A literal 8 that is not a store format stays as it is (check `generation: 8` and `value: 8` before you touch them). Print the slice-6 count per key.
2. `-check` from 20294c06 still exits 0, classes A to N, and nothing outside class N moves.
3. Run contract-test validate for slice 6, the gates package and one untagged `go test ./...`.
4. Do NOT run the slice-6 vectorgate: it drives the user systemd manager on this host, which carries the live bus. CI is the real-binary check, and the orchestrator arranges it.
5. Also update the stale titles and notes you mentioned ("format 1 to 8", "refuse a format-9 store") where they now describe the wrong format. That is wording only, and still class N.
