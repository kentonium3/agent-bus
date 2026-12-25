---
work_package_id: WP07
title: Integration, caps and the PR report (IC-07)
dependencies:
- WP01
- WP02
- WP03
- WP04
- WP05
- WP06
requirement_refs:
- FR-010
- C-001
- C-002
- C-005
- C-006
- C-007
- SC-001
- SC-002
- SC-004
- SC-007
planning_base_branch: feat/join-from-session
merge_target_branch: feat/join-from-session
branch_strategy: Planning artifacts for this mission were generated on feat/join-from-session. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/join-from-session unless the human explicitly redirects the landing branch.
subtasks:
- T038
- T039
- T040
- T041
- T042
phase: Phase 4 - Integration
history:
- at: '2026-12-24T21:21:51Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/buildgate/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP07 - Integration, caps and the PR report

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

On the integrated branch: re-measure every size cap, run all vectors and gates, run the quickstart in a scratch HOME, do the lean audit, and write the PR report with the notes the plan requires.

Read first:
- `kitty-specs/join-from-session-01MAMWND/quickstart.md` (all five sections).
- `kitty-specs/join-from-session-01MAMWND/plan.md` IC-07, "Size caps" and "Test budget".
- `kitty-specs/join-from-session-01MAMWND/spec.md` SC-001 to SC-007, C-002, C-005, C-006.
- The hand-offs of WP01 to WP06 (measured cap deltas, out-of-map edits, anything parked).

Requirements: FR-010; C-001, C-002, C-005, C-006, C-007; SC-001, SC-002, SC-004, SC-007.

## Branch Strategy

