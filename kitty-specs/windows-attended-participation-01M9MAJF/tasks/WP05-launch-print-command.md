---
work_package_id: WP05
title: launch print command with tests N1 and N2 (IC-04)
dependencies:
- WP01
requirement_refs:
- FR-002
- FR-003
- FR-004
- FR-005
- C-002
planning_base_branch: feat/windows-attended-participation
merge_target_branch: feat/windows-attended-participation
branch_strategy: Planning artifacts for this mission were generated on feat/windows-attended-participation. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/windows-attended-participation unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-windows-attended-participation-01M9MAJF
base_commit: 7e9e63712f4de8492b006604afe8fb6308abc30b
created_at: '2026-12-12T07:03:06.242754+00:00'
subtasks:
- T023
- T024
- T025
- T026
- T027
- T028
- T029
phase: Phase 3 - Launch
history:
- at: '2026-12-12T05:40:11Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/launchprint.go
create_intent:
- internal/install/launchprint.go
- internal/install/launchprint_test.go
execution_mode: code_change
model: ''
owned_files:
- internal/install/launchprint.go
- internal/install/launchprint_test.go
- internal/install/handlers.go
- internal/install/render.go
- internal/launcher/child.go
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP05 – launch print command with tests N1 and N2 (IC-04)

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
- **Report progress**: As you address each feedback item, record what you changed with `spec-kitty agent tasks add-history WP05 --note "..."` (stored in the status event log).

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

Implement `agent-bus launch print` (User Story 1, User Story 3): a local operator command that prints one host-shell line which starts a new Claude conversation (`--session-id C`) or resumes one (`--resume C`) with the owner-only wake configuration loaded. It makes no bus call and writes no seat or reservation state.

Done when:
- `launcher.ProviderArgs` is extracted and used by both the managed launcher and `launch print`; the `launcher` exact budget equals the measured count.
- The `launch.print` handler is registered in `install.Handlers()` and behaves exactly as `kitty-specs/windows-attended-participation-01M9MAJF/contracts/launch-print.md` says.
- Vectors `cl-launch-new` and `cl-launch-resume` pass (`cl-launch-unsafe` goes green in WP06).
- New owning tests **N1 `TestLaunchPrintViaHostShell`** and **N2 `TestLaunchPrintOutputHasNoSecrets`** pass on Linux and are written to pass on macOS and Windows.

## Context & Constraints

- **Normative:** `contracts/launch-print.md` (grammar, result table, success `data`, rendering rule, secrets) and `research.md` R-03 (with the F-09 correction).
- **Where it lives (R-03):** handler in `internal/install` (new file `launchprint.go`), registered in `install.Handlers()` (`internal/install/handlers.go:16-39`). The grammar row already exists (WP01).
- **Wake file:** reuse install's wake publisher, `prepareWake(path)` and `wakePublication.publish(path)` (`internal/install/wakeconfig.go`). Do **not** edit `wakeconfig.go`: WP06 owns it and runs after you. Absent file → `prepareWake` mints a reference and `publish` writes it owner-only (first reference wins under concurrency: on `state_conflict` from the hard link, re-read the file and use its reference). Present file → read and validated by `prepareWake`; result `unchanged`.
  - Today `prepareWake` maps every non-not-exist read error to `state_conflict`. WP06 changes that to `unsafe_location`. Pass its refusal through unchanged so WP06's mapping reaches `launch print` with no edit here.
