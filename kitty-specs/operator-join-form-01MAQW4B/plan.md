# Implementation Plan: Operator join form

**Branch**: `kitty/mission-operator-join-form-01MAQW4B` (lands on `feat/operator-join-form`, PR into `main`) | **Date**: 2026-12-26 | **Spec**: [spec.md](spec.md)
**Input**: `kitty-specs/operator-join-form-01MAQW4B/spec.md`

## Summary

`$agent-bus` in Codex, or `/agent-bus` in Claude Code, makes the model call one new MCP tool, `join_form`, served by the bus's own MCP server (`agent-bus attach`).
- The tool reads the session's join choices through a new read-only server operation, `join.choices`, which writes nothing.
- It shows the operator one form through MCP elicitation: one question listing every accepting project-and-role pair, in project order.
- Pairs that are not accepting are named in the form's text.
- On submit, the tool joins the exact pair through the existing scoped enrolment code and returns the enrolment result. The model reads the quoted instructions and calls a second pre-bind tool, `join_acknowledge`, with the digest. Claude Code then confirms the wake channel as today; Codex reaches `hand_polling`, served through the bus server.
- Cancel, decline, no form support, nothing accepting and already joined each return their own catalogued code, and none of them joins.

New plumbing:
- **The MCP server** learns to send a request to the client and wait for its reply. It records the client's declared capabilities, and it handles cancellation with a defined commit point.
- **Codex gets the bus's MCP server for the first time.** `install configure --agents codex` writes exactly the `[mcp_servers.agent-bus]` entry of the selected `CODEX_HOME` (D133 amended, lead ruling 2026-12-26). It replaces the legacy Python-bus entry with a backup, refuses anything else unrecognised, and keeps the rest of the file byte for byte.
- **The Codex server mode.** It takes the thread from the client-supplied `_meta.threadId` on each call, binds after the join, and serves the existing tools. Codex runs MCP servers outside its shell sandbox (probe, research R3), so this works without loosening the path checks that agent-bus#429 trips.

Post-plan review round 1 (Codex gpt-6.2-astra, high, 2026-12-26): CHANGES NEEDED, 12 findings, all folded below. Rulings on its four decision points: lead, 2026-12-26, m-edao8x268ab4v74n8uurpib9ej.

## Technical Context

**Language/Version**: Go 1.27.4 (repo toolchain `go1.27.4`), standard library only
**Primary Dependencies**: none new. The JSON-RPC over stdio stays hand-rolled in `internal/wake/mcp.go` (P12).
**Storage**: the existing local conversation state (`internal/cli` local store) and the bus server's membership records. No new stored state.
**Testing**: `go test` unit and acceptance tests (`internal/wake`, `internal/cli`, `internal/api`, `internal/install`), contract tests over the MCP tool schema and the codes catalogue, and an e2e rehearsal driving `agent-bus attach` as a scripted MCP client that answers elicitation. Then CI-faithful gates (`~/agent-bus-go/ci-faithful`). Real-client checks happen on the operator's machine in a scratch profile (quickstart.md).
**Target Platform**: Linux, macOS and Windows, matching the current attach builds. The Codex install path is tested on Linux.
**Project Type**: single Go module (`cmd/agent-bus`, `internal/...`)
**Performance Goals**: a form answer to a joined state in under 5 s on a local bus. The tool call is bounded by the client's tool timeout. Codex's `tool_timeout_sec` is set by the installer to 900 s, so an operator who takes time to answer does not lose the form.
**Constraints**: the C-001..C-005 constraints. Directive 6: the tool returns codes and next steps, and the model only relays. Line caps in `internal/buildgate/gates_test.go` move with documented deltas.
**Scale/Scope**: about 15 production files touched, 1 new read-only HTTP operation, 2 new MCP tools, about 8 new catalogue codes, 1 attach form, 1 installer path.

## Charter Check

