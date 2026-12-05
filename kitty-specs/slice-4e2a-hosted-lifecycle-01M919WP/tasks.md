# Tasks: Slice 4e.2a1 hosted attach and readiness (offline, launch closed)

Mission: `slice-4e2a-hosted-lifecycle-01M919WP`. Planning base and merge target: `feat/slice-4e2a-hosted-lifecycle`.

Sources: `plan.md` (including the round-1 and round-2 design revisions, the cap ruling and the confirmation-pass items), `spec.md` (with its three dated amendments), `data-model.md`, `research.md`, `quickstart.md`.

Routing (charter review rule):
- Every code WP is implemented by Codex gpt-6.2-sol (profile `implementer-ivan`) and reviewed by Claude Sonnet, at most two rounds.
- Cap raises are measured deltas at WP approval, landing in the same commit as the code that needs them, with the number in the commit message. The ceilings are in `plan.md` "R2-D ruling".

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Transport: `message.dispatch` through `orchestration.dispatchCommand`, with possible-write semantics | WP01 | |
| T002 | Transport: typed run projection (`id`, `userMessageId`, state) | WP01 | |
| T003 | Transport: retain the origin per (suite, environment ID) before credential-bearing traffic | WP01 | [P] |
| T004 | Double: dispatch with `commandId` dedup, a `{sequence}` reply, and the run projection | WP01 | |
| T005 | Transport and double tests, plus the measured cap raises | WP01 | |
| T006 | Membership: in-memory attach-handle table, tagged build only | WP02 | |
| T007 | Membership: handle redemption as a tagged `session.join` form, in one transaction | WP02 | |
| T008 | Membership: no proof in any durable result; a live projection delivers it once | WP02 | |
| T009 | Membership: tagged-only relaxation of `hostedLaunchClosed()` for a redeemed launch | WP02 | |
| T010 | Membership tests: fresh, refused-keeps-handle, duplicate, expired, stored result | WP02 | |
| T011 | Membership: one test of `seat pause --release` on an unbound starting or uncertain hosted seat | WP02 | [P] |
| T012 | CLI: journal turn identity (`command_id`, `message_id`), written before dispatch | WP03 | |
| T013 | Contract: journal schema, superseding freeze row (next free, expected D76), pins | WP03 | |
| T014 | CLI: attach in the tagged hook (handle, journal, dispatch the turn) | WP03 | |
| T015 | CLI: tagged agent entry point (redeem, store the proof, then the existing confirmation and readiness) | WP03 | |
| T016 | CLI tests for both providers, plus the measured cli cap raise | WP03 | |
| T017 | Vectors and runner: attach-ready, redemption refusals, crosstalk, origin mismatch | WP04 | |
| T018 | Capture scan: new canaries and channels, with planted positive controls | WP04 | |
| T019 | Shipped-binary refusal on a post-bootstrap store; closed-admission vectors unchanged | WP04 | |
| T020 | CI expected count and IDs; NFR-004 repeat runs; NFR-002 blocked reply | WP04 | |
| T021 | Docs: known limits, boundary notes, residual; pin regeneration | WP04 | |
| T022 | Claude pre-allow carrier: dedicated instance with `--settings` (Kent: A for Claude) | WP05 | |
| T023 | Offline exact-set check of the Claude settings file | WP05 | |
| T024 | Exact-instance selection of the dedicated Claude instance before create (IC-06) | WP05 | |

Note (lead ruling 2026-12-05 03:33Z): T017's only shipped vector is the origin mismatch one. The attach-ready and redemption-refusal coverage is owned by tagged tests (WP03 and WP02); see WP04 T017.

## WP01 — Transport and double: turn dispatch, run projection, origin binding

**Prompt**: `tasks/WP01-transport-double-dispatch-projection-origin.md`
**Goal**: The transport can send a turn into an existing thread and read runs with their initiating message. It refuses a same-ID listener with a different origin before any credential leaves. The double models these at the v0.1.11 shapes.
**Priority**: P1, foundation. **Dependencies**: none.
**Independent test**: `go test ./internal/hostedtransport/...` and `go test -tags hostedintegration ./internal/hostedtransport/...`.

T001 Transport: `message.dispatch` through `orchestration.dispatchCommand`, with possible-write semantics (WP01)
T002 Transport: typed run projection (`id`, `userMessageId`, state) (WP01)
T003 Transport: retain the origin per (suite, environment ID) before credential-bearing traffic (WP01)
T004 Double: dispatch with `commandId` dedup, a `{sequence}` reply, and the run projection (WP01)
T005 Transport and double tests, plus the measured cap raises (WP01)

**Risks**: the transport (2 lines of headroom) and the double (9) are near their caps (re-measured 2026-12-05 on feat 6f19f45b, current main). The ceilings are +90 and +100.

## WP02 — Membership: attach handle, redemption, tagged gate

