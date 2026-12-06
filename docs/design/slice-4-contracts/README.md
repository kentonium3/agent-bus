# Slice 4 contract package

The package inherits the live Slice 4a → Slice 1 chain. The local vector schema
extends the inherited vector ID for launch-only actions. Shared schemas,
fixtures and the catalogue resolve from their owning package. The local fixtures and
schema IDs support the handover cases.

Run strict static validation from the repository root.

```sh
go run ./cmd/contract-test validate docs/design/slice-4-contracts
```

[Surface contracts](surfaces.md) define the wire and lifecycle behavior.
The [test index](contract-tests.md) identifies 80 active cases. The pin generator
covers the D74 journal, suite-local pairing schema, managed action and six
hosted create vectors, together with the seven D75 handover cases.

The contract-first checkpoint runs strict validation, then expects exactly five
`harness:hosted_create_check` gaps and 66 passes from the logical-time candidate.
The combined candidate requires 80 passes with zero gaps, failures and OS exclusions
on Linux and macOS. The managed gate takes the untagged release helper from
`AGENT_BUS_4D_PRODUCT_BIN` and the tagged command-test executable from
`AGENT_BUS_4D_TEST_BIN`. The re-pair vector builds its own local candidate with
`hostedintegration,contractclock` to reach T3 first contact while shipped admission is closed.
The live test requires a separate operator run.

| Launch harness action | Arguments | Effect |
|---|---|---|
| `fake_terminal` | `mode`, `as_actor` | Set synthetic terminal handling to run, hold, stop-hold or probe_denied. An explicitly configured actor checks the synthetic account boundary. |
| `fake_terminal_wait`, `fake_terminal_release` | `kind` dispatch or stop | Wait for or release a held command. While dispatch is held the launch is absent and can still appear later. |
| `fake_terminal_assert` | `sessions`, `dispatches`, `account`, `argv`, `conversations`, `resume`, `title` | Count recorded launches and dispatch attempts, including held and failed attempts. Check the account and conversation IDs. Require one launch to satisfy all supplied filters for argv, the saved conversation passed to `--resume`, and the exact terminal title. Argv supports single-item `?` and trailing `*`. |
| `launch_attach_assert` | `command`, `operator`, `account`, `seat`, `launch` | Check that the consent choice invokes the fixture's account switch and binary with `launch-child --attach`, the expected seat and launch, and a hex endpoint fingerprint. |
| `on_launch` | `actor`, `into`, `steps`, optional `nonce` | Wait for dispatch, start the fake provider with the observed wake config, and run the child steps after consent. After a successful enrollment acknowledgement, the consented provider echoes a single-use handle when fresh confirmation is requested. The raw challenge never leaves the bound attach. Bind the launch ID as `<into>` and the conversation ID as `<into>.conv`. The consent vector uses `<into>.socket` and `<into>.terminal` for the private socket and synthetic terminal executable in the exact attach command. |
| `fake_provider` | `channel` | Select consented, declined or consent_pending behavior. |
| `write_cli_state` | `programs`, optional `launch_account` | Select synthetic terminal and provider binaries. With a distinct launch actor, install the non-prompting fixture switch. |
| `hosted_create_check` | `{}` | Run the fixed test and mandatory subcases selected by the vector ID. The vector supplies no executable, RPC, credential or path, and captures only symbolic outcomes. |

## 4e.2b obligations (2026-12-05)

- Write `predecessor_launch_id` from the joined intent when hosted admission creates a resume reservation.
- Enable the two-homes guard when hosted admission opens the attach-enabled lifecycle (lead ruling, 19:10Z).
- Check live that work released in T3 runs cleanly in a thread the bus stopped (A4).
- Use a tagged controller with the CLI's `cli.InstallHostedAttach` hook installed for the live harness (C-012).
- Present the role instructions before the acknowledgement (kentonium3/agent-bus#154).
- At the 4e.2b flip, re-key the hosted evidence gate (case-1 launcher-only, case-2 lost-handle release) and the attach-handle requirement in `joinLaunch` on backend == hosted, not on closed admission, or rule explicitly that they lapse. Today all three are keyed on `!core.HostedLaunchAllowed()`.
- When 4e.2b writes `predecessor_launch_id`, a superseding freeze row adds it to the public `reservation_view` (slice-1 `common.schema.json`, `additionalProperties false`); today only the tagged test helper sets it, so shipped replies are byte-identical.
