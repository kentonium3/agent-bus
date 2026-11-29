---
work_package_id: WP02
title: Fault-injecting relay
dependencies:
- WP01
requirement_refs:
- FR-001
- FR-002
- FR-009
- NFR-002
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 6a8a097cff31b14274079fbade6e6d07779c6d52
created_at: '2026-11-29T07:08:45.630433+00:00'
subtasks:
- T007
- T008
- T009
- T010
- T011
- T012
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/relay.go
- internal/contracttest/run/relay_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/relay.go
- internal/contracttest/run/relay_test.go
- internal/contracttest/run/target.go
- internal/contracttest/run/cli.go
- internal/contracttest/run/testdata/relaypkg/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Fault-injecting relay

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Replace the runner's TCP pass-through with a TLS-terminating, fault-injecting relay that
implements the six README relay modes, request counting (`relay_reset_count`,
`relay_assert`) and the CLI `signal` with `on: relay_reply`, so the 20 `harness:relay`
and the `harness:relay_reset_count` pending reasons are lifted. Every mode and the
counter is proven by a positive control and a negative control (FR-009), and no relay
error carries request or reply bytes (NFR-002).

## Context

- Today `internal/contracttest/run/target.go` binds the relay listener at setup
  (`setupTarget`, `relay.connect`) and `startRelay` / `pipeConnection` copy raw TCP to
  `server.listen`. It cannot decode, count or fault anything, so `preflight.go` reports
  every `relay*` action and the `relay_reply` signal as `harness:relay...`.
- The contract is the frozen README (`docs/design/slice-1-contracts/README.md`):
  line 79 (Relay row: TLS on `relay.connect`, presenting the server's own certificate
  and key from the bus root, forwarding to the server, counting the HTTP requests it
  decoded since the last reset), lines 162-165 (CLI `signal` with `on: "relay_reply"`
  fires once the relay holds the server's complete reply to that CLI's request), line
  233 (`relay` modes, `match`, `times`, `after_bytes`, `response`) and line 234
  (`relay_reset_count` / `relay_assert`).
- The bus root's server certificate and key are `tls-server.crt` and
  `tls-server.private` under the root (`surfaces.md` ~line 1286, `controller configure`);
  the trust root is the `trust_root_file` variable the `root` fixture binds. The origin
  host is `bus.example.test` (README line 66).
- Frozen use, measured from the vectors (lean rule: implement exactly this):
  - `relay` modes: `drop_reply` 12, `respond` 8, `forward_then_respond` 4, `hold_reply` 3,
    `hold_then_drop` 1 (`release_after_seconds: 3`), `partial_write` 1
    (`cli-partial-write`, `after_bytes: 1`); every frozen `times` is 1;
    `match.idempotency_key: "present"` appears once (`cli-remove-unknown-effect`).
  - `response` forms: `status` with `body` (JSON), `headers` plus `body_text`
    (`cli-unusable-reply`, a 302 with `Location`), and `body_bytes` (4194305 bytes of `x`).
  - `relay_reset_count` 7 uses, `relay_assert` 6 uses with `requests` 0 or 3; the
    three-request assertion is in `cli-replay-not-ok` (`vectors/cli.json` ~line 1145:
    "The CLI made the original join, the departure probe and one base-bearer retry").
  - `signal` `{"name": "SIGKILL", "on": "relay_reply"}` in `cli-kill-after-send`
    (after a `hold_reply` rule) and `rh-power-loss` (`ci: false`, stays pending on
    `harness:fault_injector`).
- Key plan decisions (plan.md WP table row WP02, post-plan disposition items 5 and 6):
  - The listener stays the one bound at setup. The certificate and key are loaded on the
    first handshake (the `root` fixture creates them after setup), not at listen time.
  - The upstream connection is TLS, verified against the trust root and the fixture
    origin host (`ServerName: "bus.example.test"`).
  - With no rule armed the managed relay is an HTTP pass-through that still decodes and
    counts. In external mode the relay is always the existing TCP pass-through and the
    relay actions report `managed-only` in preflight.
  - `partial_write` decodes the request head to match, then counts `after_bytes` from
    the first body byte, forwards nothing upstream and closes the client connection.
