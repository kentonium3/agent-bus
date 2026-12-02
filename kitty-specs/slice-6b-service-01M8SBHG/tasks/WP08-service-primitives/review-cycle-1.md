---
affected_files: []
cycle_number: 1
mission_slug: slice-6b-service-01M8SBHG
reproduction_command:
reviewed_at: '2026-12-01T21:35:33Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP08
---

WP08 review cycle 1 (Codex gpt-6.2-astra as reviewer-renata, 2026-12-01). REJECT, with 4 blocking findings. Fix all of them. Findings 2 and 3 fall under R1-10, which is strict: no environment value in any output.

## Blocking findings

1. `internal/service/wait.go:176–180` — A stalled Windows status query can trigger a force-stop. If `m.Active` times out at the graceful deadline, `WaitStopped` returns `service_unverified` with `observed: "unknown"`. `GracefulStop` checks only the clock and calls `m.Stop` while the five-second grace remains. This can interrupt a controller that is still flushing counters. Before forcing, obtain a fresh `Running` or `Queued` observation within the remaining deadline. Add a fake-manager test where the status query stalls and the stop-call count stays zero.

2. `internal/service/record.go:101` — A permission error can disclose `AGENT_BUS_TEST_UNIT_PREFIX`. With a valid test allocation, making its unit record group-readable causes `Lookup` to return an `os.PathError` containing the full prefixed filename. The write at line 77 can likewise return the destination name on failure. Map record I/O failures to fixed errors at the service boundary, preserve the missing-record behavior, and test read and write failures with an accepted prefix.

3. `internal/service/linger.go:25–29` — On pure-Go Linux builds, `os/user.Current()` can take the username from `$USER` when the process UID has no passwd entry. `Linger` then copies that value verbatim into `linger.command`, and a filesystem error can expose it in the path. Use an account name independently verified against the UID, or return a fixed error when verification fails. Cover an unmapped UID with a sentinel `$USER`.

4. `internal/service/guard.go:65` — A hard-linked allocation marker passes the guard. If the second root’s marker is a hard link to the first, both entries appear regular, owner-only, and contain the expected prefix. The fake manager can therefore receive a mutation despite R3’s linked-marker refusal. Require a link count of one on the opened marker and add a two-root `os.Link` test that asserts `usage_invalid` and zero manager calls.

## Notes

The eight service files are within WP08 ownership. The sole out-of-map change is the service budget row, documented in the commit as lead recalibration 11. The recorded size is **1,551 of 1,700** service lines and **29,503** total.

The changed tests use fake managers, temporary roots, and a local TLS fixture. I found no real service registration, raw manager output reaching a result, or private identifiers in the added source and tests. WP08 owns no JSON vector IDs. I used the orchestrator’s recorded checks and did not independently rerun builds or tests.

