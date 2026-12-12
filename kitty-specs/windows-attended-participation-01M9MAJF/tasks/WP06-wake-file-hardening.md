---
work_package_id: WP06
title: Wake file hardening with Windows ACL rows E1 (IC-05)
dependencies:
- WP05
requirement_refs:
- FR-006
planning_base_branch: feat/windows-attended-participation
merge_target_branch: feat/windows-attended-participation
branch_strategy: Planning artifacts for this mission were generated on feat/windows-attended-participation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/windows-attended-participation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-attended-participation-01M9MAJF
base_commit: c153c48d66e471b2f2607c316b09328511436f47
created_at: '2026-12-12T07:27:33.973725+00:00'
subtasks:
- T030
- T031
- T032
- T033
- T034
phase: Phase 3 - Launch
history:
- at: '2026-12-12T05:40:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/wakeconfig.go
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- internal/install/wakeconfig.go
- internal/install/wakeconfig_test.go
- internal/e2e/install_acl_windows_test.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP06 – Wake file hardening with Windows ACL rows E1 (IC-05)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP06 --note "..."` (stored in the status event log).

---

## Review Feedback

*[If this WP was returned from review, the reviewer feedback reference appears in the status event log.]*

---

## Markdown Formatting

Wrap HTML/XML tags in backticks: `` `<div>` ``, `` `<script>` ``
Use language identifiers in code blocks: ````go`,````bash`

---

## Delivery posture (quoted verbatim; you write tests in this WP, so it applies to you)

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

The project charter (`.kittify/charter/charter.md`) tightens this posture (contracts first under P2, black-box vectors) and does not relax it.

## Objectives & Success Criteria

Make the wake configuration's protection failures actionable and safe, for both `install configure --wake-config` and `launch print` (they share `prepareWake` and `publish`). Creation is already owner-only on Windows (R-04); this WP fixes the read refusal, the parent check and the "busy" mapping.

Done when:
- A permissive or reparse-point wake file is refused with `unsafe_location`, `data` `{"role": "wake_config", "path": <F>}`, instead of a bare `state_conflict`.
- On Windows only, an existing immediate parent that fails `platform.CheckOwnerOnly` is refused with `unsafe_location` and `path` set to the parent (F-03).
- A **replacing** publication uses `platform.WriteAtomicStrict`; its sharing or access refusal maps to `busy` with `retry_after_seconds` 1, and the file is unchanged (F-08). The first (fresh) publication keeps the existing no-replace hard link.
- Vector `cl-launch-unsafe` passes.
- **E1** (`TestInstallACLWindows`, extended) has the new rows and passes in the Windows-only CI step; it compiles on every OS.

## Context & Constraints

- Read `kitty-specs/windows-attended-participation-01M9MAJF/research.md` R-04 (including the F-03 and F-08 corrections), `kitty-specs/windows-attended-participation-01M9MAJF/contracts/launch-print.md` (result table) and the plan's E1 row.
- Today (`internal/install/wakeconfig.go`): `prepareWake` maps every read error except not-exist to `state_conflict` (`:51-66`); `makeParents` accepts an existing parent after `os.Stat`, following junctions with no DACL check (`:95-106`); `publish` uses `platform.WriteAtomic` for a replacement (`:113`), which can fall back to `replaceOpenFile` (rename, *then* flush), so a later error does not mean "unchanged" (`internal/platform/atomic_windows.go:57-62,72-91`).
- Helpers to use, not write: `platform.ReadOwnerFile` (refuses permissive or reparse final objects), `platform.CheckOwnerOnly` (accepts directories, refuses a reparse point, checks owner and DACL on the handle; `internal/platform/owner_windows.go:108-116,207-221`), `platform.WriteAtomicStrict` (retries `MoveFileEx` up to 2 s, never takes the fallback; `atomic_windows.go:49-56`). Its unchanged-on-refusal property is already owned by `TestWriteAtomicStrictRefusesOpenDestination`; do not re-test it.
- **Parent check is Windows-only**, following the `runtime.GOOS == "windows"` pattern of `internal/service/record.go:275`. On POSIX it would refuse existing wake parents such as a 0755 directory, a regression on the running Linux fleet during cutover. Ancestors above the immediate parent are a known limitation (plan "Known limitations").
- **Never loosen protection.** Do not chmod, re-ACL or delete anything to "fix" a refusal.
- `unsafe_location`'s catalogued next step is "Repair or move data.path"; use it as is. `wake_config` is already in the schema role enum (WP01).
- `launch print` (WP05) passes `prepareWake`/`publish` refusals through, so your mapping reaches it with no edit there.

## Subtasks & Detailed Guidance

### Subtask T030 – Read refusal → `unsafe_location`

- **Steps**: In `prepareWake`, distinguish a permission or reparse refusal from `ReadOwnerFile` (find the sentinel or error type `ReadOwnerFile` returns on each OS, `internal/platform/owner_read.go` and `owner_windows.go`) and return `contract.Refuse(contract.CodeUnsafeLocation)` with data `{"role": "wake_config", "path": <contract form of F>}`. A malformed or foreign file stays `state_conflict`. Other I/O errors pass through as today.
- **Files**: `internal/install/wakeconfig.go`.

### Subtask T031 – Windows immediate-parent check

- **Steps**: On Windows, before reading or publishing, if `filepath.Dir(F)` exists, call `platform.CheckOwnerOnly` on it; a refusal maps to `unsafe_location` with `path` = the parent. A missing parent is still created owner-only by `makeParents`. POSIX unchanged.

### Subtask T032 – Strict replacement and `busy`

- **Steps**: In `publish`, use `platform.WriteAtomicStrict` for the replacing path (`!p.fresh`). Map its sharing or access refusal to `contract.Refuse(contract.CodeBusy)` with `retry_after_seconds` 1 (find how other `busy` refusals set it). Leave the fresh hard-link path as it is.

### Subtask T033 – E1: extend `TestInstallACLWindows`

- **Where**: `internal/e2e/install_acl_windows_test.go` (Windows build only; it runs in the Windows-only CI step at `.github/workflows/ci.yml:636-650`).
- **New rows** (each names its risk: an unsafe wake file or parent is accepted, or `busy` after mutation):
  - a permissive-DACL wake file → `unsafe_location` (`role` `wake_config`) from both `install configure` and `launch print`;
  - a junction or reparse-point wake file → same, from both commands;
  - a protected wake file is accepted (positive control);
  - a permissive-DACL **parent** and a **parent junction** → refused with `path` set to the parent (F-03);
  - a replacing publication while another handle holds the file open without share-delete → `busy`, with the file's bytes unchanged (F-08).
- **Notes**: The test runs under the runner's admin token; ordinary-user ACL acceptance stays in the lead's native acceptance (plan IC-05 risk). Use `golang.org/x/sys/windows`, already imported there, to build the permissive DACL and to hold the file open. Make sure the file still compiles: `GOOS=windows go vet ./internal/e2e`.

### Subtask T034 – Existing tests, vector, size, hand-in

- **Steps**:
  1. Update expectations in `internal/install/wakeconfig_test.go` **only** where an existing case asserted `state_conflict` for a permissive or reparse file and now gets `unsafe_location`. Add no new top-level test there.
  2. Conformance: `cl-launch-unsafe` passes; all others still pass.
  3. Measure `install`; raise only if over, by exactly the delta (`// WP06: wake refusal mappings, measured +N`). See the adjacency note in WP05's risks: edit only the `install` line.
  4. Run the full checklist in "Rules that apply to every work package".

