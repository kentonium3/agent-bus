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

Slices 5 and 6 (added 2026-12-22, post-plan review finding 4), as CI runs them (ci.yml ~:521, ~:608):

```bash
go run ./internal/buildgate/vectorgate --logical-time --bin /tmp/ab/agent-bus \
  --secondary-bin /tmp/ab/agent-bus-format2 --select all-ci --require-zero-gaps \
  docs/design/slice-5-contracts
go run ./internal/buildgate/vectorgate --bin /tmp/ab/agent-bus \
  --secondary-bin /tmp/ab/agent-bus-format2 --select all-ci --require-zero-gaps --require-opt-in \
  docs/design/slice-6-contracts
```

Fail-first evidence for FR-001 and FR-002: build the same binary from main `063f615a` in a scratch worktree (not `git stash`) and run the whole affected vector file against it (amended 2026-12-22: whole vector, not only the new steps, so fixtures and bindings exist); save the failing step names and output in the WP activity log.

Behaviour checks by hand:
1. Declare a wait, `wait renew` to the same deadline: `renewals` stays 0. Renew later within the cap: `renewals` becomes 1.
2. Declare on a commitment with a retry key, keep the commitment, re-send the declaration with the same key: the saved receipt comes back.
3. (Added 2026-12-22, option A.) Declare on a held request, move the lease to another holder, re-send as the old holder: `state_conflict`, and the new holder's waits, hold and lease are unchanged.
