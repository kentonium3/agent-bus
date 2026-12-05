---
work_package_id: WP03
title: CLI attach, journal turn identity, agent entry point
dependencies:
- WP01
- WP02
requirement_refs:
- FR-001
- FR-003
- FR-006
- FR-012
- NFR-001
- NFR-002
- C-001
- C-002
planning_base_branch: feat/slice-4e2a-hosted-lifecycle
merge_target_branch: feat/slice-4e2a-hosted-lifecycle
branch_strategy: Planning artifacts for this mission were generated on feat/slice-4e2a-hosted-lifecycle. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/slice-4e2a-hosted-lifecycle unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-slice-4e2a-hosted-lifecycle-01M919WP
base_commit: 8cd167a2224e9e8f583e68426435d200c2815e15
created_at: '2026-12-05T02:44:52.025815+00:00'
subtasks:
- T012
- T013
- T014
- T015
- T016
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/hosted_attach_integration.go
- internal/cli/hosted_attach_integration_test.go
execution_mode: code_change
model: gpt-6.2-sol
owned_files:
- internal/cli/hosted_create_integration.go
- internal/cli/hosted_create_integration_test.go
- internal/cli/hosted_attach_integration.go
- internal/cli/hosted_attach_integration_test.go
- internal/cli/seat_evidence.go
- docs/design/slice-4-contracts/schemas/local/launch-dispatch-journal.schema.json
- docs/design/slice-1-contracts/freeze.md
- internal/contracttest/gates/testdata/freeze-rows.txt
- internal/contracttest/gates/testdata/slice4b-contract-pins.txt
role: implementer
tags: []
tracker_refs: []
---

# WP03: CLI attach, journal turn identity, agent entry point

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

If no profile is specified, run `spec-kitty agent profile list` and select the best match for this work package's `task_type` and `authoritative_surface`.

---

## Read first

- [plan](../plan.md): the Design section, R1-a (superseded where R2-A differs), **R2-A**, **R2-C**, the "Confirmation-pass items", and the "R2-D ruling" (cli ceiling +170).
- [data-model](../data-model.md): "Journal turn identity" and "Attach handle".
- WP01's `Dispatch`, typed runs and origin binding. WP02's mint and redeem forms (read their review notes for the chosen mint seam).
- Existing seams:
  - `InstallHostedCreate` and the tagged hook (`hosted_create_integration.go:30-170`);
  - the journal (`seat_evidence.go`: `launchJournal`, `hostedCreate`, `launchJournalShape`);
  - the local launch-proof state (`internal/cli/join.go:75-90`, `launchProof` and `launchMaterial`);
  - `LaunchChannelConfirmation` and `LaunchReadinessQuery` (`join.go:83-115`).

## Standing rules (binding for this WP)

- **Tagged only.** All new CLI behaviour is in tagged files (`hostedintegration && (linux || darwin)`). The only untagged change allowed is the journal field and shape in `seat_evidence.go`, which must stay optional and closed.
- **Freeze rows (C-002, OD-3).** Use the **next free** freeze label. D75 is taken; confirm at commit time (expected D76). Add a new superseding row and never reword D63 or D74. Update the pins only through the gates' own update paths:
  - `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`;
  - the slice-4b pin update path for the schema.
- **Turn content (FR-003, spec clarification 21:26Z).** The turn text carries the attach handle, the launch ID, the conversation reference and a fixed instruction naming the entry-point command. **Nothing else secret.** Never the launch proof, the D66 challenge, any bearer or the pairing code.
- **Caps.** Raise the `cli` budget in `internal/buildgate/gates_test.go` by the **measured** delta, in the same commit, with the number in the commit message. The ceiling is +170. This is an out-of-map edit of a WP01-owned file, rationale: the cap ruling requires the raise in the same commit. If you would exceed the ceiling, stop and report.
- **Hygiene.** Run `gofmt` before finishing. Never print the process environment. Use `kentonium3/agent-bus#N`, never a bare `#N`. No personal paths.

## Objective

After the 4d create succeeds, the tagged hook:
1. fetches a handle;
2. journals the turn identity;
3. sends the attach turn.

The seat agent's tagged entry point then:
1. redeems the handle with the agent's own bus base credential;
2. stores the proof in owner-only local launch state;
3. continues through the existing channel confirmation and readiness.

## Subtasks

### T012 — Journal turn identity

- Add `optional("hosted_turn", object(RequiredMember("command_id", hostedID), RequiredMember("message_id", hostedID)))` to `launchJournalShape`, with a matching `HostedTurn *hostedTurn` field (`json:"hosted_turn,omitempty"`).
- Write it with the existing atomic owner-only publication **before** `Dispatch` is called, under the launch lock (`lockLaunch`).
- Both IDs are fresh random values per turn. The `commandId` is global in T3 (`research.md` R5).
- **Reopen.** Journals without `hosted_turn`, in both D63 forms and in the D74 form, must still read. A journal with an unknown extra member is still refused (closed shape).

