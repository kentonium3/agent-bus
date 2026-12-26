---
work_package_id: WP06
title: Codex server mode (IC-06)
dependencies:
- WP05
requirement_refs:
- FR-001
- FR-006
- C-003
planning_base_branch: feat/operator-join-form
merge_target_branch: feat/operator-join-form
branch_strategy: Planning artifacts for this mission were generated on feat/operator-join-form. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/operator-join-form unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-operator-join-form-01MAQW4B
base_commit: 64a1539e6131aa01c8c4fddb11373551649146c8
created_at: '2026-12-26T09:07:58.789942+00:00'
subtasks:
- T030
- T031
- T032
- T033
- T034
phase: Phase 3 - Projection, join tools, Codex mode
agent: claude
history:
- at: '2026-12-26T01:01:58Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent:
- internal/wake/codex.go
- internal/wake/codex_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/wake/codex.go
- internal/wake/codex_test.go
- internal/wake/attach.go
- internal/wake/attach_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP06 - Codex server mode (IC-06)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

---

> **Task-time rulings (plan.md, "Task-time rulings" T-1..T-14) govern this prompt where they differ.**

## Objective

Add the Codex server mode, `agent-bus attach --provider codex`. Codex starts this server from its `mcp_servers` table (WP07 writes that entry). The server starts unbound and with no conversation. It takes the conversation from the client-supplied `_meta.threadId` of each `tools/call`, and refuses a missing or changed id before any credential lookup. It serves `join_form` and `join_acknowledge` (WP05) for that conversation, binds the saved session after `join_acknowledge` (or at once when the conversation already has one), and then serves the existing 22 tools. Readiness is `hand_polling`; no channel notification is ever sent to Codex.

This is an **identity** work package: the property is that no model-named or foreign identity binds. Say so in the review brief (see "Risks and reviewer guidance").

Read first, in this order:
- `kitty-specs/operator-join-form-01MAQW4B/plan.md`: D8, D3 (operator-work boundaries), D9, D10, the Test budget row "A model-named or foreign identity binds (D8)", and the "Round-2 folds" section. **R2-3a governs D8 where they differ**: every joined result in Codex mode binds the server, including a recovery that `join_form` itself returns, and a Claude channel command is never handed to a Codex session.
- `kitty-specs/operator-join-form-01MAQW4B/research.md`: R3 (the server runs outside Codex's shell sandbox), R4 (identity from `_meta.threadId`), R8 (the TUI probe; the server's working directory was not recorded).
- `kitty-specs/operator-join-form-01MAQW4B/contracts/join-form-tool.md`, section "Identity", and "Attach grammar".
- `kitty-specs/operator-join-form-01MAQW4B/data-model.md`, section "Codex server binding".
- The WP05 prompt and its merged code (`internal/wake/joinform.go`): the accepted-pair record `{project, role, intent, digest}` and the hooks it exposes for binding after a join.
- Code: `internal/wake/attach.go` (`attachWithTiming` :51-180, the peer built at :94, `attachArgs` :197-226), `internal/wake/tools.go` (`channelTools` :334-343, `bind` :345, `call` :472, `callBound` :504-523), `internal/wake/supervisor.go` `live` :755 (how the Claude path binds and keeps the session alive), `internal/cli/attach_hold.go` (`HoldConversation`), `internal/cli/client.go:35` (`BindSession`), `internal/cli/join.go:152` (`workspaceReference`, the workspace from the process working directory).
- Evidence, read only: `/home/kgale/agent-notes/join-form-spike/exchange.jsonl` line 19 (a captured Codex `tools/call`: empty `arguments`, `_meta.threadId` equal to `_meta["x-codex-turn-metadata"].thread_id`), and `/home/kgale/agent-notes/join-form-spike/codex-tui-probe/` (R8 findings).

Requirements: FR-001 (Codex), FR-006 (Codex), C-003.

## Context

