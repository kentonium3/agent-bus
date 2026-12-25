---
work_package_id: WP01
title: Contract deltas and freeze row D133 (IC-01)
dependencies: []
requirement_refs:
- FR-010
- FR-002
- FR-004
- FR-005
- FR-007
- FR-008
planning_base_branch: feat/join-from-session
merge_target_branch: feat/join-from-session
branch_strategy: Planning artifacts for this mission were generated on feat/join-from-session. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/join-from-session unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-join-from-session-01MAMWND
base_commit: a7d78664d5cfbaaffc48077cc6a2ed092d2c0a74
created_at: '2026-12-24T21:40:59.160337+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
- T006
phase: Phase 1 - Contracts and foundations
history:
- at: '2026-12-24T21:21:51Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent:
- docs/design/slice-1-contracts/vectors/install-agents.json
- docs/design/slice-1-contracts/vectors/enroll-lead.json
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/freeze.md
- docs/design/slice-1-contracts/surfaces.md
- docs/design/slice-1-contracts/contract-tests.md
- docs/design/slice-1-contracts/schemas/cli/install.configure.response.schema.json
- docs/design/slice-1-contracts/vectors/install-agents.json
- docs/design/slice-1-contracts/vectors/enroll-lead.json
- docs/design/slice-1-contracts/vectors/cli-local.json
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP01 - Contract deltas and freeze row D133

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Publish the changed contract before the code (charter P2): freeze row D133, the amended sentences in `surfaces.md`, the `install.configure` response schema, the CLI table rows and the new vectors. No Go code changes in this WP, and no size cap moves.

Read first, in this order:
- `kitty-specs/join-from-session-01MAMWND/contracts/enroll-menu-d133.md` (the menu rule, the D133 draft row, and the table "Pins and vectors that change").
- `kitty-specs/join-from-session-01MAMWND/contracts/install-configure-agents.md` (grammar, output, schema delta, refusals).
- `kitty-specs/join-from-session-01MAMWND/contracts/launcher-argv.md` (the `claude` command, for the new surfaces section).
- `kitty-specs/join-from-session-01MAMWND/plan.md` IC-01, and `kitty-specs/join-from-session-01MAMWND/research.md` R9, R10, R11, R12.
- `kitty-specs/join-from-session-01MAMWND/spec.md` FR-010, with the dated correction to FR-003 (2026-12-24).

Requirements: FR-010, and the contract side of FR-002, FR-004, FR-005, FR-007, FR-008.

## Branch Strategy

- Planning/base branch: `feat/join-from-session`. Final merge target: `feat/join-from-session`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP01 --agent <name> --mission join-from-session-01MAMWND`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash` (use `git show HEAD:path` or a scratch worktree for baselines).
- Questions for Kent go to the lead, never to Kent directly.

**Amended 2026-12-24 (orchestrator ruling, 2026-12-24; analysis finding F1).** WP01 now also updates the stale D107 sentences in the description of `schemas/cli/enroll.advance.response.schema.json` and regenerates the slice-4b pins (T004, step 7). The earlier text of this prompt said that file was not edited and told the implementer to report to the lead; that no longer holds. Only the description changes; the response shape does not, and `common.schema.json` stays untouched.

## Owned files (exact; disjoint from every other WP)

- `docs/design/slice-1-contracts/freeze.md`
- `docs/design/slice-1-contracts/surfaces.md`
- `docs/design/slice-1-contracts/contract-tests.md`
- `docs/design/slice-1-contracts/schemas/cli/install.configure.response.schema.json`
- `docs/design/slice-1-contracts/vectors/install-agents.json` (new)
- `docs/design/slice-1-contracts/vectors/enroll-lead.json` (new)
- `docs/design/slice-1-contracts/vectors/cli-local.json` (only `cl-enroll-boundary` step 5)
- `internal/contracttest/gates/testdata/freeze-rows.txt` (generated; never hand-edited)
- `internal/contracttest/gates/testdata/frozen-vector-ids.txt`
- `docs/design/slice-1-contracts/schemas/cli/enroll.advance.response.schema.json` (its `description` text only; added by the orchestrator ruling, 2026-12-24)
- `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` (generated; never hand-edited; added by the same ruling)

