# Tasks: Slice 4e.2b hosted live proof and admission flip

Mission: `slice-4e2b-hosted-live-flip-01M94920`. Planning base and merge target: `feat/slice-4e2b-hosted-live-flip`.

Sources:
- `plan.md`, including the lead's PD rulings (23:47Z), the post-plan review amendments (round 1, P1–P10) and the P5 ruling (23:53Z). Where they differ from earlier sections, they win.
- `spec.md`, `research.md`, `data-model.md`, `quickstart.md`.

Routing:
- Codex gpt-6.2-sol (profile `implementer-ivan`) implements every code WP.
- Worker B (Claude, cross-provider) reviews: two rounds for code, one for test-only or tooling.
- Every prompt carries the lean-delivery@1 posture block.
- Caps rise only by measured deltas, in the same commit.
- Every WP verification runs the full untagged `./...`, the full tagged `./...` and the slice vectorgates.

**Gates:**
- WP06 and WP07 are **not claimed** until worker B's live-run record is green for that provider and Kent's explicit go is recorded (C-001).
- WP07 also waits for Kent's Codex carrier decision.
- A red live run means no flip for that provider.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Core: `hostedLaunchAllowed(goos, provider)` (false for windows and unknown providers), tagged open variant, shipped per-provider files; table test | WP01 | |
| T002 | Membership FR-002: re-key the evidence gate and `joinLaunch` handle requirement on `backend == hosted`; keep the unredeemed distinction | WP01 | |
| T003 | Membership P3: a hosted start with a non-placeholder digest refuses | WP01 | |
| T004 | Membership FR-003: the real `predecessor_launch_id` writer; D78 widens the public `reservation_view` | WP01 | |
| T005 | CLI P6: `cli/seat.go` and `cli/seat_evidence.go` hosted checks re-keyed on the backend | WP01 | |
| T006 | WP01 tests: FR-002 and P3 must-covers with same-fixture positive controls, on an open (tagged) build | WP01 | |
| T007 | API FR-001: the real hosted reservation path as a second transaction under the feature lock (P2) | WP02 | |
| T008 | API: replay-safety and recheck tests (same-key replay, hold between snapshot and write), FR-009 Windows | WP02 | |
| T009 | CI: `./internal/api` in the tagged job (P4) | WP02 | |
| T010 | CLI: untag and promote the hosted cli, transport and install files; install the Create, Attach and Preallow hooks from `cmd/agent-bus/dispatch.go` | WP03 | |
| T011 | CLI P5: resolve the T3 project from the seat workspace; provider from the seat; per-provider model from owner-only local config | WP03 | |
| T012 | CLI FR-004: claim on every hosted create; FR-005 pre-allow wired; FR-010 and FR-013 tests | WP03 | |
| T013 | CLI PD-8: a replayed join never prints the proof (owning test plus proof-file positive control) | WP03 | |
| T014 | CLI A16 cleanup; D79 promoted-surface shapes; isolation gate retargeted; `TestHostedLifecycle` on the real entry points | WP03 | |
| T015 | CLI FR-006: role instructions shown to the hosted agent before the acknowledgement | WP04 | |
| T016 | CLI FR-007: `agent-bus hosted pair` with the promoted no-echo reader; `--model provider=M` re-settable | WP04 | |
| T017 | WP04 PTY and wire tests: echo off, planted secrets absent, delivery before ACK | WP04 | |
| T018 | Contract: `hc-hosted-create-open-control`, superseded tails, pins, count 80 (81 per the 2026-12-06 correction in plan.md PD-3), CI | WP05 | |
| T019 | NFR-003 shipped-build scans with planted controls | WP05 | |
| T020 | Live harness: Phase D probe recording (FR-011), O1–O5 and NFR-001/002/005 recording | WP05 | |
| T021 | Docs: FR-012 known-limit reconciliation draft (a1 KL10 retired), D79 row text | WP05 | |
| T022 | Flip Claude Code: shipped policy open for `claude_code`; the closed-control vector narrowed to Codex; dispositions and the note to Kent | WP06 | |
| T023 | Flip Codex: shipped policy open for `codex`; the closed-control vector retargeted or retired; dispositions | WP07 | |

## WP01 — Core policy and hosted guarantees keyed on the backend

**Prompt**: `tasks/WP01-core-policy-hosted-guarantees.md`. **Dependencies**: none. **Admission**: shipped closed, tagged open.

