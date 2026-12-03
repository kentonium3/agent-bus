---
affected_files: []
cycle_number: 2
mission_slug: slice-4c-hosted-01M8XF22
reproduction_command:
reviewed_at: '2026-12-03T14:54:35Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP04
---

## Blocking findings

**Likely — `hc-switch-refused` passes without proving admission holds the shared lock.** At `docs/design/slice-4-contracts/vectors/hosted.json:2208`, the harness takes the shared lock itself. The HTTP start finishes before the disable command at line 2251. Disable therefore returns `busy` even if production admission released its own lock too early. This happens on every normal run of the vector and leaves the admission-first case in `plan.md:53` unverified. Use the existing target-check callback to pause a real authenticated start after it acquires the production lock. Assert that concurrent disable returns `busy`, release the callback, observe the start refusal, then verify disable succeeds. The harness should hold no independent shared lock during that sequence.

## Notes

- **Cycle-one findings resolved.** The revised scope removes the fictitious T3 preflight and the child entry point that printed manager-derived values. The ownership vector now changes only the observed executable owner after a passing control and checks actual configure, CLI start and authenticated HTTP responses. The target invocation count stays unchanged. The misleading `seat.start` success log is gone.
- **Plausible — stale security guidance.** `kitty-specs/slice-4c-hosted-01M8XF22/spec.md:56` and `plan.md:64` still describe the same-UID decision as pending. Update both to cite the adopted D72 boundary.
- **Plausible — public documentation links break outside the author’s checkout.** `kitty-specs/slice-4c-hosted-01M8XF22/research.md:32` links to three files using absolute local paths. Use permalinks at the audited T3 commit. The repository charter permits local paths. I found no secret disclosure, hosted output path exposing manager or environment values, or changed test that registers or operates a real OS service.
- **Verification and scope.** The Linux log records 66 passing Slice 4 vectors, zero gaps, and zero exclusions. The supplied checks include a Darwin build. macOS vector execution remains unverified. The revised lead rulings cover the cross-package edits, including the vectors and pins questioned in cycle one. This review was read-only.

REJECT
