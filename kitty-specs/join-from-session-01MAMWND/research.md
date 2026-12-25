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
- **Not settled by the docs**: precedence says which one runs, not how many entries the picker shows. The quickstart's picker check therefore runs twice in the scratch tree: once clean, once with a hand-made `commands/agent-bus.md`. If Claude shows two entries in the second run, that is reported to the lead before the mission is called done. The installer never reads, edits or deletes that file.

## R2. Codex skill path and invocation

- **Decision**: `<home>/.agents/skills/agent-bus/SKILL.md`, invoked as `$agent-bus`.
- **Evidence**:
  - Codex documentation, Build skills page: "Codex reads skills from repository, user, admin, and system locations"; the user row is `$HOME/.agents/skills`. "In Codex CLI or the IDE extension, run `/skills` or type `$` to mention a skill." "The `SKILL.md` file must include `name` and `description`." The Codex source already has both.
  - On the planning machine `~/.agents/skills` exists and holds the skills Codex runs there as `$<name>`.
  - `codex --help` (0.171.0) has no option that names a skills directory, so the documented default applies.
- **Not checked**: A live `$agent-bus` run. It is a quickstart step in a scratch HOME.

## R3. Interactive start or not

- **Decision**: Pass through unless the start is recognisably a plain interactive one. The planner takes two inputs, the args and whether standard output is a terminal, and walks the args the way Claude's parser does to find the first positional token. A first positional that is one bare lowercase word is passed through. The rules are in [contracts/launcher-argv.md](contracts/launcher-argv.md). The planner holds no list of subcommands.
- **Evidence**: `claude --help` (2.1.358) lists these commands: `accept-program`, `agents`, `attach`, `auth`, `auto-mode`, `doctor`, `gateway`, `import`, `install`, `logs`, `mcp`, `plugin` (alias `plugins`), `purge`, `respawn`, `rm`, `setup-token`, `stop` (alias `kill`), `ultrareview`, `update` (alias `upgrade`). There is no `config` command in this version. Every name is one bare lowercase word. The help also says "non-interactive mode (via -p, or when stdout is not a TTY, e.g. piped or redirected output)".
- **Subcommands after root options** (`claude --model opus mcp list`): finding the command position needs to know which root options take a value. The value table, from the same help:
  - one value: `--agent`, `--agents`, `--append-system-prompt`, `--autocompact`, `--debug-file`, `--effort`, `--environment`, `--fallback-model`, `--input-format`, `--json-schema`, `--max-budget-usd`, `--model`, `-n`/`--name`, `--output-format`, `--permission-mode`, `--permission-prompts`, `--plugin-dir`, `--plugin-url`, `--remote-control-session-name-prefix`, `--session-id`, `--setting-sources`, `--settings`, `--system-prompt`, `--system-prompt-snapshot`;
  - optional value: `--cloud`, `-d`/`--debug`, `--from-pr`, `--prompt-suggestions`, `--remote-control`, `-r`/`--resume`, `--teleport`, `-w`/`--worktree`;
  - several values: `--add-dir`, `--allowedTools`/`--allowed-tools`, `--betas`, `--channels`, `--dangerously-load-development-channels`, `--disallowedTools`/`--disallowed-tools`, `--file`, `--mcp-config`, `--tools`.
- **Rationale**: The command list changes between versions (`config` went, `ultrareview` and `gateway` came), so a subcommand list would break the first new subcommand behind the alias. The value table can go stale too, but it fails safe: an unknown flag's value looks like a positional, and a bare word there is passed through. A wrong pass-through only means a session without the channel.
- **Alternatives**: Parsing `claude --help` at each start. Rejected: it costs a provider process on every start and depends on help layout. Looking only at the first arg. Rejected at review: it breaks a subcommand that follows root options.
- **Test**: `TestPlainArgs` runs every command name above, one invented name, each of them after a value option, and a malformed and a missing `--session-id`.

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
- **Explicit `--session-id`**: its presence always stops the launcher from adding one. A missing or malformed value is passed through unchanged, and Claude rejects it itself.
- **For the PR report, in operator words**: "`claude --continue` and `claude --resume` without an id start without the bus, because Claude only decides which conversation it is after it has started. You see one line saying so. To continue a conversation with the bus, use `claude --resume <id>`."
- **Roadmap fit, not built**: an attach form that takes the conversation from the provider once the provider reports it reliably.
- **Ref format**: A conversation ref is any `^[A-Za-z0-9._:-]{1,128}$` (`common.schema.json`), so any Claude session id and any Codex thread id is a valid ref.

## R6. Per-run MCP config

