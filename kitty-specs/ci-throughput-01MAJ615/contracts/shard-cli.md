# Slice-1 shard interface

## Run a shard

```sh
go run ./internal/buildgate/vectorgate --shard 1/4 --logical-time \
  --bin "$CANDIDATE" --secondary-bin "$FORMAT2" --secondary-format4-bin "$FORMAT4" \
  --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
```

`--shard i/N` selects slice-1 `all-ci` work on the current OS. Use canonical positive decimal integers with `1 ≤ i ≤ N ≤ active ID count`. Without the new flags, the whole-gate behavior is unchanged. Local workers can choose N and reproduce CI with the same revision, OS, N and binaries.

Partition the entire `selectVectors` expectation map, including declared OS exclusions. For each ID look up its weight in the OS table, the common table, then the default. Sort by descending weight and bytewise ascending ID. Assign to the smallest (summed weight, number of IDs, one-based slot) tuple, updating both counters. Use checked 64-bit sums. Call `selectedIDs` on the slot's expectations. Bypass `run.Run` when all assigned IDs are exclusions because an empty `Only` filter runs everything. Preserve runner order and classify actual results against this slot.

Embed `internal/buildgate/vectorgate/weights.json` using the [weight schema](weights.schema.json). Ignore stale or parked ID keys with a warning. Reject unreadable or malformed weights, duplicate keys and overflow. Seed the default at 1 second. The common Office4 costs in seconds are `lx-restart-floor` 200, `lx-restart-floor-live` 140, `lx-lead-reads-renew` 139, `lx-gone` 115, `lx-retired` 110, `lead-absent` 98. Override `work-assignee-gone` to 402 on Windows from the measured 6.7 minutes of replay. Start Linux and Darwin overrides empty. Weights guide placement only.

## Worker result

`.github/workflows/slice1-shard.yml` accepts required inputs `os` (native label), `slot`, `count` (integers). Use the [fixed slot table](jobs.md). Verify the candidate checkout HEAD against `GITHUB_SHA` before its contractclock build. In the called workflow's own scope, set and verify immutable checkout SHAs for format 2 (`7e40c52ca0e811e298ecc13864478b6ed42851e0`) and format 4 (`218db5506eb0c79b94e8ec4179a0628713f6fe15`) before their builds. Caller workflow environment does not propagate. Pass no inherited secrets.

In CI add `--result-file PATH` to the invocation above. It requires shard mode, logical time, both pinned binary arguments, zero gaps and the 15-minute deadline. Refuse an existing destination. After successful classification atomically publish the [result](shard-result.schema.json) with sorted, disjoint `passed` and `excluded` arrays of **observed** outcomes. Read run ID, producing attempt and tested SHA from `GITHUB_RUN_ID`, `GITHUB_RUN_ATTEMPT`, `GITHUB_SHA`, and GOOS from the runtime. Locally these values are needed only for an explicit result file. Preserve the original gate status through pipes and migration diagnostics. Only the slot owning `st-migrate-format-2` produces its probe evidence.

Export the compact single-line JSON as `manifest` through step → job → reusable-workflow output. Fail on write error or size over 256 KiB UTF-8. Keep human logs and timing in the job summary.

## Required OS result

```sh
go run ./internal/buildgate/civerify shards \
  --contracts docs/design/slice-1-contracts --goos windows --count 4 \
  --sha "$GITHUB_SHA" --run-id "$GITHUB_RUN_ID" --attempt "$GITHUB_RUN_ATTEMPT" \
  --workers "$RUNNER_TEMP/workers.json"
```

Windows/4, Linux/3 and Darwin/2 reducers use `windows`, `linux` and `darwin` respectively. For selected or fallback work, verify the contract checkout HEAD against the tested SHA. Encode one JSON array from the explicit direct `needs`. Each entry contains exactly `slot` (integer from caller table), `result` (native latest conclusion) and `manifest` (that slot's latest output string). Treat values as data.

Require one entry per slot, latest result `success`, a nonempty valid manifest, and matching run ID, SHA, GOOS, slot and count. Accept a producing attempt from 1 through the reducer's attempt inclusive. On a partial rerun GitHub supplies the latest result for each direct dependency. A successful retry can combine with unchanged successful slots from earlier attempts of the same run. Never search historical outputs for a pass. A latest failed, cancelled or missing slot fails even if it previously succeeded. Reject unknown fields, duplicate keys, trailing data, invalid types, missing, extra or duplicate slots, empty assignments and duplicate IDs.

Independently enumerate regular suite JSON files recursively under the tested `vectors/`, excluding `vectors/fixtures/`. Require valid, unique suite names and IDs, and a nonempty active set. Include every ID except explicit `ci:false`. Malformed input or a read failure fails verification. Require the observed IDs to match this inventory exactly once, with all passing except the independent reviewed exclusions pinned by `TestSlice1Exclusions`.

| GOOS | Exact excluded IDs |
|---|---|
| linux | None |
| darwin | `cli-kill-after-send` |
| windows | `cl-launch-seat-workspace`, `cl-launch-unsafe`, `cl-run`, `cli-interrupted`, `cli-kill-after-send` |

On an authorized slice-1 skip require every slot skipped and every manifest empty. Black-box controls start from a valid mixed-attempt capture. Removing a pass, duplicating an ID, inventing an exclusion, changing the run or SHA, or replacing one latest success with failure must each turn its reducer red.

Compiled CLI exits are 0 on success, 2 for usage errors (including invalid i/N) and 1 for execution or evidence failure. Hosted acceptance records native worker start and completion, producing attempt and queue delay separately. The greatest of the four Windows completion-minus-start values must be ≤2,400 seconds including setup.
