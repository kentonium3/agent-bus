---
affected_files: []
cycle_number: 9
mission_slug: slice-4e2b-hosted-live-flip-01M94920
reproduction_command:
reviewed_at: '2026-12-08T04:40:42Z'
reviewer_agent: claude:opus-5.5:driver-a
wp_id: WP05
---

# WP05 fold 6: r8 probe and recording fixes, plus the NFR-002 bound

Lead rulings 2026-12-08 04:26Z, 04:34Z and 04:40Z (discussion-bf6547c7, charter §4), after live run r8 (evidence-r8/EVIDENCE-NOTE.md). Design: WP05-codex18-design.md.

- F1 (D82): individual operator seat.status shows the stored reservation.hosted_create_claim (sha256 of the journaled command ID). It is absent for session callers, menu reads and unclaimed reservations. Resume strips it before the start copy. Owning test: extend TestHostedSuiteAttachJoin.
- F2 = (c): live J2 is "a join that lacks the attach handle, presented with a non-matching proof, is refused and the seat is unaffected", with the refusal reason recorded as observed. WP01's offline test keeps the specific missing-handle diagnostic. Add the known limit that the wire refuses earlier, on launch_proof. No join-contract change. The J2 row is reworded as a dated amendment on the PLANNING branch (driver), not the lane.
- F3: driver-written observations.json (0600, under the evidence parent, safe reader). Each row carries its source (driver-measured with command/log, or operator-observed quoting chat). The harness prints all rows plus the first 8 hex of the file sha256, and the operator types those 8 hex with echo on. Reasons: observation_rows_invalid, observation_confirmation_declined, observation_confirmation_mismatch. The per-row reader is removed; the 'observed' gate stays.
- F4: 'Type revoked:' appears only after the run bearer gets AuthRefused (Teardown A seen), against a baseline taken after pairing. Until then it says so and rechecks on Enter. Otherwise teardown_a_unverified.
- F5: the C6 text and the step-3 order (sheet, driver). O4 is IN fold 6: the own-run detection deadline at internal/cli/hosted_resume_integration.go:78 goes 2 s -> 4 s, plus a direct monotonic measurement into the O4 row (named in D82 or its own row).
Caps: membership is tight. If the measured change passes 5,232, stop and report; no raise.
Implementer: Codex gpt-6.2-sol. Reviewer: worker B. B's post-plan check on F1, F2 and O4 runs before the build.
