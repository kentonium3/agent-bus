# Quickstart: verifying the mission

Go toolchain as the mission brief gives it (pinned 1.27.4, `GOTOOLCHAIN=local`, `nice -n 19`,
`-p 16`, `TMPDIR` outside `/tmp`).

## Targeted tests

```sh
go test ./internal/install/ -run 'Codex|Skill'
go test ./internal/cli/ -run 'NotWritable|Unsafe'
go test ./internal/wake/ -run 'ToolDescriptors|ToolSchemaBundles'
go test ./internal/contracttest/gates/ -run 'TestFreezeRows|TestSlice4bContractPins|Delegation'
go test ./internal/contracttest/validate/
go test ./internal/buildgate/
go test ./...
```

Pins, only by the work package that owns them (plan *Shared pin files*):

```sh
go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows
go test ./internal/contracttest/gates/ -run '^TestSlice4bContractPins$' -update-slice4b-pins
```

## FR-005 / SC-001 live probe (codex-cli 0.171.0)

Scratch directory under `~/agent-notes` (0700). Never read `~/.codex`; never copy Codex login
state; never join a session. Research E has the reasons.

1. Build the mission binary into the scratch dir.
2. Make an empty client dir (0700) in the scratch dir.
3. Generate the entry from the installer's own planner (post-plan r1 fold 6, 2026-12-28): run
   the WP's probe-entry test in `internal/install` with its output variable set to a file in the
   scratch dir; it runs `planCodexEntry` on an empty scratch home and writes the `created`
   entry. Convert that file mechanically with a script (no hand edits): each
   `[mcp_servers.agent-bus<.table>]` header plus `key = value` line becomes
   `-c 'mcp_servers.agent-bus-probe<.table>.key=value'`; then set `command` to the scratch
   binary and add `env.AGENT_BUS_CLIENT_DIR` = the scratch client dir. The result has one
   `tools.<t>.approval_mode="approve"` per approved tool and nothing for `wake_configure`.
   Never run `install configure` into any home for the probe.
4. `codex exec --json -s read-only --skip-git-repo-check -C <scratch workdir> <overrides> "<prompt>"`,
   the prompt asking for one call each of `message_send`, `message_read` and `wake_configure`
   (then the remaining pre-approved tools, for SC-001).
5. Pass: every MCP event used as evidence names the server `agent-bus-probe` (an event from
   any other server, such as a real `agent-bus` entry merged in from `config.toml`, voids the
   run); each pre-approved call has a tool result carrying an agent-bus envelope (the unbound
   server's refusal); `wake_configure` reports that the call requires approval and has no
   result. Save the event stream and the override list with the date and codex version.

## SC-003 check (read-only sandbox)

*Changed 2026-12-28 (post-plan r2 N4):* the check of record is a Go test in `internal/cli`
(WP02), not a live run. A fixture client dir holds a client config **and a fixture bearer
store with a session entry for the conversation used** (`example-` values only, no real
token; without a session a keyed write refuses `credential_missing` at `attempts.go:330-332`
before reaching the attempt store). The test drives the CLI against the existing TLS fixture
(`startTLSFixture`, `client_test.go:185`, or `wpFake`, `attempts_test.go:33`), so no bus is
touched. Unix only, skipped as root: with the state dir mode 0500 a keyed write refuses
`location_not_writable` role `attempts`; with the config dir mode 0500 `enroll advance`
refuses it role `bearer_store`; a linked or wrong-mode dir still refuses `unsafe_location`;
an unmarked `Local` still refuses `unsafe_location`. The `codex sandbox` run below is
optional corroboration and, if run, uses an isolated root and port, never the live bus. The
earlier text follows.


With the mission binary and an isolated `AGENT_BUS_CLIENT_DIR` that holds a client config,
run a write inside `codex sandbox` (default read-only): `enroll advance` must refuse
`location_not_writable` role `bearer_store`; a keyed write must refuse it with role `attempts`
(or `bearer_store` if the bearer lock comes first). A wrong-mode or linked client dir must still
refuse `unsafe_location`. A non-participant write (for example the status line) in the same
sandbox still refuses `unsafe_location` (post-plan r1 fold 2). The CLI vector
for the new code is skipped when run as root.
