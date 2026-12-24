# Contract: `install configure --agents` and `--alias`

Admin-class, as today. Without `--agents` the command, its output and its vectors are unchanged.

## Grammar

```text
agent-bus install configure --origin URL --hat H --machine M --trust-root-file F
    [existing options] [--agents LIST] [--alias]
```

- `--agents LIST`: `claude`, `codex` or both, separated by commas. Order does not matter; output order is `claude`, then `codex`.
- `--alias`: writes the alias block. Needs `claude` in `--agents`.

Registry option string gains `[agents:LIST] [alias]`.

## What is written

| Provider | File | Entry |
|---|---|---|
| `claude` | `<tree>/skills/agent-bus/SKILL.md`, where `<tree>` is `$CLAUDE_CONFIG_DIR` when set, otherwise `<home>/.claude` | `/agent-bus`, from the skill alone. No `commands/agent-bus.md` is written. |
| `codex` | `<home>/.agents/skills/agent-bus/SKILL.md` | `$agent-bus` |

`<home>` is the client home (`platform.ClientHome`). One run writes to one Claude tree.

Each file is written atomically with mode 0600. Directories the run creates are 0700. An existing directory keeps its mode.

**Rendered bytes** (D91's order): the provider's frontmatter; then `# agent-bus`, a blank line and `Hat: `H`. Executable: `P`.`; then `shared.md`; then the provider section. `P` is the executable as invoked, made absolute without resolving symlinks, so an install behind a `current` pointer keeps naming the pointer. The same binary, hat and executable give the same bytes.

**Existing file.**

| State of the target | Action | `result` |
|---|---|---|
| Absent | Write | `created` |
| Same bytes | Nothing; the modification time is untouched | `unchanged` |
| Different bytes | Copy the old file to `SKILL.md.backup-<first 12 hex of its SHA-256>` beside it (0600), then replace | `replaced`, with `backup` |

Every differing file is backed up, including one an earlier version of the installer wrote. The backup name comes from the content, so the same old content is never stored twice.

## The alias

Offered whenever `claude` is named. Never written without `--alias`.

```text
# >>> agent-bus claude alias >>>
alias claude='<P> claude'
# <<< agent-bus claude alias <<<
```

| Shell (base name of `$SHELL`) | rc file |
|---|---|
| `zsh` | `<home>/.zshrc` |
| `bash` | `<home>/.bashrc` |
| any other | none: the line is shown, and `--alias` is refused |

With `--alias`: an rc file without the block gains it at the end; a block with the same line is left alone; a block with another line is replaced in place. Bytes outside the block never change. The rc file keeps its mode; a new one is created 0600. On Windows the alias is not offered.

## Output

Code `ok` when anything changed, otherwise `unchanged`. With `--agents`, `data` gains:

```json
{
  "executable": "/abs/agent-bus",
  "claude_config_dir": "/abs/.claude",
  "skills": [
    {"provider": "claude", "file": "/abs/.claude/skills/agent-bus/SKILL.md", "result": "created"},
    {"provider": "codex", "file": "/abs/.agents/skills/agent-bus/SKILL.md", "result": "replaced",
     "backup": "/abs/.agents/skills/agent-bus/SKILL.md.backup-0123456789ab"}
  ],
  "alias": {"state": "offered", "line": "alias claude='/abs/agent-bus claude'", "rc_file": "/abs/.zshrc"}
}
```

Schema delta for `install.configure.response.schema.json` (`additionalProperties: false` stays):

| Field | Type | Present |
|---|---|---|
| `executable` | `abs_path` | with `--agents` |
| `claude_config_dir` | `abs_path` | when `claude` is named |
| `skills` | array, 1 to 2 items; each `{provider, file, result, backup?}`: `provider` is `claude` or `codex`; `file` and `backup` are `abs_path`; `result` is `created`, `unchanged` or `replaced`. No other member; `backup` only with `replaced` | with `--agents` |
| `alias` | `{state, line?, rc_file?}`, no other member | when `claude` is named |
| `alias.state` | `offered` (not applied), `applied`, `unchanged` (the block was already there), `unavailable` (Windows; no `line`) | |

Paths are contract paths, as `wake_config_file` is today.

Text output (without `--json`) adds one line per skill and the alias lines:

```text
claude skill: created /abs/.claude/skills/agent-bus/SKILL.md
codex skill: replaced /abs/.agents/skills/agent-bus/SKILL.md (backup: /abs/.agents/skills/agent-bus/SKILL.md.backup-0123456789ab)
claude alias: not applied. To use it, add this line to /abs/.zshrc, or run again with --alias:
  alias claude='/abs/agent-bus claude'
```

## Refusals

All checks run before the first write.

| Condition | Code | `data` |
|---|---|---|
| Unknown or empty provider name; `--alias` without `claude`; `--alias` with a shell other than zsh or bash, or on Windows; a relative `CLAUDE_CONFIG_DIR` | `usage_invalid` | existing usage data |
| `skills/agent-bus` or `SKILL.md` is a symlink, or `SKILL.md` is not a regular file | `unsafe_location` | `{role: "skill"}` |
| Under `--alias`, the rc file is a symlink or not a regular file | `unsafe_location` | `{role: "rc_file"}` |

`skill` and `rc_file` are new values of the closed `role` list in `common.schema.json`.

## Never

- No credential, bearer or credential path in any skill, in the alias block or in the output.
- No read or write of a provider's authentication or settings files.
- No write outside `<tree>/skills/agent-bus/`, `<home>/.agents/skills/agent-bus/`, the one rc file under `--alias`, and the files `install configure` writes today.
