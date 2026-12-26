---
work_package_id: WP05
title: join_form and join_acknowledge, Claude path (IC-05)
dependencies:
- WP01
- WP02
- WP03
- WP04
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-007
- FR-008
- FR-011
- NFR-001
- NFR-002
- NFR-003
planning_base_branch: feat/operator-join-form
merge_target_branch: feat/operator-join-form
branch_strategy: Planning artifacts for this mission were generated on feat/operator-join-form. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/operator-join-form unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-operator-join-form-01MAQW4B
base_commit: e92a38a267128d390e7e7a4313780e6493af2dd6
created_at: '2026-12-26T06:13:03.263301+00:00'
subtasks:
- T024
- T025
- T026
- T027
- T028
- T029
phase: Phase 3 - Projection, join tools, Codex mode
agent: claude
history:
- at: '2026-12-26T01:01:58Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent:
- internal/wake/joinform.go
- internal/wake/joinform_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/wake/joinform.go
- internal/wake/joinform_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP05 - join_form and join_acknowledge, Claude path (IC-05)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

---

> **Task-time rulings (plan.md, "Task-time rulings" T-1..T-14) govern this prompt where they differ.**

## Objective

Implement the two pre-bind MCP tools that WP01 froze. `join_form` shows the operator one form of accepting `project / role` pairs through MCP elicitation, joins only an accepted listed pair through the scoped enrolment code, and returns a catalogued outcome for every other answer. `join_acknowledge` acknowledges the digest that `join_form` presented, for the accepted pair only. In the Claude launcher session (`attach --wait-for-join`) the waiting supervisor then adopts the session and reaches ready exactly as it does today. The model triggers the join and relays the result; it never chooses (Directive 6, FR-002).

Read first, in this order:
- `kitty-specs/operator-join-form-01MAQW4B/plan.md`: D1, D2, D3, D3a, D6 (the commit point), D9, D10, the Test budget, and the "Round-2 folds" section, which governs where it differs: R2-3a, R2-8 and R2-new3 change this WP.
- `kitty-specs/operator-join-form-01MAQW4B/contracts/join-form-tool.md` and `contracts/join-outcome-codes.md`.
- `kitty-specs/operator-join-form-01MAQW4B/data-model.md`: "Form request", "Form answer to outcome", "Accepted pair" (R2-3a adds the presented intent ID to it).
- `kitty-specs/operator-join-form-01MAQW4B/research.md`: R1 (what each client answers), R2 (one form), R8 (why acknowledgement reuses the `--digest` path).
- The WP01, WP02, WP03 and WP04 prompts in this `tasks/` directory and their hand-offs: the frozen descriptors and codes, `(c *Client) JoinChoices`, the `request` and `formCapable` API, and `data.waits`.

Requirements: FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-007, FR-008, FR-011, NFR-001, NFR-002, NFR-003.

## Context

- **What exists after WP01 to WP04.**
  - WP01 froze `join_form` (operation `join.form`, input `{}`) and `join_acknowledge` (operation `join.acknowledge`, input `{digest}`) in `mcp-tools.schema.json` and mirrored them in `frozenToolDescriptors` (`internal/wake/tools.go`), with optional `title` and `annotations` on those two only. It added the ten outcome codes to `internal/contract/codes.go` and the catalogue. If WP01 had to add a hold in `channelTools.call` that refuses the two operations, this WP replaces it.
  - WP02 added `(c *Client) JoinChoices(ctx, conversation)` in `internal/cli/joinchoices.go`. It returns the typed `pairs` of `join.choices` (`{project, role, accepting, reason?}`, reason `lead_taken`, `role_full` or `not_open`), in D1 order, and writes nothing (C-006).
  - WP03 put the outbound registry inside the pointer-held `toolCalls` and gave `mcpPeer` `request(ctx, method, params) (json.RawMessage, *rpcError, error)` and `formCapable() bool`. Both are nil-safe. A tool worker's context is cancelled by `notifications/cancelled` for its call.
  - WP04 moved command-less waits to `data.waits` in the `enroll advance` projection and stopped the single-project auto-pick for a wholly unscoped run (D4). This WP always runs the scoped advance, so D4 does not change its path; `data.waits` is simply not relayed as choices.
