---
work_package_id: WP08
title: Resume through the continuity join (IC-05)
dependencies: [WP04]
requirement_refs:
- FR-005
- FR-006
- FR-007
- SC-002
- SC-003
planning_base_branch: feat/seat-lifecycle-resume
merge_target_branch: feat/seat-lifecycle-resume
branch_strategy: Planning artifacts for this mission were generated on feat/seat-lifecycle-resume. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-lifecycle-resume unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-lifecycle-resume-01MAD34E
base_commit: a6eb709744c7aac306a234de7fcd733f86ae611e
created_at: '2026-12-22T06:18:02.810708+00:00'
subtasks: [T033, T034, T035, T036, T037]
phase: Phase 3 — Behaviour on the foundation (parallel after WP04)
agent: codex
history:
- at: '2026-12-21T00:00:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: [internal/membership/resume.go]
execution_mode: code_change
model: ''
owned_files: [internal/membership/join.go, internal/membership/acknowledge.go, internal/membership/resume.go, internal/cli/join.go, internal/cli/grammar.go, internal/cli/bearers.go, internal/cli/remove.go, internal/cli/enroll.go]
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP08 – Resume through the continuity join (IC-05)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP08 --note "..."` (stored in the status event log).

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

This WP is security-relevant: the widened join accepts an old bearer. It is implemented at **xhigh** effort.

Done when:

- [ ] `session join --conversation <C>` with the session's own bearer resumes an `away` session (credential rotated, incarnation bumped, A-4), a `gone` session (as today) and a rule-retired session within 7 days whose role slot and conversation are free, all as the same session id, with omitted project, role and workspace taken from the session (FR-005, FR-006, SC-002).
- [ ] A rule-retired session past the window, or whose slot or conversation is taken, and every deliberately retired session (including every pre-upgrade retirement, A-5), is refused `not_member` with `data.reason = "session_retired"`, the exact enrol command with `--project` in `next_step.command`, and `data.fresh_conversation: true` when the old conversation is taken (FR-007, SC-003, A-1, A-2, A-6).
- [ ] Every session-authenticated call from a retired session gets the answer the join would give: `session_expired` when the join would resume it, the `session_retired` refusal when it would not (R-17 fix 4).
- [ ] A revoked base credential or a stale identity epoch never reaches enrolment: it gets the existing credential-recovery answer, and resume rechecks both at redemption (A-6, P11).
- [ ] The CLI keeps the workspace omitted when it holds a saved session, handles the tagged refusal before its join fallback, and clears only the exact binding that received it; removal reconciliation checks the retirement cause (R-16 item 1, R-17 fix 5, K-8).
- [ ] The K-7 and K-8 vectors pass with their pending markers removed.

## Context & Constraints

- Read all mission inputs: `tasks.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/contract-deltas.md`, `quickstart.md` and `spec.md`, including Amendments A-1..A-6.
- The authoritative decomposition is `kitty-specs/seat-lifecycle-resume-01MAD34E/tasks.md`. Keep its subtask boundaries, dependencies and file ownership.
- Where artifacts differ, the newest ruling wins: an A-n amendment, then research.md R-17, then R-16, then R-14, then the rest. R-3's "past-window decision is that join intent" and spec scenario 4's operator approval are superseded by A-1: there is no past-window resume and no approval path for one.
- Implementation uses Go 1.27.4 and the existing modules in `go.mod`. This mission adds none.
- Use temporary fixtures and generic references. Never print credentials, bearers, launch proofs or confirmation handles in diagnostic evidence.
- **Rulings that touch this WP:**
  - **A-1:** within 7 days of a rule retirement, resume automatically; past it, refuse `not_member` with the exact enrol command. No approval.
  - **A-2:** a resume from rule retirement also needs the role's capacity and the conversation to be free.
  - **A-4:** an explicit `session join` on an away session rotates the credential and bumps incarnation, as a gone rejoin does.
  - **A-5:** every format-4 retirement is `deliberate` after migration (WP03), so none resumes.
  - **A-6:** the non-resumable refusal is machine-readable (`data.reason = "session_retired"`); the CLI clears exactly the binding that received it; a revoked base or stale epoch goes to credential recovery.
  - A-3 (SC-005 per command) does not change this WP.
- **Directive 6 (C-004):** the bus decides resumability and returns the exact next step. The CLI and wake only follow returned commands. No skill text carries a rule.
- **What WP04 already provides** (this WP depends on it; read its merged code first): `advance(session, now)` and the three call kinds (first external admission, continuity join, internal recheck); the widened pipeline join gate in `internal/api/pipeline.go`; the away return effects; the retirement cause at every retire site (`retirement {cause, at}`), with deliberate superseding rule. Reuse WP04's functions; do not duplicate the away return or the hold-end logic here.
- **Code facts on `main` at 218db550 (verified):**
  - `boundJoinBody` refuses any session bearer whose session is not `gone`, and requires the body's project and role to equal the session's unless it is a launch join (`internal/membership/join.go:41-57`, the check at `:51-52`). `joinRetryScope` (`:59-71`) uses it too.
  - `join` finds the continuity candidate with `joinSession` (`:192-202`), which scans `session_by_conversation` under `[agent, conversation]` across every project and role, refuses a live holder with the leave command, and matches only a `gone` session in the requested scope (`:274-297`).
  - `rejoin` (`:458-607`) reads `retirementDeadline` (`:467`), which errors when `retire_deadline` is nil, swaps the credential (`:566`), bumps `Incarnation` (`:570`), clears the retirement deadline (`:571-574`), starts the lease and re-arms assignee clocks (`:575-580`), and returns the joined result with `data.expiry` (D103, `:431-438`).
  - The conversation index key is `[agent, conversation, project, role]` (`internal/membership/sessions.go:152`). A later session in the same scope overwrites the entry, and nothing ever deletes one.
  - `Authorize` (`internal/membership/sessions.go:189-228`): retired gives plain `not_member` (`:227`); `expiredSession()` is at `:230-234` (the artifacts cite `:232-236`).
  - `acknowledgeContinuity` accepts only a `gone` session before its retire deadline (`internal/membership/acknowledge.go:276-300`).
  - The pipeline join gate is at `internal/api/pipeline.go:259-301` (the artifacts cite `:256-289`). On 218db550 a `not_member` from `Authorize` on a join becomes `forbidden` with capability `base` (`:293-294`).
  - Base revocation retires the agent's sessions with `depart` (`internal/identity/ops.go:149-174` → `internal/membership/presence.go:155-169`), but the session credential is not revoked: its bearer still resolves (`internal/identity/issuer.go:35-86`; comment in `internal/identity/issuer_test.go:192-193`). The identity epoch is checked at bearer lookup (`issuer.go:59-65`).
  - CLI: `joinRequest` adds `workspace_ref` when `includeWorkspace` (`internal/cli/join.go:128-136`); the grammar always adds it for `session.join` without `--workspace-ref` (`internal/cli/grammar.go:180-187`). `writeRun.dispatch` and `staleJoin` (`internal/cli/join.go:372-454`) treat `not_member` as a stale join, clear the session entry and retransmit with the base bearer (`:410-425`). `removeSessionIf` deletes only an exactly equal entry (`internal/cli/bearers.go:166-172`).
- **Mission C** (`seat-entry-point-01MACZKV`) calls this WP's resume decision from `resumeSeat` and does not reimplement it (plan.md "Seam with mission C"; R-16 C1). `internal/membership/seat_join.go` and `internal/membership/seat_start.go` are mission C's. Do not edit them.
- **Other owners:** WP04 owns `sessions.go`, `expiry.go`, `remove.go`, `presence.go`, `choices.go` and `internal/api/pipeline.go`; WP03 owns `internal/membership/api.go`, `shapes.go` and `internal/cli/client.go`; WP09 owns `internal/cli/attempts.go` and the `session_expired` command text (`expiredSession`); WP01 owns schemas and catalogue; WP02 owns vectors.
- **Out-of-map rule:** stay inside `owned_files`. If an existing test or integration point owned elsewhere must change, make the smallest edit and record a one-line rationale in the commit message and via `spec-kitty agent tasks add-history WP08 --note "<path and reason>"`. Do not silently expand ownership or dependencies.
- **Expected out-of-map edit (tasks.md):** `Authorize` in `internal/membership/sessions.go` (WP04) consults the resume decision.
- **Likely further out-of-map edits that tasks.md does not list.** Make each one smallest, record it, and tell the lead it was needed:
  - `internal/api/pipeline.go` (WP04), if WP04's widened gate still turns a `not_member` on a join into `forbidden` `base`: the tagged `session_retired` refusal must reach the caller unchanged.
  - A base-revocation check membership can call. Today `membership.Credentials` (`internal/membership/api.go:15-20`, WP03) has no such method and `internal/identity` has no owner in this mission. Recommended: `BaseRevoked(tx, agent string) (bool, error)` in identity, added to the interface.
  - `internal/cli/client.go` `callWithRotation` (WP03), only if a read command must clear the binding (see T036).
  - Existing test files beside the owned sources (`join_test.go`, `cli/join_test.go`, `cli/remove_test.go`). tasks.md lists no test files for this WP. A new test file beside an owned source is in scope.
- Run `gofmt -l` on every changed Go file and fix it before every push. CI fails on unformatted files.
- If a change touches a freeze row or `TestFreezeRows` reports pin drift, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin.
- No bare issue references in code, commits or notes: write `agent-bus#231`, never the number alone after a hash.
- Keep progress and completion evidence in the existing status event log; do not edit this prompt's history to track execution.

