# Contract: `agent-bus claude [args...]`

Operator-class. Pre-dispatched like `attach`: the args are not parsed by the command registry. Runs in the current directory (a plain session, not a seat, so D101 does not apply).

`args` is everything after `claude`. `head` is the part of `args` before the first `--` token, or all of it.

## 1. Pass-through

The provider program runs with exactly `args`. The launcher writes no file, prints nothing, needs no client config, and returns the program's exit code. Any one of these is enough:

| Rule | Why |
|---|---|
| `args[0]` is one bare lowercase word (`^[a-z][a-z0-9-]*$`) | A subcommand. The rule is structural, so it needs no list and covers subcommands of later versions. |
| `head` holds `-p`, `--print`, `-h`, `--help`, `-v` or `--version`, or a single-dash group of letters that contains `p`, `h` or `v` | Non-interactive runs and information flags |
| Standard output is not a terminal | Claude treats that as non-interactive |
| `head` holds `--bg`, `--background`, `--cloud`, `--desktop`, `--teleport`, `--from-pr`, `--safe-mode` or `--bare`, alone or as `flag=value` | Not a local terminal session, or MCP servers are off |

A one-word lowercase prompt (`claude hello`) is therefore passed through and starts without the channel. Accepted as a known limit.

## 2. Which conversation

For a start that is not passed through, the first matching row decides.

| `head` holds | Conversation ref | Session flag added |
|---|---|---|
| `--session-id <V>` or `--session-id=<V>`, `V` in UUID shape | `V` | none |
| `--fork-session` | none: start without the channel | none |
| `--resume <V>`, `-r <V>` or `--resume=<V>`, `V` in UUID shape | `V` | none |
| any other `--resume` or `-r` (no value, a name, a search term), `--continue`, `-c`, or a single-dash group containing `c` or `r` | none: start without the channel | none |
| none of these | a new ref (`contract.NewConversationRef`) | `--session-id <ref>` |

UUID shape is `8-4-4-4-12` hexadecimal digits. Claude never receives a second session identifier.

## 3. Start without the channel

The provider program runs with exactly `args`. Before it starts, the launcher prints one line on standard error:

```text
agent-bus: bus not attached: this start does not name its conversation. Use --resume <id> to attach.
```

`AGENT_BUS_CONVERSATION` is removed from the provider's environment, so a value inherited from an outer session is never taken for this one.

This also applies when `head` holds `--mcp-config=<value>` or `--dangerously-load-development-channels=<value>` in the `=` form, which the launcher does not merge into.

## 4. Attached start

1. Read the client config. If the client was never configured, report the existing refusal and exit non-zero. There is no fall-back to plain `claude`.
2. Write the per-run MCP config (see [data-model.md](../data-model.md)) and remove per-run configs older than 30 days.
3. Build the argv: `head`, then the bus flags, then `--` and the rest when `args` had a `--`.

Bus flags, appended in this order:

| Flag | Rule |
|---|---|
| `--session-id <ref>` | Only for a new ref |
| `--mcp-config <file>` | If `head` already holds the token `--mcp-config`, the file is inserted as the first value after that token and no second flag is added. Otherwise the flag and the file are appended. |
| `--dangerously-load-development-channels server:agent-bus` | The same rule: inserted after the operator's own token, or appended. |

`--strict-mcp-config` is never added. The operator's own args keep their order and values.

4. Set `AGENT_BUS_CONVERSATION=<ref>` in the provider's environment, so the session can read its ref after a `/clear` or a compaction. Nothing else in the environment changes.
5. Start the provider. On Linux and macOS the launcher replaces itself with it. On Windows it starts it with the same standard streams, waits, and returns its exit code.

## 5. The provider program

The client config's provider program when the config can be read, otherwise `claude`, found on the path. If it is not found:

```text
agent-bus: claude is not on the path.
```

with a non-zero exit code.

## Examples

| Operator types (alias applied) | Claude receives |
|---|---|
| `claude` | `--session-id <new> --mcp-config <file> --dangerously-load-development-channels server:agent-bus` |
| `claude --model opus "fix the tests"` | `--model opus "fix the tests" --session-id <new> --mcp-config <file> --dangerously-load-development-channels server:agent-bus` |
| `claude --resume 5f0c…` (a UUID) | `--resume 5f0c… --mcp-config <file> --dangerously-load-development-channels server:agent-bus` |
| `claude --mcp-config ./mine.json` | `--mcp-config <file> ./mine.json --session-id <new> --dangerously-load-development-channels server:agent-bus` |
| `claude --continue` | `--continue` (one line on stderr first) |
| `claude mcp list`, `claude doctor`, `claude update` | the same args, nothing else |
| `claude -p "summarise"` | the same args, nothing else |
