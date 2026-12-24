---
work_package_id: WP06
title: Acceptance, integrated verification and design status
dependencies:
- WP02
- WP03
- WP04
- WP05
requirement_refs:
- FR-011
- SC-001
- SC-002
- SC-003
- SC-004
- NFR-001
- NFR-003
- C-003
- C-008
planning_base_branch: feat/seat-questions
merge_target_branch: feat/seat-questions
branch_strategy: Planning artifacts for this mission were generated on feat/seat-questions. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-questions unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-seat-questions-01MAK6B2
base_commit: 3021084407d7341c07e2de5ed2def23cdd56d55b
created_at: '2026-12-24T09:03:01.799174+00:00'
subtasks:
- T030
- T031
- T032
- T033
phase: Phase 4 - Acceptance
history:
- at: '2026-12-24T05:24:59Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: docs/design/
create_intent:
- docs/acceptance/seat-questions-stage-a.md
execution_mode: code_change
model: fable
owned_files:
- docs/design/state-machines.md
- docs/acceptance/seat-questions-stage-a.md
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP06 - Acceptance, integrated verification and design status

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-questions-01MAK6B2`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP06 --note "..."`.

---

## Objective

Prove the mission integrated and live:
- update the design status (FR-011);
- verify the caps and every vector on the integrated tree (SC-001, NFR-003);
- run quickstart rows Q1a to Q7 on a scratch bus on Office4 (SC-002 to SC-004, NFR-001, NFR-005);
- run the lean audit.

This WP edits no cap: each WP raised its own (F12).

## Subtasks

### T030 - Design status

`docs/design/state-machines.md:261-263` currently reads "Deferred, not built: autostart, the seat alert, seat questions and the seat list, `seat restart`, adoption …".
- Remove "seat questions and the seat list".
- Remove the stale "`seat restart`", which D121 replaced with `start --seat S`.
- Keep the others.
- Add one sentence naming D126 for seat questions, seat list and seat attach.

### T031 - Integrated verification

Run on the integrated mission branch:
- `nice -n 19 go test -p 16 ./...`, untagged and with `-tags hostedintegration,contractclock`;
- `gofmt -l`, which must print nothing;
- `go vet ./...`;
- `TestBudgets` (buildgate), which must be green with every cap at its measured value;
- the CI-faithful vectorgate (`~/agent-bus-go/ci-faithful` recipe) for slice 4 with `--select all-ci --require-zero-gaps --require-zero-exclusions`, and for slice 4a.

All five vectors must pass, with 0 product failures (SC-001). Record each command and its result in `docs/acceptance/seat-questions-stage-a.md`.

### T032 - Live acceptance (quickstart.md Q1a to Q7)

- Follow `quickstart.md` exactly: one HOME, absolute tmux, no credential file opened.
- Check **Q1a's recipe** against `entry-role-grant` first. Withdrawing the role approval before a continuity restart must give `awaiting_approval`. **If it doesn't, stop and ask the lead for a fixture** (lead, 2026-12-24). Don't improvise one.
- Q5 is not run live (analysis U1, 2026-12-24). Record the CI results of `entry-mode` `unknown-history-new` and `entry-restart` `unknown-history-fence` instead, and say in the run record that the live Q5 run is not done.
- Record every row, its commands and its result. Run Q3 3 times.

### T033 - Lean audit

- Compare the measured per-package deltas with the plan's estimate (519, budget 623). Record any overrun with its reason (NFR-003).
- List machinery without a normal-use test, if any, and propose cutting it.
- Confirm the record family count is still 4 and the store format is unchanged (NFR-002).

## Test strategy

This WP writes no new tests. It runs the integrated suites and the live run.

## Risks

- **Q1a recipe failure**: ask the lead.
- **A Windows-only slice-4a failure**: report it. Don't add an exclusion without the lead.

## Reviewer guidance

- `docs/acceptance/seat-questions-stage-a.md` names every command with its result, and SC-001 to SC-004 are each shown.

## Definition of Done

- T030–T033 are done, and `docs/acceptance/seat-questions-stage-a.md` is complete.
- Every gate is green on the integrated branch.

## Branch Strategy

- **Planning base**: `feat/seat-questions`. **Merge target**: `feat/seat-questions`.
- Each execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with `spec-kitty agent action implement WP06 --agent claude --mission seat-questions-01MAK6B2`.
- **Push the lane branch at every WP boundary.** Push over HTTPS with the personal-hat gh credential, never to `main`.

## Working rules (all WPs)

- **Toolchain**: `export PATH=/home/kgale/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$PATH GOTOOLCHAIN=local`. Run every test with `nice -n 19` and `-p 16`. Example: `nice -n 19 go test -p 16 ./internal/membership/...`.
- **Tests come first.** Write the owning test, watch it fail for the reason it names, then implement. Each test names the risk it guards.
- **Before calling the WP done**:
  - run the targeted tests with their tags;
  - run `go test ./...` untagged, and with `-tags hostedintegration,contractclock`;
  - run `go vet ./...`;
  - run `gofmt -l` on the changed files and make sure it prints nothing. CI fails on gofmt output.
- **Caps are raised in the same commit** (lead, 2026-12-24).
  - Every package cap in `internal/buildgate/gates_test.go` is at its limit.
  - In the commit that adds the lines, this WP raises its own package cap line(s) by the **measured** non-test delta, with the reason in the line's comment. The comment names the mission and WP.
  - Measure with `find <pkg> -name '*.go' ! -name '*_test.go' -print0 | xargs -0 cat | wc -l` (`cli` also counts `cmd/agent-bus`).
  - Edit only your own package's line.
- **Freeze rows and pins.** A WP that edits a file under `docs/design/slice-4-contracts/` or `docs/design/slice-4a-contracts/`, or `freeze.md`, regenerates the pins in the same commit:
  - `go test ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins`
  - `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`

  Only WP01 is expected to edit these files.
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch another WP's file, make the smallest edit and record one line: `spec-kitty agent tasks add-history WP06 --note "<path and reason>"`.
- **No bare issue numbers** anywhere. Write `agent-bus#N`.
- **Never hand-edit** `lanes.json`, `status.json` or `status.events.jsonl`. If a spec-kitty command fails or refuses, stop and tell the lead.

## Lean posture (paste verbatim into every reviewer and test-author brief)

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

## Review bar and routing

- **Review bar**: fix a finding only if normal operation reaches it, or if it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit (spec C-003).
- **Routing**:
  - The implementer is claude on Fable 5.2.
  - The reviewer is reviewer-renata on Opus 5.5: a different model from the same vendor, recorded as such in the review record.
  - No Codex per-WP review for this WP; the post-merge Codex review (high) covers it.
  - Never use the same model on both sides. Record the reviewing model, effort and date in the review record.

