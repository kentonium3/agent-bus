# Research: Complete next-step commands

Checked against `main` at `921e81dd` on 2026-12-21.

## R-1 Where commands are built

- **Decision**: One file in `internal/contract` with a function per command.
- **Rationale**: The commands are plain strings in three packages today, so nothing can check them together. `messaging` and `wake` already import `contract`.
- **Alternatives considered**: Building from the CLI's command table would need `messaging` to import `internal/cli`, which reverses the dependency. Having the CLI add `--conversation` to server replies would leave HTTP and tool callers with incomplete commands, and would break the rule that the CLI passes a server envelope through unchanged. Leaving the strings where they are needs a source scan in the test, which breaks on concatenation.

## R-2 What each place knows

| Place | Known | Placeholder |
|---|---|---|
| `messaging/ack.go:48` | conversation (caller's session), delivery | none |
| `messaging/messages.go:554` | conversation, request id; the caller is confirmed as a recipient first | `<outcome>` |
| `messaging/messages.go:411`, kind `request` | conversation; the assignee when a project send addresses exactly one session | `<assignee>` otherwise, `<subject>` |
| `messaging/messages.go:413`, kind `reply` or `response` | conversation | `<message>` |
| `messaging/messages.go:125` | program id and kind from the body; the conversation through the authenticated session | depends on the kind (AD-3) |
| `membership/remove.go:102` | the caller's conversation, when the caller is a session | none |
| `wake/tools.go:343` | conversation | `<message>` |
| `wake/notify.go:63` | conversation | none |
| `messaging/instruction.go:18` | conversation, through the recipient's session | none |

This answers spec assumption A-3. The channel's reply tool is given an id that the bus didn't issue for replying, so it isn't trusted or repeated.

## R-3 The program-address refusal

- **Decision**: An optional `Explain` step on the operation, called by the pipeline.
- **Rationale**: `checkSendAddresses` runs while the body is decoded and has no caller. `pipeline.go:93-106` authorizes before it decodes, so the caller is known one level up.
- **Alternatives considered**: Moving the check into the handler would put it after the grant and retry-key checks, which changes the frozen order of refusals.

## R-4 `membership_changed`

- **Decision**: A null command, `data.actor: "operator"`, the attempt id, and unchanged catalogue text.
- **Rationale**: The lead confirmed this on 2026-12-21. The `not_member` text ("Ask the project lead to add this session, then send again.") is shared by every use of the code. `refusal_data` has `additionalProperties: false`, so `actor` must be added to the schema.
- **Alternatives considered**: Showing `--attempt <id>` without the discard would send the agent into the same refusal again.

## R-5 What the grammar test reads

- **Decision**: Every builder, plus every `next_step.command` in the vectors of all contract packages.
- **Rationale**: A throwaway probe on 2026-12-21 parsed 1,076 `agent-bus` commands from the vectors with the real parser. The next-step commands that failed were the five from the review that vectors cover, the bare `session join` that mission B owns, and `agent-bus controller start` in `install-machine.json`. CI runs the vectors against the built binary, so they are a true record of what it returns.
- **Rule**: When a step replaces the command through `templates`, the test reads the template. When a step lists it under `ignore`, the test skips it, because the vector doesn't check that text. `controller start` is such a case: the vector ignores its next step, and `internal/install/finalize.go` already supplies both root options.
- **Alternatives considered**: Menu choices outside `next_step` also contain short forms, in fields the vectors ignore. They belong to finding 1 and D6 foundations.

## R-6 Commands left as they are

- `controller configure` and `controller status` with `--root ROOT`: operator commands (C-005).
- `hosted attach CONVERSATION LAUNCH_ID < HANDLE_FILE`: only in the hosted integration build.
- `message plan`'s `data.command` (A-2).
- Install and release commands over the envelope's length limit are shortened in `next_step`, and the full command is in `data`. That is existing, documented behaviour.

## R-7 Post-plan review

Codex gpt-6.2-astra, xhigh effort, read-only, 2026-12-21, on plan commit `bb861af1`. The plan's author is Claude Opus 5.6. Verdict: fix blockers first. The findings the plan depends on were checked against the source, and finding 5 was reproduced in a scratch shell.

| # | Finding | Disposition |
|---|---|---|
| 1 | Enrolment settles, and so deletes, an earlier session's acknowledgement attempt | Accepted: FR-013, AD-10 |
| 2 | The program-send command could widen a private related message | Accepted: FR-005, AD-3 |
| 3 | The removal preview command drops the caller's conversation and runs as the operator | Accepted: FR-014, AD-11 |
| 4 | The program-send command could carry a kind that a program refuses | Accepted: AD-3 |
| 5 | An unquoted placeholder is a shell redirection; the plan's safety claim was false | Accepted: AD-2, A-1a |
| 6 | Parsing alone misses a wrong producer or a dropped optional option | Accepted: AD-9 and exact producer tests |
| 7 | Plain-text output would lose the attempt id | Accepted: FR-007, AD-5 |
| 8 | The decode step is broader than needed | Accepted in part: the step stays, limited to one refusal. Changing the shared decoder to carry a caller is a larger change |
| 9 | An assignee may not be usable; a conversation reference may look like an option | First half accepted: AD-4. Second half is a known limitation: only a reference beginning with `--` is affected, and providers issue UUIDs |
| 10 | Missing contract, state-machine, pin and test consequences | Accepted: K-8 to K-10, IC-01, AD-8 |

**Round 2** (same model and settings, 2026-12-21, on `241623d0`): findings 2 to 10 resolved, no new blocker. Finding 1 was not fully resolved: a continuity acknowledgement records no session in the journal, only a predecessor file. This was checked in `attempts.go:322-326` and `secrets.go:255-275`, and AD-10 now covers both forms with the fix the reviewer named. The two-round cap is reached, so the lead was told of the remaining fix.
