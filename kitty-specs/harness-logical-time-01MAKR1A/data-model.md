# Data model

All of this exists only while tests run. Nothing here reaches a product record or a frozen contract.

## Beat plan (harness → controller)

| Field | Meaning | Rule |
|---|---|---|
| `beats[]` | In order of time, then actor name | 1 to 20,000 entries |
| `beats[].at` | Simulated time | Never earlier than the entry before, nor than the controller's clock |
| `beats[].actor` | Index into `bearers` | Must exist |
| `beats[].key` | Retry key of the renewal | Present exactly when `refresh` is set |
| `beats[].refresh`, `read` | Which requests the beat makes, renewal first | At least one |
| `bearers[]` | Credentials of the fixture's sessions | Never recorded or logged |

## Live actors (harness)

One entry for everything the harness started that is not finished.

| Kind | Effect on a wait |
|---|---|
| provider process, background group | Sleep as today |
| controller | See the clean-up rule |
| foreground command | Cannot be alive at a wait. If it is, sleep as today |
| anything else | Sleep as today |

**Controller uptime** starts at zero with each start. It is the real time since the process started plus every sleep that was skipped since then.

## Wait record

`vector`, `step`, `asked`, `live` (kinds and names), `uptime`, `pass` (`done`, `not due`, `waited`), `slept`, `skipped`, `rule` (`attach`, `no-cache`, `live`, `clean-up`, `none`, `wall time`).

## Recording of one vector

| Part | Content |
|---|---|
| Outcome | Result, failing step, reason |
| Steps | Request after substitution, full answer, exit code and output |
| Log | Every controller log line per controller start |
| Store | Every record of every family, at each controller stop and at the end |
| Waits, jumps | Wait records. For each jump: beats, path taken, reason for a fallback |

Credentials and hashes are replaced by placeholders before anything is written.

## Result of a comparison

| Class | Meaning | Counts as proof? |
|---|---|---|
| `equal` | No difference after normalising | Yes |
| `clean-up timing` | The runs differ only in deletions by the clean-up pass, and in neither run would the old sleep have reached that pass | Yes, listed |
| `undecidable` | Two reference runs differ here beyond a listed rule | **No** |
| `different` | Anything else | **No** |

A noise rule has a field, a reason and the two reference runs that show it. It must match at least once.
