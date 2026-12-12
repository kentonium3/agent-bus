# Mission Specification · Slice 4e.1 live hosted-create harness and live run

**Mission** `slice-4e1-live-harness-01M90B4B`  
**Target branch** `feat/slice-4e1-live-harness`  
**Created** 2026-12-04  
**Status** Draft  
**Input** Binding lead rulings of 2026-12-04 (4e split, start, size rebalance and discovery confirmation), [Slice 4d spec](../slice-4d-hosted-transport-01M8YJG8/spec.md) with its amended SC-004, and the 4e scope note (see kentonium3/agent-bus#139).

## Intent Summary

Slice 4d delivered hosted create, durable recovery and pairing, proven offline against a T3 double. Its live acceptance criterion moved here.

This slice builds an **operator-gated live harness** that runs only on deliberate selection outside CI. On a disposable T3 instance it proves, for both Claude Code and Codex:
- discovery and one pairing serve both providers;
- provider selection, one thread create and exact Lookup per provider match the reply shapes established by the T3 double;
- a changed-payload retry of each row's own attempt is refused with zero launch writes;
- the operator's teardown leaves no usable credential and the harness verifies it.

*Amended by lead re-scope ruling 2026-12-04 after WP03 measured 351 test lines. Slice 4d already proves reopen at all three checkpoints against the double pinned to T3 v0.1.11 source. Live coverage establishes real T3's conformance on the paths used here, with no live kills.*

Evidence is symbolic only.

Kent is the only person who handles credentials. He types the pairing code into the harness's own no-echo prompt in a terminal he controls. The harness starts only after Kent gives his go directly in the driver's session.

The slice adds test code and a tagged pre-write tripwire in the existing launch path (*lead re-scope ruling 2026-12-04*). Hosted launch stays closed: opening it is Slice 4e.2.

**Primary actor:** the operator (Kent), with the driver session that builds and runs the harness.  
**Trigger:** the hosted path exists offline (4d) but has never run against real T3 and real provider accounts.  
**Rule that always holds:** the pairing code and bearer never appear in argv, the environment, IPC, output, logs, evidence or the request log, and terminal echo is always restored.

## User Scenarios & Testing

### Story 1 · Live pair, create, exact Lookup and changed-payload retry (P1)

*Amended by lead re-scope ruling 2026-12-04.*

Given a disposable T3 on the operator's machine and an explicit go from the operator, when the operator enters a fresh pairing code at the harness prompt:
1. the harness discovers the instance and pairs once;
2. for each provider it selects the expected instance and model, creates one thread and uses exact Lookup to verify its identity and zero messages and runs;
3. each real reply matches the shape established by the double's projection and corresponding reply;
4. changing only the payload of that row's attempt returns `retry_key_reused` with zero launch writes.

**Independent test:** the live run itself, which is the acceptance gate (SC-002).

### Story 2 · Keep the live run private and deliberate (P1)

Given any invocation other than an explicitly selected, opted-in, interactive run on a private terminal, the live test skips before discovery. When it does run, the code is read with echo off, and echo is restored on every exit path.

**Independent test:** focused tests in CI. A pseudo-terminal proves echo is off during the read and restored after success, read error or EOF, cancellation, SIGINT and SIGTERM. A broad test selection skips the live test.

*Former Story 3 (offline commit-barrier rehearsal) moved to Slice 4e.2 by lead re-scope ruling 2026-12-04. Former Story 4 (live restore and re-pair) remains deferred under the lead size ruling below.*

### Edge Cases

- No terminal, or a non-private terminal: the live test refuses before discovery.
- The base directory is the default T3 home, or its runtime record was not created by this harness's setup: the live test refuses before any credential use (lead ruling 2026-12-04).
- A signal or cancellation during the code prompt: echo is restored, and the process exits after reaping its children.
- A provider row fails, receives a mismatched reply or runs out of time: report a symbolic outcome and proceed to teardown verification. *(lead re-scope ruling 2026-12-04)*
- A canary is found in any capture or in the evidence: nothing is written to the evidence sink, and the run fails.
- Teardown cannot verify a revocation while T3 is reachable: teardown is reported as incomplete, and the live criterion stays unmet.

- **Refusal by phase** *(analysis run 1 A1, 2026-12-04)*. A failed interactive prerequisite results in zero setup and zero discovery. After setup, a failed D1 witness, including an unexpected environment ID, results in zero pairing and zero credential use. *(lead re-scope ruling 2026-12-04, applying the D1 simplification below)*

## Requirements

### Functional Requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-001 | Private code input | As the operator, I want the pairing code read on a verified private terminal with echo off, the exact prior mode saved with `stty -g` and restored on success, read error or EOF, cancellation, SIGINT and SIGTERM, and non-terminal input refused, so that the code is never displayed or captured. | High | Open | [build] | no |
| FR-002 | Opt-in guard | As the operator, I want the live test to run only with its build tag, the exact live-test selector, an explicit opt-in, no CI mode, a private terminal and an interactive confirmation, and otherwise skip before any discovery or setup, so that it never runs by accident. *Lead ruling 2026-12-04: the guard also refuses when the T3 base directory is the default T3 home, or when the runtime record found there was not created by this harness's own setup step (identity recorded at setup and compared at teardown).* | High | Open | [build] | no |
| FR-003 | Run parameters | As the operator, I want the dedicated T3 base and machine context, the provider set (default both), the disposable T3 project, and the account, actual model and expected instance for each provider supplied as run parameters. The harness uses them for provider selection and launch. *Amended by lead re-scope ruling 2026-12-04.* | High | Open | [build] | no |
| FR-004 | Live create and recovery loop | As the operator, I want live create, exact Lookup and changed-payload retry per provider (`claude_code` and `codex`), with shape checks against the double and no live kills. *Amended by lead re-scope ruling 2026-12-04.* | High | Open | [build] | no |
| FR-006 | Changed-payload refusal | As the operator, I want a retry with only the payload changed on the attempt created in the same provider row to return `retry_key_reused` with zero launch writes, proven by the pre-write tripwire. *Amended by lead re-scope ruling 2026-12-04.* | High | Open | [build] | no |
| FR-008 | Teardown readback | As the operator, I want the harness to verify grant disposition and rejection of any issued bearer while the witnessed T3 is reachable, and verify the dedicated base is gone after I stop T3 and remove it. The harness deletes nothing. *D1/D2 retained by lead re-scope ruling 2026-12-04.* | High | Open | [build] | no |
| FR-009 | Symbolic evidence | As a reviewer, I want evidence limited to provider, symbolic operation in the existing checkpoint field, outcome code, match/dedup, counts and teardown booleans, retaining the fixed WP02 evidence shape. Scan every capture and the serialized evidence before its first write for the live code and bearer. *Amended by lead re-scope ruling 2026-12-04.* | High | Open | [build] | no |
| FR-011 | Slice 4d limit records | As a maintainer, I want the frozen `hc-launch-lost-reply` vector title aligned with its note (with pins regenerated), and the two-CLI-homes race recorded as a known limit whose guard belongs to Slice 4e.2, so that 4d's records are accurate. | Low | Open | [folded] | yes — the title text change has no behaviour; the pin gate proves the edit |

### Non-Functional Requirements

| ID | Title | Requirement | Category | Priority | Status |
|----|-------|-------------|----------|----------|--------|
| NFR-001 | Live secret handling | Zero occurrences of the pairing code or of either bearer generation in argv, the environment, worker arguments, IPC, stdout, stderr, logs, the request log, evidence and snapshots. Each scanned channel is self-tested with four plant forms (raw, JSON-escaped, URL-encoded, base64), and each plant must be detected. | Security | High | Open |
| NFR-002 | Size | Added Go: product at most 10 lines, tests and test support at most 650, overall at most 660. Pseudo-terminal adapters stay in `_test.go` files or under the test-only tag. *Caps reaffirmed by lead re-scope ruling 2026-12-04.* | Maintainability | High | Open |
| NFR-003 | Bounded run | The live test finishes or fails within 15 minutes. Every wait, poll and read has an explicit bound, and every started child process is reaped before exit. | Reliability | High | Open |

### Constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-001 | Operator-only credentials and go | Kent starts the disposable T3, signs in, runs `t3 pair`, and types the code into the harness's own prompt (echoed to the tty only since the C-001 echo amendment, Kent 2026-12-04) in a terminal he controls. The code never passes through an agent session, the bus, or any file an agent can read. The harness runs only after Kent gives his go directly in the driver's session; a relayed go does not count (lead ruling 2026-12-04). | Security | High | Open |
| C-002 | Transport limits hold live | Slice 4d's recorded P11 exception and transport checks apply unchanged: loopback IP literals only, no proxy, no redirects, no downgrade, and the runtime-record ownership check. | Security | High | Open |
| C-003 | Hosted launch stays closed | No shipped CLI or HTTP surface and no product policy change. Opening hosted launch is Slice 4e.2. | Scope | High | Open |
| C-004 | Scope amendment | Amends [Slice 4d C-004](../slice-4d-hosted-transport-01M8YJG8/spec.md#constraints) (lead ruling 2026-12-04). 4e is split. Slice 4e.1 is this mission. Slice 4e.2 owns attach, readiness, resume, stop, lost-reply closeout, the policy flip and the two-CLI-homes guard. The review run (4f.2) waits for 4e.2. | Scope | High | Open |
| C-005 | Implementation and review | Codex implements and Claude Sonnet reviews. If the provider filter forces Claude Opus to implement, Codex reviews read-only. If no qualifying reviewer (a different model at the implementer's tier or higher) can complete a review, the work package parks. There is a two-round review cap under the lean rule. | Delivery | High | Open |
| C-006 | Public-repo hygiene | No hosts, IP addresses, secrets, token paths or personal paths in code, tests, evidence or records. | Security | High | Open |

### Key Entities

- **Live run parameters:** dedicated base and machine context, provider set, disposable project, and per-provider account, model and expected instance. *(lead re-scope ruling 2026-12-04)*
- **Symbolic evidence record:** provider, symbolic operation/outcome, match/dedup result, counts and teardown booleans in WP02’s fixed evidence shape. It contains no identifiers, paths or secret material. *(lead re-scope ruling 2026-12-04)*

## Post-plan amendments (lead ruling 2026-12-04, after the cross-vendor post-plan review)

These supersede the requirement text above where they conflict.

- **FR-001 (amended):**
  - `stty` is run from a trusted absolute path, given the same open terminal descriptor as standard input, with no `-F`/`-f`. A missing or failing `stty` is refused before prompting.
  - Cancellation is registered before the mode changes. Disable, read and restore run serially. Partial input is discarded on interruption.
  - The prompt requires the operator's foreground controlling terminal and his typed confirmation that it is private and unrecorded. A terminal multiplexer session is refused.
  - **Superseded 2026-12-11 (Kent's ruling; agent-bus#166):** the typed private-and-unrecorded confirmation is removed. The automatic refusals stay: a terminal multiplexer session (TMUX/STY) and a non-foreground terminal are still refused before any setup, with nothing typed.
- **FR-002 (amended):** the guard is an **allowlist**.
  - After the operator's go and the interactive checks, the harness **creates the dedicated base itself**: exclusive creation, owner-only, a random name, a nonce marker, and its directory identity recorded.
  - It accepts only a base carrying that marker.
  - It refuses a base that is equal to, an ancestor of, or a descendant of the default T3 home, `T3CODE_HOME` or a linked-worktree `.t3`, compared by file identity after symlink resolution.
  - It refuses an empty or relative base.
- **FR-003 (amended):**
  - The operator starts T3 with `--base-dir` set to the harness-created base.
  - The harness witnesses that instance (owner ID, process ID and start time, origin, environment ID) and confirms the server listens on loopback only.
  - Run parameters add an existing disposable T3 project designated by the operator, the actual model per provider, and the operator's expected provider instance. The harness compares the selected instance with it before launch and refuses ambiguity or a mismatch. *(lead re-scope ruling 2026-12-04)*
  - An unexplained replacement of the runtime record fails closed, with cleanup left to the operator.
  - Derive one row per provider from the provider set parameter, which defaults to both providers. *(lead re-scope ruling 2026-12-04)* SC-002 still requires both providers. *(analysis run 1 C4, 2026-12-04)*
- **FR-006 (amended):**
  - Zero launch writes is proven by a tripwire placed immediately **before** the single launch write. When armed, it prevents the write and reports, and it has an offline positive control.
  - For each provider, arm the tripwire and retry the attempt just created in that row, changing only its payload. Require `retry_key_reused` and zero trips without allocating another reservation. SC-002 requires both providers. *(lead re-scope ruling 2026-12-04)*
- **FR-008 (amended):**
  - **The harness never deletes anything.** No thread delete, no file or directory removal.
  - The run's threads live only in the dedicated instance.
  - The operator revokes the session. The harness verifies the old credential is rejected while T3 is still reachable.
  - The operator then stops the dedicated instance and removes its base, and the harness verifies the base is gone.
  - Teardown covers interruption from grant issuance onward. If the prompt or exchange fails after Kent runs `t3 pair`, Kent revokes any unused grant. Teardown remains incomplete while the grant's disposition is unknown. For any issued bearer, including when pairing publication fails, Kent revokes the session and the harness verifies rejection by the reachable witnessed server before shutdown. *(analysis run 1 C2, 2026-12-04)*
- **Bounded lifecycle** *(lead re-scope ruling 2026-12-04)*: whole-run `signal.NotifyContext` and an internal deadline reserve time for teardown verification before `-test.timeout`. Bound all waits and reap every child.
- **FR-009 (amended):**
  - Scanning uses the one live pairing code and bearer across every capture, including controller logs and the dedicated T3 captures. An unavailable required capture leaves the live criterion pending. *(lead re-scope ruling 2026-12-04)*
  - The evidence file is owner-only and created with `O_EXCL` inside the harness-created `0700` directory, per D1. *(lead re-scope ruling 2026-12-04)*
  - **FR-009 / NFR-001.** Before SC-002 can pass, privately scan the actual live launch arguments, other child arguments, child environment and IPC payloads for the live pairing code and bearer. Report only the channel and a symbolic outcome. A hit or unavailable required capture prevents acceptance. *(analysis run 1 C3, 2026-12-04, as amended by lead re-scope ruling 2026-12-04)*
- **Live restore deferred (lead size ruling 2026-12-04):** the optional live restore and re-pair moves to Slice 4e.2. Restore invalidation is already proven offline by Slice 4d. SC-002 no longer includes FR-007, and FR-009 scans one code and one bearer generation.
- **NFR-002 superseded (lead size ruling 2026-12-04, grounded estimate):**
  - Caps: product at most 10 added Go lines, tests and test support at most 470, overall at most 480. Build to the low end, one table per family, sharing Slice 4d's fixture helpers.
  - The estimate included the six-case pseudo-terminal matrix, listener witness and delayed-visibility rehearsal. D1 simplification and the lead re-scope ruling 2026-12-04 supersede that allocation.
  - A draft over its family share gets a compression pass before it is measured against the cap.
- **Provider accounts note:** the provider CLIs on the operator's machine use his real `~/.claude` and `~/.codex`, so the live run takes place in his own accounts. This goes into the live-run brief to him. Zero messages is verified through the projection.

- **D1 simplification (lead ruling 2026-12-04, after WP02 measured 510 test lines).** Because the harness never deletes anything (D1/D2), a wrong instance can at worst create test threads in another T3 home, which is recoverable. This supersedes the FR-002 guard and witness detail above where they conflict:
  - **Guard:** the harness creates the base itself (exclusive, 0700, nonce marker). The run requires the marker in `--base-dir`. It refuses a base whose symlink-resolved path equals or is inside `~/.t3`, `T3CODE_HOME` or a linked-worktree `.t3`, by a simple resolved-path check. There is no ancestor/descendant file-identity graph.
  - **Witness:** reuse 4d's runtime-record check (owner, mode, loopback origin), plus an `environmentId` equal to the value the harness recorded at setup. The `lsof` listener witness is dropped. The dropped listener-identity proof is recorded on kentonium3/agent-bus#119 (peer identity).
  - **Evidence:** an O_EXCL create inside a directory the harness created 0700. The aliased-target refusal machinery is dropped.
  - **TTY:** unchanged, with an added row that catches a missing partial-input flush.
  - **NFR-002 caps (final for 4e.1):** product <= 10, tests <= 650, overall <= 660. Each WP is measured before commit. If the projection exceeds 650, the next lever is splitting the mission.

### Re-scope amendment (lead re-scope ruling 2026-12-04)

The D1-simplified WP02 guard, witness and evidence and the D2 operator teardown remain in force. Run the same provider sequence offline against the 4d double before the operator's live run. Record only symbolic results and scan every required capture and the serialized evidence. The live run establishes real T3 reply conformance. Slice 4e.2 owns lost-reply closeout and builds its live checkpoint checks on this harness.

The 4e.1 caps remain 10 product lines, 650 test/support lines and 660 Go lines overall. Expected test/support size is 100–150 lines for WP03 and 50–70 for WP04. Measure before commit. If WP03 still exceeds 150 after compression, the driver brings the numbers to the lead.

- **Capture channels and teardown proof (lead ruling 2026-12-04, WP04 helper boundary).** Since the re-scope there is no worker: the provider sequence runs in-process. The live capture set is argv and env (the test process's own, scanned in memory, never printed), stdout, stderr, controller_log, t3_stdout, t3_stderr and request_log, every one required. Worker args and IPC move to Slice 4e.2 with the worker. This revises analysis run 1 C3. Session-revocation proof is by contrast (the same Lookup and bearer succeed before revocation and are refused after, with the witness re-checked while T3 is up), because the transport shares one refusal code across HTTP 400/401/403.

- **Final measured caps (lead pre-ruling 2026-12-04, after WP04 compressed to 109 test lines).** NFR-002 caps for 4e.1 are product <= 10, tests <= 700, overall <= 710. They supersede the 650/660 caps above. Measured: product 8 (the WP03 tagged hook); tests 440 (WP02) + 150 (WP03) + 109 (WP04) = 699; overall 707 Go lines, plus 7 CI YAML lines. The evidence schema carries symbolic machine and account labels (2 lines, inside the lead's 3-line allowance). Before the live run, the driver routes the file-based captures (stdout, stderr, t3_stdout, t3_stderr, request_log) as owner-only files into the evidence directory the harness creates; a missing capture fails closed as `<channel>_unavailable`.

- **WP04 security fixes (lead pre-ruling 2026-12-04; Codex gpt-6.2-astra review cycle 1).** The four secrecy and safety fixes take WP04 from 109 to 136 test lines, past the 110 pre-ruling by exactly their measured lines. Per finding: (1) bearer file kept out of the evidence tree: controller state moves to a private 0700 `hosted-private-*` sibling, and the evidence writer refuses foreign files (+6); (2) machine and account labels must match `^[a-z][a-z0-9_-]{0,31}$`, checked before pairing and in the writer (+11); (3) no stop-and-remove prompt unless `revoked` was typed and the teardown witness matches, otherwise pending operator readback (+2); (4) live replay bound to the witnessed (environmentId, origin) before the bearer loads (+8); (5) deadline anchored at test entry (+0). Mission measured: product 8, tests 726, overall 734 Go lines, plus 7 CI YAML. Residual (rare, open): a sub-millisecond origin flip-flop between the product's rediscovery and the harness's re-witness isn't caught, since the transport later compares only the environmentId; closing it needs a product change (candidate for Slice 4e.2). After the run, the private directory still holds the revoked bearer, so Kent removes `hosted-private-*` together with the base (the harness deletes nothing).

- **WP04 review cycle 2 (lead ruling 2026-12-04, at the 2-round cap).** The evidence directory accepts only regular files named after the five file-backed captures (stdout, stderr, t3_stdout, t3_stderr, request_log) plus evidence.json (+0 net). Four planted-entry test rows keep that property tested (+3, ordered by the lead). Final measured mission: product 8, tests 729, overall 737 Go lines, plus 7 CI YAML. The excess over 700/710 is exactly the reviewer-required security fixes (+27) and the ordered rows (+3). Open, rare carry note: the evidence-parent check runs before label validation, so an invalid parent can mask a label refusal.

- **Capture set correction (lead ruling 2026-12-04, live-run gaps; WP04 fix f2cf664f).** `request_log` is no longer in the live capture set. The live set is argv and env (in memory), stdout, stderr, controller_log, t3_stdout and t3_stderr. The file-backed captures the evidence directory accepts are stdout, stderr, t3_stdout and t3_stderr, plus evidence.json. This supersedes the `request_log` mentions in the two notes above. Raised as a plausible finding in the Codex gpt-6.2-astra WP04 re-review of 2026-12-04.

- **C-001 echo amendment (Kent 2026-12-04, via lead; post-run fold).** The private prompts now echo the operator's input to the controlling terminal, including the project ID and the pairing code. The echo goes to the tty only. The code and the bearer still never reach captured stdout or stderr, any capture, or the evidence, and the canary scan must still pass. Kent's reason: these are temporary values on a local machine with no value once the run ends. This replaces "no-echo prompt" in C-001. Every other C-001 requirement stands.

## Success Criteria

### Measurable Outcomes

- **SC-001**: In CI on Linux and macOS, the focused TTY, guard, evidence and offline provider-sequence tests pass. A broad tagged selection with opt-in set reports the selector-specific skip, and ordinary untagged `go test ./...` leaves the live test absent. *(lead re-scope ruling 2026-12-04)* — [build] · no-op passable: no
- **SC-002**: With Kent's go, the live run passes FR-004, FR-006 and FR-008 for both providers with symbolic evidence and a clean canary scan. *(lead re-scope ruling 2026-12-04)* That satisfies [Slice 4d SC-004](../slice-4d-hosted-transport-01M8YJG8/spec.md#success-criteria). — [build] · no-op passable: no

## Assumptions

- T3 remains pinned to the Slice 4d wire contract (stable v0.1.11 at source commit `59651c1761f6c63e9b6056839067066968e6a406`). A different build requires re-checking the pin before the live run.
- The operator's machine is single-user, so the cross-UID listener check (see kentonium3/agent-bus#119) is not needed for this run.

## Out of Scope

- Middle-checkpoint commit proof and offline barrier rehearsal (including delayed visibility and late commit; former 4e.1 requirement IDs retired) moved to Slice 4e.2 by lead re-scope ruling 2026-12-04; IDs retired in 4e.1.
- Live kill/reopen at all three checkpoints, the killable-worker protocol (project/model/expected-instance arguments and hold/marker) and the journal-first created-thread ledger moved to Slice 4e.2 by lead re-scope ruling 2026-12-04.

- Live restore and re-pair: deferred to Slice 4e.2 (lead rulings 2026-12-04). Its former requirement ID in this mission is retired, and the row was removed from the Functional Requirements table so the declared requirements match the ruled scope. Restore invalidation remains proven offline by Slice 4d.

- Attach, readiness, resume, stop, lost-reply closeout, the hosted-launch policy flip and the two-CLI-homes guard: Slice 4e.2.
- Listener peer-identity verification and the publish/restore race: see kentonium3/agent-bus#119.
- Same-UID hardening (see kentonium3/agent-bus#119) and the terminal backend with Codex (see kentonium3/agent-bus#118).
