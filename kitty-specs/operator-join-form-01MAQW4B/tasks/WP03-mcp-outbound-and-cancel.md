---
work_package_id: WP03
title: MCP outbound requests and cancellation (IC-03)
dependencies:
- WP01
requirement_refs:
- NFR-002
planning_base_branch: feat/operator-join-form
merge_target_branch: feat/operator-join-form
branch_strategy: Planning artifacts for this mission were generated on feat/operator-join-form. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/operator-join-form unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-operator-join-form-01MAQW4B
base_commit: 9ac09175a6b51fcca863059f221ee3fbe27289be
created_at: '2026-12-26T02:48:55.211285+00:00'
subtasks:
- T013
- T014
- T015
- T016
- T017
phase: Phase 2 - Foundations
agent: claude
history:
- at: '2026-12-26T01:01:58Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent:
- internal/wake/mcp_outbound_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/wake/mcp.go
- internal/wake/mcp_test.go
- internal/wake/mcp_outbound_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP03 - MCP outbound requests and cancellation (IC-03)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

---

> **Analysis I2 (2026-12-26):** wherever this prompt says an empty `elicitation: {}` gives false or is a known limit, T-11 governs instead: it gives true, and the test row asserts true.

> **Task-time rulings (plan.md, "Task-time rulings" T-1..T-14) govern this prompt where they differ.**

## Objective

Teach the attach MCP server (`internal/wake/mcp.go`) to send a request to the client and wait for its reply, to route the client's responses, to drop replies it did not ask for, to cancel an in-flight `tools/call` on `notifications/cancelled`, and to record whether the client declared form elicitation. This is the transport under `join_form` (WP05). No tool, no join and no user-visible behaviour changes in this WP.

Read first, in this order:
- `kitty-specs/operator-join-form-01MAQW4B/plan.md`: D6 (MCP outbound requests and cancellation), the Test budget row "A cancel or late reply joins anyway (NFR-002)", and the "Round-2 folds" section (none of them changes D6, but they govern where they differ).
- `kitty-specs/operator-join-form-01MAQW4B/research.md`: R1 (what each client declares and answers) and R7 (transport changes).
- `kitty-specs/operator-join-form-01MAQW4B/data-model.md`: "Pending outbound request (mcpPeer)".
- `internal/wake/mcp.go` in full (197 lines) and `internal/wake/mcp_test.go` (`TestHandshake`, `TestSingleWriter`, `TestStdoutFailure`).
- `internal/wake/fakes_test.go` from `newTestPeer` (around line 482): the scripted-peer harness you can reuse from your new test file without editing it.

Requirements: NFR-002 (transport side). The owning NFR-002 test, which shows that nothing joins after cancel then late accept, belongs to WP05 (`TestJoinFormCancelThenLateAccept`); this WP owns the transport mechanics beneath it.

## Context

