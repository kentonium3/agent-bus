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

Give it the same options as the profile's first `install configure`. A
`--connect` address that run saved is kept for the same origin, so it need
not be given again. The command installs the Codex skill and writes the
`[mcp_servers.agent-bus]` entry of that home's `config.toml`. Restart Codex
afterwards.

The installer refuses, and changes nothing, when `config.toml` is a symbolic
link, or when the entry is written in a form it is not sure of, such as an
inline table or dotted keys. Without `codex` on the `PATH`, the entry is
written but not read back (`could_not_check`).

The bus's MCP server runs outside Codex's sandbox, so the tools need no
sandbox setting. The installed skill tells a Codex seat to do all bus work
with the tools and never with the `agent-bus` shell CLI.

## Join a project

In a Codex conversation, type `$agent-bus`. A form opens that lists the
projects and roles. Pick one. The agent reads the role's instructions and
accepts them, and the join is complete ([joining](../concepts.md#joining)).

If the join stops because the operator must approve it or map the workspace,
do that in a shell outside Codex. Then type `$agent-bus` again and pick the
same project and role. The `enroll advance` command that the reply shows
fails inside the Codex sandbox with `location_not_writable`.

A Codex session is not woken. It reads its messages during its turns, so tell
it to check the bus.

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

It writes nothing for `wake_configure`, which is held out and prompts by
default. If you set `approval_mode = "approve"` for it yourself, a reinstall
keeps your value, as it keeps every value you set.

- Some pre-approved tools wake or notify other seats, for example
  `message_send` and `work_assign`.
- A per-tool `approve` applies regardless of Codex's `approval_policy`: the
  tool runs without a prompt even under a policy that would otherwise ask.
- This was probed with `codex exec` only. The interactive TUI was not probed.
- Uninstalling the bus leaves the entry in `config.toml`.

## Opting a tool out

Set `approval_mode = "prompt"` in the tool's subtable:

```toml
[mcp_servers.agent-bus.tools.message_send]
approval_mode = "prompt"
```

- A value you set is kept by every reinstall.
- If you delete the subtable of a tool on the installer's approval list (the
  23 above), the next `install configure` adds `approve` again. For any other
  tool, `wake_configure` included, a deleted subtable stays deleted.
- A bare subtable, with no `approval_mode`, is kept as it is, and that tool
  prompts.
- The installer refuses an entry that holds a setting it would lose, and changes
  nothing: `default_tools_approval_mode`, `enabled`, `enabled_tools`,
  `disabled_tools`, or any other key it does not write itself. It rewrites the
  whole entry, so the setting would be dropped, and it would then write
  `approve` for the 23 tools. It also refuses an approval value written as a
  dotted key or an inline table, because it cannot read it with certainty, and
  an entry that belongs to another program.

**Removing a restriction widens what the agent may do.** Without
`enabled = false`, `enabled_tools`, `disabled_tools` or a stricter default, the
agent gets all the tools, and the installer lets 23 of them run without a
prompt, including those that send messages, assign work and cancel it. So do not
remove such a setting only to get past the refusal:

- To keep the restriction as it is, leave the entry alone and do not run the
  installer on it.
- To have a tool ask first, set `approval_mode = "prompt"` in its own subtable,
  as above. The installer keeps that. It is weaker than a disabled tool: the
  agent can still ask to use it.
- Remove the setting only if you accept the wider access. Then run
  `install configure` again.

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

- **An idle session goes away.** Codex has nothing that keeps the session's
  lease fresh. Only its own reads and other calls do. An idle session lapses
  to *away*, keeps its place and its work for 72 hours, and returns with its
  next call.
- **One conversation for each server.** Codex's bus server serves the thread
  that made the first call. A call from another thread is refused with
  `state_conflict`. A second server for the same thread waits up to 10 seconds
  and is then refused with `conversation_held`. A call without a thread ID is
  refused with `request_invalid`; restart Codex.
- **Credential files can be read.** Codex's read-only sandbox can read the
  files in the client config directory, the bus credential files included.
  This is accepted as a same-user trust boundary: the model runs as the same
  user as the operator. It is documented here, not fixed.
- **Commands with no MCP tool.** Reading program history, refreshing or
  leaving the session, capacity, commitments, the wait commands and reporting
  an event have no MCP tool. A Codex seat on the supported route cannot run
  them: it tells the operator and stops.
- **Program messages.** A Codex seat cannot start a program message: the
  `message_send` tool takes no program. It cannot use `reply_to_bus` either,
  which needs a decision ID that only a wake channel delivers, and a Codex
  seat polls by hand. It replies to a message in its inbox, an eligible
  program message included, with `message_reply` and the message ID.
- **Changed instructions.** A joined Codex seat cannot acknowledge changed
  project or program instructions: the `governance_acknowledge` tool takes
  only the join form used by a wake channel. On `acknowledgement_required` or
  `instruction_changed` the seat stops and tells you. Inspect and acknowledge
  the scope for that conversation yourself, from a shell outside the sandbox.
- **A refused write on the shell route.** When the sandbox refuses a write by
  a participant command, the command reports `location_not_writable`, and its
  next step names the MCP route. When a replay's lock is refused, the
  refusal can name the directory that cannot be written before an unsafe
  attempt record is checked. The command still refuses.
