---
work_package_id: WP08
title: C15 frozen ids and notes N2, N3, N5
dependencies:
- WP07
requirement_refs:
- FR-014
- FR-015
- FR-016
- FR-017
- SC-004
- SC-005
planning_base_branch: feat/slice-1-harness
merge_target_branch: feat/slice-1-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-1-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-1-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-1-harness-01M8JXNS
base_commit: c0223bc7987f0d38045da5dc1b68c4845f52c49d
created_at: '2026-11-29T07:05:13.811922+00:00'
subtasks:
- T038
- T039
- T040
- T041
- T042
- T043
history:
- at: '2026-11-29T06:28:21Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/frozen_ids_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- internal/contracttest/gates/frozen_ids_test.go
- docs/design/slice-1-contracts/README.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/vectors/cli-join.json
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP08 - C15 frozen ids and notes N2, N3, N5

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Commit the list of the 213 frozen slice-1 vector ids and a `gates` test that fails on any
difference between that list and the package (C15), including a vector removed together
with its index row and a same-count rename. Close the freeze notes N2, N3 and N5 in the
contract text, write the README rows for WP04's two new harness arguments, and record this
mission's contract changes in its own `freeze.md` section, marking the C17 deferred
finding resolved only after WP07 has merged.

## Context

- Source: agent-bus#6 (C15, N2, N3, N5) and agent-bus#4 (C17). Spec user stories 4 and 5,
  FR-014 to FR-017, SC-004 (removing any one vector and its row fails the test in one run)
  and SC-005 (N2, N3, N5 each have a recorded fix or disposition in the PR, 3 of 3).
- Why C15 is needed: `go run ./cmd/contract-test validate` checks exactly one
  `contract-tests.md` row per vector and that every indexed id exists
  (`contract-tests.md` lines 7-8). A vector deleted together with its row therefore
  passes validation silently. The frozen id list is the only thing that catches it.
- Plan decision 6: the list is test data of the `gates` package
  (`internal/contracttest/gates/testdata/frozen-vector-ids.txt`), not a new contract
  file, so adding it is not a contract change.
- Plan decision 5 and research R-06 (N3): `fake_provider_assert` checks the provider
  started by the most recent `fake_provider` action; `cl-install-conversation`
  (`vectors/cli-local.json` ~line 790) asserts each provider right after starting it, so
  no vector changes.
- N2: the runner already exempts exactly one variable from the minted-value `example`
  check: `notMinted(name string) bool { return name == "menu.choice" }`
  (`internal/contracttest/run/run.go` ~line 277; `run/doc.go` ~line 17). The README
  paragraph (`README.md` ~lines 107-111, section "Variables") describes the exemption by
  behaviour but never names the variable.
- N5: `vectors/cli-join.json` vector `cli-join-launch-id-unsupported` (~line 218) has a
  note that still talks about "skipping the proof-file precheck". The normative rule is now
  `surfaces.md` ~line 1012: `session join --launch-id L` sends `launch_id` without
  `launch_proof`, so the server's `unsupported` refusal reaches the caller unchanged
  (exit 2). OI-57 (`freeze.md` line 68) reads "Outside the contract scope."; FR-017 wants
  a specific reason.
- C17: `freeze.md` section "Deferred review findings" (~line 119) holds the C17 row with
  disposition "deferred; ...". WP07 implements C17. WP08 depends on WP07 for this row
  only; the rest of WP08 can be written in parallel but lands after WP07.
- WP04 coordination: WP04 adds `read_attempt` `channel_nonce` and the new
  `channel_candidate_assert` action to `schemas/vector.schema.json`. WP08 writes the
  README rows. Per WP04's file, `channel_candidate_assert` takes `actor`,
  `conversation`, and exactly one of `nonce` (variable name) or `absent: true`. The
  mission does not merge until both WPs have landed and the rows match the schema.