**Prompt**: `tasks/WP02-membership-attach-handle-redemption.md`
**Goal**: The controller mints a single-use, expiring attach handle for a reserved hosted launch, and redeems it in one transaction. Redemption mints the launch proof, binds the session and returns the proof once. The handle and redemption exist only in tagged builds.
**Priority**: P1. **Dependencies**: none (parallel with WP01).
**Independent test**: `go test ./internal/membership/...` and `go test -tags hostedintegration ./internal/membership/...`.

T006 Membership: in-memory attach-handle table, tagged build only (WP02)
T007 Membership: handle redemption as a tagged `session.join` form, in one transaction (WP02)
T008 Membership: no proof in any durable result; a live projection delivers it once (WP02)
T009 Membership: tagged-only relaxation of `hostedLaunchClosed()` for a redeemed launch (WP02)
T010 Membership tests: fresh, refused-keeps-handle, duplicate, expired, stored result (WP02)
T011 Membership: one test of `seat pause --release` on an unbound starting or uncertain hosted seat (WP02)

**Risks**: membership must stay inside its current cap (141 lines of headroom (re-measured 2026-12-05 on feat 6f19f45b, current main)). If release refuses in T011, report to the lead and do not add a path.

## WP03 — CLI attach, journal turn identity, agent entry point

**Prompt**: `tasks/WP03-cli-attach-journal-entry-point.md`
**Goal**: After the 4d create, the tagged hook fetches a handle, journals the turn identity and dispatches the attach turn. The seat agent's tagged entry point redeems the handle and continues through the existing channel confirmation and readiness.
**Priority**: P1. **Dependencies**: WP01, WP02.
**Independent test**: `go test -tags hostedintegration ./internal/cli/...` and the freeze-row gate.

T012 CLI: journal turn identity (`command_id`, `message_id`), written before dispatch (WP03)
T013 Contract: journal schema, superseding freeze row (next free, expected D76), pins (WP03)
T014 CLI: attach in the tagged hook (handle, journal, dispatch the turn) (WP03)
T015 CLI: tagged agent entry point (redeem, store the proof, then the existing confirmation and readiness) (WP03)
T016 CLI tests for both providers, plus the measured cli cap raise (WP03)

**Risks**: cli headroom is 139 (re-measured 2026-12-05 on feat 6f19f45b, current main) and the ceiling is +170. Both D63 forms and D74 must still reopen.

## WP04 — Vectors, capture scan, shipped refusal, CI, docs

**Prompt**: `tasks/WP04-vectors-scan-shipped-refusal-docs.md`
**Goal**: Prove a1 end to end against the double, for both providers. Every secret stays out of every channel, shipped builds still refuse, and operators can read the limits.
**Priority**: P1. **Dependencies**: WP03.
**Independent test**: the provisioned CI vector-gate invocation, with the pass count rising by exactly the a1 vectors.

T017 Vectors and runner: attach-ready, redemption refusals, crosstalk, origin mismatch (WP04)
T018 Capture scan: new canaries and channels, with planted positive controls (WP04)
T019 Shipped-binary refusal on a post-bootstrap store; closed-admission vectors unchanged (WP04)
T020 CI expected count and IDs; NFR-004 repeat runs; NFR-002 blocked reply (WP04)
T021 Docs: known limits, boundary notes, residual; pin regeneration (WP04)

## WP05 — Bus-commands-only pre-allow for Claude (Kent ruled 2026-12-05: A for Claude, C for Codex)

**Prompt**: `tasks/WP05-preallow-gated.md`
**Goal**: Carry each provider's exact bus-command allowlist as Kent rules. **Do not start until the ruling is relayed.**
**Priority**: P2. **Dependencies**: WP04.

T022 Claude pre-allow carrier: dedicated instance with `--settings` (WP05)
T023 Offline exact-set check of the Claude settings file (WP05)
T024 Exact-instance selection of the dedicated Claude instance before create (WP05)

## Parallelism

WP01 and WP02 run in parallel. WP03 needs both, WP04 needs WP03, and WP05 needs WP04. (Kent's C-007 ruling, 2026-12-05, lifted WP05's gate.)

## Shared files (one owner each; later WPs edit them out of map, with a recorded rationale)

| File | Owner | Also edited by |
|---|---|---|
| `internal/buildgate/gates_test.go` | WP01 (transport and double caps) | WP03 (cli cap), WP05 (cli, ruled in: ceiling +91) |
| `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` | WP03 (journal schema pin) | WP04 (vector and doc pins), WP05 |
| `docs/design/slice-4-contracts/vectors/hosted.json` | WP04 | WP05 |

## Out of this mission (a2)

These moved to a2 by the spec amendments dated 2026-12-04:
- FR-004 resume;
- FR-005 stop;
- the recovery and release half of FR-006;
- FR-007 two-homes;
- FR-013 4e.1 hardening;
- the interrupt and force-stop part of FR-011;
- SC-005.
