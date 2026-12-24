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
| Inputs | provider, hat, origin, executable; nothing else |
| Bytes | provider frontmatter; `# agent-bus`; `Hat: `H`. Origin: `URL`. Executable: `P`.`; shared text; provider section |
| Invariant | Same binary and inputs give the same bytes (NFR-002) |
| Target | Claude: `<tree>/skills/agent-bus/SKILL.md`. Codex: `<home>/.agents/skills/agent-bus/SKILL.md` |
| Mode | owner-only (0600; created parents 0700; the platform owner check on Windows) |
| Containment | every component from the selected root to the file is a real directory or file |

States of a target at install: `absent → created`; `same bytes, owner-only → unchanged`; `same bytes, loose mode → repaired`; `different → replaced` (after a verified backup).

## Skill backup

| Field | Rule |
|---|---|
| Path | `<client state dir>/skill-backups/<provider>-<12 hex>.md`; the hex is the start of the old content's SHA-256. Never under a skills tree. |
| Mode | owner-only |
| Invariant | Written and read back before the target is replaced; if that fails the target is untouched; never removed by the installer |

## Alias block

| Field | Rule |
|---|---|
| Lines | start marker, `alias claude=<Q>`, end marker; `<Q>` quotes the executable and `claude` as words, then the whole as the alias value |
| File | zsh: `$ZDOTDIR/.zshrc`, else `<home>/.zshrc`; bash: `<home>/.bashrc` |
| States | `offered` (not written), `applied`, `unchanged`, `unavailable` (Windows) |
| Invariant | At most one block per file; bytes outside the block never change; written only under `--alias` |

## Conversation ref

| Source | Value |
|---|---|
| Plain `agent-bus claude` | A new ref; also Claude's session id |
| `--session-id <uuid>` or `--resume <uuid>` | That id |
| `--continue`, bare `--resume`, `--fork-session` | None: no channel |
| Codex | `CODEX_THREAD_ID`, else the ref the operator gives |

Inside a Claude session the launcher attached, the ref is the value of `AGENT_BUS_CONVERSATION`. Every other child the launcher starts has that variable removed.

## Agent registration

| Field | Rule |
|---|---|
| Owner | The existing `identity.register` operation; the installer only calls it |
| States in the install output | `present` (a base credential exists), `registered`, `missing` (with the command to run) |
| Invariant | The registration secret is read from its file by that operation and appears in no output or written file. The operator bearer and the base credential stay separate entries. |

## Per-run MCP config

| Field | Rule |
|---|---|
| Path | `<client state dir>/claude/<ref>.json` |
| Content | `{"mcpServers":{"agent-bus":{"command":"<P>","args":["attach","--conversation","<ref>"],"env":{}}}}` |
| Mode | 0600; directory 0700 |
| Writer | The launcher only, at each attached start |
| Expiry | Removed by any later attached start once older than 30 days. The prune touches only regular files named `<uuid>.json` in the verified, owner-only launcher directory. |
| Invariant | Holds no credential |

## Launch plan (in memory)

One of three modes, decided from the args and whether standard output is a terminal.

| Mode | Files written | Flags added | Output |
|---|---|---|---|
| pass-through | none | none | none |
| unattached | none | none | one line on stderr |
| attached | the per-run MCP config | session (new ref only), MCP config, channel | none |

Only the attached mode sets `AGENT_BUS_CONVERSATION`; the other two remove it.

## Join menu (output of `enroll advance`)

| Field | Rule |
|---|---|
| Lead vacancy of P | The server's menu holds a join choice for P's `lead` |
| Project choice | Label `P (lead vacant)` or `P`; command per [contracts/enroll-menu-d133.md](contracts/enroll-menu-d133.md) |
| Role choices, lead vacant | `Lead P (vacant)` first; other open roles; the wait choice |
| Worker shortcut | Only for a fresh or demonstrably unscoped join: no digest, no remembered request or cancel marker, no named scope |
| Invariant | No join is sent by a command that does not name its role (D107) |
