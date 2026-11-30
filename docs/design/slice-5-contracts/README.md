# Slice-5 contract package

**Status.** Contract package for slice 5, status and operations. CI validates
the complete package without `--deferred`.

## Contents

- [Layout](#layout)
- [Harness and matching rules](#harness-and-matching-rules)
- [Base package](#base-package)
- [Offline validation](#offline-validation)

## Layout

| Path | Holds |
|---|---|
| [`catalogue.json`](catalogue.json) | Slice-5 catalogue additions. All current codes and warnings come from the base package. |
| [`package.json`](package.json) | The base package and the vector schema extension. |
| [`surfaces.md`](surfaces.md) | Status, the status page, telemetry, retention, snapshot, restore, compaction and migration reporting. |
| [`contract-tests.md`](contract-tests.md) | The frozen index of 75 vectors in 8 suites, with an owner WP per suite. |
| [`schemas/`](schemas/) | 13 local schemas. Twelve specify slice-5 operations and local files, and one extends the base vector schema. |
| [`vectors/`](vectors/) | 75 vectors in 8 suites named `status`, `logs`, `snapshot`, `operator-refusals`, `restore`, `compact`, `migrate-report` and `retention`. Of these, 68 run in CI. |

## Harness and matching rules

Use the slice-1 [harness](../slice-1-contracts/README.md#the-harness),
[step execution rules](../slice-1-contracts/README.md#running-a-step),
and [expectation matching rules](../slice-1-contracts/README.md#matching-an-expectation).
The [slice-5 harness actions](surfaces.md#harness-actions-slice-5) extend the
local vector schema. The [slice-1 coverage rules](../slice-1-contracts/README.md#coverage-rules)
apply within this package.

## Base package

The `base` in [`package.json`](package.json) names the slice-1 contract
package relative to this directory. The loader inherits schemas by `$id`,
catalogue entries by code, and fixtures by name. The vectors use the
inherited `root`, `project`, `team`, and `team_cli` fixtures directly.

A local declaration that duplicates an inherited identifier is a load error.
The `extends_schemas` list permits the vector schema to replace the inherited
schema under its existing `$id`. The local vector schema adds the five
slice-5 harness actions. Coverage for inherited catalogue entries and response
schemas is checked in their declaring package. Each package validates its own
suite and index.

## Offline validation

From the repository root:

```sh
go run ./cmd/contract-test validate docs/design/slice-5-contracts
```
