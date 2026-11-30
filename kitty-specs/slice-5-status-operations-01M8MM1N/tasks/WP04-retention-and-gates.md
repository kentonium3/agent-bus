---
work_package_id: WP04
title: 'Contracts: retention vectors, the full contracts gate, and the new package inside every gate'
dependencies:
- WP02
- WP03
requirement_refs:
- FR-001
- FR-012
- FR-013
- SC-001
planning_base_branch: feat/slice-5-status-operations
merge_target_branch: feat/slice-5-status-operations
branch_strategy: Planning artifacts for this mission were generated on feat/slice-5-status-operations. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-5-status-operations unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-5-status-operations-01M8MM1N
base_commit: 74281c6135d8e8b493e1e226b697455c5ba7e185
created_at: '2026-11-29T22:55:15.736292+00:00'
subtasks:
- T017
- T018
- T019
- T020
agent: codex
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-5-contracts/
create_intent:
- docs/design/slice-5-contracts/vectors/retention.json
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-5-contracts/vectors/retention.json
- internal/contracttest/gates/frozen_ids_test.go
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
role: implementer
tags: []
tracker_refs: []
---

# WP04: Contracts: retention vectors, the full contracts gate, and the new package inside every gate

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

Write `vectors/retention.json`, then make the slice-5 contract package pass the FULL gate
(`go run ./cmd/contract-test validate docs/design/slice-5-contracts` exits 0) and put it inside every gate
in this same WP: CI's validate step, CI's vector gate selection, and the frozen-id list plus its test (lead
ruling 21:39Z). Every product WP (WP05 onward) depends on this WP.

## Context

WP01 created the package and froze every vector id in `docs/design/slice-5-contracts/contract-tests.md`;
WP02 wrote the status and log vectors, WP03 the snapshot, restore, compact and migrate-report vectors. Your
file is the last one the index names: `vectors/retention.json` (ids `ret-*`). Read `surfaces.md`
"Retention" and the `ret-*` index rows first; both are normative and you change neither.

**Retention rules** (FR-012, FR-013): "ended" = session `left` or `retired`; every rule needs receipt
`state` `committed` and pairs each receipt with its effect.

| Rule | Deletes | Eligible when | Age |
|---|---|---|---|
| `superseded_observation` | an observation record AND its exact receipt, together | its source session has ended | `received_at` + 7 days (604,800 s) |
| `replay_receipt` | an `observation.report` receipt whose observation is not the stored one | its scope is an ended session (registry hash over the ended-session ids) | `committed_at` + 24 h (86,400 s) |
| `settled_reservation` | a `session.refresh` receipt | `data.session.id` names an ended session | `committed_at` + 7 days |

Protected (never deleted): the receipt of the stored observation while the observation exists; every
receipt of an `idle`, `working` or `gone` session; `in_progress` receipts; receipts whose effect survives
(sends, assignments, finishes, acknowledgements, joins, `session.leave`, removals, registrations,
revocations); `seat:` observations. Timing: first pass 5 s after ready, then every 600 s; one transaction
per rule; its counter `retention.<rule>` in the same transaction; no write when nothing qualifies.

**Vector technique** (R1-9): with the server stopped, seed aged records with `store_write` using the
slice-5 subst source `ago:<seconds>` on `committed_at` / `received_at`, on both sides of each rule's age with
60 s margins (age − 60 s survives, age + 60 s goes); start the server; `counter_wait` on
`retention.<rule>`; stop; then `store` steps show only the eligible past-age records are gone and every
survivor is still present; then start again (strict reopen succeeds) and read `controller.status`. Exact
boundaries (age − 1 ms, age, age + 1 ms) are WP11 unit tests, not vectors. The boundary rule (fixed in
WP11): a record is past its age only when now minus its timestamp is strictly greater than the age, so at
exactly the age it is kept. Also: a live session's
observation receipt older than 24 h replayed with a changed body is still `retry_key_reused`, and with the
same body is a replay (both kept). Store records must validate against the copied store schemas
(`store.status.observations:1`, `store.storage.retry_keys:1`, `store.membership.sessions:1`, ...).