- Planning/base branch: `feat/join-from-session`. Final merge target: `feat/join-from-session`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP07 --agent <name> --mission join-from-session-01MAMWND`
- Work only in the lane worktree that command gives you. Never commit to the mission branch directly.

## Roles and workflow limits

- **Implementer**: Fable 5.2. **Reviewer**: a different model, assigned by the lead. A review by the implementing model does not count.
- Run no Spec Kitty command beyond what the WP lifecycle needs (claim, `mark-status`, move to `for_review`). Do not run tasks, analyze, accept, consolidate or any mission-level command.
- Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command fails or behaves unexpectedly, stop and tell the lead the exact command and output. Do not work around it.
- Never push to `main`, never `git stash` (use `git show HEAD:path` or a scratch worktree for baselines).
- Questions for Kent go to the lead, never to Kent directly.

## Owned files (exact; disjoint from every other WP)

- `internal/buildgate/gates_test.go` (re-measure only: a row moves here only if the integrated count differs from the sum of the per-WP raises, and then by the measured value with the reason)

The PR report is not a repository file. Write it to a durable file outside the repository (not under a temporary directory), and give its path in the hand-off; the lead puts it in the PR description.

This WP writes no product code. If a gate fails because of a defect in another work package's code, do not fix it here: report it to the lead with the failing command and output.

## Tests this WP owns (from the plan's test budget)

| Check | Layer | Risk it guards |
|---|---|---|
| `TestSizeGate` on the integrated branch | L4 | A cap that covers more than its code, or an exact row that drifted in a merge |
| The full gate set (T039) | L3, L4 | Work packages that pass alone and fail together |
| Quickstart sections 1 and 2 in a scratch HOME | manual | The installed binary does not do what the tests say (SC-001, SC-004, SC-005, SC-006) |
| Quickstart section 3, with the real providers | manual, by the operator | One `/agent-bus` in the picker, coexistence with a second MCP server, the numbered exchange, `$agent-bus` in Codex (SC-001, SC-002, SC-004, SC-007) |

No new automated test is written here, so nothing is red-first.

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

## Subtask T038 - Re-measure the caps

**Steps**:
1. Run `<GO> test -count=1 -v -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate` on the integrated lane.
2. Compare each measured count with its cap: `launcher` and `contract` must be equal; `cli`, `install` at their measured values; `membership` (7228), `wake` (3330), `contract` (1752) and `platform` (2085) unchanged from the base.
3. If a row is above its measured count (a cap raised too far) or the merge changed a count, set the row to the measured value, with the reason, in one commit.
4. Record the table for the PR report: package, cap at base, measured now, delta, the plan's estimate, and one line of reason where the overrun is more than a few lines (lean rule 6).

## Subtask T039 - The full gate set

Mirror CI. Copy each command from `.github/workflows/ci.yml` rather than retyping it, and use the project's CI-faithful recipe for the reported results (pinned toolchain and binaries, `nice -n 19`; ask the lead for its path if you do not have it).

1. `gofmt -l .` empty; `<GO> vet ./...`; `<GO> test -p 16 ./...`.
2. `<GO> test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire`.
3. `<GO> test -count=1 -tags hostedintegration,contractclock` for the packages CI names with both tags (combined-tag files exist; see ci.yml).
4. `go run ./cmd/contract-test validate` for the slice-1, 4, 4a, 5 and 6 packages.
5. The real-binary vectorgate for slice 1 with the flags its CI job uses. All vectors green, with `cl-install-agents`, `cl-enroll-lead-vacant`, `cl-enroll-lead-held` and `cl-enroll-boundary` named in the result. Run the other slices' vectorgates as CI does.
6. `<GO> test -count=1 ./internal/contracttest/gates/`: freeze rows, frozen fields, frozen vector ids and the slice-4b pins, with no update flag.
7. Cross-compile check: `GOOS=windows` and `GOOS=darwin` `<GO> vet ./...`.

Report zero product failures or the exact failures. Never describe a failure as "baseline". A gate you cannot run locally is named with the reason.

## Subtask T040 - Quickstart sections 1 and 2, scratch HOME

**Steps**:
1. Follow quickstart.md exactly: a new empty directory for `HOME`, scratch `AGENT_BUS_CLIENT_DIR` and `CLAUDE_CONFIG_DIR`, a scratch `ZDOTDIR` and rc file. A test bus on its own root and port supplies the origin (an isolated Go bus; never the live bus, never the Python bus).
2. Section 1: the install on a blank profile, the repeat, the replaced skill with its backup outside `skills/`, the `repaired` mode, and the alias from a directory with a space in its name.
3. Section 2: the eight launcher lines, with a fake `claude` on the path that records its args and the one variable `AGENT_BUS_CONVERSATION`.
4. Check the client state directory: one `claude/<ref>.json` per attached start, mode 0600, no credential in it.
5. Every secret is passed by file path. None is typed, printed or pasted into the report. Do not print the environment at any point.
6. Record each line of the quickstart as pass or fail, with what was seen, for the PR report.

## Subtask T041 - Quickstart section 3: the operator's checks

Section 3 needs a signed-in provider, so the operator runs it, in the scratch HOME.

**Steps**:
1. Prepare the scratch HOME from T040 so the eight steps of section 3 can be run as written, and write the steps as a short checklist with the exact commands and what to look for.
2. Send the checklist to the lead, marked as waiting on the operator. Do not run a signed-in provider yourself, and do not point any step at the real `~/.claude`, `~/.agents` or `~/.codex`.
3. Record the results as they come back. Step 3.2 (a hand-made `commands/agent-bus.md`): one entry means nothing to do; two entries are reported to the lead as a conflict before the mission is called done. The installer never deletes that file.
4. If the results are not back when the rest is done, move the WP to `for_review` with section 3 marked "waiting on the operator" in the hand-off. The lead decides whether the mission closes without it. Never report these checks as passed on the strength of the automated tests.

## Subtask T042 - Lean audit and the PR report

**Lean audit (rule 6)**: list any machinery that no test and no normal use reaches, and cut it or name it. Record each cap overrun against the plan's estimate with its reason.

**The PR report carries, at least**:
1. What the mission delivers, in operator words: one install command, `agent-bus claude`, the offered alias, the project-then-role menu.
2. **`claude --continue` and `claude --resume` without an id start without the bus.** Claude only decides which conversation it is after it has started, so the launcher cannot attach the channel. The operator sees one line saying so. To continue a conversation with the bus, use `claude --resume <id>`. (Use these words; they are quickstart.md section 5.)
3. The exact edit to the operator's own `claude` shell wrapper (D2, C-005). Kent's dotfiles are not edited by this mission; the report gives the edit. Read the wrapper only if the lead gives you its text; otherwise state the edit in general form (the wrapper calls `agent-bus claude "$@"` where it called `claude "$@"`) and say that the lead confirms it against the file.
4. What to do with more than one Claude config tree (C-006): run the install once per tree, with `CLAUDE_CONFIG_DIR` set to it. Name the exact command form.
5. The result of quickstart step 3.2 (one entry or two), or "waiting on the operator".
6. The cap table from T038, the gate results from T039, and the quickstart results from T040 and T041.
7. Known limits, one line each, from research.md and the spec.
8. Sanctioned out-of-map edits made by each work package, as their hand-offs recorded them.
9. Which model implemented and which reviewed each work package, with the date.

## Size caps (the cap rule)

Caps live in `internal/buildgate/gates_test.go`. The gate counts non-test `.go` lines. `launcher` and `contract` must equal their cap exactly; every other package must not exceed its cap.

- Raise a cap only by the measured delta of this WP, in the same commit as the code, with a `// measured +N: <reason>` comment in the row's existing style.
- Never raise a cap ahead of its code, and never touch another package's row.
- The cap rows are the one file shared between work packages. It is not in this WP's `owned_files`; the edit to your own row is the sanctioned out-of-map edit. Record it in the hand-off with the measured count.
- This WP adds no code, so it raises nothing. It only sets a row to its measured value when the integrated count differs.

