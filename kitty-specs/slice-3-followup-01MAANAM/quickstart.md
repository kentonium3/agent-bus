# Quickstart: Slice 3 follow-up

Through the built binary, against a scratch bus (never the live root):

1. **Capacity proposal** — as a worker: `agent-bus capacity request --conversation C --role worker --proposed-capacity 3 --reason "two parallel reviews" --json`; then `agent-bus capacity read --conversation C --json` shows the proposal and `effective` for each role; `agent-bus project roster` is unchanged.
2. **Work-read facts** — assign work, begin it, then as the lead `agent-bus work cancel --conversation C --request M --reason "superseded"`; `agent-bus work read --conversation C --json` shows `cancellation`. Defer another begun request and read `last_defer`. Let begun work idle past the inactivity threshold and read `stall: {rule: inactive, since}`.
3. **MCP** — list tools from the attach channel: 22 tools, including `work_defer`; call `work_cancel` without `force` on begun work and see it stay open with a cancellation request.
4. **Retained not_begun** — covered by the `work-assignee-gone` vector on a test harness; not a manual step.

Run the owning vectors: `go run ./cmd/contract-test run --cli <bin> --only capacity-proposal docs/design/slice-1-contracts` (and `work-read-facts`, `work-assignee-gone`).
