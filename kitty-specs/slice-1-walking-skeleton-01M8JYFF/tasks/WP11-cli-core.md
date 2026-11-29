---
work_package_id: WP11
title: 'CLI core: grammar, config, bearer store and lock, raw TLS transport, rendering'
dependencies:
- WP02
requirement_refs:
- FR-013
- FR-018
- C-007
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: 75ce4ca56916fbf3c467fb19a19f598c1e248cae
created_at: '2026-11-29T09:13:43.201221+00:00'
subtasks:
- T064
- T065
- T066
- T067
- T068
- T069
- T070
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/grammar.go
- internal/cli/grammar_test.go
- internal/cli/help.go
- internal/cli/help_test.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/config.go
- internal/cli/config_test.go
- internal/cli/bearers.go
- internal/cli/bearers_test.go
- internal/cli/transport.go
- internal/cli/transport_test.go
- internal/cli/connect.go
- internal/cli/connect_test.go
- internal/cli/client.go
- internal/cli/client_test.go
- internal/cli/render.go
- internal/cli/render_test.go
- cmd/agent-bus/dispatch.go
- cmd/agent-bus/dispatch_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/grammar.go
- internal/cli/grammar_test.go
- internal/cli/help.go
- internal/cli/help_test.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/config.go
- internal/cli/config_test.go
- internal/cli/bearers.go
- internal/cli/bearers_test.go
- internal/cli/transport.go
- internal/cli/transport_test.go
- internal/cli/connect.go
- internal/cli/connect_test.go
- internal/cli/client.go
- internal/cli/client_test.go
- internal/cli/render.go
- internal/cli/render_test.go
- cmd/agent-bus/dispatch.go
- cmd/agent-bus/dispatch_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP11 - CLI core: grammar, config, bearer store and lock, raw TLS transport, rendering

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the core of the `agent-bus` CLI in `internal/cli` and the command routing in
`cmd/agent-bus/dispatch.go`: the grammar, `--help`, the full command table, client configuration
and XDG locations, the bearer store with its owner-only lock (N4), a raw TLS transport with exact
byte-count outcomes, connection and bearer binding (including `--root`), envelope acceptance,
rendering and exit codes, and every non-keyed command end to end. WP12 then adds the keyed-write
machinery (attempts, prospective secrets, join, recovery, remove, policy cache) on top of it in
the same package.

## Context

- **Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to
  I-15); treat its `api.go` files as frozen. WP02 is done: `contract.Decode`, the `Shape` DSL (with
  `Open`), `contract.Canonical`, `contract.IntentSHA256`, `shapetest.AssertMatches` and the
  `internal/platform` helpers exist and are tested.
- **Who depends on this WP.** WP12 (same package) uses your transport outcomes, connection,
  bearer-store update primitive, grammar output and renderer. WP13 (`install`) writes
  `client.json` and copies the operator bearer through `cli.Local`, and uses your location checks.
  WP14 (`wake`) sends every request through `cli.Client` and reads local state through
  `cli.Local`. WP13 and WP15 run the `cli*` vectors against the binary; product failures there
  come back to this WP through the orchestrator.
- **Requirements.** FR-013 (CLI grammar, command table, bearer selection, connection and bearer
  binding, client response deadline, `--root`, exit codes, as surfaces.md "CLI" states); FR-018
  (N4: `bearers.json.lock` created owner-only, 0600 on POSIX, owner-only DACL on Windows, "and the
  rule documented": put the rule in the doc comment of the lock code in `bearers.go`); C-007 (no
  test or script prints the process environment).
- **Imports allowed** (plan "Inter-component interfaces"; `TestImportGraph` enforces it):
  `cli -> core, contract, platform, launcher`; `cmd/agent-bus -> api, cli, install, wake`. `cli`
  must not import `api`, `install`, `wake`, any server component, `shapetest` (outside
  `_test.go`), `schemacheck` or any `jsonschema` module. `install` imports `cli`, so `cli` can
  never import `install`.
- **Stub convention** (plan "Stub convention"). WP01 wrote `internal/cli/api.go` (frozen:
  `Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int`, `type Client` with its
  constructor and the request method wake calls, `type Local` with its constructor and the local
  state methods install and wake call) and two stubs: `stub_wp11.go` (grammar, help, config,
  bearer store, transport, rendering: yours) and `stub_wp12.go` (attempts, secrets, join,
  recovery, remove, policy cache: WP12's). You delete `stub_wp11.go` (a sanctioned out-of-plan
  edit: WP01 owns that file; record the deletion in the hand-off) and add your files, keeping
  every identifier and signature WP01 declared exactly as declared. Never edit `api.go`,
  `stub_wp12.go` or `helpers_test.go`. A needed change to any of them is an interface amendment:
  STOP and report to the orchestrator. Where WP01's stub and this prompt differ in a name, the
  stub wins; report the difference. Until WP12 lands, a keyed command reaches a WP12 stub that
  returns `contract.ErrNotBuilt`; render that like any non-refusal error (`internal_error`).

### Plan decisions you implement (plan "CLI attempt store and bearer store", copied)