- Existing gates helpers to reuse (`internal/contracttest/gates/`): `sliceOne`,
  `checkRealTree`, `readFile`, `walkFiles`, `markdownLines`, and `readVectorIDs(root,
  dir, failures)` in `move_test.go` (returns id -> file path, reports duplicates).
- Existing gates that constrain `freeze.md`: `freeze_test.go` (`checkFreeze`) parses only
  the `## Freeze table` section up to the next `## ` heading, requires the 61 ids in order,
  forbids links in that table and requires OI-57 to stay `retired`; `links_test.go`
  checks every markdown link and anchor in `README.md`, `surfaces.md`,
  `contract-tests.md` and `freeze.md`.
- Depended on by WP10: the cross-mission re-run of the C15 test and `validate` by
  whichever mission merges second.

## Branch Strategy

- Planning/base branch: `feat/slice-1-harness`. Final merge target: `feat/slice-1-harness`.
- Execution worktrees are allocated per computed lane from `lanes.json`; agents never pick
  a base branch.
- Implementation command:
  `spec-kitty agent action implement WP08 --agent codex --mission slice-1-harness-01M8JXNS`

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

### Subtask T038: Frozen vector id list

**Purpose**: a committed, reviewable record of exactly which vector ids the slice-1
freeze contains, so any later removal, rename or addition is a visible diff.

**Steps**:
1. Generate the list once from this mission's base, from the vector files under
   `docs/design/slice-1-contracts/vectors/` (top-level `*.json` suites; the `fixtures/`
   files hold no `vectors` array and contribute nothing). For example:
   `jq -r '.vectors[].id' docs/design/slice-1-contracts/vectors/*.json | LC_ALL=C sort > internal/contracttest/gates/testdata/frozen-vector-ids.txt`.
   Any equivalent one-off method is fine; do not add a generator command or an `-update`
   flag to the test (an update flag makes blessing a removal a one-keystroke action, which
   is what C15 exists to prevent).
2. Format: one id per line, sorted ascending in byte order (`LC_ALL=C`), no blank lines,
   no comments, no surrounding whitespace, LF line endings, one trailing newline.
3. Confirm the count: `wc -l` reports 213 and `sort -u` gives the same 213 (no duplicates).
   Every id matches `^[a-z0-9][a-z0-9-]*$` (true for all 213 today).
4. Cross-check against the index: every id in the list has exactly one row in
   `docs/design/slice-1-contracts/contract-tests.md` (`validate` already enforces this;
   running it is enough).
5. Do not include fixture names (`root`, `team`, `team_cli`, `project`); they are not
   vectors.

**Files**: `internal/contracttest/gates/testdata/frozen-vector-ids.txt` (new).

**Validation**: `wc -l` = 213; `LC_ALL=C sort -c` exits 0; T039's real-tree test passes.

### Subtask T039: Frozen id gate test with temp-copy controls

**Purpose**: fail on any difference between the package's vector ids and the frozen list,
naming each id, and prove with controls that the failure cases a count check would miss
are caught.

**Steps**:
1. Create `internal/contracttest/gates/frozen_ids_test.go` (package `gates`). Keep it
   small; reuse `readVectorIDs` from `move_test.go` and `checkRealTree` from
   `gates_test.go`.
2. `readFrozenIDs(path string) ([]string, error)`: read
   `filepath.Join("testdata", "frozen-vector-ids.txt")`, normalise CRLF to LF, split on
   `\n`, drop only the final empty element. Reject (return an error naming the line
   number, never silently fix): a blank line, leading or trailing whitespace, a duplicate,
   or a line out of byte order.
3. `checkFrozenIDs(root string, frozen []string) []string`: call
   `readVectorIDs(root, sliceOne+"/vectors", &failures)`; then compare sets, not counts:
   - each frozen id absent from the package: `frozen vector id missing: <id>`;
   - each package id absent from the list:
     `vector id not in frozen list: <id> (<file>)` (file is the slash path that
     `readVectorIDs` returns).
   Emit failures sorted so output is deterministic. An empty package (zero ids) must fail
   with every frozen id missing, never pass.
