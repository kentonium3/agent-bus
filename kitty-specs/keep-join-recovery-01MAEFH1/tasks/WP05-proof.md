---
work_package_id: WP05
title: Proof across client, server and attach
dependencies:
- WP04
requirement_refs:
- FR-014
- NFR-001
- NFR-002
- NFR-005
- C-006
planning_base_branch: feat/keep-join-recovery
merge_target_branch: feat/keep-join-recovery
branch_strategy: Planning artifacts for this mission were generated on feat/keep-join-recovery. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/keep-join-recovery unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-keep-join-recovery-01MAEFH1
base_commit: ec510b0d6eb0f702dd2273a76f69d8b8f2c2c0ed
created_at: '2026-12-22T15:34:37.995658+00:00'
subtasks:
- T023
- T024
- T025
- T026
history:
- at: '2026-12-22T09:55:00Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/api/
create_intent:
- internal/api/keep_recovery_test.go
- internal/cli/keep_recovery_stop_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/api/keep_recovery_test.go
- internal/cli/keep_recovery_stop_test.go
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---
# Work Package Prompt: WP05 – Proof across client, server and attach

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`), and follow its guidance before reading the rest of this prompt.

---

## Objective

Show that no session is lost in random use or after a stop between two steps.

**Independent test**: The random test loses at least one session on `main` and none here.

Read first, in `kitty-specs/keep-join-recovery-01MAEFH1/`: the test budget in `plan.md`, NFR-001 to NFR-005 in `spec.md`, and the sequences in `research.md`.

## Branch Strategy

- Planning base and merge target: `feat/keep-join-recovery`. The lead merges its PR into `main`.
- Work in the worktree that Spec Kitty allocates for this package's lane in `lanes.json`. Don't choose a base branch yourself.
- Start with: `spec-kitty agent action implement WP05 --agent claude --mission keep-join-recovery-01MAEFH1`
- Dependencies: WP04.

## Rules

- Commit each failing test before its fix, and record both results in the hand-off. A row that checks that nothing is removed already passes, so it shares its fixture with a row where the removal must happen.
- Stay within `owned_files`. The edits outside it that this prompt names are expected. Any other needs a one-line reason in the hand-off.
- Test through the real commands, with temporary folders and the test bus. Never use a live bus, a live profile or the installed client, and never read a real credential file.
- Never print a credential, nonce, retry key or hash, in a test failure either.
- Never run `spec-kitty merge`. If a Spec Kitty command does something unexpected, stop and report it.
- Record each finished subtask with `spec-kitty agent tasks mark-status`.
- Run load, stress and `-count=N` repeat runs with `nice -n 19` and `GOMAXPROCS=16` (or `go test -p 16`), because the machine is shared. Ordinary test and gate runs need no limit.

> **Lean delivery (Kent, 2026-12-05).** Working code first; real use shows which edge cases matter. Reviews look for real design misses, not licence to engineer for rare or theoretical cases.
> 1. Triage every finding as likely, plausible or rare. Fix likely ones, and any that could lose or corrupt data, leak a secret or weaken security. Fold plausible ones only when cheap (wording or one test). Rare ones get one line in known limitations or one follow-up issue: no defence, no test.
> 2. Every test names the risk it guards. One owning test per behaviour, at one layer. Don't duplicate what upstream or project CI already covers.
> 3. Budget tests up front: the plan states the test layers and must-cover security cases before work starts.
> 4. Caps: two review rounds per checkpoint (one for test-only or tooling fixes); after the cap the lead decides fix, accept with a note, or park. Harden test tools only when they actually gave a wrong result.
> 5. Quote this rule verbatim in every reviewer and test-author prompt. Paraphrase is where drift starts.
> 6. Lean audit at each mission or slice end: cut untested or non-normal-use machinery, and record any overrun with its reason.
> Project charters may tighten or relax this; say so explicitly.

## Subtasks

### T023 Random use of client and server

- In `internal/api/keep_recovery_test.go`: the real client and the real server code in one process, with fixed seeds.
- Steps: join, join in another role, acknowledge with a normal, lost or held reply, release a held original, `enroll advance`, `session cancel`, discard, approve, expire, leave, and move the server clock forward. Some sequences run two commands of the same conversation at the same time.
- After every step: if the bus has a live session or an open join that an unfinished acknowledgement of this client belongs to, the record and its credential are still here. At the end, `enroll advance` reaches a live session whenever the bus has one for this client.
- The two limits in `spec.md` (an older join's lapsed session, and a server clock that moves back) aren't failures. Don't generate them.
- 200 sequences in CI, and a flag for more. Run 1,000 for the hand-off, and run it once on `main` to show that it loses at least one there. Print the seed and the steps on failure, never a credential.
- Collect everything the client prints in these runs, and check that no credential, nonce or retry key of the run is in it (NFR-003).

### T024 A stop between two steps

In `internal/cli/keep_recovery_stop_test.go`: one table that stops at each published step of a recovery, of the clean-up after a session, and of an accepted cancel. After a restart, the next command finds the record with its credential, or the saved session. Follow the existing stop tests in `durable_unix_test.go`.

### T025 What attach relies on (FR-014)

After a refused `enroll advance` has kept the record, two things must hold: the record is still an unfinished acknowledgement with its credential copy, and the replay command that the client shows for it (`governance acknowledge --attempt A`) saves the session once the original has been carried out. When the join is cancelled, the record is gone. One case with both halves.

The test with a waiting attach uses #260's fixture. It isn't part of this package: the orchestrator adds it after `main` is merged.

### T026 Run everything and record the results

```sh
gofmt -l . && go vet ./... && GOOS=windows go vet ./... && go test ./...
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/hygiene
```

Run the new tests of WP02 to WP05 20 times on Linux. All 20 runs must pass, without real waits longer than 1 second (NFR-005).

Say what ran here and what only CI can show (macOS and Windows).

## Definition of Done

- Every subtask is done and its tests pass. Each new test failed before its fix.
- `gofmt` and `go vet` are clean, for Windows too.
- The hand-off lists the commands run, their results, edits outside `owned_files`, and what wasn't checked.

## Risks

Slow or unstable tests on Windows runners. Use fixed seeds and no real waiting.

## Reviewer guidance

The reviewer is a different model from the implementer, and quotes the lean rule above verbatim. If Codex stops on its safety filter or its usage limit, reviewer-renata on Opus reviews instead, and the review record says so.

A test-only package: one review round. Check that each test fails when its fix is reverted, and that the random test really reaches joins that are over, late originals and two records.
