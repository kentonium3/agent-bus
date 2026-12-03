# Research · Slice 4b seats and terminal launch

## Tmux and launch account

**Decision.** Use tmux on Linux and macOS and Claude Code as the provider. Production uses a private bus socket with a clean server environment and no user tmux config. The invoking user is the default launch account. Support a separate account only through a configured switch that can run non-interactively. Human attach and sign-in remain available for consent and login.

**Rationale.** A detached session with an exact per-launch target gives start, probe, stop and operator attach a common identity. The backend stub currently returns unsupported and exposes a Boolean probe. The parked contract already describes the child and test-double seams. Use a tri-state observation and keep dispatch proof separate. Even a genuine absence says nothing about whether the launcher can still create the session. [`internal/launcher/api.go:17–27`, `internal/launcher/backend.go:9–18`, `docs/design/slice-4-contracts/surfaces.md:151–211,308–346`](../../docs/design/slice-4-contracts/surfaces.md#terminal-backend)

**Alternatives considered.** Provider-only subprocess control leaves no attach path for consent. A mandatory second OS account makes native coverage depend on an optional switch and contradicts ruling 7's baseline. A Boolean probe or exit-code-only absence loses the difference between an absent session and an unreadable backend.

| Item | Evidence or WP1 check |
|---|---|
| Version | Local Linux reports `tmux 3.7c` from `tmux -V`. A probe and detached start against an isolated socket with `-f /dev/null` hit `Operation not permitted` in this sandbox. The probe exited 1, so this is direct evidence that exit 1 alone cannot establish absence. Native behavior and the minimum remain unverified. |
| Targets | Exercise `new-session -d -s ab-<launch-id> -c <workspace>`, `has-session -t =ab-<launch-id>`, `kill-session -t =ab-<launch-id>` and interactive `attach-session` with the same exact target. Verify argument and working-directory handling with spaces and metacharacters. A nearby name must survive stop. |
| Server isolation | A pre-existing default server can supply its environment to panes. Seed it with a harmless sentinel and exercise production dispatch through the private socket. The stub provider must see no sentinel. |
| Probe classification | Success means alive. Recognize only native-tested missing-session and expected no-server outcomes on the configured endpoint as absent, including after the last session exits. Denied access, ambiguous diagnostics, failed switches and timeouts are unknown. Test cold server, a running neighbor, last-session shutdown and pinned launch identity. |
| Minimum version | WP1 runs the same native checks on both OSes against candidate versions and records full version, host, package source and outcomes. Pin the oldest common version actually exercised successfully and reject older/unrecognized versions during preflight. WP3 tests version parsing including upstream suffixes. WP5 uses the same minimum in the runner version check. |
| macOS image | Preinstalled tmux availability is **unknown**. The checked-in workflows and docs at `129ba4e` cite no GitHub-hosted runner image inventory. Provision or explicitly verify the Homebrew `tmux` formula and use its resolved executable. Ubuntu provisions the distro `tmux` package with apt. Both report the resolved version. [`.github/workflows/ci.yml:22–33,266–300`](../../.github/workflows/ci.yml) |
| Account switch | Default direct invocation. Where non-interactive switching is available, prove the child runs under the configured identity, can use its workspace and provider login, and does not receive operator authority. Record unavailable switch coverage. Baseline native and attended macOS checks use the invoking user. |

### Host dependency checks

tmux is a host executable with no Go module change. Under `DIRECTIVE_051` and the `supply-chain-install-safety` tactic, WP1/WP5 record the package source as the runner's Ubuntu archive or official Homebrew formula, with package identity, resolved version and image details. Release freshness and current incident evidence are pending native feasibility and are outside this offline draft. Use stock package-manager install behavior and review the chosen package/formula's install hooks before any exception. There is no new Go lockfile entry. CI records the resolved host package and enforces the tested floor. If the stock runner package cannot meet it, bring a reproducible package source and exact pin to the lead. Dependency challenge is deferred to the orchestrator's post-plan review and WP1 native evidence. There are no contested findings yet.

## Contract and persistence choices

**Decision.** Activate the parked package in place against the live 4a and slice-1 bases, retain format 3, and separate pure status from keyed reporting. A fresh occupied start carries its own probe of the current launch. Confirmed release settles any pending owner receipt as a refusal in the same write. Resume reclaims the saved conversation's existing role slot and invalidates prior readiness when reviving its session.

**Rationale.** Existing shapes cover reservations, launch-linked intents and seat linkage. A previously alive process can exit, and unchanged-policy continuity can reuse a session ID whose readiness is still fresh. The per-start probe and a fresh nonce confirmation address those cases separately. Strict reopen tests verify format-3 compatibility. `internal/membership/join.go:438`, `internal/status/readiness.go:24`, `internal/wake/confirm.go:15–41`, `internal/e2e/reopen_test.go:244`.

**Alternatives considered.** A new contract package would duplicate ownership of the parked interfaces. A format bump would add a migration before cutover. A mutating GET would hide recovery writes and their retry key. Reusing a voluntary leave or hard removal for stop would lose the existing gone-session continuity path. `internal/membership/join.go:138–146`, `internal/membership/expiry.go:49–75`.

## Predecessor deletion inventory (P16)

Measured tracked production Python source in `kentonium3/local-agent-bus` at local HEAD `f9984bd3`. The baseline is **61,572 physical lines in 118 files** under `src/agent_bus/`, including comments and blank lines. The ranges below are inclusive and disjoint. They are a scoped retirement estimate, with shared implementation in some ranges.

| Python source at `f9984bd3` | Lines | What 4b replaces for a terminal seat |
|---|---:|---|
| `src/agent_bus/seats/cli.py:96–151` | 56 | Add/remove seat and map a workspace. |
| `src/agent_bus/seats/roster.py:62–215` | 154 | Build and persist local seat state and identify its binding. |
| `src/agent_bus/seats/operations.py:35–93,108–227` | 179 | Start seats, wait for join and operate pause/resume. These ranges include T3-specific calls that still serve predecessor paths. |
| `src/agent_bus/seats/view.py:40–80` | 41 | Refresh live seat state and present the local seat view. |
| `src/agent_bus/wake_launch.py:30–66` | 37 | Publish a launch manifest and invoke Claude for that conversation. |
| `src/agent_bus/wake_launch_cmd.py:254–263,340–355,363–416,419–478` | 140 | Reserve local launch, construct Claude resume and MCP inputs, publish config and start the process. This driver still has wake and restart callers. |
| **Scoped candidate total** | **607** | Membership, keyed attempts and tmux replace the local terminal behavior after cutover. |

Actual deletion budget for the 4b PR is **0 Python lines**. The predecessor is a separate repo with live callers. The bus lead reviews up to **607 lines** for retirement at the first post-cutover check after both attended runs, verifies callers, and assigns dates to any temporary compatibility code retained. Whole-project fan-out and review, T3 adapter, bridge/ledger, hosted paths and shared restart/migration helpers are outside that deletion estimate. `src/agent_bus/seats/ops_cli.py:43–45`, `src/agent_bus/seats/review.py:31`, `src/agent_bus/seats/bridge.py:85`, `src/agent_bus/wake_cli.py:31`, `src/agent_bus/restart_cmd.py:571`.

## Open questions and evidence owners

| Question | Resolve by |
|---|---|
| What minimum passes across both native hosts? How does each version distinguish absent, denied and cold or exited server? | WP1 native matrix, including exact-target and neighbor-session checks. |
| Does an optional separate-account switch work on each host? Is there a consent-free provider launch? | WP1 records available switch coverage. WP5 records attended smoke with Kent's go after merge. A consent-free claim needs a separate verified run. |
| Which menu query/result shape keeps the ordinary scoped `seat.status --seat` contract intact while allowing a fallback when the project/role pair is invalid? | WP1 freezes a pure operator-only discovery variant, its deterministic ordering and invalid/ambiguous fallback tests. |
| Which durable fields need optional widening for original epoch and reserving receipt lookup? Can the same receipt serve pending and settled replay through the current API pipeline? | WP1 sketches the exact shape and crash tests. WP2 proves the transaction and reopens the store. Notify the lead and record each addition if needed. |
| Which inherited schema and fixture deltas are required to close launch contracts without regressing live 4a and slice 1? | WP1 resolves the ownership of each schema ID and fixture before feature implementation. WP5 checks strict validation plus both regression gates. |
| Can planned growth fit tighter component limits? | Post-plan review rechecks the estimate. Owning WPs measure actual deltas and the lead decides recalibration before WP5 changes a limit. |
