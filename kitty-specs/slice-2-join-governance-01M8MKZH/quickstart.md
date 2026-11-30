# Quickstart: Slice 2 join and governance complete

Checks a reviewer runs from the repository root (`<repo>/`).

```
go vet ./...
go test ./...
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test ./internal/contracttest/gates -run TestFrozenVectorIDs
go build -o bin/agent-bus ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go run ./cmd/hygiene
```

Scenario walk (managed target, placeholders only):

1. Operator creates a project and publishes revision 1; a worker joins from an unmapped clone,
   sees `choosing_workspace`, chooses "map this clone"; the operator approves; the worker
   acknowledges and has a session; `session status` shows its readiness member.
2. Operator plans and publishes revision 2. The worker's `message send` is
   `acknowledgement_required`; its `message read` shows `instruction_changed`; it runs
   `governance inspect`, then `governance acknowledge`, and the send succeeds.
3. A lead of the project offers a role to an available agent's intent; attach shows the offer;
   the agent declines; a later intent is cancelled with `session cancel`.
4. The worker renews its credential; the old bearer is `unauthenticated`.
5. With the server stopped, the pinned slice-1 fixture store loaded into the root (checksum
   verified), `agent-bus controller migrate` (merged seam) makes a snapshot and leaves a format-2 store whose pending delivery is still
   pending and whose obligation is still open.

The vector run uses `--require-zero-gaps`, as CI does, so a pending vector fails it (N2-7).
