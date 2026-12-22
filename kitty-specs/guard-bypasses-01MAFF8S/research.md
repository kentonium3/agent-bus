# Research: guard-bypasses-01MAFF8S — code-level fix designs

Tree read: `/home/kgale/src/agent-bus-guard-bypasses`, `main` at f0c53691 plus the spec. Line numbers are f0c53691 unless marked otherwise.
Nothing was edited in the repo. Commands run: reads, `git fetch origin feat/keep-join-recovery` (read-only), `go test ./internal/buildgate`.

## 0. Two facts that change the whole plan

1. **#314 was branched before D107.** Its merge-base with `main` is c6042ea5, and `gh pr view 314` reports it as `mergeable: CONFLICTING`. A plain `git diff f0c53691 FETCH_HEAD` shows `enroll_request.go` as deleted. That is D107 missing on the branch, not a removal by #314. Its own changes are `git diff f0c53691...FETCH_HEAD`. So the shape of `enroll.go` and `secrets.go` after #314 merges is not knowable yet, because the D107 conflict resolution decides it. The designs below are tied to function names and anchors, not line numbers. **Every WP must re-verify its anchors after #314 lands (C-004).**
2. **Size gate: `cli` is at 9652/9652 and `wake` at 3025/3025** (measured with `go test ./internal/buildgate -v`). Every added line needs a measured cap row. The estimates are in section 8.

The lean rule governs everything below, quoted verbatim:
"**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly."

### One shared refactor (used by items 3 and 5)

`NamedRoleConflict` (enroll_request.go:121) takes the bearer-store lock itself (`lockedEnrollRequest` → `withBearersLocked`, the same `bearers.json.lock` that `withBearersLockedThen` and `mutateBearers` take). It cannot be called inside a closure that already holds that lock. The only change needed is to split it:

```go
// namedConflict needs the bearer-store lock (it reads the file via namedEnrollScope).
func (l *Local) namedConflict(conversation string, pending JoinScope) ([]string, error) { /* body of today's NamedRoleConflict after the named read */ }
func (l *Local) NamedRoleConflict(conversation string, pending JoinScope) (commands []string, err error) {
	lockErr := l.lockedEnrollRequest(func() error { commands, err = l.namedConflict(conversation, pending); return nil })
	...
}
```

It adds no framework, and the refusal shape and both commands stay the same. About +4 lines.

---

## 1. #303 / FR-001, R1: enrollMenu's auto-pick

### Evidence
`internal/cli/enroll.go:474-547`, `enrollMenu`:
```go
480	for _, choice := range joined.Choices {
481		if choice.Command == nil {
482			if choice.Approver == "agent" {
483				waits = append(waits, choice)
...
495		scope := JoinScope{Project: inv.values["project"][0], Role: inv.values["role"][0]}
496		offers, scopes = append(offers, choice), append(scopes, scope)
497		projects[scope.Project] = true
...
508	project, role := requested.Project, requested.Role
509	if project == "" && len(projects) == 1 {
510		for p := range projects {
511			project = p
```
`projects` holds only the projects of open choices. `full_roles` is read at 500-507 but only for display, and it is filtered by `matches(requested)`. Nothing checks whether `FullRoles` is nil before the pick.

**Do wait choices carry a project? No.** The server builds exactly one wait choice per menu: `internal/membership/choices.go` `joinMenu` ends with `append(choices, intentChoice{Number: len(choices)+1, Label: waitAssignmentLabel, Approver: "agent"})`. The label is the fixed `"Wait to be assigned"` and the command is nil. The approval wait (`waitApprovalLabel`) is not on a menu. Waits therefore add no project, and R1's "open choices, waits and full_roles together" comes down to **the projects of open choices ∪ the projects in `full_roles`**. The server's menu lists every published role, each either open or full (`joinMenu` loops over `Policies.Roles`), so that union is every project published.

### Verdict
**Confirmed by reading.** Beta's worker role is full and alpha has a worker slot open. Then `projects == {alpha}`, the run picks alpha, `scope` = alpha/worker is open, and line 315 sends the selection. Line 299's guard does not stop it when the agent never named a project. That is the #303 case: no `--project`, named role worker or nothing.

### Fix design (+4 lines)
Replace 509-513 with:
```go
if project == "" && joined.FullRoles != nil {
	for _, r := range *joined.FullRoles { // unfiltered: the whole menu, not only the requested role
		projects[r.Project] = true
	}
	if len(projects) == 1 { for p := range projects { project = p } }
}
```
- When `FullRoles` is nil (an old server), the run never picks. It stops at `project` (R1).
- Use the unfiltered `*joined.FullRoles`, not `full`. `full` is filtered by the requested role, and R1 says "the whole menu".
- **"Name the scoped command" is already met.** At the `project` boundary, lines 523-543 add one choice per open project whose command is `enrollCommand(C, {Project: p, Role: requested.Role})`, for example `agent-bus enroll advance --conversation C --project alpha --role worker`. `data.FullRoles` carries each full role's message and `session status --project` command, and `next_command` repeats the requested scope. No new output is needed.
- Side effect, worth one line in the contract. On a *first* call with no role that now stops at `project`, the project choice's command has no `--role`, so the worker default is not carried. The next call asks for the role, as surfaces.md 1070 already says for any call after the first.