Not yours, and not edited by this mission: `schemas/common.schema.json`, `vectors/join.json`, `session-offer.json`, `project.json`, `roster.json`, `identity.json`, `cli-attach.json`, the `cli-join-menu-verbatim` vector, the pre-slice-2 baselines, `internal/wake/tools.go`. They pin the server's menu or the common definitions, which this mission leaves alone.

## Tests this WP owns (from the plan's test budget)

| Test or vector | Layer | Risk it guards |
|---|---|---|
| `TestFreezeRows`, `TestFrozenFields` (existing gates; only their pins change) | L4 | A contract change without its row and pin |
| Vector `cl-install-agents` | L3 | The `install configure --agents` output drifts from the schema |
| Vectors `cl-enroll-lead-vacant`, `cl-enroll-lead-held` | L3 | The enrol menu's labels, order and commands drift from D133 |
| `cl-enroll-boundary` step 5 with `--role worker` | L3 | A vector that was determinable becomes a role question under D133 |

No test here guards a security or data-loss case, so nothing is red-first by rule. The new vectors are still written before their code: see T005 for the fail-first evidence.

## Posture (lean-delivery@1, quoted verbatim)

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

---

## Subtask T001 - Freeze row D133 and the two amended rows

**Purpose**: record the contract change in `freeze.md`, in the table "Phase-5 contract changes (slice-2)".

