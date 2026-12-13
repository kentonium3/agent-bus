---
work_package_id: WP08
title: Tranche-1 integration and close
dependencies:
- WP01
- WP02
- WP03
- WP04
- WP05
- WP06
- WP07
requirement_refs:
- FR-003
- FR-004
- SC-003
- SC-006
- NFR-006
- C-003
- C-005
- C-006
- C-007
- C-008
- C-009
- C-010
- C-011
planning_base_branch: feat/estate-cutover
merge_target_branch: feat/estate-cutover
branch_strategy: Planning artifacts for this mission were generated on feat/estate-cutover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/estate-cutover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-estate-cutover-01M9ND6C
base_commit: acd7dc3702a12525a6001d929e2ac08466510148
created_at: '2026-12-12T21:48:03.190290+00:00'
subtasks:
- T035
- T036
- T037
- T038
- T039
agent: codex
history:
- at: '2026-12-12T15:57:40Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/buildgate/
create_intent: []
execution_mode: code_change
owned_files:
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP08: Tranche-1 integration and close

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

This is the single place where the shared counters move and the tranche is proven whole:

1. **Merge** WP01 to WP07 in this lane. **Measure** each component's non-test line delta, and
   **raise each cap in `internal/buildgate/gates_test.go` by exactly that delta**, with the reason
   (C-006, ED-13; the lead's size-cap ruling).
2. **Renumber** the provisional freeze rows D88 and D89 after `main`'s last row at merge time, and
   re-pin (C-005).
3. Run the **joined candidate**: every CI slice gate, with CI's flags and expected counts, the
   tagged suites, and the buildgate tests. Nothing reaches `main` red.
4. **Record the FR-003 and FR-004 evidence.** Private PR A (autostart on Go contracts, in the
   private operations repository) is merged, and the tranche-1 isolated rehearsal receipt exists.
   This WP is where this mission maps FR-003 and FR-004, because their code lives in another
   repository (C-003).
5. **Write the known limitations and the lean audit** for the PR body and the handoff.

This WP adds no product behaviour.

## Context

Read first, under `kitty-specs/estate-cutover-01M9ND6C/`:
1. `tasks.md`: the renumbering table. plan.md calls this WP "WP09", and calls WP02 to WP07 by
   their old numbers.
2. `plan.md`:
   - "Freeze rows and size caps by tranche" (the tranche-1 column);
   - "Separate deliverables: two kitty-light PRs" (PR A only);
   - "Operations deliverables";
   - "Critical path" and the noon checkpoint on 12-15;
   - "Known limitations";
   - "Lean posture" and "Charter relation";
   - the amendment section.
3. `quickstart.md`: "Joined candidate" and "Isolated rehearsal, tranche 1".
4. `spec.md`: FR-003, FR-004, SC-003, SC-005, SC-006, NFR-006, C-003, C-005, C-006 and C-011, and
   the amendment.

Anchors (base `main` `90ecc09a`; re-read them on the merged tree):
- `internal/buildgate/gates_test.go:31-52`: the `budgets` slice. Each entry has a trailing comment
  listing measured raises. WP02 added `internal/governance/admission` to `serverEdges`; keep it.
- **Base measurements on `main`:**

  | Component | Lines | Cap |
  |---|---|---|
  | governance | 1,358 | 1,396 |
  | membership | 5,316 | 5,318 |
  | messaging | 2,875 | 2,943 |
  | api | 2,122 | 2,134 |
  | cli plus `cmd/agent-bus` | 7,714 | 7,714 |
  | wake | 2,370 | 2,404 |
  | install | 8,423 | 8,469 |

  The `contract` budget is exact; tranche 1 should not change it.
- `docs/design/slice-1-contracts/freeze.md`: the Decisions table. The pin is
  `internal/contracttest/gates/testdata/freeze-rows.txt`, regenerated with `-update-freeze-rows`.
- `.github/workflows/ci.yml`: every job's exact commands, flags and expected counts.
  - `FORMAT2_PIN` (line 12);
  - the slice-1 vectorgate (about line 144);
  - the slice-4a vectorgate (about line 308);
  - the slice-4 counts (`passed (82)`, about line 405);
  - the `hostedintegration` and `contractclock` suites (lines 41, 46 and 347-380).

## Sanctioned out-of-map edits

| File (owner) | Edit | Rationale |
|---|---|---|
| `docs/design/slice-1-contracts/freeze.md` (WP01) | Renumber D88 and D89 to the next free numbers after `main`'s last row, and update their cross-references in `surfaces.md` (WP01's "corrected by D88" sentences) and in slice-6 `surfaces.md` | C-005 |
| `internal/contracttest/gates/testdata/freeze-rows.txt` (WP01) | Regenerate the pin | C-005 |
| `docs/design/slice-1-contracts/surfaces.md`, `docs/design/slice-6-contracts/surfaces.md` (WP01) | Only the D-number references changed by the renumbering | C-005 |