T001 Core: `hostedLaunchAllowed(goos, provider)` (false for windows and unknown providers), tagged open variant, shipped per-provider files; table test (WP01)
T002 Membership FR-002: re-key the evidence gate and `joinLaunch` handle requirement on `backend == hosted`; keep the unredeemed distinction (WP01)
T003 Membership P3: a hosted start with a non-placeholder digest refuses (WP01)
T004 Membership FR-003: the real `predecessor_launch_id` writer; D78 widens the public `reservation_view` (WP01)
T005 CLI P6: `cli/seat.go` and `cli/seat_evidence.go` hosted checks re-keyed on the backend (WP01)
T006 WP01 tests: FR-002 and P3 must-covers with same-fixture positive controls, on an open (tagged) build (WP01)

## WP02 — API hosted admission path

**Prompt**: `tasks/WP02-api-admission-path.md`. **Dependencies**: WP01.

T007 API FR-001: the real hosted reservation path as a second transaction under the feature lock (P2) (WP02)
T008 API: replay-safety and recheck tests (same-key replay, hold between snapshot and write), FR-009 Windows (WP02)
T009 CI: `./internal/api` in the tagged job (P4) (WP02)

## WP03 — Shipped hosted CLI and native wiring

**Prompt**: `tasks/WP03-cli-promotion-wiring.md`. **Dependencies**: WP02.

T010 CLI: untag and promote the hosted cli, transport and install files; install the Create, Attach and Preallow hooks from `cmd/agent-bus/dispatch.go` (WP03)
T011 CLI P5: resolve the T3 project from the seat workspace; provider from the seat; per-provider model from owner-only local config (WP03)
T012 CLI FR-004: claim on every hosted create; FR-005 pre-allow wired; FR-010 and FR-013 tests (WP03)
T013 CLI PD-8: a replayed join never prints the proof (owning test plus proof-file positive control) (WP03)
T014 CLI A16 cleanup; D79 promoted-surface shapes; isolation gate retargeted; `TestHostedLifecycle` on the real entry points (WP03)

## WP04 — Agent-facing delivery and pairing

**Prompt**: `tasks/WP04-role-delivery-pairing.md`. **Dependencies**: WP03.

T015 CLI FR-006: role instructions shown to the hosted agent before the acknowledgement (WP04)
T016 CLI FR-007: `agent-bus hosted pair` with the promoted no-echo reader; `--model provider=M` re-settable (WP04)
T017 WP04 PTY and wire tests: echo off, planted secrets absent, delivery before ACK (WP04)

## WP05 — Contract, shipped scans, live-harness phases and known limits

**Prompt**: `tasks/WP05-contract-harness-limits.md`. **Dependencies**: WP04.

T018 Contract: `hc-hosted-create-open-control`, superseded tails, pins, count 80, CI (WP05)
T019 NFR-003 shipped-build scans with planted controls (WP05)
T020 Live harness: Phase D probe recording (FR-011), O1–O5 and NFR-001/002/005 recording (WP05)
T021 Docs: FR-012 known-limit reconciliation draft (a1 KL10 retired), D79 row text (WP05)

Then: **the live run** (worker B's runbook, Phases A–F) on the tagged candidate, with Kent's explicit go.

## WP06 — Flip Claude Code (gated)

**Prompt**: `tasks/WP06-flip-claude-code.md`. **Dependencies**: WP05, plus the green Claude Code live run and Kent's go.

T022 Flip Claude Code: shipped policy open for `claude_code`; the closed-control vector narrowed to Codex; dispositions and the note to Kent (WP06)

## WP07 — Flip Codex (gated)

**Prompt**: `tasks/WP07-flip-codex.md`. **Dependencies**: WP06, plus the green Codex live run, Kent's carrier decision and his go.

T023 Flip Codex: shipped policy open for `codex`; the closed-control vector retargeted or retired; dispositions (WP07)

## Dependencies

The chain is fully serial: WP01 → WP02 → WP03 → WP04 → WP05 → live run → WP06 → WP07 (a consequence of P1, noted by the round-2 review).

## Requirement coverage

| WP | Requirements |
|---|---|
| WP01 | FR-001, FR-002, FR-003, FR-009, C-003 |
| WP02 | FR-001, FR-009 |
| WP03 | FR-004, FR-005, FR-010, FR-013, NFR-003, NFR-004, C-005, C-006, C-007 |
| WP04 | FR-006, FR-007, NFR-003 |
| WP05 | FR-008, FR-011, FR-012, NFR-001, NFR-002, NFR-003, NFR-005 |
| WP06 | FR-001, FR-012, C-001 |
| WP07 | FR-001, FR-012, C-001, C-004 |
