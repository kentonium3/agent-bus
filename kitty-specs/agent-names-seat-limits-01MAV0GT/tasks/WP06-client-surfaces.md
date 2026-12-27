---
work_package_id: WP06
title: Client surfaces (IC-06)
dependencies:
- WP03
- WP05
requirement_refs:
- FR-001
- FR-004
- FR-007
- FR-009
- C-003
- SC-001
planning_base_branch: feat/agent-names-seat-limits
merge_target_branch: feat/agent-names-seat-limits
branch_strategy: Planning artifacts for this mission were generated on feat/agent-names-seat-limits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/agent-names-seat-limits unless the human explicitly redirects the landing branch.
subtasks:
- T039
- T040
- T041
- T042
- T043
- T044
phase: Phase 4 - Clients
agent: claude
history:
- at: '2026-12-27T07:00:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/wake/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/wake/poller.go
- internal/wake/poller_test.go
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
- internal/wake/joinform.go
- internal/wake/joinform_test.go
- internal/cli/enroll.go
- internal/cli/enroll_menu_test.go
- internal/cli/client.go
- internal/cli/client_test.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/shapes.go
- internal/cli/shapes_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP06 - Client surfaces (IC-06)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> The r1 and r2 folds at the end of `research.md` govern here. In particular, the enroll result takes `seat` from the **saved bearer entry**, not from `wake.status`, whose rows carry no seat (r2 finding 3 corrects r1 finding 2).

## Objective

Bring the clients up to the server WP05 built:
1. `agent-bus attach` stays bound on a seat with no reservation (an unlaunched join seat): no launch, no challenge, ordinary readiness.
2. The join form shows "project full" and "name too long".
3. The CLI `enroll advance` result and the `join_acknowledge` tool result carry `seat`, and the text output prints `Agent name: <seat>`.
4. `agent-bus project limits` reads `project.limits`.
5. The CLI accepts `seat_name_too_long` as a server code.

The join form offers no resume or takeover choice (Kent, 2026-12-27; FR-004 withdrawn, C-003): its choices are unchanged apart from the two reasons.

Read first: `plan.md` D-7 (CLI half), D-9 (client half), "Restart and upgrade" (clients first); `research.md` 1.5 (Attach) and the folds for 1.1, 1.5, 5 and 7; `contracts/contract-changes.md` C3a, C5, C7 and the r1 C1 fold.

Requirements: FR-001 (the result), FR-004 (traceability), FR-007 (form words), FR-009 (CLI), C-003, SC-001.

## Context (anchors verified 2026-12-27; drift noted)

- `wakeSeat` (`internal/wake/poller.go:13-22`) holds `Reservation` by value; `readSeat` (24-42) ends with `state_conflict` unless `reservation.conversation_ref == conversation` and the launch id is valid (36-39).
- The supervisor sets `session.launch = seat.Reservation.ID` and clears the enrolment nonce for any seated binding (`supervisor.go:234-240`); the ordinary readiness path is at about 799-805; `held` (`poller.go:44-50`) and `relayQuestions` work unchanged.
- `notAcceptingWords` at `internal/wake/joinform.go:65`, used at line 100 (r2 cites 99); `join_acknowledge` forwards the enroll data (`joinform.go:237-255`).
- `enrollData` at `internal/cli/enroll.go:78-90`; `enrollSession` at 608-660 (r1 cites 620-660) loads `before` (the bearer store) at 609 and calls `wake.status` at 616; `renderEnroll` at 774. The CLI saves `sessionEntry.Seat` from the server's session view (`secrets.go:754-757`).
- `responseCodes` at `internal/cli/client.go:189-195`; `acceptReply` rejects any other code as `response_invalid` (268-271).
- `loadResultShapes` operation list at `internal/cli/shapes.go:38-45`; `oneOf` with null is supported (173-180); a type array other than nullable string panics (209-227).
- `define("signal.status", get, operatorBearer, 200, ...)` at `internal/cli/commands.go:262`; help text map at 385; `TestCommandTable` at `commands_test.go:27`.
- `internal/wake/tools.go` (the MCP copies) was updated by WP01; do not edit it.

## Branch Strategy