- Derived decision (record it in the commit message and the review evidence): in
  external mode the relay is a TCP pipe and cannot decode requests, so
  `relay_reset_count`, `relay_assert` and the `relay_reply` signal also report
  `managed-only` externally. No frozen vector is affected (all relay-count vectors are
  CLI vectors, which need a managed target anyway).
- Depends on WP01: the step-aware action registry (`supported(step, mode, goos)`),
  per-vector `x.state(key, init)` and `x.cleanup(fn)`, and the registration hook each
  part calls from its own file's `init`. Use the exact names WP01 landed in
  `internal/contracttest/run/registry.go`; do not edit `registry.go`, `harness.go`,
  `preflight.go`, `run.go` or `env.go` (WP01 owns them). If the registry cannot express
  something this WP needs, raise a change request to WP01, do not patch around it.
- Downstream: WP10 runs the whole frozen package (relay vectors included) against the
  WP09 stub and builds the `rec-attach-rotation-lost` copy, which needs relay drop
  evidence (R2-1: the relay must record that it dropped a reply). Keep a per-vector
  record of drops that WP10 can read through the relay state (see T008).

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never
  pick a base branch.
- Implementation command:
  `spec-kitty agent action implement WP02 --agent codex --mission slice-1-harness-01M8JXNS`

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

WP02 has no contract-package edits. Budget guide: `relay.go` plus the `target.go` and
`cli.go` changes should stay near 450 non-test lines.

### Subtask T007: TLS relay on the setup-bound listener

**Purpose**: turn the existing relay listener into a TLS-terminating HTTP/1.1 relay in
managed mode, keep the TCP pass-through in external mode, and give every relay action a
per-vector home.

**Steps**:
1. Create `internal/contracttest/run/relay.go` with a `relay` type held per vector
   through WP01's `x.state("relay", init)`. It owns: the listener, the armed rules, the
   decoded-request counter, a "reply held" event source (T010), a drop record (T008) and
   a `sync.WaitGroup` for connection goroutines. Teardown (listener close, connection
   close, wait) is registered with `x.cleanup`, so it runs on success, failure and
   cancellation before the workspace is removed.
2. In `internal/contracttest/run/target.go`, keep the listener bound in `setupTarget`
   exactly as today (including the `relay.connect` preset) and change only the relay
   start: in managed mode (`x.cli != ""`) start the TLS relay; in external mode keep
   `startRelay` / `pipeConnection` as the TCP pass-through. Do not change port
   reservation, seeding or the trust-root preset logic.
3. Server side: wrap the listener with `tls.NewListener` using a `tls.Config` whose
   `GetCertificate` loads `filepath.Join(<root>, "tls-server.crt")` and
   `filepath.Join(<root>, "tls-server.private")` (root = the stored `root` variable) on
   the first handshake and caches the pair after the first successful load. A handshake
   before the files exist fails that handshake only; a later handshake loads them.
   Set `NextProtos: []string{"http/1.1"}` so clients do not negotiate HTTP/2.
4. Upstream side: dial `server.listen` with `tls.Dial`-equivalent through a
   `net.Dialer` bound to the vector context, `RootCAs` from the PEM at the stored
   `trust_root_file` (read on first dial), `ServerName: "bus.example.test"`,
   `NextProtos: []string{"http/1.1"}`. A verification failure closes the client
   connection without a reply. Never skip verification.
5. Per client connection: loop `http.ReadRequest` on a `bufio.Reader` (keep-alive: many
   requests per connection). For each decoded request head, increment the counter
   (every decoded head counts, whatever rule applies), then look for an armed rule
   (T008/T009). With no matching rule, forward the request to one upstream connection
   per client connection, read the response with `http.ReadResponse`, write it back
   unchanged (status, headers, body; keep `Host: bus.example.test:8443`), and continue.
   Close both sides when either side closes or the vector context ends.
