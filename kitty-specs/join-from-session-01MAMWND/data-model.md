# Data model: join from a session

Nothing is stored on the bus. Every entity is a file on the operator's machine or a value in a command's output.

## Skill sources (embedded)

| Field | Value |
|---|---|
| Files | `internal/install/skills/agent-bus/shared.md`, `claude.md`, `codex.md` |
| Provider file | Frontmatter (`name: agent-bus`, `description`), then the provider section |
| Shared file | No frontmatter |

## Rendered skill

| Field | Rule |
|---|---|
| Inputs | provider, hat, executable |
| Bytes | provider frontmatter; `# agent-bus`; `Hat: `H`. Executable: `P`.`; shared text; provider section |
| Invariant | Same binary and inputs give the same bytes (NFR-002) |
| Target | Claude: `<tree>/skills/agent-bus/SKILL.md`. Codex: `<home>/.agents/skills/agent-bus/SKILL.md` |
| Mode | 0600; created parents 0700 |

States of a target at install: `absent → created`, `same → unchanged`, `different → replaced` (after a backup).

## Skill backup

| Field | Rule |
|---|---|
| Path | `SKILL.md.backup-<12 hex>` beside the target; the hex is the start of the old content's SHA-256 |
| Mode | 0600 |
| Invariant | Written before the target is replaced; never overwritten with other content; never removed by the installer |

## Alias block

| Field | Rule |
|---|---|
| Lines | start marker, `alias claude='<P> claude'`, end marker |
| File | `<home>/.zshrc` or `<home>/.bashrc`, by `$SHELL` |
| States | `offered` (not written), `applied`, `unchanged`, `unavailable` (Windows) |
| Invariant | At most one block per file; bytes outside the block never change; written only under `--alias` |

## Conversation ref

| Source | Value |
|---|---|
| Plain `agent-bus claude` | A new ref; also Claude's session id |
| `--session-id <uuid>` or `--resume <uuid>` | That id |
| `--continue`, bare `--resume`, `--fork-session` | None: no channel |
| Codex | `CODEX_THREAD_ID`, else the ref the operator gives |

Inside an attached Claude session the ref is the value of `AGENT_BUS_CONVERSATION`.

## Per-run MCP config

| Field | Rule |
|---|---|
| Path | `<client state dir>/claude/<ref>.json` |
| Content | `{"mcpServers":{"agent-bus":{"command":"<P>","args":["attach","--conversation","<ref>"],"env":{}}}}` |
| Mode | 0600; directory 0700 |
| Writer | The launcher only, at each attached start |
| Expiry | Removed by any later attached start once older than 30 days |
| Invariant | Holds no credential |

## Launch plan (in memory)

One of three modes, decided from the args alone.

| Mode | Files written | Flags added | Output |
|---|---|---|---|
| pass-through | none | none | none |
| unattached | none | none | one line on stderr |
| attached | the per-run MCP config | session (new ref only), MCP config, channel | none |

## Join menu (output of `enroll advance`)

| Field | Rule |
|---|---|
| Lead vacancy of P | The server's menu holds a join choice for P's `lead` |
| Project choice | Label `P (lead vacant)` or `P`; command per [contracts/enroll-menu-d133.md](contracts/enroll-menu-d133.md) |
| Role choices, lead vacant | `Lead P (vacant)` first; other open roles; the wait choice |
| Invariant | No join is sent by a command that does not name its role (D107) |
