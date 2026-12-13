---
work_package_id: WP01
title: Contracts first - agent-bus#176 wording and vectors, install skill contract
dependencies: []
requirement_refs:
- FR-010
- C-005
planning_base_branch: feat/estate-cutover
merge_target_branch: feat/estate-cutover
branch_strategy: Planning artifacts for this mission were generated on feat/estate-cutover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/estate-cutover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-estate-cutover-01M9ND6C
base_commit: 8d963cf432b262d0cfce69052a800b9ac7393733
created_at: '2026-12-12T16:16:57.972934+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
agent: codex
history:
- at: '2026-12-12T15:57:40Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- docs/design/slice-6-contracts/schemas/cli/install.skill.response.schema.json
execution_mode: code_change
owned_files:
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/vectors/program-messaging.json
- docs/design/slice-6-contracts/surfaces.md
- docs/design/slice-6-contracts/README.md
- docs/design/slice-6-contracts/schemas/cli/install.skill.response.schema.json
- internal/contracttest/gates/testdata/freeze-rows.txt
role: implementer
tags: []
tracker_refs: []
---

# WP01: Contracts first - agent-bus#176 wording and vectors, install skill contract

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Land every contract text this mission needs before any product code (charter P2). Do three
things:

1. **Correct the two slice-1 `surfaces.md` statements** that no longer match the code
   (agent-bus#176, FR-010):
   - a program-send retry may reorder `to` entries but must keep repeats;
   - the program-delivery reconcile returns `not_found` only to callers holding the `reconcile`
     grant, and other callers get `forbidden` first.
2. **Pin both statements with amended vectors** in
   `docs/design/slice-1-contracts/vectors/program-messaging.json`. These vectors document
   **current** behaviour: they must pass on a binary built from `main`, before any other WP lands.
3. **Publish the `install skill` command contract** in slice 6: surfaces text and the CLI response
   schema. WP06 implements against it.

Then write the freeze rows provisionally as **D88** (agent-bus#176 wording plus the vector deltas)
and **D89** (`install skill`), and regenerate the freeze-row pin. WP08 renumbers them after
`main`'s last row at merge time (C-005).

No product Go code changes in this WP. The untagged `go test ./...` stays green.

## Context

Read first, all under `kitty-specs/estate-cutover-01M9ND6C/`:
1. `tasks.md`: the renumbering table. plan.md calls this WP "WP01", and the numbers of the other
   WPs changed.
2. `contracts/install-skill.md`: **your specification for T004.** The command, options, result
   data, refusals and effects are exact.
3. `research.md`: the "Grounding facts" bullet "The agent-bus#176 statements and their vectors",
   decision R-9, and Codex finding 6 in the dispositions table.
4. `plan.md`: "Decisions" (ED-11, ED-12, ED-13), "Freeze rows and size caps by tranche" (use the
   tranche-1 column), and the amendment section at the end.
5. `spec.md`: FR-010, C-005, and the amendment section.

Issue text (read-only: `gh issue view 176 -R kentonium3/agent-bus`), in summary:
- a program send accepts `[B,B]`, stores both entries and creates one delivery;
- retry normalization sorts but keeps repeats, so retrying the same send as `[B]` gets
  `retry_key_reused`;
- a session without the `reconcile` grant gets `forbidden` before the delivery lookup.

Code anchors (base `main` `90ecc09a`):
- `docs/design/slice-1-contracts/surfaces.md:280-294`: the retry normalization paragraph ("a set
  never holds a duplicate: decoding refuses it, reason `duplicate_item`").
- `docs/design/slice-1-contracts/surfaces.md:1188-1197`: the `message.reconcile` checks and the
  program-delivery reconcile row.
- `vectors/program-messaging.json`: `msg-program-replay` (19 steps; it retries in the same order
  with distinct selectors) and `msg-program-isolation` (15 steps; only the granted lead
  reconciles).
- `docs/design/slice-1-contracts/freeze.md`: the last Decisions row is D87 (line 334). Rows are
  pinned by `internal/contracttest/gates/testdata/freeze-rows.txt`.
- `docs/design/slice-6-contracts/surfaces.md:1-19`: the "Commands" table for the slice-6a install
  commands.
- `docs/design/slice-6-contracts/schemas/cli/install.status.response.schema.json`: the shape to
  copy for a local install command response (envelope `allOf`, operation `const`, code `enum`, and
  `if code then data`).

## Standing rules (binding)

- Commit only in this WP's lane worktree. Never commit on the `kitty/mission-*` branch. Run no
  Spec Kitty command yourself; the driver moves the task.
- No live host changes (C-011). Never touch the Python bus, a live Go root, an installed client,
  a provider home, any Codex home, or any bearer, token or state file. Never print the process
  environment.
- Write issues as agent-bus#NNN in code, commits and docs, never as a bare number.
- Public-repo hygiene: no local absolute paths, hostnames, IPs, tailnet names or machine labels in
  any committed file. Run `go run ./cmd/hygiene` before every push.
- Use synthetic secrets only. No bearer, nonce or raw retry key appears in any expected body.
- `gofmt -l .` must print nothing before every push. This WP has no Go edits, so it should be
  trivially empty.
- **Size caps (lead ruling):** never edit the budget lines in `internal/buildgate/gates_test.go`.
  This WP adds no product Go code, so it records "no size delta".
- **Freeze rows:** write D88 and D89 now, numbered provisionally. Do not renumber; WP08 does that
  at merge time.
- **Staging rule:** if an edit turns a mirrored Go test red, stop and report it. Do not edit a Go
  file outside your owned list.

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

The mission's ED-13 ruling moves cap raises to WP08 (plan.md, "Charter relation").

## Go environment

Use the toolchain from `go.mod` (Go 1.27.4) with these settings:

```sh
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
go version   # must print go1.27.4
```

If the default `go` is older, put a Go 1.27.4 toolchain first on `PATH`, for example the one in
your module cache's toolchain directory. Never download one. Report it if none is available.

## Subtasks

### Subtask T001: Slice-1 surfaces wording (agent-bus#176)

**Purpose:** make the two frozen statements describe the code.

**Steps:**
1. In `docs/design/slice-1-contracts/surfaces.md`, change the retry normalization paragraph
   (about lines 283-288).
   - Keep the rule that `to`, `deliveries` and `capabilities_declared` are sorted for the intent
     comparison.
   - Change the parenthetical about duplicates. A **program** send's `to` list may hold repeats:
     they are stored, they create one delivery per distinct recipient, and normalization sorts
     them but keeps them.
   - So a retry may reorder `to` entries but must keep the same entries with the same repeats.
   - A retry with different multiplicity, such as `[B,B]` retried as `[B]`, is another intent and
     gets `retry_key_reused`.
   - Project sends keep their current decoding rule. Check
     `internal/messaging/messages.go` and the `message.send` request schema for whether a project
     `to` still refuses `duplicate_item`, and say exactly what the code does. Do not change code.
2. Change the program-delivery reconcile row in the same file (about line 1197), so it agrees
   with the check order already stated at line 1190:
   - the `reconcile` grant is checked first, so a caller without it gets `forbidden` with
     capability `reconcile`;
   - a caller holding the grant gets `not_found` for a program delivery.
3. Add one sentence after each change: "Superseded wording corrected by D88 (agent-bus#176)."
   Use the same style as earlier D-row references in the file.

**Files:** `docs/design/slice-1-contracts/surfaces.md` (about 10 to 20 changed lines).

**Validation:**
- `go run ./cmd/contract-test validate docs/design/slice-1-contracts` passes.
- `grep -n "duplicate_item" docs/design/slice-1-contracts/surfaces.md`: every remaining mention
  agrees with the code.

### Subtask T002: Amend `msg-program-replay`

**Purpose:** pin "a retry may reorder but must keep repeats" on the real binary.

**Steps:**
1. Read `msg-program-replay` in `vectors/program-messaging.json`. Note its fixture, its actors
   (`lead`, `other_lead`, `third_lead`, `operator`), its programs (`example-program`,
   `example-program-q`) and how its sends carry `retry_key` and `to`.
2. Append steps at the end, after the existing 19, so the existing step indexes do not move.
   Pick a program the sender is currently eligible in, at that point of the vector.
   - **Step A:** a program `message.send` with a fresh retry key K, and `to` naming one recipient
     twice plus another, written as `[B, B, C]`, with B and C session ids or qualified roles the
     fixture admits. Expect `ok`, and pin the exact closed body the binary returns: the stored
     `to`, and the deliveries (one per distinct recipient).
   - **Step B:** the same send with key K and `to` reordered as `[C, B, B]`. Expect a replay of
     step A, with the same message id and the same deliveries.
   - **Step C:** the same send with key K and `to` as `[B, C]`. Expect `retry_key_reused` (422),
     with the exact refusal body.
3. Prefix the title with the risk rank, in the vector's existing style. Name the risk: "a retry
   that drops a repeat must not replay".

**Files:** `docs/design/slice-1-contracts/vectors/program-messaging.json`.

**Validation:**
- `go test ./internal/contracttest/...` passes (schema and vector validation).
- T005 runs the vector on a `main` binary.

**Edge cases:**
- If the binary returns `request_invalid` / `duplicate_item` for `[B,B,C]` on a **program** send,
  agent-bus#176's premise is wrong. Stop and report it with the exact body; do not rewrite the
  wording to fit.
- Expected bodies must not contain the raw retry key.

### Subtask T003: Amend `msg-program-isolation`

**Purpose:** pin "a grantless caller gets `forbidden`, not `not_found`".

**Steps:**
1. In `msg-program-isolation`, find the existing step where the granted lead reconciles a program
   delivery and gets `not_found` (about step 13, `POST /v1/message/reconcile`).
2. Find a fixture session whose role lacks the `reconcile` grant. Check the grants in
   `vectors/fixtures/program_team.json`; the `worker` or `reviewer` role is the likely one. If no
   role lacks it, stop and report. Do not edit the fixture, because it is shared by frozen
   vectors.
3. Append one step: that session posts the same `message.reconcile` body for the same program
   delivery. Expect `forbidden` with `data.capability = "reconcile"`, using the exact closed body
   the catalogue defines for a grant refusal. The granted lead's existing step stays unchanged,
   which is the positive control on the same fixture.
4. Use a fresh retry key if the operation is keyed, and keep the expected body free of it.

**Files:** `docs/design/slice-1-contracts/vectors/program-messaging.json`.

**Validation:** as in T002.

### Subtask T004: Slice-6 `install skill` contract

**Purpose:** freeze the command WP06 implements.

**Steps:**
1. In `docs/design/slice-6-contracts/surfaces.md`, add a subsection after the 6a "Commands"
   table, titled "Skill installation (`install skill`)". Transcribe `contracts/install-skill.md`
   in this package's style:
   - **Options:** `--provider claude|codex`, `--hat <H>`, `--target <DIR>`, optional
     `--check-roots <LIST>` (the OS path-list form: `:` on Unix, `;` on Windows), optional
     `--replace <SHA256>`, optional `--executable <PATH>`, optional `--yes`, and `--json`.
   - **Rendered skill:** the order, and that rendering is deterministic.
   - **Result `data`:** `provider`, `hat`, `applied`, `skill_sha256`, `targets[]` (`path`, `role`
     `target|check`, `action` `create|unchanged|replace|absent`, `existing_sha256` or null),
     `backup` or null.
   - **Refusals:**

     | Condition | Code | `data` |
     |---|---|---|
     | target content differs, and `--replace` is missing or wrong | `state_conflict` | `{path, existing_sha256}` |
     | a check root holds the skill | `state_conflict` | `{path, existing_sha256}` |
     | a symlink, or the target is not a directory | `unsafe_location` | `{path, role}`, with role `target` or `check` |
     | bad usage | `usage_invalid` | - |
     | publish failed and was restored | `internal_error` | null |

   - **Effects:**
     - staging, backup and restore under the sibling `agent-bus-skill-backups/` directory, which
       is owner-only;
     - identical content writes nothing;
     - the command never reads or writes provider authentication;
     - its output carries no secret.
   - Say explicitly that this command's contract check is the Go fixture test
     `TestInstallSkill` in `internal/install`, not a vector (plan.md, "Complexity Tracking").
2. Create `docs/design/slice-6-contracts/schemas/cli/install.skill.response.schema.json`, modelled
   on `install.status.response.schema.json`:
   - `$id` `urn:agent-bus:contract:cli.install.skill.response:1`;
   - `operation` const `install.skill`;
   - code enum `ok`, `unchanged`, `state_conflict`, `unsafe_location`, `usage_invalid`,
     `internal_error`;
   - closed `data` objects per code, as above;
   - `skill_sha256` and `existing_sha256` as lowercase 64-hex patterns.

   Decide whether an identical second apply returns `ok` with every action `unchanged`, or the
   `unchanged` code, and state the choice in surfaces. **Recommended:** `ok`, with `applied: true`
   and every action `unchanged`. That keeps one success code.
3. Add the schema to the layout table in `docs/design/slice-6-contracts/README.md` if that table
   lists the CLI schemas individually. If it only names `schemas/`, leave it.
4. Check the codes the slice-6 package delegates to slice 1 (`catalogue.json`). All five codes
   already exist in the slice-1 catalogue (`internal/contract/catalogue.go:39`). No catalogue
   change is expected; report it if the loader says otherwise.

**Files:** the slice-6 `surfaces.md` and `README.md`, plus the new schema (about 80 to 140 lines
of JSON).

**Validation:** `go run ./cmd/contract-test validate docs/design/slice-6-contracts`, and
`go test ./internal/contracttest/...`.

### Subtask T005: Freeze rows D88 and D89, pins, indexes, and the real-binary check

**Purpose:** record the changes and prove that the amended vectors match `main`.

**Steps:**
1. Append two rows to the Decisions table in `docs/design/slice-1-contracts/freeze.md`, after
   D87, with the same columns.
   - **D88:**
     - Decision: "Correct two slice-1 statements to match program messaging (agent-bus#176): a
       program-send retry may reorder `to` entries but must keep repeats; the program-delivery
       reconcile returns `not_found` only to callers holding `reconcile`, others get `forbidden`
       first."
     - Columns: the two `surfaces.md` passages, and the vectors `msg-program-replay` and
       `msg-program-isolation`.
     - Notes: "Freeze delta: `msg-program-replay` appends a reorder-with-repeats replay and a
       changed-multiplicity `retry_key_reused` step; `msg-program-isolation` appends a grantless
       reconcile `forbidden` step. Behaviour unchanged; wording only."
   - **D89:**
     - Decision: "Add the local `install skill` command (slice 6) ...", summarising the contract.
     - Columns: slice-6 `surfaces.md` "Skill installation"; `install.skill.response.schema.json`.
     - Notes: "Owned by the Go fixture test `TestInstallSkill`, not a vector. No new catalogue
       codes."
   - Number both provisionally. WP08 renumbers them.
2. Regenerate the freeze-row pin:
   `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows`. Commit
   `internal/contracttest/gates/testdata/freeze-rows.txt`.
3. In `docs/design/slice-1-contracts/contract-tests.md`, update the two vector entries' one-line
   descriptions if the index describes their steps. Update any hard-coded step or vector counts
   that the change affects:
   `grep -nE "[0-9]+ (vectors|steps)" docs/design/slice-1-contracts/contract-tests.md`.
4. Build a binary from **`main`** (`90ecc09a`, via `git archive` into an owner-only directory
   outside the repository, never in a worktree). Run the slice-1 vectorgate against it, exactly
   as `quickstart.md`'s "Real-binary vectors" shows:
   ```sh
   go run ./internal/buildgate/vectorgate --logical-time --bin "$BIN/agent-bus" \
     --secondary-bin "$BIN/agent-bus-format2" --select all-ci --require-zero-gaps \
     docs/design/slice-1-contracts
   ```
   Both amended vectors must pass. If you cannot build the format-2 secondary binary (from
   `FORMAT2_PIN` in `.github/workflows/ci.yml`), report it rather than dropping the flag.

**Validation:** the full verification block below.

## Verification (literal commands)

```sh
gofmt -l .                                               # must print nothing
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-6-contracts
go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows   # then commit the pin
go test ./internal/contracttest/...
go test ./...                                            # untagged, once before done; must be green
go run ./cmd/hygiene                                     # before push
```

Plus the slice-1 vectorgate on a `main` binary (T005 step 4).

## Definition of Done

- The driver records T001 to T005 done.
- Both `surfaces.md` statements match the code, and each cites D88.
- `msg-program-replay` and `msg-program-isolation` carry the appended steps. Each new refusal has
  a positive control on the same fixture. Both pass on a `main` binary in the real vectorgate.
- The slice-6 `install skill` surfaces subsection and `install.skill.response.schema.json` exist
  and validate. They match `contracts/install-skill.md`, apart from the documented `ok` versus
  `unchanged` choice.
- D88 and D89 are in `freeze.md`, and the freeze-row pin is regenerated and committed.
- `go test ./...` (untagged) is green, `gofmt -l .` is empty, and hygiene is clean.
- The handoff says "no size delta (no product Go code)". It lists any discrepancy found between
  agent-bus#176 and the binary.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| plausible | The binary disagrees with agent-bus#176 (for example, a program `to` repeat is refused) | Stop and report with the exact body. Never fit the text to a guess |
| plausible | The fixture has no role without `reconcile` | Stop and report. Do not edit the shared fixture |
| likely | Freeze-row pin red after the new rows | Regenerate it in T005 |
| plausible | The install schema closes `data` in a way WP06 cannot meet (for example, Windows paths) | Use the existing native path definitions from slice 6 (`native_abs_path`) where they fit |

## Reviewer Guidance

- Compare the two `surfaces.md` changes against agent-bus#176 and against the code paths in
  `internal/messaging` (retry normalization and reconcile check order). Check that both statements
  are true of `main`.
- Check that the appended vector steps come after all existing steps, have exact closed bodies, no
  raw retry keys, and a risk rank in the title.
- Check that the vectorgate run on a `main` binary was actually done, and read the evidence.
- Check the slice-6 text and schema against `contracts/install-skill.md`, field by field.
- Check that D88 and D89 follow D87's column shape and that the pin is regenerated.
- **Reviewer:** Claude (Opus or Sonnet, per the plan's routing), never the implementer's model.
  Record the model and the date. Paste the lean posture block above verbatim into the review
  prompt. Two review rounds per checkpoint; this WP is contract text, so one round is the
  expectation.

## Implementation command

```bash
spec-kitty agent action implement WP01 --agent codex --mission estate-cutover-01M9ND6C
```

## Branch Strategy

- **Planning base and final merge target:** `feat/estate-cutover`. The mission branch
  `kitty/mission-estate-cutover-01M9ND6C` lands there, and the PR into `main` follows the mission
  review.
- **Worktrees:** execution worktrees are allocated per computed lane from `lanes.json`. This WP is
  in plan lane A, day 1 (Sun 12-13).
- Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
