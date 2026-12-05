# Tasks: Slice 4e.2a2 hosted stop, closeout, release and resume (launch stays closed)

Mission: `slice-4e2a2-hosted-closeout-01M9230X`. Planning base and merge target: `feat/slice-4e2a2-hosted-closeout`.

Sources: `plan.md`, including the post-plan review amendments (round 1, R1-1 to R1-17) and the round-2 confirmation (R2-1 to R2-5); `spec.md`, with its plan-time amendments A1 to A6; `data-model.md`; `research.md`; `quickstart.md`.

Routing (charter review rule):
- Every code WP is implemented by Codex gpt-6.2-sol (profile `implementer-ivan`) and reviewed by Claude Sonnet, at most two rounds. The review record names both models.
- Cap raises are measured deltas at WP approval, landing in the same commit as the code that needs them, with the number in the commit message (C-009). Ceilings are in each WP. Membership may rise above 5,119 by its measured delta (plan PD-6, lead 2026-12-05 14:20Z).
- Test discipline (lead 2026-12-05 05:28Z): every WP verification runs the full untagged `go test ./...`, the full tagged `./...` set and the slice vectorgate. Never a package list.
- Lean rule (lead 2026-12-05 16:22Z): the rare round-2 notes are known-limit lines, not tests. The 2-round review cap is reached for the plan.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Transport: `Interrupt` by exact run (`run.interrupt`, `holdQueue` omitted) | WP01 | |
| T002 | Transport: `ForceStop` (`orchestration.forceStopThread`) with typed `superseded` | WP01 | |
| T003 | Transport: `RunFor` refuses an empty run ID; `NonTerminal`; `Run.QueueHeld` | WP01 | |
| T004 | Double: interrupt, force-stop outcomes, `superseded`, held queued runs | WP01 | |
| T005 | Transport and double tests, plus measured transport and double cap raises | WP01 | |
| T006 | Membership: durable hosted evidence gate (R1-1), launcher-only case 1 (R1-6), lost-handle case 2 (R2-3) | WP02 | |
| T007 | Membership: prune attach records on release (FR-015) | WP02 | |
| T008 | Membership and contract: D77 reservation fields, store schema, frozen migrate schema, freeze row, pins | WP02 | |
| T009 | Membership: `hosted_step` discriminator; claim; arm and abandon with durable preconditions (R1-3, R2-1, R2-2) | WP02 | |
| T010 | Membership: unarmed handles refuse `busy`; resume redemption; `predecessor_launch_id` on resume start | WP02 | |
| T011 | Membership tests, including the restart vector, plus the measured membership cap raise | WP02 | |
| T012 | CLI: tagged `hostedEvidence` hook (exact-run interrupt, bounded poll, one force-stop, R1-2, R1-7) | WP03 | |
| T013 | CLI: `observeLaunch` carries the journal; `sendStop` and `reconcileSeat` wiring (R1-9) | WP03 | |
| T014 | CLI: two-homes claim sent before `Launch` (FR-007) | WP03 | |
| T015 | CLI: a1 deferred items #7 and #10; `hostedResumeHook` seam | WP03 | |
| T016 | CLI stop, closeout and release tests for both providers, plus the measured cli cap raise | WP03 | |
| T017 | CLI resume: predecessor lookup and pre-dispatch fence with the paused-work refusal | WP04 | |
| T018 | CLI resume: new launch journal, unarmed mint, single dispatch | WP04 | |
| T019 | CLI resume: post-dispatch own-run check, then arm or abandon (best-effort interrupt on abandon) | WP04 | |
| T020 | CLI `hosted attach`: resume join with the retained bearer, bounded `busy` retry, settle from `seat status` (R1-4, R1-5); recovery text | WP04 | |
| T021 | CLI resume tests: two successive resumes, both providers, every fence row; measured cli cap raise | WP04 | |
| T022 | Vectors: the full offline lifecycle (SC-001) and each refusal row paired with its success row (SC-002) | WP05 | |
| T023 | Shipped-build ratchet: stop, reconcile and resume stay refused untagged; closed-admission vectors byte-unchanged | WP05 | |
| T024 | Secret scans of every new channel, each with a planted positive control (NFR-001, SC-003) | WP05 | |
| T025 | Docs: known limits 1 to 6 and the round-2 lines, 4e.2b runbook items, isolation gate for new tagged files | WP05 | |
| T026 | Count check, NFR-004 repeat runs, NFR-002 blocked-reply bounds | WP05 | |
| T027 | Harness: every expected controller log must be present | WP06 | [P] |
| T028 | Harness: every capture read is bounded and fails closed | WP06 | [P] |
| T029 | Harness: case-insensitive home aliases are refused on macOS | WP06 | [P] |
| T030 | Harness: a drift test catches a new home source | WP06 | [P] |
| T031 | Harness: the BSD EOF echo strip is anchored after the prompt | WP06 | [P] |
| T032 | Harness: provisioned-input skips for `TestHostedProviderSequence` and two `TestHostedCreateVector` subtests | WP06 | [P] |