**Steps**:
1. Add row D133 from the draft in `contracts/enroll-menu-d133.md`, section "Freeze row D133 (draft)". Keep the four columns (Item, Change, Location, Reason) and the draft's content. Tighten wording only where a sentence is wrong against the final contracts.
2. Add "**Amended by D133**" to rows D107 and D91, in the style other amended rows use (see how D99 names D107).
3. D91's standalone `install skill` command stays deferred. Say so in D133, as the draft does. Do not edit any slice-6 file.
4. Run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows`, and commit `testdata/freeze-rows.txt` with the row change.

**Files**: `freeze.md`, `testdata/freeze-rows.txt`.

**Validation**:
- [ ] `git diff` of the pin shows exactly three changed rows: D133 new, D107 and D91 changed.
- [ ] `go test ./internal/contracttest/gates/` is green without the update flag.

## Subtask T002 - `surfaces.md`: the enrolment section

**Purpose**: amend the three places D133 names, in "Enrollment: agent-bus enroll advance".

**Steps**:
1. Result section, the sentence "Lead appears only as an explicit `--role lead` command" becomes "Lead appears as a choice only while it is vacant, or as an explicit `--role lead` command".
2. The **Fallback** paragraph under "Requested scope (D107)": add the two D133 cases. With a vacant lead no call defaults to worker. A join that attach opened and that was never scoped gets the `--role worker` command as `next_command` when the lead is held and worker is open. Every other started join keeps today's fallback (no default, `next_command` null).
3. Algorithm step 5, "Menu (`available`)": state the project labels (`P (lead vacant)` or `P`), the project command that names `--role worker` when the shortcut applies, the role order with a vacant lead (`Lead P (vacant)`, the other open roles in the server's order, the wait choice), and that no join is sent by a command that does not name its role.
4. State the four shortcut conditions exactly as `contracts/enroll-menu-d133.md` lists them under "When the worker shortcut applies".
5. Say that the server's join menu, its labels and the wake menu are unchanged.

**Validation**:
- [ ] Each of the three D133 locations reads true against the contract tables "Project boundary" and "Role boundary, no role named".
- [ ] `TestLinks` and the other document gates in `internal/contracttest/gates` are green.

## Subtask T003 - `surfaces.md`: `install configure`, the CLI table and the `claude` section

**Steps**:
1. The `install configure` text in "Local operations": add `--agents`, `--alias`, `--registration-secret-file` and `--model`, the order of work, the registration handoff table, the files written, the existing-file table with `created`, `unchanged`, `repaired` and `replaced`, the backup location (`<client state dir>/skill-backups/<provider>-<12 hex>.md`, outside every skills tree), containment, the alias block and rc file table, the new data members and the three refusal roles. Source: `contracts/install-configure-agents.md`.
2. The CLI table row for `agent-bus install configure`: bring it level with the code first (the plan notes it lags today; compare with the option string in `internal/cli/commands.go`), then add the four new options.
3. Add the CLI table row for `agent-bus claude [args...]`, class operator.
4. Add a new section "Plain session launch (`agent-bus claude`)" from `contracts/launcher-argv.md`: pre-dispatch, the three modes, the pass-through rules, the conversation table, the bus flags and their order, the environment rule, the start rule on each platform, the two fixed messages, and that `--strict-mcp-config` is never added. Add it to the Contents list.
5. Name the known limits in one line each, as research.md lists them. No new behaviour is invented here.

**Validation**:
- [ ] The surfaces text names no behaviour that the three contract files do not have.
- [ ] Nothing in an everyday-class section names the installer (C-003 is about skill and everyday text; `install configure` stays in its admin sections).

## Subtask T004 - The `install.configure` response schema

**Steps**:
1. Apply the schema delta table in `contracts/install-configure-agents.md` ("Output"): `executable`, `registration`, `registration_command`, `claude_config_dir`, `skills`, `alias`, with the stated types, presence rules and closed members.
2. `backup` is allowed only with `result` `replaced`. `registration_command` only with `registration` `missing`. `alias.line` is absent with `state` `unavailable`.
3. Add `skill`, `skill_backup` and `rc_file` to the `role` list of this schema's own refusal branch only.
4. Keep today's required members and the pairing of the two wake members. Without `--agents` a response of today must still validate.
5. `code` also admits every code `identity.register` can return, when `--registration-secret-file` is used. Read the refusal branch of `identity.register.response.schema.json` for the list.
6. Do not edit `common.schema.json`. If a definition you need is missing there, define it inside this schema.
7. **The enrol schema description (orchestrator ruling, 2026-12-24).** In `schemas/cli/enroll.advance.response.schema.json`, rewrite only the `description` sentences that state D107's worker default and fallback, so they match D133: a first call defaults a missing role to worker only while the project's lead is held or not published; while the lead is vacant nothing is defaulted and the result stops at the role choice; once a join has started, a missing role is still never defaulted, except that an attach-opened join that was never scoped gets the `--role worker` command as `data.next_command` when the lead is held and worker is open. Change no other sentence, no property, no `required` list and no shape. Then run `go test ./internal/contracttest/gates/ -run '^TestSlice4bContractPins$' -update-slice4b-pins` and commit the pin with the schema change.

**Validation**:
- [ ] `go run ./cmd/contract-test validate docs/design/slice-1-contracts` is green.
- [ ] The existing `cl-install`, `cl-install-conversation` and `cl-install-tuple` vectors still validate against the schema.
- [ ] The slice-4b pin diff shows exactly one moved line, the `enroll.advance` line. `TestSlice4bContractPins` is green without the update flag.
- [ ] `git diff` of the enrol schema shows a change inside `description` only.

## Subtask T005 - Vectors, the frozen-id list and `contract-tests.md`

**Steps**:
1. `vectors/install-agents.json`, vector `cl-install-agents`: `install configure --agents claude,codex` in the harness's scratch home gives the new fields; a repeat gives code `unchanged` and `result` `unchanged` for both skills. Model the file on `cl-install` in `cli-local.json` (surface `cli`, the `subst` entries for the trust-root and bearer files).
   - The harness gives each actor its own `HOME` and passes neither `SHELL`, `CLAUDE_CONFIG_DIR` nor `ZDOTDIR` (`internal/contracttest/run/cli.go`, `baseEnv`). So the skills land under the actor's scratch home, and the alias member depends on the platform. Put every path and the whole `alias` member in the step's `ignore` list, or assert only what is the same on Linux, macOS and Windows. The slice-1 vectors run on all three.
   - Do not pass a registration secret in the vector. Without one, a profile with no base credential answers `registration` `missing` with `registration_command`. Check which the operator actor has, and assert that.
2. `vectors/enroll-lead.json`, vectors `cl-enroll-lead-vacant` and `cl-enroll-lead-held`:
   - vacant: two open projects, one with a vacant lead. Project boundary: label `P (lead vacant)` for that one. Then `--project P`: role boundary with `Lead P (vacant)` first, the other open roles, the wait choice, and `next_command` null.
   - held: the project choice of a project whose lead is held carries `--role worker` (fresh, unscoped join).
   - The vacant-lead vector owns the role-menu behaviour. Reuse an existing fixture where one fits (`fixtures/project.json` publishes a lead nobody holds). Each step's `note` names the risk it guards.
3. `vectors/cli-local.json`, `cl-enroll-boundary` step 5: add `--role worker` to the argv and keep its acknowledgement assertion. Change nothing else in the file; the slice-4b pin covers only `cl-launch-seat-workspace` there, and that pin line must not move.
4. Add the three new ids to `internal/contracttest/gates/testdata/frozen-vector-ids.txt`, in the file's order rule (read `frozen_ids_test.go`).
5. `contract-tests.md`: add the two new vector files with their rows, and amend the `cl-enroll-boundary` row if its text names the call.
6. **Fail-first evidence**: build a `contractclock` binary from the WP base and run the slice-1 vectors with the vectorgate command from `.github/workflows/ci.yml` (the slice-1 job). `cl-enroll-boundary` must pass. The three new vectors must fail, and only at the D133 assertions (unknown option `--agents`, missing label, missing `--role worker`). Save the failing step names for the hand-off. A new vector that fails anywhere else has a fixture or harness mistake: fix it now.

**Validation**:
- [ ] `go run ./cmd/contract-test validate docs/design/slice-1-contracts` is green.
- [ ] `TestFrozenVectorIDs` is green.
- [ ] The hand-off lists, per new vector, the step that fails on the base and why.

**Edge cases**:
- If the harness cannot express a state a vector needs (a held lead, two projects), use an existing harness action; do not add harness code in this WP. If none fits, say so in the hand-off and narrow the vector; WP05 then covers the gap in `TestEnrollMenuLeadVacancy`.

## Subtask T006 - Gates

Run the gates below. This WP changes no Go package, so the size gate must report every package unchanged.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines. `launcher` and `contract` must equal their cap exactly; every other package must not exceed its cap.

- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// measured +N: <reason>` comment in the row's existing style.
- Never raise a cap ahead of its code, and never touch another package's row.
- The cap rows are the one file shared between work packages. It is not in this WP's `owned_files`; the edit to your own row is the sanctioned out-of-map edit. Record it in the hand-off with the measured count.
- Expected delta for this WP: none. If the size gate moves, something outside the owned files changed: stop and report it.

