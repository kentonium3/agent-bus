---
affected_files: []
cycle_number: 1
mission_slug: next-step-commands-01MAD7JA
reproduction_command:
reviewed_at: '2026-12-21T23:39:18Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP06
---

# WP06 review, round 1: changes requested

Reviewer: Codex gpt-6.2-astra, high effort, read-only, 2026-12-21.

1. **Blocker · plausible disclosure** — [shared.md:196](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-f/internal/install/skills/agent-bus/shared.md:196) tells an agent to turn a `program_address` refusal into a program send. For an update tied to a request or commitment, the bus deliberately returns no command. Keeping `--relates-to` would produce another refusal. Rebuilding the send without the relation or recipients could publish the private body to the whole program. Delete this bullet. The skill already explains program addressing, and the bus supplies a command when appropriate. [Refusal logic](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-f/internal/messaging/messages.go:439)

2. **Note · plausible** — [collaboration.md:92](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-f/docs/collaboration.md:92) promises a finish command to any caller naming a request. A caller who did not receive it gets `reply_target_invalid` with a null command. Qualify the sentence with “if the caller received the request.” For the requested word-for-word match, lines 92 and 95 should also show the actual forms. They currently name only the verbs. [Recipient test](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-f/internal/messaging/messages_test.go:441) · [Command builders](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-f/internal/contract/nextcommands.go:27)

   ```text
   agent-bus work finish --conversation <C> --request <M> --outcome '<outcome>' --body-file -
   agent-bus work begin --conversation <C> --delivery <D>
   ```

3. **Note · plausible** — [collaboration.md:127](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-f/docs/collaboration.md:127) quotes the wake hint correctly, as does line 17. The following sentence says the *notice* ends with the command. A stale-scope reminder can follow on a new line, and the conversation reference itself can end in a period. Use “The hint line ends with the conversation reference. The bus adds no punctuation.” [Wake producer](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-f/internal/wake/notify.go:63)

4. **Note · plausible false test failure** — [agent_instructions_test.go:85](/home/kgale/src/agent-bus-w5/.worktrees/next-step-commands-01MAD7JA-lane-f/internal/cli/agent_instructions_test.go:85) rejects *any* mention of `--discard`, including an accurate explanation of how an operator reconciles an attempt. Keep the out-of-ownership test as the single check on the agent-facing handoff and quoted-argument guidance. Remove the blanket ban. The positive assertions alone distinguish the old skill from the new one, and the recovery test already owns the runtime guarantee.

The two new skill instructions are actionable. On the local `membership_changed` refusal, stopping and giving the operator the ID leaves the attempt pending for reconciliation. A separate preservation step is unnecessary. For a quoted placeholder, the skill tells the agent to choose one value and pass it as one quoted argument. The preceding sentence covers stdin for `--body-file -`.

**Verification.** I reviewed `99eb36f9..HEAD`, searched `docs/` and `internal/install`, and traced the relevant producers. `gofmt -l .` and `git diff --check` were clean. I evaluated all four new test predicates against the Git versions of the skill. All four failed on `99eb36f9` and passed on `HEAD`. The focused Go test itself could not start because the read-only sandbox denied creation of `/tmp/go-build…`.

The supplied external run reports build, vet, and `go test ./...` passing, both validators at zero errors, and vectorgate passing 371 slice-1 and 34 slice-4a vectors. I independently counted 375 slice-1 vectors, exactly four marked `ci: false`, and 34 slice-4a vectors.

changes requested
Orchestrator: fix all four. For finding 1, reword the bullet instead of deleting it, so that the refusal still has an entry.
