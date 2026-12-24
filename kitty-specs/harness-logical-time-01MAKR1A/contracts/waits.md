# Contract: how long a wait sleeps

Applies to the general branch of `waitLogical`. The attach and `no-cache` branches do not change.

`rest` is what today's harness would still sleep after the clock has moved.

1. A provider process or background group is unfinished, or something alive is not classified: **sleep `rest`**.
2. Else, a controller with the simulated clock runs, its first clean-up pass is not reported, and its uptime plus `rest` reaches 5 seconds: **wait for the marker `retained`**, at most 30 seconds. Without it the vector fails with "the controller never reported its first clean-up pass".
3. Else: **do not sleep**.

Then the sweep, as today.

- Skipped sleep counts towards the uptime, so several short waits add up. A restart sets it to zero and removes the old marker first.
- The 5 seconds are read from the product's own interval in a test. If somebody changes the interval, the test fails.
- The controller writes `retained` after the first pass has ended, also if the pass reported an error, because today's sleep does not check that either.
- `--full-waits` sleeps `rest` always. `--replay-heartbeats` always replays. The nightly run uses both and is therefore today's harness.

## Keeping it true

| Guard | Fails when |
|---|---|
| Counted starts | A process start, `background` group or goroutine in the harness package is outside the one registering helper or its reviewed list |
| Real timers | A package that is part of the controller gains a call to a real timer, ticker, sleep or deadline that is not in the reviewed list. Each entry gives the reason and says whether a vector can see it |
| Stubs | A stub provider that misbehaves 1.5 s late, or a stub controller whose first pass deletes a record, is no longer caught |

## Tests, red first

| Test | Red against |
|---|---|
| Controller alone, pass reported, wait of 88 s: no sleep | Today's harness |
| Live provider; unfinished background group; unknown process: full sleep | Removing the sleep |
| Wait crossing 5 s waits for the marker; two short waits add up; restart resets | Removing the sleep |
| Marker missing: vector fails | A fixed margin |
| Marker from before a restart is not accepted | Not removing it |
