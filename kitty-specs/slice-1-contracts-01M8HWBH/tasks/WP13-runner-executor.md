---
work_package_id: WP13
title: 'Runner: executor'
dependencies:
- WP11
- WP12
requirement_refs:
- FR-013
- NFR-001
- SC-004
- SC-005
planning_base_branch: feat/slice-1-contracts
merge_target_branch: feat/slice-1-contracts
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-contracts. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-contracts unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-contracts-01M8HWBH
base_commit: 2090b9da4f081f4e589478b6ab5894429a81dd44
created_at: '2026-11-28T21:58:39.227663+00:00'
subtasks:
- T070
- T071
- T072
- T073
- T074
- T075
- T076
history:
- at: '2026-11-28T20:43:01Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/run/
create_intent:
- cmd/contract-test/run.go
- cmd/contract-test/run_test.go
- .github/workflows/contract-test-run.yml
execution_mode: code_change
model: ''
owned_files:
- internal/contracttest/run/**
- cmd/contract-test/run.go
- cmd/contract-test/run_test.go
- .github/workflows/contract-test-run.yml
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP13 - Runner: executor

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build `internal/contracttest/run`, the executor half of the Go contract-test runner, and expose it as
`go run ./cmd/contract-test run [(--cli PATH [--listen-host HOST] | --server URL)] [--only ID[,ID...]] [--json] <pkg>`.
It decides `pending` statically before any side effect, executes HTTP and CLI steps and the simple
harness actions, matches results through WP12's `match` package, and ships a CI workflow proving that
slice 1 with no target is 100% `pending`.

## Context

**Why.** FR-013 (spec, copied): "`contract-test run` [takes] exactly one target: `--cli PATH`
(managed: the runner starts a fresh server per vector from that binary) or `--server URL` (external: an
already-running bus; vectors whose fixtures start a server are `pending: managed-only`). Giving both is
a usage error (exit 2), and giving neither makes every vector `pending: no-target`. The runner executes
the HTTP and CLI steps, plus the simple harness actions (server start and stop, wait, file actions,
set_time, heartbeat, background and schedule). It applies the matching rules `ignore`, `bind`, `vars`,
`templates` and `differs`. For a fake-provider, fake-terminal, relay or fault-injector action, a vector
reports `pending` with a reason (fork F6). The self-tests use an in-process fake server and a vector set
under `testdata/`." Acceptance: "a self-test vector with a wrong expected body must fail".

**Wave.** Wave 2, lane group 1, in parallel with WP03 to WP10. Depends on WP11 (model, load, validate,
`main.go` registry) and WP12 (matcher), both merged before you start. WP14 depends on you; nothing else
does. There is no real `agent-bus` server or CLI in this repository yet (C-002), so in phase 3 the real
package only ever runs with no target. Everything that executes is proven by your self-tests.

**Rulings and amendments that apply (copied from plan.md and research.md).**

- **F6.** "The runner does HTTP and CLI steps plus simple harness actions. Fake provider, terminal, relay
  and fault actions report `pending`."
- **P6 (charter).** "The runner never reports a vector it did not execute as passed. `pending` always
  carries a reason."
- **R5 (research, decision).** "Results are `passed`, `failed` or `pending`, and the exit code is 1 only
  when some vector is `failed`. A vector is `pending` when it hits the first step the runner cannot
  execute, with the reason as the first such step's class: `no-target` (neither `--cli` nor
  `--server`); `managed-only` (external mode, but the fixture chain starts the server);
  `harness:<action>`, for `fake_provider*`, `fake_terminal*`, `relay*`, `proxy_*`, `fault_injector`,
  `reboot_client`, `attempt_files_assert`, `rule_sweep_hold`, `provider_*` and `attach_restart`; `store`
  (for `store` and `store_write` steps); `os:<goos>` (for a signal step on Windows). The `pending`
  decision is made before any step runs, by a static scan of the fixture chain and the vector, so a
  vector never half-runs and then reports `pending`. With no target, every slice-1 vector is
  `pending: no-target`." Rejected alternative: "Run until the first unsupported step ... gives partial
  side effects and a misleading result."
- **N3.** "The pending preflight (research R5) also scans nested `background`, `schedule` and
  `on_launch` steps and Windows-only dependencies (modes, signals) before any side effect. The CLI
  double is built with `go build`, so exit codes are preserved."
- **R7 (research, decision).** "Self-tests run against `httptest.NewTLSServer` and a tiny CLI double.
  The double is built from `internal/contracttest/run/testdata/fakecli` with `go build` into
  `t.TempDir()`, or run with `go run`, so it works on Windows. They use their own minimal vectors with
  their own fixture set, not the real package." (See Risks on the certificate name.)
- **A5 (copied).** "Managed mode (`--cli PATH`). The runner itself runs the `root` fixture's
  `controller configure` and `server_start` with that binary, one fresh bus root per vector. It binds
  `server.listen` to a free loopback port it picks, and stops only processes it started.
  `--listen-host` defaults to `localhost`. External mode (`--server URL`). For vectors that do not need a
  managed server, against an already-running bus. Vectors whose fixture chain starts the server are
  `pending: managed-only` in this mode. With neither flag, every vector is `pending: no-target`. The
  CLI's connection runs through the runner's relay when one is armed. Otherwise `relay.connect` is a
  transparent pass-through that keeps the TLS origin and trust root, so ordinary CLI traffic is verified
  end to end. The relay itself is a harness action, so it is `pending` in phase 3 (F6). The pass-through
  is part of WP13. WP13's self-tests exercise a root-fixture chain against the doubles."
- **R2-2 (copied).** "Covered by A5 plus the mutually exclusive flags."
- **A11 (still binding part).** "WP13's self-test uses a CLI double that leaks the key, and the vector
  must fail."
- **R2-6 (copied).** "A11's `--retry-key` is withdrawn ... WP01 adds a harness action `stderr_assert`
  (`step`: the label of an earlier CLI step, `not_contains_vars`). It checks that step's captured stderr
  after `read_attempt` has bound the retry key ... WP13's self-test uses a leaking CLI double, and the
  vector fails."
- **A15 for WP13 (copied).** "WP13: capture stderr by label and fail on an unresolved reference. Prove
  both pass and fail with a relay-free Go CLI double. Report the step label without printing the key or
  the captured stderr." Note: "R2-2 (WP13): the synopsis shows the target group as optional. User Story
  4's 'a server URL and a CLI binary' reads as 'or', per FR-013."
- **R2-9 as replaced by A14 (copied).** "WP13 adds its all-pending `run` check as its own workflow,
  `.github/workflows/contract-test-run.yml`, which replaces R2-9's edit to `ci.yml`." A13's assertion
  carried with it: exit 0, the `--json` summary has `passed: 0` and `pending` equal to the vector count
  (SC-004: "Running the slice-1 package with no server reports 100% of vectors as `pending`, 0 as passed,
  and exits 0").
- **A14 (runner files).** "`cmd/contract-test/main.go` (WP11) dispatches subcommands through a registry,
  and each subcommand registers itself from its own file ... WP13 owns `run.go` and `run_test.go`."
  Whole-package checks are WP14 gates, not yours.
- **WP01 harness additions you execute (A8, R2-6, A15).** CLI steps have an optional vector-local
  `label` (`^[a-z0-9][a-z0-9_.-]{0,63}$`); `stderr_assert` args `{"step": <label>, "not_contains_vars":
  [<variable>, ...]}` (both required, `minItems: 1`), and `step` names exactly one unique earlier CLI
  step in the same vector (schemacheck enforces it offline; you enforce it at run time too); HTTP steps
  may carry `omit_content_type: true` ("the harness sends the POST with no `Content-Type` header");
  `relay` gains mode `partial_write` with `after_bytes` (still `pending: harness:relay`, so you only
  classify it); `fake_provider` gains `version`, `actor`, `wake_config`, `into` (still pending). WP01
  removes `on_launch` and `fake_terminal*` from slice 1; slice 4 keeps them, so your scan still knows them.
- **NFR-001.** `go vet ./...` and `go test ./...`, including your self-tests, pass on Linux, macOS and
  Windows. Self-test fixtures use no `abs_path`, file modes or signals.

**APIs you consume, as pinned by the WP11 and WP12 prompts.** Read the landed code first; WP11 said its
exact names were its own, so if a landed name differs, use the landed one and say so in your PR text.

- WP11 `internal/contracttest/model`: `Package{Root, Catalogue, Schemas map[$id]*Schema, Fixtures
  map[name]*Fixture, Suites []*Suite, Index, Files}`; `Suite{File, Suite, Setup, Vectors}`;
  `Vector{ID, Setup *string, CI *bool, Steps, Pointer}`; `Fixture{Name, Extends *string, Steps}`;
  `Step{Kind ("http"|"cli"|"harness"|"store"|"store_write"), HTTP *HTTPStep, CLI *CLIStep (with
  Label, Signal, StdinText, StdinHold, StdoutClosed, Env), Harness *HarnessStep{Action, Args
  json.RawMessage}, Subst, Expect, Raw json.RawMessage, Pointer}`. `Step.Raw` keeps members the model
  does not name (`omit_content_type`, `label`), and `Step.UnmarshalJSON` sets `Kind`.
- WP11 `internal/contracttest/load`: `Load(dir) (*model.Package, []model.Finding)`, the fixture chain
  resolved through `extends`, `FindModuleRoot(start)`, and the local-only schema compiler constructor
  (T059 step 9: a `map[string]any` loader keyed by `$id`, no HTTP or file loader).
- WP11 `cmd/contract-test/main.go`: `register(name string, c command)` with
  `command{Usage string; Run func(args []string, stdout, stderr io.Writer) int}`; `main.go` never names
  `run`. `validate` prints a counts line `schemas=<n> files=<n> vectors=<n> steps=<n> instances=<n>
  errors=<n>`.
- WP12 `internal/contracttest/match` (standard library only, does not import `model`):
  `Value{V any; Secret bool}` (prints as `<secret>` when secret); `Env interface{ Lookup(name string)
  (Value, error) }`; `MapEnv`; `IsSecretName(name)`; `Substitute(step any, subst map[string]string, env
  Env) (any, error)` on a decoded step document (forms: `<variable>`, `sha256:`, `template:`,
  `unix_ms:`, `argv:`; `argv:` leaves `agent-bus` in argv[0] for you to replace); `ExpandTemplate`;
  `Expectation` (JSON tags as `vector.schema.json` `expect`); `HTTPResponse{Status, Header, Body,
  Elapsed}` and `MatchHTTP(exp, resp, env, opt) (Result, error)`; `CLIResult{Exit, Stdout, Stderr,
  Killed, StdoutClosed, Elapsed}` and `MatchCLI(exp, res, env, opt) (Result, error)`;
  `MatchBody`; `Options{ValidateSchema func(schemaID string, doc any) error; NotMinted func(variable
  string) bool}`; `Result{Bound map[string]Value}` (returned only on success; you commit `Bound` into the
  variable table only when the whole step matched); `StderrNotContains(stderr []byte, needles
  []string) error` (reports the index, never the needle); `Mismatch{Pointer, Reason}` whose text never
  holds a string value; JSON pointer `Get`/`Set`/`Parse`; the strict `UseNumber` decoder (T065).
  The schema hook is yours to supply: if `ValidateSchema` is nil the step is not schema-checked.

## Owned files

- `internal/contracttest/run/**` (Go sources, tests, `testdata/` including `testdata/fakecli/` and the
  self-test package `testdata/pkg/`)
- `cmd/contract-test/run.go`, `cmd/contract-test/run_test.go`
- `.github/workflows/contract-test-run.yml`

Read but never edit: `internal/contracttest/{model,load,validate,match}/**`, `cmd/contract-test/main.go`,
`main_test.go`, `validate.go`, `validate_test.go`, `.github/workflows/ci.yml`, `docs/design/**`,
`internal/schemacheck/**`, `go.mod`, `go.sum`, `kitty-specs/**`. Contract text you implement:
`docs/design/slice-1-contracts/README.md` "What a test runs against", "The harness", "Variables",
"Running a step", "Matching an expectation", "Harness actions", plus WP01's README fragment under
`docs/design/slice-1-contracts/fragments/WP01-*.md` when present on your base (it rewrites
`write_cli_state` and adds `stderr_assert`, `unix_ms:`, `argv:`, `omit_content_type`).

Edit only these files. WP13 owns no fragment (it is a runner WP and owns no package file), so the
fragment protocol does not apply: describe any needed change outside these files in your PR and commit
text, name the owning WP, and tell the reviewer. Never write under `kitty-specs/`.

## Ids closed by this WP

| Id | Status | Disposition | Location to record |
|---|---|---|---|
| (none) | - | WP13 closes no R- or OI- id; it executes R-32's `stderr_assert` (WP05's row) | - |

FRs delivered: **FR-013** (execution, pending, target modes), **NFR-001** (runner self-tests on three
OSes). Success criterion: **SC-004** (the all-pending CI workflow).

## Branch Strategy

- Planning base: `feat/slice-1-contracts`. Merge target: `feat/slice-1-contracts`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch by hand.
- Implementation command:
  `spec-kitty agent action implement WP13 --agent <name> --mission slice-1-contracts-01M8HWBH`

Suggested layout (yours to adjust): `run/doc.go`, `run/run.go` (Options, Report, Run), `preflight.go`,
`env.go` (variable table, harness clock), `target.go` (modes, ports, relay pass-through, processes),
`http.go`, `cli.go`, `harness.go`, `schema.go` (the `ValidateSchema` hook), `*_test.go`, `testdata/`.

### Subtask T070: Static pending preflight before any side effect (R5, N3)

**Purpose.** Decide `pending` for a whole vector before it runs anything, so no vector half-runs (P6).

**Steps.**
1. Export `Preflight(chain []*model.Fixture, v *model.Vector, mode Mode, goos string) (reason string,
   pending bool)`, where `Mode` is `NoTarget`, `Managed` or `External`. Taking `goos` as a parameter lets
   the Windows branch be unit-tested on every OS; `Run` passes `runtime.GOOS`.
2. `mode == NoTarget` -> `"no-target"` immediately, for every vector, without reading its steps.
3. Otherwise walk the steps in execution order: the fixture chain base first (the vector's `setup`,
   else the suite's `setup`, resolved through `extends`), then the vector's steps. Descend in place into
   nested step lists in `harness.args.steps` of `background`, `schedule` and `on_launch` (decode them
   with `model.Step`'s decoder). The first step that is not executable decides the reason:
   - `harness:<action>` (the exact action name) for any action matching `fake_provider*`,
     `fake_terminal*`, `relay*` (so `relay`, `relay_reset_count`, `relay_assert`, every mode including
     `partial_write`), `proxy_*`, `fault_injector`, `reboot_client`, `attempt_files_assert`,
     `rule_sweep_hold`, `provider_*`, `attach_restart`; also `on_launch` (it needs the fake provider; the
     slice-4 package still uses it);
   - a CLI step whose `signal` has `on: "relay_reply"` -> `harness:relay` (it needs the relay);
   - `write_cli_state` with a `programs` argument -> `harness:fake_provider` (it names the fake
     provider and terminal programs, which phase 3 does not have);
   - `store` or `store_write` step -> `store`;
   - when `goos == "windows"`: a CLI step with a `signal`, a `write_file` or `make_dir` with a `mode`
     argument, or `loosen_config_dir` -> `os:windows`;
   - when `mode == External`: `server_start`, `server_stop`, `server_restart_after`, `wait_ready` and
     `server_log_assert` -> `managed-only` (in slice 1 every chain reaches the `root` fixture's
     `server_start`, so every slice-1 vector is `managed-only` in external mode).
4. Every other action is executable (T073). An action name the scan does not know (not in the README
   table) is not pending: the vector fails at that step with `unknown harness action` (it is a package
   defect, and `validate` check 3 also reports it).
5. A vector whose fixture chain cannot be resolved is `failed` ("fixture chain unresolved"), not
   `pending`, except under `no-target`, which wins.

**Files.** `preflight.go`, `preflight_test.go`.

**Validation.** Table tests over in-memory steps: no-target wins over everything; a `relay` nested two
levels deep in `background` -> `harness:relay`; `store_write` -> `store`; signal step with `goos`
`windows` -> `os:windows` and with `linux` -> executable; `server_start` in the chain under External ->
`managed-only`; the first unexecutable step wins when there are several (order test); a vector whose
first step is executable and second is pending creates no side effect (proven in T075).

### Subtask T071: Target modes, `--only`, `--json`, exit codes (FR-013, A5, R2-2)

**Purpose.** The command surface and the result report.

**Steps.**
1. In `run`: `Options{CLI, ListenHost, Server string; Only []string; Preset map[string]match.Value}`
   (`Preset` seeds variables for self-tests, see T072) and `Run(ctx, pkg *model.Package, opts Options)
   Report`. `Report{Passed, Failed, Pending, Total int; Results []VectorResult}`;
   `VectorResult{ID, File, Outcome ("passed"|"failed"|"pending"), Reason string}`. The data model lists
   `VectorResult` under results; WP11's `model` does not define it, so it lives in `run`. For `failed`,
   `Reason` is the step pointer plus the message, e.g. `/vectors/3/steps/2: status 404 != 200`.
2. Results cover every vector of every suite, in suite file order then vector order. Fixtures are not
   results (their steps run inside each vector). `Total` must equal the `vectors=` count WP11's
   `validate` prints for the same package; `ci: false` vectors are included like any other.
3. Vectors run one at a time (fresh state each; no shared ports or processes).
4. `cmd/contract-test/run.go`: `func init() { register("run", command{Usage: ..., Run: runCommand}) }`.
   Usage line exactly: `run [(--cli PATH [--listen-host HOST] | --server URL)] [--only ID[,ID...]] [--json] <pkg>`.
   Flags via `flag.NewFlagSet("run", flag.ContinueOnError)` with output discarded; flags precede `<pkg>`.
   - `--cli` and `--server` both given -> usage error, exit 2. `--listen-host` without `--cli` -> exit 2.
   - `--server` must parse as an `https` URL with a host and port; otherwise exit 2.
   - Not exactly one positional `<pkg>`, or a missing package directory -> exit 2.
   - `--only` (comma-separated, trimmed, empty items dropped): restrict results to those ids; an id
     that names no vector -> exit 2 naming the id.
   - Load with `load.Load`. Load findings are printed to stderr as `warning: <file>[<pointer>]: load:
     <message>` and do not change the exit code (the package may be known-red between waves).
   - Exit 1 when `Failed > 0`, else 0.
5. Output. Default: one line per vector to stdout, `passed <id>`, `failed <id> <reason>`,
   `pending <id> <reason>`, then `passed=<n> failed=<n> pending=<n> total=<n>`. With `--json`: exactly one
   JSON document and a newline:
   `{"passed": n, "failed": n, "pending": n, "total": n, "results": [{"id", "file", "outcome", "reason"}]}`.
   Neither form prints a variable value, captured stdout or stderr, or the environment.

**Files.** `run/run.go`, `run/report.go`, `cmd/contract-test/run.go`, `cmd/contract-test/run_test.go`.

**Validation.** `run_test.go` calls `runCommand` with buffers against `internal/contracttest/run/testdata/pkg`:
both flags -> 2; `--listen-host` alone -> 2; two positionals -> 2; unknown `--only` id -> 2; no target ->
0, every result `pending` / `no-target`, counts line correct; `--json` decodes with the five members and
`passed + failed + pending == total`.

### Subtask T072: HTTP steps over TLS, and the relay pass-through (A5)

**Purpose.** README "The harness" HTTP client row and "Running a step" 2 (`http`).

**Steps.**
1. Variables (`env.go`): a goroutine-safe table implementing `match.Env`. Seeded per vector with the
   README's harness-provided names: `root` (`<vector tmp>/root`, not created), `server.listen`
   (`<listen-host>:<free port>`), `other.listen` (another free port), `relay.connect`
   (`<listen-host>:<relay port>`), `missing.root` (a path that does not exist), `loose.root`,
   `closed.addr` (a port nothing listens on), `workspace.dir` (an existing directory), `provider.program`
   (a path under the vector tmp; no fake provider exists in phase 3), `worker.keyfile`,
   `worker.keyfile2`, `worker4.regfile` (paths under the vector tmp), then `Options.Preset`. Free ports:
   `net.Listen("tcp", host+":0")`, read the port, close. On first lookup, a name for which
   `match.IsSecretName` holds is generated (32 random bytes, base64url without padding, `Secret: true`);
   a name starting with `o.` is generated as `o-` plus 26 characters from `0-9a-z`. Any other unknown
   name is an error naming the variable. Bound values are flagged secret by name.
2. Per step: decode `Step.Raw` with WP12's strict decoder, `match.Substitute` with the step's `subst`,
   then decode the substituted document into `model.Step` for typed access. Decode the step's `expect`
   member into `match.Expectation`.
3. HTTP client: one per vector, `http.Transport` dialling the address in `server.listen` whatever the
   URL says, TLS `ServerName` `bus.example.test`, `RootCAs` from the PEM file named by the variable
   `trust_root_file` (bound by the `root` fixture's `controller configure`); if that variable is unbound
   the step fails `no trust root`. URL `https://bus.example.test:8443<path>`, so `Host` is
   `bus.example.test:8443` (README "What a test runs against": the origin is fixed). Never follow
   redirects (`CheckRedirect` returns `http.ErrUseLastResponse`). In external mode `server.listen` is the
   `--server` URL's host:port.
4. Request: `method`, `path`; `query` in the order given (an array value repeats the parameter; a
   number renders as its decimal text); `body` serialised with `encoding/json` (numbers kept exact) or
   `body_text` byte for byte; `headers`; `Idempotency-Key` when `idempotency_key` is not null; `auth`
   `{"bearer": <variable>}` -> `Authorization: Bearer <value>`, `{"literal": <text>}` ->
   `Authorization: Bearer <text>`, `null` -> none; `Content-Type: application/json` on POST unless the
   step has `omit_content_type: true` (A8); `pad_to_bytes`: add a member `padding` of `x` characters so
   the serialised body is exactly that many bytes (body must be an object; a target too small fails).
5. Response: read the body with a cap (for example 16 MiB), measure `Elapsed`, then
   `match.MatchHTTP(exp, resp, env, opts)` with `ValidateSchema` from T075's hook and `NotMinted` from a
   package-level exemption set that starts empty (document it in `doc.go`; add a name only when a vector
   needs it).
6. Relay pass-through (A5): in both modes, before the first step, listen on `relay.connect` and copy
   bytes both ways between each accepted connection and `server.listen` (a TCP pipe: TLS stays end to
   end, so origin and trust root are verified by the CLI against the real server). No TLS termination,
   no decoding, no counting (those belong to the relay action, which is pending). Close it at vector end.

**Files.** `env.go`, `http.go`, `target.go`, `http_test.go`, `env_test.go`.

**Validation.** In T075: a GET and a POST pass against the fake TLS server; `omit_content_type` reaches
the server without `Content-Type`; `bind` in one step feeds `vars` in a later step; a secret bearer
reaches the server and never appears in any result text.

### Subtask T073: CLI steps, stderr by label, simple harness actions (R2-6, A15)

**Purpose.** README "Running a step" 2 (`cli`, `harness`) and the executable rows of "Harness actions".

**Steps.**
1. CLI steps. `argv[0]` must be `agent-bus` (else the step fails `argv[0] is not agent-bus`); run
   `exec.CommandContext(ctx, opts.CLI, argv[1:]...)` directly, never a shell (this also covers
   `argv:` expansion, R2-4). Environment, built fresh: `PATH` from the runner's own process plus the
   actor's `HOME`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME` (directories under `<vector tmp>/actors/<actor>/`,
   created on first use), plus the step's `env`; no other variable, every `AGENT_BUS_*` absent. On Windows
   also pass `SystemRoot` (Go binaries need it; see Risks). Never print or log the environment.
   Working directory: the actor's home.
2. stdin: `stdin_text` then end of file; `stdin_hold` keeps stdin open until the process exits or is
   killed; neither -> empty stdin. `stdout_closed`: give the child the write end of a pipe whose read end
   is already closed. `signal` with `after_seconds` (non-Windows): send `SIGINT`/`SIGTERM`/`SIGKILL`
   that long after start; `Killed` is true when the process ended by that signal. Each CLI step has a
   timeout (for example 60 s) after which it is killed and fails `timeout`.
3. Capture stdout and stderr in memory, then `match.MatchCLI`. When the step has a `label`, store its
   stderr in the vector's label table (memory only, never written to disk or printed). A second step
   with the same label fails the vector `duplicate label <label>`.
4. **`stderr_assert` (R2-6, A15).** Args `step` and `not_contains_vars`. Look up the label among CLI
   steps that already ran in this vector (nested background steps included, guarded by a mutex). No such
   label -> fail `stderr_assert: unresolved step label "<label>"` (the label is not secret). Resolve each
   variable through the env (unknown -> fail naming the variable); a non-string value uses its JSON
   text. Call `match.StderrNotContains(stderr, values)`; on failure report
   `stderr_assert: step "<label>" stderr contains not_contains_vars[<i>]`, never the value or stderr.
5. Simple harness actions (executable in the modes T070 allows):
   - `server_start`: `<cli> controller run --root <root> --json` as the operator (CLI environment
     above), in the background, stdout and stderr captured in memory; poll `GET /v1/health/ready` until
     the body's `code` is `ok`, at most 10 s, else fail. `server_stop`: SIGTERM and wait (on Windows
     `Process.Kill`, as Go cannot send SIGTERM there; document it). `server_restart_after`: in the
     background, after `seconds`, stop then start. `wait_ready`: the same poll. `server_log_assert`:
     the server's captured stderr since it started contains none of `not_contains` and none of the
     `not_contains_vars` values (`match.StderrNotContains`).
   - `wait`: sleep `seconds` (a number). `set_time`: bind `into` to the harness clock plus
     `offset_seconds`, formatted `2006-01-02T15:04:05.000Z`; the clock base is UTC, millisecond
     precision, strictly later than every earlier base in the vector.
   - File actions: `read_file` binds `into` to the content without one trailing newline; `write_file`
     (`path`, `content`, optional `mode` as an octal string such as `"0600"`); `make_dir`;
     `loosen_config_dir` (chmod `$XDG_CONFIG_HOME/agent-bus` of `actor`); `set_cli_connect` (rewrite
     `connect` in the actor's `client.json`); `replace_trust_root` (write an unrelated freshly generated
     CA certificate into the actor's config directory and point the actor's `client.json`
     `trust_root_file` at it, so the shared bus-root file is untouched; document this reading in
     `doc.go`); `write_cli_state` without `programs` (write `client.json` and `bearers.json` per the
     README row as WP01 rewrote it, owner-only, then validate them with the schema hook against
     `urn:agent-bus:contract:local.client-config:1` and `urn:agent-bus:contract:local.bearer-store:1`;
     a failure fails the step naming the schema id); `read_attempt` (the single file in
     `$XDG_STATE_HOME/agent-bus/attempts/`, validated against `urn:agent-bus:contract:local.attempt:1`,
     optional `expect_state`; binds `<into>` to its `attempt` and `<into>.retry_key` as a secret; both
     values get the OI-44 `example` check, since the CLI mints them).
   - `heartbeat` (`actor`, `refresh`, `readiness`, `every_seconds`, optional `read`): a goroutine per
     actor, replacing any earlier one; each round, with `<actor>.session_bearer`: `POST
     /v1/session/refresh` body `{"schema_version": 1}` with a fresh Idempotency-Key (when `refresh`);
     `POST /v1/observation/report` with a fresh `o-` id, `subject` `wake_readiness`, `value` =
     `readiness`, `observed_at` from the harness clock, `interval_seconds` 2, no Idempotency-Key (when
     `readiness` is not null); `GET /v1/message/read?wait_seconds=0` (when `read`). Failures ignored.
     `heartbeat_stop` returns after any in-flight call.
   - `background` (`name`, `steps`), `schedule` (`after_seconds`, `steps`), `join_background` (`name`):
     goroutines that run the nested steps with the same executor; a failure there fails the vector when
     it finishes or at `join_background`, whichever comes first.
6. At vector end, in this order: stop heartbeats, wait for or cancel background groups, stop the server
   and any CLI process still running (only processes this runner started), close the relay, remove the
   vector tmp. A step failure stops later steps (README "Running a step" 3) but still runs this cleanup.

**Files.** `cli.go`, `harness.go`, `clock.go`, `labels.go`, matching `_test.go` files.

**Validation.** Unit tests for the clock (strictly increasing, format), `read_file` newline trimming,
label table duplicates; process-level behaviour is proven in T075.

### Subtask T074: Managed fixture chain (A5)

**Purpose.** In managed mode the runner itself executes the `root` fixture chain against the binary.

**Steps.**
1. Per vector: a fresh `t`-independent temp directory (`os.MkdirTemp`), the env seeded as in T072, the
   relay pass-through started, then the fixture chain base first, then the vector's steps.
2. There is no special-casing of fixture contents: the chain's `controller configure` CLI step (with
   `/cli/argv/4` -> `root` and `/cli/argv/10` -> `server.listen` substituted, as in
   `vectors/fixtures/root.json`), its `server_start`, `read_file` of `operator_bearer_file`, the
   `GET /v1/health/ready` check and `install configure` (with `--connect` substituted from
   `relay.connect`) all run through the ordinary step executor. Fixture steps carry expectations, so a
   fixture step failure fails the vector with the fixture step's pointer (prefix it with the fixture
   name, e.g. `fixture root /steps/3: ...`).
3. `--listen-host` (default `localhost`) is the host of `server.listen`, `other.listen`,
   `relay.connect` and `closed.addr`.
4. Process tracking: every process started is recorded with its `*exec.Cmd`; cleanup stops only those
   (no process-group kill, no killing by name or port).

**Files.** `target.go`, `run.go`.

**Validation.** T075's managed self-test runs a root-style chain against the CLI double and leaves no
process running (the double's server exits; `cmd.Wait` returns before the test ends).

### Subtask T075: Self-tests (R7, A5, R2-6, NFR-001)

**Purpose.** Prove execution, matching, pending and the leak check without any real product.

**Steps.**
1. `testdata/fakecli/main.go`: a `package main` CLI double built in `TestMain` with
   `go build -o <t.TempDir()>/agent-bus(.exe)` (exit codes preserved; Windows-safe). Its own grammar,
   for example:
   - `controller configure --root R --listen L ... --json`: create `R`, generate an ECDSA CA and a leaf
     certificate for `bus.example.test` (`crypto/x509`), write the CA PEM, the leaf key pair, an
     operator bearer file and an endpoint file under `R`, print a success envelope whose `data` has
     `trust_root_file`, `operator_bearer_file`, `endpoint_file`, `listen`, `root`, `operator_id`;
   - `controller run --root R --json`: serve HTTPS on the configured listen address with the leaf
     certificate; `GET /v1/health/ready` answers a success envelope; exit on SIGTERM, interrupt or
     stdin close;
   - `install configure ... --connect C --json`: write the actor's `client.json` with `connect`;
   - `probe --json`: GET `/v1/health/ready` through the configured `connect` address verifying the CA
     and `bus.example.test` (proves the pass-through keeps TLS end to end);
   - `send --json [--leak]`: write one attempt file under `$XDG_STATE_HOME/agent-bus/attempts/` with a
     fresh random retry key, print an envelope; with `--leak` also print the retry key to stderr;
   - `exit N`: exit with code N; `touch P`: create P (side-effect probe).
   It reads `XDG_CONFIG_HOME`/`XDG_STATE_HOME` explicitly (not `os.UserHomeDir`, which differs on
   Windows). No signals or file modes are required by any self-test vector.
2. `testdata/pkg/`: a minimal package loadable by `load.Load` (a small `catalogue.json`,
   `contract-tests.md` with a `Vector` table for every id, and only the schemas the vectors name: one
   response schema to exercise the hook, `local.attempt`). Its own fixtures: `root` (the chain in
   T074 step 2 against the double) and `ext` (no server start). Values are placeholders only
   (`bus.example.test`, `example-...`, `s-...`); no host, account or path from a real machine. The
   package need not pass `validate` (it is runner testdata, not a contract package).
3. External-mode test: `httptest.NewUnstartedServer` with a handler that answers fixed envelopes and
   echoes whether `Content-Type` was present, started with `StartTLS` using a test-generated certificate
   for `bus.example.test` (the default `NewTLSServer` certificate does not cover that name). Pass
   `--server`-equivalent `Options.Server` and `Options.Preset{"trust_root_file": <CA PEM path>}`.
   Vectors: a passing GET; **`wrong-expected-body`** (one value changed in `expect.body`) -> `failed`
   with its pointer in the reason (FR-013 negative control); `bind` then `vars` across steps;
   `omit_content_type`; a vector whose chain reaches `server_start` -> `pending` / `managed-only`.
4. Managed-mode test (A5): `Options.CLI` = the built double. The `root` chain passes; a vector runs
   `probe` through `relay.connect` and passes; a CLI step expecting `exit 3` against `exit 3` passes and
   against `exit 2` fails.
5. **Leak test (R2-6, A15), relay-free.** Two managed vectors: `send` labelled `lost-send`, then
   `read_attempt` into `att`, then `stderr_assert {"step": "lost-send", "not_contains_vars":
   ["att.retry_key"]}`. Without `--leak` -> `passed`; with `--leak` -> `failed`, and the reason contains
   `lost-send` and does not contain the retry key (read the attempt file in the test to get it) or any
   byte of the captured stderr. A third vector naming an unknown label -> `failed` with `unresolved`.
6. Pending tests: no target -> all `pending` / `no-target` and the double's `touch` marker never
   appears; a vector `touch P` then a `relay` step -> `pending` / `harness:relay` and `P` does not exist
   (static preflight, no side effect); `store` -> `store`.
7. Skip the managed and leak tests with `t.Skip` only if `go build` of the double fails for a reason
   outside the code (report it); never skip on Windows by design.

**Files.** `testdata/fakecli/main.go`, `testdata/pkg/**`, `selftest_test.go`, `leak_test.go`.

**Validation.** `GOTOOLCHAIN=go1.27.4 go test ./internal/contracttest/run/... ./cmd/contract-test/...`
passes; flipping `wrong-expected-body` to a correct body makes its test fail (try, then revert).

### Subtask T076: Register `run`, schema hook, and the all-pending workflow (SC-004, R2-9 by A14)

**Purpose.** Wire the subcommand, the schema check, and CI.

**Steps.**
1. `cmd/contract-test/run.go` registers `run` through WP11's registry (T071). `main.go` is not edited.
2. `run/schema.go`: build one compiler per run from `pkg.Schemas` with WP11's local-only loader
   constructor (no network, NFR-004 spirit) and expose `func(schemaID string, doc any) error` for
   `match.Options.ValidateSchema` and for the `write_cli_state` / `read_attempt` checks. An unknown
   schema id is an error. Error text names the schema id and the instance pointer, never a value.
3. `.github/workflows/contract-test-run.yml`:
   ```yaml
   name: Contract test run

   on:
     pull_request:
     push:
       branches: [main]

   permissions:
     contents: read

   jobs:
     all-pending:
       runs-on: ubuntu-latest
       steps:
         - uses: actions/checkout@v5
         - uses: actions/setup-go@v6
           with:
             go-version-file: go.mod
         - name: Slice-1 vectors with no target are all pending
           shell: bash
           run: |
             set -euo pipefail
             counts=$(go run ./cmd/contract-test validate docs/design/slice-1-contracts | tail -n 1 || true)
             vectors=$(printf '%s\n' "$counts" | sed -n 's/.* vectors=\([0-9][0-9]*\) .*/\1/p')
             test -n "$vectors"
             go run ./cmd/contract-test run --json docs/design/slice-1-contracts > "$RUNNER_TEMP/run.json"
             jq -e --argjson n "$vectors" \
               '.passed == 0 and .failed == 0 and .pending == $n and .total == $n' "$RUNNER_TEMP/run.json"
   ```
   The `run` command's own exit code (0 required) fails the step through `set -e`. `validate`'s exit code
   is ignored here because `ci.yml` (WP11) gates it. Do not edit `ci.yml`.

**Files.** `cmd/contract-test/run.go`, `run/schema.go`, `.github/workflows/contract-test-run.yml`.

**Validation.** Run the three shell lines locally (with `jq`); `pending` equals the `vectors=` count.

## Acceptance criteria

1. `GOTOOLCHAIN=go1.27.4 go vet ./...` passes.
2. `GOTOOLCHAIN=go1.27.4 go test ./...` passes, including the self-tests in T075.
3. `GOTOOLCHAIN=go1.27.4 go test ./internal/schemacheck/...` passes (untouched).
4. `GOTOOLCHAIN=go1.27.4 go run ./cmd/hygiene` passes (CI-equivalent; the operator may supply a private
   pattern list with `--patterns <file>`; never print or copy that file's contents).
5. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test run --json docs/design/slice-1-contracts` exits 0
   and prints `passed: 0`, `failed: 0`, and `pending` equal to `total` and to the `vectors=` count of
   `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-1-contracts`; every reason
   is `no-target` (SC-004). This holds on the known-red tree too.
