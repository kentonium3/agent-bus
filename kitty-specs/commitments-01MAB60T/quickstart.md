# Quickstart: Commitments and the absence ladder

Run this through the built binary against a scratch bus, never the live root. Small thresholds make it quick. Publish a policy whose `expiry` sets `commitment_window_seconds: 60`, `commitment_unresponsive_windows: 1`, `commitment_abandoned_seconds: 120`, `commitment_away_limit_seconds: 300` and `lead_absent_seconds: 30`.

1. **Lead creates a commitment** for worker seat A, tracking the mission's work ref:
   `agent-bus commitment create --conversation C --owner-seat worker-a --tracks mission-x --statement "Carry mission X until it merges" --json`.
   The result shows `cm-…`, stage `none` and `clock_start`. Worker A could create the same commitment for its own seat; it cannot create one for `worker-b` (`forbidden`).
2. **Progress, tagged:** worker A runs `agent-bus message send --conversation C --kind progress --relates-to cm-… --body-file -`. It goes to the lead, and `agent-bus commitment read --conversation C --commitment cm-… --json` shows a new `clock_start`. An untagged progress message changes nothing.
3. **Progress, tracked:** the lead assigns work with `--work-ref mission-x`, and the worker begins it. Each step restarts the clock. A `work_ref` of `mission-x-2` does not (equality only).
4. **Quiet:** wait one window. Worker A's session gets one `commitment_quiet` alert (a prompt), and the lead gets one naming the commitment. If worker A is gone, only the lead is told, with `owner_unreachable: true`.
5. **Unresponsive, then abandoned:** wait one more window. The lead gets `commitment_unresponsive`, and `controller status` shows one `manager/operator_steps` record. Two minutes later the lead gets `commitment_abandoned`, a reassignment proposal. `work read` and `seat status` show nothing changed.
6. **Pause:** the operator runs `agent-bus commitment pause --commitment cm-… --reason "host maintenance"`. No stage is entered while paused. `commitment resume` restarts the clock. A pause left for the away limit ends in `commitment_abandoned`.
7. **Keep:** worker A runs `agent-bus commitment keep --conversation C --commitment cm-… --evidence-ref <merge-sha>`. Without `--evidence-ref` it is refused. The lead may instead run `commitment withdraw … --reason T`.
8. **Lead absent:** with an active commitment, stop the lead's heartbeat. After the lease plus 30 s there is one `lead_absent` operator step, and the next lead to acknowledge receives the retained alert. A lead back within 30 s raises nothing.
9. **Roster:** `agent-bus project roster --conversation C --role worker --json` shows `commitments: ["cm-…"]` on worker A while the commitment is active.

Owning vectors (proposed in the [plan](plan.md)), with the contract clock for the timed ones:

```
go run ./cmd/contract-test run --cli <bin> --logical-time --only commitment-ladder docs/design/slice-1-contracts
```

Run the others the same way: `commitment-create`, `commitment-end`, `commitment-progress`, `commitment-quiet`, `commitment-pause`, `commitment-restart`, `lead-absent` and `roster-commitments`.