4. `TestFrozenVectorIDs`:
   - real tree: `checkRealTree(t, func(root string) []string { return checkFrozenIDs(root, frozen) })`;
   - list well-formedness: `readFrozenIDs` returns no error and a non-empty list;
   - controls as subtests (below), each on a temp copy.
5. Temp-copy helper `copySliceOne(t *testing.T) string`: find the module root with
   `load.FindModuleRoot(".")`, copy the whole `docs/design/slice-1-contracts` tree into
   `filepath.Join(t.TempDir(), "docs", "design", "slice-1-contracts")` with
   `filepath.WalkDir`, `os.ReadFile` and `os.WriteFile` (regular files and directories
   only; skip anything else). Return the temp root (the directory that holds `docs`). The
   real tree is never modified.
6. Mutation helpers (test-only):
   - `removeVector(t, root, file, id)`: decode the suite with `json.Decoder.UseNumber()`
     into `map[string]any`, drop the vector object with that id from `vectors`, write it
     back with `json.MarshalIndent` (formatting changes in the temp copy are fine);
   - `renameVector(t, root, file, oldID, newID)`: same decode, set the vector's `id`;
   - `addVector(t, root, file, vector)`: append a copy of an existing vector with a new
     id;
   - `editIndexRow(t, root, id, newID)`: in `contract-tests.md`, remove the single row
     whose first cell is `` `<id>` `` (newID empty) or rename that cell (newID set); fail
     the test if not exactly one row matched; for an addition, insert a row after an
     existing row of the same file's section.
7. Controls (each subtest also loads the mutated copy with `load.Load` and runs
   `validate.Run(pkg, validate.Options{LoadFindings: findings})`, asserting
   `len(report.Errors) == 0`, which proves `validate` is blind to the change and only this
   gate catches it):
   - `removed-with-row`: remove `hc-duplicate-member` from `vectors/http-common.json` and
     its row; `checkFrozenIDs` returns exactly one failure, containing
     `frozen vector id missing: hc-duplicate-member`. If removing that vector makes
     `validate` report a coverage error, pick another vector whose codes and cites are
     covered elsewhere and record the choice in the PR.
   - `same-count-rename`: rename `hc-case-folded` to `hc-case-folded-renamed` in the vector
     and its row; the id count is unchanged (assert `len(ids) == len(frozen)`), and
     `checkFrozenIDs` returns exactly two failures, one containing
     `frozen vector id missing: hc-case-folded` and one containing
     `vector id not in frozen list: hc-case-folded-renamed`.
   - `added-with-row`: add a copy of `hc-method` as `hc-method-copy` with its row; exactly
     one failure containing `vector id not in frozen list: hc-method-copy`. Then pass a
     frozen list with `hc-method-copy` inserted in order and assert zero failures
     ("fails until listed").
8. Add a malformed-list unit test `TestReadFrozenIDsRejects`: write small list files into
   `t.TempDir()` with (a) a duplicate, (b) an unsorted pair, (c) a blank line, (d) a
   trailing space; each returns an error naming the line. (`readFrozenIDs` takes a path
   so it can read these.)

**Files**: `internal/contracttest/gates/frozen_ids_test.go` (new).

**Validation**: `go test ./internal/contracttest/gates -run 'FrozenVectorIDs|ReadFrozenIDs' -count=1 -v`
shows every subtest; the negative self-test (T039 step 7 against a wrong list) is quoted in
the review evidence, see Definition of Done.

### Subtask T040: README notes N2 and N3

**Purpose**: make the two harness rules explicit so a test author cannot misread them.

**Steps**:
1. N2, `docs/design/slice-1-contracts/README.md` section "Variables" (~lines 107-111).
   Keep the paragraph's existing sentences; add one sentence that names the only exempt
   variable. Suggested text (ASCII, straight quotes):
   "The exemption applies only to the variable named `menu.choice`: it is not checked as
   a minted value, and every other bound variable, including `menu.intent`, is."
   It must agree with `notMinted` in `run/run.go` (exactly `menu.choice`). Do not change
   the code.