### T013 — Contract row, schema and pins

- Update `launch-dispatch-journal.schema.json` with the optional closed `hosted_turn` object.
- Add the superseding freeze row (next free label, expected D76) in `freeze.md`. State in it:
  - the field and that it is optional and closed;
  - that it is written before dispatch;
  - that it is used by a2 closeout;
  - that both D63 forms and D74 reopen.
- Regenerate `freeze-rows.txt` and the schema pin in `slice4b-contract-pins.txt` through their update paths.
- The spec amendment already covers row labels. State the confirmed label in the commit message.

### T014 — Attach in the tagged hook

In `hosted_create_integration.go`, after a successful create (and after the D74 `hosted_create` journal):
1. **Handle.** Obtain the attach handle through WP02's mint form, passing the reservation's thread ID for the anti-crosstalk check.
2. **Journal.** Record `hosted_turn` (T012).
3. **Dispatch.** Call `Environment.Dispatch` with the journaled IDs and the turn text (rule above). Use the origin binding from WP01: `InstallHostedCreate` creates one binding value and uses it for every discovery in that installation.
4. **Map the outcome.**
   - Success: the attempt proceeds to awaiting readiness.
   - Possible-write error: the attempt stays **uncertain**, never failed. Never re-dispatch to probe (`plan.md` R1-e).
   - A definite refusal: maps through `hostedRefusals`.

The whole sequence is bounded by the existing hook deadline (NFR-002).

### T015 — Tagged agent entry point

- A tagged CLI form the seat agent runs from the turn instruction, for example `agent-bus session join --conversation <c> --launch-id <l> --attach-handle-stdin`. Reading the handle from stdin keeps it out of argv; argv would also be acceptable for a single-use value, but stdin is preferred. Name the final form in the review notes.
- **Steps:**
  1. Read `T3CODE_THREAD_ID` (only that variable, presence and value; never dump the environment).
  2. Send the redemption form with the agent's own base credential, selected the same way a terminal seat's agent selects it.
  3. On success, write the proof from the live reply to the owner-only local launch-proof file (`launchMaterial(l, id)/proof`), using the existing atomic owner-only write.
  4. Run the existing `LaunchChannelConfirmation` and the D65 readiness path.
- **Failure.** A redacted replay (no proof in the reply) fails visibly with `credential_missing`, the existing code from `launchProof`. Print the operator recovery hint: `agent-bus seat pause --seat <seat> --release`, then start again.
- **Untagged.** The form is not registered without the tag.

### T016 — Tests and cli cap

In the tagged tests, for **both** providers, through the double:

1. **End to end.**
   - The hook creates, journals `hosted_turn` before the double sees the dispatch, and dispatches.
   - The double's turn capture contains the handle and **none** of: the proof, the D66 challenge, the session, operator and pairing bearers, or the pairing code.
   - The entry point redeems, stores the proof 0600, confirms the channel and reports readiness.
   - The seat is ready.
2. **Lost dispatch reply.** The attempt is uncertain, there is no second dispatch, and the journal holds `hosted_turn`.
3. **Redacted replay.** The entry point fails with `credential_missing` and prints the release hint.
4. **Journal reopen.** The D63 forms, the D74 form, and the new `hosted_turn` form all read.

Raise the cli cap by the measured delta, within +170, and record the number in the commit message.

## Definition of Done

- [ ] T012–T016 implemented. `go test -tags hostedintegration ./internal/cli/...`, `go test ./internal/cli/...`, `go test ./internal/contracttest/gates/...` and `go test ./internal/buildgate/...` pass. `gofmt` is clean.
- [ ] The freeze row uses the confirmed next free label, and the pins were regenerated through their update paths.
- [ ] The turn carries the handle and nothing else secret, asserted in test 1.
- [ ] The cli raise equals the measured delta, is within +170, and is in the commit message.

## Reviewer guidance

- **Ordering.** The journal is written before dispatch: check the order of writes, not just the presence.
- **Turn text.** Read the template for any secret.
- **Uncertainty.** A possible-write maps to uncertain, never to failed or to a retry.
- **Lean.** No duplication with the 4d hook.

## Implementation command

```bash
spec-kitty agent action implement WP03 --agent codex --mission slice-4e2a-hosted-lifecycle-01M919WP
```

## Branch strategy

Planning base and final merge target: `feat/slice-4e2a-hosted-lifecycle`. Execution worktrees are allocated per computed lane from `lanes.json`.
