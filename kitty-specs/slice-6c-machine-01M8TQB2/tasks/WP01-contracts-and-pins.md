---
work_package_id: WP01
title: Contracts and pins
dependencies: []
requirement_refs:
- FR-014
- FR-015
- NFR-002
- C-001
- C-002
- C-004
- C-005
- C-006
planning_base_branch: feat/slice-6c-machine
merge_target_branch: feat/slice-6c-machine
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6c-machine. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6c-machine unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6c-machine-01M8TQB2
base_commit: 8372c542d54fe853fec33ca90609f6a6fca4cf7c
created_at: '2026-12-02T08:30:46.119135+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/slice-6-contracts/schemas/cli/install.register.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/install.remove.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/install.repair.response.schema.json
- docs/design/slice-6-contracts/schemas/local/journal-closed.schema.json
- docs/design/slice-6-contracts/vectors/install-register.json
- docs/design/slice-6-contracts/vectors/install-machine.json
- docs/design/slice-6-contracts/vectors/install-remove.json
- docs/design/slice-6-contracts/vectors/install-repair.json
- docs/design/slice-6-contracts/vectors/install-recovery.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-6-contracts/schemas/cli/controller.start.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/controller.stop.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/install.register.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/install.plan.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/install.apply.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/install.remove.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/install.repair.response.schema.json
- docs/design/slice-6-contracts/schemas/cli/install.status.response.schema.json
- docs/design/slice-6-contracts/schemas/local/service-unit.schema.json
- docs/design/slice-6-contracts/schemas/local/update-journal.schema.json
- docs/design/slice-6-contracts/schemas/local/journal-closed.schema.json
- docs/design/slice-6-contracts/schemas/vector.schema.json
- docs/design/slice-6-contracts/vectors/install-register.json
- docs/design/slice-6-contracts/vectors/install-machine.json
- docs/design/slice-6-contracts/vectors/install-service.json
- docs/design/slice-6-contracts/vectors/install-remove.json
- docs/design/slice-6-contracts/vectors/install-repair.json
- docs/design/slice-6-contracts/vectors/install-recovery.json
- docs/design/slice-6-contracts/surfaces.md
- docs/design/slice-6-contracts/contract-tests.md
- docs/design/contract-standard.md
- docs/design/slice-1-contracts/catalogue.json
- docs/design/slice-1-contracts/coverage-delegation.json
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- docs/design/slice-1-contracts/freeze.md
- internal/contract/codes.go
- internal/contract/codes_test.go
- internal/contract/catalogue.go
- internal/contract/catalogue_test.go
- internal/schemacheck/check_test.go
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
role: implementer
tags: []
tracker_refs: []
---

# WP01: Contracts and pins

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package’s `task_type` and `authoritative_surface`.

---

## Read first

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md),
[data-model.md](../data-model.md) and [quickstart.md](../quickstart.md).
The lead’s 07:08Z rulings and approved CR-1 govern the reuse, removal and repair details.
The implementation steps below include the requirements and evidence for this package.

## Standing rules (binding for this WP)

- Set `GOTOOLCHAIN=go1.27.4` for every Go command.
- Run `gofmt -w` on every edited Go file. Require empty output from `gofmt -l .` before push.
- Never print the process environment in a command, test, log or CI output. Inspect only the
  named variable needed and avoid echoing its value. Treat raw manager output as sensitive.
- Use repo-qualified issue references in commit text, for example `kentonium3/agent-bus#21`.
  Never use a bare `#N` reference.
- Use temporary roots and the existing test-only unit prefix and allocation marker. Keep
  native manager activity in the existing guarded CI harness. Wait for background jobs by PID.
- WP01 owns the shared contract files, frozen vector IDs, freeze table and pin. WP03 owns
  shared journal types and its writer. WP08's T035 is the sanctioned out-of-map exception for
  writing the measured D62 row and regenerating the freeze pin after WP01 and WP02–07 are integrated.
  Route other contract changes to the owning WP.
- C-004 lean rule. Implement the smallest complete behavior for normal use, security,
  secret protection and data preservation. Use a documented limit, clear refusal or follow-up
  for rare corners. Reuse the existing install package and production dependencies.