- **Provider program:** from the client configuration (`provider_program`, `internal/cli/config.go:23`; read it the way `install configure` does). Resolve with `exec.LookPath`, then `filepath.Abs` against the current directory (F-09). Version-check **that exact absolute path** with `launcher.ClaudeCode{}.CheckVersion` (as `internal/install/configure.go:105-109` does); print that same path as `executable`. No client configuration → `credential_missing`. Below the floor → `unsupported`, as today.
- **Argv (R-03):** `--session-id C` or `--resume C`, `--strict-mcp-config`, `--mcp-config F`, `--dangerously-load-development-channels`, `server:agent-bus` (today in `ProviderLaunch`, `internal/launcher/child.go:274-286`).
- **Rendering (FR-004):**
  - Windows: `Set-Location -LiteralPath '<P>' -ErrorAction Stop; & '<executable>' '<arg>' …`.
  - Elsewhere: `cd -- '<P>' && '<executable>' '<arg>' …`.
  - Reuse `shellCommand`'s quoting (`internal/install/render.go:48-70`): single quotes; on PowerShell `'` and the smart quotes `‘ ’ ‚ ‛` are doubled; on POSIX `'` becomes `'\''`. You may refactor `shellCommand` minimally (for example, to prepend the directory change) but its existing owners `TestPowerShellCallOperatorAndSingleQuotes`, `TestRenderResumeViaHostShell` and `TestControllerStartCommandViaHostShell` must pass unchanged.
  - A failed directory change must stop the line (F-09). N1 proves this empirically on the host's PowerShell. If `-ErrorAction Stop` does not stop the rest of an interactive line on both PowerShell 5.1 and 7.x, use `if (Set-Location -LiteralPath '<P>' -PassThru -ErrorAction SilentlyContinue) { & … }` instead, and tell the reviewer which form you chose and why.
- **Usage refusals:** relative `F`; CR, LF, U+2028 or U+2029 in `F`, `P` or the resolved executable path; `P` not an existing directory; `--resume` with no `F` → `state_conflict` (per the contract table). `--workspace` defaults to the current directory.
- **Output:** `--json` → one document; without `--json`, stdout is `data.command` and one newline. `next_step.command` is `data.command` when it is 300 characters or fewer (existing `nextStepCommand` rule).
- **Secrets (FR-005):** read no bearer store, registration secret, launch proof or channel state. The wake file carries `command`, `args`, `env: {}` only.
- **No seat state (C-002):** write nothing but the wake file.

## Subtasks & Detailed Guidance

### Subtask T023 – Extract `launcher.ProviderArgs`

- **Steps**:
  1. In `internal/launcher/child.go`, add `func ProviderArgs(mode, conversation, config string) []string` returning the seven-element argv (selector `--resume` when `mode == "resume"`, else `--session-id`).
  2. Make `ProviderLaunch` use it. Behaviour unchanged.
  3. Measure `launcher` (exact budget 797) and set the budget to the measured count with reason `// WP05: ProviderArgs extraction, measured ±N` (sanctioned edit of your own budget line).
- **Files**: `internal/launcher/child.go`.

### Subtask T024 – Handler: options, wake file, provider resolution

- **Steps**: In `internal/install/launchprint.go`: parse options; validate as above; load the client configuration; resolve and version-check the provider; mint-or-read the wake file through `prepareWake`/`publish`; choose the result per the contract: F absent → mint, publish, `ok`, `mode` `new` (`--session-id C`); F present without `--resume` → `unchanged`, `mode` `new`, the `--session-id` line for F's reference; F present with `--resume` → `unchanged`, `mode` `resume` (`--resume C`); `--resume` with F absent → `state_conflict`.
- **Files**: `internal/install/launchprint.go`, register in `internal/install/handlers.go`.

### Subtask T025 – Rendering

- **Steps**: Build the line for the host shell (`runtime.GOOS == "windows"` → PowerShell form). Refuse line breaks before rendering. Keep the success `data` fields exactly as the contract lists, with contract-form paths where the contract says "contract path".

### Subtask T026 – Results and registration

- **Steps**: Map results: `ok` (minted), `unchanged` (present), refusals per the table. Register `"launch.print"` in `install.Handlers()`. Confirm `agent-bus launch print --wake-config <abs> --json` prints one document.

### Subtask T027 – N1 `TestLaunchPrintViaHostShell` (new owning test)

