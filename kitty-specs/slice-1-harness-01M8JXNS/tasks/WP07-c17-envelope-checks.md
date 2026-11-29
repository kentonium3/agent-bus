---
work_package_id: WP07
title: C17 envelope and catalogue checks
dependencies: []
requirement_refs:
- FR-011
- FR-012
- FR-013
- C-003
- SC-003
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: 3420b32d6bf2c7cb05b270668a9c8f8744e2c590
created_at: '2026-11-29T06:59:17.773372+00:00'
subtasks:
- T033
- T034
- T035
- T036
- T037
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/contracttest/validate/
create_intent:
- internal/contracttest/validate/transport.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-1-contracts/schemas/envelope.schema.json
- internal/contracttest/validate/semantic.go
- internal/contracttest/validate/transport.go
- internal/contracttest/validate/validate_test.go
- internal/contracttest/validate/testdata/base/**
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP07 - C17 envelope and catalogue checks

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Close deferred finding C17 (agent-bus#4). Tighten the slice-1 envelope schema so only
`replayed: true` (or the member absent) is accepted and `retry_after_seconds` appears only
on `code: "busy"`. Add a semantic check that every HTTP step whose expected `code` is
`"ok"` uses its operation's single `ok` status from the Transport table in the
`surfaces.md` of the package under validation. Prove each tightening with a seeded defect
that yields exactly one finding, while the frozen package still validates with zero.

## Context

- Today `envelope.schema.json` declares `replayed` as `{"type": "boolean"}` and
  `retry_after_seconds` as `{"type": "integer", "minimum": 1}` with no code condition
  (see the `properties` block near the end of the file). The catalogue entry for `ok`
  allows HTTP `[200, 201]`, so `checkEnvelope` in
  `internal/contracttest/validate/semantic.go` accepts 200 where the operation's
  contract says 201 and the reverse. That is the C17 gap.
- Plan decision 4 and research R-04: the success status source is the Transport table in
  the `surfaces.md` of the package under validation (the only normative source today). No
  new catalogue or schema field. The status rule applies only to HTTP steps whose expected
  `code` is `"ok"`. A package without a Transport table gets no status check. The slice-1
  test pins the parsed table to all 28 HTTP routes, and the synthetic validator package
  (`internal/contracttest/validate/testdata/base`) gets a small table of its own
  (post-plan review finding 14).
- Research R-05 pre-scan: no frozen vector carries `replayed` other than `true`
  (22 expected bodies, all `true`), `retry_after_seconds` appears only on `busy`, and all
  399 code-`ok` HTTP steps across the 28 routes sit at their Transport-table status. So
  FR-013 is expected to end with an empty list. A planning re-scan of the deferred
  package (`docs/design/slice-4-contracts`) found the same: its 7 table routes match, its
  `replayed` bodies are all `true`, and its `retry_after_seconds` bodies are all `busy`.
- Lead ruling (tasks, 2026-11-29): WP07 owns NO vector file. If the stricter checks
  reject any frozen vector, STOP and report it to the lead with the file, pointer and
  check; do not edit the vector. FR-013's list stays empty unless the lead rules
  otherwise.
- The deferred package has its own `docs/design/slice-4-contracts/schemas/envelope.schema.json`.
  This WP does not edit it (not in `owned_files`, not a lead-approved change). The new
  semantic status check does apply to it through its own `### Transport` table, because the
  check is per package.
- Downstream: WP08 marks the C17 deferred-finding row in `freeze.md` resolved only after
  this WP has merged, and lists this WP's contract changes in its
  `Phase-4 contract changes (slice-1-harness)` section. WP10 owns the cross-mission re-run
  of `validate` against mission A's changes. No other WP depends on WP07's code.
- Dependencies: none (wave 1, parallel with WP01).

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick
  a base branch.
- Implementation command:
  `spec-kitty agent action implement WP07 --agent codex --mission slice-1-harness-01M8JXNS`

## Standing rules for this WP

- Paths are Windows-safe: build them with `path/filepath` (`filepath.Join`), never hard-code `/` or `\` separators in file-system paths.
- Every test path comes from `t.TempDir()`; no test writes outside its temp dir or reads the developer's home.
- No network beyond loopback (`127.0.0.1` / `localhost` listeners only); no DNS lookups of real hosts.
- Never print, log or dump the process environment (no `os.Environ()` in output, reports or test logs).
- Nothing committed contains a secret, token, token path, tailnet name or IP address other than loopback; docs and tests use placeholders such as `bus.example.test`.
- Generic wording in code, comments, docs and test names (no personal, host or organisation names).
- Stay inside `owned_files`. A small, justified out-of-map edit is allowed only with a one-line rationale in the commit; edits to a file another WP owns go to that WP as a change request.
- Contract package (`docs/design/slice-1-contracts`): the only lead-approved changes for this mission (2026-11-29) are (1) `schemas/vector.schema.json`: `read_attempt` gains `channel_nonce` and a new `channel_candidate_assert` action, with README rows (WP04 schema, WP08 README); (2) C17: `schemas/envelope.schema.json` tightening plus the one-success-status semantic check (WP07); no vector fix is expected - if implementation finds a frozen vector the stricter check rejects, the WP STOPS and reports it to the lead instead of editing the vector; (3) `freeze.md`: this mission's own rows (C15, C17, N2, N3, N5) and notes in its own new section headed `Phase-4 contract changes (slice-1-harness)`, including the OI-57 reason (WP08); (4) README N2/N3 text and the `vectors/cli-join.json` N5 note text only (WP08). Any other edit under `docs/design/slice-1-contracts` is out of bounds for every WP.
- `freeze.md` is shared with the parallel product mission (slice-1-walking-skeleton). Never touch its section `Phase-4 contract changes (slice-1-walking-skeleton)`. Mission A has approved changes to `vectors/join.json` (join-one-live-session) and `surfaces.md`; no WP in this mission edits those files.
- Lean rule: implement only the modes and arguments the frozen vectors use; production (non-test) harness code for the whole mission stays under 2,500 lines (NFR-004).
- Implementer: Codex (`codex:gpt-6.2-sol:implementer`). Reviewer: Claude Sonnet.

WP07-specific additions: no edit to `surfaces.md`, `catalogue.json`, any response schema
or any vector file in either package; no edit to `internal/contracttest/load/**` or
`internal/contracttest/validate/validate.go` (the table is read from `semantic.go` /
`transport.go`); `transport.go` plus the `semantic.go` delta should stay around 120
non-test lines.

### Subtask T033: `replayed` accepts only the literal `true`

**Purpose**: FR-011 first half. A replay is announced with `replayed: true`; a fresh
response omits the member. `replayed: false` is never a legal envelope.

**Steps**:

1. In `docs/design/slice-1-contracts/schemas/envelope.schema.json`, replace the
   `replayed` property definition `{"type": "boolean"}` with `{"const": true}`. Do not
   add `replayed` to `required`.
2. Change nothing else in the `properties` block and keep the file's existing
   formatting style (two-space indentation, one member per line).
3. Run `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and confirm
   exit 0 with zero errors. If any finding appears, STOP (see Notes, "Stop rule").
4. Confirm by reading the schemas directory that `replayed` is defined nowhere else in
   the slice-1 package (`grep -rl replayed docs/design/slice-1-contracts/schemas` lists only
   `envelope.schema.json`). If another schema defines it, report it rather than editing
   that schema.

**Files**: `docs/design/slice-1-contracts/schemas/envelope.schema.json`.

**Validation**: the frozen package validates clean; the seeded `replayed: false` defect
in T037 (AC-3) gives exactly one check-4 finding.

### Subtask T034: `retry_after_seconds` only with `code: "busy"`

**Purpose**: FR-011 second half. Only a `busy` refusal tells the caller when to retry.

**Steps**:

1. In the same file, append one entry to the top-level `allOf` array (after the existing
   per-code `if`/`then` entries):

   ```json
   {
     "if": {
       "required": ["retry_after_seconds"]
     },
     "then": {
       "required": ["code"],
       "properties": {
         "code": {
           "const": "busy"
         }
       }
     }
   }
   ```

   Keep `retry_after_seconds` itself as `{"type": "integer", "minimum": 1}`. Do not make
   it required on `busy` (the frozen package does not require it; that would be a new
   rule outside C17).
2. Shape the rule so one defect produces one leaf failure. `schemaFindings` in
   `internal/contracttest/validate/schema.go` reports every leaf cause, so a rule written
   as two alternatives (for example `oneOf` / `anyOf`) can yield two findings for one
   defect; the `if`/`then` form above yields one leaf at `/code`. If you choose another
   form, AC-4 must still see exactly one finding.
3. Re-run offline validation of the frozen package: exit 0, zero errors. Any finding means
   STOP.

**Files**: `docs/design/slice-1-contracts/schemas/envelope.schema.json`.

**Validation**: AC-4 (non-`busy` body with `retry_after_seconds` gives exactly one finding)
and AC-1 (frozen package clean, including the existing `busy` bodies in
`vectors/cli-local.json` and `vectors/cli.json`).

### Subtask T035: Parse the Transport table (`validate/transport.go`)

**Purpose**: read each operation's single `ok` status from the package under validation.
There is no global route table: each package is checked against its own `surfaces.md`.

**Steps**:

1. Create `internal/contracttest/validate/transport.go` with:
   - `type transportRow struct { operation, method, path string; okStatus int; line int }`
   - `type transportTable map[string]transportRow` keyed by `method + " " + path`.
   - `func loadTransport(root string) (transportTable, []model.Finding)` that reads
     `filepath.Join(root, "surfaces.md")`.
2. Behaviour of `loadTransport`:
   - File absent (`errors.Is(err, fs.ErrNotExist)`): return `nil, nil` - no table, no
     status check, no finding.
   - Other read error: return `nil` and one finding with file `surfaces.md`, check `"6"`,
     message `cannot read Transport table` (no OS error text that could carry a path).
   - Locate the table by its header row, not by heading level: the slice-1 package has it
     under `## Transport`, the deferred package under `### Transport`. A header row is a
     line starting with `|` whose trimmed cells include `Operation`, `Route` and
     `` `ok` status `` (match on the cell text with backticks removed: `ok status`).
     Column positions come from the header, so a reordered table still parses.
   - Skip the separator row (`|---|...`); read rows until the first line that does not
     start with `|`. More than one such table in a file: merge them.
   - Per row: strip backticks and surrounding spaces from cells. Route cell must be
     `GET <path>` or `POST <path>` with `<path>` starting `/`; status cell must be a
     three-digit integer. A row that fails either rule, or repeats a route already read,
     gives one finding: file `surfaces.md`, pointer `line <n>` (1-based, the same style
     `checkIndex` uses for `contract-tests.md`), check `"6"`, message naming the problem
     (`Transport row: route is not METHOD /path`, `Transport row: ok status is not an
     integer`, `Transport row: duplicate route`). Messages quote no cell text other than
     the operation name.
   - A header found but zero valid rows: return an empty, non-nil table (the check runs
     and every code-`ok` HTTP step is unmatched - see T036 step 3).
3. Add a short file comment explaining: source is the package's own `surfaces.md`;
   absent file means no check; a route absent from a present table is not checked
   (the deferred package's table is a snapshot of only its moved routes - its vectors
   also call slice-1 routes that its table does not list; 67 such steps at planning);
   slice-1 completeness is guarded by the pin test (AC-6, AC-7), not by a runtime rule.
4. Use only `bufio`, `strings`, `strconv`, `os`, `errors`, `io/fs`, `path/filepath`.
   No new module.

**Files**: `internal/contracttest/validate/transport.go` (new).

**Validation**: AC-6 (pins all 28 slice-1 rows), AC-9 (malformed and duplicate rows),
AC-8 (no file, no check).

### Subtask T036: One `ok` status per operation (`validate/semantic.go`)

**Purpose**: FR-012. An HTTP step expecting `code: "ok"` must expect exactly the status
its operation's Transport row names, so 200 and 201 are no longer interchangeable.

**Steps**:

1. In `checkCatalogue` (`internal/contracttest/validate/semantic.go`), load the table once
   per run with `loadTransport(v.pkg.Root)` before the group loop and append its
   findings. (The check therefore runs only when the package has a catalogue, which
   both real packages and the base package have; say so in the comment.)
2. Inside the existing `if !placeholder(expect, "/code")` branch, after `checkEnvelope`,
   add: when `code == "ok"`, `step.HTTP != nil`, the table is non-nil, and a row exists
   for `step.HTTP.Method + " " + step.HTTP.Path`, then if `expect.Status == nil` or
   `*expect.Status != row.okStatus`, report `problem("/status", ...)` with message
   `operation %q: ok HTTP status %d != Transport table %d` (operation from the table
   row; print `<none>` instead of a number when `expect.Status` is nil). Check id stays
   `"6"` (catalogue/semantic check), pointer `<step>/expect/status`, so it reads the same
   as the existing `HTTP status is not allowed by catalogue` finding.
3. Do not report a route missing from a present table (see T035 step 3). Do not compare
   the body's `operation` with the row's operation (outside C17).
4. Do not change any existing check or message: the existing `TestNegativeControls` rows
   must still pass unmodified (the `wrong HTTP status` row, 201 to 404, must still give
   only the catalogue finding because 404 is outside the catalogue and the new rule would
   add a second finding - see the Notes item "Overlap with the catalogue HTTP check").
5. Overlap rule: when the expected status is already outside the catalogue's `http` list
   for `ok`, the existing check reports it; the new check must then stay silent for that
   step so one defect is one finding. Implement as: run the Transport comparison only
   when `slices.Contains(entry.HTTP, *expect.Status)`.

**Files**: `internal/contracttest/validate/semantic.go`.

**Validation**: AC-5 (201 to 200 on a frozen route gives exactly one finding), AC-10
(base package controls), AC-11 (existing negative controls unchanged).

### Subtask T037: Tests and the base Transport table

**Purpose**: SC-003 and the finding-14 guards: frozen package clean, each of the 3
seeded C17 defects gives exactly one finding, slice-1 table pinned, base package carries a
small table.

**Steps**:

1. Add `internal/contracttest/validate/testdata/base/surfaces.md` with a minimal
   Transport section:

   ```markdown
   # Example surfaces

   ## Transport

   | Operation | Route | Bearer kind | Keyed | `ok` status |
   |---|---|---|---|---|
   | `example` | `POST /example` | none | yes | 201 |
   ```

   `TestBase` counts only `schemas/` and `vectors/` files, so its counts
   (`Files == 6` etc.) stay unchanged; confirm it still passes untouched.
2. Add a helper `copyPackage(t, src string) string` beside `copyBase` that copies a real
   package into `t.TempDir()` with `os.CopyFS`, and a helper `sliceDir(t, name)` that
   resolves `docs/design/<name>` from `load.FindModuleRoot(".")` with `filepath.Join`.
3. Add `TestC17SeededDefects` (table test over a fresh copy of
   `docs/design/slice-1-contracts` per case). Before mutating, assert the unmutated copy
   has zero errors. Each case mutates `vectors/identity.json` with `replaceIn` (first
   occurrence) and asserts `len(report.Errors) == 1` and that single finding's file,
   check and pointer:
   - `replayed false`: `"replayed": true` to `"replayed": false` -> check `"4"`, file
     `vectors/identity.json`, pointer `/vectors/1/steps/2/expect/body/replayed`
     (vector `id-register-replay`, the only `replayed` in that file).
   - `retry_after on non-busy`: `"replayed": true` to
     `"replayed": true, "retry_after_seconds": 5` -> check `"4"`, same file, pointer with
     prefix `/vectors/1/steps/2/expect/body` (exactly `.../expect/body/code` with the
     T034 rule shape).
   - `ok status 201 as 200`: first `"status": 201,` to `"status": 200,` -> check `"6"`,
     pointer `/vectors/1/steps/0/expect/status` (`identity.issue`, row status 201),
     message containing `Transport table 201`.
   If the first occurrence in the frozen file is not at the pointer named, pick the
   mutation target by pointer instead and record the change in the review evidence; do
   not edit the frozen file.
4. Add `TestTransportSliceOne`: `loadTransport(sliceDir(t, "slice-1-contracts"))` returns
   no findings and exactly 28 rows, and equals a literal expected map written in the test
   (all 28 operations with route and status, copied from the Transport table:
   `health.live` `GET /v1/health/live` 200 ... `project.roster` `GET /v1/project/roster`
   200; the six 201 routes are `identity.issue`, `identity.register`, `message.send`,
   `message.reply`, `work.assign`, `work.finish`). Any missing, extra or changed row
   fails, naming the route.
5. Add `TestTransportCoversSliceOneOkSteps`: load the slice-1 package with `load.Load`,
   flatten every fixture and vector with `flatten(file, steps, base, nil)` (nil schema is
   accepted), and for every HTTP step whose expected body `code` is `"ok"` assert its
   route is in the parsed table. Also assert the number of such steps is greater than 0
   and the set of routes used equals the 28 table routes (399 steps over 28 routes at
   planning; assert the route set, log the step count).
6. Add `TestTransportTableParsing` using `writeTestFile` into a `copyBase` dir:
   - surfaces.md absent (remove it with `os.Remove`) -> `loadTransport` returns nil table
     and no finding;
   - columns reordered (`` `ok` status `` first) -> same parsed row;
   - a row with route `/example` (no method) -> one finding at `line <n>`;
   - a row with status `ok` -> one finding;
   - a duplicated route row -> one finding naming `duplicate route`;
   - the deferred-package style heading (`### Transport`) parses the same table.
7. Add rows to `TestNegativeControls` for the base package:
   - `transport ok status`: in `vectors/a.json` change `"status": 201` to
     `"status": 200` -> check `"6"`, pointer `/vectors/0/steps/0/expect/status`, message
     `Transport table 201`. Because `TestNegativeControls` only requires the finding,
     add an explicit `len(report.Errors) == 1` assertion for this case in
     `TestTransportBase` (step 8).
8. Add `TestTransportBase`: (a) the base status 200 mutation gives exactly one finding
   (as above); (b) the same mutation with `surfaces.md` removed gives zero findings (no
   table, no check - catalogue allows 200); (c) the same mutation with the table row's
   route changed to `POST /other` gives zero findings (route not in table).
9. Add to `TestRealPackages` (or a new `TestDeferredUnchanged`) a check that the deferred
   package produces no finding containing `Transport` and no finding whose pointer ends
   in `/replayed` or `/retry_after_seconds` (its envelope is unchanged; this guards the
   semantic check against exposing deferred vectors).

**Files**: `internal/contracttest/validate/validate_test.go`,
`internal/contracttest/validate/testdata/base/surfaces.md` (new, under the owned glob).

**Validation**: `go test ./internal/contracttest/validate/ -count=1 -v -run 'C17|Transport|Base|NegativeControls|RealPackages'`
all pass; the negative-proof runs in the Definition of Done fail as described.

## Acceptance criteria

- AC-1: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` exits 0 with
  zero errors after T033, T034 and T036 (SC-003 first half). `TestRealPackages/slice-1-contracts`
  logs `found 0 errors`.
- AC-2: `go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`
  exits 0, and its warning count equals the count measured on the WP's base commit
  before any change (348 at planning); the review evidence quotes both counts. No
  deferred finding mentions `Transport`, `/replayed` or `/retry_after_seconds` (step 9).
- AC-3: `TestC17SeededDefects/replayed_false`: a copy of the frozen package with
  `"replayed": true` changed to `false` in `vectors/identity.json` yields exactly 1
  error: check `4`, file `vectors/identity.json`, pointer
  `/vectors/1/steps/2/expect/body/replayed`.
- AC-4: `TestC17SeededDefects/retry_after_on_non-busy`: adding
  `"retry_after_seconds": 5` to that `ok` body yields exactly 1 error: check `4`, file
  `vectors/identity.json`, pointer prefixed `/vectors/1/steps/2/expect/body`.
- AC-5: `TestC17SeededDefects/ok_status_201_as_200`: changing the `identity.issue` step
  `/vectors/1/steps/0` from 201 to 200 yields exactly 1 error: check `6`, pointer
  `/vectors/1/steps/0/expect/status`, message containing `Transport table 201`.
- AC-6: `TestTransportSliceOne`: the parsed slice-1 table has exactly 28 rows, no
  findings, and equals the literal expected map (operation, method, path, status);
  deleting any one row from a temp copy of `surfaces.md` makes the test's comparison
  fail naming that route (shown once in review evidence by a temporary local edit of the
  copy, not of the frozen file).
- AC-7: `TestTransportCoversSliceOneOkSteps`: every code-`ok` HTTP step in the slice-1
  package (fixtures and nested steps included) resolves to a table row; the route set
  used equals the 28 table routes; step count > 0.
- AC-8: `TestTransportBase` (b): with `testdata/base/surfaces.md` removed, the 201 to 200
  mutation gives 0 errors; (c) with the row's route changed to `POST /other`, 0 errors.
  `loadTransport` on a dir without `surfaces.md` returns a nil table and no findings.
- AC-9: `TestTransportTableParsing`: reordered columns parse to the same row; a
  `### Transport` heading parses; a route without a method, a non-integer status, and a
  duplicated route each give exactly 1 finding, check `6`, file `surfaces.md`, pointer
  `line <n>` with the row's real line number.
- AC-10: `TestTransportBase` (a) and the `transport ok status` row of
  `TestNegativeControls`: in the base package, `vectors/a.json` status 201 to 200 gives
  exactly 1 error, check `6`, pointer `/vectors/0/steps/0/expect/status`.
- AC-11: every pre-existing `TestNegativeControls`, `TestBase`, `TestScopedFiles`,
  `TestNestedInstances`, `TestVariableReferences`, `TestCoverageCLIPairing`,
  `TestRequestSchemas` and `TestNestedHarnessStepShape` case passes with its existing
  expectation unchanged (in particular `wrong HTTP status`, 201 to 404, still yields its
  catalogue finding and no Transport finding).
- AC-12: FR-013: no file under `docs/design/slice-1-contracts/vectors/` or
  `docs/design/slice-4-contracts/` is changed by this WP. The PR body carries a
  "C17 contract changes" list with exactly two entries (envelope `replayed` const,
  envelope `retry_after_seconds` busy-only rule) plus the semantic check, each with a
  reason, and the line "Vector fixes (FR-013): none". The lead is told on the bus that
  these contract changes landed (C-003).
- AC-13: the diff touches only `owned_files` paths (plus any one-line-rationale
  out-of-map edit named in the commit). `envelope.schema.json` diff is limited to the
  `replayed` property and one new `allOf` entry.

## Notes

- Stop rule (lead ruling 2026-11-29): if AC-1 fails after the schema change because a
  frozen vector is rejected, do not edit the vector and do not weaken the rule to make it
  pass. Stop, keep the failing state on the lane branch uncommitted or in a WIP commit,
  and report to the lead on the bus with the file, pointer, check id and which rule fired.
  The pre-scan says this should not happen.
- Overlap with the catalogue HTTP check: the existing `checkEnvelope` rule reports an
  `ok` status outside the catalogue's `[200, 201]`. The new rule fires only inside that
  set, so each wrong status yields one finding, never two (T036 step 5).
- Cross-mission (WP10 owns it): mission A (slice-1-walking-skeleton) has approved changes
  to `surfaces.md` and `vectors/join.json`. If mission A changes the Transport table, AC-6's
  literal map becomes the place that must move with it; whichever mission merges second
  re-runs `validate` and this WP's tests against both missions' changes together, and
  records the result in its PR. WP07 does not pre-empt that by editing `surfaces.md`.
- `internal/contracttest/validate/doc.go` says "Every HTTP status comes from the
  catalogue, including the ok code." That sentence becomes incomplete. It is not in
  `owned_files`; either leave it and document the rule in `transport.go`'s file comment,
  or make a one-sentence out-of-map edit with a one-line rationale in the commit
  ("doc.go: name the Transport-table ok-status rule added by C17").
- Relay `respond` bodies (for example `vectors/cli.json` around line 705) are harness
  arguments, not expected envelopes; the validator does not schema-check them and this WP
  does not change that.
- No round-2 post-plan items are assigned to WP07.

## Definition of Done

- `go vet ./...` passes.
- `go test ./...` passes.
- Offline validation of both packages passes:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` (exit 0, zero errors)
  and `go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`
  (exit 0, warning count unchanged per AC-2).
- `go run ./cmd/hygiene` passes.
- Negative self-tests shown failing against a wrong target, output quoted in review
  evidence:
  - revert `replayed` to `{"type": "boolean"}` locally: AC-3's case fails (0 errors, want 1);
  - remove the new `allOf` entry locally: AC-4's case fails;
  - disable the Transport comparison in `semantic.go` locally: AC-5 and AC-10 fail;
  - point `loadTransport` at a fixed global table (or skip the base `surfaces.md`): AC-8
    or AC-6 fails.
  Restore each change before committing.
- No timing is involved; one run of the WP's tests is enough, but run
  `go test ./internal/contracttest/validate/ -count=1` twice to rule out map-order
  nondeterminism in findings.
- All acceptance criteria above are met.
- Subtask completion recorded with
  `spec-kitty agent tasks mark-status <Txxx> --status done` for T033-T037
  (event-sourced, no checkboxes).

## Risks

- **A frozen vector is exposed**: handled only by the stop rule; never by editing the
  vector or relaxing the rule. Pre-scan found none.
- **One defect, several findings**: `schemaFindings` reports every leaf. A rule written
  with alternatives or with both `type` and `const` mismatching can double-count; AC-3 and
  AC-4 assert exactly one.
- **Silent skip (false green)**: a parser that finds no table in slice-1 (wrong header
  match, heading-level dependence) would disable the check everywhere. AC-6 and AC-7 pin
  the slice-1 table and its coverage of every code-`ok` step; AC-5 proves the check fires
  on the real package.
- **Global table leak**: hard-coding the 28 routes in production code would break the
  deferred and base packages. AC-8 (b) and (c) and AC-10 prove the table is per package.
- **Cross-mission drift**: mission A's `surfaces.md` change could alter the table after
  WP07 merges; covered by WP10's cross-mission re-run.

## Reviewer Guidance

- Reviewer: Claude Sonnet. Lean rule: a finding is a blocker only if it is likely in normal
  use, or is a data, secret or security failure; a false green counts as likely in normal
  use. Two review rounds per checkpoint.
- Check false greens first: does each seeded-defect case assert `len(report.Errors) == 1`
  and the exact file, check and pointer, and does its unmutated twin give 0? Does the
  quoted negative-proof output show AC-3, AC-4 and AC-5 failing when their rule is removed?
- Check the table is read from the package under validation (`v.pkg.Root`), located by
  header columns rather than heading level, and that an absent file means no check while a
  read failure is a finding.
- Check `envelope.schema.json`: only the `replayed` property and one `allOf` entry changed;
  `retry_after_seconds` not made required; no other schema, catalogue, `surfaces.md` or
  vector file touched in either package (AC-12, AC-13).
- Check the PR body's C17 contract-change list and "Vector fixes (FR-013): none" line.
- Check finding messages quote no instance values (only operation names, status integers
  and line numbers), matching the existing semantic checks.
