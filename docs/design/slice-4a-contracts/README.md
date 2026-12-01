# Slice-4a contracts

This live package extends [slice 1](../slice-1-contracts/README.md), which
supplies the common schemas, catalogue, fixtures and current-store-format
anchor. [Surfaces](surfaces.md) defines the operations and MCP contract.
[Contract tests](contract-tests.md) indexes the local vectors.

Run static validation with:

```sh
go run ./cmd/contract-test validate docs/design/slice-4a-contracts
```

The vectors use the slice-1 harness and matching rules. Their `ci: false` flags
stage the preference and status cases for WP02 and the notification cases
for WP03. WP02 enables the managed vector job with the preference and status
implementation. [Slice 4](../slice-4-contracts/README.md) remains deferred.
