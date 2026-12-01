# Quickstart

```bash
export GOTOOLCHAIN=go1.27.4
gofmt -l .
go vet ./... && go test ./... -count=1
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts
go run ./cmd/contract-test validate docs/design/slice-6-contracts
go build -o <notes>/agent-bus-6a ./cmd/agent-bus
# the previous release: the pinned format-2 build
mkdir -p <notes>/format2 && git archive "$FORMAT2_PIN" | tar -x -C <notes>/format2
(cd <notes>/format2 && go build -o <notes>/agent-bus-format2 ./cmd/agent-bus)
go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-6a --secondary-bin <notes>/agent-bus-format2 \
  --select all-ci --require-zero-gaps docs/design/slice-6-contracts
AGENT_BUS_FORMAT2_BIN=<notes>/agent-bus-format2 AGENT_BUS_FORMAT3_BIN=<notes>/agent-bus-6a \
  go test -count=1 -v -run '^TestInstallRollbackRehearsal' ./internal/e2e
```

`FORMAT2_PIN` is the value in `.github/workflows/ci.yml`. Every command uses temporary roots (D5).
