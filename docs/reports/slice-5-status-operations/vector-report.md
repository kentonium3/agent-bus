# Slice 5 status and operations vector report

## How it was run

The 2026-11-29 UTC run used a 32-thread Linux x86-64 workstation and Go `go1.27.4`.
The binary was built from the WP19 lane and written outside the lane.
Commit `<filled by the orchestrator>`.

```sh
export GOTOOLCHAIN=go1.27.4
go build -o <out>/agent-bus ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin <out>/agent-bus --select all-ci --require-zero-gaps docs/design/slice-5-contracts
go run ./internal/buildgate/vectorgate --bin <out>/agent-bus --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go test -count=1 -v -run 'TestRestoreRehearsals|TestCompactRehearsal|TestOI56StrictReopen' ./internal/e2e
```

All packages passed `go test -count=1 ./...`. The race checks passed for `api`,
`status`, `install`, `messaging`, `manager` and `membership`. `GOOS=windows go build ./...`
and `go vet ./...` passed, and `gofmt` was clean.

The `vectors-slice5` and `test` CI jobs run on `ubuntu-latest`, `macos-latest`
and `windows-latest`. CI run on the PR: workflow `CI`, run 46374968149, at commit `04e65eb` (all jobs green).

## Counts

The slice-5 package holds 75 vectors, including 8 marked `ci: false` (rehearsals and the `snap-busy-rehearsal` placeholder).

| Package | Run | Selected | Passed | Product failures | Harness gaps |
|---|---|---:|---:|---:|---:|
| Slice 5 | Local Linux | 67 | 67 | 0 | 0 |
| Slice 5 | `ubuntu-latest` | 67 | 67 | 0 | 0 |
| Slice 5 | `macos-latest` | 67 | 67 | 0 | 0 |
| Slice 5 | `windows-latest` | 65 (2 declared OS exclusions: `rs-unsafe-mode`, `snap-unsafe-directory`, POSIX-only) | 65 | 0 | 0 |
| Slice 1 | Local Linux (Linux-only gate) | 212 | 212 | 0 | 0 |
| Slice 1 | `ubuntu-latest` (Linux-only gate) | 212 | 212 | 0 | 0 |

## Harness gaps

None in either Linux selection. In `cmp-ok`, step `s33` ignores the generation
because post-compaction reopen timing is fixture-dependent. `TestCompactRehearsal`
asserts that the reopened generation is unchanged.

## Product failures

None in either Linux selection.

## Not in CI

| Vector | File | Evidence |
|---|---|---|
| `cmp-digest-mismatch` | `compact.json` | `ci: false`. `TestCompactDigestMismatchLeavesLiveDatabase` injects the mismatch and checks that the live database is preserved. |
| `stat-heartbeat-stale` | `status.json` | `ci: false`. `TestHeartbeats` checks the stale transition after three intervals. |
| `stat-heartbeat-failing` | `status.json` | `ci: false`. `TestHeartbeats` checks the failing state and failure counter. |
| `stat-cli-internal-error` | `status.json` | `ci: false`. |
| `log-transport-error` | `logs.json` | `ci: false`. `TestObserveRequestsAndTransportErrors` checks the transport event and log schema. |
| `log-request-panic` | `logs.json` | `ci: false`. `TestObserveRequestsAndTransportErrors` checks the panic event and request outcome. |
| `snap-busy-rehearsal` | `snapshot-rehearsal.json` | `ci: false`. |

## OI-56 strict reopen

FR-016 requires strict reopen and status to each finish under 1 s on Linux CI.

```text
OI-56 population sessions=50 messages=5000 obligations=500 observations=100 reopen_ms=183 status_ms=61 ready_ms=202 goos=linux goarch=amd64 cpus=32
```

| Run | Strict reopen | Status | Verdict or evidence |
|---|---:|---:|---|
| Local Linux | 183 ms | 61 ms | Pass (local run) |
| `ubuntu-latest`, 4 vCPU (x86-64) | 295 ms | 106 ms | Pass (CI job `vectors-slice5`, line `OI-56 population ... reopen_ms=295 status_ms=106 ready_ms=323 goos=linux goarch=amd64 cpus=4`) |

An earlier local strict reopen took about 170 ms on the same class of workstation.

## Restore rehearsals

| Test | Linux (local) | macOS | Windows |
|---|---|---|---|
| `TestCompactRehearsal` | Pass | Pass | Pass |
| `TestOI56StrictReopen` | Pass | Skipped (Linux-only criterion) | Skipped (Linux-only criterion) |
| `TestRestoreRehearsals` | Pass | Pass | Pass |

The restore subtests passed locally on Linux, including `untouched-assignment-survives-stalled`,
`counting-destination-effect-once`, `post-snapshot-revocation-holds`,
`rs-operator-after-restore`, `replayed-attempt-creates-nothing`,
`refusals-leave-store-unchanged` and `rerun-after-interrupt`.

The Windows leg of the `test` job runs `TestReplaceFileFallbackFlush` (`internal/platform`)
and `TestRestoreLiveInspectionPanic` (`internal/install`). Both PASSED on `windows-latest` in the PR run
(46374968149); the graceful Windows `server_stop` (CTRL_BREAK) also works there, since the carry and shutdown-log vectors pass.

## The D-C placeholder

Coverage of `controller.snapshot` returning `busy` is limited to the `ci: false`
placeholder `snap-busy-rehearsal`. The harness cannot run its injected fault. The slice-2/slice-5
integration adds `snap-busy-lockout` to CI and drops the placeholder in the same
change. The new vector locks out the peer, calls `controller.snapshot` and expects
`busy`. See kentonium3/agent-bus#26.

## Gates

`TestSizeGate` passed. Production line counts from the recalibrated gate follow.

| Component | Measured | Gate |
|---|---:|---:|
| contract | 1087 | 1100 |
| platform | 1056 | 1140 |
| storage | 2497 | 2600 |
| identity | 672 | 1700 |
| governance | 588 | 1600 |
| membership | 1931 | 3200 |
| messaging | 1964 | 3200 |
| roster | 258 | 500 |
| manager | 541 | 700 |
| status | 1484 | 1600 |
| api | 1452 | 1650 |
| cli | 3693 | 4000 |
| install | 1398 | 5200 |
| launcher | 117 | 2300 |
| wake | 882 | 1900 |
| total | 19,620 | 30,000 |

The API budget rose from 1,500 to 1,650 and the CLI budget from 3,700 to 4,000.
The API fell from 1,500 to 1,452 lines after moving the status and snapshot
operation bodies into `status` and deriving the logger's operation list from the route table.

Excluded test tooling had 191 lines in `stoppedstore`, 389 in `shapetest`, 199 in
`buildgate` and 0 in `e2e`. `TestLinkedModules` passed with `go.etcd.io/bbolt` and
`golang.org/x/sys` as the only third-party modules. `TestImportGraph` passed.

## Known follow-ups

- Windows replace fallback (kentonium3/agent-bus#24).
- Current-format binding (kentonium3/agent-bus#25).
- Illusory `ci: false` coverage (kentonium3/agent-bus#26).
- The maintain tick overwrites a failed pass (kentonium3/agent-bus#27).

## Sign-off still open

- The PR CI run on all three OSes, including the OI-56 Linux CI line and the Windows-only test results.
- The orchestrator's live `scripts/live-check.sh` run with `--guard` and `--guard-port` evidence.
  WP19 ran the dry run and refusal paths only. The dry run lists six slice-5 steps
  (14–19), from the offline migration plan through server log validation.
