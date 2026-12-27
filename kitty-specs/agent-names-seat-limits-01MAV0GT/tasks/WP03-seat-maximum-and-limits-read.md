---
work_package_id: WP03
title: Admin seat maximum and the operator limits read (IC-03)
dependencies:
- WP01
requirement_refs:
- FR-005
- FR-009
- NFR-005
planning_base_branch: feat/agent-names-seat-limits
merge_target_branch: feat/agent-names-seat-limits
branch_strategy: Planning artifacts for this mission were generated on feat/agent-names-seat-limits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/agent-names-seat-limits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-agent-names-seat-limits-01MAV0GT
base_commit: 9d7d5146eb7c7bd16e4831b263613394eb6f1033
created_at: '2026-12-27T08:27:07.197733+00:00'
subtasks:
- T018
- T019
- T020
- T021
- T022
- T023
phase: Phase 2 - Foundations
agent: claude
history:
- at: '2026-12-27T07:00:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/governance/
create_intent:
- internal/governance/limits.go
- internal/governance/limits_test.go
- internal/api/project_limits_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/adminsettings/settings.go
- internal/adminsettings/settings_test.go
- internal/adminsettings/validate.go
- internal/adminsettings/validate_test.go
- internal/adminsettings/file.go
- internal/adminsettings/findings.go
- internal/adminsettings/findings_test.go
- internal/governance/settings.go
- internal/governance/settings_test.go
- internal/governance/limits.go
- internal/governance/limits_test.go
- internal/governance/publish.go
- internal/api/project_limits_test.go
- internal/api/routes_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP03 - Admin seat maximum and the operator limits read (IC-03)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> The fold sections at the end of `research.md` govern this prompt where they differ from research 4.1, 4.2 and 5.

## Objective

1. An admin setting `projects.<P>.seat_maximum`: an integer from 1 to 64, unset meaning no limit, read once at controller start like every admin setting.
2. Governance hands it to membership through `SeatMaximum(tx, project) (int, bool, error)`, the method behind WP04's optional `ProjectLimits` interface. It never enters the presented policy or its digest.
3. A new operator read `project.limits` (`GET /v1/project/limits`), a `PureRead` owned by governance, that returns each project's maximum and role limits with their source. There is no write surface (C-001).

Read first: `plan.md` D-5 (the setting part), D-7, P11, "Test budget"; `research.md` 4.1, 4.2, 4.5, 5 and the folds for 5 (r1: projects from `governance/projects`, roles from `ProjectRoles`; "never writes" means no domain write; r2: the CLI schema uses `oneOf`); `data-model.md` E4; `contracts/contract-changes.md` C6, C7. The schemas WP01 froze are the contract.

Requirements: FR-005, FR-009 (server side), NFR-005.

## Context (anchors verified 2026-12-27)

- `Bounds` at `internal/adminsettings/settings.go:76-90` (role limit 1 to 64 at 80-81); `Names` at 95-97; `Project` at 103-107; `File()` copies projects at 145-152.
- Parse: the `projects` branch at `validate.go:277-288`; the project entry's `known` list is `append(timerNames(), roleLimits, roleCapacity)` (line 280); `w.integer(value, at, min, max)` at line 209.
- Encode: `file.go:46-61` (the per-project entry).
- Check: `findings.go:137-171` builds a `CheckProject` per project.
- `withAdminValues` at `internal/governance/settings.go:79-83` reads the role limit from `s.deps.Settings`; settings are read once at start (lines 12-16).
- `governanceOps` list at `internal/governance/publish.go:40-47`; the operator read precedent is `signal.status` (`internal/manager/signalstatus.go:50`, `Bearers: op.Operator`).
- Project and role enumeration as settings inspection does it: `internal/api/run_files.go:69-80` (`governance/projects`, then `policies.ProjectRoles`, `governance/policies.go:80`). Do not use `Roles()` (`policies.go:92`), which sorts roles alphabetically (r1 finding 13).
- The pipeline refuses a bearer kind not in `Bearers` with `forbidden` and `data.capability: "operator"` (`api/pipeline.go:328-344`); `PureRead` makes the domain transaction read-only (`api/pipeline.go:62`).
- `TestTransportTable` at `internal/api/routes_test.go:12` (the `signal.status` row at line 86).

