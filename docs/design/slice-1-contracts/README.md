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
| `catalogue.json` | The 38 catalogue codes through slice 2 (status, exit, HTTP status, retry, fixed message, fixed next-step text, owner) and the 5 warning codes with their fixed messages. A subset of the contract standard's 59-code catalogue. |
| `surfaces.md` | Transport, authentication, the check order, every operation's rules, the CLI, the wake channel (`agent-bus attach`), local files and the stored-record layout. |
| `contract-tests.md` | Hand-maintained index: one black-box test per vector, with the codes it asserts; the index check in `contract-test validate` checks it lists every vector once. |
| `schemas/common.schema.json` | Shared definitions (`urn:agent-bus:contract:common:1`). |
| `schemas/envelope.schema.json` | The one result envelope (`urn:agent-bus:contract:envelope:1`). It binds each code to its catalogue status, message and next-step text. |
| `schemas/http/<operation>.request.schema.json` | Request body (POST) or query object (GET) of each of the 36 server operations. |
| `schemas/http/<operation>.response.schema.json` | The envelope each server operation returns, success and refusal; `http.unresolved` covers unknown routes. |
| `schemas/http/error.schema.json` | Any non-2xx body. |
| `schemas/cli/<operation>.response.schema.json` | What the CLI writes to stdout under `--json` for each CLI command: the server operation's envelope plus the client-side codes and the local `--discard` result; and the local operations `controller.configure`, `controller.run`, `controller.migrate`, `install.configure`, `cli.unresolved`. Operations with no CLI command have no CLI schema. |
| `schemas/events/alert.schema.json` | The alert event, carried as the `alert` member of a message of kind `alert`. |
| `schemas/inputs/governance-export-v3.schema.json` | Version 3 of the source export, the only one `governance plan` and `governance publish` accept. It states team rules only (D112); `governance convert` turns a version 1 or 2 export into it. |
| `schemas/store/<bucket>-<family>.schema.json` | Every stored record family through slice 2 (30 families). |
| `schemas/local/*.schema.json` | Machine files: client configuration, bearer store, attempt record, the bus root's endpoint file, the per-conversation wake configuration. |
| `schemas/vector.schema.json` | The format of every file under `vectors/`. |
| `vectors/fixtures/*.json` | Ten setups the vectors start from. |
| `vectors/fixtures/store-slice1.db`, `vectors/fixtures/store-slice1.README` | Format-1 store fixture and its generation recipe, checksum and record IDs. |
| `vectors/*.json` | 44 suites and 424 vectors (420 in CI). |
| `../slice-4-contracts/` | The deferred headless-launch package (seats, handover, terminal backend), moved out of slice 1 |

## What a test runs against

- **The candidate binary**, `agent-bus`, built for the platform under test.
  It runs as the server (`agent-bus controller run`), as the CLI, and as the per-conversation
  wake channel (`agent-bus attach`, started by the fake provider from the
  per-conversation wake configuration written by `install configure`).
  Elsewhere the harness sends the wake channel's HTTP writes directly.
- **A pinned format-2 binary**, built for the same platform and supplied as the
  secondary executable for historical-store vectors.
- **A pinned format-4 binary** (commit `218db550`), built the same way and
  selected with `secondary_executable: "format_4"`. It seeds a genuine
  format-4 store for the 4 to 5 migration vectors and reopens the migration
  snapshot in the rollback rehearsal (D109).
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
- **Platforms.** The managed `all-ci` gate runs natively on Ubuntu, macOS and
  Windows with the Claude Code provider adapter. Each leg builds both binaries
  and fails on product failures and harness gaps. The gate reports approved OS
  exclusions by vector ID and checks the exact exclusion set separately in the
  test suite. The pin covers zero exclusions on Linux, one on macOS and three on
  Windows. An excluded vector still runs on the platforms where it applies.
  Vectors express fixture permissions as POSIX modes. On Windows the harness
  uses native access controls for the supported modes.

## The harness

The test harness provides the following components.