### Owning test
`internal/api`, `TestEnrollExplainsAnUnavailableRole` (enroll_advance_acceptance_test.go:1836). Add a subtest such as `a_full_project_is_not_swapped_for_the_only_open_one`:
- Fixture: publish `wiringProject` with worker limit 1 and hold it. Publish `example-other` with a worker slot open; the publish code already exists in `a_project_named_after_a_cancel_is_kept`, 1814-1820.
- Run `enroll advance --conversation C --role worker`.
- Assert boundary `project`, `full_roles` naming `wiringProject`, and no `/v1/session/join` request whose body names a project.
- Before the fix it fails: a scoped join of `example-other/worker` is sent and the boundary is `acknowledgement`.

Existing test that encodes the old behaviour and must change: the same function's `an_old_server_without_the_list_is_not_read_as_unpublished` (1850). It strips `full_roles`, has one project, and expects boundary `role`. Under R1 it expects `project`, and it becomes R1's owning case for "no `full_roles`" (scenario 3). No other test found: `grep full_roles` over `internal/api` and `internal/cli` tests finds only these and `join_menu_acceptance_test.go`, a server test. The CLI fakes that return `"available"` send `"choices": []`, which already ends at `project`.

Vectors: the only enrol vector with an `available` menu is `cli-enroll-keeps-requested-role` (cli-join.json). It uses the real server, which sends `full_roles` and has one project, so it is unchanged. `cl-enroll-boundary` is the same. Confirm with the slice-1 gate.

### Interactions
- **#314**: its branch still has the pre-D107 `enrollMenu(choices, opts, rerun)` (FETCH_HEAD enroll.go:410, auto-pick at :434). After the D107 merge it will be the D107 version. The change belongs in whatever `enrollMenu` the merge produces.
- **f's mission**: none.

### Open question
Q1. Should a project-boundary choice on a first call carry `--role worker`, to keep the worker default? I recommend not: one extra question, and D107 keeps lead/worker wording as it is. One line in the contract.

---

## 2. D6-03 / FR-002: first-join replays

### Evidence
- `session join --attempt A` → `executeWriteMode` (attempts.go:353-355) → `c.replay` → `replayThen` (recovery.go:37-207).
- attach's retry: `replayable` (supervisor.go:822-838) calls `client.ReplayAttempt(ctx, attempt)`, which is also `replay` → `replayThen`.
- The only guard in `replayThen` is for acknowledgements:
```go
153	if cmd.operation == "governance.acknowledge" {
154		if err := run.retainAcknowledgement(); err != nil {
155			return Reply{}, err
```
  Nothing checks `session.join` before `reply, sent := run.dispatch(ctx, true)` (:178).
- **Where the attempt holds its scope.** `a.Scope` (attempts.go:33) has only origin, conversation, project and session. It has no role, and for a first join project and session are nil (attempts.go:428-430 sets them only for a bound session). The selection is in the recorded request body, `a.Intent.Body`: `project`, `role`, `from_intent`, `choice`, `launch_id`. `prepareSecret` reads the same fields (secrets.go:214, `fieldString(body, "project")`).

### Verdict
**Confirmed by reading.** A first-join replay is sent without any check of the last named scope. That includes a menu answer, which has `from_intent` plus project and role, and **a saved offer acceptance** (`--choice accept_offer` with the offered project and role, built by `enrollOffer`, enroll_request.go:259).