6. Error values are constants or `errors.New` strings with no request, header, body or
   reply bytes and no secret variable values (for example
   `errors.New("relay: upstream verification failed")`). Nothing in the relay logs.

**Files**: `internal/contracttest/run/relay.go` (new), `internal/contracttest/run/target.go`.

**Validation**:
- `TestRelayLoadsCertificateOnFirstHandshake` (relay_test.go): start the relay with an
  empty temp root; a TLS dial fails; write `tls-server.crt` / `tls-server.private`
  into the root; the next dial succeeds and verifies for `bus.example.test` against the
  test CA.
- `TestRelayVerifiesUpstream`: an upstream presenting a certificate from a different CA
  gets no request forwarded and the client sees the connection closed without a reply.
- `TestRelayExternalModeIsTCPPassThrough`: external mode still pipes raw bytes (the
  existing `TestExternalRun` in selftest_test.go stays green).

### Subtask T008: `drop_reply`, `respond`, `forward_then_respond`

**Purpose**: the three modes that decide what happens to a forwarded or answered
request, with `match` and `times`.

**Steps**:
1. In `relay.go`, implement the `relay` action handler: decode `mode`, `match`
   (`method`, `path`, optional `idempotency_key` whose only value is `"present"`),
   `times` (integer >= 1; the frozen vectors use 1), and the mode arguments. Reject an
   unknown mode, a missing `match.method` / `match.path`, or `times < 1` as a step error
   (`failed`), not as pending.
2. Arming appends the rule to a FIFO list. A decoded request uses the first armed rule
   whose method equals the request method, whose path equals `URL.Path` exactly (no
   query match), and, if `idempotency_key: "present"`, whose request carries a
   non-empty `Idempotency-Key` header. Using a rule decrements its remaining count; a
   rule at zero is removed. Unmatched requests pass through (T007 step 5).
3. `drop_reply`: forward the request, read the complete upstream response including its
   body, discard it, record a drop (method, path, a per-vector sequence number; no bytes)
   in the relay's drop record, signal "reply held" (T010), then close the client
   connection without writing any response byte.
4. `respond`: do not forward. Read and discard the request body, then write `response`:
   `status`; optional `headers` (set exactly as given); and exactly one of `body` (the
   JSON value serialised with `Content-Type: application/json` unless `headers` sets
   one), `body_text` (bytes as given) or `body_bytes` (that many `x` bytes, streamed, not
   allocated as one string). Set `Content-Length`. The connection stays usable.
5. `forward_then_respond`: forward, read and discard the complete upstream reply, then
   write `response` as in `respond`.
6. Expose for tests and for WP10 an accessor on the relay state returning the number of
   drops recorded (and their method/path), never their bytes.

**Files**: `internal/contracttest/run/relay.go`.

**Validation**:
- `TestRelayDropReplyCommitsThenEOF` (positive control): an in-test TLS upstream
  (`httptest.NewUnstartedServer` + `StartTLS` with a leaf for `bus.example.test`)
  counts handled `POST /v1/message/send`. Arm `drop_reply` times 1; one POST through
  the relay: upstream commit count is 1, the client gets `io.EOF` or
  `io.ErrUnexpectedEOF` with zero response bytes, the relay's drop count is 1. A second
  POST (rule used up) gets the upstream reply.
- `TestRelayRespondDoesNotForward`: `respond` with `status: 403` and a JSON body;
  upstream count stays 0; client sees 403 and the body.
- `TestRelayRespondBodyForms`: `body_text` with a `Location` header (302) arrives
  byte for byte with the header; `body_bytes: 4194305` arrives as exactly 4194305 `x`.
- `TestRelayForwardThenRespond`: upstream count 1; client sees the configured 500, not
  the upstream reply.
- `TestRelayMatchIdempotencyKeyPresent`: a request without `Idempotency-Key` passes
  through; one with it is dropped.

