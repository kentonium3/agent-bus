# Slice 4e.2a research

Date: 2026-12-04. Driver: Claude Opus 5.5 (office4). Source research: Codex gpt-6.2-astra, read-only, against T3 (t3code) at `59651c1761f6c63e9b6056839067066968e6a406` (tag v0.1.11). Nothing here is live-verified.

Working notes kept outside the repository (office4): the attach audit with its verification table (`s14/t3-audit-attach.md`), the pre-allow research (`s14/plan/preallow.md`) and the grounded sizing (`s14/plan/sizing.md`). This file records the decisions they support.

**C** = confirmed in the pinned source. **I** = inferred: provider SDK or binary behaviour that the pin cannot settle.

## R1. Pre-allow carrier per provider (C-007, FR-009)

**Status: parked for Kent's ruling (lead, 2026-12-04 21:11Z).** C-007's stop rule fired. Codex has no confirmed per-tool control at the pin, and Claude's is confirmed only as far as delivery.

| Question | Claude (`claudeAgent`) | Codex (`codex`) |
|---|---|---|
| Allowlist on create, launch or turn | None. A turn can select a preconfigured provider instance only (C). | Same (C). |
| T3 runtime mode finer than the four modes | None. `approval-required` maps to permission mode `default` plus T3's approval callback (C). | None. Each `approval-required` turn sends `approvalPolicy:"untrusted"` and a `readOnly` sandbox, which override home config (C). |
| Carrier found | A dedicated instance whose `config.launchArgs` is `--settings <file>` holding `permissions.allow`, for example `Bash(agent-bus onboard:*)`. T3 delivers it into the SDK query (C). Whether the rule skips T3's callback is SDK behaviour (I). | A dedicated instance `homePath` gives the seat its own `CODEX_HOME`: rules, `config.toml`, MCP servers (C). Whether an execpolicy prefix `allow` rule suppresses the prompt under `untrusted` is not settled (I). The `readOnly` sandbox defaults network off, so a shell `agent-bus` call may not reach the bus even if approved (I). |
| Out-of-list tools still prompt | Not universally. T3 pre-approves its own `mcp__t3-code__*` tools (C). | Not universally. A checked-in replay shows sub-agent creation with no prompt (C). |
| Pending prompt | Blocks only that call. New runs queue, and stop still works (C). | Same (C). Submitting stop does not by itself prove the interrupt completed (C). |
| Bus answers its own requests | `runtime-request.respond` with a one-shot accept is possible for an exactly matched request (C). `acceptForSession` can widen to the whole tool, so it is never used. | Same (C). `acceptForSession` and `acceptAlways` cache the whole command category. |

**Options put to Kent:** A, per-provider rule files in a dedicated instance, first proven live in 4e.2b. B, the bus approves its own matched requests one-shot. C, defer to a 4e.2b live probe.

**Lead's recommendation (21:11Z):** A for Claude, C for Codex, B not recommended. The ruling will be added here verbatim when it arrives.

## R2. Attach design: D1 against D2 (C-005)

Both designs use the thread the bus created in 4d. The agent reads `T3CODE_THREAD_ID`, and the bus checks it against the reservation. `orchestrator_capabilities` also reports the caller's thread from the MCP bearer. That identifies the thread, not the launch.

| | D1: a one-time challenge carried in a turn | D2: an agent-pulled secret through `request_secret` |
|---|---|---|
| Flow | The bus mints a single-use, launch-bound, short-lived challenge and sends it with `message.dispatch`. The agent runs the bus readiness command with it. The bus accepts once. | The bus sends a non-secret turn asking the agent to call `request_secret` (`delivery:"file"`). The bus matches the pending card by thread, run and label, then answers with `secrets.answerRequest`. The agent's CLI reads the file and presents it. |
| FR-003: nothing reusable in a turn | Met in the weak sense. The challenge is persisted in T3's event log, projection, search index and provider logs, and is sent to the provider cloud. Its strength is the bus-side single use, TTL and launch fence. A replay after use fails. | Met in the strong sense. The value never enters a turn or the projection. |
| Weaknesses found in verification | A party with same-UID or `orchestration:read` access who reads the challenge before the agent uses it can win the race. The window is minutes, and both are inside D73's accepted boundary. | The delivered file survives reads and can be re-read. The same request can return the path again. Two racing answers can both report success, and the answer RPC doesn't prove who supplied it. The 24 h lifetime is an mtime sweep, not a deadline. The handler checks the provider instance but not the provider session or launch. The card can show the path. T3 built it for user secrets, so it is not a machine-to-machine contract. |
| Pre-allow dependence (R1) | Needs only the bus command allowed. | Also needs `request_secret`: pre-approved on Claude (C), unconfirmed on Codex (I). This adds to R1's open question. |
| New surfaces | `message.dispatch` (needed anyway for resume and closeout) and the existing 4b challenge path. | Adds `secrets.answerRequest`, a projection matcher for `secret_request` items and a CLI file path with unlink. |
| Size | See R3. | D1 plus the extras. See R3. |