- Keep endpoint move deferred to slice 7. G5 covers unreadable closed history and PM-9 only.
- Apply the binding two-round review cap and record the relaxed cross-vendor rule in PR bodies.

## Objective

Define the Slice 6c contracts, expected CLI behavior and pins before runtime implementation.

## Context

WP02–WP07 consume the response/record and harness contracts. WP08 writes and pins the measured D62
row with Windows ACL evidence after their integration. Static validation is the first gate.

**Dependencies**: None
**Requirement refs**: FR-014, FR-015, NFR-002, C-001, C-002, C-004, C-005, C-006

**Owned files** are listed in full as literal repo-relative paths in the frontmatter.

New paths are identified by `create_intent` above. Keep this package’s changes inside the
owned paths and route cross-package findings to the file owner.

### Subtask T001: Freeze registration and machine response branches

FR-015, NFR-002, C-005. Start with the schemas. Reuse common path/type definitions and envelope
references. A new response branch must be disjoint from legacy branches, including on approval failures
and machine staging/compensation failures. Validate native paths consumed by the operating system,
leaving absolute contract paths for IDs and reporting.

Paths below are relative to `docs/design/slice-6-contracts/` unless prefixed by their repository
directory. Response files use the existing Draft 2020-12 convention
`schemas/cli/OP.response.schema.json`, ID `urn:agent-bus:contract:cli.OP.response:1`, and inherit the
slice-1 envelope. Objects below are closed with all shown fields required unless marked optional. `path`
is common `abs_path` for identifiers and reporting, `native` is `native_abs_path` for OS-consumed
fields, `sha` is common `sha256`, and commands are non-empty shell-quoted strings. Arrays serialize as
arrays even when empty. Standard code/message/status/exit are inherited.

**`schemas/local/service-unit.schema.json`**

Keep version 1 and the same required members. Extend `manager` with `none`. For `none` require
`file:null` and `content_sha256:null`; `exec:native` still identifies the install's current executable.
For real managers keep both fields non-null with their existing native/sha definitions. Refactor shared
manager references in controller start/stop and the scoped plan controller to use a real-manager
definition, retaining their old validation.

**`install.register`**

`ok` or `unchanged` with `{registration:service-unit}`. `usage_invalid`, `root_not_found` (standard
scope), `state_conflict`, `busy`, `unsafe_location`, `update_incomplete`, `internal_error`; use the
existing pending and unsafe-install-root data for the corresponding codes, otherwise null.

**`install.plan`**

Extend the existing binary plan with optional `suites`, present and nonempty when the registry is
nonempty. No `controller` on this branch, `scope:{kind:"binary",bus_root:null}`, `store:null`,
`steps:["stage","stop","switch","check","start"]`. `suite = {bus_root:path, unit:unit-name,
manager:registration-manager, state:"running"|"stopped",
store:{format:positive-integer,hat:slug,bus_origin:origin},
store_action:null|{kind:"migrate"|"restore",command:string}}`. `none` implies stopped on a successful
preview. Keep the release, from, target_format, digest and choice fields. Empty registry uses the
existing binary wire form and digest. A rooted preview keeps the scoped choice and offers the machine
choice first when available. If a different suite blocks that choice, the scoped choice is numbered 1.
Add the foreign and unreadable-status `busy` data branches below. Apply the existing release-version
floor before offering a machine choice. Where restore has no compatible snapshot, allow
`downgrade_refused` with `{floor:positive-integer,bus_root:path,reason:"no_compatible_snapshot"}`.

**`install.apply`**

