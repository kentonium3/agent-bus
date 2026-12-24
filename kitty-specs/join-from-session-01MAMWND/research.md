# Research: join from a session

Checked on 2026-12-24 against agent-bus main 340b8e50, the installed Claude Code 2.1.358 and Codex CLI 0.171.0 (read-only: `--help` and `--version` only), and the providers' public documentation. No live configuration was changed and no session was started.

## R1. One `/agent-bus`

- **Decision**: The installer writes `skills/agent-bus/SKILL.md` and no `commands/agent-bus.md`.
- **Evidence**:
  - Claude Code documentation, Skills page: "Custom commands have been merged into skills." The command-name table gives "Skill directory under `~/.claude/skills/` … `.claude/skills/deploy-staging/SKILL.md` → `/deploy-staging`, or `/deploy` with `name: deploy`". `user-invocable` defaults to `true`.
  - The same page, for a skill and a file in `.claude/commands/` with one name: the skill is used.
  - On the planning machine the Claude tree holds `skills/agent-bus/SKILL.md` and no `commands/agent-bus*`, and a session there lists `agent-bus` among its invocable skills.
  - Environment variables page: `CLAUDE_CONFIG_DIR` "Override the configuration directory (default: `~/.claude`). All settings, session history, and plugins are stored under this path." So the skill goes under that tree when it is set.
- **Alternatives**: Writing both files. Rejected: it creates the two-entry state the lead named as a past picker failure.
- **Known limit**: A hand-made `commands/agent-bus.md` already in the tree is left alone. The PR report tells the operator to delete it.

## R2. Codex skill path and invocation

- **Decision**: `<home>/.agents/skills/agent-bus/SKILL.md`, invoked as `$agent-bus`.
- **Evidence**:
  - Codex documentation, Build skills page: "Codex reads skills from repository, user, admin, and system locations"; the user row is `$HOME/.agents/skills`. "In Codex CLI or the IDE extension, run `/skills` or type `$` to mention a skill." "The `SKILL.md` file must include `name` and `description`." The Codex source already has both.
  - On the planning machine `~/.agents/skills` exists and holds the skills Codex runs there as `$<name>`.
  - `codex --help` (0.171.0) has no option that names a skills directory, so the documented default applies.
- **Not checked**: A live `$agent-bus` run. It is a quickstart step in a scratch HOME.

## R3. Interactive start or not

- **Decision**: Pass through unless the start is recognisably a plain interactive one. The rules are in [contracts/launcher-argv.md](contracts/launcher-argv.md). The planner holds no list of subcommands: a first arg that is one bare lowercase word is passed through.
- **Evidence**: `claude --help` (2.1.358) lists these commands: `accept-program`, `agents`, `attach`, `auth`, `auto-mode`, `doctor`, `gateway`, `import`, `install`, `logs`, `mcp`, `plugin` (alias `plugins`), `purge`, `respawn`, `rm`, `setup-token`, `stop` (alias `kill`), `ultrareview`, `update` (alias `upgrade`). There is no `config` command in this version. Every name is one bare lowercase word. The help also says "non-interactive mode (via -p, or when stdout is not a TTY, e.g. piped or redirected output)".
- **Rationale**: The command list changes between versions (`config` went, `ultrareview` and `gateway` came). A list in the launcher would break the first new subcommand behind the alias. The structural rule fails safe: a wrong pass-through only means a session without the channel.
- **Alternatives**: Parsing `claude --help` at each start. Rejected: it costs a provider process on every start and depends on help layout. A fixed list. Rejected for the reason above.
- **Test**: `TestPlainArgs` runs every name in the list above, and one invented name, to show the rule is not a list.

## R4. Where the bus flags go

- **Decision**: Append them after the operator's args (before a `--` if there is one). Order: `--session-id`, `--mcp-config`, `--dangerously-load-development-channels`.
- **Evidence**:
  - `claude --help`: `--mcp-config <configs...>` "Load MCP servers from JSON files or strings (space-separated)". The binary's option table defines `--dangerously-load-development-channels <servers...>`. Both take several values, so either one placed before the operator's prompt would swallow it.
  - Options after the prompt are a documented form: the CLI reference gives `claude -p "query" --output-format json`.
  - Seats today pass `--session-id|--resume <conv> --strict-mcp-config --mcp-config <cfg> --dangerously-load-development-channels server:agent-bus` (`internal/launcher/child.go`, `ProviderArgs`). The plain launcher uses the same flags without `--strict-mcp-config`.
  - `--strict-mcp-config`: "Only use built-in MCP servers and those from --mcp-config, ignoring all other MCP configurations". Leaving it out keeps the operator's servers (the spec's assumption).
- **The operator's own `--mcp-config`**: The launcher inserts its file as one more value of the operator's flag and adds no second flag. Rationale: several values for one flag is documented; whether a repeated flag adds or replaces is not. The same rule covers the channels flag. The `=` form of either flag starts without the channel (rare).

## R5. Which conversation, and `--continue`

- **Decision**: An explicit `--session-id <uuid>` or `--resume <uuid>` gives the ref. `--continue`, a bare `--resume`, `--resume <name>` and `--fork-session` start without the channel, with one line on stderr.
- **Evidence that attaching is not cheap**: The attach grammar is frozen to three forms that all name the conversation (`internal/wake/attach.go`, `attachArgs`). Claude chooses the session after it starts. The Claude Code environment variables page says of `CLAUDE_CODE_SESSION_ID` in an MCP server process: "On `--continue` or `--resume` without an explicit ID it may receive the initial startup ID instead." So the server process cannot learn the continued id either. Reading Claude's private transcript layout to guess the newest session would tie the launcher to an undocumented format.
- **Rationale**: The session still starts and says why the bus is missing. The operator attaches with `--resume <id>`.
- **Roadmap fit, not built**: an attach form that takes the conversation from the provider once the provider reports it reliably.
- **Ref format**: A conversation ref is any `^[A-Za-z0-9._:-]{1,128}$` (`common.schema.json`), so any Claude session id and any Codex thread id is a valid ref.

