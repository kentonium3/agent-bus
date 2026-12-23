---
affected_files: []
cycle_number: 1
mission_slug: next-step-commands-01MAD7JA
reproduction_command:
reviewed_at: '2026-12-21T22:08:32Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP02
---

# WP02 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra, high effort, read-only, 2026-12-21.

1. **Blocker — likely when adding a command to a previously null vector field.** The walker returns on a null `body.next_step.command` before checking `templates`. I verified this with an in-memory copy of `msg-ack-work`: the literal was `null`, and the template was `agent-bus work begin --conversation example-conv-worker`, missing required `--delivery`. Both the vector and response schemas accepted it. The walker skips that command, and its count thresholds still pass. The smallest fix is to apply `ignore`, look up the template, then fall back to the literal. Skip only if neither supplies a command. [returnedcommand_test.go:239](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-b/internal/cli/returnedcommand_test.go:239)

2. **Note — plausible for a nested response.** The walker renders every array index as `/-` and resets the pointer and owner at every key named `body`. A template at `/items/0/next_step/command` would therefore be missed, allowing a valid example literal to mask an incomplete template. An indexed `ignore` would also miss. The smallest fix is to use numeric indices and escaped JSON Pointer segments, and establish the owner once at the vector body boundary. I found no affected command in today’s corpus. [returnedcommand_test.go:227](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-b/internal/cli/returnedcommand_test.go:227)

3. **Note — rare supported conversation reference.** `ReadMessagesCommand("--help")` produces `agent-bus message read --conversation --help`. The reference passes the contract pattern, but the CLI prints help. Record this limitation for references beginning with `--`. The narrow fix, if needed, is to emit `--conversation=<value>` for those references. [nextcommands.go:57](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-b/internal/contract/nextcommands.go:57)

**Verification and scope.** I reviewed `6cb0cf8c..9ed47f3f`. An independent scan of all 74 vector files found 101 commands to parse, including 45 from templates, plus 28 ignored and 16 bare `session join` exemptions. The builder assertions catch a missing required option, `--program`, and the session removal preview’s `--conversation`. No builder takes a subject or body. Their string arguments rely on callers validating IDs and kinds, as WP02 specifies. The contract budget increase is justified: I counted exactly 1,466 production lines, up 72. The WP05 changes in the range are merged workflow metadata.

`gofmt -l` and `git diff --check` were clean. I attempted `go test` and `go vet` for `internal/buildgate`, `internal/contract`, and `internal/cli` with Go 1.27.4 offline. Both stopped because `/tmp` was read-only. The passing package results are user-reported. I did not independently run the T009 builder mutations or the known WP04-dependent wake test.

changes requested
Orchestrator: fix 1 and 2. Finding 3 is the limitation already recorded in research.md R-7 (finding 9); no change.
