# CI decisions and results

## Family decision

After verifying the event's base and head against the tested merge, the selector produces version 1, tested `sha`, `mode` (full, go or prose) and a `families` object. The [selection schema](contracts/selector.schema.json) defines all valid combinations. The workflow publishes seven outputs named `test`, `slice1`, `slice4`, `slice4a`, `tmux`, `slice5` and `slice6`. Publish reductions only after validating the whole decision and the event identity. An invalid decision runs everything.

Only the exact string `0` from a successful selection on this PR grants the indicated omission. For `test`, it skips macOS and Windows. Ubuntu runs its entire test job. For a vector or tmux family, it skips that family's native work. The run value is `1`. A missing or malformed switch invalidates the set. Failed selection and non-PR events run all families. Any Go change runs all three complete test jobs. Hygiene and the companion `all-pending` always run. A selected job failure remains a failure.

## Shard results and weights

Each slot emits the [classified result](contracts/shard-result.schema.json) once after success. Identity is the run ID, tested SHA, target GOOS, slot and count. The producing attempt records provenance. The reducer consumes GitHub's latest native conclusion and output for each fixed direct dependency. Accept earlier producing attempts within the same run and SHA. Reject a latest failure even if a previous attempt passed. For each OS the actual passes and approved exclusions must cover every active ID once.

The [weights](contracts/weights.schema.json) are revision-controlled scheduling inputs. Every active ID has a positive cost, including newly activated IDs. The [shard interface](contracts/shard-cli.md) defines ordering, OS overrides, current pins and evidence checks. Only the contract inventory determines coverage.

## Timing

Record native start, completion and queue delay for each hosted slot. The maximum Windows completion-minus-start time is ≤2,400 seconds including setup. Retain the producing attempt with each measurement. Distinguish time waiting for prerequisite jobs when reporting queue delay.