Keep existing 6a/6b alternatives. Add success `ok` with `{suites:[suite_result,...]}` for a nonempty
machine plan, and keep same-release `unchanged` (no service effects). `suite_result = {bus_root:path,
unit:unit-name, stop:"not_needed"|"graceful"|"forced"|"unverified"|"not_attempted",
restart:"not_needed"|"ready"|"unverified"|"not_attempted", command:null|string}`. Require a command for
unverified stop/restart entries and null for the other outcomes. For `service_unverified` add a disjoint
branch extending the existing first-failed-unit `unverified` data with required `suites`; reuse its
short and long recovery-command branches. Include `suites` on machine terminal staging/compensation
failures (`staging_failed`, `staging_io_failed`, `source_unreachable`, `post_switch_check_failed`,
`previous_release_incomplete`, `rollback_unverified`), inheriting existing required reason/evidence
fields. Keep the legacy null, scoped-controller and resume forms. Approval required/stale uses the
widened plan. For store drift after machine stops and before pointer publication, an additional stale
branch is `{plan,choices,suites:[suite_result,...]}`. When a current preview is itself blocked, use
`plan:null,choices:[]` and the standard replan guidance. Add the foreign `busy` and missing-snapshot
downgrade alternatives from the plan. On machine `source_unreachable` with suite results, retain
optional `reason:"insecure_redirect"`; on machine `staging_io_failed`, retain required nonempty
`reason`.

The foreign `busy` alternative is `{reason:"controller_running",bus_root:path,instruction:"Stop the
controller for data.bus_root where it was started, then retry."}` and carries the standard positive
retry hint. The 6b lock and status-unreadable shapes remain. If a machine stop fails after effects
begin, the terminal decision uses the first failed stop and captures every restart outcome. Keep old
per-suite service outcomes as accepted alternatives throughout.

Preserve the unreadable-status alternative with reason `status_unreadable`, the selected `bus_root` and
instruction “Restore operator status access for data.bus_root, then retry.” Keep the locked-store
refusal shape.

### Subtask T002: Freeze removal, repair, status and journal shapes

FR-015. Keep approved plans, applied responses, pending responses and partial progress separately
discriminated. Apply the table below to the new response and record schemas. Preserve old scoped and/or
rootless forms for all unchanged behavior.

**`install.remove`**

`ok` preview, and `approval_required`/`approval_stale`, use `{plan,choices:[choice]}`. Plan is
`{operation:"install.remove",install_root:path,scope:{kind:"suite"|"install",bus_root:path|null},suites:[remove_suite,...],remove:[target,...],keep:[target,...],digest:sha}`.
Suite scope requires its root and exactly one suite. Install scope requires null bus root and zero or
more suites. `remove_suite = {registration:service-unit,state:"running"|"stopped"}`. `target =
{kind:target-kind,path:path,content_sha256?:sha}`. Require the digest for each `provider_wake` or
`provider_skill` file selected for deletion, including its journal target steps and applied results.
Omit it for directories, keep entries and all other kinds. Target kinds are `unit, registration,
provider_wake, provider_skill, pointer, release, journal, installer, install_metadata, install_root,
bus_root, store, credential, endpoint, client_config`. Put only the first ten kinds in remove, and only
preserved types or shared install assets in keep. `choice =
{number:1,approver:"operator",scope,digest:sha,command:string}`. Applied `ok` is the disjoint
`{operation_id,removed:[target,...],kept:[target,...]}`. Whole removal against an already absent install
root returns `unchanged` with null data. `update_incomplete` uses the scoped or whole pending data below
while a journal exists. Also allow `busy` (generic or foreign), `unsafe_location`
(`{role:"install_root"|"remove_target",path,instruction?:string}`), `state_conflict` (null),
`root_not_found` (standard scope), `usage_invalid`, `internal_error`. The Windows installed-image
refusal uses `role:"remove_target"` and an instruction to run the approved arguments from another copy.

**`install.repair`**

`ok` for changes or `unchanged` for empty lists, both
`{permissions:[{path,role}],pruned:[{path,kind:"release"|"journal"|"installer"}]}`. `role` is
`install_root|credential_store`. If permission changes were made and `current` disagrees with
`install-pointer.json`, return code and status `ok` with the accumulated `permissions` and
`pruned:[]`. In the repair schema allow optional `data.prune_skipped_reason` on `ok` with a
nonempty `permissions` list and empty `pruned` list. Its value is
“Pruning skipped because current disagrees with install-pointer.json. Run agent-bus install status for the same install root.”
The shared `ok` envelope requires null `next_step` and uses a closed warning catalogue.
`protected_path_unsafe` requires
`{path,role,permissions:[{path,role}]}` with accumulated changes, including an empty array when none
occurred. Pruning has yet to begin. Other allowed codes are `busy`, `usage_invalid`, `internal_error`
(null data).