## Branch Strategy

- Planning base: `feat/seat-lifecycle-resume`.
- Merge target: `feat/seat-lifecycle-resume`.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.
- Completed work returns to the merge target unless the human explicitly redirects it.

```bash
spec-kitty agent action implement WP08 --agent codex --mission seat-lifecycle-resume-01MAD34E
```

## Subtasks & Detailed Guidance

### Subtask T033 – Continuity join accepts away, gone and rule-retired within the window; scope from the session

**Purpose**

Widen the existing continuity join into the resume entry point (AD-1, AD-9; data-model.md transition rows for `away`, `gone` and `retired` via `session join`; K-7).

**Steps**

1. In `boundJoinBody` (`internal/membership/join.go:41-57`), for a session principal, replace the `State != "gone"` test with the resume decision from T035: accept `away`, `gone`, and `retired` only when the decision says resumable. Keep the agent and conversation equality checks.
2. Fill an omitted `project` and `role` from the session record. If the caller supplies either and it differs from the session, refuse `state_conflict` as today. A launch join (`LaunchID != ""`) keeps its current rule.
3. Find the candidate from the authenticated session id (`c.Principal.SessionID`), which `boundJoinBody` already loads, not only from `joinSession`'s index scan. The index entry for a retired session may have been overwritten by a later session in the same scope (`sessions.go:152`). Keep `joinSession`'s live-holder refusal for every other entry.
4. In `rejoin` (`:458-607`), branch by state:
   - **away:** there is no retire deadline. Do not call `retirementDeadline`. Apply WP04's away return effects (lease start, `away_hold` removed, `away_since` cleared, clocks re-armed with a new episode, the `away` commitment pause cleared, lead arrival) through WP04's function. Then rotate and bump.
   - **gone:** unchanged.
   - **rule-retired:** clear `retirement`, re-put the conversation index entry with `putSessionByConversation` (an idempotent `PutIndex`), and otherwise follow the gone path. The retirement deadline index entry was already removed at retirement.
