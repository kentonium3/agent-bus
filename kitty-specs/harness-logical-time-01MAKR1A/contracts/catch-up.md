# Contract: catching up a long jump

## When it is used

All of these must hold. Otherwise the harness replays, and the gate's report counts the reason.

| Condition | Reason name |
|---|---|
| At least 1,000 beats are due | `short` |
| The controller has written the capability marker `catchup` since its start | `unsupported` |
| No due heartbeat carries a readiness report (it depends on harness state) | `readiness` |
| No background group or provider process is alive | `background` |
| At most 20,000 beats | `too long` |
| Replay is not requested by a flag | `requested` |

A vector on wall time, and a pinned old program, never come here.

## Harness side

- One planner computes the beats. The replay uses the same planner. Its result equals today's loop for any set of heartbeats: earliest first, ties by actor name, next beat = this beat + interval.
- One request carries the plan. The vector's own time limit is the only timeout.
- An answer other than 200, a beat with status 500 or higher, or a missing status fails the vector. A 4xx is accepted, as today.
- Then the clock file moves to the target once. The sweep follows exactly where it does today.

## Controller side, only with the build tag `contractclock`

1. `POST /_contract/catch-up` with the token from the file `catchup-token` in the owner-only clock directory. Without the clock variable, or with a wrong token, the ordinary `not_found` answer comes.
2. The body is at most 8 MiB. After reading it, the route lifts the connection's read deadline; otherwise the server cancels the request after 30 seconds.
3. The plan is checked completely before the first beat runs. A bad plan changes nothing.
4. For each beat, the process clock is set to the beat's time and the ordinary handler is called with the same method, path, headers and body that the harness sends today.
5. **The process clock never goes back.** It is the later of the clock file and the last beat.
6. Writes skip the flush during the plan. The route flushes once before it answers, also after an error or a panic. The switch is changed only while holding the store's writer lock. A failed flush answers 500.
7. The answer lists one status per request. The route itself is neither counted nor logged as a product request.
8. No sweep runs during a plan.

## Tests, red first

| Test | Red against |
|---|---|
| Planner equals the old loop, random schedules | A changed tie or interval |
| A 72-hour jump takes at most 3 harness requests | Today's harness |
| Every fallback condition gives its reason | A batch without the check |
| The clock does not go back between answer and clock move | The prototype |
| A plan that runs longer than the read limit finishes (limit shortened in the test) | The prototype |
| A failing beat, a failed flush, a panic: flush attempted, vector fails | Each without its guard |
| Bad token, time going back, too many beats: refused, store unchanged | A route without checks |
