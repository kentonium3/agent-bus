---
work_package_id: WP09
title: Stub server, HTTP client and heartbeat self-tests
dependencies:
- WP01
requirement_refs:
- FR-007
- FR-009
- FR-010
- C-004
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 49f35ce1b885f47c9146fcb5e4fbc97969be3b45
created_at: '2026-11-29T07:08:43.855232+00:00'
subtasks:
- T044
- T045
- T046
- T047
- T048
- T049
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/testdata/stubtarget/main.go
- internal/contracttest/run/testdata/stubtarget/server.go
- internal/contracttest/run/testdata/stubtarget/install.go
- internal/contracttest/run/testdata/stubtarget/store.go
- internal/contracttest/run/testdata/stubtarget/hooks.go
- internal/contracttest/run/stub_test.go
- internal/contracttest/run/http_selftest_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/testdata/stubtarget/main.go
- internal/contracttest/run/testdata/stubtarget/server.go
- internal/contracttest/run/testdata/stubtarget/install.go
- internal/contracttest/run/testdata/stubtarget/store.go
- internal/contracttest/run/testdata/stubtarget/hooks.go
- internal/contracttest/run/stub_test.go
- internal/contracttest/run/http.go
- internal/contracttest/run/heartbeat.go
- internal/contracttest/run/http_selftest_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP09 - Stub server, HTTP client and heartbeat self-tests

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build a test-only stub target (`run/testdata/stubtarget`, a `package main` program that is
never imported by product code) that passes, by id, the `root` fixture and the frozen
root-based vectors `cl-install-tuple` and `cl-run`, with an init-time extension hook so WP10
and WP11 add behaviour in their own files. Check the HTTP client (`run/http.go`) and the
heartbeat loops (`run/heartbeat.go`) against the README, close any gap, and prove both with
paired positive and negative self-tests.

## Context

- **Why.** The product binary does not exist yet (mission A builds it); the managed path
  (CLI steps, `server_start`, readiness, HTTP over TLS, relay listener) needs a real target
  (FR-010). Post-plan finding 1 (kept false-green blocker): the stub could fail in `team`
  setup and still satisfy the count, so it is pinned to pass three named things by id and
  WP10 grades by id (plan.md, post-plan disposition row 1).
- **What depends on it.**
  - WP10 runs the whole frozen package against this stub, adds `stubtarget/attach.go`
    (minimal `attach`) and a managed store vector that reads the record this stub seeds
    (R2-2, T046 below). WP10 must not edit WP09's files.
  - WP11 adds `stubtarget/bearers.go` (overlapping continuity rejoins, a lost-update mode that
    writes the bearer store without its lock). WP11 must not edit WP09's files either.
  - Both register through `hooks.go` (see "Hand-off to WP10 and WP11").
