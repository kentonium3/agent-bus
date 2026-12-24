# Data model

All of this exists only while tests run. Nothing here reaches a product record or a frozen contract.

## Beat plan (harness → controller)

| Field | Meaning | Rule |
|---|---|---|
| `beats[]` | In the order in which today's loop sends them. Overdue beats can share one effective time and still keep the order of their due times | 1 to 20,000 entries; the controller keeps the order |
| `beats[].at` | Simulated time | Never earlier than the entry before, nor than the controller's clock |
| `beats[].actor` | Index into `bearers` | Must exist |
| `beats[].key` | Retry key of the renewal | Present exactly when `refresh` is set |
| `beats[].refresh`, `read` | Which requests the beat makes, renewal first | At least one |
| `bearers[]` | Credentials of the fixture's sessions | Never recorded or logged |

## Live actors (harness, second delivery)

One entry for everything the harness started that is not finished.

| Kind | Effect on a wait |
|---|---|
| provider process, background group (named or not), active relay delay, nested or library-started server | Sleep as today, and no batch |
| held read, any reader of the clock file | Sleep as today, and no batch |
| relay or proxy that only listens | None |
| controller | See the clean-up rule |
| foreground command | Cannot be alive at a wait. If it is, sleep as today |
| anything else | Sleep as today |

**Controller uptime** starts at zero with each start. It is the real time since the process started plus the part of each sleep that was skipped since then. How a batch counts is decided in the second delivery.

## Wait record (second delivery)

`vector`, `step`, `asked`, `live` (kinds and names), `uptime`, `pass` (`done`, `not due`, `waited`; also recorded when a step or stop had to wait for it), `slept`, `skipped`, `rule` (`attach`, `no-cache`, `live`, `clean-up`, `none`, `wall time`).

## Recording of one vector

| Part | Content |
|---|---|
| Outcome | Result, failing step, reason |
| Steps | Request after substitution, full answer, exit code and output |
| Log | Every controller log line per controller start |
| Store | Every record of every family, and the counter file `counters.carry.json`, at each controller stop and at the end |
| Matcher inputs | Elapsed time, killed process, closed output: whatever an assertion used |
| Clean-up and beats | Only what today's product shows: `retention_run` and error lines in the log, counters, store, status answers. **An empty pass is not recorded anywhere, and the recording says so.** Seeded faults cover that gap |
| Jumps, waits | For each jump: beats, path taken, reason for a fallback. For each wait: asked and slept time. Second delivery: wait records |

Before anything is written, each credential gets its own typed name, bound to the fixture's session (`bearer:lead`, `bearer:worker-1`). Two different values never share a name. Relationships, such as a receipt key derived from scope and retry key, are checked first. Hashes that do not depend on random input stay.

## Result of a comparison

| Class | Meaning | Counts as proof? |
|---|---|---|
| `equal` | No difference after normalising | Yes |
| `undecidable` | Two reference runs differ in this observation beyond a listed rule | **No.** Every other observation of the vector is still compared |
| `different` | Anything else | **No** |

Classes belong to single observations. A vector is equal only if all its observations are.

A noise rule has a field, a reason and the two reference runs that show it. It must match at least once.