2. N3, the `fake_provider_assert` row of the "Harness actions" table (~line 244): append
   to the Effect cell one sentence, for example:
   "It checks the provider started by the most recent `fake_provider` action that gave a
   `wake_config` (a mode-only `fake_provider` starts none, and `attach_restart` keeps the
   same provider); `cl-install-conversation` asserts each provider right after starting
   it."
   Keep the row a single table line; do not add a column.
3. No other wording in README changes in this subtask.

**Files**: `docs/design/slice-1-contracts/README.md`.

**Validation**: `grep -n 'menu.choice' docs/design/slice-1-contracts/README.md` shows the
new sentence in "Variables"; `grep -n 'most recent' docs/design/slice-1-contracts/README.md`
hits the `fake_provider_assert` row; `go test ./internal/contracttest/gates` (links) and
`go run ./cmd/contract-test validate docs/design/slice-1-contracts` pass.

### Subtask T041: README rows for `read_attempt` `channel_nonce` and `channel_candidate_assert`

**Purpose**: document the two harness argument changes WP04 adds to
`schemas/vector.schema.json` (lead-approved change 1), so the README and the schema agree.

**Steps**:
1. `read_attempt` row (~line 239): add optional `channel_nonce` to the Arguments cell
   (`actor`, `into`, optional `expect_state`, optional `channel_nonce`), and to the Effect
   cell: "With `channel_nonce` (a variable name), the record's `local.channel_nonce` must
   equal that variable's value; neither value is printed."
2. New row directly after `read_attempt`:
   `| \`channel_candidate_assert\` | \`actor\`, \`conversation\`, and exactly one of \`nonce\` (a variable name) or \`absent\` (\`true\`) | ... |`
   Effect text: the actor's channel confirmation candidate file
   `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce` (cite the wake channel candidate rule in
   `surfaces.md`, ~line 1240, by section name, not by line): with `absent: true` the file
   must not exist (used immediately before an acknowledgement replay); with `nonce` the file
   must exist, its content without one trailing newline must equal the variable's value,
   and its mode must be owner-only (the mode check is not run on Windows, where the step is
   pending `os:windows`). The nonce is never printed.
3. Argument names, the `absent` form and the exactly-one rule must match WP04's schema
   (`allOf` entries for `read_attempt` and `channel_candidate_assert` in
   `schemas/vector.schema.json`; see `tasks/WP04-fake-provider-and-attach.md` T022 step 3).
   If WP04 has landed on the lane base when you implement, diff the row against the schema
   and fix the row. If WP04 has not landed, write from WP04's file and state in the PR that
   the row-schema cross-check is pending until both land; the mission does not merge until
   it is done.
4. Do not edit `vector.schema.json` or `vectors/cli-recovery.json` (WP04 owns both; WP04
   wires the new arguments into `rec-ack-nonce-lost`, lead approval, 2026-11-29).

**Files**: `docs/design/slice-1-contracts/README.md`.

**Validation**: the README table still renders as one table (every row has three cells);
`validate` and the gates tests pass; reviewer compares row text with WP04's schema.

### Subtask T042: `cli-join.json` note (N5) and OI-57 reason

**Purpose**: remove the stale precheck wording and give OI-57 a specific, sourced
retirement reason, or an explicit recorded deferral.

**Steps**:
1. In `docs/design/slice-1-contracts/vectors/cli-join.json`, vector
   `cli-join-launch-id-unsupported`, change only the `note` string (~line 218). Suggested
   text: "The CLI sends `launch_id` without `launch_proof`, so the server's `unsupported`
   refusal reaches the caller unchanged (exit 2), as surfaces.md CLI requires (R2-5)."
   No other byte of the file changes: verify with `git diff --stat` (one line changed) and
   `git diff` showing only the note.
