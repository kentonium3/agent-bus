---
work_package_id: WP03
title: Status-line command (IC-02)
dependencies: [WP01, WP02]
requirement_refs:
- C-001
- C-004
- FR-001
- FR-002
- FR-003
- FR-004
- FR-005
- FR-006
- FR-009
- FR-010
- NFR-002
- NFR-003
- NFR-004
- SC-001
- SC-003
planning_base_branch: feat/go-statusline
merge_target_branch: feat/go-statusline
branch_strategy: Planning artifacts for this mission were generated on feat/go-statusline. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/go-statusline unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-go-statusline-01MAAR8K
base_commit: af17f82ab0ead04ff8542c697171a1136d056ab9
created_at: '2026-12-20T22:59:02.192804+00:00'
subtasks:
- T012
- T013
- T014
- T015
- T016
phase: Phase 3 - CLI
history:
- at: '2026-12-20T22:27:17Z'
  actor: system
  action: Prompt generated via /spec-kitty.tasks
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/statusline.go
- internal/cli/statusline_test.go
- docs/design/slice-4a-contracts/schemas/cli/status.line.response.schema.json
execution_mode: code_change
model: claude-opus-5-5
owned_files:
- internal/cli/statusline.go
- internal/cli/statusline_test.go
- internal/cli/commands.go
- internal/cli/commands_test.go
- internal/cli/render.go
- docs/design/slice-4a-contracts/schemas/cli/status.line.response.schema.json
role: implementer
tags: []
task_type: implement
tracker_refs: []
---
# Work Package Prompt: WP03 – Status-line command

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile in the frontmatter (`implementer-ivan`, role `implementer`) and follow its guidance before reading the rest of this prompt.

---

## Objective

Add `agent-bus statusline`. It reads Claude Code's status-line JSON on stdin and prints one honest line within bounded time. It sends at most one `wake.self` request, never through rotation, and sends it only to the provisioned destination. It backs off locally after an `unauthenticated` reply.

Read first:
- `spec.md`: FR-001 to FR-006, FR-009, FR-010, NFR-002 to NFR-004, C-001, C-004.
- `plan.md`: Design 3, 4 and 6, and IC-02.
- `data-model.md`: the line states and the back-off marker.
- `research.md`: R-3, R-4 and R-7.

## Properties to keep (name them in your hand-off)

- **P1 Never renews.** No status-line run moves the session's lease deadline or changes its session record. A seat polled past its deadline lapses on schedule. Shared authentication bookkeeping and telemetry are unchanged; the only local write is the FR-010 back-off marker.
- **P2 Caller-only.** `wake.self` returns only the calling session's records. Its subject comes only from the bearer, and it accepts no selector and offers no existence oracle.
- **P3 Honest line.** The line never claims a live standing for a dead seat.
- **P4 No secrets.** No bearer, key, nonce or challenge appears in output or diagnostics. The bearer goes only to the destination it was provisioned for.

## Branch Strategy

- Planning/base branch: `feat/go-statusline`. Final merge target: `feat/go-statusline`, then a PR into `main`.
- Execution worktrees are allocated per computed lane from `lanes.json`; do not pick a base by hand.
- Implement with: `spec-kitty agent action implement WP03 --agent claude:claude-opus-5-5:implementer-ivan --mission go-statusline-01MAAR8K`

## Subtasks

### T012 Definitions (commands.go, commands_test.go)
- A private GET descriptor `wake.self` with a validated result shape (presence `idle` or `working`, readiness as in `wake.status`), so that `acceptReply` accepts a real 200.
- A public local command, operation ID `status.line`. Special-case its path to `statusline`, as `seat.start` is special-cased to `start`. It has no options apart from the global `--json`.
- Update `TestCommandTable`: the ordered public row raises the table from 65 to 66, and the result-shape count goes from 50 to 51.

