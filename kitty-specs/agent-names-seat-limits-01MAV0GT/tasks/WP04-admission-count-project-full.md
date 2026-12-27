---
work_package_id: WP04
title: The admission count and the project maximum (IC-04)
dependencies:
- WP01
- WP02
requirement_refs:
- FR-006
- FR-007
- NFR-004
- SC-004
planning_base_branch: feat/agent-names-seat-limits
merge_target_branch: feat/agent-names-seat-limits
branch_strategy: Planning artifacts for this mission were generated on feat/agent-names-seat-limits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/agent-names-seat-limits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-agent-names-seat-limits-01MAV0GT
base_commit: e68637a965feff2541c192f55576fa43248ddfa2
created_at: '2026-12-27T09:08:57.301571+00:00'
subtasks:
- T024
- T025
- T026
- T027
- T028
phase: Phase 2 - Foundations
agent: claude
history:
- at: '2026-12-27T07:00:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/membership/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/membership/occupancy.go
- internal/membership/occupancy_test.go
- internal/membership/choices.go
- internal/membership/choices_test.go
- internal/membership/seat_join.go
- internal/membership/seat_resume_room_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP04 - The admission count and the project maximum (IC-04)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> The r2 fold for research 4.4 governs here: the server menu does **not** filter by name length. Only `join.choices` (WP05) reports `name_too_long`.

## Objective

Enforce the project seat maximum at every admission that role limits govern, with no edit at most call sites, by putting it inside `roleOccupancy`. A full project gives `reason: project_full`, which wins over a full role. The server join menu and `joinRoleOpen` move from the holders-only count to the admission count, so the menu and admission cannot disagree (NFR-004; amends D107).

Read first: `plan.md` D-5, "What a gone agent's seat does to the project maximum"; `research.md` 3a (what counts), 4.2, 4.3 (the site table); `data-model.md` E5; `contracts/contract-changes.md` C2.

Requirements: FR-006, FR-007 (server menu), NFR-004, SC-004.

## Context (anchors verified 2026-12-27)

- `occupancy` at `internal/membership/occupancy.go:19` (`{Limit, Holders, Reserved}`), `count()` 21, `open()` 22, `data()` 25-27; `holders()` 32-44 (away and gone count, left and retired do not); `occupancies()` 51-82 (reservations only, so a join seat never counts); `roleOccupancy()` 90-111; the optional-interface precedent `RoleCommitments` at 13-15 and its type assertion at 101.
- `joinMenu` at `internal/membership/choices.go:42-65` counts holders only (line 54); `fullRoleMessage` at line 24.
- `joinRoleOpen` at `internal/membership/join.go:372-382` counts holders only.
- Launch redemption: `seat_join.go:258-267`, the one site that writes its own reason (`data["reason"], data["seat"] = "role_full", r.ID` at line 264).
- Other sites, no edit: mint `acknowledge.go:158-167`, offer `offer.go:150-155`, offer accept `offer.go:178-184`, seat start `seat_start.go:127-137`, resume `resume.go:66-77`.
- `joinChoices` (`joinchoices.go:38-73`) calls `roleOccupancy` per role; its reason switch is WP05's. After this WP its `accepting` already reflects a full project.

## Branch Strategy

- Planning/base branch: `feat/agent-names-seat-limits`. Final merge target: `feat/agent-names-seat-limits`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP04 --agent <name> --mission agent-names-seat-limits-01MAV0GT`

## Sanctioned out-of-map edit

`joinRoleOpen` lives in `internal/membership/join.go`, which WP05 owns and starts only after you are approved. You change only the body of `joinRoleOpen` (T026). Record it in the hand-off with its reason: one predicate for the menu and admission.

## Subtask T024 - The NFR-004 table test, written first

**Steps**:
1. `TestAdmissionAgreesWithMenu` in `occupancy_test.go`, with a `// Risk:` comment: NFR-004 (the form or menu offers a pair admission refuses, or the reverse) and FR-006 (a full project admits). Use a fake `Policies` that also implements `SeatMaximum(*storage.Tx, string) (int, bool, error)` (read `helpers_test.go` for the existing fake).
2. Table rows, each computing `roleOccupancy(...).open()` and `data()`, the server menu (`joinMenu`: choice or `full_roles`), `joinRoleOpen`, and `joinChoices`' `accepting`, and asserting all agree:
   - no maximum: today's behaviour (role limits only);
   - maximum 3, occupancy 3 across lead and worker: every pair of the project not open, `data()` is `{reason: project_full, limit: 3, occupancy: 3, source: admin_settings}`;
   - maximum 3, worker full (role limit 1) and project at 2: `role_full` data (`{limit, occupancy, source}`, no reason member, as today);
   - both full: `project_full` wins;
   - US3.4: maximum 5, lead limit 1 held, project at 1: lead not open (the WP05 reason will be `lead_taken`), worker open;
   - a live unbound reservation counts toward the project; a vacant seat with no reservation does not;
   - a gone session counts; a left or retired one does not;
   - a lowered maximum (2) below occupancy (3): nobody is removed (the holders stay), nothing new is admitted.
3. Run on the base and record the failure.

