---
work_package_id: WP04
title: Gate rows, platform user-file publication, service core (names, test prefix, unit type, rendering and goldens)
dependencies:
- WP03
requirement_refs:
- FR-002
- FR-011
- C-002
- SC-002
planning_base_branch: feat/slice-6b-service
merge_target_branch: feat/slice-6b-service
branch_strategy: Planning artifacts for this mission were generated on feat/slice-6b-service. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-6b-service unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-6b-service-01M8SBHG
base_commit: 19e882ca8ce35b9a6f4b83c1a9b0685ca8ed2f86
created_at: '2026-12-01T20:02:30.811546+00:00'
subtasks:
- T015
- T016
- T017
- T018
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/service/
create_intent:
- internal/platform/userfile.go
- internal/platform/userfile_unix.go
- internal/platform/userfile_windows.go
- internal/platform/userfile_test.go
- internal/service/doc.go
- internal/service/name.go
- internal/service/name_test.go
- internal/service/unit.go
- internal/service/render.go
- internal/service/render_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/buildgate/gates_test.go
- internal/platform/userfile.go
- internal/platform/userfile_unix.go
- internal/platform/userfile_windows.go
- internal/platform/userfile_test.go
- internal/service/doc.go
- internal/service/name.go
- internal/service/name_test.go
- internal/service/unit.go
- internal/service/render.go
- internal/service/render_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP04: Gate rows, platform user-file publication, service core (names, test prefix, unit type, rendering and goldens)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

`kitty-specs/slice-6b-service-01M8SBHG/spec.md` (including its dated amendments), `plan.md`, `research.md` and `data-model.md`.

**Precedence:** in plan.md, the "Post-plan review R3 revision (final)" governs where it differs from the "R2 revision", the R2 revision governs over the "R1 revision", and all three govern over the earlier text. The same order applies to the dated amendments in spec.md, research.md (R-6, R-7, R-8) and data-model.md. The lead's rulings E1 to E9 (17:40Z) and those of 18:01Z, 18:05Z, 18:10Z and 18:13Z are binding.

## Standing rules (binding for this WP)

