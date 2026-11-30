---
work_package_id: WP18
title: 'e2e: restore and compact rehearsals, OI-56 reopen measurement'
dependencies:
- WP16
- WP17
requirement_refs:
- FR-010
- FR-011
- FR-016
- NFR-004
- NFR-005
- SC-003
- SC-004
- SC-005
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 722316470dbe1ac89d08ed8059cf624aeb55ad58
created_at: '2026-11-30T01:20:07.733157+00:00'
subtasks:
- T079
- T080
- T081
- T082
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/e2e/
create_intent:
- internal/e2e/restore_test.go
- internal/e2e/compact_test.go
- internal/e2e/reopen_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/e2e/restore_test.go
- internal/e2e/compact_test.go
- internal/e2e/reopen_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP18: e2e: restore and compact rehearsals, OI-56 reopen measurement

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Prove, against a freshly built binary, that `controller restore` is a safe identity epoch reset and that
`controller compact` shrinks the store without changing a record, on Linux, macOS and Windows; measure the
OI-56 strict reopen; and run the slice-5 vector gate with zero gaps.

## Context

- Everything under test is built by earlier WPs: the CLI rows and wiring (WP16), restore and compact
  (WP14), the reset composition `api.Reset` (WP13), the reset functions (WP09, WP10), the harness actions
  (WP17) and the slice-5 vectors (WP02-WP04). This WP writes tests only.
- Package `internal/e2e` (excluded from the size gate; forbidden in the product binary) already has
  `path_test.go` with reusable helpers in the same package: `buildBinary(t) (bin, moduleRoot string)`,
  `type actor struct{...}` with `run`, `command`, `runOK(t, a, step, args...)`, `startController(t, a, root) *controller`
  with `ready(t, trustPath, listen)` and `stop(t, root)`, `freeLoopbackAddress`, `fixtureExport`,
  `requireMode`, `checkReply`, `decodeData`, constants `serverName`, `origin` (`https://bus.example.test:8443`),
  `hat` (`example-hat`), `project`. **Do not edit `path_test.go`** (not owned). Reuse its helpers where they
  work on all three OSes; where one is Linux-only (`TestFirstIntegratedPath` skips non-Linux because it stops
  the server with SIGTERM), write an OS-neutral variant in your own files.
- Executable: build a fresh binary per test run. CI passes `$RUNNER_TEMP`; locally use `t.TempDir()`. The name
  carries the platform suffix: `agent-bus` + (`.exe` on Windows). Write your own `buildBinarySuffixed(t)` in
  `restore_test.go` (shared by the three files) rather than changing `buildBinary`.
- Restore, as frozen in the plan (lead ruling 21:21Z, "Restore: an identity epoch reset"):
  - offline only; holds `storage.LockRoot` (non-blocking): with the server running it answers `busy` at once;
  - `controller restore --root R --snapshot <basename>` without `--confirm` answers `confirmation_required`
    with `expected_digest` = SHA-256 of [snapshot sha256, live `store.db` sha256]; with `--confirm <digest>` it
    activates;
  - every refusal leaves `store.db` byte-for-byte unchanged;
  - in one candidate transaction by rule `restore`: every base, session and operator credential and every
    registration key revoked; every non-terminal session retired; every open obligation's delivery stalled
    (`delivery_stalled` alert kept for the next lead); a fresh operator credential minted, its secret
    written ONLY to `R/operator.bearer` (owner-only), never printed;
  - a crash leaves the old or the new `store.db`; re-running the same restore completes it (if `store.db` was
    already replaced, the re-run answers `confirmation_required` with a NEW digest, which is then confirmed).
- Compact: `controller compact --root R`, offline, holds `LockRoot`; `bbolt.Compact` into `store.db.next`,
  strict reopen, content digest equal, backup kept, atomic replace; no record changes; generation unchanged.
- OI-56 (lead ruling 20:46Z item 2; NFR-005, FR-016): population **50 sessions, 5,000 messages, 500
  obligations, 100 observations**; time the complete `storage.Open` on the stopped store (strict reopen),
  fixture construction excluded; pass criterion **under 1 s on the Linux CI runner**; record counts,
  elapsed time and runner class; measure `controller.status` at the same population (NFR-004: under 1 s,
  writes nothing).

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- Tests use only loopback addresses from `freeLoopbackAddress` and temp roots; the operator secret is read
  from the file by the test and never logged (`t.Log` never prints a bearer, key or body).
- A test failure caused by product behaviour is a finding to REPORT (with the vector or test name); do not
  change product code in this WP.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane: on "Rebase before review", merge the mission branch into the lane