- **Today attach needs a conversation before any MCP traffic.** `attachWithTiming` takes the conversation lock (`holdConversation`, :67-76) before the handshake, then runs `settleAckWait` and the supervisor (`s.run`), which drive the Claude channel. None of that fits Codex: there is no conversation at start, and Codex gets no channel notifications. Codex mode therefore branches off **before** the lock and before the supervisor, into its own function in `codex.go`. The four existing attach forms keep their code path byte for byte.
- **Identity.** Codex does not put its thread id in the server's environment (R4: `CODEX_THREAD_ID` and `CODEX_HOME` are unset there). The only source is `params._meta.threadId` on each `tools/call`. `channelTools.call` already receives `params` as a map (`tools.go:472-485`); `_meta` sits beside `name` and `arguments`, so the tool input check (`input.accepts(args)`) never sees it and no tool gains an argument.
- **Binding.** In the Claude path the supervisor's `live` (`supervisor.go:755-758`) calls `tools.bind(ctx)` with a context from `BindSession`, and `callBound` refuses `not_member` until then. Codex mode binds the same way, from `codex.go`, with the context returned by `cli.Client.BindSession(ctx, conversation, sessionID)`.
- **Readiness.** For a seat whose registered provider is Codex, enrolment already returns the boundary `hand_polling` (slice-1 `surfaces.md:1326`). Codex mode returns that result as is. It never returns or relays a `channel` boundary or a confirm command.
- **Sandbox.** Codex runs MCP servers outside its shell sandbox (R3, probe run1: the server saw real owners and a writable file system). This WP loosens no path or ownership check (C-003). agent-bus#429 (the CLI refused inside the sandbox) stays open; this mode does not fix it and must not claim to.

## Design notes (decided; record any deviation in the hand-off)

1. **Grammar seam.** WP01 froze the fifth form in the `attach` row of `internal/cli/commands.go`. In wake, prefer a separate recogniser in `codex.go` (for example `codexArgs(args []string) bool`, true only for exactly `attach --provider codex`) checked first in `attachWithTiming`, so `attachArgs` keeps its five return values. Its table test lives in `internal/wake/launch_attach_test.go:48`, which no WP owns; changing the signature would force an edit there. If you do change `attachArgs`, keep that edit to the call sites and record it as an out-of-map edit with its reason.
2. **First valid call fixes the conversation.** Validate the id with the same pattern as other conversation refs (`conversationRef`, `attach.go:21`; a UUID matches). Then take the conversation hold with `holdConversation(local, id, cli.AttachHoldWait/time.Second*second)` and keep it until the process exits. If the hold is refused (`conversation_held`), that call returns the refusal and the conversation is **not** fixed, so a later call can retry.
3. **Order of checks on every call**: `_meta.threadId` present and well formed, else `request_invalid` (next step "restart Codex; this call carried no thread id"); then equal to the fixed id, else `state_conflict`; only then any `cli.Client` call, credential load or state-file read.
4. **Saved session.** On the call that fixes the conversation, if the local state already holds a session for it, bind at once and serve the call bound. `join_form` then answers `join_already_joined` (D10) as WP05 implements it.
5. **After a join.** Every joined result that WP05's tools return in Codex mode (an acknowledged join, a `join_form` result that is already joined or recovered) leads to `BindSession` for that session id and `tools.bind`. A result that is not joined leaves the server unbound (a cancelled or declined form, `join_choice_stale`, operator work).
6. **Presence while bound.** Settled by T-9: no heartbeat. The lease is renewed by successful session-authenticated reads through the server, as for today's hand-polling Codex. Do not edit `supervisor.go`.

## Tests this WP owns

| Test | Layer | Risk it guards |
|---|---|---|
| `TestCodexModeThreadIdentity` (owning test, D8) | wake codex mode | A model-named or foreign identity binds: a call with `_meta.threadId` missing, malformed or different reaches a credential lookup or binds |
| `TestCodexModeBindsAfterJoin` | wake codex mode | A joined result (acknowledged, or recovered by `join_form`) leaves the server unbound, or a Claude channel command reaches Codex (R2-3a) |
| `TestCodexModeSavedSession` | wake codex mode | A conversation with a saved session is not bound on its first call |
| `TestCodexModeCancelLeavesUnbound` | wake codex mode | A cancelled form leaves state that breaks the next `$agent-bus` (NFR-002, Codex side) |
| `TestCodexArgs` | wake | `attach --provider codex` accepts a conversation, nonce or launch id, or an existing form changes |

Each test opens with a `// Risk:` comment. They use a scripted MCP client over pipes and the existing fakes (`fakes_test.go`), never a real Codex or a live bus.

## Subtask T030 - Identity tests, written first

**Purpose**: pin the identity property before any mode code exists, and see it fail.