2. Confirm no remaining vector note mentions a removed precheck:
   `grep -rniE 'precheck|pre-check' docs/design/slice-1-contracts/vectors` returns nothing.
3. OI-57 source search (read-only): look for a source that states why OI-57 is outside the
   contract scope, in this order: `docs/design/` (all files),
   `kitty-specs/slice-1-contracts-01M8HWBH/` (spec FR-020, plan ~lines 224 and 286,
   WP14 file), and the text of agent-bus#6 (read-only `gh issue view 6`, no comment). What
   the in-repo sources say today is only "not a contract item; tracked outside this
   repository"; that is not a specific reason.
4. If a source confirms a specific reason, record it in the WP08 section (T043) with the
   source cited (file and heading, or issue number). If none does, record an explicit
   deferral in that section: "OI-57: no source in this repository or agent-bus#6 states a
   specific retirement reason; deferred to the lead (2026-11-29 tasks ruling), freeze row
   unchanged." Never invent a reason.
5. Do not edit the OI-57 row of the freeze table (line 68). It is not one of this mission's
   rows; `checkFreeze` also requires it to stay `retired`. The specific reason or the
   deferral lives in this mission's section only.

**Files**: `docs/design/slice-1-contracts/vectors/cli-join.json`,
`docs/design/slice-1-contracts/freeze.md` (section text via T043).

**Validation**: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` exits 0;
the grep in step 2 is empty; `git diff docs/design/slice-1-contracts/vectors/cli-join.json`
shows one changed line.

### Subtask T043: `freeze.md` C17 row and the slice-1-harness section

**Purpose**: record what this mission changed in the frozen contract and why, in one place
the next freeze review reads.

**Steps**:
1. Precondition for the C17 row: WP07 is merged into the lane base (its envelope schema
   and `validate/transport.go` are present and `go test ./internal/contracttest/validate`
   passes). If not, do not touch the row; leave it for a follow-up commit once WP07 has
   merged, and say so in the PR.
2. C17 row (section "Deferred review findings", ~line 119): keep the Finding and Tracking
   cells; replace the Disposition cell with a resolved disposition, for example:
   "resolved by slice-1-harness WP07: the envelope schema requires `replayed` to be `true`
   when present and allows `retry_after_seconds` only with `busy`; `validate` checks each
   `ok` HTTP step against its operation's single Transport-table status; no frozen vector
   changed". If WP07 recorded exposed vectors (FR-013), name them instead of "no frozen
   vector changed".
3. Add a new section headed exactly `## Phase-4 contract changes (slice-1-harness)`.
   Place it at the end of the file. If the section `Phase-4 contract changes
   (slice-1-walking-skeleton)` already exists, put ours after it; never edit, reorder or
   interleave with that section.
4. Section content (ASCII only; bare issue references such as agent-bus#4, no markdown
   links, so `links_test.go` has nothing new to resolve):
   - one intro sentence: these are the contract changes and freeze-note dispositions of
     mission slice-1-harness, each with its reason;
   - a table `| Item | Change | Location | Reason |` with rows:
     - C15: frozen id list and gate test; location
       `internal/contracttest/gates/testdata/frozen-vector-ids.txt`; reason: a vector
       removed with its index row passed validation; not a contract change (test data);
     - C17: envelope tightening and the one-success-status check (WP07); location
       `schemas/envelope.schema.json`, `validate`; reason agent-bus#4;
     - harness arguments: `read_attempt` `channel_nonce` and `channel_candidate_assert`
       (WP04 schema, WP08 README rows); reason: the freeze's harness limits "No
       retained-nonce comparison" and "No confirmation-file inspection"; note that no
       frozen vector using them is `rec-ack-nonce-lost`, wired by WP04;
     - N2: README "Variables" names `menu.choice` as the only exempt variable;
     - N3: README `fake_provider_assert` checks the most recently started provider;
     - N5: `vectors/cli-join.json` `cli-join-launch-id-unsupported` note no longer
       mentions a precheck;
     - OI-57: the sourced reason, or the explicit deferral from T042 step 4; state that
       the freeze-table row is unchanged.
   - `rec-ack-nonce-lost` (vectors/cli-recovery.json, WP04): `read_attempt` gains
     `channel_nonce`, and `channel_candidate_assert` checks the candidate is absent before
     the replay and holds the retained nonce, owner-only, after it; reason: the two
     harness limits above; "lead approval, 2026-11-29".