instead (spec-kitty/spec-kitty#7927). Never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP18 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T079: OS-neutral harness for the rehearsals

**Purpose**: Build, configure, start, stop and drive a bus on all three OSes.

**Steps**:
1. In `restore_test.go`, add `buildBinarySuffixed(t)`: `go build -o <dir>/agent-bus<.exe on windows> ./cmd/agent-bus`
   from the module root, where `<dir>` is `$RUNNER_TEMP` when set (a fresh subdirectory per test via
   `os.MkdirTemp`) else `t.TempDir()`.
2. Add a server stop that works on every OS: on Unix send SIGTERM and wait for the process (graceful
   shutdown, so the counters carry file is written); on Windows kill the process and wait (restore and
   compact do not need a graceful stop). Wait on the `*exec.Cmd` you started (by PID), never by name.
3. Add a setup helper that configures a root (`controller configure --root R --hat example-hat --origin https://bus.example.test:8443 --listen <loopback>`),
   starts the server, issues a registration key, registers a lead and a worker, publishes governance from
   `fixtureExport`, configures the project and joins both sessions. Reuse `path_test.go`'s helpers where
   they are OS-neutral.

**Files**: `internal/e2e/restore_test.go` (helpers part, about 150 lines).

**Validation**: a smoke test `TestRehearsalSetup` reaches `health.ready` and both sessions read `idle` on
the current OS.

### Subtask T080: Restore rehearsals (FR-010, SC-003)

**Purpose**: The rehearsals listed in plan.md "Restore: an identity epoch reset", each its own subtest.

**Steps** (common prefix: setup from T079; the lead assigns work to the worker, untouched; take
`controller snapshot`; record the snapshot basename from the result):
1. `untouched-assignment-survives-stalled`: after the snapshot, stop; restore with `--confirm`; start. The
   same delivery id, effect key and a single obligation exist; the delivery is `stalled` by rule `restore`;
   it is not offered to anyone; after the runbook (quickstart.md "Post-restore runbook": `install configure`
   with the new `operator.bearer`, issue keys, register and join again) the new lead session receives the
   `delivery_stalled` alert and can reassign or reconcile it.
2. `counting-destination-effect-once`: a counting destination (the test's own counter keyed by effect key)
   finishes the assignment AFTER the snapshot; restore; follow the runbook and reconcile; the destination's
   effect count stays exactly 1.
3. `post-snapshot-revocation-holds`: revoke a credential after the snapshot; restore; that credential is
   refused. Also a registration key issued BEFORE the snapshot is refused after the restore.
4. `rs-operator-after-restore`: the old operator bearer answers `unauthenticated`; the new
   `R/operator.bearer` (owner-only, checked with `requireMode` semantics, 0600 on POSIX) issues a
   registration key; the restore command's stdout and stderr never contain the new secret (read the file
   and assert the bytes are absent from both streams).
5. `replayed-attempt-creates-nothing`: an unsettled pre-restore attempt (an attempt file from a keyed CLI
   write started before the snapshot) is replayed after re-registration; it creates no work (refused by the
   revoked bearer or by the membership binding); the work count is unchanged.
6. `refusals-leave-store-unchanged`: with the server running, restore is `busy`; without `--confirm`,
   `confirmation_required` with an `expected_digest`; with a wrong digest, refused; with a snapshot of
   another hat (from a second root), `state_conflict` `member` `hat`; each time `store.db`'s SHA-256 is
   unchanged.
7. `rerun-after-interrupt`: kill the restore process mid-run if the binary offers a test hook; if not,
   simulate by running restore twice from the same snapshot and assert the second run completes with the
   same result and one backup per run (WP14's unit tests cover each publication step).

**Files**: `internal/e2e/restore_test.go` (about 350 lines total).

**Validation**: `go test -count=1 -run TestRestoreRehearsals ./internal/e2e` passes on Linux, macOS and
Windows (WP19 adds the CI jobs; run locally on your OS).

### Subtask T081: Compact rehearsal and OI-56 measurement

**Purpose**: FR-011 against the binary; FR-016/NFR-004/NFR-005 measured.

**Steps**:
1. `compact_test.go` `TestCompactRehearsal`: populate (send 200 messages), delete enough to free pages
   (finish and ack, then let retention or a cancel remove records; or use the stopped-store `store_write`
   path if the harness offers it), stop, record `store.db` size, content digest from the `controller compact` result's `digest` (status exposes no digest)
   before stop, and generation; run `controller compact --root R`; assert `ok`, the file is strictly smaller,
   the generation is unchanged, a backup exists (owner-only), and after start `controller status` reports the
   same family counts; with the server running, compact is `busy` and `store.db` is unchanged.
2. `reopen_test.go` `TestOI56StrictReopen`: build the population with the binary's own operations (50
   sessions, 5,000 messages, 500 obligations, 100 observations) — fixture construction is excluded from the
   timing; stop the server; then time the complete strict open as the product does it: start
   `controller run` and measure until the first successful `health.ready`, AND, separately, read the
   server's reported last strict-reopen time from `controller status` (`store` section, WP07's
   `ReopenTime`). The pass criterion is the strict-reopen time `< 1 s` on Linux; on macOS and Windows record
   the value without failing on it (the ruling binds Linux CI).
