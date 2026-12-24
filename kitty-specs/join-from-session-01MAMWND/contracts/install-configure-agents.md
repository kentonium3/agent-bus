# Contract: `install configure --agents`, `--alias` and the registration handoff

Admin-class, as today. Without `--agents` the command, its output type and its vectors are unchanged.

## Grammar

```text
agent-bus install configure --origin URL --hat H --machine M --trust-root-file F
    [existing options] [--agents LIST] [--alias] [--registration-secret-file F --model M]
```

- `--agents LIST`: `claude`, `codex` or both, separated by commas. Order does not matter; output order is `claude`, then `codex`.
- `--alias`: writes the alias block. Needs `claude` in `--agents`.
- `--registration-secret-file F --model M`: registers this profile's agent when it has none. Both or neither; they need `--agents`.

Registry option string gains `[agents:LIST] [alias] [registration-secret-file:F] [model:M]`.

## Order of work

1. Every check below. Nothing is written if one fails.
2. The client config, as today.
3. Registration, when asked for and needed.
4. The skills.
5. The alias, under `--alias`.

## Registration handoff

A blank machine has no agent credential, so its first join is refused. The installer hands the registration secret to the **existing** `identity.register` operation, through the same code path and attempt record as `agent-bus identity register`.

| Profile state | `--registration-secret-file` | Action | `registration` |
|---|---|---|---|
| Has a base credential | given or not | None. The secret file is not read. | `present` |
| Has none | given | Run `identity.register` with provider `claude_code` when `claude` is named, otherwise `codex`, and model `M` | `registered` |
| Has none | not given | None | `missing`, with `registration_command` |

`registration_command` is the existing hand-back: `agent-bus identity register --registration-secret-file <FILE> --provider claude_code --model <MODEL>`.

- The secret is read from the file by the existing operation. It is never taken as an argument value, printed or copied.
- The operator bearer and the agent's base credential stay separate entries of the bearer store, as today. The installer copies neither.
- A refusal from `identity.register` is returned as this command's refusal, with its code. The config is already written; a rerun is safe.

One profile has one agent, shared by its Claude and Codex sessions, as today.

## What is written

| Provider | File | Entry |
|---|---|---|
| `claude` | `<tree>/skills/agent-bus/SKILL.md`, where `<tree>` is `$CLAUDE_CONFIG_DIR` when set, otherwise `<home>/.claude` | `/agent-bus`, from the skill alone. No `commands/agent-bus.md` is written, read or removed. |
| `codex` | `<home>/.agents/skills/agent-bus/SKILL.md` | `$agent-bus` |

`<home>` is the client home (`platform.ClientHome`). One run writes to one Claude tree.

Each file is written atomically and owner-only (mode 0600; on Windows the platform owner check). Directories the run creates are owner-only (0700). An existing directory keeps its mode.