**The gates you wire in (lead ruling 21:39Z, binding).** The new package must be inside every gate in this
WP:
1. CI's `contract-test validate` step runs on it (without `--deferred`).
2. CI's vector gate (`internal/buildgate/vectorgate`) selects its CI vectors.
3. The frozen-id list `internal/contracttest/gates/testdata/frozen-vector-ids.txt` and the frozen-id test
   (`TestFrozenVectorIDs` in `frozen_ids_test.go`) cover its vector ids.
4. `.github/workflows/ci.yml` is edited in THIS WP: a sanctioned out-of-map edit (WP19 owns ci.yml; this
   edit is announce-free because it is slice 5's own append). Reason line for the commit/WP record:
   "ruling 21:39Z: the new contract package sits inside every gate".
Acceptance shows validate exiting 0 on the new package and the frozen-id test failing if a slice-5 vector and
its index row are removed together.

**Frozen-id test today.** `checkFrozenIDs(root, frozen)` reads vector ids only from
`sliceOne + "/vectors"` (`sliceOne` is declared in `gates_test.go`, which you do not own) using
`readVectorIDs` from `move_test.go`; `readFrozenIDs` requires the list sorted, unique, no blanks;
`TestFrozenVectorIDs` runs it on the real tree and has subtests `removed-with-row`, `same-count-rename`,
`added-with-row`, `empty-package`, built on `copySliceOne`, `editFrozenVector` and
`requireValidFrozenControl` (all in `frozen_ids_test.go`).

Depends on: WP02, WP03 (and through them WP01).

## Boundaries

- PUBLIC repo: no hosts, machines, tailnet names, IPs (documentation ranges only), personal paths, accounts, emails, session ids, secrets or tokens.
- Never print the process environment (no env, printenv, set, export -p, full `go env`, os.Environ dumps).
- Wait on background jobs by PID (`wait $pid`), never `pgrep -f`.
- Edit only the WP's owned files, plus sanctioned edits the prompt names. No git writes, no spec-kitty, no network (modules are cached). Go is `GOTOOLCHAIN=go1.27.4`.
- The product binary links only bbolt and golang.org/x/sys. Never touch the live bus suite.
- Review-finding ids are written R<n>-<k>; never a bare `#N` (issues are repo-qualified, e.g. kentonium3/agent-bus#12).
- If you would exceed your component's size gate, or need any edit outside your owned files that this prompt does not sanction, STOP and report; do not work around it.
- Sanctioned out-of-map edit: `.github/workflows/ci.yml`, ONLY the two additions of T019 (no other line).

**Shared contract files (lead rulings 21:38Z; binding).** APPENDS are concurrent with slice 2: you add only
slice-5's OWN rows to `frozen-vector-ids.txt` (sorted inserts of `ret-*`, `stat-*`, `log-*`, `snap-*`,
`rs-*`, `cmp-*`, `mig-*` ids); never remove, rename or reorder a slice-1 id, and never touch an id slice 2
adds (if the list changed under you, merge, do not rewrite). Do NOT edit `common.schema.json`,
`envelope.schema.json`, any catalogue entry, `surfaces.md`, `contract-tests.md` or the slice-1 package.
Slice 2's in-place edits (common.schema.json intent states, choices, ack scope, readiness item; the envelope's
`acknowledgement_required` and `wake_not_observed` const; ten response schemas' code enums; surfaces.md
wording for kentonium3/agent-bus#12 items 1 to 6, Join, Sessions and storage-meta format 2; 21 frozen
`session.status` expectations; 27 `wake_not_observed` literals and `team.json`; the `wake_not_observed`
catalogue text) are off-limits. If the full gate can only pass with a change to a WP01/WP02/WP03 file or a
shared file, STOP and report which finding and which file; do not edit it.

## Branch Strategy

