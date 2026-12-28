# Mission Specification: Codex uses the bus tools without per-command approval

**Mission Branch**: `kitty/mission-codex-bus-tools-no-prompts-01MAXA94` (target `feat/codex-bus-tools`, PR into `main`)
**Created**: 2026-12-28
**Status**: Draft
**Input**: Requirements from the requester (Kent, via the lead), agent-bus#429. Discovery interview skipped at the requester's instruction; the requirements below are the confirmed intent.

## Intent Summary

- **Primary actor**: a Codex seat (the model in a Codex session) doing everyday bus work: reading, sending, replying, acknowledging, and moving work items.
- **Trigger**: the seat calls a bus tool. Today every call stops at a Codex approval prompt (or is refused outright under `codex exec`), and the shell route fails inside Codex's sandbox with a misleading `unsafe_location` refusal.
- **Desired outcome**: the bus MCP tools are the one supported Codex route, and every everyday bus tool runs with no Codex approval prompt. Joining still goes through the operator's join form.
- **Invariant**: the installer never widens Codex's sandbox and never overrides a value the user set on a bus tool. Pre-approval covers exactly the listed tools.
- **Security property**: **pre-approval**, meaning which bus tools Codex runs without asking the operator. Every requirement that changes the pre-approved set is a change to this property and is reviewed as such.

## Settled facts (inputs to this mission)

- **Approval-mode probe**, codex-cli 0.171.0, Office4 Linux, 2026-12-28 (`codex exec`, read-only sandbox, fake MCP server, call log as ground truth):

  | `approval_mode` | Tool without readOnlyHint=true | Tool with readOnlyHint=true |
  |---|---|---|
  | (unset) | prompts (refused under exec) | runs |
  | `auto` | prompts | runs |
  | `writes` | prompts | runs |
  | `prompt` | prompts | prompts |
  | `approve` | **runs, no prompt** | runs |

  So the pre-approve value is `approve`. Interactive TUI behaviour, macOS and Windows are untested.
- **Join tools**: `join_form` and `join_acknowledge` already carry `approve` (D134). Codex does not prompt for them; the join form (an MCP elicitation the operator answers) is the operator's gate. They stay exactly as they are.
- **Root cause of #429**: Codex mounts the client config and state directories read-only. The bearer-store lock and the attempt files fail to open for write, and the client reports that I/O failure as `unsafe_location` (role `bearer_store` or `attempts`). The root-or-caller ownership rule that sees `nobody` inside the sandbox is used only by launcher and hosted-install paths, not by participant commands.
- **MCP route**: the bus MCP server runs outside Codex's command sandbox, so the read-only mounts and the network block do not apply to it.
- **Rulings**:
  - Lead, 2026-12-28: pre-approve `work_assign`, `message_reconcile` and `governance_acknowledge` (Kent ruled 2026-12-18 that seats acknowledge instruction changes themselves).
  - **Kent, 2026-12-27 (final): `wake_configure` keeps the Codex prompt. No `approval_mode` is written for it.** It is one entry in the installer's pre-approval list, so a later ruling is a one-entry flip. The D134 amendment records this ruling.
- **Tool list check**: `internal/wake/tools.go` serves 24 tools. They are the 21 pre-approved tools below, `wake_configure`, and the two join tools. No tool is missing from or extra to the requester's list.

### The pre-approval list

| Set | Tools | Codex behaviour after install |
|---|---|---|
| Pre-approved (21) | message_send, message_reply, reply_to_bus, message_read, message_ack, message_plan, message_delivery, message_reconcile, work_assign, work_begin, work_defer, work_finish, work_cancel, work_read, project_roster, session_status, governance_acknowledge, governance_inspect, governance_status, program_status, wake_status | Runs with no prompt |
| Not pre-approved (1) | wake_configure | Codex prompts, as today (Kent, 2026-12-27) |
| Unchanged join tools (2) | join_form, join_acknowledge | As today: no Codex prompt, and the operator answers the join form |

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Everyday bus work runs without prompts (Priority: P1)

