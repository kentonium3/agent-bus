---
work_package_id: WP01
title: D136 and slice-1 contract text (IC-1)
dependencies: []
requirement_refs:
- FR-009
- FR-010
planning_base_branch: feat/codex-bus-tools
merge_target_branch: feat/codex-bus-tools
branch_strategy: Planning artifacts for this mission were generated on feat/codex-bus-tools. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/codex-bus-tools unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-codex-bus-tools-no-prompts-01MAXA94
base_commit: 3ece09bffc4139601f0ea49bcf476c440c2536c8
created_at: '2026-12-28T04:08:48.319312+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
phase: Phase 1 - Contracts first
agent: claude
history:
- at: '2026-12-28T04:00:08Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/surfaces.md
- internal/contracttest/gates/testdata/freeze-rows.txt
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP01 - D136 and slice-1 contract text (IC-1)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> plan.md governs this prompt. Where plan.md's earlier text and its fold sections differ, the latest fold wins: "Post-plan review r2 folds (2026-12-28)", then "Orchestrator rulings on the r1 fold", then "Post-plan review r1 folds".

## Objective

Publish the contract for this whole mission before any Go change (charter P2): a new freeze-log row **D136** that amends D134, the "Amended by D136" marker on D134, and the slice-1 `surfaces.md` text for both the Codex entry and the new refusal `location_not_writable`. Regenerate the freeze-row pin. **Text only: no schema, catalogue, vector or Go file.**

**D136 is written once, complete.** No later WP may edit it (plan *Shared pin files*). If you cannot write a decision in full from the plan, stop and tell the lead; do not leave a placeholder.

Read first, in this order:
- `kitty-specs/codex-bus-tools-no-prompts-01MAXA94/plan.md`: Summary, Decisions A to E, *Post-plan review r1 folds* (all eight items), *Orchestrator rulings on the r1 fold*, *Post-plan review r2 folds (2026-12-28)*.
- `research.md` sections *A* (Decision A), *B* (Decision B and the classifier facts), *C* (Decision C), *D133/D134 amendment* (with its r2 notes), *E* (probe).
- `data-model.md` (all three entities) and `contracts/catalogue-entry.json`, `contracts/codex-entry.toml`.
- The current D133, D134 and D135 rows in `docs/design/slice-1-contracts/freeze.md` (`:375-377`), for form and length.
- `tasks.md` *Ownership* and *Two plan points*.

Requirements: FR-009, FR-010 (delivered by the recorded R1 ruling plus the existing ratchet `internal/wake/tools_test.go:56-62`).

## Owned files