5. Every continuity join rotates (`ReplaceSession`, `:566`) and bumps incarnation (`:570`), and keeps `data.expiry` (D103).
6. Widen `acknowledgeContinuity` (`internal/membership/acknowledge.go:276-300`) the same way: accept away, gone and a resumable rule-retired session through the same decision, never by its own state test.
7. Name the entry for mission C. The plan's entry point is `agent-bus session join --conversation <C>`. The decision function itself is the seam (T035).

**Files**

- `internal/membership/join.go`, `internal/membership/acknowledge.go`.

**Validation**

- [ ] `join-resume-away`: rotates, bumps incarnation, keeps the session id, and the away holder keeps its conversation; the bearer from before the rotation is then refused (F15).
- [ ] Membership Go test (analyze F7): acknowledgement continuity on a deliberately retired session, on a past-window rule-retired session, and on one whose slot is taken goes through the shared resume decision, returns the same refusal as the join (`session_retired`, or recovery), and rotates nothing. Quickstart row 11b.
- [ ] `join-resume-gone-cli`: the exact printed command, from an ordinary saved profile in a different directory, resumes.
- [ ] `join-resume-retired-window`: the stalled claim and pending assignment survive retirement and resume, and the claim continues through `work begin` with evidence.
- [ ] `join-pinned-read-continuity` and `hc-bearer-kind-gone` still pass, as K-7 classifies them.
- [ ] The lost reply stays owned by `rec-rejoin-rotation-lost`; replay of a join is unchanged.

