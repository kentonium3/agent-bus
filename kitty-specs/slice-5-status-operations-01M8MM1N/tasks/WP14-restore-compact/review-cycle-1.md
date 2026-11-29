---
affected_files: []
cycle_number: 1
mission_slug: slice-5-status-operations-01M8MM1N
reproduction_command:
reviewed_at: '2026-11-29T23:42:10Z'
reviewer_agent: claude
wp_id: WP14
---

# WP14 review round 1: REJECTED (orchestrator decision folding the Sonnet review plus the Codex gpt-6.2-astra review, 2026-11-29)

Blockers (fix all three in round 2):

R1-1. A corrupt live store.db blocks restore. Restore currently fails at the pre-restore inspect when the live store can't be opened, which defeats its main disaster-recovery use. Fix: if the live store can't be read, fall back to the file's sha256 with generation 0 for the pre-restore record, and continue (all open work is stalled anyway, by rule). Test: a corrupt live store.db is restored successfully.

R1-2 (astra 1). The post-reset digest isn't bound to the file that was reset. restore.go:149 closes the reset store, and :158 reopens store.db.candidate by name and trusts the digest from that reopen. Fix: compute the expected post-reset digest from the handle or file that underwent the reset (e.g. ContentDigest or the file hash taken before close, through the same handle), then verify the bytes you publish against it. Test: substituting the candidate between reset and publish is refused.

R1-3 (astra 5). Windows replace durability. internal/platform/atomic_windows.go's fallback on a sharing or access error can return success from Root.Rename without a write-through or flush barrier. Restore reports durable publication on that return, and a power-loss rollback could bring back pre-reset authority. Fix, as a SANCTIONED OUT-OF-MAP EDIT of atomic_windows.go: the fallback must not report success without a durability barrier. Either retry MoveFileEx with MOVEFILE_REPLACE_EXISTING|MOVEFILE_WRITE_THROUGH a bounded number of times and then fail, or flush equivalently. Keep the slice-1 reader-sharing behaviour (FILE_SHARE_DELETE readers) and its tests green; add a test of the fallback outcome. Commit line: "Sanctioned out-of-map edit: platform/atomic_windows.go fallback requires a durability barrier (astra WP14 finding 5); orchestrator ruling."

Notes (no change needed in WP14): compact maps an unsafe root to internal_error; replacement reads the whole db into memory; the reused-holder test relies on fresh session ids (astra 6); the recovery window between db replace and bearer replace is documented (astra 7); the 114-line reader is justified (astra 8).

Routed to WP13, not WP14: astra 2 (identity reset key/ID mismatch), 3 (re-alert of deliveries already stalled to the new lead), 4 (retained issuance replay across an operator reset), plus the TO-CONFIRM list.