- **Dependencies.** WP01 (registry, `register`, `x.state`, `x.cleanup`; and the test-file
  ownership split: `selftest_test.go` with its `TestMain`, `externalServer`, `assertResults`,
  `testCertificates` and `requireLoopback` helpers stays WP01's). Use those helpers from
  your own test files; do not edit them. WP09 lands in wave 2 in parallel with WP02; until
  WP02 lands, `relay.connect` is today's TCP pass-through in `run/target.go`.
- **Contract text that governs the stub** (read it before writing code):
  - `docs/design/slice-1-contracts/surfaces.md` "Local operations" (~lines 1280-1365):
    `controller configure`, `controller run`, `install configure` account-only form and the
    provisioning tuple; "Local files" and the bearer-store lock (~lines 1125-1140);
    "Stored records" (~lines 1367-1420: `store.db`, buckets, RFC 8785 values, key encoding).
  - File names the stub MUST use under the root (surfaces.md ~line 1285): `store.db`,
    `trust-root.crt`, `tls-server.crt`, key `tls-server.private`, `operator.bearer` (0600),
    `endpoint.json` (0600, `urn:agent-bus:contract:local.endpoint:1`). WP02's relay loads
    `tls-server.crt` / `tls-server.private` from the root on its first handshake
    (WP02 T007); a stub using other names (as `testdata/fakecli` does with `leaf.pem`) makes
    every relay vector fail in WP10.
  - Client files: `$XDG_CONFIG_HOME/agent-bus/client.json`
    (`urn:agent-bus:contract:local.client-config:1`) and `$XDG_CONFIG_HOME/agent-bus/bearers.json`
    (`urn:agent-bus:contract:local.bearer-store:1`), lock file `bearers.json.lock`.
  - Fixture: `docs/design/slice-1-contracts/vectors/fixtures/root.json` (configure, `server_start`,
    `read_file` of the operator bearer, `GET /v1/health/ready`, `install configure`).
  - Vectors: `vectors/cli-local.json` `cl-run` (~line 265) and `cl-install-tuple`
    (~line 1062); suite `setup` is `root`.
  - README "Harness parts" rows **HTTP client** (~line 78) and **Heartbeats** (~line 80);
    "Running a step" (~lines 142-170); "Matching an expectation" (~lines 172-200); action
    rows `wait`, `heartbeat`, `heartbeat_stop` (~lines 225-231).
- **Existing code to read.** `run/server.go` (`server_start` runs `controller run --root
  <root> --json` with stdin held open, polls `GET /v1/health/ready` for `code: ok`, stops
  with SIGTERM, Kill on Windows), `run/target.go` (`setupTarget` seeds `root`, `missing.root`,
  `server.listen`, `relay.connect`), `run/cli.go` (plain CLI steps get empty stdin),
  `run/http.go`, `run/heartbeat.go`, `run/report.go`, `testdata/fakecli/main.go` (certificate
  and TLS pattern; do not edit it), `cmd/contract-test/run.go` (JSON report encoding).
- **Lean rule.** The stub answers only what the `root` fixture, `cl-install-tuple` and
  `cl-run` need, plus the seed record (T046) and the hook. It is not a second product
  (IC-06 risk). Everything else answers fast with a refusal so WP10's full run stays inside
  the 5-minute suite budget (NFR-001: "the stub fails most vectors in setup").
- **C-004.** The stub lives under `testdata` (ignored by `go build ./...` and `go vet ./...`),
  is built only by tests via `go build ./testdata/stubtarget`, and no non-test package
  imports it.

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick a
  base branch.
- Implementation command:
  `spec-kitty agent action implement WP09 --agent codex --mission slice-1-harness-01M8JXNS`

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

WP09 touches no file under `docs/design/slice-1-contracts`. If the stub cannot pass a pinned
vector because the vector itself looks wrong, STOP and report to the lead; never edit the
vector.

### Subtask T044: Stub skeleton, TLS server, `controller configure`/`run`, health, hooks

**Purpose.** A small program the harness can run as `--cli`, answering the root fixture's
configure, start and readiness steps and `cl-run`, with an extension registry for WP10/WP11.

**Steps.**

1. `stubtarget/hooks.go`: the extension registry exactly as in "Hand-off to WP10 and WP11".
   WP09's own commands, routes and modes register through it from their files' `init`.
2. `run/testdata/stubtarget/main.go`: after `init`, check `stubMode` is empty or registered
   (else stderr `unknown stub mode`, exit 98). Dispatch `os.Args[1:]` by longest matching
   registered command path. No match: write one `usage_invalid` envelope (operation
   `cli.unresolved`, see `schemas/cli/cli.unresolved.response.schema.json`) and exit 2.
   Never block on an unknown command. Shared envelope helpers live here:
   `type envelope struct` (members in contract order: `schema_version`, `operation`,
   `status`, `code`, `message`, `data`, `next_step`, `warnings`, `exclusions`, then optional
   `scope`, `retry_after_seconds`), `writeEnvelope(w io.Writer, e envelope)` (exactly one JSON
   document and one newline on stdout, README "CLI steps"), `ok(op string, data any) envelope`,
   `refused(op, code string) envelope` (status `refused`, `data` null, warnings and exclusions
   `[]`). Copy `message` and `next_step` texts verbatim from the vectors that pin them.
3. `server.go`, command `controller configure` (`--root`, `--hat`, `--origin`, `--listen`,
   all required, else `usage_invalid`): create the root with mode 0700; generate a CA
   (`trust-root.crt`) and a leaf for DNS name `bus.example.test` (`tls-server.crt`,
   `tls-server.private`, 0600) as `testdata/fakecli` `newCertificates` does; write
   `operator.bearer` (0600) holding a fresh random secret (hex of 32 random bytes, newline);
   write `endpoint.json` (0600, schema `local.endpoint:1`: `schema_version`, `hat`, `origin`,
   `listen`, `trust_root_file`, `tls_certificate_file`, `tls_private_file`); create
   `store.db` (T046). Reply `ok` with `data` `root`, `hat`, `origin`, `listen`,
   `trust_root_file`, `operator_bearer_file`, `endpoint_file`, `operator_id` (`c-` plus 26
   characters `[0-9a-z]`, `common.schema.json` `bearer_id`). A non-empty existing root: reply
   `state_conflict` exit 2 (lean: the pinned vectors only configure a fresh root; say so in a
   comment).
4. `server.go`, command `controller run`:
   - no `--root`: `usage_invalid`, exit 2, `next_step`
     `{"text": "agent-bus <command> --help for a resolved command path; agent-bus --help when the command is unresolved.", "command": "agent-bus controller run --help"}`
     (cl-run step 2);
   - root with no `store.db`/`endpoint.json`: `root_not_found`, exit 2,
     `scope.root_sha256` = lowercase hex SHA-256 of the path string as given (cl-run step 1);
   - open `store.db` with bbolt (`Timeout` about 250 ms). A held lock (`bolt.ErrTimeout`):
     `busy`, exit 2, `retry_after_seconds` 1, `next_step.text`
     `Retry after retry_after_seconds.` (cl-run step 0);
   - otherwise read `endpoint.json`, run every start hook, then serve TLS on `listen` with
     `tls-server.crt`/`tls-server.private`. Logs (if any) go to stderr only.
   - Stop on SIGTERM or SIGINT only: close the DB, write `ok` with `data.root`, exit 0
     (cl-run step 4). **Never stop on stdin EOF**: cl-run step 4 runs with empty stdin and
     would exit before its SIGTERM at 3 s.
5. HTTP handler (`server.go`): a `net/http` `ServeMux` built from registered routes. Every
   request whose `Host` is not `bus.example.test:8443` gets 421 with a JSON envelope. Every
   response carries `Content-Type: application/json`. Unregistered paths: 404 with a JSON
   envelope, immediately. Built-in route `GET /v1/health/ready`: 200, operation
   `health.ready`, `data` `{"store": "ready", "generation": <storage/meta generation>}`,
   `scope` `{"origin": <origin from endpoint.json>}` (`schemas/http/health.ready.response.schema.json`).
6. Package helpers for WP10/WP11: `writeHTTP(w, status, e)` and `type stubServer struct
   { root, origin string; db *bolt.DB }` with `update`/`view` (bbolt transactions).

**Files.** `stubtarget/main.go`, `stubtarget/server.go`, `stubtarget/hooks.go`.

**Validation.** `go build` of the stub on Linux and with `GOOS=windows` (CI builds it on
Windows for R2-15; no Unix-only calls); T049 tests.

### Subtask T045: `install configure`, account-only form

**Purpose.** Make the root fixture's last step and all three steps of `cl-install-tuple`
pass, using the documented provisioning-tuple rule.

**Steps.**

1. `install.go`, command `install configure`. Required: `--origin`, `--hat`, `--machine`,
   `--trust-root-file`; missing -> `usage_invalid` exit 2. Optional: `--operator-bearer-file`,
   `--connect`. `--wake-config` (the per-conversation form) is not built: refuse with
   `usage_invalid` exit 2 and a comment that WP10's `attach.go` or a later mission adds it
   if needed (lean rule).
2. Config directory: `filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "agent-bus")`, created 0700
   (helper `configDir() string`, used by WP10/WP11).
3. Order of checks (surfaces.md ~line 1342): usage, then the provisioning tuple, then writes.
   With `--operator-bearer-file`: compute `trust_root_sha256` (hex SHA-256 of the trust-root
   file's bytes). If `bearers.json` exists and holds any operator, base, session or pending
   credential, compare requested `origin`, `hat` and that hash with the stored tuple; any
   difference -> `state_conflict`, `data` null, exit 2, **before any write**
   (`cl-install-tuple` steps 0 and 1).
4. Writes: `client.json` (0600; `schema_version` 1, `origin`, `hat`, `machine`, `connect` or
   null, `trust_root_file`, `provider_program` `claude`) and, with `--operator-bearer-file`,
   `bearers.json` (0600; `schema_version` 1, tuple, `operator` `{"id": null, "bearer": <file
   content without the trailing newline>}`, the empty collections the schema requires). The
   bearer-store write goes through `updateBearerStore` (step 5). Write files atomically
   (temp file in the same directory, then rename).
5. `updateBearerStore(dir string, fn func(*bearerStore) error) error`: takes
   `lockBearerStore(filepath.Join(dir, "bearers.json.lock"))`, reads the current store,
   calls `fn`, publishes the result, then unlocks. `readBearerStore(dir string)
   (bearerStore, bool, error)` reads without the lock (surfaces.md: read-only consumers need no
   lock). The default `lockBearerStore` is portable and test-only: create the lock file with
   `O_CREATE|O_EXCL`, retry every 10 ms for up to 5 s, remove on unlock; a timeout returns an
   error and the command answers `internal_error` exit 1 (never hang). Comment that this
   differs from the product's OS file lock on a stable file and is acceptable because only
   the stub reads the stub's store.
6. Same content already present in `client.json` and the bearer store -> `ok` exit 0 with
   code `unchanged` and message `Already in the requested state; nothing changed.`;
   otherwise code `ok`. `data`: `config_file`, `origin`, `hat`, `machine`.

**Files.** `stubtarget/install.go`.

**Validation.** T049 `TestStubPinnedVectors` (`cl-install-tuple` passed) and the
`ignore-tuple` control.

### Subtask T046: `store.db` and the seeded record

**Purpose.** A real bbolt store under the root that WP06's adapter can read and write, with
one known record the stub itself reads back on every start (R2-2 for WP10).

**Steps.**

1. `store.go`, `createStore(root string, hat, origin string) error` (called by `controller
   configure`): create `<root>/store.db` (mode 0600) with bbolt, top-level bucket `storage`
   nested `meta`, key `meta` (encode with `internal/storage/keylayout` `Encode("storage",
   "meta", []any{"meta"})`; the stub is in the module, so importing `keylayout` is allowed and
   keeps the key encoding identical to the seam's): a record valid against
   `schemas/store/storage-meta.schema.json` (`format_version` 1, `hat`, `bus_origin`,
   `generation` 1, `revision` 1, `created_at`/`updated_at` with millisecond `Z` time,
   `last_change` `{"by": "command", "name": "controller.configure", "actor": null}`).
2. In the same transaction seed the **known record**: bucket `governance`, family
   `projects`, key `[]any{"stub-seed"}`, a record valid against
   `schemas/store/governance-projects.schema.json` with `id` `stub-seed`, `revision` 1,
   `generation` 1, `enabled` `true`. Values are RFC 8785 canonical JSON: marshal a
   `map[string]any` with `encoding/json` using an `Encoder` with `SetEscapeHTML(false)` and
   strip the trailing newline (keys sort, values are only strings, small integers, booleans
   and null, so this is canonical); add a comment saying why.
3. On every `controller run` start, after opening the DB and before listening (a built-in
   start hook): read `governance/projects` key `stub-seed` and expose its current bytes two
   ways (WP10 picks one; both are a few lines):
   - write them, byte for byte, to `<root>/stub-seed-observed.json` (0600, atomic rename);
   - built-in route `GET /v1/stub/seed`: 200, operation `stub.seed`, `data` the decoded record.
   If the record is absent, write `{"absent":true}` to the file and answer `data` null, so a
   WP10 control can tell "read nothing" from "read the old value".
4. The health route reads `generation` from `storage/meta` (step 1), so a store the harness
   rewrote with `store_write` is visible through a normal route too.
5. Constants for WP10 in `store.go`: `seedBucket = "governance"`, `seedFamily = "projects"`,
   `seedKey = "stub-seed"`, `seedObservedFile = "stub-seed-observed.json"`. Document the
   record and the two exposures in a comment block at the top of `store.go`.

**Files.** `stubtarget/store.go`. **Validation.** `TestStubSeedRecord` in `stub_test.go`
(AC-6), the stub-side half of R2-2; WP10 proves the harness side through `store_write`.

### Subtask T047: HTTP client against the README

**Purpose.** FR-007: check `run/http.go` line by line against README "HTTP client"
(~line 78) and "Running a step" `http` (~lines 153-161), close any gap, and add the paired
status self-test.

**Steps.**

1. Write a checklist in the PR description (not a committed file): README sentence -> code
   location -> existing test (`run/http_test.go`: `TestTransportPolicy`,
   `TestStepOmitContentType`, `TestHTTPBodyPadding`, ...) -> "covered" or "gap closed by
   <test>". At minimum: TLS against the trust root with name `bus.example.test`; `Host`;
   POST `Content-Type` unless `omit_content_type`; bearer and literal auth; no redirects;
   query order and repeats; `body` vs `body_text`; `pad_to_bytes`; `Idempotency-Key` only
   when not null; `Content-Type: application/json` required on every response (~line 178).
2. Close each gap in `run/http.go` only. Do not change `DisableKeepAlives` or the dial
   target: WP02's relay tests and the `relay.connect` routing depend on today's behaviour;
   if a gap needs it, raise it to WP02 as a change request.
3. `run/http_selftest_test.go`: build a synthetic package in `t.TempDir()` by copying
   `testdata/pkg` (read-only use of WP01's directory, helper `copySelfTestPackage(t) string`)
   and adding one suite file `vectors/httpself.json` with `setup: "ext"`, plus whatever index
   rows `load.Load` requires (it must return zero findings; follow the existing package's
   `catalogue.json` and `contract-tests.md` shape). Serve it with WP01's `externalServer`
   helper and an in-process handler (the "lease server", T048).
4. Vectors and test `TestHTTPStatusPair`: `http-right-status` (`GET /v1/selftest/lease`,
   expect 200 and the body) must be `passed`; `http-wrong-status` (same request, expect 201)
   must be `failed` with a reason naming the status; `http-no-redirect` (server answers 307
   with a JSON envelope and `Location`; expect 307) must be `passed`, which proves the client
   did not follow it.

**Files.** `run/http.go`, `run/http_selftest_test.go`.

**Validation.** `go test ./internal/contracttest/run -run 'TestHTTPStatusPair' -count=3`.

### Subtask T048: Heartbeats against the README, lease pair

**Purpose.** FR-007 and FR-009 for heartbeats: prove a heartbeat really keeps a lease live
past its expiry, that `heartbeat_stop` really stops it, and that the lease really expires
without it (so the positive cannot pass trivially).

**Steps.**

1. Check `run/heartbeat.go` against README "Heartbeats" (~line 80) and the `heartbeat` /
   `heartbeat_stop` rows (~lines 230-231): refresh with a fresh Idempotency-Key and no
   presence; readiness report without an Idempotency-Key with a fresh observation id,
   `observed_at` from the harness clock and `interval_seconds` 2; read with `wait_seconds` 0
   and no Idempotency-Key; failures ignored; start replaces; `heartbeat_stop` returns only
   after any in-flight call. Record the checklist in the PR as in T047; close gaps in
   `heartbeat.go` only.
2. Lease server in `http_selftest_test.go`: `POST /v1/session/refresh` with
   `Authorization: Bearer <preset hb.session_bearer>` sets the lease deadline to now + 2 s and
   answers an ok envelope; `GET /v1/selftest/lease` answers 200 with
   `{"code": "ok", "data": {"live": <now before deadline>}}` (plus whatever members the
   synthetic suite's expectation needs). Use the server clock, not the harness clock. Preset
   `hb.session_bearer` as a secret (`match.Value{Secret: true}`).
3. Vectors (lease 2 s, `every_seconds` 0.5, every `wait` keeps at least 1 s margin):
   - `hb-held`: `heartbeat` (`actor` `hb`, `refresh` true, `readiness` null), `wait` 3.5,
     lease GET expects `live` true, `heartbeat_stop` `hb`, `wait` 3.5, lease GET expects
     `live` false. Must be `passed`.
   - `hb-stopped-still-live`: same, but the last GET expects `live` true. Must be `failed` at
     that last step.
   - `hb-none`: one refresh by plain HTTP step, no heartbeat, `wait` 3.5, lease GET expects
     `live` true. Must be `failed` (the lease expires on its own).
4. `TestHeartbeatLeasePair` runs the three by id with `Only` and asserts the outcomes with
   `assertResults`; the failure reasons for the two negatives contain the step pointer of the
   final GET (`/steps/` index of that step).

**Files.** `run/heartbeat.go`, `run/http_selftest_test.go`.

**Validation.** `go test ./internal/contracttest/run -run 'TestHeartbeatLeasePair' -count=3`
(timing: run 3 times; all green each time).

### Subtask T049: Stub self-test against the frozen package

**Purpose.** FR-010 and post-plan finding 1: the stub passes the `root` fixture,
`cl-install-tuple` and `cl-run` by id from the JSON report, and a deliberately broken stub
answer fails.

**Steps.**

1. `run/stub_test.go`: `func buildStubTarget(t *testing.T, mode string) string` builds
   `./testdata/stubtarget` into `t.TempDir()` as `agent-bus` (`.exe` on Windows) with
   `-ldflags=-X main.stubMode=<mode>` when `mode` is not empty, and fails the test with a
   value-free message on build failure. WP10 and WP11 reuse this helper (hand-off).
2. `func gradeJSONReport(t *testing.T, report Report, want map[string]string) map[string]VectorResult`:
   marshal `report` with `encoding/json` exactly as `cmd/contract-test/run.go` does, decode the
   JSON back into `[]struct{ID, Outcome, Reason string}`, require that every id in `want`
   appears **exactly once** (missing or duplicate fails, naming the id), and compare outcomes.
   Return the decoded rows by id so callers can check reasons. WP10 reuses it.
3. `TestStubPinnedVectors`: load the frozen package (`load.Load` on
   `filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts")`, zero findings),
   `Run` with `Options{CLI: stub, Only: []string{"cl-install-tuple", "cl-run"}}`. Want:
   `cl-install-tuple` `passed`; `cl-run` `passed` on every host except Windows, where it is
   `pending` with reason exactly `os:windows` (timed SIGTERM, `vectors/cli-local.json`
   ~line 397, R2-15). `report.Total` is 2. The `root` fixture has no row: its success is
   inferred from these passes (a failed fixture fails both vectors with a reason starting
   `fixture root `); add a comment saying so and never look for a `root` row.
4. Broken-answer controls, one per graded thing (stub modes registered in WP09's files):
   - `TestStubBrokenTuple`: mode `ignore-tuple` (install skips the tuple comparison and
     overwrites). `cl-install-tuple` must be `failed` with a reason containing `/steps/0`.
   - `TestStubBrokenStop`: mode `no-stop-envelope` (on SIGTERM exit 0 without writing the
     envelope). Linux and macOS: `cl-run` must be `failed` with a reason containing
     `/steps/4`; Windows: skip with a reason (the vector is pending there).
   - `TestStubBrokenHealth`: mode `bad-health` (health answers `data.store` `starting`, code
     still ok, so `server_start` succeeds and the fixture's HTTP step fails). Both vectors
     must be `failed` (on Windows `cl-run` stays `pending` `os:windows`, since preflight runs
     first) with reasons starting `fixture root /steps/3`. This is the control that proves
     the `root` inference is sound.
5. Mode switches stay tiny: each is one `if modeIs(...)` at the decision point.

**Files.** `run/stub_test.go`.

**Validation.** `go test ./internal/contracttest/run -run 'TestStub' -count=3`; quote the
three broken-mode outputs (outcome and reason) in the review evidence.

## Hand-off to WP10 and WP11

All of this is in `package main` under `run/testdata/stubtarget`; WP10 and WP11 add their
own files there (`attach.go`, `bearers.go`) and register from their own `init`. They never
edit WP09's files; a missing hook is a change request to WP09. `hooks.go` declares exactly:

```go
var stubMode string // set only by: go build -ldflags "-X main.stubMode=<name>"

type invocation struct { // one CLI run; Args follow the program name
	Args   []string
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}
type commandFunc func(inv *invocation) int // returns the exit code

// path: space-joined command words ("attach", "session join"); longest match wins.
func registerCommand(path string, fn commandFunc)

// pattern: net/http ServeMux pattern ("POST /v1/session/join"); fn runs once per start.
type routeFunc func(s *stubServer) http.HandlerFunc
func registerRoute(pattern string, fn routeFunc)

// Runs after store.db is open, before listening; an error refuses the start (exit 1).
func registerStartHook(fn func(s *stubServer) error)

func registerMode(name string) // main rejects an undeclared stubMode (exit 98)
func modeIs(name string) bool

// Called by updateBearerStore for every bearer-store write. WP11's lost-update
// mode may replace it from bearers.go's init with a no-op lock.
var lockBearerStore func(path string) (unlock func(), err error) = lockFileExclusive
```

Rules: registering the same command path, route pattern or mode twice panics at init
naming the key (including a clash with WP09's built-ins: `controller configure`,
`controller run`, `install configure`, `GET /v1/health/ready`, `GET /v1/stub/seed`; modes
`ignore-tuple`, `no-stop-envelope`, `bad-health`). Registries are filled in `init` and read
only from `main`, so file `init` order does not matter.

Shared helpers WP10/WP11 may call (names fixed): `writeEnvelope`, `ok`, `refused`,
`writeHTTP`, `type envelope`, `type stubServer` (`root`, `origin`, `db`, `update`, `view`),
`configDir`, `type bearerStore` (fields mirror `local.bearer-store:1`), `readBearerStore`,
`updateBearerStore`, and the seed constants `seedBucket`, `seedFamily`, `seedKey`,
`seedObservedFile`. Test helpers (`run/stub_test.go`): `buildStubTarget`, `gradeJSONReport`.

## Acceptance criteria

1. **AC-1** `TestStubPinnedVectors`: against `buildStubTarget(t, "")`, the frozen package run
   with `Only` `cl-install-tuple`, `cl-run` gives `report.Total` 2; `cl-install-tuple`
   `passed`; `cl-run` `passed` on non-Windows hosts and `pending` with reason exactly
   `os:windows` on Windows. (FR-010; post-plan round 2, lead ruling 2026-11-29: item R2-15)
2. **AC-2** `gradeJSONReport` grades from the JSON encoding of the report, and fails naming
   the id when a graded id is missing or appears twice; `TestGradeJSONReportCoverage` feeds it
   a hand-built report with one id missing and one duplicated and sees both failures (use a
   fake `testing.TB` or a subtest recorder). (post-plan round 2, lead ruling 2026-11-29: item
   R2-new report coverage)
3. **AC-3** No test looks for a `root` row; `TestStubPinnedVectors` carries a comment that
   `root` success is inferred from the two named passes, and `TestStubBrokenHealth` (mode
   `bad-health`) shows both vectors `failed` with reasons starting `fixture root /steps/3`
   (`cl-run` `pending` `os:windows` on Windows). (post-plan round 2, lead ruling 2026-11-29:
   item R2-new report coverage)
4. **AC-4** `TestStubBrokenTuple` (`ignore-tuple`): `cl-install-tuple` `failed`, reason
   contains `/steps/0`. `TestStubBrokenStop` (`no-stop-envelope`): on Linux `cl-run`
   `failed`, reason contains `/steps/4`. (FR-010 broken answer fails)
5. **AC-5** The stub writes `trust-root.crt`, `tls-server.crt`, `tls-server.private`,
   `operator.bearer`, `endpoint.json` and `store.db` under the root, and no `leaf.pem`;
   `TestStubRootFiles` lists the configured root and asserts exactly these names are present,
   and that the leaf in `tls-server.crt` verifies for `bus.example.test` against
   `trust-root.crt`.
6. **AC-6** `TestStubSeedRecord`: after configure, `stoppedstore` reads exactly one
   `governance/projects` record, key `["stub-seed"]`, `enabled` true; after one start,
   `stub-seed-observed.json` equals the stored bytes byte for byte; after rewriting the record
   (`enabled` false, `revision` 2) and starting again, the observed file shows `enabled`
   false. (feeds WP10 R2-2)
7. **AC-7** `TestHTTPStatusPair`: `http-right-status` `passed`, `http-wrong-status` `failed`
   with a reason naming the status, `http-no-redirect` `passed`. (FR-007, FR-009)
8. **AC-8** `TestHeartbeatLeasePair`: `hb-held` `passed`; `hb-stopped-still-live` `failed`
   and `hb-none` `failed`, each reason containing the pointer of its final GET step; green in
   3 consecutive `-count=3` runs. (FR-007, FR-009; plan "Self-tests in pairs")
9. **AC-9** The PR description contains the two README checklists (T047 HTTP client, T048
    heartbeats), each line marked covered (with test name) or gap closed (with test name).
10. **AC-10** Hook API: `hooks.go` declares the names and signatures in "Hand-off to WP10 and
    WP11"; WP09's own commands, routes, start hook and modes register through them;
    `TestStubUnknownCommand` runs the built stub with `nonexistent-command` and sees exit 2
    and one JSON envelope with code `usage_invalid` within 2 s; an undeclared `stubMode`
    (build with `-X main.stubMode=undeclared`) exits 98.
11. **AC-11** C-004: `go list -deps ./cmd/... ./internal/...` output contains no path under
    `testdata/stubtarget`; `go vet ./...` and `go build ./...` stay green;
    `GOOS=windows go build ./internal/contracttest/run/testdata/stubtarget` succeeds.
    `TestStubUnknownRoute`: an unregistered route on the running stub answers 404 with
    `Content-Type: application/json` within 1 s.

## Notes

- E1 note (orchestrator, 2026-11-29): WP10 measures the whole self-test budget (NFR-001); build each test binary once per package (TestMain or `sync.Once`), never per test.
- R2-15 (post-plan round 2, lead ruling 2026-11-29: item R2-15): slice 1 supports Linux only;
  on Windows the stub test checks "no false pass" (`cl-run` `pending` `os:windows`).
- Report coverage (post-plan round 2, lead ruling 2026-11-29: item R2-new, shared with WP10):
  WP10 extends `gradeJSONReport` use to all 213 frozen ids; WP09 grades only its two ids.
- Plan WP09 row allows "a swap to another `cli-local` vector ... recorded with its reason".
  Do not swap unless one of the two cannot pass for a reason outside the stub; record any
  swap in the PR and tell the lead.
- `testdata/fakecli` stays as it is; copying its certificate code into the stub is fine.
- NFR-004 counts production harness code; the stub (test code under `testdata`) does not
  count, but aim for under 700 lines across its five files and report the count in the PR.
- WP02 coordination: WP02's TLS relay loads the root's `tls-server.*` files and verifies the
  stub against `trust-root.crt`; the pinned vectors send no HTTP through the relay, so WP09
  does not depend on WP02, but AC-5 keeps WP10's relay vectors possible.

## Definition of Done

- `go vet ./...` and `go test ./...` green.
- Offline validation of both packages: `go run ./cmd/contract-test validate docs/design/slice-1-contracts`
  (and the deferred package if present) exits 0.
- `go run ./cmd/hygiene` green.
- Negative self-tests shown failing against a wrong target, output quoted in the review
  evidence: `TestStubBrokenTuple`, `TestStubBrokenStop`, `TestStubBrokenHealth`
  (outcome and reason lines), and the `hb-stopped-still-live` / `hb-none` / `http-wrong-status`
  reasons.
- Timing-dependent self-tests (`TestHeartbeatLeasePair`, `TestStub*`) run 3 times
  (`-count=3`) green.
- All acceptance criteria met.
- Each subtask recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`
  (event-sourced; no checkboxes).

## Risks

- **Stub grows into a second product**: only pinned answers, seed record and hook; unknown
  commands and routes refuse fast; line count reported.
- **EOF-stop regression**: a stub exiting on stdin EOF passes `root` but fails `cl-run`
  step 4; AC-1 catches it on Linux.
- **Busy timing**: bbolt lock timeout about 250 ms; never retry forever.
- **Heartbeat flakiness**: at least 1 s margin over the 2 s lease, server-side clock, 3 runs.
- **Windows build**: no Unix-only calls (hence the portable `O_EXCL` lock).
- **Mode leaks**: each broken mode is one `modeIs` check; AC-1 uses the normal build.

## Reviewer Guidance

Reviewer: Claude Sonnet. Lean rule: findings are blockers only if likely in normal use or a
data, secret or security failure; a false green counts as likely in normal use. Two rounds
per checkpoint.

- Confirm grading is by id from the JSON encoding, each graded id exactly once, and that no
  code looks for a `root` row (false green check).
- Re-run `go test ./internal/contracttest/run -run TestStub -count=3 -v`: each broken mode
  fails at the named step; the normal build passes.
- Root file names are the surface names (AC-5); the operator bearer never appears in logs or
  reports.
- `hooks.go` matches the hand-off API exactly (WP10 and WP11 are written against it).
- `http.go`/`heartbeat.go` changes are test-backed gap closures; `DisableKeepAlives` and the
  dial target unchanged.
- Nothing outside `owned_files` changed; nothing under `docs/design/slice-1-contracts`.
