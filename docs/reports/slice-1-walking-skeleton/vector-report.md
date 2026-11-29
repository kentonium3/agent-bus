# Slice 1 vector report

## How it was run

```sh
export GOTOOLCHAIN=go1.27.4
go build -o bin/agent-bus ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci docs/design/slice-1-contracts
```

- OS: `linux`; Go toolchain `go1.27.4`; binary built outside the lane.
- Commit: `288e3d7` plus the uncommitted WP15 change set (the commit that carries this report follows it).
- Date (UTC): 2026-11-29.
- The package holds 214 vectors, 4 of them `ci: false`, so the selection is 210.

## Counts

| selected | passed | product failures | harness gaps |
|---|---|---|---|
| 210 | 209 | 1 | 0 |

Runner totals: passed 209, failed 1, pending 0, total 210.

Earlier runs on the same day, for the record: baseline before the WP15 fixes 208 passed, 2 failures (`rec-rejoin-rotation-lost`, `cli-interrupted`), 0 gaps; after the first fix pass 209 passed, 1 failure. `hc-too-large` failed in 6 of 20 isolated runs before the fix and in 0 of 20 after it.

## Harness gaps

None. No vector is pending, so there is no pending reason to record. `id-register-other-bearer` runs to a pass because the stopped-store access has landed.

| id | file | reason | harness limit class |
|---|---|---|---|

## Product failures

| id | file | step | owner | disposition |
|---|---|---|---|---|
| `rec-rejoin-rotation-lost` | `vectors/cli-recovery.json` | `/vectors/0/steps/6` | frozen vector (lead ruling needed) | Open. The CLI now returns the replayed `ok` join (step 5 passes). Step 6 is a `message read` by actor `worker3`, which has no CLI state in the `team_cli` fixture, so the CLI answers `credential_missing`. Every other step in the vector uses actor `worker`. With the step's actor changed to `worker` in a scratch copy of the package, the vector passes. The frozen vector needs a contract change, not a product change. |

## Not in CI

Signed off by the orchestrator's rehearsal run: `lx-expired-before-sweep`, `st-request-expiry`, `rh-power-loss`, `rh-durable-publication`.

## Sign-off still open

- `vectorgate --select all-ci --require-zero-gaps`: 210 passed, 0 gaps (orchestrator).
- Done criterion 2, after the harness mission merges (orchestrator).
- The 4 rehearsals (orchestrator).
- A real `scripts/live-check.sh` run with `--guard` and `--guard-port` evidence (orchestrator). WP15 ran the script only with `--dry-run` and on refusal paths.
- The `rec-rejoin-rotation-lost` step 6 actor, above.

## Size and module evidence

Production lines per component (`go test -v -run TestSizeGate ./internal/buildgate`), against the high estimates:

| component | measured | gate |
|---|---|---|
| contract | 1064 | 1100 |
| platform | 418 | 1140 |
| storage | 1151 | 1160 |
| identity | 578 | 1700 |
| governance | 588 | 1600 |
| membership | 1823 | 3200 |
| messaging | 1796 | 3200 |
| roster | 258 | 500 |
| manager | 472 | 700 |
| status | 280 | 1600 |
| api | 1086 | 1500 |
| cli | 3026 | 3200 |
| install | 619 | 5200 |
| launcher | 117 | 2300 |
| wake | 866 | 1900 |
| total | 14142 | 30000 |

Excluded test tooling, reported apart: `internal/storage/stoppedstore` 185, `internal/contract/shapetest` 360, `internal/buildgate` 199, `internal/e2e` 0.

`go version -m` of the product binary lists two third-party modules and nothing else:

```
dep	go.etcd.io/bbolt	v1.4.3
dep	golang.org/x/sys	v0.29.0
```

`TestSizeGate`, `TestLinkedModules` and `TestImportGraph` pass.

## PR text

### Summary

One binary, 28 server operations from one bbolt store, local operations, attach and the CLI. Two third-party modules are linked: `go.etcd.io/bbolt` and `golang.org/x/sys`.

### Decisions and contract changes

- **N1.** A request-time `session_lease` expiry raises its `delivery_stalled` alerts in the refused request's transaction, through the same transition function as the sweep (confirmed by the lead; CR-2 records it in surfaces.md).
- **N4.** `bearers.json.lock` is created owner-only (0600 on POSIX, an owner-only DACL on Windows) and checked like the store. A wrong mode is `unsafe_location`, role `bearer_store`.
- **N6.** The step-3 `state_conflict` on `session.join` carries `agent-bus session leave --conversation <C>` (CR-1). The CLI's stderr line remains only for a session-bearer `forbidden` join when status confirms the exact stored session is live.
- **CR-1.** surfaces.md "Join flow" step 3 next step; vectors `join-one-live-session`, `join-live-conflict`, `join-conversation-per-agent`.
- **CR-2.** surfaces.md "What a refusal writes" includes the stall alerts of the claim stalls.
- **CR-3.** Per-conversation policy cache `$XDG_STATE_HOME/agent-bus/policy/<C>.json`; attach logs a fallback to the documented timers when it is missing. Follow-up issue #10 (slice 2).
- **CR-4.** `idle_since` is kept in memory by membership and seeded at restart from each idle session's `updated_at`, so a status or roster read just after a restart shows `idle_since` reset to that value. Every vector ignores `idle_since`.
- **CR-5.** Vector `id-register-other-bearer`: operator and base bearers on `identity.register` get the opaque 401. 214 vectors, 210 in CI. Mission B's C15 frozen-id list is reconciled by whichever mission merges second.
- **Readings of silent contract text** are listed in freeze.md, with the vector that settled each.

### Fixes found by the full vector run

- A join that recovers a lost rotation reply returns the replayed result instead of sending the join again with the promoted session bearer (`rec-rejoin-rotation-lost`, `bearer-concurrent-rejoin` hand-in).
- A held stdin no longer outlives SIGINT; the CLI answers `interrupted` (`cli-interrupted`).
- An oversized request body is drained up to a cap before the 413 is sent, so the client finishes writing and reads the answer (`hc-too-large`).
- Two concurrent joins on one bearer store no longer lose a pending secret to the pending sweep.
- `TestRegistrationOpaque401` runs in the default build and covers the no-bearer case; `TestTransportTable` asserts all 28 routes.

### Measured sizes

See the size table above: every one of the 15 gated components is at or below its high estimate; the total is 14142 of 30000 lines.

### Vectors

209 of 210 CI vectors pass, 0 harness gaps, 1 open item (`rec-rejoin-rotation-lost` step 6, a frozen-vector actor, see "Product failures"). Open sign-off rows are listed above.

### Live check

`scripts/live-check.sh` exists and its dry run lists the 13 steps. The real run is the orchestrator's, with `--guard` and `--guard-port` evidence.
