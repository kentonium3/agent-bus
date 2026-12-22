# Quickstart: verifying the follow-ups

Build a contract-clock binary and run the gates as CI does (see `.github/workflows/ci.yml` :126, :144, :308, :404 for the exact lines, including the format-2 secondary binary):

```bash
go vet ./...
go test ./...
go test -tags contractclock ./internal/api ./internal/contracttest/clockwire
go build -tags contractclock -o /tmp/ab/agent-bus ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin /tmp/ab/agent-bus \
  --secondary-bin /tmp/ab/agent-bus-format2 --select all-ci --require-zero-gaps \
  docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate
```

Fail-first evidence for FR-001 and FR-002: build the same binary from main `063f615a` in a scratch worktree (not `git stash`) and run only the new steps; save the failing output in the WP activity log.

Behaviour checks by hand:
1. Declare a wait, `wait renew` to the same deadline: `renewals` stays 0. Renew later within the cap: `renewals` becomes 1.
2. Declare on a commitment with a retry key, keep the commitment, re-send the declaration with the same key: the saved receipt comes back.