| Principle | How the plan meets it |
| --- | --- |
| P1 Deterministic core, judgment at the edge | The tool builds the choices, shows the form, joins, and returns a code with a next command. The model triggers it and relays the result. The agent-facing step table is below. |
| P2 Contracts first | WP01 lands `join.choices` (HTTP and CLI schemas), the two tool descriptors with operation and output schemas, the outcome codes, `data.waits`, the attach form, and the freeze rows (a new D-row plus the D133 amendment), with contract tests, before any implementation WP. |
| P3 One writer | Joining still goes through `cli.EnrollAdvance` and the membership server. The tool writes nothing of its own. |
| P4 Explicit state machines | No new intent state. The form is a single request with three terminal answers (accept, decline, cancel), each mapped to one outcome. |
| P5 Idempotent | A rerun after any non-joined outcome starts fresh, because reading choices writes nothing. After a join it returns `already_joined`. The scoped join keeps the existing retry keys and recovery. A second identical install changes nothing. |
| P6 Honest results | Every outcome has a catalogued code and a next step. A missing form capability is reported as "form unavailable", never as a decline. |
| P8 Small surfaces | Two pre-bind tools (`join_form`, no arguments; `join_acknowledge`, one digest), one read-only operation (`join.choices`) and one attach form (`--provider codex`). No new enrol flag. |
| P9 API first | The tool calls the existing enrolment API through the CLI client. There is no private path. |
| P11 Least privilege | No new credential. The Codex entry carries only the profile directory and no token path. Only `join_form` and `join_acknowledge` are pre-approved. Values from the legacy entry never reach output. |
| P12 Few dependencies | No TOML or MCP library. The Codex entry is edited as a whole table, with every other line kept byte for byte, and read back through `codex mcp get` when Codex is on PATH. |
| P17 One self-contained system | Codex registration is a step in the bus's own installer, not a host script. |
| P18 Admin settings off agent surfaces | Not-accepting text says "not accepting more agents" and names no admin setting. This is pinned by the existing everyday-surface test. |
| Lean rule | A form cancelled after submit, a project that fills mid-form, and a model with a shell are notes with a one-line handling, not machinery. |

No violations. The not-a-security-boundary limit is stated in the docs (FR-012, C-005).

## Agent-facing steps (Directive 6)

| # | Step | Actor | Classification | Est. tokens |
| --- | --- | --- | --- | --- |
| 1 | Operator types `/agent-bus` (Claude) or `$agent-bus` (Codex). The skill says: call `join_form` with no arguments. | model | mechanical (one call) | ~150 |
| 2 | Form shown and answered | operator | judgment (operator) | 0 |
| 3 | Tool result relayed: code, message, next step | model | mechanical | ~250 |
| 4 | On boundary `acknowledgement`: read the quoted instructions, then call `join_acknowledge` with the digest the result names | model | judgment (reading) + mechanical | instructions + ~150 |
| 5 | Claude: answer the wake-confirm prompt as today. Codex: boundary `hand_polling`; read the inbox with the `message_read` tool. | model | mechanical | ~150 |

No step asks the model to choose a project or role, or to name a conversation.

## Design decisions

Full rationale is in [research.md](research.md). PR-n refers to post-plan review round 1 finding n.

- **D1, one form with one question** (unchanged). The question lists `project · role` pairs: projects in the operator's project order, and within a project, lead first, then the other roles in the server's order. There is one elicitation round, so the Codex mid-call turn end cannot cancel a second form, and NFR-003 holds with one submission.
- **D2, choices come from the new read-only `join.choices`** (PR-1, ruling 3).
  - It takes the agent credential and returns, for every published role of every project the agent may see, `{project, role, accepting, reason}`. The reason is one of `lead_taken`, `role_full` or `not_open`, and it is computed by the same policy and occupancy code as the join menu (`internal/membership/choices.go`).
  - It writes nothing: no intent, no supersede, no waiting-pool entry. A test checks that the store revision and every intent are unchanged.
  - The form lists the accepting pairs as options, and its message lists the rest ("Not accepting more agents: P · lead (taken), Q · worker (full)").
  - With no accepting pair, no form is shown. The result is `join_not_accepting`, with the full list in `data` and in the message, so the operator sees all of them in the relayed text (spec edge case, reconciled).