**Recommendation: D1.** The strong FR-003 property is D2's only advantage, and verification weakened it. The file is re-readable, racing answers are unattributed, and there is no launch binding at T3. Those are the same gaps D1 closes on the bus side. D2 also depends on an undocumented T3 feature and adds a Codex approval unknown on top of R1. D1 reuses surfaces this slice needs anyway. **The lead picks at the post-plan review (C-005).**

## R3. Grounded sizing and the C-008 split check

Grounded per item at the code by Codex gpt-6.2-astra, read-only, on 2026-12-04. Calibration: product ×1.0–1.3, tests and support ×1.5–2.0. The double, tagged harness and runner count as test/support.

| Variant | Product Go | Test/support Go | C-008 |
|---|---:|---:|---|
| D1, whole slice | 670–871 | 1,011–1,348 | Tests cross ~1,200 at the upper end |
| D2, whole slice | 780–1,014 | 1,131–1,508 | Both thresholds crossed |
| a1 (D1) | 410–533 | 525–700 | Inside both |
| a2 (D1) | 260–338 | 486–648 | Inside both |

**Lead ruling (2026-12-04 21:16Z):** split. This mission becomes a1, and a2 is its own mission, specified after a1's post-plan review. The pre-dispatch journal field moves to a1, because the first turn needs a durable identity.

The 4e.1 carry line (FR-013, now in a2) is 0 product and 105–140 test lines.

Grounding flags carried into the plan:
- D75 is already frozen (4f.1 handover). Row labels follow OD-3.
- The tagged hook handles only `mode == "new"`.
- Readiness today leaves the nonce reusable.
- `Runs` decodes as `struct{}`.
- The transport and double size gates are at their caps.
- The pairing record does not carry the origin (OD-5).

## R4. 4e.1 carry items (FR-013, own estimate line)

The five offline items are in spec FR-013. A sixth, relayed by the lead on 2026-12-04 21:07Z from worker A, is folded in under the lean rule. A bare `go test -tags hostedintegration ./cmd/agent-bus` fails `TestHostedProviderSequence`, because that test needs executables the harness provisions. CI only compiles it and drives it through vg4, which passes. The fix is a skip with a reason when the provisioned executables are absent: one guard line and no new fixture.

## R5. `commandId` deduplication at the pin (OD-6 condition)

The lead's FR-006 approval (2026-12-04 21:16Z) required evidence for the scope of T3's `commandId` deduplication. Driver read of the pinned source, 2026-12-04:

- **Persisted, not in memory (C).**
  - `EventSink.commitCommand` reserves the receipt with `commandReceipts.insertIfAbsent` before committing events (`apps/server/src/orchestration-v2/EventSink.ts:787-800`).
  - The v2 store delegates to the SQLite repository (`apps/server/src/orchestration-v2/CommandReceiptStore.ts:140,200`).
  - The repository inserts into `orchestration_command_receipts` with `ON CONFLICT(command_id) DO NOTHING` (`apps/server/src/persistence/OrchestrationCommandReceipts.ts:116-140`).
  - The table is created in migration 002 (`apps/server/src/persistence/Migrations/002_OrchestrationCommandReceipts.ts:8`).
