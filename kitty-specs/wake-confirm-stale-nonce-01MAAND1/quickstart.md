# Quickstart: verify the fix

```sh
gofmt -l internal/ cmd/
go test ./internal/wake/ -count=1 -timeout 300s
go test ./internal/contracttest/gates/ -run 'TestFreezeRows' -count=1
go test ./internal/cli/ -run TestAgentInstructionCommandsParse -count=1
go test ./... -count=1
```

Red check for the backlog test: with the `found` term restored in `live()`'s re-prompt condition, the backlog test and the confirmed-stays-confirmed test fail within their bounded windows (they do not hang).

Manual check after installation (operator, not part of the PR): on a seat, collect two or more confirmation prompts, answer only the newest, then run `agent-bus wake status --conversation <C>` and expect fresh readiness and no further prompt.