- **D3, the write happens only after the operator accepts an exact listed pair.**
  - The tool runs scoped `cli.EnrollAdvance` with `--project P --role R` (`--role lead` for a lead pick, ruling 5) in the server process. The tool never runs an unscoped advance.
  - The boundaries of the result are mapped (PR-8):
    - `acknowledgement`: returned with the instructions and the `join_acknowledge` step.
    - `ready` and `channel`: returned as is.
    - `approval`, from a role whose admin policy needs approval: returned as operator work, with no model step.
    - `workspace`, for an unmapped clone: operator work, using the existing map command.
    - `role` (the pair filled meanwhile), or a `state_conflict` naming another scope: `join_choice_stale`, with the next step "run /agent-bus again". Commands that would continue another scope are never handed to the model.
  - In the Claude launcher session (`attach --wait-for-join`), the waiting supervisor adopts the session after the join, as it does today (agent-bus#428 path). This is unchanged.
- **D3a, the pre-bind acknowledgement `join_acknowledge`** (PR-3).
  - It takes `digest`. It runs `cli.EnrollAdvance` with the same accepted `--project` and `--role` and `--digest D` for this server's conversation, which is the same path as today's CLI `--digest` run (`enroll.go:424-447`).
  - It succeeds only after a `join_form` accept in this server process presented that digest. Otherwise it returns `join_acknowledge_unexpected`, and nothing changes.
  - The channel `governance_acknowledge` and its nonce check are unchanged.
  - The result is the enrolment result: `channel` for Claude (the confirm prompt follows) or `hand_polling` for Codex.
- **D4, the single-project auto-pick ends only for a fresh, wholly unscoped run** (PR-9, open decision 1). `enroll advance` with neither `--project` nor `--role`, no `--digest`, and no remembered request returns `choice_required` even for one project (`enroll.go:678`). Role-only commands, a remembered scope, digest continuations and retries are unchanged, and so is the project-only conditional worker default (D107/D133).
- **D5, status entries are not choices** (agent-bus#430 items 1 and 2; PR-9).
  - In the `enroll advance` projection only, command-less waits move from `data.choices` to `data.waits`.
  - The server's menu and the supervisor's all-full detection are unchanged.
  - The renderers (`renderEnroll`, wake `choiceLines` and `joinMenu`) number only entries with a command, print waits as status lines, and drop the `(agent)` and `(operator)` tags. They keep the "The operator runs this with `!`" instruction for commands only the operator may run.
- **D6, MCP outbound requests and cancellation** (PR-7).
  - `mcpPeer` gets one shared, pointer-held registry: an id counter for outbound requests (`bus-<n>`), the pending replies, and the in-flight `tools/call` ids with their cancel functions. The call is registered before the worker starts.
  - The reader handles responses (`result` or `error` with no method), which today get -32600, and `notifications/cancelled`.
  - `initialize` records whether the client declared `capabilities.elicitation.form`. The `initialize` result is unchanged.
  - **Commit point:** a valid listed accept and a cancel race once, under the conversation's join lock.
    - If cancel wins, the answer is dropped and nothing is written.
    - If the accept wins, the scoped advance starts and a later cancel does not stop it. If its reply is lost, the existing attempt recovery reports `outcome_unknown` or recovers on the next call; it never reports "nothing joined".
  - A second `join_form` while one is open is refused (`join_form_busy`).
  - A reply with an unknown id is dropped.
- **D7, Codex entry written by the installer** (ruling 2; PR-6). `install configure --agents codex` acts only on the `CODEX_HOME` it runs for (`$CODEX_HOME`, else `<home>/.codex`).
  - **Preflight:** read `config.toml` and locate every line that belongs to `mcp_servers.agent-bus`, including its subtables (`[mcp_servers.agent-bus]`, `[mcp_servers.agent-bus.<x>]` and `[mcp_servers.agent-bus.tools.<t>]`).
  - **Cases:**
    1. No entry: append the new entry.
    2. The entry this installer wrote: replace it if it differs; if it is identical, change nothing (a second install is a no-op).
    3. The legacy Python-bus entry, recognised by its `command` running a Python interpreter and `args` containing `agent_bus.cli` and `mcp`: back the whole file up to `<client state dir>/codex-config-backups/config.toml.<UTC stamp>` (0600), replace the whole entry including subtables, and report `replaced_legacy: true`.
    4. Anything else, including an inline-table or dotted-key definition: refuse `unsafe_location` with role `codex_config` and the reason (`foreign_entry` or `unsupported_form`), and change nothing.
  - **The new entry:**
    - `command = <exe>`, `args = ["attach", "--provider", "codex"]`.
    - `env = {AGENT_BUS_CLIENT_DIR = <selected client dir>}`, so the filtered server environment opens the hat that was installed (PR-5). This is a profile directory, not a token path.
    - `tool_timeout_sec = 900`.
    - `[mcp_servers.agent-bus.tools.join_form]` and `[mcp_servers.agent-bus.tools.join_acknowledge]`, each with `approval_mode = "approve"`. Every other tool keeps Codex's normal approval (ruling 4).
  - **The write** is atomic (temp file plus rename) and keeps the file's mode. Every byte outside the entry is preserved.
  - **Readback:** with `codex` on PATH, `codex mcp get agent-bus --json` must show the command and args. Without it, the step is reported `could_not_check`.
  - **Output** names the file, the case and the backup path. It never shows values from the old entry: no env value, path or token path appears in output or tests, and test fixtures use `example-` values.
  - D133's "No provider authentication or settings file is read or written" is amended to except exactly this entry.
- **D8, the Codex server mode, `attach --provider codex`** (PR-2, ruling 4).
  - The server starts with no conversation. Each `tools/call` carries the client-supplied `_meta.threadId`.
  - The first call with a valid thread id fixes the conversation for the process and takes the existing conversation hold (`attach_hold.go`).
  - A call with the id missing is refused (`request_invalid`) before any credential lookup; one with a different id gets `state_conflict`.
  - There is no `conversation` argument on any tool.
  - After `join_acknowledge`, or on the first call for a conversation that already has a saved session, the server binds that session (`BindSession`) and serves the existing 22 tools, with Codex's normal approval for each.
  - Readiness is `hand_polling`. No channel notifications are sent to Codex.
  - A cancelled form leaves the server unbound, so the next `$agent-bus` proceeds.
- **D9, no form possible** (PR-11).
  - No form capability declared: `join_form_unavailable`.
  - Cancel and decline are defined by the signal the server receives: `join_cancelled` and `join_declined`. Both next steps include "If no form appeared, this session cannot show one: run it in an interactive session, or the operator runs `agent-bus enroll advance --conversation C --project P --role R`."
  - Plain `claude` has no bus server, so the tool does not exist. The skill says: if `join_form` is not available, tell the operator to start the session with `agent-bus claude` (an operator command), and join nothing. In Codex the skill says: if `join_form` is not available, the bus is not set up for Codex in this Codex home, so ask the operator to set it up (operator docs: README and `docs/concepts.md`), and join nothing. Skill text never names an admin command (P18; analysis C1, 2026-12-26). The install command lives in the operator docs only.
- **D10, already joined.** If the conversation already has a session, `join_form` returns `join_already_joined` with the `session status` command and shows no form.
- **D11, the entry point** (PR-4, ruling 1). The Claude skill keeps `/agent-bus`, and Codex keeps `$agent-bus` (D133's file table). Both skill texts say to call `join_form` on invocation and never before. The silent Claude waiter and the ordinary and launch-id attach paths are unchanged. The literal entry in a scratch Codex TUI is checked before WP01 freezes the surface (research R8).


### Round-2 folds (post-plan review round 2, Codex gpt-6.2-astra, high, 2026-12-26: CHANGES NEEDED; folded without a third round, lead to accept)

These amend the decisions above. Where they differ, these govern. R2-n refers to round-2 items.

- **R2-3a (D3a).** The accepted pair records the presented intent ID along with the project, role and digest. `join_acknowledge` checks all four and refuses a replacement intent (`join_acknowledge_unexpected`). Every joined result in Codex mode binds the server, including a recovery that `join_form` itself returns. A Claude channel command is never handed to a Codex session; Codex mode returns `hand_polling`.
- **R2-5 (D7, profile).** The installer's own path resolution names the variables written into the entry's `env` table. That is `AGENT_BUS_CLIENT_DIR` when the install resolved through it, otherwise `XDG_CONFIG_HOME` and `XDG_STATE_HOME` as resolved (only those that are set), otherwise nothing, since HOME passes through. So the server opens the same config and state directories as the install, including a split XDG profile. The Codex rehearsal uses a split XDG profile with a different default profile present.
- **R2-6 (D7, operator policy).** On reinstall, existing `approval_mode` values in the entry's `tools.*` subtables are kept as the operator left them, and only `command`, `args`, `env` and `tool_timeout_sec` are rewritten. An entry otherwise ours but with keys the installer does not write is refused as `unsupported_form`, and nothing changes.
- **R2-8 (D3).** A pending offer that matches the accepted pair is accepted with that pair; the command is not handed to the model. A conflicting pending intent for another scope returns `join_choice_conflict` as operator work, carrying the existing cancel command for the operator. Reopening the form does not loop on it.
- **R2-new1 (safety, WP07 first commit).** The shared installer test fixture (`internal/install/agentskills_test.go:58-84`) pins `CODEX_HOME` to the test's temp dir, and its write-path allowlist (`:482`) adds the Codex config and backup paths. This lands before, or in the same commit as, the D7 writer, so no test run can touch a real Codex home.
- **R2-new2 (D2).** `join.choices` computes accepting from the admission occupancy (`internal/membership/occupancy.go:84`), which counts reservations and the reduced limit for roles with active commitments, not from the menu's holder count. The membership owning test covers a reserved last slot.
- **R2-new3 (D2, outcome).** `join_not_accepting` keeps its fixed catalogue message (the envelope's 300-character limit). The complete ordered list goes only in `data.pairs`, and the skill tells the model to relay every row.
- **R2-new4 (WP01).** The `install.configure` result schema gains `data.codex_config` (`{file, case, backup?}`) and, in its refusal branch, the role `codex_config` with the reasons `foreign_entry` and `unsupported_form`. Both are frozen in WP01 and validated by the installer fixture.


### Task-time rulings (orchestrator, 2026-12-26, while the tasks were written)

These settle the points the task author raised. They govern the WP prompts.

- **T-1.** The reason value is `not_open` everywhere. WP02 does not invent a policy state that produces it; it is reserved.
- **T-2.** The accepted pair is `{project, role, intent_id, digest_presented}` (R2-3a, data-model.md).
- **T-3.** `data.codex_config` is `{file, case, backup?, readback}`.
  - `case` is one of `created`, `unchanged`, `replaced` or `replaced_legacy`. Quickstart's `replaced_legacy: true` means `case = replaced_legacy`.
  - `readback` is one of `verified`, `could_not_check` or `mismatch`.
  - A `mismatch` is a refusal (`unsafe_location`, role `codex_config`, reason `readback_mismatch`) after the write. The backup path is named, so the operator can restore.
- **T-4.** `title` and `annotations` are optional descriptor fields, used by the two new tools only.
- **T-5.** Between WP01 and WP05, the two advertised tools return a minimal `join_form_unavailable` refusal.
- **T-6.** The amended sentence is in slice-1 `surfaces.md` (about line 4151). The new freeze row is D134, and D133 gains "Amended by D134".
- **T-7.** The join lock is process-local (a mutex), relying on the attach hold for one server process per conversation.
- **T-8.** A replacement policy re-presented on the same intent returns the new digest and updates the accepted pair (T-2).
- **T-9.** A bound Codex session gets no heartbeat. Its presence follows today's hand-polling Codex rule: the lease is renewed by successful session-authenticated reads through the server. WP06 does not edit `supervisor.go`.
- **T-10.** The Codex server's working directory is checked by WP08's rehearsal and the operator's quickstart run. An unmapped directory is operator work (D3).
- **T-11.** An empty `elicitation: {}` also counts as form support (MCP 2025-11-25 back-compatibility). This is cheap and included in WP03.
- **T-12.** The protocol version stays `2025-06-18`. That the titled `oneOf` renders is confirmed by the spike (Claude) and the TUI probe (Codex), and stays on the operator checklist.
- **T-13.** The worker may still reply to a cancelled call, since clients ignore it. This is not a defect.
- **T-14.** `roleOccupancy` is at `occupancy.go:90-111`. WP06's separate recogniser in `codex.go` is accepted. `relayQuestions` is in scope for FR-009. Adding the Codex write allowlist in T039 is accepted (R2-new1, "same commit as the writer").

## Project Structure

### Documentation (this mission)

```
kitty-specs/operator-join-form-01MAQW4B/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── contracts/
    ├── join-form-tool.md
    └── join-outcome-codes.md
```

### Source Code (repository root)

```
internal/membership/choices.go, joinchoices.go (NEW)   # join.choices, read-only (D2)
internal/api/...                                       # GET route for join.choices
internal/cli/joinchoices.go (NEW), commands.go         # client method + CLI op row
internal/cli/enroll.go                                 # D4, D5 projection and renderEnroll
internal/wake/mcp.go                                   # D6 outbound requests, capabilities, cancel registry
internal/wake/joinform.go (NEW)                        # join_form, join_acknowledge (D1-D3a, D9, D10)
internal/wake/tools.go, tools_*.go                     # two pre-bind tools; frozen descriptors
internal/wake/attach.go, supervisor.go, codex.go (NEW) # --provider codex mode (D8)
internal/wake/seat_questions.go                        # D5 rendering
internal/install/codexconfig.go (NEW), agentskills.go  # D7 entry writer
internal/install/skills/agent-bus/{shared,claude,codex}.md
internal/contract/codes.go                             # outcome codes
docs/design/slice-1-contracts/{surfaces.md,freeze.md,schemas/...}
docs/design/slice-4a-contracts/{surfaces.md,schemas/local/mcp-tools.schema.json}
README.md, docs/concepts.md                            # FR-012 limits
```

## Size caps (estimates, non-test `.go` lines)

These are estimates only. A cap is raised by the measured delta, with the reason, in the implementing commit.

| Package | Today | Est. delta |
| --- | --- | --- |
| membership | 7228 | +60 (join.choices) |
| api | (measured in WP02) | +30 (route) |
| cli | 12650 | +60 (client method, D4, D5) |
| wake | 3369 | +330 (outbound ~80, joinform ~170, codex mode ~80) |
| install | 10910 | +160 (Codex entry writer) |
| contract | 1752 | +10 (codes) |

## Test budget

One owning test per risk (posture rule 2):

| Risk | Owning test (layer) |
| --- | --- |
| Reading choices writes something (C-006) | membership: `join.choices` leaves the store revision and every intent unchanged, and lists full and full-only projects, a taken lead and custom roles |
| A cancel or late reply joins anyway (NFR-002) | wake transport: a scripted client does cancel, then late accept, then retry, and the bus and the local credential state show nothing joined, after which the retry shows the form |
| A model-named or foreign identity binds (D8) | wake codex mode: a call with `_meta.threadId` missing or different is refused before credential lookup |
| The Codex config is damaged or legacy values leak (D7) | install: a fixture config with other servers and comments plus a legacy entry with subtables is replaced, a byte-for-byte diff outside the entry is empty, the backup exists, a second run is a no-op, a foreign entry and an inline form are refused, and output contains no fixture value |
| The model can choose (FR-002, FR-003) | wake joinform: a single accepting pair still elicits; an answer outside the listed consts gets `join_choice_invalid`; no scoped advance runs before accept |
| Each outcome code is right (NFR-001) | wake joinform: a table over unavailable, cancelled, declined, not accepting, already joined, choice stale, busy, acknowledge unexpected |
| Status lines numbered or tagged (FR-009) | cli: `renderEnroll` golden; wake: `choiceLines` golden. The obsolete numbered-exchange assertions in `agent_instructions_test.go` are replaced there. |
| The auto-pick ends but explicit commands are unchanged (D4, FR-010) | cli/api: fresh unscoped single project gives `choice_required`; role-only, remembered, `--digest` and `--project --role` keep their outcomes (the existing `TestEnrollMenuLeadVacancy` is amended) |
| Nothing before `/agent-bus` (FR-011) | the existing `wait_for_join_test.go`, unchanged |
| End to end, Claude (FR-006, SC-003) | e2e: an `attach --wait-for-join` session joined through `join_form` and `join_acknowledge` by a scripted client reaches `ready` after confirm, with nothing offered before the call |
| End to end, Codex (FR-006) | e2e: `attach --provider codex`, joined, acknowledged, then one bound `message_read` through the server |

Contract gates move with WP01: `TestToolDescriptors` goes to 24 tools; the bundle fixtures; `TestHandshake` (its result is unchanged); `TestCommandTable` for the `join.choices` and `attach` rows; the catalogue tests; `TestEverydaySurfacesNameNoAdminCommandOrSetting`. Vectors change where D4 and D5 change the enrol menu (`cl-enroll-boundary`, `cli-join` set). New vectors cover `join.choices`.

## Implementation Concern Map

### IC-01 — Contracts and docs first
`join.choices` schemas; `join_form` and `join_acknowledge` descriptors with operation and output schemas (success `data.next_command`, refusal `next_step.command`); outcome codes; `data.waits`; the attach `--provider codex` grammar; the new D-row and the D133 amendment; surfaces text including the FR-012 limits.

### IC-02 — Read-only join choices (server and client)
D2 in membership and api, and the CLI client method. Covers C-006 and FR-004 (data).

### IC-03 — MCP outbound requests and cancellation
D6 in `internal/wake/mcp.go`. Covers NFR-002.

### IC-04 — Enrolment projection and renderers
D4 and D5. Covers FR-003 (CLI), FR-009 and FR-010.

### IC-05 — The join tools (Claude path)
D1, D3, D3a, D9 and D10 in `internal/wake/joinform.go`, plus adoption to ready. Covers FR-001, FR-002, FR-004, FR-005, FR-006, FR-007, FR-008 and FR-011.

### IC-06 — The Codex server mode
D8. Covers FR-001 (Codex), FR-006 (Codex) and C-003.

### IC-07 — The Codex installer entry
D7 and the codex skill text. Covers FR-001 (Codex install).

### IC-08 — Skill text, rehearsals, vectors and quickstart
shared.md and claude.md, the e2e rehearsals, vectors, caps, quickstart. Covers SC-001..SC-004.

### Decomposition sketch
WP01 (IC-01), then WP02, WP03, WP04 and WP07 in parallel, then WP05 (needs WP02 and WP03), then WP06 (needs WP05), then WP08 (needs all).

## Complexity Tracking

| Item | Why needed | Simpler alternative rejected because |
| --- | --- | --- |
| Read-only `join.choices` | The form must list choices without changing state (C-006). | An unscoped `enroll advance` can start or supersede a join and enter waiting pools (PR-1). `project.roster` needs a session or operator credential. |
| Outbound JSON-RPC requests | Elicitation is a server-to-client request. | The protocol offers no other way. |
| Codex server mode | Codex has no bus server, and its sandbox refuses the CLI (agent-bus#429). | A CLI join from the sandbox is refused. |
| Whole-table edit of the Codex config | `codex mcp add` cannot set tool approval or a timeout, and the legacy entry must be replaced with a backup. | A TOML library breaks P12. Asking the operator to edit the file breaks "no per-run options". |
