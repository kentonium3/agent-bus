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

# The 210 CI vectors against the binary (Corrected 2026-11-29 per lead rulings (CR-5, CR-6, CR-7 approved); 209 before CR-5), product failures reported apart from harness gaps
# (criterion 2; revised 2026-11-29, post-plan round 1 #16). Exit 1 only on a product failure.
go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci docs/design/slice-1-contracts

# First integrated path only (vectors with no CLI step of their own)
go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select http-only docs/design/slice-1-contracts

# Linked modules (criterion 3): exactly go.etcd.io/bbolt and golang.org/x/sys
go version -m bin/agent-bus

# Live-check runbook, dry run only (criterion 5 needs the orchestrator's real run with --guard evidence)
sh scripts/live-check.sh --dry-run --bin bin/agent-bus --root <empty-dir> --hat <hat> --port <free-port>
```