5. Edit no other line of `freeze.md`: not the freeze table, not "Applied change
   requests", not "Harness limits", not "Notes for the freeze review".

**Files**: `docs/design/slice-1-contracts/freeze.md`.

**Validation**: `go test ./internal/contracttest/gates` passes (`TestFreeze`,
`TestLinks`); `git diff docs/design/slice-1-contracts/freeze.md` shows only the C17
disposition cell and the new section; `grep -c '^## Phase-4 contract changes (slice-1-harness)$'`
returns 1.

## Acceptance criteria

Unless stated, tests live in `internal/contracttest/gates/frozen_ids_test.go`.

- AC-1 (FR-014): `internal/contracttest/gates/testdata/frozen-vector-ids.txt` exists, has
  exactly 213 lines, is byte-order sorted with no duplicates or blank lines, and equals the
  set of vector ids under `docs/design/slice-1-contracts/vectors/` at this mission's base.
- AC-2 (FR-014): `TestFrozenVectorIDs` real-tree check passes on the unmodified tree
  (`go test ./internal/contracttest/gates -run TestFrozenVectorIDs` -> `ok`).
- AC-3 (FR-014, SC-004): subtest `removed-with-row`: a temp copy with
  `hc-duplicate-member` (or the recorded substitute) removed from its vector file and from
  `contract-tests.md` validates with 0 errors (`validate.Run`), and `checkFrozenIDs`
  returns exactly 1 failure containing `frozen vector id missing: hc-duplicate-member`.
  One run suffices (no retries).
- AC-4 (FR-014, post-plan round 2, lead ruling 2026-11-29: item 16): subtest
  `same-count-rename`: a temp copy with `hc-case-folded` renamed to
  `hc-case-folded-renamed` in the vector and its row has the same id count as the list and
  validates with 0 errors, and `checkFrozenIDs` returns exactly 2 failures, naming both
  `hc-case-folded` (missing) and `hc-case-folded-renamed` (not in frozen list).
- AC-5 (FR-014, spec story 4 scenario 3): subtest `added-with-row`: a copy of `hc-method`
  added as `hc-method-copy` with its row validates with 0 errors and yields exactly 1
  failure `vector id not in frozen list: hc-method-copy (vectors/http-common.json)` (path
  as `readVectorIDs` reports it); with `hc-method-copy` added to the list, 0 failures.
- AC-6: `checkFrozenIDs` on a temp root whose vectors directory has no vector files
  returns 213 `frozen vector id missing` failures (an empty package never passes).
- AC-7: `TestReadFrozenIDsRejects`: list files with a duplicate, an unsorted pair, a blank
  line and a trailing space each make `readFrozenIDs` return an error that names the line
  number; the committed list returns no error.
- AC-8 (FR-015, N2): `README.md` section "Variables" contains a sentence stating that the
  exemption applies only to the variable `menu.choice`; it matches `notMinted` in
  `internal/contracttest/run/run.go` (unchanged).
- AC-9 (FR-016 text, N3): the `fake_provider_assert` row of the README "Harness actions"
  table states that it checks the provider started by the most recent `fake_provider`
  action, and names `cl-install-conversation`; the table row is still one line with three
  cells.
