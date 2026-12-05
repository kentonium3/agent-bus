---
work_package_id: WP05
title: Bus-commands-only pre-allow for Claude (Kent's C-007 ruling, 2026-12-05)
dependencies:
- WP04
requirement_refs:
- FR-009
- FR-012
- C-007
planning_base_branch: feat/slice-4e2a-hosted-lifecycle
merge_target_branch: feat/slice-4e2a-hosted-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a-hosted-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a-hosted-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a-hosted-lifecycle-01M919WP
base_commit: 6d9f737888ff9c27611d51e14e5a78bb838a6094
created_at: '2026-12-05T04:24:45.230691+00:00'
subtasks:
- T022
- T023
- T024
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/hosted_preallow_integration.go
- internal/cli/hosted_preallow_integration_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/hosted_preallow_integration.go
- internal/cli/hosted_preallow_integration_test.go
role: implementer
tags: []
tracker_refs: []
---

# WP05: Bus-commands-only pre-allow for Claude (Kent's C-007 ruling, 2026-12-05)

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Ruling

Kent's words, relayed verbatim by the lead on 2026-12-05 at 01:21Z: **"1. B"** and **"2. A/C as recommended"**. Item 2 is the C-007 pre-allow ruling. The lead's relay spells it out:

- **Claude: option A.** A dedicated T3 provider instance whose `config.launchArgs` passes `--settings <file>`, where the file's `permissions.allow` holds the bus commands only. It is built and vector-checked offline in a1 (this WP) and first proven in 4e.2b's live run, where a failing provider stays closed. IC-06 exact-instance selection is in. The cli cap ceiling is +91 on top of WP03's +170.
- **Codex: option C.** Build **no** carrier in a1. 4e.2b's live probe settles whether approval works under `untrusted`, and whether the `readOnly` sandbox can reach the bus.
- **Documented exceptions** (both providers' docs, in WP04's T021 limits section): T3's own `mcp__t3-code__*` tools remain available on Claude, and Codex can still create subagents.

The gate that held this WP is lifted. The subtasks below match the ruling.

## Read first

- [research](../research.md) R1 (the per-provider carriers at the pin, with C/I marks).
- [plan](../plan.md) IC-06 and R1-f (exact-instance selection, because two instances with the same driver and model give `ProviderAmbiguous` at `internal/hostedtransport/create.go:65-83`).

## Standing rules (binding for this WP)

- **Tagged files only.** Build nothing for Codex: the ruling is option C, with no carrier in a1.
- **What the tests prove.** The offline tests prove the **file set**: exactly the declared bus commands for the Claude instance. They do not prove the provider's effective behaviour. The first proof of effective behaviour is the 4e.2b live run.
- **Caps.** Raise the cli cap by the measured delta. The extra ceiling is +91, on top of WP03's +170. This is an out-of-map edit of `internal/buildgate/gates_test.go`, rationale: the cap ruling. If any vector is added, extend the `hosted.json` pins through the update path, as an out-of-map edit with the same rationale.
- **Hygiene.** Run `gofmt` before finishing. Never print the process environment. Use `kentonium3/agent-bus#N`, never a bare `#N`.

## Corrections (lead ruling 2026-12-05 04:24Z)

These add to the text above. Where they conflict, they win.
- **Caps.** The cli ceiling is **+66, hard**, not "+91 on top of WP03's +170". WP03 measured +195 against the a1 total of +261. The transport and t3double caps rise by the measured delta in the same commit. Stop if transport goes over **+10** or the double over **+15**.
- **Authorized out-of-map files:**
  - `internal/hostedtransport/create.go` (exact-instance selection);
  - `internal/cli/hosted_create_integration.go` (passes the instance ID);
  - `internal/hostedtransport/t3double/double.go` (a second same-driver/model instance with `config.launchArgs`);
  - `internal/buildgate/gates_test.go` (caps);
  - `docs/design/slice-4-contracts/contract-tests.md` (the operator setup step, and known limits 17 and 18 from the WP04 review round 2).
- **Who creates the instance: option (i).** The operator configures the dedicated instance in T3. agent-bus only writes the owner-only settings file: atomic, with the exact bus-command set declared once. It selects the instance by its exact ID, and refuses before any T3 write if the instance is missing or its `launchArgs` are not exactly `--settings <that file>`. agent-bus gains no T3 config-write surface.
- **Instance ID: a fixed naming convention**, not a configure field. A field would touch the hosted configure schema and need a freeze row; a convention needs neither. There is one constant per provider, Claude only for now (for example `agent-bus-claude-code`), chosen to fit T3's instance-ID rules at the pin and defined once.
- **Docs.** They give the operator's exact T3 setup step: the instance ID, the driver, the `launchArgs` and the settings path. They note that 4e.2b's runbook must include it.
- **Codex:** no carrier (Kent's C).

## Subtasks (Kent's ruling: Claude only)

### T022 — Claude carrier

- Write the dedicated instance's settings file. It must be owner-only and written atomically. Its contents are `{"permissions":{"allow":["Bash(agent-bus session join:*)", ...the exact declared bus commands]}}`.
- Reference the file from that instance's `config.launchArgs`.
- Declare the bus-command set in **one** place.

### T023 — Offline exact-set check

Decode the written Claude settings file independently and compare it with the declared set. These all fail before dispatch:
- an extra rule;
- a missing rule;
- an overbroad rule, such as `Bash(*)` or `Bash(agent-bus:*)`;
- a rule on the wrong instance.

The success control uses the same fixture.

### T024 — Exact-instance selection

- Select the dedicated instance by its exact instance ID before create, so the ordinary instance with the same driver and model never causes `ProviderAmbiguous`.
- A missing dedicated instance refuses before any T3 write.

## Definition of Done

- [ ] T022–T024 match the ruling: a Claude carrier only, nothing for Codex. Tagged tests pass, and `gofmt` is clean.
- [ ] The cli raise is the measured delta, within the ceiling, and stated in the commit message.

## Implementation command

```bash
spec-kitty agent action implement WP05 --agent codex --mission slice-4e2a-hosted-lifecycle-01M919WP
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a-hosted-lifecycle`. Execution worktrees are allocated per computed lane from `lanes.json`.
