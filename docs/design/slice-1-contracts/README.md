# Slice-1 contract package

**Status:** contract package for slice 1 (the walking skeleton). Design artifact,
not production code. **Version:** 1 (every schema `$id` ends in `:1`), round 2.
**Date:** 2026-11-28. **Author:** Claude Opus 5.5 (architect role).

This package is self-contained. A test author needs only the files in this
directory to write black-box tests for slice 1: this README (layout, harness,
vector format, matching rules), [surfaces.md](surfaces.md) (every operation's
behaviour, check order and CLI syntax, the wake channel, and the stored-record
layout), [catalogue.json](catalogue.json) (the codes slice 1 emits), the
schemas, the vectors and [contract-tests.md](contract-tests.md) (one test per
vector). The design documents one level up explain *why*; nothing here
requires reading them.

## Contents

1. [Layout](#layout)
2. [What a test runs against](#what-a-test-runs-against)
3. [The harness](#the-harness)
4. [Vector files](#vector-files)
5. [Running a step](#running-a-step)
6. [Matching an expectation](#matching-an-expectation)
7. [Harness actions](#harness-actions)
8. [Timing](#timing)
9. [Offline validation](#offline-validation)
10. [Coverage rules](#coverage-rules)
11. [Citation tags](#citation-tags)

## Layout

| Path | Holds |
|---|---|
| `catalogue.json` | The 40 catalogue codes slice 1 can emit (status, exit, HTTP status, retry, fixed message, fixed next-step text, owner) and the 5 warning codes with their fixed messages. A subset of the contract standard's 59-code catalogue. |
| `surfaces.md` | Transport, authentication, the check order, every operation's rules, the CLI, the wake channel (`agent-bus attach`), the terminal backend, local files and the stored-record layout. |
| `contract-tests.md` | Hand-maintained index: one black-box test per vector, with the codes it asserts; a script test checks it lists every vector once. |
| `schemas/common.schema.json` | Shared definitions (`urn:agent-bus:contract:common:1`). |
| `schemas/envelope.schema.json` | The one result envelope (`urn:agent-bus:contract:envelope:1`). It binds each code to its catalogue status, message and next-step text. |
| `schemas/http/<operation>.request.schema.json` | Request body (POST) or query object (GET) of each of the 35 server operations. |
| `schemas/http/<operation>.response.schema.json` | The envelope each server operation returns, success and refusal; `http.unresolved` covers unknown routes. |
| `schemas/http/error.schema.json` | Any non-2xx body. |
| `schemas/cli/<operation>.response.schema.json` | What the CLI writes to stdout under `--json` for each CLI command: the server operation's envelope plus the client-side codes and the local `--discard` result; and the local operations `controller.configure`, `controller.run`, `install.configure`, `cli.unresolved`. Operations with no CLI command have no CLI schema. |
| `schemas/events/alert.schema.json` | The alert event, carried as the `alert` member of a message of kind `alert`. |
| `schemas/inputs/governance-export.schema.json` | The governance source export that `governance plan` and `governance publish` take. |
| `schemas/store/<bucket>-<family>.schema.json` | Every stored record family of slice 1 (28 families). |
| `schemas/local/*.schema.json` | Machine files: client configuration, bearer store, attempt record, the bus root's endpoint file, the per-conversation wake configuration. |
| `schemas/vector.schema.json` | The format of every file under `vectors/`. |
| `vectors/fixtures/*.json` | Five setups the vectors start from. |
| `vectors/*.json` | 22 suites, 214 vectors (counted from the files, WP18 round 2). |

## What a test runs against

- **One binary**, `agent-bus`, built for the platform under test. It runs as the
  server (`agent-bus controller run`), as the CLI, and as the per-conversation
  wake channel (`agent-bus attach`, started by the fake provider in the
  `cli-start` vectors). Elsewhere the harness sends the wake channel's HTTP
  writes itself, exactly as the wake channel would.
- **A fresh bus root** per vector, configured by the `root` fixture. Nothing is
  shared between vectors.
- **One temporary home per actor.** Actors are `operator`, `lead`, `worker`,
  `reviewer`, `worker2`, `worker3`, `worker4`, `lead2`. Each CLI invocation runs
  with `HOME`, `XDG_CONFIG_HOME` and `XDG_STATE_HOME` set to that actor's own
  directories, an otherwise empty environment except `PATH`, and every
  `AGENT_BUS_*` variable removed. Each actor stands for its own machine.
- **The origin** is `https://bus.example.test:8443` in every vector. The
  server's certificate is for `bus.example.test`; clients dial the configured
  `connect` address and verify the name and the pinned trust root. No DNS entry
  is needed.
- **Platform.** Linux, with the slice's one supported pair: the Claude Code
  provider adapter with the terminal backend. File modes are POSIX modes.

### Launch host prerequisites (WP18 FR-02)

The vectors stand in for the seat machine's accounts with the fake account
switch, so they need none of the following. A real `agent-bus start` (and
slice 1's live check, slice plan done criterion 5) needs all four on the seat
machine, and creating them is a host decision for the program owner, outside
the product ([surfaces.md, `agent-bus start`](surfaces.md#cli)):

1. **A launch account**, `<launch_account>`: a second OS account, distinct
   from the operator's, with its own home and `$XDG_CONFIG_HOME`, and
   `agent-bus` on its `PATH`.
2. **A non-prompting account switch**: for the default `sudo`, a sudoers
   rule letting the operator's account run, as `<launch_account>` and with no
   password, one command only: `agent-bus launch-child`. Its modes are the
   dispatch, `--check`, `--probe` (the terminal's `has-session`), `--attach`
   (the operator reaches the provider's consent prompt) and `--sign-in` (the
   operator signs the provider in as the launch account).
3. **A provider login for the launch account**: the provider signed in once
   as `<launch_account>`; the operator's own login does not carry over.
4. **A usable workspace**: the seat's `workspace` is a directory
   `<launch_account>` can enter, read and write.

`agent-bus start` checks all four before it reserves anything
(`launch-child --check`, which also runs the probe once as the launch
account) and refuses with three distinct codes: `prerequisite_missing`
for something to install (`data.program` `account_switch` or `terminal` or
`provider`, including a terminal that cannot answer its probe),
`choice_required` for the operator to sign the provider in as the launch
account (`launch-child --sign-in`), and `unsafe_location` (`data.role`
`workspace`) for a path to repair. A seat with no workspace gets the
workspace `choice_required` without any probe, and a failed seat lookup is
written as a `seat.start` result. Vectors `start-no-multiplexer`,
`start-probe-denied`, `start-provider-logged-out`, `start-workspace-unusable`,
`start-workspace-unset` and `start-unknown-seat`.

## The harness

The harness is the test program, not part of the product. It provides:

| Part | Behaviour |
|---|---|
| **HTTP client** | Sends HTTP steps to the server's listen address with TLS verified against the bus root's trust root, `Host: bus.example.test:8443`, `Content-Type: application/json` on POST, and `Authorization: Bearer <secret>` when the step names a bearer. It never follows redirects. |
| **Relay** | A TLS relay on `relay.connect` presenting the server's own certificate and key from the bus root, forwarding to the server. Every actor's CLI configuration points `connect` at it. Its fault modes are set by `relay`. It counts the HTTP requests it decoded since the last `relay_reset_count`. |
| **Heartbeats** | Background loops started by `heartbeat`. Each round, as the actor's current session: `session refresh` with no presence and a fresh Idempotency-Key (when `refresh`), and `observation report` of `wake_readiness` with the stated value, a fresh observation id, `observed_at` from the harness clock and `interval_seconds` 2, sent **without** an Idempotency-Key (when `readiness` is not null); and `message read` with `wait_seconds` 0 and no Idempotency-Key (when `read`), standing for a conversation's own reads. Failures are ignored. `heartbeat_stop` returns only after any in-flight call has finished. |
| **Harness clock** | Every time the harness produces (`set_time`, heartbeat `observed_at`) is UTC with millisecond precision and strictly later than every time it produced before in the same vector. |
| **Fake account switch** | The executable the operator's configuration names as `account_switch_program` (`write_cli_state` with `programs: "fake"`). Invoked as `-n -u <account> -- <command...>` (a dispatch, a probe, or `launch-child --check`), it runs the command with the environment of the actor whose account `<account>` names (`example-account-<actor>`: that actor's `HOME`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME` and `PATH`, nothing else), passing stdin through; any other account exits 1. It is the only place the harness changes accounts, so the boundary a vector exercises is the product's. |
| **Fake terminal program** | An executable each actor's configuration names as `terminal_program` (`write_cli_state` with `programs: "fake"`). It records every argv and the account it ran as, and implements `new-session` and `has-session` as surfaces.md, Terminal backend, describes. `new-session` runs the provider command detached, with the environment it was itself started with (the launch account's, through the account switch) plus the `-e` variables, and exits 0; in mode `hold` it waits for `fake_terminal_release` before starting the provider and exiting. It counts the backend sessions it created. |
| **Fake provider program** | The executable named as `provider_program` (variable `provider.program`). It answers the Claude Code adapter's login probe (surfaces.md, `agent-bus start`; its exact argv is pinned with OI-59) with exit 0, signed in, unless its actor was written with `programs: "logged_out"`, when it exits 1. Started with `--session-id <conversation ref> --mcp-config <file> --dangerously-load-development-channels server:agent-bus`, it reads the file, starts the command and args it names (the `agent-bus attach` process) on its own stdio, sends MCP `initialize` (protocol `2025-06-18`) and `notifications/initialized`, records every notification it receives, reports its launch id and conversation reference to the harness, and, when its first `notifications/claude/channel` notification arrives (the instructions; see surfaces.md, the wake channel), binds `<into>.intent`, `<into>.digest` and `<into>.nonce` from its `params.meta`, checks that its `params.content` ends with exactly the acknowledge command those values and the conversation make, and lets the harness run `on_launch` (with the launched provider's `-e` variables, including `AGENT_BUS_LAUNCH_PROOF_FILE`, in the environment of its CLI steps, as the conversation's own commands would have them), and runs until the vector ends. |
| **Provider double** | An external-handover provider stand-in for `provider_handover`: it applies an effect the first time it receives an effect key and reports `duplicate` for that key afterwards. It counts effects per key. |
| **Proxy** | An HTTP CONNECT proxy started by `proxy_start` that counts connections. |
| **Store access** | With the server stopped, the harness opens `<root>/store.db` (bbolt; see surfaces.md, Stored records) to read records for `store` steps and write records for `store_write` steps. |

### Variables

Steps refer to run-time values (identifiers the server mints, secrets, paths,
times) through **variables** such as `worker.session` or `m.q`.

| Source | Names | Value |
|---|---|---|
| Harness-provided before the first step | `root` (bus root path, not yet created), `server.listen` (`localhost:<free port>`), `other.listen` (another free port), `relay.connect` (`localhost:<relay port>`), `missing.root` (a path that does not exist), `loose.root`, `closed.addr` (`localhost:<a port nothing listens on>`), `workspace.dir` (an existing absolute directory, the approved workspace), `provider.program` (the fake provider's absolute path), `worker.keyfile`, `worker.keyfile2`, `worker4.regfile` (paths for `write_file`) | as stated |
| Secrets | any name ending in `bearer` or `proof`, optionally followed by digits (`lead.session_bearer`, `worker.session_bearer3`, `launch.1.proof`) | generated on first use: 32 random bytes, base64url without padding. Never printed. A `<launch>.proof` variable is the launch proof the harness sends for that launch on `seat.start` (as its SHA-256) and `session.join`; the CLI generates its own. |
| Derived | `sha256:<secret>` in a `subst` value | the lowercase hex SHA-256 of the secret's UTF-8 bytes |
| Minted | any name starting with `o.` | generated on first use: a fresh observation id, `o-` plus 26 characters from `0-9a-z` |
| Bound | `bind` in an expectation; `into` in a harness action | taken from the actual output. `on_launch` binds `<into>` (the launch id), `<into>.conv` (the conversation reference) and, from the first channel notification, `<into>.intent`, `<into>.digest` and `<into>.nonce`. |

Inside a vector file a variable's position holds a schema-valid
**placeholder** (for example `s-example0000000000000000004`, a 64-digit hex
string starting with 56 zeros, `2000-01-01T00:00:00.000Z`, `/example/path`, or
`00000000-0000-4000-8000-000000000012` for a conversation reference). The
runner never compares or sends a placeholder: it replaces it as `subst`,
`vars`, `templates`, `differs`, `bind` and `ignore` direct.

## Vector files

Every file under `vectors/` validates against `urn:agent-bus:contract:vector:1`.

- **Fixture file** (`vectors/fixtures/<id>.json`): `fixture`, `title`,
  `extends` (run first, or null) and `steps`. Fixture steps carry
  expectations, so a fixture is also a test.
- **Suite file** (`vectors/<suite>.json`): `suite`, `title`, `surface`,
  `setup` (the fixture every vector starts from) and `vectors`. A vector has
  `id`, `title`, `cites`, `steps`, and optionally `setup`, `ci` (`false` for a
  fault rehearsal) and `note`.
- **Steps** are one of `http`, `cli`, `harness`, `store`, `store_write`. Any
  step may carry `subst` and `note`.

| Fixture | Extends | After it |
|---|---|---|
| `root` | none | Bus root configured, server running, operator CLI configured; `operator.bearer`, `operator.id`, `trust_root_file`, `operator_bearer_file`, `endpoint_file` bound. |
| `project` | `root` | A registration key (`reg.bearer`, max 10); agents `lead`, `worker`, `reviewer` registered (`<actor>.agent`, `<actor>.base`, `<actor>.base_bearer`); `example-project` created and its policy published at revision 1 (`project_digest`, `lead.digest`, `reviewer.digest`, `worker.digest`). Roles: `lead` (limit 1, capacity 0, needs approval; grants `send`, `respond`, `assign`, `roster`, `remove`, `reconcile`, `observe`), `reviewer` (limit 1, capacity 0, **no grants**), `worker` (limit 3, capacity 2; grants `send`, `respond`, `work`, `observe`, `wake`, `reconcile`). |
| `team` | `project` | `lead`, `worker`, `reviewer` joined (`<actor>.session`, `<actor>.session_bearer`, `<actor>.intent`); first readiness report for `worker`; heartbeats: `worker` with readiness `ready`, `reviewer` refresh only, and `lead` **reads only** (WP18 FR-01: an interactively joined slice-1 lead has no wake channel, so it reports no readiness and stays live through its own reads, as the product does). |
| `team_cli` | `team` | CLI state (client configuration and bearer store) for `lead`, `worker`, `reviewer`. |
| `seated` | `team` | Seat `example-seat` (role `worker`, machine `example-machine-worker2`, workspace `workspace.dir`) started (`launch.1`, `launch.1.conv`); `worker2` joined through the launch; the seat is `ready`; `worker2` heartbeats with readiness. |

Conversation references are `example-conv-<actor>`, except launched
conversations, whose reference the server mints. Machines are
`example-machine-<actor>`; the model is `example-model`.

## Running a step

1. **Substitute.** For each `subst` entry, a JSON pointer into the step (for
   example `/http/body/to/0`, `/cli/argv/5`, `/harness/args/path`) is replaced
   by the variable's value; `sha256:<secret>` substitutes its SHA-256;
   `template:<text>` substitutes the text with each `{name}` replaced. A
   variable bound from an integer substitutes as an integer.
2. **Act.**
   - `http`: send `method` to `path` with `query` (URL query parameters in the
     order given; an array value repeats the parameter), `body` (any valid
     JSON serialisation) or `body_text` (byte for byte), `headers`, and
     `Idempotency-Key` when `idempotency_key` is not null. `auth`:
     `{"bearer": <variable>}`, `{"literal": <text>}`, or `null` for none.
     `pad_to_bytes`: add a member `padding` of `x` characters so the body is
     exactly that many bytes.
   - `cli`: run `argv` as the actor, with `stdin_text` then end of file, or
     with stdin held open (`stdin_hold`), plus `env`. `signal` sends the named
     signal `after_seconds` after start, or, with `on: "relay_reply"`, once the
     relay holds the server's complete reply to that CLI's request.
     `stdout_closed` runs the process with stdout closed.
   - `harness`: perform the [action](#harness-actions).
   - `store`: with the server stopped, read the family.
   - `store_write`: with the server stopped, write `record` (as RFC 8785 JSON)
     or `raw_text` (bytes as given) under `key` in bucket `bucket`, nested
     bucket `family`, replacing any value. `schema_valid: false` marks a record
     that deliberately fails its schema.
3. **Check** the [expectation](#matching-an-expectation). A failed expectation
   fails the vector; later steps do not run.

## Matching an expectation

**HTTP steps.** `expect.status` is the HTTP status. `expect.headers` lists
headers that must be present with exactly that value, except `*` (present)
and `=retry_after_seconds` (equal to the body's `retry_after_seconds`).
`Content-Type: application/json` is required on every response and is not
repeated. `elapsed_min_seconds`: the response arrived no sooner than that.

**CLI steps.** `expect.exit` is the exit code. stdout must hold exactly one
JSON document and one newline, compared with `expect.body`. stderr is never
compared, except `stderr_not_contains`. `{"killed": true}` expects the process
to have been ended by its `signal`. `{"exit": 1, "stdout_closed": true}`
expects exit 1 and nothing else.

**Body comparison.** The actual document must equal `expect.body` exactly (the
same members at every level, no extra members, the same array lengths and
order, the same values), after these rules, in this order:

1. `bind` (pointer to variable): the actual value is stored, not compared.
2. `ignore` (pointers): the actual subtree is not compared; it must exist.
3. `vars` (pointer to variable): the actual value equals the variable's.
4. `templates` (pointer to text): the actual string equals the text with each
   `{name}` replaced.
5. `differs` (pointer to variable): the actual value differs from the
   variable's (the same pointer is also bound).

Every expected and actual body validates against the schema named in
`expect.schema`.

**Store steps.** Select the records of `bucket`/`family` whose decoded value
matches every `where` entry (a JSON pointer and its value) and whose key
matches `key_parts` (`null` matches any part). Exactly `count` records must
match, compared with `records` in key order by the body rules. Every record
must validate against its family schema.

**Background steps.** Steps run by `background`, `schedule` and `on_launch`
are checked like any other step when they finish; a failure there fails the
vector. `join_background` waits for a background group to finish.

## Harness actions

| Action | Arguments | Effect |
|---|---|---|
| `server_start` | none | Run `agent-bus controller run --root <root> --json` in the background as the operator and wait until `GET /v1/health/ready` answers `ok` (at most 10 s). |
| `server_stop` | none | Send SIGTERM to the server and wait for it to exit. |
| `server_restart_after` | `seconds` | In the background: after that many seconds, stop the server and start it again at once. |
| `wait_ready` | none | Wait until `GET /v1/health/ready` answers `ok`. |
| `wait` | `seconds` | Sleep. |
| `read_file` | `path`, `into` | Bind the file's content, without a trailing newline. |
| `write_file` | `path`, `content`, `mode` | Create the file with that content and POSIX mode. |
| `make_dir` | `path`, `mode` | Create the directory with that mode. |
| `loosen_config_dir` | `actor`, `mode` | chmod the actor's `$XDG_CONFIG_HOME/agent-bus`. |
| `heartbeat` | `actor`, `refresh`, `readiness`, `every_seconds`, optional `read` (default false) | Start (or replace) the actor's heartbeat. |
| `heartbeat_stop` | `actor` | Stop it, after any in-flight call. |
| `set_time` | `into`, `offset_seconds` | Bind the harness clock plus the offset (RFC 3339, three fractional digits, `Z`). With offset 0 the value is strictly later than any earlier harness time. |
| `relay` | `mode`, `match` (`method`, `path`, optional `idempotency_key`: `present`), `times`, mode arguments | Arm the relay for the next `times` matching requests: `drop_reply` (forward; close the client connection when the server's reply arrives, without sending it); `respond` (do not forward; send `response`); `forward_then_respond` (forward, discard the reply, send `response`); `hold_then_drop` (accept, do not forward, close after `release_after_seconds`); `hold_reply` (forward; hold the reply until the client goes away). `response`: `status`, optional `headers`, and `body`, `body_text` or `body_bytes` (that many `x`). Unmatched requests pass through. |
| `relay_reset_count` / `relay_assert` | — / `requests` | Reset, or assert, the relay's request count. |
| `proxy_start` / `proxy_assert` | `into` / `connections` | Start the proxy and bind its URL; assert its connection count. |
| `replace_trust_root` | `actor` | Replace the actor's trust-root file with an unrelated root. |
| `set_cli_connect` | `actor`, `connect` | Rewrite `connect` in the actor's client configuration. |
| `write_cli_state` | `actor`, `conversation`, optional `include` (default `["base", "session"]`; for `operator` the operator bearer only), optional `programs` (`fake`, `missing_terminal`, `logged_out` or `probe_denied`), optional `session_bearer` (the variable to store as the session bearer, default `<actor>.session_bearer`), optional `launch_account` (an actor: writes `launch_account` `example-account-<actor>`; default null) | Write the actor's `client.json` (origin, hat `example-hat`, machine `example-machine-<actor>`, `connect` = `relay.connect`, `trust_root_file` = the bus root's trust root, program paths) and `bearers.json` (origin, hat `example-hat`, the trust root's SHA-256, no pending entries) from the variables `<actor>.base`, `<actor>.agent`, `<actor>.base_bearer`, `<actor>.session`, the session bearer, and for the operator `operator.id` and `operator.bearer`; owner-only. Without `programs`, the program paths are `tmux` and `claude`. `missing_terminal` names a terminal path that does not exist; `logged_out` is `fake` with the fake provider answering its login probe as not signed in; `probe_denied` is `fake` with the fake terminal exiting 2 on every `has-session`. `include: []` writes the client configuration and an empty bearer store (a launch account a vector never joins). **A launch account gets its own `programs: "fake"`** (WP18 XV-30, ARCH-22): `launch-child` runs as that account and reads that account's `terminal_program` and `provider_program`, never the operator's, so every vector that launches configures the doubles on the launch account as well as on the operator, and every vector that reaches a guard after the launch-account check names a valid `launch_account`. |
| `read_attempt` | `actor`, `into`, optional `expect_state` | Read the single attempt record in the actor's attempts directory, check it against `urn:agent-bus:contract:local.attempt:1` (and its `state`), and bind its `attempt` (and its retry key as `<into>.retry_key`, a secret: never printed). |
| `rule_sweep_hold` | `hold` | Rehearsal only (`ci: false`): pause (`true`) or resume (`false`) the server's rule sweep through the fault injector, so a deadline can pass with its transition not yet stored. |
| `server_log_assert` | `not_contains` (texts), optional `not_contains_vars` (variables) | The server's captured stderr since it started contains none of the texts and none of the variables' values. Every secret-marker vector asserts it alongside the response and the CLI's streams (contract standard, secrets). |
| `fake_terminal` | `mode` (`run` or `hold`), `as_actor` | Set the fake terminal's behaviour; `as_actor` is the actor whose launch account every `new-session` must run under (a `new-session` under any other account fails the vector). The fake terminal never switches environment itself. |
| `fake_terminal_release` | none | Let a held `new-session` proceed. |
| `fake_terminal_assert` | optional `argv`, optional `sessions`, optional `account` | The latest `new-session` argv (after the program name) equals the list (`?` matches any one argument; `*` as the last entry matches any remaining arguments); exactly `sessions` backend sessions were created in the vector; every `new-session` ran as `account`'s launch account. |
| `fake_provider` | `channel` (`consented`, the default, `declined`, or `consent_pending`) | Set the fake provider's channel behaviour for the next launch. `declined` stands for a conversation whose development-channel confirmation was not accepted: the MCP handshake completes, every channel notification is discarded, and `on_launch` never runs. `consent_pending` stands for a provider still waiting at that confirmation: it reports its launch to the harness but never starts attach (no MCP handshake, no join), and `on_launch` never runs. |
| `fake_provider_assert` | optional `mcp_initialized`, `wake_config_args`, `notification_deliveries_include`, `notification_deliveries_exclude` | The provider completed the MCP handshake; the wake configuration's `args` equal the list (the file also validates against `urn:agent-bus:contract:local.wake-config:1`); a `notifications/claude/channel` notification listed that delivery id in `params.meta.deliveries` (`include`), or none did so far (`exclude`). |
| `attach_restart` | `actor`, `down_seconds` | Close the stdio of the launched provider's `agent-bus attach` process (the provider and its conversation keep running), wait `down_seconds`, then let the fake provider start the same `command` and `args` from its wake configuration again, as a provider does when its MCP server exits; return once the new process completed the MCP handshake. |
| `on_launch` | `actor`, `into`, `steps` | When the fake provider starts, bind its launch id and conversation reference, then run `steps` as `actor` while the enclosing step continues. |
| `background` / `join_background` | `name`, `steps` / `name` | Start steps in the background; wait for them. |
| `schedule` | `after_seconds`, `steps` | Run steps in the background after a delay. |
| `provider_handover` | `effect_key`, `expect` (`accepted` or `duplicate`) | Hand an effect with that key to the provider double and check its answer. |
| `provider_assert` | `effect_key`, `effects` | The provider double applied exactly that many effects for the key. |
| `fault_injector`, `reboot_client`, `attempt_files_assert` | as named | Rehearsal only (`ci: false`): arm a file-system fault (`power_loss_after_request_sent`: discard unflushed writes and kill the process once the relay holds the reply; `kill_between_rename_and_dir_sync`), simulate a client restart, and check that every attempt file is complete or absent. |

## Timing

The `project` fixture publishes short expiry values: session lease 6 s,
heartbeat 2 s, retirement 12 s after `gone`, observation interval 2 s,
handover lease 4 s, join intent 120 s, launch join deadline 4 s, work not begun
8 s. Production defaults are in surfaces.md. The server applies every rule
within 1 s of its deadline, and before it reports ready after a start. Every
`wait` leaves at least 1 s of margin over the deadline it waits for.

## Offline validation

```text
uv run --no-project --with 'jsonschema>=4.18,<5' python scripts/control_suite/validate_slice1.py docs/architecture/control-suite/public/slice-1-contracts
```

The validator lives with the design tooling, outside this package. It checks:
each schema against the 2020-12 metaschema; every `$ref` against a registry
built only from these files, with retrieval disabled; every vector file
against the vector schema; every request instance, expected envelope and
stored record against the schema it names (and that a record marked
`schema_valid: false` fails); every code against `catalogue.json` (status,
message, next-step text, HTTP status, exit code); coverage (below); and that
every variable is defined before use. The recorded run used jsonschema 4.26.0
and referencing 0.37.0 and exited 0 with zero errors.

## Coverage rules

- Every code in `catalogue.json` appears in at least one vector.
- Every code an operation's response schema lists has a vector for that
  operation, except the **shared-layer codes**, which the request pipeline
  produces the same way on every route and which need one vector anywhere:
  `request_invalid`, `request_too_large`, `version_unsupported`,
  `method_not_allowed`, `unauthenticated`, `forbidden` (wrong bearer kind),
  `internal_error`, `retry_key_reused`, `session_expired`, `not_member`.
  Grant refusals have their own vectors where an operation checks a grant.
- A CLI response schema lists the server operation's codes plus the
  client-side codes. A server code is covered on the CLI by its HTTP vector,
  because the CLI passes server envelopes through unchanged. The client-side
  codes are covered once each.
- `internal_error` has no black-box trigger on the server; the CLI vectors in
  which the relay delivers a server `internal_error` envelope cover it.

## Citation tags

`cites` links each vector to the design rule it pins: `CS-RV1` to `CS-RV7`
(the contract standard's required vectors); `CS-<section>` (contract standard
sections); `rule-a` to `rule-d` (its mandatory rules); `E1` to `E14`, `A1` to
`G`, `R1` to `R4` (the end-to-end delivery table); `D1` to `D10`, `H1` to
`H5`, `O1`, `O2`, `O6` (delivery and obligation transitions); `rule-1` to
`rule-10` (the state machines' round 3 rules); `SM-<machine>`; `V-a1` to `V-j`
and `DM-08` (the store design); `SEM-1` to `SEM-7` (the seven core semantics,
numbered as in the slice plan); `TD-<component>`; `s1` to `s5`, `open-5`
and `RF-16` (design-review dispositions of this package's round-2 review);
and plain capability names.
The tags are traceability only; every behaviour a test needs is stated in
this package.