### Subtask T009: `hold_then_drop`, `hold_reply`, `partial_write`

**Purpose**: the three modes about timing and byte boundaries.

**Steps**:
1. `hold_then_drop`: accept the matched request, forward nothing, wait
   `release_after_seconds` (non-negative number, required; reuse `seconds()` from the
   runner) or until the vector context ends, then close the client connection without a
   reply. Use a timer plus the vector context, no polling sleeps.
2. `hold_reply`: forward, read the complete upstream reply, signal "reply held" (T010),
   then hold it unsent until the client connection goes away (detect with a blocking
   read on the client side returning an error) or the vector context ends; never write
   the held reply.
3. `partial_write`: after `http.ReadRequest` has decoded the head and matched, read
   exactly `after_bytes` bytes from the request body (integer >= 1, default 1) starting
   at the first body byte, forward nothing upstream (do not even dial for this request),
   and close the client connection immediately, without reading further body bytes and
   without replying. Do not wrap the body in anything that reads ahead past
   `after_bytes` (for example `io.ReadFull` into a buffer of exactly `after_bytes`; no
   `io.Copy`, no `ReadAll`, no `http.Request.ParseForm`). If the body ends before
   `after_bytes`, close anyway.
4. Note on buffering: `bufio.Reader` may already hold body bytes the client sent in the
   same segment as the head; that is fine. What must not happen is the relay waiting for
   more client bytes than `after_bytes` before closing.

**Files**: `internal/contracttest/run/relay.go`.

**Validation**:
- `TestRelayHoldThenDrop`: with `release_after_seconds: 0.2`, the client connection
  closes between 0.2 s and 2 s after the request, with no reply; upstream count 0.