3. Measure `controller status` at the same population: wall time of the CLI call `< 1 s` on Linux, and the
   generation before and after is equal (status writes nothing).
4. Write the measurement as one machine-readable line to the test log:
   `OI-56 population sessions=50 messages=5000 obligations=500 observations=100 reopen_ms=<n> status_ms=<n> goos=<os> goarch=<arch> cpus=<n>`
   (no host name). WP19 copies it into the vector report with the runner class.

**Files**: `internal/e2e/compact_test.go` (about 120 lines), `internal/e2e/reopen_test.go` (about 150 lines).

**Validation**: both tests pass locally; the OI-56 line is printed with `-v`.

### Subtask T082: Slice-5 vector gate with zero gaps

**Purpose**: SC-002 for slice 5: every slice-5 CI vector passes against the fresh binary.

**Steps**:
1. Build `$RUNNER_TEMP/agent-bus$EXE` (locally: a temp dir; `EXE=.exe` on Windows, empty otherwise).
2. Run `go run ./internal/buildgate/vectorgate --bin "$RUNNER_TEMP/agent-bus$EXE" --select all-ci --require-zero-gaps docs/design/slice-5-contracts`.
3. Also re-run the slice-1 gate (`... docs/design/slice-1-contracts`) on Linux: every slice-1 vector still
   passes (NFR-003).
4. Any product failure is reported with its vector id; any harness gap is reported against WP17.

**Files**: none.

**Validation**: both runs report 0 failures and 0 gaps.

## Acceptance

Runnable with WP16 and WP17 (and all their predecessors) merged; no step needs a WP outside
`dependencies`:

```sh
export GOTOOLCHAIN=go1.27.4
go build ./...
go vet ./...
go test -count=1 -v ./internal/e2e/...                       # restore, compact, OI-56; OI-56 line printed
EXE=; [ "$(go env GOOS)" = windows ] && EXE=.exe
out=${RUNNER_TEMP:-$(mktemp -d)}; go build -o "$out/agent-bus$EXE" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --bin "$out/agent-bus$EXE" --select all-ci --require-zero-gaps docs/design/slice-5-contracts
go run ./internal/buildgate/vectorgate --bin "$out/agent-bus$EXE" --select all-ci --require-zero-gaps docs/design/slice-1-contracts   # Linux
go test -count=1 -run 'TestSizeGate|TestImportGraph|TestLinkedModules' ./internal/buildgate
```

(`go env GOOS` prints one named variable only; never print the whole `go env`.)

## Definition of Done

- The seven restore subtests, the compact rehearsal and the OI-56 test exist and pass on the implementer's
  OS; they are written to pass on Linux, macOS and Windows (OS-specific branches explained in comments).
- OI-56 strict reopen `< 1 s` and `controller status` `< 1 s` on Linux, with the measurement line printed.
- The slice-5 vector gate passes with `--require-zero-gaps`; the slice-1 gate still passes.
- No product file and no `path_test.go` edit.
- Each subtask recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- **Windows process stop**: no SIGTERM; kill and wait by the started process; counters carry is not
  exercised on Windows (it is covered by WP11 unit tests).
- **OI-56 population build too slow**: build with the HTTP API in a loop with bounded concurrency; the
  build is excluded from the timing; keep total test time under 5 minutes on CI.
- **Flaky timing on shared runners**: measure the server-reported reopen time (WP07) as the criterion; the
  wall time to ready is recorded, not asserted, if it includes TLS start-up noise.
- **A rehearsal that cannot be expressed through the CLI** (for example an unsettled attempt): use the CLI
  attempt files the way `path_test.go` and the slice-1 `cli-recovery` vectors do; if impossible, report.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Check each restore subtest asserts what the plan states (same ids and single obligation; stalled by rule
  `restore`; not offered; effect count 1; revocation and old key refused; new operator issues a key; secret
  absent from both output streams; store unchanged on every refusal).
- Check the OI-56 population counts are exactly 50 / 5,000 / 500 / 100 and that the timing excludes
  fixture construction.
- Check the tests run on all three OSes (no blanket `t.Skip` for non-Linux except where explained).
- Check that no test logs a secret, an absolute personal path or a host name.