Planning branch and final merge target: `feat/slice-5-status-operations`. Coordination branch:
`kitty/mission-slice-5-status-operations-01M8MM1N`. The execution worktree is allocated per computed lane
from `lanes.json`. Never rebase a lane (on "Rebase before review", merge the mission branch into the lane
instead, spec-kitty/spec-kitty#7927); never move the mission branch.

Implementation command (run by the orchestrator, not by the implementer):
`spec-kitty agent action implement WP04 --agent codex --mission slice-5-status-operations-01M8MM1N`

### Subtask T017: vectors/retention.json

**Purpose**: Realize every `ret-*` id (SC-004: deletion of only past-age records and a clean reopen).

**Steps**:
1. Create `docs/design/slice-5-contracts/vectors/retention.json` (`schema_version` 1, `suite` `retention`,
   `surface` `store` or `rehearsal` per the index, setup `team`).
2. Per rule, one vector: create the sessions and records through the server (join, report an observation,
   refresh, leave), stop, `store_write` the timestamps to `ago:<age−60>` and `ago:<age+60>` on paired
   records, start, `counter_wait` `retention.<rule>` ≥ the expected deletions, stop, `store` steps for the
   deleted (count 0) and the survivors (count and body), start, `controller.status` `ok`.
3. A protected-class vector: a live session's old receipts, the stored observation's receipt, a
   `session.leave` receipt and an `in_progress` receipt all survive past every age.
4. An idle-run vector: nothing qualifies; the store generation is unchanged after the first pass (read the
   meta with a `store` step before and after).
5. The 24 h replay vector: live session, receipt aged past 24 h, same-body replay is `ok` with `replayed`
   true, changed-body replay is `retry_key_reused`; the receipt still exists.
6. Borrowed operations' steps name `urn:agent-bus:contract:envelope:1` as `expect.schema`.

**Files**: `vectors/retention.json` (~800 JSON lines).

**Validation**: `go run ./cmd/contract-test validate --deferred --files vectors/retention.json docs/design/slice-5-contracts`
reports no finding.

### Subtask T018: Frozen-id list and test cover slice 5

**Purpose**: A slice-5 vector cannot vanish with its index row unnoticed.

**Steps**:
1. Insert every slice-5 vector id (all ids in `docs/design/slice-5-contracts/vectors/*.json`, which equal
   the index) into `internal/contracttest/gates/testdata/frozen-vector-ids.txt` in sorted position. Check no
   id collides with a slice-1 id (ids are global across the list).
2. In `frozen_ids_test.go`, add `const sliceFive = "docs/design/slice-5-contracts"` and a package list
   (`sliceOne`, `sliceFive`); make `checkFrozenIDs` read vector ids from each package's `vectors`
   directory (via `readVectorIDs`), report a duplicate id across packages as a failure, and report paths as
   `<package>/vectors/<file>` for slice-5 ids (keep the slice-1 message format unchanged so the existing
   subtests' expected strings still match).
3. Make `copySliceOne`-style setup copy BOTH packages for slice-5 subtests (add `copyPackages(t)`; keep
   `copySliceOne` behaviour for the existing subtests), and make `editFrozenVector`/`requireValidFrozenControl`
   take the package (add parameters or sibling helpers; existing call sites keep slice-1).
4. Add subtest `slice5-removed-with-row`: remove one slice-5 vector (e.g. a `ret-*` id) AND its index row from
   the copied slice-5 package, assert the copied slice-5 package still validates (control), and assert
   `checkFrozenIDs` reports exactly `frozen vector id missing: <id>`.
5. Keep `empty-package` meaningful: with both packages' vector dirs empty, every frozen id is missing.

**Files**: list (+N lines), `frozen_ids_test.go` (+~70 lines; test code, outside the size gate).

**Validation**: `go test -run 'TestFrozenVectorIDs|TestReadFrozenIDsRejects' -v ./internal/contracttest/gates`;
then temporarily delete one slice-5 vector and its index row in your worktree, rerun, see the failure, and
restore (do not leave the deletion).

### Subtask T019: CI wiring (sanctioned ci.yml edit)

**Purpose**: The package is validated and its vectors selected in CI.

**Steps**:
1. In `.github/workflows/ci.yml`, job steps after "Validate slice-1 contracts", add:
   ```yaml
      - name: Validate slice-5 contracts
        run: go run ./cmd/contract-test validate docs/design/slice-5-contracts
   ```
2. In the `vectors` job ("Slice-1 vector gate"), after the slice-1 vector gate step, add a step
   `Vector gate, slice 5 (require zero harness gaps)` running
   `set -o pipefail; go run ./internal/buildgate/vectorgate --bin bin/agent-bus --select all-ci --require-zero-gaps docs/design/slice-5-contracts | tee "$RUNNER_TEMP/vectorgate-slice5.txt"`
   with `shell: bash`, and append its output to the existing summary step (read the second file too, guarded
   by `-f`). Do not rename the job (WP19 owns the job layout and the three-OS matrix).
3. Note in your WP report: this vectorgate step passes only once the product WPs and WP17/WP18 land (it runs
   the built binary); WP04's own acceptance does not run it. The mission PR is the first CI run.
4. Touch nothing else in ci.yml.

**Files**: `.github/workflows/ci.yml` (+~12 lines, sanctioned).

**Validation**: `go run` of each new command line locally (the validate one must exit 0; the vectorgate one is
expected to fail at this stage, which is not a WP04 failure).

### Subtask T020: Full gate exits 0

**Purpose**: SC-001 and FR-001.

**Steps**:
1. Run `go run ./cmd/contract-test validate docs/design/slice-5-contracts` (no `--deferred`).
2. For each finding: if it is in `vectors/retention.json`, fix it; if it is in a WP01/WP02/WP03 file or a
   shared file (coverage of a code another WP's schema lists, an index mismatch, a catalogue entry), STOP and
   report the finding and its file; do not edit that file.
3. Repeat until it exits 0. Record the summary line (`schemas=… vectors=… errors=0`).

**Validation**: exit code 0.

## Acceptance

Runnable with only WP01, WP02 and WP03 merged:

```sh
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-5-contracts    # exits 0
GOTOOLCHAIN=go1.27.4 go run ./cmd/contract-test validate docs/design/slice-1-contracts    # exits 0
GOTOOLCHAIN=go1.27.4 go test ./internal/contracttest/gates/...                             # incl. slice5-removed-with-row
GOTOOLCHAIN=go1.27.4 go build ./... && GOTOOLCHAIN=go1.27.4 go vet ./...
```

The new CI vectorgate step is NOT part of this acceptance (it needs the product WPs). No acceptance step
needs a WP that is not in `dependencies`.

## Definition of Done

- `vectors/retention.json` realizes every `ret-*` id; the full validate exits 0.
- Every slice-5 vector id is in the frozen-id list; the test fails on a slice-5 vector removed with its row.
- ci.yml validates the package and runs vectorgate on it; no other ci.yml change.
- Per-subtask completion recorded with `spec-kitty agent tasks mark-status <Txxx> --status done`.

## Risks

- Concurrent appends by slice 2 to the frozen-id list: sorted inserts only; on conflict, keep both sides.
- Coverage findings belonging to WP02/WP03 files surface only in the full run: STOP and report, never patch
  another WP's file.
- Aged seeding needs the server stopped; order stop, write, start.

## Reviewer Guidance

Reviewer: Claude (Sonnet), at most 2 review rounds (charter lean rule: a finding is a blocker only if it is likely in normal use, or could lose or corrupt data, leak a secret, or cause a security failure; any other edge case is a note with a one-line handling).

- Full validate exit 0 on the slice-5 package, slice-1 still 0.
- The four gate points of ruling 21:39Z are all present.
- The frozen-id list diff is insert-only; no slice-1 id changed.
- ci.yml diff is exactly the two additions.
- Retention vectors show survivors on both sides of each age and a clean reopen.