**Steps**:
1. In `internal/wake/codex_test.go`, build a Codex-mode server over pipes with a fake client that counts credential and state lookups (reuse `fakes_test.go` without editing it; if a counting seam is missing, wrap the fake in the test file).
2. `TestCodexModeThreadIdentity`, table rows:
   - `tools/call` for `join_form` with no `_meta`: result `request_invalid`, next step text "restart Codex; this call carried no thread id", zero lookups, no hold taken.
   - `_meta` present but `threadId` missing, empty, not a string, or not matching `conversationRef`: the same.
   - First call with `threadId` T: the conversation is fixed to T and the hold is taken (assert the lock file `attach/<T>.lock` exists under the scratch state dir).
   - A later call with `threadId` U (U != T): `state_conflict`, zero further lookups, T still fixed.
   - `tools/list`: no advertised tool's `inputSchema` has a `conversation` property.
3. Write the other four tests from the table above at the same time, so all fail on the base for the same reason (no Codex mode).
4. Run them on the WP base and keep the failure lines for the hand-off.

**Files**: `internal/wake/codex_test.go` (new, about 250 lines).

**Validation**:
- [ ] Every row fails on the base, and fails for the missing mode, not a harness error.
- [ ] No test reads a real profile: `HOME`, `AGENT_BUS_CLIENT_DIR`, `XDG_CONFIG_HOME` and `XDG_STATE_HOME` are set with `t.Setenv` to `t.TempDir()` paths.

## Subtask T031 - The fifth attach form

**Purpose**: recognise `agent-bus attach --provider codex` and nothing looser.

**Steps**:
1. Add the recogniser (design note 1). Exactly three arguments: `attach`, `--provider`, `codex`. Any extra argument (`--conversation`, `--channel-nonce`, `--launch-id`, `--wait-for-join`) or another provider value is `usage_invalid`, exit 2, as today.
2. In `attachWithTiming` (`attach.go:51`), check it first, before `attachArgs`, and hand off to the Codex entry in `codex.go`. Load `cli.DefaultLocal()` the same way the other forms do.
3. `TestCodexArgs` (in `codex_test.go` or `attach_test.go`): the accepted form, the refused variants, and one row per existing form showing `attachArgs` still returns what it did.

**Files**: `internal/wake/attach.go` (about 5 lines), `internal/wake/codex.go`.

**Validation**:
- [ ] `TestCodexArgs` green; the existing `attachArgs` table in `launch_attach_test.go` green and unedited.

## Subtask T032 - Codex mode: fixation, hold, binding and hand_polling

**Purpose**: the mode itself, in `internal/wake/codex.go`.

**Steps**:
1. Build the peer as `attachWithTiming` does (`attach.go:94`: `out`, `ready`, `calls: new(toolCalls)`), with a `channelTools` whose conversation is empty until fixed. Start the writer and reader. Keep the handshake bound (`handshakeBoundSeconds`); do not start `settleAckWait` or the supervisor.
2. Put the identity gate in front of the tool dispatch (design note 3). Read `params["_meta"]["threadId"]` in Codex mode only; the Claude path never reads `_meta`. Fixing the conversation sets `channelTools.conversation` once, under its mutex, and is never changed afterwards.
3. Pre-bind: route `join_form` and `join_acknowledge` to WP05's handlers for the fixed conversation. Every other tool keeps today's unbound refusal (`not_member` from `callBound`).
4. Binding (design notes 4 and 5): after a joined result, `BindSession(ctx, conversation, sessionID)` and `tools.bind(boundCtx)`. A `BindSession` refusal is returned to the caller as is and leaves the server unbound.
5. Results to Codex: return enrolment results with boundary `hand_polling` unchanged. If a result would carry a Claude channel or confirm command (boundary `channel`, a confirm prompt), do not relay that command: return `hand_polling` per R2-3a and record in the hand-off which path produced it.
6. Exit: the process ends when Codex closes stdin, as today; release the hold on exit (`defer release()`), and let pending tool calls finish within the existing grace.

**Files**: `internal/wake/codex.go` (new, about 80 to 120 lines), `internal/wake/attach.go` (the hand-off only).