**Rendered bytes** (D91's order): the provider's frontmatter; then `# agent-bus`, a blank line and `Hat: `H`. Origin: `URL`. Executable: `P`.`; then `shared.md`; then the provider section.

- The render takes exactly four inputs: provider, hat, origin, executable. No other value of the run can reach the bytes.
- `P` is the executable as invoked, made absolute without resolving symlinks, so an install behind a `current` pointer keeps naming the pointer.
- The same binary and inputs give the same bytes.

**Existing file.**

| State of the target | Action | `result` |
|---|---|---|
| Absent | Write | `created` |
| Same bytes, owner-only | Nothing; the modification time is untouched | `unchanged` |
| Same bytes, readable or writable by others | Rewrite owner-only | `repaired` |
| Different bytes | Back up, verify the backup, then replace | `replaced`, with `backup` |

**Backups.** A backup is never something a provider can list as a skill. It goes outside every skills tree:

```text
<client state dir>/skill-backups/<provider>-<first 12 hex of the old content's SHA-256>.md
```

- The directory and the file are owner-only.
- Before the target is replaced, the backup is read back and must equal the old bytes. If the backup cannot be written or verified, the run refuses and the original file is untouched.
- Every differing file is backed up, including one an earlier version of the installer wrote. The name comes from the content, so the same old content is stored once.

## Containment

Checked before any write, for each destination.

- Every path component below the selected root (`<tree>`, or `<home>/.agents`) down to `SKILL.md` is a real directory or regular file: not a symlink and, on Windows, not a junction or other reparse point.
- No destination is, contains or is inside: the trust-root file, the operator bearer file, the registration secret file, the client config directory or the client state directory.
- The two skill destinations do not overlap each other.

## The alias

Offered whenever `claude` is named. Never written without `--alias`.

```text
# >>> agent-bus claude alias >>>
alias claude=<Q>
# <<< agent-bus claude alias <<<
```

`<Q>` is built in two steps so a path with spaces or quotes stays one word: the executable and `claude` are each quoted as one shell word (`cli.ShellCommand`), and that whole text is quoted once more as the alias value. For `/opt/agent bus/agent-bus` the line is `alias claude=''\''/opt/agent bus/agent-bus'\'' '\''claude'\'''`.

| Shell (base name of `$SHELL`) | rc file |
|---|---|
| `zsh` | `$ZDOTDIR/.zshrc` when `ZDOTDIR` is set, otherwise `<home>/.zshrc` |
| `bash` | `<home>/.bashrc` |
| any other | none: the line is shown, and `--alias` is refused |

With `--alias`: an rc file without the block gains it at the end; a block with the same line is left alone; a block with another line is replaced in place. Bytes outside the block never change. The rc file keeps its mode; a new one is created 0600. On Windows the alias is not offered.

## Output

Code `ok` when anything changed, otherwise `unchanged`. Without `--agents`, `data` keeps today's members and type. With `--agents` it gains:

```json
{
  "executable": "/abs/agent-bus",
  "registration": "registered",
  "claude_config_dir": "/abs/.claude",
  "skills": [
    {"provider": "claude", "file": "/abs/.claude/skills/agent-bus/SKILL.md", "result": "created"},
    {"provider": "codex", "file": "/abs/.agents/skills/agent-bus/SKILL.md", "result": "replaced",
     "backup": "/abs/state/agent-bus/skill-backups/codex-0123456789ab.md"}
  ],
  "alias": {"state": "offered", "line": "alias claude=...", "rc_file": "/abs/.zshrc"}
}
```

Schema delta, all inside `install.configure.response.schema.json`. Its required members and the pairing of the two wake members stay. `common.schema.json` is not edited.

| Field | Type | Present |
|---|---|---|
| `executable` | `abs_path` | with `--agents` |
| `registration` | `registered`, `present` or `missing` | with `--agents` |
| `registration_command` | string, at most 300 characters | only with `missing` |
| `claude_config_dir` | `abs_path` | when `claude` is named |
| `skills` | array, 1 to 2 items; each `{provider, file, result, backup?}`: `provider` is `claude` or `codex`; `file` and `backup` are `abs_path`; `result` is `created`, `unchanged`, `repaired` or `replaced`. No other member; `backup` only with `replaced` | with `--agents` |
| `alias` | `{state, line?, rc_file?}`, no other member | when `claude` is named |
| `alias.state` | `offered` (not applied), `applied`, `unchanged` (the block was already there), `unavailable` (Windows; no `line`) | |
| `code` | also every code `identity.register` can return | with `--registration-secret-file` |

Paths are contract paths, as `wake_config_file` is today.

Text output (without `--json`) adds one line per skill, the registration line and the alias lines:

```text
agent: registered
claude skill: created /abs/.claude/skills/agent-bus/SKILL.md
codex skill: replaced /abs/.agents/skills/agent-bus/SKILL.md (backup: /abs/state/agent-bus/skill-backups/codex-0123456789ab.md)
claude alias: not applied. To use it, add this line to /abs/.zshrc, or run again with --alias:
  alias claude=...
```

## Refusals

| Condition | Code | `data` |
|---|---|---|
| Unknown or empty provider name; `--alias` without `claude`; `--alias` with a shell other than zsh or bash, or on Windows; a relative `CLAUDE_CONFIG_DIR`; one of `--registration-secret-file` and `--model` without the other, or either without `--agents` | `usage_invalid` | existing usage data |
| A containment check fails for a skill destination | `unsafe_location` | `{role: "skill"}` |
| The backup cannot be written or verified | `unsafe_location` | `{role: "skill_backup"}` |
| Under `--alias`, the rc file is a symlink or not a regular file | `unsafe_location` | `{role: "rc_file"}` |

`skill`, `skill_backup` and `rc_file` are added to the `role` list of this schema's own refusal branch only.

## Never

- No operator bearer, trust-root content, registration secret, base credential or credential path in any skill, backup name, alias block or output, on success or refusal.
- No read or write of a provider's authentication or settings files.
- No write outside `<tree>/skills/agent-bus/`, `<home>/.agents/skills/agent-bus/`, `<client state dir>/skill-backups/`, the one rc file under `--alias`, and the files `install configure` and `identity register` write today.
