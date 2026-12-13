---
work_package_id: WP07
title: Fix-forward docs - importer notes and fresh-start procedure (FR-010 doc part)
dependencies: []
requirement_refs:
- FR-010
- C-001
- C-002
- C-004
planning_base_branch: feat/estate-cutover
merge_target_branch: feat/estate-cutover
branch_strategy: Planning artifacts for this mission were generated on feat/estate-cutover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/estate-cutover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-estate-cutover-01M9ND6C
base_commit: 57841cb9b40c7ce06688a7c1216118bc0b2f589a
created_at: '2026-12-12T16:32:56.010873+00:00'
subtasks:
- T031
- T032
- T033
- T034
agent: codex
history:
- at: '2026-12-12T15:57:40Z'
  actor: claude-opus-5.5 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/design/fresh-start.md
- internal/contracttest/gates/testdata/fr016/missing/docs/design/target-design.md
- internal/contracttest/gates/testdata/fr016/noted/docs/design/target-design.md
execution_mode: code_change
owned_files:
- docs/design/fresh-start.md
- docs/design/data-model.md
- docs/design/slice-plan.md
- docs/design/target-design.md
- internal/contracttest/gates/fr016_test.go
- internal/contracttest/gates/testdata/fr016/**
role: implementer
tags: []
tracker_refs: []
---

# WP07: Fix-forward docs - importer notes and fresh-start procedure (FR-010 doc part)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Objective

The lead ruled a **fresh start**: no importer, no reverse export, no carry-back (C-001). The design
docs still describe a cutover importer in places the superseded-note gate does not reach. This WP
makes the design docs match that ruling (FR-010, documentation part). The contract-wording part of
FR-010 is WP01. This WP:

1. Extends the existing superseded-note gate (`TestFR016`) so it also flags "importer" passages,
   and so it reads `docs/design/target-design.md`.
2. Adds the existing superseded note wherever the extended gate asks.
3. Publishes a **generic** fresh-start procedure, `docs/design/fresh-start.md`, with no
   machine-specific detail (C-004). The machine-specific runbook stays in the private operations
   repository.

It reuses the gate that already owns superseded guidance. It does not rewrite the frozen design
text.

## Context

Read first, under `kitty-specs/estate-cutover-01M9ND6C/`:
1. `tasks.md`: the renumbering table. plan.md calls this WP "WP08".
2. `research.md`: the grounding fact "The superseded-note gate", and decision R-9 ("Docs").
3. `spec.md`: FR-010, C-001, C-002 and C-004, and the "Assumptions" bullets on the fresh start.
4. `plan.md`: the IC-09 concern ("Fix-forward documentation") and its risk "machine-specific
   detail in a public doc".

Code and doc anchors (base `main` `90ecc09a`):
- `internal/contracttest/gates/fr016_test.go`:
  - `supersededNote` is `"Superseded by fix forward (program charter \u00a79 item 15, 2026-11-28); removed in phase 6."`;
  - the patterns are `reverseExport` (`(?i)reverse\s+export`) and `rollingBack`
    (`(?i)rolling_back`);
  - `checkFR016` scans only `docs/design/data-model.md` and `docs/design/slice-plan.md`;
  - the rules: a passage hit needs the note as the first non-blank line after its heading, and a
    table hit needs the note two lines above the table;
  - `TestFR016` runs `checkRealTree` plus two controls, `testdata/fr016/missing` and
    `testdata/fr016/noted`.
- `internal/contracttest/gates/gates_test.go:19-45`: `checkRealTree` and `checkControl`. A control
  directory must contain **every** file `checkFR016` reads, or `readFile` records a failure.
- "importer" hits on `main`:
  - `docs/design/target-design.md:67,1258,1282,1288,1296` (the size budget's "cutover importer");
  - `docs/design/data-model.md:101,621,719,752,877,892,901,1150,1344` and more. Some already sit
    under a superseded note, because they share a heading with "reverse export".

## Standing rules (binding)

- Commit only in this WP's lane worktree. Never commit on `kitty/mission-*`. Run no Spec Kitty
  command yourself.
- No live host changes (C-011). Never print the process environment.
- **Public-repo hygiene, critical here:** `fresh-start.md` is generic. It has no hostnames, IPs,
  tailnet names, machine labels, hat names, real project or session names, local paths, or
  private-repository paths. Say "the bus host", "a Windows machine", "a macOS machine" and "the
  private operations repository". Run `go run ./cmd/hygiene` before push.
- Write issues as agent-bus#NNN, never as a bare number.
- `gofmt -l .` must print nothing before every push.
- **Size caps (lead ruling):** the gate is test code, and the docs do not count. Record "no
  product size delta".
- **Freeze rows:** none. These are not contract files.
- Add notes; do not rewrite or delete frozen design passages.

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

## Go environment

```sh
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off
go version   # must print go1.27.4
```

If the default `go` is older, put a Go 1.27.4 toolchain first on `PATH`, for example the one in
your module cache's toolchain directory. Never download one.

## Subtasks

### Subtask T031: `docs/design/fresh-start.md`

**Purpose:** one public, generic procedure for moving an estate to a fresh Go bus.

**Content** (headings plus short numbered steps, about 60 to 120 lines):
1. **Scope and rule.** The Go bus starts empty. Nothing is imported or carried back: no history,
   bindings, credentials, cursors, obligations or receiver journals (C-001). Approved
   configuration is recreated explicitly. There is no cutover journal engine (C-002).
2. **Freeze and drain** the old bus. Participants finish or hand off their open work, with the
   evidence recorded outside the bus.
3. **Snapshot** the old bus's state for the record (read-only archive). It is never read by the Go
   bus.
4. **Fresh Go root.** `controller configure` and `controller start` on a new root; check
   readiness.
5. **Fresh identities.** Issue new registrations and register each agent. No old credential is
   reused.
6. **Governance.** Publish each project's governance export and configure each program (with
   `role_filter` where needed).
7. **Install the skill** per provider and hat with `agent-bus install skill`. Preview first, list
   every other discovery root in `--check-roots`, and apply with `--yes`.
8. **Re-enrol** each session through the skill: `enroll advance`, then acknowledge.
9. **Restart participants** with `agent-bus launch print [--resume]`.
10. **Verify:** sessions, wake, one work round trip and one program round trip.
11. **Recovery:** stop the new participants, restore the Go root from a `controller snapshot`
    taken before the first write, or return to the old bus while it is still intact. Name the
    point after which returning is no longer possible.
12. **Retire** the old bus after acceptance.

End with a link to the private operations repository's runbook, described in words only ("the
machine-specific runbook lives in the private operations repository"). Give no path.

Write every command in `agent-bus ...` form, with no machine values. Read the command table before
writing an option.

### Subtask T032: Extend `checkFR016`

**Steps:**
1. Add a pattern, `importer := regexp.MustCompile(`(?i)\bimporters?\b`)`, to the scanned list.
   - Keep `reverseExport` and `rollingBack`.
   - Do not match "import" alone. It is a common word in design text.
2. Add `docs/design/target-design.md` to the file list.
3. **Controls.** Every file `checkFR016` reads must exist in both control trees.
   - Add `testdata/fr016/missing/docs/design/target-design.md` with an importer passage and an
     importer table, both without notes.
   - Add `testdata/fr016/noted/docs/design/target-design.md` with the same content, with notes.
   - Extend the `missing` control expectations in `TestFR016`, so the new violations are counted
     and named:
     `checkControl(t, checkFR016, "fr016/missing", "passage missing superseded note", "table missing superseded note", ...)`.
   - `checkControl` checks the count, so give the full expected list.
4. Name the risk in a comment: "importer or reverse-export guidance survives without a superseded
   note and misleads cutover work (C-001)".

**Files:** `fr016_test.go` (about +5 to +10 lines) and four testdata files (two new; the existing
ones change only if their expectations need it).

### Subtask T033: Add notes where the gate asks

**Steps:**
1. Run `go test ./internal/contracttest/gates -run TestFR016 -v`, and list every real-tree
   violation.
2. For each one, add the **exact** `supersededNote` line:
   - for a passage: as the first non-blank line after its heading;
   - for a table: two lines above it, followed by a blank line.

   Where a heading already carries the note, nothing is needed.
3. If a hit falls in a place where a note would read wrongly, rephrase only that sentence so it
   no longer says "importer". Record each such rephrasing in the handoff. Examples: a sentence in
   `target-design.md`'s budget arithmetic that only names the importer as a past budget line, or
   a glossary-style mention.
4. Never delete design sections.
5. Rerun until the real tree is clean.

### Subtask T034: Verify and review the wording

**Steps:**
1. Run `go test ./internal/contracttest/...`. Other gates may read the same docs, for example
   link checks.
2. Check that no Markdown link is broken by the edits. Use the repository's link check, if a gate
   exists: `grep -rn "func Test.*Link" internal/contracttest`.
3. Run `go run ./cmd/hygiene`, and read `fresh-start.md` once for machine detail.
4. Run the untagged `go test ./...` once.

## Verification (literal commands)

```sh
gofmt -l .
go test ./internal/contracttest/gates -run TestFR016 -v
go test ./internal/contracttest/...
go test ./...
go run ./cmd/hygiene
```

## Definition of Done

- The driver records T031 to T034 done.
- `docs/design/fresh-start.md` exists. It is generic and hygiene-clean, and it covers drain,
  snapshot, fresh root, fresh identities, governance, skill install, re-enrolment, launch, verify,
  recovery and retirement, with no import.
- `checkFR016` scans the three docs for the reverse-export, `rolling_back` and importer patterns.
  The controls include `target-design.md` and the importer cases.
- The real tree passes `TestFR016`, and any rephrasings are listed in the handoff.
- The untagged suite is green.

## Risks

| Rank | Risk | Mitigation |
|---|---|---|
| plausible | Machine-specific detail leaks into `fresh-start.md` | Placeholders only; hygiene; the reviewer reads the whole file |
| plausible | The `importer` pattern over-matches and forces many notes | Word-boundary regex; the handoff lists the hit count |
| plausible | The control trees miss `target-design.md`, so the gate fails on read | T032 step 3 adds both files |
| rare | A note lands inside a frozen hash-pinned doc | These docs are not in the slice pins; check `slice4b-contract-pins.txt` once |

## Reviewer Guidance

- Read `fresh-start.md` in full against C-001, C-002 and C-004. There must be no import step, no
  journal engine, and no machine detail.
- Check that the gate's control expectations list every new violation, and that the real tree
  passes.
- Check that each rephrasing keeps its sentence's meaning.
- **Reviewer:** Claude (Opus or Sonnet, per the plan's routing), never the implementer's model.
  Record the model and the date. Paste the lean posture block verbatim into the review prompt.
  This is a docs and tooling WP, so expect one review round.

## Implementation command

```bash
spec-kitty agent action implement WP07 --agent codex --mission estate-cutover-01M9ND6C
```

## Branch Strategy

- **Planning base and final merge target:** `feat/estate-cutover`.
- **Worktrees:** allocated per computed lane from `lanes.json`. This WP is in plan lane B, the
  afternoon of day 2 (Mon 12-14).
- Never commit on `kitty/mission-*`; commit only in this WP's lane worktree.
- **Cut order:** at the noon checkpoint on 12-15, if WP08 cannot start, this WP moves to the
  follow-on PR. That needs the lead's approval and the SC-005 edit.
