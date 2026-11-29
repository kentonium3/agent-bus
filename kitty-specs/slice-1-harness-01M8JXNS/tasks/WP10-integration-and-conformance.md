---
work_package_id: WP10
title: Integration and conformance count
dependencies:
- WP02
- WP03
- WP04
- WP05
- WP06
- WP09
requirement_refs:
- FR-008
- FR-009
- SC-001
- SC-002
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- C-005
- C-006
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 28fe2bbae54562dd8b0ddf22737313b0e2360499
created_at: '2026-11-29T07:27:54.163720+00:00'
subtasks:
- T050
- T051
- T052
- T053
- T054
- T055
- T056
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- internal/contracttest/run/conformance_test.go
- internal/contracttest/run/leak_selftest_test.go
- internal/contracttest/run/redact_selftest_test.go
- internal/contracttest/run/testdata/stubtarget/attach.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/run/conformance_test.go
- internal/contracttest/run/leak_selftest_test.go
- internal/contracttest/run/redact_selftest_test.go
- internal/contracttest/run/testdata/twopartpkg/**
- internal/contracttest/run/testdata/stubtarget/attach.go
- internal/contracttest/run/doc.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP10 - Integration and conformance count

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Prove, from the JSON report of a managed run against the test-only stub, that the
harness built by WP01 to WP09 leaves no CI vector pending for a harness reason (SC-001),
that every one of the 213 frozen ids is graded exactly once, and that the parts work
together: four root-based two-part copies, a managed store round trip the stub itself
reads back, a cross-part leak check (NFR-003) and a cross-part redaction check (NFR-002).
Close with the `run/doc.go` update, the measured line count (NFR-004) and the
cross-mission re-run.

## Context

- **Why.** Each wave-2 WP proves its own part in isolation. The freeze found false greens
  that only show when parts meet: a stub that fails in `team` setup still "satisfies" a
  count (post-plan item 1), a store reader proven only against its own writes (item 2,
  R2-2), a rotation copy that reaches incarnation 2 even when the reply gets through
  (R2-1), and a report that silently omits ids (R2-new report coverage). This WP is the
  only place those are checked end to end. The lean rule (charter) counts a false green
  as likely in normal use, so every check here comes with a control that must fail.
- **What the plan fixes** (plan.md, WP table row WP10 and IC-06): a managed run of the
  whole frozen package against the stub, graded by id and outcome from the JSON report;
  four root-based two-part copies (`attach-wrong-nonce`, `attach-readiness-timing`,
  `attach-last-notified`: provider and store; `rec-attach-rotation-lost`: provider and
  relay), each with a control failing at its second part's step pointer; a managed store
  vector; a leak check; a redaction check; `run/doc.go`; measured line counts.
- **Frozen facts you rely on** (checked at tasks time against the tree):
  - 213 vectors across `docs/design/slice-1-contracts/vectors/*.json`, unique ids;
    exactly 4 have `ci: false`: `rh-power-loss`, `rh-durable-publication`
    (`vectors/rehearsal.json`), `lx-expired-before-sweep` (`vectors/lease-expiry.json`),
    `st-request-expiry` (`vectors/store.json`). 213 - 4 = 209 CI vectors.
  - The four `ci: false` vectors use the out-of-scope rehearsal actions (C-006):
    `rule_sweep_hold` (`lx-expired-before-sweep`, `st-request-expiry`), `fault_injector`
    and `reboot_client` (`rh-power-loss`), `fault_injector` and `attempt_files_assert`
    (`rh-durable-publication`). They stay pending with reason `harness:<action>`.
  - `root` is a fixture (`vectors/fixtures/root.json`) with no report row. Its success is
    inferred from the passes of `cl-install-tuple` and `cl-run` (`vectors/cli-local.json`,
    suite setup `root`), which WP09 pins against the stub.
  - The four two-part originals use suite setup `team_cli`
    (`vectors/cli-attach.json`, `vectors/cli-recovery.json`), which the stub does not
    implement; hence the root-based copies.
  - `run.Report` / `run.VectorResult` (`run/report.go`) carry `id`, `file`, `outcome`,
    `reason`; `cmd/contract-test/run_test.go` `TestFrozenRunMatchesIndex` is the existing
    exact-id pattern (index lookup, delete, report leftovers) to follow.
- **Dependencies (all must be merged on the lane base before you start):**
  - WP01: registry, `x.state(key, init)`, `x.cleanup(fn)`, promised and secret bindings;
    `TestMain` in `run/selftest_test.go` (do not add a second `TestMain`).
  - WP02: relay with a per-vector drop record (method/path, never bytes) readable through
    the relay's per-vector state (WP02 T008 step 6 and its WP10 coordination note).
  - WP03: CONNECT proxy.
  - WP04: fake provider, `fake_provider`, `fake_provider_assert`, `attach_restart`,
    `write_cli_state` `programs`; `providerLauncher` package variable and the
    `buildContractTest(t)` helper; provider events `config_read`, `handshake_done`,
    `notification`, `attach_exited`; the nonce bound secret.
  - WP05: provider double. WP06: `store` / `store_write` over the real bbolt adapter,
    stable reasons (`server is running`, `store lock is held`, `expected N records,
    found M`, `store root is outside the vector workspace`).
  - WP09: the stub target under `run/testdata/stubtarget` (`main.go`, `server.go`,
    `install.go`, `store.go`) with an init-time extension registry in `hooks.go`; the stub
    writes `tls-server.crt` / `tls-server.private` under the root (WP02 fact); the stub
    seeds one fixed known record in `store.db` at root setup and exposes its current value
    on every start (WP09 T046). Use the hook API WP09 shipped; do not edit WP09's files.
- WP09 hand-off (from tasks/WP09-stub-server-and-self-tests.md, "Hand-off to WP10 and WP11"):
  `hooks.go` (package main) declares `registerCommand(path, commandFunc)`,
  `registerRoute(pattern, routeFunc)`, `registerStartHook(fn)`, `registerMode(name)`,
  `modeIs(name)` and link-time `stubMode` (`-ldflags "-X main.stubMode=<name>"`); `attach.go`
  registers through these from its own `init`. The seeded record is family
  `governance/projects`, key `["stub-seed"]`, `enabled: true`; on every start the stub reports
  its current value in `<root>/stub-seed-observed.json` and at `GET /v1/stub/seed`. Test
  helpers `buildStubTarget(t, mode)` and `gradeJSONReport(t, report, want)` live in
  `stub_test.go`. If WP09's merged code differs, follow the code and record the mapping.
- **Depended on by:** nothing inside the mission; WP10 is the mission's integration gate
  and produces the PR evidence (SC-001, NFR-001, NFR-004, cross-mission re-run).

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick
  a base branch.
- Implementation command:
  `spec-kitty agent action implement WP10 --agent codex --mission slice-1-harness-01M8JXNS`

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

WP10-specific additions: WP10 edits no contract file at all (the copies live in
`run/testdata/twopartpkg`, a synthetic package, never under `docs/design`). The stub never
ships (C-004): `stubtarget/attach.go` is under `testdata`, registers only through WP09's
`hooks.go`, and is never imported by product code. If a check here exposes a defect in a
wave-2 part, raise a change request to the owning WP with the failing test attached; do
not patch their file.

### Subtask T050: Conformance test over the whole frozen package

**Purpose**: SC-001 and report coverage, graded by id from the JSON report, so an omitted,
duplicated or harness-pending vector cannot hide behind totals.

**Steps**:
1. Create `internal/contracttest/run/conformance_test.go` with `TestConformanceFrozenPackage`.
   Call `requireLoopback(t)` (existing helper in `run/selftest_test.go`).
2. Build the stub into `t.TempDir()` as `agent-bus` (`.exe` on Windows) with
   `go build -o <dir>/agent-bus ./testdata/stubtarget` (reuse WP09's build helper from
   `run/stub_test.go` if it exported one inside the package; otherwise a small local
   helper). Build the contract-test binary with WP04's `buildContractTest(t)` and set
   `providerLauncher` for the test (restore with `t.Cleanup`).
3. Run the built contract-test binary as
   `contract-test run --cli <stub> --json <repo>/docs/design/slice-1-contracts`, with the
   package path built by `filepath.Join("..", "..", "..", "docs", "design",
   "slice-1-contracts")`. Expect exit code 1 (pending rehearsals make a conforming run exit
   1; quickstart.md). Decode stdout into `run.Report`. Grading reads only the decoded JSON,
   never the text output and never `Run`'s in-memory value, so the JSON path is what is
   proven.
4. Load the package with `load.Load` (as `TestFrozenRunMatchesIndex` does) and build the
   expected id set from `pkg.Index`; assert `len == 213` and that the `ci: false` set is
   exactly `{rh-power-loss, rh-durable-publication, lx-expired-before-sweep,
   st-request-expiry}` (read `ci` from the loaded vectors, do not hard-code only).
5. Coverage: every expected id appears in `report.Results` exactly once (count map; a
   missing id and a duplicate id are each reported by id); no result id outside the
   expected set; `report.Total == 213` and `Passed + Failed + Pending == Total`.
6. Grading, as a pure function `gradeConformance(report, ciFalse, goos) []string`
   returning findings (so it can be unit-tested with doctored reports, AC-3):
   - `goos == "linux"`: each of the 209 CI ids has outcome `passed` or `failed` (none
     `pending`, whatever the reason); each of the 4 rehearsal ids is `pending` with a
     reason `harness:<a>` where `<a>` is one of `rule_sweep_hold`, `fault_injector`,
     `reboot_client`, `attempt_files_assert`; `cl-install-tuple` and `cl-run` are
     `passed` (this is how `root` success is inferred; there is no fixture row).
   - other hosts: no CI id is pending with a harness reason (reason `store` or prefix
     `harness:`); platform (`os:windows`) and mode (`managed-only`) reasons are allowed;
     `cl-install-tuple` is `passed`; `cl-run` is `passed` or, on Windows, `pending` with
     reason `os:windows` (R2-15, WP09).
7. On failure print only `id outcome reason` triples for the offending ids (reasons are
   already redacted by the runner); never print the report wholesale.
8. Record the run's wall time with `t.Logf("conformance run: %s", d)` for the NFR-001
   evidence (T056). If it exceeds 60 s on Linux, report it in the PR as a risk.

**Files**: `internal/contracttest/run/conformance_test.go`.

**Validation**:
- `go test ./internal/contracttest/run/ -run TestConformanceFrozenPackage -count=1 -v`
  passes on Linux.
- `TestGradeConformanceControls` (AC-3) feeds doctored reports and each yields exactly one
  finding naming the id.

### Subtask T051: Two-part root-based copies and the minimal stub attach

**Purpose**: the frozen two-part vectors run in `team_cli` setup, which the stub cannot
reach; root-based copies are the only way to show two parts working together against a
target in CI (post-plan item 1).

**Steps**:
1. Create `internal/contracttest/run/testdata/twopartpkg/` as a synthetic package that
   `load.Load` accepts and `go run ./cmd/contract-test validate` validates offline with 0
   findings (copy the layout of an existing synthetic package such as
   `run/testdata/providerpkg` from WP04; keep its README/surfaces stubs minimal). Its
   fixtures directory carries a copy of `root` only.
2. Write four copies, setup `root`, one per original, with ids `tp-wrong-nonce`,
   `tp-readiness-timing`, `tp-last-notified`, `tp-rotation-lost` (ids may differ; record
   the mapping in a `note` on each copy: `"copy of <original> (vectors/<file>.json),
   root-based"`). Each copy keeps the original's harness-part steps in order -
   `write_cli_state` with `programs: "fake"`, `make_dir`, `install configure
   --wake-config`, `fake_provider`, `fake_provider_assert`, then the second part
   (`server_stop` + `store` for the three attach copies; `relay` `drop_reply` on
   `POST /v1/session/join`, `attach_restart` twice, waits for the rotation copy) - and
   replaces team-dependent HTTP and CLI steps (identity register, `session join` against
   a team project, roster reads) with the minimal stub equivalents. Every dropped step is
   listed in the copy's `note` with the reason "needs team setup". Use the root fixture's
   actor (`operator`) unless WP09's stub gives each named actor an isolated home.
3. Create `internal/contracttest/run/testdata/stubtarget/attach.go`: registers through
   WP09's `hooks.go` extension registry from its own `init` (use the hook API WP09
   shipped). It adds only:
   - `attach --conversation C`: an MCP server on stdio that answers `initialize`, then
     sends the channel notifications the copies assert (join menu, instructions with a
     scripted intent/digest/nonce), and on start POSTs `/v1/session/join` to the stub
     server through the configured origin (so the relay sees it) with an incarnation
     counter;
   - the `install configure --wake-config` form if WP09's `install.go` does not already
     write the wake configuration (if it does, use it);
   - `governance acknowledge` with `--channel-nonce`: the stub server compares the nonce
     with the one it issued and, only on a match, writes a schema-valid
     `status/observations` record (`/subject` `wake_readiness`, and `wake_notification`
     for the last-notified copy) into its `store.db` through WP09's `store.go` helper;
   - server-side test-only routes it needs for T052 (registered via the hooks).
   Keep it small (target under 250 lines); it is test code, outside NFR-004, but IC-06
   caps the stub at the behaviour the synthetic vectors need.
4. Controls, one per copy, each failing at its second part's step pointer:
   - `tp-wrong-nonce-control`: the stub runs in a mode (behaviour file written by a
     `write_file` step into the actor home) that writes the readiness record whatever the
     nonce; the copy's `store` step (`count: 0`) must fail with a reason starting with that
     store step's pointer and containing `expected 0 records, found 1`.
   - `tp-readiness-timing-control` and `tp-last-notified-control`: the stub skips the
     observation write; the `store` step (`count: 1`) fails at its pointer with
     `expected 1 records, found 0`.
   - `tp-rotation-lost-control`: see T052.
5. Add `TestTwoPartCopies` in `conformance_test.go`: build stub and contract-test binary
   (shared helpers from T050), run the package with `--json`, and assert by id: the four
   copies `passed`, the four controls `failed` with the reason prefix equal to the expected
   step pointer (compute the pointer from the loaded vector, e.g.
   `/vectors/<i>/steps/<j>`, do not hard-code the index).

**Files**: `internal/contracttest/run/testdata/twopartpkg/**`,
`internal/contracttest/run/testdata/stubtarget/attach.go`,
`internal/contracttest/run/conformance_test.go`.

**Validation**:
- `go run ./cmd/contract-test validate internal/contracttest/run/testdata/twopartpkg`
  exits 0.
- `TestTwoPartCopies` passes 3 times (`-count=3`).

### Subtask T052: Rotation copy evidence (R2-1)

**Purpose**: reaching incarnation 2 alone does not prove the relay dropped a committed
reply; the copy must require both halves (frozen original: `rec-attach-rotation-lost`,
`vectors/cli-recovery.json` ~line 565).

**Steps**:
1. In `attach.go`, the stub server counts committed `POST /v1/session/join` requests per
   conversation (`joins_committed`), and the stub attach records, per process, whether its
   join POST ended with EOF and no reply bytes (`replies_lost`). The restarted attach
   reports its lost-reply count to the server on its next successful join (a field in the
   join body), so the evidence lives in the server.
2. Expose a test-only route, e.g. `GET /v1/test/rotation?conversation=C`, returning
   `{"joins_committed": N, "replies_lost": M, "incarnation": K}`. Route names are test-only
   and never appear in the contract package.
3. `tp-rotation-lost` ends with an `http` step on that route expecting
   `joins_committed` >= 2 (exact value from the step sequence: the first restart's commit
   whose reply was dropped, plus the second restart's commit), `replies_lost: 1`,
   `incarnation: 2`, and then a `fake_provider_assert` with `mcp_initialized: true`, as the
   original.
4. Relay state is per vector and gone when `Run` returns, so the test cannot read the
   relay's drop record afterwards; the vector-level evidence in step 3 is the criterion.
   If WP02's `relay_assert` (or a drop-count form WP02 shipped) can assert the dropped
   join inside the vector, add it as an extra step before the evidence step and say so in
   the PR.
5. `tp-rotation-lost-control`: identical steps except the `relay` step's `match.path`
   targets a path the attach never calls (so the reply gets through). The evidence step
   must fail at its pointer (expected `replies_lost: 1`, got 0); the control must not fail
   earlier (assert the reason prefix is the evidence step's pointer, not a setup step).

**Files**: `internal/contracttest/run/testdata/stubtarget/attach.go`,
`internal/contracttest/run/testdata/twopartpkg/**`.

**Validation**: `TestTwoPartCopies` grades `tp-rotation-lost` `passed` and
`tp-rotation-lost-control` `failed` at the evidence step's pointer.

### Subtask T053: Managed store vector the stub itself reads back (R2-2)

**Purpose**: prove the real adapter writes what the product would read, not only what the
runner wrote itself (post-plan item 2, round-2 item 2).

**Steps**:
1. In `twopartpkg`, add vector `tp-store-roundtrip` (setup `root`) with exactly this
   sequence: `server_stop`; `store` reading the record WP09's stub seeded at root setup
   (bucket, family, key and value as WP09's `store.go` defines them; expected body is the
   seeded value, `count: 1`); `store_write` of the same key with an updated value
   (`record`, schema-valid); `server_start`; a stub check that the restarted stub reports
   the updated value (use the exposure WP09 shipped: a test-only endpoint read with an
   `http` step, or a file under the root read with `read_file` and compared); `server_stop`;
   `store` (reopen) expecting the updated value, `count: 1`.
2. Add `tp-store-roundtrip-control`: the first `store` step expects a wrong value (one
   member differs); it must fail with a reason starting at that store step's pointer, and
   no later step runs (the store is left unchanged; nothing to assert beyond the pointer).
3. Add `tp-store-stub-blind-control` (optional but recommended): `store_write` writes the
   updated value under an adjacent key; the stub check step must fail at its pointer. This
   shows the stub check reads the stub's view, not the runner's.
4. Grade all three by id in `TestTwoPartCopies` (or a separate `TestStoreRoundTrip` in
   `conformance_test.go`).

**Files**: `internal/contracttest/run/testdata/twopartpkg/**`,
`internal/contracttest/run/conformance_test.go`.

**Validation**: `tp-store-roundtrip` `passed`; `tp-store-roundtrip-control` `failed` at the
first store step's pointer; run 3 times.

### Subtask T054: Leak check across parts (NFR-003)

**Purpose**: provider and attach are real child processes; they must be observed to start
and must be gone within 5 s after a passing and after a failing vector.

**Steps**:
1. In `attach.go`, when `attach` starts it appends one JSON line
   `{"pid": <os.Getpid()>, "ppid": <os.Getppid()>}` to a record file whose path it reads
   from a behaviour file in the actor home (written by a `write_file` step; the path is
   substituted from a preset variable such as `leak.dir`). The parent of attach is the fake
   provider, so `ppid` gives the provider's pid. If no behaviour file exists, attach
   records nothing.
2. Create `internal/contracttest/run/leak_selftest_test.go` with `TestLeakAcrossParts`.
   It runs, through `Run(ctx, pkg, Options{CLI: stub, Only: [...], Preset: {"leak.dir":
   t.TempDir()}})` with `providerLauncher` set, two vectors of `twopartpkg`: a passing one
   (`tp-last-notified` or a leak-specific copy) and a failing one (its control). Use leak
   variants of the copies (ids `tp-leak-pass`, `tp-leak-fail`) if adding the `write_file`
   step to the main copies would change them.
3. For each vector: assert the record file holds at least one line (seen to start; for
   the rotation-style variant, two attach pids after `attach_restart`); after `Run`
   returns, poll every 100 ms for up to 5 s until every recorded `pid` and `ppid` is gone
   (`os.FindProcess` + `Signal(syscall.Signal(0))` returns an error on Linux). Fail naming
   the role (`attach` or `provider`) and the elapsed time, never the environment.
4. Also assert the relay, proxy and heartbeat goroutines of the vector are gone, by
   reusing the existing goroutine check pattern in `run/leak_test.go` if it has one; if it
   does not, skip this point (WP02 checks its own goroutines) and say so in the PR.
5. On non-Linux hosts `t.Skip("process liveness check is Linux-only in slice 1")`.

**Files**: `internal/contracttest/run/leak_selftest_test.go`,
`internal/contracttest/run/testdata/stubtarget/attach.go`,
`internal/contracttest/run/testdata/twopartpkg/**`.

**Validation**: `go test ./internal/contracttest/run/ -run TestLeakAcrossParts -count=3`
passes; with WP04's `x.cleanup` teardown commented out locally (not committed), the test
fails naming the provider or attach role - quote that output in review evidence.

### Subtask T055: Redaction across parts (NFR-002)

**Purpose**: bearers, proofs, retry keys and channel nonces must not appear in text or
JSON reports when several parts are active in one vector, including a failure before the
value is bound.

**Steps**:
1. Create `internal/contracttest/run/redact_selftest_test.go` with
   `TestRedactionAcrossParts`. Choose four sentinel strings, unique and recognisable
   (e.g. `sentinel-bearer-4f1c`, `sentinel-proof-9a2e`, `sentinel-retrykey-7d3b`,
   `sentinel-nonce-2c8e`). Pass them as presets under secret-classified names (the
   runner's existing name rules; check `run/env.go` / `labels.go` for which names are
   secret) and, for the nonce, script the stub attach to send it in the instructions
   notification (WP04 binds it secret at capture).
2. Add failing redaction vectors to `twopartpkg` (ids `tp-redact-*`), each failing at a
   step whose natural failure text would contain a sentinel:
   - a `relay` `respond` reply body carrying the bearer sentinel, consumed by an `http`
     step whose expectation differs;
   - a `store` step whose expected body differs from a stored record holding the proof
     sentinel;
   - an `http` step sending the retry-key sentinel as `idempotency_key` with a wrong
     expected status;
   - a `fake_provider_assert` that fails after the nonce was bound, and one where the
     stub sends malformed instructions so the promised nonce fails before binding (the
     sentinel is in the raw notification).
3. Run the package through the built contract-test binary twice per vector, text and
   `--json`; capture stdout and stderr; assert each vector is `failed` and no sentinel
   occurs in any output (also check the JSON-decoded `reason` strings).
4. Positive control so the test cannot pass by never reaching the step: each vector's
   reason must start with the expected step's pointer (computed from the loaded package).

**Files**: `internal/contracttest/run/redact_selftest_test.go`,
`internal/contracttest/run/testdata/twopartpkg/**`,
`internal/contracttest/run/testdata/stubtarget/attach.go`.

**Validation**: the test passes; with redaction disabled locally (for example the
runner's `x.vars.redact` call bypassed, not committed) it fails naming the sentinel kind
(not the value) - quote that in review evidence.

### Subtask T056: doc.go, line count, cross-mission check and PR evidence

**Purpose**: leave the package documentation true, prove NFR-004 and NFR-001 with numbers,
and record the cross-mission coordination result.

**Steps**:
1. Rewrite `internal/contracttest/run/doc.go`: today it says `on_launch` needs the fake
   provider and a `relay_reply` signal needs the relay. Replace with a short description
   of what is now built (registry; relay; proxy; fake provider and attach lifecycle;
   provider double; stopped-store access through `stoppedstore`; HTTP client and
   heartbeats) and what stays pending (`rule_sweep_hold`, `fault_injector`,
   `reboot_client`, `attempt_files_assert`; platform `os:windows`; external
   `managed-only`). Keep the remaining true sentences (trust root, confinement, Windows
   notes, OI-44 `menu.choice`). Under 40 lines, generic wording.
2. NFR-004: measure new non-test production lines for the whole mission against the
   mission base, counting `.go` files under `internal/contracttest/` and `cmd/contract-test/`
   excluding `_test.go` and anything under `testdata/`, e.g.
   `git diff --numstat <base>...HEAD -- internal/contracttest cmd/contract-test` filtered
   to those files, summing added minus deleted. Record per-part numbers and the total in
   the PR body; total must be under 2,500.
3. NFR-001: record `go test ./...` wall time on Linux and the run-package self-test time
   (`go test ./internal/contracttest/run/ -count=1`), with the conformance run time from
   T050. Budgets: suite under 5 minutes; harness self-tests add at most 90 s.
4. SC-002: list in the PR the 7 parts and, for each, the negative self-test (name and
   owning WP) that reports `failed` against a wrong target.
5. Cross-mission (lead coordination rule): if slice-1-walking-skeleton has merged to
   the shared base first, re-run against both missions' changes together:
   `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (C17's tightened
   envelope against mission A's new step in `vectors/join.json`) and
   `go test ./internal/contracttest/gates -run TestFrozenVectorIDs`. Record both results
   in the PR. If mission A has not merged, record "mission A not merged; re-run owed by
   whichever mission merges second" and the same two commands' results on this base.

**Files**: `internal/contracttest/run/doc.go` (plus PR body text).

**Validation**: `go vet ./...` and `go doc ./internal/contracttest/run` render; PR body
carries the numbers.

## Acceptance criteria

- **AC-1** `TestConformanceFrozenPackage` (Linux): against the stub, the decoded JSON
  report contains each of the 213 frozen ids exactly once and no other id; all 209 CI ids
  are `passed` or `failed` (0 `pending`); exactly the 4 ids `rh-power-loss`,
  `rh-durable-publication`, `lx-expired-before-sweep`, `st-request-expiry` are `pending`,
  each with reason `harness:<a>` for `<a>` in {`rule_sweep_hold`, `fault_injector`,
  `reboot_client`, `attempt_files_assert`}; `cl-install-tuple` and `cl-run` are `passed`.
  (post-plan round 2, lead ruling 2026-11-29: item New - report coverage)
- **AC-2** `TestConformanceFrozenPackage` on a non-Linux host: no CI id is pending with
  reason `store` or prefix `harness:`; `cl-run` may be `pending` `os:windows` on Windows.
  (post-plan round 2, lead ruling 2026-11-29: item New - report coverage)
- **AC-3** `TestGradeConformanceControls`: `gradeConformance` over the real Linux report
  returns 0 findings, and over doctored copies returns exactly one finding naming the id
  for each of: one CI id removed; one CI id duplicated; one CI id changed to `pending`
  `harness:relay`; one CI id changed to `pending` `os:windows` (Linux); one rehearsal id
  changed to `failed`; `cl-run` changed to `failed` (no `root` row exists, so this is the
  `root` inference). (post-plan round 2, lead ruling 2026-11-29: item New - report coverage)
- **AC-4** `TestTwoPartCopies`: `tp-wrong-nonce`, `tp-readiness-timing`,
  `tp-last-notified` and `tp-rotation-lost` are `passed` against the stub; each copy's
  `note` names its original vector and file.
- **AC-5** `TestTwoPartCopies`: `tp-wrong-nonce-control`, `tp-readiness-timing-control`
  and `tp-last-notified-control` are `failed`, each reason starting with the pointer of
  that copy's `store` step and containing `expected 0 records, found 1` or
  `expected 1 records, found 0` respectively.
- **AC-6** `TestTwoPartCopies`: `tp-rotation-lost` passes only with evidence from the
  stub that the restarted attach's join committed upstream (`joins_committed` as
  expected) and that its reply was dropped (`replies_lost: 1`);
  `tp-rotation-lost-control` (relay lets the reply through) is `failed` with a reason
  starting with the evidence step's pointer, not an earlier step. (post-plan round 2, lead
  ruling 2026-11-29: item 1)
- **AC-7** `TestTwoPartCopies` (or `TestStoreRoundTrip`): `tp-store-roundtrip` runs
  `server_stop`, `store` (reads the stub-seeded record), `store_write`, `server_start`,
  stub check (the restarted stub reports the updated value), `server_stop`, `store`
  (reopen, updated value) and is `passed`; `tp-store-roundtrip-control` (wrong expected
  value) is `failed` with a reason starting with the first `store` step's pointer.
  (post-plan round 2, lead ruling 2026-11-29: item 2)
- **AC-8** `TestLeakAcrossParts` (Linux): for a passing and a failing vector, the record
  file holds at least one attach pid and its provider ppid, and all recorded pids are gone
  within 5 s of `Run` returning (elapsed time logged); 3 consecutive runs pass
  (`-count=3`).
- **AC-9** `TestRedactionAcrossParts`: every `tp-redact-*` vector is `failed` with a
  reason starting at its expected step pointer, and none of the four sentinels (bearer,
  proof, retry key, channel nonce) appears in stdout or stderr of the text and `--json`
  runs, including the failure-before-binding vector.
- **AC-10** `go run ./cmd/contract-test validate internal/contracttest/run/testdata/twopartpkg`
  exits 0, and `go run ./cmd/contract-test validate docs/design/slice-1-contracts` exits 0
  on the WP10 branch.
- **AC-11** `run/doc.go` no longer states that the fake provider or relay is missing, and
  names the four out-of-scope rehearsal actions as the only harness-pending reasons.
- **AC-12** PR body records: NFR-004 total new non-test lines (under 2,500) with per-part
  numbers and the command used; NFR-001 timings (suite under 5 minutes, run-package
  self-tests at most 90 s added); the SC-002 table of 7 parts with their negative
  self-tests.
- **AC-13** PR body records the cross-mission re-run: results of
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and
  `go test ./internal/contracttest/gates -run TestFrozenVectorIDs` against both missions'
  changes, or the explicit "mission A not merged" deferral with this base's results.
  (lead coordination rule, 2026-11-29: cross-mission)
- **AC-14** Scope: `git diff --stat` against the lane base touches only `owned_files`
  (plus a commit-rationalised out-of-map edit, if any); nothing under
  `docs/design/slice-1-contracts/`, and no WP09 stub file other than `attach.go`.

## Notes

- U2 ruling (orchestrator, 2026-11-29, agreed between the two missions on the bus): whichever mission merges second adds any new frozen vector id (mission A adds `id-register-other-bearer`, lead-approved CR-5) to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` and updates the freeze.md count. Code in this mission never hard-codes 213 or 209; counts come from the list. Where this file names 213 or 209, read it as "the count in the list at the time".
  This supersedes the stop-and-report on a changed id count elsewhere in this file: if this mission merges second, add the new id(s) and update the count instead. `join-one-live-session` already exists in the frozen package (mission A changes its steps, not its id); the new id expected from mission A is `id-register-other-bearer`.
- **Platform scope** (post-plan round 2, lead ruling 2026-11-29: item 15 - NOTE): on
  Windows the pass set excludes `cl-run` (pending `os:windows`, timed SIGTERM; see
  `vectors/cli-local.json` ~line 397); slice 1 supports Linux only. The exact
  four-pending assertion runs on Linux only (AC-1); AC-2 covers other hosts. The process
  liveness check (AC-8) is Linux-only.
- **`rec-ack-nonce-lost` is not wired** to `read_attempt` `channel_nonce` or
  `channel_candidate_assert` (needs a separate lead approval, raised at tasks,
  2026-11-29). AC-1 does not depend on it: those steps are not in the frozen vector, so it
  is graded like any other CI vector. If the lead approves the wiring before WP10 starts,
  nothing here changes except that vector's steps.
- **Frozen-id drift**: mission A may add `join-one-live-session` to `vectors/join.json`.
  AC-1 builds its id set from `pkg.Index` and asserts 213 for this mission's base; if the
  lane base already holds mission A's vector, the count becomes 214 and that is the
  cross-mission point in T056 step 5 - report it to the lead rather than changing the
  constant silently. WP08's `TestFrozenVectorIDs` is the authority on the list.
- **Stub growth** (IC-06 risk): the stub is capped at the `root` fixture, two `cli-local`
  vectors, and the attach and bearer-store behaviour the synthetic vectors need. WP11 adds
  `stubtarget/bearers.go` in parallel through the same hooks; do not share state with it
  beyond what `hooks.go` provides.
- **WP09 API names**: this prompt was written while WP09's file was in progress; use the
  hook API, seeded-record definition and value exposure WP09 actually shipped, and name
  them in the PR if they differ from the shapes assumed here.
- **External mode** is not exercised here; relay modes report `managed-only` there (WP02).

## Definition of Done

- `go vet ./...` passes.
- `go test ./...` passes (Linux), within the NFR-001 budget.
- Offline validation passes for both packages:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and
  `go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts` (if
  present), plus `twopartpkg` (AC-10).
- `go run ./cmd/hygiene` passes.
- The negative self-tests are shown failing against a wrong target, output quoted in review
  evidence: the four two-part controls (AC-5, AC-6), the store-roundtrip control (AC-7),
  AC-3's doctored reports, and the local-only broken-teardown and broken-redaction runs
  (T054, T055).
- Timing-involved self-tests run 3 times for flakiness:
  `go test ./internal/contracttest/run/ -run 'TwoPart|StoreRoundTrip|LeakAcrossParts|RedactionAcrossParts' -count=3`.
- All acceptance criteria above are met.
- Subtask completion recorded with
  `spec-kitty agent tasks mark-status <Txxx> --status done` for T050-T056
  (event-sourced, no checkboxes).

## Risks

- **False green by totals**: grading by counts lets an omitted id pass; AC-1 and AC-3 grade
  by id from decoded JSON with doctored-report controls.
- **Control fails for the wrong reason**: a control that fails in setup proves nothing;
  every control asserts the exact step pointer (AC-5, AC-6, AC-7, AC-9).
- **Copies drift from the originals**: dropped team steps weaken a copy; each dropped step
  is listed in the copy's note so the reviewer can judge it.
- **Timing flakes** (restart, waits, provider events): use the copies' event-driven steps
  and the original waits; run 3 times. The rotation copy inherits 18 s of waits; keep the
  total self-test addition within 90 s (NFR-001) - if it does not fit, shorten waits in
  the copy only (it is synthetic) and say so in the note.
- **Leaks across `go test` runs**: a leaked provider survives the test binary; AC-8 catches
  it within one run.
- **Sentinel in pre-binding errors**: the malformed-instructions vector is the one most
  likely to leak (raw notification); AC-9 covers it in both output formats.
- **Line budget**: NFR-004 is mission-wide; if the measured total approaches 2,500,
  report it before merging rather than trimming another WP's code here.

## Reviewer Guidance

- Reviewer: Claude Sonnet. Lean rule: a finding is a blocker only if it is likely in normal
  use, or is a data, secret or security failure; a false green counts as likely in normal
  use. Two review rounds per checkpoint.
- Check first for false greens: does the conformance test read the JSON report (not the
  in-memory `Report`, not the text output)? Does it fail on a missing id, a duplicate id
  and a single harness-pending CI id (AC-3 doctored reports)? Is `root` inferred only from
  the `cl-install-tuple` and `cl-run` passes?
- For every control, confirm the reason's pointer is the intended second-part step and not
  a setup or first-part step. For the rotation copy, confirm the control differs only in
  the relay match and that the evidence includes `replies_lost`, not only incarnation.
- For the store round trip, confirm the first `store` step reads a record the stub seeded
  (not one the runner wrote) and that the stub check reads the stub's own view after
  restart.
- For the leak check, confirm pids come from the started processes (attach `getpid`,
  provider via `getppid`) and the 5 s bound is measured after `Run` returns.
- For redaction, confirm sentinels are fed through real part paths (relay reply, store
  record, HTTP retry key, provider notification) and checked in both output formats.
- Check scope: only `owned_files`; no contract-package edit; `attach.go` registers through
  WP09's hooks and no WP09 file is edited.