- `docs/design/slice-1-contracts/freeze.md` (D136 row, D134 marker)
- `docs/design/slice-1-contracts/surfaces.md` (*The entry* table and *Reinstall* paragraph at about `:4280-4291`; the new code's text near the existing `unsafe_location` client-file text, about `:3100-3194`)
- `internal/contracttest/gates/testdata/freeze-rows.txt` (regenerated, never hand-edited)

Nothing else. `surfaces.md` was given to WP01 only while tasking (tasks.md *Ownership*); WP02 does not edit it.

## Security properties (state them; this WP fixes them in the contract)

- **Pre-approval**: exactly 23 tools get `approval_mode = "approve"` when the operator has not set them (the two join tools plus 21), `wake_configure` is held out, operator values are never overwritten, no sandbox, network or rules key is written.
- **Location safety (C-004)**: the accepted set of client locations does not change; an owner, mode, type or link failure stays `unsafe_location`; only the errno of a mutating call under a participant-marked `Local` becomes `location_not_writable`.

## Subtasks

### T001 - Write freeze row D136

**Purpose**: one row that records every decision of the mission, so the code WPs implement a frozen contract.

**Where**: `freeze.md`, table *Phase-5 contract changes (slice-2)*, a new row `| D136 | ... |` immediately after D135 (`:377`). Follow D134 and D135's form: date and mission first (`2026-12-28, codex-bus-tools-no-prompts (mission codex-bus-tools-no-prompts-01MAXA94); amends D134`), then bold-labelled parts.

**Content, every item required** (research *D133/D134 amendment* plus the folds):
1. **Pre-approval list.** The 23 names in order: `join_form`, `join_acknowledge`, then the 21 in descriptor order (`message_send`, `message_reply`, `reply_to_bus`, `message_read`, `message_ack`, `message_plan`, `message_delivery`, `message_reconcile`, `work_assign`, `work_begin`, `work_defer`, `work_finish`, `work_cancel`, `work_read`, `project_roster`, `session_status`, `governance_acknowledge`, `governance_inspect`, `governance_status`, `program_status`, `wake_status`). Held out: `wake_configure` (Kent's ruling of 2026-12-27, final). One list in the installer; a later ruling moves one name.
2. **Present is kept.** A present `[mcp_servers.agent-bus.tools.<t>]` subtable keeps its value, with or without `approval_mode`, any value, any name (served, held or unknown); a bare subtable stays bare, so that tool still prompts. An absent subtable for a listed name is appended with `approve`, in list order, after the present ones. Opt-out: `approval_mode = "prompt"`; deleting the subtable lets the next configure add `approve` again. On `replaced` and `replaced_legacy` comments and blank lines inside the entry are dropped and spacing is normalised; the backup keeps the old text.
3. **Operator default refused.** A `default_tools_approval_mode` (or any other main-table key the installer does not write) in our entry stays refused `unsafe_location`, role `codex_config`, reason `unsupported_form`, before any write. So are dotted-key and inline-table tool values in our entry.
4. **`replaced_legacy` fold.** The legacy Python entry is replaced whole, but its present `tools.<t>` subtables are kept as for `replaced`.
5. **Known limit (post-plan r2 N5), one line**: on `replaced_legacy`, a legacy entry's `default_tools_approval_mode`, and any tool value written as a dotted key or inline table, is dropped, not refused; only `[...tools.<t>]` subtables are kept; the backup keeps the old text.
6. **readOnlyHint ruling R1.** Any lasting server write counts; every bus read renews the caller's session lease; so no tool gets `readOnlyHint`. Descriptors stay as D134 froze them; D134's "only these two carry annotations" stands; `internal/wake/tools_test.go:56-62` is the ratchet. Record that an interim R2 ruling (ten read tools get the hint) was reversed on 2026-12-28 and why: the hint would remove the Codex prompt for read tools outside the installer's list, on every existing install at binary upgrade, and would change the effect of an operator's `auto` or `writes`. Pre-approval stays one control.
7. **The new code.** `location_not_writable`, catalogue code 87 (86 -> 87): status `refused`, exit 2, `http` null, retry false, owner `cli`, `data: {"role": <role>}` with role `bearer_store`, `config` or `attempts` (the attempt store reports `attempts` for both of its directories). Message and next step exactly as `contracts/catalogue-entry.json`. Raised only when **both** hold: the `Local` is marked as a participant's (only for `message.send`, `message.reply`, `message.ack`, `message.reconcile`, `work.assign`, `work.begin`, `work.defer`, `work.finish`, `work.cancel`, `governance.acknowledge`, `session.join`, `enroll.advance`), and the error is the `syscall.Errno` EROFS, EACCES or EPERM of the mutating call itself (open for write or create, mkdir, rename, write) at the bearer store (its client config directory create included) or the attempt store. Never from `Stat`/`Lstat`, an owner, mode, type or link check (they wrap `os.ErrPermission`, not an errno), fsync, unlink, `WriteConfig`, attach, enrol-request, policy or channel files, or an unmarked `Local` (seat, launcher, status line, Claude, hosted, install, the MCP servers, `wake.configure`). Unix only; Windows keeps `unsafe_location` (known limit). The 12 slice-1 CLI response schemas of the marked operations list the code; `mcp-tools.schema.json`, slice-4, slice-4a, slice-5 and slice-6 schemas do not change. Accepted locations unchanged (C-004). The swap between check and open is a recorded known limit.
8. **D133 unchanged.** Exactly: "D133 is unchanged, its attach-fallback stderr line included" (post-plan r2 N2), and D133's provider-settings exception from D134 is unchanged (C-003).
9. **Removal unchanged**: no removal path touches `config.toml`; the new subtables are part of the installer's entry.
10. **FR-005 probe**: `codex exec --json` on codex-cli 0.171.0, entry generated from the installer's planner and converted mechanically to `-c` overrides under the server name `agent-bus-probe`; pass rule: every MCP event used as evidence names `agent-bus-probe`, each pre-approved call returns an agent-bus envelope, `wake_configure` reports that approval is required. Evidence is saved with the mission's review records (WP02 runs it after this row lands; tasks.md *Two plan points*). Do not quote results.
11. **Known limits**: commands with no MCP tool (program read, session refresh and leave, capacity, commitments, the wait commands, event reporting) cannot be run by a Codex seat on the supported route; the skill tells it to tell the operator and stop. Codex's read-only sandbox can read the client credential files (accepted by Kent, same-user trust boundary; docs only, C-005). Interactive TUI, macOS and Windows behaviour of the probe are untested.
12. **Files changed**: name them by area: `internal/install/codexconfig.go`; `internal/cli` (`config.go`, `bearers.go`, `attempts.go`, `render.go`, `enroll.go`); `internal/contract`; slice-1 `catalogue.json`, `schemas/envelope.schema.json`, the 12 CLI schemas, `surfaces.md`, `contract-tests.md`, vector `cl-location-not-writable` in `vectors/cli-local.json`; the mirrors in `internal/wake`; the Codex skill; `docs/operator/codex.md`.

**NFR-003**: no bearer value, token path or store file name (`bearers.json`, attempt or lock file names) in the row. Name directories generically ("client config directory", "client state directory").

**Validation**: every item above is present; the row reads as one decision table cell like D135.

### T002 - Mark D134 amended

Append to D134's last cell the marker in the form the log already uses (see how D133's row carries "**Amended by D134** (2026-12-26): ..."): "**Amended by D136** (2026-12-28): " plus one clause naming what changed (the Codex entry pre-approves 23 tools, `wake_configure` held out; refused participant writes report `location_not_writable`). No other change to D134.

### T003 - slice-1 `surfaces.md` installer text

- *The entry* table row for `approval_mode` (about `:4286`): replace "Every other tool keeps Codex's normal approval" with the 23-name rule: `"approve"` in `[mcp_servers.agent-bus.tools.<t>]` for the two join tools and the 21 listed tools when the subtable is absent; nothing for `wake_configure`; refer to D136 for the list.
- *Reinstall* paragraph (about `:4288-4291`): keep the existing sentences; add that a present subtable keeps its value (bare stays bare), absent listed subtables are appended with `approve`, and the legacy entry keeps its present subtables (D136).

### T004 - slice-1 `surfaces.md` text for the new code

Near the existing client-file `unsafe_location` text (about `:3100-3194`, the bearer store and config directory paragraphs), add a short paragraph: for the 12 participant operations, a mutating call at the bearer store or attempt store that fails with EROFS, EACCES or EPERM refuses `location_not_writable` with `data.role`; every check failure stays `unsafe_location`; Unix only; see D136. Keep it to the facts in D136 item 7. No file names.

### T005 - Regenerate the pin and run the gates

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows
```

Then the test command (below). Commit `freeze-rows.txt` with the row. Never hand-edit the pin.

## Test command

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go test -p 16 ./...
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go test -p 16 -tags hostedintegration,contractclock ./internal/contracttest/...
```

Both must be green. This WP changes no Go file, so `gofmt -l .` must print nothing (run it anyway before handing off). This WP writes no new test; if you find you need one, it must name the risk it guards (posture rule 2).

## Posture (quote verbatim to any reviewer or test author)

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

## Branch strategy

Planning branch `feat/codex-bus-tools`; final merge target `feat/codex-bus-tools`. The execution worktree is allocated per computed lane from `lanes.json`. Implement with:

```bash
spec-kitty agent action implement WP01 --agent claude --mission codex-bus-tools-no-prompts-01MAXA94
```

## Definition of Done

- D136 present with items 1 to 12; D134 marked; `surfaces.md` both sections; `freeze-rows.txt` regenerated.
- Both test commands green; `gofmt -l .` empty.
- No file outside the owned list changed.

## Risks

- A decision missing from D136 cannot be added later (frozen once). Re-read plan's three fold sections against your row before handing off.
- A store file name or token path in contract text (NFR-003).

## Reviewer guidance

Check D136 item by item against plan.md and research.md; check item 8's exact wording; check no file name appears; check `freeze-rows.txt` was regenerated, not edited.
