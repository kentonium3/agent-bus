# Quickstart: check the change

Run from the repository root.

1. Focused tests:
   `go test ./internal/platform ./internal/cli ./internal/wake`, then the new tests in them with `-count=20`
2. Acceptance tests with forced delays:
   `go test ./internal/api -run 'Attach' -count=20`
3. Contract and size gates:
   `go test ./internal/contracttest/... ./internal/buildgate`
4. By hand, in a scratch client profile and a scratch bus (never a live one):
   1. Start `attach` for a conversation with a pending join.
   2. Acknowledge, and kill the acknowledging process after the bus commits.
   3. Run `agent-bus wake status --conversation C`. Expect `acknowledgement_unsettled` with `needs_action`.
   4. Run the command it gives. Expect the same `attach` process to go live.
