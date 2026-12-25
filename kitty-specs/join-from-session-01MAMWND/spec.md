# Mission Specification: Join from a session: installer, launcher and project-then-role menu

**Mission Branch**: `kitty/mission-join-from-session-01MAMWND`
**Target Branch**: `feat/join-from-session`
**Created**: 2026-12-24
**Status**: Draft
**Input**: Slices S1 and S2 of the join design (step 2), as the requirement set the lead confirmed on 2026-12-24, with the lead's corrections applied. Base: main 340b8e50.

## Summary

One command, run by the operator, sets a machine up for Claude and Codex. It writes the agent-bus skill for each provider and one `/agent-bus` entry, and it provides a launcher, `agent-bus claude`, that starts a Claude session with the bus channel. The installer offers a `claude` alias for the launcher and never applies it silently.

In a session, `/agent-bus` enrols through numbered choices: the project first, then the role. Lead is offered only while it is vacant. Otherwise the agent joins as a worker with no further question.

This mission covers S1 (installer and launcher) and S2 (join menu) only.

## Resolved decisions

Each is Kent's decision, relayed by the lead, 2026-12-24.

- **D1** (decision 01MAMWNY54EM2RZ8YQ8716YCQF): a project-lead join has no enforced approval by default. The skill tells the agent to ask the operator before taking lead and never to pick lead alone. The per-role approval setting stays the admin's switch. Kent accepted that the bus cannot tell who picked.
- **D2** (decision 01MAMWP0FKNXGAJ84AGDA660WJ): every Claude session gets the channel through the `agent-bus claude` launcher, plus a `claude` alias that the installer offers and never applies silently. Kent's dotfiles are not edited; the PR report gives the exact edit.
- **D3** (decision 01MAMWP2TCQHBBXNWFACWAPZMS): the numbered menu is the bare agent's whole exchange. A bare agent sends no free-form messages.

The lead also accepted three points as made (message m-ro80av6eafwzfx6325i840sfw6, 2026-12-24):

- The planned standalone `install skill` command (freeze row D91) coexists. It stays deferred and will share this mission's renderer when it is built.
- The Codex skill is installed under `~/.agents/skills`.
- The launcher runs the session in the current directory.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Set up a machine and join an empty project as lead (Priority: P1)

The operator sets up a machine with one command, starts Claude through the launcher, and joins a project whose lead is vacant.

**Why this priority**: This is the whole path a new machine takes. Today the skill is copied by hand and no plain start gets the channel.

**Independent Test**: In a throwaway HOME with scratch client, Claude-config and rc locations, run the installer, start `agent-bus claude`, type `/agent-bus`, and join a project with a vacant lead.

**Acceptance Scenarios**:

1. **Given** a scratch HOME with nothing installed, **When** the operator runs `agent-bus install configure --agents claude,codex` with the usual origin, hat, machine and trust-root inputs (the registration secret is passed by file path), **Then** the output lists every file written: the client configuration as today, the Claude skill, the Codex skill, and at most one Claude command file. It also shows the exact `claude` alias line and the rc file it belongs in, and says the alias was not applied.
2. **Given** the install finished, **When** the operator runs `agent-bus claude` in any directory, **Then** Claude starts in that directory and shows its development-channel warning, and the operator accepts it.
3. **Given** the session is running, **When** the operator opens the slash-command picker and types `/agent-bus`, **Then** exactly one `/agent-bus` entry is shown.
4. **Given** the operator ran `/agent-bus` and more than one project is open, **When** the agent enrols, **Then** it says it is connected to the origin as a bare agent on no project, and shows a numbered list of projects. Each project with a vacant lead is labelled, for example `vikunja (lead vacant)`. "Wait to be assigned" is the last entry.
5. **Given** the project list, **When** the operator picks a project whose lead role is published and vacant, **Then** the agent shows numbered role choices: "Lead vikunja (vacant)" first, then every other published role with room, then "Wait to be assigned". No role is chosen by default.
6. **Given** the role choices, **When** the operator picks lead, **Then** the agent joins as lead, shows the project instructions and acknowledges the digest as today. The agent takes lead only because the operator picked it (D1).

---

### User Story 2 - A second session joins as worker with no role question (Priority: P1)

With the lead held, another session on the same or another machine joins the same project.

**Why this priority**: Most joins are workers. They must not be asked a question that has only one sensible answer.

**Independent Test**: With the lead of a project held, start a second session, type `/agent-bus`, pick the project, and see the agent join as worker without a role menu.

**Acceptance Scenarios**:

1. **Given** the project's lead is held, **When** the operator picks that project, **Then** the agent joins as worker with no second question, and lead is not offered.
2. **Given** the project's lead is held, **When** the project list is shown, **Then** that project's label carries no "lead vacant" note.

