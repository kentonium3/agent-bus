# Quickstart: check the mission in a scratch HOME

Nothing here touches a live host (C-002). Use a new empty directory for `HOME`, and scratch values for `AGENT_BUS_CLIENT_DIR` and `CLAUDE_CONFIG_DIR`. A test bus on its own root and port supplies the origin.

```sh
export SCRATCH=$(mktemp -d)
export HOME=$SCRATCH/home AGENT_BUS_CLIENT_DIR=$SCRATCH/client CLAUDE_CONFIG_DIR=$SCRATCH/home/.claude
mkdir -p "$HOME"
```

## 1. Install (US1, US5)

```sh
agent-bus install configure --origin <URL> --hat <H> --machine <M> --trust-root-file <F> \
    --operator-bearer-file <F> --agents claude,codex --json
```

Expect: `skills` lists two files with `result: created`; `alias.state` is `offered` with the line and the rc file; `commands/agent-bus.md` does not exist. Run it again: code `unchanged`. Put other text in the Claude `SKILL.md` and run again: `result: replaced` with a `backup`.

Run with `--alias`: the rc file gains one block. Run again: no second block.

## 2. Launcher behind the alias (US4)

With a fake `claude` on the path that prints its args:

```sh
agent-bus claude                      # new session id, MCP config, channel flag
agent-bus claude --resume <uuid>      # no --session-id added
agent-bus claude --continue           # args unchanged, one line on stderr
agent-bus claude mcp list             # args unchanged, nothing printed by the launcher
agent-bus claude -p "hello"           # args unchanged
```

Check the client state directory: one `claude/<ref>.json` per attached start, mode 0600, with no credential in it.

## 3. Real providers, once, by hand (SC-001, SC-002, SC-004, SC-007)

These need a signed-in provider, so the operator runs them, in the scratch HOME.

1. `agent-bus claude`: accept the development-channel warning. Type `/agent-bus`: the picker shows one entry.
2. In that session, `/mcp` lists `agent-bus` and the operator's other servers.
3. `agent-bus claude "say hi"`: the prompt is taken as the prompt (options after it are accepted).
4. `agent-bus claude --mcp-config <other.json>`: both servers load.
5. With two open projects, one with a vacant lead: `/agent-bus` shows the project list with `(lead vacant)`, then the role list with `Lead P (vacant)` first.
6. A second session picks the project whose lead is now held: it joins as worker with no role question.
7. Codex: start it, type `$agent-bus`. It reads `CODEX_THREAD_ID` and reaches the same choices.

## 4. Gates

```sh
gofmt -l .
go test ./...
go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows   # then commit the pin
```

The size-cap test prints each package's measured lines; each raised cap equals its measured value.
