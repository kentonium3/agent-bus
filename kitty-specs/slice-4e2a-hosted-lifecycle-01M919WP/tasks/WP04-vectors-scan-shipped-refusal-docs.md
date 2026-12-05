---
work_package_id: WP04
title: Vectors, capture scan, shipped refusal, CI, docs
dependencies:
- WP03
requirement_refs:
- FR-001
- FR-002
- FR-003
- FR-008
- FR-010
- FR-012
- NFR-001
- NFR-002
- NFR-003
- NFR-004
- NFR-005
- C-001
- C-003
- SC-001
- SC-002
- SC-003
- SC-004
planning_base_branch: feat/slice-4e2a-hosted-lifecycle
merge_target_branch: feat/slice-4e2a-hosted-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a-hosted-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a-hosted-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a-hosted-lifecycle-01M919WP
base_commit: bbe311041b0abff3a108e704f9c70ecf330c9aa1
created_at: '2026-12-05T03:43:08.044819+00:00'
subtasks:
- T017
- T018
- T019
- T020
- T021
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-4-contracts/
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-4-contracts/vectors/hosted.json
- docs/design/slice-4-contracts/contract-tests.md
- internal/contracttest/run/hosted.go
- internal/contracttest/gates/testdata/frozen-vector-ids.txt
- cmd/agent-bus/hosted_create_test.go
- .github/workflows/ci.yml
role: implementer
tags: []
tracker_refs: []
---

# WP04: Vectors, capture scan, shipped refusal, CI, docs

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [plan](../plan.md): R1-b (the residual), **R2-A** (canaries and boundary note), **R2-C** (the shipped-refuses test), the "R2-D ruling" (known limit: the in-memory handle), and the "Confirmation-pass items" (vectors and the stored-receipt canary).
- [spec](../spec.md): NFR-001 to NFR-005, SC-001 to SC-004, and the three amendments.
- [quickstart](../quickstart.md).
- Existing seams:
  - the hosted action and its ID allowlists (`internal/contracttest/run/hosted.go:945-952`);
  - the tagged suite, `TestMain`, two-provider dispatch and the capture scan (`cmd/agent-bus/hosted_create_test.go`, `scan` at `:1077`, `hostedCanaryForms`, `hostedCaptureFailure`);
  - the CI vector-gate step (`.github/workflows/ci.yml:364-379`, `passed (78)`) and the hosted integration test step (`:353-355`);
  - the isolation gate (`internal/buildgate/gates_test.go:341-370`).

## Standing rules (binding for this WP)

- **Offline only (NFR-003).** Only the double. No live T3, no provider calls.
- **Vectors.** Every new vector covers **both** providers, and every refusal row is paired with its success row on the same fixture (SC-002). The existing closed-admission vectors stay **byte-unchanged** (SC-004).
- **Pins.**
  - Vector and doc pins in `internal/contracttest/gates/testdata/slice4b-contract-pins.txt` are regenerated through the gate's own update path. That file is owned by WP03. This is an out-of-map edit, rationale: vector and doc pins must change in the same commit as the vectors and docs.
  - The new IDs go in `frozen-vector-ids.txt` under a new `# slice 4e.2a1` section.
- **Isolation gate.** `internal/buildgate/gates_test.go` gains one assertion: the tagged membership file `hosted_attach_integration.go` and the tagged CLI file `hosted_attach_integration.go` are selected only with `hostedintegration` on linux and darwin, the same as the restore file rule. Out-of-map edit of a WP01-owned file, rationale: the isolation gate must cover the new tagged files.
- **Lean.** Add one vector for the refused second join **only if** no existing vector covers a second join on a bound launch. Check the slice-1 join vectors first and name the covering one in the review notes. Each blocked-reply deadline check is one assertion, not a new harness.
- **Hygiene.** Run `gofmt` before finishing. Never print the process environment. Use `kentonium3/agent-bus#N`, never a bare `#N`. No hosts, IPs or personal paths in public docs.

## Objective

Prove a1 end to end against the double for both providers:
- secrets stay out of every channel;
- shipped builds still refuse hosted launch on the same store;
- CI counts exactly the new vectors;
- operators can read the limits and the boundary.

## Subtasks

### T017 — Vectors and runner

