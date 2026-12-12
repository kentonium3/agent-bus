---
work_package_id: WP03
title: Shipped hosted CLI and native wiring
dependencies:
- WP02
requirement_refs:
- FR-004
- FR-005
- FR-010
- FR-013
- NFR-003
- NFR-004
- C-005
- C-006
- C-007
planning_base_branch: feat/slice-4e2b-hosted-live-flip
merge_target_branch: feat/slice-4e2b-hosted-live-flip
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2b-hosted-live-flip. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2b-hosted-live-flip unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2b-hosted-live-flip-01M94920
base_commit: ec3f9e3289b5bc7183b997a605a98a5d45be979d
created_at: '2026-12-06T02:52:17.176767+00:00'
subtasks:
- T010
- T011
- T012
- T013
- T014
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent: []
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/hosted_create_integration.go
- internal/cli/hosted_create_integration_test.go
- internal/cli/hosted_attach_integration.go
- internal/cli/hosted_attach_integration_test.go
- internal/cli/hosted_resume_integration.go
- internal/cli/hosted_resume_integration_test.go
- internal/cli/hosted_closeout_integration.go
- internal/cli/hosted_closeout_integration_test.go
- internal/cli/hosted_preallow_integration.go
- internal/cli/hosted_preallow_integration_test.go
- internal/cli/hosted_lifecycle_integration_test.go
- internal/cli/policycache.go
- internal/cli/shapes.go
- cmd/agent-bus/dispatch.go
- cmd/agent-bus/hosted_attach_integration.go
- internal/hostedtransport/create.go
- internal/hostedtransport/discovery.go
- internal/hostedtransport/dispatch.go
- internal/hostedtransport/exchange.go
- internal/hostedtransport/rpc.go
- internal/hostedtransport/stop.go
- internal/install/t3_pairing_integration.go
role: implementer
tags: []
tracker_refs: []
---

# WP03: Shipped hosted CLI and native wiring

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Read first
- [plan](../plan.md): the Decisions table, the lead's PD rulings (23:47Z), the **post-plan review amendments (round 1)** with the P5 ruling, the test-budget table and the sizing table. Amendments win where they differ from earlier text.
- [research](../research.md): the grounding with file:line anchors at `81da9c7`.
- [spec](../spec.md) and [data-model](../data-model.md).

## Standing rules (binding)
- Run no Spec Kitty command yourself. The driver commits, moves the task and pushes.
- Offline only; no live T3 or provider call (the live run is a separate, gated step).
- Shipped (untagged) admission stays **closed** in every WP before WP06. Tests and the live harness exercise the open path through the `hostedintegration` tag.
- Caps: raise a budget in `internal/buildgate/gates_test.go` only by the **measured** delta, in the same commit, with the number in the budget comment. This is an out-of-map edit of WP01's file, rationale: the cap rule. Do not compress code to fit.
- Every test names the risk it guards: one owning test per behaviour, reusing the a2 lifecycle fixture and the 4e.1 harness.
- Secrets: synthetic only. No proof, handle, bearer or pairing code in output, logs, errors or stored results.
- Hygiene: `gofmt`, `go run ./cmd/hygiene`. Refer to findings as `R<n>-<k>`, P-numbers or IDs, never a bare `#N`; issues as `kentonium3/agent-bus#N`.
- Verification: the full untagged `./...`, the full tagged `./...`, the slice vectorgates.

## Objective
Promote the hosted code into the shipped build and wire it natively, with shipped admission still closed (the policy gates it). The 1,810 promoted lines are already charged to budgets (the counter ignores tags).

## Subtasks
### T010 — Promotion and wiring
- On linux and darwin, remove the `hostedintegration` tag from:
  - cli `hosted_{create,attach,resume,closeout,preallow}_integration.go`;
  - `cmd/agent-bus/hosted_attach_integration.go`;
  - transport `{create,discovery,dispatch,exchange,rpc,stop}.go`;
  - install `t3_pairing_integration.go`.
  Keep the t3double, the restore checkpoint export, crash injection and the live harness test-only or tagged.