---

### User Story 3 - Codex joins with the skill and no channel (Priority: P2)

The operator starts Codex as usual and invokes the skill.

**Why this priority**: Codex is the second provider on every machine. It gets the same join, without the channel.

**Independent Test**: After the install in the scratch HOME, start Codex, invoke `$agent-bus`, and walk the same project-then-role choices.

**Acceptance Scenarios**:

1. **Given** the install ran with `codex` named, **When** the operator starts Codex and invokes `$agent-bus`, **Then** Codex loads the installed skill and enrols through the same numbered choices: project, then role, with the same lead and worker rules as Claude.
2. **Given** Codex has joined, **When** work arrives, **Then** Codex reads it by hand as its skill section says. No channel and no wake is set up for Codex.

---

### User Story 4 - Everyday `claude` keeps working behind the alias (Priority: P2)

The operator accepts the alias, so `claude` now means `agent-bus claude`.

**Why this priority**: The launcher becomes the operator's everyday `claude`. If it breaks any normal use, the operator removes it.

**Independent Test**: With the alias applied in a scratch rc file, run each normal form of `claude` and compare what the real `claude` program received.

**Acceptance Scenarios**:

1. **Given** the operator has other MCP servers and connectors configured, **When** they run `claude`, **Then** those servers and connectors still work and the bus server is present as well.
2. **Given** the alias, **When** the operator runs `claude` with their own flags, **Then** every flag reaches Claude unchanged.
3. **Given** the alias, **When** the operator runs `claude --resume <id>`, `claude --continue` or `claude --session-id <id>`, **Then** the session starts as it would without the launcher, and Claude never receives a second session identifier.
4. **Given** the alias, **When** the operator runs a subcommand (`claude mcp list`, `claude doctor`, `claude update`) or a non-interactive `claude -p "..."`, **Then** it runs exactly as it would without the launcher, with the same output and exit code.

---

### User Story 5 - Run the installer again, or over a hand-copied skill (Priority: P3)

The operator re-runs the installer, or runs it on a machine where the skill was copied by hand.

**Why this priority**: Today's machines carry a hand-copied skill. A re-run must be safe and must not lose it.

**Independent Test**: Run the installer twice with the same inputs; then place a different skill file and run it again.

**Acceptance Scenarios**:

1. **Given** a finished install, **When** the operator runs the same command again, **Then** no file changes and the output reports `unchanged`.
2. **Given** a skill or command file that differs and was not written by the installer, **When** the installer runs, **Then** it backs the file up next to the original, replaces it, and reports the backup path.
3. **Given** a finished install, **When** the operator runs it again with `--alias`, **Then** the rc file gains one marked block. A further run with `--alias` adds nothing.

### Edge Cases

- **One open project.** The project is inferred as today, so the operator sees the role step (or the worker join) directly.
- **Lead role not published in the project.** Nothing changes: a first call defaults to worker.
- **Explicit role.** A call that names a role explicitly behaves as today, whether or not lead is vacant.
- **Windows.** The launcher starts `claude` and waits for it, and returns its exit code. The alias is not offered; the output says so.
- **`claude` not found.** The launcher reports that `claude` is not on the path and exits non-zero.

### Known limits (noted, not built for)

- Two sessions pick a vacant lead at the same moment: the second gets today's full-role answer and picks again. No new handling.
- `claude --continue`, and `claude --resume` with no id, do not tell the launcher the conversation before the start. If the launcher cannot attach the bus in that case, the session still starts and the launcher says in one line that the bus is not attached. The plan decides whether attaching is cheap.
- The operator already has their own MCP server named `agent-bus`: not handled.
- The launcher is run on a machine where the client was never configured: it reports the error; it does not fall back to plain `claude`.
  - *Correction, 2026-12-24 (lead rulings m-q878h6ryrg2fopgu7xhxejql6t and m-8bp62706r16vosoj5aoycgy8w7):* this is superseded. Any attach failure, including a never-configured client, starts plain `claude` unchanged, writes nothing, and prints one stderr line: `agent-bus: bus not connected (<code>); starting claude without it.` A bus fault never stops the operator starting `claude`.
- The `--alias` flag writes only to the rc files of the shells the plan names. Other shells get the printed line only.
- The bus cannot tell whether the operator or the agent picked lead (accepted in D1).

## Requirements *(mandatory)*

### Functional Requirements

