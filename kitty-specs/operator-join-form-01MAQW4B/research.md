# Research: Operator join form

Sources:
- The 2026-12-25 spike (`/home/kgale/agent-notes/join-form-spike/README.md`, `exchange.jsonl`).
- The 2026-12-26 Codex probe (`/home/kgale/agent-notes/join-form-spike/codex-probe/`, codex-cli 0.171.0, scratch `CODEX_HOME`, a fake model on loopback, default sandbox).
- A read-only code map of this repo at `d89fa892`.

## R1. Do both clients support a server-initiated form?

- Decision: yes, use MCP elicitation (`elicitation/create`) with a `requestedSchema` of one string property using `oneOf: [{const, title}]`.
- Evidence:
  - At initialize, Claude Code 2.1.358 declares `elicitation: {form: {}, url: {}}` (protocol `2025-11-25`), and Codex 0.171.0 declares the same (protocol `2025-06-18`).
  - Both rendered a `oneOf` select and returned `{action: accept, content: {...}}`.
  - Esc gives `cancel`.
  - Claude's Decline gives `decline`.
  - `claude -p` cancels with no form shown. `codex exec`, and approvals set to never, decline with no form shown.
- Alternatives: a numbered menu relayed by the model (today; the model can pick, ruling 2 rejects it); a URL elicitation (needs a web page, too heavy).

## R2. One form or two?

- Decision: one form, with one question of `project · role` pairs.
- Rationale: in Codex the model regains control about 30 s into a tool call. If it ends its turn then, a second form still open is cancelled (spike). One round removes that window after the first answer, and NFR-003 holds with one submission. Ruling 2's "project, then role" order is kept in the option order.
- Alternatives:
  - Two sequential forms: the Codex cancel risk, and two submissions.
  - Two fields in one form: role options could not depend on the project, and invalid pairs would need a refusal after submit.

## R3. Where does the server run in Codex, and does it help agent-bus#429?

- Decision: the bus server, started by Codex from `mcp_servers`, does the join and serves the bound tools.
- Evidence (probe run1): in the same run, the MCP server saw `stat('/')` owned 0/0 and could create and delete files. A sandboxed shell command saw 65534/65534 and got `Read-only file system`. The server's parent is the codex process, and it starts before the first model request.
- Consequence: the ownership checks behind `unsafe_location` see real owners in the server. Nothing is loosened (C-003). agent-bus#429 stays open for the CLI run inside the sandbox.
- Not verified: `agent-bus attach` itself under Codex (only a probe script was run). WP05's acceptance includes a scratch-profile run.

## R4. How does the Codex server learn its conversation?

- Decision: from the client-supplied `_meta.threadId` on each `tools/call` (PR-2). There is no model argument.
- Evidence:
  - `CODEX_THREAD_ID` and `CODEX_HOME` are not set in the MCP server's environment (probe).
  - In the spike's captured Codex `tools/call` (`exchange.jsonl` line 19), `arguments` is empty and `_meta.threadId` equals `_meta["x-codex-turn-metadata"].thread_id`.
