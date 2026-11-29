---
work_package_id: WP13
title: Provisioning (install, controller configure, launcher seams) and the first integrated path
dependencies:
- WP04
- WP05
- WP06
- WP07
- WP08
- WP09
- WP10
- WP11
- WP12
requirement_refs:
- FR-014
- FR-016
- NFR-005
planning_base_branch: feat/slice-1-walking-skeleton
merge_target_branch: feat/slice-1-walking-skeleton
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-walking-skeleton. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-walking-skeleton unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-walking-skeleton-01M8JYFF
base_commit: cb010711d4b90408bbb34436508795e9e0829201
created_at: '2026-11-29T10:21:54.101932+00:00'
subtasks:
- T077
- T078
- T079
- T080
- T081
- T082
history:
- at: '2026-11-29T06:55:40Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/
create_intent:
- internal/install/configure.go
- internal/install/configure_test.go
- internal/install/controller.go
- internal/install/controller_test.go
- internal/install/certs.go
- internal/install/certs_test.go
- internal/install/wakeconfig.go
- internal/install/wakeconfig_test.go
- internal/launcher/provider.go
- internal/launcher/provider_test.go
- internal/launcher/claude.go
- internal/launcher/claude_test.go
- internal/launcher/backend.go
- internal/launcher/backend_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/install/configure.go
- internal/install/configure_test.go
- internal/install/controller.go
- internal/install/controller_test.go
- internal/install/certs.go
- internal/install/certs_test.go
- internal/install/wakeconfig.go
- internal/install/wakeconfig_test.go
- internal/launcher/provider.go
- internal/launcher/provider_test.go
- internal/launcher/claude.go
- internal/launcher/claude_test.go
- internal/launcher/backend.go
- internal/launcher/backend_test.go
- internal/e2e/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP13 - Provisioning (install, controller configure, launcher seams) and the first integrated path

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the three local provisioning paths the binary still lacks (`controller configure`,
`install configure` in both forms, and the `launcher` seams), then join every component into the
first real integrated path: a Go end-to-end test that drives the built `agent-bus` binary from an
empty root to a sent, read and acknowledged message, and a `vectorgate --select http-only` run
with zero product failures. Wiring faults are fixed in `internal/api/wire.go`; product faults go
back to their owning WP.

## Context

**Why this WP exists.** Every frozen vector starts from the `root` fixture
(`docs/design/slice-1-contracts/vectors/fixtures/root.json`): `agent-bus controller configure`
(CLI), `server_start` (`controller run`), a `health.ready` read expecting `generation` 1, then
`agent-bus install configure --operator-bearer-file ...` (CLI). Until this WP lands, no vector can
run against the binary at all, because configure and install are stubs. Plan, "Proposed
work-package split", WP13 row: "Provisioning and the first integrated path: `install`
(install.configure both forms, floor, tuple, invalid wake file); controller.configure (root,
`storage.Create` with the operator credential at generation 1, trust root and server cert,
endpoint file); `launcher` seams; `internal/e2e` end-to-end test; wiring fixes in `wire.go`."

**Precondition.** WP01 passed its per-WP review and its Codex interface-gate review (I-1 to I-15,
including I-14 for CR-5); treat every `api.go`, `internal/core`, `internal/api/op` and every `helpers_test.go` as
frozen. WP02 to WP12 are merged into your base (your dependencies are WP04-WP12).

**Who depends on you.** WP14 (wake) uses `launcher.ClaudeCode` and the wake configuration you
write; WP15 runs the full CI vector set on top of your integrated path and also edits `wire.go`
after you (sequential ownership).

**Integration WP rule** (plan, "Proposed work-package split"): "A product failure found by an
integration WP (WP13, WP15) is returned to the owning WP by the orchestrator (a rejection while
it is in review, else a fix WP), never patched in another WP's files." Your own code (install,
launcher, e2e) you fix yourself, and wiring faults in `wire.go` (a sanctioned out-of-plan edit,
see "Owned files"). A failure in identity, governance, membership,
messaging, roster, manager, status, api (except wire.go), cli, contract, platform or storage is
reported, with the vector id, step, expected and actual, and the owning WP; you do not edit it.

### Stub convention (plan "Stub convention")