### T013 Handler (statusline.go, registered in render.go `LocalHandlers`)
- **Input**: wrap raw stdin in `interruptibleReader` (precedent: hosted_attach_integration.go:86), then `io.LimitReader(64 KiB + 1)`. Strip a leading UTF-8 BOM and surrounding whitespace, then decode exactly one JSON object; trailing data is malformed. Validate `session_id` against the conversation-ref grammar. Any failure means `not joined`, with no network call.
- **Local state**: use the established session-entry path with the tuple check (attempts.go:295-318). Take the labels and the bearer from one validated entry, and build the destination with `connectTarget(cfg, endpoint, &store.tuple())`. Precedence:
  - a session entry goes on to the remote call;
  - otherwise a pending join gives `joining <project>`, or `joining` when the join has no project;
  - otherwise `not joined`.
  A tuple mismatch or an unreadable endpoint means `bus unreachable`, with nothing sent.
- **Back-off (FR-010)**: the marker is `<state>/statusline/<conversation>`, holding the session ID and a time, written atomically with mode 0600. While a marker is younger than 5 minutes and names the same session ID, the line is `not live` and nothing is sent.
- **Remote state**: exactly one `callTarget`, with a child `context.WithTimeout(2 s)` and a 2 s target timeout. Never `callWithRotation`. Map the outcomes:
  - OK: `· <presence> · wake ready` when ready and fresh, otherwise `· <presence> · wake not ready`.
  - `session_expired`, `not_member` or `unauthenticated`: `· not live`. On `unauthenticated`, also write the marker.
  - Anything else: `· bus unreachable`.
- **Output**: fixed text built only from allowlisted values and the validated labels. Human mode uses `TextOutput()`. `--json` returns data `{"line"}` only. Never return an error, never write to stderr, and exit 0. Cap the line at 80 runes: truncate project, then role, with `…`, and keep the status suffix whole.

### T014 Line tests (statusline_test.go)
One table test owns the line, with each row naming its risk:
- not joined;
- joining, scoped and unscoped;
- a session takes precedence over a pending join;
- wake ready and wake not ready, using a real success envelope;
- not live for each of the three codes;
- bus unreachable on a closed port;
- hostile stdin: oversized, trailing data, malformed, CRLF, BOM, an invalid ref;
- maximum-length project and role with the suffix kept;
- exit 0 and empty stderr in every case;
- no bearer in either output stream;
- a mismatched hat sends zero requests.

### T015 Bounds and back-off tests
- **Timing**: a listener that spends about 0.75 s completing TLS and then never answers must finish in under 2.5 s. This test must fail if the 2 s child context is removed, so capture red evidence.
- **Stdin**: an open stdin pipe whose writer never closes must not hang. Cancelling the context ends the run.
- **Back-off**: after one `unauthenticated` reply, the next run sends zero requests and shows `not live`. A new session ID clears the marker.

### T016 Schema, budget, verify
- Add `schemas/cli/status.line.response.schema.json` (data `{"line"}`).
- Measure the `cli` component (at its cap today) and raise the cap only by the measured amount in `internal/buildgate/gates_test.go`. This is an out-of-map edit; WP01 owns the file. Record the one-line rationale in the commit.
- Run `gofmt`, `go vet`, `go test ./internal/cli/ ./cmd/agent-bus/ -count=1`, and one untagged `go test ./... -count=1`.
- Draft the FR-009 `statusLine` blocks for each install layout (Linux and macOS `$HOME`-relative, and Windows `.exe` with spaces quoted, no `refreshInterval`) in `~/agent-notes/agent-bus-go-p5/fix223/statusline-settings.md` for the PR body.
- Save evidence to `~/agent-notes/agent-bus-go-p5/fix223/green-wp03.txt` and `red-wp03.txt`.

## Definition of Done
- Every line state is tested against real envelopes, and the timing, stdin and back-off tests pass.
- Red evidence exists for the 2 s context.
- No credential appears in output, and the cli budget is measured.

## Risks
- The timing test is CI-sensitive, so keep a margin and use local listeners only.
- Windows: the stdin and pipe behaviour, and the marker path.

## Reviewer guidance
- Check P3 and P4 first:
  - the outcome mapping;
  - the tuple binding;
  - no rotation;
  - allowlisted output.
- Then check the back-off, which was added after the post-plan review at the lead's request:
  - it limits the status line to one `unauthenticated` failure per 5 minutes per session;
  - it never hides a live session;
  - a rejoin clears it.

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
