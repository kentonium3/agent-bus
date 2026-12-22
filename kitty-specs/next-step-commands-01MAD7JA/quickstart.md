# Quickstart: check the mission

From the repository root:

```sh
go test ./internal/contract ./internal/messaging ./internal/wake ./internal/cli ./internal/api ./internal/contracttest/...
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-4a-contracts
go build ./... && go vet ./... && go test ./...
```

Then run `vectorgate` for slices 1 and 4a with the same options as `.github/workflows`.

**See the check fail.** Remove `--delivery` from the begin-work builder and run `go test ./internal/cli -run ReturnedCommand`. The test fails and names the command. Put it back.

**See the evidence kept.** Run the `recovery_test.go` membership case: the reply has a null command and `actor: operator`, and the attempt file is still there.
