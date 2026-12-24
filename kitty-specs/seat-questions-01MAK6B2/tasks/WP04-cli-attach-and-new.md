---
work_package_id: WP04
title: 'CLI: thin seat attach and the consumed --new on unknown history'
dependencies: [WP02, WP03]
requirement_refs:
- FR-008
- FR-006
- NFR-004
- NFR-005
- C-005
- C-007
planning_base_branch: feat/seat-questions
merge_target_branch: feat/seat-questions
branch_strategy: Planning artifacts for this mission were generated on feat/seat-questions. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/seat-questions unless the human explicitly redirects the landing branch.
subtasks: [T021, T022, T023, T024, T025]
phase: Phase 3 - CLI
agent: claude
history:
- at: '2026-12-24T05:24:59Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: [internal/cli/seat_attach.go, internal/cli/seat_attach_test.go, internal/launcher/child_test.go]
execution_mode: code_change
model: fable
owned_files: [internal/cli/seat_attach.go, internal/cli/seat_attach_test.go, internal/cli/start_decision.go, internal/cli/start_decision_test.go, internal/launcher/child.go, internal/launcher/child_test.go, internal/buildgate/gates_test.go]
role: implementer
---
# Work Package Prompt: WP04 - CLI: thin seat attach and the consumed --new

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude` (model Fable 5.2)

---

## Review Feedback

Check `review_ref` in the event log (`spec-kitty agent tasks status --mission seat-questions-01MAK6B2`). If there is feedback, address every item, and record each change with `spec-kitty agent tasks add-history WP04 --note "..."`.

---

## Objective

This WP delivers two pieces:
- **`agent-bus seat attach --seat S`** (Q2, F11): it opens the seat's existing tmux target on the recorded machine and sends nothing.
- **The client half of Q5** (F1, F3, F4): a typed `start --seat S --new` on a vacant seat whose session is retired with no recorded cause. The CLI consumes WP03's capture once, checks the machine, the hold and the prerequisites, then runs D121's `freshStart` with `replace_unknown_history`.

A plain `start --seat S` is unchanged (plan AD-7, AD-9; research R-6, R-8).

Read first:
- research R-6 (client), R-8, R-14 (F1, F3, F4, F11);
- `internal/cli/start_decision.go` (all of it: `planStart` 122-230, `freshStart` 262-290, `refusedResume` 380-409);
- `seat_attempt.go:59-95`;
- `launch_child.go:30-60`;
- `launcher/child.go:60-110, 195-215, 295-330`;
- `seat_evidence.go:13-30`;
- the existing tests `start_decision_test.go:166` (`removed-unknown-history`) and `:220` (revoked, no cause).

## Security properties in this WP

- **S3**:
  - `seat attach` writes no input to the pane.
  - It creates no launch, epoch or record, and adds no authority.
  - It runs only on the seat's recorded machine.
- **S4** (Q5 conditions 1, 3 and 4; a named property for the post-merge Codex review):
  - The unknown-history fresh path runs only on the typed `--seat S --new`, consumed once, before any key, attempt or checkpoint exists.
  - It runs only after the machine, hold and prerequisite checks.
  - It never runs from a menu-selected seat, `freshStart`'s internal start, `refusedResume`, attempt recovery or autostart.
  - A plain start keeps D121's refusal with zero mutations.
  - A revoked base is left to D121: the server refuses, and the CLI reports its next step.

## Subtasks

### T021 - Red tests first

- **`start_decision_test.go`**: add the subtest `unknown-history-new` to `TestStartSeatModeDecision`, the `entry-mode` owner, with a fake server. The case name must match the vector.
  - **Happy path**: the typed `start --seat S --new` sends `seat.configure` with `replace_unknown_history: true` and `expected_conversation`, then `seat.start --new`. The reply has `identity_resumed: false`.
  - **Negatives** (each asserts that **no `seat.configure` was sent**):
    - a menu-selected `--new` (`start --project P --role R --new` choosing S);
    - an internal `freshStart` with `new: true`;
    - off-machine (`insecure_endpoint`);
    - held (`operator_stopped`);
    - `--check` prerequisite failure;
    - a recorded-cause retirement (`--new` is still refused as today).
  - **Server refusal pass-through**: a server answer of `not_fresh_eligible` (a revoked base) is returned with its next step `agent-bus start --seat S`.
  - `removed-unknown-history` (`:166`) stays green and unchanged: a plain start refuses with zero mutations (Q5 condition 4).
- **`seat_attach_test.go`**: the `attach` subtest of `TestSeatListAndStatusPhases` is WP03's file, so add the implementation-level tests here, driving the printed command through the normal CLI entry with a fake child program:
  - the argv is `launch-child --attach <seat> <launch> <endpoint>` (with the account-switch prefix when the target has an account);
  - the child receives the terminal's own streams, and **zero bytes were written to its stdin by the CLI**;
  - the journal lock is released before the child starts;
  - the launch id and epoch are unchanged after the attach.
  - **Refusals**:
    - hosted and attended seats: `unsupported`;
    - off-machine: `state_conflict`, with stderr naming the machine;
    - vacant or no reservation: `state_conflict` with `agent-bus start --seat S`;
    - a journal without a target: `state_conflict` with `agent-bus seat status --seat S`;
    - `--json`: `usage_invalid`.
- **`internal/launcher/child_test.go`**: the argv builder and `AttachCommand` render the same command.

### T022 - Launcher argv split

- In `launcher/child.go`, split `interactiveCommand` into `interactiveArgv(args ...string) (program string, argv []string)` and the existing `ShellCommand` rendering.
- Export `AttachArgv(seat, id, endpoint string) (string, []string)`. `AttachCommand` keeps its output byte for byte.
- Estimate: launcher +4.

### T023 - `seat attach` (`seat_attach.go`)

- Set WP03's `seatAttachHandler` hook in `init()`.
- Flow (research R-8):
  1. Read status as the operator.
  2. Refuse hosted and attended seats with `unsupported`.
  3. Require `cfg.Machine == view.Machine`.
  4. Require a reservation on a non-vacant seat.
  5. Take `lockLaunchWithin(id, time.Second)`, call `readDispatchJournal`, then **unlock**.
  6. Require a terminal target with an endpoint.
  7. Build the child as `start` does (account, switch program) and get the argv from `AttachArgv`.
  8. Run `exec.Command` with `os.Stdin`, `os.Stdout` and `os.Stderr`, and wait for it.
- A non-zero exit is `state_conflict` with `agent-bus start --seat S`.
- An OK reply is `{"seat": S, "machine": M}`.
- Use no `Child.Invoke`, because it writes JSON to stdin.

### T024 - The consumed `--new` branch (`start_decision.go`)

1. At the top of `planStart`, read `explicit := w.Options[explicitNewOption]` and `delete` it at once, so no checkpoint keeps it.
2. After the status read, take the branch only when all of these hold: `explicit == seat && w.Options["new"] != ""`, `view.State == "vacant"`, `view.Session == "retired"`, and the status reply serves no `session_retirement` (use `seatRetirement(status)`).
3. Run the checks in order, before any write:
   - (a) `cfg.Machine == view.Machine`, else `insecure_endpoint` with stderr naming the machine;
   - (b) `!view.Hold`, else `operator_stopped` with `agent-bus seat pause --seat S --release`;
   - (c) the launch child `--check`, through the existing preflight, else the existing prerequisite refusal.
4. Call `freshStart` with a flag that adds `"replace_unknown_history": true` to the configure body. `freshStart`'s other caller, `refusedResume`, never passes it.
5. Every other `--new` on a joined session keeps today's refusal (`:170`). The `:404` path is unchanged.

### T025 - Caps in the same commit

Raise the `cli` line by the measured delta (estimate +95) and the `launcher` line by its measured delta (estimate +4). Each comment reads "seat-questions-01MAK6B2 WP04: measured +N (exact) for seat attach and the D126 start --new".

WP03 raised the cli line earlier. Rebase, re-measure, and set the line to the new total.

## Test strategy

- `entry-mode` (`unknown-history-new`) turns green in this WP, and so does `entry-list` (`attach`, through WP03's test, which now finds the hook).
- The CLI unit layer owns the S3 and S4 client checks.

## Risks

- **A checkpoint keeping the capture.** Delete it before the first attempt write. T021 covers this with an attempt replay.
- **Holding the journal lock during tmux.** It would block `start` and `stop` for the whole attach. T021 pins the release.

## Reviewer guidance

- Trace every path into `freshStart`. Only the T024 branch passes the flag.
- Attach never writes to the child's stdin.

## Definition of Done

- T021 tests went red, then green. `entry-mode` passes, and `entry-list` passes in full.
- `removed-unknown-history` is unchanged and green.
- The caps are raised in the same commit.
- `gofmt` is empty, and `vet` and both test runs are clean.

## Branch Strategy

- **Planning base**: `feat/seat-questions`. **Merge target**: `feat/seat-questions`.
- Each execution worktree is allocated per computed lane from `lanes.json`. Never pick a base branch by hand.
- Implement with `spec-kitty agent action implement WP04 --agent claude --mission seat-questions-01MAK6B2`.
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
- **Out-of-map rule.** Stay inside `owned_files`. If you must touch another WP's file, make the smallest edit and record one line: `spec-kitty agent tasks add-history WP04 --note "<path and reason>"`.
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
  - **Codex** (gpt-6.2-astra) also reviews this WP at **medium** effort, because it is a security-property WP (S3, S4).
  - Never use the same model on both sides. Record the reviewing model, effort and date in the review record.

