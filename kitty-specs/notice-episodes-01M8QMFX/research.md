# Research: notice episodes

## R-1 Sources
- The S3 handover: worker B's notes, gs/HANDOVER-S2-S3.md.
- The governance post-plan review: findings 4 and 5 and their follow-up, in gs/postplan.answer.md.
- The rulings: R1-23 (b) and Q1 (2026-11-30 19:36Z and 19:44Z).

## R-2 Current code (main 1f523809)
- publish.go:131 `changed := previous.ProjectDigest != compiled.ProjectDigest` gates notifyRepublication (:150).
- membership/standing.go:63 MarkStale returns `changed` IDs and re-returns already-stale ones.
- Removed-role digest: publish.go ~:171.

## R-3 Post-plan review (Codex gpt-6.2-astra, 2026-12-01). Full text in worker B's notes: s3/postplan.answer.md
1. **Intervening equality (blocker):** at publication, notify if the mark is newly set OR the outgoing effective digest equalled the acknowledgement (the episode ended between publications). Test A, B (via an exception), expiry back to A, then C: a notice at C. Also a published return to A, then C. Existing stores with a stale mark left by the old code are handled by the same rule.
2. **Gone continuity:** reconcile the mark on continuity equality (join.go ~:403); test notify at B, gone, publish A, rejoin at A, then C. Lease-lapse proof: publish B after the deadline while the row is idle or working; run startup catch-up and the restart floor BEFORE any ordinary sweep or authenticated request; then republish an identical B with a fresh key.
3. **The mark's authority:** on equality, update only the project row's State (preserve Digest and AcknowledgedAt), with no write when unchanged. Update the standing_test.go:55 assertion. Put the contract edits in the publication and gated-write paragraphs.
4. **Removed role:** select roleRemovedDigest on EVERY successful !hasRole lookup (publish.go ~:171), keeping previous.Roles for deleting role records. A Go test inspects the digest callback on the second publication.
5. **Restore:** remove the shortcut including its base-allow branch; keep EffectivePolicy's generation rule. Rewrite the deny fake (publish_test.go:231): the scan runs and sends zero. The allow coverage is exceptions_test.go:307. Establish a post-restore acknowledgement before republishing.
6. **Rollback proof:** inject failure on the second recipient after the first tentative delivery; the revision, both marks, the deliveries and the key reservation roll back; a retry with the same request and key gives one notice each, including after exact replay.
7. **Frozen amendment in WP01:** gov-republish-key-reuse keeps item 0 and its digest and drops only item 1 and its vars, ignore and templates pointers. Pin the vector body per the later-vector precedent (frozen_fields_test.go:70), and test that a neighbouring change fails. The new vectors (A, B, A, C with fresh keys and successive revisions; expiry: baseline after acknowledgement, then 0 at expiry, 1 on the first identical publication, 0 on the second) go in WP02.
- **Size (measured):** governance 1,255/1,600; membership 3,165/3,200 (35 headroom). Estimate: governance about 1,242-1,245; membership 3,168-3,177 before the intervening-equality mechanism. Raised with the lead.
