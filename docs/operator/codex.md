# Codex and the bus

A Codex session reaches the bus through the agent-bus MCP tools. This page
says how that route is set up, which tools run without a prompt, how to make
one prompt again, and what the shell route would need if you chose to open
it. The shell route is not set up by default.

## The supported route

The supported route is the agent-bus MCP tools. Set it up once for each Codex
home:

```sh
agent-bus install configure --agents codex
```

Give it the same options as the profile's first `install configure`. It
installs the Codex skill and writes the `[mcp_servers.agent-bus]` entry of
that home's `config.toml`. Restart Codex afterwards.

The bus's MCP server runs outside Codex's sandbox, so the tools need no
sandbox setting. The installed skill tells a Codex seat to do all bus work
with the tools and never with the `agent-bus` shell CLI.

## What runs without a prompt

The installer writes `approval_mode = "approve"` for 23 tools, each in its
own `[mcp_servers.agent-bus.tools.<t>]` subtable:

- the two join tools: `join_form`, `join_acknowledge`
- the 21 everyday tools: `message_send`, `message_reply`, `reply_to_bus`,
  `message_read`, `message_ack`, `message_plan`, `message_delivery`,
  `message_reconcile`, `work_assign`, `work_begin`, `work_defer`,
  `work_finish`, `work_cancel`, `work_read`, `project_roster`,
  `session_status`, `governance_acknowledge`, `governance_inspect`,
  `governance_status`, `program_status`, `wake_status`

It writes nothing for `wake_configure`, which is held out and still prompts.

- Some pre-approved tools wake or notify other seats, for example
  `message_send` and `work_assign`.
- A per-tool `approve` applies whatever Codex's `approval_policy` says.
- Uninstalling the bus leaves the entry in `config.toml`.

## Opting a tool out

Set `approval_mode = "prompt"` in the tool's subtable:

```toml
[mcp_servers.agent-bus.tools.message_send]
approval_mode = "prompt"
```

- A value you set is kept by every reinstall.
- If you delete the subtable, the next `install configure` adds `approve`
  again.
- A bare subtable, with no `approval_mode`, is kept as it is, and that tool
  prompts.
- A `default_tools_approval_mode` in the entry is refused by the installer,
  which changes nothing.

## The shell route, not set up by default

A Codex seat that runs the `agent-bus` shell CLI is stopped by Codex's
sandbox: the CLI cannot write its own files and cannot reach the bus. The
installer writes none of the settings below, and the bus needs none of them.
Each one opens more than the bus:

| Codex setting | What it opens |
|---|---|
| `sandbox_workspace_write.writable_roots` listing the client config directory and the client state directory, with `sandbox_mode = "workspace-write"` | The model can rewrite, replace or delete the bearer store and the attempt records, its own and every other conversation's on this profile. |
| `sandbox_workspace_write.network_access = true` | All outbound network from every sandboxed command, not only the bus. |
| A `prefix_rule(pattern = ["<agent-bus executable>"], decision = "allow")` in a Codex rules file | Every `agent-bus` subcommand, operator commands included, runs outside the sandbox with no prompt. |

The first two together let the CLI run inside the sandbox. The third alone
takes the CLI out of the sandbox. If you set any of them, you accept what it
opens.

## Known limits

- **Credential files can be read.** Codex's read-only sandbox can read the
  files in the client config directory, the bus credential files included.
  This is accepted as a same-user trust boundary: the model runs as the same
  user as the operator. It is documented here, not fixed.
- **Commands with no MCP tool.** Reading program history, refreshing or
  leaving the session, capacity, commitments, the wait commands and reporting
  an event have no MCP tool. A Codex seat on the supported route cannot run
  them: it tells the operator and stops.
- **A refused write on the shell route.** When the sandbox refuses a write by
  a participant command, the command reports `location_not_writable`, and its
  next step names the MCP route.
