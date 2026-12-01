# Quickstart

```bash
export GOTOOLCHAIN=go1.27.4
gofmt -l .
go vet ./... && go test ./... -count=1
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts
go build -o <notes>/agent-bus-5b ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-5b --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-5b --select all-ci --require-zero-gaps docs/design/slice-5-contracts
```