### Fix design (+10 lines, cli only)
In `replayThen`, next to the acknowledgement block at :153:
```go
if cmd.operation == "session.join" && a.Scope.Session == nil && a.Scope.Conversation != nil {
	var b map[string]json.RawMessage
	_ = json.Unmarshal(a.Intent.Body, &b)
	if s := (JoinScope{fieldString(b, "project"), fieldString(b, "role")}); s != (JoinScope{}) {
		if _, err := c.local.NamedRoleConflict(*a.Scope.Conversation, s); err != nil {
			return Reply{}, err // local, before dispatch: the attempt is kept (as D107's ack replay)
		}
	}
}
```
- `a.Scope.Session == nil` selects first joins only. Rotations and continuity joins carry a session and are untouched.
- An unscoped replay (attach's unscoped first join, a pinned poll) has nothing to compare and passes.
- A project-only or role-only body, which FR-004's launch join can send, is compared part by part. `NamedRoleConflict` already does that for partial scopes.
- **How the attempt is kept.** The return comes before `confirmAttempt` side effects matter and before `dispatch`/`finish`, so nothing is settled, recorded or unlinked. The attempt lock is released by the deferred `unlock`. This is the D107 rule "the guard's refusal at a replay is local and sent before dispatch, so it keeps the attempt".
- The CLI's `session join --attempt` shows the guard's refusal: `state_conflict`, two `enroll advance` choices, no single command. That meets NFR-003.
- **attach.** The refusal comes back as `err`, so `codeOf` gives `state_conflict`. That is not transient, so `s.retry` returns, `mintConflict` is true, and attach ends with `state_conflict`. attach prints nothing about why. Add the same two-command log as supervisor.go:440, which closes the NFR-003 gap for attach: give `replayable` an optional `onRefusal func(error)` and pass `s.logNamedConflict` from `join`. That helper extracts `data.choices[].command` from the guard refusal, and the fresh path at 438-441 reuses it (+6 wake lines). The other two `replayable` callers (supervisor.go:276 and timers.go:102) pass nil.

### Owning test
`internal/api`, `TestEnrollKeepsTheRequestedRole`. Add a subtest `a_first_join_replay_does_not_start_another_role_than_the_last_named`, next to `an_attempt_replay_does_not_finish_another_role_than_the_last_named` (1643), which is its acknowledgement twin and supplies the pattern:
1. Publish the roles. Set `f.unreceived` for `/v1/session/join` and run `session join --conversation C --project P --role worker`. Expect `outcome_unknown` with attempt A.
2. Run `enroll advance --conversation C --role lead`. Expect `state_conflict`; lead is now recorded as named.
3. Run `session join --attempt A`, then `requireNamedRoleRefusal(t, f, got, before)` (it already fails on any `/v1/session/join` that names a role). The attempt file still exists.
4. Matching case (scenario 2): name worker again, replay, and expect it to go on.

Before the fix, step 3 sends the worker join, and `requireNamedRoleRefusal` fails with "sent /v1/session/join".

attach's retry runs the same `replayThen` code. Per lean rule 2 it gets no second acceptance test. The attach log line is a separate behaviour; one assertion can be folded into the FR-004 wake/api test (log contains both commands). Lead's call.

### Interactions
- **#314**: it changes `replayThen`'s `then func(Reply) error` to `reportGone bool` (recovery.go diff) and adds `unfinishedJoin` in the discard branch. The anchor, the `governance.acknowledge` → `retainAcknowledgement` block, is untouched. Low conflict.
- **f's mission**: it changes supervisor's `join` (the cancelled branch and the restart without a saved join ID). The `replayable` hook and the log helper are in the same function, so this part waits for f.

---

## 3. D6-04 / FR-003: two runs at once

### Evidence
- `record()` → `saveEnrollRequest` (enroll.go:193-201; enroll_request.go:64-79) is already compare-and-swap under the lock: `if current != selected { requested = flags }`.
- **Menu-answer send** (enroll.go:297-316):
```go
297	if scope != nil && !changed && !menuSent {
299		if _, err := c.local.NamedRoleConflict(conversation, *scope); err != nil {   // takes and releases the store lock
302		if requested.Role == "" {
305			requested = *scope
306			if err := record(); err != nil {                                         // takes and releases it again
315		reply, err = c.EnrollJoin(ctx, conversation, scope, joined.Intent.ID)          // prepareSecret takes it a third time
```
  The guard at 299 **does reread the named scope from the file under the lock**. That is better than the review saw at 22285ecd. But it is a separate critical section from the one where the send records its pending entry (`prepareSecret`'s `withBearersLockedThen`, secrets.go:255). The request itself (`requested`, read at :147) is not reread. Only the named scope is.
- **Poll path.** A rerun with a known intent polls (`enrollPoll`, :219). Its `available` reply goes through `enrollMenu`, and on the first loop iteration `changed` is false, so it reaches the same send at 315. The in-run `--wait` loop (:374-390) polls only at `approval`/`workspace` and never sends a selection on a changed menu (`!changed`). So the poll path *is* the menu-answer path, with the same window.
- **retainAcknowledgement** (secrets.go:342-385): it checks `run.store.Pending`, the snapshot from `writeTarget`, through `NamedRoleConflict`, which takes its own lock, at :356-363. It then takes the lock again at :364 and copies a candidate chosen from the *fresh* `st.Pending`. Both the named scope and the candidate can change between the two.
- Locks that exist: only the bearer-store lock, `withBearersLocked*`. `lockedEnrollRequest` is the same lock, and `mutateBearers` presumably is too. There is also the attempt lock (`lockAttempt`), which is per attempt. No lock is held across a network call, and none should be, because the bearer lock gates every command.

### Verdict
**Confirmed by reading, narrowed.** The menu answer is guarded, but not atomically with the send's local record. Run B's `nameEnrollScope` (also under the store lock) can land between 299 and `prepareSecret`. Its window is short: `record()` plus the start of `executeWriteMode`. `retainAcknowledgement` is confirmed as snapshot-then-lock.

### Fix design (+10 cli lines)
**Honest limit.** The check cannot be atomic with the network send. It *can* be atomic with the send's local record, and that is enough. Any later naming run reads the store and finds the pending join, and step 0 refuses it with continue/cancel. Any earlier one is caught by the check.

- **Menu answer and poll.** In `executeWriteMode`, set `run.firstJoin = mode == firstAttachJoin`, next to `run.continuity` (attempts.go:371). In `prepareSecret`'s `session.join` closure, inside `withBearersLockedThen` at the top of the `a.Operation == "session.join"` block (secrets.go:265), add:
  ```go
  if run.firstJoin && p.Scope != nil {
      if _, err := l.namedConflict(*p.ConversationRef, *p.Scope); err != nil { return false, err }
  }
  ```
  `EnrollJoin` is the only `firstAttachJoin` writer: enrol plus attach. `session join` uses `ordinaryWrite`, so the documented "`session join` neither checks nor records" limitation is not touched. Keep the 299 call. It refuses before `record()` saves a defaulted worker request, which has its own observable effect.
- **retainAcknowledgement.** Delete the snapshot loop (:356-363). Inside the existing `withBearersLocked` closure, check the entry actually kept or copied: `st.pending(a.Ref)` when it exists, else the candidate `p` it is about to copy. Call `l.namedConflict(conv, *x.Scope)` when `x.Scope != nil`, before returning. This is check plus copy under one lock (FR-003, second sentence).
- **Fresh acknowledgement** (secrets.go:228-236) has the same snapshot shape, but it inserts no pending entry, so there is no locked section to share. This path then goes through `retainAcknowledgement` (attempts.go:468), which now checks under the lock. So the fresh path is covered without touching :228-236. The early check at :228 can stay for its early refusal, or be cut in the lean audit.

### Owning test
`internal/cli`, a new unit test, e.g. `TestFirstJoinChecksTheNamedScopeUnderTheStoreLock` in `enroll_request_test.go`. Use the wp fake server and a local with a pending menu entry for `wpIntent`.
1. Write the request file with `named_role: lead` through `nameEnrollScope`.
2. Call `c.EnrollJoin(ctx, conv, &JoinScope{"project","worker"}, wpIntent)`.
3. Assert `state_conflict` with two choices, zero `/v1/session/join` requests at the fake, and no new pending entry.

Before the fix the fake receives the worker selection.

This is the layer at which "check under the lock" is a fact. A real interleaving of two processes needs a seam between 299 and `prepareSecret`; lean rule 4 says don't build one. The risk named is D6-04: a second run's naming lands after the first run's check and before its send.

For `retainAcknowledgement`, fold one case into the same test, for the same risk at the same layer: a kept acknowledgement replay where the named scope changes after `writeTarget`'s snapshot. Inject it with the existing `published` seam if it fires before the lock; otherwise skip it as rare (lead's call). The existing D107 acceptance subtests (1613/1643) keep passing.

### Interactions
- **#314** adds `join-entry`/`source` handling inside the same `prepareSecret` locked block (FETCH_HEAD secrets.go:+263-310) and replaces `enrollPoll` with pinned `executeWrite` calls (`enrollPinned`, ordinary mode, no scope), which are not affected. Insert the check before #314's matching loop.
- **f's mission**: it does not touch `prepareSecret` or `retainAcknowledgement`, and its `promote` change is a different function. This item can go ahead after #314.

---

## 4. D6-05 / FR-004, R2: attach's launch-bound first join

### Evidence
- supervisor.go:434-442:
```go
434	var scope *cli.JoinScope
435	if state.Project != "" && state.Role != "" {
436		scope = &cli.JoinScope{Project: state.Project, Role: state.Role}
438		if commands, err := s.local.NamedRoleConflict(s.conversation, *scope); err != nil {
...
442	return s.client.AttachJoin(ctx, s.conversation, scope)
```
  With no locally scoped candidate, `scope == nil`. The context carries `cli.WithLaunch(ctx, s.launch)` (supervisor.go:102), so `boundJoinRequest` (join.go:66-76) → `joinRequest(..., id, proof, false)` sends `{conversation_ref, launch_id, launch_proof, bearer_sha256}` without project or role.
- `joinRequest` (join.go:128-147) writes **both** members whenever `scope != nil`: `body["project"], body["role"] = scope.Project, scope.Role`. So a partial scope would put `""` on the wire. It must emit only the non-empty members.
- **The schema allows a partial scope with a launch.** In `schemas/http/session.join.request.schema.json`, `project` and `role` are optional slugs. The `dependentRequired {project: [role], role: [project]}` rule is in the **`else`** branch of `if required [launch_id]`, so it applies only *without* `launch_id`. The `channel_confirmation` branch forbids project and role, but this request has none. **No schema or vector forbids project or role next to `launch_id` on an ordinary launch join.** No vector writes the request file, so no vector's request body changes.
- **Server** `joinLaunch` (seat_join.go:98-171):
```go
108	if (body.AttachHandle == "" && subtle.ConstantTimeCompare(...) != 1) ||
109		body.Project != "" && body.Project != r.Project || body.Role != "" && body.Role != r.Role ||
110		body.Choice != "" || body.WorkspaceRef != "" {
111		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
```
  This comes before `seatPrincipal`, `checkJoinHash`, `conversationIntents`, `pendingJoinResult` and `newJoin` (:171). **Confirmed: a mismatch is refused before any intent is created or looked up.** It compares part by part, so an empty member matches. **The refusal carries no data**: a bare `state_conflict`, the same as a bad proof, a choice or a workspace ref.

### Verdict
**Confirmed by reading**, both the bypass and that R2 can be done in the client with no server change (C-002 holds).

### Fix design (cli +6, wake +10)
1. `joinRequest`: `if scope != nil { if scope.Project != "" {…}; if scope.Role != "" {…} }`. Today's callers always pass full scopes, so nothing else changes.
2. Add a small exported accessor next to `namedEnrollScope`:
   ```go
   func (l *Local) NamedEnrollScope(c string) (s JoinScope, err error) {
       err = l.lockedEnrollRequest(func() error { s = l.namedEnrollScope(c); return nil })
       return
   }
   ```
3. supervisor.go, in the `scope == nil` branch, only when `s.launch != ""`: `named, err := s.local.NamedEnrollScope(conv)`; if `named != (JoinScope{})`, set `scope = &named`. It goes to the server, whose check compares it with the reservation. No local `NamedRoleConflict` call is needed: it is the named scope itself.
4. **Bearer reuse (plausible regression, cheap fold).** `prepareSecret` sets `p.Scope` when project and role are both valid slugs (secrets.go:218-220), and candidates match on `sameScope`. A restart after a lost reply whose named scope changed in between would no longer reuse the first launch entry's bearer. The server would then refuse the new bearer against the pending launch intent (`pending.BearerSHA256 != body.BearerSHA256`, seat_join.go:~164). Fold: do not set `p.Scope` when `body["launch_id"] != nil`. The server fills the scope in, and `promote` sets `p.Scope` from the reply (secrets.go:~614), so the D107 acknowledgement guard still sees it. One condition.
5. **What attach logs (Directive 6).** The bare `state_conflict` cannot be told apart from the other launch refusals, and attach cannot read the reservation before binding: `seat.status` needs a session or operator bearer, `ChildInput` holds no project or role, and the launch folder holds only `proof` and `mcp.json`. Attach should log only when it sent a named scope and got a bare `state_conflict` from the launch join (in `join`'s `mintConflict` exit, before `ended`). Proposed text:
   `the bus refused this seat's join. The join named <scopeWords(named)>, the scope last named; the seat may be reserved for another. No join was started. Ask the operator which scope this seat is for. To take the seat's own scope, name it and start attach again:` followed by `agent-bus enroll advance --conversation <C> --project <the seat's project> --role <the seat's role>`.
   The last line is a template, not a returned command. `enroll advance` records the named scope before it sends (enroll.go:151-156), even though the server then refuses its ordinary join for a conversation with an unbound launch (join.go:141-146). That makes it a working way to rename. It is clumsy, though. See Q2.

### Owning test
`internal/api` acceptance, building on f's mission's launch-attach harness. f's plan lists "Attach started through `wake.MainWithTiming` … the fresh join appears" and "Real attach … for a launch" in `internal/api`; today `internal/api` has only HTTP-level launch posts (seat_lifecycle_test.go:293).
- Fixture: reserve a worker seat and write the child profile's request file with `named_role: lead`.
- Start attach with `--launch-id`.
- Assert: the server got `/v1/session/join` with `launch_id` and `role: lead`; the reply was `state_conflict`; the store holds no join intent for C; attach's stderr has the log line.
- Scenario 2 (no name, or a name equal to the reservation) goes on as before. A small assertion in the same test.

Before the fix the join has no role, the server fills in worker, and an intent exists.

Fallback if f's harness is not there: a `internal/wake` unit test. A `wakeTestClient` records the scope passed to `AttachJoin` and returns a bare `state_conflict`, and the test asserts the log. The server half (refuses before any intent) is then trusted to seat_join.go, which we don't change. Check `internal/membership` for an existing test of the project/role mismatch at :109; none was found in a quick grep (`TestJoinUnknownLaunch` covers a different refusal). If none exists, SC-001's "observed at the test server" needs the api test.

### Interactions
- **#314**: it only adds the `choice` parameter to `joinRequest` (FETCH_HEAD join.go:128). The two edits merge trivially.
- **f's mission**: it changes supervisor's `join` (the cancelled branch, the restart without a saved join ID, the final message gives the reply's command) and makes `joinLaunch` name a cancelled credential's join. Our change to the same function and our log on its refusal path **must wait for f**. f adds a server refusal *with data* (`data.intent` cancelled) to `joinLaunch`. Our log must not fire on that one. Condition it on `reply.Data` being null.

### Open questions
Q2. Directive 6: the refusal carries no reason, and attach cannot name the reservation. Is the conditional log text above acceptable? The alternative is a server change: add the reserved scope, or `reason: scope_mismatch`, to the :111 refusal. That is outside C-002 and needs the lead under R2. I recommend the client-only log, plus one line in the known limitations: "the refusal does not say that the scope was the cause".

---

## 5. D6-06 / FR-005: late leave, promote and the live-session shortcut

### Evidence
- Leave, secrets.go:524-527:
```go
524	case "session.leave":
525		if a.Scope.Conversation != nil {
526			return l.clearEnrollRequest(*a.Scope.Conversation)
```
- Promote, secrets.go:683-689: after `mutateBearers` has installed or confirmed the session entry and released the lock, `_ = l.clearEnrollRequest(conversation)`.
- Live-session shortcut, enroll.go:429-432: `enrollSession(ctx, conversation, session, …)` gets `session` from the read at :131, then `_ = c.local.clearEnrollRequest(conversation)`.
- `clearEnrollRequest` (enroll_request.go:148) → `removeEnrollRequest` clears by conversation, with no condition.
- **The expected binding is already on hand, so no new field is needed:**
  - leave: `a.Scope.Session`, the session the leave was sent with (attempts.go:429-430 records it for any bound write);
  - promote: `s.ID`, the session it has just installed;
  - shortcut: `session`, the entry it read.
- How a newer request can exist: `EnrollAdvance` records a request only when no session entry is saved (it returns at :139-145 first), and `promote` plus the shortcut clear it once a session exists. A leave does **not** remove the local session entry (there is no such code; `removeSessionIf` runs only in `staleJoin`, join.go:416). So a request newer than session S can exist only after S's entry was removed (by `staleJoin` on a later `session join`) or replaced.

### Verdict
**Confirmed by reading.** All three clear by conversation with no check of the binding. The leave and shortcut cases act on an earlier read.

### Fix design (+8 cli lines; no schema change)
Add one helper in enroll_request.go:
```go
// clearEnrollRequestFor removes the request only while session is still the conversation's saved session (D120).
func (l *Local) clearEnrollRequestFor(conversation, session string) error {
	return l.withBearersLocked(func(st *bearerStore) (bool, error) {
		if cur, _ := st.sessionFor(conversation); cur.Session != session { return false, nil }
		return false, l.removeEnrollRequest(conversation)
	})
}
```
- leave: `clearEnrollRequestFor(*a.Scope.Conversation, *a.Scope.Session)`. A newer join had to drop S first, so its request is kept.
- shortcut: `clearEnrollRequestFor(conversation, session)`.
- promote: call it with `s.ID`, or better, inside the `mutateBearers` closure right after the entry is installed or confirmed, which holds the same lock. That removes the "earlier snapshot" window entirely. It is the same lock, so `removeEnrollRequest` (which "needs the bearer-store lock") is valid there.
- **No new field in `enroll-request.schema.json`.** Binding the request to an intent or session would mean a closed-schema change and a rollout note, for a case the store's session entry already decides.

Residual, rare, one line: a request recorded *between* a join's dispatch and its late reply is still cleared when that reply installs the session. The session then exists, so the shortcut would clear it anyway.

### Owning test
`internal/cli`, one table test, e.g. `TestRequestIsClearedOnlyForItsSession` in `enroll_request_test.go`:
- **leave**: a store with session S and a request; S is replaced by T in the store, then a request is recorded; then run the leave attempt's `promote` path (a `writeRun` with `attempt.Scope.Session = S`, operation `session.leave`, ok reply).
- Assert the request file still exists. Before the fix it is removed.
- Fold the shortcut as a second row: `enrollSession` with a stale `session`. Promote's in-closure removal is covered by D107's existing "remembered_scope_is_removed_after_join_leave_and_cancel" (1014) for the normal path.
- The risk named is D6-06, "a late reply deletes a newer enrolment's request".

The spec asks for an acceptance-style interleave, but a unit test at the `promote` seam is the single layer where the late reply can be placed deterministically.

### Interactions
- **#314** changes `promote`'s signature (`promote(reply, open string)`) and adds an `open` block inside the same `mutateBearers` closure (FETCH_HEAD secrets.go:~612-627). Its pre-D107 base has no `session.leave` case and no request clear, so both come back in the D107 merge.
- **f's mission** WP02 adds "one new case in `promote`" *at the start of the store change* (the ended-session replacement), and changes `enroll.go` around `enrollSession` (a bound re-read on `not_member`, then a replay). **The promote and shortcut edits must wait for f.** Only the leave case (a different `case`) could go earlier, but keep the three together: they share one helper and one test.

---

## 6. FR-006 / R3: a portable request-file name

### Evidence
- Every request-file path goes through `l.stateFile(enrollRequestRole, conversation, ".json", …)`: enroll_request.go:102 (`namedEnrollScope`), :160 (`loadEnrollRequest`), :191 (`putEnrollRequest`), :203 (`removeEnrollRequest`).
- `stateFile` (policycache.go:13-30) checks `conversationRef` (`^[A-Za-z0-9._:-]{1,128}$`) and `filepath.IsLocal`, then joins `<state>/enroll-request/<C>.json`.
- The in-file check already exists: `decodeEnrollRequest` plus `r.Conversation == conversation` at :104 and :169. `removeEnrollRequest` keeps a well-formed file for another conversation, with a comment about case-insensitive sharing (:198-211).
- **Directory listings.** Product code never lists `enroll-request/`. The `os.ReadDir` calls in `internal/cli` are `attempts/` (client.go:77, unfinished_ack.go:22) and `launches/` (hosted_maintain.go:83). `internal/install/repair.go`'s `WalkDir` covers the install root, not client state. Tests: `rememberedScopeFiles` (enroll_advance_acceptance_test.go:896) globs `enroll-request/*.json`. It would count an old-name file only if a test planted one.
- Contract text that names the file: surfaces.md:1068 and :2497 (`$XDG_STATE_HOME/agent-bus/enroll-request/<C>.json`), and the title of `schemas/local/enroll-request.schema.json` (`<state>/enroll-request/<conversation>.json`). `refusal_data.role`'s `"enroll-request"` (common.schema.json:1777, mirrored in tool-schema-bundles.json) is the *directory role* and does not change. **No vector names the file** (grep over `vectors/` found none).

### Verdict
**Confirmed by reading.** The name is the reference itself, so `CON` and `team:one` fail Windows path checks, and `Team`/`team` share a file on a volume that ignores case. Old-name files are already ignored by every reader once the name changes, because readers open only the computed path and nothing lists the folder.

### Fix design (+5 cli lines)
- Name: **lowercase hex SHA-256 of the UTF-8 reference, 64 characters, plus `.json`**, e.g. `enroll-request/3f1c…9a.json`. Use the existing `sha256Hex`. Lowercase hex has no case collisions, no reserved names, no colon, and a fixed width.
- One helper used by all four call sites:
  ```go
  func (l *Local) enrollRequestFile(conversation string, writing bool) (string, error) {
      if !conversationRef.Pattern.MatchString(conversation) { return "", unsafeLocation(enrollRequestRole) }
      return l.stateFile(enrollRequestRole, sha256Hex([]byte(conversation)), ".json", writing)
  }
  ```
  `stateFile`'s `conversationRef` check stays where it is: 64 hex characters pass it. The reference itself is checked in the helper, which keeps today's refusal for a bad reference.
- The in-file check is unchanged: `conversation_ref` must equal the reference, and a mismatch is refused as today (G-2 behaviour).
- **No prefix is needed.** An old-name file is named `<C>.json`. It could be opened only if some live reference's SHA-256 equalled an old reference, which needs a preimage. Even then the in-file check refuses it, so it is never read as a named scope.
- Lean audit: the "another conversation" skip in `removeEnrollRequest` existed only for case sharing. Simplify it to plain removal, or keep it at zero cost. I recommend removal.
- Rollout note (R3): finish or cancel any enrolment in progress before upgrading. An old `enroll-request/<C>.json` is ignored and can be deleted.

### Owning test
`internal/cli`, `enroll_request_test.go`. Extend the existing file-shape test (the one at :27 that pins the canonical body) or add `TestEnrollRequestFileName`:
- (a) `CON`, `team:one`, `Team` and `team` each map to a distinct 64-hex name in `enroll-request/`, and a write then read round-trips with `conversation_ref` intact;
- (b) an old-name file `enroll-request/<C>.json` naming lead, planted before `NamedRoleConflict(C, worker)`, gives no conflict and no error, and `loadEnrollRequest` reports no request.

Before the fix, (a) writes `CON.json` and `team:one.json` (the Linux run still shows the name) and `Team`/`team` map to case-variant names, and (b) reads lead as a conflict.

The spec also asks for an acceptance run with such a reference. Windows CI runs the unit test on Windows, which is where the path checks matter, so an extra acceptance test would duplicate it (lean rule 2).

### Interactions
- **#314** does not touch enroll_request.go in its own diff.
- **f's mission** does not touch it either. This item can go ahead once #314 merges.

---

## 7. Contract text and vectors (FR-007)

`docs/design/slice-1-contracts/surfaces.md`:
- **:1068 Remembered request.**
  - Path: `enroll-request/<lowercase hex SHA-256 of C>.json`, with the reference checked inside.
  - "It is removed once a session exists for `C`, and on `session leave`" becomes: "… only while that session is still the conversation's saved session (D120)".
- **:1072 Last named scope.** The guard now runs:
  - at every replay of a first join (`session join --attempt`, attach's retry; the attempt is kept);
  - when a menu answer is sent, under the bearer-store lock together with the send's local record;
  - and attach's launch-bound first join carries the last named project and role, which the server's reservation check refuses on mismatch.
- **:1090 / :1096 step 0 and step 5 Menu.** "else the only project offering an open role" becomes "else, when the server sent `full_roles`, the one project that the open choices and `full_roles` together name; else stop at `project`".
- **:1093 / :1104 (Convergence rule, "never scoped").** Add: except attach's launch-bound first join, which carries the last named scope (`enroll advance` cannot join a conversation with an unbound launch).
- **:1115 `state_conflict` row.** Add the replay source of the guard's refusal.
- **:1146-1166 Known limitations (D107).**
  - Remove the "Remaining guard bypasses" block (D6-03 to D6-06) and the D6-11 bullet.
  - Extend the intro sentence with "Fixed in D120: … each with its test".
  - Add the new residuals as one line each: the launch refusal gives no reason (Q2); a request recorded between a join's dispatch and its late reply is still cleared; the check is atomic with the send's local record, not with the network send.
  - D6-08 and D6-12 stay.
- **:2496-2497 local files.** The path.
- **Wake channel (:2720 ff.).** Attach's first join carries the last named scope on a launch-bound join and logs the refusal line (item 4).

`docs/design/slice-1-contracts/freeze.md`:
- New row **D120** after the last row of "Phase-5 contract changes (slice-2)", which is D107 at :360. It states the amendments to D107, the removed limitations, the files, "No schema field or vector change", and model routing.
- Rollout notes for D120 (R3 file name; finish or cancel enrolments first). The D107 row stays as history.
- Gate pin: `internal/contracttest/gates/testdata/freeze-rows.txt` (f's plan uses the same mechanism for D118/D119, and a mission C edits D110, so expect a merge on `freeze.md`/`surfaces.md`).

Schemas:
- `schemas/local/enroll-request.schema.json`: the title path and the description (removal on leave; the guarded paths). No member change, and `$id` stays.
- `schemas/cli/enroll.advance.response.schema.json`: re-read its description for the auto-pick wording. It mentions the remembered request; no auto-pick sentence was found.
- The HTTP `session.join` request schema needs **no** change (item 4).

Vectors: none expected to change. The real server always sends `full_roles`, enrol vectors have one project, and no vector writes the request file or carries a named scope. Confirm with the slice-1 and slice-4a gates (NFR-002).

Installed skill `internal/install/skills/agent-bus/shared.md:38` (the agent-bus#303 caution). After FR-001 it can be relaxed, or kept as belt-and-braces. Lead's call; if changed, it is a skill install note.

## 8. Size gate (internal/buildgate/gates_test.go)

Today: `cli` 9652/9652, `wake` 3025/3025, `membership` 5590/5590, `contract` 1519/1519, so there is zero headroom everywhere.

Estimates:
- `cli` +45 to +55: FR-001 +4, FR-002 +10, FR-003 +10, FR-004 +6 (`joinRequest`, accessor, `p.Scope` condition), FR-005 +8, FR-006 +5, the refactor +4.
- `wake` +12 to +18: the named launch scope, the log line, the `replayable` hook and the log helper.
- `membership` and `contract` +0, with no server and no catalogue change.

Each WP edits only its measured row, with the reason in the row comment as usual. f's WP02 also edits the `cli` row, so whichever merges second measures again.

## 9. Proposed WP split

| WP | Items | Files | Can start |
|---|---|---|---|
| **WP01: request file and menu** | FR-006 (hashed name), FR-001 (enrollMenu), the `NamedRoleConflict`/`namedConflict` split | enroll_request.go, enroll.go (`enrollMenu` only), enroll_request_test.go, enroll_advance_acceptance_test.go (the FR-001 subtest and the old-server subtest) | **After #314 merges**; independent of f |
| **WP02: replays and the in-lock check** | FR-002 cli half (`replayThen`), FR-003 (`prepareSecret` check, `retainAcknowledgement` under one lock) | recovery.go, secrets.go (`prepareSecret`, `retainAcknowledgement`), attempts.go (`run.firstJoin`) | After #314 and WP01 (it uses `namedConflict`); independent of f |
| **WP03: attach** | FR-002 attach log, FR-004 (`joinRequest` partial, `NamedEnrollScope`, supervisor launch scope and log, `p.Scope` for launch) | supervisor.go `join`/`replayable`, join.go `joinRequest`, secrets.go `prepareSecret` (one condition) | **Waits for f's mission** (supervisor `join`) |
| **WP04: binding-checked clears and contract** | FR-005 (leave, promote, shortcut), FR-007 text, D120 row, rollout notes, schema descriptions | secrets.go `promote`, enroll.go `enrollSession`, enroll_request.go helper, docs | **Waits for f's mission** (`promote` and `enrollSession` both change in f's WP02) |

FR-007's text could instead go into WP01, with each later WP adding its own sentence. The lead may prefer one contract owner (WP04, last) to avoid three edits of `surfaces.md`. WP01 must still add the `freeze-rows.txt` pin first if the gate is to fail until D120 exists (the f-plan pattern).

## 10. Open questions for the lead

- **Q1 (item 1).** On a first call that now stops at `project`, should the project choice carry `--role worker`? I recommend no; one line in the contract.
- **Q2 (item 4).** The launch refusal is bare, and attach cannot read the reservation. Is the conditional log line acceptable under Directive 6, or does the lead want the small server change (reserved scope or a reason on the seat_join.go:111 refusal), which C-002 sends back to the lead? I recommend client only, plus a known limitation.
- **Q3 (all).** #314 conflicts with `main` (pre-D107 base). Anchors must be re-verified after its merge, and WP cutting should wait for it (C-004 already says so).
- **Q4 (scope).** The same Windows-name issue exists for the other per-conversation files: `attach/<C>.wait`, `attach/<C>.lock`, `channel/<C>.nonce` and `statusline`. R3 covers only the request file. File a follow-up issue rather than widen this mission.