**Validation**:
- [ ] `TestCodexModeThreadIdentity`, `TestCodexModeBindsAfterJoin` and `TestCodexModeSavedSession` green.
- [ ] After binding, a `message_read` call through the server reaches the fake client with the bound context, and a call before binding gets `not_member`.
- [ ] The scripted client never receives a `notifications/claude/channel` message.

## Subtask T033 - Workspace, cancel and sandbox checks

**Purpose**: settle the open points R8 left, without new machinery.

**Steps**:
1. **Working directory.** Enrolment derives the workspace from the server's working directory (`internal/cli/join.go:152`, `workspaceReference`). R8 did not record which directory Codex starts its MCP servers in. Do not add a `cwd` key or any directory logic: WP07's entry is frozen. Add one row to `TestCodexModeBindsAfterJoin` (or a small test) showing that an unmapped directory gives the existing `workspace` operator-work boundary (D3) with no model step. Name the open question in the hand-off for WP08's scratch-profile run and the operator check (quickstart step 5).
2. **Cancel.** `TestCodexModeCancelLeavesUnbound`: the scripted client opens `join_form`, then sends `notifications/cancelled` for that call before answering (WP03 delivers it; WP05 maps it to `join_cancelled`). Assert: the server is still unbound, the conversation stays fixed, the hold is still held by this process, nothing joined in the fake, and a second `join_form` with the same `threadId` shows the form again.
3. **Sandbox (C-003).** Confirm by reading that no path or ownership check changed: `git diff` of the WP touches no `unsafeLocation`, `stateFile` or platform ownership code. State it in the hand-off.

**Files**: `internal/wake/codex_test.go`.

**Validation**:
- [ ] The cancel test is green and also passes with `-race -count=20`.
- [ ] The hand-off records the working-directory question and the C-003 statement.

## Subtask T034 - Cap and gates

**Purpose**: raise the `wake` cap by the measured delta and run every gate.

**Steps**:
1. Measure with `<GO> test -count=1 -v -run TestSizeGate ./internal/buildgate`. Expected about +80 (plan: codex mode ~80).
2. Edit only the `wake` row of `internal/buildgate/gates_test.go` (owned by WP08; this is the sanctioned out-of-map edit), in the row's style, for example "operator-join-form WP06: measured +N (A -> B) for the Codex server mode: thread-id identity, the lazy hold and binding after a join". Never touch another row.
3. Run the gates below.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines.
- Raise a cap only by the measured delta of this WP, in the same commit as the code, with the reason.
- Never raise a cap ahead of its code, and never touch another package's row.
- Order of the `wake` row (tasks.md): WP01, WP03, WP04, WP05, then WP06 (last).

## Freeze pins (the freeze-pin rule)

This WP edits no contract document. If a `freeze.md` row changes anyway, run `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin; none is expected, so a changed row is a finding to report.

## Safety rules (every one applies)

- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump, in a shell, a test log or a failure message. Check one named variable, set or not, and nothing more.
- Never read credential, bearer, token or stage files. Tests make their own sentinel values in `t.TempDir()`.
- Tests use `t.TempDir()` and `t.Setenv` for `HOME`, `AGENT_BUS_CLIENT_DIR`, `XDG_CONFIG_HOME`, `XDG_STATE_HOME` and `CODEX_HOME`, so no test reaches the real profile or a real Codex home (`~/.codex`, `~/.codex-work`).
- No live host change, never the live bus or its files. This WP runs no real Codex; the scratch-profile run belongs to WP08 and the operator.
- Never log a thread id beside a session id or bearer, and never log `initialize` params or form answers.
- Cite issues as `agent-bus#N`, never as a bare number with a hash sign, in code, comments, commits and the hand-off.
- Load, stress and repeat runs use `nice -n 19` and `-p 16`: the host carries the live bus.

## Review posture

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

**Amendments in force:**
- Tightened: Codex reviews run one effort level lower (Kent, 2026-12-01).
- Tightened: size caps in `internal/buildgate` are soft; a cap is raised only by the measured delta, with the reason, in the same commit (Kent, 2026-12-01).
- Tightened: the design spike sizes for the thin slice and its seams; anything speculative goes in the roadmap-fit list.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

Review bar: Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.

## Branch Strategy

