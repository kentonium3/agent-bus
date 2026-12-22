---
affected_files: []
cycle_number: 1
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T03:50:29Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP02
---

# WP02 review, round 1

Reviewer: Codex gpt-6.2-astra, high effort, static read-only review of `7796d25c..084dad37`. Verdict: changes requested. The orchestrator confirmed finding 1 in the source.

## Orchestrator's directions

1. **Fix at the shared helper.** `checkProvisioningPath` (`internal/cli/config.go`) returns nil when `Lstat` finds nothing, but `unsafe_location` when the file disappears just before the owner check. Make it treat that the same way: a not-exist error from `CheckOwnerOnly` is "missing". Real permission failures stay `unsafe_location`. `config.go` and its test file are an allowed out-of-map edit for this. Force the removal in that window for a record and for a lock, in process, without a sleep. This also closes the same gap in `enrollRecover`; that is intended.
2. **Fix.** After a free probe, confirm the record is still unfinished. Exact lookup: gone means none. Newest lookup: look again, so a surviving older record is found. Bound the retry.
3. **Fix.** Validate the creation time of each matching record before ranking, in the new lookup only. `enrollRecover` keeps its behaviour.
4. **Fix the tests.** Add the shared-holder case. Make the removal test deterministic and bound its retries.
5. **Fix the tests.** Exact lookup with an unrelated corrupt record present, and both lookups with a project and session in the scope.

The remark about building the full reply for one command string is optional. Take it only if it makes the code smaller and the command can't drift.

## Codex's report

CHANGES REQUESTED

1. **High — `internal/cli/unfinished_ack.go:36` and `:118`.** A worker can remove a record or lock after `checkProvisioningPath` succeeds at `Lstat` but before its owner check opens the file. `internal/cli/config.go:75` converts that `ENOENT` into `unsafe_location`. If B settles in this window, attach can abort even though A still exists for the same intent. Validate the parent and use one owner-checked open for the final file, or preserve `ENOENT` through the lookup’s owner check. Keep genuine permission failures under role `attempts`. Force removal in that window for both a record and a lock. The test at `unfinished_ack_test.go:291` removes the record before either check starts.

2. **Medium — `internal/cli/unfinished_ack.go:121`.** Both lookups can combine two observations that were never true together. A worker holds B’s lock while the lookup reads unfinished B, then settles B and releases the lock before the probe. The result says B is unfinished and free and supplies a replay command for the finished attempt. This can happen on the caller’s final check before notification. After a free probe, confirm the selected record is still unfinished. If B disappeared, the exact lookup should return none and the newest lookup should consider surviving A. Test that ordering explicitly.

3. **Medium — `internal/cli/unfinished_ack.go:48`.** The scan ranks `created_at` strings and parses only the winner at line 114. A matching record with month `00` produces `record_corrupt` when read alone, but adding a later valid match hides the error. Validate each matching acknowledgement’s creation time before ranking it in the new lookup. Keep T007 recovery behavior intact. Test with the invalid date sorting first.

4. **Medium — `internal/platform/lock_test.go:211` and `:298`.** Changing the probe to exclusive would pass the holder tests, yet two observers could then report a worker when neither is one. Hold a shared lock through a separate handle and assert `LockHeld` returns `false, nil`. The removal stress test also depends on scheduling and retries every removal error indefinitely at line 321. Force the removal at the open boundary, assert the file stays absent, and bound retries to expected Windows sharing errors.

5. **Low — `internal/cli/unfinished_ack_test.go:27` and `:196`.** Two prohibited changes would pass the suite. An exact lookup could scan the whole journal and fail on an unrelated corrupt record. A new `scope.session` filter could reject otherwise matching records. Request the healthy exact reference in the existing mixed healthy/corrupt fixture, and exercise both lookups with a valid project/session pair.

**Checked without finding a problem.** The lookup matches operation, unfinished state, conversation, origin and the requested intent before ranking. The reference breaks equal-time ties. On a stable journal, exact lookup returns the named record and newest lookup falls back to A after B finishes. The returned intent and original creation time support the pending-join check and all four deadline scenarios. Pending-join ownership, deadline persistence, immediate expiry on restart and earlier-only updates belong to the later packages.

T007 is a pure move in its own commit. The earlier-session check, replay call, lock, deletion rule and existing recovery tests are unchanged. The replay command matches `withAttempt` exactly. Building a full refusal envelope solely to extract that command at `unfinished_ack.go:129` is unnecessary work on every poll. A shared command formatter would suffice.

Both platform probes open an existing file and classify only lock contention as held. Every production attempt-lock acquisition I found uses blocking `platform.Lock`, including writes, replay, both seat paths and issuance cleanup. The Windows probe covers the worker’s same byte range. Its handle can leave an empty lock file during cleanup, an explicit limit in the plan.

I reviewed `7796d25c..084dad37` from Git objects because the checkout was at a different commit. This was static review. I did not run tests or Windows code, edit files, invoke Spec Kitty, contact a bus or open credential files.

Model: GPT-6 (Codex)