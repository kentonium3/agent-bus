---
work_package_id: WP02
title: One program role-admission predicate (agent-bus#173)
dependencies: []
requirement_refs:
- FR-007
- SC-005
planning_base_branch: feat/estate-cutover
merge_target_branch: feat/estate-cutover
branch_strategy: Planning artifacts for this mission were generated on feat/estate-cutover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/estate-cutover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-estate-cutover-01M9ND6C
base_commit: e365a899f9a24c404a60729341ff22997adcd6c6
created_at: '2026-12-12T16:17:46.574834+00:00'
subtasks:
- T006
- T007
- T008
- T009
agent: codex
history:
- at: '2026-12-12T15:57:40Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/governance/admission/
create_intent:
- internal/governance/admission/admission.go
- internal/governance/admission/admission_test.go
- internal/buildgate/role_admission_guard_test.go
execution_mode: code_change
owned_files:
- internal/governance/admission/**
- internal/governance/programs.go
- internal/governance/inspect.go
- internal/governance/api.go
- internal/membership/standing.go
- internal/messaging/program_access.go
- internal/messaging/messages.go
- internal/buildgate/role_admission_guard_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: One program role-admission predicate (agent-bus#173)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Program role admission is decided today by three identical copies of an eight-line method, in
governance, membership and messaging. Replace them with **one predicate owned by governance**,
which all three components call, and add a structural guard that fails if a copy reappears
(FR-007, agent-bus#173).

Behaviour must not change. The existing `msg-program-role-filter`, `msg-program-access` and
`msg-program-held-revoked` vectors are the regression and must stay green.

Scope note (amendment 2026-12-12): the observer condition from the lead's Q1 ruling ("roles
holding the observation grant are never program-eligible") belongs to the follow-on mission.
**Do not add it here.** This WP only consolidates the predicate.

## Context

Read first, under `kitty-specs/estate-cutover-01M9ND6C/`:
1. `tasks.md`: the renumbering table. plan.md calls this WP "WP03".
2. `research.md`: the grounding facts "Three role-admission copies", "Server components may not
   import each other" and "A structural guard exists", and decision R-1.
3. `data-model.md`: "Role-admission entry (`admission.Entry`)". Ignore the line marked "added in
   tranche 2"; that is follow-on work.
4. `plan.md`: ED-1, "Complexity Tracking" (the `serverEdges` row) and "Sanctioned out-of-map
   edits". In those tables, plan "WP03" is this WP and plan "WP09" is WP08.
5. `spec.md`: FR-007 and its owning verification line.

Code anchors (base `main` `90ecc09a`):
- **The copies:**
  - `internal/governance/programs.go:13`: `func (p ProgramView) admits(project, role string) bool`;
  - `internal/membership/standing.go:33`: the same, on membership's `ProgramView`;
  - `internal/messaging/program_access.go:31`: the same, on `ProgramPolicy`.
- **The filter types:**
  - `governance.RoleFilterEntry` (`internal/governance/api.go:123`, JSON tags `project` and
    `roles`);
  - `membership.RoleFilterEntry` (`internal/membership/standing.go:28`, same tags);
  - `messaging.ProgramRoles` (`internal/messaging/program_access.go:21`, **no** JSON tags).
- **Call sites:**
  - `governance/inspect.go:73`;
  - `governance/programs.go:92` (the stale notice);
  - `membership/standing.go:175,258` (acknowledge, status);
  - `messaging/program_access.go:62,94` (eligibility, access);
  - `messaging/messages.go:382` (role expansion).
- **Wiring:** `internal/api/wire.go:199-216` converts the governance view into membership's and
  messaging's types with `membership.RoleFilterEntry(entry)` and `messaging.ProgramRoles(entry)`.
  Once all three are aliases of one type, these conversions are identity conversions and compile
  unchanged. **Do not edit `wire.go`.**
- **Import rules:** `internal/buildgate/gates_test.go:216-221`. `serverEdges` allows server
  components to import only `internal/core`, `internal/storage`, `internal/contract`,
  `internal/platform` and `internal/api/op`. Governance's in-package tests already import
  membership (`internal/governance/programs_test.go:14`), so membership must not import
  `internal/governance`.
- **The guard pattern:** `internal/buildgate/lead_guard_test.go:17` (`TestLeadGuard`) walks the
  production sources with `go/ast`.

## Sanctioned out-of-map edit

| File (owner) | Edit | Rationale |
|---|---|---|
| `internal/buildgate/gates_test.go` (WP08) | Add `"internal/governance/admission"` to the `serverEdges` slice. Nothing else; never touch the budget lines | `TestImportGraph` must allow the new edge in the commit that adds it |

Record the hunk in your handoff.

## Standing rules (binding)

- Commit only in this WP's lane worktree. Never commit on `kitty/mission-*`. Run no Spec Kitty
  command yourself.
- No live host changes (C-011). Never touch the Python bus, a live Go root, an installed client,
  a provider home, any Codex home, or any bearer, token or state file. Never print the process
  environment.
- Write issues as agent-bus#NNN, never as a bare number. Public-repo hygiene: no local paths,
  hostnames, IPs or machine labels. Run `go run ./cmd/hygiene` before push.
- `gofmt -l .` must print nothing before every push.
- **Size caps (lead ruling):** never edit the budget lines. Until WP08, `TestSizeGate` may fail
  only on the components this WP grew (expected: governance grows; membership and messaging
  shrink). Record the measured non-test line delta per component in your handoff. Any other red
  test blocks the WP.
- **Freeze rows:** none in this WP.
- Every test names the risk it guards.

## Lean posture

Read `~/agent-notes/agent-bus-go-p5/pm-plan/posture.txt` before you start and apply it. The block,
verbatim:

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

## Go environment

```sh
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
go version   # must print go1.27.4
```

If the default `go` is older, put a Go 1.27.4 toolchain first on `PATH`, for example the one in
your module cache's toolchain directory. Never download one.

## Subtasks

### Subtask T006: The `internal/governance/admission` package

**Purpose:** one exported predicate that governance owns.

**Steps:**
1. Create `internal/governance/admission/admission.go`, roughly:
   ```go
   // Package admission decides program role admission for every server component.
   package admission

   // Entry limits the roles admitted from one project of a program.
   type Entry struct {
       Project string   `json:"project"`
       Roles   []string `json:"roles"`
   }

   // Admits reports whether a session holding role in project is admitted to a
   // program over projects with the given role filter.
   func Admits(projects []string, filter []Entry, project, role string) bool {
       if !slices.Contains(projects, project) {
           return false
       }
       for _, entry := range filter {
           if entry.Project == project {
               return slices.Contains(entry.Roles, role)
           }
       }
       return true
   }
   ```
   Keep the exact semantics of the current copies, including "the first entry for the project
   decides".
2. The package imports only the standard library. It must not import any other `internal/`
   package.
3. Create `internal/governance/admission/admission_test.go`, a table test named for its risk
   ("admission drift between components"). Rows:

   | Case | Expected |
   |---|---|
   | project not in the program | false |
   | in the program, no filter | true |
   | filter for another project only | true |
   | filter for this project, role listed | true |
   | filter for this project, role not listed | false |
   | filter for this project with empty roles | false |
   | two entries for the same project | the first decides |

**Files:** two new files (about 25 product lines and 40 test lines).

**Validation:** `go test ./internal/governance/admission`.

### Subtask T007: Replace the three copies

**Purpose:** every call site reaches the single predicate.

**Steps:**
1. **Governance:**
   - In `internal/governance/api.go`, make `RoleFilterEntry` an alias:
     `type RoleFilterEntry = admission.Entry`.
   - In `programs.go`, delete the `admits` method and change each call (`programs.go:92`,
     `inspect.go:73`) to
     `admission.Admits(view.Projects, view.RoleFilter, project, role)`.
2. **Membership:**
   - In `standing.go`, make `type RoleFilterEntry = admission.Entry`.
   - Delete the `admits` method and change the calls at `standing.go:175,258`.
3. **Messaging:**
   - In `program_access.go`, make `type ProgramRoles = admission.Entry`.
   - Delete the `admits` method and change the calls at `program_access.go:62,94` and
     `messages.go:382`.
4. **JSON shape check.** `messaging.ProgramRoles` had no JSON tags; the alias brings tags.
   - Confirm that no `ProgramPolicy` or `ProgramRoles` value is marshalled into a stored record or
     a wire body: `grep -rn "ProgramPolicy\|ProgramRoles" internal/messaging internal/api`, and
     check each `json.Marshal` path.
   - If one is marshalled, the field names could change from `Project`/`Roles` to
     `project`/`roles`. In that case, stop and report. Do not keep a fourth type.
5. Remove any `slices` import that becomes unused. Run `gofmt`.
6. Build: `go build ./...` must pass with `internal/api/wire.go` unchanged.

**Files:** `internal/governance/{api,programs,inspect}.go`, `internal/membership/standing.go`,
`internal/messaging/{program_access,messages}.go`. The net change is about -30 lines across them.

**Validation:**

```sh
go test ./internal/governance/... ./internal/membership ./internal/messaging ./internal/api
```

### Subtask T008: `TestRoleAdmissionGuard` and the `serverEdges` hunk

**Purpose:** a structural guard so no fourth copy can appear (the drift risk agent-bus#173 names).

**Steps:**
1. Add `"internal/governance/admission"` to `serverEdges` in
   `internal/buildgate/gates_test.go`. This is the sanctioned hunk; touch nothing else in the
   file. Then run `go test ./internal/buildgate -run TestImportGraph`.
2. Create `internal/buildgate/role_admission_guard_test.go`, modelled on `TestLeadGuard`
   (`lead_guard_test.go`):
   - Walk every non-test `.go` file under `internal/` and `cmd/`, skipping
     `internal/governance/admission/` and the `excluded` list the buildgate already uses.
   - Fail on any method or function named `admits` (any receiver).
   - Fail on any call `slices.Contains(<x>.Roles, ...)` where the first argument is a selector
     ending in `.Roles`.
   - Report `file:line` for each hit.
   - Name the risk in the test comment: "a copied program role-admission decision drifts from the
     single predicate (agent-bus#173)".
3. **Positive control.** Run the guard's core function on `main`'s tree: check out the three
   pre-change files into a temporary directory, or keep a small in-memory testdata source. It must
   report the three copies. Follow `TestLeadGuard`'s control pattern if it has one. Keep the
   control in the test, so a broken walker cannot pass silently.
4. If the `.Roles` rule has false positives on legitimate code (for example, sorting role lists),
   narrow the rule to `slices.Contains` calls inside a function that also compares a `.Project`
   field. Record the narrowing in the test comment.

**Files:** the new guard test (about 60 to 90 lines) and the one-line `gates_test.go` hunk.

**Validation:**

```sh
go test ./internal/buildgate -run 'TestRoleAdmissionGuard|TestImportGraph|TestLeadGuard' -v
```

### Subtask T009: Regression on the real binary, and deltas

**Purpose:** prove that behaviour did not change.

**Steps:**
1. Build a candidate binary and the format-2 secondary binary as in `quickstart.md` ("Real-binary
   vectors"): in an owner-only directory outside the repository, with the format-2 pin built from
   `git archive`.
2. Run the slice-1 vectorgate with CI's flags. Every `msg-program-*` vector must pass, especially
   `msg-program-role-filter`, `msg-program-access` and `msg-program-held-revoked`.
3. Run `go test ./internal/buildgate -run TestSizeGate -v`. Record the measured non-test lines for
   governance, membership and messaging against `main` (base: governance 1,358, membership 5,316,
   messaging 2,875). Put the deltas in the handoff.
4. Run the untagged `go test ./...` once. Only `TestSizeGate` on the components this WP grew may
   fail.

## Verification (literal commands)

```sh
gofmt -l .
go test ./internal/governance/... ./internal/membership ./internal/messaging ./internal/api
go test ./internal/buildgate -run 'TestRoleAdmissionGuard|TestImportGraph|TestLeadGuard|TestSizeGate' -v
go run ./internal/buildgate/vectorgate --logical-time --bin "$BIN/agent-bus" --secondary-bin "$BIN/agent-bus-format2" \
  --select all-ci --require-zero-gaps docs/design/slice-1-contracts
go test ./...
go run ./cmd/hygiene
```

## Definition of Done

- The driver records T006 to T009 done.
- `internal/governance/admission` exists. No `admits` method remains anywhere, and the three
  filter types are aliases.
- The admission table test passes. `TestRoleAdmissionGuard` passes on the new tree, and its
  positive control reports the three copies.
- `TestImportGraph` passes, with the single sanctioned `serverEdges` hunk.
- The slice-1 vectorgate on the candidate is green.
- The untagged suite is green apart from `TestSizeGate` on governance, if it grew. The handoff
  lists the deltas.
- `internal/api/wire.go` is unchanged.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| plausible | The alias adds JSON tags to a type that is marshalled somewhere, changing a wire or store shape | T007 step 4: check, and stop if it is marshalled |
| plausible | The guard flags legitimate `.Roles` uses | T008 step 4: narrow the rule with a comment |
| rare | Another admission decision exists that does not match the pattern (for example, a `for` loop) | The positive control and review; not worth more machinery |

## Reviewer Guidance

- Diff each old `admits` body against `admission.Admits`: the semantics are identical, including
  the first-entry-wins rule.
- Check that every call site in the anchors list now calls `admission.Admits`, and that no other
  site decides admission.
- Check that the guard's positive control really runs, and that the guard reads only production
  sources.
- Check that `gates_test.go` changed only in `serverEdges`.
- **Reviewer:** Claude (Opus or Sonnet, per the plan's routing), never the implementer's model.
  Record the model and the date. Paste the lean posture block verbatim into the review prompt. Two
  review rounds per checkpoint.

## Implementation command

```bash
spec-kitty agent action implement WP02 --agent codex --mission estate-cutover-01M9ND6C
```

## Branch Strategy

- **Planning base and final merge target:** `feat/estate-cutover`.
- **Worktrees:** execution worktrees are allocated per computed lane from `lanes.json`. This WP is
  in plan lane B, the morning of day 1 (Sun 12-13).
- Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