| Part | Behaviour |
|---|---|
| **HTTP client** | Sends HTTP steps to the server's listen address with TLS verified against the bus root's trust root, `Host: bus.example.test:8443`, `Content-Type: application/json` on POST unless the step sets `omit_content_type`, and `Authorization: Bearer <secret>` when the step names a bearer. It never follows redirects. |
| **Relay** | A TLS relay on `relay.connect` presenting the server's own certificate and key from the bus root, forwarding to the server. Every actor's CLI configuration points `connect` at it. Its fault modes are set by `relay`. It counts the HTTP requests it decoded since the last `relay_reset_count`. |
| **Heartbeats** | Background loops started by `heartbeat`. Each round, as the actor's current session: `session refresh` with no presence and a fresh Idempotency-Key (when `refresh`), and `observation report` of `wake_readiness` with the stated value, a fresh observation id, `observed_at` from the harness clock and `interval_seconds` 2, sent **without** an Idempotency-Key (when `readiness` is not null); and `message read` with `wait_seconds` 0 and no Idempotency-Key (when `read`), standing for a conversation's own reads. Failures are ignored. `heartbeat_stop` returns only after any in-flight call has finished. |
| **Harness clock** | The harness clock base is UTC with millisecond precision and strictly later than every value it produced before in the same vector. A `set_time` value is that base plus `offset_seconds`, so a negative offset may be earlier than an earlier harness time. |
| **Fake provider program** | The executable named by `provider.program` reports its configured `version` for the `install configure` provider check. The `fake_provider` action starts it with `--mcp-config <wake_config>`. It reads the configuration, runs the configured attach command on stdio, and sends MCP `initialize` (protocol `2025-06-18`) and `notifications/initialized`. It records `notifications/claude/channel` notifications and drops malformed notifications: content must be a string; meta may be absent or an object of string values with identifier keys (letters, digits, underscore). Each drop emits a reason-only `notification_rejected` event; a non-identifier key drops the whole notification, stricter than Claude's key-only drop. A join menu has only `intent` in `params.meta` and lists the choice commands in `params.content`. An instructions notification includes `intent`, `digest` and `channel_nonce`; its content must end with the acknowledgement command built from those values and the configured conversation reference. Live-session confirmation notifications are recorded for explicit use by the vector. The provider runs until the vector ends. The `--legacy-channel-meta` flag exists for base-compatibility runs of pinned pre-D88 binaries only; current packages always run strict. |
| **Provider double** | By default it applies an effect the first time it receives an effect key and answers `duplicate` on later handovers with that key. With `dedup: false` it applies every handover and never answers `duplicate`. It counts effects per key. With `result: failed` it records a failed effect and issues a failure receipt. |
| **Proxy** | An HTTP CONNECT proxy started by `proxy_start` that counts connections. |
| **Store access** | With the server stopped, the harness opens `<root>/store.db` (bbolt; see surfaces.md, Stored records) to read records for `store` steps and write records for `store_write` steps. |

### Variables

Steps refer to run-time values (identifiers the server mints, secrets, paths,
times) through **variables** such as `worker.session` or `m.q`.