**`schemas/local/update-journal.schema.json`**

Add `operation:"install.remove"` and select the remove digest input (same plan fields without `digest`).
Forbid migration on remove. Reuse `approved`. Machine service steps add required `bus_root:path` on
`controller_stopping/stopped/starting/started`, forbidden on old scoped steps. One unkeyed `finalizing`
records the primary decision. Machine steps forbid store migration/restoration. Remove step pairs are
`controller_stopping/controller_stopped`, `unit_removing/unit_removed`,
`registration_removing/registration_removed`, `asset_removing/asset_removed`. All require
`target:target`. Controller, unit and registration steps also require `bus_root`. Intent outcome is
`pending`, completion is `ok` or `absent`, with legacy stop outcomes for controller steps. Scoped
removal records the original resume command and closes with `ok`. Whole removal uses the same in-root
writer with `resume:null` and retires its journal during deletion. Its own journal, lock and root are
deleted at the end of the target loop using observed absence for replay. Extend the journal and pending
effects enum with `unit,registration,provider_assets,releases,journals,installer` (reuse `pointer` and
`controller`), unique and ordered by effect.

**`schemas/local/journal-closed.schema.json`**

ID `urn:agent-bus:contract:local.journal-closed:1`, closed object
`{schema_version:1,operation_id,closed_at:time}` in `journal/<operation>.closed`. Operation ID must
agree with basename.

**`install.status`**

For removal, extend `update_incomplete` data with `operation:"install.remove"`,
`scope:"suite"|"install"` and `removed:[target,...]`, alongside `operation_id` and `effects`. Scoped
removal retains the required `resume` object and original command. Whole removal reports observed
effects while its journal exists and omits `resume` and the next-step command. Preserve the existing
release and Linux linger fields in status. Verify and other operations blocked by whole removal use
their existing generic `busy` branch.

Add schema controls that reject none on a real-manager-only command, malformed command nullability,
missing provider digest, missing or inappropriate resume fields, and cross-branch machine and scoped
step shapes. Reuse existing schema-check and contract gates.

### Subtask T003: Update the catalogue and shared documentation

FR-015, FR-014, C-005, C-006. Keep the new code in the slice-1 runtime catalogue exactly once and
delegate vector evidence to slice 6. Use the wording and record below. Align the constant, required-code
check and envelope enum/condition, with existing contract and schema tests covering generated and
embedded agreement.

**Catalogue.** In `docs/design/contract-standard.md`, describe `protected_path_unsafe` as an install
root tree or credential store path that lacks owner-only protection. Apply that scope in all catalogue
text for the code. Add the code to the embedded `docs/design/slice-1-contracts/catalogue.json`, its
envelope enum/conditional and `coverage-delegation.json` with owner `slice-6-contracts`. Add the
constant and required-code check in `internal/contract/{codes,catalogue}.go`. Row values are `refused`,
exit 2, `http:null`, `retry:false`, `owner:"install"`, message “A path in the install root tree or
credential store lacks owner-only protection.”, next step “Repair ownership and owner-only permissions
of data.path, then re-run.” Reuse `previous_release_incomplete` for PM-9. The slice-6 catalogue stays
empty.

Update the named public surfaces from the following text. Include the Windows audit checklist and
nonstrict rename limit. WP08 records the actual checked paths in its CI evidence and the DACL result
in D62. Keep ordinary-user acceptance manual.

Describe register using unit records and none-to-managed promotion, machine preview with separate store
work, one switch with owned service restarts and readiness, approved suite and whole removal preserving
all bus data, outside-copy Windows execution, scoped status resume versus whole rerun and cleanup
approval, and repair of the install root tree and credential store before can-prune checks. Preserve the
two pointer releases, newest 20 closes, older pointer-linked journal, executing installer and open
dependencies.

**Install and interrupted/replayed apply**

Install root, install.lock, releases dir, staging/published/failed dirs and manifest/binary, pointer and
pointer temp junctions, pointer record, journal dir/entries/closed markers, installer dir/hash copy/temp
and their executable. Check representative owner-only atomic replacement temps at the platform seam
while open.

**Controller configure and install configure**

