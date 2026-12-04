---
work_package_id: WP02
title: Private input, scanner, guard and evidence
dependencies: []
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-009
- NFR-001
- NFR-002
- NFR-003
- C-001
- C-002
- C-003
- C-005
- C-006
planning_base_branch: feat/slice-4e1-live-harness
merge_target_branch: feat/slice-4e1-live-harness
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e1-live-harness. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e1-live-harness unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e1-live-harness-01M90B4B
base_commit: b5bd3e376d12330faf5f2f63db2498b0a34b698d
created_at: '2026-12-04T11:31:54.008029+00:00'
subtasks:
- T004
- T005
- T006
- T007
- T008
history: []
agent_profile: implementer-ivan
authoritative_surface: cmd/agent-bus/
create_intent:
- cmd/agent-bus/hosted_tty_test.go
- cmd/agent-bus/hosted_tty_linux_test.go
- cmd/agent-bus/hosted_tty_darwin_test.go
- cmd/agent-bus/hosted_live_guard_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- cmd/agent-bus/hosted_tty_test.go
- cmd/agent-bus/hosted_tty_linux_test.go
- cmd/agent-bus/hosted_tty_darwin_test.go
- cmd/agent-bus/hosted_live_guard_test.go
- internal/hostedtransport/t3double/double.go
role: implementer
tags: []
tracker_refs: []
---

# WP02: Private input, scanner, guard and evidence

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

> **Superseded detail (D1 simplification, lead ruling 2026-12-04; analysis run 4 I6).** WP02 is approved as implemented to the D1 simplification in spec.md: a resolved-path guard on a harness-created, marker-carrying base (no file-identity ancestry graph); 4d's runtime-record check plus the setup `environmentId` (no listener witness); O_EXCL evidence in a harness-created 0700 directory (no aliased-target machinery); and a seventh PTY row (partial input then SIGINT) proving the flush. Where T005, T006, T008 or the Definition of Done below say otherwise, the D1 note wins.

Use the lead's post-plan revision and amendments in [plan](../plan.md), [spec](../spec.md), [data model](../data-model.md), [research](../research.md) and [quickstart](../quickstart.md). This WP supplies the terminal, scanner, guard and evidence helpers. WP04 wires live setup and teardown. WP03 supplies worker lifecycle and the rehearsal.

## Standing rules (binding for this WP)

- Stay within the five owned files. New test code uses `hostedintegration && (linux || darwin)`, with OS-specific PTY adapters remaining test-only. Reuse the pinned `golang.org/x/sys/unix` and existing 4d transport and scanner logic (C-003, NFR-002).
- The pairing code and bearer never appear in argv, env, worker args, IPC, output, logs, evidence or the request log. Preserve snapshot exclusion. Keep the code in the reader process. Use only synthetic secrets in offline tests and prove all four canary forms independently (NFR-001). Kent alone types the real code into the harness's no-echo prompt (C-001).
- Run gofmt on owned Go files before finishing. Never print the process environment. In commit text, use `kentonium3/agent-bus#N` for issue references. No bare `#N`. Keep hosts, IPs, secrets, token paths and personal paths out of public code, tests and records (C-006).
- Codex implements and Sonnet reviews, at most two rounds (C-005). If the provider filter forces Claude Opus to implement, Codex reviews read-only. If no qualifying independent reviewer can complete review, park the WP. Keep the lean slice-end audit.

## Objective

Deliver a bounded no-echo input helper, a fail-closed live guard and dedicated-instance witness, and a private symbolic evidence writer backed by the shared scanner.

## Context

No dependency. Share this package's helpers with WP03 and WP04, with a small call surface for bounded terminal input, allowlist setup and validation, witness data, and scan-before-write evidence. The harness handles one code and one bearer generation in this slice. Setup identity is the nonce-marked directory plus witnessed instance. Runtime-record inode or digest is unsuitable because T3 replaces the record atomically.

## Detailed Subtasks

### Subtask T004: Read from the verified terminal with exact echo restoration (FR-001, NFR-001, NFR-003, C-001)

**Purpose.** Preserve the full terminal mode on every exit path.

- In `cmd/agent-bus/hosted_tty_test.go` verify foreground control of the terminal and refuse non-TTY input. The guard must require typed confirmation that the terminal is private and unrecorded. Refuse `TMUX` or `STY`.
- Use a trusted absolute `stty` executable with the same open terminal descriptor as stdin, without `-F` or `-f`. Save the complete mode with `stty -g`. Register cancellation and the restore before `stty -echo`. Refuse missing or failing `stty` before accepting secret input.
- Serialize disable, bounded read and restore. Discard partial code on error or interruption, and restore through a fresh bounded context with the result checked. Ensure a failed disable after any mode change still reaches restore. Prompts and errors are symbolic.