A Codex seat on a machine where the operator ran `install configure --agents codex` reads its messages, replies, and finishes a work item. None of these calls stops at a Codex approval prompt.

**Why this priority**: this is #429. Without it, a Codex seat cannot work the bus unattended.

**Independent Test**: install into a scratch Codex home, start `codex exec` (which cannot answer prompts) with the installed entry, and call one writing pre-approved tool and one reading tool. Both reach the bus server. Then call `wake_configure`: Codex refuses it as needing approval.

**Acceptance Scenarios**:

1. **Given** a fresh install with `codex`, **When** the seat calls `message_send`, **Then** Codex runs it with no prompt and the bus server receives the call.
2. **Given** the same install, **When** the seat calls `wake_configure`, **Then** Codex asks for approval (refused under `codex exec`).
3. **Given** the same install, **When** the operator invokes `$agent-bus` to join, **Then** the join form appears and the operator answers it, exactly as before.

---

### User Story 2 - The operator's own settings survive a reinstall (Priority: P1)

An operator set `approval_mode = "prompt"` on `message_send` because they want to see every outgoing message. They run `install configure` again after an upgrade.

**Why this priority**: the installer owns the entry, but a user's choice on a tool is theirs. Overwriting it silently widens pre-approval behind their back.

**Independent Test**: seed a `config.toml` with the installer's entry and a user value on one tool, run configure twice, and diff the file.

**Acceptance Scenarios**:

1. **Given** a user-set `approval_mode` on any bus tool, **When** configure runs, **Then** that value is unchanged.
2. **Given** an entry written by the pre-mission installer (join tools only), **When** configure runs, **Then** the 21 pre-approved tools gain `approve`, and nothing the user set changes.
3. **Given** a just-configured file, **When** configure runs again, **Then** the file is byte-identical and no backup is made.

---

### User Story 3 - A refused write says what is wrong (Priority: P2)

A Codex seat tries the shell CLI for a write. The sandbox blocks the write to the client directories.

**Why this priority**: the misleading `unsafe_location` sent the #429 diagnosis toward file ownership. An honest refusal points straight at the fix.

**Independent Test**: run a writing CLI command against a client directory the process cannot write (for example inside `codex sandbox` in the default read-only mode, or a test fixture that makes the directory unwritable) and read the refusal.

**Acceptance Scenarios**:

1. **Given** a client config or state directory the process cannot write, **When** a command needs to write there, **Then** the refusal is a write or permission failure (not `unsafe_location`) and its `next_step` names the fix (use the MCP tools, or make the directory writable). *(Scope, 2026-12-28, post-plan r1 fold 2: "a command" is a participant command, that is one served by an MCP tool or a join tool, writing the bearer store, the attempt store or the client config; other commands keep `unsafe_location`. See plan.md.)* *(2026-12-28, post-plan r2 N3: "the client config" means the client config directory create; the client config file write is not reached by a participant command.)*
2. **Given** a location that is genuinely unsafe (wrong owner, a link, too-open mode), **When** a command uses it, **Then** it is still refused as `unsafe_location`, exactly as today.

---

### User Story 4 - Codex is told the supported route (Priority: P2)

A Codex seat reads the installed bus skill and uses the MCP tools for bus work, not the shell CLI. The operator can read in the docs what the shell route would need and what each setting would open.

**Independent Test**: read the installed Codex skill and the docs page.

**Acceptance Scenarios**:

1. **Given** a fresh install with `codex`, **When** the seat reads the installed skill, **Then** it is told to use the MCP tools and not the shell CLI for bus work.
2. **Given** the docs, **When** the operator looks up the shell route, **Then** it says the route is not set up by default and lists each setting with what it opens, plus the credential read limit.

### Edge Cases

