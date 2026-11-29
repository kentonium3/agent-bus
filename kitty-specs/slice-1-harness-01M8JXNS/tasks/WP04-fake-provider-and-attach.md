---
work_package_id: WP04
title: Fake provider program and attach lifecycle
dependencies:
- WP01
requirement_refs:
- FR-004
- FR-009
- FR-016
- NFR-002
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 7a3be64d89894b46d517ec6d0c5e0c15c00b7a60
created_at: '2026-11-29T07:08:52.065208+00:00'
subtasks:
- T016
- T017
- T018
- T019
- T020
- T021
- T022
- T023
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/
create_intent:
- internal/contracttest/run/provider.go
- internal/contracttest/run/provider_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/fakeprovider/**
- internal/contracttest/run/provider.go
- internal/contracttest/run/provider_test.go
- internal/contracttest/run/files.go
- internal/contracttest/run/testdata/providerpkg/**
- cmd/contract-test/main.go
- docs/design/slice-1-contracts/schemas/vector.schema.json
- docs/design/slice-1-contracts/vectors/cli-recovery.json
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - Fake provider program and attach lifecycle

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Build the fake provider program (an MCP client on stdio that launches the CLI's `attach`
command), start it from the contract-test executable through a hidden entry, and register
the harness actions `fake_provider`, `fake_provider_assert`, `attach_restart`,
`write_cli_state` `programs`, `read_attempt` `channel_nonce` and the new
`channel_candidate_assert`, so the 12 vectors pending on `harness:fake_provider` run and
every new check has a paired negative control.

## Context

- Measured on `main` (plan.md Summary), 12 frozen vectors are pending with first blocker
  `harness:fake_provider` (`preflight.go` treats every `fake_provider*` action,
  `attach_restart` and `write_cli_state` with `programs` as pending). After this WP those
  reasons are gone; some of those vectors then report a later blocker owned by another
  part (relay, store), which is expected.
- Frozen users (counted from `docs/design/slice-1-contracts/vectors/`): `fake_provider`
  with `wake_config` in `cli-attach.json` (`attach-last-notified`, `attach-muted-replacement`,
  `attach-readiness-timing`, `attach-restart`, `attach-restart-expired`, `attach-wake-hint`,
  `attach-ack-out-of-band`, `attach-channel-unconfirmed`) and `cli-local.json`
  (`cl-install-conversation`, two `consent_pending` starts); mode-only `fake_provider`
  (`version` only: `cl-install-conversation`, `cl-provider-floor`; `channel: declined`
  only: `attach-muted-replacement`); `attach_restart` (`attach-restart`,
  `attach-restart-expired`, `attach-muted-replacement`, `rec-attach-rotation-lost`);
  `write_cli_state` `programs: fake` (10 uses). `programs: logged_out` is defined by the
  README but no frozen vector uses it.
- Normative text: README.md row "Fake provider program" (~line 82), the "Bound" row
  (~line 98), the harness action rows for `write_cli_state`, `read_attempt`,
  `fake_provider`, `fake_provider_assert`, `attach_restart` (~lines 238-245);
  `surfaces.md` provider version check (~line 1356) and the channel notification and
  candidate write rules (~lines 1225-1250); `schemas/local/wake-config.schema.json`
  (`mcpServers.agent-bus.command` absolute, `args` = `attach --conversation <C>`, `env` empty);
  `schemas/local/attempt.schema.json` (`local.channel_nonce`).
- Plan decisions this WP implements: three recorded events per provider instance
  (configuration read, handshake done, notification received); `fake_provider` returns at
  the handshake (or earlier, see R2-8 below); `<into>.conv` bound at configuration,
  `<into>.intent`/`<into>.digest`/`<into>.nonce` promised and bound when the instructions
  notification arrives (WP01 waited bindings, 10 s bound); nonce bound secret at capture;
  the configured `command` must be the same file as `--cli`, and the harness runs the
  `--cli` binary itself in the actor's isolated environment; `fake_provider_assert` checks
  the most recent provider (N3; WP08 writes the README text).
- Depends on WP01: the step-aware registry (`supported(step, mode, goos)`), per-vector
  `x.state(key, init)` and `x.cleanup(fn)`, `x.vars.promise(name)` and secret binding.
  Read `internal/contracttest/run/registry.go` first and use the names WP01 actually
  shipped. WP01 hands wave 2 an `init`-time registration hook: register every WP04 action
  from `provider.go`'s `init`. WP01's fixed registry key for the `write_cli_state`
  `programs` form is `write_cli_state:programs`; register it under that key.
- Depended on by WP10 (two-part copies of `attach-wrong-nonce`, `attach-readiness-timing`,
  `attach-last-notified`, `rec-attach-rotation-lost`; leak check that provider and attach
  are gone within 5 s; cross-part redaction test). Keep process handles reachable from
  per-vector state so WP10 can observe them.
- WP08 writes the README rows for `read_attempt` `channel_nonce` and
  `channel_candidate_assert` from the plan text; the mission does not merge until both
  WPs land and the rows match this WP's schema (see Notes for the `absent` argument).

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick
  a base branch.
- Implementation command:
  `spec-kitty agent action implement WP04 --agent codex --mission slice-1-harness-01M8JXNS`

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

### Subtask T016: Fake provider program core

**Purpose**: a small program that behaves like the provider as far as the CLI and the
vectors can observe: it reports a version, answers a login probe, reads a wake
configuration and runs MCP startup with the attach process on stdio.

**Steps**:
1. Create `internal/contracttest/fakeprovider/fakeprovider.go` with
   `func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int` and a
   constant `ProgramName = "provider"` (the basename `target.go` already seeds for
   `provider.program` as `filepath.Join(x.tmp, "provider")`).
2. Program state that the CLI's own invocations need (the CLI runs the program, not the
   harness) lives in one sidecar file next to the program:
   `filepath.Join(filepath.Dir(program), "provider-state.json")` with fields `version`
   (string) and `logged_out` (bool). The program resolves its own path from `os.Args[0]`
   made absolute. A missing state file means version `1.0.0` (the recorded floor,
   surfaces.md ~line 1356) and logged in.
3. `--version`: print `<version>` and a newline on stdout, exit 0. The CLI takes the first
   token on the first line that matches `^[0-9]+(\.[0-9]+)*`.
4. Login probe: surfaces.md names no probe command. Treat any first argument other than
   `--version` and `--mcp-config` as the probe: print `signed in` and exit 0, or in
   `logged_out` mode print `signed out` and exit 1. Keep this under ~15 lines (lean rule;
   FR-004 names the mode, no frozen vector uses it).
5. `--mcp-config <path>`: the launch mode used only by the harness (T019). The harness
   owns the program's stdin and stdout as a line-delimited JSON control channel:
   - stdin, harness to provider: `{"op":"start","cli":"<abs path>","mode":"consented"}`,
     `{"op":"restart","cli":"<abs path>","mode":"declined","down_ms":0}`; EOF on stdin
     means "vector over": close the attach process's stdin, wait up to 2 s, kill it, exit.
   - stdout, provider to harness: one JSON event per line (T017).
   - stderr: fixed, value-free diagnostics only; never echo configuration, notification
     content or child output.
6. On `start`, read and parse the wake configuration (`mcpServers.agent-bus.args`), emit
   the configuration-read event, then (mode permitting, T017) start the attach process:
   run the `cli` path from the control message (not the configuration's `command`: the
   harness has already proved they are the same file, T020) with the configuration's
   `args`, the provider's own environment (which the harness set to the actor's isolated
   environment) and pipes for stdin/stdout; discard the child's stderr.
7. MCP handshake over newline-delimited JSON-RPC 2.0 on the child's stdio: send
   `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"fake-provider","version":"<version>"}}}`,
   wait for the response with `id` 1 carrying a `result` object, then send
   `{"jsonrpc":"2.0","method":"notifications/initialized"}`. A child that exits, sends an
   error, or sends malformed JSON before the response yields a value-free
   `handshake_failed` event.
8. Requests from the child other than notifications are ignored (no vector needs a reply).

**Files**: `internal/contracttest/fakeprovider/fakeprovider.go` (new),
`internal/contracttest/fakeprovider/mcp.go` (new, optional split).

**Validation**: unit tests in `internal/contracttest/fakeprovider/fakeprovider_test.go`
(new): `TestVersionFromState` (state `0.9.0` prints `0.9.0`; no state prints `1.0.0`),
`TestLoginProbe` (logged_out exits 1), `TestHandshakeWithScriptedServer` (an in-test MCP
server over `io.Pipe` sees `initialize` with protocol `2025-06-18` then
`notifications/initialized`, in that order). Keep the core testable without processes:
put the handshake in a function over `io.Reader`/`io.Writer`.

### Subtask T017: Channel modes, notification recording and the three events

**Purpose**: give the harness an ordered, event-driven view of each instance so no step
races or sleeps.

**Steps**:
1. Events (stdout lines) - exactly these kinds:
   - `{"event":"config_read","args":[...]}` - after the configuration is parsed;
   - `{"event":"handshake_done"}` or `{"event":"handshake_failed"}`;
   - `{"event":"notification","params":{...}}` - one per received
     `notifications/claude/channel` (verbatim `params`);
   - `{"event":"attach_exited"}` when the attach process exits.
   The three plan events are `config_read`, `handshake_done`, `notification`; the others
   are failure and lifecycle signals.
2. Modes (README ~line 243):
   - `consented` (default): start attach, handshake, forward notifications.
   - `declined`: start attach and complete the handshake; discard channel notifications
     (emit no `notification` event).
   - `consent_pending`: emit `config_read` and wait at the consent prompt: attach is never
     started, no handshake (R2-8).
3. Notifications pass through unchanged; classification is the harness's job (T019), so
   the program stays small.
4. `restart`: close the current attach process's stdin, wait for it to exit (bounded 5 s,
   then kill), emit `attach_exited`, wait `down_ms`, then start the same `args` again with
   the new `cli` path and mode, emitting `config_read` and `handshake_done` again.
5. Never write event lines from two goroutines without a mutex; a torn line would make
   the harness fail for the wrong reason.

**Files**: `internal/contracttest/fakeprovider/fakeprovider.go`.

**Validation**: `TestModesOverPipes` (fakeprovider package): `declined` yields
`handshake_done` and no `notification` event for a server that sends one; `consent_pending`
yields only `config_read` and the scripted server never receives `initialize`.

### Subtask T018: Hidden entry and the injected launcher

**Purpose**: the provider runs from the contract-test executable, and tests run the real
binary rather than the Go test binary (`os.Executable()` in a test is the test binary;
round-1 note 15).

**Steps**:
1. In `cmd/contract-test/main.go`, before `dispatch`: if the executable's basename (from
   `os.Args[0]`, extension `.exe` trimmed) equals `fakeprovider.ProgramName`, call
   `os.Exit(fakeprovider.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))`. Do not
   register a command, so `usage:` output is unchanged (keep `main_test.go` green).
2. In `run/provider.go`, materialise `provider.program` once per vector (via `x.state`)
   on the first `fake_provider` step or `write_cli_state` with `programs`: hard-link the
   launcher to `provider.program` (`os.Link`), falling back to a copy, mode 0700. The
   launcher comes from a package variable `var providerLauncher = os.Executable` that
   tests override; the production value is right because `contract-test run` is the
   running process.
3. Provider self-tests (`run/provider_test.go`) build the real binary with
   `go build -o <t.TempDir()>/contract-test ../../../cmd/contract-test` in a helper
   `buildContractTest(t)` and set `providerLauncher` for the test (restore with
   `t.Cleanup`). `TestMain` in this package belongs to WP01 (`selftest_test.go`) and
   already builds `testdata/fakecli`; do not add a second `TestMain`. The Go build cache
   keeps repeated builds fast; if they are still too slow, send WP01 a change request to
   build the contract-test binary in its `TestMain` (the plan's original placement).
4. Tests that use the provider call `t.Skip` on non-Linux hosts with reason
   `slice 1 supports Linux only` (R2-15 note), except pure unit tests.

**Files**: `cmd/contract-test/main.go`, `internal/contracttest/run/provider.go`,
`internal/contracttest/run/provider_test.go`.

**Validation**: `TestHiddenProviderEntry` (provider_test.go): the built binary linked as
`provider` answers `--version` with the state version; the same binary under its own name
prints the normal usage and exit 2.

### Subtask T019: `fake_provider` action and bindings

**Purpose**: start a provider (or set mode for the next start), bind the conversation,
and promise the instructions values without races.

**Steps**:
1. Register `fake_provider` in `provider.go`'s `init`. `supported`: `managed-only` in
   External mode (there is no `--cli` to check identity against); otherwise `""`.
2. Decode args `channel`, `version`, `actor`, `wake_config`, `into` (unknown keys fail).
3. Mode-only form (no `wake_config`): store `channel` as the mode for the next start or
   restart, and if `version` is given write `provider-state.json` (temp file then
   rename); materialise the program; return immediately (R2-8). No promise is created.
4. Start form: in this order -
   a. read the wake configuration with `x.workspaceRead` (it must be inside the
      workspace), validate it against `urn:agent-bus:contract:local.wake-config:1`,
      and run the identity check (T020);
   b. launch `provider.program --mcp-config <wake_config>` in the actor's environment
      (reuse `x.command(ctx, actor, nil, nil)` for env and dir, then set `Path` and
      `Args` to the provider program) with the per-vector context, not the step context;
      register `x.cleanup` to close its stdin and wait (kill after 5 s);
   c. create promises `<into>.intent`, `<into>.digest`, `<into>.nonce` unless the mode is
      `consent_pending` or `declined` (no instructions can arrive);
   d. send `start` with `cli = x.cli` and the mode;
   e. wait for `config_read`: bind `<into>.conv` from `args[2]`; in `consent_pending`
      return now (R2-8);
   f. otherwise wait for `handshake_done` (bounded 10 s; `handshake_failed`, exit or
      timeout fail with `fake provider did not complete the MCP handshake`) and return.
5. A reader goroutine consumes events for the whole instance lifetime and appends them to
   the instance record kept in `x.state` (most recent instance pointer updated at step 4b:
   N3). Classify each notification by `params.meta` keys: `intent` only = join menu;
   `intent`, `digest`, `channel_nonce` = instructions; `channel_nonce` only = live-session
   confirmation; anything else = unclassified (recorded, never bound).
6. First instructions notification (R2-8): validate before releasing anything -
   `intent` and `digest` are strings, `channel_nonce` matches `^[A-Za-z0-9_-]{16,128}$`,
   and `params.content` ends with
   `agent-bus governance acknowledge --conversation <C> --intent <intent> --digest <digest> --channel-nonce <nonce>`
   where `<C>` is the configured `args[2]`. Valid: fulfil all three promises, the nonce
   with `Secret: true`. Invalid or missing fields: fail all three promises with the
   value-free reason `instructions notification malformed`; the nonce is never bound.
   Later instructions notifications (for example after `attach_restart`) are recorded
   only.
7. If the instance ends (cleanup, exit) with promises unfulfilled, fail them with
   `no instructions notification` so a waiting substitution reports that instead of the
   generic timeout.
8. No error string, event log line or failure reason may contain notification content,
   configuration args or child output. Build reasons from fixed strings.

**Files**: `internal/contracttest/run/provider.go`.

**Validation**: provider_test.go cases listed in T023 and AC-3 to AC-7.

### Subtask T020: Executable identity check

**Purpose**: a wake configuration that points at another program must fail, so the
attach vectors cannot pass by running something other than the binary under test
(round-1 finding 9, round-2 R2-9).

**Steps**:
1. `checkWakeCommand(config) error` in `provider.go`: `command` must be absolute and
   `os.SameFile(stat(command), stat(x.cli))` must hold (follow symlinks with `os.Stat`;
   the CLI may write a symlinked path). Failure reason: `wake configuration command is not
   the CLI under test` (no path in the reason).
2. Call it every time a configuration is accepted: in each `fake_provider` start,
   including both `consent_pending` starts of `cl-install-conversation`
   (`vectors/cli-local.json` ~line 1006), before the provider is launched; and in every
   `attach_restart`, after re-reading the wake configuration file from disk and before the
   `restart` control message.
3. The provider runs `x.cli` (passed in the control message), never the configuration's
   `command`, so a file swapped after the check cannot run.

**Files**: `internal/contracttest/run/provider.go`.

**Validation**: AC-8 and AC-9 (wrong command in consented and in `consent_pending` mode;
wrong command introduced between start and `attach_restart`).

### Subtask T021: `fake_provider_assert`, `attach_restart`, `write_cli_state` `programs`

**Purpose**: the remaining provider actions the frozen vectors use.

**Steps**:
1. `fake_provider_assert` (most recent instance, N3; fail with `no fake provider started`
   if none). Each given argument is checked; all point-in-time (vectors place `wait`
   steps before them):
   - `mcp_initialized`: equals whether the current attach process completed the handshake;
   - `wake_config_args`: equals the recorded `config_read` args, and the configuration file
     re-validates against `urn:agent-bus:contract:local.wake-config:1`;
   - `notification_menu_choice`: some recorded join menu's `params.content` contains the
     exact command as a whole line (README N2: `menu.choice` is the OI-44 exemption; do not
     add any reserved-infix check here);
   - `notification_deliveries_include` / `_exclude`: some / no recorded notification lists
     the id in `params.meta.deliveries`.
   Reasons are fixed strings naming the argument, for example
   `fake_provider_assert: notification_menu_choice not found`.
2. `attach_restart` (`actor`, `down_seconds`): re-read and re-check the configuration
   (T020), send `restart` with the mode set by the last mode-only `fake_provider` (default
   the instance's mode), wait for `attach_exited` then `handshake_done` (or `config_read`
   in `consent_pending`), bounded by `down_seconds + 10 s`.
3. `write_cli_state` `programs` (`run/files.go`): when `programs` is `fake` or
   `logged_out`, set `client.json` `provider_program` to the `provider.program` path,
   materialise the program (T018) and write `provider-state.json` with `logged_out`
   accordingly. Lift the `programs` pending reason through WP01's step-aware `supported`
   hook for `write_cli_state`; if WP01 shipped no such hook, send WP01 a change request
   instead of editing `preflight.go`.

**Files**: `internal/contracttest/run/provider.go`, `internal/contracttest/run/files.go`.

**Validation**: AC-4, AC-5, AC-10, AC-11.

### Subtask T022: `read_attempt` `channel_nonce` and `channel_candidate_assert`

**Purpose**: the freeze-limit checks behind `rec-ack-nonce-lost`: the retained attempt
keeps the nonce, and the confirmation candidate is written by the replay, not by the
uncertain first attempt (round-1 finding 10, R2-10).

**Steps**:
1. `read_attempt` gains optional `channel_nonce`: the name of a variable. After the
   existing checks in `readAttempt` (files.go), compare the attempt record's
   `local.channel_nonce` with that variable's value; differ or null fails with
   `attempt channel nonce differs`. Never put either value in the reason. Change
   `readAttempt` to take the raw args (files.go is WP04's); if the call site in
   `harness.go` must change, use WP01's registry to replace the handler from
   `provider.go`, or send WP01 a one-line change request.
2. New action `channel_candidate_assert` (`actor`, `conversation`, and exactly one of
   `nonce` (variable name) or `absent: true`), registered in `provider.go`:
   - file: `filepath.Join(<actor state dir>, "agent-bus", "channel", <conversation>+".nonce")`
     (surfaces.md ~line 1240: `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce`); reject a
     `conversation` that is not a single local path element;
   - `absent: true`: the file must not exist (`candidate file present` otherwise);
   - `nonce`: the file must exist, its content with one trailing newline trimmed must
     equal the variable's value (`channel candidate nonce differs`), and its mode must be
     owner-only (`perm & 0o077 == 0`, `channel candidate file is not owner-only`);
   - `supported`: the `nonce` form reports `os:windows` on Windows (mode check, as other
     file-mode steps today); the `absent` form is supported everywhere.
3. Schema (`docs/design/slice-1-contracts/schemas/vector.schema.json`), the only edit
   in that file:
   - add `channel_candidate_assert` to the harness `action` enum (next to `read_attempt`);
   - add an `allOf` entry for `read_attempt`: properties `actor` (string), `into`
     (string), `expect_state` (string), `channel_nonce` (string, description "Variable
     whose value must equal the attempt record's local.channel_nonce");
     `additionalProperties: false`; required `actor`, `into`;
   - add an `allOf` entry for `channel_candidate_assert`: `actor` (string), `conversation`
     (`$ref` `urn:agent-bus:contract:common:1#/$defs/conversation_ref`), `nonce`
     (string), `absent` (`const: true`); `additionalProperties: false`; required `actor`,
     `conversation`; `oneOf` of required `nonce` / required `absent`.
   Then run offline validation: every frozen `read_attempt` use (actor, into,
   expect_state only) must still validate.
4. Wire the two checks into frozen vector `rec-ack-nonce-lost` in
   `docs/design/slice-1-contracts/vectors/cli-recovery.json` (lead approval, 2026-11-29:
   "rec-ack-nonce-lost change approved: they only tighten what the vector checks"). This is
   the only vector in that file WP04 may touch, and only these three edits:
   - step 5 (`read_attempt`, `into: ackatt`, `expect_state: unknown`): add
     `"channel_nonce": "worker3.channel_proof"` (the variable step 4 substitutes into
     `--channel-nonce`);
   - a new step immediately after it, i.e. immediately before the replay (`ack-replay`):
     `{"harness": {"action": "channel_candidate_assert", "args": {"actor": "worker3",
     "conversation": "example-conv-worker3", "absent": true}}, "note": "No candidate file
     exists before the replay; the uncertain first attempt must not write it."}`;
   - a new step immediately after the replay: `{"harness": {"action":
     "channel_candidate_assert", "args": {"actor": "worker3", "conversation":
     "example-conv-worker3", "nonce": "worker3.channel_proof"}}, "note": "The replay
     writes the owner-only candidate holding the retained nonce."}`.
   Keep step labels, ids, `cites` and the `contract-tests.md` row unchanged (the
   `stderr_assert` steps refer to labels, so the inserted steps do not shift them). Record
   it in the PR as a contract change with the reason "freeze harness limits: retained-nonce
   comparison and confirmation-file inspection; lead approval, 2026-11-29".

**Files**: `internal/contracttest/run/files.go`, `internal/contracttest/run/provider.go`,
`docs/design/slice-1-contracts/schemas/vector.schema.json`,
`docs/design/slice-1-contracts/vectors/cli-recovery.json` (`rec-ack-nonce-lost` only).

**Validation**: AC-12 to AC-15, AC-20; `go run ./cmd/contract-test validate docs/design/slice-1-contracts` exits 0.

### Subtask T023: `testdata/providerpkg` and self-tests

**Purpose**: prove every new action on synthetic vectors with paired positive and
negative controls, since the frozen vectors that use them also need parts this WP does
not own.

**Steps**:
1. `internal/contracttest/run/testdata/providerpkg/pkg/`: a loadable vector package
   (`catalogue.json`, `contract-tests.md`, `vectors/provider.json`, `schemas/`), shaped like
   `run/testdata/pkg`. Copy the schemas it needs (`common`, `local/wake-config`,
   `local/attempt`, `local/client-config`, `local/bearer-store`) unmodified from the
   frozen package. Root-free vectors only (no server needed).
2. `internal/contracttest/run/testdata/providerpkg/cli/main.go`: a test-only CLI double
   named `agent-bus` when built, driven by a behaviour file the vector writes with
   `write_file` into the actor's home:
   - `install configure --wake-config F [--command P]`: write a valid wake configuration
     with `command` = its own absolute path (or `P`), `args` = `attach --conversation C`;
   - `attach --conversation C`: an MCP server on stdio; answers `initialize`, then sends
     the scripted notifications (join menu with a choice command, instructions built from
     scripted intent/digest/nonce, optional malformed instructions, optional deliveries);
   - `governance acknowledge ... --channel-nonce N`: write the attempt record
     (`state: unknown`, `local.channel_nonce` N, schema-valid) and exit 3;
     `governance acknowledge --attempt A`: write the candidate file owner-only and exit 0;
     behaviour `early-candidate`: write the candidate on the first call and skip the write
     on the replay (R2-10 control).
3. `run/provider_test.go` builds the CLI double and the contract-test binary into
   `t.TempDir()`, sets `providerLauncher`, and runs vectors by id with `Run(...,
   Options{CLI: double, Only: ...})`, grading outcomes and exact reasons by id.
4. Preflight case: `TestProviderPreflight` runs `Preflight` over the frozen package
   (`load.Load("../../../docs/design/slice-1-contracts")`) in Managed/linux and asserts no
   vector reports `harness:fake_provider`, `harness:fake_provider_assert`,
   `harness:attach_restart` or `harness:channel_candidate_assert`, and that the step
   `{"harness":{"action":"channel_candidate_assert","args":{"nonce":"n"}}}` reports
   `os:windows` for goos `windows` while the `absent` form reports `""`.

**Files**: `internal/contracttest/run/testdata/providerpkg/**`,
`internal/contracttest/run/provider_test.go`.

**Validation**: every AC below names its test; run the provider tests 3 times
(`go test ./internal/contracttest/run -run Provider -count=3`).

## Acceptance criteria

Unless stated, tests live in `internal/contracttest/run/provider_test.go`, run on Linux,
and grade the `Report` by vector id.

- AC-1 `TestHiddenProviderEntry`: the built contract-test binary linked as `provider`
  prints the state file's version (`0.9.0`) for `--version` and exits 0; with no state file
  it prints `1.0.0`; under its own name with no args it exits 2 with the existing usage
  line (no provider entry listed).
- AC-2 `TestProviderVersionThroughCLI`: a vector runs mode-only `fake_provider
  {"version":"0.9.0"}` and then a CLI double step that runs `<provider.program> --version`
  and echoes it; the vector `passed` with body `0.9.0`; the same vector expecting `1.0.0`
  `failed`.
- AC-3 `TestFakeProviderConsented`: `fake_provider` (consented) then
  `fake_provider_assert {"mcp_initialized":true,"wake_config_args":[...]}` then a CLI step
  substituting `<into>.intent`, `<into>.digest`, `<into>.nonce` -> `passed`. Control: the
  same vector with a wrong conversation in `wake_config_args` -> `failed`, reason contains
  `wake_config_args`.
- AC-4 `TestFakeProviderMissingMenuCommand` (FR-004): `fake_provider_assert
  {"notification_menu_choice": "<command the double never sent>"}` -> `failed`, reason
  `.../fake_provider_assert: notification_menu_choice not found`; the sent command ->
  `passed`.
- AC-5 `TestFakeProviderAssertMostRecent` (FR-016, N3): two `fake_provider` starts with
  different conversations (`p1`, `p2`), then `fake_provider_assert` with `p2`'s args ->
  `passed`; with `p1`'s args -> `failed`.
- AC-6 `TestFakeProviderDeclined`: `declined` mode with a double that sends instructions:
  `mcp_initialized: true` passes and `notification_deliveries_include` of a sent delivery
  -> `failed` (notifications discarded).
- AC-7 `TestFakeProviderWrongNonce`: a CLI step substituting `<into>.nonce` into an
  acknowledge whose double checks a fixed expected nonce -> `passed` when the double sends
  that nonce, `failed` when the vector uses a different variable.
- AC-8 `TestConsentPendingReturnsAtConfiguration` (post-plan round 2, lead ruling
  2026-11-29: item 8): with `channel: consent_pending` the `fake_provider` step returns
  within 2 s of the `config_read` event although the double's `attach` is never started
  (the double records starts in a file; the file is absent), `<into>.conv` is bound, and a
  following `fake_provider_assert {"wake_config_args": [...]}` -> `passed`. Mirrors the
  early assertion in `vectors/cli-local.json` (~line 1006) and the README modes row
  (~line 243).
- AC-9 `TestModeOnlySetupReturnsImmediately` (post-plan round 2, lead ruling 2026-11-29:
  item 8): a mode-only `fake_provider {"channel":"declined"}` step completes in under
  500 ms, starts no process (no provider instance recorded), and the next
  `attach_restart` uses `declined` (AC-6 behaviour after the restart).
- AC-10 `TestInstructionsValidatedBeforeNonce` (post-plan round 2, lead ruling
  2026-11-29: item 8): the double sends an instructions notification whose content does
  not end with the acknowledgement command (and, second case, one missing `digest`); the
  next step substituting `<into>.nonce` -> `failed` with reason containing
  `instructions notification malformed`; the variables `<into>.nonce`, `<into>.intent`,
  `<into>.digest` are never bound (lookup fails). The handshake assertion that the
  frozen `vectors/cli-attach.json` makes right after `fake_provider` (~line 4387) still
  passes in this vector.
- AC-11 `TestWakeCommandIdentity` (post-plan round 2, lead ruling 2026-11-29: item 9):
  three controls, each `failed` with reason containing `wake configuration command is not
  the CLI under test`: (a) consented start with `install configure --command <other
  file>`; (b) `consent_pending` start with the same wrong command (as in
  `vectors/cli-local.json` ~line 1006), failing at the `fake_provider` step pointer;
  (c) a correct start, then a `write_file` that rewrites the wake configuration with a
  wrong command, then `attach_restart` -> fails at the `attach_restart` step pointer. The
  correct-command versions of (a) and (b) -> `passed`.
- AC-12 `TestAttachRestart`: `attach_restart {"down_seconds":0}` -> the double's start log
  shows two attach processes, the first exited before the second started, and
  `fake_provider_assert {"mcp_initialized":true}` after it -> `passed`.
- AC-13 `TestReadAttemptChannelNonce`: `read_attempt` with `channel_nonce` naming the
  variable the acknowledge used -> `passed`; naming a variable with another value ->
  `failed`, reason `.../read_attempt: attempt channel nonce differs`.
- AC-14 `TestChannelCandidateReplayOrder` (post-plan round 2, lead ruling 2026-11-29:
  item 10): sequence first acknowledge (exit 3), `read_attempt`,
  `channel_candidate_assert {"absent":true}`, replay, `channel_candidate_assert
  {"nonce": ...}` -> `passed` (file present, expected nonce, mode 0600). Control with the
  double's `early-candidate` behaviour (candidate written during the uncertain first
  attempt, replay skips the write) -> `failed` at the `absent` step pointer with reason
  `candidate file present`. Cites the candidate write rule, `surfaces.md` ~line 1240.
- AC-15 `TestChannelCandidateNegative`: missing candidate file with the `nonce` form ->
  `failed` (`channel candidate file missing`); wrong nonce -> `failed`
  (`channel candidate nonce differs`); file mode 0644 -> `failed`
  (`channel candidate file is not owner-only`).
- AC-16 `TestProviderSentinelNonce` (NFR-002): the double sends sentinel nonce
  `SENTINELnonce0123456789` in (a) a valid instructions notification followed by a
  deliberately failing `fake_provider_assert`, and (b) a malformed instructions
  notification (failure before binding). For both, the built contract-test binary is run
  as `contract-test run --cli <double> --only <id> <providerpkg>` with and without
  `--json`; neither stdout nor stderr contains the sentinel, and the vector is `failed`.
- AC-17 `TestProviderPreflight`: as in T023 step 4 (exact reasons asserted).
- AC-18 Process cleanup: after each of AC-3 and AC-11(a) the provider and attach
  processes recorded by the double (pid file) are gone within 5 s of `Run` returning
  (checked with `os.FindProcess` plus signal 0 on Linux).
- AC-19 `go run ./cmd/contract-test validate docs/design/slice-1-contracts` exits 0 with
  the schema change, and a temp copy of the package with a `channel_candidate_assert`
  step carrying both `nonce` and `absent` yields exactly one validation finding.
- AC-20 `rec-ack-nonce-lost` wiring (lead approval, 2026-11-29): `git diff` of
  `vectors/cli-recovery.json` touches only that vector and shows exactly the three T022
  step-4 edits (`read_attempt` gains `channel_nonce: worker3.channel_proof`; a
  `channel_candidate_assert` with `absent: true` immediately before the replay; a
  `channel_candidate_assert` with `nonce: worker3.channel_proof` immediately after it);
  offline validation exits 0; the vector's id, labels, `cites` and its `contract-tests.md`
  row are unchanged. A test (`TestRecAckNonceLostWiring`) loads the frozen package and
  asserts those three steps are present in that order. Behaviour is proven by the
  providerpkg controls: wrong nonce value (AC-13, AC-15), missing candidate file (AC-15),
  candidate present before replay and owner-only mode (AC-14, AC-15). The frozen vector
  itself is graded by WP10 / the mission-A run, since it needs `team_cli` setup.

## Notes

- E1 note (orchestrator, 2026-11-29): WP10 measures the whole self-test budget (NFR-001); build each test binary once per package (TestMain or `sync.Once`), never per test.
- `vectors/cli-recovery.json`: WP04 edits `rec-ack-nonce-lost` only, with the three edits
  in T022 step 4 (lead approval, 2026-11-29: "rec-ack-nonce-lost change approved: they
  only tighten what the vector checks"). Amended after finalize on 2026-11-29; this
  replaces the earlier note that the vector was out of bounds. No other vector in that
  file, and no other vector file, is edited.
- Coordination with WP08: the plan text gives `channel_candidate_assert` as `actor`,
  `conversation`, `nonce`. R2-10 needs an absence assertion, so the schema adds optional
  `absent: true` (exactly one of `nonce` or `absent`). Send WP08 a change request so its
  README row lists `absent`; the mission does not merge until the README rows and this
  schema match.
- R2-15 (post-plan round 2, lead ruling 2026-11-29: item 15, note): slice 1 supports
  Linux only. Provider self-tests build and inject the real contract-test binary (never
  `os.Executable()` of the test binary) and skip on other hosts; the unit tests in
  `internal/contracttest/fakeprovider` run everywhere.
- `logged_out` is required by FR-004 but no frozen vector uses it and surfaces.md defines
  no probe command; T016 step 4 is the minimal interpretation. Record it in the PR.
- No fake terminal, no `on_launch`: out of scope (plan, "Out of scope as before").
- The notification event stream carries nonce values in memory and over a pipe only;
  nothing is written to disk by the harness beyond what the CLI itself writes.

## Definition of Done

- `go vet ./...` and `go test ./...` pass.
- Offline validation of both packages exits 0:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and
  `go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`.
- `go run ./cmd/hygiene` passes.
- The negative self-tests are shown failing against a wrong target with output quoted in
  the review evidence: at least AC-4 (missing menu command), AC-11(b) (wrong command in
  `consent_pending`) and AC-14 (early candidate), each with the exact failure reason.
- Provider self-tests run 3 times for flakiness
  (`go test ./internal/contracttest/run -run 'Provider|FakeProvider|Channel|Wake|Attach|Consent|Instructions|ModeOnly|ReadAttempt' -count=3`).
- All acceptance criteria AC-1 to AC-19 met; WP04's non-test line count reported in the PR
  (NFR-004 budget is mission-wide).
- Each subtask recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`
  (event-sourced, no checkboxes).

## Risks

- Event ordering: notifications can arrive before `fake_provider` returns. The reader
  goroutine records from the first line and promises cover the gap; never poll files or
  sleep to wait for an event.
- Process leaks (NFR-003): the provider and attach must die on success, failure and
  cancellation. Tie the provider to the per-vector context and `x.cleanup`; set
  `WaitDelay`; AC-18 checks it here and WP10 checks it across parts.
- Secret leaks (NFR-002): JSON decoding errors from `encoding/json` can quote input;
  never wrap them into reasons. Use fixed strings everywhere in `provider.go`.
- Hard link versus copy: `os.Link` fails across file systems; the copy fallback must keep
  mode 0700 and must complete before the CLI can run `--version`.
- WP01 API drift: the registry, promise and cleanup names in this prompt are from the
  plan; use what WP01 shipped and say so in the PR if they differ.
- Size: this is the largest part. Keep the program to MCP startup and the three events;
  do not model provider features no vector observes.

## Reviewer Guidance

Reviewer is Claude Sonnet. Lean rule: findings are blockers only if likely in normal use
or a data, secret or security failure; a false green counts as likely in normal use. Two
rounds per checkpoint.

Check in particular:
- Every positive control has a failing twin that fails for the stated reason at the
  stated step pointer (AC-4, AC-5, AC-8 to AC-15); a check that passes against a broken
  double is a false green.
- The identity check runs at every configuration acceptance, including both
  `consent_pending` starts and every `attach_restart`, and the provider runs `x.cli`
  rather than the configured `command`.
- The nonce is bound secret, only after the instructions text is validated, and no
  reason, report or stderr line can carry it (AC-16 covers text and JSON).
- `vector.schema.json` changes are limited to the enum entry and the two `allOf` entries;
  the only other file under `docs/design/slice-1-contracts` touched is
  `vectors/cli-recovery.json`, for `rec-ack-nonce-lost` only (lead approval, 2026-11-29).
- No edits to WP01-owned files (`harness.go`, `preflight.go`, `run.go`, `env.go`,
  `selftest_test.go`) and no second `TestMain`.