## Freeze pins (the freeze-pin rule)

This WP edits `freeze.md`, so the rule applies here.

- After any `freeze.md` row change, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin (`internal/contracttest/gates/testdata/freeze-rows.txt`) in the same commit. Never hand-edit the pin.
- If a file pinned by the slice-4b pins changes (`internal/contracttest/gates/testdata/slice4b-contract-pins.txt` lists them), run `go test ./internal/contracttest/gates/ -run '^TestSlice4bContractPins$' -update-slice4b-pins` and commit the pin. `common.schema.json` is on that list and is not edited by this mission. `enroll.advance.response.schema.json` is on it too: this WP, and only this WP, edits it, and only its description (T004, step 7; orchestrator ruling, 2026-12-24).
- The pin diff must show only the rows this mission means to change: in the slice-4b pin, exactly one moved line, the `enroll.advance` line. Any other moved line is a finding: stop and report it.

## Safety rules (every one applies)

- Never print the environment: no `env`, `printenv`, `set` or `os.Environ` dump, in a shell, a test log or a failure message. Check one named variable, set or not, and nothing more.
- Never read credential, bearer, token or stage files. Tests make their own sentinel values in a temporary directory.
- Installer and launcher tries happen only in a throwaway HOME, with scratch `AGENT_BUS_CLIENT_DIR`, `CLAUDE_CONFIG_DIR`, `ZDOTDIR` and rc files under that HOME. In Go tests use `t.TempDir()` and `t.Setenv` for every one of these, so no test can reach the real profile.
- No live host change. Never touch the real `~/.claude`, `~/.agents`, `~/.codex` or shell rc files, and never the live bus or its files.
- Cite issues as `agent-bus#N`, never as a bare number with a hash sign, in code, comments, commits and the hand-off.