**Validation.** The PTY test observes echo-off before input and compares the complete original mode after exit. Restoring only the echo bit would miss a mode change.

Treat terminal setup errors as refusals. Time-bound save, disable and restore independently of the read, and complete restoration before reporting cancellation or returning a code. A code can be used only when the read and restore both succeeded.

### Subtask T005: Prove the six terminal paths on Linux and macOS (FR-001, NFR-002, NFR-003)

**Purpose.** Verify kernel terminal behavior on both target OSes.

- Add small test-only slave adapters in `cmd/agent-bus/hosted_tty_linux_test.go` and `cmd/agent-bus/hosted_tty_darwin_test.go`. Use Linux `/dev/ptmx` with `TIOCSPTLCK` and `TIOCGPTN` and the macOS equivalent ioctls.
- Use one `TestHostedTTY` table in `hosted_tty_test.go`. Cover success, EOF/error, cancellation, SIGINT, SIGTERM and non-TTY refusal. A child reads a synthetic code. Wait for observable echo-off before injecting bytes or interrupting, keep the slave open for full mode readback, and verify that the code is absent from the terminal output.
- Keep one Wait owner, a bounded kill/reap fallback and symbolic diagnostics. EOF/error must exercise the read path after mode change. Non-TTY refusal must occur before any secret prompt.

**Validation.** Run the focused tests on Linux and macOS. Both signal cases must exercise the handled interruption and restore path before reaping.

| PTY case | Observe before reaping |
|---|---|
| Success | Echo-off, complete synthetic input accepted and original mode restored |
| EOF/error | Echo-off first, read refusal and original mode restored |
| Cancel | Echo-off first, partial input discarded and original mode restored |
| SIGINT | Echo-off first, interrupted read and original mode restored |
| SIGTERM | Echo-off first, interrupted read and original mode restored |
| Non-TTY | Early refusal without a secret prompt |

### Subtask T006: Allowlist the base and witness the instance (FR-002, FR-003, C-001, C-002)

**Purpose.** Reach discovery and credential use only for the intended dedicated instance.

- In `cmd/agent-bus/hosted_live_guard_test.go` implement the prerequisite checks for the integration tag, exact `-test.run` of `^TestHostedLive$`, explicit opt-in, no CI, foreground controlling terminal, no multiplexer and typed private/unrecorded confirmation. Refuse before discovery or setup on any failed check. Preserve a symbolic selector-specific skip reason that WP04 can verify even with opt-in set in CI.
- Provide the setup helper for exclusive creation of a random `0700` dedicated base with a nonce marker and recorded directory identity. WP04 calls it after Kent's go and the interactive guard. The base is admissible only if its marker matches and its directory identity agrees with setup. Empty and relative bases are refused.
- Resolve symlinks and compare file identity for equal, ancestor and descendant relationships with `~/.t3`, `T3CODE_HOME` and a linked-worktree `.t3`. Use identity for both sides of the relationship. A clean pathname prefix alone does not establish identity. Refuse missing or foreign markers and changed identities.
- Pin the `userdata` or `dev` runtime-record variant and witness owner ID, PID, start time, origin and environment ID. Verify that the witnessed server's actual listener is loopback-only. An advertised loopback origin by itself is insufficient. Verify the witness again at the appropriate use boundary and fail closed on unexplained runtime-record replacement. Preserve 4d's owner check, loopback IP literal restriction, direct connections, and refusal of proxies, redirects and downgrade.
- Add focused `TestHostedLiveGuard` cases using synthetic setup and runtime facts. Include broad selection with opt-in, CI and non-private/non-TTY inputs, multiplexers, empty/relative bases, foreign marker or identity, protected directory equality and both ancestry directions through symlinks, and a listener that fails the witness despite a plausible advertised origin.

**Validation.** Assert by phase. A failed interactive prerequisite results in zero calls to setup or discovery. A failed instance witness after setup, including a wrong listener or an unexpectedly replaced runtime record, results in zero pairing or credential use. Cover both witness failures and the allowlisted case. *(analysis run 1 A1, 2026-12-04)*