- **Locations.** `$XDG_CONFIG_HOME/agent-bus/` (`client.json`, `bearers.json`,
  `bearers.json.lock`) and `$XDG_STATE_HOME/agent-bus/` (`attempts/`, `channel/`, `policy/`).
  When the variable is unset: `$HOME/.config` and `$HOME/.local/state` on every OS (the harness
  always sets them). Directories 0700, files 0600; any other mode is `unsafe_location` with the
  role.
- **Bearer store.** One JSON document (`local.bearer-store` shape). Every read-modify-write takes
  the exclusive lock on `bearers.json.lock` via `platform.Lock` from before the read through the
  durable publication of the replacement; the lock is never held across network I/O. Before
  clearing or replacing an entry the writer compares it, under the lock, with the entry the
  caller used, and keeps a changed entry (round 1 #11). Readers read without the lock. **N4:** the
  lock file is created with `platform.CreateOwnerOnly` (0600 on POSIX; a DACL granting only the
  owner on Windows) and checked like the store; a wrong mode is `unsafe_location`, role
  `bearer_store`.
- **Transport outcomes** (round 1 #12; research D-18). The CLI does not use `http.Transport`: it
  dials TLS itself, serialises the whole request into a buffer, writes it over the connection
  counting bytes, and reads the reply with `http.ReadResponse` under the response deadline and
  the 4194304-byte cap. So there is no implicit retransmission and no proxy, and the write
  outcome is exact: zero bytes written (connect failure -> `bus_unreachable`; interruption ->
  `interrupted`, attempt removed), partial (`outcome_unknown`, attempt kept `unknown`), complete
  (`sent` is republished, then the reply is read). Any byte written makes a failure
  `outcome_unknown`. (The attempt halves of these sentences are WP12's; you report the outcome.)
- **Settlement.** A reply settles only when it is a valid envelope naming the operation sent,
  with the route's HTTP status for `ok`, and the operation's result shape (`Open`, so additive
  fields are kept) validates; a valid server refusal settles as that refusal. An unusable success
  is `outcome_unknown` for a write and `response_invalid` for a read.
- **Connection.** Trust pool from the **same bytes** whose SHA-256 is the provisioning digest (the
  file is read once, round 1 #20); `ServerName` from the origin; dial `connect` or the origin;
  tuple check before dial; response deadline `response_timeout_seconds` (+ wait).
  `root_not_found` carries `scope.root_sha256` and never the path (round 1 #20), through
  `contract.Refusal.Scope` (orchestrator decision D3 item 8).

### Interfaces you implement or consume

- `platform` (WP01 signatures, WP02 bodies): `WriteAtomic(path string, data []byte, perm
  os.FileMode) error`, `CreateOwnerOnly(path string) (*os.File, error)`, `CheckOwnerOnly(path
  string) error`, `Lock(path string) (Unlock func() error, err error)` (exclusive, blocking).
- `contract`: `Decode(data []byte, s *Shape) (any, *Refusal)` and its machine-file report mode;
  `Envelope(operation, Result, attempt...)`, `RefusalEnvelope(operation, *Refusal, attempt...)`,
  `HTTPStatus(code, okStatus)`; the catalogue rows (status, message, next-step text, `exit`);
  `Refuse(c).WithData(...).WithCommand(...)`. Client codes you emit: `usage_invalid`,
  `credential_missing`, `insecure_endpoint`, `unsafe_location`, `root_not_found`,
  `bus_unreachable`, `interrupted`, `response_invalid`, `redirect_refused`,
  `response_too_large`, `internal_error` (and you report `outcome_unknown`-class outcomes for
  WP12).
- `cli.Client` and `cli.Local` (frozen in `api.go`): implement every method whose body is in
  `stub_wp11.go`.

## Open points to confirm with the orchestrator before coding

Check WP01's `api.go` and stub doc comments first; if they settle a point, follow them. If not,
report the point and use the stated default only once the orchestrator agrees.

1. **Routing of the local operations.** The grammar and help for `controller configure`,
   `controller run` and `install configure` are the CLI's (vector `cl-install` step 3: missing
   options give `usage_invalid` with command `agent-bus install configure --help`; `cl-run`
   step 2: `controller run --json` without `--root` is `usage_invalid`), but their bodies live in
   `install` and `api`, which `cli` cannot import. Default: `cmd/agent-bus/dispatch.go` routes
   `attach` to `wake.Main` and passes the other commands to the CLI's grammar; for the three local
   operations it supplies their handlers (install's entry points, `api.Run`) through the hook WP01
   froze in `cli/api.go`. If `api.go` has no such hook, STOP: that is an interface amendment
   (recommended: a handler table passed to, or registered with, `cli` from `cmd/agent-bus`).
2. **`scope` on a refusal: resolved (D3 item 8).** WP01 froze `contract.Refusal.Scope
   *contract.Scope`, which `RefusalEnvelope` renders. For `root_not_found` (vector
   `cli-root-not-found`) set `Scope` with `root_sha256` only, never the path. Never hand-build
   that envelope. If the frozen `contract` lacks the field, that is an interface amendment: STOP.
3. **Result shapes for settlement.** Envelope acceptance needs every operation's result shape
   (required members and types, `Open`). Default: WP11 owns the whole table in `client.go`
   (keyed by operation, all 28 server operations), so WP12 only consumes it.
4. **Grammar for the write controls.** Default: WP11's grammar accepts `--retry-key-file F|-`,
   `--attempt A` and `--discard` on every keyed command, skips the command's required and
   one-of checks when `--attempt` is given, and refuses `--attempt` combined with any option other
   than `--json` and `--discard` (which also covers `--attempt` with `--retry-key-file`). WP12
   owns the meaning (unknown reference, discard, replay). Confirm the WP12 prompt agrees.
5. **The hook WP12 needs in the locked write.** The interrupted-preparation rule (a pending entry
   with `intent` null and no attempt record is removed by the next locked write) needs the
   attempts directory, which is WP12's. Default: your locked-update primitives take the mutation
   as a function, and WP12 applies the sweep inside the functions it passes; you do not call WP12
   code from `bearers.go`. Consequence: a locked write made by WP11 code alone (for example a
   `Local` method WP13 calls) does not sweep; report this so the orchestrator can decide whether
   WP12 wraps those paths.
6. **`governance plan`** is an unkeyed POST with no effect. Default: it is a non-keyed command of
   this WP, sent without an attempt, and its transport failures map like a read's.

## Owned files

You own exactly these files (all new; the frontmatter `owned_files` list):

- `internal/cli/grammar.go`, `grammar_test.go`
- `internal/cli/help.go`, `help_test.go`
- `internal/cli/commands.go`, `commands_test.go`
- `internal/cli/config.go`, `config_test.go`
- `internal/cli/bearers.go`, `bearers_test.go`
- `internal/cli/transport.go`, `transport_test.go`
- `internal/cli/connect.go`, `connect_test.go`
- `internal/cli/client.go`, `client_test.go`
- `internal/cli/render.go`, `render_test.go`
- `cmd/agent-bus/dispatch.go`, `cmd/agent-bus/dispatch_test.go` (plan round 2 #15: "`main_test.go`
  to WP01, `dispatch_test.go` to WP11"). WP01 does not create `dispatch.go`; if one exists, report
  it.

**Sanctioned out-of-plan edit:** delete `internal/cli/stub_wp11.go` (WP01's file). spec-kitty may
print an `ACTIVE_WP_SCOPE_VIOLATION` warning for it; record the deletion in the hand-off. No other
WP01 file may be edited. A needed extra file in `internal/cli` is a small out-of-map edit, recorded
with a one-line rationale in the hand-off. `internal/cli/helpers_test.go` (if present) is WP01's
and frozen. Test fixtures are generated in `t.TempDir()`; this WP owns no `testdata/` directory.

**Read but do not edit:** `internal/cli/api.go`, `internal/cli/stub_wp12.go` and every file WP12
adds (`attempts`, `secrets`, `join`, `recovery`, `remove`, `policycache`); `cmd/agent-bus/main.go`
and `main_test.go` (WP01); every other package's `api.go`; `internal/contract/*`,
`internal/core/*`, `internal/platform/*`; `internal/contracttest/**`, `cmd/contract-test/**`
(mission B); `go.mod`, `go.sum`; `docs/design/slice-1-contracts/**` (frozen). Read in
`surfaces.md`: "The envelope in slice 1", "Transport" (route table), "CLI" (all of it),
"Local operations" (option rules of the three local commands); `schemas/local/` (client-config,
bearer-store, endpoint); `schemas/cli/*.response.schema.json`; `catalogue.json`;
`vectors/cli.json`, `vectors/cli-local.json`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP11 additions:

- This WP changes nothing under `docs/design`. No module is added, removed or upgraded.
- Tests reach only loopback (`127.0.0.1`) servers started in the test. Test certificates are
  generated in the test for a reserved name (`bus.example.test`); no real host name appears.
- Tests set proxy variables with `t.Setenv` and read single named variables; nothing logs or
  dumps the environment (C-007).
- stdout and stderr never carry a bearer, a retry key, a path the caller supplied, or any
  caller text (bodies, subjects, unknown tokens). stderr may carry identifiers the bus minted.

## Branch Strategy

- Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
  `kitty/mission-slice-1-walking-skeleton-01M8JYFF`.
- Execution worktrees are allocated per computed lane from `lanes.json`; never pick a base branch
  by hand.
- Implementation command (run by the orchestrator, not by you; you run no spec-kitty commands):
  `spec-kitty agent action implement WP11 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`

### Subtask T064: Grammar, `--help`, command table, dispatch

**Purpose**: parse every command line of surfaces.md "CLI" exactly, refuse bad ones without
echoing them, and route commands (surfaces.md "CLI", Grammar and Commands; vectors
`cli-unknown-command`, `cli-unknown-option`, `cli-option-first`, `cli-send-any-order`,
`cli-two-stdin`).

**Steps**:
1. `commands.go`: one table row per command of the surfaces.md table (29 rows: the 3 local
   operations, `attach`, and 25 client commands). Per row: command path, operation name,
   method and route (`/v1/<noun>/<verb>`, verb hyphenated, from the "Transport" table), keyed or
   not, ok HTTP status, bearer rule (session for C / base / operator / registration file), and
   options in documented order. Per option: name, value kind (flag, string, integer, file,
   file-or-stdin `F|-`), required, repeatable (`--to`, `--capability`, `--delivery` only), the
   one-of groups (`identity revoke`: `--agent` | `--registration-key`; `project configure`:
   `--create` | `--approve-intent`; `session remove`: `--dry-run` | `--confirm`), and the request
   member it fills (hyphens to underscores; `--to` repeated builds `to`, `--body-file` supplies
   `body`, `--delivery` repeated builds `deliveries`, `--wait` is `wait_seconds`,
   `--include-departed` is `include_departed=true`, `--effect-key`, `--reference`, `--note-file`
   fill `evidence`). Options with no request member (`--conversation` on session-bearer reads,
   `--root`, `--json`, `--channel-nonce`, which stays local) are marked local. Keyed rows also
   take `--retry-key-file F|-`, `--attempt A`, `--discard`; every row takes `--json`.
   `health.live`, `health.ready` and `observation.report` have no command. Seat and handover
   commands do not exist: they are unknown commands (`cli.unresolved`, round 1 #17).
2. `grammar.go`: `agent-bus <command> [<subcommand>] [options] [--] [operands]`. Resolve the
   command path first. Options come after it, in any order, as `--name value` or
   `--name=value`. Refuse with `usage_invalid`:
   - an option before the command (`agent-bus --json message read ...`) or an unknown command:
     operation `cli.unresolved`, command `agent-bus --help`. The single exception is
     `agent-bus --help` itself (it is the documented next step);
   - an unknown option, an option the command does not take, a missing value, a non-repeatable
     option given twice, a missing required option, two or zero members of a one-of group, an
     operand (no command takes operands), a flag given a value, an integer option whose value is
     not a decimal integer, two options reading stdin (`-` on two `F|-` options): operation the
     command's, command `agent-bus <command path> --help`.
   - Value checks stop there: enumerations and ranges go to the server unchanged, so its
     `request_invalid` reaches the caller.
   - Write-control rule (open point 4): with `--attempt`, skip required and one-of checks and
     allow only `--json` and `--discard` beside it.
3. The unknown token is never echoed: not in the envelope, not on stderr, not in help. Test with
   `example-secret-marker-7q4z` (vector `cli-unknown-command`), both as a command and as an
   option name and value.
4. `help.go`: `--help` anywhere after a resolved command path (or `agent-bus --help`) writes
   human text to stdout and exits 0; never an envelope or any JSON, with or without `--json`
   (OI-47 retired, F12). Top-level help lists the command paths; command help lists that
   command's options in documented order. Generate both from the table.
5. `cmd/agent-bus/dispatch.go`: per open point 1. `attach` goes to `wake.Main` unchanged (attach's
   own options are wake's). Everything else goes to `cli.Main`, with the three local operations
   reaching install's entry points and `api.Run` only after the CLI grammar accepted the line.
   Keep `main.go` (WP01) as is; if it cannot call your dispatch without an edit, STOP and report.

**Files**: `commands.go`, `grammar.go`, `help.go`, `cmd/agent-bus/dispatch.go` and tests.

**Validation**: table tests per rule above; a test that every surfaces.md command path and
option name appears in the table (a hand-written list in the test is fine); help exits 0 with no
`{` as the first byte; `dispatch_test.go` checks `attach` reaches the wake entry and a local
operation reaches its handler only after grammar success (through injectable function values).

**Edge cases**: `--json` after `--` is an operand (refused); `--name=` (empty value) is a value;
`--help` together with an unknown option still prints help only if the path resolved (default:
help wins); repeated `--json` is a non-repeatable duplicate.

### Subtask T065: Client configuration and locations

**Purpose**: find, check and read `client.json`; give WP12, WP13 and WP14 the location rules
(plan "Locations"; surfaces.md "CLI", Local files; vector `cl-install` step 2).

**Steps**:
1. `config.go`: config directory `$XDG_CONFIG_HOME/agent-bus`, state directory
   `$XDG_STATE_HOME/agent-bus`; when a variable is unset or empty, `$HOME/.config` and
   `$HOME/.local/state` (`os.UserHomeDir()` reads `$HOME` on POSIX). Read one variable at a time.
2. Checks with `platform.CheckOwnerOnly`: the directory must be 0700 and every file 0600, owned by
   the caller (Windows: the platform owner-only rule). A failure is `unsafe_location` with
   `data` `{"role": <role>}`: `config` for the configuration directory and `client.json`,
   `bearer_store` for `bearers.json` and `bearers.json.lock`; `attempts` is WP12's, through the
   same helper. Export (package-internal) one helper `checkLocation(path, role)` so WP12 and
   `Local` reuse it.
3. The `local.client-config` shape as a `contract.Shape` literal (schema order: `schema_version`,
   `origin`, `hat`, `machine`, `connect`, `trust_root_file`, `terminal_program`,
   `provider_program`, `launch_account`, `account_switch_program`, `response_timeout_seconds`;
   required: `schema_version`, `origin`, `hat`, `machine`, `connect`, `trust_root_file`,
   `provider_program`; strict, not `Open`). Decode with the machine-file report mode;
   `response_timeout_seconds` defaults to 30 (1 to 3600).
4. A missing `client.json` for a client command: `credential_missing` (nothing is provisioned).
   An invalid one: `unsafe_location`, role `config` (report this choice in the hand-in).
5. Implement the `Local` methods of `stub_wp11.go` that read or write the client configuration
   (WP13's `install configure` writes through them): create directories with mode 0700, write
   `client.json` with `platform.WriteAtomic(..., 0600)` as RFC 8785 or indented JSON (one form,
   stable, so `unchanged` can compare content).

**Files**: `config.go`, `config_test.go`.

**Validation**: `shapetest.AssertMatches(t, clientConfigShape,
"urn:agent-bus:contract:local.client-config:1")`; a 0775 directory and a 0644 file give
`unsafe_location` with role `config`; unset `XDG_CONFIG_HOME` uses `$HOME/.config` (set both with
`t.Setenv`); a written file is 0600 and re-reads equal.

**Edge cases**: a symlinked `client.json` fails the owner-only check (let platform decide); never
include the path in `data` or stderr.

### Subtask T066: Bearer store and lock (N4)

**Purpose**: the shared `bearers.json` document, its lock, and a compare-before-replace update
primitive (plan "Bearer store"; FR-018; surfaces.md "CLI", Local files, last paragraph).

**Steps**:
1. `bearers.go`: Go types and a strict `contract.Shape` for `local.bearer-store` (required:
   `schema_version`, `origin`, `hat`, `trust_root_sha256`, `operator`, `base`, `sessions`,
   `pending`; `operator` `{id|null, bearer}` or null; `base` `{id, agent, bearer}` or null;
   `sessions[]` `{conversation_ref, session, project, role, bearer}`; `pending[]` `{attempt,
   kind (registration|base|session), intent|null, conversation_ref|null, scope {project, role}
   |null, bearer, replaces_session}`). Hold it to the schema with `shapetest.AssertMatches`.
2. `loadBearers()`: read without the lock (readers never lock); file absent is an empty store
   (no tuple); a failed owner-only check is `unsafe_location`, role `bearer_store`.
3. `updateBearers(mutate func(*bearerStore) error) error`: (a) if `bearers.json.lock` exists,
   `CheckOwnerOnly` it (wrong mode: `unsafe_location`, `bearer_store`); (b) `platform.Lock` on it
   (WP02 creates the file through `CreateOwnerOnly`, so a new lock file is 0600); (c) read the
   current store; (d) call `mutate`; (e) `WriteAtomic(bearers.json, Canonical(store), 0600)`;
   (f) unlock. Never perform network I/O inside `mutate`; document that on the function. Write
   the N4 rule as the function's doc comment (FR-018 "documented").
   Also provide `withBearersLocked(fn func(st *bearerStore) (changed bool, err error)) error`, a
   plain locked read-modify-write primitive: take the lock, read the store, call `fn`, publish
   the store only when `fn` reports a change, release the lock. It never holds the lock across
   any other publication or across network I/O. WP12 uses it for its pre-send re-check of a
   pending entry (orchestrator decision D4: the lock covers only each bearer-store
   read-modify-write). `updateBearers` is a thin wrapper over it.
4. Compare-before-replace helpers used inside `mutate`: `replaceSessionIf(old, new)` and
   `removeSessionIf(old)` compare the whole entry the caller used (conversation, session,
   project, role, bearer) and leave a changed entry untouched, returning whether they acted.
   Lookups: `sessionFor(conversation)`, `baseEntry()`, `operatorEntry()`.
5. `Local` methods of `stub_wp11.go` that touch the store (for example the operator-bearer copy
   WP13 uses, and the state reads WP14 uses) go through `loadBearers`/`updateBearers`.

**Files**: `bearers.go`, `bearers_test.go`.

**Validation**: lock file created 0600 (POSIX) by the first locked update; a pre-existing 0644
lock file is `unsafe_location`/`bearer_store` and the store is unchanged; two goroutines (or two
processes, re-executing the test binary as WP02's lock test does) updating different
conversations both survive; `replaceSessionIf` with a stale `old` keeps the current entry; a
crash-free update leaves no temp file.

**Edge cases**: the lock is the sibling file, never `bearers.json` itself (it is replaced by
rename); on Windows skip mode-bit assertions and rely on `CheckOwnerOnly`.

### Subtask T067: Raw TLS transport

**Purpose**: send one request over a connection the CLI owns and report exactly what happened
(plan "Transport outcomes"; research D-18; surfaces.md "CLI", Attempts outcome table and "Reads
after a transport failure"; vectors `cli-proxy`, `cli-partial-write`, `cli-read-transport`,
`cli-response-deadline`, `cli-long-poll-deadline`, `cli-interrupted`).

**Steps**:
1. `transport.go`: `send(ctx, conn target, req request) (reply, outcome)` where `request` holds
   method, path and query, headers (`Host` from the origin, `Authorization: Bearer <b>`,
   `Content-Type: application/json` on POST, `Content-Length`, `Connection: close`, and an
   optional `Idempotency-Key` that WP12 sets) and the body. Serialise the whole request into a
   buffer first.
2. Dial with `net.Dialer` + `tls.Client` (never `http.Transport`, `http.Client`,
   `http.ProxyFromEnvironment` or any proxy lookup): `HTTPS_PROXY`, `HTTP_PROXY`, `ALL_PROXY` in
   any case and system proxy configuration never route a request. Keep an unexported dial seam
   (a function value) so tests can inject a connection that fails after k bytes.
3. Write the buffer counting bytes. Outcome classes: `notConnected` (dial or handshake failed, 0
   bytes; a TLS verification failure is `insecureEndpoint`), `interruptedBeforeWrite` (context
   cancelled by SIGINT/SIGTERM before byte 1), `partial` (0 < written < len), `writtenNoReply`
   (all written; reply lost, cut short, timed out, or interrupted), `reply` (complete response).
   Any byte written means the request may have been delivered.
4. Read with `http.ReadResponse(bufio.Reader, nil)` under a deadline set on the connection:
   `response_timeout_seconds` from the configuration, plus `wait_seconds` for `message read
   --wait S`. Cap the body at 4194304 bytes: a larger `Content-Length` or more bytes read is
   `tooLarge`. A 3xx status is `redirect` (never followed).
5. Signals: `cli.Main` creates the context with `signal.NotifyContext` (SIGINT and SIGTERM;
   `os.Interrupt` on Windows) and the transport honours it by closing the connection.
6. Mapping for non-keyed commands (yours): `notConnected` and a timed-out or lost reply ->
   `bus_unreachable` (3); `interruptedBeforeWrite` -> `interrupted` (2); `redirect` ->
   `redirect_refused` (2); `tooLarge` -> `response_too_large` (2); a reply that is not a valid
   envelope, including a 4xx/5xx without one -> `response_invalid` (3). Expose the raw outcome
   so WP12 maps keyed writes (`outcome_unknown` for anything after byte 1).

**Files**: `transport.go`, `transport_test.go`.

**Validation**: `TestPartialWriteOutcome` (an injected conn that accepts 1 byte then fails gives
`partial` and the bytes count); `TestProxyIgnored` (`t.Setenv` of all three proxy variables in
upper and lower case to a loopback listener that counts connections; the request reaches the
test server and the proxy listener sees 0 connections); held reply reaches the deadline (use a
1 s timeout in the test config); a 302 is `redirect`; a 4194305-byte body is `tooLarge`; a
cancelled context before dial is `interruptedBeforeWrite`.

**Edge cases**: a server that answers before reading the whole request: treat as `reply` only if
every byte was written, else `partial`; never retry, never reuse a connection.

### Subtask T068: Connection and bearer binding, `--root`

**Purpose**: decide where to connect and refuse before dialing when a stored bearer would leave
the bus it was provisioned for (surfaces.md "CLI", Connection and `--root P`; vectors
`cli-insecure-endpoint`, `cli-bearer-bound`, `cli-root-not-found`, `cli-root-read`,
`cli-root-mismatch`, `cli-credential-missing`).

**Steps**:
1. `connect.go`: read `trust_root_file` **once**; its SHA-256 and the `x509.CertPool` come from
   those same bytes (round 1 #20). `tls.Config{RootCAs: pool, ServerName: <origin host>,
   MinVersion: tls.VersionTLS12, NextProtos: ["http/1.1"]}`. Dial `connect` when set, else the
   origin's host and port (443 when the origin names none). A TLS, trust-root or name failure
   is `insecure_endpoint` (2) and no HTTP byte is written.
2. Bearer selection (surfaces.md "Which bearer"): `--conversation C` uses the session bearer
   stored for C (`governance acknowledge`: the base bearer; `session join`: WP12); no
   `--conversation` uses the operator bearer; `identity register` uses the registration secret
   file (WP12). A needed bearer not stored is `credential_missing` (2), nothing sent.
3. Tuple check before dialing any request that carries a stored bearer: the configuration's
   `origin` and `hat` equal the store's, and the SHA-256 of the configured trust-root bytes equals
   the store's `trust_root_sha256`. Any difference is `insecure_endpoint` (2), no dial.
4. `--root P`: read `P/endpoint.json` (`local.endpoint` shape, strict; never open the store).
   No endpoint file (or an unreadable or invalid one, report the choice) is `root_not_found` (2)
   with `scope.root_sha256` = lowercase hex SHA-256 of the path string as given, set through
   `contract.Refusal.Scope` (open point 2, resolved);
   the path is never printed anywhere. Then: endpoint `origin` equals the store's and the
   configuration's, endpoint `hat` equals the configuration's, and the endpoint's trust-root file
   has the same SHA-256 as the configured `trust_root_file`; else `insecure_endpoint` (2), no
   dial. With all equal, dial the endpoint's `listen`, `ServerName` still the origin host.
5. Order for one command: grammar -> locations -> configuration -> `--root` endpoint -> bearer
   present -> tuple -> dial -> send.

**Files**: `connect.go`, `connect_test.go`.

**Validation**: a replaced trust-root file (new CA, same name) with an unchanged store gives
`insecure_endpoint` and the test server sees 0 connections; a changed origin in `client.json`
gives `insecure_endpoint` before dial; `--root` to a missing path gives `root_not_found`, the
`scope.root_sha256` of the given string, and neither stream contains the path; `--root` with a
matching endpoint reaches a server on the endpoint's `listen` while `connect` points at a closed
port; a mismatched endpoint hat gives `insecure_endpoint`.

**Edge cases**: a trust-root file with no certificate is `insecure_endpoint`; compare origins as
exact strings (both are schema-checked lowercase).

### Subtask T069: Envelope acceptance, rendering, `--json`, exit codes

**Purpose**: accept only usable server replies and write exactly one result (surfaces.md "CLI",
Output; "The envelope in slice 1"; vectors `cli-unusable-reply` (shape), `cli-read-transport`,
`cli-stdout-closed`).

**Steps**:
1. `client.go`: an `Open` envelope shape (members of `envelope.schema.json`: `schema_version`,
   `operation`, `status`, `code`, `message`, `data`, `next_step`, `warnings`, `exclusions`,
   `checks`, `scope`, `replayed`, `attempt`, `retry_after_seconds`; the first nine required).
   A reply is an envelope when it decodes with that shape and `operation` equals the operation
   sent.
2. Usable success: for `ok` and `unchanged`, the HTTP status equals `contract.HTTPStatus(code,
   <route ok status>)` and `data` validates against the operation's result shape (`Open`,
   required members and types only; open point 3). A failed check is "not a valid envelope":
   `response_invalid` for a non-keyed command; WP12 maps it to `outcome_unknown` for writes. A
   valid refused or uncertain envelope is returned as the result.
3. `render.go`: under `--json`, stdout gets exactly one envelope and `\n`. A server envelope is
   written as received (trailing whitespace trimmed), never rewrapped, including 401 and 403
   envelopes. A client-side result is built with `contract.Envelope`/`RefusalEnvelope` for the
   command's operation (or `cli.unresolved`). Without `--json`, stdout gets a short human
   rendering (code and catalogue message, the data as indented JSON when not null, the next-step
   text and command); keep it small and never put a bearer in it.
4. Exit code from the catalogue row's `exit` (0 for `ok`/`unchanged`, 2 refused, 3 uncertain);
   1 only when stdout cannot be written (check the write error, including on `--help`).
5. stderr: optional one-line human notes naming only bus-minted identifiers and codes.

**Files**: `client.go`, `render.go` and tests.

**Validation**: a reply naming another operation, a non-JSON body, a 200 `ok` whose `data` lacks a
required member, and a `201` where the route says `200` are each `response_invalid` (exit 3) for
a read; an unknown extra member in `data` is accepted (additive); a closed stdout gives exit 1;
the `usage_invalid` envelope for `cli-unknown-command` matches the vector body byte for byte
after parsing.

**Edge cases**: `contract.Decode` reports duplicates and trailing data, so a reply with a duplicate
member is invalid; `retry_after_seconds` is passed through untouched.

### Subtask T070: Non-keyed commands end to end

**Purpose**: prove the whole chain on every non-keyed command against an `httptest` TLS server
(plan WP row: "non-keyed commands").

**Steps**:
1. Commands: `session status`, `message read` (with `--wait`), `message plan`, `message delivery`,
   `work read`, `project roster` (GET, query from options; `--conversation` selects the bearer and
   is not sent), and `governance plan` (POST, body `{"schema_version": 1, "export": <parsed
   --export-file>}`; open point 6). `session status` and `message delivery` without
   `--conversation` use the operator bearer.
2. Build queries with `url.Values` in option order; repeated options repeat the parameter.
3. Implement the `Client` request method(s) in `stub_wp11.go` for non-keyed calls: the same code
   path as the CLI command, returning the parsed envelope (wake's poller uses `message read`).
4. Test harness in `client_test.go`: generate an ECDSA CA and a leaf for `bus.example.test` in
   the test, write the CA PEM to a temp trust-root file, run `httptest.NewUnstartedServer` with
   that leaf (`StartTLS`), write `client.json` with origin `https://bus.example.test:<port>` and
   `connect` `127.0.0.1:<port>`, and a bearer store with matching tuple and entries (all modes
   0600/0700, `XDG_*` via `t.Setenv`). The handler asserts method, path, query, `Authorization`
   and no `Idempotency-Key`, then answers a frozen-shape envelope.

**Files**: `client.go`, `client_test.go`.

**Validation**: each command returns `ok` with exit 0 and the server's bytes on stdout; the
server's `forbidden` envelope comes back unchanged with exit 2; `message read --wait 2` waits for
2 s plus the configured timeout before `bus_unreachable` (use a 1 s timeout); no test exceeds a
few seconds.

**Edge cases**: `--wait 0` is a normal read; a body file that is missing is `usage_invalid` with
the command's help command, and the path is never echoed.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate
go test ./internal/cli/... ./cmd/agent-bus/...
# the plan row's named checks, inside the command above:
go test ./internal/cli/ -run 'UnknownToken|LockFile|ProxyIgnored|PartialWrite' -v
```

The plan row's parenthetical checks are: unknown token never echoed; lock 0600; proxy variables
ignored; partial-write outcome. Name the tests so the `-run` pattern above selects them
(`TestUnknownTokenNeverEchoed`, `TestLockFileOwnerOnly`, `TestProxyIgnored`,
`TestPartialWriteOutcome`).

Recommended extra checks (compile other OSes without running; no network):

```sh
export GOTOOLCHAIN=go1.27.4
GOOS=windows GOARCH=amd64 go vet ./internal/cli/... ./cmd/agent-bus/...
GOOS=darwin GOARCH=arm64 go vet ./internal/cli/...
```

## Size budget

- Plan row: WP11 1,250 lines of a 3,200 gate (component `cli` = `internal/cli` plus
  `cmd/agent-bus`); WP12 adds 1,300, for a slice-1 expectation of 2,550. `cli` is the second
  tightest component (80% expected).
- Measure with `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate` and put
  the `cli` line in the hand-in.
- Rule (plan "Size gate"): a WP whose package passes 90% of its gate (cli 2,880 lines) stops and
  reports before adding more. Also report if WP11 alone passes about 1,400 lines: WP12 needs its
  1,300.
- Keep the result-shape table lean: required members and types only, nested objects `Open`.

## Definition of Done

- T064: the table holds every surfaces.md command and option; every grammar rule has a test;
  the unknown token never appears on either stream; `--help` is text, exit 0; dispatch routes
  `attach` and the local operations as settled in open point 1.
- T065: locations, fallbacks and owner-only checks with roles `config`/`bearer_store`; client
  config shape matches its schema; `Local` config methods implemented.
- T066: bearer-store shape matches its schema; locked update with compare-before-replace; lock
  file 0600 and checked (N4, documented in the doc comment); two concurrent writers keep both
  entries.
- T067: raw TLS transport with exact outcome classes; no proxy path; response deadline and
  4194304-byte cap; signal-driven interruption.
- T068: trust pool and digest from one read; tuple check before dial; `--root` with
  `root_not_found` (`scope.root_sha256`, path never printed) and endpoint binding.
- T069: envelope acceptance with HTTP status and result-shape checks; exactly one envelope under
  `--json`; exit codes from the catalogue; exit 1 on an unwritable stdout.
- T070: every non-keyed command works end to end against the test TLS server; `Client` non-keyed
  method implemented for wake.
- `stub_wp11.go` deleted (sanctioned, recorded in the hand-off); no other WP01 file edited;
  `withBearersLocked` is a plain locked read-modify-write; open points settled with the orchestrator and
  recorded in the hand-in; all acceptance commands pass.
- Per-subtask completion is recorded by the orchestrator with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

| Risk | Mitigation |
|---|---|
| The local-operation routing needs a hook `api.go` lacks (open point 1) | STOP and report before T064 step 5; never import `install` or `api` from `cli` |
| `root_not_found` leaks the path or misses `scope` | Use `contract.Refusal.Scope` (D3 item 8) with `root_sha256` only; never hand-assemble envelope JSON |
| WP11 and WP12 split the grammar or the result shapes differently (open points 3, 4) | Settle with the orchestrator first; WP12 consumes, never duplicates |
| A secret or caller path leaks into stdout or stderr | Tests assert the absence of marker strings on both streams for every refusal path |
| Partial-write detection is flaky over real sockets (kernel buffers accept bytes) | Test it through the injected dial seam, not a real socket |
| Lock behaviour differs on Windows | Use only `platform.Lock`/`CheckOwnerOnly`; vet for `windows` |
| Size overrun from the shape table and help text | Generate help from the table; required members only |

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds. Lean rule C-005: a finding blocks only if it
is likely in normal use, or if it could lose or corrupt data, leak a secret or break security.

Check:
- the command table against surfaces.md "CLI" Commands, row by row (paths, options, one-of
  groups, repeatable options, keyed flags) and the route table in "Transport";
- `usage_invalid` operation and command for unresolved versus resolved paths
  (`cli-unknown-command`, `cli-option-first`, `cli-unknown-option`, `cli-two-stdin`);
- no unknown token, bearer, retry key, caller path or body on stdout or stderr;
- no `http.Transport`, `http.Client` or proxy function anywhere in `internal/cli`; the request is
  written once, bytes counted, no retry or connection reuse;
- trust pool and digest come from one read of the trust-root file; the tuple check happens before
  dial; `--root` never prints the path and checks origin, hat and trust-root digest;
- the bearer-store lock is the sibling file, created owner-only, checked, held from read to
  publication and never across network I/O; compare-before-replace keeps a changed entry;
- settlement checks the operation name, the HTTP status via `contract.HTTPStatus`, and the
  result shape with unknown members allowed;
- exit codes come from the catalogue; exit 1 only for an unwritable stdout;
- imports stay within `cli -> core, contract, platform, launcher`; `shapetest` only in tests;
- no test prints or dumps the environment; tests use only loopback and generated certificates;
- `stub_wp11.go` is gone, `api.go`, `stub_wp12.go` and `main.go` are untouched, and the `cli`
  size line is under 2,880.