## R6. Per-run MCP config

- **Decision**: `<client state dir>/claude/<ref>.json`, mode 0600, directory 0700. The content has the shape `install configure --wake-config` writes: the `agent-bus` server, `command` the executable as invoked, `args` `["attach","--conversation","<ref>"]`, empty `env`. It is rewritten at every attached start of that ref, with identical bytes. Each attached start removes files in that directory whose modification time is older than 30 days. Errors while removing are ignored.
- **Is piling up rare?** No. Every attached start of a new conversation adds one file of about 200 bytes, so the prune is needed. It is one directory listing per start.
- **Why exec**: On Linux and macOS the launcher replaces itself with `claude`, so Claude owns the terminal, job control and signals. That leaves no process to clean up at exit, hence the prune at start. Windows has no exec; the launcher waits there, and uses the same prune.
- **Alternatives**: Passing the JSON inline (the help allows "JSON files or strings"). Rejected: the spec asks for an owner-only file, and a quoted JSON argument is fragile through a Windows command shim. Deleting at exit. Rejected: it needs a waiting parent on Unix.
- **Known limit**: A session that runs longer than 30 days without a restart may lose its file. Claude reads the file at start, so nothing follows from that today.

## R7. Conversation ref inside the session

- **Decision**: The launcher sets `AGENT_BUS_CONVERSATION=<ref>` for an attached start. The Claude skill section tells the agent to read it from its shell, and to fall back to `CLAUDE_CODE_SESSION_ID`. The Codex skill section names `CODEX_THREAD_ID`.
- **Evidence**:
  - Claude: `CLAUDE_CODE_SESSION_ID` is "Set automatically to the current session ID in Bash and PowerShell tool subprocesses … updated on `/clear`". So after `/clear` it no longer equals the ref the channel was attached with. A variable set by the launcher does not change.
  - Codex: the public source defines `CODEX_THREAD_ID_ENV_VAR = "CODEX_THREAD_ID"` (`codex-rs/protocol/src/shell_environment.rs`) and injects it into shell commands (`codex-rs/core/src/exec_env.rs`: "`CODEX_THREAD_ID` is injected when a thread id is provided").
- **This settles the spec's open item for Codex with the smaller option**: skill text only, no mint command and no new surface. The fallback, when the variable is empty, is the ref the operator gives.
- **Not checked**: That Codex 0.171.0 sets the variable in a live session. It is a quickstart step.
- **Alternatives**: A `conversation new` mint command. Rejected: a new command, schema, vector and cap raise for something the provider already supplies.

## R8. The executable named in the skill, the alias and the MCP config

- **Decision**: The path as invoked, made absolute without resolving symlinks. If the program was found on the path, the path entry is used.
- **Evidence**: An installed suite runs from `<install root>/current/agent-bus`, where `current` is a symlink to a release directory. `os.Executable` resolves it on Linux. A skill or alias that named the release directory would point at the old binary after the next update.

## R9. The menu change is client side

- **Decision**: Change `enroll advance` only (`internal/cli/enroll.go`, `enrollMenu`). Lead vacancy is read from the server's menu: a join choice for the project's `lead` role.
- **Evidence**: `joinMenu` in `internal/membership/choices.go` already offers a role exactly while its holders are below its limit, and lists the rest in `full_roles`. `enrollMenu` already rebuilds every command and label from that menu.
- **Rationale**: `membership` and `wake` do not grow, and the vectors that pin the server's menu stay as they are.
- **Consequence, accepted**: The wake channel's first menu still shows the server's labels (`Join P as lead`). The skill's rule "ask the operator before taking lead" covers a pick made from that menu.
- **A join already started without a role, lead held** (the usual case behind the launcher, because attach starts the join): D107 says the caller is asked. The plan keeps that, and hands back the `--role worker` command as `next_command`, so the agent joins as worker without asking the operator. No join is sent by a command that does not name its role.

## R10. Backups

- **Decision**: Every differing existing file is backed up beside the original, under a name taken from its content hash.
- **Rationale**: The installer cannot tell its own older output from a hand copy without a marker in the file, and D91's rendering rules leave no room for one. Backing up always loses nothing. The cost is one small file per changed skill text.
- **Alternatives**: D91's staged directory swap with a sibling backup directory. Left for D91's own command.

## Known limits (one line each, no code, no test)

- A one-word lowercase prompt as the first arg (`claude hello`) is passed through and starts without the channel.
- A subcommand placed after root options (`claude --model opus mcp list`) is treated as a session start and fails in Claude's own parser.
- `--mcp-config=<v>` or the channels flag in the `=` form starts without the channel.
- A wrapper script named `claude` on the path that itself calls `agent-bus claude` loops.
- Claude older than the channel floor rejects the channel flag; the launcher does not check the version at each start.
- `/clear` changes Claude's session id; the bus conversation stays the launch ref, which `AGENT_BUS_CONVERSATION` still names.
- A hand-made `commands/agent-bus.md` is not removed.
- `--alias` supports zsh and bash rc files that are regular files; other shells and symlinked rc files get the printed line.
- Backups of replaced skills are never removed.
- The limits already in the spec stand: two sessions taking a vacant lead at once, an operator's own MCP server named `agent-bus`, and no way for the bus to tell who picked lead.
