---
affected_files: []
cycle_number: 1
mission_slug: ci-throughput-01MAJ615
reproduction_command:
reviewed_at: '2026-12-24T05:44:33Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP06
---

# WP06 review, round 1: request changes

Reviewer: Opus 5.6 (claude-opus-5-6). Author: Sonnet 5.6. Commit reviewed: 8b8418c7. No row claims "proven" against the receipts.

**Blocker B1 (SC-005).** The spec asks for two separate controls on the narrow fixture: a full-run trigger, and a disabled selection. The Selection row covers both, but the shipping verdict and the SC-005 row list only the trigger. Split the row and list "selection disabled on the narrow fixture" in both tables.

**Notes to handle**
1. Probes A1, A2 and B: tested and base SHAs can be recovered. B: tested e3fe081 on base d72f2455 (reducer logs). A1: 4e13d12b, A2: 209363fa, both on d72f2455; label these "from the PR record".
2. Add b1second as cancellation evidence for running rows: all 19 CI names present, 16 cancelled, 3 failed, none green or skipped.
3. Add one line for C-003, the before/after comparison: main run 51478438246 against plain. All 16 native rows keep every step with the same outcome and gain only guard and verdict.
4. RequiredNamesCheck must count raw check runs. The script puts jobs in a dictionary first, so a duplicate disappears. Check 20 names, not 19.
5. MainOverlapCheck must also compare distinct tips and complete job lists.
6. State whether a finished red main run counts for the merge gate.
7. Say why C4 is left out of the "12 finished runs", or make it 13.
8. The local shard was compared from its log; say so.