WP01 wrote per package a frozen `api.go` and one `stub_wpNN.go` per later WP, each method
returning `contract.ErrNotBuilt`. In `internal/install/` and `internal/launcher/`, WP01's
`api.go` (entry points for `controller.configure` and `install.configure`; `Provider`,
`ClaudeCode`, `ProviderFor`, `Backend`, `Terminal`) and `helpers_test.go` are frozen; the bodies
are in `stub_wp13.go` (WP01's file), which you **delete** as a sanctioned out-of-plan edit,
replacing it with your own files. "A change
to a frozen `api.go` is an interface amendment: the WP stops and the orchestrator approves it,
recorded in the WP." Never edit it unilaterally.

### Frozen seam (plan "Seams")

| Seam | Interface (package) | Slice-1 implementation | Everything else |
|---|---|---|---|
| Provider adapter | `launcher.Provider`: `Name()`, `VersionFloor()`, `CheckVersion(program string) error`, `ChannelMethod() string` | `launcher.ClaudeCode` (floor 1.0.0; `notifications/claude/channel`) | `launcher.ProviderFor(name)` returns `unsupported` for any other name |
| Lifecycle backend | `launcher.Backend`: `Start`, `Probe`, `Stop` | `launcher.Terminal`: every method returns `unsupported` (attach launches nothing; no fake terminal, lead ruling) | hosted: `unsupported` |

Research D-12: "`launcher` holds only the provider adapter (Claude Code) and lifecycle backend
interfaces; the terminal backend answers `unsupported` to every call in slice 1."

### Store creation (plan "Store transaction model over bbolt", Create)

"`storage.Create(root, meta, families, first func(s *Store, tx *Tx) error)` gives the callback the
new store, so it can take owner handles (`s.Owner("identity")`) and write through the owner's own
code. It creates the file owner-only, every owner bucket and family bucket, and runs one write
transaction that is the store's **generation 1**: `storage/meta` (`format_version` 1,
`generation` 1, hat, origin) and whatever `first` writes (`controller configure` passes the
operator credential and its hash index). Test: configure -> close -> strict reopen with real
bbolt succeeds and reports generation 1 on `health.ready`." WP03 made `Create` refuse an existing
`store.db` (never truncates) and remove the file if `first` fails. WP04 implemented the operator
credential writer that WP01 declared in `internal/identity` for you (kind `operator`,
`credential_by_hash` index); call it inside `first`, through `s.Owner("identity")`.

### Import table (plan "Inter-component interfaces"; enforced by `TestImportGraph`)

`install -> storage, identity, cli, launcher, platform, contract`; `launcher -> contract`;
`cli -> core, contract, platform, launcher`; `wake -> cli, launcher, contract`; `cmd/agent-bus ->
api, cli, install, wake`; `api -> api/op` and every server component. The `install -> contract`,
`launcher -> contract` and `wake -> contract` edges are orchestrator decision D3 item 9 (checked
by gate item I-3): `install` and `launcher` may import `contract` for refusal codes and shapes. So `install` cannot import `api`, `membership` or any other server
component, and `cli` cannot import `install`: `cmd/agent-bus` routes `controller configure` and
`install configure` to `install` (and `controller run` to `api.Run`), as WP01/WP11 set it up.
The family list `storage.Create` needs (every component's `Families()`) is only reachable through
`api`; use whatever WP01's frozen `install/api.go` takes for it (for example a families argument
filled by `cmd/agent-bus` from `api`). If any other edge you need is missing, **stop and
report**; do not widen the gate (no edge is added without an amendment).

### Notifier broadcast after sweeps (resolved: D3 item 6)

Plan "Long poll": "`Notifier.Broadcast` is called after the commit returns, never inside it."
Alerts published by the sweeper add inbox entries outside any request. WP01 froze a manager
consumer interface `Broadcaster{ Broadcast() }`, satisfied by `messaging.Notifier` and passed to
the Sweeper's constructor in `wire.go`; the Sweeper calls `Broadcast()` after each deadline-instant
transaction commits, never inside it (startup catch-up runs before listening and needs none).
WP01 wires it. In T080, check that `wire.go` passes messaging's `Notifier` as the Sweeper's
`Broadcaster`; if WP01 did not, wiring it is yours (integration wiring only). Do not add any
other hook.

### Vector acceptance (plan "Vector acceptance: product failures apart from harness gaps")

