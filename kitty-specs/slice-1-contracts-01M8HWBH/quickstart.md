# Quickstart: Slice 1 contract freeze

All commands run from the repository root.

```sh
# Validate the frozen package (exits 1 on any error)
go run ./cmd/contract-test validate docs/design/slice-1-contracts

# Validate the deferred slice-4 package (errors are warnings, exits 0)
go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts

# Run the vectors; with no target, every vector reports pending and the exit code is 0
go run ./cmd/contract-test run docs/design/slice-1-contracts

# Phase 4: managed run, where the runner starts a fresh server per vector from the binary under test
go run ./cmd/contract-test run --cli ./agent-bus docs/design/slice-1-contracts

# Self-tests, negative controls and gates
go vet ./... && go test ./...

# Hygiene
go run ./cmd/hygiene
```
