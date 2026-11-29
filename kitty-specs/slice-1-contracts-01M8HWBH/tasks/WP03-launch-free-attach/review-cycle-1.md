---
affected_files: []
cycle_number: 1
mission_slug: slice-1-contracts-01M8HWBH
reproduction_command:
reviewed_at: '2026-11-28T22:05:51Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP03
---

1. BLOCKER - docs/design/slice-1-contracts/vectors/cli-attach.json, vector `attach-readiness-timing` (about lines 3782-4640; steps 3-4 `governance/plan` and `governance/publish` with `expected_revision` 1, then a revision 2 expectation near line 4126). The vector still depends on a second policy revision, which the first-publication-only contract rejects. Fix: Rewrite the attach-readiness-timing fixture to set the observation interval on the first policy publication (orchestrator ruling, 2026-11-28), and remove the revision-2 dependency. Then update `fragments/WP03-freeze.md`: drop the Known-red bullet about publishing revision 2, and CR-WP03-4 (no longer needed).

Everything else passed review: with WP04's install.configure.response schema (c01a883) overlaid, `validate --files vectors/cli-attach.json` gives errors=0. The 9 errors without the overlay are only the known WP04 members. The scope check, the R-02 session and project members on every message.send, the nonce design (K-19), F1 flags, fragments and hygiene are all fine.
