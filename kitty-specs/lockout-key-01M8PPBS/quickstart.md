# Quickstart: verify the lockout change

1. `go test ./internal/identity/... ./internal/api/... ./internal/cli/...`
2. `go build -o bin/agent-bus ./cmd/agent-bus && go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci --require-zero-gaps docs/design/slice-1-contracts` (and slice-5).
3. Read `identity-lockout.json`: the per-class vectors, the shared-route vector, the expired and renewed-away vectors.
4. `go test -count=1 -v -run TestSizeGate ./internal/buildgate`: api ≤ 1,650.