The "User Story" column holds the requirement text.

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Embedded, deterministic skill rendering | The binary embeds the skill sources: shared, claude and codex. It renders each provider's SKILL.md in this order: frontmatter, then the header (hat and the absolute executable), then the shared text, then the provider section. These are D91's rendering rules. Identical inputs give identical bytes. | High | Open | [build] | no |
| FR-002 | Installer writes each provider's skill and one entry | `install configure --agents claude,codex` (or one of them) writes the skill and the provider entry for each named provider. Claude: `skills/agent-bus/SKILL.md` under `$CLAUDE_CONFIG_DIR`, else `~/.claude`. A Claude session then shows exactly one `/agent-bus` entry: `commands/agent-bus.md` is written only if the skill alone does not give that entry, and the plan checks which holds against the installed Claude. Codex: `~/.agents/skills/agent-bus/SKILL.md`, invoked as `$agent-bus`; the plan checks the path and the invocation against the installed Codex, read-only. One run writes to one Claude config tree and the output names it. Files are written owner-only and atomically. Without `--agents`, the command behaves as today. | High | Open | [build] | no |
| FR-003 | Repeat run and backup | A second run with the same inputs changes no file and reports `unchanged`. If an existing skill or command file differs and was not written by the installer, the installer backs it up ~~next to the file~~ to `<client state dir>/skill-backups/<provider>-<12hex>.md` before replacing it, and reports the backup path. A file with the right bytes whose mode lets others read or write it is rewritten owner-only and reported as `repaired`. (Corrected 2026-12-24; see the note below this table.) | High | Open | [build] | no |
| FR-004 | `agent-bus claude` launcher | `agent-bus claude [args...]` is a new operator-class command. For an interactive start it mints a conversation ref, writes a per-run MCP config (owner-only, under the client state directory) that names only the bus server, and runs the `claude` program with that ref as the session id, that MCP config added to the operator's own MCP servers, the channel flags, and the operator's args. It does not pass `--strict-mcp-config`. `agent-bus claude --resume <ref>` resumes that conversation instead of minting one. The session runs in the current directory: it is a plain session, not a seat, so D101 does not apply. | High | Open | [build] | no |
| FR-005 | Offered `claude` alias | The installer offers the `claude` alias and never applies it silently. The output names the exact line and the rc file it belongs in. Only an explicit `--alias` flag writes it, as one marked block, and a repeat run adds nothing. | High | Open | [build] | no |
| FR-006 | No credential in any output | Neither the installer nor the launcher prints or writes a credential into the skill, the command file, the MCP config, the alias block or the command output. A no-secrets test covers each of these outputs. | High | Open | [build] | yes: paired with the FR-002 and FR-004 checks on the same fixture, which prove each output exists |
| FR-007 | Role choices with a vacant lead | At the enrol role boundary, when the project's lead role is published and vacant, the choices are "Lead P (vacant)", then the other published roles with room, then "Wait to be assigned". The first-call worker default does not apply in this case. When lead is held, D107 is unchanged: a first call defaults to worker and lead is not offered. | High | Open | [build] | no |
| FR-008 | Project labels show a vacant lead | Project-boundary labels show whether the lead is vacant, for example `vikunja (lead vacant)`. A project whose lead is held or not published carries no such note. | Medium | Open | [build] | no |
| FR-009 | Skill says ask before taking lead | The skill tells the agent to ask the operator before taking lead and never to pick lead alone (D1). A wording test on the skill sources checks it. | High | Open | [build] | no |
| FR-010 | Freeze row D133 | A new freeze row, D133, amends D107 (the menu and the worker default) and the slice-1 surfaces sentence "Lead appears only as an explicit `--role lead` command". It records `install configure --agents` and `--alias` with the new output fields, and adds the `claude` command. D91's standalone `install skill` stays deferred. The amended rows gain "Amended by D133". The freeze pins, schemas and vectors are updated, and size caps are raised only by the measured delta, with the reason, in the same commit. | High | Open | [build] | no |
| FR-011 | Normal `claude` use does not break | With the alias in place: the operator's args pass through unchanged; `--resume`, `--continue` and an explicit `--session-id` never collide with a minted ref (the launcher mints none and adds no second session identifier); subcommands (`mcp`, `doctor`, `update` and the rest) and non-interactive `-p` runs reach `claude` with exactly the operator's args and nothing added, and return its exit code. | High | Open | [build] | no |

