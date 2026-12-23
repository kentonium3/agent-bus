# Quickstart: check the result

```sh
go test ./internal/cli ./internal/api ./internal/wake
go run ./cmd/contract-test validate docs/design/slice-1-contracts
```

By hand, against a test bus only:

1. Acknowledge a first join and lose the reply. Run `agent-bus governance acknowledge --attempt A --discard`. It is refused and names `enroll advance` and `session cancel`.
2. Run `agent-bus enroll advance --conversation C`. The session is saved. Run it again: it goes on with the session, and the attempt is unknown.
3. Repeat step 1, then run `agent-bus session cancel --intent J`. If the bus hadn't created the session, the join ends and the attempt is unknown. Otherwise the cancel is refused, and `enroll advance` recovers the session.
