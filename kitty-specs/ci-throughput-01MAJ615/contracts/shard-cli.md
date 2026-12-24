# Slice-1 shard interface

## Run a shard

```sh
go run ./internal/buildgate/vectorgate --shard 1/4 --logical-time \
  --bin "$CANDIDATE" --secondary-bin "$FORMAT2" --secondary-format4-bin "$FORMAT4" \
  --select all-ci --require-zero-gaps --vector-timeout 15m docs/design/slice-1-contracts
```

`--shard i/N` selects slice-1 `all-ci` work on the current OS. Use canonical positive decimal integers with `1 ≤ i ≤ N ≤ active ID count`. Without the new flags, the whole-gate behavior is unchanged. Local workers can choose N and reproduce CI with the same revision, OS, N and binaries.

Partition the entire `selectVectors` expectation map, including declared OS exclusions. Sort by descending OS weight then bytewise ascending ID. Assign each ID to the slot with the smallest tuple (summed weight, number of IDs, one-based slot). Sum costs in tenths of a second. Use `selectedIDs` on the slot's expectations and classify its observed results. Bypass `run.Run` for an exclusion-only slot because an empty `Only` runs everything.

Embed `internal/buildgate/vectorgate/weights.json` using the [weight schema](weights.schema.json). The [initial weights](weights.seed.json) copy each supplied `vector-costs.json` OS entry of **at least 8 seconds** at its original precision into `by_os`. Use them for the initial checked-in file. Use 2 seconds for any unlisted ID on that OS. The baseline has 62 Windows, 58 Darwin and 55 Linux entries. An ordinary Go test loads the frozen active inventory and fails if **any** weight key names a parked or unknown ID. Weights affect placement only.

## Worker result

`.github/workflows/slice1-shard.yml` accepts required inputs `os` (native label), `slot`, `count` (integers). Use the [fixed slot table](jobs.md). Verify the candidate checkout HEAD against `GITHUB_SHA` before its contractclock build. In the called workflow's own scope, set and verify immutable checkout SHAs for format 2 (`7e40c52ca0e811e298ecc13864478b6ed42851e0`) and format 4 (`218db5506eb0c79b94e8ec4179a0628713f6fe15`) before their builds. Keep the format-4 pin solely in `slice1-shard.yml`. The static workflow test checks the format-2 pin in both workflows against vectorgate’s README. Pass no inherited secrets.

In CI add `--result-file PATH` to the invocation above. It requires shard mode, logical time, both pinned binary arguments and zero gaps. The CI invocation retains its existing 15-minute per-vector deadline; local result writing accepts a different deadline. Refuse an existing destination. After successful classification atomically publish the [result](shard-result.schema.json) with sorted, disjoint `passed` and `excluded` arrays of **observed** outcomes. Read run ID, producing attempt and tested SHA from `GITHUB_RUN_ID`, `GITHUB_RUN_ATTEMPT`, `GITHUB_SHA`, and GOOS from the runtime. Locally these values are needed only for an explicit result file. Preserve the original gate status through pipes and migration diagnostics. After assignment and before execution, only the owning shard prints the exact line `shard owns st-migrate-format-2`. This identifies the owner even when the run fails before writing a manifest. Only that slot runs its failure diagnostic and prints its evidence section, including any “evidence is incomplete” summary line for that vector.

Export the compact single-line JSON as `manifest` through step → job → reusable-workflow output. Fail on write error or size over 256 KiB UTF-8. Keep human logs and timing in the job summary.

## Required OS result

```sh
go run ./internal/buildgate/civerify shards \
  --contracts docs/design/slice-1-contracts --goos windows --count 4 \
  --sha "$GITHUB_SHA" --run-id "$GITHUB_RUN_ID" --attempt "$GITHUB_RUN_ATTEMPT" \
  --workers "$RUNNER_TEMP/workers.json"
```

Windows/4, Linux/3 and Darwin/2 reducers use `windows`, `linux` and `darwin` respectively. For selected or fallback work, verify the contract checkout HEAD against the tested SHA. Encode one JSON array from the explicit direct `needs`. Each entry contains exactly `slot` (integer from caller table), `result` (native latest conclusion) and `manifest` (that slot's latest output string). Treat values as data.

Require one entry per slot, latest result `success`, a nonempty valid manifest, and matching run ID, SHA, GOOS, slot and count. Accept a producing attempt from 1 through the reducer's attempt inclusive. On a partial rerun GitHub supplies the latest result for each direct dependency. A successful retry can combine with unchanged successful slots from earlier attempts of the same run. Never search historical outputs for a pass. A latest failed, cancelled or missing slot fails even if it previously succeeded. Reject malformed records, wrong field types, missing, extra or duplicate slots, empty assignments and duplicate IDs.

Independently enumerate regular suite JSON files recursively under the tested `vectors/`, excluding `vectors/fixtures/`. Require valid, unique suite names and IDs, and a nonempty active set. Include every ID except explicit `ci:false`. Malformed input or a read failure fails verification. Require the observed IDs to match this inventory exactly once, with all passing except the approved exclusions below. Keep these active pairs in one data-only Go package, `internal/buildgate/slice1policy`, imported by `TestSlice1Exclusions` and the reducer. The worker continues to derive its observed exclusions from the contracts. The reducer has its own inventory enumeration and never imports the worker’s classification or assignment code.

| GOOS | Exact excluded IDs |
|---|---|
| linux | None |
| darwin | `cli-kill-after-send` |
| windows | `cl-launch-seat-workspace`, `cl-launch-unsafe`, `cl-run`, `cli-interrupted`, `cli-kill-after-send` |

On an authorized slice-1 skip require every slot skipped and every manifest empty. Black-box controls start from a valid mixed-attempt capture. Removing a pass, duplicating an ID, inventing an exclusion, changing the run or SHA, or replacing one latest success with failure must each turn its reducer red.

Compiled CLI exits are 0 on success, 2 for usage errors (including invalid i/N) and 1 for execution or evidence failure. Hosted acceptance records native worker start and completion, producing attempt and queue delay separately. The greatest of the four Windows completion-minus-start values must be ≤2,400 seconds including setup.