## Branch Strategy

- Planning/base branch: `feat/agent-names-seat-limits`. Final merge target: `feat/agent-names-seat-limits`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP03 --agent <name> --mission agent-names-seat-limits-01MAV0GT`

## Subtask T018 - Settings tests, written first

**Steps**:
1. `TestSeatMaximumSetting` in `settings_test.go`, with a `// Risk:` comment (FR-005: the setting parses, bounds or encodes wrongly, or leaks into the presented policy). Cases: unset gives `(Value{seat_maximum, 0, "built_in"}, false)`; 3 gives `(Value{seat_maximum, 3, "projects", "/projects/example-proj/seat_maximum"}, true)`; 0 and 65 are refused with the bound reason; `Encode(Parse(x))` round-trips bytes for a file with and without it; `File()` copies it.
2. Add cases to `TestSchemaAndWalkerAgree` (`validate_test.go:193`): 1 and 64 accepted, 0, 65 and a string refused, by both the published schema (WP01 added `seat_maximum`) and the walker.
3. In `findings_test.go`: a project with the setting gets a `CheckValue{name: "seat_maximum", value, source "projects", pointer}`; an unset one gets no row; no new warning when the maximum is below occupancy.
4. Run them on the base and record the failures.

## Subtask T019 - adminsettings

**Steps** (research 4.1):
1. `Project` gains `SeatMaximum *int`; `File()` copies it (a fresh pointer).
2. A constant `seatMaximum = "seat_maximum"`; `Bounds` gains `case seatMaximum: return 1, 64, true`; `Names` appends it (check the everyday-surface word scan the `Names` comment mentions still passes).
3. Parse: the project entry's `known` list gains `seat_maximum`, and the `other` callback reads it with `w.integer(value, at, 1, 64)`.
4. Encode: write `seat_maximum` when set.
5. Accessor `func (s *Settings) SeatMaximum(project string) (Value, bool)`, nil-safe like the other accessors.
6. Check: append the row when the setting is set.

## Subtask T020 - governance `SeatMaximum`

**Steps**: in `governance/settings.go`, `func (s *Service) SeatMaximum(_ *storage.Tx, project string) (int, bool, error)`, reading `s.deps.Settings.SeatMaximum(project)`. A comment says it satisfies membership's optional `ProjectLimits` interface (WP04) and is never applied to `core.RoleEntry` (the digest). One unit test in `settings_test.go` (set, unset).

## Subtask T021 - `project.limits`

**Steps**:
1. New `internal/governance/limits.go`:
   - `func (s *Service) limitsOp() op.Op` returning `{Name: "project.limits", Method: http.MethodGet, Bearers: op.Operator, Policy: unkeyed, Owner: "governance", OK: http.StatusOK, PureRead: true, Shape: <no members>, Handle: s.limits}`. Model it on `signal.status`.
   - `s.limits` reads `governance/projects`, and for each project `ProjectRoles` in policy order, as `run_files.go:69-80`. A project with no policy is listed with no roles.
   - Data: `{"projects": [{"project", "seat_maximum": {"value": n|null, "source": "projects"|"built_in"}, "roles": [{"role", "limit", "source"}]}]}`, exactly as the WP01 schema. The role `limit` and `source` come from `s.deps.Settings.RoleLimit(project, role)` (configured values; the commitment clamp is not shown, a known limit).
   - It reads nothing else and writes nothing.
2. `publish.go`: one line, append `s.limitsOp()` to the `governanceOps` list.

## Subtask T022 - The operator-only test and the route

**Steps**:
1. New `internal/api/project_limits_test.go`, `TestProjectLimitsOperatorOnly`, with a `// Risk:` comment: NFR-005 (a non-operator bearer reads the limits) and "the read makes a domain write". Use the api test harness (`helpers_test.go`; read `seat_routes_test.go` for how bearers of each kind are made):
   - an operator bearer gets `ok` with the expected projects, maximum and sources (one project with `seat_maximum` 3 from fake settings, one without);
   - base, session, registration and producer bearers each get `forbidden` with `data.capability: "operator"`;
   - the store's domain families are byte-identical before and after an operator read (lockout bookkeeping on authentication, `pipeline.go:224-230` and `343-345`, is expected and excluded).
