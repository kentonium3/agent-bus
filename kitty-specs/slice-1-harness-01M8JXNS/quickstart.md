# Quickstart: Slice 1 contract-test harness

From the repository root:

```sh
go vet ./...
go test ./...
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts

# Build a target: the product, or the test-tree stub (never shipped).
go build -o <tmp>/agent-bus ./cmd/agent-bus
go build -o <tmp>/agent-bus ./internal/contracttest/run/testdata/stubtarget

# Managed run of the whole package, as JSON:
go run ./cmd/contract-test run --cli <tmp>/agent-bus --json docs/design/slice-1-contracts > <tmp>/report.json

# One vector:
go run ./cmd/contract-test run --cli <tmp>/agent-bus --only cli-lost-reply docs/design/slice-1-contracts
```

Expected after the mission: every result is `passed` or `failed`, except the four
`ci: false` vectors, which report `pending` with the rehearsal action they need
(agent-bus#8). A conforming run therefore still exits 1, because of those four pending
results. Grade a run from the JSON report by vector id and outcome, not by exit code.

Against the stub, the `root` fixture, `cl-install-tuple` and `cl-run` pass; most other
vectors fail in `team` setup, which the stub does not implement.

Timing: the 5-minute budget (NFR-001) applies to `go test ./...`. A full run against the
real binary takes longer: the CI vectors hold about 317 s of `wait` steps alone.