- **Today's code you build on.**
  - `channelTools` (`internal/wake/tools.go:334-343`) holds the client, the fixed conversation, the live bound context and the channel presentation. `call` (`tools.go:472-502`) dispatches by name; anything not special goes to `callBound` (`tools.go:504-523`), which refuses `not_member` while unbound. The two new tools must not go there: they are exempt from the unbound rule.
  - `toolClient` (`tools.go:316-320`) has `Call`, `Acknowledge` and `ReplayToolAttempt`. The scoped advance is `(*cli.Client).EnrollAdvance(ctx, opts map[string]string, _ io.Reader) (contract.Result, error)` (`internal/cli/enroll.go:127`). Add a narrow interface or method set in `joinform.go` for what the join tools need (choices, enrol advance, conversation state) rather than widening `toolClient` for every tool.
  - The `--digest` continuation (`internal/cli/enroll.go:422-447`) acknowledges the presented policy with no nonce, and re-presents once on a replacement policy without acknowledging it. `join_acknowledge` reuses exactly this path (D3a, R8). The channel `governance_acknowledge` and its nonce (`confirm.go:41`, `tools.go:434-470`) are unchanged.
  - The launcher session runs `attach --wait-for-join`. Its supervisor polls the local conversation state in `awaitOperatorJoin` (`internal/wake/supervisor.go:627-634`) and adopts the session that the operator's enrolment saved (`supervisor.go:107-109`, agent-bus#428). A scoped advance run in the attach process writes the same local state, so the supervisor adopts it with no change. Do not change `awaitOperatorJoin`, the silent waiter or the ordinary and launch-id attach paths (FR-011).
  - Attach holds the per-conversation lock for its whole run (`internal/cli/attach_hold.go:19`, D92), so there is one attach process per conversation. The "conversation's join lock" of D6 is therefore a process-local mutex in the join tool state, held across the accept-versus-cancel decision. No new file lock is needed; say so in the hand-off.
- **Claude only.** Codex mode (`attach --provider codex`, D8) is WP06. Write the accepted-pair record and a "joined" hook so WP06 can bind on every joined result (R2-3a), but do not implement the thread-id logic, `hand_polling` or binding here.

## Branch Strategy