6. `GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test run --cli /nonexistent --server https://bus.example.test:1 docs/design/slice-1-contracts`
   exits 2.
7. The `wrong-expected-body` self-test vector is `failed` (FR-013 negative control).
8. **Narrow-check fix (R2-6, 2026-11-28):** "Capture stderr by label and fail on unresolved references.
   Use a relay-free Go CLI double to prove clean stderr passes and a leaked key fails. Report the step
   label without printing the key or captured stderr." Evidence: T075 step 5's three vectors.
9. **Narrow-check note (R2-2, 2026-11-28):** the `run` usage line shows the target group as optional,
   `run [(--cli PATH [--listen-host HOST] | --server URL)] [--only ID[,ID...]] [--json] <pkg>`;
   User Story 4's "and" reads as "or" (one target, or none).
10. No shell: `grep -rnE '"(sh|bash|cmd|cmd\.exe|powershell)"' internal/contracttest/run cmd/contract-test/run.go`
    prints nothing.
11. `.github/workflows/contract-test-run.yml` exists with the T076 assertion; `ci.yml` is unchanged.
12. `git diff --name-only feat/slice-1-contracts...HEAD` lists only owned files; `go.mod` and `go.sum`
    are unchanged (NFR-005).
13. No `validate --files` run applies: WP13 owns no package file (A14).

