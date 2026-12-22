---
affected_files: []
cycle_number: 2
mission_slug: keep-join-recovery-01MAEFH1
reproduction_command:
reviewed_at: '2026-12-22T10:06:16Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP01
---

# WP01 review, round 2: REJECT, then a lead ruling

Reviewer: Codex gpt-6.2-astra, high, 2026-12-22. Reviewed through 36fa590f. Points 1, 4, 5, 6 and 7 of round 1 are closed; points 2 and 3 have wording left.

**Lead ruling of 2026-12-22 (`m-g7a8i8an3o4n2ty1171wqxt5zy`)**: fix all four points as wording, and approve on an Opus check of the diff. No third Codex round. The post-merge review covers these fixes.

1. **Requests (the blocker).** NFR-004 in `spec.md` is restated by the orchestrator: at most 1 extra request per further unfinished acknowledgement, plus 1 to follow the join. The automatic steps after that count only towards the limit of 5. In `surfaces.md` step 4 and 5, check that the text says the same.
2. **"Every other reply keeps the attempt".** In `surfaces.md` step 2, and in the attempt diagram of `state-machines.md`, add "unless D117 settled the record". A reply offers `--attempt` only while the record exists.
3. **One order of removal.** Use the plan's order everywhere: each record with its own copy, the record first; after all records, the conversation's other pending entries in one change. D117 now reads as if all records go before any copy.
4. **Live-session clean-up.** It covers two kinds of record: unfinished acknowledgements and unanswered `session.join` records of first joins. Say so in D117 and in the D117 bullet of `contract-standard.md`. The lock, the second read, the snapshot and the same-session check apply to both. The rule "only if it is still an unfinished acknowledgement" is for a join that is over.
