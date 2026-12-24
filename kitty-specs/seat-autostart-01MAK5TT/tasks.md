# Tasks: Seat autostart

**Mission**: `seat-autostart-01MAK5TT` | **Planning branch**: `kitty/mission-seat-autostart-01MAK5TT` | **Merge target**: `feat/seat-autostart`, then one PR into `main`
**Inputs**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [quickstart.md](quickstart.md), [contracts/README.md](contracts/README.md)

Lead rulings folded: m-8w1j1ta5i5k0pf5lh0z93dm6ga (2026-12-24): autostart leaves a removed or revoked seat (frozen row); seat questions stay with worker B's seat-questions mission.

## Subtask Index

| ID | Description | WP | Parallel |
|----|-------------|----|----------|
| T001 | Closed service Kind on units, names and records | WP01 | |
| T002 | Controller listing blind to autostart records | WP01 | |
| T003 | Render systemd and launchd autostart units | WP01 | |
| T004 | Enable and disable through the managers | WP01 | |
| T005 | `autostart enable` / `disable` commands | WP02 | |
| T006 | Executable path and installer steps | WP02 | |
| T007 | Command-level checks | WP02 | |
| T008 | Endpoint wait with an injected sleeper | WP03 | |
| T009 | Enumerate this machine's autostart seats | WP03 | |
| T010 | Autostart options through the shared start path | WP03 | |
| T011 | Per-seat results keeping the evidence reason | WP03 | |
| T012 | Reconciliation table test | WP03 | |
| T013 | Consent after terminal dispatch | WP04 | [P] |
| T014 | Consent in the launch journal | WP04 | [P] |
| T015 | Consent vector checks the real path | WP04 | [P] |
| T016 | Enable vectors, freeze row D125 | WP05 | |
| T017 | Consent in the native tmux job | WP05 | |
| T018 | Native survival evidence job | WP05 | |
| T019 | Rollout note, retiring the host script | WP05 | |
| T020 | Full CI-faithful gate | WP05 | |

## Phase 1 — Foundations

### WP01 — Service kind and the autostart unit

**Goal**: a closed service kind; render, record, register and remove the autostart unit on systemd and launchd; Windows refuses; controller outputs unchanged. **Priority**: P1. **Independent test**: `TestAutostartUnitRendering`, `TestAutostartKindControllerRatchet`.
**Prompt**: `tasks/WP01-service-kind-autostart-unit.md`

T001 Closed service Kind on units, names and records (WP01)
T002 Controller listing blind to autostart records (WP01)
T003 Render systemd and launchd autostart units (WP01)
T004 Enable and disable through the managers (WP01)

**Owns**: `internal/service/**`. **Dependencies**: none. **Size**: 180 lines (+20% 216). **Risks**: controller records made unreadable; seats killed by service teardown.

### WP04 — Detached consent confirmation

**Goal**: the launch child confirms the dev-channels prompt for tmux seats and the journal records it. **Priority**: P1. **Independent test**: consent-call test and the `entry-consent` driver.
**Prompt**: `tasks/WP04-detached-consent.md`

T013 Consent after terminal dispatch (WP04)
T014 Consent in the launch journal (WP04)
T015 Consent vector checks the real path (WP04)

**Owns**: `internal/cli/launch_child.go`, `internal/launcher/child.go`, `internal/cli/seat_evidence.go`, `internal/launcher/consent*.go`. **Dependencies**: none (parallel with WP01–WP03). **Size**: 70 lines (+20% 84). **Risks**: keys typed into the wrong pane; a consent failure failing dispatch.

## Phase 2 — Integration

### WP02 — Autostart enable and disable commands

**Goal**: operator commands `autostart enable|disable` in the frozen response shapes, executable at the install `current` pointer. **Priority**: P1. **Independent test**: `internal/cli` autostart tests.
**Prompt**: `tasks/WP02-autostart-enable-disable-cli.md`

T005 `autostart enable` / `disable` commands (WP02)
T006 Executable path and installer steps (WP02)
T007 Command-level checks (WP02)

**Owns**: `internal/cli/autostart.go`, `internal/cli/autostart_test.go`, `internal/install/autostart*.go`. **Dependencies**: WP01. **Size**: 120 lines (+20% 144).

### WP03 — One-shot autostart run

**Goal**: wait for the bus, enumerate this machine's autostart seats, apply the shared start decision once per seat (dispatch only), report every frozen reason. **Priority**: P1. **Independent test**: `TestAutostartReconcileTable`, `TestAutostartEndpointWait`.
**Prompt**: `tasks/WP03-autostart-run.md`

T008 Endpoint wait with an injected sleeper (WP03)
T009 Enumerate this machine's autostart seats (WP03)
T010 Autostart options through the shared start path (WP03)
T011 Per-seat results keeping the evidence reason (WP03)
T012 Reconciliation table test (WP03)

**Owns**: `internal/cli/autostart_run*.go`, `internal/cli/autostart_sleep*.go`, `internal/cli/start_decision.go`, `internal/cli/seat_attempt.go`. **Dependencies**: WP02. **Size**: 260 lines (+20% 312). **Risks**: stopping a live provider, a duplicate process, waiting for readiness at boot.

## Phase 3 — Contracts, evidence and rollout

### WP05 — Contracts in CI, native evidence and rollout

**Goal**: enable the four vectors with freeze row D125, run consent natively, gather Linux and macOS survival evidence, write the rollout note, run the full gate. **Priority**: P1. **Independent test**: CI `vectors-slice6`, native jobs.
**Prompt**: `tasks/WP05-contracts-ci-rollout.md`

T016 Enable vectors, freeze row D125 (WP05)
T017 Consent in the native tmux job (WP05)
T018 Native survival evidence job (WP05)
T019 Rollout note, retiring the host script (WP05)
T020 Full CI-faithful gate (WP05)

**Owns**: the two `seat-entry.json` vector files, `freeze.md`, `internal/contracttest/gates/testdata/**`, `.github/workflows/ci.yml`, `docs/deployment.md`. **Dependencies**: WP01, WP02, WP03, WP04.

## Dependency graph

WP01 → WP02 → WP03 → WP05; WP04 → WP05. WP04 runs in parallel with WP01–WP03.

## MVP

WP01–WP03 give a working `autostart enable` and `run` on Linux and macOS; WP04 removes the prompt stall; WP05 pins it in CI and proves survival natively.
