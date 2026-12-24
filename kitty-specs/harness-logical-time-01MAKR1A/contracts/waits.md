# Contract: how long a wait sleeps

**Not part of this mission.** Draft for a later one, see [second delivery](../research/second-delivery.md). Nothing here may be built now.

**Second delivery only. This is a draft:** it is revised and reviewed after the results of the first delivery, before anything is built. The first delivery changes no wait.

**Known problems that the revision must solve** (last Codex round, 2026-12-24):

- Waiting before *every* step changes other vectors: `counter_wait` gets more time and sends fewer status requests, and in `cli-restart-in-flight` the restart can finish before the send it should interrupt.
- A wait must not happen with a stopped, failed or old controller, on wall time, during install or service steps, or while a vector is being torn down. It must respect the vector's remaining time, notice the controller's exit, hold no lock, and keep the original failure.
- A finished pass is not enough. It must have seen the same time and the same records as today, relative to the next sweep, assertion or stop. Otherwise the vector keeps today's sleep.
- The 5 seconds start inside the controller, not with its process.

## Part 1: the clean-up pass is never missed

**Before every step, every controller stop and the end of the vector:** if the controller's uptime has reached 5 seconds, or a batch has run since its start, and the first clean-up pass is not reported, wait for the marker `retained`, at most 30 seconds. Without it the vector fails with "the controller never reported its first clean-up pass".

- This does not depend on what else is alive, nor on whether the time came from a sleep, ordinary work or a jump.
- Steps inside an inline schedule count as steps.
- A tagged controller that does not announce the marker at its start gets today's full waits and replays. One that announces it and does not write it fails.

## Part 2: how long a wait sleeps

Applies to the general branch of `waitLogical`. The attach and `no-cache` branches do not change.

`rest` is what today's harness would still sleep after the clock has moved.

1. A provider process or background group is unfinished, or something alive is not classified: **sleep `rest`**.
2. Else: **do not sleep**, and add the unslept part to the uptime. Part 1 then applies before the sweep.

Then the sweep, as today.

- Several short waits add up. A restart sets the uptime to zero and removes the old marker first.
- **Later timers:** the 30-second beat and the second pass after 600 seconds are not waited for. The comparison lists each vector whose uptime today passes 30 seconds, and none of them may assert on beats. If one does, it keeps today's sleep.
- The 5 seconds are read from the product's own interval in a test. If somebody changes the interval, the test fails.
- The controller writes `retained` after the first pass has ended, also if the pass reported an error, because today's sleep does not check that either.
- `--full-waits` always sleeps `rest` and adds no wait of its own. The nightly run uses it, without `--batch-jumps`, and therefore behaves like today's harness.

## Keeping it true

| Guard | Fails when |
|---|---|
| Counted starts | A process start, background group (named or not), `WaitGroup.Go`, goroutine or library-started server in the harness packages is outside the one registering helper or its reviewed list |
| Real timers | A package that is part of the controller gains a call to a real timer, ticker, sleep or deadline that is not in the reviewed list. Each entry gives the reason and says whether a vector can see it |
| Stubs | A stub provider that misbehaves 1.5 s late, or a stub controller whose first pass deletes a record, is no longer caught |

## Tests, red first

| Test | Red against |
|---|---|
| Controller alone, pass reported, wait of 88 s: no sleep | Today's harness |
| Live provider; unfinished background group; unknown process: full sleep | Removing the sleep |
| Wait crossing 5 s waits for the marker; two short waits add up; restart resets | Removing the sleep |
| 3 s alone, then 3 s with a live provider: the pass is awaited | Checking only in the controller-only branch |
| Batch, one operation, stop: the pass runs before the stop and deletes a known record | Checking only at waits |
| The existing 30-second beat fails: caught as today | A list of new timers only |
| Marker missing: vector fails | A fixed margin |
| Marker from before a restart is not accepted | Not removing it |
