# Quickstart: Slice 1 contract-test harness

From the repository root:

```sh
go vet ./...
go test ./...
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts

# Managed run against a built binary (the product, or the test-tree stub):
go build -o <tmp>/agent-bus ./cmd/agent-bus
go run ./cmd/contract-test run --cli <tmp>/agent-bus --json docs/design/slice-1-contracts

# One vector:
go run ./cmd/contract-test run --cli <tmp>/agent-bus --only cli-lost-reply docs/design/slice-1-contracts
```

Expected after the mission: every result is `passed` or `failed`, except the four
`ci: false` vectors, which report `pending` with the rehearsal action they need.
