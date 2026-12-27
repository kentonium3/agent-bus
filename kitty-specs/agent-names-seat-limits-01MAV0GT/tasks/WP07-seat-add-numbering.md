---
work_package_id: WP07
title: Seat add numbering, checkpoint resume and hosted disable (IC-07)
dependencies:
- WP05
requirement_refs:
- FR-011
planning_base_branch: feat/agent-names-seat-limits
merge_target_branch: feat/agent-names-seat-limits
branch_strategy: Planning artifacts for this mission were generated on feat/agent-names-seat-limits. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/agent-names-seat-limits unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-agent-names-seat-limits-01MAV0GT
base_commit: ee1189c62b9d24b707b0923c490d6c365bd8299d
created_at: '2026-12-27T11:58:36.354376+00:00'
subtasks:
- T045
- T046
- T047
- T048
- T049
phase: Phase 4 - Clients
agent: claude
history:
- at: '2026-12-27T07:00:43Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/install/
create_intent: []
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/install/seatadd.go
- internal/install/seatadd_test.go
- internal/install/hosted_feature.go
- internal/install/hosted_feature_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP07 - Seat add numbering, checkpoint resume and hosted disable (IC-07)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`, agent `claude`) and follow its guidance before reading the rest of this prompt.

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `authoritative_surface`.

---

> Research 3.4 option (c) is ruled (P2), with the r1 finding 11 fold (resume before numbering) and the r2 finding 7 fold (hosted disable accepts `attended`).

## Objective

1. `install seat add` without `--seat` names the seat `<machine>-<project>-<role>-<N>`, N = 1 + the highest `n` over every seat id ending in `-<project>-<role>-<n>` in `seat list --all`. An explicit `--seat` is unchanged. WP05's server bump keeps the counter at or above what the client picks.
2. Before numbering, a rerun resumes an unfinished local checkpoint with the same recipe, so an interrupted add never moves to a new number.
3. The hosted-disable check accepts `attended` as a known backend, so a bus with joins can still disable the hosted backend.

Read first: `plan.md` D-8, D-12, "Known limits" (the same-machine and two-machine races); `research.md` 3.4 and the folds for 3.4 (r1) and 1.5 (r2); `research-postplan-r1.md` finding 11; `research-postplan-r2.md` finding 7.

Requirements: FR-011.

## Context (anchors verified 2026-12-27)

- Today's default name is `want.Project + "-" + want.Role + "-" + want.Machine` (`internal/install/seatadd.go:92-94`), which does not fit the new pattern; it is replaced.
- The name keys the checkpoint directory and its lock: `local.SeatDir(want.Seat)` (`seatadd.go:113`; `SeatDir` is `filepath.Join(l.stateDir, "seats", seat)` at `internal/cli/operator_profile.go:53`), the lock at 118-122.
- `provisionSeat` (126) reads `provision.json` (128), refuses a changed recipe (`!p.sameRecipe(want)`, 135), and treats `Step == "approved"` as finished (174, 199); `sameRecipe` at 202-204.
- The first `seat.configure` is at `seatadd.go:373`; after it succeeds the seat list shows N.
- `checkDisable` returns `could_not_check` on any backend other than `terminal` or `hosted` (`internal/install/hosted_feature.go:373-374`); the hosted-blocker predicate follows at 376-378.

## Branch Strategy

- Planning/base branch: `feat/agent-names-seat-limits`. Final merge target: `feat/agent-names-seat-limits`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP07 --agent <name> --mission agent-names-seat-limits-01MAV0GT`

## Subtask T045 - Tests, written first

**Steps** (reuse the fakes in `seatadd_test.go` and `hosted_feature_test.go`; read both first). Each test has a `// Risk:` comment.
1. `TestSeatAddNumberedDefault`: with no `--seat`, a fake `seat list --all` holding `example-m-example-proj-worker-2`, a retired `example-m-example-proj-worker-5`, another machine's `example-n-example-proj-worker-6` and an unrelated `example-proj-worker-example-m`, the add names the seat `example-m-example-proj-worker-7` and configures that id; an explicit `--seat example-desk` is unchanged. Risk: FR-011 (a default name outside the pattern, or a reused number).
2. `TestSeatAddResumesCheckpoint`: a state directory holds an unfinished `provision.json` (step not `approved`) for `example-m-example-proj-worker-3` with the same recipe (project, role, machine, backend, repo); the list now shows `-3`. The rerun resumes `-3` with its conversation and retry keys and does not read the list for a number. A finished (`approved`) checkpoint or a different recipe is not resumed. Risk: r1 finding 11 (an interrupted add strands its clone and checkpoint under a new number).
3. `TestCheckDisableAcceptsAttended`: a snapshot with an `attended` seat and a quiet `hosted` seat does not block disable; a live hosted seat still blocks it; an unknown backend is still `could_not_check`. Risk: r2 finding 7 (every join blocks the hosted disable).
4. Run them on the base and record the failures.

## Subtask T046 - Resume before numbering

**Steps**:
1. When `opts["seat"]` is empty, first scan `<stateDir>/seats/*/provision.json` through the same owner-file reader `provisionSeat` uses. A checkpoint whose step is not `approved` and whose recipe matches (`sameRecipe` against a `want` with no seat) is resumed: `want.Seat` is its seat, and the run continues into the lock and `provisionSeat` as today.
2. Read only those files; a directory that is not a seat checkpoint is skipped. More than one matching checkpoint is `state_conflict` with both paths (rare; the operator discards one with the existing `--discard`).
3. An explicit `--seat` skips the scan.

## Subtask T047 - The numbered default