Add compact vectors to `vectors/hosted.json` through the existing hosted action. Each one covers both providers:

- **`hc-hosted-attach-ready`:** create, then attach turn, redeem, confirm the channel and report readiness. The seat is ready. Asserts zero T3 writes beyond the create and the one dispatch.
- **`hc-hosted-attach-refusals`:** these rows, each with its success control:
  - a refused redemption (wrong principal) followed by a successful redemption with the same handle;
  - a duplicate after success is refused;
  - an expired handle is refused;
  - a wrong `T3CODE_THREAD_ID` (anti-crosstalk) is refused, then the right one succeeds.
- **`hc-hosted-origin-mismatch`:** a second listener with the same environment ID gets zero credential bytes, and the matching origin succeeds.
- **`hc-hosted-shipped-refuses`:** see T019. It may be a row of the closed control instead of its own vector, whichever is smaller.

**Vector scope, corrected (lead ruling 2026-12-05 03:33Z, option b).** The attach flow is integration-only (a tagged controller plus the opt-in `cli.InstallHostedAttach`), not shipped contract behaviour. The shipped vector driver installs neither, so the shipped vector file gets **only the non-attach new vectors**: one owning test per behaviour, no second vector-gate step.
- `hc-hosted-attach-ready`: **dropped**. Owned by WP03's tagged test `TestHostedAttachTurnAndReadiness` (internal/cli, both providers). If that test lacks an assertion this vector would have made (zero T3 writes beyond the create and the one dispatch; channel confirmation plus readiness in one pass), add it to that test, not a new file.
- `hc-hosted-attach-refusals`: **dropped** by the same rule, because redemption needs the tagged controller. Owned by WP02's tagged membership redemption tests (old, expired, foreign machine or provider, wrong thread, duplicate or replay). Add any missing success-after-refusal control there.
- `hc-hosted-shipped-refuses`: **not a vector**, because it needs a tagged bootstrap. Owned by T019's Go test.
- `hc-hosted-origin-mismatch`: **kept**. It is a create-path property that runs on the shipped driver.
- So N = 1 (`hc-hosted-origin-mismatch`), and CI expects `passed (79)`. The lead confirmed the extension to the refusals and shipped-refuses rows on 2026-12-05 at 03:34Z.

Register the new IDs in the runner's allowlists (`hosted.go:945-952`). Wire any new double stages through the existing fault-stage callback.

### T018 — Capture scan: new canaries and channels

