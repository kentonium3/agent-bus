---
work_package_id: WP05
title: 'Governance: republication, export v1/v2, exceptions, programs, inspect, status, workspace mappings'
dependencies:
- WP01
requirement_refs:
- FR-003
- FR-003a
- FR-006
- FR-007
- FR-010
- FR-011
- FR-013
- FR-013a
planning_base_branch: feat/slice-2-join-governance
merge_target_branch: feat/slice-2-join-governance
branch_strategy: Planning artifacts for this mission were generated on feat/slice-2-join-governance. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-2-join-governance unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-2-join-governance-01M8MKZH
base_commit: cb130d78777d17f094e87cbd5dbfb5420f2115d0
created_at: '2026-11-30T00:38:38.955974+00:00'
subtasks:
- T024
- T025
- T026
- T027
- T028
history:
- at: '2026-11-29T22:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/governance/
create_intent:
- internal/governance/programs.go
- internal/governance/programs_test.go
- internal/governance/exceptions.go
- internal/governance/exceptions_test.go
- internal/governance/inspect.go
- internal/governance/inspect_test.go
- internal/governance/mappings.go
- internal/governance/mappings_test.go
execution_mode: code_change
owned_files:
- internal/governance/api.go
- internal/governance/digest.go
- internal/governance/digest_test.go
- internal/governance/helpers_test.go
- internal/governance/policies.go
- internal/governance/policies_test.go
- internal/governance/project.go
- internal/governance/project_test.go
- internal/governance/publish.go
- internal/governance/publish_test.go
- internal/governance/source.go
- internal/governance/source_test.go
- internal/governance/programs.go
- internal/governance/programs_test.go
- internal/governance/exceptions.go
- internal/governance/exceptions_test.go
- internal/governance/inspect.go
- internal/governance/inspect_test.go
- internal/governance/mappings.go
- internal/governance/mappings_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP05 - Governance: republication, export v1/v2, exceptions, programs, inspect, status, workspace mappings

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Complete `internal/governance` for slice 2: policy republication (revision greater than 1) with
stale acknowledgements and `instruction_changed` notifications requested through owner
interfaces in one store transaction, governance export version 1 and version 2 with unchanged
digests for unchanged policies, scoped exceptions, minimal programs, `governance.inspect` and
`governance.status`, and approved workspace mappings keyed by the authenticated base.

## Context

`governance` owns projects, roles, policies, approvals, and (new) programs, exceptions and
workspace mappings (charter P3, one writer per piece of state). It must not write
`membership` or `messaging` state. Where a publish or program change must affect those owners,
`governance` declares the interface in its own package (`internal/governance/api.go`, beside the
existing `Intents` and `Source` interfaces), and its tests use fakes. WP09 wires the real
implementations. The existing seam to copy is `Intents` / `Deps` / `Service.SetIntents`
(`api.go`), faked by `fakeIntents` in `helpers_test.go`.

The tests of this WP need only WP01 (the schemas, the decoder shapes in
`internal/governance/shapes.go`, the code constants) and fakes. They must not import
`internal/membership` or `internal/messaging`.

Today (`main` 8df45d9f) `publish.go` `Service.publish` refuses any revision other than 0 with
`unsupported` (`first_publication`) after the digest and expected-revision checks, and writes
revision 1 only (`policies` key `(project, 1)`, `roles`, `policy_current`). `source.go`
`SpecKittyExport.Compile` decodes version 1 only and `digest.go` `policyDigests` hashes
`{schema_version:1, project, expiry, role|roles}`. `project.go` `configure` handles `create` and
`approve_intent`, and `approvalFor` scans `approvals` by `bound_to`. Confirm these anchors at WP
start; line numbers drift.

Binding design decisions from plan.md "Engineering Alignment" and the contract table:

1. **Alignment 3 (R1-6, D9)**: the stored policy record embeds the v1 export (rows written
   before slice 2, kept byte for byte) or the v2 export. `ProjectDigest` is the scoped digest
   over the canonical form, which for an unchanged v1 policy equals the slice-1 digest.
