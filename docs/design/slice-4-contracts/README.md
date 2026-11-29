# Slice-4 contract package (deferred)

**Status: deferred.** This is slice 4’s headless-launch contract, parked at the slice-1 freeze. CI validates it with `contract-test validate --deferred`, which prints errors as warnings and never fails the build. Slice 1 does not implement this package.

## Contents

- [Layout](#layout)
- [Launch host prerequisites](#launch-host-prerequisites)
- [Harness and matching rules](#harness-and-matching-rules)
- [Offline validation](#offline-validation)

## Layout

| Path | Holds |
|---|---|
| [`catalogue.json`](catalogue.json) | The full slice-1 catalogue snapshot, including the warning codes. |
| [`surfaces.md`](surfaces.md) | Seats, handover, the terminal backend, and the launch CLI. |
| [`contract-tests.md`](contract-tests.md) | One index row for each vector. |
| [`schemas/`](schemas/) | 72 schemas. The 7 headless-launch operations have 14 HTTP schemas and 5 CLI schemas. The other 53 schemas are shared snapshots that close their dependencies and those of the vectors and fixtures. |
| [`vectors/`](vectors/) | 41 vectors in 7 suites: `seat`, `seat-ready`, `store-seat`, `handover`, `cli-start`, `store` and `join`. |
| [`vectors/fixtures/`](vectors/fixtures/) | 5 fixtures: `root`, `project`, `team`, `team_cli` and `seated`. |

## Launch host prerequisites

The vectors stand in for the seat machine's accounts with the fake account
switch, so they need none of the following. A real `agent-bus start` (and
slice 1's live check, slice plan done criterion 5) needs all four on the seat
machine, and creating them is a host decision for the program owner, outside
the product ([surfaces.md, `agent-bus start`](surfaces.md#cli-agent-bus-start-and-launch-child)):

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

## Harness and matching rules

Use the [slice-1 harness and matching rules](../slice-1-contracts/README.md#the-harness) as they stood at the move commit. The table preserves the launch-only harness actions and the launch-specific forms of shared actions.

| Action | Arguments | Effect |
|---|---|---|
| `fake_terminal` | `mode` (`run` or `hold`), `as_actor` | Set the fake terminal's behaviour; `as_actor` is the actor whose launch account every `new-session` must run under (a `new-session` under any other account fails the vector). The fake terminal never switches environment itself. |
| `fake_terminal_release` | none | Let a held `new-session` proceed. |
| `fake_terminal_assert` | optional `argv`, optional `sessions`, optional `account` | The latest `new-session` argv (after the program name) equals the list (`?` matches any one argument; `*` as the last entry matches any remaining arguments); exactly `sessions` backend sessions were created in the vector; every `new-session` ran as `account`'s launch account. |
| `fake_provider` | `channel` (`consented`, the default, `declined`, or `consent_pending`) | Set the fake provider's channel behaviour for the next launch. `declined` stands for a conversation whose development-channel confirmation was not accepted: the MCP handshake completes, every channel notification is discarded, and `on_launch` never runs. `consent_pending` stands for a provider still waiting at that confirmation: it reports its launch to the harness but never starts attach (no MCP handshake, no join), and `on_launch` never runs. |
| `fake_provider_assert` | optional `mcp_initialized`, `wake_config_args`, `notification_deliveries_include`, `notification_deliveries_exclude` | The provider completed the MCP handshake; the wake configuration's `args` equal the list (the file also validates against `urn:agent-bus:contract:local.wake-config:1`); a `notifications/claude/channel` notification listed that delivery id in `params.meta.deliveries` (`include`), or none did so far (`exclude`). |
| `attach_restart` | `actor`, `down_seconds` | Close the stdio of the launched provider's `agent-bus attach` process (the provider and its conversation keep running), wait `down_seconds`, then let the fake provider start the same `command` and `args` from its wake configuration again, as a provider does when its MCP server exits; return once the new process completed the MCP handshake. |
| `on_launch` | `actor`, `into`, `steps` | When the fake provider starts, bind its launch id and conversation reference, then run `steps` as `actor` while the enclosing step continues. |
| `write_cli_state` | `actor`, `conversation`, optional `include` (default `["base", "session"]`; for `operator` the operator bearer only), optional `programs` (`fake`, `missing_terminal`, `logged_out` or `probe_denied`), optional `session_bearer` (the variable to store as the session bearer, default `<actor>.session_bearer`), optional `launch_account` (an actor: writes `launch_account` `example-account-<actor>`; default null) | Write the actor's `client.json` (origin, hat `example-hat`, machine `example-machine-<actor>`, `connect` = `relay.connect`, `trust_root_file` = the bus root's trust root, program paths) and `bearers.json` (origin, hat `example-hat`, the trust root's SHA-256, no pending entries) from the variables `<actor>.base`, `<actor>.agent`, `<actor>.base_bearer`, `<actor>.session`, the session bearer, and for the operator `operator.id` and `operator.bearer`; owner-only. Without `programs`, the program paths are `tmux` and `claude`. `missing_terminal` names a terminal path that does not exist; `logged_out` is `fake` with the fake provider answering its login probe as not signed in; `probe_denied` is `fake` with the fake terminal exiting 2 on every `has-session`. `include: []` writes the client configuration and an empty bearer store (a launch account a vector never joins). **A launch account gets its own `programs: "fake"`** (WP18 XV-30, ARCH-22): `launch-child` runs as that account and reads that account's `terminal_program` and `provider_program`, never the operator's, so every vector that launches configures the doubles on the launch account as well as on the operator, and every vector that reaches a guard after the launch-account check names a valid `launch_account`. |
| `provider_handover` | `effect_key`, `expect` (`accepted` or `duplicate`) | Hand an effect with that key to the provider double and check its answer. |
| `provider_assert` | `effect_key`, `effects` | The provider double applied exactly that many effects for the key. |

## Offline validation

Run from the repository root.

```sh
go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts
```
