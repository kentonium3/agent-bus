# Contract: the equivalence comparison

## Recording

`vectorgate --record DIR` writes one recording per vector ([data model](../data-model.md)). Recording changes no request, wait or order. The directory is owner-only and never uploaded; only the report is.

## Comparing

`go run ./internal/buildgate/harnessdiff --reference A1 --reference A2 --candidate B [--expect faults.json]`

- Two reference runs are required. The tool derives what is noisy only from them.
- **Times** are compared exactly, as milliseconds since the vector's clock began. **Random IDs** become numbers in order of first appearance in the steps. **Records written in one commit** are compared as a set.
- Noise rules are in a committed file. An unused rule fails. A rule that fits only a difference between A and B fails.
- The report lists every vector with its class, and for each one whether it used a batch, skipped a sleep or waited for the pass.
- **Exit 0** only if every vector is `equal` or `clean-up timing`, or is `undecidable` and used no new path.

## The reference

A fixed commit R: today's harness plus the recorder and nothing else. Product code in R and in the final commit must be identical apart from the tagged files and their empty counterparts; a script checks that.

## Seeded faults

| Set | Where they live | Must be caught by |
|---|---|---|
| Heartbeats: beat missing in the middle, last beat missing, one extra, all 1 s late, two actors swapped, sweep skipped, alerts reordered, flush skipped | In the harness's test code, on the synthetic package. Permanent. | A named part of the comparison on a named vector. "Swapped" needs two beating sessions. "Flush skipped" is caught by a counter in the store's test, not by the comparison |
| Waits: the nine product faults of `research/sleeps.md` | A script that patches a scratch copy. Never committed as product code. | The same vector **and step** as with today's harness |

## Runs

| Run | Where | When |
|---|---|---|
| Small comparison with the heartbeat faults | Ordinary tests, every OS | Every PR |
| Full comparison: R twice, final once, slices 1, 4, 4a and 5 | `equivalence.yml`, started by hand, sharded like the gate | Once before the merge, and again when the planner, the batch, the wait rule or the comparison changes (review rule in the README) |
| Fault matrix of the waits, three times | Linux, locally | Once before the merge |
| Slice 1 with old waits and replay | Nightly, Linux | Every night |

A new workflow can only be started by hand once it is on `main`. Before the merge the throwaway measurement PR runs the same jobs, while the runner queue is quiet.
