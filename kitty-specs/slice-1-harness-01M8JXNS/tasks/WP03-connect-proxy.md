---
work_package_id: WP03
title: CONNECT proxy
dependencies:
- WP01
requirement_refs:
- FR-003
- FR-009
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 96951f9cbbf9b5f73a7bd594d64fb2eef9ebe39d
created_at: '2026-11-29T07:08:40.916660+00:00'
subtasks:
- T013
- T014
- T015
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/proxy.go
- internal/contracttest/run/proxy_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/proxy.go
- internal/contracttest/run/proxy_test.go
- internal/contracttest/run/testdata/proxypkg/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP03 - CONNECT proxy

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Add the README's Proxy harness part: `proxy_start` (start a loopback HTTP CONNECT proxy that
counts connections and bind its URL) and `proxy_assert` (compare the connection count), so
the frozen vector `cli-proxy` stops being pending with `harness:proxy_start`. Prove the part
with a positive control (a real CONNECT is observed and `proxy_assert` 1 passes) and negative
controls (`proxy_assert` 2 fails; a proxy-honouring CLI fails the frozen-shaped `connections: 0`
assertion) (FR-003, FR-009).

## Context

- README (`docs/design/slice-1-contracts/README.md`): line ~84 defines the **Proxy** as "an
  HTTP CONNECT proxy started by `proxy_start` that counts connections"; the harness-action
  table (line ~235) gives `proxy_start` / `proxy_assert` the arguments `into` / `connections`.
- The only frozen user is `cli-proxy` in `docs/design/slice-1-contracts/vectors/cli.json`
  (line ~3017, suite setup `team_cli`): `proxy_start` into `proxy.url`; a worker
  `message read` with `HTTPS_PROXY`, `HTTP_PROXY` and `ALL_PROXY` substituted from
  `proxy.url`; then `proxy_assert` with `connections: 0` (surfaces.md ~line 1152: proxy
  settings never route a request).
- The danger is a false green: `connections: 0` passes trivially for a proxy that never
  counts, or that counts too late. That is why the plan (post-plan disposition item 7) pairs
  the part with a positive control that makes a real CONNECT, and why this prompt requires a
  deterministic count (accept barrier, T014) rather than a sleep.
- plan.md measured `harness:proxy_start` as the first pending reason for exactly 1 frozen
  vector (`cli-proxy`). After this WP its preflight reason in `Managed` on linux is `""`.
- Dependency: WP01 (action registry, `register`, `x.state`, `x.cleanup`, `x.bind`,
  `runWithRegistry`, `builtinRegistry`, `defaultRegistry`). Use WP01's merged API exactly; if
  its names differ from this prompt, follow the merged code and say so in the review evidence.
- Downstream: WP10's conformance run grades `cli-proxy` against the stub; no other WP edits
  the proxy files.
- data-model.md: Proxy = bound URL + connection count, one per vector.
- IC-02 (network fault and proxy parts). WP03 is deliberately small and kept separate from
  WP02 so its review covers one part. It shares no file with WP02.

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick a
  base branch.
- Implementation command:
  `spec-kitty agent action implement WP03 --agent codex --mission slice-1-harness-01M8JXNS`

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

### Subtask T013: `proxy_start` (binds the URL)

**Purpose**: start one counting CONNECT proxy per vector on loopback, bind its URL, and make
sure it is gone when the vector ends.

**Steps**:
1. Create `internal/contracttest/run/proxy.go` (package `run`). Keep it small: target well
   under 150 non-test lines. Standard library only (`net`, `net/http`, `bufio`, `sync`).
2. Define an unexported `countingProxy` holding: the `net.Listener`, the bound URL, a mutex,
   the connection count, the set of open connections (so cleanup can close them), and a
   `sync.WaitGroup` for the accept loop and per-connection goroutines. It holds no request
   bytes, headers or targets: nothing a client sends is stored, logged or put in an error.
3. `startProxy() (*countingProxy, error)`: `net.Listen("tcp", "127.0.0.1:0")` (loopback only,
   never the configured listen host and never a wildcard address). URL form:
   `"http://" + listener.Addr().String()` (e.g. `http://127.0.0.1:41234`). Start the accept
   loop in a goroutine.