## Definition of Done

- All acceptance criteria hold on the lane worktree and the work is committed on the lane branch.
- Each subtask is marked complete with `spec-kitty agent tasks mark-status <Txxx> --status done`
  (T070 to T076); that is the completion evidence.
- `run/doc.go` records every reading this prompt chose where the README is silent (pending classes for
  `on_launch`, `relay_reply` signals and `write_cli_state` `programs`; `replace_trust_root`; Windows
  `server_stop` and `SystemRoot`; the empty `NotMinted` set).
- Any outside change you need is in the PR text, naming the owning WP.

## Risks

- **R7 versus the fixed origin.** R7 names `httptest.NewTLSServer`, whose certificate covers
  `example.com` and loopback IPs, not `bus.example.test`. Use `NewUnstartedServer` plus `StartTLS` with a
  test certificate (T075 step 3). Same intent, noted for the lead.
- **External mode has no trust root.** The synopsis (data model, FR-013) has no trust-root flag, and the
  README's HTTP client verifies against the bus root's trust root, which only exists in managed mode.
  This prompt reads it from the variable `trust_root_file` (seeded by `Options.Preset` in tests). From
  the command line, external mode works only for a chain that binds it; every slice-1 vector is
  `managed-only` there anyway. Flag it in the PR; a later slice may add a flag.