Record each hunk in your handoff.

## Standing rules (binding)

- Commit only in this WP's lane worktree. Never commit on `kitty/mission-*`. Run no Spec Kitty
  command yourself. The driver handles merges between lanes, if the lane model needs them.
- No live host changes (C-011). Never touch the Python bus, a live Go root, an installed client,
  a provider home, any Codex home, or any bearer, token or state file. Never print the process
  environment.
- **The rehearsal is operations work** on an isolated root, hat and port on the bus host, under the
  standing go for isolated Go checks (quickstart). This WP does **not** run it; a worker named by
  the lead does. This WP only records its receipt.
- Write issues as agent-bus#NNN, never as a bare number. Public-repo hygiene: no local paths,
  hostnames, IPs, machine labels or private-repository paths in any committed file or handoff
  text. Refer to evidence as "private operations repository commit `<short SHA>`". Run
  `go run ./cmd/hygiene` before push.
- `gofmt -l .` must print nothing before every push.
- **Never raise a cap by more than the measured delta.** Never lower an unrelated cap. Never
  "round up".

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

Charter relation: amendment 2 says a cap rises "in the same commit" as the growth. The lead's
ED-13 ruling moves every tranche-1 raise into this WP, by measured delta.

## Go environment

```sh
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
go version   # must print go1.27.4
```

If the default `go` is older, put a Go 1.27.4 toolchain first on `PATH`, for example the one in
your module cache's toolchain directory. Never download one.

## Subtasks

### Subtask T035: Merge, measure, and raise the caps

**Steps:**
1. Confirm the lane holds WP01 to WP07 merged, from the lane base the driver gives you. Run
   `go build ./...`.
2. Run `go test ./internal/buildgate -run TestSizeGate -v`, and record the measured lines per
   component.
3. Compare them with the base table above and with each WP's handoff deltas. Investigate any
   mismatch: a delta that no WP reported means an unreported change.