## Test Strategy

- Owning test: the E1 extension (FR-006; security case S3). POSIX refusal shape is owned by the `cl-launch-unsafe` vector. The strict writer's own property is owned by `TestWriteAtomicStrictRefusesOpenDestination`.
- You cannot run E1 locally on Linux. Cross-compile it (`GOOS=windows go vet ./internal/e2e`, `GOOS=windows go test -c -o /dev/null ./internal/e2e`), and say in your hand-in note that its Windows run happens in CI.

## Risks & Mitigations

- **POSIX regression from a parent check:** the check is Windows-only by design.
- **`busy` after mutation:** only the strict writer's refusal maps to `busy`.
- **Admin-token test runner:** ordinary-user acceptance stays manual (lead).

## Review Guidance

- No path loosens protection; refusals name the right `path` (file or parent).
- Parent check gated on Windows; POSIX behaviour unchanged.
- `busy` only from `WriteAtomicStrict`; fresh publication unchanged.
- E1 rows present with the positive control; compiles for Windows.
- Security property to check: FR-006 (owner-only wake configuration, refused when permissive or a reparse point).

## Rules that apply to every work package in this mission

- **Read first:** `kitty-specs/windows-attended-participation-01M9MAJF/spec.md`, `kitty-specs/windows-attended-participation-01M9MAJF/plan.md` (especially "Test budget", "Size-gate impact" and the Implementation Concern Map), `kitty-specs/windows-attended-participation-01M9MAJF/research.md`, `kitty-specs/windows-attended-participation-01M9MAJF/data-model.md`, `kitty-specs/windows-attended-participation-01M9MAJF/contracts/launch-print.md`, `kitty-specs/windows-attended-participation-01M9MAJF/contracts/enroll-advance.md`. The contracts are normative. If code and a contract disagree, stop and report; do not silently pick one.
- **Language:** Go (`go.mod`: Go 1.27.4). No dependency is added, upgraded or removed (charter P12, R-07).
- **No live host changes (C-005).** Do not install services, edit the user's real client configuration, or touch real wake files. Open no credential, token or account file on the host. Never print the process environment. Tests use temporary directories and fixtures only.
- **Git hygiene:** commit in your lane worktree only. No `git stash`, `rebase`, `--force` or `push`. Stage files by name (`git add <path>`), never `git add -A`.
- **Public-repo hygiene:** fixtures and docs use `bus.example.test`, `<repo>/` and generic names. No machine names, user names or real paths.
- **Secrets (P11, FR-005, I-7):** nothing you add may print a bearer, prospective secret, registration secret, launch proof or channel nonce to stdout or stderr.
- **JSON discipline (P6, NFR-002):** under `--json`, stdout carries exactly one JSON document and nothing else, refusals included. Use only catalogued result codes (R-06): no new codes.
- **Size gate (Kent, 2026-12-01):** `internal/buildgate/gates_test.go` holds the per-component line budgets (`countLines` counts non-test `.go` lines). If your change takes a component past its budget, raise that one budget by exactly the measured delta, with a one-line reason comment naming this WP, in the same commit as the code. `launcher` and `contract` are exact budgets: they must equal the measured count. Measure with `go test -count=1 -v -run TestSizeGate ./internal/buildgate` (the log prints `component lines limit`). `internal/buildgate/gates_test.go` is owned by WP01; every other WP may edit **only its own component's budget line** there, as a sanctioned out-of-map edit. Record it in your commit message.
- **Test budget (NFR-006):** the mission has exactly 4 new owning tests (N1–N4) and 1 extension (E1). Do not add any other new top-level `Test` function. Each table row names the risk it guards in its row name or a comment.
- **Contract vectors:** `TestConformanceFrozenPackage` (`internal/contracttest/run/conformance_test.go`) runs every slice-1 vector against a freshly built binary under `go test ./...`. WP01 publishes five new vectors before the code exists, so they fail until their owning WP lands: `cl-enroll-wait-range` and `cl-enroll-boundary` go green in WP03; `cl-launch-new` and `cl-launch-resume` in WP05; `cl-launch-unsafe` in WP06. Every other vector must stay green in every WP. Check with `go test -count=1 -run '^TestConformanceFrozenPackage$' -v ./internal/contracttest/run` and read the failing vector IDs.
- **Before handing in:** `gofmt -l .` is empty; `go build ./...`; `go vet ./...`; `GOOS=windows go vet ./...` and `GOOS=darwin go vet ./...` (cross-compile check: CI runs Linux, macOS and Windows); `go test ./...` for the packages you touched plus `./internal/buildgate`; `go run ./cmd/contract-test validate docs/design/slice-1-contracts`.
- **Out-of-map edits:** stay inside `owned_files`. The only sanctioned exceptions are named in this prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history WP06 --note "..."`.

## Branch Strategy

- **Strategy**: Planning artifacts were generated on `kitty/mission-windows-attended-participation-01M9MAJF`; completed changes merge into `feat/windows-attended-participation`.
- **Planning base branch**: feat/windows-attended-participation
- **Merge target branch**: feat/windows-attended-participation
- Execution worktrees are allocated per computed lane from `lanes.json` (written by `finalize-tasks`). Do not create branches or worktrees yourself.

> These fields are populated automatically by `spec-kitty agent mission finalize-tasks`.
> Do NOT change them manually unless you are certain the branch topology has changed.

## Progress & Status

Progress, history, and status all live in the status event log
(`status.events.jsonl`) — never in this prompt file. Do **not** hand-edit a
history section here.

- **Record a progress note**: `spec-kitty agent tasks add-history WP06 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP06 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP06 --agent codex --mission windows-attended-participation-01M9MAJF
```