**Steps**:
1. Otherwise call `seat.status` with `menu=true&all=true` (the `seat list --all` read, operator bearer, as the CLI does) and compute `N = 1 + max n` over ids ending in `-<project>-<role>-<n>` (positive decimal, no leading zero, non-empty prefix); `N = 1` when there is none. The name is `<cfg.Machine>-<project>-<role>-<N>`.
2. A name over 48 characters is refused with the existing usage refusal shape and a message naming the limit (the slug check at `seatadd.go:97` already refuses it; make sure the message is the 48-character one).
3. A same-machine race with a join between this read and the configure is refused `state_conflict` by the server (`seats.go:307-309`); a rerun takes the next number. Known limit, no defence.
4. Do not move the lock: the name still comes before the lock, as today.

## Subtask T048 - Hosted disable

**Steps**: in `checkDisable`, accept `attended` alongside `terminal` and `hosted`. The hosted-blocker predicate is unchanged. `HostedSeatSnapshot` (server) keeps listing join seats; that is right (WP05 filters only the default seat menu).

## Subtask T049 - Caps and gates

Raise `install` by the measured delta (about +25), with the reason.

## Tests this WP owns

| Test | Risk it guards |
|---|---|
| `TestSeatAddNumberedDefault` | a default name outside the pattern, or a reused number (FR-011) |
| `TestSeatAddResumesCheckpoint` | an interrupted add moves to a new number (r1 finding 11) |
| `TestCheckDisableAcceptsAttended` | a bus with joins cannot disable the hosted backend (r2 finding 7) |

## Size caps

Caps live in `internal/buildgate/gates_test.go` (owned by WP08). Edit only the `install` row, by the measured delta, with the reason, in the same commit as the code. WP06 runs in parallel and touches only `wake` and `cli`.

## Standing rules for the implementer (every one applies)

- **gofmt before every commit**: `gofmt -l .` prints nothing.
- **Toolchain.** `<GO>` is

  ```sh
  PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local TMPDIR=/home/kgale/agent-notes/consol-tmp nice -n 19 go
  ```

  and every `go test` runs with `-p 16`.
- **Tests before `for_review`**: the targeted tests of what you changed, plus anything that counts it (caps, pins, frozen ids, links); the touched packages again with `-tags hostedintegration,contractclock` together (combined-tag files exist); then one untagged `<GO> test -p 16 ./...` over the module. A gate you cannot run is named with the reason, never reported as passed.
- **Test values** start with `example-`.
- **No live bus or host calls.** No live bus, controller, host, account, or real `~/.claude`, `~/.codex` or `~/.agents` file. Tests use `t.TempDir()` and `t.Setenv`. Never print the environment; never read credential, bearer or token files.
- **Freeze rows.** A WP that touches a `freeze.md` row runs `<GO> test ./internal/contracttest/gates/ -run TestFreezeRows -update-freeze-rows` and commits the pin in the same commit. Never hand-edit a pin.
- **Issue references** are written `agent-bus#N`, never a bare number after a hash sign.
- **Workflow.** Run no Spec Kitty command beyond the WP lifecycle (claim, `mark-status`, move to `for_review`). Never hand-edit `lanes.json`, `status.json` or `status.events.jsonl`. If a Spec Kitty command refuses or behaves unexpectedly, tell the lead the exact command and output before running even a printed remedy. Commit with a scoped `git add` of the files you changed (no `git add -A`). Never push to `main`; never `git stash`. Questions for Kent go to the lead.

In addition: tests never touch the real `~/.claude`, `~/.codex`, `~/.agents` or a real state directory. The installer fixtures pin `HOME` and `CODEX_HOME`; use them.

## Gates before `for_review`

1. `gofmt -l .` prints nothing; `<GO> vet ./internal/install/...` clean; `GOOS=windows <GO> vet ./internal/install/...` clean.
2. `<GO> test -p 16 -count=1 ./internal/install/`.
3. `<GO> test -p 16 -count=1 -tags hostedintegration,contractclock ./internal/install/`.
4. `<GO> test -count=1 -run 'TestSizeGate|TestLinkedModules|TestImportGraph' ./internal/buildgate`.
5. One untagged `<GO> test -p 16 ./...`, green.

Then `spec-kitty agent tasks mark-status T045 T046 T047 T048 T049 --status done --mission agent-names-seat-limits-01MAV0GT` and move the WP to `for_review`.

## Definition of Done

- [ ] The three tests were seen failing on the base and are green.
- [ ] A no-name add resumes a matching unfinished checkpoint, otherwise names the seat from `seat list --all`.
- [ ] An explicit `--seat` behaves as before.
- [ ] `checkDisable` accepts `attended`.
- [ ] `install` cap raised by the measured delta; untagged, tagged and Windows vet runs green.

## Risks

- **Numbering before resuming (likely to be tempting).** The list already shows the interrupted seat, so the rerun would pick N+1.
- **Reading a non-checkpoint file as one (rare).** Skip anything that does not parse as a seat provision.
- Known limits: two machines adding one pair at the same moment can take the same N with different prefixes; a same-machine race with a join refuses, and a rerun takes the next number.

## Reviewer guidance

- Check the resume scan runs only without `--seat`, matches the full recipe, and skips `approved` checkpoints.
- Check the suffix match is the same rule as WP02's seeding and WP05's bump.
- Check `checkDisable` still blocks a live hosted seat.

## Review routing and posture

- **Implementer**: Fable 5.2 (`claude-fable-5-2`). **Per-WP reviewer**: Claude Opus 5.5 (reviewer-renata), a same-vendor review, recorded as such in the review record.
- Every reviewer and test-author prompt for this WP quotes the posture block below verbatim.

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

**Review bar (verbatim):** Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round.
