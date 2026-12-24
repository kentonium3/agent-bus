# Contract: the equivalence comparison

## Recording

`vectorgate --record DIR` writes one recording per vector ([data model](../data-model.md)). Recording changes no request, wait or order. The directory is owner-only and never uploaded; only the report is.

## Comparing

`go run ./internal/buildgate/harnessdiff --reference A1 --reference A2 --candidate B [--expect faults.json]`

- **Inventory first:** vectors, steps with their positions, process starts, store dumps and path witnesses must match the expected list. Missing, double or empty evidence fails.
- Two reference runs are required. The tool derives what is noisy only from them, one observation at a time. Everything else in the vector is still compared, and a difference that only B shows always fails.
- Whether a vector used a new path is worked out from its schedule, not taken from B's own label.
- **Times** are compared exactly, as milliseconds since the vector's clock began. **Random IDs and credentials** get typed one-to-one names; relationships between them are kept. **Order inside one commit** is ignored only for alerts that tie in class, rule and time, and their number must match.
- Noise rules are in a committed file. An unused rule fails. A rule that fits only a difference between A and B fails.
- **Clean-up and beats:** a different deletion, a missing pass or a changed beat result fails, unless the recordings of both reference runs show the same variation.
- The report lists every vector: classes, batches, skipped sleeps, awaited passes. Excluded vectors are listed and not counted as equal.
- **Exit 0** only if every observation is `equal`, or is `undecidable` in a vector that used no new path.

## The reference

A fixed commit R: today's harness plus the recorder and nothing else.

- **Pinned with it:** the base, the final commit, the old binaries and the list of vectors per system, taken from the gates.
- **Product code** may differ only in the tagged files, their empty counterparts and a reviewed list of exact lines in `api/run.go` and `status/maintain.go`. A script checks that.
- Recording must not change results: R with and without it catches the same timing faults.
- If `main` changes the harness or the product before the proof, R is rebuilt and its two runs are repeated.

## Seeded faults

| Set | Where they live | Must be caught by |
|---|---|---|
| Heartbeats: beat missing in the middle, last beat missing, one extra, all 1 s late, two actors swapped, credentials exchanged, sweep skipped, alerts reordered, slow, oversized or cancelled answer, flush skipped | In the harness's test code, on the synthetic package. Permanent. | A named part of the comparison on a named vector. "Swapped" and "credentials exchanged" need two beating sessions, "reordered" two alerts with a required order. "Flush skipped" has its own test on the real route |
| Waits: the nine product faults of `research/sleeps.md` | A script that patches a scratch copy. Never committed as product code. | The same vector **and step** as with today's harness |

For every fault: a passing run without it, evidence that it fired, and the expected first difference. A timeout at the right step is not enough.

## Runs

| Run | Where | When |
|---|---|---|
| Small comparison with the heartbeat faults | Ordinary tests, every OS | Every PR |
| First delivery: R twice, final once, every vector with a batch; all others must show an unchanged path | `equivalence.yml`, started by hand, every system | Before its merge |
| Second delivery: R twice, final once, slices 1, 4, 4a and 5 | The same, sharded | Once before the merge, and again when the planner, the batch, the wait rule or the comparison changes (review rule in the README) |
| Fault matrix of the waits, three times | Linux, locally | Once before the merge |
| Slice 1 with old waits and replay | Nightly, Linux | Every night |

A new workflow can only be started by hand once it is on `main`. Before the merge the throwaway PR runs the same jobs on the final commit, while the runner queue is quiet. R, R and the final commit get the same vectors on the same machine and are compared there. R keeps the 15-minute limit.