- Planning/base branch: `feat/agent-names-seat-limits`. Final merge target: `feat/agent-names-seat-limits`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP06 --agent <name> --mission agent-names-seat-limits-01MAV0GT`

## Subtask T039 - Attach on an unlaunched seat

**Steps**:
1. Test first: `TestReadSeatUnlaunched` in `poller_test.go`, `// Risk:` an attach ends a join seat's binding with `state_conflict`, or reports it as launched (D-9). Cases: a bound seat with `"reservation": null` reads OK as unlaunched; a launched seat with a matching reservation still reads OK; a launched seat whose reservation names another conversation or launch is still `state_conflict`.
2. `wakeSeat.Reservation` becomes a pointer. `readSeat`: when `Reservation == nil` and `Bound == session.ID`, return OK as unlaunched (only when `s.launch == ""`: an attach started with `--launch-id` on an unlaunched seat is still `state_conflict`). Otherwise the existing checks.
3. Supervisor (`supervisor.go:234-240`): set `session.launch`, `currentChallenge` and clear the nonce only when `seat.Reservation != nil`; an unlaunched seat takes the ordinary readiness path. Add one row to an existing supervisor test for a named session reaching ready, if one exists in `supervisor_test.go`; do not write a new harness.
4. `WithSeatedReconnect` stays as is (a named reconnect sends no `workspace_ref`; known limit, r1 finding 4).

## Subtask T040 - Form words

**Steps**: `notAcceptingWords` gains `"project_full": "project full"` and `"name_too_long": "name too long"`. Add a row to the existing form-rendering test in `joinform_test.go` (`TestJoinFormReasons` or the nearest), `// Risk:` an empty reason label for the new reasons (r2 finding 8). The form text names no admin setting and offers no resume choice.

## Subtask T041 - The name in the join result

**Steps**:
1. `enrollData` gains `Seat *string \`json:"seat,omitempty"\`` (the WP01 schema makes it optional, `oneOf` null or slug).
2. In `enrollSession`, set `data.Seat` from the entry in `before` whose conversation **and** session id match; leave it unset when there is none. Do not read it from `wake.status`.
3. `renderEnroll` prints `Agent name: <seat>` on its own line when it is set, after the status line.
4. `join_acknowledge` forwards the same data (check `joinform.go:237-255` passes `seat` through untouched; change nothing if it does).
5. Test `TestEnrollAgentName` in `enroll_menu_test.go`, `// Risk:` the operator never sees the name (r1 finding 2, r2 finding 3): a completed run with a saved seat prints `Agent name: example-m-example-proj-worker-1` and carries `data.seat`; a run without one prints no such line and omits `seat`.

## Subtask T042 - `agent-bus project limits`

**Steps**:
1. `commands.go`: `define("project.limits", get, operatorBearer, 200, false, "", "")` beside `signal.status`, and a help line: "Show each project's seat maximum and role limits, with where each value comes from (admin settings or built-in). Read only."
2. `shapes.go`: add `project.limits` to the `loadResultShapes` list. The CLI schema from WP01 uses `oneOf` for `seat_maximum.value`; the loader loads at init, so `go test ./internal/cli/` is the check that it does not panic.
3. `commands_test.go` `TestCommandTable`: add the row `"project.limits"`. In the `classes` map (`commands.go:160-172`), put `project.limits` in the **`admin`** class, beside `controller.settings.check` and `signal.status`. The reason: the maximum is an admin setting, not an operator or agent surface (lead brief), so P18 keeps it off everyday surfaces. `classFaults` (`commands_test.go:345`) and `TestEverydaySurfacesNameNoAdminCommandOrSetting` (`wake/surface_test.go:93`) must stay green (analysis U1 fold, 2026-12-27).
4. `TestProjectLimitsCommand` (in `commands_test.go` or `client_test.go`, beside the nearest operator-read test), `// Risk:` the CLI mis-decodes the read or sends it with a non-operator bearer: a fake server reply with one project with a maximum and one without decodes; the request uses the operator bearer.

## Subtask T043 - The new code

**Steps**: add `seat_name_too_long` to `responseCodes` (`client.go:189-195`). Without it the operator sees `response_invalid` instead of the refusal (r1 finding 8). Extend the existing server-refusal table in `client_test.go` (about lines 470-497) with a `seat_name_too_long` row for `session.join`.

## Subtask T044 - Caps and gates

Raise `wake` (+25 estimated) and `cli` (+15 estimated) by their measured deltas, with the reason. WP01 raised `wake` before you only if `tools.go` lines moved; WP07 runs in parallel and touches only `install`.

## Tests this WP owns

| Test | Risk it guards |
|---|---|
| `TestReadSeatUnlaunched` | an attach ends a join seat's binding, or treats it as launched (D-9) |
| the form-reason row | an empty label for `project_full` or `name_too_long` (r2 finding 8) |
| `TestEnrollAgentName` | the name is not shown, or is read from a source that has none (r2 finding 3) |
| `TestCommandTable` row, `TestProjectLimitsCommand` | the command is missing, mis-decoded, or uses the wrong bearer |
| the `client_test.go` refusal row | `seat_name_too_long` becomes `response_invalid` (r1 finding 8) |