4. For each component over its cap, raise `max` to the measured value. Do not edit components that
   fit. Append to that entry's trailing comment, in the existing style:
   `estate-cutover WPnn: <reason>, +N measured`. Use the **new** WP numbers.
   - **Expected:**
     - install +195 to +285 (WP06);
     - cli +1 to +3 (WP06's define line);
     - wake +20 to +40 (WP03);
     - api +5 to +15 (WP04);
     - messaging -15 to +25 (WP02 minus, WP04 plus);
     - governance +20 to +45 (WP02).
   - Membership shrinks; leave its cap.
5. If the tranche total is far outside +225 to +410, write one line in the handoff with the
   reason. NFR-006's 800 to 1,500 estimate covered both tranches, so an under-run needs no action
   (plan, "Scale/Scope").
6. Run `go test ./internal/buildgate -run 'TestSizeGate|TestLinkedModules|TestImportGraph|TestRoleAdmissionGuard|TestLeadGuard' -v`.
   All must be green.

### Subtask T036: Renumber freeze rows

**Steps:**
1. `git fetch` the remote `main`, read-only: `git show origin/main:docs/design/slice-1-contracts/freeze.md`.
   Find its last Decisions row number L.
2. If L is D87, D88 and D89 stand: verify and re-pin. Otherwise renumber D88 to D(L+1) and D89 to
   D(L+2) in `freeze.md`, and in every cross-reference: `grep -rn "D88\|D89" docs internal`.
3. Regenerate the pin with
   `go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows`, and commit.
4. If `main` moves again before the PR merges, the driver reruns this subtask. Say so in the
   handoff.

### Subtask T037: The joined-candidate run

**Steps:** in this lane worktree, with everything merged:
1. Build the candidate and the format-2 secondary binary exactly as CI does: `-tags
   contractclock`, with the format-2 pin built from `git archive` into an owner-only directory
   outside the repository.
2. Run **every** slice vectorgate CI runs (slices 1, 4, 4a, 5 and 6), with CI's flags, and grep
   CI's expected count lines (for example `passed (82)` for slice 4). Copy the commands from
   `.github/workflows/ci.yml`; do not paraphrase them.
3. Run the tagged suites as the CI jobs do (`hostedintegration`, `contractclock`), skipping only
   steps that need live hosted credentials, and say which.
4. Run the untagged `go test ./...`. It must now be fully green, including `TestSizeGate`.
5. Run `gofmt -l .` and `go run ./cmd/hygiene`.
6. Any red blocks this WP. Report the failing id and step to the lead, and do not patch another
   WP's code here. A fix goes back to the owning lane, or into a fix commit the lead routes.
7. Record the candidate binary's SHA-256. The tranche-1 rehearsal uses this exact build (T038).

### Subtask T038: FR-003 and FR-004 evidence (private PR A, rehearsal)

**Purpose:** this mission's record of the autostart work, which lands in the private operations
repository (C-003, SC-003, SC-006).

**Steps:**
1. Confirm that private PR A is **merged**:
   - its post-plan point-cut (paula-patterns and debugger-debbie) and its pre-merge point-cut
     (reviewer-renata and Codex, or the different-model Claude fallback) are recorded in that
     repository;
   - its existing autostart tests are unchanged and green (FR-004);
   - its new launcher scenario against a stub Go bus is green (FR-003, SC-003).

   Get the facts from the lead or the PR A owner. Do not open or edit that repository yourself
   beyond a read.
2. Confirm that the **tranche-1 isolated rehearsal receipt** exists (quickstart, "Isolated
   rehearsal, tranche 1"):
   - it was run on this WP's candidate binary (the SHA-256 from T037), or on a later build of the
     same tree;
   - it covers the skill install preview, apply, unchanged rerun and shadow refusal; enrolment by
     the skill alone; one work round trip; one correlated reply; one program send and read; and
     PR A's fixtures against the isolated bus.
3. Run the existing secret scanner over PR A's fixture output and the rehearsal output, and record
   a zero-hit result (NFR-001). Also record the private operations repository commits for the
   estate census and the cutover runbook (SC-006 c and d), in the same commit-SHA-only form, or
   state that they are not yet committed.
4. Record both in the handoff as "private operations repository commit `<short SHA>`", with the
   date. Give no URL, path, hostname or machine label.
5. **If any of these is not yet done** when the rest of this WP is complete, do not mark T038 done
   and do not fake it. Hand off with T038 open, and state what is missing. The lead decides whether
   the WP waits or the mission records the evidence at acceptance. The plan's schedule has PR A
   merging and the rehearsal running on 12-15 and 12-16.

### Subtask T039: Known limitations and the lean audit

**Steps:**
1. Write the PR body section "Known limitations" from plan.md's list, keeping only the items that
   apply to tranche 1:
   - one delivery over the cap at page size 1;
   - the reduced page size persists until restart;
   - the installer does not discover provider roots.

   Drop the observer items; they moved to the follow-on mission.
2. **Lean audit** (posture rule 6), in the handoff and the PR body:
   - list any machinery that is untested or outside normal use, and cut it or justify it;
   - record overruns (size, schedule, review rounds) with their reasons;
   - list the measured cap raises from T035.
3. Make the PR body close agent-bus#173, agent-bus#174, agent-bus#175 and agent-bus#176 with
   closing keywords (SC-005), except any issue whose WP the 12-15 checkpoint moved out.
4. List what moved to the follow-on mission: FR-005, FR-006, NFR-003, NFR-007 and SC-004, the
   observer contracts and server, and private PR B. If the 12-15 checkpoint moved WP04 or WP07,
   list them too.

## Verification (literal commands)

```sh
gofmt -l .
go test ./internal/buildgate -run 'TestSizeGate|TestLinkedModules|TestImportGraph|TestRoleAdmissionGuard|TestLeadGuard' -v
go test ./internal/contracttest/gates -run 'TestFreezeRows$' -update-freeze-rows   # then commit the pin
go test ./internal/contracttest/...
go test ./...
go run ./cmd/hygiene
# plus every CI slice vectorgate and tagged suite, copied from .github/workflows/ci.yml
```

## Definition of Done

- The driver records T035 to T039 done. T038 only when the evidence exists.
- The caps are raised by exactly the measured deltas, with reasons, and `TestSizeGate` is green.
- The freeze rows are numbered after `main`'s last row, and the pin is regenerated.
- Every CI slice gate and tagged suite is green on the joined candidate. The untagged suite is
  fully green. Hygiene is clean.
- The private PR A merge and the tranche-1 rehearsal receipt are recorded as evidence for FR-003,
  FR-004, SC-003 and SC-006(a, b).
- The known limitations and the lean audit are written for the PR body.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| likely | `main` moves, so the freeze numbers collide | T036; the driver reruns it before the PR merges |
| likely | A cap is raised by more than the measured delta, or an unreported delta appears | T035 step 3 cross-checks the handoffs |
| plausible | The joined candidate is red on an OS-specific gate (Windows install paths) | Report the failing step; the fix routes to the owning lane |
| plausible | PR A or the rehearsal slips past this WP | T038 step 4: hand off with T038 open; the lead decides |

## Reviewer Guidance

- Recompute each cap delta from the measured output. Each raise must equal its delta, and each
  comment must name the WP and the reason.
- Check that the freeze numbers follow `main`'s last row, and that every reference moved.
- Read the joined-candidate evidence: every CI gate, with CI's counts.
- Check that the FR-003 and FR-004 evidence is real, and that it carries no machine detail.
- **Reviewer:** Claude (Opus or Sonnet, per the plan's routing), never the implementer's model.
  Record the model and the date. Paste the lean posture block verbatim into the review prompt.
  This is a tooling and integration WP, so expect one review round.

## Implementation command

```bash
spec-kitty agent action implement WP08 --agent codex --mission estate-cutover-01M9ND6C
```

## Branch Strategy

- **Planning base and final merge target:** `feat/estate-cutover`.
- **Worktrees:** allocated per computed lane from `lanes.json`. This WP is in plan lane A, from
  noon on Tue 12-15, after WP06's review. The mission review, the post-merge Codex review, the PR
  into `main` and the three-OS CI follow it.
- Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.

## Correction 2026-12-12 (evening), per the lead's ruling 19:04Z (WP06 deferred)

Ruling: the program lead, bus discussion "Rulings: defer WP06 (A) and off-path items (B)",
2026-12-12 19:04Z, under Kent's decision D5 (cutover on 2026-12-13). See the evening amendments in
spec.md, plan.md and tasks.md. **This section overrides the earlier text of this prompt where they
conflict.** The frontmatter is unchanged.

**(a) Scope of the merge.** WP06 (`install skill`, FR-002) is canceled and moves to the follow-on
mission. This WP merges **WP01 to WP05 and WP07 only**. The frontmatter still lists WP06 as a
dependency; the canceled dependency is treated as satisfied. Leave the frontmatter as it is.
Wherever the Objective, T035 step 1 or the Definition of Done says "WP01 to WP07", read
"WP01 to WP05 and WP07".

**(b) T035 expectations.** There are no install or cli deltas from WP06. Strike the expected
"install +195 to +285 (WP06)" and "cli +1 to +3 (WP06's define line)" lines. The expected tranche
total in step 5 is about **+30 to +125** lines, not +225 to +410. Cap raises cover only measured
deltas: if install or cli measures no growth, their caps are not touched.

**(c) T038 step 2.** Replace the four install-skill checks (preview, apply, unchanged rerun,
shadow refusal) with: plain-copy assembly of the WP05 files per quickstart's evening note, then
enrolment by the skill alone; one work round trip; one correlated reply; one program send and
read; PR A's fixtures. The receipt must still name the candidate binary's SHA-256 from T037.

**(d) T039 step 1.** Drop the limitation "the installer does not discover provider roots". Add
"install skill deferred to the follow-on (FR-002)"; the cutover installs the skill files by a plain
copy step.

**(e) NFR-001.** NFR-001 is also evidenced by T038 step 3 (the secret scan over PR A's fixture
output and the rehearsal output, which includes the plain-copied skill). Record it in the handoff
as NFR-001 evidence. The frontmatter `requirement_refs` stay unchanged.

**(f) New sanctioned out-of-map edit.** Add this row to "Sanctioned out-of-map edits":

| File (owner) | Edit | Rationale |
|---|---|---|
| `docs/design/fresh-start.md` (WP07) | Step 7 (lines about 67-68): replace the two `agent-bus install skill ...` command lines and the instruction around them with "install the agent-bus skill files (an `install skill` command follows in a later release)" | The cutover binary has no `install skill` command (FR-002 deferred); a public doc must not offer a command the binary lacks (C-012) |

Record this hunk in your handoff with the others. Re-run `go test ./internal/contracttest/gates -run TestFR016`
after the edit.

**(g) Branch strategy.** "after WP06's review" becomes "after WP07's approval".