- Today `mcpPeer` (`mcp.go:37-42`) handles only requests from the client. A message with no `method` (that is, a response) falls into the decode case at `mcp.go:132-134` and is answered with `-32600 Invalid Request`. `initialize` (`mcp.go:181-186`) ignores the client's params.
- Elicitation (`elicitation/create`) is a server-to-client request (R1). The tool call that issues it must wait for the client's reply, and must stop waiting when the client cancels the parent `tools/call` (Codex ends its turn about 30 s into a call, which cancels a form still open; spec Assumptions).
- `mcpPeer` is passed by value (`func (p mcpPeer) ...` everywhere), so any state shared between the reader and the tool workers must be pointer-held. `calls *toolCalls` already is: production builds it with `new(toolCalls)` at `internal/wake/attach.go:94`. Putting the new registry inside `toolCalls` (or a pointer field it owns) means `attach.go`, which is owned by WP06, needs no edit. If you find you must edit `attach.go`, keep it to one line and record it as an out-of-map edit with its reason.
- Many existing tests build `mcpPeer{out: make(chan outputLine)}` literals with `calls` nil (`poller_test.go`, `prompt_test.go`, `ack_wait_test.go`, `launch_attach_test.go`). The new code must not panic on a nil registry: a request with no registry returns an error, and the reader is only ever run with a registry.
- WP05 uses what this WP provides. Not in this WP, and not to be built here: the commit point (a valid accept and a cancel racing once under the conversation's join lock), `join_form_busy`, the form schema, any outcome code. D6 names them; WP05 implements them on top of this API.

### API this WP provides (names are suggestions; keep them small)

- `func (p mcpPeer) request(ctx context.Context, method string, params any) (json.RawMessage, *rpcError, error)`: sends `{"jsonrpc":"2.0","id":"bus-<n>","method":...,"params":...}` and waits for the matching response. Returns the raw `result`, or the client's `error`, or a Go error when `ctx` ends (the tool-call context, which a `notifications/cancelled` for the parent call ends), when the peer is shutting down, or when there is no registry. On every return path the pending entry is removed.
- `func (p mcpPeer) formCapable() bool`: whether `initialize` carried `capabilities.elicitation.form`.
- Tool workers receive a context that is cancelled by `notifications/cancelled` naming their `tools/call` id. That context is what WP05 passes to `request`.

## Notes for the implementer (two ambiguities; follow the plan, record the rest)

1. **Back-compat form capability.** MCP 2025-11-25 says a client that declares `"elicitation": {}` (no sub-keys) supports form mode, for compatibility with 2025-06-18 clients. The plan (D6) records only `capabilities.elicitation.form`, and both real clients declare `elicitation: {form: {}, url: {}}` (R1). Implement the plan: form-capable means `elicitation.form` is present. Record the empty-object case as a one-line known limit in the hand-off, unless the lead rules otherwise before you start.
2. **Protocol version.** `initialize` answers `protocolVersion "2025-06-18"`, while titled `oneOf` enums in elicitation schemas are from 2025-11-25. The spike saw both clients render `oneOf` (R1). Do not change the `initialize` result (D6 says it is unchanged, and `TestHandshake` pins it). Name this in the hand-off so WP08's operator check confirms the real clients render the form under the negotiated version.

## Tests this WP owns

| Test | Layer | Risk it guards |
|---|---|---|
| `TestOutboundResponseRouted` | wake transport | A client's reply reaches the wrong waiter, or none |
| `TestOutboundUnknownReplyDropped` | wake transport | A reply the bus never asked for (or a late one) is answered with `-32600` or reaches a waiter |
| `TestOutboundCancelEndsCall` | wake transport | `notifications/cancelled` for a running `tools/call` does not stop it, so an abandoned form keeps waiting |
| `TestOutboundCancelBeforeStart` | wake transport | A cancel that arrives right after the call is lost because the call was registered after its worker started |
| `TestOutboundPendingEnds` | wake transport | A pending entry survives its reply, its tool-context end or its parent's cancel, so a later reply with the same id is routed |
| `TestOutboundFormCapability` | wake transport | The form capability is guessed instead of read from `initialize` |
| `TestHandshake` (existing, unchanged) | wake transport | The `initialize` result changes |

No test here guards a credential or data-loss case directly, but these mechanics are what NFR-002 rests on, so write them first and see each fail (T013).

---

## Subtask T013 - Transport tests, written first

**Purpose**: pin every transport mechanic before the code, in a new file `internal/wake/mcp_outbound_test.go`.

**Steps**:
1. Build a scripted client around a real `mcpPeer` running `read` and `write` over pipes. Reuse `newTestPeer` from `fakes_test.go` if it fits; otherwise build a minimal harness in your new file. Do not edit `fakes_test.go` (not owned).
2. To drive an outbound request without WP05's tools, use a test-only tool hook: a `channelTools` (or a seam in the test) whose `tools/call` handler calls `p.request(ctx, "elicitation/create", ...)`. Keep the seam inside the test file if possible; if production code needs a seam, keep it unexported and tiny.
3. Write each row of the table above. For each, name the risk in a `// Risk:` comment, as the repo's tests do.
   - Routed: two outbound requests in flight; the client answers the second first; each waiter gets its own result.
   - Unknown reply: the client sends `{"jsonrpc":"2.0","id":"bus-999","result":{}}`; nothing is written back (no `-32600`), and a later legitimate exchange still works.
   - Cancel: the client sends `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":<call id>}}`; the handler's `request` returns a context error, and the server sends no response for the cancelled call (MCP: the receiver of a cancel should not respond; if the existing worker always responds, assert at least that the pending outbound entry is gone and record the behaviour).
   - Cancel before start: send `tools/call` and the cancel back to back; the call's context is cancelled.
   - Pending ends: after a reply, a tool-context end and a parent cancel, the registry holds no entry; a reply that arrives afterwards with that id is dropped.
   - Capability: `initialize` with `capabilities.elicitation.form` present gives `formCapable() == true`; with no `elicitation`, or `elicitation` without `form`, false. The `initialize` result is byte-identical in both cases.
4. Run them on the WP base and record which fail and why (they should fail to compile or fail on behaviour). Save the names for the hand-off.

**Files**: `internal/wake/mcp_outbound_test.go` (new, about 200-260 lines).

**Validation**:
- [ ] Every test fails on the base for the reason its risk names.
- [ ] No test sleeps to order events; each waits on the event before it (as `attach_wait_acceptance_test.go` describes).
- [ ] `-race` is clean.

## Subtask T014 - The shared outbound registry

**Purpose**: one pointer-held registry, shared by the reader and every tool worker.

**Steps**:
1. Extend `toolCalls` (already `*toolCalls`), or add a pointer field it owns, with:
   - an id counter; outbound ids are the JSON strings `"bus-<n>"`, so they never collide with a client's numeric or string ids in the server-to-client direction;
   - a map from outbound id to a pending entry (`reply chan`, a done flag), guarded by the existing mutex or one of its own;
   - a map from the in-flight `tools/call` id (the raw JSON id, normalised so `6` and `6.00` are not confused with strings; compare as raw bytes of the decoded id, matching how the reply echoes `request.ID`) to that call's `context.CancelFunc`.
2. `toolCalls.start` registers the call and its cancel function BEFORE `running.Go` starts the worker, and removes it when the worker returns. A call whose context has ended is not started (today's rule, `mcp.go:51-57`).
3. Pending entries are removed on reply, on the waiting context's end, and when the parent call is cancelled (that ends the waiting context, so one removal path suffices if it runs in a `defer`).
4. A nil registry (literal `mcpPeer` in existing tests) makes `request` return an error; nothing panics.

**Files**: `internal/wake/mcp.go` (about +40 lines).

**Validation**:
- [ ] `TestOutboundCancelBeforeStart` and `TestOutboundPendingEnds` pass.
- [ ] `go test ./internal/wake/` is green, including the tests that build `mcpPeer` literals.

## Subtask T015 - The reader: responses and cancellation

**Purpose**: route the client's responses and cancels; stop answering responses with `-32600`.

**Steps**:
1. In `read` (`mcp.go:120-150`), decode into `rpcMessage` and branch before the `Invalid Request` case at `mcp.go:132-134`:
   - **Response**: `method` empty, `id` present, and `result` or `error` present. Deliver it to the pending entry with that id. An unknown or already-finished id is dropped silently (D6: "A reply with an unknown id is dropped"). Do not write anything back.
   - **`notifications/cancelled`** with no id: read `params.requestId`; if it names an in-flight `tools/call`, call its cancel function. An unknown id is ignored.
2. Keep every existing case and its order otherwise. A message that is neither a valid request nor a valid response still gets `-32600`, as today. `rpcMessage.Result` is `any`; for the response branch you need the raw bytes, so decode the result as `json.RawMessage` (a second small struct for responses is fine).
3. Responses are handled on the reader goroutine without blocking it: deliver into a buffered channel of size 1, so a slow or gone waiter cannot stall the reader.

**Files**: `internal/wake/mcp.go` (about +25 lines).

**Validation**:
- [ ] `TestOutboundResponseRouted`, `TestOutboundUnknownReplyDropped` and `TestOutboundCancelEndsCall` pass.
- [ ] `TestSingleWriter` and `TestStdoutFailure` are unchanged and green: outbound requests go through `p.send` to the single writer, never straight to stdout.

## Subtask T016 - Capability capture and the request API

**Purpose**: record the client's form capability at `initialize`, and expose `request` and `formCapable` for WP05.

**Steps**:
1. In `respond`'s `initialize` case (`mcp.go:181-186`), read `params.capabilities.elicitation.form` and store presence in the registry. Store only a boolean; never log client params.
2. Leave the `initialize` result byte for byte as it is (protocol version, capabilities, server info). `TestHandshake` must pass unchanged.
3. Implement `request(ctx, method, params)` as described under "API this WP provides": allocate the id under the lock, register the pending entry, send through `p.send(ctx, ...)`, wait for the reply or `ctx.Done()`, remove the entry in a `defer`.
4. Implement `formCapable()`; false with a nil registry.
5. Add a short doc comment on each, naming D6 and that the commit point is the caller's (WP05).

**Files**: `internal/wake/mcp.go` (about +20 lines).

**Validation**:
- [ ] `TestOutboundFormCapability` and `TestHandshake` pass.
- [ ] The hand-off records the two ambiguities under "Notes for the implementer".

## Subtask T017 - Cap and gates

**Purpose**: raise the `wake` cap by the measured delta and run every gate.

**Steps**:
1. Measure non-test `.go` lines of `internal/wake` with the size gate (`<GO> test -count=1 -v -run TestSizeGate ./internal/buildgate`). Expected about +80 (plan: outbound ~80).
2. Edit only the `wake` row of `internal/buildgate/gates_test.go`: raise it by the measured delta, with a `// measured +N: <reason>` comment in the row's style (for example "operator-join-form WP03: measured +N (A -> B) for outbound MCP requests, the response and cancel branches and the form capability"). This is the sanctioned out-of-map edit (the file is owned by WP08); record it in the hand-off. Never touch another row.
3. Run the gates below.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines.
- Raise a cap only by the measured delta of this WP, in the same commit as the code, with the reason.
- Never raise a cap ahead of its code, and never touch another package's row.
- Order of the `wake` row (tasks.md): WP01, then WP03, then WP04, WP05, WP06. WP02 and WP07 run alongside you but do not touch the `wake` row.

## Freeze pins (the freeze-pin rule)

This WP edits no contract document. If a `freeze.md` row changes anyway, run `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin; none is expected, so a changed row is a finding to report.

## Safety rules (every one applies)

- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump, in a shell, a test log or a failure message.
- Never read credential, bearer, token or stage files. Tests make their own values in `t.TempDir()`.
- No live host change and no live bus. Tests run against pipes and fakes only.
- Never log or echo client `initialize` params or elicitation answers; store the capability as a boolean.
- Cite issues as `agent-bus#N`, never as a bare number with a hash sign.
- Office4 carries the live bus: run load or repeat runs with `nice -n 19` and `-p 16`.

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
- Implement with: `spec-kitty agent action implement WP03 --agent <name> --mission operator-join-form-01MAQW4B`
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
2. `<GO> vet ./internal/wake/...` and `GOOS=windows <GO> vet ./internal/wake/...` are clean.
3. Targeted tests: `<GO> test -race -count=1 ./internal/wake/ -run 'TestHandshake|TestOutbound|TestSingleWriter|TestStdoutFailure'`, with any build tags those files need (check the `//go:build` lines of the files you touch; if one is tagged, run it with its tag too).
4. Everything that counts the package: `<GO> test -count=1 ./internal/wake/` (whole package) and `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
5. One untagged `<GO> test -p 16 ./...` over the module, green, before the WP is called verified.

A gate you cannot run is named with the reason; it is never reported as passed.

Then commit with a scoped `git add` of the files you changed (no `git add -A`), run `spec-kitty agent tasks mark-status T013 T014 T015 T016 T017 --status done --mission operator-join-form-01MAQW4B`, and move the WP to `for_review`.

## Definition of Done

- [ ] `internal/wake/mcp_outbound_test.go` holds the six `TestOutbound*` tests, each naming its risk; the hand-off lists how each failed on the base.
- [ ] Responses are routed by id; unknown or late replies are dropped with nothing written back; `-32600` is still returned for messages that are neither request nor response.
- [ ] `notifications/cancelled` cancels the named in-flight `tools/call`; calls are registered before their workers start; pending entries are removed on every exit path.
- [ ] `initialize` records `capabilities.elicitation.form`; its result is unchanged and `TestHandshake` passes unchanged.
- [ ] `request` and `formCapable` exist for WP05, are nil-safe, and do not implement the commit point or `join_form_busy`.
- [ ] `gofmt -l` clean; `go vet` and `GOOS=windows go vet ./internal/wake/...` clean.
- [ ] Targeted tests above green with `-race`; one untagged `go test ./...` green.
- [ ] The `wake` cap is raised only by the measured delta, with the reason, in the same commit as the code.
- [ ] No `freeze.md` row changed (if one did: `TestFreezeRows -update-freeze-rows` run and the pin committed).
- [ ] `spec-kitty agent tasks mark-status` recorded for T013 to T017.
- [ ] An empty `elicitation: {}` is recorded as form support (T-11), with a test row. The hand-off names the one known limit: the `2025-06-18` protocol version with titled `oneOf` (for WP08's operator check).

## Risks and reviewer guidance

- **Value receiver.** State put on the `mcpPeer` value itself is silently copied and lost. Reviewers check that every new field lives behind a pointer shared by reader and workers.
- **Registration order.** A cancel arriving between `tools/call` and worker start must not be lost (`TestOutboundCancelBeforeStart`).
- **Reader stalls.** Delivering a response must never block the reader (buffered channel, entry removed on waiter exit).
- **Scope creep.** No outcome code, no form, no lock and no join logic here; those are WP05's. A reviewer finding them here should ask for them to move.
- **Back-compat capability.** Per T-11, an empty `elicitation: {}` counts as form support, as does `elicitation.form`. Only a missing `elicitation` means no form.
- **Protocol version.** Unchanged by design; flagged for the operator check in WP08.
- **Out-of-map edits.** Only the `wake` cap row is expected. Any edit to `attach.go` (owned by WP06) must be one line, with its reason in the hand-off.
