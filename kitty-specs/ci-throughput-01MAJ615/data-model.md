# CI decisions and results

## Family decision

The selector emits the tested `sha` and seven `families` fields. Each field names its family in both the key and value, e.g. `"slice5":"omit:slice5"` or `"slice5":"run:slice5"`. For a PR to the permitted base (delivered value `main`), the inline workflow shell checks exit 0 and uses the runner's `jq -e` to verify the event SHA and all seven exact value pairs before publishing. Every other base, event or invalid decision runs full. [Selection contract](contracts/path-rules.md)

Compute each job’s work decision once. Only its own omission string can omit its work. On prose PRs `omit:test` applies only to macOS and Windows. Ubuntu always executes the full test job, including hygiene. Any Go change runs all three test rows. The companion runs independently on PRs and main pushes. On schedule and dispatch the three test rows supply its frozen validation and index coverage.

## Shard results and weights

Each successful slot emits one [result](contracts/shard-result.schema.json) identified by run ID, tested SHA, GOOS, slot and count. The producing attempt records provenance. The reducer consumes each direct dependency’s latest native conclusion and output. Accept a successful earlier attempt for the same run and SHA. A later failure wins over an earlier pass. Each OS must account for every active ID exactly once as passed or approved for exclusion.

The [weights](contracts/weights.schema.json) are per-OS seconds. Seed entries of 8 seconds or more from the supplied costs; unlisted IDs cost 2 seconds. Test all keys against active IDs. The [shard contract](contracts/shard-cli.md) defines stable assignment, the shared exclusion pin and the independent inventory check.

## Timing

Record native start, completion and queue delay for each hosted slot, with the producing attempt. The longest Windows completion-minus-start interval must be ≤2,400 seconds including setup. Report waiting for prerequisites separately from eligible runner queue delay.
