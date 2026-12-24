---
work_package_id: WP01
title: Service kind and the autostart unit
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-004
- NFR-001
planning_base_branch: feat/seat-autostart
merge_target_branch: feat/seat-autostart
branch_strategy: Planning artifacts for this mission were generated on feat/seat-autostart. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-autostart unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-autostart-01MAK5TT
base_commit: 6499ad1efb042ca4dd40adfb301531a8e1ef1380
created_at: '2026-12-24T04:59:53.550967+00:00'
subtasks:
- T001
- T002
- T003
- T004
phase: Phase 1 — Foundations
history:
- at: '2026-12-24T05:30:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/service/
create_intent:
- internal/service/autostart.go
- internal/service/autostart_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/service/**
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP01 – Service kind and the autostart unit

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (build model Fable 5.2; the reviewer is a different Claude model)

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## ⚠️ IMPORTANT: Review Feedback

- **Has review feedback?**: Check the `review_ref` field in the event log (via `spec-kitty agent tasks status`).
- **You must address all feedback** before your work is complete.
- **Report progress** with `spec-kitty agent tasks add-history WP01 --note "..."`.

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `<div>`, `<script>`. Use language identifiers in code blocks.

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

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Done when:

- [ ] `internal/service` has a closed `Kind` and renders, records, registers and removes an autostart unit on systemd and launchd, refusing Windows.
- [ ] Every controller output is byte-for-byte unchanged (ratchet).
- [ ] `entry-autostart-unit`'s five cases pass through `TestAutostartUnitRendering` (the vector itself is enabled in WP05).
- [ ] Added non-test Go lines ≤ 216 (180 + 20%), or the overrun is recorded.

## Context & Constraints

- Read the mission inputs first: `spec.md`, `plan.md` (AD-1..AD-6 and the post-plan review section), `research.md` (R-1..R-9), `data-model.md`, `quickstart.md`, `contracts/README.md`.
- Frozen contracts are authoritative: `docs/design/slice-6-contracts/surfaces.md` (autostart section and AD-6 table), `docs/design/slice-6-contracts/vectors/seat-entry.json`, `docs/design/slice-6-contracts/schemas/cli/autostart.*.schema.json`, `docs/design/slice-6-contracts/schemas/local/service-unit.schema.json`. Background only: `kitty-specs/seat-entry-point-01MACZKV/plan.md` AD-6/AD-7 and `tasks/WP08-autostart.md` (that mission's deferred package; its file allocations do not apply here).
- Go 1.27.4, standard library only. No new dependency, package-level framework or host script. No store format change (C-001).
- Keep credentials and bearer values out of output, logs and test fixtures; use scratch fixtures and generic origins (`bus.example.test`). Public-repo hygiene applies: no host names, home paths or IPs in committed files.
- If the frozen contracts and `main` disagree in a way that changes operator behaviour, stop and report to the lead (C-007); do not change a frozen vector or schema outside WP05's D125 row.
- Gate runs are CI-faithful (the CI toolchain and recipe) and run at `nice -n 19` on the shared host. Push the lane branch at the end of the WP (storm rule).

## Branch Strategy

- Planning base: `feat/seat-autostart` (mission branch `kitty/mission-seat-autostart-01MAK5TT`).
- Merge target: `feat/seat-autostart`, then one PR into `main` opened by the mission worker; the lead merges.
- Execution worktrees are allocated per computed lane from `lanes.json`. Do not choose a branch base or create a competing worktree.

```bash
spec-kitty agent action implement WP01 --agent claude --mission seat-autostart-01MAK5TT
```

## Subtasks & Detailed Guidance

### Subtask T001 – Add the closed service Kind to units, names and records

**Steps**

1. Read `internal/service/unit.go`, `name.go`, `record.go`, `render.go`, `manager.go` and the frozen `local/service-unit.schema.json` (kind, argv, environment, name pattern, manager enum).
2. Add `Kind` (`controller` | `autostart`) with a closed parser; unknown kinds are rejected. Extend `Unit` with `Kind`, `Argv` and `Environment` (autostart only) and `Record` with the same optional members.
3. Add the autostart name `<prefix>autostart-<Sha12(profile)>` where the profile key is the pair of configuration and state homes. Controller `UnitName` output must not change.
4. Records: accept absent or `"controller"` kind as controller; accept `argv`/`environment` only with `kind: "autostart"`; a controller record carrying them stays `record_corrupt` (AD-1). Extend `recordName`/`valid` for the autostart pattern.

**Files**

- `internal/service/unit.go`
- `internal/service/name.go`
- `internal/service/record.go`

**Validation**

- [ ] TestAutostartKindControllerRatchet: controller names, rendered units, records and `SameCommand` are byte-for-byte unchanged; an unknown kind and a controller record with argv are refused.

### Subtask T002 – Keep controller listing blind to autostart records

**Steps**

1. `List`, `RegisteredBusRoots` and `Lookup` validate each record first (corrupt ones still reported) and then skip `kind: autostart`.
2. Add the autostart lookup the enable/disable path needs (by profile name).

**Files**

- `internal/service/record.go`

**Validation**

- [ ] One subcase in the ratchet test: a directory holding a controller and an autostart record lists exactly the controller.

### Subtask T003 – Render the systemd and launchd autostart units

**Steps**

1. systemd user unit: `Type=oneshot`, `RemainAfterExit=yes`, `KillMode=process`, `After=network-online.target`, `WantedBy=default.target`; `ExecStart` is `<exe> autostart run` with `Environment=XDG_CONFIG_HOME=…` and `XDG_STATE_HOME=…`; no `--root`.
2. launchd agent: `RunAtLoad` true, `AbandonProcessGroup` true, no `KeepAlive`; `ProgramArguments` and `EnvironmentVariables` select the same profile.
3. Windows (task scheduler) has no autostart rendering: the kind is refused for that manager with `unsupported` naming agent-bus#254.
4. Keep the controller templates untouched; branch on kind at the top of `Render`.

**Files**

- `internal/service/render.go`
- `internal/service/systemd.go`
- `internal/service/launchd.go`

**Validation**

- [ ] Rendering goldens for both managers (inside TestAutostartUnitRendering).

### Subtask T004 – Enable and disable the autostart unit through the managers

**Steps**

1. Add service-level `EnableAutostart`/`DisableAutostart` (names are planned, not existing) that use the existing `Manager` interface: write the unit file and record, register with the user manager, and return `unchanged` when the same unit is already registered.
2. Linux: check `Linger()` before writing anything; when off, refuse `service_unavailable` with data `{manager:"systemd", reason:"linger"}` and the `loginctl enable-linger <user>` remedy.
3. Disable removes only the unit file, its registration and its record. It never signals any process. Windows: both refuse `unsupported` (#254) before touching any file.
4. `SameCommand` becomes kind-aware so an autostart unit is compared on its own argv and environment.

**Files**

- `internal/service/manager.go`
- `internal/service/systemd.go`
- `internal/service/launchd.go`
- `internal/service/autostart.go`

**Validation**

- [ ] Quickstart rows 1–5 owner: TestAutostartUnitRendering with named cases `systemd`, `launchd`, `linger`, `windows`, `controller` (the five cases of vector `entry-autostart-unit`; the harness selects them through `AGENT_BUS_SEAT_CASES`, see `internal/contracttest/run/seat_entry.go`).


## Test Strategy

- Owner tests: `TestAutostartKindControllerRatchet` (FR-004) and `TestAutostartUnitRendering` (FR-001..FR-003) in `internal/service`. Each test names the risk it guards.
- Use the package's existing fake managers and record fixtures; no real `systemctl`/`launchctl` calls in unit tests.
- Run `go test -count=1 ./internal/service/...` and the existing controller service tests in `internal/install`.

## Definition of Done

- [ ] Subtasks T001–T004 implemented with their validation.
- [ ] Controller ratchet green; existing `internal/service` and `internal/install` tests unchanged and green.
- [ ] No edits outside `internal/service/**`.
- [ ] Size recorded in the hand-in.

## Risks

- A record-reader change could make controller records unreadable on upgrade (data loss of the controller registration): the ratchet and the corrupt-record control guard it.
- A wrong `KillMode` or missing `AbandonProcessGroup` kills seats when the one-shot exits; goldens pin the text, WP05's native evidence proves the behaviour.

## Reviewer Guidance

- Verify the controller ratchet compares real golden outputs, not regenerated ones.
- Check that `argv`/`environment` are refused on controller records and that listing still reports corrupt records.
- Check Windows refuses before any file write.

Delivery posture for this reviewer brief (quoted verbatim, rule 5):

**Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
Project charters may tighten or relax this; say so explicitly.