## WP01 — Transport and double: exact-run stop shapes

**Prompt**: `tasks/WP01-transport-double-stop-shapes.md`
**Goal**: The transport can interrupt the exact run, force-stop with a run fence, and read runs with their held-queue flag. It refuses an empty run ID as evidence. The double models all of this at the v0.1.11 shapes.
**Priority**: P1, foundation. **Dependencies**: none.
**Independent test**: `go test -tags hostedintegration ./internal/hostedtransport/...`

T001 Transport: `Interrupt` by exact run (`run.interrupt`, `holdQueue` omitted) (WP01)
T002 Transport: `ForceStop` (`orchestration.forceStopThread`) with typed `superseded` (WP01)
T003 Transport: `RunFor` refuses an empty run ID; `NonTerminal`; `Run.QueueHeld` (WP01)
T004 Double: interrupt, force-stop outcomes, `superseded`, held queued runs (WP01)
T005 Transport and double tests, plus measured transport and double cap raises (WP01)

**Risks**: shape drift from the pin. Copy every field name from `research.md` R5.

## WP02 — Membership: release, pruning, D77 fields, claim and the resume gate

**Prompt**: `tasks/WP02-membership-release-claim-resume-gate.md`
**Goal**: The controller decides every hosted release from durable state, prunes attach records on release, enforces the two-homes claim, gates resume handles on arm or abandon, and redeems resume handles.
**Priority**: P1, foundation. **Dependencies**: none.
**Independent test**: `go test ./internal/membership/...` and `go test -tags hostedintegration ./internal/membership/...`

T006 Membership: durable hosted evidence gate (R1-1), launcher-only case 1 (R1-6), lost-handle case 2 (R2-3) (WP02)
T007 Membership: prune attach records on release (FR-015) (WP02)
T008 Membership and contract: D77 reservation fields, store schema, frozen migrate schema, freeze row, pins (WP02)
T009 Membership: `hosted_step` discriminator; claim; arm and abandon with durable preconditions (R1-3, R2-1, R2-2) (WP02)
T010 Membership: unarmed handles refuse `busy`; resume redemption; `predecessor_launch_id` on resume start (WP02)
T011 Membership tests, including the restart vector, plus the measured membership cap raise (WP02)

**Risks**: security-relevant (the arm/abandon gate and launcher-only evidence). The membership cap may rise (PD-6).

## WP03 — CLI: stop, closeout and release

**Prompt**: `tasks/WP03-cli-stop-closeout-release.md`
**Goal**: `session stop --seat` and the `seat status --seat` reconcile turn the exact T3 projection into release evidence for hosted seats. The create path sets the two-homes claim before `Launch`.
**Priority**: P1. **Dependencies**: WP01, WP02.
**Independent test**: `go test -tags hostedintegration ./internal/cli/...`

T012 CLI: tagged `hostedEvidence` hook (exact-run interrupt, bounded poll, one force-stop, R1-2, R1-7) (WP03)
T013 CLI: `observeLaunch` carries the journal; `sendStop` and `reconcileSeat` wiring (R1-9) (WP03)
T014 CLI: two-homes claim sent before `Launch` (FR-007) (WP03)
T015 CLI: a1 deferred items #7 and #10; `hostedResumeHook` seam (WP03)
T016 CLI stop, closeout and release tests for both providers, plus the measured cli cap raise (WP03)