- Planning/base branch: `feat/operator-join-form`. Final merge target: `feat/operator-join-form`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP06 --agent <name> --mission operator-join-form-01MAQW4B`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond the WP lifecycle (claim, `mark-status`, move to `for_review`).
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output.
- Never push to `main`, never `git stash`. Questions for Kent go to the lead.

## Gates before `for_review`

Use this toolchain prefix for every Go command, shown as `<GO>`:

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local nice -n 19 go
```

1. `gofmt -l .` prints nothing.
2. `<GO> vet ./internal/wake/... ./internal/cli/...` and `GOOS=windows <GO> vet ./internal/wake/... ./internal/cli/...` are clean.
3. Targeted tests: `<GO> test -race -count=1 ./internal/wake/ -run 'TestCodexMode|TestCodexArgs|TestAttachArgs|TestJoinForm|TestJoinAcknowledge|TestWaitForJoin|TestHandshake|TestOutbound'`, plus any build tags the touched files need (check their `//go:build` lines; where combined-tag files exist, run `-tags hostedintegration,contractclock` together).
4. Everything that counts the package: `<GO> test -count=1 ./internal/wake/ ./internal/cli/` and `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
5. The attach acceptance tests, which start attach for real: `<GO> test -count=1 ./internal/api/ -run 'TestAttach'`.
6. One untagged `<GO> test -p 16 ./...` over the module, green, before the WP is called verified.

A gate you cannot run is named with the reason; it is never reported as passed.

Then commit with a scoped `git add` of the files you changed (no `git add -A`), run `spec-kitty agent tasks mark-status T030 T031 T032 T033 T034 --status done --mission operator-join-form-01MAQW4B`, and move the WP to `for_review`.

## Definition of Done

- [ ] `TestCodexModeThreadIdentity` and the four other tests exist, each naming its risk; the hand-off lists how each failed on the base.
- [ ] A missing or malformed `_meta.threadId` gets `request_invalid` with the frozen next step, and a different one gets `state_conflict`, both before any credential or state lookup.
- [ ] The first valid call fixes the conversation and takes the attach hold; a refused hold fixes nothing.
- [ ] A saved session binds on the first call; every joined result binds (R2-3a); readiness is `hand_polling`; no channel notification or Claude confirm command reaches Codex.
- [ ] A cancelled form leaves the server unbound, and the next `join_form` shows the form.
- [ ] The four existing attach forms behave as before; `launch_attach_test.go` is green and unedited (or its edit is recorded as out-of-map with its reason).
- [ ] No path or ownership check changed (C-003), stated in the hand-off with the working-directory question and the presence question (design note 6).
- [ ] `gofmt -l` clean; `go vet` and `GOOS=windows go vet ./internal/wake/... ./internal/cli/...` clean.
- [ ] Targeted tests green with `-race` and their tags; one untagged `go test ./...` green.
- [ ] The `wake` cap is raised only by the measured delta, with the reason, in the same commit as the code.
- [ ] No `freeze.md` row changed (if one did: `TestFreezeRows -update-freeze-rows` run and the pin committed).
- [ ] `spec-kitty agent tasks mark-status` recorded for T030 to T034.

## Risks and reviewer guidance

- **Identity (the property under review).** No model-named or foreign identity may bind. The reviewer brief must name this property. Reviewers check that the thread id comes only from `params._meta.threadId`, never from `arguments`, the environment or a file; that it is checked before every lookup; that it cannot change once fixed; and that no tool gained a `conversation` argument.
- **Lazy hold.** The hold is taken on the first valid call, not at start. Two Codex servers for one thread must not both bind: the second is refused `conversation_held` on its first call.
- **Wrong channel.** A Claude confirm command relayed to Codex would ask the model to run something it cannot. R2-3a forbids it; reviewers look for any path that returns a `channel` boundary in Codex mode.
- **Presence.** Settled by T-9 (no heartbeat; reads renew the lease). A bound Codex session idle past its lease lapses as today's hand-polling Codex does; that is a known limit.
- **Working directory.** Unknown until a real Codex run (WP08, operator). An unmapped directory is operator work, never a model step.
- **Scope.** No installer change (WP07), no skill text (WP07, WP08), no change to `joinform.go` beyond what WP05 exposed. A needed change there is reported to the lead, not made here.
- **Out-of-map edits.** Only the `wake` cap row is expected. An edit to `supervisor.go` (WP04) or `launch_attach_test.go` (unowned) needs its reason in the hand-off, and `supervisor.go` needs the lead's go-ahead first.