2. **Alignment 4 (D9)**: version 1 stays accepted (about 20 frozen vectors send it); version 2
   adds `exceptions` and program directives as an additive form; a new vector pins a digest
   computed independently from the slice-1 canonical form.
3. **Alignment 5 (FR-006)**: `governance publish` with revision > 1 writes the revision and
   `policy_current`, then through owner interfaces in the same transaction asks `membership` to
   mark affected acknowledgements `stale` and `messaging` to commit one `instruction_changed`
   system message per affected live session.
4. **Alignment 6 (R1-14)**: effective grants and digest are computed at authorization time, so
   an exception's `valid_until` takes effect without a publish.
5. **Alignment 9 (R1-10, D15)**: `governance` records an approved mapping keyed by
   (authenticated base, project, workspace reference). Machine labels are self-declared and never
   the binding. `membership` looks the mapping up through an interface; an omitted reference is
   never a match; the per-intent mint approval stays separate.
6. **Lead ruling Q3**: programs are minimal. `program.configure` is governance's;
   `program.status` is membership's (WP06) and is not built here.
7. **Alignment 8 (R1-15)**: acknowledgement keys are `project` and `program:<id>`; `governance`
   only needs to state which scope a change affects.
8. Data model (`data-model.md`): `governance/programs` (key program id; `projects`, `directives`,
   `digest`, `revision`), `governance/exceptions` (key `(scope, name)`; `scope`, `rule`,
   `valid_until`), `governance/workspace_mappings` "new or folded into approvals (WP01 decides, no
   new family unless needed)". WP01 owns the family declarations' key layout
   (`internal/storage/keylayout/keylayout.go`) and `shapes.go`; read what WP01 decided and
   consume it.

Folded review criteria for this WP (plan.md "WP criteria (folded findings)", WP05):

- **WP05 criterion 1 (R1-10, D15)**: mappings are keyed by the authenticated base, project and
  workspace reference, never by machine label.
- **WP05 criterion 2**: republication, exceptions, programs, inspect, status, export v1/v2.
- **R1-17 / D2**: a refused publish leaves its retry key free; XV-27 key reuse stays
  `retry_key_reused` after export A committed.
- **R1-6 / D9**: v1 digest unchanged and pinned independently; v2 representation read back
  unchanged (WP03 re-proves it after the store step; this WP defines it).
- **R1-14**: expiry takes effect without a publish.
- **R1-12 (FR-009a)**: the policy `governance` exposes must let `membership` recheck the
  effective digest at mint and rejoin (a stable `Current`-style read of the scoped digest).

Requirement rows: FR-003 (workspace approval bound to one intent), FR-003a (mapping recognised
across joins), FR-006 (republication), FR-007 (key reuse kept), FR-010 (inspect and status),
FR-011 (programs), FR-013 (exceptions), FR-013a (export keeps digests). Read the exact text in
`spec.md` before starting.

## Owned files

Exactly the `owned_files` list in the frontmatter, all under `internal/governance/`.
`internal/governance/shapes.go` and `shapes_test.go` are WP01's: consume them, never edit them.
There is no sanctioned out-of-map edit for this WP. If something you need is not in the list
(for example a shape or family declaration missing from WP01's `shapes.go`, a key layout, a
code constant, a field on `internal/core` views), STOP and ask the orchestrator.

Size: `governance` is 588 non-test lines now against a gate of 1,600; the plan expects about
1,188. Keep production files lean; tests do not count.

## Branch Strategy

- Planning base branch: `feat/slice-2-join-governance`.
- Final merge target: `feat/slice-2-join-governance`.
- Execution worktrees are allocated per computed lane from `lanes.json`; the implement command
  creates the worktree. Never move the mission branch by hand.