**Edge cases / notes**

- An ordinary-call return (FR-003) is WP04's and keeps the credential. Only `session join` rotates (A-4).
- A seated session's seat handling in `rejoin` (`retainedLaunchSeat`, `bindSeat`) is unchanged. Seat-side restart is mission C's.
- A pending join intent on the same conversation is superseded by the resume, as `rejoin` already does (`:593`).

### Subtask T034 – Capacity, and conversation ownership per (agent, conversation) across scopes (round-3 fix 3)

**Purpose**

A rule-retired session released its slot and conversation. A resume re-takes both only if they are still free (A-2; R-17 fix 3).

**Steps**

1. **Capacity:** for a rule-retired candidate, read the role from the current policy and count `occupiedSlots` (`internal/membership/choices.go:26-36`, which WP04 widens to count `away`). The slot is free when the count for `(project, role)` is below the role's limit. The retired session itself is not counted.
2. **Conversation:** scan `session_by_conversation` under `[agent, conversation]` across every project and role. The conversation is taken when any entry targets a different session that is not departed (`live`, `away` or `gone`). It is free when no such entry exists, or every such entry is this session.
3. Run the same conversation check at fresh admission, so a fresh join cannot take a conversation that an away or gone holder in another role still owns. Today `joinSession` refuses only live holders (`join.go:288-290`).
4. Away and gone sessions keep occupancy and the conversation for the whole hold (AD-5, data-model "Occupancy"), so these checks matter only for a rule-retired candidate. Do not re-check capacity for away or gone.
5. Recommended: put both checks in `resume.go` as one helper that returns which place is taken (`slot`, `conversation`, or none), so T035 can set `fresh_conversation`.

**Files**

- `internal/membership/resume.go` (new), `internal/membership/join.go`.

**Validation**

- [ ] `join-resume-slot-taken`: a fresh session took the role's last slot; the resume is refused `session_retired`.
- [ ] `join-resume-conversation-taken`: the holder is in **another role** and the old role is free; refused `session_retired` with `--project` and `data.fresh_conversation: true`.
- [ ] `join-resume-away`: the away holder keeps its conversation; a fresh join on it is refused.

**Edge cases / notes**

- A role removed from the current policy has no free slot. Treat it like a taken slot, and say so in the hand-in so a reviewer can check it against the vectors.
- `left` and `retired` sessions do not hold a conversation.
- A pending fresh-join intent on the conversation is not a holder: intents are not sessions. The resume supersedes it, as `rejoin` does.
- Both checks read inside the join's write transaction, so a fresh mint that commits first wins and the resume is then refused (the hold-end race rule in R-4 applies the same way).

### Subtask T035 – The resume decision and the `session_retired` refusal; every call answers as the join would (round-3 fix 4)

**Purpose**

One decision, used by the join, by `Authorize` for every call, by acknowledgement continuity and by mission C, so every caller gets the same answer (R-17 fix 4; data-model.md paragraph after the transition table).

**Steps**

1. In `internal/membership/resume.go`, add the decision. Recommended name `resumeDecision(tx, r sessionRecord, now time.Time)`, returning one of:
   - **resumable:** away before `held_until`, gone, or `retirement.cause == "rule"` with `now ≤ retirement.at + ResumeWindow` (inclusive) and T034's places free;
   - **recovery:** the agent's base credential is revoked, or the identity epoch is stale;
   - **retired:** with the place that blocked it, if any.
   The name is the implementer's choice. Tell the lead the final name so mission C's worker is told.