**Risks**: the cli cap rises by its measured delta.

## WP04 — CLI: resume behind both fences

**Prompt**: `tasks/WP04-cli-resume-fences.md`
**Goal**: A released hosted seat resumes on the same thread under a new launch, behind the pre-dispatch fence (with the paused-work refusal) and the post-dispatch own-run check that arms or abandons the handle.
**Priority**: P2. **Dependencies**: WP03.
**Independent test**: `go test -tags hostedintegration ./internal/cli/...`

T017 CLI resume: predecessor lookup and pre-dispatch fence with the paused-work refusal (WP04)
T018 CLI resume: new launch journal, unarmed mint, single dispatch (WP04)
T019 CLI resume: post-dispatch own-run check, then arm or abandon (best-effort interrupt on abandon) (WP04)
T020 CLI `hosted attach`: resume join with the retained bearer, bounded `busy` retry, settle from `seat status` (R1-4, R1-5); recovery text (WP04)
T021 CLI resume tests: two successive resumes, both providers, every fence row; measured cli cap raise (WP04)

**Risks**: security-relevant (arm only after the own-run check passes). Two successive resumes.

## WP05 — Vectors, shipped ratchet, secret scans and docs

**Prompt**: `tasks/WP05-vectors-ratchet-scans-docs.md`
**Goal**: The lifecycle is pinned in vectors for both providers. Shipped builds stay closed and unchanged. Every new channel is scanned for secrets with a planted control. The known limits are documented.
**Priority**: P1, ratchet. **Dependencies**: WP03, WP04.
**Independent test**: the full untagged and tagged suites and the slice vectorgate.

T022 Vectors: the full offline lifecycle (SC-001) and each refusal row paired with its success row (SC-002) (WP05)
T023 Shipped-build ratchet: stop, reconcile and resume stay refused untagged; closed-admission vectors byte-unchanged (WP05)
T024 Secret scans of every new channel, each with a planted positive control (NFR-001, SC-003) (WP05)
T025 Docs: known limits 1 to 6 and the round-2 lines, 4e.2b runbook items, isolation gate for new tagged files (WP05)
T026 Count check, NFR-004 repeat runs, NFR-002 blocked-reply bounds (WP05)

**Risks**: hard-coded counts and ID lists (the a1 lesson).

## WP06 — Live-harness offline hardening (FR-013)

**Prompt**: `tasks/WP06-live-harness-hardening.md`
**Goal**: The five deferred 4e.1 harness items land, each with a test that fails before and passes after, plus the two provisioned-input skips.
**Priority**: P3. **Dependencies**: none (parallel).
**Independent test**: `go test -tags hostedintegration ./cmd/agent-bus/...` (test-only).

T027 Harness: every expected controller log must be present (WP06)
T028 Harness: every capture read is bounded and fails closed (WP06)
T029 Harness: case-insensitive home aliases are refused on macOS (WP06)
T030 Harness: a drift test catches a new home source (WP06)
T031 Harness: the BSD EOF echo strip is anchored after the prompt (WP06)
T032 Harness: provisioned-input skips for `TestHostedProviderSequence` and two `TestHostedCreateVector` subtests (WP06)

**Risks**: none in product code; test-only.

## Dependencies and parallelism

- WP01, WP02 and WP06 can start at once.
- WP03 depends on WP01 and WP02. WP04 depends on WP03. WP05 depends on WP03 and WP04.
- MVP: WP01 + WP02 + WP03 give stop, closeout and release, which is the recovery 4e.2b's live run needs.

## Requirement coverage

| WP | Requirements |
|---|---|
| WP01 | FR-005, FR-011, FR-012, FR-016, C-004, C-007 |
| WP02 | FR-004, FR-007, FR-014, FR-015, FR-016, NFR-001, C-002, C-011 |
| WP03 | FR-005, FR-006, FR-007, FR-014, FR-012, NFR-002, C-005, C-006 |
| WP04 | FR-004, FR-016, FR-012, NFR-002, C-012 |
| WP05 | FR-010, NFR-001, NFR-003, NFR-004, NFR-005, NFR-006, C-001 |
| WP06 | FR-013 |
