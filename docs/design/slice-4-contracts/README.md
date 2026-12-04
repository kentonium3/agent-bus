# Slice 4 contract package

The package inherits the live Slice 4a → Slice 1 chain. The local vector schema
extends the inherited vector ID for launch-only actions. Shared schemas,
fixtures and the catalogue resolve from their owning package. The local 4c
fixtures and schema IDs preserve handover cases pending Slice 4c.

Run strict static validation from the repository root.

```sh
go run ./cmd/contract-test validate docs/design/slice-4-contracts
```

[Surface contracts](surfaces.md) define the wire and lifecycle behavior.
The [test index](contract-tests.md) identifies 71 active cases and seven parked
cases. The existing pin generator covers the D74 journal, suite-local pairing
schema, managed action and five hosted create vector objects. The 66 existing
active vector objects carry forward.

The contract-first checkpoint runs strict validation, then expects exactly five
`harness:hosted_create_check` gaps and 66 passes from the logical-time candidate.
The completed train requires 71 passes with zero gaps, failures and OS exclusions
on Linux and macOS. The managed gate takes the untagged release helper from
`AGENT_BUS_4D_PRODUCT_BIN` and the tagged command-test executable from
`AGENT_BUS_4D_TEST_BIN`. The live test requires a separate operator run.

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
