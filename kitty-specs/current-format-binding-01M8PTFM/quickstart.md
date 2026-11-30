# Quickstart: verify the binding

```bash
export GOTOOLCHAIN=go1.27.4
gofmt -l .
go test ./... -count=1
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts   # 0 current-format advisories after WP02
go build -o <notes>/agent-bus-cfb ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-cfb --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-cfb --select all-ci --require-zero-gaps docs/design/slice-5-contracts
```