- **Where**: new file `internal/install/launchprint_test.go`.
- **How**: run the printed line in PowerShell on Windows and `sh` elsewhere, against the Go test binary as a helper-process `.exe` stand-in that records the argv it received (follow the helper-process pattern in `internal/install/render_test.go`, `TestRenderResumeViaHostShell`). A `.ps1` stand-in is not allowed: it bypasses PowerShell's native argument passing (R-03). The stand-in must also pass the version floor (answer `--version` the way the existing fake provider does).
- **Rows** (each names its risk: the provider receives a different argv than intended, or a wrong selector or reference):
  - new line with a minted reference;
  - resume line;
  - a workspace containing a space, `$`, `'` and `’`;
  - a wake path containing a space;
  - a wake **file name** containing `$`, a backtick, `;` and `'`: assert the exact received argv, and that a canary file the injected text would create does not exist;
  - CR or LF in the workspace → `usage_invalid` with nothing printed;
  - a relative `provider_program` is printed absolute and launches correctly after the directory change;
  - a workspace removed between print and paste stops the line, and the stand-in never starts.
- **Notes**: Skip a row only for a platform limitation that cannot apply (for example, a file name character the OS forbids), with `t.Skip` naming why. Do not add retries.

### Subtask T028 – N2 `TestLaunchPrintOutputHasNoSecrets` (new owning test)

- **Where**: same file as N1.
- **Fixture**: a client configuration directory with a planted bearer, registration secret and launch proof (fake values with a unique marker).
- **Runs**: new, resume, and an `unsafe_location` refusal (a group-readable wake file on POSIX; on Windows use whatever the current `prepareWake` returns for an unreadable file, and assert only the secret property), each with and without `--json`. Assert no planted value appears on stdout or stderr, and that `--json` output is exactly one JSON document.
- **Positive control:** the same scanner finds the planted bearer in the fixture's bearer file (proves the scanner works).

### Subtask T029 – Size gates, vectors, hand-in

- **Steps**:
  1. Measure `install` (8,268 / 8,469 at the plan). Raise only if over, by exactly the delta (`// WP05: launch print, measured +N`).
  2. Conformance: `cl-launch-new` and `cl-launch-resume` pass.
  3. Run the full checklist in "Rules that apply to every work package". Also run the existing renderer owners: `go test -count=1 -v -run '^(TestRenderResumeViaHostShell|TestPowerShellCallOperatorAndSingleQuotes|TestControllerStartCommandViaHostShell)$' ./internal/install`.

## Test Strategy

- Owning tests: N1 (FR-002, FR-003 line, FR-004; security case S1) and N2 (FR-005, NFR-002; security case S2 for print output). Shapes are owned by the vectors; do not repeat them.
- FR-003's continuity half is owned by the existing `TestRestart` (`internal/wake/attach_test.go:19`), unchanged.

## Risks & Mitigations

- **PowerShell native argument passing (R-03):** a real `.exe` stand-in, run through the host's PowerShell.
- **`claude.cmd` batch shim** re-parsing `% ^ & | < > !`: known limitation, no test (R-03).
- **Install headroom:** 26–94 lines on the estimate; at the historical 2× skew it may breach. Raise by the measured delta.
- **Adjacent budget lines:** the `cli` and `install` budget lines in `gates_test.go` are adjacent, and the enrollment lane raises `cli` in parallel. If you must raise `install`, edit only that line and mention the possible merge adjacency in your hand-in note.

## Review Guidance

- Line renders every argument literally on both shells; executable absolute and version-checked on that path; failed directory change stops the line.
- No bus call, no seat state, no secret read.
- N1 rows include the injection canary and the stop-on-failed-directory-change row; N2 has its positive control.
- `launcher` budget equals the measured count.
- Security properties to check: FR-004 (literal argv, no injection), FR-005 (no secrets).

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
- **Out-of-map edits:** stay inside `owned_files`. The only sanctioned exceptions are named in this prompt. Anything else needs a one-line rationale in the commit message and a note via `spec-kitty agent tasks add-history WP05 --note "..."`.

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

- **Record a progress note**: `spec-kitty agent tasks add-history WP05 --note "<what you did>"`
- **Change WP status**: `spec-kitty agent tasks move-task WP05 --to <status>`
- **View history and status**: `spec-kitty agent tasks status`

Implementation command (lanes are computed by `finalize-tasks`; never choose a base branch yourself):

```bash
spec-kitty agent action implement WP05 --agent codex --mission windows-attended-participation-01M9MAJF
```
