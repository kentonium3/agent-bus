---
work_package_id: WP04
title: Measured receiver trace, vector activation and final caps
dependencies:
- WP01
- WP02
- WP03
requirement_refs:
- FR-008
- FR-011
- SC-001
- SC-006
- SC-007
planning_base_branch: feat/4f1-handover
merge_target_branch: feat/4f1-handover
branch_strategy: Planning artifacts for this mission were generated on feat/4f1-handover. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/4f1-handover unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-handover-01M8ZN3Y
base_commit: 21ea0602d62b3dabea9b5422338dc31b1c3c0394
created_at: '2026-12-04T08:53:53.125178+00:00'
subtasks:
- T018
- T019
- T020
- T021
- T022
- T023
- T024
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/wake/supervisor.go
create_intent:
- internal/contracttest/run/handover_ledger.go
- internal/wake/handover.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- docs/design/slice-4-contracts/surfaces.md
- docs/design/slice-4-contracts/vectors/seat-pipeline.json
- docs/design/slice-4-contracts/vectors/seat-ready.json
- docs/design/slice-4-contracts/vectors/store.json
- internal/cli/client.go
- internal/cli/client_test.go
- internal/cli/shapes.go
- internal/contracttest/clockwire/candidate.go
- internal/contracttest/clockwire/candidate_test.go
- internal/contracttest/run/double.go
- internal/contracttest/run/double_test.go
- internal/contracttest/run/handover_ledger.go
- internal/contracttest/run/http.go
- internal/contracttest/run/provider.go
- internal/contracttest/run/provider_test.go
- internal/contracttest/run/relay.go
- internal/contracttest/run/relay_test.go
- internal/contracttest/run/terminal.go
- internal/contracttest/run/timing.go
- internal/wake/attach.go
- internal/wake/attach_test.go
- internal/wake/handover.go
- internal/wake/notify.go
- internal/wake/poller.go
- internal/wake/poller_test.go
- internal/wake/supervisor.go
- internal/wake/supervisor_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP04 - Measured receiver trace, vector activation and final caps

## ⚡ Do This First: Load Agent Profile

- **Profile ID** — implementer-ivan
- **Name** — Implementer Ivan
- **Role** — implementer
- **Source layer** — built-in
- **Initialization** — I am Implementer Ivan. I write clean, tested, maintainable code that fulfills specifications and architectural guidance. I translate design documents and task descriptions into working software, writing unit tests alongside production code. I collaborate with reviewers to improve quality and with architects to understand constraints. I do not make architectural or product decisions.
- **Primary focus** — Feature implementation, bug fixes, unit tests, code refactoring
- **Secondary awareness** — System architecture constraints, design patterns, performance implications
- **Avoidance boundary** — Architectural decisions, product roadmap, managing other agents
- **Success definition** — Working code that passes all tests, adheres to coding standards, implements the specified requirements, and is reviewed and approved by a reviewer
- **Handoff to** — reviewer
- **Handoff from** — architect, planner, designer
- **Works with** — reviewer, curator
- **Canonical verbs** — implement, fix, refactor, test, debug
- **Mode defaults** — implementation, debugging, refactoring
- **Directive refs** — 010, 043, 044, 045, 051
- **Tactic refs** — dependency-hygiene

The orchestrator has resolved this profile; do not run the profile or charter commands yourself.

## Execution constraints

