# Quickstart: verifying attach-bounds

Run these from the repository root on the mission branch.

## Go tests (fast, scaled seconds)

```sh
go test ./internal/wake/ -run 'Bound|Answer|Confirm' -count=1
go test ./internal/cli/ -run 'AgentInstruction|Nonce|Answer' -count=1
go test ./internal/contract/ ./internal/schemacheck/ ./internal/contracttest/... -count=1
```

## Contract and pins

```sh
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test ./internal/contracttest/gates -run 'TestFreezeRows|TestSlice4bContractPins|TestFrozenVectorIDs' -count=1
```

Regenerate the pins only after a deliberate contract edit:

```sh
go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows
go test ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins
```

## Vector gate (slow; real 60 s for the handshake vector)

```sh
go build -tags contractclock -o /tmp/ab/agent-bus ./cmd/agent-bus
# format-2 secondary binary: see .github/workflows/ci.yml FORMAT2_PIN
go run ./internal/buildgate/vectorgate --logical-time --bin /tmp/ab/agent-bus --secondary-bin <format2-bin> \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts
```

## Manual check (any machine with a running seat)

1. In the seat, answer a "Confirm this wake channel" prompt with the command it gives. The command exits 0 and prints nothing.
2. Run the same command again. It prints `agent-bus: this wake channel is already confirmed; nothing to do.` and exits 0.
3. Answer an older prompt's command while a newer one is outstanding, for example after restarting the seat. It exits 2 with `channel_answer_stale`.
4. Stop the seat, then run an answer command. Within 3 s it exits 2 with `channel_answer_not_consumed` and names the wake status command.