- `GOTOOLCHAIN=go1.27.4` for every Go command.
- **Never print the process environment**: no `env`, `printenv`, `set`, `export -p`, full `go env`, or `os.Environ()` dumps, in commands, tests, logs or CI output. Check one named variable at a time, and only whether it is set. Service-manager output (for example `systemctl --user show-environment`) is treated as secret: parse what you need, never echo it.
- **Wait on background jobs by PID** (`wait $pid`); never `pgrep -f` loops. Verify that a killed process is gone by its PID.
- **Run `gofmt -l .` (empty output) before any push**; CI fails on it.
- **Any change to a row in `docs/design/slice-1-contracts/freeze.md`** must run `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows` and commit the regenerated pin. Only WP03 owns freeze.md and its pin.
- **File lists are literal.** In shell commands, list paths as separate literal arguments (for safe-commit too); never build them in zsh arrays.
- **Public repository.** Cite issues repo-qualified (kentonium3/agent-bus#88); never a bare number. No machine, host or account names, private repository names, personal paths, emails, IPs or secrets in code, tests, fixtures, commit messages or notes.
- **No live units, no live installs (E9, C-005).** Tests use temporary roots. A real service manager is touched only by the harness or the smoke under the CI opt-in, with a harness-injected test prefix and allocation marker; never on a developer's or the operator's machine.
- **Shared contract files:**
  - `docs/design/slice-6-contracts/schemas/vector.schema.json` belongs to WP01.
  - `docs/design/slice-6-contracts/surfaces.md` belongs to WP02.
  - The slice-1 catalogue, envelope and `coverage-delegation.json`, `freeze.md` and its pin, the frozen-id list and `contract-tests.md` belong to WP03.
  - `internal/buildgate/gates_test.go` belongs to WP04.

  If this WP needs a change in one of them, stop and report it; do not edit it.
- **Gates (lead rulings 18:01Z and 18:10Z), landed by WP04 as its first edit:**
  - new budget row `service` 1,300 for `internal/service`, reason `lead recalibration 2026-12-01 (8): 6b after the R1 fold`;
  - platform 1,550 and api 1,800, same reason;
  - install 5,800, reason `lead recalibration 2026-12-01 (7): 6b after plan`;
  - cli 4,450 (shared with 4a) and contract 1,200, unchanged.
- **Stay inside `owned_files`.** A small out-of-map edit needs a one-line rationale in the handoff.
- On any unexpected spec-kitty behaviour, stop and report the command, its output and `git status --short`.
- **Report the measured size per component** in the handoff. Run `go test ./internal/buildgate -run 'TestSizeGate$' -v -count=1` and quote the lines for each component this WP changes, plus the total (tracking only), against the plan's estimate. If a gate would be crossed, stop and report the numbers; do not squeeze code to fit.
- Per-subtask completion is recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Objective

Land every ruled gate row and import edge first. Then add the one platform primitive that unit files need (publishing a user-owned 0600 file into a normal user directory), and the pure core of the new `internal/service` package: unit names, the test-prefix grammar, the `Unit` type, input refusals, and `Render` for the three unit formats, matched byte for byte against the golden files.

## Context

- **Why a new package:** plan.md "Structure decision" and research R-2 item 1. `internal/service` has its own budget row (service 1,300 by lead ruling 18:10Z). `internal/install` imports it; `internal/service` imports `internal/cli` (readiness, WP05/WP08), `internal/storage` (lock probe, WP08), `internal/platform` and `internal/contract`.
- **Goldens:** WP02 writes `docs/design/slice-6-contracts/units/systemd.service`, `launchd.plist` and `task.xml` from plan.md "Unit contents (E6)". The fixture inputs are:
  - POSIX: `/example/install root/current/agent-bus` and `/example/bus root`;
  - Windows: `C:\example\install root\current\agent-bus.exe` and `C:\example\bus root`, with SID `S-1-5-21-1-2-3-1001`.

  This WP's renderer must reproduce them exactly on every OS. Do not edit the goldens (WP02 owns them). If a golden is wrong, stop and report it.
- **Paths:** contract members carrying OS-consumed paths keep the existing encoding in this mission. They are marked "native_abs_path after kentonium3/agent-bus#87" (lead ruling 18:10Z, Q1). Nothing here depends on kentonium3/agent-bus#87.
- **Used later by:**
  - WP07: `Render`, the names, `Unit`;
  - WP08: the guard, using the prefix grammar;
  - WP09 to WP12: the unit files published through `platform.PublishUserFile`.

**Depends on:** WP03 (contracts complete: codes, schemas, vectors, freeze).

### Subtask T015: Gate rows and import edges (first edit)

**Purpose:** land every ruled budget row and edge before any gated code grows, so later WPs measure against the ruled gates.

**Steps:**
1. In `internal/buildgate/gates_test.go` `budgets`:
   - add `{"service", 1300, []string{"internal/service"}}` with the comment `// lead recalibration 2026-12-01 (8): 6b after the R1 fold`;
   - set platform to 1550 and api to 1800, with the same reason comment;
   - set install to 5800 with the comment `// lead recalibration 2026-12-01 (7): 6b after plan`;
   - leave cli 4450 (shared with 4a) and contract 1200 unchanged.
2. Make sure the install budget does not count `internal/service`. It is a sibling directory, not a subdirectory, so the walker already excludes it; confirm this in the test log.
3. In `allowedEdges`:
   - add `"internal/service": {"internal/cli", "internal/storage", "internal/platform", "internal/contract"}`;
   - append `"internal/service"` to the `"internal/install"` row.

   Do not add `internal/service` to `cmd/agent-bus` (handlers come through `install.Handlers()`).
4. Ensure `internal/service` is not in `forbidden` or `excluded`.

**Validation:** `go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$|TestLinkedModules$' -v -count=1` passes, and the log shows a `service` row (0 lines before T017).

### Subtask T016: `platform.PublishUserFile`

**Purpose:** unit files must be written into directories the service manager reads:
- `~/.config/systemd/user`, which is often 0755;
- `~/Library/LaunchAgents`;
- the install root's `units/` and `logs/` directories.

The strict publication helper requires a 0700 directory, so it cannot be used. Never change a shared directory's mode (post-plan R1 note, "Unit files"; research item 38).

**Steps:**
1. `internal/platform/userfile.go`: `func PublishUserFile(dir, name string, data []byte) error`.
   - `name` is a base name (no separators, not `.` or `..`).
   - `dir` must already exist; it is never created.
2. `internal/platform/userfile_unix.go`:
   - `Lstat(dir)`: it must be a directory, not a symlink; its owner uid must equal `os.Getuid()`; and `mode & 0o022 == 0` (not group- or other-writable).
   - Open the directory with `O_DIRECTORY|O_NOFOLLOW`.
   - Create a temp file `.<name>.tmp-<random>` with mode 0600 and `O_EXCL|O_NOFOLLOW`. Write, `fsync`, close.
   - Rename it over `<dir>/<name>`; if the target exists and is a symlink or not a regular file, refuse before the rename.
   - `fsync` the directory. On any failure, remove the temp file.
3. `internal/platform/userfile_windows.go`:
   - check the directory is not a reparse point and the current user owns it (reuse the owner helpers in `owner_windows.go`);
   - write the temp file, `FlushFileBuffers`, then `MoveFileEx(REPLACE_EXISTING|WRITE_THROUGH)` through the existing strict replace;
   - apply an owner-only DACL to the published file, never to the directory.
4. The error is a plain error that the caller maps (`unsafe_location` with role `unit_dir`, in WP07/WP09). Never include the file content in an error.

**Files:** `userfile.go`, `userfile_unix.go`, `userfile_windows.go`, `userfile_test.go`; platform +30 to +45.

**Validation (tests, `userfile_test.go`):**
- a 0755 user-owned dir: published, file mode 0600, the directory mode unchanged (assert before and after);
- a group-writable dir (0775): refused, nothing written;
- a symlinked parent (dir is a symlink to a real dir): refused;
- an existing target that is a symlink: refused, the symlink untouched;
- a second publish replaces the content atomically;
- Windows build-tagged test: a reparse-point dir refused; a plain user dir accepted.

### Subtask T017: Names, test prefix, `Unit`, input refusals

**Purpose:** one unit per bus root, with a deterministic name that tests can never alias (FR-002, FR-011; research items 6 and 7).

**Steps:**
1. `internal/service/doc.go`: package doc. The service package owns the unit names, rendering, the managers (WP07) and the primitives (WP08), as part of the install component.
2. `internal/service/name.go`:
   - `const DefaultPrefix = "agent-bus-"`;
   - `var testPrefix = regexp.MustCompile("^agent-bus-test-[a-z0-9]{6,16}-$")`;
   - `func ValidTestPrefix(p string) bool`;
   - `func UnitName(prefix, busRootContractPath string) (string, error)`. It returns `prefix + "controller-" + sha12`, where `sha12` is the first 12 lowercase hex digits of the SHA-256 of the UTF-8 contract path of the **physical** bus root. Callers pass `platform.ToContractPath(EvalSymlinks(root))`, as `controller configure` records it. The prefix is either `DefaultPrefix` or a valid test prefix; anything else is an error mapped by callers to `usage_invalid`.
   - `func Sha12(busRootContractPath string) string`, for unit descriptions.
3. `internal/service/unit.go`:

   ```go
   type Unit struct {
       Name        string // from UnitName
       Exe         string // native path: <install-root>/current/agent-bus[.exe]
       BusRoot     string // native physical bus root
       InstallRoot string // native install root
       Log         string // macOS only: <install-root>/logs/<name>.log; else ""
       SID         string // Windows only: the current user's SID (os/user Uid on Windows)
   }
   func (u Unit) Check(goos string) error
   ```

   `Check` refuses:
   - any control character (U+0000-U+001F, U+007F), newline or NUL in `Exe`, `BusRoot`, `InstallRoot` or `Log`: `ErrUnrepresentable` with `reason` `control_character`;
   - for `goos == "windows"`, any `%` in those fields: reason `unrepresentable_path`, because Task Scheduler expands environment references in Command and Arguments (post-plan R1-7);
   - an empty `Name`, `Exe` or `BusRoot`.

   `ErrUnrepresentable` carries the reason so WP09 can map it to `usage_invalid` with `data.reason`.

**Files:** `doc.go`, `name.go`, `name_test.go`, `unit.go`; service +60 to +90.

**Validation (`name_test.go`):**
- the name is stable for a fixture path, and the expected 12 hex digits are pinned in the test;
- `agent-bus-` and `agent-bus-test-abc-` are not valid test prefixes; `agent-bus-test-abc123-` is;
- a test name never equals a default name for the same root;
- every `Check` refusal, including `%` only on windows (a `%` is legal on linux and darwin) and a newline in `BusRoot`.

### Subtask T018: `Render` and the golden tests

**Purpose:** pure rendering of the three formats exactly as plan.md "Unit contents (E6)" and the WP02 goldens (FR-002; E6; SC-002).

**Steps:**
1. `internal/service/render.go`: `func Render(goos string, u Unit) ([]byte, error)`. It calls `u.Check(goos)` first, then dispatches on `"linux"`, `"darwin"` and `"windows"`; any other value gives `ErrUnsupportedOS` (WP09 maps it to `unsupported`).
2. **systemd (linux):**
   - the exact text of the golden;
   - `Description=agent-bus controller <sha12>`;
   - the `[Unit]` start limit (`StartLimitIntervalSec=300`, `StartLimitBurst=5`);
   - `[Service]` with `Type=simple`, `Restart=on-failure`, `RestartSec=5`, `RestartPreventExitStatus=2`, `UMask=0077`;
   - `[Install]` with `WantedBy=default.target`;
   - each `ExecStart` word double-quoted, with `\` as `\\`, `"` as `\"`, `%` as `%%` and `$` as `$$`;
   - the managed-by comment line first.
3. **launchd (darwin):**
   - the plist exactly as the golden, with tab indentation as the golden shows;
   - `Label`, `ProgramArguments` (`exe`, `controller`, `run`, `--root`, `bus`), `RunAtLoad`, `KeepAlive {SuccessfulExit=false}`, `ThrottleInterval` 30, `Umask` 63, `ProcessType` `Background`, and `StandardOutPath` and `StandardErrorPath` set to `u.Log`;
   - strings XML-escaped (`&`, `<`, `>`, `"`, `'`) with `encoding/xml`'s `EscapeText` or an equivalent table.
4. **Task Scheduler (windows):**
   - the task XML exactly as the golden;
   - `LogonTrigger` and `Principal` `UserId` set to `u.SID`, with `InteractiveToken` and `LeastPrivilege`;
   - `MultipleInstancesPolicy` `IgnoreNew`, the battery settings false, `ExecutionTimeLimit` `PT0S`, `RestartOnFailure` `PT1M`/5, `Enabled` true;
   - `<Command>` is the exe;
   - `<Arguments>` is `controller run --root <bus>`, with the bus quoted by the Windows command-line rules (`syscall.EscapeArg` semantics, implemented portably so it also runs on linux and darwin), then XML-escaped.

   `Render` returns the text as UTF-8 with the declaration `encoding="UTF-16"`, exactly as the golden. Add `func EncodeTaskFile(text []byte) []byte`, which returns UTF-16LE with a BOM for the copy WP07 writes. The golden test compares the text; a separate test checks that `EncodeTaskFile` round-trips and starts with `FF FE`.
5. **Golden tests (`render_test.go`)**, the Go-test vectors:
   - `TestGolden/svc-golden-systemd`, `TestGolden/svc-golden-launchd` and `TestGolden/svc-golden-task`;
   - each renders the fixture unit (inputs above, sha12 from the fixture bus root) for its `goos`, reads `docs/design/slice-6-contracts/units/<file>` relative to the module root (walk up to `go.mod` as buildgate does), and compares byte for byte;
   - all three run on every OS, with no build tags;
   - on mismatch, print a unified diff of the two texts (they contain only fixture paths).
6. Extra tests:
   - a bus root with `"`, `'`, `$`, `%` (non-windows), `&`, `<` and a typographic apostrophe renders legally;
   - systemd quoting round-trips through a small reference unquoter in the test;
   - XML output parses with `encoding/xml`, and the parsed `ProgramArguments` or `Arguments` equal the input.

**Files:** `render.go`, `render_test.go`; service +180 to +250.

## Exact vector ids

- `svc-golden-systemd`, `svc-golden-launchd` and `svc-golden-task` are Go-test vectors, listed in `contract-tests.md` by WP03, and run here as subtests of `TestGolden` in `internal/service/render_test.go`.
- This WP runs no JSON vectors.

## Definition of Done

- The ruled gate rows and edges are present; `TestSizeGate`, `TestImportGraph` and `TestLinkedModules` pass.
- `platform.PublishUserFile` passes its tests on Linux, macOS and Windows (PR CI for the latter two), and never changes a directory's mode.
- `UnitName`, the test-prefix grammar and `Unit.Check` behave as specified, including the Windows `%` refusal.
- `Render` reproduces the three goldens byte for byte on every OS; `EncodeTaskFile` yields UTF-16LE with a BOM.
- The measured size is reported: platform and service lines, plus the total (tracking only).
- Each subtask is marked done with `spec-kitty agent tasks mark-status`.

## Acceptance commands

```bash
gofmt -l .
GOTOOLCHAIN=go1.27.4 go test ./internal/service ./internal/platform ./internal/buildgate -count=1
GOTOOLCHAIN=go1.27.4 GOOS=windows go vet ./internal/platform ./internal/service
GOTOOLCHAIN=go1.27.4 GOOS=darwin go vet ./internal/service
GOTOOLCHAIN=go1.27.4 go test ./internal/service -run 'TestGolden' -v -count=1
GOTOOLCHAIN=go1.27.4 go test ./internal/buildgate -run 'TestSizeGate$|TestImportGraph$' -v -count=1
GOTOOLCHAIN=go1.27.4 go test ./... -count=1
```

## Size

| Component | Now (70f03056) | Gate (ruled) | This WP | Plan total for 6b at high |
|---|---|---|---|---|
| platform | 1,429 | 1,550 | +30 to +45 | 1,474 |
| service | 0 | 1,300 | +240 to +340 | 1,265 (with WP07 and WP08) |

Quote the measured `TestSizeGate` lines for platform and service, plus the total (tracking only). Stop and report if a gate would be crossed.

## Risks

- **Golden drift:** whitespace, tab and newline differences between the renderer and the goldens. Compare bytes, and print a diff on failure.
- **Windows quoting:** `EscapeArg` semantics must be reproduced portably so the Windows golden also passes on linux and darwin. Do not use `syscall.EscapeArg` (Windows-only).
- **Directory checks:** a user dir on macOS may carry ACLs. The check uses owner and mode bits only, and does not add or remove ACLs.
- **Gate rows:** these are the only edit to `gates_test.go` in the mission. A later WP that needs another row stops and reports.

## Reviewer Guidance

- Confirm the gate rows carry the exact reason texts, and install stays at 5,800.
- Confirm `PublishUserFile` refuses unsafe parents before writing anything, and leaves directory modes untouched (asserted in tests).
- Confirm `Render` is pure (no environment, no clock, no file reads) and that the goldens pass on all three OSes.
- Confirm a test prefix can never produce a production unit name.

## Review notes

None yet.

## Branch strategy

Planning artifacts were created on the mission branch `kitty/mission-slice-6b-service-01M8SBHG`. They consolidate into `feat/slice-6b-service`, which lands on `main` by one PR. Execution worktrees are allocated per computed lane from `lanes.json`. Never choose a base branch by hand, and never rebase a lane: if asked to rebase, merge the mission branch into the lane.

Implementation command:

```bash
spec-kitty agent action implement WP04 --agent <name> --mission slice-6b-service-01M8SBHG
```
