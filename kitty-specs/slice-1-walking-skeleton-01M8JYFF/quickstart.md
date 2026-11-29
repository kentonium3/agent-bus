# Quickstart: Slice 1 walking skeleton

All commands run from the repository root with `GOTOOLCHAIN=go1.27.4`.

```sh
# Build the binary
go build -o bin/agent-bus ./cmd/agent-bus

# Unit tests, shape conformance and gates (size, linked modules, import graph)
gofmt -l . && go vet ./... && go test ./...

# Measured size per component, for the PR
go test -v -run TestSizeGate ./internal/buildgate

# Offline validation of the frozen package (criterion 1)
go run ./cmd/contract-test validate docs/design/slice-1-contracts

# Every CI vector against the binary: the runner starts a fresh server per vector (criterion 2)
go run ./cmd/contract-test run --cli bin/agent-bus docs/design/slice-1-contracts

# Linked modules (criterion 3): exactly go.etcd.io/bbolt and golang.org/x/sys
go version -m bin/agent-bus

# Live-check runbook, dry run (criterion 5; the orchestrator runs it for real)
sh scripts/live-check.sh --dry-run --bin bin/agent-bus --root <empty-dir> --hat <hat> --port <free-port>
```