- **Decision**: `<client state dir>/claude/<ref>.json`, mode 0600, directory 0700. The content has the shape `install configure --wake-config` writes: the `agent-bus` server, `command` the executable as invoked, `args` `["attach","--conversation","<ref>"]`, empty `env`. It is rewritten at every attached start of that ref, with identical bytes. Each attached start prunes that directory: it first checks that the directory is the launcher's own (a real, owner-only directory, not a link), then removes only regular files named `<uuid>.json` whose modification time is older than 30 days. Nothing else in the directory is touched. Errors while removing are ignored.
- **Is piling up rare?** No. Every attached start of a new conversation adds one file of about 200 bytes, so the prune is needed. It is one directory listing per start.
- **Why exec**: On Linux and macOS the launcher replaces itself with `claude`, so Claude owns the terminal, job control and signals. That leaves no process to clean up at exit, hence the prune at start. Windows has no exec; the launcher waits there, and uses the same prune.
- **Alternatives**: Passing the JSON inline (the help allows "JSON files or strings"). Rejected: the spec asks for an owner-only file, and a quoted JSON argument is fragile through a Windows command shim. Deleting at exit. Rejected: it needs a waiting parent on Unix.
- **Known limit**: A session that runs longer than 30 days without a restart may lose its file. Claude reads the file at start, so nothing follows from that today.

## R7. Conversation ref inside the session