- AC-10 (lead-approved change 1, WP04 coordination): the README `read_attempt` row lists
  optional `channel_nonce`, and a new `channel_candidate_assert` row lists `actor`,
  `conversation` and exactly one of `nonce` or `absent` (`true`), the candidate path
  `$XDG_STATE_HOME/agent-bus/channel/<C>.nonce`, the owner-only mode check and its
  `os:windows` pending. Argument names match WP04's `vector.schema.json` entries, or the PR
  states the cross-check is pending until WP04 lands.
- AC-11 (FR-017, N5): `git diff docs/design/slice-1-contracts/vectors/cli-join.json` shows
  exactly one changed line, the `note` of `cli-join-launch-id-unsupported`, and
  `grep -rniE 'precheck|pre-check' docs/design/slice-1-contracts/vectors` prints nothing.
- AC-12 (FR-017, post-plan round 2, lead ruling 2026-11-29: item 16): the slice-1-harness
  section has an OI-57 entry that either cites the source of a specific retirement reason
  (file and heading, or issue number) or records an explicit deferral to the lead; the
  OI-57 freeze-table row (line 68) is byte-for-byte unchanged.
- AC-13 (post-plan round 2, lead ruling 2026-11-29: item 16): the C17 row in "Deferred
  review findings" is marked resolved only in a commit made after WP07 merged into the lane
  base (reviewer checks that WP07's `validate/transport.go` exists in the parent of that
  commit); the Tracking cell is unchanged.
- AC-14: `freeze.md` has exactly one heading `## Phase-4 contract changes (slice-1-harness)`
  holding entries for C15, C17, the two harness arguments, N2, N3, N5 and OI-57, each with
  a reason; the diff of `freeze.md` touches only that section and the C17 disposition cell;
  any `Phase-4 contract changes (slice-1-walking-skeleton)` section is unchanged.
- AC-15 (SC-005): the PR lists N2, N3 and N5 each with its fix or disposition (3 of 3),
  and lists every contract change of this WP with its reason.
- AC-16 (coordination, lead rule): the frozen list reflects this mission's base (213 ids,
  no `join-one-live-session`); WP08 does not add mission A's vector. If that vector is
  already on the lane base at implement time, `TestFrozenVectorIDs` fails naming it; WP08
  then stops and reports to the lead (the cross-mission re-run and list update belong to
  WP10), rather than editing the list on its own.
- AC-17: `go run ./cmd/contract-test validate docs/design/slice-1-contracts` exits 0 and
  `go test ./internal/contracttest/gates` passes (TestFreeze, TestLinks and the existing
  gates unchanged in behaviour).

## Notes

- U2 ruling (orchestrator, 2026-11-29, agreed between the two missions on the bus): whichever mission merges second adds any new frozen vector id (mission A adds `id-register-other-bearer`, lead-approved CR-5) to `internal/contracttest/gates/testdata/frozen-vector-ids.txt` and updates the freeze.md count. Code in this mission never hard-codes 213 or 209; counts come from the list. Where this file names 213 or 209, read it as "the count in the list at the time".
  This supersedes the stop-and-report on a changed id count elsewhere in this file: if this mission merges second, add the new id(s) and update the count instead. `join-one-live-session` already exists in the frozen package (mission A changes its steps, not its id); the new id expected from mission A is `id-register-other-bearer`.
- Post-plan round 2, lead ruling 2026-11-29: item 16 (CLOSED with requirements): the
  same-count rename must identify both ids (AC-4); OI-57 needs a sourced reason or a
  recorded deferral (AC-12); the C17 row waits for WP07 (AC-13). All three are criteria
  above.
- `vectors/cli-recovery.json` is edited only by WP04, for `rec-ack-nonce-lost` only
  (lead approval, 2026-11-29: "rec-ack-nonce-lost change approved: they only tighten what
  the vector checks"). WP08 records it in the `Phase-4 contract changes (slice-1-harness)`
  section of `freeze.md` with that approval. The vector id is unchanged, so the frozen-id
  list is unaffected.
- WP04 change request (expected): WP04's Notes say it will ask WP08 to list `absent` in
  the `channel_candidate_assert` row. That is already prescribed in T041; acknowledge the
  request in the PR.
- Cross-mission: mission A (slice-1-walking-skeleton) may add `join-one-live-session` to
  `vectors/join.json`. Whichever mission merges second re-runs `validate` and the C15 test
  over both missions' changes and records the result in its PR (WP10 owns that for this
  mission). Adding that id to the frozen list is a deliberate list change at that point,
  not part of WP08.
