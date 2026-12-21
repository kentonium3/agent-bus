# Quickstart: verifying Mission A follow-ups

```sh
go test -count=1 ./internal/wake ./internal/membership
go test -count=1 ./internal/contract ./internal/cli ./internal/contracttest/... ./internal/buildgate
for s in 1 4 4a 5 6; do go run ./cmd/contract-test validate docs/design/slice-$s-contracts; done
```

The wake vector alone:

```sh
go build -tags contractclock -o "$SCRATCH/agent-bus" ./cmd/agent-bus
go run ./cmd/contract-test run --cli "$SCRATCH/agent-bus" --logical-time --only wake-notify-no-cache docs/design/slice-4a-contracts
```

To check the margin, copy `docs/design/slice-1-contracts` and `docs/design/slice-4a-contracts` side by side into a scratch folder, set step 6 of the vector to 8 seconds in the copy, and run it again. It passes with the new numbers. With the old ones it failed when measured (research R-03), but that failure depends on timing, so the fixed check is the scheduled margin in plan D-3.
