# Quickstart: check the mission in a scratch HOME

Nothing here touches a live host (C-002). Use a new empty directory for `HOME`, and scratch values for `AGENT_BUS_CLIENT_DIR` and `CLAUDE_CONFIG_DIR`. A test bus on its own root and port supplies the origin.

```sh
export SCRATCH=$(mktemp -d)
export HOME=$SCRATCH/home AGENT_BUS_CLIENT_DIR=$SCRATCH/client CLAUDE_CONFIG_DIR=$SCRATCH/home/.claude
mkdir -p "$HOME"
```

## 1. Install on a blank profile (US1, US5)

The operator issues a registration secret to a file on the test bus first (`agent-bus identity issue … --secret-out <S>`). Every secret is passed by file path; none is typed or printed.

```sh
agent-bus install configure --origin <URL> --hat <H> --machine <M> --trust-root-file <F> \
    --operator-bearer-file <B> --agents claude,codex \
    --registration-secret-file <S> --model <MODEL> --json
```

Expect:

- `registration` is `registered`. Run it again: `present`, code `unchanged`, and the secret file is not read.
- `skills` lists two files with `result: created`. `commands/agent-bus.md` does not exist.
- `alias.state` is `offered`, with the line and the rc file.
- Put other text in the Claude `SKILL.md` and run again: `result: replaced`, and `backup` is under the client state directory, not under `skills/`.
- Make the Claude `SKILL.md` mode 0644 without changing it and run again: `result: repaired`, mode 0600.

Alias, with the binary copied to a directory whose name has a space:

```sh
"$SCRATCH/bin dir/agent-bus" install configure … --agents claude --alias
zsh -ic 'claude --version'      # with a fake claude on the path: it receives --version
```

The rc file has one block. A second `--alias` run adds none.

## 2. Launcher behind the alias (US4)

With a fake `claude` on the path that prints its args and environment variable `AGENT_BUS_CONVERSATION`, run from a terminal:

```sh
agent-bus claude                           # new session id, MCP config, channel flag; variable set
agent-bus claude --resume <uuid>           # no --session-id added; variable set to <uuid>
agent-bus claude --continue                # args unchanged, one line on stderr; variable absent
agent-bus claude mcp list                  # args unchanged, nothing printed by the launcher
agent-bus claude --model opus mcp list     # args unchanged
agent-bus claude --session-id nonsense     # args unchanged, no second --session-id
agent-bus claude -p "hello"                # args unchanged
agent-bus claude | cat                     # args unchanged: stdout is not a terminal
```

Check the client state directory: one `claude/<ref>.json` per attached start, mode 0600, with no credential in it.

## 3. Real providers, once, by hand (SC-001, SC-002, SC-004, SC-007)

These need a signed-in provider, so the operator runs them, in the scratch HOME. First add one harmless second MCP server to the scratch Claude tree (`claude mcp add`, user scope), so that coexistence can be seen.

1. `agent-bus claude`: accept the development-channel warning. Type `/agent-bus`: the picker shows one entry.
2. Put a hand-made `commands/agent-bus.md` in the scratch tree and start again. Count the `/agent-bus` entries. One: nothing to do. Two: stop and report the conflict to the lead before calling the mission done. Do not delete the file from the installer.
3. In the session, `/mcp` lists `agent-bus` and the second server.
4. `agent-bus claude "say hi"`: the prompt is taken as the prompt (options after it are accepted).
5. `agent-bus claude --mcp-config <other.json>`: both servers load.
6. With two open projects, one with a vacant lead: `/agent-bus` says which origin the session is connected to, as a bare agent on no project, then shows a numbered project list with `(lead vacant)`, and waits. Picking that project shows a numbered role list with `Lead P (vacant)` first.
7. A second session picks the project whose lead is now held: it joins as worker with no role question.
8. Codex: start it, type `$agent-bus`. It reads `CODEX_THREAD_ID` and reaches the same numbered choices.

## 4. Gates

```sh
gofmt -l .
go test ./...
go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows   # then commit the pin
```

The size-cap test prints each package's measured lines. `launcher` must equal its cap exactly; the others must not exceed theirs. Each raised cap equals its measured value.

## 5. Notes the PR report must carry

- **`claude --continue` and `claude --resume` without an id start without the bus.** Claude only decides which conversation it is after it has started, so the launcher cannot attach the channel. The operator sees one line saying so. To continue a conversation with the bus, use `claude --resume <id>`.
- The exact edit to the operator's own `claude` shell wrapper (D2, C-005).
- What to do with more than one Claude config tree: run the install once per tree, with `CLAUDE_CONFIG_DIR` set to it (C-006).
- The result of step 3.2 (one entry or two).
