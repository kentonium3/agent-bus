# Quickstart: verify R2-4

```bash
export GOTOOLCHAIN=go1.27.4
go test ./... -count=1   # includes the contract and frozen-vector-ID gates
go test ./internal/governance/ -run 'Exception' -count=1
go test ./internal/api/ -run 'TestRestoreSlice2' -count=1
go build -o build/agent-bus-r24 ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin build/agent-bus-r24 --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate --bin build/agent-bus-r24 --select all-ci --require-zero-gaps docs/design/slice-5-contracts
```

Expected: `gov-exception-deny-first` and `gov-exception-allow-first` pass (a send from the denied base is `forbidden`, and from the other base `ok`); the new restore test passes; every prior vector passes.
