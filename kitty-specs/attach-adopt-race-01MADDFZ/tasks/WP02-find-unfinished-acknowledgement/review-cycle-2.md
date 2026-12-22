---
affected_files: []
cycle_number: 2
mission_slug: attach-adopt-race-01MADDFZ
reproduction_command:
reviewed_at: '2026-12-22T04:08:19Z'
reviewer_agent: codex::reviewer-renata
wp_id: WP02
---

# WP02 review, round 2

Reviewer: Codex gpt-6.2-astra, high effort, static read-only review of `0bf0a34a`. Verdict: changes requested, two medium findings. Findings 1, 2, 3 and 5 of round 1 are closed.

## Orchestrator's directions

1. **Narrow the round 1 fix.** My direction to change the shared helper was too wide: it also relaxed the check on `bearers.json.lock`. Restore `checkProvisioningPath` to its strict behaviour for every caller. Accept "removed during the check" only for the final file in `stateFile` when it is called for reading (`writing` false), which covers attempt records and attempt locks. Directories and writes stay strict. Add a guard test: the same removal on the bearer store's lock still gives `unsafe_location` with role `bearer_store`.
2. **Move the removal hook to the real open.** Call it inside `openExistingLock`, just before the open, on Unix and Windows. Then a check-then-create version of `LockHeld` fails the test. Show that with a mutation.

Also assert the number of looks as a literal 4, so a smaller bound fails.

## Codex's report

CHANGES REQUESTED

| Round-one finding | Fixed? | Would the new test catch the regression? |
|---|---|---|
| 1. Record or lock disappears during the owner check | Yes, for both lookups. The shared helper also changes bearer-store locking, discussed below. | Yes. With the hooks in place, restoring the old error mapping makes both removal tests return `unsafe_location`. The permission-error test still requires a refusal. |
| 2. B settles between the record read and the free lock probe | Yes. Exact lookup returns none. Newest lookup rescans and returns surviving A. | Yes. Removing the second read returns B and its replay command. The tests cover both deletion and a record marked `settled` on disk. |
| 3. A later valid match hides an invalid creation time | Yes. Every matching record’s date is validated. | Yes. Winner-only validation returns the valid record in the month-`00` fixture. The test requires `record_corrupt`. |
| 4. Shared probe and removal at open | Partial. The shared probe is correct on both platforms, and the unbounded removal loop is gone. | The shared-holder test fails for an exclusive probe. The removal test catches an unconditional creating open, but misses the specific check-then-create regression below. |
| 5. Exact lookup scans unrelated records, or either lookup filters on session | Yes. Both guards are present. | They pass the round-one implementation, which already behaved correctly. A whole-journal scan fails on the unrelated corrupt record. A session filter rejects the valid project/session fixture. |

**Medium — stable bearer-store lock.** At `internal/cli/config.go:90`, the new rule accepts `ENOENT` after `Lstat` has already seen the lock used by `internal/cli/bearers.go:111`. On Unix, if that stable lock is externally unlinked while a writer holds it, a second writer that observes the disappearance now proceeds to `platform.Lock`, which can create a replacement. Each writer can then hold an exclusive lock on a different file and overwrite the other’s bearer-store update. The previous code refused this observed transition. Scope the mid-check exception to reads of transient attempt records and attempt locks. Add a guard that the same transition on `bearers.json.lock` still returns `unsafe_location` with role `bearer_store`.

**Medium — remaining coverage gap in finding 4.** `probeOpening` runs as the first statement of `LockHeld` at `internal/platform/lock.go:27`. If a future implementation checks existence and then calls create-capable `LockWithin`, the hook at `internal/platform/lock_test.go:304` removes the file *before* the existence check. The test passes even though removal *after* that check could recreate the file. Move the test seam to the underlying open boundary and keep the assertion that the path remains absent.

The newest lookup makes **four total scans**. It returns `busy` only when all four selected records settle during observation, so WP04 can retry without interpreting churn as an empty journal. The exhaustion test catches an unbounded retry, although its comparison against `ackLooks` would also pass if the bound were reduced to three. The intent, creation time and fallback to A support the four join and deadline cases in the brief. T007 preserves the recovery filter, replay, lock and deletion rule.

I found no current data race in `ownerCheck` or `probeOpening`. Their tests run serially and restore the hooks during cleanup. This was a static review of `0bf0a34a`, whose `internal/` tree matches branch HEAD. I did not run tests, the race detector or Windows code.

Model: GPT-6 (Codex)