- Planning/base branch: `feat/operator-join-form`. Final merge target: `feat/operator-join-form`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP05 --agent <name> --mission operator-join-form-01MAQW4B`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- This WP binds a conversation to a session. The reviewer brief must name the identity property: "only an operator-accepted, listed pair is joined, for this attach process's conversation only, and nothing is joined on cancel, decline, a lost race or any refusal".
- Run no Spec Kitty command beyond the WP lifecycle (claim, `mark-status`, move to `for_review`).
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output.
- Never push to `main`, never `git stash`. Questions for Kent go to the lead.

## Owned files (exact; disjoint from every other WP)

- `internal/wake/joinform.go` (new, about 170 lines)
- `internal/wake/joinform_test.go` (new)

Sanctioned out-of-map edits (record each in the hand-off with a one-line reason):
- `internal/wake/tools.go` (owned by WP01, finished by then): dispatch `join_form` and `join_acknowledge` in `call` to the join tools before the `callBound` default, which exempts them from the unbound `not_member` rule; remove WP01's hold if there is one. Keep it to the dispatch lines and a field on `channelTools` if one is needed.
- `internal/wake/attach.go` (owned by WP06, which starts after this WP): hand the peer (its `request` and `formCapable`) to the join tools in the Claude path, at the place the peer and `channelTools` are built (`attach.go:93-95`). A few lines only.
- `internal/buildgate/gates_test.go`: the `wake` cap row only.

## Tests this WP owns (plan "Test budget")

| Test | Layer | Risk it guards |
|---|---|---|
| `TestJoinFormOutcomes` | wake joinform | An outcome returns the wrong code, no next step, or joins (NFR-001, FR-007, FR-008) |
| `TestJoinFormOperatorChooses` | wake joinform | The model can choose: a single pair auto-joins, an unlisted answer joins, or an advance runs before accept (FR-002, FR-003) |
| `TestJoinFormCancelThenLateAccept` | wake transport plus joinform | A cancel or a late reply joins anyway; the retry does not show the form (NFR-002, the owning test) |
| `TestJoinAcknowledge` | wake joinform | An acknowledgement without an accepted join, with another digest, or for a replacement intent changes anything (D3a, R2-3a) |
| `wait_for_join_test.go` (existing, unchanged) | wake | Something is offered or joined before `/agent-bus` (FR-011) |

Each new test is written before the code it guards and seen to fail first; the hand-off lists how each failed. Use the existing fakes (`startBus`, `joinFixture`, `intentFixture`, `startLocal` in `internal/wake/fakes_test.go`) and a scripted MCP client over pipes; do not edit `fakes_test.go` (it belongs to no WP). If a helper is missing, write it in `joinform_test.go`.

## Subtask T024 - The owning tests, written first

**Purpose**: pin every outcome and the two operator-choice risks before the code exists.

**Steps**:
1. `TestJoinFormOutcomes`, one table row per outcome. Each row names its risk, sets up the fake bus and the scripted client, calls `join_form` (or `join_acknowledge`) over `tools/call`, and asserts the code, a non-empty next step, and that no `session.join`, `enroll` advance or acknowledgement reached the fake bus unless the row joins:
   - `join_form_unavailable`: the client's `initialize` declares no `capabilities.elicitation.form`. No `elicitation/create` is sent at all.
   - `join_cancelled`: the client answers `{action: "cancel"}`.
   - `join_declined`: the client answers `{action: "decline"}`.
   - `join_not_accepting`: every pair is not accepting. No form is sent; `data.pairs` holds every pair with its reason, in order; the message is the fixed catalogue text (R2-new3, the 300-character envelope limit).
   - `join_already_joined`: the conversation already has a saved session. No form; the next step is the `session status` command for this conversation (D10).
   - `join_choice_stale`: the accepted pair filled meanwhile (the scoped advance returns the `role` boundary, or a `state_conflict` naming another scope).
   - `join_choice_conflict`: a pending intent for another scope persists; the result is operator work carrying the existing cancel command for that intent (R2-8).
   - `join_form_busy`: a second `join_form` while one form is open.
   - `join_choice_invalid`: an accept whose value is not one of the listed consts.
   - `join_acknowledge_unexpected`: `join_acknowledge` with no accepted join.
2. `TestJoinFormOperatorChooses`:
   - With exactly one accepting pair, the form is still sent (FR-003) and nothing reaches the bus before the answer.
   - The `requestedSchema` has one required string property whose `oneOf` lists exactly the accepting pairs as `{const, title}`, in D1 order; not-accepting pairs appear only in the message text.
   - An accept with an unlisted const returns `join_choice_invalid` and no advance runs.
   - The only advance ever sent is scoped `--project P --role R` for the accepted pair; an unscoped advance is never sent.
3. `TestJoinFormCancelThenLateAccept` (NFR-002): the scripted client opens the form, sends `notifications/cancelled` for the `tools/call`, then sends a late `{action: "accept"}` for the `elicitation/create` id. Assert that the fake bus received no join or advance, that the local conversation state (`ReadConversation`) has no session and no saved join request, and that a second `join_form` shows the form on the first try.
4. `TestJoinAcknowledge` rows: no accepted pair; a digest that was not presented; an accepted pair whose current intent is a replacement (a different intent ID); the happy path, which runs the scoped `--digest` advance once and returns the enrol result (boundary `channel` in the Claude path).
5. Run them on the base: they fail (the tools are unimplemented or held). Record the failures for the hand-off.

**Files**: `internal/wake/joinform_test.go`.

**Validation**:
- [ ] Every row names its risk in a comment.
- [ ] No test reads a real profile; all directories are `t.TempDir()` and every directory variable is set with `t.Setenv`.

## Subtask T025 - Building the form and the no-form outcomes

**Purpose**: D1, D2, D9 and D10: decide whether a form can be shown, and build it.

**Steps**:
1. In `joinform.go`, `join_form` first checks, in this order, and returns without sending any request:
   - a form is already open in this process: `join_form_busy`;
   - the conversation already has a session in the local state: `join_already_joined`, with `contract` next step `agent-bus session status --conversation C` (D10);
   - `formCapable()` is false: `join_form_unavailable` (D9). A missing capability is never reported as a decline (P6).
2. Read the choices with `JoinChoices` (WP02). It writes nothing (C-006), so a rerun after any non-joined outcome starts fresh (P5). A refusal from the read is returned as is.
3. No accepting pair: `join_not_accepting`, with the full ordered list in `data.pairs` and the fixed catalogue message (R2-new3). No form.
4. Build the elicitation request (data-model "Form request"):
   - `message`: "Choose the project and role for this session." When anything is not accepting, a second paragraph: "Not accepting more agents: P <middle dot> lead (taken), Q <middle dot> worker (full)." (the product text uses U+00B7; take the exact wording WP01 froze in the surfaces text).
   - `requestedSchema`: `{type: object, required: [scope], properties: {scope: {type: string, title: "Project and role", oneOf: [{const: "<project>/<role>", title: "<project> U+00B7 <role>[ (vacant)]"}]}}}`. `(vacant)` marks a vacant lead.
     - Note (2026-12-26): no form title carries ` (vacant)` (orchestrator ruling, WP05). Correction from the post-merge Codex review (F6): a lead is listed while it accepts another holder, so with a lead limit above 1 a lead that has a holder can still be listed; the slice-4a `surfaces.md` text says so.
   - Keep a map from each const to its pair. The const is opaque to the operator; the server maps it back.
5. Mark the form open (for `join_form_busy`) before sending, and clear it on every exit path.

**Files**: `internal/wake/joinform.go`.

**Validation**:
- [ ] The `unavailable`, `already_joined`, `busy` and `not_accepting` rows of `TestJoinFormOutcomes` pass, with no `elicitation/create` sent.
- [ ] `TestEverydaySurfacesNameNoAdminCommandOrSetting` stays green: no text names an admin setting (P18).

## Subtask T026 - The answer, the commit point and the scoped advance

**Purpose**: D3, D6 and R2-8: only an accepted listed pair is joined, and a cancel either wins cleanly or loses cleanly.

**Steps**:
1. Send the form with `request(ctx, "elicitation/create", params)`, where `ctx` is the tool call's context (cancelled by `notifications/cancelled`, WP03).
2. Map the answer:
   - a Go error from a cancelled context, or `{action: "cancel"}`: `join_cancelled`;
   - `{action: "decline"}`: `join_declined`;
   - `{action: "accept"}` with a const not in the map: `join_choice_invalid`;
   - `{action: "accept"}` with a listed const: go to the commit point.
   The `cancelled` and `declined` next steps carry the "If no form appeared" text from the catalogue (D9), so a non-interactive client that answers without showing a form still tells the operator how to proceed (FR-008, spec US2).
3. **Commit point (D6).** Under one process-local mutex, decide once between the accept and the cancel:
   - if the tool context has already ended, drop the answer: `join_cancelled`, nothing written;
   - otherwise record "committed" and release the mutex. From here a later cancel does not stop the advance: run it with a context detached from the tool call's cancellation (keep its deadline bounded by the existing enrol timeouts).
4. Run the scoped advance: `EnrollAdvance` with `conversation`, `project` and `role` for the accepted pair (`--role lead` for a lead pick: the pick is the approval, ruling 5, FR-005). Never an unscoped run (D3).
5. Map the result boundary (D3, PR-8, R2-8):
   - `acknowledgement`: record the accepted pair `{project, role, intent ID, digest presented}` (R2-3a) and return the enrol data with the instructions and the `join_acknowledge` step (`data.next_command` names the tool and the digest).
   - `ready` and `channel`: return as is.
   - `approval` (an admin policy needs approval) and `workspace` (an unmapped clone): return as operator work with the existing enrol data and operator command; no model step.
   - `role` (the pair filled meanwhile) or `state_conflict` naming another scope: `join_choice_stale`, next step "invoke agent-bus again". A command that continues another scope is never handed to the model.
   - A pending offer that matches the accepted pair: accept it with that pair inside this call; do not hand its command to the model (R2-8).
   - A conflicting pending intent for another scope that persists: `join_choice_conflict` as operator work, carrying the existing cancel command for that intent (the operator runs it). A rerun of the form must not loop on it: it reaches the same outcome once, with the same command.
   - A lost reply after commit: the existing attempt recovery reports `outcome_unknown` or recovers on the next call. Never report "nothing joined" after commit.
6. Call the "joined" hook (a function field, nil in the Claude path) on every joined result, including a recovery that `join_form` itself returns, so WP06 can bind (R2-3a).

**Files**: `internal/wake/joinform.go`.

**Validation**:
- [ ] `TestJoinFormOperatorChooses` and `TestJoinFormCancelThenLateAccept` pass with `-race`.
- [ ] The `cancelled`, `declined`, `invalid`, `stale` and `conflict` rows pass.
- [ ] A test (in `TestJoinFormCancelThenLateAccept` or a row) shows that a cancel arriving after commit does not stop the advance and the result is the joined one or `outcome_unknown`, never `join_cancelled`.

**Edge cases** (lean rule; one-line notes, not machinery):
- The operator closes the form after submit: the commit point has already decided; handled by step 3.
- A project fills between form and submit: `join_choice_stale` (step 5).
- A model with a shell runs the join command itself: not a security boundary (C-005, FR-012); no code here.

## Subtask T027 - join_acknowledge

**Purpose**: D3a and R2-3a: the pre-bind acknowledgement for the pair this process accepted.

**Steps**:
1. `join_acknowledge(digest)` reads the accepted pair. With none, or with a digest other than the one presented, return `join_acknowledge_unexpected` and change nothing.
2. Run `EnrollAdvance` with the same `conversation`, `project`, `role` and `digest`: the path of today's CLI `--digest` run (`internal/cli/enroll.go:422-447`). It acknowledges the presented policy and never a replacement.
3. If the current intent is not the recorded intent ID (a replacement), refuse `join_acknowledge_unexpected` and change nothing (R2-3a). If the advance itself re-presents a replacement policy (`acknowledgement_required` with new data), return that result with its `join_acknowledge` step updated to the new digest and update the accepted pair, so the model reads the new instructions first.
4. Return the enrol result. In the Claude path the boundary is `channel`: the confirm prompt follows as today, through `governance_acknowledge`'s nonce on the channel, unchanged. Call the "joined" hook on success.
5. Clear the accepted pair after a successful acknowledgement, so a second call is `join_acknowledge_unexpected`.

**Files**: `internal/wake/joinform.go`.

**Validation**:
- [ ] Every `TestJoinAcknowledge` row passes.
- [ ] `TestEnrollmentToolPresentation` and the other `governance_acknowledge` tests in `tools_test.go` pass unchanged.

## Subtask T028 - Wiring into the Claude attach path

**Purpose**: make the tools reachable in a real attach, before binding, without changing any other path.

**Steps**:
1. `internal/wake/tools.go` (out-of-map, owned by WP01): in `call`, dispatch `join_form` and `join_acknowledge` to the join tools before the `callBound` default. They run while unbound; every other tool keeps the unbound `not_member` rule. Replace WP01's hold if it exists.
2. `internal/wake/attach.go` (out-of-map, owned by WP06): give the join tools the peer's `request` and `formCapable` and the client at `attach.go:93-95`. Do not touch `attachArgs` (WP06 owns the fifth form).
3. Check that `attach --wait-for-join` adopts the session the join wrote: the supervisor's `awaitOperatorJoin` sees the saved session and continues to channel confirmation and readiness, unchanged. A short wiring test in `joinform_test.go` is enough; the full rehearsal is WP08's (`TestJoinFormClaudeRehearsal`).
4. Run `wait_for_join_test.go` unchanged: nothing is offered or joined before the operator invokes `/agent-bus` (FR-011, agent-bus#428).
5. Note for WP08 in the hand-off: attach itself under real Codex (R3) and real-client rendering of a titled `oneOf` at protocol `2025-06-18` (WP03's note) were not verified here; they belong to the operator's scratch-profile check.

**Files**: `internal/wake/tools.go`, `internal/wake/attach.go` (both out-of-map).

**Validation**:
- [ ] `TestWaitForJoin*` pass unchanged; `TestToolDescriptors`, `TestToolArguments` and `TestToolWireIdentityAndBoundReplay` pass.
- [ ] `git diff` of `tools.go` and `attach.go` shows only the dispatch and the wiring.

## Subtask T029 - `wake` cap and gates

**Steps**:
1. Measure `internal/wake` with the size gate (`<GO> test -count=1 -v -run TestSizeGate ./internal/buildgate`). Expected about +170 (plan: joinform ~170).
2. Raise only the `wake` row of `internal/buildgate/gates_test.go` by the measured delta, after WP04's raise, with a `// measured +N: <reason>` comment in the row's style (for example "operator-join-form WP05: measured +N (A -> B) for join_form and join_acknowledge, the commit point and the boundary mapping"). Record it in the hand-off.
3. Run the gates below.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines.
- Raise a cap only by the measured delta of this WP, in the same commit as the code, with the reason.
- Never raise a cap ahead of its code, and never touch another package's row.
- Order of the `wake` row (tasks.md): WP01, WP03, WP04, then this WP, then WP06.