- `freeze.md` edits may conflict textually with mission A's section when the branches
  meet. Resolve by keeping both sections whole and in place; never merge their contents.
- The frozen id list is not a contract file (plan decision 6), so it is not listed as a
  contract change, but it is recorded in the section for traceability.
- kitty-specs and the contract docs are scanned for encoding: use ASCII hyphens and
  straight quotes in every new sentence (existing typographic quotes elsewhere in README
  stay as they are).

## Definition of Done

- `go vet ./...` and `go test ./...` pass.
- Offline validation of both packages exits 0:
  `go run ./cmd/contract-test validate docs/design/slice-1-contracts` and
  `go run ./cmd/contract-test validate --deferred docs/design/slice-4-contracts`.
- `go run ./cmd/hygiene` passes.
- The negative self-test is shown failing against a wrong target, output quoted in the
  review evidence: run `TestFrozenVectorIDs` once with the committed list temporarily
  missing one id (or with one extra id) in a scratch copy, and quote the failing output
  naming that id; also quote the `same-count-rename` subtest's two failure lines (log them
  with `t.Logf` in the subtest). Restore the list before committing.
- No timing is involved; run the gates tests 3 times anyway to show determinism:
  `go test ./internal/contracttest/gates -count=3`.
- All acceptance criteria AC-1 to AC-17 met; the C17 row commit made after WP07 merged.
- Each subtask recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`
  (event-sourced, no checkboxes).

## Risks

- A test that compares counts instead of sets passes the same-count rename: AC-4 guards
  this.
- A control that only checks `checkFrozenIDs` but not `validate` could hide that the
  mutated copy is invalid for another reason (then the control proves nothing about C15):
  each control asserts `validate` reports 0 errors.
- Re-marshalling a vector file in the temp copy can turn large integers into floats; use
  `UseNumber` so `validate` sees the same values.
- Writing the C17 row before WP07 has merged would record a resolution that is not true on
  the branch: step 1 of T043 is a hard precondition.
- Inventing an OI-57 reason without a source: forbidden; the deferral is an acceptable
  outcome.
- README row drift from WP04's schema (`absent` missing, different argument name): the
  reviewer diffs them; the mission does not merge until they match.
- Editing a line of `freeze.md` outside our section breaks the shared-file rule with
  mission A and may trip `TestFreeze`.

## Reviewer Guidance

Reviewer is Claude Sonnet. Lean rule: findings are blockers only if likely in normal use
or a data, secret or security failure; a false green counts as likely in normal use. Two
rounds per checkpoint.

Check in particular:
- The list file has 213 sorted unique ids and equals the package at the base (rerun the
  `jq ... | LC_ALL=C sort` command and diff).
- `checkFrozenIDs` compares sets and names every differing id; each control asserts the
  exact failure count and that `validate` reports 0 errors on the mutated copy; the real
  tree is never written.
- No `-update` flag or generator that could rewrite the list from the package.
- README: N2 sentence names exactly `menu.choice`; N3 sentence names the most recent
  provider and `cl-install-conversation`; the two harness rows match WP04's schema,
  including `absent` and the exactly-one rule.
- `cli-join.json`: one changed line, the note only.
- `freeze.md`: only the C17 disposition cell and the new section changed; OI-57 freeze row
  untouched; the C17 change lands after WP07; mission A's section untouched; OI-57 entry is
  sourced or an explicit deferral.
- No edits outside `owned_files` (in particular not `vector.schema.json`,
  `cli-recovery.json`, `join.json` or `surfaces.md`).
