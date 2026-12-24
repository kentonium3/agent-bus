---
work_package_id: WP09
title: End to end on a scratch bus, and close-out
dependencies:
- WP07
- WP08
requirement_refs:
- NFR-001
- NFR-003
- NFR-006
- SC-001
- SC-002
- SC-003
- SC-004
- C-010
planning_base_branch: feat/external-signals
merge_target_branch: feat/external-signals
branch_strategy: Planning artifacts for this mission were generated on feat/external-signals. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/external-signals unless the human explicitly redirects the landing branch.
subtasks:
- T040
- T041
- T042
- T043
history:
- at: '2026-12-24T05:30:00Z'
  actor: claude-opus-5.6 (tasks author)
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/e2e/
create_intent:
- internal/e2e/signals_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/e2e/signals_test.go
- internal/e2e/restore_test.go
- internal/e2e/path_test.go
- internal/buildgate/**
- docs/concepts.md
- docs/roadmap.md
role: implementer
tags: []
tracker_refs: []
---

# WP09: End to end on a scratch bus, and close-out

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow it before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

## Objective

The quickstart runs on a real scratch bus, and the mission is ready for its pull request.

**Done when:** the end-to-end test passes, the CI-faithful gates show zero product failures, and the measured wake delay is recorded.

**Requirements:** NFR-001, NFR-003, NFR-006, SC-001, SC-002, SC-003, SC-004, C-010
**Depends on:** WP07, WP08

## Context

Mission files are under `kitty-specs/external-signals-01MAK5PZ/`. Read these first:
- `quickstart.md`: the test follows it
- `internal/e2e/restore_test.go` from line 96: the fixture to reuse
- `.github/workflows/ci.yml`: every Go test step, with its environment

`data-model.md` and `contracts/signals.md` are the specification. If the code makes a rule in them impossible or wrong, stop and report it.

## Branch Strategy

- **Planning base and merge target**: `feat/external-signals`
- `lanes.json` gives the worktree and branch for this package. Work only there. Never commit to `main`, and never check out in another seat's clone.
- **Start command (run by the orchestrator)**: `spec-kitty agent action implement WP09 --agent claude --mission external-signals-01MAK5PZ`
- Push the lane branch when the package is done.

## Subtasks

### T040 - The main sequence

- One test follows the quickstart with real binaries and a 30-second lead step: raise, one lead acknowledges, one doesn't, one project has no lead, restart, clear.
- Check who is woken **and** who isn't.
- The binary runs on real time. Keep the test under 4 minutes, and leave the 120-second and 300-second arithmetic to the clock-driven tests, except for the one settled `clear`.

### T041 - Restore and policy

- After a restore, the old producer credential is refused, status says it isn't valid, and a newly issued one works.
- With `urgent` set to `all`, every session hears at once. That takes one settings edit and one restart.

### T042 - Measure

- With 3 projects and 12 sessions attached, measure from the report to each wake event, for the first message and for the end of the lead step. The limit is 5 seconds for every session.
- Record the numbers in the completion note and the pull request.

### T043 - Close-out

- Follow the setup guide exactly as written, and fix the page where it is wrong.
- Add signals to `docs/concepts.md`, and move the roadmap entry if there is one.
- Check that each package raised its size cap by the measured amount, with a reason. Record the total against the estimate of 1,050 lines of Go and 1,700 of tests.
- Run the gates as CI does, at nice 19 on at most 16 processors: every slice's vectors with zero product failures, and every Go test step. Windows and macOS count only from GitHub.
- Lean audit: remove anything untested or unused.

## Tests

- Tests are required. For each behaviour, write the test first and see it fail.
- Drive time with the injected clock. Never sleep in a unit test.
- Before handing over: `gofmt -l .` prints nothing, and `go vet ./...`, `go build ./...` and `go test ./...` pass. If a contract vector is still red, name the package that turns it green.
- Run the vector gate for every slice whose behaviour changed.
- Raise a size cap in `internal/buildgate/gates_test.go` only by the measured amount, with the reason in the row. That edit is expected in every code package; record it.

## Rules

- Stay within `owned_files`. For a small edit elsewhere, record one line with `spec-kitty agent tasks add-history`.
- Changing what an existing test or vector asserts goes to the lead first, with the spec or contract line that makes the old expectation outdated.
- Scratch roots only. Never touch a live bus root, controller or service, or any token, key or bearer file. Never use `--operator-approved`.
- This repository is public. Use synthetic data and placeholder hosts, and no bare issue numbers in code or docs.
- No new dependency, message kind, refusal code or compatibility path.
- If spec-kitty behaves unexpectedly, stop and report the exact command and error.
- Run heavy commands at nice 19 on at most 16 processors.

**Review bar (Kent), quote it verbatim in every reviewer brief:** "Fix a finding only if (a) normal operation can reach it, or (b) it loses data, kills a live provider, or overwrites a conversation or credential. Everything else is a one-line known limit, with no new test and no extra review round. Reviewers' rare-sequence findings (double lost replies, overlapping concurrent runs, an exact crash between two writes) are notes unless they meet (b)."

## Risks

- Real-time tests can flake on slow Windows runners. Wait on conditions with generous limits, and never assert a short upper bound outside the measurement.
- This machine hosts the live bus. Scratch roots and scratch ports only.

## Definition of Done

- Every subtask is done, and the "Done when" statement is shown by a named test.
- All checks under "Tests" pass, or the exceptions are listed.
- The completion note names the files changed outside `owned_files`, the tests added, the measured sizes, and anything not checked.

## Review Guidance

Reviewer: a Claude model other than the implementer's, read-only. The implementer never reviews its own work. Record the models that ran and the date.

1. Does the test fail if seats are told when they shouldn't be?
2. Are the measured numbers from this build?
3. Is anything in the spec's requirement table without a test?

## Added 2026-12-24 (orchestrator)

1. **Slice-6 rollback vector at format 8.** In `docs/design/slice-6-contracts/vectors/install-rollback.json`, vector `in-rollback-store-written`, the longer upgrade chain leaves the store at generation 7. Change the replace step to `expect` 7, `value` 8, and the next `store_stamp` step to `generation` 8. The lead asked for this edit (m-l712mlh14xxe6par5crxywe8z3); the other mission's commit 7a3f0ca8 has the same one. Regenerate any pin that covers the file. See the vector fail before the edit and pass after it.
2. **Run the slice-6 vector gate locally**, as far as it goes without the service opt-in. WP02 didn't run it, which is how item 1 was missed.
3. **After the claim, make one WP09 commit that touches `internal/buildgate/gates_test.go`** (a re-measure note is enough). The dependency merge happens before the claim, and consolidate refuses content that no package authored (open-kitty/spec-kitty#8511).
4. **Guide line:** a credential issued after the snapshot is unknown to a restored store. Five tries give `busy` for up to 15 minutes, so stop the hook during a restore, then reissue.
5. **Schema check:** add the signal cases to `TestSchemaAndWalkerAgree`.
6. **Guide against the real commands** (WP07 review). Keep the guide short: a table row or a sentence each.
   - `credential_missing`, the likeliest setup error, covers a credential file that is missing, readable by others, a link or saved with Windows line ends, a relative path from the wrong folder, and a missing client configuration. Say: check HOME, use an absolute path, check the file's mode.
   - Exit codes: 0 accepted, 2 refused, 3 unreachable or no usable answer (the report may still have been applied).
   - Rows for `insecure_endpoint` (the CA file) and `unsafe_location` with role `config` (no home folder, or a configuration folder that isn't owner-only). A hook account with no home folder must set HOME, or XDG_CONFIG_HOME and XDG_STATE_HOME.
   - `signal emit` can take 60 seconds, so the UPS software's own time limit must be longer.
   - The status table shows how many were told and who has not acknowledged; `--json` lists everyone.
   - `--secret-out` replaces an existing file, and its folder must already exist. After a lost answer, run the printed `--attempt` command.
   - `effect` `none` on a first `notice` or `urgent` means nobody was messaged.
   - `install configure` needs `--hat` and `--machine`; emit needs only the client configuration, the CA file and the credential file.
7. **Slice-5 `surfaces.md`:** the sentence on restore discarding retained attempts names only `identity.issue`; add `signal.issue`.
