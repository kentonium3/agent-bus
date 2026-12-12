---
work_package_id: WP07
title: Windows proof, docs and lean audit (IC-06)
dependencies:
- WP04
- WP06
requirement_refs:
- FR-001
- FR-007
- NFR-004
- NFR-005
- NFR-006
- NFR-007
- C-004
- C-005
- C-007
planning_base_branch: feat/windows-attended-participation
merge_target_branch: feat/windows-attended-participation
branch_strategy: Planning artifacts for this mission were generated on feat/windows-attended-participation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/windows-attended-participation unless the human explicitly redirects the landing branch.
subtasks:
- T035
- T036
- T037
- T038
- T039
phase: Phase 4 - Proof and docs
history:
- at: '2026-12-12T05:40:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: README.md
create_intent: []
execution_mode: code_change
model: ''
owned_files:
- README.md
- .github/workflows/ci.yml
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP07 – Windows proof, docs and lean audit (IC-06)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP07 --note "..."` (stored in the status event log).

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

Close the mission: prove the whole change on every platform the repository can check locally, label Windows attended participation **unaccepted** until the lead's native acceptance on Office3, record known limitations, and run the lean audit.

Done when:
- The full Go suite passes locally on Linux, including every slice-1 vector (all five new ones green), the size, link and import gates, and the contract validators.
- Windows and macOS builds compile, including the Windows-only E1 test and N1/N2.
- The ratchets for FR-001, FR-003 and FR-007 pass unchanged: the existing attach suite, `TestRestart` and `TestLaunchReadinessKeepsChallengePrivate`.
- `README.md` has a "Windows attended participation (unaccepted)" section with the operator and agent steps and the known limitations.
- A release-note paragraph is drafted in your hand-in note for the lead (no new file).
- A lean-audit note is recorded via `spec-kitty agent tasks add-history WP07 --note "..."`.
- `.github/workflows/ci.yml` is changed only if a new test needs an explicit step (none is expected: `go test ./...` runs N1–N4 on all three OSes, and E1 already runs in the Windows ACL step).

## Context & Constraints

- Read `kitty-specs/windows-attended-participation-01M9MAJF/plan.md` (IC-06, "Known limitations", "P16", "Test budget", "Size-gate impact"), `kitty-specs/windows-attended-participation-01M9MAJF/quickstart.md` (the operator and agent steps to adapt for the README) and `kitty-specs/windows-attended-participation-01M9MAJF/spec.md` (NFR-005, NFR-007, C-004, C-005, C-007).
- **No live host changes (C-005).** The three-OS CI run and the lead's native acceptance (steps 1–7, Office3) happen after you hand in, outside this WP. You do not push; the lead opens the PR, and CI is the Windows and macOS proof.
- **Windows timing flakes (#132):** if an attach test fails, rerun it alone once. If it still fails, report it in your note; never hide it with retries.
- Public-repo hygiene: README uses `bus.example.test`, `<repo>`, `<private dir>` placeholders, generic names, no machine names.

## Subtasks & Detailed Guidance

### Subtask T035 – Full local proof

- **Steps**:
  1. `go build ./...`, `go vet ./...`, `gofmt -l .` (empty).
  2. `go test -count=1 ./...` on Linux. Record pass or fail per package in your note.
  3. `go test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`: record every budget that moved during the mission (`git diff feat/windows-attended-participation -- internal/buildgate/gates_test.go`), with its measured delta and reason.
  4. `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and the other slice validators CI runs (`.github/workflows/ci.yml:59-67`).
  5. `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` (CI runs this tag; mirror it).

### Subtask T036 – Cross-platform compile and ratchets

- **Steps**:
  1. `GOOS=windows go vet ./...`, `GOOS=darwin go vet ./...`.
  2. Compile the test binaries that matter for Windows: `GOOS=windows go test -c -o /dev/null ./internal/install`, `./internal/api`, `./internal/e2e`, `./internal/wake`.
  3. Run the ratchets: `go test -count=1 -run '^(TestRestart|TestLaunchReadinessKeepsChallengePrivate)$' -v ./internal/wake` (FR-003 continuity, FR-007 private readiness challenge). They must pass unchanged; if Windows CI later fails them, that is a finding for the lead.

### Subtask T037 – README section

- **Steps**: Add "Windows attended participation (unaccepted)" to `README.md`:
  - one paragraph: what it is (an operator-started Claude joined to the Go bus through the wake channel; no managed seat on Windows), and that it is **unaccepted until the lead's native acceptance on Office3 passes** (NFR-007);
  - the operator steps (`install configure`, `launch print`, paste the line, accept the one-time development-channel prompt) and the restart steps (`/exit`, `launch print --resume`), adapted from `quickstart.md`;
  - the agent steps (`enroll advance`, `enroll advance --digest`, the channel confirmation), and the boundary meanings;
  - **Known limitations**: one bus hat per Windows client configuration (C-004); owner-only files don't protect against other processes of the same user (C-007, see #119); CRLF in pasted lines, very long paths and unusual consoles are unsupported; a `claude.cmd` batch shim re-parses `% ^ & | < > !` in the wake path (use `claude.exe`); only the wake file's immediate parent is checked, on Windows only; the controller's Task Scheduler service token is unchanged.
- **Files**: `README.md`. Keep it short; link to the contracts (`docs/design/slice-1-contracts/surfaces.md`) for detail.

### Subtask T038 – Release-note draft and lean audit

- **Steps**:
  1. Draft a 3–6 line release note in your hand-in note: the two new commands, the wake-file hardening, the `session.join` same-hash adoption, and "Windows attended participation is unaccepted until native acceptance".
  2. Lean audit (posture rule 6), recorded via `add-history`:
     - transitional code: confirm none was added (P16, NFR-004), or name it with owner (the lead) and a removal date before 2026-12-18;
     - test budget: confirm exactly N1, N2, N3, N4 new and E1 extended, and no other new top-level `Test` function (NFR-006). Check with `git diff feat/windows-attended-participation --stat` and a grep for new `func Test`;
     - any untested or non-normal-use machinery added during the mission: list it for cutting;
     - every overrun (size budgets past the plan's estimate, review rounds past the cap) with its reason.

### Subtask T039 – CI workflow, only if needed

- **Steps**: Confirm no new test needs an explicit CI step. If one does (for example, a test that must run with `-count=1 -v` in the Windows ACL step), add the smallest change to `.github/workflows/ci.yml` and say why. Otherwise do not touch the file.

## Test Strategy

No new test. This WP runs the suites and ratchets and records the evidence.

## Risks & Mitigations

- **Windows attach timing flakes (#132):** report a recurrence, do not mask it.
- **Local proof is Linux only:** the Windows and macOS runs come from CI on the PR; say so explicitly in the note.

## Review Guidance

- README section is labelled unaccepted and lists every known limitation from the plan.
- The lean-audit note is present and honest about overruns.
- `ci.yml` untouched unless justified.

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
- **Out-of-map edits:** stay inside `owned_files`. The only sanctioned exceptions are named in this prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history WP07 --note "..."`.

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

- **Record a progress note**: `spec-kitty agent tasks add-history WP07 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP07 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP07 --agent codex --mission windows-attended-participation-01M9MAJF
```