Codex implements and Claude Sonnet reviews. If the OpenAI filter forces the Claude fallback for implementing a WP (Claude Opus implements), Codex reviews that WP (the most capable Codex model, read-only). If no qualifying reviewer (a different model at the implementer's tier or higher) can complete the review, the WP parks until one is available; there is no degraded-review branch. Each review record names the models actually used (Kent ruling 2026-12-04; lead ruling 2026-12-04 06:42Z). Run no Spec Kitty command yourself; the repository's git hooks, which call Spec Kitty's commit guard, may run as part of git commit. Open no credential, token or account files, do not use git push or any external network (loopback-only local tests are allowed; the orchestrator runs any loopback test the sandbox blocks). Never print the process environment (no env, printenv, set, or os.Environ dumps).

## Objective

Produce and measure an end-to-end receiver restart trace first. Then finish FR-008, activate the other six FR-011 vectors and collect integrated evidence for FR-007 and FR-009–012, NFR-001–005 and SC-001–007.

### T018: Run and measure the end-to-end receiver restart trace first

- Start from the integrated WP01–WP03 head with raised caps. Create `TestReceiverHandoverTrace` for tagged production attach with the provider double supplied at supervisor construction. Pin the ordered fresh committed H1, provider call with original effect key, explicit acceptance, persisted H2 attempt, dropped committed reply, receiver-only restart and replay by original key and epoch with the same controller and journal. Require no additional dispatch or effect. Pin refused/replayed/unverified/elapsed H1, held/released seat and rejected/ambiguous/channel-write-only controls. Capture focused failures and commit **test(WP04): pin production handover and receiver restart trace** before writing the spike. Introduce the red vector and guard checks from the following subtasks before implementing their corresponding changes.
- Build only the vertical path needed to pass this trace. Include the tagged child-process ledger bridge, controller verifier binding, receiver journal lookup and path-scoped relay. Save the real trace and the formatted product and test/support lines by component, including the bridge. Project the remaining work against all mission and component caps before allocating the rest. Apply the closeout budget method here as well as at the end.

### T019: Complete receiver claim and explicit acceptance wiring

- Finish the smallest receiver-local dispatch seam exercised through `wake.Attach`, `supervisor.live` and `poll`, using the private CLI transport and response validation. Call the provider only after a fresh, validated, current H1. Check delivery, epoch, effect key and deadline; a replayed claim alone authorizes zero dispatch. Pass the original stable key to every provider call.
- Explicit acceptance permits H2. Conclusive rejection, ambiguity and `mcpPeer.notify` channel success give zero H2. Preserve ordinary idempotent hints and keep their cache independent of the handover decision. Check eligible leased and stalled consumption and a poller-driven H5 retry after `work.begin`, with the work claim intact.
- Use the same corrected provider double across runner and receiver and count calls separately from applied effects. Preserve the accepted-then-failed `failed` behavior and existing Slice 1 vector and double tests. A conclusive rejection applies zero effects. An ambiguity can hide an applied effect and gives no rejection proof. Accept a deduplicated result only with explicit confirmation of the original effect. Independently disable the fresh-claim and observed-acceptance gates and show each corresponding assertion fails.

### T020: Complete scoped journal recovery and exercise the fixture bridge

- After acceptance persist H2 under a key distinct from H1 before first send. After binding the receiver session and before poll dispatch, find unsettled confirm attempts in the existing journal for the bound origin, conversation, project and session. Replay the saved delivery, epoch and key under the existing attempt lock. Require the receiver-only restart trace against the same controller and unchanged provider dispatch/effect counts; prove committed-controller-reopen replay separately.
- Retain the reviewed first-send `sent=false` behavior as a follow-up candidate. If the journal settles a zero-byte transient H2 send after acceptance, prove the documented recovery route via expiry and provider receipt, within the existing fixture scope. Use fixture-owned ledger records available during controller reopen. Keep hosted launch disabled and the production verifier free of network I/O.

### T021: Activate the remaining six IDs and place the three extra checks

- Before changing the vectors or runner, record the red integrated gate against the 67-pass candidate after WP03, carried forward from WP02. Require all seven IDs, both route expansions and the three named placements in the trace. Commit these expectations before activation as **test(WP04): pin complete handover vector and pipeline coverage**.
- Keep WP02's `ho-guards` active. Activate `ho-case-f`, `ho-uncertain`, `ho-retry-same-key`, `ho-reconcile-scope`, `st-i` and `sr-claim-paused` in the existing vector files. Cover case F work continuity, transactional hold, durable winning epoch, original effect key and persisted evidence. Repin approval and verified provider proof. Preserve R-31 acknowledgement effects and the step 17 own-project lead HTTP success in `ho-reconcile-scope`.
- In `ho-uncertain` step 3 move to persisted equality with sweep held, read the active lease and issue a fresh confirm, checking HTTP 409 with `lease_not_held` and null data. Step 4 explicitly sweeps and reads back uncertainty and lease removal. Use the existing current-lead inbox read to check rule and delivery. Step 9 reconciles as recipient through CLI, drops the committed reply, and recovers using only `--attempt` without duplicating evidence.
- In `ho-retry-same-key` step 11 drop the committed H2 reply, reopen the controller and replay the identical key and epoch. Step 12 checks exactly one applied provider effect even with repeated provider calls under the stable key. Keep controller reopen evidence distinct from receiver-only restart.

### T022: Extend the shared pipeline checks and refresh CI and contract pins

- Extend both paths in `seat-http-pipeline` through method, version, size, auth and lockout with `busy` and null data. Use the original vector files, index and surfaces. Refresh exact active/parked IDs, affected checked-in pins, the expected candidate count of 73 and explicit trace assertions while retaining existing pipeline evidence.
- Map human one-based steps to zero-based trace pointers. Show all seven activated IDs, both route expansions and the placed equality, restart and CLI steps. Keep the separately pinned format-3 baseline at 60. Follow the D75 staging and check the D74 allocation with the orchestrator.

### T023: Measure the formatted integrated candidate and lower the caps

- With all product and support edits complete, record the formatted pre-cap SHA and verbose `TestSizeGate` output. Record gross additions, gross deletions and net growth. Compare net product/test-support/total against the WP allocation of **92–173 / 203–363 / 295–536** and against **411–689 / 741–1,300 / 1,152–1,989** cumulatively from `927d0916`. Upper-estimate remaining headroom is **11 / 0 / 11**. Include fixture-only support, even ungated, and record the spike and final measurements separately.
- After WP01's merge and the integrated measurement, apply the final lowering in `internal/buildgate/gates_test.go` under the owner handoff. For each touched component use **min(build cap, floor(measured × 1.03 + 0.5))**. Use the WP01 build caps for the four raised components and the existing build cap for each other touched component. Leave untouched caps at their existing values. Record counted lines, prior caps, rounded values, final caps, and the pre/post cap SHAs. Rerun the gate and compare the measured counts with the pre-cap run. In the existing component ledger, require each touched component’s configured cap from the gate output to equal `min(build cap, floor(measured × 1.03 + 0.5))`. Record the mismatch before a required lowering and require equality after it. Caps already equal to the formula pass the same check. Use the existing closeout checks and allow 8 net lines within the ungated support allocation.

### T024: Verify the complete integrated matrix and acceptance evidence

- Run the full native CI matrix on the final tested revision, including Linux and macOS tmux and Slice 4, the configured Windows jobs, Slice 6 with its normal binary, and all existing fixture, freeze and size gates. Include full native `go test ./...` and buildgate linked-module, import graph and embedded-contract import checks.
- Give the orchestrator the red commits and independent gate-removal proof, measured receiver trace, replay and effect counts, full vector traces, production log/status observations, strict format readback, final caps and the exact tested revision. Provide SC-001–007 evidence for the orchestrator’s separate whole-diff review after mission merge.

## Context

Read [spec.md](../spec.md), [plan.md](../plan.md), [research.md](../research.md), [data-model.md](../data-model.md), [quickstart.md](../quickstart.md) and [contracts/README.md). Use both post-plan review folds. Keep the received-then-failed provider result, receiver-only restart trace and controller-reopen vector distinct. Keep deferred MCP parity, format 4 and hosted launch outside the package.

## Branch strategy

The planning base and merge target are `feat/4f1-handover`. Use the orchestrator-assigned worktree from finalized `lanes.json`. Never rebase.

Start with WP01, WP02 and WP03 merged. Keep the red trace commit, measured spike, integrated pre-cap revision and final cap revision identifiable. Verify the full matrix on the final revision.

## Owned files

Use the frontmatter `owned_files` and `create_intent`. The orchestrator owns out-of-map decisions. Raise a needed edit before touching a path outside this list or using a handoff.

Use WP02’s explicit handoff for the remaining edits to `handover.json`, `contract-tests.md`, `move_test.go` and `.github/workflows/ci.yml`. Use WP01’s handoff for pin refreshes and the final lowering in `internal/buildgate/gates_test.go` after WP01 merges. Use WP03's `internal/cli/commands.go` handoff only if private receiver metadata needs that file. Keep tagged fixture integration in the owned attach, clockwire and runner paths. Follow [tasks.md](../tasks.md) for any ownership rejection.

## Definition of Done

- Commit the failing tests as `test(WP04): ...` before implementation. Record the red commit SHA, intended assertion failures and each green control. Use the same fixture for success and refusal, preservation or zero-effect checks. If an earlier assertion masks an independent failure, disable the independent change in a test build and capture its assertion separately.
- Use Go 1.27.4 at module root. Require `gofmt -l .` to report no files. Run `go build ./...` and `go vet ./...` for Linux, macOS (`darwin`) and Windows with the quickstart's target matrix. For touched tagged paths run the build and vet matrix with `-tags contractclock` as well, plus native `go test -count=1 -tags contractclock ./internal/api ./internal/contracttest/clockwire` and any touched tagged packages.
- Run `go test -count=1 ./internal/wake ./internal/cli ./cmd/agent-bus ./internal/api ./internal/contracttest/clockwire ./internal/contracttest/run ./internal/contracttest/gates ./internal/schemacheck ./internal/buildgate` on the configured native runners. Use the orchestrator for native or loopback checks unavailable locally. Record exact tested SHAs and outcomes.
- Run the affected vectorgates on their configured OS legs per [quickstart.md](../quickstart.md). Use `--logical-time` for candidate slices 1, 4, 4a and 5, require zero harness gaps, and retain existing selections and allowances. Run the configured Slice 6 non-logical gate too. On Linux and macOS require pinned Slice 4 baseline 60 and candidate 73, with zero candidate gaps and exclusions. Retain configured Slice 4a Windows exclusions and the native tmux jobs.
- Run `go test -count=1 ./internal/buildgate -run '^TestSizeGate$' -v` and record each component's measured product count and cap. Compare WP and cumulative formatted growth with the plan's allocation using `927d0916`. Use net growth in formatted physical Go lines for the 700 product, 1,300 test/support and 2,000 total limits. Apply the `TestSizeGate` line count to all three, including ungated fixture code, and record gross added, gross deleted and net lines. Exclude JSON, goldens and Markdown. Check the approved component caps separately.
- If trending over after the approved manager dedup cut, reuse fixture setup and move assertions to the leanest existing test layer that proves the behavior. Preserve required vector slots, production receiver trace and production log checks. Tell the lead the projection and cuts before passing any mission or component cap. Obtain a lead ruling if the projection still exceeds a cap.
- Satisfy NFR-004 through terminal fixtures, loopback and provider doubles. Record zero hosted launches and zero live provider calls.
- SC-001–007 pass on the delivered revision with zero new harness gaps, all three hard Go limits and every touched final cap verified. The tagged receiver trace records one committed claim, explicit acceptance, one confirmation and receiver recovery with neither another dispatch nor another effect.

## Risks

A channel write can be mistaken for acceptance. A historical receipt can be mistaken for dispatch authority. A hint cache can suppress a valid renewed handover or a restart can lose an in-memory confirm reference. A direct HTTP vector cannot prove the receiver's ordering. Measure the complete formatted spike and the full candidate including the bridge.

## Reviewer guidance

For the Codex implementation path, Sonnet independently reviews this WP. Cap implementation and review at two rounds. Apply C-001's materiality rule and bring unresolved blockers to the lead. Review the red and green evidence, the tested revisions, the budget and the authorized scope of any shared-path edit.

Trace recipient-only claim, hold in the write transaction, the epoch fence and strict deadline, and prove no dispatch without a claim and no confirm without acceptance via independent gate removals. Check recovery scope and original epoch and key, D42 authority and nonparty redaction, evidence bound to effect key and disputed epoch, and the MCP facet guard in integrated tests. Compare dispatch vs applied-effect counts, review the existing failed-result regression, and verify vector traces, pin hashes and both size calculations.