2. `routes_test.go` `TestTransportTable`: the count rises by one and the row `{"project.limits", "GET", "/v1/project/limits", 200}` is added. If `lockout_test.go` or another per-route table in `internal/api` needs a row for green, add only that row, as a sanctioned out-of-map edit recorded in your hand-off (analysis U2 fold).
3. `limits_test.go` (governance unit): project and role order follow the policy, not the alphabet (r1 finding 13); a project with no policy has no roles.

## Subtask T023 - Caps and gates

Raise `adminsettings` (+30 estimated) and `governance` (+55 estimated) by their measured deltas, and `api` only if api code changed (none expected), each with the reason.

## Tests this WP owns

| Test | Risk it guards |
|---|---|
| `TestProjectLimitsOperatorOnly` (api) | a base, session, registration or producer bearer reads the limits; the read writes (NFR-005, P11) |
| `TestSeatMaximumSetting`, the `TestSchemaAndWalkerAgree` cases, the check row | the setting parses, bounds, encodes or reports wrongly (FR-005) |
| `limits_test.go` | the read lists projects or roles in the wrong order, or drops a project (r1 finding 13) |

The `project-limits.json` vectors (WP01) are the wire check at G2; do not duplicate them here.

## Size caps

Caps live in `internal/buildgate/gates_test.go` (owned by WP08). Edit only `adminsettings` and `governance` (and `api` if it moved), by the measured delta, with the reason, in the same commit as the code. You run in parallel with WP02 and WP04: touch no other row.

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

1. `gofmt -l .` prints nothing; `<GO> vet ./internal/adminsettings/... ./internal/governance/... ./internal/api/...` clean.
2. `<GO> test -p 16 -count=1 ./internal/adminsettings/... ./internal/governance/... ./internal/api/ ./internal/schemacheck/`.
3. `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/api/ ./internal/governance/...`, and `-tags contractclock ./internal/api/`.
4. `go run ./cmd/contract-test validate docs/design/slice-1-contracts`; `<GO> test -count=1 ./internal/contracttest/gates/`; `<GO> test -count=1 -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
5. One untagged `<GO> test -p 16 ./...`, green.

Then `spec-kitty agent tasks mark-status T018 T019 T020 T021 T022 T023 --status done --mission agent-names-seat-limits-01MAV0GT` and move the WP to `for_review`.

## Definition of Done

- [ ] `seat_maximum` parses (1 to 64), encodes, copies, appears in `controller settings check` when set, and is absent from the presented policy and digest.
- [ ] `SeatMaximum` on governance returns `(n, true)` or `(0, false)`.
- [ ] `project.limits` is an operator-only `PureRead` GET registered in `governanceOps`, with the frozen data shape and policy order.
- [ ] `TestProjectLimitsOperatorOnly` covers base, session, registration and producer bearers and no domain write; it was seen failing first.
- [ ] `TestTransportTable` has the row; caps raised by measured deltas only; untagged and tagged runs green.

## Risks

- **A bearer mask wider than `op.Operator` (security).** Copy `signal.status`; the test covers every kind.
- **Touching `core.RoleEntry.Limit` (likely to be tempting).** It is in the presented policy and its digest; the maximum stays out.
- **Alphabetical roles (plausible).** `Roles()` sorts; use `ProjectRoles`.

## Reviewer guidance

- Check `Bearers: op.Operator` and `PureRead: true`, and that the handler reads only settings and governance records.
- Check the test makes each of the four non-operator bearer kinds and compares domain families before and after.
- Check `withAdminValues` and the digest path are untouched.
- Codex (medium): focus on the authentication path and any write reachable from the handler.

## Review routing and posture

- **Implementer**: Fable 5.2 (`claude-fable-5-2`). **Per-WP reviewer**: Claude Opus 5.5 (reviewer-renata), a same-vendor review, recorded as such in the review record. **Also a Codex review at medium effort**, because this WP carries operator authentication (lead routing m-xd936c1b06omojocyku5tb7ydq; one level lower than high, by the amendment below).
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
