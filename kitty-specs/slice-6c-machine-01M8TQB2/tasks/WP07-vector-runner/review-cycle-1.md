---
affected_files: []
cycle_number: 1
mission_slug: slice-6c-machine-01M8TQB2
reproduction_command:
reviewed_at: '2026-12-02T09:49:51Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP07
---

## Blocking findings

1. **Likely — Linux recovery loses access to the user service manager.** `internal/contracttest/run/slice6c.go:380` constructs a CLI step without an environment binding. The child launcher supplies the allocation’s `XDG_RUNTIME_DIR` only when that binding is requested. In `in6c-machine-resume`, the initial apply receives it, but the apply replayed from `install status` loses it. The scoped partial-removal fixture uses the same helper for its fresh preview. Pass the allocation-owned runtime binding through `installReply` and test the child environment without contacting a real manager.

2. **Likely — the release fixtures make healthy Unix restarts fail readiness.** `internal/contracttest/releasefixture/wrapper/main.go:51` and `internal/contracttest/releasefixture/stall/main.go:63` start the real controller as a child. On Linux and macOS the manager reports the fixture’s PID, while `controller.run` records the child’s PID. The readiness check requires them to match at `internal/service/wait.go:115`. This prevents `in6c-machine-unready` from proving its second suite recovered and `in6c-machine-resume` from proving a verified restart. Preserve the manager-tracked PID when forwarding `controller run` on Unix. Verify both scenarios in opted-in CI.

3. **Likely — the required early real-binary gate remains unverified.** `kitty-specs/slice-6c-machine-01M8TQB2/tasks/WP07-vector-runner.md:275` requires the local gate after first wiring. The implementation handoff lists it as pending, and `checks.txt` ends at the size gate. Run `all-ci-local --require-zero-gaps` with the pinned format-2 secondary and record the results. For pending product seams, identify each red vector and its failing surface so WP08 can distinguish product integration failures from runner defects.

## Notes

- **Plausible — false freshness evidence.** `internal/contracttest/run/slice6c.go:214` discards the success flag from `strings.CutPrefix`. An outcome such as `pending` becomes the baseline, so an unchanged ready controller can pass `fresh_from_journal`. Require a valid `prior_run:<run-id>` and test a malformed outcome.
- **Plausible — mixed-format evidence accepts the wrong release.** `internal/contracttest/run/slice6c.go:371` allows a controller follow-up to use any release or retained installer under the allocation. A migration preview naming an older executable can pass when both executables support the operation. For controller follow-ups, verify the emitted executable matches the release selected by the post-apply pointer.
- **Rare — apostrophes break scoped recovery commands on Unix.** `internal/contracttest/run/slice6c.go:813` emits three apostrophes for an embedded apostrophe. The parser expects `'\''`. Use the product’s quoting convention and round-trip a retained installer path containing an apostrophe.

The WP07 implementation commit changed only owned files. The other paths in the range came from workflow history and dependency merges. I found no new test that contacts a real manager outside the CI opt-in, no raw manager output or environment-value disclosure in the reviewed output paths, and no public-hygiene issue in the implementation commit. This was a read-only review using the orchestrator’s recorded checks.

REJECT