- **Actions outside both lists.** FR-013's simple list and R5's pending list together do not name
  `write_cli_state`, `read_attempt`, `replace_trust_root`, `set_cli_connect`, `loosen_config_dir`,
  `server_log_assert`, `wait_ready`, `server_restart_after`, `heartbeat_stop`, `join_background`,
  `stderr_assert` or `on_launch`. This prompt treats the first eleven as executable (file and server
  actions) and `on_launch` as `harness:on_launch`. Do not invent new pending classes beyond those named
  in T070.
- **`write_cli_state` formats move.** WP01 rewrote `client-config` and WP05 owns `bearer-store`; build
  from the README row and let the schema hook catch drift. Its only self-test is a builder unit test
  against a testdata copy of the schemas; it is not exercised against a real CLI in phase 3.
- **Count coupling with WP11.** The workflow compares `pending` with `validate`'s `vectors=`. If WP11
  counts fixtures or nested items in `Vectors`, the assertion breaks; check the landed code and report.
- **Windows.** The README's "empty environment except `PATH`" is Linux-specific; Go binaries on Windows
  need `SystemRoot`, so pass it there only. SIGTERM is unavailable, so `server_stop` kills.
- **Base may lack WP01's schema changes.** WP13 depends only on WP11 and WP12. Tests must use
  `testdata/` only, never the real slice-1 schemas or vectors (except acceptance 5, which needs no
  schema content).
