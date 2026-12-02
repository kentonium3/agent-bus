---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-01T20:49:11Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP06
---

WP06 review cycle 1 (Codex gpt-6.2-astra as reviewer-renata, 2026-12-01). REJECT, with 2 blocking findings. The api gate is now 1,900 (lead ruling 2026-12-01 20:48Z), so don't squeeze.

## Blocking findings

1. [internal/api/stoprequest.go:35](internal/api/stoprequest.go:35) — `MatchOwnerPath` verifies the bus directory, then `WriteAtomicStrict` resolves its pathname again. On POSIX, if the directory is renamed and replaced between those operations, the controller can overwrite `controller.run` in the replacement directory while serving the original bus. Create the temporary file, replace the record, and sync the directory through the held root handle. Add a regression test that substitutes the directory and verifies the replacement stays untouched.

2. [internal/api/stoprequest.go:77](internal/api/stoprequest.go:77) — The final `Lstat` and `Remove` are separate operations. If the poller has read a delayed request for run A and install publishes a valid request for run B between those calls, the poller deletes B’s request and keeps serving. On Windows this can turn a graceful stop into a forced stop and lose pending counters. Atomically claim the request under a private name before decoding it, validate the claimed entry, and remove only that entry. Test that a matching request published while the stale one is being processed survives for the next poll.

## Notes

- The run record is published after bind. Clean shutdown removes it after `WriteCarry` succeeds, and `svc-stop-unclean` checks that a failed carry preserves the original record.
- The 20:38Z lead ruling covers all three out-of-map changes: the response schema, freeze row D56, and its regenerated pin. The added tests use temporary roots and a loopback listener. I found no service-manager calls, environment-value output, or public-hygiene issues in the patch.
- The orchestrator recorded zero validation errors for slices 1, 5, and 6. API size is 1,799 of 1,800 lines, with 28,138 total. The supplied checks cover Windows and Darwin builds. Native test results on those platforms and the `all-ci-local` vector executions are unverified.