- **Survives a T3 restart (C, follows from the above).** Receipts live in the base's SQLite database.
- **Scope is global, keyed by `command_id` alone (C).** A bus `commandId` must be unique per turn. The journaled one is a fresh random value.
- **Pruning (C).** Projection maintenance deletes receipts only where the command type is `legacy` and the thread's legacy transcript was imported (`apps/server/src/orchestration-v2/ProjectionMaintenance.ts:225-245`). A `message.dispatch` receipt is not pruned by that path.
- **What a repeat returns (C).** The stored receipt plus the events read back by `commandId` (`EventSink.ts:772-785`). Event rows themselves can be pruned by maintenance (attach audit §10), so the returned event list can be incomplete.

**Qualification (post-plan review round 1).** The guarantee holds only while the receipt survives in the same T3 database. An absent receipt takes the ordinary dispatch path (receipt lookup `apps/server/src/orchestration-v2/Orchestrator.ts:15927-15940`), and the public reply carries only `{sequence}` (`apps/server/src/ws.ts:2035`). A retry therefore cannot discover a lost receipt by dispatching, and a1 never re-dispatches to probe state.

**Consequence for a2.** Re-dispatching with the journaled `commandId` is idempotent across a T3 restart. It never creates a second run while the receipt survives in the same T3 database. Its reply alone is not closeout evidence: affirmative evidence still comes only from the exact projection, as ruled in OD-6. A deleted base, or a receipt missing for any other reason, gives `uncertain` with deliveries retained.

## Rulings log

- **2026-12-04 21:11Z (lead):** C-007 report received and put to Kent. FR-009 stays parked.
- **2026-12-04 21:16Z (lead):**
  1. Rows: the next free rows at the a1 freeze commit, expected D76, confirmed at commit. C-002 gets a dated note.
  2. Split: yes. Plan only a1 here.
  3. Origin: in-process binding only. Cross-reopen binding is a documented known limit, deferred with kentonium3/agent-bus#119 peer identity. No new row and no pairing-schema change.
  4. FR-006: approved as proposed, on condition of the dedup citation (R5).
  5. D1/D2: the lead leans D1 and confirms at the post-plan review.
- **2026-12-04 21:24Z (lead), R1-b:** the first-reader race is accepted as a documented D1 residual, and D3 is not required before 4e.2b. Conditions: name the failure symbol (`state_conflict`) and the recovery (re-launch, never re-use the proof); label the thread-ID check anti-crosstalk, not authentication; record the residual on kentonium3/agent-bus#119 (done 2026-12-04); add one vector only if none already covers the refused second join.
- **2026-12-04 21:26Z (lead), round-2 rulings:**
  - Fold A to D, then one confirmation-only pass.
  - A: the turn carries a single-use, expiring handle redeemed with the agent's own bus base credential. The raw proof joins the canaries. The R1-b residual narrows to a same-UID party holding the agent's bus credential (D73). Add the boundary note on T3 guest share and MCP readers.
  - B: resume moves to a2.
  - C: gate by build tag, not by data, plus the shipped-refuses test.
  - D: re-estimate per owner, and report any cap overrun before tasks.
- **2026-12-04 21:28Z (lead), caps.** Raises are measured deltas at WP approval, in the same commit as the code, with the number in the commit message. Ceilings: transport +90, t3double +100, cli +170 (+91 more only with IC-06 option A), api +20 if a route is needed. Membership stays inside its cap. The in-memory handle is accepted as a documented known limit.
- **2026-12-04 21:29Z (lead): D1 confirmed with the handle.** Rulings:
  - The FR-002 clarification: the handle is the single-use challenge, and D66/D65 renewal is unchanged.
  - No proof in any durable result: live reply once, redacted replay, a stored-receipt test, and the receipt store in the canaries.
  - One release test for restart recovery; report back if release refuses.
  - FR-009 stays a gated WP until Kent's ruling.

- **2026-12-05 01:21Z (Kent, via the lead): "1. B" and "2. A/C as recommended".**
  - The four moved FRs went to a spec appendix.
  - Pre-allow: A for Claude (WP05, IC-06 in), C for Codex (no carrier; 4e.2b probe).
  - See plan.md, "Kent's rulings (2026-12-05)".

- **2026-12-05 (Kent, via the lead at 01:56Z): "1. B"**, approving one refresh-only merge of `feat/slice-4e2a-hosted-lifecycle` (`6f19f45b`, current main) into the mission branch. The merge commit is `207e3902`, no-ff, with no conflicts and no content edits.
