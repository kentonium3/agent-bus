# Quickstart

```bash
export GOTOOLCHAIN=go1.27.4
gofmt -l .
go vet ./... && go test ./... -count=1
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-5-contracts
go run ./cmd/contract-test validate docs/design/slice-6-contracts
go build -o <notes>/agent-bus-6b ./cmd/agent-bus
# the previous release: the pinned format-2 build, as in 6a
mkdir -p <notes>/format2 && git archive "$FORMAT2_PIN" | tar -x -C <notes>/format2
(cd <notes>/format2 && go build -o <notes>/agent-bus-format2 ./cmd/agent-bus)
# local selection: all-ci minus the real-manager (service:ci-only) vectors, which are
# excluded rather than counted as gaps, so no unit is registered (post-plan R3 (final), R3-3)
go run ./internal/buildgate/vectorgate --bin <notes>/agent-bus-6b --secondary-bin <notes>/agent-bus-format2 \
  --select all-ci-local --require-zero-gaps docs/design/slice-6-contracts
go test ./internal/service -run Golden -v
```

On CI only (never on a machine that runs a live bus), the service smoke and the
real-manager vectors run with `AGENT_BUS_SERVICE_SMOKE=1` and a per-run
`AGENT_BUS_TEST_UNIT_PREFIX=agent-bus-test-<run id>-`:

```bash
go test -count=1 -v -run '^TestServiceSmoke$' ./internal/e2e
```

`FORMAT2_PIN` is the value in `.github/workflows/ci.yml`. Every command uses temporary roots and test-prefixed units.