The CLI, attach and slice-4a wake vectors (amended by WP01) are the wire check at G3.

## Size caps

Caps live in `internal/buildgate/gates_test.go` (owned by WP08). Edit only `wake` and `cli`, by the measured delta, with the reason, in the same commit as the code.

## Standing rules for the implementer (every one applies)

- **gofmt before every commit**: `gofmt -l .` prints nothing.
- **Toolchain.** `<GO>` is

  ```sh
  PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go
  ```

  and every `go test` runs with `-p 16`.
- **Tests before `for_review`**: the targeted tests of what you changed, plus anything that counts it (caps, pins, frozen ids, links); the touched packages again with `-tags hostedintegration,contractclock` together (combined-tag files exist); then one untagged `<GO> test -p 16 ./...` over the module. A gate you cannot run is named with the reason, never reported as passed.
- **Test values** start with `example-`.
- **No live bus or host calls.** No live bus, controller, host, account, or real `~/.claude`, `~/.codex` or `~/.agents` file. Tests use `t.TempDir()` and `t.Setenv`. Never print the environment; never read credential, bearer or token files.
- **Freeze rows.** A WP that touches a `freeze.md` row runs `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commits the pin in the same commit. Never hand-edit a pin.
- **Issue references** are written `agent-bus#N`, never a bare number after a hash sign.
- **Workflow.** Run no Spec Kitty command beyond the WP lifecycle (claim, `mark-status`, move to `for_review`). Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command refuses or behaves unexpectedly, tell the lead the exact command and output before running even a printed remedy. Commit with a scoped `git add` of the files you changed (no `git add -A`). Never push to `main`; never `git stash`. Questions for Kent go to the lead.

## Gates before `for_review`

1. `gofmt -l .` prints nothing; `<GO> vet ./internal/wake/... ./internal/cli/...` clean; `GOOS=windows <GO> vet ./internal/cli/... ./internal/wake/...` clean.
2. `<GO> test -p 16 -count=1 ./internal/wake/ ./internal/cli/ ./cmd/agent-bus/`.
3. `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/wake/ ./internal/cli/ ./internal/api/`.
4. `<GO> test -count=1 ./internal/contracttest/gates/`; `<GO> test -count=1 -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
5. A slice-1 CLI and slice-4a vectorgate run on a `contractclock` build of your branch (flags from `.github/workflows/ci.yml`, `nice -n 19`), for `cli-join.json`, `cli-attach.json` and the slice-4a wake vectors. Report the result; the full G3 is the orchestrator's.
6. One untagged `<GO> test -p 16 ./...`, green.

Then `spec-kitty agent tasks mark-status T039 T040 T041 T042 T043 T044 --status done --mission agent-names-seat-limits-01MAV0GT` and move the WP to `for_review`.

## Definition of Done

- [ ] Attach reads a bound seat with no reservation as unlaunched and sets the launch and nonce only when there is a reservation; `TestReadSeatUnlaunched` was seen failing first.
- [ ] The form shows "project full" and "name too long"; no resume or takeover choice exists.
- [ ] `enroll advance` and `join_acknowledge` carry `seat` from the saved bearer entry and print `Agent name: <seat>`.
- [ ] `agent-bus project limits` is defined, loads its result shape, and is in `TestCommandTable`.
- [ ] `seat_name_too_long` is in `responseCodes`.
- [ ] Caps raised by measured deltas only; untagged, tagged and Windows vet runs green.

## Risks

- **Reading the seat from `wake.status` (likely to be tempting).** Its rows have no seat (`core/types.go:292`); use `before`.
- **Loosening `readSeat` too far (security of binding).** Only `Reservation == nil` with the seat bound to this session, and no `--launch-id`, is the new OK.
- **The old-client upgrade order** (clients before the controller) is documentation, WP08.

## Reviewer guidance

- Check `readSeat` still refuses a launched seat whose reservation names another conversation or launch.
- Check the supervisor change is confined to the `Reservation != nil` branch.
- Check the seat lookup matches conversation and session id.
- Check the `project.limits` result shape loads at init (the package test passing is the proof).

## Review routing and posture

- **Implementer**: Fable 5.2 (`claude-fable-5-2`). **Per-WP reviewer**: Claude Opus 5.5 (reviewer-renata), a same-vendor review, recorded as such in the review record.
- Every reviewer and test-author prompt for this WP quotes the posture block below verbatim.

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

**Review bar (verbatim):** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
