---
affected_files: []
cycle_number: 1
mission_slug: slice-4e2a-hosted-lifecycle-01M919WP
reproduction_command:
reviewed_at: '2026-12-05T03:32:17Z'
reviewer_agent: claude:claude-sonnet-5-5:reviewer-renata
wp_id: WP03
---

# WP03 review round 1 (Claude Sonnet 5.5, 2026-12-05): APPROVE with a small pass (lead ruling 2026-12-05 03:32Z)

Correctness and security are approved. The lead ordered one small pass:

1. **P1 residual test.** The attach handle is persisted in the owner-only attempt record when the join is unsettled (`recordIntent` stores the full body; the record is unlinked only on settle). This is accepted as a residual, consistent with the terminal join's `launch_proof` precedent and the same-UID boundary (D73), and byte-identical replay is kept. Add a tagged test that, after an UNCERTAIN attach join (lost reply), scans the whole CLI state tree and pins that the handle appears ONLY in the owner-only attempt record. It must never appear in the launch journal, the hosted_turn journal entry, logs, receipts, stdout/stderr or the proof file. Also report every location where the PROOF appears across the full successful flow (redeem, acknowledge, channel confirmation, readiness), including any attempt records, so the WP04 canary can be worded truthfully.
2. **Lean cuts:**
   - fold the single-caller `hostedAttach` into `hostedAttachMain`;
   - drop the redundant `ensureDirectory(filepath.Dir(dir), "config")`;
   - reuse `membershipView` for the ack/joined decodes;
   - simplify the readiness decode;
   - type the `channel` decode if that is shorter.
   Lower the cli cap to the new measured delta.
3. **Not in this pass:** no crash-point test between the journal write and Dispatch (rare; it becomes a known-limits line), and no other behaviour change.