- **Secrets.** Bound secrets, generated bearers, retry keys and captured streams stay in memory; no
  error, log or JSON field formats them. `match.Value` already prints `<secret>`; do not bypass it.

## Reviewer Guidance

Per-WP gate (plan "Per-WP gate", adapted by A14 for a runner WP):

1. `go vet ./...` and `go test ./...` pass (on all three OSes in CI, NFR-001).
2. No `contract-test validate --files` applies (WP13 owns no package file). Instead:
   `run --json docs/design/slice-1-contracts` is all `no-target`, exit 0, `pending == total` equal to
   validate's `vectors=`.
3. The WP touched only its owned files (no fragment exists for WP13); `main.go` and `ci.yml` unchanged.
4. WP13 owns no freeze row; instead check that the FR-013 negative control and the R2-6 leak control
   both fail for the stated reason, and that a pending vector leaves no side effect.
5. Hygiene passes on the changed files.

Also check: the preflight runs before any side effect and covers nested steps; no shell anywhere; only
processes the runner started are stopped; the relay pass-through is a byte pipe (no TLS termination);
`Result.Bound` is committed only after a whole step matched; no secret, stderr or value appears in any
result or error text.

## Standing rules

```
- Lean rule (C-005): a review finding blocks only if it is likely in normal use, or could lose or
  corrupt data, leak a secret or break security. At most 2 review rounds per checkpoint.
- Never print the process environment: no env, printenv, set, export -p, or os.environ dumps. To check
  one variable, test whether that single named variable is set, without printing its value.
- Public-repository hygiene (C-001): no host, machine or account names, IPs, personal paths, emails,
  session ids, secrets or token paths in any file, commit message or PR text, and do not name the
  private sibling repository. Use generic placeholders.
- Stay inside owned_files. Never write under kitty-specs/.
- No new third-party Go modules (NFR-005). No server, store or launch implementation (C-002, NFR-003).
- Commit messages end with the attribution line your harness requires.
```