- A user value on a tool the installer would pre-approve is kept, even `prompt` or `auto`.
- A user value on `wake_configure` (including `approve`) is kept. The installer writes nothing there.
- A user changed a join tool's `approve`: D134 already keeps the operator's values, and this mission does not change that.
- A tools subtable for a name the bus does not serve (an old or misspelled tool): handled as D134's rules say today unless the plan rules otherwise, and recorded in the D134 amendment.
- A server entry that is not the installer's (`foreign_entry`) is still refused before any write.
- A Codex home with no entry: the created entry carries 23 `approve` values (the 21 plus the two join tools) and none for `wake_configure`.

## Domain Language

| Term | Meaning | Avoid |
|---|---|---|
| Pre-approved tool | A bus tool whose subtable in Codex's config carries `approval_mode = "approve"`, so Codex runs it with no prompt | "auto-approved", "trusted tool" |
| Pre-approval list | The installer's single list of pre-approved tool names | |
| The join form | The MCP elicitation `join_form` shows the operator | "join prompt" (confusable with Codex's approval prompt) |
| Codex prompt | Codex's own approval request before running a tool | |
| Shell route | Codex running the `agent-bus` CLI through its command sandbox | |

## Requirements *(mandatory)*

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | MCP is the supported Codex route | As the bus owner, I want the MCP bus tools named as the one supported Codex route in the skill and the docs, so that seats and operators stop using the shell route. | High | Open | [build] | no |
| FR-002 | Pre-approve the everyday tools | As a Codex seat, I want `install configure` to write `approval_mode = "approve"` in the `[mcp_servers.agent-bus.tools.<t>]` subtable for each of the 21 tools in the pre-approval list, inside the entry it already owns, so that those tools run with no Codex prompt. | High | Open | [build] | no |
| FR-003 | wake_configure keeps the Codex prompt | As the operator, I want no `approval_mode` written for `wake_configure` (Kent's ruling of 2026-12-27, final, recorded in the D134 amendment), so that Codex still prompts for it. It is one entry in the pre-approval list's data, so a later ruling flips one entry. | High | Open | [build] | yes — a do-nothing change also writes nothing for it; paired with FR-002 on the same fixture, where the 21 tools gain `approve` and `wake_configure` does not |
| FR-004 | Joining is unchanged | As the operator, I want `join_form` and `join_acknowledge` to keep exactly their D134 entries and behaviour, so that I still answer the join form. | High | Open | [ratchet] | yes — paired with FR-002 on the same fixture |
| FR-005 | Proof by live probe | As the reviewer, I want the shipped value proved by a live probe on codex-cli 0.171.0 using the entry the installer actually writes: a writing pre-approved tool runs with no prompt under `codex exec`, and `wake_configure` is refused as needing approval, so that the requirement is shown by behaviour, not by config text. | High | Open | [build] | no |
| FR-006 | User values are never overwritten | As the operator, I want any `approval_mode` I set on any bus tool, join tools and `wake_configure` included, left unchanged by configure, so that my choices hold. | High | Open | [ratchet] | yes — paired with FR-002: on one fixture, a user value on one listed tool survives while the unset listed tools gain `approve` |
| FR-007 | Idempotent reinstall and upgrade | As the operator, I want a second configure to change nothing and make no backup, and a configure over a pre-mission entry to add the missing pre-approvals (case `replaced`, with D134's backup), so that upgrades converge. | High | Open | [build] | no |
| FR-008 | Removal stays as D133/D134 say | As the bus owner, I want uninstall and removal behaviour for the Codex entry to stay as D133/D134 define it, with the new subtables treated as part of the installer's entry, so that nothing new is left behind or removed unexpectedly. | Medium | Open | [ratchet] | yes — names existing behaviour; paired with the FR-007 fixture |
| FR-009 | Amend D133/D134 on record | As the bus owner, I want a freeze-log decision that amends D134 (and D133 where it applies) with the pre-approval list, Kent's 2026-12-27 `wake_configure` ruling, the user-value rule, the annotations change and the refusal change, so that the contract matches the code. | High | Open | [build] | no |
| FR-010 | readOnlyHint only on tools that change nothing | As a Codex seat, I want MCP `annotations.readOnlyHint = true` on exactly the read tools that do not modify their environment (the MCP definition), so that clients that honour the hint treat them correctly. The plan decides and records, per tool, whether session-lease renewal, cursors or delivery handover state count as a change; a tool that changes any of them does not get the hint. | Medium | Open | [build] | no |
| FR-011 | Honest refusal for a refused local write | As a Codex seat, I want a failed write to the client config or state directory (read-only mount, EROFS, EACCES) reported as a write or permission failure with a `next_step` that names the fix, so that the cause is clear. Which locations are accepted does not change. | High | Open | [build] | no |
| FR-012 | Skill says use the MCP tools | As a Codex seat, I want the installed Codex bus skill to tell me to use the MCP tools for bus work and not the shell CLI, so that I take the supported route. | High | Open | [build] | no |
| FR-013 | Document the shell route and the read limit | As the operator, I want the docs to say the shell route is not set up by default, list each Codex setting it would need with what that setting opens, and record the known limit that Codex's read-only sandbox can read the bus credential files (accepted by Kent, same-user trust boundary), so that I can decide knowingly. Docs only. | Medium | Open | [build] | no |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Exact pre-approval set | After a fresh install, exactly 23 tools carry `approve` (the 21 listed plus the two join tools) and 0 others; a test fails if the pre-approval list names a tool the server does not serve, or a served tool is in neither the list nor the held-out set. | Security | High | Open |
| NFR-002 | Idempotence | A second configure run produces 0 changed bytes and 0 backups. | Reliability | High | Open |
| NFR-003 | No secret in output | 0 bearer values, token paths or credential contents appear in any new refusal, next_step, doc or skill text. | Security | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | No sandbox widening | The installer writes no `sandbox_mode`, `writable_roots`, `network_access`, permission profile or other sandbox setting. | Security | High | Open |
| C-002 | No rules files | The installer writes no Codex rules file or `prefix_rule`. | Security | High | Open |
| C-003 | One owned entry | The installer still changes only the `[mcp_servers.agent-bus]` entry and its subtables, in the selected Codex home only (D134). | Technical | High | Open |
| C-004 | Accepted locations unchanged | No change to which client locations pass the location-safety checks. | Security | High | Open |
| C-005 | Credential read limit is docs only | The read-only sandbox's access to the credential files is documented, not fixed, in this mission. | Business | Medium | Open |

### Key Entities

- **Pre-approval list**: the installer's list of tool names that get `approve`; one entry per tool, `wake_configure` held out.
- **Codex server entry**: `[mcp_servers.agent-bus]` and its `tools.<t>` subtables in the selected `config.toml` (D134).
- **Tool descriptor annotations**: the MCP `annotations` member, today on the join tools only.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Under `codex exec` with the installed entry, 21 of 21 pre-approved tools pass Codex's approval gate with no prompt, and `wake_configure` is refused as needing approval. — [build] · no-op passable: no
- **SC-002**: An operator's pre-set value on a bus tool survives 2 consecutive reinstalls unchanged. — [ratchet] · no-op passable: yes — paired with SC-001 on the same fixture
- **SC-003**: A write blocked by a read-only client directory never reports `unsafe_location`, and its next step names the fix, in 2 of 2 tested paths (bearer store and attempts). — [build] · no-op passable: no
- **SC-004**: The installed Codex skill and the docs both name the MCP tools as the supported route. — [build] · no-op passable: no

## Assumptions

- codex-cli 0.171.0 is the reference version. The probe ran under `codex exec`; interactive TUI behaviour, macOS and Windows are untested and are recorded as known limits.
- Adding annotations to more descriptors changes the frozen slice-4a `mcp-tools.schema.json` and D134's statement that only the join tools carry annotations; FR-009 covers that amendment.
- The refusal code and shape for FR-011 (a new catalogued code, or a reason on an existing one) is a plan decision, subject to charter P6 (catalogued code, next step).

## Out of Scope

- Making the shell route work inside Codex (writable roots, network, rules).
- Closing the credential read limit.
- Pre-approving `wake_configure`.