## Freeze pins

This WP edits no contract document. If a `freeze.md` row changes anyway, run `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin; none is expected, so a changed row is a finding to report. If a frozen descriptor or code seems wrong, stop and tell the lead; do not edit WP01's contract files.

## Safety rules (every one applies)

- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump, in a shell, a test log or a failure message. Check one named variable, set or not, and nothing more.
- Never read credential, bearer, token or stage files. Tests make their own values in `t.TempDir()`.
- No live host change and no live bus. Tests run against the fake bus and pipes only.
- Never log or echo an elicitation answer, a digest beyond what the result already carries, or a bearer.
- Cite issues as `agent-bus#N`, never as a bare number with a hash sign.
- Office4 carries the live bus: run repeat or race runs with `nice -n 19` and `-p 16`.

## Gates before `for_review`

Use this toolchain prefix for every Go command, shown as `<GO>`:

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local nice -n 19 go
```

1. `gofmt -l .` prints nothing.
2. `<GO> vet ./internal/wake/... ./internal/cli/...` and `GOOS=windows <GO> vet ./internal/wake/... ./internal/cli/...` are clean.
3. Targeted tests: `<GO> test -race -count=1 ./internal/wake/ -run 'TestJoinForm|TestJoinAcknowledge|TestWaitForJoin|TestTool|TestHandshake|TestOutbound|TestEnrollmentTool'`. Check the `//go:build` lines of the files you touch; run tagged files with their tags, and `-tags hostedintegration,contractclock` together where combined-tag files exist.
4. Everything that counts the package: `<GO> test -count=1 ./internal/wake/ ./internal/cli/` and `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
5. One untagged `<GO> test -p 16 ./...` over the module, green, before the WP is called verified.

A gate you cannot run is named with the reason; it is never reported as passed.

Then commit with a scoped `git add` of the files you changed (no `git add -A`), run `spec-kitty agent tasks mark-status T024 T025 T026 T027 T028 T029 --status done --mission operator-join-form-01MAQW4B`, and move the WP to `for_review`.

## Definition of Done

- [ ] `TestJoinFormOutcomes`, `TestJoinFormOperatorChooses`, `TestJoinFormCancelThenLateAccept` and `TestJoinAcknowledge` exist, each row naming its risk; the hand-off lists how each failed on the base.
- [ ] `join_form` sends no form when unavailable, busy, already joined or nothing is accepting; otherwise one form listing exactly the accepting pairs in D1 order, with not-accepting pairs in the message.
- [ ] Only an accepted listed pair is joined, through a scoped advance; a cancel that wins the commit point writes nothing; a cancel after commit does not stop the advance; a lost reply after commit is never reported as nothing joined.
- [ ] Boundaries are mapped per D3 and R2-8; no command for another scope reaches the model.
- [ ] `join_acknowledge` checks project, role, intent ID and digest (R2-3a) and reuses the `--digest` path; the channel `governance_acknowledge` is unchanged.
- [ ] The "joined" hook exists for WP06 and is called on every joined result.
- [ ] `wait_for_join_test.go` passes unchanged (FR-011).
- [ ] `gofmt -l` clean; `go vet` and `GOOS=windows go vet ./internal/wake/... ./internal/cli/...` clean.
- [ ] Targeted tests green with `-race` and their tags (`-tags hostedintegration,contractclock` together where needed); one untagged `go test ./...` green.
- [ ] The `wake` cap is raised only by the measured delta, with the reason, in the same commit as the code.
- [ ] No `freeze.md` row changed (if one did: `TestFreezeRows -update-freeze-rows` run and the pin committed).
- [ ] The out-of-map edits to `tools.go`, `attach.go` and the cap row are listed in the hand-off with their reasons.
- [ ] `spec-kitty agent tasks mark-status` recorded for T024 to T029.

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

## Risks and reviewer guidance

- **Identity.** The reviewer checks that the only write is the scoped advance for an accepted listed pair, for this process's fixed conversation, and that no path runs an unscoped advance or names another conversation.
- **Commit point.** A cancel must either win before commit (nothing written) or lose after it (the advance completes or reports `outcome_unknown`). A reviewer should look for a window where the tool context's cancel aborts a started advance, which would leave a half-join.
- **Commands for another scope.** `join_choice_stale` and `join_choice_conflict` never hand a continuation command to the model; the conflict's cancel command is operator work only.
- **Busy flag.** It must clear on every exit path, or the next `/agent-bus` fails with `join_form_busy` (NFR-002 requires the next run to succeed on its first attempt).
- **Join lock.** D6 names "the conversation's join lock"; no such named lock exists today. With the attach hold (D92) making the process exclusive per conversation, a process-local mutex is the lock. If the reviewer disagrees, the lead decides.
- **Out-of-map edits.** `tools.go` and `attach.go` diffs must be limited to dispatch and wiring.
- **Not verified here.** Real-client form rendering at protocol `2025-06-18` and attach under real Codex are WP08's operator checks.
