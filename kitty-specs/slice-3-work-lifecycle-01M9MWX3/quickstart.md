# Quickstart: verify slice 3 by hand

These steps run against an isolated Go bus root, using the contract fixture or a scratch root, and never the live bus.

1. **Contract tests.** Build and run them:
   `go build -o /tmp/ab ./cmd/agent-bus && go run ./cmd/contract-test run --cli /tmp/ab docs/design/slice-1-contracts`.
   The new vectors (`work-cancel-begun`, `work-cancel-cooperative-finish`, `work-defer`, `msg-work-related`, `capacity-proposal`, `work-inactive`, `work-assignee-gone`, `st-migrate-format-3-to-4`) all pass, and so do the existing work vectors.
2. **Defer.** As a worker, begin a request, then run `agent-bus work defer --delivery D --no-external-effect`. Then `agent-bus work read --view assigned` shows the delivery pending and `last_defer` set.
3. **Cooperative cancel.** As the lead, run `agent-bus work cancel --request M`. The worker's `message read` shows the related note. `work finish --outcome cancelled` then succeeds.
4. **Inactivity.** With `stall_inactive_seconds` set low in a scratch project policy, begin a request and stay idle. One `inactive` alert reaches the lead. A related progress message resets the clock.
5. **Capacity.** `agent-bus capacity request --role worker --proposed-capacity 2 --reason "..."`, then `agent-bus capacity read` shows the proposal next to an unchanged effective capacity.