## Subtask T025 - `occupancy`

**Steps**:
1. `type ProjectLimits interface { SeatMaximum(tx *storage.Tx, project string) (int, bool, error) }` beside `RoleCommitments`, with a comment: governance implements it (WP03); a `Policies` without it means no project limit, so every existing fake keeps working.
2. `occupancy` gains `ProjectLimit` (0 means none) and `ProjectCount`.
3. `open()`: `o.count() < o.Limit && (o.ProjectLimit == 0 || o.ProjectCount < o.ProjectLimit)`.
4. `data()`: when the project is full (whatever the role), return `{"reason": "project_full", "limit": ProjectLimit, "occupancy": ProjectCount, "source": "admin_settings"}`; otherwise today's map. Keep the `FR-015` comment and add D135.
5. `roomIn(counts map[core.IntentScope]occupancy, scope) occupancy` (or an equivalent helper) that applies the role limit, the commitment clamp and the project limit to precomputed counts, so a menu or `join.choices` read computes `occupancies` once (research 4.3, Performance). `roleOccupancy` keeps its signature: it computes the counts and calls the helper.
6. `ProjectCount` is the sum of `count()` over every scope with `Project == scope.Project` in the same map: every role, lead included, and roles the policy has since dropped.

## Subtask T026 - The menu and `joinRoleOpen`

**Steps**:
1. `joinMenu` (`choices.go`): compute `occupancies` once, then for each role use the helper's `open()`. A pair that is not open is a `full_roles` entry: `Limit` is the effective role limit and `Holders` the role's admission occupancy (the `full_role` shape is unchanged; WP01 changed its description). The message is `fullRoleMessage`, or, when the project is full, a new constant `projectFullMessage = "Project %s is full (%d of %d). The limit is an admin setting."` with `(project, ProjectCount, ProjectLimit)`.
2. Update the `joinMenu` comment (it says "A role is full by its holders and the settings limit (D107)") to the admission count, D135.
3. `joinRoleOpen` (`join.go`, sanctioned edit): use the same helper on one count. No length check here; WP05 adds it in `newJoin`.

## Subtask T027 - Launch redemption keeps its reason

**Steps**: at `seat_join.go:264`, keep `seat` and set `reason` to `role_full` only when `data()` returned no `reason`, so a full project gives `project_full` with the seat and the `seat status --seat` command (C3: the `next_step` rule requires `seat` for `project_full`). One-line change. Cover it with a row in an existing launch-redemption test (`seat_resume_room_test.go` or the nearest), not a new test file.

## Subtask T028 - Caps and gates

Raise `membership` by the measured delta (about +45), after WP02's raise, with the reason. WP05 raises it after you.

## Tests this WP owns

| Test | Risk it guards |
|---|---|
| `TestAdmissionAgreesWithMenu` (table) | the menu, `joinRoleOpen`, `join.choices` and admission disagree (NFR-004); a full project admits (FR-006); a lowered maximum removes someone |
| The launch-redemption row (T027) | a full project at redemption is reported as `role_full` |

Every other admission site (mint, offer, offer accept, seat start, resume) goes through `roleOccupancy` unchanged; the table test owns the predicate, and G2's vectors (`limits-project-full-join`) own the wire. Do not add a test per site.

## Size caps

Caps live in `internal/buildgate/gates_test.go` (owned by WP08). Edit only the `membership` row, by the measured delta, with the reason, in the same commit as the code.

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

1. `gofmt -l .` prints nothing; `<GO> vet ./internal/membership/...` clean.
2. `<GO> test -p 16 -count=1 ./internal/membership/ ./internal/api/ ./internal/governance/...`.
3. `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/membership/ ./internal/api/`.
4. `<GO> test -count=1 -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
5. One untagged `<GO> test -p 16 ./...`, green.

Then `spec-kitty agent tasks mark-status T024 T025 T026 T027 T028 --status done --mission agent-names-seat-limits-01MAV0GT` and move the WP to `for_review`.

## Definition of Done

- [ ] `TestAdmissionAgreesWithMenu` was seen failing on the base and is green for every row above.
- [ ] `roleOccupancy` compares the project total through the optional `ProjectLimits`; `project_full` wins; no `RoleEntry.Limit` change.
- [ ] The menu and `joinRoleOpen` use the admission count, computed once per read; the project-full message names the admin setting the way the role message does.
- [ ] `seat_join.go:264` keeps the `data()` reason.
- [ ] `membership` cap raised by the measured delta; untagged and tagged runs green.

## Risks

- **Amending D107 shifts a frozen menu (plausible).** A vector with a live reservation may move a role from `choices` to `full_roles`. G2 shows it; it goes to the lead with its reason.
- **A per-role recount (rare).** Use the helper on one count; the per-role `roleOccupancy` in `join.choices` is WP05's to replace.
- **`data()` for a full project without a role reason** must still carry `limit`, `occupancy`, `source` (frozen `refusal_data`).

## Reviewer guidance

- Check every row of the table asserts all four readers agree.
- Check `project_full` precedence and that `data()` keeps today's map when only the role is full.
- Check the `joinRoleOpen` edit is confined to its body and recorded in the hand-off.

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
