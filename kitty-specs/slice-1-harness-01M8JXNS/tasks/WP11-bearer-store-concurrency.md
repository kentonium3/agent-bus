---
work_package_id: WP11
title: Shared bearer-store concurrency check
dependencies:
- WP01
- WP09
requirement_refs:
- FR-009
- SC-006
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 37f27fbb0c86b2683aaf0cf789582b199f0c63cb
created_at: '2026-11-29T07:23:25.395282+00:00'
subtasks:
- T057
- T058
- T059
- T060
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/bearer_selftest_test.go
- internal/contracttest/run/testdata/stubtarget/bearers.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/testdata/bearerpkg/**
- internal/contracttest/run/bearer_selftest_test.go
- internal/contracttest/run/testdata/stubtarget/bearers.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP11 - Shared bearer-store concurrency check

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Close the freeze's phase-4 harness limit "Shared bearer-store concurrency": a synthetic
vector package in which two CLI processes for one actor rejoin with continuity in two
conversations at the same time through one shared bearer store, and then each conversation's
replacement bearer is used from a fresh CLI process. Prove the package against the stub
(pass, serialised control, lost-update control, in-memory control) and provide the hand-in
test that grades it against mission A's binary at SC-006, with observed process overlap
required in that run (FR-009, SC-006, post-plan round 2 item 12).

## Context

- Freeze limit: `docs/design/slice-1-contracts/freeze.md` line ~113, table "phase-4 harness"
  limits: "Run concurrent continuity rejoins from separate processes under one OS account and
  verify both replacement bearers persist and work." spec.md Edge Cases (~line 135) repeats
  it: both replacement bearers must persist and work.
- The rule under test, surfaces.md ~line 1135: every CLI or attach process on the OS account
  takes an exclusive OS file lock on `bearers.json.lock` for every read-modify-write of the
  shared bearer store (`$XDG_CONFIG_HOME/agent-bus/bearers.json`), held from before reading
  through durable publication. surfaces.md ~line 1005: on a `joined` result that carries a
  session (a continuity rejoin) the CLI replaces the conversation's stored session bearer in
  one publication. A CLI that skips the lock loses one conversation's replacement: the next
  call in that conversation presents the rotated-away bearer and is refused.
- Continuity rejoin: surfaces.md "Join flow" (~line 475) and "Which bearer" (~line 973):
  `session join --conversation C --project P --role R` uses the stored session bearer for C
  when the store holds one (the gone session's own bearer is the proof of continuity); the
  result keeps the session id and raises `incarnation`. The frozen vector
  `rec-rejoin-rotation-lost` (vectors/cli-recovery.json, line ~9, suite setup `team_cli`)
  shows the shape: `heartbeat_stop` worker, `wait` 8 (lease 6 s, retirement 12 s after
  `gone`), then `session join` with `--project example-project --role worker`, answered
  `joined` with `incarnation` 2, then `message read --conversation ...`.
- Harness pieces used, all already in the runner: `background` / `join_background`
  (README ~line 246; run/harness.go ~line 29 and ~line 123: each group runs in its own
  goroutine, so two groups run their CLI steps concurrently), `heartbeat_stop`, `wait`,
  `write_cli_state`, `cli` steps. One temporary home per actor (README ~line 61): every CLI
  step of actor `worker` runs a new process with the same `HOME`, `XDG_CONFIG_HOME` and
  `XDG_STATE_HOME` (run/cli.go `actor`, `command`), so the two rejoins share one bearer
  store and every later `cli` step is a fresh process on that store.
- Why a test-side process record: the runner does not record when a CLI process starts or
  exits (run/cli.go `runCLI` keeps only exit, elapsed and streams), and WP11 owns no runner
  production file. Round-2 item 12 needs observed overlap in the mission-A run, so WP11
  records process lifetimes with a test-only wrapper program around the binary under test
  (T058) and, for the stub, in the stub itself (T059). The vector run is graded by the
  runner; the overlap and fresh-process verdicts are graded by the test from those records
  and reported as named failures. See Notes for the deviation statement.
- Dependencies: WP01 (registry, `x.state`, `x.cleanup`; nothing new is registered by WP11,
  but `background` nesting and preflight order come from WP01's executor) and WP09 (the stub
  target under `run/testdata/stubtarget`: `main.go`, `server.go`, `install.go`, `store.go`
  and the init-time extension registry in `hooks.go`; it passes the frozen `root` fixture).
  `stubtarget/bearers.go` registers through `hooks.go`: use the hook API WP09 shipped, and
  do not edit WP09's files. WP10 adds `stubtarget/attach.go` in parallel through the same
  hooks; share no state with it beyond what `hooks.go` provides.
- Plan: WP table row WP11; "Running against mission A's binary" (the hand-in step is not a
  WP; WP11 ships the test that the hand-in runs); IC-06 (the stub stays capped at the
  bearer-store behaviour this package needs).
- Downstream: nothing in this mission depends on WP11. The SC-006 hand-in report includes
  WP11's results (plan, "Running against mission A's binary").

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick a
  base branch.
- Implementation command:
  `spec-kitty agent action implement WP11 --agent codex --mission slice-1-harness-01M8JXNS`

## Standing rules for this WP

- Paths are Windows-safe: build them with `path/filepath` (`filepath.Join`), never hard-code `/` or `\` separators in file-system paths.
- Every test path comes from `t.TempDir()`; no test writes outside its temp dir or reads the developer's home.
- No network beyond loopback (`127.0.0.1` / `localhost` listeners only); no DNS lookups of real hosts.
- Never print, log or dump the process environment (no `os.Environ()` in output, reports or test logs).
- Nothing committed contains a secret, token, token path, tailnet name or IP address other than loopback; docs and tests use placeholders such as `bus.example.test`.
- Generic wording in code, comments, docs and test names (no personal, host or organisation names).
- Stay inside `owned_files`. A small, justified out-of-map edit is allowed only with a one-line rationale in the commit; edits to a file another WP owns go to that WP as a change request.
- Contract package (`docs/design/slice-1-contracts`): the only lead-approved changes for this mission (2026-11-29) are (1) `schemas/vector.schema.json`: `read_attempt` gains `channel_nonce` and a new `channel_candidate_assert` action, with README rows (WP04 schema, WP08 README); (2) C17: `schemas/envelope.schema.json` tightening plus the one-success-status semantic check (WP07); no vector fix is expected - if implementation finds a frozen vector the stricter check rejects, the WP STOPS and reports it to the lead instead of editing the vector; (3) `freeze.md`: this mission's own rows (C15, C17, N2, N3, N5) and notes in its own new section headed `Phase-4 contract changes (slice-1-harness)`, including the OI-57 reason (WP08); (4) README N2/N3 text and the `vectors/cli-join.json` N5 note text only (WP08). Any other edit under `docs/design/slice-1-contracts` is out of bounds for every WP.
- `freeze.md` is shared with the parallel product mission (slice-1-walking-skeleton). Never touch its section `Phase-4 contract changes (slice-1-walking-skeleton)`. Mission A has approved changes to `vectors/join.json` (join-one-live-session) and `surfaces.md`; no WP in this mission edits those files.
- Lean rule: implement only the modes and arguments the frozen vectors use; production (non-test) harness code for the whole mission stays under 2,500 lines (NFR-004).
- Implementer: Codex (`codex:gpt-6.2-sol:implementer`). Reviewer: Claude Sonnet.

WP11-specific: WP11 adds no production code. Everything it creates is a `_test.go` file or
lives under `testdata` (ignored by `go build ./...` and `go vet ./...`, never imported by
product code, C-004). It edits nothing under `docs/design/slice-1-contracts`: the package
is assembled at test time from byte copies of frozen files plus WP11's own vectors (T057).

### Subtask T057: `testdata/bearerpkg` synthetic package

**Purpose.** One small package whose vectors exercise two overlapping continuity rejoins
for one actor in two conversations that share one bearer store, then authenticate each
replacement bearer from a fresh CLI process. Two setups: `team_cli` (graded against mission
A's binary at hand-in) and `root` (graded against the stub in CI).

**Steps.**

1. Create `internal/contracttest/run/testdata/bearerpkg/vectors/bearers.json`, suite
   `bearers`, surface `cli`, suite setup `team_cli`. It holds four vectors:
   - `bearer-concurrent-rejoin` (setup `team_cli`): the real chain.
   - `bearer-serial-rejoin` (setup `team_cli`): the serialised control.
   - `bearer-concurrent-rejoin-root` (vector `setup: "root"`): the stub copy.
   - `bearer-serial-rejoin-root` (vector `setup: "root"`): the stub serialised control.
2. Prefix of the two `team_cli` vectors (gives worker a second live session in a second
   conversation, then lets both expire to `gone`):
   - `cli` worker `session join --conversation example-conv-worker-b --project
     example-project --role worker --json` (expect `awaiting_acknowledgement`, bind the
     intent id to `worker.intent.b`); copy the expected body shape from the second step of
     `cli-join-menu-verbatim` (vectors/cli-join.json), changing the conversation.
   - `cli` worker `governance acknowledge --conversation example-conv-worker-b --intent
     <intent> --digest <digest> --json` with `subst` from `worker.intent.b` and
     `worker.digest`; copy the step shape from `cli-replay-not-ok` step 15 (vectors/cli.json)
     and bind `/data/session/id` to `worker.session.b`.
   - `harness` `heartbeat_stop` worker; `harness` `wait` 8 (as `rec-rejoin-rotation-lost`).
   Check the conversation reference against the CLI's `--conversation` grammar in
   surfaces.md; if `example-conv-worker-b` is not accepted, pick another `example-conv-...`
   value and use it everywhere.
3. Prefix of the two `root` vectors (stub only): `write_cli_state` for `worker` with
   `conversation: "example-conv-worker"` and `include: ["base"]`, using values the test
   presets through `Options.Preset` for `worker.base`, `worker.agent` and
   `worker.base_bearer` (stub-known, test-only constants that contain no `example` infix
   where the runner checks minting); then one first `session join` per conversation that the
   stub answers `joined` with `incarnation` 1, binding `worker.session` and
   `worker.session.b`. Keep this prefix to the steps the stub supports; it exists only so the
   suffix below can run against the stub.
4. Suffix, identical in all four vectors from the first `background` step to the end:
   - Concurrent form: `background` `rejoin-a` holding one `cli` step (label `rejoin-a`):
     worker `session join --conversation example-conv-worker --project example-project
     --role worker --json`; `background` `rejoin-b` the same for `example-conv-worker-b`
     (label `rejoin-b`); then `join_background` `rejoin-a`, `join_background` `rejoin-b`.
     Both `background` steps come before either `join_background`.
   - Serialised form: `background` `rejoin-a`, `join_background` `rejoin-a`, `background`
     `rejoin-b`, `join_background` `rejoin-b` (same nested steps).
   - Each rejoin expects exit 0, `joined`, the same session id (`vars`
     `/data/session/id` to `worker.session` / `worker.session.b`), `incarnation` 2; copy the
     body from step 5 of `rec-rejoin-rotation-lost` without `replayed` (a first send is not a
     replay) and keep its `ignore` list.
   - Then two top-level `cli` steps (labels `read-a`, `read-b`), actor `worker`:
     `message read --conversation example-conv-worker --json` and the same for
     `example-conv-worker-b`, each expecting exit 0 and `scope.session` equal to that
     conversation's session (`vars`), body shape copied from the last step of
     `rec-rejoin-rotation-lost` (use `ignore` on `/data` if the team fixture can leave
     inbox items; the session check is what matters).
   - No `http` step and no bearer variable appear in the suffix: the reads must find the
     replacement bearer in the shared store, not in a harness variable.
5. Create `bearerpkg/contract-tests.md` with one row per vector id (format of
   `run/testdata/pkg/contract-tests.md`).
6. Package assembly: in `bearer_selftest_test.go`, a helper `bearerPackage(t) *model.Package`
   copies into `t.TempDir()` byte for byte from `docs/design/slice-1-contracts`:
   `catalogue.json`, `surfaces.md`, the whole `schemas/` tree and
   `vectors/fixtures/{root,project,team,team_cli}.json`; then copies `bearerpkg/vectors/`
   and `bearerpkg/contract-tests.md`; then calls `load.Load` and fails on any finding. No
   frozen file is duplicated in the repo, so the package cannot drift from the frozen
   fixtures and schemas. Paths via `filepath.Join`; the frozen package is found relative to
   the test's working directory (`../../../docs/design/slice-1-contracts`).

**Files.** `internal/contracttest/run/testdata/bearerpkg/vectors/bearers.json`,
`internal/contracttest/run/testdata/bearerpkg/contract-tests.md` (new),
`internal/contracttest/run/bearer_selftest_test.go` (helper).

**Validation.** `TestBearerPackageLoads` (AC-1) and `TestBearerVectorShape` (AC-2) pass;
`load.Load` only walks `schemas/` and `vectors/` (internal/contracttest/load/load.go ~line
45), so the wrapper source under `bearerpkg/overlapcli/` (T058) is not read as package data.

### Subtask T058: Overlap and fresh-process evidence (R2-12)

**Purpose.** Make overlap and freshness observed facts in every graded run, including the
mission-A run, not assumptions about goroutine scheduling.

**Steps.**

1. Process record format, shared by the wrapper and the stub: one JSON line per process,
   `{"kind":"join"|"read","conversation":"<ref>","pid":N,"start_ns":N,"exit_ns":N}`,
   wall-clock Unix nanoseconds, appended with a single `write` on an `O_APPEND` file. No
   argv beyond the conversation reference, no stdout or stderr, no bearer, no environment.
2. Create `internal/contracttest/run/testdata/bearerpkg/overlapcli/main.go`
   (`//go:build linux`), a test-only wrapper built by the test with
   `go build -ldflags "-X main.target=<binary> -X main.recordDir=<t.TempDir() dir>"`
   (the runner gives the CLI an empty environment, README ~line 61, so configuration is
   fixed at build time, never read from the environment).
   - For `session join --conversation C ...` and `message read --conversation C ...`: start
     the target as a child with the same argv, stdin, stdout and stderr; record `start_ns`
     immediately before start and `exit_ns` immediately after `Wait`; exit with the child's
     exit code.
   - For a `session join` only: before starting the child, write a start marker for C in
     `recordDir` and wait (poll, bounded 3 s) until markers exist for two distinct
     conversations, then start the child. This aligns the two children's starts so a real
     concurrent run overlaps; in the serialised form the first join waits the full 3 s and
     proceeds, and the records then show no overlap.
   - Every other argv (`controller run`, `install configure`, ...): `syscall.Exec` the
     target, so signals and the server process are the real binary's, untouched.
3. Checker in `bearer_selftest_test.go`:
   `func checkBearerProcesses(records []processRecord) error`, returning value-free errors
   with these exact texts:
   - `bearer process record missing` unless there are exactly two `join` records with
     distinct conversations and exactly two `read` records with the same two conversations;
   - `bearer rejoins not overlapped` unless the two join intervals intersect strictly
     (`a.start < b.exit && b.start < a.exit`; touching intervals do not count);
   - `bearer read not from a fresh process` unless each read's pid differs from both join
     pids and each read's `start_ns` is after both joins' `exit_ns`.
   Records are read from `recordDir/processes.jsonl`; a malformed line is
   `bearer process record missing`.
4. Grading helper: `gradeBearer(t, report, vectorID, records) (outcome, reason string)`
   returns the runner outcome when it is not `passed`, and otherwise `failed` with the
   checker's error text when the checker refuses, else `passed`. Every self-test and the
   hand-in test grade through it, so a vector that passes without overlap is reported
   `failed` with `bearer rejoins not overlapped`.

**Files.** `internal/contracttest/run/testdata/bearerpkg/overlapcli/main.go` (new),
`internal/contracttest/run/bearer_selftest_test.go`.

**Validation.** `TestCheckBearerProcesses` (AC-7) covers every rule with synthetic
records; AC-8 and AC-9 prove the checker on real runs in both directions.

### Subtask T059: `stubtarget/bearers.go` (registered via WP09 `hooks.go`)

**Purpose.** Give the stub the minimum bearer-store behaviour the root copies need, with a
correct locked mode and two broken modes that the package must catch.

**Steps.**

1. Create `internal/contracttest/run/testdata/stubtarget/bearers.go`, registering from its
   own `init` through WP09's `hooks.go` (WP09 prompt, "Hand-off to WP10 and WP11"):
   `registerCommand("session join", ...)`, `registerCommand("message read", ...)`,
   `registerRoute("POST /v1/session/join", ...)`, `registerRoute("GET /v1/message/read", ...)`
   (routes from surfaces.md's Transport table), `registerMode("lost-update")` and
   `registerMode("memory-only")`. Use the shared helpers WP09 fixes (`writeEnvelope`, `ok`,
   `refused`, `writeHTTP`, `type envelope`, `type stubServer`, `configDir`,
   `type bearerStore`, `readBearerStore`, `updateBearerStore`). Use the hook API WP09
   actually shipped: if a merged name differs from this list, follow the merged code and say
   so in the review evidence; a missing hook is a change request to WP09; never edit
   `hooks.go` or any other WP09 file.
2. Server side (in the stub server process, in memory, guarded by a mutex in `bearers.go`):
   a seeded worker identity whose base bearer, agent id and base id equal the test
   constants (AC-3 presets them); a first join with the base bearer creates a live session
   (incarnation 1) and mints a session bearer; a join carrying a stored session bearer of a
   known session is a continuity rejoin: it keeps the session id, sets incarnation to 2,
   mints a new bearer and invalidates the old one; `message read` accepts only the current
   bearer of the conversation's session and answers `unauthenticated` (HTTP 401 envelope)
   otherwise. Minted ids and bearers never contain `example`. Envelopes validate against
   the frozen CLI response schemas.
3. CLI side: reads with `readBearerStore` and writes only through `updateBearerStore`
   (`$XDG_CONFIG_HOME/agent-bus/bearers.json`, the real
   `urn:agent-bus:contract:local.bearer-store:1` shape, so the store `write_cli_state`
   writes and the stub agree). It talks to the stub server over TLS at the `connect`
   address in `client.json`, the way WP09's stub client code does.
4. Process records (T058 format) for every `session join` and `message read`, written to
   `<bearerControlDir>/processes.jsonl`, where `bearerControlDir` is a package variable in
   `bearers.go` set at build time (`-X main.bearerControlDir=...`); empty means no records
   and no barrier, so WP09's and WP10's stub tests are unaffected. A join applies the same
   two-conversation start barrier as the wrapper (bounded 3 s).
5. Modes, selected by WP09's build-time `stubMode` (`modeIs`):
   - default (`stubMode` empty): WP09's `updateBearerStore` with its exclusive
     `bearers.json.lock` (`lockBearerStore`) from before reading through atomic
     publication. WP11 does not reimplement the lock.
   - `lost-update`: `bearers.go`'s `init` replaces `lockBearerStore` with a no-op lock when
     `modeIs("lost-update")` (the hand-off allows exactly this), plus a deterministic
     interleaving inside the `updateBearerStore` callback: each join writes a `read-<C>`
     marker in `bearerControlDir` once it holds its snapshot and waits (bounded) for the
     other's; the join for `example-conv-worker-b` returns first and writes a
     `published-<C>` marker after `updateBearerStore` returns; the join for
     `example-conv-worker` waits (bounded) for that marker before returning from its
     callback, so it publishes its stale snapshot plus its own replacement last.
     Conversation b's replacement is lost, so `read-b` presents the rotated-away bearer.
   - `memory-only`: the rejoin rotates on the server but never calls `updateBearerStore`
     for the replacement (it is kept only in that process's memory, which ends with the
     process), so `read-a` presents the rotated-away bearer.
6. WP09's `buildStubTarget(t, mode)` sets only `stubMode`. WP11 needs `bearerControlDir`
   too, so `bearer_selftest_test.go` builds its own binaries with
   `go build -ldflags "-X main.stubMode=<mode> -X main.bearerControlDir=<dir>" -o
   <t.TempDir()>/agent-bus ./testdata/stubtarget` (`.exe` on Windows), one build per mode
   per test. No `TestMain`: it belongs to WP01's `selftest_test.go`.
7. Keep `bearers.go` lean (target under 350 lines). It is test-only code under `testdata`.

**Files.** `internal/contracttest/run/testdata/stubtarget/bearers.go` (new).

**Validation.** AC-3 to AC-6 against the stub; WP09's `run/stub_test.go` still passes with
`bearers.go` present (AC-12).

### Subtask T060: `run/bearer_selftest_test.go`

**Purpose.** The CI self-tests against the stub, the hand-in path self-test with the
wrapper, and the hand-in test itself.

**Steps.**

1. `TestBearerPackageLoads`, `TestBearerVectorShape`, `TestCheckBearerProcesses` (no
   binary needed).
2. `TestBearerStubConcurrent`, `TestBearerStubSerialised`, `TestBearerStubLostUpdate`,
   `TestBearerStubMemoryOnly`: each `requireLoopback(t)`, builds the stub for its mode
   (T059 step 6), runs
   `Run(t.Context(), pkg, Options{CLI: stub, Only: []string{<root vector>}, Preset: ...})`
   and grades with `gradeBearer`.
3. `TestBearerWrapperOverStub` (Linux only; `t.Skip` elsewhere with a reason): builds
   `overlapcli` with `target` set to the stub and runs the two root vectors through it, so
   the exact hand-in plumbing (wrapper records, `syscall.Exec` pass-through of the server,
   the checker) is proven in CI.
4. `TestBearerStoreHandIn`: skipped unless `CONTRACT_TEST_BEARER_CLI` names an existing
   file (read that one variable only; never print the environment) and `runtime.GOOS` is
   `linux`. It builds the wrapper around that binary, runs `bearer-concurrent-rejoin` and
   `bearer-serial-rejoin` in managed mode, and logs, per vector, only the id, the graded
   outcome and the reason. Expected against a conforming binary:
   `bearer-concurrent-rejoin` `passed`, `bearer-serial-rejoin` `failed` with
   `bearer rejoins not overlapped`. The test fails if the concurrent vector is not `passed`
   or the serial vector is not refused for non-overlap (the latter proves the check is live
   on that binary).
5. On Windows the stub tests run (CI runs runner self-tests on Windows): if preflight
   reports a root vector pending with an `os:windows` reason, the test asserts that exact
   reason and skips the record checks; otherwise it asserts as on Linux. Linux must give
   the outcomes in AC-3 to AC-6 with no pending.

**Files.** `internal/contracttest/run/bearer_selftest_test.go` (new).

**Validation.** `go test -count=3 -run 'Bearer' ./internal/contracttest/run/` green on
Linux, output quoted in the review evidence.

## Acceptance criteria

AC-1. `TestBearerPackageLoads`: `bearerPackage(t)` yields `load.Load` with zero findings;
the package's vector ids are exactly `bearer-concurrent-rejoin`, `bearer-serial-rejoin`,
`bearer-concurrent-rejoin-root`, `bearer-serial-rejoin-root`; each copied frozen file is
byte-identical to its source; nothing under `docs/design/slice-1-contracts` is modified by
this WP (git diff of that tree is empty for WP11's commits).

AC-2. `TestBearerVectorShape` checks, from the loaded package: (a) the suffix (first
`background` step to the end) of all four vectors has the same `cli` steps, and the two
concurrent vectors' suffixes are JSON-equal, as are the two serialised vectors'; (b) in the
concurrent form both `background` steps precede both `join_background` steps, each group
holds exactly one `cli` `session join` step of actor `worker` with `--project` and `--role`,
for two distinct conversations; (c) the two `message read` steps are top-level `cli` steps
of actor `worker`, one per conversation, after both `join_background` steps; (d) the suffix
holds no `http` step and no `subst` naming a bearer variable; (e) the `team_cli` vectors'
prefix contains `heartbeat_stop` worker and `wait` 8 before the first `background`.
Changing any of (b) to (d) in a temp copy makes the test fail naming the rule.

AC-3. `TestBearerStubConcurrent` (default mode, `stubMode` empty): `bearer-concurrent-rejoin-root` is
runner-`passed`, the records hold exactly 2 join and 2 read records, and `gradeBearer`
returns `passed`.

AC-4. `TestBearerStubSerialised` (default mode): `bearer-serial-rejoin-root` is
runner-`passed` (the CLI works when serialised) and `gradeBearer` returns `failed` with
reason exactly `bearer rejoins not overlapped`. (post-plan round 2, lead ruling 2026-11-29:
item 12)

AC-5. `TestBearerStubLostUpdate` (mode `lost-update`): `bearer-concurrent-rejoin-root` is
`failed` and its reason begins with the JSON pointer of the `read-b` step (format
`/vectors/<i>/steps/<n>: ...`, as in `TestManagedRun`), not a rejoin step or `read-a`; the
records still show overlap (the failure is the lost update, not serialisation).

AC-6. `TestBearerStubMemoryOnly` (mode `memory-only`): `bearer-concurrent-rejoin-root` is
`failed` and its reason begins with the pointer of the `read-a` step, showing that a
replacement held only in the rotating process's memory does not satisfy the read from a
fresh process. (post-plan round 2, lead ruling 2026-11-29: item 12)

AC-7. `TestCheckBearerProcesses` table: overlapping joins plus fresh later reads -> nil;
joins with `a.exit == b.start` -> `bearer rejoins not overlapped`; disjoint joins -> the
same; a read whose pid equals a join pid -> `bearer read not from a fresh process`; a read
starting before a join's exit -> the same; one join record missing, a duplicate
conversation, or a malformed line -> `bearer process record missing`. (post-plan round 2,
lead ruling 2026-11-29: item 12)

AC-8. Both directions are shown on real processes: AC-3 (overlap observed, `passed`) and
AC-4 (no overlap, `failed` with the named reason) come from the same checker and the same
record file format the hand-in uses. A temporary local change of the checker to always
return nil makes `TestBearerStubSerialised` fail; this is quoted in the review evidence and
reverted. (post-plan round 2, lead ruling 2026-11-29: item 12)

AC-9. `TestBearerWrapperOverStub` (Linux): through `overlapcli` wrapping the stub,
`bearer-concurrent-rejoin-root` grades `passed` from the wrapper's records and
`bearer-serial-rejoin-root` grades `failed` with `bearer rejoins not overlapped`; the stub
server started through the wrapper is stopped by `server_stop`-equivalent fixture teardown
(no listener left, checked as in `TestManagedRun`). (post-plan round 2, lead ruling
2026-11-29: item 12)

AC-10. `TestBearerStoreHandIn` is reported `skipped` (with a reason naming
`CONTRACT_TEST_BEARER_CLI`) when the variable is unset or on a non-Linux host; with it set,
it runs `bearer-concurrent-rejoin` and `bearer-serial-rejoin` against that binary through
the wrapper, requires observed overlap for the concurrent vector in that run, and logs only
id, outcome and reason per vector. (post-plan round 2, lead ruling 2026-11-29: item 12)

AC-11. Fresh-process authentication: in every graded run each read is a separate process
on the same actor home, proven by the `bearer read not from a fresh process` rule over the
records (AC-7) and by AC-6. (post-plan round 2, lead ruling 2026-11-29: item 12)

AC-12. `stubtarget/bearers.go` registers only through WP09's `hooks.go` from its own
`init` and replaces `lockBearerStore` only when `modeIs("lost-update")`; `git diff` shows no
change to `main.go`, `server.go`, `install.go`, `store.go`, `hooks.go` or `attach.go`; with
`bearerControlDir` and `stubMode` empty the stub writes no records, applies no barrier and
keeps WP09's lock, and WP09's `run/stub_test.go` and WP10's tests still pass.
`go list -deps ./...` shows no product package importing anything under `testdata`.

AC-13. No secret in output: across AC-3 to AC-10 the text and JSON reports, test logs and
`processes.jsonl` contain none of the preset base bearer, any stub-minted session bearer
(the test reads the stub's bearers.json after the run to get them and searches for each),
or a retry key; process records hold only the five listed fields.

AC-14. On Windows the stub tests either give the Linux outcomes or report the root vectors
`pending` with an exact `os:windows` reason, asserted; on Linux no bearer vector is
`pending`.

## Notes

- E1 note (orchestrator, 2026-11-29): WP10 measures the whole self-test budget (NFR-001); build each test binary once per package (TestMain or `sync.Once`), never per test.
- Deviation from the plan wording (recorded for the lead): plan and round-2 item 12 say
  "the harness records each background CLI process's start and exit". WP11 owns no runner
  production file, and adding interval capture to `run/cli.go` would edit WP02's file.
  WP11 therefore records process lifetimes in a test-only wrapper (hand-in) and in the stub
  (CI), and reports a named failure (`bearer rejoins not overlapped`) from the test, which
  round-2 item 12 allows ("or reports a named not-overlapped failure"). Consequence: a plain
  `contract-test run` of `bearerpkg` against mission A's binary grades the vectors but not
  overlap; the SC-006 hand-in must use `TestBearerStoreHandIn`. (post-plan round 2, lead
  ruling 2026-11-29: item 12)
- Hand-in command (Linux test machine, once mission A's binary exists):
  `CONTRACT_TEST_BEARER_CLI=<path to agent-bus> go test -count=1 -run TestBearerStoreHandIn
  -v ./internal/contracttest/run/`. The result (per-vector outcome and reason) goes to
  worker B and the lead with the SC-006 counts. A mismatch in a body WP11 authored (for
  example the acknowledge step's warnings) is a vector-authoring defect to fix in
  `bearerpkg`, reported separately from a product finding; a `read-a` or `read-b` failure
  after an overlapped run is the product finding this check exists for.
- The `team_cli` vectors cannot pass against the stub (WP09's stub supports the `root`
  fixture only, IC-06), so CI proves them only by shape (AC-2: identical suffix to the root
  copies) and by load (AC-1). They are graded for real only at hand-in.
- Overlap of process lifetimes is aligned by the start barrier, not guaranteed by the
  product; the check is what makes it observed. If a hand-in run reports
  `bearer rejoins not overlapped` for the concurrent vector, rerun once and report both
  results; do not weaken the checker.
- Slice 1 supports Linux only; the wrapper is `//go:build linux` (R2-15 context).

## Definition of Done

- `go vet ./...` clean.
- `go test ./...` green.
- Offline validation of both packages exits 0:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and
  `go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`.
- `go run ./cmd/hygiene` clean.
- Negative self-test shown failing against a wrong target, output quoted in the review
  evidence: AC-5 (`lost-update` fails at `read-b`), AC-6 (`memory-only` fails at `read-a`)
  and AC-4 (`bearer rejoins not overlapped`), plus the AC-8 temporary always-nil checker
  run.
- Timing-involved self-tests run 3 times:
  `go test -count=3 -run 'Bearer' ./internal/contracttest/run/`, output quoted.
- All acceptance criteria AC-1 to AC-14 met.
- Subtask completion recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`
  for T057, T058, T059 and T060 (event-sourced, no checkboxes).

## Risks

- **False green by serialisation.** Goroutine scheduling can run the two rejoins one after
  the other, so the CLI would pass without ever racing on the store. Closed by the start
  barrier and by grading overlap from records (AC-3, AC-4, AC-8).
- **False green by in-memory reuse.** A read in the same process as the rotation would pass
  without persistence. Closed by top-level read steps (fresh processes), the freshness rule
  (AC-7, AC-11) and the `memory-only` control (AC-6).
- **Lost-update control passing by luck.** Without a fixed interleaving the broken mode
  could succeed. Closed by the deterministic order in `lost-update` (AC-5 names the step).
- **Lease timing in the `team_cli` chain.** Lease 6 s and retirement 12 s after `gone`; the
  serial form adds up to 3 s of barrier per join. Check that the second rejoin of the serial
  vector still starts within retirement (gone at about 7 s, rejoin by about 14 s); if not,
  reduce the barrier bound, not the `wait`.
- **Stub growth.** `bearers.go` is capped to two commands, two routes and two modes.
- **Secret leakage via records or logs.** Records carry five fields only; the hand-in test
  logs id, outcome and reason only (AC-13).
- **Wrapper changing server behaviour.** Non-recorded commands are `syscall.Exec`ed, so the
  server's signals and lifetime are the real binary's (AC-9 proves teardown).

## Reviewer Guidance

- Reviewer is Claude Sonnet. Lean rule: a finding is a blocker only if it is likely in normal
  use or is a data, secret or security failure. For this mission a false green (a test or
  check that can pass without exercising what it claims) counts as likely in normal use.
  Two review rounds per checkpoint.
- Check first: the serialised control really fails through `gradeBearer` (AC-4), and the
  checker's overlap test is strict (touching intervals refused).
- Check the read steps are top-level `cli` steps of the same actor, after both
  `join_background` steps, with no bearer variable anywhere in the suffix.
- Check `lost-update` and `memory-only` fail at the named read step, not earlier; an earlier
  failure would not prove the reads catch the defect.
- Check the hand-in test grades overlap from the wrapper's records of the real binary, and
  that it fails when the serial vector is not refused.
- Check nothing under `docs/design/slice-1-contracts` and no WP01, WP02, WP09 or WP10 file
  changed; `bearers.go` registers only through `hooks.go`.
- Check records, reports and logs carry no bearer or environment.
- Not blockers: unexported names, the stub's internal storage layout, barrier poll interval.
