---
work_package_id: WP04
title: Live rows, teardown verification and CI
dependencies:
- WP03
requirement_refs:
- C-001
- C-002
- C-003
- C-004
- C-005
- C-006
- FR-001
- FR-002
- FR-003
- FR-004
- FR-006
- FR-008
- FR-009
- NFR-001
- NFR-002
- NFR-003
planning_base_branch: feat/slice-4e1-live-harness
merge_target_branch: feat/slice-4e1-live-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e1-live-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e1-live-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e1-live-harness-01M90B4B
base_commit: 36c6b0607737500201e9fda1ee94715a2cb6a3f5
created_at: '2026-12-04T13:00:46.883768+00:00'
subtasks:
- T015
- T016
- T017
- T018
- T019
history: []
agent_profile: implementer-ivan
authoritative_surface: cmd/agent-bus/
create_intent:
- cmd/agent-bus/hosted_live_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- cmd/agent-bus/hosted_live_test.go
- .github/workflows/ci.yml
role: implementer
tags: []
tracker_refs: []
---

# WP04: Live provider sequences, teardown verification and CI

*Amended by lead re-scope ruling 2026-12-04. This body supersedes the original scope recorded in frozen frontmatter.*

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

Follow the [plan's re-scope](../plan.md#re-scope-lead-ruling-2026-12-04), [spec](../spec.md), [data model](../data-model.md) and [quickstart](../quickstart.md). The live gate belongs to the driver after Kent's explicit go in the driver session (C-001).

## Standing rules (binding for this WP)

- Stay within the two owned files. Add the entry point to the new tagged `cmd/agent-bus/hosted_live_test.go`. Add focused offline coverage and the broad-selection negative check to the existing Linux/macOS `vectors-slice4` job in `.github/workflows/ci.yml`.
- The pairing code and bearer never appear in argv, the environment, child args, IPC, output, logs, evidence or the request log. Preserve snapshot exclusion. Use WP02's explicit-secret scanner and four-form per-channel canary self-test (raw, JSON-escaped, URL-encoded, base64). The live path uses one code and one bearer (NFR-001).
- `TestHostedLive` is delivered by the implementer and run only by the driver after Kent's explicit go in the driver session. The implementer never runs the live body, never pairs and never touches account credentials. Only Kent types the code into the harness's own no-echo prompt (C-001). The offline broad selection must exit through the early skip.
- The harness deletes nothing (FR-008). Kent revokes the session, stops T3 and removes its base. The harness verifies credential rejection while T3 is up, then verifies the base is gone. Avoid implicit cleanup of the live base through `t.TempDir` or a fixture cleanup callback.
- Run gofmt on the owned Go file before finishing. Never print the process environment. In commit text, use `kentonium3/agent-bus#N` for issue references. No bare `#N`. Keep hosts, IPs, secrets, token paths and personal paths out of public code, tests and records (C-006).
- Codex implements and Sonnet reviews, at most two rounds (C-005). If the provider filter forces Claude Opus to implement, Codex reviews read-only. If no qualifying independent reviewer can complete review, park the WP. Keep the lean slice-end audit.

## Objective

Wire the approved helper path into the live proof for both providers, including the changed-payload and operator teardown checks. Add deterministic offline coverage in CI and prove that broad selection cannot enter the live flow.

## Context

Depends on WP03, which depends on WP02. Reuse WP02's private terminal, guard, base, witness and evidence helpers and WP03's shared provider sequence, tripwire and lifecycle. New live code uses `hostedintegration && (linux || darwin)`. Opening hosted launch and the follow-up Slice 4e.2 work are out of scope (C-003, C-004).

Live restore and re-pair are deferred to Slice 4e.2.

> **Sanctioned cross-WP edits (lead ruling 2026-12-04, WP04 helper boundary).** WP04 may make these edits outside its owned files. Its reviewer checks (a) and (b) as secrecy-relevant surfaces.
> - **(a)** In `cmd/agent-bus/hosted_create_test.go` (WP03-owned), split the suite constructor. The double path stays byte-for-byte as WP03 approved it, and a test proves the offline provider sequence still passes unchanged. A live variant takes the base and origin ONLY from the WP02 witness.
> - **(b)** In `cmd/agent-bus/hosted_live_guard_test.go` (WP02-owned), change the capture channel set to the in-process design. `argv` and `env` are the test process's own, scanned in memory and never printed. Drop `worker_args` and `ipc` as "no worker in 4e.1 (moved to 4e.2)". Every remaining channel stays REQUIRED; nothing becomes optional. This revises analysis run 1 C3's channel set to match the re-scope.
> - **(c)** Teardown proof by contrast: the same exact Lookup with the same bearer succeeds before Kent revokes and is refused after, with the witness re-checked in between while T3 is still up. The transport maps HTTP 400/401/403 to one refusal code, which is why the proof works by contrast rather than by status code. No transport change.
> - Cap: at most 60 added test/support lines including (a) and (b); 0 product lines.
> - **(d), sanctioned 2026-12-04 (lead ruling, after review cycle 1, finding 4):** a `hostedLoad` package variable in `cmd/agent-bus/hosted_create_test.go`, defaulting to `install.LoadT3Pairing` so the double path is unchanged. The live test swaps in a wrapper that re-witnesses (environmentId, origin) before the bearer loads. The caps above are superseded by the final measured caps and the security-fix amendment in spec.md.

## Detailed Subtasks

### Subtask T015: Wire exact opt-in, D1 setup and single pairing (FR-001, FR-002, FR-003, C-001, C-002)

- Run parameters also include the machine context (a symbolic host label) and the account per provider (a symbolic label naming which of Kent's provider CLI logins is used; never a credential). Both are recorded only as symbols in the evidence. *(FR-003; analysis run 4 C5, 2026-12-04)*

**Purpose.** Bind the run to a deliberate operator action and a witnessed disposable instance.

- Apply WP02's prerequisite checks before setup or discovery. Require `^TestHostedLive$`, explicit opt-in, outside CI, a foreground private controlling terminal, no multiplexer and the typed confirmation that the terminal is private and unrecorded. The driver separately requires Kent's explicit go in the driver session.
- After the guard, use WP02's exclusive `0700` random dedicated-base creation, nonce marker and recorded directory identity. Show the generated base only in Kent's private terminal so he can start T3 with `--base-dir`. Require the nonce marker and refuse a base whose symlink-resolved path equals or is inside `~/.t3`, `T3CODE_HOME` or a linked-worktree `.t3`. Before secret use, apply 4d's runtime-record check (owner, mode, loopback origin) and require the `environmentId` recorded at setup. There is no `lsof` listener witness. *(D1 simplification, lead ruling 2026-12-04; analysis run 3 I4)* Apply 4d loopback IP literal, no-proxy, no-redirect, no-downgrade and runtime-record ownership checks.
- Accept the provider set (default `claude_code` and `codex`), disposable project ID, actual model and expected instance for each selected provider, and private evidence path as run parameters. Both providers are required for SC-002. *(analysis run 1 C4, 2026-12-04)*
- Kent starts T3 and signs in. After a successful witness, arm teardown before asking Kent to run `t3 pair --base-dir <base>` with both read and operate scopes in his own private terminal. Read the code only through the harness's no-echo reader, with Kent typing it. Pair once for the suite and share that pairing with both provider rows. Track any issued bearer for revocation verification even if pairing publication fails. *(analysis run 1 C2, 2026-12-04)*
- The driver briefs Kent that the provider CLIs use their real account homes (`~/.claude` and `~/.codex`) and the run is in his accounts. Install no account configuration and keep the parameter values private.

**Validation.** Use WP02's tests and T019's broad negative offline. The driver's live gate verifies setup ordering and the pinned witness.

### Subtask T016: Compose the live provider sequences (FR-003, FR-004, FR-006)

- Invoke WP03's shared helper once per selected provider, defaulting to `claude_code` and `codex`, under the same pairing and bounded lifecycle. Select the expected instance and model for the disposable project, create one thread, then verify its exact Lookup projection has the same thread identity and zero messages and runs.
- Check each real reply against the corresponding shape established by the double. Retry the attempt created in that row with only the payload changed. Require `retry_key_reused` and zero trips with the pre-write tripwire armed. The offline positive control proves hook reachability.
- SC-002 requires both providers. A row failure, shape mismatch or deadline exhaustion produces a symbolic outcome and proceeds to teardown verification.

### Subtask T017: Verify operator teardown through failure and cancellation (FR-008, NFR-003, C-001, C-002)

**Purpose.** Verify grant disposition, rejection of any issued bearer by the witnessed server and absence of the isolated base. *(analysis run 1 C2, 2026-12-04)*

- Use WP03's whole-run INT/TERM/HUP/QUIT context, bounded prompts and cleanup reserve. Within the internal 15-minute finish/fail budget, use a fresh bounded cleanup context after cancellation so verification can proceed. All children are reaped. Verify any identity still accessible against setup and leave a foreign or unexpectedly replaced instance for Kent.
- Cover interruption from grant issuance onward. If the prompt or exchange fails after Kent runs `t3 pair`, Kent revokes any unused grant. Teardown remains incomplete while the grant's disposition is unknown. *(analysis run 1 C2, 2026-12-04)*
- For any issued bearer, Kent revokes the session while the witnessed T3 remains reachable. Verify an authenticated request using the old credential gets a server authentication rejection from that instance. Local expiry, connection failure and a stopped listener leave verification incomplete. *(analysis run 1 C2, 2026-12-04)*
- Once grant disposition is known and rejection of any issued bearer is verified, Kent stops T3 and removes the base. *(analysis run 1 C2, 2026-12-04)* Verify that the recorded base path is gone. The harness deletes nothing, including threads, files and directories. It issues no revoke or stop itself. Pending verification leaves SC-002 pending even when all create rows pass.

**Validation.** The driver's evidence establishes grant disposition, including unused-grant revocation after a failed or interrupted prompt or exchange, and rejection of any issued bearer while T3 is up before verifying base absence. Unknown grant disposition leaves teardown incomplete. *(analysis run 1 C2, 2026-12-04)*

### Subtask T018: Scan captures and evidence and hand off the driver gate (FR-009, NFR-001, C-001, C-006)

- Use WP02's explicit-secret scanner on every required private capture, including controller logs, dedicated T3 captures, child streams, request logs, actual live launch arguments, other child arguments, child environment and IPC payloads. Scan for the one pairing code and bearer. Scan the serialized evidence before creating the sink. A hit or unavailable required capture prevents SC-002 acceptance. Report only the channel and a symbolic outcome.
- Use WP02's D1 writer for the owner-only evidence file, created with `O_EXCL` inside the harness-created `0700` directory outside the repository. Keep the fixed evidence fields, with a symbolic operation in the existing checkpoint field, outcome, match/dedup, counts and teardown booleans. The driver records only the symbolic summary.
- Hand off the [quickstart](../quickstart.md#live-run-driver-only-on-kents-go-in-the-driver-session). The driver checks the T3 pin, uses the exact selector and live opt-in with the real-time tagged test executable, and allows an outer timeout of about 25 minutes for the internal 15-minute run and teardown budget. Kent operates the live terminal.

### Subtask T019: Select focused offline tests and prove broad-selection refusal (FR-002, C-003, SC-001)

- Add one compact focused step to the Linux/macOS `vectors-slice4` job for `TestHostedTTY`, `TestHostedLiveGuard` and `TestHostedProviderSequence`. Supply the existing real-time executable (`$RUNNER_TEMP/agent-bus-release`) as both 4d binary inputs to the focused invocation because only the WP03 sequence uses the managed fixture. Keep the managed vector job's separate logical-time setup.
- Add a tagged negative invocation using the broad selector `TestHostedLive` and `AGENT_BUS_4E1_LIVE=1`. Require the actual `TestHostedLive` skip and its selector-specific reason before setup or discovery. Check the Go test exit status and the skip evidence so a failed invocation or absent test fails the check. This isolates the selector check even in CI or without a TTY.
- Keep the ordinary untagged suite, where the live entry point is absent.

## Definition of Done

- `TestHostedLive` composes WP02's guard, base and witness, Kent's single pairing, WP03's sequence per provider, D1/D2 teardown verification, and the complete canary scan and evidence write.
- Focused and broad-selection offline gates pass. The handoff records their evidence and platform coverage. The driver's Kent-authorized SC-002 live proof is the remaining live gate.

## Acceptance commands

Run offline from the repository root. Both 4d binary variables are scoped to the offline focused invocation for `TestHostedProviderSequence`. The other focused tests, broad negative and driver's live invocation do not use them.

```bash
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
work4e="$(mktemp -d)"
go build -mod=readonly -o "$work4e/agent-bus" ./cmd/agent-bus
AGENT_BUS_4D_PRODUCT_BIN="$work4e/agent-bus" AGENT_BUS_4D_CANDIDATE_BIN="$work4e/agent-bus" \
  go test -mod=readonly -count=1 -tags hostedintegration ./cmd/agent-bus \
  -run '^TestHosted(TTY.*|LiveGuard.*|ProviderSequence)$'
AGENT_BUS_4E1_LIVE=1 go test -mod=readonly -count=1 -v -tags hostedintegration \
  ./cmd/agent-bus -run 'TestHostedLive'
go test -mod=readonly -count=1 ./...
go test -mod=readonly -c -tags hostedintegration -o "$work4e/hosted-live.test" ./cmd/agent-bus
```

The broad command must succeed and report the selector-specific reason and exact `--- SKIP: TestHostedLive (` marker. Capture privately and require both in CI. See [quickstart](../quickstart.md#live-run-driver-only-on-kents-go-in-the-driver-session) for the driver invocation.

## Size

Expected WP04 additions are **50–70 lines** for live composition, teardown verification and the CI step. Mission caps (NFR-002) are **10 product, 650 test/support and 660 Go lines overall**. Reuse WP02 and WP03 helpers, compress and measure before commit.

## Risks

- CI or non-TTY can mask a broken selector check. Require the selector-specific skip in a broad tagged invocation with opt-in.
- Local credential expiry or premature shutdown can be mistaken for revocation. Require server rejection from the reachable witnessed instance before removal.
- Generic fixture cleanup can remove the live base implicitly. Audit all cleanup registrations and keep base removal with Kent.

## Reviewer Guidance

Trace the guard before setup and credential use, the single pairing, and one shared sequence for each provider. Verify exact Lookup and shape checks and that the tripwire is armed for each same-attempt changed-payload retry. Review teardown ordering and failure paths, the complete capture scan and the CI assertion for the actual selector-specific skip.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts are on `kitty/mission-slice-4e1-live-harness-01M90B4B`, consolidating into `feat/slice-4e1-live-harness` for one PR to `main`. Execution worktrees are allocated per computed lane from `lanes.json`. Use the computed lane and let the workflow select the base.

Implementation command:

```bash
spec-kitty agent action implement WP04 --agent <name> --mission slice-4e1-live-harness-01M90B4B
```
