# Slice-6 contract package

Slice 6a covers release planning, installation, update, status, verification
and rollback.

The [Slice 6b section](surfaces.md#slice-6b-controller-service) defines the
controller service and its role in install operations.

## Layout

| Path | Holds |
|---|---|
| [`package.json`](package.json) | The base package and the vector schema extension. |
| [`catalogue.json`](catalogue.json) | Local catalogue declarations. The thirteen install codes are catalogued in slice 1 and delegated to this package for vector coverage. |
| [`schemas/`](schemas/) | Install response schemas, machine-file schemas and the vector schema extension. |
| [`schemas/local/service-unit.schema.json`](schemas/local/service-unit.schema.json) | The installer's service-unit record. |
| [`schemas/local/controller-run.schema.json`](schemas/local/controller-run.schema.json) | The controller's run record. |
| [`units/`](units/) | Golden unit files compared byte for byte by `internal/service` tests on every OS. |
| [`surfaces.md`](surfaces.md) | Commands, machine files and harness actions. |
| [`contract-tests.md`](contract-tests.md) | Vector index and ownership. |
| [`vectors/`](vectors/) | Install vectors. |

## Harness and matching rules

Use the slice-1 [step execution](../slice-1-contracts/README.md#running-a-step)
and [expectation matching](../slice-1-contracts/README.md#matching-an-expectation)
rules. The vector extension adds `release_fixture`, `install_inspect`,
`store_stamp` and `run_until_marker`, and lets CLI steps supply `env`.
Run install vectors with temporary install and bus roots.

## Base package

The loader inherits slice-1 schemas by `$id`, catalogue entries by code
and fixtures by name. The vector schema replaces the inherited vector
schema at its existing ID through `extends_schemas`. The repo-level
coverage gate checks for a literal CI vector in this package for each
code in [the delegation list](../slice-1-contracts/coverage-delegation.json).

Rollback across a migration requires the committed rows since the
migration intent to form a single chain from that invocation. The chain
starts at the recorded pre-update format, uses the same snapshot path
throughout, links each row's generations and accounts for all rows in
that range. Its last generation is the rollback ceiling. Ambiguous
evidence requires a forward fix (R3-1, lead ruling 10:29Z).

## Offline validation

From the repository root, with the complete package:

```sh
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-6-contracts
```
