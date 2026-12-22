---
work_package_id: WP01
title: Contract for the wait
dependencies: []
requirement_refs:
- FR-008
- FR-010
- C-001
- C-003
- C-004
planning_base_branch: feat/attach-adopt-race
merge_target_branch: feat/attach-adopt-race
branch_strategy: Planning artifacts for this mission were generated on feat/attach-adopt-race. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/attach-adopt-race unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-attach-adopt-race-01MADDFZ
base_commit: f158497ca5dc19b9bb22c2e7faba1a9eb85cc456
created_at: '2026-12-22T03:28:45.025346+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-4a-contracts/
create_intent:
- docs/design/slice-1-contracts/schemas/local/attach-wait.schema.json
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- docs/design/slice-1-contracts/**
- docs/design/slice-4a-contracts/**
- docs/design/slice-4-contracts/**
- .github/workflows/ci.yml
- internal/contract/**
- internal/contracttest/**
- internal/schemacheck/**
- internal/wake/tools.go
- internal/wake/testdata/tool-schema-bundles.json
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Contract for the wait

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Objective

State the wait, the new code `acknowledgement_unsettled`, the wait file and the `wake status` answer in the contract, before any behaviour changes. Freeze row: **D113**, allocated by the lead.

## Context

Read `contracts/wake-wait.md` first: its text, JSON and `meta` keys are the source for this package. Then `plan.md` section 5 and `data-model.md`.

The last change that added codes is commit `e85f4784` (D106). Its diff shows every place a code must appear. Use it as the checklist.

## Rules for this work package

- `spec.md`, `plan.md`, `data-model.md` and `contracts/wake-wait.md` are ruled. Don't redesign. If one is wrong or can't be built, stop and report it.
- Lean: no new flag, no new dependency, no machinery for rare cases beyond what the plan names.
- Test first. Show each new test failing for the intended reason before the change, and quote that failure in your report. Tests marked "guard" pass before and after.
- Order tests by events, not sleeps. No real sleep longer than 1 second (NFR-005).
- Stay within `owned_files`. The only out-of-map edits allowed are the ones named here; give each a one-line reason in the commit body.
- Size caps in `internal/buildgate/gates_test.go` are measured. Run `go test ./internal/buildgate/ -count=1`, set the row to the measured number, and add a short note. Don't golf code to fit.
- Don't edit `kitty-specs/` or `.kittify/`.
- Never put a bearer, nonce or proof in output, logs, test failure messages or your report.
- A live bus runs on this host. Never run the installed `agent-bus`, contact a live bus, or open real credential files. Tests use temporary fixtures.
- Judge a test run by its exit code and every package line in a full log, never by truncated output.

Out-of-map edit allowed: the `contract` and `wake` rows in `internal/buildgate/gates_test.go`.

## Subtasks

### T001: The code

Add `acknowledgement_unsettled`: status refused, exit 2, `http` null, retry true, owner `lifecycle`. Use the message and next step text in `contracts/wake-wait.md` word for word. Places:

1. `docs/design/slice-1-contracts/catalogue.json`
2. the code enum in `schemas/envelope.schema.json`
3. `internal/contract/codes.go`, the list in `internal/contract/catalogue.go`, and the expected list in `codes_test.go`
4. `internal/wake/tools.go`, which embeds two documents that change: the envelope, and the whole CLI `wake.status` response (T003). Then its golden file, `internal/wake/testdata/tool-schema-bundles.json`
5. the code count and code list in `internal/schemacheck/check_test.go`

Don't add it to `responseCodes` in `internal/cli/client.go`. The code is made locally; a server that sent it must still be refused.

### T002: The wait file schema

New `schemas/local/attach-wait.schema.json` for `attach/<C>.wait`, with exactly the six fields in `data-model.md`, all required, and no other field allowed. Reuse the shared definitions for the conversation reference, join intent, attempt reference and time. Say in its description that `attach` is the only writer and that it holds no secret.

### T003: The status response (slice 4a owns it)

In `schemas/cli/wake.status.response.schema.json`:

- add `acknowledgement_unsettled` and `record_corrupt` to the code enum;
- add a branch for the new code: `data` has exactly `conversation_ref`, `state` (`saving` or `needs_action`) and `deadline`. `next_step.command` is null for `saving`, and the `--attempt` command for `needs_action`;
  **Changed later (lead, 2026-12-22, reply to m-zq9trttjixg0ilcvc9cjw7j30q; built in WP03):** `saving` carries `agent-bus wake status --conversation <C>`, never null.
- keep `refusal_data` for every other refusal.

Update the "Wake status" section of the slice 4a `surfaces.md`: when the local answer is given, every condition in plan section 4, that nothing is sent to the bus, and that remote visibility is not covered.

### T004: The attach text and row D113

In the slice 1 `surfaces.md`, "The wake channel" section, state in plain words: what makes `attach` wait, how it finds the intent, the four deadline sources in order, that a saved deadline only moves earlier, that the wait belongs to the join intent, the two free lock checks at least 1 second apart, the single notification and its `meta`, the exit at the deadline and its replay command, and the life of the wait file. Say that D106 ends when the handshake completes. Add `attach` to the refusal file-role enum in `schemas/common.schema.json` (near line 1665), and wherever the text lists those roles for `unsafe_location` and `record_corrupt`.

Append row D113 to the same freeze table as D106 and D111, in number order. Its "changed" and "why" cells must name every file you changed. Regenerate the checksum with `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`. That run may print FAIL while it rewrites, so run it again without the flag.

### T005: Vectors and pins

Add vectors for both states. **Both are required** (FR-010, P2): `wake-status-ack-needs-action` in slice 4a, and `wake-status-ack-saving` in slice 4, whose vector schema already allows the actions it needs (lead's ruling, 2026-12-22). The harness has everything:

- `fake_provider` runs `attach` for a conversation that has joined but not acknowledged. See `attach-answer-stale` in `vectors/cli-attach.json` for the setup;
- **needs action:** `relay` with `drop_reply` on the acknowledgement. The command ends with its outcome unknown, and leaves an unfinished record with a free lock;
- **saving:** first reach needs action, as above. Then arm `relay` with `hold_request`, run the replay command in `background`, and wait with `relay_wait_request`. The replay now holds the attempt lock and `attach` is already waiting, so the status must be `saving`. Then `relay_release_request` and `join_background`. See `vectors/seat-acceptance.json` in slice 4 for these actions.

In both, wait for the "needs action" notification before reading the status: the command's exit alone doesn't show that `attach` has begun to wait. Never use a sleep to get the order right.

**Prove the saving vector first**, before the rest of this package. `attach` doesn't wait yet, so the vector can't pass here. Show with the real harness that each step it needs can be expressed and that the replay is held at the barrier while the status is read. Report what you ran and which steps can only pass once WP04 is in.

Add a third vector for `record_corrupt`, because T003 adds that code to the response and every code there needs a literal vector: `write_file` puts a malformed wait file where the running `attach`'s file belongs. If an action can't reach that path, corrupt another record that this answer reads.

Slice 1 declares the new code but slice 4a owns its vectors. Add it to `docs/design/slice-1-contracts/coverage-delegation.json`, in order, with owner `slice-4a-contracts`.

If a vector still can't be expressed, stop and tell the orchestrator. Don't drop it and don't add a harness action; the lead decides.

Add a check that D113 and the added vectors exist, because the validators pass today without them. The slice 4 job in `.github/workflows/ci.yml` checks for exactly `passed (84)`; raise it to 85 and change nothing else in that file. Leave `passed (60)` alone: it checks a historical checkout. Search the workflow for any slice 4a count too. Update the slice 4 `contract-tests.md` (count and rows) in the same way. Update the pins and counts that then fail: `frozen-vector-ids.txt`, `slice4b-contract-pins.txt`, the exact slice 4a list in `internal/contracttest/gates/active_ids_test.go`, the exact slice 4 list that `internal/contracttest/gates/move_test.go` checks, and the total and rows in the slice 4a `contract-tests.md`.

## Test commands

```sh
go run ./cmd/contract-test validate docs/design/slice-1-contracts
go run ./cmd/contract-test validate docs/design/slice-4a-contracts
go run ./cmd/contract-test validate docs/design/slice-4-contracts
go test ./internal/contract/ ./internal/contracttest/... ./internal/schemacheck/ ./internal/buildgate/ ./internal/wake/ -count=1
go run ./cmd/hygiene
```

## Definition of Done

- [ ] The code is in every place listed, and the catalogue text matches `contracts/wake-wait.md`.
- [ ] An example of each state validates. An extra field, a missing `deadline`, and a command on `saving` are each rejected.
- [ ] All three packages validate with no coverage finding.
- [ ] D113 is present and pinned, and the new check fails when the row or a vector is removed.
- [ ] No server route or HTTP schema changed (C-001).

## Risks

- A missed copy of the code enum. Two tests compare the copies.
- Vectors that run the binary will fail until WP03 and WP04 land. Say which ones in your report.

## Reviewer guidance

The lead requires these four points first in every review (plan, "Review brief"):

1. A reply that names a different, already joined intent: `attach` waits on that intent only when this machine holds both its pending join and its unfinished acknowledgement.
2. The saved deadline is kept until no unfinished acknowledgement remains for its join intent, unless a wait for a different intent replaces the file (spec, Limits). So a restart after an expiry expires at once and never starts a second wait.
3. A saved deadline only moves earlier, even when a restart learns a later real one.
4. The wait belongs to the join intent. If record B replaces A and then finishes without a session, A keeps the deadline already saved.

For this package: check all four points are stated in the contract text, that the schema rejects the wrong shapes, and that nothing promises remote visibility.

## Branch Strategy

Planning ran on `kitty/mission-attach-adopt-race-01MADDFZ`. Completed changes merge into `feat/attach-adopt-race`. Each lane gets one worktree, allocated from `lanes.json`; work only in the workspace that `spec-kitty agent action implement` names. Never push, and never touch `main`.

Implementation command: `spec-kitty agent action implement WP01 --agent claude --mission attach-adopt-race-01MADDFZ`
