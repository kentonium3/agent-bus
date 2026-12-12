# Agent Bus

Agent Bus is a local-first message bus and control suite for coordinating AI coding agents across machines, written in Go. It is in early development. See [the design docs](docs/design/).

```sh
go build ./cmd/agent-bus
go test ./...
```

The public-repo hygiene gate blocks secrets, tokens, credential and token paths, tailnet names, and IP addresses outside the scanner's allowed ranges. Run `go run ./cmd/hygiene` before pushing. CI also checks commit messages and added lines with `--range`. Keep documentation and examples generic. To check extra blocking patterns, point `AGENT_BUS_HYGIENE_PATTERNS_FILE` at a private file outside the repository.
credential_path flags a rooted location of a credential file; names and relative examples are fine.

## Work

Use `work read` to inspect obligations, then `message read` for the request and
related discussion. Reads do not consume work. Stall alerts report work that is
not begun, inactive, held by a lost holder, or assigned to a gone assignee; they
never reassign or re-execute it.

### Work actions

| Action | Effect on the obligation |
|---|---|
| Read: `work read`, `message read` | Inspect without closing or beginning work. |
| Begin: `work begin` | The assignee takes the execution claim; the obligation stays open. |
| Discuss: `message send --relates-to M` | Send `question`, `progress` or `blocker` to the other party; never closes work. Only related progress from the assignee on leased work resets inactivity. |
| Defer: `work defer --delivery D --no-external-effect` | The current holder declares no external effect started; returns work to pending, restarts the not-begun clock and retains the open obligation and capacity reservation. |
| Finish: `work finish --request M --outcome completed\|failed\|cancelled` | The assignee closes with its honest outcome under claim and recovery guards. `cancelled` requires a recorded cancellation request. |
| Cancel: `work cancel --request M [--reason R]` | The current requester or current lead closes pending work immediately; for leased or stalled work, requests cooperative cancellation and leaves the obligation open. |
| Force cancel: `work cancel --request M --force [--reason R]` | Closes never-begun pending work immediately. After a begin, requires the assignee to be gone, left or retired, or the delivery to be stalled; records the external effect as unknown. |

Only a guarded finish or an authorized cancellation closes an obligation.
Reads, transport acknowledgements, discussion replies, progress, questions,
blockers and wake notifications never close one. Open work never expires.

### Known limitations

- PP-1: work leased before upgrading has no inactive deadline until its next begin or related progress.
- After an assignee returns, a `not_begun` alert already fired in that pending period dedupes the re-armed one.
- The cancellation notice body says "The requester asks you to stop" even when a lead cancels.
- `--force` is stricter than cooperative cancel for deferred pending work.
- A same-project caller of `work cancel` can tell that a request ID exists (`forbidden` versus `not_found`); the contract requires this.
- Lead fallback for related discussion lists candidates by the request's stored role.
- The `blocked` synonym is refused with `--relates-to`.
- The MCP `message.send` tool does not yet accept `relates_to`; use the CLI (#182).
- Capacity proposals and work-read facts are not in this release (#182).
- `snapshotMetadata` (`internal/storage/migration.go`) no longer refuses a store missing `messaging/messages` before snapshotting; the final strict check still refuses.
- `inactive` picks up a policy threshold change when it fires; `not_begun` keeps the deadline captured at assign.