| Source | Names | Value |
|---|---|---|
| Harness-provided before the first step | `root` (bus root path, not yet created), `server.listen` (`localhost:<free port>`), `other.listen` (another free port), `relay.connect` (`localhost:<relay port>`), `missing.root` (a path that does not exist), `loose.root`, `closed.addr` (`localhost:<a port nothing listens on>`), `workspace.dir` (an existing absolute directory, the approved workspace), `provider.program` (the fake provider's absolute path), `worker.keyfile`, `worker.keyfile2`, `worker4.regfile` (paths for `write_file`) | as stated |
| Secrets | Any name ending in `bearer` or `proof`, optionally followed by digits (`lead.session_bearer` or `worker.session_bearer3`) | Generated on first use as 32 random bytes, base64url without padding. Never printed. |
| Derived | `sha256:<secret>` in a `subst` value | the lowercase hex SHA-256 of the secret's UTF-8 bytes |
| Minted | any name starting with `o.` | generated on first use: a fresh observation id, `o-` plus 26 characters from `0-9a-z` |
| Bound | `bind` in an expectation and `into` in a harness action | Taken from the actual output. `fake_provider` binds `<into>.conv` from the wake configuration and `<into>.intent`, `<into>.digest` and `<into>.nonce` from the first instructions notification. The conversation binding is available after configuration is read and the notification bindings are available to subsequent steps after that notification is recorded. |

Inside a vector file a variable's position holds a schema-valid
**placeholder** (for example `s-example0000000000000000004`, a 64-digit hex
string starting with 56 zeros, `2000-01-01T00:00:00.000Z`, `/example/path`, or
`00000000-0000-4000-8000-000000000012` for a conversation reference). The
runner never compares or sends a placeholder: it replaces it as `subst`,
`vars`, `templates`, `differs`, `bind` and `ignore` direct.

The literal `example` infix is reserved for vector placeholders. A conforming
server or CLI never mints an identifier, reference or secret containing it.
The runner checks bound minted values at run time. A join-menu command can
echo caller-supplied values containing `example`. Its template checks the
full command, and the minting rule applies to the intent id bound separately.
The exemption applies only to `menu.choice`. Every other bound variable,
including `menu.intent`, is checked as a minted value. A template binding
checks the captured token for the reserved infix.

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
  step may carry `subst` and `note`. A CLI step may have a `label` unique
  within the vector, including its nested steps.

| Fixture | Extends | After it |
|---|---|---|
| `root` | none | Bus root configured, server running, operator CLI configured; `operator.bearer`, `operator.id`, `trust_root_file`, `operator_bearer_file`, `endpoint_file` bound. |
| `project` | `root` | A registration key (`reg.bearer`, max 10); agents `lead`, `worker`, `reviewer` registered (`<actor>.agent`, `<actor>.base`, `<actor>.base_bearer`); `example-project` created and its policy published at revision 1 (`project_digest`, `lead.digest`, `reviewer.digest`, `worker.digest`). Roles: `lead` (limit 1, capacity 0, needs approval; grants `send`, `respond`, `assign`, `roster`, `remove`, `reconcile`, `observe`), `reviewer` (limit 1, capacity 0, **no grants**), `worker` (limit 3, capacity 2; grants `send`, `respond`, `work`, `observe`, `wake`, `reconcile`). |
| `team` | `project` | `lead`, `worker`, `reviewer` joined (`<actor>.session`, `<actor>.session_bearer`, `<actor>.intent`); first readiness report for `worker`; heartbeats: `worker` with readiness `ready`, `reviewer` refresh only, and `lead` **reads only** (WP18 FR-01: an interactively joined slice-1 lead has no wake channel, so it reports no readiness and stays live through its own reads, as the product does). |
| `team_cli` | `team` | CLI state (client configuration and bearer store) for `lead`, `worker`, `reviewer`. |

Fixtures can stand in for conversation references with `example-conv-<actor>`.
When given a conversation destination, `install configure` mints a random
conversation reference locally and writes it into that conversation’s MCP
configuration. The `root` fixture configures only the account and mints no
conversation reference. Machines are `example-machine-<actor>` and the model
is `example-model`.

## Running a step

1. **Substitute.** For each `subst` entry, a JSON pointer into the step (for
   example `/http/body/to/0`, `/cli/argv/5`, `/harness/args/path`) is replaced
   by the variable's value. `sha256:<secret>` substitutes its SHA-256.
   `template:<text>` substitutes the text with each `{name}` replaced. A
   variable bound from an integer substitutes as an integer.
   `unix_ms:<variable>` converts an RFC 3339 variable to an integer of Unix
   milliseconds.

   `argv:<variable>` expands in place of exactly one array element and keeps the arguments after it. The variable holds a command in the documented join grammar (`agent-bus session join --conversation <C> --project <P> --role <R> --from-intent <J>`, surfaces.md); the runner validates it against that grammar, splits it on single spaces (its tokens never contain spaces), and calls the configured binary directly in place of `agent-bus`, with no shell.
2. **Act.**
   - `http`: send `method` to `path` with `query` (URL query parameters in the
     order given; an array value repeats the parameter), `body` (any valid
     JSON serialisation) or `body_text` (byte for byte), `headers`, and
     `Idempotency-Key` when `idempotency_key` is not null. `auth`:
     `{"bearer": <variable>}`, `{"literal": <text>}`, or `null` for none.
     `pad_to_bytes`: add a member `padding` of `x` characters so the body is
     exactly that many bytes. The step-level `omit_content_type: true` sends
     the POST with no `Content-Type` header.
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
repeated. `elapsed_min_seconds` applies to HTTP and CLI steps. The response or CLI
completion must occur no sooner than that many seconds after the step starts.

**CLI steps.** `expect.exit` is the exit code. stdout must hold exactly one
JSON document and one newline, compared with `expect.body`. The harness checks
CLI stderr through `stderr_not_contains` and `stderr_assert` only.
`{"killed": true}` expects the process to have been ended by its `signal`. `{"exit": 1, "stdout_closed": true}`
expects exit 1 and nothing else.

**Body comparison.** The actual document must equal `expect.body` exactly (the
same members at every level, no extra members, the same array lengths and
order, the same values), after these rules, in this order:

1. `bind` (pointer to variable): the actual value is stored. If a template at
   the same pointer includes the binding name once, capture the single
   non-whitespace token at that placeholder. Other variables in the template
   must already be available at that point in binding order.
2. `ignore` (pointers): the actual subtree is not compared; it must exist.
3. `vars` (pointer to variable): the actual value equals the variable's.
4. `templates` (pointer to text): the actual string equals the text with each
   `{name}` replaced.
5. `differs` (pointer to variable): the actual value differs from the
   variable's. The comparison leaves that variable intact. To capture the
   actual value, add a `bind` for the same pointer under a separate name.

Every expected and actual body validates against the schema named in
`expect.schema`.

**Store steps.** Select the records of `bucket`/`family` whose decoded value
matches every `where` entry (a JSON pointer and its value) and whose key
matches `key_parts` (`null` matches any part). Exactly `count` records must
match, compared with `records` in key order by the body rules. Every record
must validate against its family schema.

**Background steps.** Steps run by `background` and `schedule`
are checked like any other step when they finish; a failure there fails the
vector. `join_background` waits for a background group to finish.

## Harness actions

| Action | Arguments | Effect |
|---|---|---|
| `server_start` | optional `secondary_executable` (`format_4`) | Run `agent-bus controller run --root <root> --json` in the background as the operator and wait until `GET /v1/health/ready` answers `ok` (at most 10 s). With `secondary_executable`, the pinned format-4 binary runs as the server; it has no contract clock, so the vector runs on wall time until `server_stop`, and every heartbeat must be stopped before it starts. |
| `migration_snapshot_restore` | none | The operator's rollback: with the server stopped, replace `store.db` with the single published migration snapshot database. |
| `load_store_fixture` | `fixture`, `sha256` | Verify the named file in `vectors/fixtures/` against the supplied SHA-256 and copy it to the stopped test root as `store.db`. |
| `server_stop` | none | Send SIGTERM to the server and wait for it to exit. |
| `server_restart_after` | `seconds` | In the background: after that many seconds, stop the server and start it again at once. |
| `wait_ready` | none | Wait until `GET /v1/health/ready` answers `ok`. |
| `wait` | `seconds` | Sleep. |
| `read_file` | `path`, `into` | Bind the file's content, without a trailing newline. |
| `write_file` | `path`, `content`, `mode` | Create the file with that content and the permissions specified by `mode`. |
| `make_dir` | `path`, `mode` | Create the directory with that mode. |
| `loosen_config_dir` | `actor`, `mode` | Loosen permissions on the actor's `$XDG_CONFIG_HOME/agent-bus` using the specified mode. |
| `heartbeat` | `actor`, `refresh`, `readiness`, `every_seconds`, optional `read` (default false) | Start (or replace) the actor's heartbeat. |
| `heartbeat_stop` | `actor` | Stop it, after any in-flight call. |
| `set_time` | `into`, `offset_seconds` | Bind the harness clock base plus the offset (RFC 3339, three fractional digits, `Z`). The base advances each time the harness uses it. |
| `relay` | `mode`, `match` (`method`, `path`, optional `idempotency_key`: `present`), `times`, mode arguments | Arm the relay for the next `times` matching requests: `drop_reply` (forward; close the client connection when the server's reply arrives, without sending it); `respond` (do not forward; send `response`); `forward_then_respond` (forward, discard the reply, send `response`); `hold_then_drop` (accept, do not forward, close after `release_after_seconds`); `hold_reply` (forward and hold the reply until the client goes away), or `partial_write` (read `after_bytes` bytes of the matching request from the client, forward none and close the client connection without replying). `after_bytes` is an integer of at least 1 and defaults to 1. `response`: `status`, optional `headers`, and `body`, `body_text` or `body_bytes` (that many `x`). Unmatched requests pass through. |
| `relay_reset_count` / `relay_assert` | — / `requests`, optional `connections` | Reset both counts or assert the relay's decoded HTTP request count and, if supplied, the number of TLS connections the relay accepted since the last `relay_reset_count`. With `connections` set to `0`, the runner waits briefly so a late connection is still counted. |
| `proxy_start` / `proxy_assert` | `into` / `connections` | Start the proxy and bind its URL; assert its connection count. |
| `replace_trust_root` | `actor` | Replace the actor's trust-root file with an unrelated root. |
| `set_cli_connect` | `actor`, `connect` | Rewrite `connect` in the actor's client configuration. |
| `write_cli_state` | `actor`, `conversation`, optional `include` (default `["base", "session"]`, or the operator bearer only for `operator`), optional `programs` (`fake` or `logged_out`), optional `session_bearer` (defaults to `<actor>.session_bearer`) | Write the actor’s owner-only `client.json` and `bearers.json`. The configuration uses the fixture origin, hat `example-hat`, machine `example-machine-<actor>`, `relay.connect` and the bus root’s trust root. The bearer store includes the same origin and hat, the trust root’s SHA-256 and no pending entries. The selected credentials come from `<actor>.base`, `<actor>.agent`, `<actor>.base_bearer`, `<actor>.session` and the session bearer, or from `operator.id` and `operator.bearer` for the operator. Use `include: []` for an empty bearer store. The provider defaults to `claude`. Both program modes use the fake provider. In `logged_out` mode its login probe reports that it is signed out. |
| `read_attempt` | `actor`, `into`, optional `expect_state`, optional `channel_nonce` | Read the single attempt record in the actor's attempts directory, check it against `urn:agent-bus:contract:local.attempt:1` (and its `state`), and bind its `attempt` (and its retry key as `<into>.retry_key`, a secret: never printed). With `channel_nonce` (a variable name), the record's `local.channel_nonce` must equal that variable's value. The comparison prints neither value. |
| `channel_candidate_assert` | `actor`, `conversation`, and exactly one of `nonce` (a variable name) or `absent` (`true`) | Check the actor's channel confirmation candidate file at `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce` (see [The wake channel: agent-bus attach](surfaces.md#the-wake-channel-agent-bus-attach)). With `absent: true`, the file must be absent before acknowledgement replay. With `nonce`, the file must exist, its contents after trimming one trailing newline must equal the variable's value, and its permissions must be owner-only. This assertion runs natively on all three platforms and checks the file's DACL on Windows. The check never prints the nonce. |
| `stderr_assert` | `step`, `not_contains_vars` (one or more variable names) | The captured stderr contains none of the variables’ values. `step` must name exactly one unique earlier CLI step’s `label` in the same vector. Run this after the named variables have been bound, for example by `read_attempt`. |
| `rule_sweep_hold` | `hold` | Rehearsal only (`ci: false`): pause (`true`) or resume (`false`) the server's rule sweep through the fault injector, so a deadline can pass with its transition not yet stored. |
| `server_log_assert` | `not_contains` (texts), optional `not_contains_vars` (variables) | The server's captured stderr since it started contains none of the texts and none of the variables' values. Every secret-marker vector asserts it alongside the response and the CLI's streams (contract standard, secrets). |
| `fake_provider` | Optional `channel` (`consented`, default, `declined` or `consent_pending`), optional `version` (defaults to the recorded provider floor), `actor`, `wake_config`, `into` | With the absolute `wake_config` path written by `install configure`, start the fake provider now as `actor` with `--mcp-config <wake_config>` and bind the conversation and first instructions notification values under `into`. Without the path, set the channel mode for the next start, including a start by `attach_restart`. In `declined` mode the MCP handshake completes and channel notifications are discarded. In `consent_pending` mode the provider waits at the consent prompt and attach does not start. |
| `fake_provider_assert` | optional `mcp_initialized`, `wake_config_args`, `notification_menu_choice`, `notification_deliveries_include`, `notification_deliveries_exclude` | The provider completed the MCP handshake; the wake configuration's `args` equal the list (the file also validates against `urn:agent-bus:contract:local.wake-config:1`); a recorded join menu included the exact command; that delivery id appears in the comma-separated `params.meta.deliveries` of a notification (`include`), or none did so far (`exclude`). It checks the provider started by the most recent `fake_provider` action that supplied a `wake_config` (a mode-only `fake_provider` starts none, and `attach_restart` keeps the same provider). `cl-install-conversation` asserts each provider right after starting it. The `--legacy-channel-meta` flag exists for base-compatibility runs of pinned pre-D88 binaries only; current packages always run strict. |
| `attach_restart` | `actor`, `down_seconds` | Close the stdio of the fake provider's `agent-bus attach` process (the provider and its conversation keep running), wait `down_seconds`, then let the fake provider start the same `command` and `args` from its wake configuration again, using the channel mode set for the restart, as a provider does when its MCP server exits; return once the new process completed the MCP handshake. |
| `background` / `join_background` | `name`, `steps` / `name` | Start steps in the background; wait for them. |
| `schedule` | `after_seconds`, `steps` | Run steps in the background after a delay. |
| `provider_handover` | `effect_key`, `expect` (`accepted` or `duplicate`), optional `note`, optional `dedup` (default true), optional `result` (`applied`, default, or `failed`) and optional `into` | Hand an effect to the double and check its answer. With `dedup: false` the double applies every handover. With `result: failed` it records a failure and issues a failure receipt. When `into` is given, bind the issued reference as `<into>` and, on failure, the receipt as `<into>.receipt`. |
| `provider_assert` | `effect_key`, `effects` | The provider double applied exactly that many effects for the key. |
| `fault_injector`, `reboot_client`, `attempt_files_assert` | as named | Rehearsal only (`ci: false`): arm a file-system fault (`power_loss_after_request_sent`: discard unflushed writes and kill the process once the relay holds the reply; `kill_between_rename_and_dir_sync`), simulate a client restart, and check that every attempt file is complete or absent. |

## Timing

The base settings value of the fixtures has short timers: session lease 6 s,
heartbeat 2 s, retirement 12 s after `gone`, observation interval 2 s,
handover lease 4 s, join intent 120 s, launch join deadline 4 s, work not
begun 8 s. Production defaults are in surfaces.md. The server applies every
rule within 1 s of its deadline. For every session not yet `gone` when the
server starts, including one whose lease still has seconds left, both the
sweep and request-time expiry use max(lease deadline, ready + the larger of
one session lease and 90 seconds). Every `wait` leaves at least 1 s of margin over the deadline it waits
for. The harness clock base advances monotonically, and a `set_time` offset
may produce an earlier value.

## Offline validation

Run the validator from the repository root.

```sh
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts
```

Deferred mode reports slice-4 findings as warnings. The validator checks that

1. Each schema validates against the Draft 2020-12 metaschema.
2. Every `$ref` resolves using only the local schema registry.
3. Every vector and fixture file validates against the vector schema.
4. Every request instance, expected envelope and stored record that is meant
   to be valid validates against the schema it names.
5. Every stored record marked `schema_valid: false` fails its schema.
6. Every code matches its catalogue status, message, next-step text, HTTP
   status and exit code.
7. The [coverage rules](#coverage-rules) hold.
8. Every variable is defined before use.

The index check requires exactly one `contract-tests.md` row per vector ID
and requires every indexed ID to exist.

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

<!-- CI probe: a frozen contract edit. -->