- **Decision**: The launcher sets `AGENT_BUS_CONVERSATION=<ref>` for an attached start and removes the variable from every other child it starts (pass-through and without the channel). The Claude skill section uses it when set, otherwise the reference the launch command or the attach channel gave (today's rule, which attended and seat launches rely on, since they do not set the variable), and only then `CLAUDE_CODE_SESSION_ID`. Wake availability is read from the channel, never from a variable. The Codex skill section names `CODEX_THREAD_ID`.
- **Evidence**:
  - Claude: `CLAUDE_CODE_SESSION_ID` is "Set automatically to the current session ID in Bash and PowerShell tool subprocesses … updated on `/clear`". So after `/clear` it no longer equals the ref the channel was attached with. A variable set by the launcher does not change.
  - Attended launches (`internal/launcher/child.go`, `ProviderArgs`) attach a channel and set no such variable.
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
- **A join already started without a role, lead held** (the usual case behind the launcher, because attach opens the join): D107's fallback says the caller is asked. The plan hands back the `--role worker` command only for a fresh or demonstrably unscoped join: no `--digest`, no remembered-request file, no cancel marker, no named scope, and a known intent that is attach's unscoped menu. Evidence for the narrow rule: `enroll advance` records a named scope before the last-named-role guard runs (`internal/cli/enroll.go`, `nameEnrollScope`), and a cancel marker keeps `named_role`. A returned worker command would overwrite a role the operator had authorised. In every other started join the fallback stands unchanged.
- **The numbered exchange (D3)** is a presentation rule in the shared skill text: use the `enroll advance` result, number the choices in order, wait for the operator, treat a null command as wait. The CLI's text output and the wake menu are not changed.
- **Origin for the opening line**: the rendered skill header names the origin, from the installer's `--origin`. It is not a secret, and no command has to be run to learn it.

## R10. Backups and file safety

- **Decision**: Every differing existing file is backed up to `<client state dir>/skill-backups/<provider>-<12 hex>.md`, outside every skills tree. The backup is read back and compared before the target is replaced. If it cannot be written or verified, the run refuses and the original is untouched.
- **Why outside the skills tree** (the lead's condition): a backup must never be listed as a second skill. Claude's documentation ties a skill to a directory holding `SKILL.md` under a skills directory. Codex "scans `.agents/skills`" and requires a `SKILL.md`. The client state directory is under neither, and the backup is not named `SKILL.md`. This replaces the spec's "next to the file".
- **Why always**: the installer cannot tell its own older output from a hand copy without a marker in the file. Backing up always loses nothing.
- **Same bytes, loose mode**: a hand-copied skill that matches the render but is readable by others is rewritten owner-only and reported as `repaired`. On Windows the platform owner check decides.
- **Containment**: every path component from the selected root down to `SKILL.md` must be a real directory or file, not a link or Windows junction. Destinations may not overlap each other, the credential and trust-root inputs, or the client config and state directories. The existing no-follow open in `internal/platform/owner_unix.go` (`openOwnerOnlyAt`) is the pattern.
- **Alternatives**: D91's staged directory swap with a sibling backup directory under the provider tree. Left for D91's own command.

## R11. Registration on a blank machine

- **Finding**: A first `session.join` uses the agent's base credential, which only `identity.register` creates. The first draft of the plan provisioned an operator bearer and nothing else, so a blank machine could not reach the project menu.
- **What exists**: `agent-bus identity register --registration-secret-file F --provider P --model M` (everyday class; `internal/cli/commands.go`). The bearer store keeps the operator bearer and the base credential as separate entries (`internal/cli/bearers.go`). `seat add` already hands back that exact command when the base credential is missing (`internal/install/seatadd.go`). The provider values are `claude_code` and `codex`.
- **Decision**: `install configure --agents` takes `--registration-secret-file F --model M` and, when the profile has no base credential, runs the existing operation through its existing code path. With a base credential present it does nothing and does not read the file. With none and no file, the output says `registration: missing` and hands back the existing command.
- **Credential separation**: the secret is read from the file by the existing operation and never printed. The installer copies neither credential. One profile keeps one agent, used by its Claude and Codex sessions, as today.
- **Alternatives**: Stating registration as a prerequisite of SC-001. Rejected by the lead's disposition: the blank-machine path is the promised outcome.

## R12. Post-plan review, round 1 (2026-12-24)

Reviewer: Codex, model gpt-6.2-astra, high effort, read-only, against main 340b8e50. Verdict: REJECT, 14 findings. Each cited file and line was checked before folding; all held. Dispositions are the lead's, under the lean posture.

| # | Finding | Rank | Disposition | Artifact changed |
|---|---|---|---|---|
| 1 | A fresh install has no registered agent | Likely | Folded: registration handoff through the existing operation | install contract; R11; plan IC-05; quickstart 1 |
| 2 | The held-lead worker shortcut is too broad | Likely | Folded: only a fresh or demonstrably unscoped join; fallback and step 5 amended; one recovery test row | menu contract; R9; plan test table |
| 3 | D3's numbered exchange has no owner | Likely | Folded: presentation rule in the shared skill; origin in the header | menu contract; install contract; plan IC-02 |
| 4 | Subcommands after root options; explicit `--session-id` | Likely | Folded: positional walk with a value table; any `--session-id` stops the mint; doubt passes through | launcher contract; R3; R5 |
| 5 | A child without the channel can use an outer conversation | Plausible | Folded: the variable is removed from every child not attached; the skill keeps the channel-given ref | launcher contract; menu contract; R7 |
| 6 | The one-entry picker check misses a hand-made command | Plausible | Folded: second picker run with a hand-made file; a duplicate is reported, the file is never deleted | R1; quickstart 3 |
| 7 | Containment stops at the leaf; the prune is unrestricted | Plausible, security | Folded: whole chain from the root, junctions included, no overlap with inputs; prune limited to UUID-named regular files in the verified directory | install contract; R6; R10; data model |
| 8 | Same bytes can stay readable by others; backup not verified | Likely | Folded: `repaired` result; verified backup before replace; failed-backup case; platform owner check on Windows | install contract; R10; plan security table |
| 9 | The alias does not quote the executable | Plausible | Folded: two-step quoting, `ZDOTDIR`, a sourced-rc test with a spaced path | install contract; plan test table; quickstart 1 |
| 10 | One sentinel does not prove the credential property | Likely | Folded: distinct sentinels for operator bearer, trust root and registration secret, over every output and one refusal | plan security table |
| 11 | `cl-enroll-boundary` is already determinable | Likely | Folded: step 5 gains `--role worker` | menu contract; plan IC-01 |
| 12 | Global refusal roles change a pinned schema | Likely | Folded: all changes stay inside the install schema | install contract; menu contract |
| 13 | Command-table test and cap edits have competing owners | Likely | Folded: the install option row goes to the installer package; cap edits ordered; only `launcher` and `contract` are exact | plan caps, IC map, sketch |
| 14 | The launcher test can pass without testing attachment | Likely | Folded: terminal state is a planner input; process replace and spawn-and-wait run through the fake provider; a second MCP server in the scratch check | launcher contract; plan test table; quickstart 3 |

The lead's backup condition (no backup that a provider could list as a skill) is folded in R10.

## Known limits (one line each, no code, no test)

- A one-word lowercase prompt as the first arg (`claude hello`) is passed through and starts without the channel.
- A subcommand placed after a boolean root flag that a later Claude version turns into a value flag, or the reverse, can be misread until the value table is updated.
- A lowercase one-word value after a several-value flag (`--add-dir src lib`) is read as that flag's value, as Claude reads it.
- `--mcp-config=<v>` or the channels flag in the `=` form starts without the channel.
- A wrapper script named `claude` on the path that itself calls `agent-bus claude` loops.
- Claude older than the channel floor rejects the channel flag; the launcher does not check the version at each start.
- `/clear` changes Claude's session id; the bus conversation stays the launch ref, which `AGENT_BUS_CONVERSATION` still names.
- A hand-made `commands/agent-bus.md` is not removed; the scratch check shows whether it matters.
- `--alias` supports zsh and bash rc files that are regular files; other shells and symlinked rc files get the printed line.
- Backups of replaced skills are never removed.
- One profile has one registered agent; its provider label is the first of `claude`, `codex` named at install.
- The limits already in the spec stand: two sessions taking a vacant lead at once, an operator's own MCP server named `agent-bus`, and no way for the bus to tell who picked lead.