Configured bus root, store lock and store.db, endpoint.json, trust-root.crt, tls-server.crt,
tls-server.private, operator.bearer, client config directory/client.json/bearers.json and bearer lock,
configured wake file and its private parent directories and write temps. Exercise a real bearer
provisioning write.

**Start and stop**

Test allocation marker, units dir, unit JSON, Task Scheduler XML copy, controller.run and
controller.stop files while present during graceful stop, plus counters carry if published by the
stopped controller. Audit installer-owned service log directory/file where present (launchd); OS-owned
logs and the scheduler's internal files use native manager policy.

**Remove and repair**

In-root removal journals while present, repaired install-root and credential-store security descriptors,
surviving bus data, credentials and endpoint. Reparse/foreign-owner failures are negative controls.
Preview whole removal from the installed Windows image, verify that approved execution from that image
refuses before effects with outside-copy guidance, then run the same approved arguments from the test
binary outside the root and verify the installed image and root are gone.

Strict install writes require write-through MoveFileEx. Nonstrict Root.Rename fallback flushes the
replaced file and attempts a directory flush; filesystem rejection of the directory flush remains an
accepted limit. Retain the shared-open fallback.

### Subtask T004: Pin the vectors and close the harness argument schema

FR-015, NFR-002. Add the vector expectations described below before the production WPs. Work with WP07
on typed, closed harness arguments in schemas/vector.schema.json for named suites, install inspections
and partial install/repair fixtures. Add only arguments exercised by the vectors. Guard real-manager
dependent steps with existing service:ci-only and test allocation rules.

`[real]` uses `AGENT_BUS_SERVICE_SMOKE=1`, the allocation marker and the existing `service:ci-only`
annotations on dependent steps. All other cases run locally on all three OSes. Windows ACL coverage is a
direct CI test rather than a host-specific JSON fixture.

**`vectors/install-register.json`**

`in6c-register-none` (durable record, replay, next preview and intact data); `in6c-register-promote`
[real] (none → managed, register replay preserves managed ownership).

**`vectors/install-machine.json`**

`in6c-machine-three-suites` [real] (two running owned and one none; add an inactive managed unit in the
fixture, keep it inactive and assert no start journal entry for its root; one switch and two fresh ready
runs); `in6c-machine-store-actions` (format-2 → format-3 migration preview; format-3 → format-2 with an
eligible release version and a compatible snapshot, apply and run the emitted restore preview; a
lower-version control with the compatible snapshot refuses during plan; apply performs neither store
operation); `in6c-machine-foreign` (direct controller, both plan and apply recheck refuse, no writes);
`in6c-machine-stale` (changed registry); `in6c-machine-resume` [real] (interrupt at the post-stop binary
probe, use status command); `in6c-machine-unready` [real] (first readiness unconfirmed, continue
finalizing, release stays applied).

**`vectors/install-service.json`**

`in-apply-binary-unit-active` [real], D61 delta in T005. Regression controls `in-plan-live`,
`in-apply-service-restart`, `in-apply-service-stale-store`, `in-rollback-service-restart` [real].

**`vectors/install-remove.json`**

`in6c-remove-suite-resume` [real] (unit effect, status, original command, other suites and data intact);
`in6c-remove-install-rerun` (approved rerun against partial in-root state removes the remaining provider
assets, pointer, releases and journals, then the lock and root; repeat against an absent root and verify
`unchanged`, intact bus data and zero install residue; WP05 Go fault tests exercise fresh approval after
journal deletion); `in6c-remove-stale` (replace a provider file at the same path and show the
replacement survives both a fresh apply with stale approval and partial replay); `in6c-remove-overlap`
(protected data beneath deletion target); `in6c-remove-foreign` (manual controller and no deletion).

**`vectors/install-repair.json`**

`in6c-repair-prune` (install root and credential store roles, with an outside release source fixture
left untouched; age the apply journal named by `install-pointer.json.operation_id` past 20 newer closes
while `previous` exists; prune an unrelated older journal, preserve open dependencies, finish the open
scoped removal without changing the pointer, then preview and run requested rollback);
`in6c-repair-unsafe` (repair the first path, refuse on the next, report the first change and verify
pruning has yet to begin).