- Install `InstallHostedCreate`, `InstallHostedAttach` and `InstallHostedPreallow` from `cmd/agent-bus/dispatch.go:17,53`.
- Add the `re_pair_required` catalogue entry to the shipped catalogue. It is an out-of-map edit of the contract catalogue file that holds it; name it in your report.
- **Membership hook promotion (lead ruling 2026-12-06 00:52Z, charter section 4).** `hostedEvidenceGate`, `redeemHostedAttach` and `hostedAttachOpened` are installed only under `//go:build hostedintegration` today (`internal/membership/hosted_attach_integration.go`, `hosted_closeout_integration.go`). A shipped flip would therefore fail closed on every hosted stop and join.
  - WP03 promotes them to untagged code on linux and darwin, **with admission still closed**. This is an authorized out-of-map edit of WP01's membership files, rationale: promotion belongs to the promotion WP, and the flip WPs stay one-constant changes.
  - Update the isolation gate to match.
  - **Add one shipped (untagged) test** showing that, with both shipped constants closed, nothing changes: hosted start, join, stop and report answers are byte-identical to before. Name the risk ("promoting the hosted hooks changes shipped behaviour while admission is closed").

### T011 — P5 project resolution and model (lead ruling)
- `InstallHostedCreate` loses its fixed `project` and `provider` (`hosted_create_integration.go:32,170-182`). The provider is read from the **seat**.
- At first contact, resolve the T3 project whose `workspaceRoot` equals the seat's operator-approved workspace, path-normalised with the same rules as the existing workspace checks.
  - **Exactly one match** proceeds.
  - **None, or more than one,** refuses with a next step naming the workspace ("create or select a T3 project for <workspace>").
- The per-provider model is read from the CLI home's **owner-only** local hosted config (written by WP04's `hosted pair`), validated against T3's advertised slugs. A missing model refuses with the exact `agent-bus hosted pair --model <provider>=<model>` next step.
- **Owning test:** the matching project, plus the none and ambiguous refusals, on one fixture.
### T012 — FR-004, FR-005, FR-010, FR-013
- **FR-004:** remove the attach-hook condition around `hosted_create_integration.go:199-208`. The claim is sent after durable journal publication and before `Launch` on **every** hosted create. Extend `TestHostedCreateClaimFencesSecondHome` to create-only, and adjust `TestHostedCreateWithoutAttach`.
- **FR-005:** the pre-allow selection follows the seat's provider (`hosted_create_integration.go:140,221`). Use `TestHostedPreallowSelection` for the wiring.
- **FR-010:** extend `TestHostedPreallowSelection`: mismatched `launchArgs` refuses with zero writes, then the matching start proceeds, on the same fixture.
- **FR-013:** one quoting vector with `$`, a backtick, an embedded newline, `\$` and `"`, checked against the pinned tokenizer semantics (`hosted_create_integration.go:145`).
### T013 — PD-8 (security; lead ruling: fix in WP03)
- A replayed `session join --attempt` of a handle-carrying join must **never print `launch_proof`**.
- **Owning test:** a planted proof, replayed, is absent from the output. **Positive control:** the normal attach still saves the 0600 proof file.
### T014 — A16, D79, isolation, lifecycle
- **A16** (kentonium3/agent-bus#160): `cli/policycache.go:31` derives expiry bounds from field names. Preserve the schema `minimum`/`maximum` instead (`cli/shapes.go:15,194`; slice-1 `common.schema.json:149-186`). About −7 lines. Owner: `TestPolicyCacheReadAndWrite`.
- **D79** (next free label after D78): the promoted request and reply surfaces (mint, claim, arm, abandon, redeem variants of `session.join.request` and `seat.report`; `re_pair_required` in the catalogue). Secrets stay out of replay. Freeze row and pins are out-of-map in WP01's files, rationale: same-commit pins.
- **Isolation gate** (`internal/buildgate/gates_test.go:258,347-399`): retarget from "tagged only" to "shipped on linux/darwin", keeping the t3double excluded.
- **`TestHostedLifecycle`:** retarget to the real `start` / `start --resume` entry points (no seeded reservation), on the tagged build.

## Definition of Done
- [ ] T010–T014; suites and vectorgates green; cli cap by measured delta (slice cli ceiling +320 over 6,585).
- [ ] Shipped admission still closed; no secret in any shipped output.
- [ ] The membership hosted hooks (`hostedEvidenceGate`, `redeemHostedAttach`, `hostedAttachOpened`) are untagged on linux and darwin; the isolation gate is updated; the shipped no-change test passes with both constants closed (lead ruling 00:52Z).


## Implementation command

```bash
spec-kitty agent action implement WP03 --agent codex --mission slice-4e2b-hosted-live-flip-01M94920
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2b-hosted-live-flip`. Execution worktrees are allocated per computed lane from `lanes.json`.
