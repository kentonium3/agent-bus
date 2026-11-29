# Slice-5 contract package

**Status.** Contract package for slice 5, status and operations. CI validates
the complete package without `--deferred`.

## Contents

- [Layout](#layout)
- [Harness and matching rules](#harness-and-matching-rules)
- [Snapshots](#snapshots)
- [Offline validation](#offline-validation)

## Layout

| Path | Holds |
|---|---|
| [`catalogue.json`](catalogue.json) | The slice-5 subset of the slice-1 catalogue with 22 result codes and the warning asserted by the team fixture. |
| [`surfaces.md`](surfaces.md) | Status, the status page, telemetry, retention, snapshot, restore, compaction and migration reporting. |
| [`contract-tests.md`](contract-tests.md) | The frozen index of 71 vectors in 7 suites, with an owner WP per suite. |
| [`schemas/`](schemas/) | 47 schemas in the complete package. The 35 shared schemas include the vector schema adapted for slice 5. The other 12 specify slice-5 operations and local files. |
| [`vectors/`](vectors/) | 71 vectors in 7 suites named `status`, `logs`, `snapshot`, `restore`, `compact`, `migrate-report` and `retention`. |
| [`vectors/fixtures/`](vectors/fixtures/) | 4 setup fixtures named `root`, `project`, `team` and `team_cli`. |

## Harness and matching rules

Use the slice-1 [harness](../slice-1-contracts/README.md#the-harness),
[step execution rules](../slice-1-contracts/README.md#running-a-step),
and [expectation matching rules](../slice-1-contracts/README.md#matching-an-expectation).
The [slice-5 harness actions](surfaces.md#harness-actions-slice-5) extend the
local vector schema. The [slice-1 coverage rules](../slice-1-contracts/README.md#coverage-rules)
apply within this package.

## Snapshots

The shared schemas in this package are verbatim copies of the slice-1 files
at `8df45d9f`, except for the slice-5 additions to the copied
`schemas/vector.schema.json`. Slice-5 operation and local-file schemas are
defined here. Each package loads its own schemas, so the shared schema ids
can occur in both packages.

Borrowed response schemas are omitted because the coverage gate would
require vectors for every code of each borrowed operation. A borrowed
operation's step uses `urn:agent-bus:contract:envelope:1` for `expect.schema`
and still asserts its expected body. The four fixtures are slice-1 copies
from the same revision with only this `expect.schema` substitution.

The second mission to merge reconciles these snapshots with slice 2's
in-place edits.

## Offline validation

From the repository root:

```sh
go run ./cmd/contract-test validate docs/design/slice-5-contracts
```
