# Contract: catching up a long jump

## When it is used

All of these must hold. Otherwise the harness replays, and the gate's report counts the reason. **Everything else in the vector stays as it is today, above all every wait.**

| Condition | Reason name |
|---|---|
| The gate was started with `--batch-jumps`. Only the slice-1 gate is | `off` |
| At least 1,000 beats are due | `short` |
| The controller has written the capability marker `catchup` since its start | `unsupported` |
| No due heartbeat carries a readiness report (it depends on harness state) | `readiness` |
| The vector and its fixture, nested steps included, consist only of listed step kinds: foreground requests and commands, inline schedules, waits, heartbeats, controller start and stop. Everything that can run beside them is not on the list: background work, delayed schedules and restarts, providers, relay faults, proxy, hosted server, held reads, services, install steps | `step kind` |
| At most 20,000 beats | `too long` |

A vector on wall time, and a pinned old program, never come here.

## Harness side

- **Today's loop stays unchanged** and does every replay. The planner is separate and must agree with it on the beats and on the schedule left behind.
- The planner keeps three times apart, as the loop does: the time that selects a beat (its original due time), the time it takes effect (never before the current clock), and the next due time (effective time plus interval).
- One request carries the plan, through a client whose only limit is the vector's own. The harness's shared client stops after 90 seconds.
- Anything but a complete answer in which every request succeeded by today's rules fails the vector. A 4xx is accepted, as today.
- Then the clock file moves to the target once. **A batch adds no sweep.** The caller that sweeps today still does; an inline schedule does not.
- **A new vector with a long jump** may depend on the clean-up pass or the 30-second beat. The README tells its author to run the fault script against it, and the gate prints every vector that used a batch.

## Controller side, only with the build tag `contractclock`

1. `POST /_contract/catch-up` with the token from the file `catchup-token` in the owner-only clock directory. Without the clock variable, or with a wrong token, the ordinary `not_found` answer comes.
2. The body is at most 8 MiB and is read to its end first. One batch at a time; a second one is refused.
3. With the batch admitted, the plan is checked against the process clock, completely, before the first beat runs. A bad plan changes nothing.
4. For each beat, the process clock is set to the beat's time and the ordinary handler is called with the same method, path, headers and body that the harness sends today. **Each inner request keeps today's checks:** 30 seconds, at most 16 MiB, an answer that was really completed. The handler can return without an answer after a cancel; that is a failure. The first failure ends the plan: no later request of this beat, no later beat.
5. **The process clock never goes back.** It is the later of the clock file and the last beat, also after the answer and until the harness has moved the file.
6. Writes skip the flush during the plan. The route flushes once before it answers, also after an error or a panic. The store's writer lock is held only to change the switch and for the final flush, never while a beat runs: the beat needs that lock itself. A clean-up write in between is flushed with the rest. The former setting is restored on success, error, panic and cancel. A failed flush answers 500.
7. The answer lists one result per request. Every inner request is counted and logged exactly once, the route itself never. The wrapper goes on after `newServer`, which needs the original handler for its logger.
8. No sweep runs during a plan.

## Tests, red first

| Test | Red against |
|---|---|
| Planner equals the old loop in beats, their order and the remaining schedule: random schedules, controller downtime, overdue ties, two jumps in a row, failure halfway | A changed tie, interval or clamp |
| An assertion inside an inline schedule sees no sweep | A batch that sweeps |
| A 72-hour jump takes at most 3 harness requests | Today's harness |
| Every fallback condition gives its reason, including an older tagged controller without the marker | A batch without the check |
| The clock does not go back between answer and clock move | The prototype |
| Over real TLS, a batch longer than the shared client's limit finishes (limit shortened) | The shared client |
| Slow renewal, oversized 200, cancel, 500 followed by a write: vector fails, nothing later runs | A route that returns statuses only |
| One successful flush before the answer; a failing one fails the vector | Skipped flush |
| Clean-up write during a batch, normal write after it, stop request during it | Lock held too long, or switch not restored |
| A failing beat, a failed flush, a panic: flush attempted, vector fails | Each without its guard |
| Bad token, time going back, too many beats: refused, store unchanged | A route without checks |