- **Secrets:** extend the scan's secret list beyond the pairing code and bearer with the **raw launch proof**, the **D66 readiness challenge**, the **session bearer** and the **operator bearer**. Each needs a planted positive control that the collector detects (NFR-001). Follow the existing `scan` pattern.
- **Channels:** add, each with its plant:
  - the **turn payloads received by the double** (WP01's turn capture);
  - the **journal records**;
  - the **controller's stored retry results, the receipt store** (lead ruling 21:29Z: no proof in any durable result).

  Keep the existing channels: output, logs, status, request log, snapshots and evidence.
- **Handle:** the attach handle is expected in the turn capture and is **not** a canary there. It must not appear in any other channel, so assert that with its own check.
- **Permitted locations, measured** (WP03 scan, `TestHostedAttachUncertainJoinHandleOnlyInAttempt`; lead ruling 2026-12-05 03:32Z).
  - **Handle.** Besides the turn capture, it may appear in the owner-only CLI attempt record (`attempts/<ref>.json`) while an attach join is unsettled. The record is removed when the join settles; this is the accepted residual, T021 item 10. The canary scan allows the handle there and nowhere else.
  - **Proof.** It appears only in the live redeem reply, in the 0600 launch-proof file (`launches/<id>/proof`, under owner-only directories), and in the channel-confirmation request body. Channel confirmation keeps no attempt record. The scan found the proof in no attempt record, journal, log, receipt or CLI output. So the canary treats every attempt record as **forbidden** for the proof. That differs from the terminal join, which keeps the proof in its attempt record; the hosted flow does not.

### T019 — Shipped binary refuses on a post-bootstrap store

- With the tagged candidate, run the bootstrap to a ready hosted seat: redeemed handle, real proof digest, bound session.
- Then open the **same store** with the shipped product binary (`AGENT_BUS_4D_PRODUCT_BIN`, built untagged). Its hosted join, channel confirmation and readiness report must all refuse, and hosted start must keep refusing exactly as before.
- Assert the existing closed-admission vectors (`hc-hosted-create-closed-control`, `hc-hosted-preflight`, `hc-switch-disabled`) pass byte-unchanged.

### T020 — CI

- **Vector gate** (`ci.yml:374`): change `passed (78)` to `passed (78 + N)`, where N is exactly the number of new vectors. Add each new ID to the `for id in ...` list.
- **Hosted integration step** (`:355`): add `./internal/membership` to the tagged test step.
- **NFR-004:** the new vectors and tests pass 3 consecutive uncached runs (`-count=1`) on each CI platform that runs them. Record the three local runs in the review notes. **Windows** (lead 2026-12-05, analyze U1): CI must also run the new tests 3 times on windows-latest, for example `-count=3` on the new tests in the tagged CI step, so NFR-004 holds there too. The fix for kentonium3/agent-bus#150 lands separately.
- **NFR-002:** confirm that each new blocking operation (dispatch, redemption) has a blocked-reply assertion returning within its deadline plus 2 s. WP01 covers dispatch. Add redemption here if WP02 did not.

**T018 and T019 placement, and the windows repeat (lead ruling 2026-12-05 03:44Z).** These add to the text above; they replace nothing.
- **T018.** The new secrets (raw proof, D66 challenge, session bearer) and the turn-capture channel exist only in the attach flow. That flow runs only where `cli.InstallHostedAttach` is installed, and never under the 4d `TestMain`.
  - The 4d scan gains only the canaries the create flow can carry, each with a planted positive control.
  - Attach-flow assertions live in their owning tagged tests (internal/cli hosted attach tests; WP02's membership receipt test), each with a planted positive control. These are authorized out-of-map edits, named in the commit.
  - `contract-tests.md` gets a coverage map of secret by channel, naming the owning test.
- **T019.** The test lives in a new tagged file, `internal/cli/hosted_shipped_refusal_integration_test.go` (authorized out-of-map).
  - It bootstraps with `InstallHostedAttach` against `AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN`, then opens the same store with the untagged `AGENT_BUS_4D_PRODUCT_BIN`.
  - It skips with a reason when either binary is unset.
  - `ci.yml` passes `AGENT_BUS_4D_PRODUCT_BIN` to the cli hosted step.
  - The closed-admission vectors stay byte-unchanged.
- **NFR-004 on windows.** The hosted tagged files are built for `linux || darwin` only. The 3x windows repeat therefore covers only the new tests that run on windows: the untagged refusal tests and the one new vector. No windows path is invented for the tagged flow. *Corrected 2026-12-05 (lead accepted, 03:55Z):* the one new vector runs on the existing linux/darwin hosted runner, not on windows. So the windows 3x repeat covers only the untagged refusal tests, `TestUntaggedHostedAttachUnavailable` and `TestShippedHostedAttachRefusals`.

### T021 — Docs: limits, boundary, residual

In `contract-tests.md`, replace nothing. Add a dated "Slice 4e.2a1 known limits and boundary" section with these items:

1. **Single-user hosts only** (C-003, Kent 2026-12-04). This lifts with kentonium3/agent-bus#119 peer identity.
2. **Turn visibility.** T3 guest share and orchestration MCP readers can see turns, so a turn never carries anything beyond the single-use attach handle.
3. **The D1 residual, narrowed.**
   - Who: only a same-UID party that holds the agent's bus credential can redeem a copied handle. D73 excludes that party.
   - What the intended agent sees: its redemption is refused with `state_conflict`.
   - Recovery: none in a1. `seat pause --release` only lifts the hold and keeps the reservation, so a new start stays refused (`busy`, then `could_not_check` after the deadline). Slice 4e.2a2 adds release of an unbound hosted reservation. A handle or proof is never re-used. (Corrected 2026-12-05, lead ruling 02:01Z.)
   - Tracking: kentonium3/agent-bus#119.
4. **`T3CODE_THREAD_ID` is an anti-crosstalk check, not authentication.**
5. **In-memory handle.** A controller restart loses an unredeemed handle. Attach fails visibly. There is no recovery in a1: the seat stays reserved until 4e.2a2's release of an unbound hosted reservation. This is acceptable because a1 is tagged-only with launch closed. (Corrected 2026-12-05, lead ruling 02:01Z.)
6. **Origin binding** lasts for one hook installation in one process, and is not kept across a reopen. This is deferred with kentonium3/agent-bus#119. The binding also does not survive a T3 restart: if T3 comes back on a new port, every later call in that installation is refused with `EnvironmentChanged` (WP01 review, 2026-12-05).
7. **Pre-allow scope** (Kent's C-007 ruling, 2026-12-05).
   - Claude: a dedicated instance with a `--settings` file allowing the bus commands only (WP05). Exception: T3's own `mcp__t3-code__*` tools stay available.
   - Codex: no carrier in a1; 4e.2b's live probe decides. Exception: Codex can still create subagents.
   - Both are first proven live in 4e.2b, where a failing provider stays closed.
8. **Crash between redemption and acknowledgement** (lead ruling 2026-12-05 02:09Z). The handle is consumed and the proof delivered, but the session is not yet bound. The agent acknowledges normally; otherwise the seat stays reserved until 4e.2a2's release.
9. **Restart or lost reply after the handle is consumed** (WP02 review; lead ruling 2026-12-05 02:34Z). The redeemed state is held in controller memory too. If the controller restarts after redemption, or the one live reply carrying the proof is lost, the proof cannot be recovered and the launch cannot be acknowledged. The seat stays reserved; after the join deadline it goes to `uncertain` with the reservation kept (the T011 pin). A channel-confirmation replay after a restart is also refused. The recovery is 4e.2a2's release of an unbound hosted reservation.
10. **Unsettled attach join keeps the handle in the attempt record** (WP03 review P1; lead ruling 2026-12-05 03:32Z). The CLI records the full `session.join` request body, including `attach_handle`, in the owner-only attempt record before sending, and removes the record only when the join settles. After a lost join reply or a crash, the single-use handle stays on disk in the clear until the join settles or the handle expires. This is accepted as a residual: it matches the terminal join, which keeps the reusable `launch_proof` in the same record; it stays within the same-UID boundary (D73); and it preserves byte-identical replay of an uncertain join. A tagged test pins that the handle appears nowhere else.
11. **Crash between the turn journal and dispatch is untested** (WP03 review, rare; lead 03:32Z). The design prevents a duplicate turn (the journal is written first under the launch lock, and a journaled turn blocks redispatch), but no crash-point test covers that window.
12. **A definite dispatch refusal still blocks retry** (WP03 review, rare; lead 03:32Z). `hosted_turn` is journaled before dispatch. If dispatch then fails with a refusal that cannot have written, every retry returns `outcome_unknown`, by the no-reprobe rule. The way out is operator reconciliation or 4e.2a2's release.
13. **Strict handle input** (WP03 review, rare; lead 03:32Z). `agent-bus hosted attach` accepts exactly the 43-character handle plus an optional `\n` on stdin. `\r\n` or trailing whitespace is refused with `request_invalid`.

Regenerate the doc pin through the update path.

## Definition of Done

- [ ] T017–T021 implemented. The provisioned CI invocation passes locally:
  - build the release and tagged binaries as CI does, then run the vector gate;
  - the pass count is exactly 78 + N;
  - the gaps, failures and exclusions are 0.
- [ ] Every canary has a planted positive control that is detected, and there are 0 real hits.
- [ ] The shipped binary refuses on the post-bootstrap store, and the closed-admission vectors are byte-unchanged.
- [ ] The isolation gate covers the new tagged files, and the pins were regenerated through the update paths. `gofmt` is clean.

## Reviewer guidance

- **Canaries.** Read each plant and confirm that the collector, not the plant, does the detection.
- **Shipped refusal.** Confirm the test really uses the untagged product binary on the same store.
- **Gate count.** Confirm the count delta equals the new vector count. No vector should be silently excluded.

## Implementation command

```bash
spec-kitty agent action implement WP04 --agent codex --mission slice-4e2a-hosted-lifecycle-01M919WP
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a-hosted-lifecycle`. Execution worktrees are allocated per computed lane from `lanes.json`.
