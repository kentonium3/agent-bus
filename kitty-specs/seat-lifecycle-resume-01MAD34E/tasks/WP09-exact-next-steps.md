---
work_package_id: WP09
title: Exact next steps (IC-06)
dependencies: [WP08]
requirement_refs:
- FR-011
- FR-012
- FR-013
- C-004
- C-006
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-resume-01MAD34E
base_commit: c2f5c9a775edbabdd326d74370e2e64169de4957
created_at: '2026-12-22T11:00:09.173500+00:00'
subtasks: [T038, T039, T040, T041]
phase: Phase 4 — Next steps and polish
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: [internal/cli/commandgrammar_test.go]
execution_mode: code_change
model: ''
owned_files: [internal/messaging/program_read.go, internal/wake/supervisor.go, internal/wake/attach.go, internal/wake/timers.go, internal/wake/poller.go, internal/cli/attempts.go, internal/cli/commandgrammar_test.go, internal/wake/notify.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP09 – Exact next steps (IC-06)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter (or any user-defined profile), and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

**Read this first if you are implementing this task!**

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete. Feedback items are your implementation TODO list.
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP09 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

## Delivery posture (quoted verbatim from postures/lean-delivery@1.md)

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

The source posture has no digest line; this recorded line is copied verbatim from the style template:

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Every command this mission returns is complete and parseable, and reaches the agent unchanged (SC-004).

Done when:

- [ ] The `session_expired` next step is `agent-bus session join --conversation <C>`, with the caller's conversation filled in, from both `expiredSession` and `program_read.go` (FR-013, agent-bus#258).
- [ ] A terminal refusal at attach, and a session failure in the running heartbeat or poll worker, carry the reply's own `next_step.command` to the channel notification and to stderr (FR-012, D100, Directive 6 review finding 10).
- [ ] Wake uses the acknowledgement choice the server returned instead of building one (R-16 item 9; R-14 finding 21).
- [ ] The wake client continues after an away return without re-prompting, takes the resume path from `gone` or a resumable retirement, and reports the enrol command from a `session_retired` refusal (FR-011).
- [ ] A non-OK attempt replay keeps the bus's prerequisite command as `next_step.command`, with the handle in `attempt` (R-16 item 9; K-10).
- [ ] A Go grammar test parses every command this mission returns (FR-013, SC-004).
- [ ] No new warning is added. Any later warning uses agent-bus#257's command field (C-006).

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Where artifacts differ, the newest ruling wins: an A-n amendment, then research.md R-17, then R-16, then R-14, then the rest.
- Implementation uses Go 1.27.4 and the existing modules in `go.mod`. This mission adds none.
- Use temporary fixtures and generic references. Never print credentials, bearers, launch proofs or confirmation handles in diagnostic evidence.
- **Rulings that touch this WP:**
  - **A-6:** the non-resumable refusal's `next_step.command` is the exact enrol command with `--project`. Wake reports it unchanged.
  - **A-1:** no past-window approval exists, so wake never waits on one for a retired session.
  - **A-4:** continuity joins rotate. Wake's existing `AttachRejoin` path already expects rotation.
- **Directive 6 (C-004):** the bus decides and returns exact commands. Wake and the CLI carry them unchanged and build none of their own. No skill text carries a rule.
- **C-006:** this WP adds no warning. agent-bus#257 (the warning command field, freeze D107) is open at planning time. If a warning turns out to be needed, it waits for that field; tell the lead.
- **What WP08 provides** (this WP depends on it): the `session_retired` refusal, the resume decision that returns `session_expired` for a resumable retired session, and the CLI's exact-entry clearing of the binding on that refusal.
- **Code facts on `main` at 218db550 (verified):**
  - `expiredSession()` returns `session_expired` with the command `agent-bus session join` and no conversation (`internal/membership/sessions.go:230-234`; the artifacts cite `:232-236`). Callers: `Authorize` at `:207` and `:219`, which hold the session record.
  - `program_read.go:43` builds the same incomplete command when a held program read's snapshot is no longer admitted.
  - Wake's `run` returns a bare `contract.Code` (`internal/wake/supervisor.go:82-217`); attach reports it with `reportTerminal` (`internal/wake/attach.go:110-115`, `:171-178`), whose next step is always the catalogue text.
  - The attach-time drop: `return reply.Code` at `supervisor.go:162-165`; the cancelled-join prose at `:457-468`; the saved-receipt notice at `:236-249`; the built acknowledgement command `continuityCommand` at `:361-363`, used at `:245-246`, `:261-266` and `:382`.
  - The running workers send only a code: `failures := make(chan contract.Code)` (`:674`), read at `:745-746`; `reportFailure` (`:842-847`); the heartbeat at `timers.go:140-144`; the poller at `poller.go:73-75` and `:106-108`.
  - `finish` (`internal/cli/attempts.go:487-520`): a non-OK replay (`:500-507`) goes through `withAttempt` (`:548-560`), which overwrites `reply.Command` and `next_step` with the attempt command and drops the bus's command.
  - The grammar parser is `parseArgs` (`internal/cli/grammar.go:20`); `session.join` requires `--conversation` (`internal/cli/commands.go:189-197`).
- **Other owners:** WP04 owns `internal/membership/sessions.go`; WP05 owns `internal/messaging/program_access.go` and the held-read behaviour; WP06 owns the away note and its command; WP08 owns `internal/cli/join.go` and the CLI clearing; WP01 owns the wake and envelope schemas and D100's text.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP09 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- **Expected out-of-map edit (tasks.md):** `expiredSession` in `internal/membership/sessions.go` (WP04).
- **Likely further out-of-map edits that tasks.md does not list.** Make each one smallest, record it, and tell the lead:
  - `internal/wake/notify.go`: `notifyPending` (`:25-40`) and `preferenceCache.read` (`:123`) return a bare code to the poller. The poll worker carries the command only if they return it.
  - Go tests that pin the old command text: `internal/membership/sessions_test.go`, `choices_test.go`, `internal/api/renew_test.go`, `longpoll_test.go`, `wiring_test.go`, `internal/contracttest/run/provider_test.go`. Leave the frozen copies under `internal/contracttest/gates/testdata/` unchanged.
  - Existing wake and CLI test files (`internal/wake/*_test.go`, `internal/cli/attempts_test.go`). tasks.md lists no test files for this WP except `commandgrammar_test.go`.
- Run `gofmt -l` on every changed Go file and fix it before every push.
- If a change touches a freeze row or `TestFreezeRows` reports pin drift, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin.
- No bare issue references: write `agent-bus#258`, never the number alone after a hash.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP09 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T038 – `session_expired` next step carries `--conversation`

**Purpose**

The resume command must be complete as returned. Today the bus returns `agent-bus session join`, which the grammar refuses because `--conversation` is required (agent-bus#258; K-10; R-12 finding 7).

**Steps**

1. **Out-of-map:** change `expiredSession` (`internal/membership/sessions.go:230-234`) to take the conversation. Recommended signature `expiredSession(conversation string) *contract.Refusal`. The command becomes `agent-bus session join --conversation <C>`. Keep the `WWW-Authenticate: Bearer` header.
2. Update its callers. `Authorize` (`:207`, `:219`) passes `r.ConversationRef`. WP08's resume decision returns `session_expired` for a resumable retired session; pass that session's conversation too.
3. In `program_read.go:38-46`, the not-admitted branch has only the session id. Read the caller's view with `s.deps.Members.Session(c.Tx, session)` (as `program_access.go:50` does) and use its `ConversationRef`. If the session cannot be loaded, keep the refusal without guessing a conversation, and say so in the hand-in.
4. Do not change when either refusal fires. The held-read and admission behaviour belongs to WP04 and WP05.
5. Update the Go tests that pin the old text (out-of-map, listed above).

**Files**

- `internal/messaging/program_read.go`; out-of-map `internal/membership/sessions.go` and the pinning tests.

**Validation**

- [ ] `msg-expired` and the command text in `msg-held-read` pass (the held-read behaviour itself is WP04's).
- [ ] Slice-4a `wake-status-expired` and `wake-self-expired`, and slice-4 `seat-status-session-expired`, pass with the new command.
- [ ] Every vector WP02 reclassified for the new `session_expired` text passes; remove its pending marker.
- [ ] The command parses (T041).

**Edge cases / notes**

- The conversation in the command is the session's own, never one taken from the request body.
- `cancelledJoin` (`internal/membership/join.go:239-242`) already carries `--conversation`. Leave it.

### Subtask T039 – Wake: attach and the running workers carry the reply's command; use the returned acknowledgement choice

**Purpose**

When wake stops on a refusal, the channel and stderr show the exact command the bus returned (FR-012; K-11; D100). Wake follows the state and never builds a command (FR-011; Directive 6).

**Steps**

1. Introduce a terminal value that carries the code and the reply's command. Recommended: `type terminal struct { code contract.Code; command string }`. `supervisor.run` returns it.
2. **Attach-time paths** in `run`:
   - `:162-165`: return `reply.Code` with `reply.Command`;
   - `:183-185`: the refresh's code with `refresh.Command`;
   - the join paths, including the cancelled join at `:457-468`: the server's `cancelledJoin` command replaces the "Run session join" prose.
   Purely local failures (a bind error, a response that does not decode) have no command; the report falls back to the catalogue text as today.
3. **Acknowledgement choice:** in `resumeContinuity` (`:230-343`) and `continuityWait` (`:366-384`), replace `continuityCommand` (`:361-363`) with the command from the reply's acknowledgement choice. That is the `choices` entry with approver `agent` that the server built from `acknowledgeCommand` (`internal/membership/choices.go:22`, `:65-68`). Delete `continuityCommand` once unused. If a pre-D97 saved receipt carries no choice (the replay case at `:236-249`), write the message without a command. Never build one.
4. **attach.go:** `reportTerminal` (`:171-178`) takes the command. When it is non-empty, the D100 `next_step` meta and the stderr `Next:` text are that exact command. Otherwise they keep the catalogue text. Follow D100 and the wake step 6 text in `surfaces.md` as WP01 left them.
5. **Running workers:**
   - change `failures` (`:674`) and `reportFailure` (`:842-847`) to carry the terminal value, and return it from `live` at `:745-746`;
   - heartbeat (`timers.go:140-144`): report `reply.Command` with the code;
   - poller (`poller.go:73-75`, `:106-108`): `readInbox` (`:124`) returns the reply's command with its code. For `preferenceCache.read` and `notifyPending`, make the smallest out-of-map edit in `notify.go`.
6. **Session expiry loop:** `run` already rejoins on `session_expired` (`:132-156`, `:210-214`). Keep that. Pass the command through only when the loop stops.
7. **FR-011 check:** after an away return the heartbeat simply succeeds (WP04), and `s.confirm.checked` is process-scoped (`:692`, `:722-727`), so no second prompt. A `session_retired` refusal is a `sessionFailure` (`:849-855`) and stops with the enrol command. WP08's CLI has already cleared the binding.

**Files**

- `internal/wake/supervisor.go`, `internal/wake/attach.go`, `internal/wake/timers.go`, `internal/wake/poller.go`, `internal/wake/notify.go`.

**Validation**

- [ ] Supervisor test: an attach-time terminal refusal whose reply carries a command shows that exact command in the channel notification meta and on stderr (quickstart row 19).
- [ ] Supervisor test: a running heartbeat failure (`not_member` with `session_retired`) carries the enrol command (quickstart row 19).
- [ ] A poll-worker failure carries the reply's command.
- [ ] Supervisor test (analyze F5, FR-011): a heartbeat answered `session_expired` for a gone or resumable rule-retired session drives the existing continuity join and carries on with no prompt; an away seat's next heartbeat returns it in place with no join. Quickstart row 5.
- [ ] A continuity acknowledgement wait prints the returned choice's command, byte for byte.
- [ ] `go test ./internal/wake/...` passes on Linux, macOS and Windows.

**Edge cases / notes**

- Do not log bearers or the channel nonce. A command never contains a credential.
- The `internal/buildgate` size gate caps `internal/wake`. Measure, and tell the lead if the cap must rise.

### Subtask T040 – CLI attempt replay keeps the prerequisite command

**Purpose**

A replayed attempt that the bus refuses (for example `acknowledgement_required` with its command) must show the bus's command, not the attempt's own replay command (R-16 item 9; K-10).

**Steps**

1. In `finish` (`internal/cli/attempts.go:500-507`), separate the two cases:
   - `replay && reply.Status != "ok"`: when the reply is a server refusal with a non-empty `reply.Command`, keep it as `next_step.command` and `reply.Command`. Add the handle in the envelope's `attempt` member only;
   - `sent && reply.Status == "uncertain"`: the outcome is unknown, so the attempt command stays the next step, as today.
2. Give `withAttempt` (`:548-560`) a way to keep the existing command. Recommended: a boolean parameter, or a sibling `withAttemptHandle`. Keep `next_step.text` consistent with the kept command's code.
3. A non-OK replay without a server command keeps today's behaviour.
4. Check that the CLI envelope schema (WP01) admits `attempt` alongside a server `next_step.command`.

**Files**

- `internal/cli/attempts.go`; an out-of-map edit to `internal/cli/attempts_test.go` if needed.

**Validation**

- [ ] CLI test: a non-OK replay of an attempt refused `acknowledgement_required` with a governance command keeps that command and carries the handle in `attempt` (quickstart row 18).
- [ ] CLI test: an uncertain send still returns the `--attempt` replay command.
- [ ] Existing attempt and recovery tests pass unchanged.

**Edge cases / notes**

- `pending_reconciliation` recording (`:502-506`) is unchanged.
- If WP08 had to edit `executeWriteMode` for the workspace default, rebase onto it and do not undo it.

### Subtask T041 – Command-grammar test over every command this mission returns

**Purpose**

One owning Go test that proves SC-004: every command this mission returns parses against the CLI grammar, with no missing required option (FR-013; quickstart row 18).

**Steps**

1. Create `internal/cli/commandgrammar_test.go`. Parse each command with `parseArgs` (`grammar.go:20`) after dropping the leading `agent-bus`, as `enrollMenu` does (`internal/cli/enroll.go:341-345`). Then check the operation and the option values.
2. Cover every command this mission returns, with realistic ids:
   - `agent-bus session join --conversation <C>` (`session_expired`, both sources);
   - `agent-bus enroll advance --conversation <C> --project <P> --role <R>` (`session_retired`, WP08);
   - `agent-bus session status --project <P> --conversation <C> --session <S> --include-departed` (the away note, WP06);
   - the approval and acknowledgement choices wake now uses (`internal/membership/choices.go:21-22`);
   - the attempt replay command `agent-bus <path> --attempt <ref>`, with and without `--discard`.
3. Take each command from the code that produces it, not from a hand-copied string, wherever the import graph allows. `TestImportGraph` checks production imports only. A CLI test already imports server packages (`hosted_shipped_refusal_integration_test.go`). Where a producer can't be reached, use a table row, and make sure a server-side test asserts the same exact string. Say which in the row's comment.
4. Add a positive control: the old `agent-bus session join` with no `--conversation` must fail to parse. That is the agent-bus#258 defect.
5. Name the risk in the test comment: a returned command that doesn't parse strands the agent (SC-004).

**Files**

- `internal/cli/commandgrammar_test.go` (new).

**Validation**

- [ ] The test fails on 218db550 for the `session_expired` command (red first), and passes after T038.
- [ ] Every command listed above is covered; the positive control fails as planted.

**Edge cases / notes**

- Placeholders such as `<from the prompt>` in local CLI hints are not server commands. Leave them out.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- **Red first.** The grammar test, the three supervisor tests and the replay test each fail on the WP08 base before the fix. Record the observed failure in the commit message.
- **Vectors made pass here** (remove each pending marker WP02 placed for WP09): `msg-expired` and the command text in `msg-held-read` (slice 1); `wake-status-expired` and `wake-self-expired` (slice 4a); `seat-status-session-expired` (slice 4); and every vector reclassified for the `session_expired` text (`lease-expiry.json`, `store.json`, `http-common.json`, `join.json`, `governance-republish.json`). Find them with `grep -rl 'agent-bus session join' docs/design/*/vectors`.
- Quickstart rows owned here: 18 and 19, and the wake half of row 5.
- Vector gates, as CI runs them:

```bash
go build -tags contractclock -o "$TMP/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-4a-contracts
```

  Add the format-4 secondary executable flag that WP02 adds. Run slice 4 as its CI job does (Linux and macOS, `--require-zero-exclusions`, exact pass counts).
- Targeted: `go test -count=1 ./internal/wake/... ./internal/cli/... ./internal/messaging/... ./internal/membership/...`. Then one untagged `go test ./...` before calling the WP done.

## Definition of Done

- [ ] Every listed subtask is complete and the Done when checks are backed by evidence.
- [ ] Changed surfaces match WP01's schemas, D100 text and catalogue, and WP02's vectors pass with their markers removed.
- [ ] Red-first tests record the observed base failure in the commit message.
- [ ] Relevant package tests and contract checks pass on all three platforms; any deliberate downstream red vector is named and assigned to its owning WP.
- [ ] No command is built on the client; `continuityCommand` is gone.
- [ ] No unrelated refactor, new module, compatibility shim, new warning or unrecorded out-of-map edit.
- [ ] `gofmt -l` is clean; the size gate passes or the lead accepted a measured cap change.
- [ ] Hand-in records checks run, failures, limitations and the exact review subject.

## Risks

- A worker path still sends a bare code, so the agent sees catalogue prose instead of the command. Check every `reportFailure` caller and every `sessionFailure` site.
- The replay fix also hides the attempt handle. Keep it in `attempt`.
- The grammar test copies strings and passes while production drifts. Source each command from its producer, or pair it with a server-side assertion.
- Windows: stderr line endings and notification writes must behave the same.
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Reviewer: **Fable 5.2**, or **Opus 5.5** if Fable is unavailable. Never the implementing model. The review record names the reviewing model and the effort used.

- tasks.md names no round-3 fix and no security property for WP09. Review against its goal ("every command this mission returns is complete and parseable, and reaches the agent unchanged") and its independent test (the grammar test and the wake supervisor tests).
- Check the requirement evidence and the exact owned-file boundary against tasks.md, and every recorded out-of-map edit.
- Check red-first evidence for each test.
- Check that wake carries `next_step.command` from attach **and** from the running heartbeat and poll workers (`supervisor.go`, `timers.go`, `poller.go`; K-11), on the channel and on stderr.
- Check that wake uses the returned acknowledgement choice and builds no command (R-16 item 9).
- Check that `attempts.go:500-507` and `withAttempt` (`:548-560`) keep the bus's prerequisite command on a non-OK replay, and keep the `--attempt` command for an uncertain send.
- Check that the grammar test parses every command the mission returns, sourced from its producer where possible, with a positive control.
- Check that no warning was added (C-006, agent-bus#257).
- Apply the two-round cap.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.

posture: lean-delivery@1 body:sha256:b80b2dba46e1504ac6ac985259cd10397063614701de8a131603f35ef4bdc2cc block:sha256:0a96fb54ddae735f2b77f55a7b66623cf80746b6a6242690ae01d846de39634e

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.
