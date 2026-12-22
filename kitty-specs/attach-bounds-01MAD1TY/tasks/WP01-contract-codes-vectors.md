---
work_package_id: WP01
title: Contract text, codes, freeze row and vectors
dependencies: []
requirement_refs:
- FR-010
- NFR-005
- C-001
- C-003
- SC-004
planning_base_branch: feat/attach-bounds
merge_target_branch: feat/attach-bounds
branch_strategy: Planning artifacts for this mission were generated on feat/attach-bounds. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into feat/attach-bounds unless the human explicitly redirects the landing branch.
base_branch: kitty/mission-attach-bounds-01MAD1TY
base_commit: 4baf7a6ea688edfa3a23b8b5bab9eb2dcb2e0e33
created_at: '2026-12-21T20:07:22.513986+00:00'
subtasks:
- T001
- T002
- T003
- T004
- T005
history: []
agent_profile: implementer-ivan
authoritative_surface: docs/design/slice-1-contracts/
create_intent: []
execution_mode: code_change
model: gpt-6.2-astra
owned_files:
- docs/design/slice-1-contracts/**
- internal/contract/codes.go
- internal/contract/catalogue.go
- internal/contract/codes_test.go
- internal/schemacheck/check_test.go
- internal/wake/tools.go
- internal/wake/testdata/tool-schema-bundles.json
- internal/contracttest/**
- internal/buildgate/gates_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP01 - Contract text, codes, freeze row and vectors

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile specified in the frontmatter, and behave according to its guidance before parsing the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `codex`

---

## Objective

Contracts first. Write the frozen text for both attach changes, add the three catalogue codes everywhere a code must appear, record one freeze row, and add three vectors. No runtime behaviour changes in this package.

## Context

Read, in `kitty-specs/attach-bounds-01MAD1TY/`: `spec.md` including both dated Additions, `plan.md` (IC-03), `contracts/attach-cli-delta.md` (the exact text to land), `data-model.md`, and `research.md` R-8 and R-9. In `research.md`, R-8 supersedes parts of R-3, R-4 and R-5: there is no `initialize_only` provider mode, no result file, no fingerprint, and `channel_not_ready` is **not** reused.

Issues: agent-bus#241 (the handshake bound) and agent-bus#234 (the answer report).

## Rules for this work package

- The spec (with its two dated Additions), plan and `contracts/attach-cli-delta.md` are ruled. Don't redesign; if one is wrong or unworkable, stop and report it.
- Lean (C-004): no new flags, no retries inside the writer, no machinery for rare cases.
- Test first: show each new test failing for the right reason before the fix, and quote that failure in your report.
- Stay within `owned_files`. The out-of-map edits named below are allowed; give each a one-line rationale in the commit body.
- `internal/buildgate/gates_test.go` budgets are measured, not guessed: run `go test ./internal/buildgate/ -count=1`, set the row to the measured number, and add a short note naming this mission and the delta. Don't golf code to fit.
- Don't edit anything under `kitty-specs/` or `.kittify/`.
- Never print a channel handle or a launch challenge in output, logs, test failure messages or your report.

## Subtasks

### T001: Amend `surfaces.md`, "The wake channel: agent-bus attach"

1. **"One listener per conversation (D92)" paragraph.** Keep the rule that `--channel-nonce` does not take the conversation lock.
2. **Step 3.** Today it says the command "writes the candidate and exits 0 with no output". Replace that sentence with the delta's step 3:
   - the write order under the channel lock: remove any old `<C>.submission`, stopping if that fails; write `<C>.nonce`, format unchanged; then publish the new random id in `<C>.submission`;
   - the wait of up to 2 seconds for `<C>.<id>.receipt`, one deadline from command entry, and withdrawal of the id at the deadline with the answer left in place;
   - the four outcomes with exit codes and stderr text, as a table;
   - the listener's side: take, compare and publish in one lock scope; an answer with no id gets no receipt; the listener never reads a receipt.
3. **`governance acknowledge`.** Say that it removes `<C>.submission` before its nonce write, gets no receipt and doesn't wait.
4. **Step 6.** "waiting at most the provider handshake bound" was undefined. Define it: 60 seconds, timed from when attach holds the conversation lock. State what happens on expiry (one stderr line, nothing more on stdout, no channel notification, no bus request, exit 2, lock released) and that a stdin close before the bound still exits 0.
5. **Consistency.** Search the whole contract package for text these changes make false, including the lines near 1015, 1827 and 1879 that mention `--channel-nonce`. Keep the D93 and D102 comparison rules word for word.

### T002: One freeze row

- Append one row at the end of the table in `freeze.md`, in the existing row format, covering both changes and citing agent-bus#241 and agent-bus#234. It extends D92, D93, D100 and D102 and changes none of their rules.
- Its number is **D106**, allocated by the lead. The last row today is D104, and the gap is intended. If the freeze-row gate objects to the number, stop and report it; don't renumber.
- Regenerate the pin: `go test ./internal/contracttest/gates -run TestFreezeRows -update-freeze-rows`, then run it again without the flag.

### T003: The three codes, everywhere

All three: `refused`, exit 2, `http: null`, owner `lifecycle`.

| Code | Retry | Message | Next step |
|---|---|---|---|
| `handshake_timeout` | true | The provider did not complete the MCP handshake within 60 seconds. | Restart the agent session; if it recurs, check the provider. |
| `channel_answer_stale` | false | This answer does not match the listener's outstanding confirmation prompt. | If a different, newer confirm prompt is visible, answer that one; otherwise stop and report it. |
| `channel_answer_not_consumed` | false | No listener reported on this answer within 2 seconds; it may still be processed. | agent-bus wake status --conversation <conversation> |

Put them next to `conversation_held`. Every place:
1. `docs/design/slice-1-contracts/catalogue.json`
2. `internal/contract/codes.go`: `CodeHandshakeTimeout`, `CodeChannelAnswerStale`, `CodeChannelAnswerNotConsumed`
3. `internal/contract/catalogue.go`: the startup list
4. `internal/contract/codes_test.go`: `TestCatalogueCodes`
5. `docs/design/slice-1-contracts/schemas/envelope.schema.json`: the `code` enum
6. `internal/wake/tools.go`: the embedded `urn:agent-bus:contract:envelope:1` definition (near line 568)
7. `internal/wake/testdata/tool-schema-bundles.json`: every copy of the envelope enum. Edit it with a script, and check that the diff only adds the three codes.
8. `internal/schemacheck/check_test.go`: count 63 to 66, and the named-code list

Then search for `conversation_held` across the repository to find any place this list misses. Don't add per-operation response schema entries: attach writes no envelope.

### T004: Vectors in `vectors/cli-attach.json`

Give each one an index row in `contract-tests.md`, a line in `internal/contracttest/gates/testdata/frozen-vector-ids.txt`, and an entry in any frozen-ID or pending list its gate demands (`internal/contracttest/gates/frozen_fields_test.go`; `internal/contracttest/run/registry_test.go`, including the total and the histogram).

1. **`attach-handshake-timeout`.** The minimum setup that gives a valid client configuration, then one `cli` step: `agent-bus attach --conversation <C>` with `stdin_hold: true` and no input. Expect `{"exit": 2, "stdout_empty": true, "stderr_code": "handshake_timeout"}`. It waits the real 60 s. The runner allows 90 s per command, so check that no shorter vector deadline applies. NFR-004 exempts this vector only.
2. **`attach-answer-stale`.** Build on `attach-wrong-nonce`: after the acknowledgement with a wrong nonce, the session is live and the one prompt is outstanding. Add a bounded `wait` step so the listener is live. No separate check that the prompt was sent is needed, because `channel_answer_stale` can only come from a live, unconfirmed listener: an answer sent too early gets `channel_answer_not_consumed`, and a confirmed listener exits 0. Then `attach --conversation <C> --channel-nonce <well-formed wrong handle>` expects exit 2, empty stdout and `stderr_code: channel_answer_stale`. Finish by showing there is no `wake_readiness` observation, as `attach-wrong-nonce` does. Add no harness action.
3. **`attach-answer-not-consumed`.** Client state, no provider running: the same command expects exit 2, empty stdout and `stderr_code: channel_answer_not_consumed`.

Leave `attach-wrong-nonce` unchanged. Add no fake-provider mode.

### T005: Pins, counts and gates

- `go test ./internal/contracttest/gates -run '^TestSlice4bContractPins$' -update-slice4b-pins`, then run it again without the flag. Review the pin diff: only files you changed may move.
- `go run ./cmd/contract-test validate docs/design/slice-1-contracts`
- `go test ./internal/contract/ ./internal/schemacheck/ ./internal/contracttest/... ./internal/buildgate/ ./internal/wake/ -count=1`
- `go vet ./...` and `gofmt -l internal cmd` (prints nothing)

The three new vectors fail if executed until WP02 and WP03 land. That is expected: `validate` and the pins must pass here, and the vector run belongs to WP03. If a Go test in the list above executes them, report it.

## Definition of Done

- [ ] The surfaces text matches `contracts/attach-cli-delta.md`, with no contradicting text left in the package.
- [ ] One new freeze row, D106, at the end of the table; pins regenerated.
- [ ] The three codes are in all eight places, and the count is 66.
- [ ] The three vectors validate, with index rows and frozen ids.
- [ ] The commands in T005 pass.

## Risks

- A missed copy of the envelope enum. Two separate tests compare the MCP copies with the contract; both must pass.
- A pin update that hides an unintended change. Read the pin diff.

## Reviewer guidance

Check the surfaces text line by line against the delta, that the D93 and D102 rules are unchanged, that no new text says or implies a stale answer proves a newer prompt exists, and that no next step leaves the seat to infer something the CLI could decide (Directive 6).

## Branch Strategy

Planning ran on `kitty/mission-attach-bounds-01MAD1TY`. Completed changes merge into `feat/attach-bounds`. The execution workspace comes from `lanes.json`; work only in the workspace that `spec-kitty agent action implement` names. Never push, and never touch `main`.

Implementation command: `spec-kitty agent action implement WP01 --agent codex --mission attach-bounds-01MAD1TY`