2. Order the checks: base revocation first (recovery), then cause, then window, then places. A deliberate retirement never resumes, whatever the window.
3. Build the refusal once. Use `contract.Refuse(contract.CodeNotMember)` with data `reason: "session_retired"`, plus `fresh_conversation: true` only when the conversation is taken. `next_step.command` is `agent-bus enroll advance --conversation <C> --project <P> --role <R>` (data-model.md row "retired … any call"). The command keeps the old conversation even when the hint is set (R-17 fix 4). Match WP01's schema and catalogue for the exact data members.
4. **Recovery** uses the existing credential-recovery answer, not enrolment: the `unauthenticated` refusal that a revoked or stale credential gets at lookup. Check `join-resume-revoked-base` for the exact code it asserts before coding. If the vector and this prompt disagree, the reviewed vector wins; tell the lead.
5. **Out-of-map:** make `Authorize` (`sessions.go:189-228`) consult the decision for a retired session. Resumable gives `session_expired` (via `expiredSession`, whose command text WP09 completes). Retired gives the tagged refusal, committing. Recovery gives the recovery answer. Keep `Authorize`'s existing away and gone behaviour from WP04.
6. Re-check base revocation and epoch at redemption: the join handler calls the decision again inside its own transaction, after the pipeline gate.
7. Make sure the tagged refusal reaches the caller of `session join` unchanged. If WP04's gate converts it (`pipeline.go:293-294` on 218db550), make the smallest out-of-map edit.

**Files**

- `internal/membership/resume.go` (new), `internal/membership/join.go`, `internal/membership/acknowledge.go`; out-of-map `internal/membership/sessions.go` and, if needed, `internal/api/pipeline.go` and the base-revocation check.

**Validation**

- [ ] `join-resume-retired-past-window`: `data.reason = "session_retired"`, `--project` in the command, for both a direct join and a heartbeat-first start.
- [ ] `join-resume-wrong-session`: an otherwise eligible caller presenting another session's bearer is refused; nothing rotates.
- [ ] `join-resume-revoked-base`: the still-resolvable session bearer after real base revocation gets credential recovery, never the enrol command.
- [ ] Stale epoch stays with the issuer tests (`internal/identity/issuer_test.go`); confirm they still pass.
- [ ] A heartbeat (`session.refresh`) from a retired session whose resume would be refused gets `session_retired`, not `session_expired`.

**Edge cases / notes**

- The window counts from the recorded `retirement.at`, never from `last_change` (R-2, P16).
- A pre-upgrade retirement is `deliberate` after WP03's migration (A-5). Do not special-case it here.
- A pure read from a retired session gets the same answer as a write.

### Subtask T036 – CLI: workspace omitted with a saved session; tagged refusal before the join fallback; only the matching binding cleared (round-3 fix 5)

**Purpose**

The printed join command must work from any directory, and a deliberate refusal must never be swallowed by the base-bearer fallback (R-16 item 1; R-17 fix 5; A-6).

**Steps**

1. **Workspace:** when the CLI holds a saved session for the conversation, `session join` sends no `workspace_ref` unless the caller passes `--workspace-ref`, which the server still validates (`resolveContinuityWorkspace`, `join.go:661-673`). First enrolment keeps its default. Today the grammar adds the default before the bearer store is read (`grammar.go:180-187`). Move the decision to where the saved session is known: `joinRequest` (`cli/join.go:128-147`) or the join branch of the write path. If that needs the smallest edit in `internal/cli/attempts.go` (WP09), record it.
2. **Tagged refusal:** in `writeRun.dispatch` (`cli/join.go:372-426`), detect `not_member` whose `data.reason` is `session_retired` **before** the continuity branch (`:380-382`), the bound early return (`:383-385`) and `staleJoin` (`:410`, `:428-431`). It covers a direct join, an attach continuity join and the wake heartbeat (`session.refresh`). On that refusal:
   - clear the session entry that sent the request with `removeSessionIf(run.session)` (`bearers.go:166`) inside `mutateBearers`, only when the store's tuple still matches. A newer binding survives a delayed reply;
   - return the server's reply unchanged, with its `next_step.command`;
   - never retransmit with the base bearer.