The witness helper returns the pinned facts WP04 needs again for teardown verification. A listener check should distinguish a loopback socket from wildcard or other non-loopback binds at the relevant port. The public result carries only allow/refuse and the symbolic reason.

### Subtask T007: Extract the scanner over explicit secrets (FR-009, NFR-001)

**Purpose.** Scan live captures with the same logic as the T3 double.

- In `internal/hostedtransport/t3double/double.go` extract the existing scan loop to a package-level scanner that accepts explicit secrets. Keep `(*Fixture).CleanText` as the wrapper over its fixture code and bearer, preserving `CleanCapture` and all existing call sites.
- Preserve raw, JSON-escaped, URL-encoded and base64 detection, including forced escapes where the ordinary encoders reproduce the raw token. Handle empty optional inputs safely. A scan failure reports the channel symbol only.

**Validation.** In `hosted_live_guard_test.go` exercise four independent plants per scanned channel using synthetic code and bearer. Ensure the encoded forms are distinct from the raw plant and each hits the actual collector/scan path. Cover argv/env and worker arguments, IPC, both output streams, logs including controller and dedicated T3 captures, request log and serialized evidence. Use private synthetic inputs for the tests. Preserve existing offline snapshot canary coverage.

Use a clean synthetic control for the same scanner path so a scanner that rejects every capture fails the self-test.

### Subtask T008: Screen fixed-field evidence before creating its sink (FR-009, NFR-001, C-006)

**Purpose.** Keep the public record symbolic and fail closed on contaminated or unavailable required inputs.

- In `hosted_live_guard_test.go` define the fixed record with provider, checkpoint, outcome code, match/dedup, thread/message/run counts and teardown booleans. The checkpoint symbols are `hosted_journal`, `write_before_read`, `hosted_reply` and `changed_payload`. Keep raw identifiers and paths private.
- Scan each required capture and the serialized record with the single live code and bearer before the first evidence write. An unavailable required capture leaves SC-002 pending. A failed scan leaves the evidence sink unwritten.
- Require a verified owner-only private directory outside the repository and exclusively create the evidence file with mode `0600`. Refuse existing or aliased targets, including symlink aliases. Keep the rejection diagnostics symbolic.
- Add `TestHostedLiveGuard` evidence cases for clean creation, secret detection in each form, a missing capture and an existing or aliased destination. Check the intended destination remains untouched on refusal.

## Definition of Done

- The six PTY cases prove exact restore or safe refusal on both target OSes.
- Guard helpers fail before discovery on unsafe input and supply the dedicated-base identity and listener witness that WP04 uses.
- The double's wrapper still works, each canary form is detected per channel, and the writer accepts only a clean symbolic record at a new private target.

## Acceptance commands

Run from the repository root. The focused command selects only tests using synthetic inputs. Run the same command on Linux and macOS.

```bash
export GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOVCS='*:off'
go test -mod=readonly -count=1 -tags hostedintegration ./cmd/agent-bus   -run '^TestHosted(TTY.*|LiveGuard.*)$'
go test -mod=readonly -count=1 -tags hostedintegration ./internal/hostedtransport/...
```

## Size

TTY and PTY **100–136 lines**. Scanner, guard, witness and evidence **109–153 lines**. Count the scanner extraction as test support. Mission caps (NFR-002) are **10 added Go lines product, 470 test/support, 480 total**.
Build to the low end, one table per family, shared 4d helpers, no per-case scaffolding. Compress any draft over its grounded share before measuring. If the compressed mission total exceeds 470 test/support lines, give the lead the per-family numbers.

## Risks

- A signal delivered before echo-off or a parent that closes the slave early makes terminal recovery unproven.
- A textual path check or address printed by the runtime record can miss an aliased directory or an externally bound listener.
- A synthetic encoding that equals its raw canary can conceal a scanner gap.

## Reviewer Guidance

Trace exact mode restoration and one-owner child reaping on every PTY path. Trace the prerequisite checks through base identity and the listener witness. Review refusal ordering and confirm scan-before-create across the real collection paths.

## Review notes

Notes from later reviews are appended here. None yet.

## Branch strategy

Planning artifacts are on `kitty/mission-slice-4e1-live-harness-01M90B4B`, consolidating into `feat/slice-4e1-live-harness` for one PR to `main`. Execution worktrees are allocated per computed lane from `lanes.json`. Use the computed lane and let the workflow select the base.

Implementation command:

```bash
spec-kitty agent action implement WP02 --agent <name> --mission slice-4e1-live-harness-01M90B4B
```