**Correction to FR-003 (2026-12-24).** FR-003 first said that a backup goes "next to the file". The lead's condition (agent bus m-9juljacdukah35aj7kmea8btek, 2026-12-24) is that a backup must never be listed as a second skill, and a file beside `SKILL.md` in a skills tree could be. So a backup now goes to `<client state dir>/skill-backups/<provider>-<12hex>.md`, outside every skills tree, as the plan says (research.md R12, with the reasons in R10). The plan also adds the `repaired` result: same bytes, loose mode, rewritten owner-only. The words "next to the original" in User Story 5, scenario 2, are read the same way. SC-005 is unchanged: the backup path is still shown.

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Owner-only files | 100% of the files the installer and the launcher write (skills, command file, per-run MCP config) are readable and writable by the owner only (mode 0600 on Linux and macOS; parents the mission creates are 0700). | Security | High | Open |
| NFR-002 | Byte-stable output | Two renders of a provider's skill from the same inputs differ in 0 bytes, and a repeat install changes 0 files. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Lean delivery | Fix only what stops use or loses data or credentials. Rare edge cases are noted under known limits, not built for. Fixtures cover only behaviour the operator sees. | Process | High | Open |
| C-002 | No live host changes | Nothing is installed or changed on a live host. The installer is tried only in a throwaway HOME, with scratch client, Claude-config and rc locations. | Operational | High | Open |
| C-003 | Skill text names no admin command | Skill and command text never names an admin command (the existing skill-text guard). The skill therefore does not mention the installer, and the `claude` command is operator-class. | Technical | High | Open |
| C-004 | Platforms | Linux, macOS and Windows. On Windows the launcher spawns `claude` and waits, and the alias offer is skipped with a note. | Technical | High | Open |
| C-005 | Kent's dotfiles are not edited | Kent's dotfiles `claude` wrapper is not edited. The PR report gives the exact edit (D2). | Process | High | Open |
| C-006 | PR report covers several config trees | The PR report says what the operator does when there is more than one Claude config tree (`CLAUDE_CONFIG_DIR`). | Process | Medium | Open |
| C-007 | Scope | Only S1 and S2 of the join design. See Out of scope. | Scope | High | Open |

### Key Entities

- **Skill sources**: the shared text and the Claude and Codex sections, embedded in the binary. One rendered SKILL.md per provider.
- **Provider entry**: what makes the skill invocable: `/agent-bus` in Claude, `$agent-bus` in Codex.
- **Conversation ref**: the identifier of one session's bus conversation. For Claude it is the session id.
- **Per-run MCP config**: one owner-only file per launcher run, naming the bus server for that conversation.
- **Alias block**: one marked block in an rc file that points `claude` at the launcher.
- **Join menu**: numbered choices at two boundaries, project and then role.
- **Lead vacancy**: the project publishes a lead role and it has room under the existing occupancy rule.

## Out of scope

- S3 (names and seats at join), S4 (program lead) and S5 (role pages).
- Free-form messages from a bare agent (D3; join requests are agent-bus#225).
- Codex wake and Codex launcher parity (agent-bus#200).
- The standalone `install skill` command (D91).
- Seat counts in project labels, and a per-project seat limit.

## Open for the plan (no ruling needed)

- Where a Codex session gets its conversation ref, since it has no launcher. Proposal: the skill tells Codex to use the ref the operator gives, or to run a mint command. The plan picks the smaller option.
- Whether the Claude user skill alone gives `/agent-bus` (FR-002), checked against the installed Claude.
- The Codex skill path and invocation (FR-002), checked against the installed Codex, read-only.
- How the launcher tells an interactive start from a subcommand or a non-interactive run (FR-011).

## Assumptions

- Claude loads an added MCP config alongside the operator's own servers when `--strict-mcp-config` is absent.
- The conversation ref is a valid Claude session id, as it is for seats today.
- An operator with several Claude config trees runs the installer once per tree; the PR report states the exact steps (C-006).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In a scratch HOME, one install command followed by `agent-bus claude` and `/agent-bus` brings the operator to the project list, with no file copied or edited by hand. — [build] · no-op passable: no
- **SC-002**: The Claude picker shows exactly one `/agent-bus` entry after the install. — [build] · no-op passable: no
- **SC-003**: Joining a project with a vacant lead shows "Lead P (vacant)" as the first choice; a second session joining the same project becomes a worker with zero role questions. — [build] · no-op passable: no
- **SC-004**: With the alias applied, each of these runs as it does without the launcher: the operator's own flags, `--resume`, `--continue`, `--session-id`, a subcommand, and `-p`. The operator's other MCP servers still appear in the session. — [build] · no-op passable: no
- **SC-005**: A second install with the same inputs reports `unchanged`; a hand-copied skill is backed up and the backup path is shown. — [build] · no-op passable: no
- **SC-006**: No credential appears in any file the installer or launcher writes for the skill, command, MCP config or alias, or in their output. — [build] · no-op passable: yes, paired with SC-001 on the same fixture
- **SC-007**: Codex, started as usual, runs `$agent-bus` and reaches the same numbered choices. — [build] · no-op passable: no