- Never rebase a lane. On "rebase before review", merge the mission branch into the lane
  (spec-kitty#7927).

Run: `spec-kitty agent action implement WP05 --agent codex --mission slice-2-join-governance-01M8MKZH`

## Subtasks

### Subtask T024: Republication transaction and key reuse

**Purpose**: Make `governance publish` apply revision 2 and later, with stale marking and
`instruction_changed` requested through owner interfaces, atomically (FR-006, FR-007, alignment
5; D1, D2).

**Steps**:

1. In `api.go`, declare two small consumer-side interfaces and add them to `Deps` (names are
   suggestions; keep them minimal and document which methods take the caller's `*storage.Tx`
   so the effect lands in the same transaction):
   - `Acknowledgements` with a method that marks stale every acknowledgement for a project
     scope (and a method for a program scope, used by T027) and returns the affected live
     session ids. Confirm with the contract (`surfaces.md` Governance section as WP01 wrote it,
     and `data-model.md` "Acknowledgement: current to stale") which sessions count as affected:
     those whose acknowledged digest differs from the new scoped digest.
   - `Notifier` with a method that commits one `instruction_changed` system message for a
     session in the given transaction. Body per `data-model.md`: scope, new digest, the inspect
     command. Use the body type WP01/WP08 define in `internal/core` or the contract; if it is not
     there, STOP and ask.
   Add a `SetAcknowledgements` / `SetNotifier` setter beside `SetIntents`, or one setter taking
   both, so WP09 can complete wiring (cycle-free construction, as `SetIntents` does).
2. In `publish.go` `Service.publish`, replace the `revision != 0` `unsupported` refusal. Keep
   the order of checks that exists today: compile, `approval_stale` on digest mismatch, then
   `state_conflict` on an expected revision that is not current. For revision > 0: write
   `policies` key `(project, revision+1)` with `ID: project/<n>` (generalise `project + "/1"`),
   rewrite `roles` for the new policy, then `PutIndex("policy_current", ...)` to the new
   revision. Do not rely on `policies.go` `currentRevision` caching; it reads the index.
3. After the writes, and only when the revision is greater than 1 and the scoped digest changed
   from the previous revision, call the two interfaces with `c.Tx`. An unchanged digest
   republication still advances the revision (confirm with the WP01 vector `gov-republish`
   whether this is `ok` or `unchanged`; follow the contract, not this prompt). Return
   `{project, revision, project_digest, roles}` and add the stale and notified counts only if
   WP01's response schema has them.
4. Retry-key behaviour (XV-27, R1-17): the keyed-op framework (`op.KeyFromHeader`,
   `storage.Tx.Reserve` / `Replay`) already owns `retry_key_reused`. Do not reimplement it.
   Prove with tests, using a real store (`tempStore` in `helpers_test.go`) and the service's
   op handler path or the `op` pipeline test helper the existing `publish_test.go` uses:
   export A under key K commits (revision 2); export B under K answers `retry_key_reused`, with
   the revision still 2 and the fake notifier call count unchanged; B under a fresh key then
   commits. Then a refused publish (`approval_stale` digest mismatch) leaves its key free: the
   same key later succeeds with a correct digest (D2's `approval_stale` step).
5. `state_conflict` on a stale expected revision and `approval_stale` on a digest mismatch each
   get a test that asserts nothing was written (revision, `policy_current`, fakes untouched).
6. If an owner interface returns an error, the whole transaction must roll back: test with a
   fake returning an error and assert revision unchanged.

**Files**: `internal/governance/api.go`, `publish.go`, `publish_test.go`, `helpers_test.go`
(fakes `fakeAcknowledgements`, `fakeNotifier` in the existing `fakeIntents` style).

**Validation**: `go test ./internal/governance/...`; the tests above are red before the change
(the old code answers `unsupported`) and green after.

### Subtask T025: Export v1 and v2, the stored policy's v2 representation

**Purpose**: Accept version 2 beside version 1 and keep the digest of an unchanged v1 policy
(FR-013a, R1-6, alignment 3 and 4, D9).

**Steps**:

1. Read WP01's `shapes.go` (the decoder shapes): the v1 and v2 export shapes, the stored-policy
   shape that accepts either embedded export, and the exception and directive shapes. Do not
   redefine them in non-owned files; `source.go` should `contract.Decode` against WP01's shapes
   (today it uses `exportShape`; confirm the name WP01 kept or chose).
2. Extend `policyExport` in `source.go` with `Exceptions` and `Directives` members (omit on
   v1). `Compile` must accept `schema_version` 1 and 2, route to the right shape, keep the
   duplicate-role check (`/export/roles/%d/role` format) and the role sort, and set
   `Compiled.Policy` to the canonical form of the version received (a v1 export is stored as v1,
   byte for byte as today).
3. In `digest.go` `policyDigests`, keep the v1 computation exactly: fields
   `{schema_version:1, project, expiry}` plus `role` per role digest and `roles` for the project
   digest. For v2 compute over the canonical form that includes exceptions and directives, with
   `schema_version:2`. The rule is "unchanged v1 policy equals the slice-1 digest": no field
   added to v1 hashing, not even an empty `exceptions` key. Digest scoping for exceptions is T026.
4. Add to `Compiled` (in `api.go`) any fields T026/T027/T028 need (for example `Exceptions`,
   `Directives`); keep `Compiled` consumers (`plan`, `publish`) compiling.
5. Tests in `source_test.go` and `digest_test.go`:
   - a v1 export compiles and its digest equals a digest computed independently in the test
     from the slice-1 canonical form (build the canonical JSON by hand or with a second code
     path, not by calling `policyDigests`), and a literal 64-hex constant pinned from a digest
     taken at 8df45d9f (compute it at WP start by running the existing code on the test export
     before changing anything, then paste it);
   - the same policy published as v2 with no exceptions and no directives either keeps or
     changes the digest as the WP01 contract states: follow WP01's vector;
   - a v2 export with exceptions round-trips: compile, store through `publish`, read back via
     `currentPolicy` in `policies.go` (which unmarshals `record.Policy` into `policyExport`), and
     the exceptions and digest are unchanged;
   - a v1 row written the pre-slice-2 way still reads through `Current`, `Role`, `Roles`, `Expiry`
     in `policies.go` (they unmarshal the embedded policy; make sure the new fields default
     safely).
6. Update `policies.go` readers for the v2 embedded export only as far as needed; `Current`
   keeps returning `core.PolicyView{Digest, Expiry, RoleDigests}`. If a scoped or effective
   digest read is needed by membership (FR-009a), expose it as a new method in `inspect.go`
   (T028), not by widening `Current`'s meaning.

**Files**: `internal/governance/source.go`, `source_test.go`, `digest.go`, `digest_test.go`,
`policies.go`, `policies_test.go`, `api.go`.

**Validation**: `go test ./internal/governance/...`; the pinned slice-1 digest test fails if
anyone changes v1 hashing.

### Subtask T026: Exceptions

**Purpose**: Named, scoped exceptions with `valid_until`, part of the scoped digest, effective at
authorization time (FR-013, R1-14, D8).

**Steps**:

1. Create `exceptions.go`. An exception has a name, a scope (project, role or base, as WP01's
   shape defines), a rule and `valid_until` (a timestamp matching the package's `timestamp`
   pattern). Exceptions arrive in the v2 export (T025) and are stored in the policy record and,
   if WP01 declared the `governance/exceptions` family, mirrored there with key `(scope, name)`.
   Single source of truth: decide in the first commit whether the policy record or the family is
   authoritative for reads, state it in a comment, and never let both be written independently.
2. Implement a pure function `effective(policy, exceptions, scope, now)` returning the effective
   role grants (and anything else WP01's rule vocabulary lets an exception change) and the
   scoped digest for that scope at `now`. An exception with `valid_until <= now` contributes
   nothing. Define "scoped digest" per the contract: the digest over the canonical form of the
   policy as it applies to the scope with its live exceptions, so an exception change is a policy
   change (FR-013) and an expiry changes the digest without a publish.
3. Include exceptions in the published digest so that a v2 publish with a changed exception
   reaches T024's stale-marking path. The digest of the published revision is computed at
   publish time over all exceptions as exported; the effective digest at read time excludes the
   expired ones. State clearly in code comments which digest is which, and name them in the
   result fields as WP01's schemas do.
4. Expose a method membership and messaging gates can call through their own read interfaces
   (declared by them): effective grants and effective digest for (project, role, base, now).
   Take `now` as a parameter (the call's `c.Now`), never `time.Now()`; the package has
   `platform.Clock` on `Service` for the cases without a call.
5. Tests in `exceptions_test.go`: two bases in one role (one named by the exception, one not),
   checked before the exception's expiry (the named base has the extra grant and a different
   effective digest), at the expiry instant (boundary: the exception is expired at
   `valid_until`), and after it (both bases equal again), with no publish between. Use a fake
   clock (`platform.Clock` test double the existing tests use; confirm at WP start). A
   re-acknowledgement scenario is asserted at this seam by comparing the effective digests
   before and after expiry; the acknowledgement itself is membership's.
6. An exception whose scope names an unknown role or project is refused at compile with
   `request_invalid` and a pointer, if WP01's vector requires it; otherwise store as exported.
   Follow WP01.

**Files**: `internal/governance/exceptions.go`, `exceptions_test.go`, plus `source.go`,
`digest.go`, `policies.go` (read paths).

**Validation**: `go test ./internal/governance/...`; the expiry test fails if the effective
digest is cached in the policy record at publish time.

### Subtask T027: Programs (minimal)

**Purpose**: `program.configure` and program-level acknowledgement staleness (FR-011, FR-012
governance side, lead ruling Q3).

**Steps**:

1. Create `programs.go`. Add the operation `program.configure` (POST `/v1/program/configure`,
   operator bearer, keyed, owner `governance`) to `governanceOps()` in `publish.go` using the
   existing `keyed` policy and WP01's request shape for the op (a `programConfigureShape`
   in `shapes.go`; confirm its name). Request carries the program id, member projects and
   directives.
2. Handler: create or replace the program record in `governance/programs` (key program id):
   `projects`, `directives`, `digest`, `revision`. The program digest is computed with
   `digestOf` over the canonical form `{program, projects (sorted), directives}`. A first
   configure is `ok` with revision 1; an identical configure is `unchanged` (copy the
   `project.configure` `CodeOK` / `CodeUnchanged` pattern in `project.go`); a changed one bumps
   the revision.
3. On a changed digest (revision greater than 1), through the same `Acknowledgements` interface
   from T024, mark program-scope acknowledgements `stale` for the program's scope key
   (`program:<id>`, disjoint from `project`, R1-15), in the same transaction. A program change
   must not touch project-scope acknowledgements: test with a program literally named `project`
   (the project key stays `project`, the program key is `program:project`).
4. Member projects must exist (`s.Project(tx, name)`), else `not_found`, matching
   `compileForProject`'s behaviour; confirm with WP01's vectors.
5. Do not build `program.status`: it is membership's (WP06). Export a read, for example
   `Program(tx, id) (ProgramView, bool, error)` (and the view in `api.go`), so membership can
   consume it through its own interface; the view type must live where WP01/WP06 agreed
   (`internal/core` if WP01 added one; if not, STOP and ask which package owns the view).
6. Tests in `programs_test.go`: create, unchanged replay, change (revision 2, fake
   acknowledgement marker called once with the `program:<id>` scope), a missing member project,
   and the `project`-named program isolation case.

**Files**: `internal/governance/programs.go`, `programs_test.go`, `publish.go` (ops list),
`api.go` (interface and view).

**Validation**: `go test ./internal/governance/...`.

### Subtask T028: Inspect, status, workspace mappings

**Purpose**: Read operations FR-010, and the workspace mapping rule FR-003, FR-003a (R1-10, D15).

**Steps**:

1. Create `inspect.go` with two read operations added to `governanceOps()` (unkeyed policy,
   `http.MethodGet`, query decoding as the op framework does for existing GETs; copy the shape
   of an existing GET op in another package at WP start):
   - `governance.inspect` (session in its own scope, or operator): returns the effective scoped
     policy and its digest for the caller's scope. A session's scope comes from the principal
     (`op.Principal.SessionID`/`AgentID`) resolved to its project and role through a small
     `Sessions` read interface declared in `api.go` (membership implements it; faked here). The
     operator names the scope in the query as WP01's shape says. Digest = T026's effective
     digest at `c.Now`. Compare with the published digest in a test: with no exceptions and v1
     the two are equal (FR-010 vectors compare the digest to the published one).
   - `governance.status` (project member or operator): the published revision, the project
     digest, and each session's acknowledgement standing for the project through a membership
     read interface (`Standing(tx, project) ([]SessionStanding, error)`, declared in
     `governance`, faked here). `governance` reports; it never computes standing itself.
2. Both are reads: no retry key, no writes, no `acknowledgement_required` code ever (FR-008:
   display and read operations never return it, and inspect and acknowledge must stay allowed
   for a stale session).
3. Create `mappings.go`. Record an approved mapping keyed by (authenticated base, project,
   workspace reference). Source of the base: the principal's `AgentID`/credential at the call,
   never the request's machine label. Where it is written: from `project.configure` approving a
   workspace (the changed `project.configure` operation, "approve a workspace mapping bound to an
   intent"; FR-003). Extend `configure` in `project.go` for the new action WP01's
   `configureShape` defines (the current actions are `create` and `approve_intent`); keep
   `approve_intent` behaviour intact for the frozen vectors.
4. Mapping approval flow: the operator approves a mapping bound to one intent; governance
   records the mapping (new family or an `approvals` row of `kind: workspace_mapping`, whichever
   WP01 declared) and moves the intent through the existing `Intents` interface
   (`ApproveIntent`-style; if a new intent method is needed it is declared in `api.go` and
   WP06 implements it). The intent moves to `awaiting_acknowledgement`, or `awaiting_approval`
   when the role needs approval per conversation. Another intent or a non-matching state gives
   `state_conflict`; an unknown intent gives `not_found` (copy `approve`'s structure).
5. Lookup interface for membership: `MappedWorkspace(tx, base, project, reference) (mappingID
   string, ok bool, err error)`, exported on `Service`. An empty or omitted reference returns
   `ok=false` without a store read. A different reference, a different project or a different
   base returns `ok=false`, even when the self-declared machine label is identical. The per-intent
   mint approval (`approvals` kind `intent`) stays separate and is not consulted here.
6. Tests in `mappings_test.go`: approve and look up; reuse by the same base, project and
   reference; a different reference misses; the same machine label from a second base misses;
   an omitted reference misses (including when a mapping exists with a reference); a mapping for
   project X does not match project Y. Tests in `inspect_test.go`: inspect for a session scope
   and for the operator, status with a fake `Standing` returning two sessions (one `stale`), and
   both ops unkeyed and read-only (no store write: assert via a read transaction or a record
   count before and after).

**Files**: `internal/governance/inspect.go`, `inspect_test.go`, `mappings.go`, `mappings_test.go`,
`project.go`, `project_test.go`, `api.go`, `publish.go` (ops list).

**Validation**: `go test ./internal/governance/...`.

## Acceptance commands

Run from the lane worktree root:

```
go vet ./...
go test ./...
gofmt -l .
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go test -count=1 -v -run TestSizeGate ./internal/buildgate
go test ./internal/governance/... -count=1
go run ./cmd/hygiene
```

`gofmt -l .` must print nothing. Run `go run ./cmd/hygiene` before every push. The operations
this WP adds are wired into routes by WP09; WP05 does not touch `internal/api`.

## Size budget

`governance`: 588 non-test lines now, gate 1,600, plan expects about 1,188 (+600). Measure with
`TestSizeGate` after each subtask. If the component would pass 1,600, STOP and report to the
orchestrator before passing it. No other component is touched; `cli` is a shared budget and this
WP adds nothing to it.

## Definition of Done

- All five subtasks complete, each recorded with
  `spec-kitty agent tasks mark-status T024 --status done` (and T025 to T028), event-sourced; not a
  checkbox.
- Commits use `spec-kitty agent safe-commit` (or the runbook's commit command) with each path as
  a separate argument; never `git add -A`.
- Republication: revision 2 writes revision and `policy_current`, requests stale marking and one
  notification per affected live session through the fakes in one transaction; a failing owner
  call rolls everything back; XV-27 (same key, other export, `retry_key_reused`, revision and
  notification count unchanged), key free after a refused publish, `state_conflict`,
  `approval_stale` all tested.
- A v1 export keeps the independently pinned slice-1 digest; a v2 export with exceptions reads
  back unchanged from the stored policy record.
- Exceptions expire without a publish (two bases, one role, across the expiry).
- `program.configure` works and a program change requests only program-scope staleness.
- `governance.inspect`, `governance.status` exist and are read-only.
- Mappings match only (authenticated base, project, reference); omitted reference never matches.
- No edit outside the owned files; `shapes.go` and `shapes_test.go` untouched.
- `go vet ./...`, `go test ./...`, `gofmt -l .`, offline validate, the size gate, and
  `go run ./cmd/hygiene` pass; governance is at or under 1,600.
- Public-repo hygiene: placeholders only (`bus.example.test`, `example` project and role names),
  no secrets, tokens, tailnet names or IPs in code, tests or comments.

## Risks

| Risk | Handling |
|---|---|
| A decoder shape, family key layout, view type or code constant this WP needs is missing from WP01 | STOP and ask the orchestrator; do not edit `shapes.go` or add a stub elsewhere. |
| v1 digest drifts when v2 fields are added | Pin the independently computed slice-1 digest first, before any change to `digest.go`. |
| Exceptions cached in the stored policy hide an expiry | Effective digest computed at read time from `now`; test across the expiry with no publish. |
| Three-owner transaction partially applied | Owner calls take the call's `*storage.Tx`; test the failing-fake rollback. |
| Mapping keyed by the machine label by accident | The base comes from the principal only; test a second base with the same label. |
| Importing `membership` or `messaging` to "make the test easy" | Forbidden (P3); interfaces declared here, faked here, wired by WP09. |
| Governance near its 1,600 gate | Measure after each subtask; stop and report before passing. |

## Reviewer Guidance

The Claude Sonnet per-WP reviewer checks:

1. Only files in `owned_files` changed; `shapes.go` and `shapes_test.go` untouched; no stub file in
   another package.
2. The tests need only WP01 and fakes: `go list -deps ./internal/governance` shows no
   `internal/membership`, `internal/messaging` or `internal/api` import beyond what exists
   today (`internal/api/op`).
3. Republication happens in one transaction through owner interfaces; no direct write to
   membership or messaging families; rollback tested.
4. XV-27 and R1-17: key reuse and the free key after a refusal are proven by tests that fail
   against the old code.
5. The pinned slice-1 digest was computed independently of `policyDigests`.
6. Exceptions: effective values computed from the supplied `now`, expiry boundary tested, no
   `time.Now()` in production code.
7. Mapping lookup uses the authenticated base; omitted reference never matches; per-intent mint
   approval is separate (R1-10, D15).
8. Inspect and status never return `acknowledgement_required` and write nothing.
9. Program changes touch only `program:<id>` scope; `program.status` is not built here.
10. Size: governance at or under 1,600; hygiene clean; acceptance commands pass.