4. Per accepted connection (except barrier connections, see T014): increment the count
   immediately on accept, then in its own goroutine set a 2 s read deadline, read one request
   head with `http.ReadRequest(bufio.NewReaderSize(conn, 8<<10))`, and answer
   `HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n` whether the
   method is `CONNECT` or an absolute-form proxy request (`HTTP_PROXY` style). Then close.
   The proxy NEVER dials the requested target, never resolves a host name, and never tunnels
   (lean rule: `cli-proxy` only needs the count; forwarding would add DNS and outbound
   traffic). A malformed or absent head is still a counted connection; just close it.
5. `close() error`: close the listener, close every open connection, wait for all goroutines.
   Idempotent.
6. Handler for `proxy_start`: decode `step.Harness.Args` into `struct{ Into string }`
   (`invalid proxy arguments` on decode error; `missing binding name` via `x.bind` when
   `into` is empty). Get the per-vector slot with
   `x.state("proxy", func() any { return &proxySlot{} })`; if the slot already holds a proxy,
   fail with `proxy already started` (one proxy per vector, data-model.md). Otherwise start
   it, store it in the slot, register `x.cleanup(p.close)` BEFORE binding, then
   `x.bind(args.Into, p.url)`. The URL is not a secret; bind it as an ordinary value.
7. Register from the file's `init`:
   `register(registration{name: "proxy_start", handler: ...})` and the same for
   `proxy_assert` (T014). `supported` is nil (always supported): the proxy is local and works
   in every mode and on every OS. Do not edit `registry.go`, `preflight.go`, `harness.go` or
   `run.go` (WP01 owns them).

**Files**: `internal/contracttest/run/proxy.go` (new).

**Validation**: `go vet ./...`; `TestProxyStartBindsLoopbackURL`,
`TestProxyStartTwiceFails`, `TestProxyClosedAfterVector`,
`TestProxyNeverDialsTarget` (T015).

### Subtask T014: `proxy_assert` (connection count)

**Purpose**: compare the observed connection count with `connections`, deterministically.

**Steps**:
1. Handler for `proxy_assert`: decode `step.Harness.Args` into
   `struct{ Connections *int }`; a missing or negative `connections` is
   `invalid proxy arguments`. If the slot holds no proxy (no `proxy_start` earlier in the
   vector), fail with `proxy not started`.
2. Accept barrier (the count must not lag behind a client that has already finished): a
   client's `connect()` returns once the kernel completes the handshake, before the proxy's
   `Accept` returns, so a CLI that connects and exits at once could be missed by a plain
   read of the counter and `connections: 0` would pass falsely. Before reading the count,
   `proxy_assert` dials the proxy's own listener once (`net.DialTimeout("tcp", addr, 2*time.Second)`)
   and waits (bounded, 2 s, value-free `proxy barrier timed out` on expiry, also on context
   cancellation) until the accept loop has accepted that connection. The kernel accept queue
   is FIFO, so every connection completed before the barrier has been accepted and counted
   by then. The accept loop recognises the barrier by comparing the accepted connection's
   `RemoteAddr()` with the barrier's `LocalAddr()` and does NOT count it; close it straight
   away. Barrier connections never change the count, so repeated asserts give the same
   answer.
3. The count is cumulative for the vector (there is no reset action in the README; do not
   add one). Compare: equal -> nil; otherwise fail with exactly
   `fmt.Sprintf("proxy saw %d connection(s), want %d", got, want)`. Counts are not secret;
   the message carries nothing a client sent.
4. Do not sleep or poll to "let connections settle"; the barrier is the only wait.

**Files**: `internal/contracttest/run/proxy.go`.

**Validation**: `TestProxyCountsRealConnect`, `TestProxyCountsImmediateClose`,
`TestProxyBarrierNotCounted`, `TestProxyAssertArguments` (T015), each run with `-count=3`.

### Subtask T015: `testdata/proxypkg`, preflight case and self-tests

**Purpose**: exercise the part end to end through `Run` with a tiny CLI under test, add the
part's preflight case, and hold the positive and negative controls.