`go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select <set>
docs/design/slice-1-contracts` (WP01 test tooling) reads the frozen vector files, selects the CI
vectors (`ci` not false; every CI vector, 210 with CR-5), and with `--select http-only` keeps
those whose own steps contain no `cli` step (fixtures may). It runs the contract-test runner,
parses the full JSON report before the exit status, and classifies: `passed`; **harness gap** =
`pending` whose (id, reason) pair equals `internal/contracttest/run.Preflight(...)` for that
vector; **product failure** = `failed`, or `pending` with any other reason. It exits 1 on any
product failure. Sign-off table: "First integrated path | WP13 | `vectorgate --select
http-only`: 0 product failures; the Go end-to-end test passes".

CR-5 (approved 2026-11-29): vector `id-register-other-bearer` in `vectors/identity.json` sends
`identity.register` with the operator bearer and with the worker's base bearer, expecting the
opaque 401 `unauthenticated` of `id-wrong-secret` with `WWW-Authenticate: Bearer`, then a `store`
check. Because of that store check, `run.Preflight` reports it `pending` (store) until the harness
mission lands stopped-store access; vectorgate classes that as a **harness gap, not a pass**.
Report it as such; never count it as passed.

## Owned files

You own exactly these files (all new; the frontmatter `owned_files` list):

- `internal/install/configure.go`, `configure_test.go` (install.configure)
- `internal/install/controller.go`, `controller_test.go` (controller.configure)
- `internal/install/certs.go`, `certs_test.go` (trust root and server certificate)
- `internal/install/wakeconfig.go`, `wakeconfig_test.go` (wake configuration read/mint/write)
- `internal/launcher/provider.go`, `provider_test.go` (`ProviderFor`)
- `internal/launcher/claude.go`, `claude_test.go` (`ClaudeCode`, version check)
- `internal/launcher/backend.go`, `backend_test.go` (`Terminal`)
- `internal/e2e/**` (new; test tooling, excluded from the size gate and forbidden in the binary's
  import graph). Only `_test.go` files plus, if needed, a non-test `doc.go` so the package exists.

A needed extra file in `install` or `launcher` is a small out-of-map edit, recorded with a
one-line rationale in the hand-off. `api.go` and `helpers_test.go` in every package are WP01's
and frozen; use the temp-store helper and fakes.

**Sanctioned out-of-plan edits** (spec-kitty may print `ACTIVE_WP_SCOPE_VIOLATION` warnings for
them; record each in the hand-off):
- delete `internal/install/stub_wp13.go` and `internal/launcher/stub_wp13.go` (WP01's files);
- edit `internal/api/wire.go` (WP01's file, **not owned** by this WP) for **integration wiring
  only** (T080), including wiring the Sweeper's `Broadcaster` if WP01 did not. WP15 edits it
  after you.

No other WP01 file may be edited.

**Read but do not edit** (apart from the sanctioned edits above): every other `internal/*`
package (in particular `internal/*/api.go`,
`internal/identity` operator-credential writer, `internal/storage` Create/Open, `internal/cli`
`Local`, `internal/api` `Run`), `internal/buildgate/**` (incl. `vectorgate`),
`internal/contracttest/**`, `cmd/contract-test/**`, `cmd/agent-bus/**`,
`internal/api/gate_registration_test.go`, `docs/design/**`, `go.mod`, `go.sum`.

## Boundaries

- Public repo: no host, machine or tailnet names, IPs (documentation ranges only), personal paths, account names, emails, session ids, secrets or tokens. Use placeholders.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps). Check one named variable at a time, and only whether it is set.
- Wait on background jobs by PID (`wait $pid`), never with `pgrep -f`.
- Edit only the WP's owned files. Run no git write commands, no spec-kitty commands and no network calls; the modules are cached. Go is `GOTOOLCHAIN=go1.27.4`.
- No product code in cmd/contract-test or internal/contracttest (mission B owns those).
- Frozen contracts: change docs/design only where the WP says (CR-1, CR-2, freeze notes).

WP13 additions:

- WP13 changes nothing under `docs/design/`.
- NFR-005: no test reaches beyond loopback. The e2e test and any certificate test listen on and
  dial `127.0.0.1` only; the origin host `bus.example.test` is only a TLS server name, never
  resolved.
- Never log, print or put in a test failure message a bearer, registration secret or private key.
  Test failure output shows envelopes with secrets redacted.
- `bin/agent-bus` is a build output for the vector gate; it is not to be committed (the
  orchestrator commits; mention it in the hand-in if it shows up as untracked).
- Product failures in other WPs' files: report, never patch.

## Branch Strategy

Planning base and merge target: `feat/slice-1-walking-skeleton`. Mission branch:
`kitty/mission-slice-1-walking-skeleton-01M8JYFF`. Execution worktrees are allocated per computed
lane from `lanes.json`; never pick a base branch by hand. The orchestrator runs
`spec-kitty agent action implement WP13 --agent codex --mission slice-1-walking-skeleton-01M8JYFF`;
the implementer runs no spec-kitty commands.

### Subtask T077: controller.configure

**Purpose.** surfaces.md "Local operations", `controller configure`; FR-014; vector
`cl-configure` and the `root` fixture's first step.

**Steps.**

1. Inputs (all four required, else `usage_invalid`; WP11's grammar enforces presence): `--root P
   --hat H --origin URL --listen HOST:PORT`, via the frozen entry point in `install/api.go`.
2. **Already configured root** (`P/endpoint.json` exists): decode it strictly with the
   `local.endpoint:1` shape (`contract.Decode` with the machine-file report). Different `hat` or
   `origin` -> `state_conflict` (nothing written). Same hat, origin and listen -> `unchanged`.
   Only `listen` different -> rewrite `endpoint.json` atomically (`platform.WriteAtomic`, 0600)
   with the new `listen`, answer `ok`. In both cases `data` carries the same members as a first
   configure, including `operator_id` (read the operator credential id through identity's
   frozen read API; if WP01 froze none, stop and report). Opening the store while a server holds
   it is `busy` (storage's behaviour); that is acceptable and must not corrupt anything.
3. **Fresh root**: if `P` exists it must be an empty directory with mode 0700, else
   `unsafe_location`, `data.role` `root`. If it does not exist, create it 0700 (owner-only on
   Windows through `platform`). The parent must exist (else `unsafe_location`, role `root`).
4. Generate the trust root and server certificate (T077 step 6), write `trust-root.crt`,
   `tls-server.crt` and `tls-server.private` (all through `platform` owner-only create + atomic
   publication, 0600).
5. Generate the operator bearer secret (same generator and file format the CLI uses for
   `--secret-out`, so the harness `read_file` of `operator.bearer` yields exactly the bearer;
   check how `cli` reads `--operator-bearer-file` and match it). Write `operator.bearer` 0600.
   Call `storage.Create(P, meta{hat, origin}, families, first)` where `first` takes
   `s.Owner("identity")` and writes the operator credential (SHA-256 hash, `credential_by_hash`
   index) through identity's code. Everything is generation 1. Write `endpoint.json` last
   (`schema_version` 1, `hat`, `origin`, `listen`, `trust_root_file`, `tls_certificate_file`,
   `tls_private_file`, all paths absolute), so a configured root is exactly one with an endpoint
   file. On any failure after the root was created, remove what this call created, so a retry
   sees an empty root.
6. **Certificates** (plan "Technical Context": `crypto/x509`, `crypto/ecdsa`): ECDSA P-256. Trust
   root: self-signed, `IsCA` true, `BasicConstraintsValid`, `KeyUsageCertSign`, random 128-bit
   serial, a generic subject (for example `CN=agent-bus trust root <hat>`). Server certificate:
   signed by the trust root, `ExtKeyUsageServerAuth`, `DNSNames` the origin's host name (or
   `IPAddresses` when the host is an IP literal), validity long enough for the slice (for
   example 10 years; list the value in the hand-in). PEM: `CERTIFICATE` blocks; the server key as
   PKCS#8 `PRIVATE KEY`. The contract names no trust-root key file: do not write the CA key; it
   lives only in memory during configure (record this in the hand-in).
7. Result `data` (schema `cli.controller.configure.response:1`): `root`, `hat`, `origin`,
   `listen`, `trust_root_file`, `operator_bearer_file`, `endpoint_file`, `operator_id` (the
   operator credential id, `c-...`). Code `ok` on first configure.

**Files.** `internal/install/controller.go`, `certs.go` and their tests.

**Validation.** Tests on `t.TempDir()`:
- fresh configure: every file exists with mode 0600, root 0700 (POSIX; Windows checks through
  `platform`'s owner-only check); `endpoint.json` validates against its shape; the certificate
  chain verifies with `x509.Verify` for the origin host and `ExtKeyUsageServerAuth`;
- configure -> close -> strict `storage.Open` succeeds and meta generation is 1 (plan "Create"
  test; the `health.ready` half is covered by T081);
- repeat with the same options -> `unchanged`, no file's bytes or mtime changed;
- only `--listen` different -> `ok`, endpoint updated, store untouched;
- different hat or origin -> `state_conflict`, nothing changed;
- non-empty root, or root with mode 0755 -> `unsafe_location` role `root`;
- `first` failure (inject through a test seam inside your own package) leaves the root empty.

**Edge cases.** Origin with an explicit port (`https://bus.example.test:8443`): the certificate
name is the host only. Listen and origin ports are independent (vectors use origin port 8443 and
`listen localhost:<n>`).

### Subtask T078: install.configure (both forms, provider floor, provisioning tuple)

**Purpose.** surfaces.md "Local operations", `install configure`, "Provisioning tuple", "Provider
floor"; surfaces.md "CLI", "Local files"; FR-014; vectors `cl-install`, `cl-provider-floor`,
`cl-install-conversation`, `cl-install-tuple` and the `root` fixture's last step.

**Steps.**

1. Inputs: `--origin URL --hat H --machine M --trust-root-file F [--operator-bearer-file F]
   [--connect HOST:PORT] [--wake-config F] [--provider-program F]`. Missing required ->
   `usage_invalid` (grammar).
2. **Check order before any write** (surfaces.md, verbatim): "check usage, locations
   (`unsafe_location`), the provider floor (only in the per-conversation form), the provisioning
   tuple and the validity of any existing wake configuration, in that order."
   - Locations: the config directory `$XDG_CONFIG_HOME/agent-bus/` (fallback `$HOME/.config`) 0700
     and its files 0600, else `unsafe_location` with role `config` or `bearer_store`; use
     `cli.Local`'s checks rather than your own copy.
   - Provider floor (per-conversation form only): `launcher.ClaudeCode.CheckVersion(program)`
     with `--provider-program`, else the configured `provider_program`, else `claude` on `PATH`.
     Below floor -> `prerequisite_missing`, exit 2, `data` exactly `{"program": "provider",
     "minimum": "1.0.0"}`, before creating or changing anything.
   - Tuple (only with `--operator-bearer-file`): if the existing bearer store holds any operator,
     base, session or pending credential, compare requested origin, hat and SHA-256 of the
     supplied trust-root file with the stored tuple; any difference -> `state_conflict`, `data`
     null, nothing written. A new or empty store records the requested tuple. Without the flag,
     a tuple change is written only to `client.json`.
   - Existing wake file at `F`: decode with the `local.wake-config:1` shape and its owner check
     (`args` exactly `["attach", "--conversation", <ref>]`, `env` exactly `{}`). Invalid ->
     `state_conflict`, the file left as it was (plan "Owner checks the schemas express as
     branches": "`install configure` decodes an existing wake file before any write and refuses
     an invalid one with `state_conflict` (tested)").
3. **Writes** (all through `cli.Local`, so the client config and bearer store formats, locks and
   atomic publication are the CLI's code; data-model: "`client.json` ... written by `install
   configure` through `cli.Local`"; "`install configure` copies the operator bearer through
   `cli.Local`"): `client.json` (`schema_version` 1, origin, hat, machine, `connect` or null,
   `trust_root_file` as an absolute path, `provider_program` default `claude`, other members as
   the CLI's defaults); with `--operator-bearer-file`, the operator entry and tuple in the bearer
   store under the `bearers.json.lock` lock.
4. **Per-conversation form** (`--wake-config F`, `F` absolute): on the first write to `F`, mint a
   lowercase random UUID version 4 from `crypto/rand` (122 random bits); it never contains
   `example` (regenerate if it would). A valid existing file keeps its reference. Write `F` 0600
   atomically: `{"mcpServers": {"agent-bus": {"command": <absolute path of the running binary>,
   "args": ["attach", "--conversation", <ref>], "env": {}}}}`. The command path comes from
   `os.Executable()` made absolute.
5. **Result.** `unchanged` when `client.json`, the bearer store and `F` (if given) already hold
   the requested content; else `ok`. `data`: `config_file`, `origin`, `hat`, `machine`, plus
   `wake_config_file` and `conversation_ref` in the per-conversation form (schema
   `cli.install.configure.response:1`). The account-only form checks no provider, writes no wake
   configuration and mints no reference.

**Files.** `internal/install/configure.go`, `wakeconfig.go` and tests.

**Validation.** Tests with per-test `XDG_CONFIG_HOME`/`XDG_STATE_HOME` set by `t.Setenv` to temp
dirs (set them explicitly; never read or print the rest of the environment):
- account-only: first `ok`, repeat `unchanged`, config dir 0755 -> `unsafe_location` role
  `config`;
- provider floor with fake provider scripts written into `t.TempDir()` (POSIX shell scripts
  printing `0.9.0`, `1.0.0`, `1.1.0 (Claude Code)`, nothing, exiting 1; skip the script cases on
  Windows): below floor refuses before any file exists; at and above floor succeed;
- two destinations under one store get distinct references; repeat on one keeps its reference;
- tuple: different trust root with `--operator-bearer-file` on a store holding an operator ->
  `state_conflict`, `client.json` and store bytes unchanged;
- invalid existing wake file (extra arg; non-empty `env`; not JSON) -> `state_conflict`, file
  bytes unchanged, and nothing else written (order check: a below-floor provider with an invalid
  wake file answers `prerequisite_missing`, since the floor comes first).

**Edge cases.** Version parsing (surfaces.md): first token of the first stdout line matching
`^[0-9]+(\.[0-9]+)*`, numeric components compared as integers, missing components zero;
`1.0` equals `1.0.0`; `1.10.0` is above `1.9.0`. An absent or non-executable program, a nonzero
exit or no matching token is below the floor. Run without a shell (`exec.Command(program,
"--version")`); a bounded timeout is allowed (list its value in the hand-in) and a timeout is
below the floor.

### Subtask T079: launcher seams

**Purpose.** FR-016 (provider adapter and lifecycle backend seams; `unsupported` for other
adapters); plan "Seams"; research D-12.

**Steps.**

1. `ClaudeCode`: `Name()` `claude_code` (the provider name the vectors use), `VersionFloor()`
   `1.0.0`, `ChannelMethod()` `notifications/claude/channel`, `CheckVersion(program)` per T078's
   parsing rules, returning nil at or above the floor and an error install maps to
   `prerequisite_missing` below it (use the error type WP01's `api.go` documents).
2. `ProviderFor(name)`: `claude_code` -> `ClaudeCode`; any other name (for example `codex`,
   empty) -> the `unsupported` error `api.go` documents.
3. `Terminal`: `Start`, `Probe`, `Stop` each return `unsupported`; no process is ever started.
4. Keep the package small (budget 120 lines): no hosted backend, no Codex adapter.

**Files.** `internal/launcher/claude.go`, `provider.go`, `backend.go` and tests.

**Validation.** Table tests of the version parser and comparison (cases above, plus `v1.0.0`
-> no match -> below floor, `1.0.0-beta` -> token `1.0.0` -> at floor); `ProviderFor("codex")`
and every `Terminal` method answer `unsupported`; `ChannelMethod` value exact.

### Subtask T080: wire.go integration fixes

**Purpose.** Make the integrated binary work end to end: `wire.go` (WP01's; your edit is a
sanctioned out-of-plan edit, integration wiring only) connects every component; the stubs it was
written against are now real code.

**Steps.**

1. Build and run the integrated binary (T081, T082). For every failure, decide its owner first:
   - **Wiring** (a neighbour not passed, a two-way setter not called, an `Owner` handle given to
     the wrong component, a missing `Ops()`/`Families()` entry, a scheduler or sweeper not
     started, the post-commit broadcast hook not connected): fix it in `wire.go`.
   - **Anything else**: a product failure. Stop working around it; report it to the orchestrator
     with vector id or test name, step, expected vs actual and the owning WP. Never edit another
     WP's file.
2. Check that the Sweeper's constructor receives messaging's `Notifier` as its `Broadcaster`
   (D3 item 6; see Context, "Notifier broadcast after sweeps"). If WP01 did not wire it, wire it
   here and say so in the hand-in.
3. Keep the compile-time satisfaction assertions WP01 wrote; keep `Store.Owner` called exactly
   once per owner name.
4. No behaviour in `wire.go` beyond construction and connection: no handler logic, no retry
   logic, no extra goroutines other than starting what the components expose.

**Files.** `internal/api/wire.go` only (sanctioned out-of-plan edit; record it in the hand-off).

**Validation.** `go build ./...`; `go test ./internal/api/...`; `go vet -tags wpgate
./internal/api/` and `go test -tags wpgate -run TestRegistrationOpaque401 ./internal/api` still
pass; `TestImportGraph` passes.

### Subtask T081: internal/e2e end-to-end test against the real binary

**Purpose.** The plan's first integrated path, WP13 acceptance: "configure -> run -> reopen ->
issue -> register -> publish -> join -> ack -> send -> read -> ack, real binary".

**Steps.**

1. `internal/e2e/path_test.go` (package `e2e`). `TestMain` or a helper builds the binary once:
   `go build -o <t.TempDir()>/agent-bus[.exe] ./cmd/agent-bus` from the module root (walk up to
   `go.mod`, as `buildgate` does). Skip with a clear reason on Windows (stopping `controller
   run` needs SIGTERM); Linux is the supported platform.
2. Per-actor homes (`operator`, `lead`, `worker`): each CLI run gets `HOME`, `XDG_CONFIG_HOME`,
   `XDG_STATE_HOME` set to that actor's temp dirs and an otherwise minimal environment (`PATH`
   only), matching the harness ("an otherwise empty environment except `PATH`"). Build the
   child environment explicitly; never copy or print `os.Environ()`.
3. Pick a free loopback port (listen on `127.0.0.1:0`, read it, close). Origin
   `https://bus.example.test:8443`, `--listen 127.0.0.1:<port>`, and every `install configure`
   with `--connect 127.0.0.1:<port>`.
4. The path, each step with `--json`, asserting exit code and the envelope's `status` and `code`:
   1. `controller configure` -> `ok`; files and modes as T077;
   2. `controller run --root <root>` in the background; poll `GET /v1/health/ready` through a TLS
      client pinned to `trust-root.crt` with `ServerName` `bus.example.test` until `ok`, assert
      `generation` 1;
   3. **reopen**: SIGTERM, wait for exit 0 and its `ok` envelope with `data.root`; start again;
      `health.ready` `ok` again (strict reopen of a non-empty store); also assert a second
      concurrent `controller run` on the same root answers `busy` and exits 2;
   4. `install configure` for operator (with `--operator-bearer-file`), lead and worker;
   5. `identity issue` (registration secret via `--secret-out`), `identity register` for lead and
      worker (`--provider claude_code --model example-model`);
   6. `project configure --project example-project --create`; `governance plan` and
      `governance publish` with a generic two-role export (take the export body from
      `docs/design/slice-1-contracts/vectors/fixtures/project.json`'s `governance.publish` step;
      write it to a temp file);
   7. lead `session join --project example-project --role lead`, operator `project configure
      --approve-intent <J>` (the lead role needs approval in that export), lead `governance
      acknowledge`; worker `session join` and `governance acknowledge`. Conversation references:
      a fresh lowercase UUID v4 per actor;
   8. lead `message send --to role:worker --kind note --body-file <f>`, worker
      `message read` (sees it), worker `message ack`, then a second worker `message read`
      showing nothing pending;
   9. both `session leave`; SIGTERM; exit 0.
5. On failure, print the step name, argv with secret-file paths only (never their contents) and
   the envelope. Kill the server in `t.Cleanup` (by its PID, then `Wait`).

**Files.** `internal/e2e/path_test.go`, optionally `internal/e2e/doc.go`.

**Validation.** `go test ./internal/e2e/...` passes on Linux; `go test ./...` includes it; the
test opens only loopback sockets (NFR-005).

**Edge cases.** The test must not depend on wall-clock timing beyond a generous readiness poll
(for example 10 s); it never waits for a lease to expire.

### Subtask T082: vectorgate http-only run, registration vectors, triage, size re-measure

**Purpose.** Sign-off for the first integrated path (plan "Vector acceptance", sign-off table)
and the registration-route security property (plan "Registration gate test").

**Steps.**

1. `go build -o bin/agent-bus ./cmd/agent-bus`, then
   `go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select http-only
   docs/design/slice-1-contracts`. Required: exit 0, i.e. **0 product failures**. Harness gaps
   are listed with their (id, reason) pairs, never counted as passes.
2. **Registration vectors.** The plan's list, now including CR-5: `hc-bearer-kind`,
   `id-wrong-secret`, `cli-register-wrong`, `id-revoke-registration-key`, `id-register-replay`,
   `id-register-other-bearer`. All but `cli-register-wrong` have only `http` (and, for CR-5,
   `harness`/`store`) steps, so they are in the http-only set: find each in the vectorgate
   output and report its class. `id-register-other-bearer` is expected as a harness gap (`store`)
   until the harness mission lands; any other class than `passed` for the other four is a
   product failure. `cli-register-wrong` has a `cli` step: run it by id with
   `go run ./cmd/contract-test run --cli bin/agent-bus --json --only cli-register-wrong
   docs/design/slice-1-contracts` and classify it by the same rule (`passed`; `pending` with the
   reason `run.Preflight` gives for it -> harness gap; anything else -> product failure). If
   WP01's vectorgate has an `--only` flag, use it instead and say so.
3. **Local vectors (informational).** `cl-*` and `st-*` all have `cli` steps, so `http-only`
   excludes them, although they test this WP's own code (FR-014). Run them the same way
   (`--only cl-configure,cl-run,cl-install,cl-provider-floor,cl-install-conversation,cl-install-tuple,st-corrupt,st-older-format,st-newer-format`)
   and report each result. A failure in install/launcher is yours to fix; `cl-run` and `st-*`
   failures belong to WP10 (`controller run`) or WP03 (strict reopen). `cl-provider-floor` and
   `cl-install-conversation` are expected harness gaps (no fake provider, freeze.md "Harness
   limits"); `st-*` likely gaps (`store_write`).
4. **Triage.** For each product failure: owning WP by package (identity/governance WP04;
   membership join WP05, sessions WP06; messaging messages WP07, work and roster WP08; manager
   and status WP09; api WP10; cli core WP11, cli writes WP12; storage WP03; contract and
   platform WP02); wiring -> fix in T080. Write the triage list into your hand-in: id, step,
   expected, actual (secrets redacted), owner.
5. **Re-measure the tight components** (plan "Size gate": `contract` 86%, `cli` 80%, `storage`
   78%, `api` 73% are measured "again on the first integrated path (WP13)"): run
   `GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate` and paste the table
   into the hand-in, flagging any component at or above 90% of its gate.

**Files.** None beyond your owned files (the gate's output goes into the hand-in).

**Validation.** vectorgate exit 0 for `http-only`; the classification of the six registration
vectors stated; the size table recorded.

## Acceptance commands

```sh
export GOTOOLCHAIN=go1.27.4
test -z "$(gofmt -l .)"
go vet ./...
go test ./...      # runs the size, module and import-graph gates in internal/buildgate

# WP13's own (plan WP13 row)
go test ./internal/install/... ./internal/launcher/... ./internal/e2e/...
go build -o bin/agent-bus ./cmd/agent-bus && go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select http-only docs/design/slice-1-contracts

# registration vector not in the http-only set (T082 step 2)
go run ./cmd/contract-test run --cli bin/agent-bus --json --only cli-register-wrong docs/design/slice-1-contracts

# wiring must not break the frozen security gate (T080)
go test -tags wpgate -run TestRegistrationOpaque401 ./internal/api
go test -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate
```

The `contract-test run` command exits 1 while any selected vector is pending; read its JSON
report, not its exit status, and classify as T082 says.

## Size budget

Plan WP13 row: **install 600 / 5,200; launcher 120 / 2,300.** `internal/e2e` is excluded from
the size gate. `wire.go` counts under `api` (gate 1,500); keep fixes there minimal, since `api` is
one of the tight components. Measure with
`GOTOOLCHAIN=go1.27.4 go test -v -run TestSizeGate ./internal/buildgate`. Rule (plan, "Size
gate"): **a WP whose package passes 90% of its gate stops and reports before adding more.**

## Definition of Done

- T077: `controller configure` creates root (0700), store at generation 1 with the operator
  credential, trust root, server certificate and key, `operator.bearer` and `endpoint.json`
  (0600); `unchanged` on repeat; listen-only change `ok`; hat/origin change `state_conflict`;
  unsafe root refused; tests pass.
- T078: `install configure` both forms, check order as surfaces.md states, provider floor with
  exact `prerequisite_missing` data, provisioning tuple refusal before any write, invalid wake file
  `state_conflict` and untouched, distinct references per destination, reference kept on repeat;
  writes go through `cli.Local`; tests pass.
- T079: `ClaudeCode` (floor `1.0.0`, `notifications/claude/channel`), `ProviderFor` other names
  `unsupported`, `Terminal` all `unsupported`; tests pass.
- T080: `wire.go` changes are wiring only; the Sweeper's `Broadcaster` is messaging's `Notifier`
  (wired by WP01, or by this WP and stated in the hand-in); `TestRegistrationOpaque401` and `TestImportGraph` pass.
- T081: the e2e test passes on Linux against the real binary, loopback only.
- T082: `vectorgate --select http-only` exits 0 (0 product failures); the six registration vectors'
  classes reported (`id-register-other-bearer` as a harness gap, not a pass); local vector results
  and triage list reported; size table recorded.
- `stub_wp13.go` deleted in both packages and every sanctioned out-of-plan edit recorded in the
  hand-off; no other WP01 file edited; common acceptance passes.
- Per-subtask completion is recorded by the orchestrator with
  `spec-kitty agent tasks mark-status <Txxx> --status done` (event-sourced), not by ticking a box.

## Risks

| Risk | Mitigation |
|---|---|
| `install` cannot reach every component's `Families()` (import table) | Use the families path WP01 froze in `install/api.go`; if none, stop and report (amendment) |
| An import edge beyond the table (D3 item 9 already adds `install`/`launcher` -> `contract`) | Stop and report; never widen `TestImportGraph` |
| Fixing another WP's bug "just here" | Integration WP rule: report with owner; only `wire.go` wiring is yours |
| Operator bearer file format differs from what the CLI reads (trailing newline) | Use the CLI's secret generator and reader conventions; the e2e test reads the file back through `install configure` |
| Certificate rejected by the CLI's pinned-root dial | Verify the chain in a unit test with `x509.Verify` for the origin host; the e2e test proves the real dial |
| Flaky e2e from port reuse or slow start | Readiness poll with a generous bound; kill by PID in cleanup |
| Harness gaps mistaken for passes (CR-5 vector) | vectorgate's exact (id, reason) pairs; report gaps separately |
| `api` size creeping through `wire.go` | Minimal wiring; re-measure and report at 90% |

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (lean rule C-005: a finding blocks only if
likely in normal use, or if it could lose or corrupt data, leak a secret or break security).
Check:

1. Only owned files changed, plus the sanctioned out-of-plan edits: `stub_wp13.go` deleted in
   `install` and `launcher`, and a `wire.go` diff that is construction and connection only; no
   `api.go`, `helpers_test.go` or other WP's file touched.
2. `controller configure`: generation 1 via `storage.Create` with the operator credential written
   through identity's code in `first`; owner-only modes; no CA private key written; `unchanged`,
   listen-only `ok`, hat/origin `state_conflict`, unsafe root, all tested.
3. `install configure`: surfaces.md check order (usage, locations, floor, tuple, wake file) before
   any write; exact `prerequisite_missing` data; tuple refusal leaves every file as it was; UUID v4
   from `crypto/rand`, never `example`; writes through `cli.Local`.
4. Launcher: values exact (`claude_code`, `1.0.0`, `notifications/claude/channel`); version parser
   matches surfaces.md; no shell; everything else `unsupported`.
5. Security: no bearer, secret or key in logs, errors or test output; no environment dump in the
   e2e test (child environment built explicitly); loopback only (NFR-005).
6. vectorgate `http-only` output shows 0 product failures; `id-register-other-bearer` reported as a
   harness gap, never as passed; `cli-register-wrong` classified; every product failure assigned
   to its owning WP rather than patched.
7. Size table pasted; install and launcher within budget; any tight component at 90% flagged.
8. The Sweeper's `Broadcaster` is messaging's `Notifier` in `wire.go` (D3 item 6); `Broadcast()`
   is called after each sweep commit, never inside it.