**`vectors/install-recovery.json`**

`in6c-status-closed-unreadable` (confirmed closed history and open command);
`in6c-apply-damaged-previous` (valid refusal, terminal journal, actually apply a separately pinned
forward release); `in6c-apply-intact-previous` (same failed check, verified compensation).

Add all new IDs to the sorted frozen ID group and update contract-tests.md. Keep all existing IDs. For
D61 keep the old ID and change only its approved expectation and related evidence. All unrelated vectors
retain their contract expectations.

### Subtask T005: Append and verify freeze rows

FR-015, C-002, C-005. Append the next two rows after the currently inspected freeze tip, advancing
labels if the tip advanced. D60 records the lead's 07:08Z G3 amendment. D61 records lead-approved CR-1.
These rows are the initial freeze, with D62 measured only after implementation.

**D60**

Freeze the slice-6c register, remove and repair responses, machine plan/apply/status extensions,
manager-none registration, removal journal steps and closed-history markers. Amend G3 per the 07:08Z
ruling. Scoped removal is journalled and resumable from status. Whole-install removal is completable by
re-running the plan, with the install root removed last. Add CLI-only `protected_path_unsafe` for the
install root tree and credential store and delegate coverage to slice 6.

Slice-6 schemas and surfaces, contract standard, slice-1 catalogue, envelope and coverage delegation

G1–G7, D6-L-11 and D6-L-15 as applied to updates and scoped removal. Pin the new vector IDs, including
the whole-install rerun case.

**D61**

CR-1 (lead approved). Supersede D57’s `restart_required` outcome for rootless apply with a running owned
unit. Apply stops the running owned controllers, switches once, restarts them and checks readiness.
Scoped D57 outcomes and the empty-registry wire form stay pinned.

Slice-6 surfaces and `vectors/install-service.json`, retain vector ID `in-apply-binary-unit-active`.

G2. Zero-based step 7 expects machine suites and stop/start steps. Step 8 expects `ok` with a ready
suite result. Assert one switch, a fresh ready run and a closed journal. A rooted preview offers the
same machine approval where available, or just the scoped choice when blocked.

Regenerate the freeze row pin for these two rows and recheck without update. WP01 owns freeze.md,
the row pin and all shared contract files. WP08 directly appends the measured D62 row and regenerates
and verifies the pin in T035 under the sanctioned out-of-map exception.

## Exact vector ids

The contract vector list and exact assertions are in T004 above.

## Definition of Done

Both contract packages validate statically, all contract/schema/gate tests pass and D60/D61 and vector
IDs are pinned.

Record evidence for each subtask through the workflow’s event-sourced completion action.
Include command results and any expected integration red by vector ID and failing surface.

## Acceptance commands

Run from the repository root in the package’s assigned lane.

```bash
export GOTOOLCHAIN=go1.27.4
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-6-contracts
go test ./internal/contract ./internal/schemacheck ./internal/contracttest/gates
go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows
go test ./internal/contracttest/gates -run 'TestFreezeRows$'
gofmt -l .
```

These are the contract-first checks. Runtime expectations stay visible until the owners
land their seams. WP07 runs the current real binary early and WP08 runs the CI matrix.

## Size

5 subtasks. Plan estimate: 5 net production Go lines. 5 contract lines. Schemas, documentation, tests and pins are outside the production estimate.

## Risks

- A widened schema can accidentally accept an old scoped record as a machine record. Use branch negatives plus existing vectors.
- A generated pin can mask contract churn. Review D60/D61 and unchanged vector IDs before accepting evidence.

## Reviewer Guidance

Compare all new schema alternatives with the unchanged legacy inputs and isolate the D61 delta. Confirm
code delegation, known native paths, and exact frozen-ID and freeze-row pins.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6c-machine-01M8TQB2`.
They consolidate into `feat/slice-6c-machine`, which lands on `main` by one PR.
Execution worktrees are allocated per computed lane from `lanes.json`. Use the lane
provided by the workflow and preserve its ancestry.

Implementation command:

```bash
spec-kitty agent action implement WP01 --agent <name> --mission slice-6c-machine-01M8TQB2
```