- Consequence: the model cannot point the server at another conversation. A missing or changed id is refused before any credential lookup.
- Rejected:
  - a `conversation` tool argument (the model could name another conversation and, by lazy binding, take its session);
  - `env_vars` (the variable is not in Codex's own environment);
  - the rollout file (private format).

## R5. How does an installer register the server with Codex?

- Decision: the installer writes exactly the `[mcp_servers.agent-bus]` entry, with its subtables, in the selected `CODEX_HOME`'s `config.toml`. It keeps every other byte and reads the entry back through `codex mcp get` when Codex is on PATH. D133 is amended to allow this (lead ruling, 2026-12-26).
- Evidence:
  - `codex mcp add [--env K=V] <NAME> -- <COMMAND>...` exists, writes the table plus an `env` child table (0600), and cannot set tool approval or a timeout.
  - The approval values are `auto`, `prompt`, `writes` and `approve`. Per-tool `approval_mode = "approve"` let the call through (probe run8). `readOnlyHint` would be a false claim.
  - The operator's real Codex homes already hold a legacy `[mcp_servers.agent-bus]` entry with `tools.*` subtables for the retired Python bus (lead, 2026-12-26). This was not read by us; it is recognised by its shape.
- Note: on Office4 `/home/kgale/repos/dotfiles/bin/codex` refuses scratch homes (exit 69), so scratch tests name the real binary by full path.
- Codex passes a filtered environment (PATH and HOME yes, other variables no), so the entry sets `AGENT_BUS_CLIENT_DIR` to the installed profile (PR-5).

## R6. The server-side choice data

- Fullness is per role (`internal/membership/choices.go:42-65`, `full_roles` with "All slots for R in P are held (h of l)"). A project counts as full when it has no open role. Today such a project is dropped from `projects` in `enrollMenu` (`internal/cli/enroll.go:670-682`), and the single remaining project is auto-picked (`:678`).
- Lead vacancy is the presence of a lead join choice. Lead is taken by `--role lead`. The bus cannot tell who picked it (`surfaces.md:3379`). With the form, the operator does, which is ruling 5.
- Waits ("Wait to be assigned", "Wait for approval") are command-less entries in `choices` (`choices.go:13,15,64,71`). The skill numbers every entry, which is agent-bus#430 item 1.

## R7. Transport changes

- `internal/wake/mcp.go` handles only requests from the client. It answers any message with no method (that is, a response) with -32600 (`mcp.go:132-134`), and `initialize` ignores the client's params (`:181-186`).
- Decision: add outbound requests (an id counter and a map of pending requests), a response branch, capability capture, and `notifications/cancelled` handling. No library (P12).

## R8. The literal entry point and pre-bind acknowledgement

- Codex: D133 gives Codex `$agent-bus` (a skill mention). The lead ruled that this is Codex's `/agent-bus`. A scratch-TUI probe (fake model, 2026-12-26) checks what literal `/agent-bus` and `$agent-bus` do, whether `_meta.threadId` arrives on the call, and whether `approval_mode = "approve"` removes the approval prompt. Findings (evidence in `/home/kgale/agent-notes/join-form-spike/codex-tui-probe/`):
  - Literal `/agent-bus` is refused by the TUI ("Unrecognized command '/agent-bus'") and nothing reaches the model. Codex's entry is therefore `$agent-bus`, as ruled. Skills are not listed in the slash popup.
  - `$agent-bus` opens the skill picker. Bare `$agent-bus` needs two Enters; `$agent-bus join` needs one. Either way the full SKILL.md is injected into that turn, and the model then calls the tool.
  - `tools/call` `_meta.threadId` is present, UUID-shaped, and equal to the session id (the rollout file and `/status`), to `_meta.sessionId` and to `x-codex-turn-metadata.thread_id`.
  - With no approval config, the TUI asks "Allow the agent-bus MCP server to run tool ...?" before the call. `-c mcp_servers.agent-bus.tools.<t>.approval_mode="approve"` removes the prompt. The same key written as a table in `config.toml` was not tested; WP07's acceptance covers it in a scratch TUI.
  - An `elicitation/create` form shows in the TUI with no approval prompt first (fields numbered, "enter to submit | esc to cancel"). Esc returns `cancel`, and a choice returns `accept`.
  - Not recorded: the Codex server's working directory (WP06 checks it).
- Acknowledgement before binding: the channel tool `governance_acknowledge` needs a nonce from an instruction notice written to the Claude channel (`confirm.go:41`), which Codex never gets. The CLI `--digest` path needs no nonce (`enroll.go:424-447`), so `join_acknowledge` reuses it for the scope this server process accepted (PR-3).
- Workspace: enrolment derives the workspace from the server process's working directory (`internal/cli/join.go:152`). Claude starts the server in the session's directory. For Codex, the probe records the server's working directory. An unmapped directory is returned as operator work (D3).