## Freeze pins (the freeze-pin rule)

This WP is not expected to edit `freeze.md` or a pinned file. If it must, the rule is:

- After any `freeze.md` row change, run `go test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commit the pin (`internal/contracttest/gates/testdata/freeze-rows.txt`) in the same commit. Never hand-edit the pin.
- If a file pinned by the slice-4b pins changes (`internal/contracttest/gates/testdata/slice4b-contract-pins.txt` lists them), run `go test ./internal/contracttest/gates/ -run '^TestSlice4bContractPins$' -update-slice4b-pins` and commit the pin. `common.schema.json` is on that list and is not edited by this mission. `enroll.advance.response.schema.json` is on it too: only WP01 edits it, and only its description; the response shape is unchanged. WP01 regenerates the slice-4b pin for it, so that one moved line comes from WP01 and is not a finding here (amended 2026-12-24, orchestrator ruling, 2026-12-24).
- The pin diff must show only the rows this mission means to change. Any other moved line is a finding: stop and report it.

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

1. `gofmt -l .` prints nothing. `<GO> vet ./...` is clean.
2. Targeted tests of the touched packages: `<GO> test -p 16 -count=1 ./...`.
3. Anything that counts the touched packages:
  - The whole of T039 is this WP's counted set
4. One untagged `<GO> test -p 16 ./...` over the whole module, green, before the WP is called verified.

Then commit (scoped `git add` of the files you changed; no `git add -A`), `spec-kitty agent tasks mark-status <T...> --status done --mission join-from-session-01MAMWND` for your subtasks, and move the WP to `for_review`.

## Definition of Done

- [ ] Every cap equals its measured count on the integrated branch (`launcher` and `contract` exactly), and the table is in the report.
- [ ] The full gate set is green, or each failure is reported to the lead with its command and output.
- [ ] Quickstart sections 1 and 2 ran in a scratch HOME, line by line, with results recorded.
- [ ] The section 3 checklist went to the lead; its results are recorded, or marked as waiting on the operator.
- [ ] The lean audit is done; the PR report exists outside the repository and carries the nine items above.
- [ ] No live host was changed (C-002) and Kent's dotfiles were not edited (C-005).

## Risks and reviewer guidance

- **A claim without a run.** Every pass in the report names the command that produced it. Reviewers spot-check two.
- **Scratch only.** Any quickstart step that could reach the real profile is a stop condition, not a judgment call.
- **Two picker entries** in step 3.2 is a real product question for the lead, not something to fix in this WP.
- This WP may end with an empty diff when every cap is already exact. Say so plainly in the hand-off.