- `TestRelayHoldReplyNeverDelivers`: upstream count 1; the client read blocks; closing
  the client releases the relay goroutine (the relay's WaitGroup drains within 2 s).
- `TestRelayPartialWriteBoundary` (R2-6, see AC-6).
- `TestRelayPartialWriteThenReplay`: first matching POST is closed with upstream
  count 0; the replay (rule used up) passes through and upstream count becomes 1.

### Subtask T010: counting and the `relay_reply` signal

**Purpose**: `relay_reset_count`, `relay_assert`, and the CLI signal that fires once
the relay holds a reply.

**Steps**:
1. In `relay.go`, register `relay_reset_count` (no arguments; sets the counter to 0) and
   `relay_assert` (`requests`, a required non-negative integer; fails with
   `fmt.Errorf("relay_assert: decoded %d requests, expected %d", got, want)` on a
   difference; counts are not secret). The counter is safe for concurrent connections
   (`sync/atomic` or the relay mutex).
2. Register through WP01's registry, under WP01's fixed key `cli:relay_reply`, the CLI `relay_reply` signal routing with a
   `supported` returning `managed-only` in external mode and `os:windows` on Windows
   (the timed signal is already `os:windows` there), `""` otherwise.
3. In `internal/contracttest/run/cli.go` `runCLI`: accept `signal.on == "relay_reply"`
   (today any `On` is rejected as "invalid CLI signal"; keep rejecting any other `On`
   value and keep rejecting `after_seconds` combined with `on`). Before
   `child.Start()`, take the relay's current "reply held" generation; after start, wait
   for a held reply newer than that generation, the child's exit, or the context. On
   the event send the signal exactly as the timed path does, so `result.Killed` and the
   "requested CLI signal was not delivered" failure behave the same. If the child exits
   first, the step fails with the existing "requested CLI signal was not delivered"
   error (never a hang).
4. "Reply held" fires for `hold_reply` and `drop_reply` (both hold the complete server
   reply). Implement it as a generation counter plus a `sync.Cond` or a channel that is
   closed and replaced on each event, so a waiter cannot miss an event that happens
   between snapshot and wait.
5. Do not change any other behaviour in `cli.go` (environment, labels, stdin/stdout
   handling, timeouts).

**Files**: `internal/contracttest/run/relay.go`, `internal/contracttest/run/cli.go`.

**Validation**:
- `TestRelayCountsUnarmedRequests` (R2-new, see AC-8).
- `TestRelayAssertWrongCountFails`: after 3 decoded requests, `relay_assert` with 2
  fails and the reason names 3 and 2; with 3 it passes.
- `TestRelayReplySignal`: via the relaypkg vectors in T012 (`relay-reply-kill` passes
  with `killed: true`; `relay-reply-never-held` fails with "requested CLI signal was not
  delivered" within the CLI timeout).

### Subtask T011: `testdata/relaypkg` and the part's preflight case

**Purpose**: a synthetic contract package and a small managed target so the relay is
exercised end to end through `Run`, plus the relay's preflight case.

**Steps**:
1. Create `internal/contracttest/run/testdata/relaypkg/` modelled on
   `run/testdata/pkg/`: `catalogue.json`, `contract-tests.md` (one row per vector id),
   `schemas/` (only what the vectors need), `vectors/fixtures/root.json` and
   `vectors/relay.json`. It must load with `load.Load` with zero findings.
2. Create the test target program
   `internal/contracttest/run/testdata/relaypkg/relaytarget/main.go` (the loader only
   walks `schemas/` and `vectors/`, and Go tooling ignores `testdata`, so this never
   ships and never enters `./...`). It implements just enough:
   - `controller configure --root R --listen L`: create a test CA, a leaf for
     `bus.example.test`, and write `trust-root.crt`, `tls-server.crt`,
     `tls-server.private` (mode 0600) and the listen address under R; print
     `{"code":"ok","data":{"root":R,"trust_root_file":...}}`.
   - `controller run --root R`: serve TLS with the root's leaf; `GET /v1/health/ready`
     answers `{"code":"ok"}`; `POST /v1/message/send` records one commit (append a line
     to a file under R) and answers 201 with a small JSON envelope; stop on SIGTERM or
     stdin EOF, like `testdata/fakecli`.
   - `send --connect A --trust F [--count N]`: send N (default 1) POSTs over ONE
     keep-alive HTTP/1.1 client connection to `https://bus.example.test:8443` dialled at
     A; print `{"code":"ok"}` and exit 0 on N replies, print
     `{"code":"outcome_unknown"}` and exit 3 on a transport error.
   - `commits --root R`: print `{"commits": <n>}`.
   Generic names only; no secret material beyond test-generated keys under the temp root.
3. `vectors/fixtures/root.json`: configure (binding `trust_root_file`), `server_start`,
   `wait_ready`, mirroring how the runner's existing managed fixtures do it.
4. Vectors (use template `subst` for `{relay.connect}`, `{trust_root_file}`, `{root}` as
   `TestManagedRun` does): `drop-reply-commits` (drop_reply, `send` expects exit 3, then
   `commits` expects 1), `drop-reply-claims-success` (same rule, `send` expects exit 0:
   must fail), `partial-write-then-replay` (partial_write, `send` exit 3, `commits` 0,
   `send` exit 0, `commits` 1), `count-unarmed` (`relay_reset_count`, `send --count 3`,
   `relay_assert` 3), `count-wrong` (same with `relay_assert` 2: must fail),
   `count-stuck-zero-control` (same with `relay_assert` 0: must fail),
   `relay-reply-kill` (hold_reply, `send` with `signal` SIGKILL `on: relay_reply`,
   expect `killed: true`), `relay-reply-never-held` (hold_reply on a path the CLI never
   calls, same signal: must fail), `sentinel-redaction` (respond with a body containing
   the sentinel `relay-sentinel-0000`, expectation that cannot match: must fail).
5. Preflight case in `relay_test.go` (`TestRelayPreflight`): with the full registry,
   each of the six modes, `relay_reset_count`, `relay_assert` and the `relay_reply`
   signal give `""` in `Managed` on linux; the modes, counter actions and signal give
   `managed-only` in `External`; the `relay_reply` signal gives `os:windows` in
   `Managed` on windows; nesting inside `background`/`schedule` gives the same reasons.

**Files**: `internal/contracttest/run/testdata/relaypkg/**` (new),
`internal/contracttest/run/relay_test.go`.

**Validation**: `TestRelayPackageLoads` asserts `load.Load("testdata/relaypkg")` returns
no findings; `go run ./cmd/contract-test validate internal/contracttest/run/testdata/relaypkg`
is not required (synthetic), but loading must be clean.

### Subtask T012: self-tests (positive and negative pairs)

**Purpose**: prove every relay behaviour can fail (FR-009) and that a pass means the
relay actually did the thing.

**Steps**:
1. In `relay_test.go`, add `TestRelayPackage`: build `testdata/relaypkg/relaytarget`
   once into `t.TempDir()` with `go build -o <dir>/agent-bus[.exe]` (do not add a second
   `TestMain`; `selftest_test.go` already owns it), skip on Windows where the vector
   needs a signal (`t.Skip` with reason "os:windows"), and run `Run(t.Context(), pkg,
   Options{CLI: built})` over the package. Grade results by id from the report with the
   existing `assertResults` helper: the passing ids `drop-reply-commits`,
   `partial-write-then-replay`, `count-unarmed`, `relay-reply-kill` are `passed`; the
   controls `drop-reply-claims-success`, `count-wrong`, `count-stuck-zero-control`,
   `relay-reply-never-held`, `sentinel-redaction` are `failed`, each at the expected
   step pointer.
2. Assert the failure reason of each control names the step pointer of the faulted step
   (for example `/vectors/<n>/steps/<k>: CLI exit code differs`) so a control that fails
   for an unrelated reason (setup, build) does not count.
3. Redaction: marshal the report to JSON and render the text report; neither contains
   `relay-sentinel-0000`, nor any request or reply body bytes.
4. In-process tests (T007-T010 validations) use a shared helper in `relay_test.go` that
   creates a temp root with generated `tls-server.crt` / `tls-server.private` /
   `trust-root.crt`, an in-test TLS upstream with a commit counter, and a relay bound
   to `localhost:0`. Every wait is bounded (deadlines of at most 2-5 s) and event-driven;
   no fixed sleeps longer than needed for a negative timing assertion.
5. Run the timing-sensitive tests three times:
   `go test ./internal/contracttest/run -run 'Relay' -count=3`.

**Files**: `internal/contracttest/run/relay_test.go`.

**Validation**: all relay tests pass three times in a row; each negative control is
quoted failing in the review evidence.

## Acceptance criteria

1. AC-1: `TestRelayLoadsCertificateOnFirstHandshake`: a TLS dial to the relay before
   `tls-server.crt` / `tls-server.private` exist fails; after writing them, the next dial
   succeeds and the presented certificate verifies for `bus.example.test` against the
   test CA. No relay restart in between.
2. AC-2: `TestRelayVerifiesUpstream`: with an upstream whose certificate is issued by a
   different CA, upstream handled-request count is 0 and the client sees the connection
   closed without any response byte.
3. AC-3: `TestRelayDropReplyCommitsThenEOF` (positive control): one matching POST gives
   upstream commit count exactly 1, client error `io.EOF` or `io.ErrUnexpectedEOF` with
   0 response bytes, relay drop count 1; the next POST is answered normally.
4. AC-4: `TestRelayPackage`, id `drop-reply-commits` is `passed` (CLI exit 3, `commits`
   1) and id `drop-reply-claims-success` is `failed` with a reason pointing at its
   `send` step (a CLI that reports success after a real `drop_reply` fails).
5. AC-5: `TestRelayRespondDoesNotForward`, `TestRelayRespondBodyForms`,
   `TestRelayForwardThenRespond`, `TestRelayMatchIdempotencyKeyPresent`,
   `TestRelayHoldThenDrop`, `TestRelayHoldReplyNeverDelivers` each pass with the
   outcomes stated in T008/T009 (upstream counts 0, 0, 1, -, 0, 1 respectively; exact
   status, header and byte count for the body forms).
6. AC-6: `TestRelayPartialWriteBoundary` uses a paced raw TLS client: it writes the
   request head for `POST /v1/message/send` with `Content-Length: 64`, then exactly
   `after_bytes` (1) body byte, then withholds the remaining 63 bytes and reads with a 2 s
   deadline. The read returns EOF or a connection-reset error before the deadline
   (closure observed while the remainder is still withheld), and the upstream
   handled-request count is 0. The same helper run against an in-test "draining" relay
   (a small test listener that reads the whole declared body before closing) reports a
   failure (deadline reached without closure), proving a relay that drains the body
   fails this test. (post-plan round 2, lead ruling 2026-11-29: item 6)
7. AC-7: `TestRelayPartialWriteThenReplay` and `TestRelayPackage` id
   `partial-write-then-replay`: upstream count 0 after the first matching attempt and 1
   after the replay; the vector is `passed`.
8. AC-8: `TestRelayCountsUnarmedRequests`: with no rule armed, after
   `relay_reset_count`, a client sends 3 HTTP requests over ONE managed TLS connection
   through the relay (asserted with `httptrace.GotConnInfo.Reused == true` for requests
   2 and 3, and the relay's accepted-connection count equal to 1); `relay_assert` with
   `requests: 3` passes, and `relay_assert` with 0 and with 2 each fail. In
   `TestRelayPackage`, `count-unarmed` is `passed` while `count-wrong` and
   `count-stuck-zero-control` are `failed`, so a counter stuck at zero cannot pass this
   control. This mirrors the frozen three-request assertion in `cli-replay-not-ok`
   (`docs/design/slice-1-contracts/vectors/cli.json` ~line 1145). (post-plan round 2,
   lead ruling 2026-11-29: item new - relay counts unarmed)
9. AC-9: `TestRelayAssertWrongCountFails`: the failure reason is exactly
   `relay_assert: decoded 3 requests, expected 2`.
10. AC-10: `TestRelayPackage` id `relay-reply-kill` is `passed` with `killed: true`
    (Linux and macOS), and `relay-reply-never-held` is `failed` with reason containing
    `requested CLI signal was not delivered`, in under the CLI step timeout (no hang).
11. AC-11: `TestRelayPreflight`: the reasons in T011 step 5 hold exactly (`""` managed
    linux; `managed-only` external for the six modes, `relay_reset_count`,
    `relay_assert` and the `relay_reply` signal; `os:windows` for the `relay_reply`
    signal on windows; same reasons when nested in `background` and `schedule`).
12. AC-12: a preflight table check over the frozen package
    (`load.Load("../../../docs/design/slice-1-contracts")`, `Managed`, `linux`, full
    registry) in `TestRelayLiftsFrozenPending`: no vector's pending reason begins with
    `harness:relay`; `rh-power-loss` and `rh-durable-publication` are still pending (both
    expected `harness:fault_injector`). WP01's 54-reason snapshot test is unaffected
    because it builds a built-ins-only registry.
13. AC-13: `TestRelayPackage` id `sentinel-redaction` is `failed`, and neither the JSON
    report nor the text report contains `relay-sentinel-0000`; no relay error string in
    `relay.go` is built from request or reply bytes (reviewer greps `relay.go` for
    `fmt.Errorf` / `errors.New` arguments).
14. AC-14: external mode is unchanged: `TestExternalRun` and `TestManagedRun` in
    `selftest_test.go` pass without edits, and `relay.connect` preset handling in
    `setupTarget` is unchanged.
15. AC-15: every relay test passes in
    `go test ./internal/contracttest/run -run 'Relay' -count=3`, and the relay's
    connection goroutines are all gone at vector end (the existing `leak_test.go` stays
    green; `TestRelayHoldReplyNeverDelivers` asserts the WaitGroup drains within 2 s).

## Notes

- E1 note (orchestrator, 2026-11-29): WP10 measures the whole self-test budget (NFR-001); build each test binary once per package (TestMain or `sync.Once`), never per test.
- R2 item 5 (relay startup) is closed by T007 (bound listener kept, certificate on first
  handshake, upstream verified, external pass-through kept). (post-plan round 2, lead
  ruling 2026-11-29: item 5, closed)
- `testdata/fakecli` writes `leaf.pem` / `leaf-key.pem`, not the surface names
  `tls-server.crt` / `tls-server.private`, so it cannot serve as a managed relay target.
  WP02 does not edit `fakecli` (unowned, used by WP01's self-tests); it uses its own
  `testdata/relaypkg/relaytarget` instead. Coordination note for WP09: the stub target
  must write the surface names (`surfaces.md` ~line 1286) or every relay vector fails in
  WP10's conformance run.
- Coordination note for WP10 (R2-1): the `rec-attach-rotation-lost` copy needs relay
  drop evidence. The relay's drop record (T008 step 6) is the source; WP10 reads it
  through the relay's per-vector state, so keep the accessor unexported but stable and
  documented in a one-line comment.
- The matcher compares `URL.Path` only; no frozen vector matches on a query string.
- `times` is honoured generally but only `1` is exercised by the frozen package; a
  self-test with `times: 2` is not required.
- If the WP01 registry cannot express the `relay_reply` signal routing or the
  external-mode `managed-only` reasons, stop and raise a change request to WP01.

## Definition of Done

- `go vet ./...` and `go test ./...` pass.
- Offline validation of both packages passes:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (and the deferred
  package if present in the repo).
- `go run ./cmd/hygiene` passes.
- The negative self-tests are shown failing against a wrong target, with output quoted
  in the review evidence: `drop-reply-claims-success`, `count-wrong`,
  `count-stuck-zero-control`, `relay-reply-never-held`, and the draining-relay variant of
  `TestRelayPartialWriteBoundary`.
- Timing-dependent self-tests run 3 times without a flake
  (`go test ./internal/contracttest/run -run 'Relay' -count=3`), output quoted.
- AC-1 to AC-15 met.
- Each subtask recorded done with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced; no
  checkboxes).

## Risks

- Timing flakiness in `hold_then_drop`, `hold_reply` and the `relay_reply` signal: use
  events (generation counter, context, timers), bounded deadlines, and run three times.
- Keep-alive handling: a relay that closes after every response would pass most vector
  tests but break AC-8 and real CLIs that reuse connections; AC-8 pins it.
- `partial_write` read-ahead: any helper that drains the body (ParseForm, ReadAll,
  io.Copy to upstream) silently turns the boundary into a full-body read; AC-6 pins it.
- HTTP/2: if the relay or upstream negotiates h2, `http.ReadRequest` decoding breaks;
  both sides advertise only `http/1.1`.
- Secret leakage: bodies carry bearers and retry keys in real vectors; no relay error,
  report or log may include them (AC-13).
- Line budget (NFR-004): keep the relay to the six frozen modes and their frozen
  arguments; no generic proxy features.

## Reviewer Guidance

- Reviewer: Claude Sonnet. Lean rule: a finding is a blocker only if it is likely in
  normal use, or is a data, secret or security failure. A false green (a test or control
  that passes without exercising what it claims) counts as likely in normal use. Two
  review rounds per checkpoint.
- Check that each positive control asserts the upstream side (commit count) and not only
  the client side, and that each negative control fails at the named step pointer, not in
  setup.
- Check AC-6 really withholds the remainder (the client must not write more body bytes
  before observing closure) and that the draining variant is a different listener, not a
  flag that the real relay never exercises.
- Check AC-8 really reuses one connection (connection count 1, `Reused` true).
- Check upstream TLS verification is never disabled (`InsecureSkipVerify` must not
  appear in `relay.go`).
- Check `cli.go` changes are confined to the `relay_reply` signal path and that a missing
  held reply fails instead of hanging.
- Check no file outside `owned_files` changed, and no WP01 file was edited.