## Gates before `for_review`

Run all of these in the lane worktree, and report each result in the hand-off. A gate you cannot run is named with the reason; it is never reported as passed.

Use this toolchain prefix for every Go command (shown once, as `<GO>`):

```sh
PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local nice -n 19 go
```

1. `gofmt -l .` prints nothing. `<GO> vet ./internal/contracttest/... ./docs/design/slice-1-contracts/...` is clean.
2. Targeted tests of the touched packages: `<GO> test -p 16 -count=1 ./internal/contracttest/... ./docs/design/slice-1-contracts/...`.
3. Anything that counts the touched packages:
  - `go run ./cmd/contract-test validate docs/design/slice-1-contracts`
  - `<GO> test -count=1 ./internal/contracttest/gates/` (freeze rows, frozen fields, frozen ids, links, slice-4b pins)
  - `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate` (must show no change)
  - `<GO> test -count=1 ./internal/wake/ ./internal/cli/` (the surface and command-table tests read these documents' neighbours)
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit (scoped `git add` of the files you changed; no `git add -A`), `spec-kitty agent tasks mark-status <T...> --status done --mission join-from-session-01MAMWND` for your subtasks, and move the WP to `for_review`.

## Definition of Done

- [ ] Row D133 is in `freeze.md`; D107 and D91 say "Amended by D133"; the freeze-row pin is regenerated and committed.
- [ ] `surfaces.md` carries the amended enrolment text, the `install configure` text, both CLI table rows and the new `claude` section.
- [ ] The schema validates today's responses and the new members; `common.schema.json` is untouched.
- [ ] The enrol schema's description matches D133, its shape is unchanged, and the slice-4b pin is regenerated with one moved line.
- [ ] Three new vectors exist, are in the frozen-id list and in `contract-tests.md`; `cl-enroll-boundary` step 5 names `--role worker`.
- [ ] Fail-first evidence for the three new vectors is in the hand-off.
- [ ] All gates above are green; no size cap moved.

## Risks and reviewer guidance

- **Pinned description.** The description of `schemas/cli/enroll.advance.response.schema.json` restated D107's default and fallback, which D133 makes false. By the orchestrator ruling, 2026-12-24, this WP rewrites those sentences only and regenerates the slice-4b pins. A change to the schema's shape, or a second moved pin line, is a finding.
- **Platform-dependent vector output.** Paths and the alias member differ by platform. A vector that passes on Linux only is a defect.
- **Scope.** Reviewers check that nothing outside S1 and S2 entered the contract (C-007): no `install skill` command, no Codex launcher, no seat counts in labels.
- Reviewers check the pin diffs line by line: only D133, D107 and D91 in the freeze-row pin; the slice-4b pin diff shows exactly one moved line, the `enroll.advance` line.