**Steps**:
1. Create `internal/contracttest/run/testdata/proxypkg/` modelled on `run/testdata/pkg/`:
   `catalogue.json`, `contract-tests.md` (one row per vector id), `schemas/` (only what
   `load.Load` requires; no vector uses `expect.schema`), `vectors/fixtures/none.json`
   (fixture `none`, `extends: null`, `steps: []`, like `pkg`'s `ext.json`) and
   `vectors/proxy.json` (suite `proxy`, setup `none`). It must load with zero findings.
2. Create the test CLI `internal/contracttest/run/testdata/proxypkg/proxyclient/main.go`
   (under `testdata`, so it never ships and never enters `./...`). `argv[1]` selects:
   - `connect <proxy-url>`: dial the URL's host:port, write
     `CONNECT bus.example.test:8443 HTTP/1.1\r\nHost: bus.example.test:8443\r\n\r\n`, read the
     status line with a 3 s deadline; print `{"code":"ok"}` and exit 0 when a status line is
     read, else print `{"code":"no_reply"}` and exit 3.
   - `honour-env`: an `http.Client` with `Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}`
     and a 3 s timeout GETs `https://bus.example.test:8443/v1/health/ready`; the error is
     expected (the proxy answers 502) and ignored; print `{"code":"ok"}`, exit 0. Because the
     request goes to the proxy, `bus.example.test` is never resolved. This is the
     proxy-honouring CLI the frozen vector must catch.
   - `ignore-env`: touch no network; print `{"code":"ok"}`, exit 0 (a compliant CLI).
   - `record <path> <value>`: write value to path (mode 0600), print `{"code":"ok"}`.
   Generic names only; reply with `json.NewEncoder(os.Stdout)` like `testdata/fakecli`.
3. Vectors in `vectors/proxy.json` (subst `/cli/argv/2` from `proxy.url`; for the env
   vectors copy the frozen `cli-proxy` shape: `env` placeholders `example-value` for
   `HTTPS_PROXY`, `HTTP_PROXY`, `ALL_PROXY`, each substituted from `proxy.url`):
   - `proxy-connect-observed`: `proxy_start` into `proxy.url`; `connect` expects exit 0,
     code `ok`; `proxy_assert` `connections: 1`. Must pass.
   - `proxy-connect-wrong-count`: same, `proxy_assert` `connections: 2`. Must fail.
   - `proxy-connect-zero-control`: same, `proxy_assert` `connections: 0`. Must fail.
   - `proxy-env-honoured`: `proxy_start`; `honour-env` with the three env vars;
     `proxy_assert` `connections: 0`. Must fail at the assert step.
   - `proxy-env-ignored`: same with `ignore-env`. Must pass.
   - `proxy-assert-before-start`: `proxy_assert` `connections: 0` only. Must fail.
   - `proxy-url-recorded`: `proxy_start`; `record` with argv 2 from preset `marker` and argv
     3 from `proxy.url`; `proxy_assert` `connections: 0`. Must pass (used by the cleanup test).
4. In `internal/contracttest/run/proxy_test.go` add a helper `buildProxyClient(t)` that runs
   `go build -o <t.TempDir()/agent-bus[.exe]> ./testdata/proxypkg/proxyclient` (do not add a
   `TestMain`; WP01's `selftest_test.go` owns it). Then the tests:
   - `TestProxyPackageLoads`: `load.Load("testdata/proxypkg")` gives no findings.
   - `TestProxyPackage`: `Run` with `Options{CLI: <built client>, Preset: {"marker": ...}}`
     over the package; outcomes and exact reasons per AC-5 to AC-8.
   - Unit tests on `countingProxy` directly: `TestProxyStartBindsLoopbackURL`,
     `TestProxyCountsRealConnect`, `TestProxyCountsImmediateClose` (dial then close without
     writing, 20 iterations, assert count after each), `TestProxyBarrierNotCounted`,
     `TestProxyNeverDialsTarget`, `TestProxyAssertArguments`, `TestProxyStartTwiceFails`,
     `TestProxyClosedAfterVector`.
   - `TestProxyPreflight` (the part's preflight case): see AC-10.
5. Call `requireLoopback(t)` (from `selftest_test.go`) at the start of every test that
   listens.

**Files**: `internal/contracttest/run/proxy_test.go` (new),
`internal/contracttest/run/testdata/proxypkg/**` (new).

**Validation**: `go test -count=3 -run 'Proxy' ./internal/contracttest/run/`.

## Acceptance criteria

- AC-1: `TestProxyStartBindsLoopbackURL`: after `proxy_start` with `into: "proxy.url"`, the
  variable `proxy.url` parses as `http://127.0.0.1:<port>` with a non-zero port, and a TCP
  dial to that address succeeds. `TestProxyAssertArguments`: `proxy_start` with no `into`
  fails (`missing binding name`); `proxy_assert` with `connections` missing, or `-1`, fails
  with `invalid proxy arguments`.
- AC-2: `TestProxyCountsRealConnect` (positive control): a client sends
  `CONNECT bus.example.test:8443 HTTP/1.1` to the proxy and reads status `502`; the
  proxy's count is exactly 1; the assert with 1 passes and the asserts with 0 and 2 each
  fail with `proxy saw 1 connection(s), want 0` and `proxy saw 1 connection(s), want 2`.
- AC-3: `TestProxyCountsImmediateClose`: in each of 20 iterations a client dials and closes
  without writing a byte, and the assert run immediately afterwards (no sleep) reports the
  cumulative count `i` exactly. A counter read without the accept barrier must be the only
  way this can flake; the test runs 3 times green (`-count=3`).
- AC-4: `TestProxyBarrierNotCounted`: with no client traffic, three successive asserts with
  `connections: 0` all pass (barrier connections are never counted).
- AC-5: `TestProxyPackage`: `proxy-connect-observed` is `passed`;
  `proxy-connect-wrong-count` is `failed` with reason
  `/vectors/1/steps/2: proxy saw 1 connection(s), want 2` (or the runner's exact pointer
  format for step 2 of that vector, quoted in evidence); `proxy-connect-zero-control` is
  `failed` with `proxy saw 1 connection(s), want 0` at its step 2. A counter stuck at zero
  fails `proxy-connect-observed`, so the pair cannot both be green with a broken counter.
- AC-6: `TestProxyPackage`: `proxy-env-honoured` (the frozen `cli-proxy` shape run against
  a proxy-honouring CLI) is `failed` with a reason at its step 2 (`proxy_assert`) containing
  `proxy saw 1 connection(s), want 0`, NOT at the CLI step; `proxy-env-ignored` is `passed`.
- AC-7: `TestProxyPackage`: `proxy-assert-before-start` is `failed` with reason ending
  `proxy not started`.
- AC-8: `TestProxyClosedAfterVector`: after `Run` of `proxy-url-recorded` (outcome
  `passed`), the marker file holds the bound URL, and a TCP dial to that address fails
  (listener closed by the cleanup). A second run of `proxy-connect-observed` also leaves no
  listener (cleanup on a failing vector: use `proxy-connect-wrong-count`, assert the same).
- AC-9: `TestProxyNeverDialsTarget`: a test listener on `127.0.0.1:0` stands in for the
  target; a client sends `CONNECT <that address> HTTP/1.1` to the proxy and reads `502`; the
  test listener's accepted count is 0. `TestProxyStartTwiceFails`: a vector with two
  `proxy_start` steps fails with `proxy already started`.
- AC-10: `TestProxyPreflight`: with `defaultRegistry()`, a vector holding `proxy_start` and
  `proxy_assert` (top level, and nested inside `background` and inside `schedule`) gives
  `""` in `Managed` and `External` on `linux` and on `windows`; with `builtinRegistry()`
  alone the same vector still gives `harness:proxy_start` (WP01's 54-reason snapshot stays
  true). Loading `docs/design/slice-1-contracts` (relative path from the package
  directory), `Preflight` for frozen vector `cli-proxy` in `Managed` on `linux` returns
  `("", false)`.
- AC-11: no proxy error string, test log or report reason contains bytes a client sent: the
  only proxy reasons are `invalid proxy arguments`, `proxy already started`,
  `proxy not started`, `proxy barrier timed out` and the `proxy saw ...` count format
  (reviewer checks `proxy.go`; `countingProxy` has no field that stores request data).
- AC-12: `git diff --stat` against the base shows changes only under `owned_files`; the
  non-test line count of `proxy.go` is reported in the review evidence (target under 150).

## Notes

- E1 note (orchestrator, 2026-11-29): WP10 measures the whole self-test budget (NFR-001); build each test binary once per package (TestMain or `sync.Once`), never per test.
- No post-plan round-2 items apply to WP03.
- The frozen `cli-proxy` vector needs the real `message read` command and the `team_cli`
  setup, so it is not run here; WP10's conformance run grades it. Here the
  `proxy-env-honoured` / `proxy-env-ignored` pair reproduces its shape against the test CLI.
- The harness already builds the CLI environment from scratch (`run/cli.go` `command`), so a
  developer's own proxy variables never reach the CLI; do not change that (WP02 owns
  `cli.go`).
- If WP01's merged API names differ from those used here (`register`, `registration`,
  `x.state`, `x.cleanup`, `x.bind`, `defaultRegistry`, `builtinRegistry`), follow the merged
  code; a missing capability goes to WP01 as a change request, not an edit.

## Definition of Done

- `go vet ./...` clean.
- `go test ./...` green.
- Offline validation of both packages exits 0:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and
  `go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`.
- `go run ./cmd/hygiene` clean.
- Negative self-test shown failing against a wrong target, output quoted in the review
  evidence: `proxy-connect-wrong-count` and `proxy-env-honoured` reported `failed` (AC-5,
  AC-6). Also quote one temporary local run with the barrier removed or the counter stuck at
  zero showing `TestProxyCountsRealConnect` / `proxy-connect-observed` failing, then revert.
- Timing-involved self-tests run 3 times:
  `go test -count=3 -run 'Proxy' ./internal/contracttest/run/`, output quoted.
- All acceptance criteria AC-1 to AC-12 met.
- Subtask completion recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`
  for T013, T014 and T015 (event-sourced, no checkboxes).

## Risks

- **False green on `connections: 0`.** A proxy that never counts, or counts after the
  assert, passes the frozen vector for a CLI that does honour proxies. Closed by the
  positive control (AC-2, AC-5), the proxy-honouring CLI control (AC-6) and the accept
  barrier (AC-3).
- **Outbound traffic or DNS.** Tunnelling would resolve `bus.example.test`. The proxy never
  dials (AC-9).
- **Leaked listener or goroutines.** Cleanup is registered before binding and closes the
  listener and every open connection (AC-8). A per-connection 2 s read deadline keeps a
  silent client from holding a goroutine past the vector.
- **Request data in reports.** A CLI that honours `HTTP_PROXY` could send an absolute-form
  request carrying credentials to the proxy; the proxy reads the head only to answer and
  keeps nothing (AC-11).
- **Barrier mismatch.** Matching the barrier by address pair is exact on loopback; if the
  accept loop sees an unknown error, the assert fails value-free rather than guessing.

## Reviewer Guidance

- Reviewer is Claude Sonnet. Lean rule: a finding is a blocker only if it is likely in normal
  use or is a data, secret or security failure. For this mission a false green (a test or
  check that can pass without exercising what it claims) counts as likely in normal use.
  Two review rounds per checkpoint.
- Check first: the positive control really makes a CONNECT (status line read back) and the
  count is incremented on accept, not on a successful parse only.
- Check the barrier: dialled before the count is read, excluded from the count, bounded wait,
  no sleeps anywhere in `proxy.go`.
- Check `proxy-env-honoured` fails at the `proxy_assert` step, not earlier (otherwise it does
  not prove the frozen vector's assertion catches a proxy-honouring CLI).
- Check the proxy listens on `127.0.0.1` only, never dials, and stores no request bytes.
- Check cleanup is registered via `x.cleanup` and that the listener is gone after both a
  passing and a failing vector.
- Check no WP01 file (`registry.go`, `preflight.go`, `harness.go`, `run.go`,
  `selftest_test.go`) and no WP02 file (`cli.go`, `target.go`) changed.
- Not blockers: naming of unexported identifiers, the exact 502 response text, the layout of
  the synthetic package.