3. Leave `staleJoin`'s behaviour for untagged `not_member`, `unauthenticated` and `forbidden` `base` unchanged.
4. **enroll advance:** with the binding cleared, `agent-bus enroll advance --conversation <C> --project <P> --role <R>` takes the first-join path (`cli/enroll.go:118-141`) and enrols fresh. If `enrollSession` (`:296-328`) still meets a tagged refusal from `wake.status`, clear the same exact entry there, so the printed command cannot loop.
5. A read command that receives the tagged refusal goes through `callWithRotation` (`internal/cli/client.go:127-140`, WP03). Edit it only if a vector or test shows a read path loops on the stale binding.

**Files**

- `internal/cli/join.go`, `internal/cli/grammar.go`, `internal/cli/bearers.go`, `internal/cli/enroll.go`.

**Validation**

- [ ] `join-resume-retired-past-window` (CLI vector): the binding is cleared, the printed command enrols fresh, and a newer binding survives a delayed reply.
- [ ] `join-resume-gone-cli`: run from a different directory with no `--workspace-ref`, it resumes.
- [ ] A Go test: a direct `session join` that gets the tagged refusal sends exactly one request (no base retransmission).

**Edge cases / notes**

- The exact-entry comparison is the guard against a race with a newer binding. Never clear by conversation alone.
- Do not print the bearer or the store path in any new message.

### Subtask T037 – CLI removal reconciliation checks the cause

**Purpose**

Removing a rule-retired session is now an effect (rule → deliberate), so "the session reads back retired" no longer proves the removal applied (R-14 finding 3; K-8).

**Steps**

1. `verifyRemoval` (`internal/cli/remove.go:79-96`) marks `session_record` applied when a probe shows `retired`. Require `retired` **and** `retirement.cause == "deliberate"` in the readback.
2. Read the cause from the field WP01 adds to `session_status_item` (`common.schema.json`). Extend `statusSession` (`internal/cli/join.go:351`) with that field. `probeSession` (`:353-370`) already requests departed sessions.
3. A readback of `retired` with cause `rule` leaves the effect `unknown`.
4. The `addressed_mail` effect follows the same rule: `kept` only when the readback proves the deliberate retirement.
5. Write a CLI test first (red on the WP04 base): an outcome-unknown removal of a rule-retired session whose probe reads back `retired` with cause `rule` must not report `applied`.

**Files**

- `internal/cli/remove.go`, `internal/cli/join.go`.

**Validation**

- [ ] `cli-remove-confirm` and `cli-remove-unknown-effect` pass.
- [ ] `join-resume-after-removal`: asserts the removal effect, reads back `rule → deliberate`, then the resume is refused.

**Edge cases / notes**

- Server-side removal of a rule-retired session (WP04 T021) is a prerequisite. If it still answers `unchanged`, stop and tell the lead.
- Only an authorized reader sees the cause (data-model.md "Views and readers"). The probe uses the caller's own bearer, as today.

## Test Strategy

- Every test names the risk it guards; keep one owning test per behaviour at the lowest useful layer.
- **Red first.** Write each Go test and see it fail on the WP04 base before the fix: the CLI no-retransmission test, the exact-entry clearing test, and a membership test for the decision order (revoked base before cause, deliberate never resumes, window inclusive).
- **Vectors made pass here** (WP02 wrote them with pending markers; remove each marker in this WP): `join-resume-away`, `join-resume-gone-cli`, `join-resume-retired-window`, `join-resume-retired-past-window`, `join-resume-slot-taken`, `join-resume-conversation-taken`, `join-resume-wrong-session`, `join-resume-revoked-base`, `join-resume-after-removal`, plus any reclassified K-7 and K-8 rows assigned to WP08 (`join.json`, `http-common.json`, `session.json`, `cli.json`, `cli-recovery.json`). Find them with `grep -rln 'join-resume-' docs/design/slice-1-contracts/vectors`.
- Quickstart rows owned here: 11, 11a, 11b, 12, 13, 14, 15, 16.
- Vector gate, as CI runs it:

```bash
go build -tags contractclock -o "$TMP/agent-bus" ./cmd/agent-bus
go run ./internal/buildgate/vectorgate --logical-time --bin "$TMP/agent-bus" --secondary-bin "$TMP/agent-bus-format2" --select all-ci --require-zero-gaps docs/design/slice-1-contracts
```

  Add the format-4 secondary executable flag that WP02 adds, as `.github/workflows/ci.yml` runs it.
- Targeted: `go test -count=1 ./internal/membership/... ./internal/cli/... ./internal/api/... ./internal/identity/...`. Then one untagged `go test ./...` before calling the WP done.

## Definition of Done

- [ ] Every listed subtask is complete and the Done when checks are backed by evidence.
- [ ] Changed surfaces match WP01's schemas and catalogue, and WP02's vectors pass with their markers removed.
- [ ] Red-first tests record the observed base failure in the commit message.
- [ ] Relevant package tests and contract checks pass; any deliberate downstream red vector is named and assigned to its owning WP.
- [ ] No unrelated refactor, new module, compatibility shim or unrecorded out-of-map edit. `seat_join.go` and `seat_start.go` untouched.
- [ ] The security property holds in every negative case (see Reviewer Guidance).
- [ ] `gofmt -l` is clean; the `internal/buildgate` size gate passes. If a package cap must rise, record the measured value and tell the lead.
- [ ] Hand-in records checks run, failures, limitations, the final decision function name, and the exact review subject.

## Risks

- **Old bearer regains authority.** A wrong session's bearer, a revoked base's still-resolvable session bearer, or a deliberately removed session resuming. Every one has a rejection vector.
- **Two answers for one state.** A heartbeat and a join disagreeing about a retired session (R-17 fix 4). Keep one decision and route every caller through it.
- **Swallowed refusal.** The CLI's `staleJoin` fallback retransmitting with the base bearer and minting a fresh identity silently (R-17 fix 5).
- **Clearing the wrong binding** after a delayed reply. Use only the exact-entry comparison.
- **Cross-scope conversation** missed because the index key includes project and role (R-17 fix 3).
- Triage findings as likely, plausible or rare under the posture. Rare internal faults get one limitation line, not speculative machinery.

## Reviewer Guidance

Reviewer: **Fable 5.2**, or **Opus 5.5** if Fable is unavailable. Never the implementing model. The review record names the reviewing model and the effort used.

- Check the requirement evidence and the exact owned-file boundary against tasks.md, and every recorded out-of-map edit.
- Check red-first evidence for each Go test; passing only after the fix is insufficient.
- **Security property (tasks.md):** no old, wrong, revoked or superseded credential, and no deliberately removed session, regains authority. Check it against `join-resume-wrong-session`, `join-resume-revoked-base`, `join-resume-after-removal`, `rec-rejoin-rotation-lost` and the issuer stale-epoch tests.
- **Round-3 fix 3 (research.md R-17):** conversation ownership is checked per `(agent, conversation)` across every project and role, at resume redemption and at fresh admission. `join-resume-conversation-taken` puts the holder in another role with the old role free.
- **Round-3 fix 4 (R-17):** `session_retired` is a `refusal_data.reason` value with `data.fresh_conversation`, and every call from a retired session gets the answer the join would. A heartbeat whose resume would be refused gets `session_retired`, not `session_expired`.
- **Round-3 fix 5 (R-17):** the CLI handles the tagged refusal before its ordinary join fallback, clears only the matching binding with the exact-entry comparison (`cli/bearers.go:166`), and a newer binding survives a delayed reply. Exercised by a direct join and a heartbeat-first start.
- Check that the workspace stays omitted when a saved session exists, and that an explicit `--workspace-ref` is still validated.
- Check that base revocation and the epoch are rechecked at redemption, inside the join's transaction, and that they lead to credential recovery, never to enrolment.
- Check that mission C can call the decision without reimplementing it, and that no mission C file changed.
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
